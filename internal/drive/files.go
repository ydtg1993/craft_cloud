package drive

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

// Older records have no caption mode. Their Telegram caption followed the display name.
func (n Node) Description() string {
	switch n.CaptionMode {
	case "custom":
		return n.Caption
	case "template":
		return strings.ReplaceAll(n.Caption, "{name}", n.Name)
	default:
		return n.Name
	}
}
func (n Node) checkCaption() error {
	if len(utf16.Encode([]rune(n.Description()))) > 1024 {
		return errors.New("文件描述超过 1024 个字符，请缩短后再试")
	}
	return nil
}
func (d *Drive) conflicts(j Job, id string) bool {
	return j.Kind != "avatar" && j.holds() && (d.under(j.Item.ID, id) || d.under(j.Item.Parent, id) || (j.Kind == "delete" || j.Kind == "leave" || j.Kind == "rmdir") && d.under(id, j.Item.ID))
}
func (d *Drive) busy(id string) bool { return d.busyExcept(id, "") }
func (d *Drive) busyExcept(id, except string) bool {
	if id == "" {
		return false
	}
	for jobID := range d.index.held {
		j := d.jobs[jobID]
		// A photo only changes Telegram metadata. The new directory can
		// already be used while this job waits for its send slot.
		if j.Kind == "avatar" || j.ID == except {
			continue
		}
		if d.conflicts(j, id) {
			return true
		}
	}
	return d.scanning[d.root(id).ID] != nil
}
func (d *Drive) taken(parent, name, except string) bool {
	if n := d.child(parent, name); n.ID != "" && n.ID != except {
		return true
	}
	for jobID := range d.index.held {
		j := d.jobs[jobID]
		if j.holds() && j.Kind != "download" && j.Kind != "avatar" && j.Item.Parent == parent && strings.EqualFold(name, j.Item.Name) && j.Item.ID != except {
			return true
		}
	}
	return false
}
func (d *Drive) mutate(op string, q Request) error {
	var changes []any
	if op == "mkdir" {
		if !validName(q.Name) || d.taken(q.Parent, q.Name, "") {
			return errors.New("名称无效或已存在")
		}
		n := Node{ID: ID(), Parent: q.Parent, Name: q.Name, Time: now(), Dir: true}
		if q.Parent == "" {
			return d.commit(job("create", n))
		}
		if !d.nodes[q.Parent].Dir || d.nodes[q.Parent].Imported || d.root(q.Parent).Sync || d.root(q.Parent).ReadOnly || d.busy(q.Parent) {
			return errors.New("目录受保护或正忙")
		}
		return d.commit(n)
	}
	if len(q.IDs) == 0 {
		q.IDs = []string{q.ID}
	}
	moved := map[string]bool{}
	for i, id := range q.IDs {
		n, ok := d.nodes[id]
		if !ok || id == "me" || d.busy(id) {
			return errors.New("项目受保护、不存在或正在使用")
		}
		root := d.root(id)
		if root.Sync && n.Parent != "" && op != "caption" {
			return errors.New("请在本地同步目录中操作")
		}
		if n.Linked != "" || n.Recalled || root.ReadOnly {
			return errors.New("关联目录和找回的文件受保护")
		}
		if n.Imported {
			return errors.New("迁移的旧项目受保护，仅允许读取")
		}
		switch op {
		case "caption":
			if n.Dir || len(q.IDs) != 1 || (q.Mode != "custom" && q.Mode != "name") {
				return errors.New("请选择一个可编辑的文件")
			}
			old := n
			n.CaptionMode = q.Mode
			n.Caption = q.Text
			if q.Mode == "name" {
				n.Caption = ""
			}
			if err := n.checkCaption(); err != nil {
				return err
			}
			if n == old {
				return nil
			}
			j := job("caption", n)
			j.Old = old
			changes = append(changes, j)
		case "rename":
			name := q.Name
			if len(q.IDs) > 1 {
				name += fmt.Sprintf("-%03d", i+1) + filepath.Ext(n.Name)
			}
			if !validName(name) || d.taken(n.Parent, name, n.ID) {
				return errors.New("名称无效或已存在")
			}
			old := n
			n.Name = name
			if !n.Dir {
				if err := n.checkCaption(); err != nil {
					return err
				}
			}
			if n.Dir && n.Parent != "" {
				changes = append(changes, n)
			} else {
				j := job("rename", n)
				j.Old = old
				changes = append(changes, j)
			}
		case "move":
			if moved[strings.ToLower(n.Name)] {
				return errors.New("同名文件，不能移动到同一目录")
			}
			moved[strings.ToLower(n.Name)] = true
			if n.Parent == "" || !d.nodes[q.Parent].Dir || d.nodes[q.Parent].Imported || d.under(q.Parent, n.ID) || d.root(q.Parent).ID != root.ID || d.busy(q.Parent) || d.taken(q.Parent, n.Name, id) {
				return errors.New("目标目录无效、重名、跨频道或目录循环")
			}
			n.Parent = q.Parent
			changes = append(changes, n)
		case "repair":
			if !q.Confirm || !n.Dir || n.Parent != "" || n.Imported || n.ID == "me" {
				return errors.New("请选择可修复的频道根")
			}
			j := job("create", n)
			j.Old = n
			j.Item.Chat = ""
			j.Item.HistoryBefore, j.Item.HistoryAfter, j.Item.HistoryMax = 0, 0, 0
			changes = append(changes, j)
		}
	}
	return d.commit(changes...)
}

