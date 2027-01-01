package drive

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func mirrorFixture(t *testing.T, names ...string) (*Drive, *removalFixture, Watch) {
	t.Helper()
	d, f := removalDrive(t)
	f.Dir = t.TempDir()
	w := Watch{ID: ID(), Path: t.TempDir(), Name: "backup", Mirror: true, Every: 1, Unit: "m", Remaining: 1}
	root := Node{ID: w.ID, Name: w.Name, Local: w.Path, Dir: true, Sync: true, Chat: ID()}
	check(t, d.commit(root, w))
	for i, name := range names {
		path := put(t, filepath.Join(w.Path, name), name)
		info, e := os.Stat(path)
		check(t, e)
		sum, e := fileHash(context.Background(), path)
		check(t, e)
		check(t, d.commit(Node{ID: ID(), Name: name, Original: name, Local: path, Sync: true, Hash: sum, Modified: info.ModTime().UnixNano(), Size: info.Size(), Chat: root.Chat, Msg: i + 1, Parent: w.ID, FileID: ID()}))
	}
	return d, f, w
}

func manualScan(t *testing.T, d *Drive, id, scope string) Watch {
	t.Helper()
	must(t, d, "scan", Request{ID: id, Confirm: scope != "", Scope: scope})
	d.wg.Wait()
	return d.watches[id]
}

func TestMirrorConfirmationBindsFilesAndRoot(t *testing.T) {
	d, f, w := mirrorFixture(t, "a", "b", "c", "d")
	for _, name := range []string{"a", "b"} {
		check(t, os.Remove(filepath.Join(w.Path, name)))
	}
	a := manualScan(t, d, w.ID, "")
	if !a.NeedsConfirmation || len(d.jobs) > 0 {
		t.Fatal("expected prompt")
	}
	// Replace a deletion with a different file of the same length.
	put(t, filepath.Join(w.Path, "a"), "a")
	check(t, os.Remove(filepath.Join(w.Path, "c")))
	b := manualScan(t, d, w.ID, a.Batch)
	if !b.NeedsConfirmation || b.Batch == a.Batch || len(d.jobs) > 0 {
		t.Fatal("accepted different targets")
	}
	// Same paths and files, different physical directory.
	check(t, os.Rename(w.Path, w.Path+"-old"))
	t.Cleanup(func() { os.RemoveAll(w.Path + "-old") })
	for _, name := range []string{"a", "d"} {
		put(t, filepath.Join(w.Path, name), name)
	}
	c := manualScan(t, d, w.ID, b.Batch)
	if !c.NeedsConfirmation || len(d.jobs) > 0 {
		t.Fatal("accepted replacement directory")
	}
	// Replaying the old scope must not unlock the new one.
	fresh := manualScan(t, d, w.ID, b.Batch)
	if !fresh.NeedsConfirmation || len(d.jobs) > 0 {
		t.Fatal("accepted old token")
	}
	approved := manualScan(t, d, w.ID, fresh.Batch)
	if approved.NeedsConfirmation || approved.Total != 2 {
		t.Fatalf("fresh confirmation rejected: %+v", approved)
	}
	step(d)
	if len(f.deleted) != 1 || len(f.deleted[0]) != 2 || d.child(w.ID, "a").ID == "" || d.child(w.ID, "d").ID == "" {
		t.Fatal("wrong confirmed deletion")
	}
}

func TestMirrorConfirmationDoesNotSurviveRestart(t *testing.T) {
	d, f, w := mirrorFixture(t, "one")
	check(t, os.Remove(filepath.Join(w.Path, "one")))
	initial := manualScan(t, d, w.ID, "")
	d.Close()
	again, err := Open(d.path, nil)
	check(t, err)
	defer again.Close()
	again.remote = f
	prompt := manualScan(t, again, w.ID, initial.Batch)
	if !prompt.NeedsConfirmation || len(again.jobs) != 0 {
		t.Fatal("a stale confirmation was restored")
	}
	manualScan(t, again, w.ID, prompt.Batch)
	step(again)
	if len(f.deleted) != 1 {
		t.Fatal("confirmation was not renewable")
	}
}

