package drive

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type testLibrary struct {
	Local
	entries              []Conversation
	history              func(context.Context, string, int, int) (HistoryPage, error)
	uploaded, downloaded Node
}

func (l *testLibrary) Dialogs(context.Context) ([]Conversation, error) { return l.entries, nil }
func (l *testLibrary) History(ctx context.Context, chat string, before, after int) (HistoryPage, error) {
	return l.history(ctx, chat, before, after)
}
func (l *testLibrary) Upload(_ context.Context, n Node, _ string, _ int64, _ Progress) (Node, error) {
	l.uploaded = n
	n.Msg, n.FileID = 77, "77"
	return n, nil
}
func (l *testLibrary) Download(_ context.Context, n Node, path string, _ Progress) error {
	l.downloaded = n
	return os.WriteFile(path, []byte("abc"), 0600)
}

func libraryFixture(t *testing.T) (*Drive, *testLibrary) {
	t.Helper()
	d, _ := fixture(t, 0)
	l := &testLibrary{entries: []Conversation{
		{Chat: "chat:45", Title: "Team", Kind: "group", CanUpload: true},
		{Chat: "45", Title: "Team", Kind: "channel"},
		{Chat: "47", Title: "Restricted", Kind: "supergroup", Protected: true},
	}}
	l.history = func(ctx context.Context, chat string, before, after int) (HistoryPage, error) {
		return HistoryPage{Count: 4, Newest: 10, Files: []Node{
			{Chat: chat, Msg: 10, Name: "report.pdf", Caption: "first", FileID: "7", Size: 3},
			{Chat: chat, Msg: 9, Name: "report.pdf", FileID: "8", Size: 3},
			{Chat: chat, Msg: 8, Name: "../unsafe?.txt", FileID: "9", Size: 3},
		}}, nil
	}
	d.remote = l
	return d, l
}
func scanList(t *testing.T, d *Drive) []Conversation {
	t.Helper()
	v, e := d.Do("dialogs", Request{})
	check(t, e)
	return v.([]Conversation)
}

func TestLinkUploadDownloadAndUnlink(t *testing.T) {
	t.Parallel()
	d, l := libraryFixture(t)
	q := Request{IDs: []string{"chat:45", "45", "chat:45"}}
	reject(t, d, "linkDialogs", q)
	scanList(t, d)
	reject(t, d, "linkDialogs", Request{IDs: []string{"chat:45", "47"}})
	reject(t, d, "linkDialogs", Request{IDs: []string{"me"}})
	if len(d.nodes) != 1 {
		t.Fatal("partially added invalid selection")
	}
	ids := must(t, d, "linkDialogs", q)["IDs"].([]string)
	d.wg.Wait()
	if len(ids) != 2 || d.recall.Added != 6 || len(d.jobs) != 0 || d.recall.State != "done" {
		t.Fatal(ids, d.recall)
	}
	a, b := find(t, d, "", "Team"), find(t, d, "", "Team (2)")
	if a.Chat != "chat:45" || a.ReadOnly || b.Chat != "45" || !b.ReadOnly {
		t.Fatal(a, b)
	}
	list := scanList(t, d)
	if list[0].Bound != a.ID || list[1].Bound != b.ID {
		t.Fatal("missing bindings")
	}
	reject(t, d, "linkDialogs", q)
	f := find(t, d, b.ID, "report.pdf")
	if f.Description() != "first" || !f.Recalled || find(t, d, b.ID, "report (2).pdf").Msg != 9 {
		t.Fatal(f)
	}
	for _, n := range d.nodes {
		if !validName(n.Name) {
			t.Fatal(n)
		}
	}
	for _, n := range []Node{a, b, f, find(t, d, a.ID, "report.pdf")} {
		for _, op := range []string{"delete", "repair", "rename", "caption"} {
			reject(t, d, op, Request{ID: n.ID, Name: "other", Text: n.Name, Mode: "custom", Confirm: true})
		}
	}
	path := put(t, filepath.Join(t.TempDir(), "send.txt"), "123")
	reject(t, d, "upload", Request{Parent: b.ID, Paths: []string{path}})
	reject(t, d, "mkdir", Request{Parent: b.ID, Name: "no"})
	dest := filepath.Join(t.TempDir(), "report.pdf")
	must(t, d, "download", Request{IDs: []string{f.ID}, Path: dest, Mode: "save"})
	step(d)
	data, e := os.ReadFile(dest)
	check(t, e)
	if string(data) != "abc" || l.downloaded.Chat != "45" || l.downloaded.Msg != 10 {
		t.Fatal(l.downloaded)
	}
	must(t, d, "mkdir", Request{Parent: a.ID, Name: "shared"})
	sub := find(t, d, a.ID, "shared")
	must(t, d, "upload", Request{Parent: sub.ID, ExpectedChat: a.Chat, Paths: []string{path}, Mode: "custom", Text: "ok"})
	reject(t, d, "unlink", Request{ID: a.ID, Confirm: true})
	step(d)
	if l.uploaded.Chat != a.Chat || l.uploaded.Description() != "ok" {
		t.Fatal(l.uploaded)
	}
	l.entries[0].CanUpload = false
	scanList(t, d)
	reject(t, d, "upload", Request{Parent: sub.ID, Paths: []string{path}})
	reject(t, d, "unlink", Request{ID: a.ID})
	must(t, d, "unlink", Request{ID: a.ID, Confirm: true})
	if len(d.jobs) != 2 || d.nodes[sub.ID].ID != "" || d.nodes[f.ID].ID == "" {
		t.Fatal("unlink affected other chat or queued a remote operation")
	}
	if scanList(t, d)[0].Bound != "" {
		t.Fatal("cannot re-add")
	}
	must(t, d, "linkDialogs", Request{IDs: []string{a.Chat}})
	d.wg.Wait()
	if d.recall.Added != 3 || !find(t, d, "", "Team").ReadOnly {
		t.Fatal(d.recall)
	}
}

