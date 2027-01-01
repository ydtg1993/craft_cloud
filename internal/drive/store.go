package drive

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	_ "modernc.org/sqlite"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type Remote interface {
	Create(context.Context, string) (string, error)
	Rename(context.Context, Node, string) error
	Delete(context.Context, Node) error
	Upload(context.Context, Node, string, int64, Progress) (Node, error)
	Download(context.Context, Node, string, Progress) error
}
type Progress func(done, total int64)
type Node struct {
	Linked                                                string `json:",omitempty"`
	Recalled, ReadOnly                                    bool   `json:",omitempty"`
	HistoryBefore, HistoryAfter, HistoryMax               int    `json:",omitempty"`
	Caption, CaptionMode                                  string
	ID, Parent, Name, Original, Chat, FileID, Hash, Local string
	Dir, Sync, Imported, Thumb                            bool
	Size, Time, Modified                                  int64
	Msg                                                   int
}
type Settings struct {
	BatchSize, WindowLimit         int
	Theme, Lang, View, Download    string
	Retry, Concurrency, DailyFiles int
	DailyGB, SingleGB              float64
	Limit, Auto, Flat              bool
}
type Request struct {
	JobRev                                                      int64
	Scope, Session                                              string
	Targets                                                     map[string]string
	ExpectedChat                                                string
	ID, Parent, Name, Path, Text, Start, End, Sort, Mode, Token string
	IDs, Paths                                                  []string
	Offset                                                      int
	Confirm                                                     bool
	Settings                                                    Settings
	Watch                                                       Watch
}
type Map = map[string]any
type Drive struct {
	index          jobIndex
	stats          *libraryStats
	previewRemoval removalPreview
	mirrors        map[string]*mirrorPreview
	historyNames   libraryNames
	catalog        map[string]Conversation
	recall         RecallStatus
	mu             sync.Mutex
	db             *sql.DB
	path           string
	privateDir     string
	ctx            context.Context
	cancel         context.CancelFunc
	wg             sync.WaitGroup
	remote         Remote
	cfg            Settings
	nodes          map[string]Node
	jobs           map[string]Job
	watches        map[string]Watch
	stopped        map[string]Watch
	running        map[string]context.CancelFunc
	scanning       map[string]context.CancelFunc
	progress       map[string]int
	rev            int64
	downloaded     int64
	hidden         bool
	pace           pacing
	pacingActive   bool
	workers        int
	media          chan string
	generating     bool
}

func ID() string { var b [16]byte; rand.Read(b[:]); return hex.EncodeToString(b[:]) }
func now() int64 { return time.Now().Unix() }

var driveZone = time.FixedZone("UTC+8", 8*60*60)

func date(t int64) string {
	return time.Unix(t, 0).In(driveZone).Format(time.DateOnly)
}