type source struct {
	path, rel string
	info      fs.FileInfo
}

func collect(ctx context.Context, path string, folder bool) ([]source, error) {
	var out []source
	err := filepath.WalkDir(path, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if e.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("不跟随符号链接 · %s", e.Name())
		}
		info, err := e.Info()
		if err != nil {
			return err
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			return errors.New("不支持的文件类型")
		}
		if !validName(e.Name()) {
			return fmt.Errorf("文件名不受支持 · %s", e.Name())
		}
		base := filepath.Dir(path)
		if folder {
			base = path
		}
		rel, err := filepath.Rel(base, p)
		if err != nil {
			return err
		}
		if rel != "." {
			out = append(out, source{p, rel, info})
		}
		return nil
	})
	return out, err
}

// The directory tree is authoritative. A client or queued job can only
// require a matching binding, never override the destination. Caller holds mu.
func (d *Drive) uploadChat(parent, watch, expected string) (string, error) {
	dir := d.nodes[parent]
	root := d.root(parent)
	if !dir.Dir || !root.Dir || root.Parent != "" || dir.Imported || root.Imported ||
		root.Sync != (watch != "") || watch != "" && root.ID != watch {
		return "", errors.New("请选择普通目录或收藏夹")
	}
	if root.ReadOnly {
		return "", errors.New("没有向此会话上传文件的权限")
	}
	if watch == "" && d.scanning[root.ID] != nil && d.historyNames == nil {
		return "", errors.New("正在读取首批消息，请稍后再上传")
	}
	if root.Chat == "" || (root.ID == "me") != (root.Chat == "me") {
		return "", errors.New("频道未绑定，请先修复")
	}
	if expected != "" && root.Chat != expected {
		return "", errors.New("目录对应的频道已更改，请在目标目录重新选择文件")
	}
	if d.targetChanging(parent) {
		return "", errors.New("目标正在更改")
	}
	return root.Chat, nil
}

func (d *Drive) targetChanging(parent string) bool {
	for jobID := range d.index.held {
		j := d.jobs[jobID]
		switch j.Kind {
		case "delete", "rmdir", "leave", "create":
			if d.under(parent, j.Item.ID) {
				return true
			}
		}
	}
	return false
}

