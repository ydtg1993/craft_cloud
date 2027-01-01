package drive

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"time"
)

type channelAvatarSetter interface {
	SetChannelAvatar(context.Context, string) error
}

func (d *Drive) checkAvatar(j Job) error {
	n := d.nodes[j.Item.ID]
	if !n.Dir || n.Parent != "" || n.Chat == "" || n.Chat == "me" || n.Chat != j.Item.Chat ||
		n.ReadOnly || n.Linked != "" || n.Imported || n.Recalled {
		return errors.New("频道已变化或受保护，无法设置头像")
	}
	return nil
}

type Job struct {
	QuotaWait                                 bool `json:",omitempty"`
	Bundle                                    string
	Solo                                      bool
	GroupCount                                int
	Archived                                  bool
	LegacySize                                string
	ID, Kind, Status, Error, Path, Watch, Day string
	Item                                      Node
	Old                                       Node
	Time, After                               int64
	Random                                    int64 `json:",string"`
	Progress, Attempts                        int
	Auto                                      bool
}
type Uncertain struct{ Err error }

func (u Uncertain) Error() string { return u.Err.Error() }

type Wait struct{ Seconds int }

func (w Wait) Error() string { return fmt.Sprintf("Telegram 要求等待 %d 秒", w.Seconds) }
func job(kind string, n Node) Job {
	var b [8]byte
	rand.Read(b[:])
	return Job{ID: ID(), Kind: kind, Item: n, Random: int64(binary.LittleEndian.Uint64(b[:])), Status: "queued", Time: time.Now().UnixMilli()}
}
func (j Job) pending() bool {
	return j.Status == "queued" || j.Status == "running" || j.Status == "waiting"
}
func (j Job) holds() bool { return j.pending() || j.Status == "review" || j.Status == "paused" }
func (d *Drive) checkUpload(j Job) error {
	if j.Item.Chat == "" {
		return errors.New("无法确认原上传频道，请重新选择文件")
	}
	if err := d.checkFileSize(j.Item); err != nil {
		return err
	}
	if j.Old.ID != "" && d.nodes[j.Old.ID] != j.Old {
		return errors.New("旧版本已变化，请重新操作")
	}
	_, err := d.uploadChat(j.Item.Parent, j.Watch, j.Item.Chat)
	return err
}

// An initial sync root already exists without a chat. A normal new
// channel has no node until its creation receipt. Repairs require the exact old root.
func (d *Drive) checkCreate(j Job) error {
	n := j.Item
	current, exists := d.nodes[n.ID]
	if !n.Dir || n.Parent != "" || n.ID == "" || n.ID == "me" || n.Chat != "" || n.Imported || n.Linked != "" || d.taken("", n.Name, n.ID) {
		return errors.New("频道目标无效或名称已被占用")
	}
	if j.Old.ID != "" {
		if j.Old.ID != n.ID || !exists || current != j.Old {
			return errors.New("频道绑定已变化，请重新操作")
		}
	} else if n.Sync {
		if !exists || current != n {
			return errors.New("同步目录已变化，请重新操作")
		}
	} else if exists {
		return errors.New("频道已存在")
	}
	if d.busyExcept(n.ID, j.ID) {
		return errors.New("频道正在使用或已有修复任务")
	}
	return nil
}