// A date without a clock still selects the whole day for older clients.
func filterBound(value string, end bool) (int64, error) {
	if value == "" {
		return 0, nil
	}
	if len(value) == len(time.DateOnly) {
		if end {
			value += " 23:59:59"
		} else {
			value += " 00:00:00"
		}
	}
	t, err := time.ParseInLocation(time.DateTime, value, driveZone)
	if err != nil || t.Year() < 1 || t.Format(time.DateTime) != value {
		return 0, errors.New("请输入有效的日期和时间（YYYY-MM-DD HH:mm:ss）")
	}
	return t.Unix(), nil
}
func validName(s string) bool {
	if s == "" || s == "." || s == ".." || len(s) > 255 || s != strings.TrimSpace(s) || strings.HasSuffix(s, ".") || strings.ContainsAny(s, "/\\:*?\"<>|") || strings.IndexFunc(s, func(r rune) bool { return r < 32 }) >= 0 {
		return false
	}
	return filepath.IsLocal(s) && !reserved(strings.ToUpper(strings.Split(s, ".")[0]))
}
func reserved(s string) bool {
	return s == "CON" || s == "PRN" || s == "NUL" || s == "AUX" || ((strings.HasPrefix(s, "COM") || strings.HasPrefix(s, "LPT")) && len(s) == 4 && s[3] >= '1' && s[3] <= '9')
}
func OpenAccount(base, id string, remote Remote) (*Drive, error) {
	return openDrive(filepath.Join(base, "accounts", id), base, remote)
}
func Open(dir string, remote Remote) (*Drive, error) {
	return openDrive(dir, dir, remote)
}
func openDrive(dir, privateDir string, remote Remote) (*Drive, error) {
	if err := os.MkdirAll(filepath.Join(dir, "cache"), 0700); err != nil {
		return nil, err
	}
	// Outgoing snapshots never contain state needed to retry. Discard only
	// our private temporary files left by an interrupted upload.
	outgoing := filepath.Join(dir, "outgoing")
	if err := os.MkdirAll(outgoing, 0700); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(outgoing)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if id, ok := strings.CutSuffix(entry.Name(), ".part"); ok && len(id) == 32 && safeID(id) && !entry.IsDir() {
			if e := os.Remove(filepath.Join(outgoing, entry.Name())); e != nil && !errors.Is(e, os.ErrNotExist) {
				return nil, e
			}
		}
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, "drive.db"))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	ctx, cancel := context.WithCancel(context.Background())
	if p, e := filepath.EvalSymlinks(privateDir); e == nil {
		privateDir = p
	}
	home, _ := os.UserHomeDir()
	d := &Drive{mirrors: map[string]*mirrorPreview{}, ctx: ctx, cancel: cancel, db: db, path: dir, privateDir: privateDir, remote: remote, rev: 1, media: make(chan string, 256),
		cfg:   Settings{Theme: "light", Lang: "zh", View: "grid", Download: filepath.Join(home, "Downloads"), Retry: 3, Concurrency: 3, DailyFiles: 800, DailyGB: 200, SingleGB: 1.8, Limit: true, BatchSize: 5, WindowLimit: defaultWindowLimit},
		nodes: map[string]Node{}, jobs: map[string]Job{}, watches: map[string]Watch{}, stopped: map[string]Watch{}, running: map[string]context.CancelFunc{}, scanning: map[string]context.CancelFunc{}, progress: map[string]int{}}
	if err = d.init(); err != nil {
		cancel()
		db.Close()
		return nil, err
	}
	if remote != nil {
		d.wg.Add(2)
		go d.loop()
		go d.mediaLoop()
	}
	return d, nil
}
func (d *Drive) Interrupt() { d.cancel() }
func (d *Drive) Close()     { d.cancel(); d.wg.Wait(); d.db.Close() }
func (d *Drive) init() error {
	var version int
	if err := d.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version > 2 {
		return errors.New("数据库来自较新版本，请升级 CraftCloud")
	}
	_, err := d.db.Exec(`PRAGMA journal_mode=WAL; PRAGMA synchronous=FULL; PRAGMA busy_timeout=5000;
 CREATE TABLE IF NOT EXISTS records(kind TEXT,id TEXT,body TEXT NOT NULL,PRIMARY KEY(kind,id));
 CREATE TABLE IF NOT EXISTS usage(id TEXT PRIMARY KEY,day TEXT,size INTEGER);
 CREATE INDEX IF NOT EXISTS usage_day ON usage(day);
 CREATE VIRTUAL TABLE IF NOT EXISTS names USING fts5(id UNINDEXED,name,original,tokenize='trigram');
`)
	if err != nil {
		return err
	}
	rows, err := d.db.Query("SELECT kind,id,body FROM records")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var k, id string
		var data []byte
		if err = rows.Scan(&k, &id, &data); err != nil {
			return err
		}
		switch k {
		case "node":
			var n Node
			err = json.Unmarshal(data, &n)
			d.nodes[id] = n
		case "job":
			var j Job
			err = json.Unmarshal(data, &j)
			d.jobs[id] = j
		case "watch", "stopped":
			var w Watch
			err = json.Unmarshal(data, &w)
			w.Running = false
			if w.Mirror && strings.HasPrefix(w.Error, "确认删除") {
				w.NeedsConfirmation = true
			}
			if k == "stopped" {
				d.stopped[id] = w
			} else {
				d.watches[id] = w
			}
		case "pace":
			err = json.Unmarshal(data, &d.pace)
		case "cfg":
			err = json.Unmarshal(data, &d.cfg)
		}
		if err != nil {
			return err
		}
	}
	if err = rows.Err(); err != nil {
		return err
	}
	d.rebuildJobs()
	if version < 2 {
		if err = d.reindex(); err != nil {
			return err
		}
	}
	changes := []any{}
	if _, ok := d.nodes["me"]; !ok {
		changes = append(changes, Node{ID: "me", Name: "Saved Messages", Dir: true, Chat: "me", Time: now()})
	}
	var interruptedUploads, interruptedDeletes, interruptedMetadata int
	for _, j := range d.jobs {
		// Older queued uploads only recorded the directory until their first send.
		if j.Kind == "upload" && j.holds() && j.Item.Chat == "" {
			j.Item.Chat = d.root(j.Item.Parent).Chat
			if j.Status != "running" && j.Item.Chat != "" {
				changes = append(changes, j)
			}
		}
		if j.Status == "running" {
			if d.controlled(j) {
				switch {
				case j.Kind == "upload":
					interruptedUploads++
				case j.messageDelete():
					interruptedDeletes++
				default:
					interruptedMetadata++
				}
			}
			j.Status = "queued"
			if d.controlled(j) || j.Kind == "upload" || j.Kind == "create" || j.Kind == "leave" || j.messageDelete() {
				j.Status = "review"
				j.Error = "上次操作中断，请先核对远端结果"
			}
			changes = append(changes, j)
		}
	}
	// A crash can leave only a start-time reservation. The remote write
	// may have completed just before shutdown. Count that batch at recovery
	// and persist the new cooldown atomically with the review state.
	if interruptedUploads+interruptedDeletes+interruptedMetadata > 0 {
		t := time.Now().UnixMilli()
		p := d.pace
		if interruptedUploads > 0 {
			p, _ = p.plan(t, d.cfg, interruptedUploads, 0, true)
		}
		if interruptedDeletes > 0 {
			p, _ = p.planDelete(t, d.cfg, interruptedDeletes, 0, true)
		}
		if interruptedMetadata > 0 {
			p, _ = p.planMetadata(t, d.cfg, 0, true)
		}
		changes = append(changes, p)
	}
	return d.commit(changes...)
}

