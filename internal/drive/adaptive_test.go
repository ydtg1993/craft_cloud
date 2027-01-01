package drive

import (
	"errors"
	"testing"
)

func TestAdaptiveIntervals(t *testing.T) {
	cfg := Settings{WindowLimit: 15}
	t0 := int64(2_000_000_000_000)
	initial := pacing{Phase: 0.31}
	ordinary, gap := initial.plan(t0, cfg, 1, 1, false)
	busy, underLoad := initial.plan(t0, cfg, 1, 10, false)
	grouped, batch := initial.plan(t0, cfg, 5, 5, false)
	retry, retryGap := initial.plan(t0, cfg, 1, 1, true)
	if gap < 11_000 || gap > 13_000 || ordinary.Reason != "normal" {
		t.Fatal("normal", gap)
	}
	if underLoad <= gap || busy.Reason != "busy" || batch <= underLoad || grouped.Reason != "batch" || retryGap <= gap || retry.Reason != "recovery" {
		t.Fatal(gap, underLoad, batch, retryGap)
	}
	if ordinary.Phase == initial.Phase || initial.Next != 0 {
		t.Fatal("phase not advanced independently")
	}
	near := initial.reserve(t0, 10, 0)
	near, slow := near.plan(t0+minuteMS, cfg, 1, 1, false)
	if slow <= gap || near.Reason != "busy" {
		t.Fatal("nearly exhausted window should slow down")
	}
}

// Exercise a long queue without sleeping or sending real messages. Check the
// actual rolling windows independently of the implementation's counters.
func TestNoBurstInLongRuns(t *testing.T) {
	for _, limit := range []int{1, 3, 15, 60} {
		cfg := Settings{WindowLimit: limit}
		p := pacing{Phase: 0.345}
		var starts, finished []int64
		var counts []int
		now := int64(2_000_000_000_000)
		for i := range 1500 {
			_, next := p.available(now, cfg)
			now = max(now, next)
			left, next := p.available(now, cfg)
			if left < 1 || now < next {
				t.Fatalf("not dispatchable at %d", i)
			}
			count := min(left, 1+(i%10))
			if i%4 != 0 {
				count = 1
			}
			if i > 0 && now-finished[i-1] < minGapMS {
				t.Fatal("gap shorter than minimum")
			}
			if i > 1 && now-starts[i-2] < minuteMS {
				t.Fatalf("burst at %d", i)
			}
			used := count
			for k := i - 1; k >= 0 && now-finished[k] < windowMS; k-- {
				used += counts[k]
			}
			if used > limit {
				t.Fatalf("window %d > %d", used, limit)
			}
			starts = append(starts, now)
			counts = append(counts, count)
			var gap int64
			p, gap = p.plan(now, cfg, count, 1+i%16, false)
			if i%13 == 0 {
				now += 8 * minuteMS
			}
			p = p.finish(now, count, gap)
			finished = append(finished, now)
			if i%31 == 0 {
				p.feedback(now, []GroupResult{{Err: Wait{Seconds: 180}}}, true)
			} else {
				p.feedback(now, []GroupResult{{}}, true)
			}
		}
	}
}

func TestFeedbackAndRecovery(t *testing.T) {
	now := int64(2_000_000_000_000)
	p := pacing{Phase: 0.21}
	failure := GroupResult{Err: errors.New("connection lost")}
	var last int64
	for i := range 4 {
		p.feedback(now, []GroupResult{failure, failure, failure}, true)
		if p.Level != i+1 || p.Next-now <= last {
			t.Fatal("backoff must increase once per batch", p)
		}
		last = p.Next - now
		now = p.Next
	}
	p.feedback(now, []GroupResult{{Err: Wait{Seconds: 900}}}, true)
	if p.Next <= now+900_000 || p.Until < now+900_000 {
		t.Fatal("server wait shortened")
	}
	for i := range 4 {
		now = p.Next
		var gap int64
		p, gap = p.plan(now, Settings{WindowLimit: 15}, 1, 1, false)
		if p.Reason != "recovery" || gap < 45_000 {
			t.Fatal("abrupt return to full rate")
		}
		p = p.finish(now, 1, gap)
		p.feedback(now, []GroupResult{{}}, true)
		if p.Level != 3-i {
			t.Fatal("success did not lower the penalty")
		}
	}
	p, gap := p.plan(p.Next, Settings{WindowLimit: 15}, 1, 1, false)
	if p.Reason != "normal" || gap > 13_000 {
		t.Fatal("failed to recover")
	}
}

func TestAllWritesPaced(t *testing.T) {
	d, f := fixture(t, 1)
	for _, kind := range []string{"upload", "delete", "create", "rename", "caption", "cleanup"} {
		j := job(kind, Node{Name: "new"})
		j.Old = Node{Name: "old"}
		if !d.controlled(j) {
			t.Fatal("unchecked write", kind)
		}
	}
	for _, kind := range []string{"download", "rmdir"} {
		if d.controlled(job(kind, Node{})) {
			t.Fatal("local housekeeping or download blocked", kind)
		}
	}
	f.err = errors.New("offline")
	step(d)
	if d.pace.Level != 1 || d.pace.Reason != "backoff" {
		t.Fatal(d.pace)
	}
	for _, j := range d.jobs {
		if j.Status != "waiting" || j.After*1000 < d.pace.Next {
			t.Fatal("retry bypasses account cooldown")
		}
	}
	reopened, e := Open(d.path, nil)
	check(t, e)
	defer reopened.Close()
	if reopened.pace.Level != 1 || reopened.pace.Phase != d.pace.Phase || reopened.pace.Next != d.pace.Next {
		t.Fatal("restart lost adaptive state")
	}
}
func TestSettingsSaveKeepsHeaderTheme(t *testing.T) {
	d := localDrive(t)
	stale := d.Prefs()
	current := stale
	current.Theme = "dark"
	current.Auto = true
	current.View = "list"
	must(t, d, "prefs", Request{Settings: current})
	stale.WindowLimit = 12
	must(t, d, "prefs", Request{Settings: stale, Mode: "settings"})
	saved := d.Prefs()
	if saved.Theme != "dark" || !saved.Auto || saved.View != "list" || saved.WindowLimit != 12 {
		t.Fatal(saved)
	}
}

func TestUploadAndDeleteMinimumIntervals(t *testing.T) {
	cfg := Settings{WindowLimit: 15}
	const now int64 = 2_000_000_000_000
	// Even without a saved jitter deadline, recent completions enforce the minima.
	if _, next := (pacing{Recent: []int64{now}}).available(now, cfg); next != now+10_000 {
		t.Fatal("upload floor", next-now)
	}
	if _, next := (pacing{Deletes: []int64{now}}).deleteAvailable(now, cfg); next != now+3_000 {
		t.Fatal("delete floor", next-now)
	}
	for _, phase := range []float64{0, 0.1, 0.5, 0.87, 1} {
		p := pacing{Phase: phase}
		_, upload := p.plan(now, cfg, 1, 1, false)
		_, deletion := p.planDelete(now, cfg, 1, 1, false)
		_, metadata := p.planMetadata(now, cfg, 1, false)
		_, batch := p.plan(now, cfg, 5, 5, false)
		_, strict := p.plan(now, Settings{WindowLimit: 10}, 1, 1, false)
		if upload < 11_000 || upload > 13_000 || deletion < 3_300 || deletion > 3_900 {
			t.Fatal("incorrect single-item jitter", upload, deletion)
		}
		if metadata < 22_000 || batch < 110_000 || strict < 33_000 {
			t.Fatal("unrelated budgets weakened", metadata, batch, strict)
		}
	}
}