func TestRecallExistingAndResumeAcrossRestart(t *testing.T) {
	t.Parallel()
	d, l := libraryFixture(t)
	n := Node{ID: "existing", Chat: "45", Name: "existing", Dir: true}
	check(t, d.commit(n, Node{ID: "sub", Dir: true, Parent: n.ID, Name: "sub"}, Node{ID: "keep", Parent: "sub", Name: "local.pdf", Msg: 28, Chat: n.Chat, FileID: "42"}))
	if scanList(t, d)[1].Bound != n.ID {
		t.Fatal("managed channel not detected")
	}
	l.history = func(ctx context.Context, chat string, before, after int) (HistoryPage, error) {
		if before != 0 || after != 0 {
			return HistoryPage{}, errors.New("bad first page")
		}
		return HistoryPage{Count: 20, Next: 10, Newest: 29, Files: []Node{
			{Msg: 28, Chat: chat, FileID: "42", Name: "remote.pdf"}, {Msg: 26, Chat: chat, FileID: "33", Name: "new.pdf"},
		}}, nil
	}
	must(t, d, "recall", Request{ID: n.ID})
	wait(t, func() bool { d.mu.Lock(); defer d.mu.Unlock(); return d.nodes[n.ID].HistoryBefore == 10 })
	reject(t, d, "recall", Request{ID: n.ID})
	reject(t, d, "dialogs", Request{})
	must(t, d, "stopRecall", Request{})
	d.wg.Wait()
	if d.recall.State != "paused" || d.recall.Added != 1 || d.nodes["keep"].Parent != "sub" {
		t.Fatal(d.recall)
	}
	again, e := Open(d.path, nil)
	check(t, e)
	defer again.Close()
	again.remote = l
	l.history = func(ctx context.Context, chat string, before, after int) (HistoryPage, error) {
		if before != 10 || after != 0 {
			return HistoryPage{}, errors.New("wrong restored cursor")
		}
		return HistoryPage{Count: 1, Newest: 9, Files: []Node{{Msg: 9, Chat: chat, FileID: "32", Name: "old.pdf"}}}, nil
	}
	must(t, again, "recall", Request{ID: n.ID})
	again.wg.Wait()
	if again.nodes[n.ID].HistoryAfter != 29 || again.recall.Added != 1 {
		t.Fatal(again.recall)
	}
	l.history = func(ctx context.Context, chat string, before, after int) (HistoryPage, error) {
		if before != 0 || after != 29 {
			return HistoryPage{}, errors.New("wrong incremental offset")
		}
		return HistoryPage{Count: 1, Newest: 31, Files: []Node{{Msg: 31, Chat: chat, FileID: "38", Name: "recent.pdf"}}}, nil
	}
	must(t, again, "recall", Request{ID: n.ID})
	again.wg.Wait()
	if find(t, again, n.ID, "recent.pdf").Msg != 31 {
		t.Fatal(again.recall)
	}
	l.history = func(ctx context.Context, chat string, before, after int) (HistoryPage, error) {
		if before != 0 || after != 0 {
			return HistoryPage{}, errors.New("full rescan must start from zero")
		}
		return HistoryPage{Count: 2, Newest: 31, Files: []Node{{Msg: 9, Chat: chat, FileID: "32", Name: "old.pdf"}, {Msg: 31, Chat: chat, FileID: "38", Name: "recent.pdf"}}}, nil
	}
	must(t, again, "recall", Request{ID: n.ID, Mode: "all"})
	again.wg.Wait()
	if again.recall.State != "done" || again.recall.Added != 0 || len(again.nodes) != 7 {
		t.Fatal(again.recall, len(again.nodes))
	}
}