func (d *Drive) jobAction(q Request) error {
	j, ok := d.jobs[q.ID]
	if !ok {
		return errors.New("找不到任务")
	}
	if j.Archived {
		return errors.New("旧任务仅供查看")
	}
	switch q.Mode {
	case "pauseSelection", "resumeSelection", "cancelSelection":
		return d.changeRemovalSelection(j, q.Mode)
	case "cancel", "pause":
		if !j.holds() || j.Status == "review" && q.Mode == "pause" {
			return errors.New("当前状态无法暂停")
		}
		if c := d.running[j.ID]; c != nil {
			if j.Kind != "download" && j.Kind != "upload" {
				return errors.New("远端操作已提交")
			}
			c()
		}
		j.Status = "cancelled"
		if q.Mode == "pause" {
			j.Status = "paused"
		}
	case "retry":
		if j.Status == "review" && !q.Confirm {
			return errors.New("请先核对远端结果")
		}
		if (j.Kind == "delete" || j.Kind == "leave" || j.Kind == "rmdir") && j.Status != "paused" {
			return errors.New("请重新选择项目并确认删除")
		}
		if j.Watch != "" && j.Kind != "cleanup" && !j.holds() {
			return errors.New("请重新扫描，以当前目录状态为准")
		}
		if j.pending() || j.Status == "done" || d.running[j.ID] != nil {
			return errors.New("任务尚未停止或已经完成")
		}
		if j.Watch != "" && j.Kind != "cleanup" {
			if _, ok := d.watches[j.Watch]; !ok {
				return errors.New("监视已停止")
			}
		}
		if j.Kind == "create" {
			if err := d.checkCreate(j); err != nil {
				return err
			}
		}
		if j.Kind == "avatar" {
			if err := d.checkAvatar(j); err != nil {
				return err
			}
		}
		if j.Kind == "download" && d.nodes[j.Item.ID] != j.Item {
			return errors.New("文件已变化，请重新下载")
		}
		if j.Kind == "upload" || j.Kind == "create" || j.Kind == "rename" {
			if d.taken(j.Item.Parent, j.Item.Name, j.Item.ID) {
				return errors.New("目标已被占用")
			}
			if n := d.child(j.Item.Parent, j.Item.Name); n.ID != "" && n.ID != j.Old.ID && n.ID != j.Item.ID {
				return errors.New("目标已存在")
			}
			if j.Item.Parent != "" && d.nodes[j.Item.Parent].ID == "" {
				return errors.New("目录已删除")
			}
		}
		if j.Kind != "cleanup" && j.Kind != "upload" && j.Kind != "create" && d.nodes[j.Item.ID].ID == "" {
			return errors.New("文件已不存在")
		}
		if j.Old.ID != "" && d.nodes[j.Old.ID] != j.Old {
			return errors.New("旧版本已变化，请重新操作")
		}
		if j.Kind == "upload" {
			if err := d.checkUpload(j); err != nil {
				return err
			}
			if err := d.quota([]Node{j.Item}, j.ID); err != nil {
				return err
			}
		}
		j.Status = "queued"
		j.Attempts = 0
		j.QuotaWait = false
		j.After = 0
		j.Error = ""
	default:
		return errors.New("未知操作")
	}
	if err := d.commit(j); err != nil {
		return err
	}
	d.finishWatch(j.Watch)
	return nil
}
func (d *Drive) quota(nodes []Node, exclude string) error {
	size, count, err := d.used()
	if err != nil {
		return err
	}
	for jobID := range d.index.held {
		j := d.jobs[jobID]
		if j.ID != exclude && j.Kind == "upload" && j.holds() {
			count++
			size += j.Item.Size
		}
	}
	for _, n := range nodes {
		if n.Size > int64(d.cfg.SingleGB*(1<<30)) {
			return fmt.Errorf("单文件超过限制 · %s", n.Name)
		}
		count++
		size += n.Size
	}
	if d.cfg.Limit && (count > d.cfg.DailyFiles || size > int64(d.cfg.DailyGB*(1<<30))) {
		return errors.New("已达到当日上传限额（含队列预留）")
	}
	return nil
}
func (d *Drive) loop() {
	defer d.wg.Done()
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	last := time.Now()
	for {
		select {
		case <-d.ctx.Done():
			return
		case t := <-tick.C:
			d.mu.Lock()
			if t.Sub(last) >= time.Second {
				d.schedule()
				last = t
			}
			d.dispatch()
			d.mu.Unlock()
		}
	}
}
func (d *Drive) dispatch() {
	t := time.Now().UnixMilli()
	if d.pace.Until > t || d.ctx.Err() != nil || d.workers >= d.cfg.Concurrency {
		return
	}
	left, next := d.pace.available(t, d.cfg)
	deleteLeft, deleteNext := d.pace.deleteAvailable(t, d.cfg)
	blocked := d.pacingActive || next > t || left == 0
	deleteBlocked := d.pacingActive || deleteNext > t || deleteLeft == 0
	todo := []Job{}
	backlog := 0
	for jobID := range d.index.held {
		j := d.jobs[jobID]
		if !j.pending() || d.controlled(j) && ((!j.messageDelete() && blocked) || (j.messageDelete() && deleteBlocked)) {
			continue
		}
		if d.pace.Held && j.Kind != "download" && j.Kind != "rmdir" {
			continue
		}
		if j.Auto && (!d.hidden || !d.cfg.Auto) {
			continue
		}
		if (j.Status != "queued" && j.Status != "waiting") || j.After > t/1000 || d.running[j.ID] != nil {
			continue
		}
		if d.controlled(j) {
			backlog++
		}
		todo = append(todo, j)
	}
	sort.Slice(todo, func(i, k int) bool {
		if todo[i].Time != todo[k].Time {
			return todo[i].Time < todo[k].Time
		}
		if todo[i].Item.Name != todo[k].Item.Name {
			return todo[i].Item.Name < todo[k].Item.Name
		}
		return todo[i].ID < todo[k].ID
	})
	var budget *allowance
	for idx, j := range todo {
		if d.workers >= d.cfg.Concurrency {
			break
		}
		if d.running[j.ID] != nil {
			continue
		}
		paced := d.controlled(j)
		if paced && d.pacingActive {
			continue
		}
		if wait, e := d.blocked(j); wait {
			continue
		} else if e != nil {
			j.Status, j.Error = "failed", e.Error()
			d.commit(j)
			d.finishWatch(j.Watch)
			continue
		}
		var group []Job
		if j.messageDelete() {
			group = d.deleteGroup(j, todo[idx+1:])
		} else {
			group = d.group(j, todo[idx+1:], min(left, d.cfg.BatchSize, 10))
		}
		if j.Kind == "upload" {
			if budget == nil {
				a, err := d.dispatchAllowance()
				if err != nil {
					log.Print("cannot verify daily usage")
					return
				}
				budget = &a
			}
			if !budget.take(j.Item) {
				if err := d.waitForQuota(j, t); err != nil {
					log.Print("cannot persist daily wait")
					return
				}
				continue
			}
			accepted := group[:1]
			for _, candidate := range group[1:] {
				if d.checkUpload(candidate) == nil && budget.take(candidate.Item) {
					accepted = append(accepted, candidate)
				}
			}
			group = accepted
		}
		gap := int64(0)
		var changes []any
		if paced {
			retry := false
			for _, entry := range group {
				if entry.Attempts > 0 || entry.Solo {
					retry = true
					break
				}
			}
			var reservation pacing
			switch {
			case j.messageDelete():
				reservation, gap = d.pace.planDelete(t, d.cfg, len(group), backlog, retry)
			case j.Kind == "upload":
				reservation, gap = d.pace.plan(t, d.cfg, len(group), backlog, retry)
			default:
				reservation, gap = d.pace.planMetadata(t, d.cfg, backlog, retry)
			}
			changes = append(changes, reservation)
		}
		for i := range group {
			entry := &group[i]
			entry.Status = "running"
			entry.QuotaWait = false
			entry.Error = ""
			entry.After = 0
			entry.Attempts++
			entry.GroupCount = len(group)
			changes = append(changes, *entry)
		}
		if err := d.commit(changes...); err != nil {
			log.Print("queue commit failed")
			return
		}
		ctx, cancel := context.WithCancel(d.ctx)
		for _, entry := range group {
			d.running[entry.ID] = cancel
		}
		if paced {
			d.pacingActive = true
		}
		d.workers++
		d.wg.Add(1)
		go func() {
			defer d.wg.Done()
			defer cancel()
			d.execute(ctx, group, gap)
		}()
	}
}
func (d *Drive) report(j Job) Progress {
	return func(done, total int64) {
		if total > 0 {
			d.mu.Lock()
			d.progress[j.ID] = min(99, int(done*100/total))
			d.mu.Unlock()
		}
	}
}

