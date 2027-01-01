package drive

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

type removalFixture struct {
	Local
	deleted [][]Node
	left    []string
	err     error
}

func (f *removalFixture) LeaveChannel(_ context.Context, chat string) error {
	f.left = append(f.left, chat)
	return f.err
}
func (f *removalFixture) Delete(ctx context.Context, n Node) error {
	return f.DeleteGroup(ctx, []Node{n})
}
func (f *removalFixture) DeleteGroup(_ context.Context, nodes []Node) error {
	f.deleted = append(f.deleted, nodes)
	return f.err
}
func removalDrive(t *testing.T) (*Drive, *removalFixture) {
	t.Helper()
	d, err := Open(t.TempDir(), nil)
	check(t, err)
	t.Cleanup(d.Close)
	f := &removalFixture{}
	d.remote = f
	return d, f
}
func advanceDeletion(d *Drive) {
	expireBudget(d)
	for i := range d.pace.Deletes {
		d.pace.Deletes[i] -= windowMS + 1
	}
}
func TestLeaveIsNotDeleteOrUnlink(t *testing.T) {
	d, f := removalDrive(t)
	a := Node{ID: "a", Dir: true, Chat: "11", Name: "A"}
	b := Node{ID: "b", Dir: true, Chat: "22", Name: "B", Linked: "channel", ReadOnly: true}
	child := Node{ID: "file", Name: "child", Msg: 42, Chat: "11", Parent: a.ID}
	group := Node{ID: "group", Dir: true, Chat: "chat:27", Name: "Group", Linked: "group"}
	check(t, d.commit(a, b, child, group))
	reject(t, d, "leave", Request{IDs: []string{"a", "me"}, Confirm: true})
	reject(t, d, "leave", Request{IDs: []string{"a", "group"}, Confirm: true})
	reject(t, d, "leave", Request{IDs: []string{"a", "b"}})
	reject(t, d, "leave", Request{ID: "a", Confirm: true, Targets: map[string]string{"a": "22"}})
	reject(t, d, "delete", Request{IDs: []string{"a", "file"}, Confirm: true})
	if len(d.jobs) != 0 {
		t.Fatal("invalid selection was partially queued")
	}
	must(t, d, "leave", Request{IDs: []string{"a", "a", "b"}, Confirm: true})
	if len(d.jobs) != 2 {
		t.Fatal("duplicates or child deletion")
	}
	reject(t, d, "mkdir", Request{Parent: a.ID, Name: "not safe"})
	step(d)
	step(d)
	if len(f.left) != 1 || len(f.deleted) != 0 || d.nodes["a"].ID != "" || d.nodes["file"].ID != "" || d.nodes["b"].ID == "" {
		t.Fatal("incorrect leave or cooldown")
	}
	f.err = errors.New("USER_CREATOR")
	advanceDeletion(d)
	step(d)
	if len(f.left) != 2 || d.nodes["b"].ID == "" || len(f.deleted) != 0 {
		t.Fatal("failed leave must keep local index")
	}
	must(t, d, "unlink", Request{IDs: []string{"b", "group"}, Confirm: true})
	if len(d.nodes) != 1 || len(f.left) != 2 || len(f.deleted) != 0 {
		t.Fatal("unlink contacted Telegram")
	}
}
func TestGroupedRecursiveRemoval(t *testing.T) {
	d, f := removalDrive(t)
	d.cfg.BatchSize = 3
	a := Node{ID: "a", Dir: true, Chat: "11", Name: "A"}
	b := Node{ID: "b", Dir: true, Chat: "22", Name: "B"}
	folder := Node{ID: "f", Parent: a.ID, Name: "folder", Dir: true}
	sub := Node{ID: "sub", Parent: folder.ID, Name: "sub", Dir: true}
	other := Node{ID: "else", Parent: b.ID, Chat: b.Chat, Name: "z", Msg: 1, Size: 9}
	check(t, d.commit(a, b, folder, sub, other))
	for i := range 7 {
		n := Node{ID: fmt.Sprint(i), Name: fmt.Sprint(i), Parent: sub.ID, Chat: a.Chat, Msg: i + 1, Size: 1}
		if i%2 == 0 {
			n.Parent = folder.ID
		}
		check(t, d.commit(n))
	}
	q := Request{IDs: []string{"f", "sub", "2", "2", "else"}, Confirm: true}
	if impact := must(t, d, "impact", q); impact["Files"] != 8 || impact["Bytes"] != int64(16) {
		t.Fatal("impact not deduplicated", impact)
	}
	confirmDelete(t, d, q)
	if len(d.jobs) != 9 {
		t.Fatal("duplicate recursive work", len(d.jobs))
	}
	reject(t, d, "mkdir", Request{Parent: "sub", Name: "new"})
	step(d)
	step(d)
	if len(f.deleted) != 1 || len(f.deleted[0]) != 3 || d.nodes["f"].ID == "" || len(d.pace.Deletes) != 1 || len(d.pace.Recent) != 0 {
		t.Fatal("wrong grouping, cooldown or parent removal")
	}
	reopened, err := Open(d.path, nil)
	check(t, err)
	if reopened.pace.Next != d.pace.Next || len(reopened.pace.Deletes) != 1 {
		t.Fatal("lost deletion reservation")
	}
	reopened.Close()
	for range 6 {
		advanceDeletion(d)
		step(d)
	}
	seen := map[string]bool{}
	for _, group := range f.deleted {
		for _, n := range group {
			if len(group) > 3 || n.Chat != group[0].Chat || n.Dir || seen[n.ID] {
				t.Fatal("unsafe batch")
			}
			seen[n.ID] = true
		}
	}
	if len(f.deleted) != 4 || len(seen) != 8 || len(d.nodes) != 3 || len(f.left) != 0 {
		t.Fatal("incorrect results", len(f.deleted), len(seen), len(d.nodes))
	}
}
func TestDeletionErrorsAndStaleBinding(t *testing.T) {
	d, f := removalDrive(t)
	a := Node{ID: "a", Dir: true, Chat: "11"}
	folder := Node{ID: "f", Dir: true, Parent: "a"}
	n := Node{ID: "n", Parent: "f", Chat: a.Chat, Msg: 1}
	m := Node{ID: "m", Parent: "f", Chat: a.Chat, Msg: 2}
	check(t, d.commit(a, folder, n, m))
	confirmDelete(t, d, Request{ID: "f", Confirm: true})
	f.err = Wait{Seconds: 120}
	step(d)
	if len(f.deleted) != 1 || len(f.deleted[0]) != 2 || d.pace.Until <= time.Now().UnixMilli()+119000 {
		t.Fatal("lost server wait")
	}
	for _, j := range d.jobs {
		if j.Kind == "delete" && (j.Status != "waiting" || j.After*1000 < d.pace.Next) {
			t.Fatal("missing group cooldown")
		}
	}
	step(d)
	if len(f.deleted) != 1 || len(d.nodes) != 5 {
		t.Fatal("deleted during flood wait")
	}
	d2, f2 := removalDrive(t)
	check(t, d2.commit(a, folder, n, m))
	confirmDelete(t, d2, Request{ID: "f", Confirm: true})
	m.Msg = 13
	check(t, d2.commit(m))
	f2.err = errors.New("MESSAGE_DELETE_FORBIDDEN")
	step(d2)
	if len(f2.deleted) > 0 && len(f2.deleted[0]) != 1 {
		t.Fatal("stale target was grouped")
	}
	advanceDeletion(d2)
	step(d2)
	step(d2)
	if len(f2.deleted) != 1 || f2.deleted[0][0].ID != "n" || len(d2.nodes) != 5 {
		t.Fatal("partial failure removed local files or folder")
	}
	d3, f3 := removalDrive(t)
	check(t, d3.commit(a, job("delete", a)))
	step(d3)
	if len(f3.deleted)+len(f3.left) != 0 || d3.nodes[a.ID].ID == "" {
		t.Fatal("old destructive task replayed")
	}
}

