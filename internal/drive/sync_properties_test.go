package drive

import (
	"path/filepath"
	"testing"
)

func TestStoppedSyncPropertiesAcrossRestart(t *testing.T) {
	t.Parallel()
	base, src := t.TempDir(), t.TempDir()
	local := Local{Dir: t.TempDir()}
	put(t, filepath.Join(src, "child", "check.txt"), "abc")
	plan := Watch{Name: "backup", Path: src, Every: 5, Unit: "m", Caption: "Backup · {name}", Mirror: true}
	var chat string
	func() {
		d, err := Open(base, local)
		check(t, err)
		defer d.Close()
		plan.ID = must(t, d, "watch", Request{Watch: plan, Confirm: true})["ID"].(string)
		idle(t, d)
		chat = find(t, d, "", "backup").Chat
		must(t, d, "scan", Request{ID: plan.ID})
		idle(t, d)
		// Saving a stale editor must not reset counters from a completed batch.
		plan.Every = 7
		must(t, d, "watch", Request{Watch: plan, Confirm: true})
		must(t, d, "unwatch", Request{ID: plan.ID})
	}()
	d, err := Open(base, local)
	check(t, err)
	defer d.Close()
	s := must(t, d, "summary", Request{})
	old := s["Stopped"].(map[string]Watch)[plan.ID]
	if len(s["Watches"].([]Watch)) != 0 || old.Path != src || old.Every != 7 || old.Caption != plan.Caption || !old.Mirror || old.Last == 0 || old.Count != 1 || old.Bytes != 3 || old.Done != 1 || old.Total != 1 {
		t.Fatalf("missing properties after restart: %+v", old)
	}
	reject(t, d, "scan", Request{ID: plan.ID})
	reject(t, d, "watch", Request{Watch: old})
	must(t, d, "watch", Request{Watch: old, Confirm: true})
	s = must(t, d, "summary", Request{})
	if len(s["Stopped"].(map[string]Watch)) != 0 || len(s["Watches"].([]Watch)) != 1 || find(t, d, "", "backup").Chat != chat {
		t.Fatal("resume must keep the original binding and remove the snapshot")
	}
	must(t, d, "unwatch", Request{ID: plan.ID})
	confirmDelete(t, d, Request{ID: plan.ID, Text: plan.Name, Confirm: true})
	idle(t, d)
	if len(must(t, d, "summary", Request{})["Stopped"].(map[string]Watch)) != 0 {
		t.Fatal("deleted folder still has saved properties")
	}
}

func TestPreviouslyStoppedFolderUsesOnlyKnownProperties(t *testing.T) {
	d, err := Open(t.TempDir(), nil)
	check(t, err)
	defer d.Close()
	root := Node{ID: ID(), Dir: true, Sync: true, Name: "old", Local: t.TempDir()}
	sub := Node{ID: ID(), Dir: true, Sync: true, Parent: root.ID}
	file := Node{ID: ID(), Sync: true, Name: "sample", Size: 51, Parent: sub.ID}
	j := job("upload", file)
	j.Watch, j.Status = root.ID, "done"
	check(t, d.commit(root, sub, file, j))
	w := must(t, d, "summary", Request{})["Stopped"].(map[string]Watch)[root.ID]
	if w.Every != 0 || w.Last != 0 || w.LastJob != j.Time/1000 || w.Count != 1 || w.Bytes != 51 || w.Path != root.Local {
		t.Fatal("missing or fabricated history", w)
	}
}
