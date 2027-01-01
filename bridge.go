package main

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"craftcloud/internal/desktop"
	"craftcloud/internal/drive"
	"craftcloud/internal/ffmpeg"
	tg "craftcloud/internal/telegram"
	"github.com/wailsapp/wails/v3/pkg/application"
)

type accounts struct {
	Active string
	Users  map[string]tg.Profile
}
type Bridge struct {
	mu         sync.RWMutex
	switchMu   sync.Mutex
	requests   sync.WaitGroup
	base       string
	accounts   accounts
	active     tg.Profile
	vault      *tg.Vault
	app        *application.App
	disk       *drive.Drive
	auth, info string
	session    string
	pass       chan string
	cancel     context.CancelFunc
	done       chan struct{}
	hidden     bool
}

func newBridge(base string) *Bridge {
	b := &Bridge{base: base, auth: "login"}
	data, err := os.ReadFile(filepath.Join(base, "accounts.json"))
	if err == nil {
		err = json.Unmarshal(data, &b.accounts)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		b.auth, b.info = "error", "无法读取本机账号列表，请检查数据目录"
		b.accounts = accounts{}
	}
	if b.accounts.Users == nil {
		b.accounts.Users = map[string]tg.Profile{}
	}
	return b
}

func (b *Bridge) persist(next accounts) error {
	p := filepath.Join(b.base, "accounts.json")
	data, e := json.Marshal(next)
	if e != nil {
		return e
	}
	if e = os.WriteFile(p+".tmp", data, 0600); e != nil {
		return e
	}
	if e = os.Rename(p+".tmp", p); e != nil {
		return e
	}
	b.accounts = next
	return nil
}

// Caller holds b.mu. Publish a saved profile only once both files are in place.
func (b *Bridge) remember(p tg.Profile) error {
	next := accounts{Active: p.ID, Users: maps.Clone(b.accounts.Users)}
	p.Saved = true
	next.Users[p.ID] = p
	return b.persist(next)
}

