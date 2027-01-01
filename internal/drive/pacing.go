package drive

import (
	"context"
	"errors"
	"math/rand/v2"
	"time"
)

// Budget and timings are per account. Recent contains one completion (or
// in-flight reservation) per file, including failed attempts in a batch.
const (
	windowMS           = int64(5 * time.Minute / time.Millisecond)
	minuteMS           = int64(time.Minute / time.Millisecond)
	minGapMS           = int64(10 * time.Second / time.Millisecond)
	deleteGapMS        = int64(3 * time.Second / time.Millisecond)
	metadataGapMS      = int64(20 * time.Second / time.Millisecond)
	defaultWindowLimit = 15
)

var ErrAccountLimited = errors.New("当前 Telegram 账号已限制发送，请先检查账号状态")

type pacing struct {
	Held        bool
	Next, Until int64
	Recent      []int64
	Deletes     []int64 // one entry per Telegram message-deletion request
	Phase       float64
	Level       int
	LastFailure int64
	Reason      string
}

// A group has one timestamp, regardless of how many file slots it spent.
// Bound both the number of messages per five minutes and the number of
// separate pushes per minute. Neither limit can be relaxed by jitter.
func (p pacing) sharedNext(t int64) int64 {
	next := max(p.Next, p.Until)
	// No more than four remote mutations in any minute, even when a
	// sequence alternates uploads with the faster deletion policy.
	i, j := len(p.Recent)-1, len(p.Deletes)-1
	var nextCandidate int64
	for range 4 {
		var at int64
		if i >= 0 && (j < 0 || p.Recent[i] >= p.Deletes[j]) {
			at = p.Recent[i]
			for i >= 0 && p.Recent[i] == at {
				i--
			}
		} else if j >= 0 {
			at = p.Deletes[j]
			j--
		} else {
			return next
		}
		if at+minuteMS <= t {
			return next
		}
		nextCandidate = at
	}
	return max(next, nextCandidate+minuteMS)
}

func (p pacing) available(t int64, cfg Settings) (int, int64) {
	next := p.sharedNext(t)
	first := 0
	for first < len(p.Recent) && p.Recent[first]+windowMS <= t {
		first++
	}
	limit := max(1, cfg.WindowLimit)
	left := limit - (len(p.Recent) - first)
	if left <= 0 {
		next = max(next, p.Recent[len(p.Recent)-limit]+windowMS)
	}
	if n := len(p.Recent); n > 0 {
		last := p.Recent[n-1]
		next = max(next, last+minGapMS)
		for i := n - 2; i >= 0; i-- {
			if p.Recent[i] != last {
				next = max(next, p.Recent[i]+minuteMS)
				break
			}
		}
	}
	return max(0, left), next
}

// The logistic map varies the extra delay only. A degenerate or missing
// state gets a fresh seed. The deterministic lower bound is always honored.
func (p *pacing) jitter(base int64) int64 {
	x := 4 * p.Phase * (1 - p.Phase)
	if x <= 0 || x >= 1 || x == p.Phase {
		x = 0.1 + 0.8*rand.Float64()
	}
	p.Phase = x
	return base + base/10 + int64(float64(base)*0.20*x)
}

func (p pacing) plan(t int64, cfg Settings, items, backlog int, retry bool) (pacing, int64) {
	// A single upload can use the shorter interval. Keep proportional
	// spacing for batches and accounts configured with a tighter budget.
	base := minGapMS
	if items > 1 || cfg.WindowLimit < defaultWindowLimit {
		unit := max(minGapMS, windowMS/int64(max(1, cfg.WindowLimit)))
		base = unit * int64(items)
	}
	return p.planWrite(t, cfg, items, backlog, retry, base)
}

func (p pacing) planMetadata(t int64, cfg Settings, backlog int, retry bool) (pacing, int64) {
	// Creating, leaving and editing channels retain the original pacing.
	base := max(metadataGapMS, windowMS/int64(max(1, cfg.WindowLimit)))
	return p.planWrite(t, cfg, 1, backlog, retry, base)
}

func (p pacing) planWrite(t int64, cfg Settings, items, backlog int, retry bool, base int64) (pacing, int64) {
	left, _ := p.available(t, cfg)
	if t > max(p.LastFailure, p.Until)+30*minuteMS {
		p.Level = 0
	}
	p.Reason = "normal"
	if items > 1 {
		p.Reason = "batch"
	}
	if backlog >= 10 || (left < cfg.WindowLimit && left*3 <= cfg.WindowLimit) {
		base += base / 2
		p.Reason = "busy"
	}
	if p.Level > 0 || retry {
		base = max(base+base/2, backoffMS(max(1, p.Level)))
		p.Reason = "recovery"
	}
	gap := p.jitter(base)
	return p.reserve(t, items, gap), gap
}

func deleteLimit(cfg Settings) int { return min(15, 2*max(1, cfg.WindowLimit)) }

func (p pacing) deleteAvailable(t int64, cfg Settings) (int, int64) {
	next := p.sharedNext(t)
	recent := p.Deletes
	for len(recent) > 0 && recent[0]+windowMS <= t {
		recent = recent[1:]
	}
	limit := deleteLimit(cfg)
	if len(recent) > 0 {
		next = max(next, recent[len(recent)-1]+deleteGapMS)
	}
	if len(recent) >= limit {
		next = max(next, recent[len(recent)-limit]+windowMS)
	}
	return max(0, limit-len(recent)), next
}

