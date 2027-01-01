package drive

import (
	"path/filepath"
	"testing"
)

func TestFolderUploadStaysInSelectedChannel(t *testing.T) {
	d, remote := fixture(t, 0)
	check(t, d.commit(
		Node{ID: "a", Name: "项目 A", Dir: true, Chat: "101"},
		Node{ID: "b", Name: "项目 B", Dir: true, Chat: "202"},
		Node{ID: "sub-a", Parent: "a", Name: "合同", Dir: true},
		Node{ID: "sub-b", Parent: "b", Name: "合同", Dir: true},
	))
	src := filepath.Join(t.TempDir(), "资料")
	put(t, filepath.Join(src, "2026", "a.txt"), "a")
	put(t, filepath.Join(src, "2026", "b.txt"), "b")
	put(t, filepath.Join(src, "2027", "a.txt"), "duplicate")
	s := d.Prefs()
	s.Flat = false
	must(t, d, "prefs", Request{Settings: s, Mode: "settings"})
	tree := must(t, d, "upload", Request{Parent: "sub-a", ExpectedChat: "101", Paths: []string{src}})
	dir := find(t, d, "sub-a", "资料")
	first := find(t, d, dir.ID, "2026")
	second := find(t, d, dir.ID, "2027")
	s.Flat = true
	must(t, d, "prefs", Request{Settings: s, Mode: "settings"})
	flat := must(t, d, "upload", Request{Parent: "sub-b", ExpectedChat: "202", Paths: []string{src}})
	skipped := flat["Skipped"].([]string)
	if tree["Added"] != 3 || flat["Added"] != 2 || len(skipped) != 1 || skipped[0] != filepath.Join("资料", "2027", "a.txt") {
		t.Fatal(tree, flat)
	}
	if d.child("sub-b", "资料").ID != "" || d.child("b", "资料").ID != "" {
		t.Fatal("flat upload created a directory")
	}

	// Reload the queue with a different current setting than the first upload.
	reopened, err := Open(d.path, nil)
	check(t, err)
	defer reopened.Close()
	reopened.remote = remote
	if !reopened.Prefs().Flat || len(reopened.jobs) != 5 {
		t.Fatal("settings or queue lost")
	}
	want := map[string]string{first.ID: "101", second.ID: "101", "sub-b": "202"}
	for _, j := range reopened.jobs {
		if j.Item.Chat == "" || j.Item.Chat != want[j.Item.Parent] {
			t.Fatal("wrong queued target", j.Item)
		}
	}
	for range 3 {
		expireBudget(reopened)
		step(reopened)
	}
	if len(remote.groups) != 2 || remote.singles != 1 {
		t.Fatal("unexpected sends", len(remote.groups), remote.singles)
	}
	for _, group := range remote.groups {
		for _, part := range group {
			if part.Node.Chat != want[part.Node.Parent] || part.Node.Parent != group[0].Node.Parent {
				t.Fatal("misrouted group", part.Node)
			}
		}
	}
	for parent, chat := range want {
		if find(t, reopened, parent, "a.txt").Chat != chat {
			t.Fatal("wrong receipt", parent)
		}
	}
}

func TestUploadDoesNotFollowChannelRepair(t *testing.T) {
	d, remote := fixture(t, 0)
	root := Node{ID: "project", Name: "项目", Dir: true, Chat: "101"}
	check(t, d.commit(root, Node{ID: "sub", Name: "合同", Parent: root.ID, Dir: true}))
	path := put(t, filepath.Join(t.TempDir(), "contract.txt"), "private")
	req := Request{Parent: "sub", Paths: []string{path}, ExpectedChat: "202"}
	reject(t, d, "upload", req)
	req.ExpectedChat = "101"
	must(t, d, "upload", req)
	root.Chat = "202"
	check(t, d.commit(root))
	step(d)
	if remote.singles != 0 || len(remote.groups) != 0 || len(d.pace.Recent) != 0 || len(d.jobs) != 1 {
		t.Fatal("stale target reached dispatcher or consumed budget")
	}
	for _, j := range d.jobs {
		if j.Status != "failed" || j.Item.Chat != "101" {
			t.Fatal(j)
		}
		reject(t, d, "job", Request{ID: j.ID, Mode: "retry"})
	}
	root.Chat = ""
	check(t, d.commit(root))
	req.ExpectedChat = ""
	reject(t, d, "upload", req)
	root.Chat = "me"
	check(t, d.commit(root))
	reject(t, d, "upload", req)
}

func TestGroupDoesNotOverwriteTarget(t *testing.T) {
	d, remote := fixture(t, 3)
	for _, j := range d.jobs {
		if j.Item.Name == "doc-01.txt" {
			j.Item.Chat = "different"
			check(t, d.commit(j))
		}
	}
	step(d)
	expireBudget(d)
	step(d)
	if len(remote.groups) != 1 || len(remote.groups[0]) != 2 || remote.singles != 0 {
		t.Fatal("stale destination joined the batch")
	}
	for _, j := range d.jobs {
		if j.Item.Name == "doc-01.txt" && (j.Status != "failed" || j.Item.Chat != "different") {
			t.Fatal(j)
		}
	}
}

func TestLegacyQueuedUploadsInSavedSubfolder(t *testing.T) {
	d, remote := fixture(t, 0)
	must(t, d, "mkdir", Request{Parent: "me", Name: "便签"})
	sub := find(t, d, "me", "便签")
	p := put(t, filepath.Join(t.TempDir(), "note.txt"), "note")
	must(t, d, "upload", Request{Parent: sub.ID, ExpectedChat: "me", Paths: []string{p}, Mode: "custom", Text: "hello"})
	for _, j := range d.jobs {
		j.Item.Chat = ""
		check(t, d.commit(j))
	}
	reopened, err := Open(d.path, nil)
	check(t, err)
	defer reopened.Close()
	reopened.remote = remote
	step(reopened)
	n := find(t, reopened, sub.ID, "note.txt")
	if remote.singles != 1 || n.Chat != "me" || n.Description() != "hello" {
		t.Fatal(n)
	}
}
