package drive

import (
	"database/sql"
	"errors"
	"fmt"
	"go.yaml.in/yaml/v3"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Import only a closed, consistent v1 database. The source is never opened for writing.
func (d *Drive) importV1(q Request) (Map, error) {
	path, err := filepath.Abs(q.Path)
	if err != nil {
		return nil, err
	}
	if exists(path+"-wal") || exists(path+"-journal") {
		return nil, errors.New("请退出旧版并选择完整 SQLite 备份，当前库有未合并日志")
	}
	p := filepath.ToSlash(path)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	u := url.URL{Scheme: "file", Path: p, RawQuery: "mode=ro&immutable=1"}
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, err
	}
	defer db.Close()
	var count int
	var uid string
	if err = db.QueryRow("SELECT count(*),coalesce(cast(min(tg_id) as text),'') FROM users").Scan(&count, &uid); err != nil {
		return nil, err
	}
	if count != 1 || q.Token != uid {
		return nil, errors.New("旧库账号归属不唯一或与当前 Telegram 账号不符，停止导入")
	}
	rows, e := db.Query("SELECT id,name,coalesce(parent_id,0),coalesce(channel_id,''),coalesce(is_sync,0) FROM directories")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	dirs := map[int]Node{}
	parents := map[int]int{}
	for rows.Next() {
		var id, parent int
		var n Node
		if e = rows.Scan(&id, &n.Name, &parent, &n.Chat, &n.Sync); e != nil {
			return nil, e
		}
		n.ID = fmt.Sprintf("legacy-d%d", id)
		n.Dir = true
		n.Imported = true
		if parent == 0 && n.Chat == "me" {
			n.ID = "me"
		}
		n.Chat = strings.TrimPrefix(n.Chat, "-100")
		dirs[id] = n
		parents[id] = parent
	}
	if e = rows.Err(); e != nil {
		return nil, e
	}
	rows.Close()
	var data []Node
	for id, n := range dirs {
		if !validName(n.Name) {
			return nil, errors.New("旧库中存在不兼容的目录名")
		}
		root := id
		steps := 0
		for parents[root] != 0 {
			root = parents[root]
			steps++
			if steps > len(dirs) || dirs[root].ID == "" {
				return nil, errors.New("旧库有目录循环或孤立目录")
			}
		}
		n.Parent = dirs[parents[id]].ID
		n.Chat = dirs[root].Chat
		dirs[id] = n
		if n.ID != "me" {
			data = append(data, n)
		}
	}
	rows, e = db.Query(`SELECT id,coalesce(directory_id,0),file_id,coalesce(message_id,0),cast(chat_id as text),coalesce(original_name,''),coalesce(nullif(display_name,''),original_name,''),coalesce(file_size,0),coalesce(upload_time,'') FROM files`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var total int64
	var files int
	for rows.Next() {
		var id, parent int
		var n Node
		var stamp string
		if e = rows.Scan(&id, &parent, &n.FileID, &n.Msg, &n.Chat, &n.Original, &n.Name, &n.Size, &stamp); e != nil {
			return nil, e
		}
		if !validName(n.Name) || n.Msg <= 0 || dirs[parent].ID == "" && parent != 0 {
			return nil, errors.New("旧文件记录缺少名称、消息或所属目录，已停止")
		}
		n.ID = fmt.Sprintf("legacy-f%d", id)
		n.Parent = dirs[parent].ID
		n.Imported = true
		if parent == 0 {
			n.Parent = "me"
		}
		if n.Chat == uid || n.Chat == "me" {
			n.Chat = "me"
		} else {
			n.Chat = strings.TrimPrefix(n.Chat, "-100")
		}
		t, _ := time.ParseInLocation("2006-01-02 15:04:05", stamp, time.FixedZone("UTC+8", 28800))
		n.Time = t.Unix()
		data = append(data, n)
		files++
		total += n.Size
	}
	if e = rows.Err(); e != nil {
		return nil, e
	}
	history, logs, err := legacyHistory(db)
	if err != nil {
		return nil, err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	changes := []any{}
	names := map[string]bool{}
	for _, n := range data {
		if prior, ok := d.nodes[n.ID]; ok {
			if prior != n {
				return nil, errors.New("旧记录与已导入版本不同，请先核对")
			}
			continue
		}
		key := n.Parent + "/" + strings.ToLower(n.Name)
		if names[key] || d.taken(n.Parent, n.Name, "") {
			return nil, fmt.Errorf("同名冲突 · %s", n.Name)
		}
		names[key] = true
		changes = append(changes, n)
	}
	for _, j := range history {
		if _, ok := d.jobs[j.ID]; !ok {
			changes = append(changes, j)
		}
	}
	report := Map{"Files": files, "Directories": len(data) - files, "History": len(history), "Bytes": total, "New": len(changes)}
	for _, row := range logs {
		changes = append(changes, row)
	}
	if !q.Confirm {
		return report, nil
	}
	if q.Mode == "prefs" {
		var cfg struct {
			Language string
			Theme    string
			Download string `yaml:"download_path"`
			View     string `yaml:"view_mode"`
			Retry    *int   `yaml:"upload_retry_times"`
			Parallel int    `yaml:"max_concurrent_uploads"`
			Limit    struct {
				Enabled bool
				Single  float64 `yaml:"max_single_file_size_gb"`
				GB      float64 `yaml:"max_daily_size_gb"`
				Files   int     `yaml:"max_daily_files"`
			} `yaml:"upload_limit_settings"`
		}
		b, e := os.ReadFile(filepath.Join(filepath.Dir(path), "..", "config", "config.yaml"))
		if e != nil {
			return nil, e
		}
		if e = yaml.Unmarshal(b, &cfg); e != nil {
			return nil, e
		}
		s := d.cfg
		s.Auto = false
		if supportedLanguage(cfg.Language) {
			s.Lang = cfg.Language
		}
		if cfg.Theme != "" {
			s.Theme = cfg.Theme
		}
		if cfg.Download != "" {
			s.Download = cfg.Download
		}
		if cfg.View == "icon" {
			s.View = "grid"
		}
		if cfg.View == "list" {
			s.View = "list"
		}
		if cfg.Retry != nil && *cfg.Retry >= 0 && *cfg.Retry <= 10 {
			s.Retry = *cfg.Retry
		}
		if cfg.Parallel > 0 && cfg.Parallel <= 10 {
			s.Concurrency = cfg.Parallel
		}
		if cfg.Limit.GB > 0 && cfg.Limit.Files > 0 && cfg.Limit.Single > 0 {
			s.Limit = cfg.Limit.Enabled
			s.DailyGB = cfg.Limit.GB
			s.SingleGB = cfg.Limit.Single
			s.DailyFiles = cfg.Limit.Files
		}
		changes = append(changes, s)
	}
	return report, d.commit(changes...)
}

func supportedLanguage(s string) bool {
	switch s {
	case "zh", "en", "fr", "de", "ru", "ko":
		return true
	}
	return false
}

// Import only terminal records. Legacy tasks must never be re-executed.
func legacyHistory(db *sql.DB) ([]Job, []usage, error) {
	var tasks []Job
	var logs []usage
	for _, table := range []string{"task_history", "daily_upload_log"} {
		var found int
		if err := db.QueryRow("SELECT count(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&found); err != nil {
			return nil, nil, err
		}
		if found == 0 {
			continue
		}
		if table == "task_history" {
			rows, e := db.Query(`SELECT id,task_type,coalesce(description,''),coalesce(file_size,''),status,coalesce(created_time,'') FROM task_history WHERE status IN ('completed','failed')`)
			if e != nil {
				return nil, nil, e
			}
			for rows.Next() {
				var id int
				var j Job
				var stamp string
				if e = rows.Scan(&id, &j.Kind, &j.Item.Name, &j.LegacySize, &j.Status, &stamp); e != nil {
					rows.Close()
					return nil, nil, e
				}
				j.ID = fmt.Sprintf("legacy-j%d", id)
				j.Archived = true
				if j.Status == "completed" {
					j.Status = "done"
					j.Progress = 100
				}
				if t, err := time.ParseInLocation("2006-01-02 15:04:05", stamp, time.FixedZone("UTC+8", 28800)); err == nil {
					j.Time = t.UnixMilli()
				}
				tasks = append(tasks, j)
			}
			rows.Close()
			if e = rows.Err(); e != nil {
				return nil, nil, e
			}
		} else {
			rows, e := db.Query("SELECT id,file_size,substr(upload_time,1,10) FROM daily_upload_log WHERE upload_time IS NOT NULL")
			if e != nil {
				return nil, nil, e
			}
			for rows.Next() {
				var id int
				var u usage
				if e = rows.Scan(&id, &u.size, &u.day); e != nil {
					rows.Close()
					return nil, nil, e
				}
				if u.size < 0 {
					rows.Close()
					return nil, nil, errors.New("旧版上传用量无效")
				}
				u.id = fmt.Sprintf("legacy-u%d", id)
				logs = append(logs, u)
			}
			rows.Close()
			if e = rows.Err(); e != nil {
				return nil, nil, e
			}
		}
	}
	return tasks, logs, nil
}
