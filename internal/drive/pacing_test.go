package drive

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type batchFixture struct {
	Local
	groups  [][]GroupItem
	singles int
	err     error
	partial bool
}

func (f *batchFixture) UploadGroup(ctx context.Context, in []GroupItem) ([]GroupResult, error) {
	f.groups = append(f.groups, in)
	if f.err != nil {
		return nil, f.err
	}
	var out []GroupResult
	for i, g := range in {
		if f.partial && i == 1 {
			break
		}
		n := g.Node
		n.FileID = ID()
		n.Msg = i + 1
		out = append(out, GroupResult{Node: n})
	}
	return out, nil
}
func (f *batchFixture) Upload(_ context.Context, n Node, _ string, _ int64, _ Progress) (Node, error) {
	f.singles++
	n.FileID = ID()
	return n, f.err
}

// Manually advance the dispatcher instead of sleeping through real cooldowns.
func fixture(t *testing.T, count int) (*Drive, *batchFixture) {
	t.Helper()
	d, e := Open(t.TempDir(), nil)
	check(t, e)
	t.Cleanup(d.Close)
	f := &batchFixture{}
	d.remote = f
	src := t.TempDir()
	paths := []string{}
	for i := range count {
		paths = append(paths, put(t, filepath.Join(src, fmt.Sprintf("doc-%02d.txt", i)), "same"))
	}
	must(t, d, "upload", Request{Parent: "me", Paths: paths, Mode: "custom", Text: "一组说明"})
	return d, f
}
func step(d *Drive) { d.mu.Lock(); d.dispatch(); d.mu.Unlock(); d.wg.Wait() }

