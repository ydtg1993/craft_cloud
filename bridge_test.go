package main

import (
	"context"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"craftcloud/internal/drive"
	tg "craftcloud/internal/telegram"
	"github.com/zalando/go-keyring"
)

func TestAccountBoundaries(t *testing.T) {
	b := &Bridge{base: t.TempDir(), auth: "login", accounts: accounts{Users: map[string]tg.Profile{}}}
	defer b.stop()
	if _, e := b.Invoke("local", "{}"); e != nil {
		t.Fatal(e)
	}
	if _, e := b.Invoke("mkdir", `{"Token":"local","Parent":"me","Name":"Personal"}`); e != nil {
		t.Fatal(e)
	}
	prior := b.state()
	if _, e := b.Invoke("add", "{}"); e != nil {
		t.Fatal(e)
	}
	if err := b.ready(context.Background(), tg.Profile{ID: "23", Name: "Fixture", Saved: true}, drive.Local{Dir: filepath.Join(b.base, "test")}); err != nil {
		t.Fatal(err)
	}
	if len(prior["Accounts"].(map[string]tg.Profile)) != 1 {
		t.Fatal("state leaked")
	}
	if _, e := b.Invoke("mkdir", `{"Token":"local","Parent":"me","Name":"Late write"}`); e == nil {
		t.Fatal("stale call accepted")
	}
	result, e := b.Invoke("list", `{"Token":"23","Parent":"me"}`)
	if e != nil || result.(drive.Map)["Total"] != 0 {
		t.Fatal("accounts shared data", e)
	}
	rec := httptest.NewRecorder()
	b.media(rec, httptest.NewRequest("GET", "/media?account=local&id=test&v=thumb", nil))
	if rec.Code != 404 {
		t.Fatal("stale media call accepted")
	}
	if _, e = b.Invoke("switch", `{"ID":"local"}`); e != nil {
		t.Fatal(e)
	}
	result, e = b.Invoke("list", `{"Token":"local","Parent":"me"}`)
	if e != nil || result.(drive.Map)["Total"] != 1 {
		t.Fatal("switch lost file", e)
	}
}

func TestOfflineBrowse(t *testing.T) {
	const id = "8765"
	b := &Bridge{base: t.TempDir(), auth: "login", accounts: accounts{Users: map[string]tg.Profile{id: {ID: id, Saved: true}}}}
	defer b.stop()
	if _, e := b.Invoke("offline", `{"ID":"8765"}`); e != nil {
		t.Fatal(e)
	}
	if _, e := b.Invoke("list", `{"Token":"8765"}`); e != nil {
		t.Fatal(e)
	}
	if _, e := b.Invoke("mkdir", `{"Name":"noop","Token":"8765"}`); e == nil {
		t.Fatal("offline write accepted")
	}
}

