package drive

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"image"
	"image/png"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func localDrive(t *testing.T) *Drive {
	t.Helper()
	d, e := Open(t.TempDir(), Local{Dir: t.TempDir()})
	check(t, e)
	t.Cleanup(d.Close)
	s := d.Prefs()
	s.Retry = 0
	must(t, d, "prefs", Request{Settings: s})
	return d
}
func must(t *testing.T, d *Drive, op string, q Request) Map {
	t.Helper()
	out, err := d.Do(op, q)
	if err != nil {
		t.Fatalf("%s: %v", op, err)
	}
	v, _ := out.(Map)
	return v
}
func reject(t *testing.T, d *Drive, op string, q Request) {
	t.Helper()
	if _, err := d.Do(op, q); err == nil {
		t.Fatalf("unexpected success: %s", op)
	}
}
func wait(t *testing.T, f func() bool) {
	t.Helper()
	until := time.Now().Add(8 * time.Second)
	for !f() {
		if time.Now().After(until) {
			t.Fatal("timeout")
		}
		time.Sleep(15 * time.Millisecond)
	}
}
func idle(t *testing.T, d *Drive) {
	t.Helper()
	wait(t, func() bool {
		d.mu.Lock()
		defer d.mu.Unlock()
		for _, j := range d.jobs {
			if j.pending() {
				return false
			}
		}
		return len(d.scanning) == 0 && len(d.running) == 0
	})
}
func put(t *testing.T, p, body string) string {
	t.Helper()
	check(t, os.MkdirAll(filepath.Dir(p), 0700))
	check(t, os.WriteFile(p, []byte(body), 0600))
	return p
}
func find(t *testing.T, d *Drive, parent, name string) Node {
	t.Helper()
	d.mu.Lock()
	defer d.mu.Unlock()
	n := d.child(parent, name)
	if n.ID == "" {
		t.Fatalf("missing %q in %q", name, parent)
	}
	return n
}
func TestLocalRoundTrip(t *testing.T) {
	t.Parallel()
	d := localDrive(t)
	root := filepath.Join(t.TempDir(), "资料")
	src := put(t, filepath.Join(root, "第一组", "测试文本.TXT"), "hello")
	put(t, filepath.Join(root, "第二组", "测试文本.TXT"), "world")
	q := Request{Parent: "me", Paths: []string{root}}
	if must(t, d, "upload", q)["Added"] != 2 || must(t, d, "upload", q)["Added"] != 0 {
		t.Fatal("duplicate or missing upload")
	}
	idle(t, d)
	folder := find(t, d, "me", "资料")
	sub := find(t, d, folder.ID, "第一组")
	a := find(t, d, sub.ID, "测试文本.TXT")
	if must(t, d, "preview", Request{ID: a.ID})["Text"] != "hello" {
		t.Fatal("preview")
	}
	for _, key := range []string{"测", "文本", "测试文", ".txt"} {
		if must(t, d, "list", Request{Text: key})["Total"] != 2 {
			t.Fatal(key)
		}
	}
	reject(t, d, "move", Request{ID: folder.ID, Parent: sub.ID})
	reject(t, d, "delete", Request{ID: "me", Confirm: true, Text: "Saved Messages"})
	must(t, d, "rename", Request{ID: a.ID, Name: "新名字.txt"})
	idle(t, d)
	must(t, d, "reindex", Request{})
	if must(t, d, "list", Request{Text: "新名字"})["Total"] != 1 || must(t, d, "list", Request{Text: "测试文"})["Total"] != 2 {
		t.Fatal("lost original or display name")
	}
	dst := t.TempDir()
	save := Request{IDs: []string{folder.ID}, Path: dst}
	must(t, d, "download", save)
	idle(t, d)
	path := filepath.Join(dst, "资料", "第一组", "新名字.txt")
	b, e := os.ReadFile(path)
	check(t, e)
	if string(b) != "hello" {
		t.Fatal("bad download")
	}
	put(t, path, "keep")
	must(t, d, "download", save)
	idle(t, d)
	b, e = os.ReadFile(path)
	check(t, e)
	if string(b) != "keep" {
		t.Fatal("overwrote existing file")
	}
	confirmDelete(t, d, Request{ID: folder.ID, Confirm: true})
	idle(t, d)
	if must(t, d, "list", Request{Text: "测试文"})["Total"] != 0 {
		t.Fatal("stale search hits")
	}
	if b, e = os.ReadFile(src); e != nil || string(b) != "hello" {
		t.Fatal("deleted local original")
	}
}
func TestQuotaReserveAndRecovery(t *testing.T) {
	t.Parallel()
	base := t.TempDir()
	l := Local{Dir: t.TempDir()}
	d, e := Open(base, l)
	check(t, e)
	s := d.Prefs()
	s.DailyFiles = 1
	s.Retry = 0
	must(t, d, "prefs", Request{Settings: s})
	a := put(t, filepath.Join(t.TempDir(), "a"), "1")
	b := put(t, filepath.Join(t.TempDir(), "b"), "2")
	must(t, d, "upload", Request{Parent: "me", Paths: []string{a}})
	reject(t, d, "upload", Request{Parent: "me", Paths: []string{b}})
	idle(t, d)
	n := find(t, d, "me", "a")
	j := job("upload", Node{ID: ID(), Name: "pending", Parent: "me"})
	j.Status = "running"
	d.mu.Lock()
	err := d.commit(j)
	d.mu.Unlock()
	check(t, err)
	d.Close()
	d, e = Open(base, l)
	check(t, e)
	defer d.Close()
	if find(t, d, "me", "a").FileID != n.FileID || d.Prefs().Retry != 0 || must(t, d, "summary", Request{})["Count"] != 1 {
		t.Fatal("persistence")
	}
	d.mu.Lock()
	status := d.jobs[j.ID].Status
	d.mu.Unlock()
	if status != "review" {
		t.Fatal(status)
	}
	reject(t, d, "job", Request{ID: j.ID, Mode: "retry"})
}
func TestMirrorSafety(t *testing.T) {
	t.Parallel()
	src := t.TempDir()
	a := put(t, filepath.Join(src, "a.txt"), "same")
	hash, e := fileHash(context.Background(), a)
	check(t, e)
	old := map[string]Node{"a.txt": {ID: "a", Parent: "root", Name: "a.txt", Hash: hash, FileID: "remote", Size: 4}}
	w := Watch{ID: "root", Path: src, Mirror: true}
	b := put(t, filepath.Join(src, "b.txt"), "same")
	_, uploads, e := plan(context.Background(), w, old, nil)
	check(t, e)
	if len(uploads) != 1 || uploads[0].Name != "b.txt" {
		t.Fatal("copy mistaken for rename")
	}
	check(t, os.Remove(a))
	changes, uploads, e := plan(context.Background(), w, old, nil)
	check(t, e)
	if len(uploads) != 0 || len(changes) != 1 || changes[0].(Job).Kind != "rename" || changes[0].(Job).Item.FileID != "remote" {
		t.Fatal("expected rename")
	}
	check(t, os.Remove(b))
	if changes, _, e = plan(context.Background(), w, old, nil); e == nil || len(changes) > 0 {
		t.Fatal("empty scan deleted files")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if changes, _, e = plan(ctx, w, old, &mirrorPreview{}); e == nil || len(changes) > 0 {
		t.Fatal("cancelled scan deleted files")
	}
	w.Mirror = false
	changes, _, e = plan(context.Background(), w, old, nil)
	check(t, e)
	if len(changes) > 0 {
		t.Fatal("delete without opt-in")
	}
	w.Path = filepath.Join(src, "offline")
	if _, _, e = plan(context.Background(), w, old, &mirrorPreview{}); e == nil {
		t.Fatal("unmounted path")
	}
}
func TestWatchLifecycle(t *testing.T) {
	t.Parallel()
	d := localDrive(t)
	src := t.TempDir()
	put(t, filepath.Join(src, "d", "a.txt"), "old")
	w := Watch{Name: "backup", Path: src, Unit: "m", Every: 5, Mirror: true}
	reject(t, d, "watch", Request{Watch: w})
	must(t, d, "watch", Request{Watch: w, Confirm: true})
	idle(t, d)
	w.ID = find(t, d, "", "backup").ID
	reject(t, d, "watch", Request{Watch: Watch{Name: "overlap", Path: filepath.Join(src, "d"), Unit: "m", Every: 1}})
	must(t, d, "scan", Request{ID: w.ID})
	idle(t, d)
	dir := find(t, d, w.ID, "d")
	old := find(t, d, dir.ID, "a.txt")
	put(t, filepath.Join(src, "d", "a.txt"), "new version")
	must(t, d, "scan", Request{ID: w.ID})
	idle(t, d)
	newer := find(t, d, dir.ID, "a.txt")
	if old.FileID == newer.FileID || must(t, d, "preview", Request{ID: newer.ID})["Text"] != "new version" {
		t.Fatal("replace failed")
	}
	d.mu.Lock()
	d.cfg.Auto = true
	d.hidden = true
	for range 180 {
		d.schedule()
	}
	d.hidden = false
	d.schedule()
	remaining := d.watches[w.ID].Remaining
	d.mu.Unlock()
	if remaining != 120 {
		t.Fatal(remaining)
	}
	must(t, d, "unwatch", Request{ID: w.ID})
	find(t, d, dir.ID, "a.txt")
	changed := w
	changed.Path = t.TempDir()
	reject(t, d, "watch", Request{Watch: changed, Confirm: true})
	must(t, d, "watch", Request{Watch: w, Confirm: true})
}

type brokenRemote struct{ Local }

func (l brokenRemote) Delete(context.Context, Node) error { return errors.New("offline") }
func (l brokenRemote) Upload(ctx context.Context, n Node, p string, r int64, progress Progress) (Node, error) {
	return n, errors.New("offline")
}
func TestRemoteFailureRetainsReference(t *testing.T) {
	t.Parallel()
	d := localDrive(t)
	src := put(t, filepath.Join(t.TempDir(), "x"), "v1")
	must(t, d, "upload", Request{Parent: "me", Paths: []string{src}})
	idle(t, d)
	prior := find(t, d, "me", "x")
	d.mu.Lock()
	d.remote = brokenRemote{}
	next := prior
	next.Hash = ""
	j := job("upload", next)
	j.Old = prior
	err := d.commit(j)
	d.mu.Unlock()
	check(t, err)
	idle(t, d)
	d.mu.Lock()
	failed := d.jobs[j.ID]
	d.mu.Unlock()
	if failed.Attempts != 1 || failed.Status != "failed" {
		t.Fatal(failed.Status, failed.Attempts)
	}
	confirmDelete(t, d, Request{ID: prior.ID, Confirm: true})
	d.mu.Lock()
	d.dispatch()
	blocked := d.pace.Next > time.Now().UnixMilli() && len(d.running) == 0
	expireBudget(d)
	d.mu.Unlock()
	if !blocked {
		t.Fatal("delete bypassed failure cooldown")
	}
	idle(t, d)
	if find(t, d, "me", "x") != prior {
		t.Fatal("lost prior version")
	}
}
func TestThumbnail(t *testing.T) {
	t.Parallel()
	d := localDrive(t)
	var img bytes.Buffer
	check(t, png.Encode(&img, image.NewRGBA(image.Rect(0, 0, 600, 300))))
	p := put(t, filepath.Join(t.TempDir(), "p.png"), img.String())
	must(t, d, "upload", Request{Paths: []string{p}, Parent: "me"})
	idle(t, d)
	n := find(t, d, "me", "p.png")
	wait(t, func() bool { return exists(d.cache(n, ".thumb.jpg")) })
	rec := httptest.NewRecorder()
	d.ServeMedia(rec, httptest.NewRequest("GET", "/media?id="+n.ID+"&v=thumb", nil))
	cfg, _, err := image.DecodeConfig(rec.Body)
	check(t, err)
	if cfg.Width != 256 || cfg.Height != 128 {
		t.Fatal(cfg)
	}
}
func TestImportReadOnly(t *testing.T) {
	t.Parallel()
	d := localDrive(t)
	path := filepath.Join(t.TempDir(), "v1.db")
	db, e := sql.Open("sqlite", path)
	check(t, e)
	_, e = db.Exec(`CREATE TABLE task_history(id INTEGER,task_type TEXT,description TEXT,file_size TEXT,status TEXT,created_time TEXT);
 INSERT INTO task_history VALUES(4,'upload','A','7 B','failed','2026-01-02 00:00:00');
 CREATE TABLE daily_upload_log(id INTEGER,file_size INTEGER,upload_time TEXT);
 INSERT INTO daily_upload_log VALUES(1,123,datetime('now','+8 hours'));
 CREATE TABLE users(tg_id INTEGER); INSERT INTO users VALUES(87);
 CREATE TABLE directories(id INTEGER,name TEXT,parent_id INTEGER,channel_id TEXT,is_sync INTEGER);
 INSERT INTO directories VALUES (1,'Saved Messages',0,'me',0),(2,'Archive',0,'-100777',0),(3,'Books',1,NULL,0);
 CREATE TABLE files(id INTEGER,directory_id INTEGER,file_id TEXT,message_id INTEGER,chat_id INTEGER,original_name TEXT,display_name TEXT,file_size INTEGER,upload_time TEXT);
 INSERT INTO files VALUES (1,2,'123',4,-100777,'a.txt','A file.txt',7,'2026-01-02 00:00:00'),(2,3,'234',5,87,'b.txt',NULL,3,'2026-01-02 00:00:00');`)
	check(t, e)
	check(t, db.Close())
	before, e := os.ReadFile(path)
	check(t, e)
	q := Request{Token: "42", Path: path}
	reject(t, d, "import", q)
	q.Token = "87"
	if must(t, d, "import", q)["Bytes"] != int64(10) || must(t, d, "list", Request{})["Total"] != 1 {
		t.Fatal("dry run changed data")
	}
	q.Confirm = true
	must(t, d, "import", q)
	if must(t, d, "import", q)["New"] != 0 || find(t, d, "legacy-d2", "A file.txt").Chat != "777" || find(t, d, "legacy-d3", "b.txt").Chat != "me" {
		t.Fatal("migration")
	}
	reject(t, d, "move", Request{ID: "legacy-f2", Parent: "me"})
	reject(t, d, "mkdir", Request{Parent: "legacy-d3", Name: "new"})
	reject(t, d, "delete", Request{ID: "legacy-f1", Confirm: true})
	reject(t, d, "job", Request{ID: "legacy-j4", Mode: "retry"})
	if must(t, d, "summary", Request{})["Count"] != 1 {
		t.Fatal("duplicated or missed usage")
	}
	after, e := os.ReadFile(path)
	check(t, e)
	if !bytes.Equal(before, after) {
		t.Fatal("source modified")
	}
}
func TestPathAndDateBoundaries(t *testing.T) {
	for _, bad := range []string{"", "..", "../x", "a/b", "a\\b", "nuL.txt", "LPT3", "bad.", "a:*"} {
		if validName(bad) {
			t.Fatal(bad)
		}
	}
	if date(16*3600-1) != "1970-01-01" || date(16*3600) != "1970-01-02" {
		t.Fatal("day rollover")
	}
}
func TestTenThousandFiles(t *testing.T) {
	t.Parallel()
	d := localDrive(t)
	data := make([]any, 10000)
	for i := range data {
		data[i] = Node{ID: ID(), Name: fmt.Sprintf("文档备份 %05d", i), Parent: "me", Time: now()}
	}
	d.mu.Lock()
	e := d.commit(data...)
	d.mu.Unlock()
	check(t, e)
	start := time.Now()
	page := must(t, d, "list", Request{Parent: "me", Offset: 9900})
	elapsed := time.Since(start)
	start = time.Now()
	hits := must(t, d, "list", Request{Text: "备份 012"})
	t.Logf("10000 files: page %v, search %v", elapsed, time.Since(start))
	if len(page["Items"].([]Node)) != 100 || hits["Total"] != 100 {
		t.Fatal("pagination/search")
	}
}

func TestExcludeProfileFromTransfers(t *testing.T) {
	base := t.TempDir()
	d, err := OpenAccount(base, "local", Local{Dir: filepath.Join(base, "vault")})
	check(t, err)
	defer d.Close()
	private := put(t, filepath.Join(base, "other", "session"), "fixture")
	reject(t, d, "upload", Request{Parent: "me", Paths: []string{private}})
	reject(t, d, "watch", Request{Watch: Watch{Name: "bad", Path: filepath.Dir(private), Unit: "h", Every: 1}})
}

func TestLateDeletionGuard(t *testing.T) {
	root := t.TempDir()
	src := put(t, filepath.Join(root, "reappeared.txt"), "new copy")
	file := Node{ID: "f", Parent: "w", Local: src, Sync: true}
	d := &Drive{watches: map[string]Watch{"w": {Path: root, Mirror: true}}, nodes: map[string]Node{"w": {ID: "w", Dir: true, Sync: true}, "f": file}}
	j := job("delete", file)
	j.Watch = "w"
	if _, err := d.blocked(j); err == nil {
		t.Fatal("would remove a reappeared file")
	}
	check(t, os.Remove(src))
	if wait, err := d.blocked(j); wait || err != nil {
		t.Fatal(err)
	}
	d.watches["w"] = Watch{Path: filepath.Join(root, "missing"), Mirror: true}
	if _, err := d.blocked(j); err == nil {
		t.Fatal("would delete after disconnect")
	}
}

func TestSyncReportsOldVersionCleanup(t *testing.T) {
	d, e := Open(t.TempDir(), nil)
	check(t, e)
	defer d.Close()
	w := Watch{ID: ID(), Batch: ID(), Total: 1, State: "queued"}
	old := Node{Parent: w.ID, ID: ID(), Name: "version.txt", FileID: "old", Msg: 21, Chat: "123"}
	next := old
	next.FileID = "new"
	next.Msg = 22
	j := job("upload", next)
	j.Status, j.Auto, j.Watch, j.Day, j.Old = "running", true, w.ID, w.Batch, old
	check(t, d.commit(w, j, old))
	d.complete(j, next, nil)
	var cleanup Job
	for _, task := range d.jobs {
		if task.Kind == "cleanup" {
			cleanup = task
		}
	}
	if v := d.watches[w.ID]; v.State != "queued" || v.Total != 2 || v.Done != 1 || cleanup.Watch != w.ID || !cleanup.Auto || cleanup.Item.Msg != 21 {
		t.Fatal("watch was completed before old version was removed", v)
	}
	d.cfg.Retry = 0
	cleanup.Attempts = 1
	d.complete(cleanup, old, errors.New("cleanup failed"))
	if v := d.watches[w.ID]; v.State != "failed" || v.Error == "" {
		t.Fatal("cleanup failure not reported", v)
	}
	check(t, d.jobAction(Request{ID: cleanup.ID, Mode: "retry"}))
	d.complete(d.jobs[cleanup.ID], old, nil)
	if v := d.watches[w.ID]; v.State != "done" || v.Done != 2 || v.Total != 2 || d.nodes[next.ID].Msg != 22 {
		t.Fatal("retry damaged new version", v)
	}
}