func expireBudget(d *Drive) {
	d.pace.Next = 0
	for i := range d.pace.Recent {
		d.pace.Recent[i] -= windowMS + 1
	}
}
func TestPacingAndWindow(t *testing.T) {
	cfg := Settings{WindowLimit: 3}
	p := pacing{Phase: 0.231}
	for range 1000 {
		if ms := p.jitter(minGapMS); ms < 11000 || ms > 13000 {
			t.Fatal("unsafe jitter", ms)
		}
	}
	p = p.reserve(1000, 2, minGapMS).finish(50000, 2, minGapMS)
	if left, next := p.available(51000, cfg); left != 1 || next != 60000 {
		t.Fatal("gap measured from completion", left, next)
	}
	p = p.reserve(60000, 1, minGapMS)
	if left, next := p.available(61000, cfg); left != 0 || next != 350000 {
		t.Fatal(left, next)
	}
	if left, _ := p.available(350000, cfg); left != 2 {
		t.Fatal("expired reservations", left)
	}
}
func TestGroupedDispatchAndRestart(t *testing.T) {
	d, f := fixture(t, 7)
	d.cfg.WindowLimit = 3
	d.cfg.BatchSize = 5
	step(d)
	step(d)
	if len(f.groups) != 1 || len(f.groups[0]) != 3 || f.singles != 0 {
		t.Fatal("sent over budget")
	}
	if f.groups[0][0].Node.Description() != "一组说明" {
		t.Fatal("missing caption")
	}
	if must(t, d, "summary", Request{})["Count"] != 3 {
		t.Fatal("group counted as one")
	}
	d.pace.Next = 0
	step(d)
	if f.singles != 0 || len(f.groups) != 1 {
		t.Fatal("rolling window ignored")
	}
	reopened, e := Open(d.path, nil)
	check(t, e)
	defer reopened.Close()
	if len(reopened.pace.Recent) != 3 || reopened.pace.Next <= time.Now().UnixMilli() {
		t.Fatal("lost cooldown")
	}
}
func TestWaitBlocksUnrelatedJobs(t *testing.T) {
	d, f := fixture(t, 3)
	f.err = Wait{Seconds: 120}
	step(d)
	if d.pace.Until < time.Now().Add(119*time.Second).UnixMilli() {
		t.Fatal("shortened wait")
	}
	for _, j := range d.jobs {
		if j.Status != "waiting" || j.After*1000 < d.pace.Until {
			t.Fatal(j)
		}
	}
	must(t, d, "mkdir", Request{Name: "new channel"})
	step(d)
	if d.child("", "new channel").ID != "" {
		t.Fatal("did not pause channel creation")
	}
	reopened, e := Open(d.path, nil)
	check(t, e)
	defer reopened.Close()
	if reopened.pace.Until != d.pace.Until {
		t.Fatal("server wait lost on restart")
	}
}
func TestGroupFallbackAndPartialReceipt(t *testing.T) {
	d, f := fixture(t, 3)
	f.err = ErrGroupUnsupported
	step(d)
	for _, j := range d.jobs {
		if !j.Solo || j.Attempts != 0 || j.Status != "queued" {
			t.Fatal(j)
		}
	}
	f.err = nil
	expireBudget(d)
	step(d)
	if f.singles != 1 || len(f.groups) != 1 {
		t.Fatal("fallback must stay paced")
	}
	d, f = fixture(t, 2)
	f.partial = true
	step(d)
	statuses := map[string]int{}
	for _, j := range d.jobs {
		statuses[j.Status]++
	}
	if statuses["done"] != 1 || statuses["review"] != 1 || must(t, d, "summary", Request{})["Count"] != 1 {
		t.Fatal(statuses)
	}
}
func TestAccountHold(t *testing.T) {
	d, f := fixture(t, 3)
	f.err = ErrAccountLimited
	step(d)
	if !d.pace.Held {
		t.Fatal("warning ignored")
	}
	reject(t, d, "resumeAccount", Request{})
	must(t, d, "resumeAccount", Request{Confirm: true})
	if d.pace.Held || d.pace.Next == 0 {
		t.Fatal("unexpected resume state")
	}
}
func TestGroupingBoundaries(t *testing.T) {
	d, _ := fixture(t, 1)
	start := Job{Kind: "upload", Watch: "a", Day: "b", Item: Node{Parent: "x", Name: "pdf.pdf", Size: 32 << 20}}
	other := start
	other.Item.Parent = "y"
	next := start
	next.Day = "c"
	audio := start
	audio.Item.Name = "track.mp3"
	big := start
	big.Item.Size++
	good := start
	good.Item.Name = "two.txt"
	group := d.group(start, []Job{other, next, audio, big, good, good}, 10)
	if len(group) != 2 || group[1].Item.Name != "two.txt" {
		t.Fatal("wrong group", group)
	}
}
func TestCustomCaption(t *testing.T) {
	t.Parallel()
	d := localDrive(t)
	src := put(t, filepath.Join(t.TempDir(), "original.txt"), "x")
	must(t, d, "upload", Request{Parent: "me", Paths: []string{src}})
	idle(t, d)
	n := find(t, d, "me", "original.txt")
	if n.Description() != n.Name {
		t.Fatal("old behavior")
	}
	reject(t, d, "caption", Request{ID: n.ID, Mode: "custom", Text: strings.Repeat("🌎", 513)})
	must(t, d, "caption", Request{ID: n.ID, Mode: "custom", Text: "说明\n🌎"})
	idle(t, d)
	must(t, d, "rename", Request{ID: n.ID, Name: "new.txt"})
	idle(t, d)
	n = find(t, d, "me", "new.txt")
	if n.Description() != "说明\n🌎" || n.Original != "original.txt" {
		t.Fatal(n)
	}
	must(t, d, "caption", Request{ID: n.ID, Mode: "custom"})
	idle(t, d)
	if find(t, d, "me", "new.txt").Description() != "" {
		t.Fatal("explicit empty caption lost")
	}
	must(t, d, "caption", Request{ID: n.ID, Mode: "name"})
	idle(t, d)
	if find(t, d, "me", "new.txt").Description() != "new.txt" {
		t.Fatal("name reset failed")
	}
}
func TestWatchCaptions(t *testing.T) {
	t.Parallel()
	d := localDrive(t)
	dir := t.TempDir()
	path := put(t, filepath.Join(dir, "one.txt"), "one")
	must(t, d, "watch", Request{Watch: Watch{Path: dir, Name: "photos", Unit: "h", Every: 1, Caption: "归档 {name}"}})
	idle(t, d)
	root := find(t, d, "", "photos")
	must(t, d, "scan", Request{ID: root.ID})
	idle(t, d)
	n := find(t, d, root.ID, "one.txt")
	if n.Description() != "归档 one.txt" {
		t.Fatal(n)
	}
	must(t, d, "caption", Request{ID: n.ID, Mode: "custom", Text: "keep"})
	idle(t, d)
	put(t, path, "new")
	must(t, d, "scan", Request{ID: root.ID})
	idle(t, d)
	if find(t, d, root.ID, "one.txt").Description() != "keep" {
		t.Fatal("lost override")
	}
}

func TestAutomaticWatchesShareBudget(t *testing.T) {
	d, f := fixture(t, 0)
	d.cfg.Auto = true
	d.hidden = true
	for _, id := range []string{"one", "two"} {
		dir := t.TempDir()
		put(t, filepath.Join(dir, "a.txt"), "one")
		put(t, filepath.Join(dir, "b.txt"), "two")
		w := Watch{ID: id, Name: id, Path: dir, Every: 1, Unit: "m", Caption: "archive {name}"}
		check(t, d.commit(w, Node{ID: id, Name: id, Dir: true, Sync: true, Chat: id}))
	}
	d.mu.Lock()
	d.schedule()
	d.mu.Unlock()
	d.wg.Wait()
	if len(d.jobs) != 4 {
		t.Fatal("missing scan jobs")
	}
	d.Hide(false)
	step(d)
	if len(f.groups) != 0 || f.singles != 0 {
		t.Fatal("sent while visible")
	}
	d.Hide(true)
	step(d)
	step(d)
	if len(f.groups) != 1 || len(f.groups[0]) != 2 || f.singles != 0 {
		t.Fatal("automatic burst or cross-channel grouping")
	}
	expireBudget(d)
	step(d)
	if len(f.groups) != 2 || len(f.groups[1]) != 2 || f.groups[0][0].Node.Chat == f.groups[1][0].Node.Chat {
		t.Fatal("watches did not share a serial lane")
	}
	for _, w := range d.watches {
		if w.Done != 2 || w.State != "done" {
			t.Fatal(w)
		}
	}
}