func TestRetrySaveAndReopen(t *testing.T) {
	const id = "6724"
	dir := t.TempDir()
	ctx := context.Background()
	keyring.MockInitWithError(errors.New("locked"))
	defer keyring.MockInit()
	v := &tg.Vault{Root: dir, API: 1234, Hash: strings.Repeat("x", 32)}
	if err := v.StoreSession(ctx, []byte("initial-session")); err != nil {
		t.Fatal(err)
	}
	if err := v.Activate(id); err == nil {
		t.Fatal("reported saved while keychain locked")
	}
	b := newBridge(dir)
	defer b.stop()
	b.vault = v
	if err := b.ready(ctx, tg.Profile{ID: id, Name: "Fixture", API: v.API}, drive.Local{Dir: filepath.Join(dir, "files")}); err != nil {
		t.Fatal(err)
	}
	const request = `{"Token":"6724"}`
	if _, err := b.Invoke("retrySave", request); err == nil {
		t.Fatal("locked keychain ignored")
	}
	keyring.MockInit()
	if _, err := b.Invoke("retrySave", `{"Token":"other"}`); err == nil {
		t.Fatal("accepted stale request")
	}
	tmp := filepath.Join(dir, "accounts.json.tmp")
	if err := os.Mkdir(tmp, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Invoke("retrySave", request); err == nil || b.active.Saved || b.accounts.Active != "" {
		t.Fatal("index write failure ignored")
	}
	if err := os.Remove(tmp); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Invoke("retrySave", request); err != nil || !b.active.Saved {
		t.Fatal("retry failed", err)
	}
	// gotd also writes refreshed credentials after the initial login.
	blocked := filepath.Join(dir, id+".session.new")
	if err := os.Mkdir(blocked, 0700); err != nil {
		t.Fatal(err)
	}
	if err := v.StoreSession(ctx, []byte("refresh")); err == nil || b.state()["Profile"].(tg.Profile).Saved {
		t.Fatal("a failed session refresh still appeared saved")
	}
	if err := os.Remove(blocked); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Invoke("retrySave", request); err != nil || !b.state()["Profile"].(tg.Profile).Saved {
		t.Fatal("could not retry a failed session refresh", err)
	}
	if err := v.StoreSession(ctx, []byte("updated-session")); err != nil {
		t.Fatal(err)
	}
	b.stop()
	next := newBridge(dir)
	defer next.stop()
	if next.accounts.Active != id || !next.accounts.Users[id].Saved {
		t.Fatal("active profile lost after restart")
	}
	restored, err := tg.Restore(dir, next.accounts.Active)
	if err != nil || restored.API != v.API || restored.Hash != v.Hash || string(restored.Data) != "updated-session" {
		t.Fatal("cannot restore latest login after restart", err)
	}
	for _, op := range []string{"offline", "add", "cancelLogin"} {
		if err := next.change(op, drive.Request{ID: id}); err != nil {
			t.Fatal(err)
		}
		if newBridge(dir).accounts.Active != id {
			t.Fatal("lost last active account on", op)
		}
	}
	if err := next.change("offline", drive.Request{ID: id}); err != nil {
		t.Fatal(err)
	}
	if err := next.change("logout", drive.Request{Token: id, Session: next.session}); err != nil {
		t.Fatal(err)
	}
	if signedOut := newBridge(dir); signedOut.accounts.Active != "" || len(signedOut.accounts.Users) != 0 {
		t.Fatal("logout kept account")
	}
	if _, err := tg.Restore(dir, id); err == nil {
		t.Fatal("logout kept session")
	}
}

func TestLockedKeyringKeepsAccount(t *testing.T) {
	keyring.MockInitWithError(errors.New("locked"))
	defer keyring.MockInit()
	dir := t.TempDir()
	if err := newBridge(dir).remember(tg.Profile{ID: "4321", Name: "Fixture"}); err != nil {
		t.Fatal(err)
	}
	b := newBridge(dir)
	defer b.stop()
	if err := b.change("switch", drive.Request{ID: b.accounts.Active}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-b.done:
	case <-time.After(3 * time.Second):
		t.Fatal("restore stalled")
	}
	if b.auth != "restoreError" || !strings.Contains(b.info, "钥匙串") || newBridge(dir).accounts.Active != "4321" {
		t.Fatal("restore failure must allow retry", b.auth, b.info)
	}
	if err := b.change("offline", drive.Request{ID: "4321"}); err != nil || b.info != "offline" {
		t.Fatal("offline unavailable", err)
	}
}

func TestLogoutRequiresCurrentAccountAndSession(t *testing.T) {
	b := newBridge(t.TempDir())
	defer b.stop()
	if err := b.change("local", drive.Request{}); err != nil {
		t.Fatal(err)
	}
	old := b.session
	if err := b.change("switch", drive.Request{ID: "local"}); err != nil {
		t.Fatal(err)
	}
	current := b.state()["Session"].(string)
	for _, request := range []drive.Request{{}, {Token: "other", Session: current}, {Token: "local", Session: old}} {
		if b.change("logout", request) == nil || b.disk == nil || b.session != current || b.active.ID != "local" {
			t.Fatal("stale logout stopped active session")
		}
	}
	if err := b.change("logout", drive.Request{Token: "local", Session: current}); err != nil {
		t.Fatal(err)
	}
	if b.disk != nil || b.active.ID != "" {
		t.Fatal("valid logout did not stop active session")
	}
}

func TestProfileUpgrade(t *testing.T) {
	config := t.TempDir()
	t.Setenv("CRAFTCLOUD_HOME", "")
	if profileDir(config) != filepath.Join(config, "CraftCloud-v3") {
		t.Fatal("new profile is not v3")
	}
	old := filepath.Join(config, "CraftCloud-v2")
	if err := os.Mkdir(old, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(old, "accounts.json"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if profileDir(config) != old {
		t.Fatal("existing user lost account index")
	}
	override := t.TempDir()
	t.Setenv("CRAFTCLOUD_HOME", override)
	if profileDir(config) != override {
		t.Fatal("override ignored")
	}
}