func (d *Drive) upload(q Request) (Map, error) {
	d.mu.Lock()
	chat, err := d.uploadChat(q.Parent, "", q.ExpectedChat)
	flat := d.cfg.Flat
	d.mu.Unlock()
	if err != nil {
		return nil, err
	}
	var files []source
	for _, path := range q.Paths {
		canonical, e := filepath.EvalSymlinks(path)
		if e != nil {
			return nil, e
		}
		if overlap(canonical, d.privateDir) {
			return nil, errors.New("请不要上传 CraftCloud 的应用数据目录")
		}
		a, e := collect(d.ctx, filepath.Clean(path), false)
		if e != nil {
			return nil, e
		}
		files = append(files, a...)
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	// A large directory walk can outlive a channel repair.
	if _, err := d.uploadChat(q.Parent, "", chat); err != nil {
		return nil, err
	}
	dirs := map[string]string{".": q.Parent}
	seen := map[string]bool{}
	for _, n := range d.nodes {
		if !n.Dir && n.Original != "" {
			seen[n.Parent+"/"+strings.ToLower(n.Original)] = true
		}
	}
	var changes []any
	var added []Node
	bundle := ID()
	var skipped []string
	for _, f := range files {
		if flat && f.info.IsDir() {
			continue
		}
		parent := dirs[filepath.Dir(f.rel)]
		if flat {
			parent = q.Parent
		}
		if parent == "" {
			return nil, errors.New("目录冲突")
		}
		name := f.info.Name()
		key := parent + "/" + strings.ToLower(name)
		if f.info.IsDir() {
			if n := d.child(parent, name); n.Dir && !n.Imported {
				if d.targetChanging(n.ID) {
					return nil, errors.New("目标正在更改")
				}
				dirs[f.rel] = n.ID
				continue
			}
		}
		if seen[key] || d.taken(parent, name, "") || !f.info.IsDir() && f.info.Size() > int64(d.cfg.SingleGB*(1<<30)) {
			skipped = append(skipped, f.rel)
			continue
		}
		seen[key] = true
		n := Node{ID: ID(), Parent: parent, Name: name, Original: name, Time: now(), Dir: f.info.IsDir()}
		if n.Dir {
			dirs[f.rel] = n.ID
			changes = append(changes, n)
			continue
		}
		n.Chat = chat
		n.Local = f.path
		n.Modified = f.info.ModTime().UnixNano()
		n.Size = f.info.Size()
		if q.Mode == "custom" {
			n.CaptionMode = "custom"
			n.Caption = q.Text
		}
		if err := n.checkCaption(); err != nil {
			return nil, err
		}
		added = append(added, n)
		j := job("upload", n)
		j.Bundle = bundle
		changes = append(changes, j)
	}
	if len(added) > 0 {
		if e := d.quota(added, ""); e != nil {
			return nil, e
		}
	}
	return Map{"Added": len(added), "Skipped": skipped}, d.commit(changes...)
}
func (d *Drive) download(q Request) error {
	if q.Path == "" {
		return errors.New("请选择保存目录")
	}
	changes := []any{}
	seen := map[string]bool{}
	for _, id := range q.IDs {
		n, ok := d.nodes[id]
		if !ok {
			return errors.New("文件不存在")
		}
		if d.removing(id) {
			return errors.New("目录或文件正在移除")
		}
		for _, f := range d.nodes {
			if !d.under(f.ID, id) || seen[f.ID] {
				continue
			}
			seen[f.ID] = true
			trail := d.trail(f.ID)
			var part string
			include := false
			for _, a := range trail {
				if a.ID == id {
					include = true
				}
				if include {
					if !validName(a.Name) {
						return errors.New("路径无效")
					}
					part = filepath.Join(part, a.Name)
				}
			}
			if !filepath.IsLocal(part) {
				return errors.New("无效的相对路径")
			}
			path := filepath.Join(q.Path, part)
			if q.Mode == "save" && !n.Dir && len(q.IDs) == 1 {
				path = q.Path
			} else {
				for p := path; p != filepath.Clean(q.Path); p = filepath.Dir(p) {
					if st, e := os.Lstat(p); e == nil && st.Mode()&os.ModeSymlink != 0 {
						return errors.New("目录包含符号链接")
					}
					if filepath.Dir(p) == p {
						return errors.New("目标越界")
					}
				}
			}
			if f.Dir {
				if err := os.MkdirAll(path, 0700); err != nil {
					return err
				}
				continue
			}
			j := job("download", f)
			j.Path = path
			changes = append(changes, j)
		}
	}
	return d.commit(changes...)
}