func (p pacing) planDelete(t int64, cfg Settings, items, backlog int, retry bool) (pacing, int64) {
	if t > max(p.LastFailure, p.Until)+30*minuteMS {
		p.Level = 0
	}
	left, _ := p.deleteAvailable(t, cfg)
	base := deleteGapMS + int64(max(0, items-1))*500
	p.Reason = "delete"
	if backlog >= 20 || left*3 <= deleteLimit(cfg) {
		base += base / 2
		p.Reason = "busy"
	}
	if p.Level > 0 || retry {
		base = max(base+base/2, backoffMS(max(1, p.Level)))
		p.Reason = "recovery"
	}
	gap := p.jitter(base)
	recent := make([]int64, 0, len(p.Deletes)+1)
	for _, at := range p.Deletes {
		if at+windowMS > t {
			recent = append(recent, at)
		}
	}
	p.Deletes = append(recent, t)
	p.Next = max(p.Next, t+gap)
	return p, gap
}

func (p pacing) finishDelete(t, gap int64) pacing {
	p.Deletes = append([]int64(nil), p.Deletes...)
	last := len(p.Deletes) - 1
	p.Deletes[last] = max(t, p.Deletes[last])
	p.Next = max(p.Next, t+gap)
	return p
}

func backoffMS(level int) int64 {
	return int64(45_000) << min(3, max(0, level-1))
}

// Apply feedback once per request, not once per attachment. The next
// successful batches gradually restore speed after a failure.
func (p *pacing) feedback(t int64, results []GroupResult, send bool) {
	var waitMS int64
	failed, limited, cancelled := false, false, false
	for _, r := range results {
		var wait Wait
		switch {
		case r.Err == nil:
		case errors.Is(r.Err, ErrAccountLimited):
			limited = true
		case errors.As(r.Err, &wait):
			waitMS = max(waitMS, int64(max(1, wait.Seconds))*1000)
		case errors.Is(r.Err, context.Canceled):
			cancelled = true
		default:
			failed = true
		}
	}
	switch {
	case limited || waitMS > 0:
		p.Held = p.Held || limited
		p.Until = max(p.Until, t+waitMS)
		p.Level = min(4, p.Level+2)
		p.Next = max(p.Next, p.Until+p.jitter(10_000))
	case send && failed:
		p.Level = min(4, p.Level+1)
	case send && !cancelled && t >= p.Until:
		p.Level = max(0, p.Level-1)
		return
	default:
		return
	}
	p.Reason = "backoff"
	p.LastFailure = t
	p.Next = max(p.Next, t+p.jitter(backoffMS(p.Level)))
	if send && failed && waitMS == 0 {
		p.Next += p.jitter(10_000)
	}
}

func (p pacing) reserve(t int64, items int, gapMS int64) pacing {
	recent := make([]int64, 0, len(p.Recent)+items)
	for _, at := range p.Recent {
		if at+windowMS > t {
			recent = append(recent, at)
		}
	}
	for range items {
		recent = append(recent, t)
	}
	p.Recent = recent
	p.Next = max(p.Next, t+gapMS)
	return p
}
func (p pacing) finish(t int64, items int, gapMS int64) pacing {
	// A long upload must not allow the next send immediately after the first.
	p.Recent = append([]int64(nil), p.Recent...)
	for i := max(0, len(p.Recent)-items); i < len(p.Recent); i++ {
		p.Recent[i] = max(t, p.Recent[i])
	}
	p.Next = max(p.Next, t+gapMS)
	return p
}
func (d *Drive) controlled(j Job) bool {
	if _, local := d.remote.(Local); local {
		return false
	}
	switch j.Kind {
	case "download", "rmdir":
		return false
	case "rename", "caption":
		return j.Item.Dir || j.Item.Description() != j.Old.Description()
	default:
		return true
	}
}
func (d *Drive) pacingStatus(t int64) Map {
	left, next := d.pace.available(t, d.cfg)
	reason := d.pace.Reason
	if next > d.pace.Next {
		reason = "window"
	}
	if next <= t {
		reason = ""
	}
	delLeft, delNext := d.pace.deleteAvailable(t, d.cfg)
	return Map{"DeleteRemaining": delLeft, "DeleteLimit": deleteLimit(d.cfg), "DeleteWait": (max(0, delNext-t) + 999) / 1000, "Reason": reason, "Held": d.pace.Held, "Remaining": left, "Wait": (max(0, next-t) + 999) / 1000, "ServerWait": (max(0, d.pace.Until-t) + 999) / 1000, "Sending": d.pacingActive}
}

type GroupItem struct {
	Node     Node
	Random   int64
	Progress Progress
}
type GroupResult struct {
	Node Node
	Err  error
}
type GroupRemote interface {
	UploadGroup(context.Context, []GroupItem) ([]GroupResult, error)
}

// Returned only when the server definitively rejected the media group.
var ErrGroupUnsupported = errors.New("此组文件无法合并，将按发送间隔逐一发送")

func (d *Drive) group(first Job, candidates []Job, limit int) []Job {
	group := []Job{first}
	if _, ok := d.remote.(GroupRemote); !ok || limit < 2 || first.Kind != "upload" || first.Solo || first.Item.Size <= 0 || first.Item.Size > 32<<20 {
		return group
	}
	if first.Watch == "" && first.Bundle == "" {
		return group
	}
	total := first.Item.Size
	for _, j := range candidates {
		if len(group) >= limit {
			break
		}
		if j.Kind != "upload" || j.Solo || j.Watch != first.Watch || j.Day != first.Day || j.Bundle != first.Bundle || j.Auto != first.Auto || j.Item.Parent != first.Item.Parent || kind(j.Item.Name) != kind(first.Item.Name) {
			continue
		}
		if j.Item.Size <= 0 || j.Item.Size > 32<<20 || total+j.Item.Size > 64<<20 {
			continue
		}
		if j.Item.Chat != first.Item.Chat {
			continue
		}
		group = append(group, j)
		total += j.Item.Size
	}
	return group
}