func TestRecursivePreviewIsSingleUseAndVersioned(t *testing.T) {
	d, _ := removalDrive(t)
	folder := Node{ID: "sub", Parent: "me", Dir: true, Name: "docs"}
	item := Node{ID: ID(), Parent: folder.ID, Chat: "me", FileID: ID(), Size: 4, Name: "x", Msg: 1}
	check(t, d.commit(folder, item))
	q := Request{IDs: []string{folder.ID}, Confirm: true}
	reject(t, d, "delete", q)
	q.Scope = must(t, d, "impact", q)["Scope"].(string)
	item.FileID = ID()
	item.Msg++
	check(t, d.commit(item))
	reject(t, d, "delete", q)
	if len(d.jobs) != 0 {
		t.Fatal("replacement queued for deletion")
	}
	q.Scope = must(t, d, "impact", q)["Scope"].(string)
	// An unrelated mutation may advance the revision without affecting this subtree.
	must(t, d, "mkdir", Request{Name: "unrelated", Parent: "me"})
	must(t, d, "delete", q)
	for id := range d.jobs {
		must(t, d, "job", Request{ID: id, Mode: "cancel"})
	}
	reject(t, d, "delete", q)
}

// Change the original files after staging. The dispatcher must never publish
// these new bytes under the previous digest or persist a temporary path.
type changingFiles struct {
	Local
	originals map[string]string
	err       error
}

func (r changingFiles) Upload(ctx context.Context, n Node, path string, id int64, progress Progress) (Node, error) {
	if path == r.originals[n.Name] {
		return n, errors.New("live file supplied to uploader")
	}
	if err := os.WriteFile(r.originals[n.Name], []byte("ccc"), 0600); err != nil {
		return n, err
	}
	if r.err != nil {
		return n, r.err
	}
	return r.Local.Upload(ctx, n, path, id, progress)
}
func (r changingFiles) UploadGroup(ctx context.Context, items []GroupItem) ([]GroupResult, error) {
	out := make([]GroupResult, len(items))
	for i, part := range items {
		out[i].Node, out[i].Err = r.Upload(ctx, part.Node, part.Node.Local, part.Random, part.Progress)
	}
	return out, nil
}

func TestSnapshotsSingleGroupAndFailure(t *testing.T) {
	for _, tc := range []struct {
		name  string
		files []string
		fail  bool
	}{
		{"single", []string{"one"}, false}, {"batch", []string{"one", "two"}, false}, {"failure", []string{"one"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, f, w := mirrorFixture(t, tc.files...)
			paths := map[string]string{}
			for _, name := range tc.files {
				paths[name] = put(t, filepath.Join(w.Path, name), "bbb")
			}
			r := changingFiles{Local: f.Local, originals: paths}
			if tc.fail {
				r.err = errors.New("offline")
				d.cfg.Retry = 0
			}
			d.remote = r
			manualScan(t, d, w.ID, "")
			step(d)
			entries, e := os.ReadDir(filepath.Join(d.path, "outgoing"))
			check(t, e)
			if len(entries) != 0 {
				t.Fatal("snapshot leaked")
			}
			for _, name := range tc.files {
				n := find(t, d, w.ID, name)
				if n.Local != paths[name] {
					t.Fatal("persisted staging path")
				}
				if tc.fail {
					if len(d.jobs) != 1 || n.Msg == 0 || d.watches[w.ID].State != "failed" {
						t.Fatal("failed upload lost old version")
					}
					continue
				}
				dest := filepath.Join(t.TempDir(), "copy")
				check(t, d.downloadTo(context.Background(), n, dest, nil))
				b, e := os.ReadFile(dest)
				check(t, e)
				if string(b) != "bbb" {
					t.Fatal("unexpected upload contents")
				}
			}
		})
	}
}

func TestRetryCannotBypassPendingChannelChanges(t *testing.T) {
	d, _ := removalDrive(t)
	root := Node{ID: "r", Dir: true, Chat: ID(), Name: "root"}
	check(t, d.commit(root))
	path := put(t, filepath.Join(t.TempDir(), "a"), "x")
	must(t, d, "upload", Request{Parent: root.ID, Paths: []string{path}})
	var original string
	for id := range d.jobs {
		original = id
	}
	must(t, d, "job", Request{ID: original, Mode: "cancel"})
	req := Request{ID: root.ID, Confirm: true}
	must(t, d, "repair", req)
	var repair Job
	for _, j := range d.jobs {
		if j.Kind == "create" {
			repair = j
		}
	}
	reject(t, d, "job", Request{ID: original, Mode: "retry"})
	must(t, d, "job", Request{ID: repair.ID, Mode: "cancel"})
	must(t, d, "repair", req)
	reject(t, d, "job", Request{ID: repair.ID, Mode: "retry"})
	step(d)
	if d.nodes[root.ID].Chat == root.Chat {
		t.Fatal("legitimate repair blocked")
	}
	// Simulate a stale queued repair from an older version.
	repair.Status = "queued"
	check(t, d.commit(repair))
	expireBudget(d)
	step(d)
	if d.jobs[repair.ID].Status != "failed" {
		t.Fatal("stale repair dispatched")
	}
}

