package telegram

import (
	"bytes"
	"context"
	"craftcloud/internal/drive"
	"errors"
	"github.com/gotd/td/tg"
	"github.com/zalando/go-keyring"
	"os"
	"testing"
)

func TestUploadReceipt(t *testing.T) {
	media := &tg.MessageMediaDocument{Document: &tg.Document{ID: 12, Size: 3}}
	n := drive.Node{Chat: "45", Size: 3}
	updates := &tg.Updates{Updates: []tg.UpdateClass{
		&tg.UpdateMessageID{RandomID: 678, ID: 6},
		&tg.UpdateNewChannelMessage{Message: &tg.Message{ID: 6, PeerID: &tg.PeerChannel{ChannelID: 46}, Media: media}},
		&tg.UpdateNewChannelMessage{Message: &tg.Message{ID: 4, PeerID: &tg.PeerChannel{ChannelID: 45}, Media: media}},
	}}
	var unsure drive.Uncertain
	if _, e := receipt(n, 678, updates); !errors.As(e, &unsure) {
		t.Fatal("accepted unrelated message")
	}
	updates.Updates = append(updates.Updates, &tg.UpdateNewChannelMessage{Message: &tg.Message{ID: 6, PeerID: &tg.PeerChannel{ChannelID: 45}, Media: media}})
	if out, e := receipt(n, 678, updates); e != nil || out.Msg != 6 || out.FileID != "12" {
		t.Fatal(out, e)
	}
	if _, e := receipt(n, 1, updates); !errors.As(e, &unsure) {
		t.Fatal("unmatched random id")
	}
	if out, e := receipt(n, 1, &tg.UpdateShortSentMessage{ID: 8, Media: media}); e != nil || out.Msg != 8 {
		t.Fatal(out, e)
	}
}

func TestSessionPersistence(t *testing.T) {
	keyring.MockInit()
	v := &Vault{Root: t.TempDir(), API: 123, Hash: "fixture-hash"}
	token := []byte("example-session-only")
	if e := v.StoreSession(context.Background(), token); e != nil {
		t.Fatal(e)
	}
	if e := v.Activate("420"); e != nil {
		t.Fatal(e)
	}
	data, e := os.ReadFile(v.path())
	if e != nil || bytes.Contains(data, token) || bytes.Contains(data, []byte(v.Hash)) {
		t.Fatal("unexpected local contents", e)
	}
	out, e := Restore(v.Root, "420")
	if e != nil || !bytes.Equal(out.Data, token) || out.Hash != v.Hash {
		t.Fatal("restore", e)
	}
	if e := Forget(v.Root, "420"); e != nil {
		t.Fatal(e)
	}
	if _, e := Restore(v.Root, "420"); e == nil {
		t.Fatal("session survived sign out")
	}
}

func TestFailedReplacementPreservesSavedSession(t *testing.T) {
	keyring.MockInit()
	original := &Vault{Root: t.TempDir(), API: 123, Hash: "fixture-hash"}
	if err := original.Activate("420"); err == nil {
		t.Fatal("empty session accepted")
	}
	if err := original.StoreSession(context.Background(), []byte("previous")); err != nil {
		t.Fatal(err)
	}
	if err := original.Activate("420"); err != nil {
		t.Fatal(err)
	}
	if err := original.Activate("421"); err == nil {
		t.Fatal("allowed cross-account save")
	}
	if err := os.Mkdir(original.path()+".new", 0700); err != nil {
		t.Fatal(err)
	}
	replacement := &Vault{Root: original.Root, API: 345, Hash: "other-hash", Data: []byte("new")}
	if err := replacement.Activate("420"); err == nil {
		t.Fatal("unexpected write success")
	}
	stored, err := Restore(original.Root, "420")
	if err != nil || string(stored.Data) != "previous" || stored.Hash != original.Hash {
		t.Fatal("failed replacement invalidated saved login", err)
	}
}