func (d *Drive) reindex() error {
	_, e := d.db.Exec(`BEGIN;
 DELETE FROM names;
 INSERT INTO names(rowid,id,name,original) SELECT rowid,id,json_extract(body,'$.Name'),json_extract(body,'$.Original') FROM records WHERE kind='node';
 PRAGMA user_version=2;
 COMMIT;`)
	if e != nil {
		d.db.Exec("ROLLBACK")
	} else {
		d.rev++
	}
	return e
}

type remove struct{ kind, id string }
type usage struct {
	id, day string
	size    int64
}

// Commit file metadata, queue state, quotas and the search index together.
// The in-memory view changes only after SQLite commits successfully.
func (d *Drive) commit(changes ...any) error {
	if len(changes) == 0 {
		return nil
	}
	tx, err := d.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, v := range changes {
		var k, id string
		switch x := v.(type) {
		case usage:
			_, err = tx.Exec("INSERT OR IGNORE INTO usage VALUES(?,?,?)", x.id, x.day, x.size)
			if err != nil {
				return err
			}
			continue
		case Node:
			k, id = "node", x.ID
		case Job:
			k, id = "job", x.ID
		case Watch:
			k, id = "watch", x.ID
		case stoppedWatch:
			k, id = "stopped", x.ID
		case pacing:
			k, id = "pace", "account"
		case Settings:
			k, id = "cfg", "settings"
		case remove:
			k, id = x.kind, x.id
		default:
			return fmt.Errorf("invalid mutation %T", x)
		}
		if k == "node" {
			if _, err = tx.Exec("DELETE FROM names WHERE rowid=(SELECT rowid FROM records WHERE kind='node' AND id=?)", id); err != nil {
				return err
			}

		}
		if _, del := v.(remove); del {
			_, err = tx.Exec("DELETE FROM records WHERE kind=? AND id=?", k, id)
		} else {
			b, e := json.Marshal(v)
			if e != nil {
				return e
			}
			_, err = tx.Exec("INSERT OR REPLACE INTO records VALUES(?,?,?)", k, id, string(b))
		}
		if err != nil {
			return err
		}
		if n, ok := v.(Node); ok {
			if _, err = tx.Exec("INSERT INTO names(rowid,id,name,original) SELECT rowid,id,?,? FROM records WHERE kind='node' AND id=?", n.Name, n.Original, id); err != nil {
				return err
			}
		}
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	rebuild := false
	for _, v := range changes {
		switch x := v.(type) {
		case Node:
			d.stats = nil
			d.nodes[x.ID] = x
			if d.historyNames != nil && x.Parent == d.recall.ID {
				d.historyNames.reserve(x.Name)
			}
		case Job:
			if len(changes) > 128 {
				rebuild = true
			}
			if !rebuild {
				d.index.update(d.jobs[x.ID], x)
			}
			d.jobs[x.ID] = x
			if d.historyNames != nil && x.Kind == "upload" && x.Item.Parent == d.recall.ID && x.holds() {
				d.historyNames.reserve(x.Item.Name)
			}
		case Watch:
			d.watches[x.ID] = x
		case stoppedWatch:
			d.stopped[x.ID] = Watch(x)
		case pacing:
			d.pace = x
		case Settings:
			d.cfg = x
		case remove:
			switch x.kind {
			case "node":
				d.stats = nil
				delete(d.nodes, x.id)
			case "watch":
				delete(d.watches, x.id)
			case "stopped":
				delete(d.stopped, x.id)
			case "job":
				rebuild = true
				delete(d.jobs, x.id)
			}
		}
	}
	if rebuild {
		d.rebuildJobs()
	}
	d.rev++
	return nil
}
func (d *Drive) root(id string) Node {
	n := d.nodes[id]
	for i := 0; n.Parent != "" && i < len(d.nodes); i++ {
		n = d.nodes[n.Parent]
	}
	return n
}
func (d *Drive) under(id, parent string) bool {
	for i := 0; id != "" && i < len(d.nodes); i++ {
		if id == parent {
			return true
		}
		id = d.nodes[id].Parent
	}
	return false
}
func (d *Drive) child(id, name string) Node {
	for _, n := range d.nodes {
		if n.Parent == id && strings.EqualFold(n.Name, name) {
			return n
		}
	}
	return Node{}
}
func (d *Drive) trail(id string) []Node {
	r := []Node{}
	for id != "" && len(r) < len(d.nodes) {
		n, ok := d.nodes[id]
		if !ok {
			break
		}
		r = append([]Node{n}, r...)
		id = n.Parent
	}
	return r
}
func (d *Drive) list(q Request) (Map, error) {
	from, err := filterBound(q.Start, false)
	if err != nil {
		return nil, err
	}
	to, err := filterBound(q.End, true)
	if err != nil {
		return nil, err
	}
	if q.Start != "" && q.End != "" && from > to {
		return nil, errors.New("开始时间不能晚于结束时间")
	}
	var items []Node
	dirs := []Node{}
	paths := map[string]string{}
	key := strings.ToLower(strings.TrimSpace(q.Text))
	search := key != "" || q.Start != "" || q.End != ""
	var hits map[string]bool
	if len([]rune(key)) >= 3 {
		rows, e := d.db.Query(`SELECT id FROM names WHERE names MATCH ?`, `"`+strings.ReplaceAll(key, `"`, `""`)+`"`)
		if e == nil {
			hits = map[string]bool{}
			for rows.Next() {
				var id string
				if rows.Scan(&id) == nil {
					hits[id] = true
				}
			}
			if rows.Err() != nil {
				hits = nil
			}
			rows.Close()
		}
	}
	for _, n := range d.nodes {
		if n.Dir {
			dirs = append(dirs, n)
		}
		if !search {
			if n.Parent != q.Parent {
				continue
			}
		} else {
			if q.Start != "" && n.Time < from || q.End != "" && n.Time > to {
				continue
			}
			if hits != nil && !hits[n.ID] || key != "" && !strings.Contains(strings.ToLower(n.Name), key) && !strings.Contains(strings.ToLower(n.Original), key) {
				continue
			}
		}
		items = append(items, n)
	}
	sort.Slice(items, func(i, j int) bool {
		a, b := items[i], items[j]
		if a.Dir != b.Dir {
			return a.Dir
		}
		switch q.Sort {
		case "new", "old":
			if a.Time != b.Time {
				return (a.Time > b.Time) == (q.Sort == "new")
			}
		case "big", "small":
			if a.Size != b.Size {
				return (a.Size > b.Size) == (q.Sort == "big")
			}
		}
		x, y := strings.ToLower(a.Name), strings.ToLower(b.Name)
		if x == y {
			return a.ID < b.ID
		}
		if q.Sort == "za" {
			return x > y
		}
		return x < y
	})
	total := len(items)
	start := min(max(0, q.Offset), total)
	items = items[start:min(start+100, total)]
	for i, n := range items {
		if k := kind(n.Original); k == "image" || k == "video" {
			items[i].Thumb = exists(d.cache(n, ".thumb.jpg"))
		}
	}
	if search {
		for _, n := range items {
			for _, a := range d.trail(n.Parent) {
				paths[n.ID] += "/" + a.Name
			}
		}
	}
	return Map{"Items": items, "Total": total, "Trail": d.trail(q.Parent), "Dirs": dirs, "Paths": paths, "Rev": d.rev}, nil
}
func (d *Drive) used() (size int64, count int, err error) {
	err = d.db.QueryRow("SELECT coalesce(sum(size),0), count(*) FROM usage WHERE day=?", date(now())).Scan(&size, &count)
	return
}
func (d *Drive) summary(q Request) Map {
	size, count, _ := d.used()
	if len(d.jobs) != len(d.index.pending)+len(d.index.history) {
		d.rebuildJobs()
	}
	stats := d.libraryStats()
	watches := []Watch{}
	stopped := make(map[string]Watch)
	for _, id := range stats.syncRoots {
		if _, ok := d.watches[id]; ok {
			continue
		}
		n := d.nodes[id]
		w := d.stopped[id]
		w.ID, w.Path, w.Name = id, n.Local, n.Name
		if w.Every == 0 {
			w.LastJob = d.index.latest[id]
		}
		stopped[id] = w
	}
	jobs := []Job{}
	unchanged := q.Mode == "jobs" && q.JobRev != 0 && q.JobRev == d.index.revision
	if q.Mode == "jobs" && !unchanged {
		jobs = d.jobPage(q.Offset)
	}
	for id, w := range d.watches {
		w.Running = d.scanning[id] != nil
		w.Count, w.Bytes = stats.byRoot[id].count, stats.byRoot[id].bytes
		watches = append(watches, w)
	}
	for id, w := range stopped {
		w.Count, w.Bytes = stats.byRoot[id].count, stats.byRoot[id].bytes
		stopped[id] = w
	}
	sort.Slice(watches, func(i, j int) bool { return watches[i].ID < watches[j].ID })
	updates := map[string]int{}
	progress := map[string]int{}
	for key, value := range d.progress {
		if id, ok := strings.CutPrefix(key, "preview:"); ok {
			progress[id] = value
		} else if unchanged {
			updates[key] = value
		}
	}
	return Map{"Recall": d.recall, "Pacing": d.pacingStatus(time.Now().UnixMilli()), "Preview": progress, "Rev": d.rev, "Total": stats.total, "Downloaded": d.downloaded, "Today": size, "Count": count, "Active": len(d.index.pending), "Jobs": jobs, "JobCount": len(d.jobs), "JobRev": d.index.revision, "JobsUnchanged": unchanged, "JobProgress": updates, "Watches": watches, "Stopped": stopped, "Settings": d.cfg}
}
func (d *Drive) Hide(on bool)    { d.mu.Lock(); defer d.mu.Unlock(); d.hidden = on }
func (d *Drive) Prefs() Settings { d.mu.Lock(); defer d.mu.Unlock(); return d.cfg }
func (d *Drive) Do(op string, q Request) (any, error) {
	if d.remote == nil {
		switch op {
		case "list", "summary", "preview", "prefs", "clearCache", "reindex", "cancelPreview":
		default:
			return nil, errors.New("离线浏览期间，请先重新连接 Telegram")
		}
	}
	if op == "dialogs" {
		return d.dialogs()
	}
	if op == "preview" {
		return d.preview(q.ID)
	}
	if op == "upload" {
		return d.upload(q)
	}
	if op == "import" {
		return d.importV1(q)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	switch op {
	case "list":
		return d.list(q)
	case "summary":
		return d.summary(q), nil
	case "linkDialogs", "recall":
		return d.startRecall(q, op == "linkDialogs")
	case "unlink", "leave", "delete":
		return nil, d.queueRemoval(op, q)
	case "stopRecall", "stopDialogs":
		key := "recall"
		if op == "stopDialogs" {
			key = "dialogs"
		}
		if cancel := d.scanning[key]; cancel != nil {
			cancel()
		}
		return nil, nil
	case "dismissRecall":
		if d.scanning["recall"] == nil {
			d.recall = RecallStatus{}
		}
		return nil, nil
	case "resumeAccount":
		if !q.Confirm || !d.pace.Held {
			return nil, errors.New("请先在 Telegram 核对账号状态")
		}
		p := d.pace
		p.Held = false
		return nil, d.commit(p)
	case "reindex":
		return nil, d.reindex()
	case "clearCache":
		if d.generating || len(d.scanning) > 0 {
			return nil, errors.New("缓存正在使用")
		}
		entries, err := os.ReadDir(filepath.Join(d.path, "cache"))
		if err != nil {
			return nil, err
		}
		for _, f := range entries {
			if !f.IsDir() {
				if e := os.Remove(filepath.Join(d.path, "cache", f.Name())); e != nil {
					return nil, e
				}
			}
		}
		d.rev++
		return nil, nil
	case "impact":
		return d.impact(q)
	case "prefs":
		s := q.Settings
		if q.Mode == "settings" {
			// The header and workspace own these toggles. A stale form must not overwrite them.
			s.Theme, s.View, s.Auto = d.cfg.Theme, d.cfg.View, d.cfg.Auto
		}
		if !supportedLanguage(s.Lang) || (s.Theme != "light" && s.Theme != "dark") || (s.View != "list" && s.View != "grid") {
			return nil, errors.New("无效的显示选项")
		}
		if s.BatchSize < 1 || s.BatchSize > 10 || s.WindowLimit < 1 || s.WindowLimit > 60 {
			return nil, errors.New("请检查每组文件数和五分钟上限")
		}
		if s.Concurrency < 1 || s.Concurrency > 10 || s.Retry < 0 || s.Retry > 10 || s.SingleGB <= 0 || s.DailyGB <= 0 || s.DailyFiles < 1 {
			return nil, errors.New("请检查限制和并发参数")
		}
		if err := d.saveSettings(s); err != nil {
			return nil, err
		}
		return s, nil
	case "mkdir", "caption", "rename", "move", "repair":
		return nil, d.mutate(op, q)
	case "download":
		return nil, d.download(q)
	case "job":
		return nil, d.jobAction(q)
	case "watch":
		return d.saveWatch(q.Watch, q.Confirm)
	case "unwatch", "scan", "cancelScan":
		return nil, d.watchAction(op, q)
	case "cancelPreview":
		if cancel := d.scanning["preview:"+q.ID]; cancel != nil {
			cancel()
		}
		return nil, nil
	}
	return nil, errors.New("未知操作")
}
