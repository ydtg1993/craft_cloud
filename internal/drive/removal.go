package drive

import (
	"context"
	"errors"
)

// Leaving a channel is a membership operation. Never send its contents to
// Delete, including on a failed or unsupported leave.
type channelLeaver interface {
	LeaveChannel(context.Context, string) error
}

type deleteGrouper interface {
	DeleteGroup(context.Context, []Node) error
}

func (j Job) messageDelete() bool {
	return !j.Item.Dir && (j.Kind == "delete" || j.Kind == "cleanup")
}

func (d *Drive) selectedAncestor(id string, selected map[string]bool) bool {
	for i := 0; id != "" && i < len(d.nodes); i++ {
		if selected[id] {
			return true
		}
		id = d.nodes[id].Parent
	}
	return false
}

func (d *Drive) removing(id string) bool {
	for jobID := range d.index.held {
		j := d.jobs[jobID]
		if !j.holds() || (j.Kind != "delete" && j.Kind != "rmdir" && j.Kind != "leave") {
			continue
		}
		if d.under(id, j.Item.ID) || d.under(j.Item.ID, id) {
			return true
		}
	}
	return false
}

func (d *Drive) queueRemoval(op string, q Request) error {
	if !q.Confirm {
		return errors.New("请先确认操作")
	}
	if len(q.IDs) == 0 {
		q.IDs = []string{q.ID}
	}
	_, local := d.remote.(Local)
	if local && op != "delete" {
		return errors.New("本地目录没有关联频道")
	}
	roots := d.nodes[q.IDs[0]].Parent == ""
	if !roots && op != "delete" {
		return errors.New("请选择顶层频道")
	}
	selected := make(map[string]bool, len(q.IDs))
	for _, id := range q.IDs {
		if selected[id] {
			continue
		}
		n, ok := d.nodes[id]
		if !ok || id == "me" || n.Imported || n.Recalled || d.busy(id) {
			return errors.New("项目受保护、不存在或正在使用")
		}
		if (n.Parent == "") != roots {
			return errors.New("频道和频道内的文件请分开操作")
		}
		if roots {
			if !n.Dir || n.Chat == "" || n.Chat == "me" || (q.Targets != nil && q.Targets[id] != n.Chat) {
				return errors.New("频道绑定已变化，请重新选择")
			}
			if _, ok := d.watches[id]; ok {
				return errors.New("请先停止监视")
			}
			if local && q.Text != n.Name {
				return errors.New("须输入目录名称")
			}
			if !local && op != "unlink" {
				if n.Linked != "" && (op != "leave" || n.Linked != "channel") {
					return errors.New("请选择频道并确认退出")
				}
				if _, ok := d.remote.(channelLeaver); !ok {
					return errors.New("当前存储不支持退出频道")
				}
			}
		} else {
			root := d.root(id)
			if root.Sync || root.ReadOnly || root.Imported || n.Linked != "" {
				return errors.New("目录受保护，请在源目录中操作")
			}
		}
		selected[id] = true
	}
	if op == "delete" || q.Scope != "" {
		if err := d.verifySelection(selected, q.Scope); err != nil {
			return err
		}
	}
	var changes []any
	var cache []Node
	bundle := ID()
	add := func(kind string, n Node) {
		j := job(kind, n)
		j.Bundle = bundle
		changes = append(changes, j)
	}
	if roots {
		for id := range selected {
			switch {
			case op == "unlink":
				if _, ok := d.stopped[id]; ok {
					changes = append(changes, remove{"stopped", id})
				}
			case local:
				add("delete", d.nodes[id])
			default:
				add("leave", d.nodes[id])
			}
		}
	} else {
		// Removing an ancestor already includes selected descendants.
		for id := range selected {
			n := d.nodes[id]
			if n.Dir && !d.selectedAncestor(n.Parent, selected) {
				add("rmdir", n)
			}
		}
	}
	for _, n := range d.nodes {
		if !d.selectedAncestor(n.ID, selected) {
			continue
		}
		if d.scanning["preview:"+n.ID] != nil {
			return errors.New("请先关闭文件预览")
		}
		if op == "unlink" {
			changes = append(changes, remove{"node", n.ID})
			if !n.Dir {
				cache = append(cache, n)
			}
		} else if !roots {
			if n.Imported || n.Recalled || n.Linked != "" || n.ReadOnly || n.Sync {
				return errors.New("包含受保护的内容，无法递归删除")
			}
			if !n.Dir {
				add("delete", n)
			}
		}
	}
	if err := d.commit(changes...); err != nil {
		return err
	}
	d.previewRemoval = removalPreview{}
	for _, n := range cache {
		d.clearMedia(n)
	}
	return nil
}