func TestDeletePacingBounds(t *testing.T) {
	cfg := Settings{WindowLimit: 15}
	p := pacing{Phase: 0.23}
	now := int64(2_000_000_000_000)
	var batches, removals []int64
	for i := range 1500 {
		deleting := i%7 != 1
		_, next := p.available(now, cfg)
		if deleting {
			_, next = p.deleteAvailable(now, cfg)
		}
		now = max(now, next)
		if n := len(batches); n >= 4 && now-batches[n-4] < minuteMS {
			t.Fatal("over four writes per minute")
		}
		batches = append(batches, now)
		var gap int64
		if deleting {
			if n := len(removals); n >= 15 && now-removals[n-15] < windowMS {
				t.Fatal("over five-minute budget")
			}
			removals = append(removals, now)
			p, gap = p.planDelete(now, cfg, i%10+1, 1, false)
			if gap < deleteGapMS || (i == 0 && gap >= minGapMS) {
				t.Fatal("wrong deletion gap")
			}
			p = p.finishDelete(now+400, gap)
		} else {
			p, gap = p.plan(now, cfg, 1, 1, false)
			if gap < minGapMS {
				t.Fatal("upload interval weakened")
			}
			p = p.finish(now+400, 1, gap)
		}
		now += 400
		if _, next := p.deleteAvailable(now, cfg); next < now+gap {
			t.Fatal("cooldown is not measured from completion")
		}
	}
}

func TestRemovalPauseResumeAndCancelRemaining(t *testing.T) {
	d, f := removalDrive(t)
	d.cfg.BatchSize = 2
	check(t, d.commit(Node{ID: "a", Dir: true, Chat: "11"}, Node{ID: "folder", Dir: true, Parent: "a"}))
	for i := range 6 {
		check(t, d.commit(Node{ID: fmt.Sprint(i), Parent: "folder", Chat: "11", Msg: i + 1}))
	}
	confirmDelete(t, d, Request{ID: "folder", Confirm: true})
	var parent string
	for _, j := range d.jobs {
		if j.Kind == "rmdir" {
			parent = j.ID
		}
	}
	must(t, d, "job", Request{ID: parent, Mode: "pauseSelection"})
	step(d)
	if len(f.deleted) != 0 {
		t.Fatal("paused selection was sent")
	}
	must(t, d, "job", Request{ID: parent, Mode: "resumeSelection"})
	step(d)
	if len(f.deleted) != 1 || len(f.deleted[0]) != 2 {
		t.Fatal("resume did not send one group")
	}
	must(t, d, "job", Request{ID: parent, Mode: "cancelSelection"})
	advanceDeletion(d)
	step(d)
	if len(f.deleted) != 1 || d.nodes["folder"].ID == "" || len(d.nodes) != 7 {
		t.Fatal("cancellation did not preserve remaining children")
	}
	for _, j := range d.jobs {
		if j.Status != "done" && j.Status != "cancelled" {
			t.Fatal(j.Status)
		}
	}
}

// Use the same preview/confirm exchange as the desktop client.
func confirmDelete(t *testing.T, d *Drive, q Request) {
	t.Helper()
	q.Scope = must(t, d, "impact", q)["Scope"].(string)
	must(t, d, "delete", q)
}