func (b *Bridge) retrySave(id string) error {
	b.switchMu.Lock()
	defer b.switchMu.Unlock()
	b.mu.RLock()
	v, p := b.vault, b.active
	online := b.auth == "ready" && b.info != "offline"
	b.mu.RUnlock()
	if !online || v == nil || id != p.ID {
		return errors.New("当前会话不可用")
	}
	if p.Saved && v.Saved() {
		return nil
	}
	// The system keyring may prompt the user. Keep auth polling responsive.
	if err := v.Activate(id); err != nil {
		return errors.New("请检查系统钥匙串和数据目录写入权限")
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.vault != v || b.auth != "ready" {
		return errors.New("当前会话不可用")
	}
	if err := b.remember(p); err != nil {
		b.active.Saved = false
		return errors.New("无法保存账号列表，请检查数据目录写入权限")
	}
	b.active.Saved = true
	return nil
}
func (b *Bridge) stop() {
	b.mu.Lock()
	if b.cancel != nil {
		b.cancel()
	}
	done := b.done
	d := b.disk
	b.disk = nil
	b.cancel = nil
	b.done = nil
	b.pass = nil
	b.vault = nil
	b.active = tg.Profile{}
	b.session = ""
	b.mu.Unlock()
	if d != nil {
		d.Interrupt()
		b.requests.Wait()
		d.Close()
	}
	if done != nil {
		<-done
	}
	b.mu.Lock()
	b.auth = "login"
	b.info = ""
	b.mu.Unlock()
}
func (b *Bridge) ready(ctx context.Context, p tg.Profile, r drive.Remote) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	d, e := drive.OpenAccount(b.base, p.ID, r)
	if e != nil {
		return e
	}
	b.disk = d
	b.active = p
	b.session = drive.ID()
	b.auth = "ready"
	b.info = ""
	d.Hide(b.hidden)
	if p.Saved {
		if err := b.remember(p); err != nil {
			b.active.Saved = false
		}
	}
	return nil
}
func (b *Bridge) change(op string, q drive.Request) error {
	b.switchMu.Lock()
	defer b.switchMu.Unlock()
	b.mu.RLock()
	old := b.active.ID
	if op == "logout" && (old == "" || old != q.Token || b.session == "" || b.session != q.Session || b.auth != "ready") {
		b.mu.RUnlock()
		return errors.New("账号或登录会话已变化，请重新确认退出")
	}
	profile, known := b.accounts.Users[q.ID]
	b.mu.RUnlock()
	_, badID := strconv.ParseUint(q.ID, 10, 64)
	if (op == "switch" || op == "offline") && (!known || profile.ID != q.ID || q.ID != "local" && badID != nil) {
		return errors.New("账号不可用")
	}
	api, err := strconv.Atoi(strings.TrimSpace(q.Name))
	if op == "login" && (err != nil || api <= 0 || len(strings.TrimSpace(q.Text)) != 32) {
		return errors.New("请检查 API ID 和 API Hash")
	}
	b.stop()
	// Starting or cancelling a second login must not forget the last good one.
	if op == "add" || op == "cancelLogin" {
		return nil
	}
	if op == "logout" {
		b.mu.Lock()
		defer b.mu.Unlock()
		next := accounts{Users: maps.Clone(b.accounts.Users)}
		delete(next.Users, old)
		if old != "" && old != "local" {
			if e := tg.Forget(b.base, old); e != nil {
				return e
			}
		}
		return b.persist(next)
	}
	ctx, cancel := context.WithCancel(context.Background())
	b.mu.Lock()
	b.cancel = cancel
	b.auth = "connecting"
	if op == "switch" && q.ID != "local" {
		b.auth = "restoring"
	}
	pass := make(chan string, 1)
	b.pass = pass
	b.mu.Unlock()
	if op == "offline" && q.ID != "local" {
		if err := b.ready(ctx, profile, nil); err != nil {
			b.stop()
			return err
		}
		b.mu.Lock()
		b.info = "offline"
		b.mu.Unlock()
		return nil
	}
	if op == "local" || op == "switch" && q.ID == "local" {
		err := b.ready(ctx, tg.Profile{ID: "local", Name: "Local", Saved: true}, drive.Local{Dir: filepath.Join(b.base, "vault")})
		if err != nil {
			b.stop()
		}
		return err
	}
	done := make(chan struct{})
	b.mu.Lock()
	b.done = done
	b.mu.Unlock()
	go func() {
		defer close(done)
		v := &tg.Vault{API: api, Hash: strings.TrimSpace(q.Text), Root: b.base}
		var e error
		if op == "switch" {
			v, e = tg.Restore(b.base, q.ID)
		}
		if e == nil {
			b.mu.Lock()
			if ctx.Err() != nil {
				b.mu.Unlock()
				return
			}
			b.vault = v
			b.mu.Unlock()
			e = tg.Run(ctx, v, icon, pass, func(state, msg string) {
				b.mu.Lock()
				b.auth = state
				b.info = msg
				b.mu.Unlock()
			}, func(p tg.Profile, c *tg.Client) error { return b.ready(ctx, p, c) })
		}
		b.mu.Lock()
		defer b.mu.Unlock()
		if ctx.Err() == nil {
			b.vault = nil
			b.auth = "error"
			if op == "switch" || b.active.Saved {
				b.auth = "restoreError"
			}
			b.info = "连接中断，请检查网络后重试"
			if e != nil {
				b.info = e.Error()
			}
			if b.disk != nil {
				b.disk.Interrupt()
				b.requests.Wait()
				b.disk.Close()
				b.disk = nil
			}
		}
	}()
	return nil
}
func (b *Bridge) state() drive.Map {
	b.mu.RLock()
	defer b.mu.RUnlock()
	profile := b.active
	if b.vault != nil && !b.vault.Saved() {
		profile.Saved = false
	}
	return drive.Map{"Session": b.session, "State": b.auth, "Info": b.info, "Profile": profile, "Accounts": maps.Clone(b.accounts.Users)}
}
func (b *Bridge) media(w http.ResponseWriter, r *http.Request) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.disk == nil || r.URL.Query().Get("account") != b.active.ID {
		http.NotFound(w, r)
		return
	}
	b.disk.ServeMedia(w, r)
}
func (b *Bridge) hide(on bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.hidden = on
	if b.disk != nil {
		b.disk.Hide(on)
	}
}
func (b *Bridge) Invoke(op string, raw string) (any, error) {
	var q drive.Request
	if e := json.Unmarshal([]byte(raw), &q); e != nil {
		return nil, e
	}
	switch op {
	case "ffmpeg":
		if q.Mode == "install" && q.Confirm {
			if err := ffmpeg.Install(context.Background()); err != nil {
				return false, err
			}
			return true, nil
		}
		return ffmpeg.Available(), nil
	case "auth":
		return b.state(), nil
	case "retrySave":
		return nil, b.retrySave(q.Token)
	case "login", "local", "offline", "logout", "add", "switch", "cancelLogin":
		return nil, b.change(op, q)
	case "password":
		b.mu.RLock()
		defer b.mu.RUnlock()
		if b.auth != "password" {
			return nil, errors.New("未请求密码")
		}
		select {
		case b.pass <- q.Text:
			return nil, nil
		default:
			return nil, errors.New("请稍候")
		}
	case "quit":
		go b.app.Quit()
		return nil, nil
	case "link":
		switch q.ID {
		case "api":
			return nil, desktop.OpenURL(b.app, "https://my.telegram.org/apps")
		case "repo":
			return nil, desktop.OpenURL(b.app, "https://github.com/ydtg1993/craft_cloud")
		case "web":
			return nil, desktop.OpenURL(b.app, "https://craftcloud.cc.cd/")
		default:
			return nil, errors.New("未知链接")
		}
	case "pick":
		dlg := b.app.Dialog.OpenFile()
		if q.Path != "" {
			dlg.SetDirectory(q.Path)
		}
		switch q.Mode {
		case "files":
			return dlg.CanChooseFiles(true).PromptForMultipleSelection()
		case "database":
			return dlg.AddFilter("CraftCloud", "*.db").PromptForSingleSelection()
		case "save":
			return b.app.Dialog.SaveFile().SetDirectory(q.Path).SetFilename(filepath.Base(q.Name)).CanCreateDirectories(true).PromptForSingleSelection()
		default:
			return dlg.CanChooseFiles(false).CanChooseDirectories(true).CanCreateDirectories(true).PromptForSingleSelection()
		}
	}
	b.mu.RLock()
	d := b.disk
	if d == nil || b.active.ID != q.Token {
		b.mu.RUnlock()
		return nil, errors.New("账号已切换，请刷新")
	}
	b.requests.Add(1)
	b.mu.RUnlock()
	defer b.requests.Done()
	switch op {
	case "openFolder":
		if st, e := os.Stat(q.Path); e != nil || !st.IsDir() {
			return nil, errors.New("找不到目录")
		}
		return nil, b.app.Browser.OpenFile(q.Path)
	case "channel":
		if _, e := strconv.ParseUint(q.ID, 10, 64); e != nil {
			return nil, e
		}
		return nil, desktop.OpenURL(b.app, "https://web.telegram.org/a/#-100"+q.ID)
	}
	return d.Do(op, q)
}