func TestRecallFloodWaitAndPeerValidation(t *testing.T) {
	t.Parallel()
	d, l := libraryFixture(t)
	scanList(t, d)
	l.history = func(context.Context, string, int, int) (HistoryPage, error) {
		return HistoryPage{Files: []Node{{Msg: 1, Chat: "45", FileID: "other", Name: "wrong.txt"}}}, nil
	}
	id := must(t, d, "linkDialogs", Request{IDs: []string{"chat:45"}})["IDs"].([]string)[0]
	d.wg.Wait()
	if d.recall.State != "failed" || len(d.nodes) != 2 {
		t.Fatal("foreign data indexed")
	}
	l.history = func(context.Context, string, int, int) (HistoryPage, error) { return HistoryPage{}, Wait{Seconds: 120} }
	must(t, d, "recall", Request{ID: id})
	d.wg.Wait()
	if d.pace.Until < time.Now().Add(119*time.Second).UnixMilli() {
		t.Fatal("lost flood wait")
	}
	reject(t, d, "dialogs", Request{})
	reject(t, d, "recall", Request{ID: id})
}
func TestLibraryNamesAndIsolation(t *testing.T) {
	t.Parallel()
	names := libraryNames{}
	for _, s := range []string{"CON.txt", "...", "", strings.Repeat("界", 300) + ".jpg", "../../etc/unsafe", "a:b|*?", "A.txt", "a.TXT"} {
		n := libraryName(s, "fallback", names)
		if !validName(n) {
			t.Fatal(n)
		}
	}
	if len(names) != 8 {
		t.Fatal(names)
	}
	for _, remote := range []Remote{nil, Local{Dir: t.TempDir()}} {
		d, e := Open(t.TempDir(), remote)
		check(t, e)
		reject(t, d, "dialogs", Request{})
		reject(t, d, "linkDialogs", Request{IDs: []string{"45"}})
		reject(t, d, "recall", Request{ID: "me"})
		d.Close()
	}
}

func TestRecallWhileUploadingAndPartialFailure(t *testing.T) {
	t.Parallel()
	d, l := libraryFixture(t)
	scanList(t, d)
	l.history = func(ctx context.Context, chat string, before, after int) (HistoryPage, error) {
		if chat == "45" {
			return HistoryPage{}, errors.New("access revoked")
		}
		if before == 0 {
			return HistoryPage{Count: 100, Newest: 66, Next: 12}, nil
		}
		return HistoryPage{Count: 1, Newest: 11, Files: []Node{{Chat: chat, Msg: 11, FileID: "11", Name: "notes.txt", Size: 3}}}, nil
	}
	result := must(t, d, "linkDialogs", Request{IDs: []string{"45", "chat:45"}})
	id := result["IDs"].([]string)[1]
	wait(t, func() bool { d.mu.Lock(); defer d.mu.Unlock(); return d.nodes[id].HistoryBefore == 12 })
	src := put(t, filepath.Join(t.TempDir(), "notes.txt"), "abc")
	must(t, d, "upload", Request{Parent: id, ExpectedChat: "chat:45", Paths: []string{src}})
	step(d)
	if d.recall.State != "failed" || !strings.Contains(d.recall.Error, "access revoked") || d.recall.Added != 1 {
		t.Fatal(d.recall)
	}
	if find(t, d, id, "notes.txt").Msg != 77 || find(t, d, id, "notes (2).txt").Msg != 11 {
		t.Fatal("concurrent upload collided with historical attachment")
	}
}

func TestRepeatedTelegramFileNames(t *testing.T) {
	names := libraryNames{}
	for range 10000 {
		libraryName("image.jpg", "file", names)
	}
	if len(names) != 10000 || names["image (10000).jpg"] == 0 {
		t.Fatal("lost duplicate name")
	}
}

func TestRepairSeparatesChannelHistory(t *testing.T) {
	d, _ := libraryFixture(t)
	root := Node{ID: "project", Name: "Project", Dir: true, Chat: "45", HistoryAfter: 88, HistoryBefore: 51, HistoryMax: 120}
	old := Node{ID: "previous", Parent: root.ID, Chat: "45", Msg: 10, FileID: "7", Name: "report.pdf", Recalled: true}
	check(t, d.commit(root, old))
	must(t, d, "repair", Request{ID: root.ID, Confirm: true})
	step(d)
	rebuilt := d.nodes[root.ID]
	if rebuilt.Chat == root.Chat || rebuilt.HistoryAfter != 0 || rebuilt.HistoryBefore != 0 || rebuilt.HistoryMax != 0 || d.nodes[old.ID] != old {
		t.Fatal("repair changed old reference or retained stale cursor", rebuilt)
	}
	scanList(t, d)
	reconnected := must(t, d, "linkDialogs", Request{IDs: []string{"45"}})["IDs"].([]string)[0]
	d.wg.Wait()
	f := find(t, d, reconnected, "report.pdf")
	if f.Msg != 10 || f.Chat != "45" || d.nodes[old.ID] != old {
		t.Fatal("original channel could not be recovered")
	}
}