// Synced files may be edited for the entire duration of a transfer. Only
// publish bytes from a private copy that matched the original scan digest.
func (d *Drive) prepareSource(ctx context.Context, n Node) (string, error) {
	st, err := os.Lstat(n.Local)
	if err != nil {
		return "", err
	}
	if !st.Mode().IsRegular() || st.Size() != n.Size || st.ModTime().UnixNano() != n.Modified {
		return "", errors.New("源文件已变化，请重新选择")
	}
	if n.Hash == "" {
		if n.Sync {
			return "", errors.New("缺少同步文件校验信息，请重新扫描")
		}
		return n.Local, ctx.Err()
	}
	path := filepath.Join(d.path, "outgoing", ID()+".part")
	if err = copyVerified(ctx, n.Local, path, nil, n.Hash); err != nil {
		return "", err
	}
	return path, nil
}

func (d *Drive) sendPrepared(ctx context.Context, j Job, path string) GroupResult {
	n, err := d.remote.Upload(ctx, j.Item, path, j.Random, d.report(j))
	n.Local = j.Item.Local
	return GroupResult{n, err}
}
func (d *Drive) runOne(ctx context.Context, j Job) GroupResult {
	n := j.Item
	var err error
	switch j.Kind {
	case "create":
		n.Chat, err = d.remote.Create(ctx, n.Name)
	case "avatar":
		if setter, ok := d.remote.(channelAvatarSetter); ok {
			err = setter.SetChannelAvatar(ctx, n.Chat)
		} else {
			err = errors.New("当前存储不支持设置频道头像")
		}
	case "upload":
		path, e := d.prepareSource(ctx, n)
		if e != nil {
			return GroupResult{n, e}
		}
		if path != n.Local {
			defer os.Remove(path)
		}
		return d.sendPrepared(ctx, j, path)
	case "download":
		err = d.downloadTo(ctx, n, j.Path, d.report(j))
	case "leave":
		if remote, ok := d.remote.(channelLeaver); ok {
			err = remote.LeaveChannel(ctx, n.Chat)
		} else {
			err = errors.New("当前存储不支持退出频道")
		}
	case "delete", "cleanup":
		err = d.remote.Delete(ctx, n)
	case "rename", "caption":
		if n.Dir || n.Description() != j.Old.Description() {
			err = d.remote.Rename(ctx, j.Old, n.Description())
		}
	}
	return GroupResult{n, err}
}
func (d *Drive) runGroup(ctx context.Context, jobs []Job) []GroupResult {
	if len(jobs) == 1 {
		return []GroupResult{d.runOne(ctx, jobs[0])}
	}
	out := make([]GroupResult, len(jobs))
	if jobs[0].messageDelete() {
		nodes := make([]Node, len(jobs))
		for i, j := range jobs {
			nodes[i] = j.Item
		}
		err := d.remote.(deleteGrouper).DeleteGroup(ctx, nodes)
		for i, n := range nodes {
			out[i] = GroupResult{n, err}
		}
		return out
	}
	var input []GroupItem
	var indexes []int
	for i, j := range jobs {
		path, err := d.prepareSource(ctx, j.Item)
		if err != nil {
			out[i] = GroupResult{j.Item, err}
			continue
		}
		item := j.Item
		if path != item.Local {
			defer os.Remove(path)
			item.Local = path
		}
		input = append(input, GroupItem{item, j.Random, d.report(j)})
		indexes = append(indexes, i)
	}
	if len(input) == 0 {
		return out
	}
	if len(input) == 1 {
		idx := indexes[0]
		out[idx] = d.sendPrepared(ctx, jobs[idx], input[0].Node.Local)
		return out
	}
	result, err := d.remote.(GroupRemote).UploadGroup(ctx, input)
	for pos, i := range indexes {
		switch {
		case err != nil:
			out[i] = GroupResult{jobs[i].Item, err}
		case pos >= len(result) || result[pos].Node.ID != jobs[i].Item.ID:
			out[i] = GroupResult{jobs[i].Item, Uncertain{Err: errors.New("分组回执缺失，请核对远端")}}
		default:
			out[i] = result[pos]
			out[i].Node.Local = jobs[i].Item.Local
		}
	}
	return out
}
func (d *Drive) execute(ctx context.Context, jobs []Job, gap int64) {
	results := d.runGroup(ctx, jobs)
	d.mu.Lock()
	defer d.mu.Unlock()
	d.workers--
	t := time.Now().UnixMilli()
	p := d.pace
	if gap > 0 {
		d.pacingActive = false
		if jobs[0].messageDelete() {
			p = p.finishDelete(t, gap)
		} else {
			p = p.finish(t, len(jobs), gap)
		}
	}
	p.feedback(t, results, gap > 0)
	if gap > 0 || p.Until != d.pace.Until || p.Held != d.pace.Held || p.Next != d.pace.Next {
		// Retain the in-memory guard even if the disk is full.
		if e := d.commit(p); e != nil {
			d.pace = p
			log.Print("pacing state could not be persisted")
		}
	}
	if len(jobs) > 1 && jobs[0].messageDelete() && results[0].Err == nil {
		d.completeDeletes(jobs)
		return
	}
	for i, j := range jobs {
		delete(d.running, j.ID)
		delete(d.progress, j.ID)
		d.complete(j, results[i].Node, results[i].Err)
	}
}
func (d *Drive) complete(j Job, n Node, err error) {
	current := d.jobs[j.ID]
	if err != nil {
		var uncertain Uncertain
		var wait Wait
		j.Error = err.Error()
		j.Status = "failed"
		switch {
		case errors.Is(err, ErrAccountLimited):
			j.Status = "failed"
		case errors.As(err, &uncertain):
			j.Status = "review"
			if j.Kind == "leave" || j.Kind == "delete" {
				j.Error = "未确认远端结果，请先核对，再取消待核对任务并重新选择。"
			}
		case current.Status == "paused" || current.Status == "cancelled":
			j.Status = current.Status
			j.Error = ""
		case d.ctx.Err() != nil:
			j.Status = "queued"
		case errors.Is(err, context.Canceled) && j.GroupCount > 1:
			// Pausing one member aborts staging only. Untouched siblings remain queued.
			j.Status = "queued"
			j.Error = ""
			j.Attempts--
		case errors.Is(err, ErrGroupUnsupported):
			j.Status = "queued"
			j.Solo = true
			j.Attempts--
		case errors.As(err, &wait):
			j.Status = "waiting"
			j.After = (d.pace.Until + 999) / 1000
		case j.Attempts <= d.cfg.Retry && (j.Kind == "download" || j.Kind == "upload" || j.Kind == "cleanup" || j.Kind == "avatar"):
			j.Status = "waiting"
			j.After = now() + int64(1<<min(j.Attempts, 7))
		}
		if j.Status == "waiting" && d.controlled(j) {
			_, next := d.pace.available(time.Now().UnixMilli(), d.cfg)
			if j.messageDelete() {
				_, next = d.pace.deleteAvailable(time.Now().UnixMilli(), d.cfg)
			}
			j.After = max(j.After, (next+999)/1000)
		}
		if e := d.commit(j); e != nil {
			log.Print("queue error could not be persisted")
		}
		d.finishWatch(j.Watch)
		return
	}
	j.Progress = 100
	j.Status = "done"
	j.Item = n
	changes := []any{j}
	var cache []Node
	switch j.Kind {
	case "upload":
		n.Time = now()
		changes = append(changes, n, usage{j.ID, date(n.Time), n.Size})
		if j.Old.FileID != "" && j.Old.FileID != n.FileID {
			cleanup := job("cleanup", j.Old)
			cleanup.Auto = j.Auto
			// The old Telegram message is still visible until the paced
			// cleanup succeeds. Include it in the same sync batch.
			if w, ok := d.watches[j.Watch]; ok && w.Batch == j.Day {
				cleanup.Watch, cleanup.Day = j.Watch, j.Day
				w.Total++
				changes = append(changes, w)
			}
			changes = append(changes, cleanup)
		}
	case "create", "rename", "caption":
		changes = append(changes, n)
		// Commit the new binding and its paced photo task together. Retrying
		// the photo must never repeat the channel creation RPC.
		if _, ok := d.remote.(channelAvatarSetter); ok && j.Kind == "create" {
			avatar := job("avatar", n)
			avatar.Auto = j.Auto
			changes = append(changes, avatar)
		}
		if w, ok := d.watches[n.ID]; ok {
			w.Name = n.Name
			changes = append(changes, w)
		}
	case "delete", "rmdir", "leave":
		if !n.Dir {
			changes = append(changes, remove{"node", n.ID})
			break
		}
		for id, child := range d.nodes {
			if d.under(id, n.ID) {
				changes = append(changes, remove{"node", id})
				if !child.Dir {
					cache = append(cache, child)
				}
			}
		}
		if _, ok := d.watches[n.ID]; ok {
			changes = append(changes, remove{"watch", n.ID})
		}
		if _, ok := d.stopped[n.ID]; ok {
			changes = append(changes, remove{"stopped", n.ID})
		}
	case "download":
		d.downloaded += n.Size
	}
	if e := d.commit(changes...); e != nil {
		j.Status = "review"
		j.Error = "远端已完成，本地提交失败"
		d.commit(j)
		return
	}
	if j.Kind == "upload" {
		select {
		case d.media <- n.ID:
		default:
		}
	}
	if j.Kind == "leave" {
		delete(d.catalog, n.Chat)
	}
	for _, child := range cache {
		d.clearMedia(child)
	}
	if j.messageDelete() {
		d.clearMedia(n)
	}
	d.finishWatch(j.Watch)
}
func (d *Drive) downloadTo(ctx context.Context, n Node, path string, progress Progress) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	if _, e := os.Lstat(path); !errors.Is(e, os.ErrNotExist) {
		return errors.New("目标文件已存在，未覆盖")
	}
	tmp := path + "." + ID() + ".part"
	defer os.Remove(tmp)
	if err := d.remote.Download(ctx, n, tmp, progress); err != nil {
		return err
	}
	if s, e := os.Stat(tmp); e != nil || s.Size() != n.Size {
		return errors.New("文件长度校验失败")
	}
	if n.Hash != "" {
		hash, e := fileHash(ctx, tmp)
		if e != nil || hash != n.Hash {
			return errors.New("文件内容校验失败")
		}
	}
	if e := ctx.Err(); e != nil {
		return e
	}
	// An exclusive link publishes the completed file without overwriting a concurrent download.
	if e := os.Link(tmp, path); e != nil {
		return copyFile(ctx, tmp, path, nil)
	}
	return nil
}
