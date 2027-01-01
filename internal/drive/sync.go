package drive

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"
)

type Watch struct {
	Batch, Caption                       string
	ID, Path, Name, Unit, Error, State   string
	Every, Remaining, Count, Total, Done int
	Last, Bytes                          int64
	LastJob                              int64 `json:",omitempty"`
	Mirror, Running, NeedsConfirmation   bool
}

func (w Watch) period() int { return w.Every * map[string]int{"m": 60, "h": 3600, "d": 86400}[w.Unit] }
func fileHash(ctx context.Context, path string) (string, error) {
	f, e := os.Open(path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	h := sha256.New()
	buf := make([]byte, 256*1024)
	for {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		n, e := f.Read(buf)
		h.Write(buf[:n])
		if e == io.EOF {
			break
		}
		if e != nil {
			return "", e
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// A stopped folder keeps its last settings and results for Properties. Its
// record is separate from active watches, including for older app versions.
type stoppedWatch Watch

func (d *Drive) saveWatch(input Watch, confirmed bool) (Map, error) {
	// Only accept editable fields. A scan may have finished while the editor
	// was open, so the most recent stats and errors belong to the drive.
	w, active := d.watches[input.ID]
	previous, stopped := d.stopped[input.ID]
	if !active && stopped {
		w = previous
	}
	w.ID, w.Name, w.Path = input.ID, input.Name, input.Path
	w.Every, w.Unit, w.Caption, w.Mirror = input.Every, input.Unit, input.Caption, input.Mirror
	if err := (Node{Caption: w.Caption, CaptionMode: "custom"}).checkCaption(); err != nil {
		return nil, err
	}
	var e error
	w.Path, e = filepath.EvalSymlinks(w.Path)
	if e != nil {
		return nil, e
	}
	if st, e := os.Stat(w.Path); e != nil || !st.IsDir() || !filepath.IsAbs(w.Path) || !validName(w.Name) || w.Every < 1 || w.Every > 60 || w.period() == 0 {
		return nil, errors.New("请检查路径、频道名和间隔")
	}
	for _, p := range append(d.otherWatches(w.ID), d.privateDir) {
		if overlap(w.Path, p) {
			return nil, errors.New("不能监视重叠目录或应用数据目录")
		}
	}
	if w.Mirror && !confirmed {
		return nil, errors.New("请确认允许同步删除")
	}
	var changes []any
	if w.ID == "" {
		if d.taken("", w.Name, "") {
			return nil, errors.New("已存在同名根目录")
		}
		w.ID = ID()
		n := Node{ID: w.ID, Name: w.Name, Local: w.Path, Dir: true, Sync: true, Time: now()}
		changes = append(changes, n, job("create", n))
	} else {
		n := d.nodes[w.ID]
		if !n.Sync || n.Parent != "" || n.Imported || d.busy(w.ID) {
			return nil, errors.New("目标无效或正在使用")
		}
		if old, ok := d.watches[w.ID]; ok && old.Path != w.Path || n.Local != "" && n.Local != w.Path {
			return nil, errors.New("不允许更改已绑定路径")
		}
		if n.Local == "" {
			n.Local = w.Path
			changes = append(changes, n)
		}
		if n.Name != w.Name {
			if d.taken("", w.Name, n.ID) {
				return nil, errors.New("同名目录")
			}
			j := job("rename", n)
			j.Old = n
			j.Item.Name = w.Name
			changes = append(changes, j)
		}
	}
	if stopped {
		changes = append(changes, remove{"stopped", w.ID})
	}
	if !w.Mirror && w.NeedsConfirmation {
		w.NeedsConfirmation, w.Error, w.State = false, "", "idle"
	}
	w.Remaining = w.period()
	if w.State == "" || w.State == "scanning" {
		w.State = "idle"
	}
	w.Running = false
	if err := d.commit(append(changes, w)...); err != nil {
		return nil, err
	}
	delete(d.mirrors, w.ID)
	return Map{"ID": w.ID}, nil
}

func (d *Drive) watchAction(op string, q Request) error {
	w, exists := d.watches[q.ID]
	if op == "cancelScan" {
		if c := d.scanning[q.ID]; c != nil {
			c()
		}
		return nil
	}
	if !exists {
		return errors.New("监视目录不存在")
	}
	if op != "unwatch" && d.nodes[w.ID].Chat == "" {
		return errors.New("请先修复频道绑定")
	}
	// A deliberate manual scan or stop supersedes only unsent automatic work.
	// On resume without a manual action the original paused queue is preserved.
	if d.scanning[w.ID] != nil {
		return errors.New("请等待当前扫描完成")
	}
	var changes []any
	for id := range d.index.held {
		j := d.jobs[id]
		if !d.conflicts(j, w.ID) {
			continue
		}
		if j.Watch != w.ID || !j.Auto || j.Status == "review" || j.Status == "running" || d.running[id] != nil {
			return errors.New("请等待当前任务完成或核对待确认任务")
		}
		j.Status = "cancelled"
		j.Error = "手动同步或停止监视已取消未提交的自动任务"
		changes = append(changes, j)
	}
	if len(changes) > 0 {
		w.State, w.Error = "paused", ""
	}
	if op == "unwatch" {
		if err := d.commit(append(changes, remove{"watch", w.ID}, stoppedWatch(w))...); err != nil {
			return err
		}
		delete(d.mirrors, w.ID)
		return nil
	}
	if len(changes) > 0 {
		if err := d.commit(append(changes, w)...); err != nil {
			return err
		}
	}
	var approval *mirrorPreview
	if q.Confirm || w.NeedsConfirmation {
		approval = &mirrorPreview{}
		if p := d.mirrors[w.ID]; q.Confirm && p != nil && q.Scope != "" && q.Scope == w.Batch && p.chat == d.nodes[w.ID].Chat {
			approval = p
		}
	}
	d.startScan(w, approval, false)
	return nil
}
func (d *Drive) otherWatches(except string) []string {
	var out []string
	for _, w := range d.watches {
		if w.ID != except {
			out = append(out, w.Path)
		}
	}
	return out
}
func overlap(a, b string) bool {
	for _, pair := range [][2]string{{a, b}, {b, a}} {
		if rel, e := filepath.Rel(pair[0], pair[1]); e == nil && (rel == "." || filepath.IsLocal(rel)) {
			return true
		}
	}
	return false
}
func (d *Drive) schedule() {
	if !d.cfg.Auto || !d.hidden || len(d.running) > 0 || d.pace.Held || d.pace.Until > time.Now().UnixMilli() {
		return
	}
	if len(d.index.pending) > 0 {
		return
	}
	for id, w := range d.watches {
		if w.NeedsConfirmation || d.busy(id) || d.nodes[id].Chat == "" {
			continue
		}
		w.Remaining--
		d.watches[id] = w
		if w.Remaining <= 0 {
			d.startScan(w, nil, true)
		}
	}
}
func (d *Drive) startScan(w Watch, approval *mirrorPreview, auto bool) {
	delete(d.mirrors, w.ID)
	chat := d.nodes[w.ID].Chat
	ctx, cancel := context.WithCancel(d.ctx)
	d.scanning[w.ID] = cancel
	w.State = "scanning"
	w.Remaining = w.period()
	w.Error = ""
	w.Total = 0
	w.Done = 0
	d.watches[w.ID] = w
	d.rev++
	old := map[string]Node{}
	for id, n := range d.nodes {
		if id != w.ID && d.under(id, w.ID) {
			parts := d.trail(id)
			var rel string
			for _, p := range parts[1:] {
				rel = filepath.Join(rel, p.Name)
			}
			old[rel] = n
		}
	}
	d.wg.Add(1)
	go func() {
		defer d.wg.Done()
		defer cancel()
		changes, uploads, e := plan(ctx, w, old, approval)
		d.mu.Lock()
		defer d.mu.Unlock()
		delete(d.scanning, w.ID)
		if ctx.Err() != nil || auto && (!d.hidden || !d.cfg.Auto) {
			e = context.Canceled
		}
		if e == nil && len(uploads) > 0 {
			e = d.quota(uploads, "")
		}
		w.Last = now()
		w.Batch = ID()
		w.State = "done"
		if e == nil {
			w.NeedsConfirmation = false
			for i, x := range changes {
				if j, ok := x.(Job); ok {
					if j.Kind == "upload" {
						j.Item.Chat = chat
					}
					j.Watch = w.ID
					j.Auto = auto
					j.Day = w.Batch
					changes[i] = j
					w.Total++
					w.State = "queued"
				}
			}
			e = d.commit(append(changes, w)...)
		}
		if e != nil {
			w.State = "failed"
			w.Error = e.Error()
			var preview *mirrorPreview
			if errors.As(e, &preview) {
				preview.chat = chat
				d.mirrors[w.ID] = preview
				w.NeedsConfirmation = true
			}
			if errors.Is(e, context.Canceled) {
				w.State = "paused"
			}
			d.persistWatch(w)
		}
	}()
}
func (d *Drive) finishWatch(id string) {
	w, ok := d.watches[id]
	if !ok {
		return
	}
	w.Done = 0
	w.Error = ""
	w.State = "done"
	for jobID := range d.index.batches[w.Batch] {
		j := d.jobs[jobID]
		if j.Watch != id || j.Day != w.Batch {
			continue
		}
		if j.Status == "done" {
			w.Done++
		} else if j.pending() {
			w.State = "queued"
		} else {
			w.Error = j.Error
			if w.Error == "" {
				w.Error = j.Status
			}
		}
	}
	if w.Error != "" {
		w.State = "failed"
	}
	d.persistWatch(w)
}

func (d *Drive) persistWatch(w Watch) {
	if err := d.commit(w); err != nil {
		log.Print("sync state commit failed")
		w.State = "failed"
		w.Error = "同步状态保存失败，请检查磁盘空间和写入权限"
		d.watches[w.ID] = w
		d.rev++
	}
}

// Only disappeared paths may be rename candidates. Never consume a still-live original.
func plan(ctx context.Context, w Watch, old map[string]Node, approval *mirrorPreview) ([]any, []Node, error) {
	st, err := os.Lstat(w.Path)
	if err != nil || !st.IsDir() {
		return nil, nil, errors.New("源目录未挂载或不可用")
	}
	list, e := collect(ctx, w.Path, true)
	if e != nil {
		return nil, nil, e
	}
	live := map[string]bool{}
	added := map[string]int{}
	gone := map[string][]Node{}
	dirs := map[string]string{".": w.ID}
	var changes []any
	var uploads []Node
	snapshots := map[string]Node{}
	for _, f := range list {
		live[f.rel] = true
		n, ok := old[f.rel]
		if ok && n.Dir != f.info.IsDir() {
			return nil, nil, errors.New("文件和目录类型冲突")
		}
		if f.info.IsDir() {
			if !ok {
				n = Node{ID: ID(), Dir: true, Name: f.info.Name(), Time: now(), Parent: dirs[filepath.Dir(f.rel)], Sync: true}
				changes = append(changes, n)
			}
			dirs[f.rel] = n.ID
			continue
		}
		if !ok {
			n = Node{ID: ID(), Parent: dirs[filepath.Dir(f.rel)], Name: f.info.Name(), Original: f.info.Name(), Sync: true}
		}
		n.Local = f.path
		n.Modified = f.info.ModTime().UnixNano()
		n.Size = f.info.Size()
		n.Hash, e = fileHash(ctx, f.path)
		if e != nil {
			return nil, nil, e
		}
		if !ok {
			added[n.Hash]++
		}
		snapshots[f.rel] = n
	}
	for path, n := range old {
		if !live[path] && !n.Dir {
			gone[n.Hash] = append(gone[n.Hash], n)
		}
	}
	matched := map[string]bool{}
	for path, n := range snapshots {
		prev, exists := old[path]
		if exists && prev.Hash == n.Hash {
			if prev != n {
				changes = append(changes, n)
			}
			continue
		}
		if options := gone[n.Hash]; w.Mirror && !exists && len(options) == 1 && added[n.Hash] == 1 {
			prev = options[0]
			matched[prev.ID] = true
			n.ID = prev.ID
			n.Chat = prev.Chat
			n.FileID = prev.FileID
			n.Msg = prev.Msg
			n.Time = prev.Time
			n.Original = prev.Original
			n.Caption, n.CaptionMode = prev.Caption, prev.CaptionMode
			if err := n.checkCaption(); err != nil {
				return nil, nil, err
			}
			if prev.Name == n.Name {
				changes = append(changes, n)
			} else {
				j := job("rename", n)
				j.Old = prev
				changes = append(changes, j)
			}
			continue
		}
		if n.CaptionMode == "" || n.CaptionMode == "template" {
			n.CaptionMode, n.Caption = "", ""
			if w.Caption != "" {
				n.CaptionMode, n.Caption = "template", w.Caption
			}
		}
		if err := n.checkCaption(); err != nil {
			return nil, nil, err
		}
		j := job("upload", n)
		j.Old = prev
		changes = append(changes, j)
		uploads = append(uploads, n)
	}
	if w.Mirror {
		removed := 0
		targets := map[string]Node{}
		for path, n := range old {
			if !live[path] && !matched[n.ID] {
				targets[path] = n
				if n.Dir {
					changes = append(changes, job("rmdir", n))
				} else {
					changes = append(changes, job("delete", n))
					removed++
				}
			}
		}
		if err := confirmMirror(w, st, targets, removed, len(snapshots), approval); err != nil {
			return nil, nil, err
		}
	}
	if ctx.Err() != nil {
		return nil, nil, ctx.Err()
	}
	again, e := os.Lstat(w.Path)
	if e != nil || !os.SameFile(st, again) {
		return nil, nil, errors.New("扫描期间源目录发生变化")
	}
	return changes, uploads, nil
}
func (d *Drive) blocked(j Job) (bool, error) {
	if j.Kind == "cleanup" {
		current, ok := d.nodes[j.Item.ID]
		if !ok || current.Dir || current.FileID == j.Item.FileID || current.Recalled || current.Imported || current.Chat == j.Item.Chat && current.Msg != 0 && current.Msg == j.Item.Msg {
			return false, errors.New("旧版本引用已变化，已停止清理")
		}
	}
	if j.Kind == "leave" || j.Kind == "delete" {
		if err := d.checkRemoval(j); err != nil {
			return false, err
		}
	}
	if j.Kind == "create" {
		return false, d.checkCreate(j)
	}
	if j.Kind == "avatar" {
		return false, d.checkAvatar(j)
	}
	if j.Kind == "upload" {
		return false, d.checkUpload(j)
	}
	if j.Kind != "rmdir" && (j.Kind != "delete" || j.Watch == "") {
		return false, nil
	}
	if j.Kind == "rmdir" {
		for jobID := range d.index.held {
			other := d.jobs[jobID]
			if other.Kind != "rmdir" && (d.under(other.Item.ID, j.Item.ID) || d.under(other.Item.Parent, j.Item.ID)) {
				if other.Status == "review" {
					return false, errors.New("有待核对的任务，保留目录")
				}
				return true, nil
			}
		}
	}
	for jobID := range d.index.batches[j.Day] {
		other := d.jobs[jobID]
		if other.ID == j.ID || other.Kind == "rmdir" {
			continue
		}
		if j.Watch != "" && other.Watch == j.Watch && other.Day == j.Day && other.Kind != "delete" {
			if other.holds() && other.Status != "review" {
				return true, nil
			}
			if other.Status != "done" {
				return false, errors.New("其他操作失败，暂缓删除")
			}
		}

	}
	if j.Kind == "delete" && j.Watch != "" {
		w, ok := d.watches[j.Watch]
		if !ok || !w.Mirror || j.Item.Local == "" {
			return false, errors.New("同步删除已停用")
		}
		if st, e := os.Lstat(w.Path); e != nil || !st.IsDir() {
			return false, errors.New("源目录不可用，停止删除")
		}
		if _, e := os.Lstat(j.Item.Local); !errors.Is(e, os.ErrNotExist) {
			return false, errors.New("源路径已恢复或不可读，请重新扫描")
		}
	}
	if j.Kind == "rmdir" {
		for _, n := range d.nodes {
			if !n.Dir && d.under(n.ID, j.Item.ID) {
				return false, errors.New("仍有文件，保留目录")
			}
		}
	}
	return false, nil
}