func TestManualControlOfPausedAutomaticWork(t *testing.T) {
	for _, op := range []string{"scan", "unwatch"} {
		t.Run(op, func(t *testing.T) {
			d, _, w := mirrorFixture(t)
			put(t, filepath.Join(w.Path, "one"), "x")
			d.mu.Lock()
			d.hidden, d.cfg.Auto = true, true
			d.schedule()
			d.mu.Unlock()
			d.wg.Wait()
			d.Hide(false)
			cfg := d.Prefs()
			cfg.Auto = false
			must(t, d, "prefs", Request{Settings: cfg})
			must(t, d, op, Request{ID: w.ID})
			d.wg.Wait()
			if len(d.jobs) == 0 {
				t.Fatal("missing history")
			}
			for _, j := range d.jobs {
				if j.Auto && j.holds() {
					t.Fatal("automatic job still holds watch")
				}
			}
			if op == "scan" {
				step(d)
				if d.child(w.ID, "one").FileID == "" {
					t.Fatal("manual scan not sent")
				}
			} else if len(d.watches) > 0 || len(d.stopped) != 1 {
				t.Fatal("unwatch failed")
			}
		})
	}
	d, _, w := mirrorFixture(t)
	j := job("upload", Node{ID: ID(), Parent: w.ID})
	j.Status, j.Auto, j.Watch = "review", true, w.ID
	check(t, d.commit(j))
	reject(t, d, "unwatch", Request{ID: w.ID})
	if d.jobs[j.ID].Status != "review" {
		t.Fatal("lost unknown result")
	}
}

func TestRecoveryGuardsUncertainWrites(t *testing.T) {
	for _, kind := range []string{"upload", "delete", "rename"} {
		t.Run(kind, func(t *testing.T) {
			d, _ := removalDrive(t)
			j := job(kind, Node{ID: ID(), Name: "new", Chat: "11", Parent: "me"})
			j.Status = "running"
			now := time.Now().UnixMilli()
			check(t, d.commit(j, pacing{Until: now + 2000, Recent: []int64{now - 120000}}))
			d.Close()
			again, err := Open(d.path, nil)
			check(t, err)
			if again.jobs[j.ID].Status != "review" || again.pace.Next < now+minGapMS || again.pace.Until < now+2000 {
				t.Fatal("recovery did not preserve cooldown")
			}
			deadline := again.pace.Next
			again.Close()
			third, err := Open(d.path, nil)
			check(t, err)
			defer third.Close()
			if deadline != third.pace.Next {
				t.Fatal("cooldown extended on every launch")
			}
		})
	}
}

func TestQuotaResizeAndResume(t *testing.T) {
	d, remote := fixture(t, 3)
	cfg := d.Prefs()
	cfg.DailyFiles = 1
	must(t, d, "prefs", Request{Settings: cfg})
	step(d)
	expireBudget(d)
	step(d)
	if remote.singles != 1 || len(remote.groups) > 0 {
		t.Fatal("did not split oversized group")
	}
	waiting := 0
	for _, j := range d.jobs {
		if j.QuotaWait && j.Status == "waiting" && j.After > now() {
			waiting++
		}
	}
	if waiting != 2 {
		t.Fatal("missing quota wait", waiting)
	}
	cfg.DailyFiles = 3
	must(t, d, "prefs", Request{Settings: cfg})
	step(d)
	if len(remote.groups) != 1 || len(remote.groups[0]) != 2 {
		t.Fatal("adjusted quota did not release waiting batch")
	}
	size, count, err := d.used()
	check(t, err)
	if size != 12 || count != 3 {
		t.Fatal("incorrect usage after quota change")
	}
}