func (d *Drive) checkRemoval(j Job) error {
	n := j.Item
	current, exists := d.nodes[n.ID]
	if !exists || n.ID == "me" || n.Imported || n.Recalled || current.Imported || current.Recalled ||
		current.Parent != n.Parent || current.Dir != n.Dir || current.Chat != n.Chat ||
		current.Msg != n.Msg || current.FileID != n.FileID {
		return errors.New("删除目标已变化，请重新选择")
	}
	if j.Kind == "leave" {
		if !n.Dir || n.Parent != "" || n.Chat == "" || n.Chat == "me" || (current.Linked != "" && current.Linked != "channel") {
			return errors.New("频道绑定无效")
		}
		if _, ok := d.watches[n.ID]; ok {
			return errors.New("请先停止监视")
		}
	} else if n.Dir {
		if _, local := d.remote.(Local); !local || n.Parent != "" {
			return errors.New("不能删除 Telegram 频道，请重新选择退出频道")
		}
	} else if n.Parent == "" || current.Linked != "" || d.root(n.ID).ReadOnly {
		return errors.New("删除目标受保护")
	}
	return nil
}

// Validate each candidate independently, including sync deletion guardrails.
// Separate user confirmations, sync batches and channel peers never mix.
func (d *Drive) deleteGroup(first Job, candidates []Job) []Job {
	group := []Job{first}
	if _, ok := d.remote.(deleteGrouper); !ok || first.Item.Chat == "" || first.Item.Msg <= 0 {
		return group
	}
	limit := min(10, d.cfg.BatchSize)
	for _, j := range candidates {
		if len(group) >= limit {
			break
		}
		if !j.messageDelete() || j.Kind != first.Kind || j.Item.Chat != first.Item.Chat || j.Item.Msg <= 0 ||
			j.Bundle != first.Bundle || j.Watch != first.Watch || j.Day != first.Day || j.Auto != first.Auto {
			continue
		}
		if wait, e := d.blocked(j); wait || e != nil {
			continue
		}
		group = append(group, j)
	}
	return group
}

// Telegram acknowledges the whole vector in one RPC. Publish the matching
// index changes together and recompute sync progress only once per batch.
func (d *Drive) completeDeletes(jobs []Job) {
	changes := make([]any, 0, 2*len(jobs))
	for _, j := range jobs {
		delete(d.running, j.ID)
		delete(d.progress, j.ID)
		j.Progress, j.Status = 100, "done"
		changes = append(changes, j)
		if j.Kind == "delete" {
			changes = append(changes, remove{"node", j.Item.ID})
		}
	}
	if err := d.commit(changes...); err != nil {
		for _, j := range jobs {
			j.Status, j.Error = "review", "远端已完成，本地提交失败"
			d.commit(j)
		}
	} else {
		for _, j := range jobs {
			d.clearMedia(j.Item)
		}
	}
	d.finishWatch(jobs[0].Watch)
}

func (j Job) removalSelection() bool {
	return j.Bundle != "" && j.Watch == "" && !j.Archived && (j.Kind == "delete" || j.Kind == "leave" || j.Kind == "rmdir")
}

// Only jobs not yet submitted can be changed. In-flight Telegram RPCs must
// finish so that a successful side effect is reflected in the local index.
func (d *Drive) changeRemovalSelection(origin Job, mode string) error {
	if !origin.removalSelection() {
		return errors.New("无效的删除批次")
	}
	var changes []any
	for jobID := range d.index.held {
		j := d.jobs[jobID]
		if !j.removalSelection() || j.Bundle != origin.Bundle || d.running[j.ID] != nil {
			continue
		}
		queued := j.Status == "queued" || j.Status == "waiting"
		switch {
		case mode == "pauseSelection" && queued:
			j.Status = "paused"
		case mode == "cancelSelection" && (queued || j.Status == "paused"):
			j.Status = "cancelled"
		case mode == "resumeSelection" && j.Status == "paused":
			j.Status = "queued"
		default:
			continue
		}
		changes = append(changes, j)
	}
	if len(changes) == 0 {
		return errors.New("该批次已无可操作的任务")
	}
	return d.commit(changes...)
}
