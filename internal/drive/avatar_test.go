package drive

import (
	"context"
	"errors"
	"testing"
)

type avatarFixture struct {
	Local
	created int
	photos  []string
	failure error
}

func (f *avatarFixture) Create(context.Context, string) (string, error) {
	f.created++
	return ID(), nil
}

func (f *avatarFixture) SetChannelAvatar(_ context.Context, chat string) error {
	f.photos = append(f.photos, chat)
	return f.failure
}

func avatarDrive(t *testing.T) (*Drive, *avatarFixture) {
	t.Helper()
	d, err := Open(t.TempDir(), nil)
	check(t, err)
	t.Cleanup(d.Close)
	f := &avatarFixture{}
	d.remote = f
	d.cfg.Retry = 0
	return d, f
}

func TestAvatarPacedAndRetryDoesNotRecreateChannel(t *testing.T) {
	d, f := avatarDrive(t)
	must(t, d, "mkdir", Request{Name: "private"})
	step(d)
	n := d.child("", "private")
	if n.Chat == "" || len(d.jobs) != 2 || f.created != 1 {
		t.Fatal("missing binding or photo job")
	}
	must(t, d, "mkdir", Request{Parent: n.ID, Name: "nested"})
	step(d)
	if len(f.photos) != 0 {
		t.Fatal("photo bypassed cooldown")
	}
	expireBudget(d)
	f.failure = errors.New("temporarily unavailable")
	step(d)
	var photo Job
	for _, j := range d.jobs {
		if j.Kind == "avatar" {
			photo = j
		}
	}
	if photo.Status != "failed" || d.nodes[n.ID] != n {
		t.Fatal("photo failure changed binding")
	}
	f.failure = nil
	must(t, d, "job", Request{Mode: "retry", ID: photo.ID})
	expireBudget(d)
	step(d)
	if f.created != 1 || len(f.photos) != 2 || f.photos[0] != n.Chat || f.photos[1] != n.Chat || d.jobs[photo.ID].Status != "done" {
		t.Fatal("wrong channel or duplicate creation")
	}
	must(t, d, "repair", Request{ID: n.ID, Confirm: true})
	expireBudget(d)
	step(d)
	expireBudget(d)
	step(d)
	if f.created != 2 || len(f.photos) != 3 || f.photos[2] == n.Chat || f.photos[2] != d.nodes[n.ID].Chat {
		t.Fatal("repair must target only the newly created channel")
	}
}

func TestAvatarSkipsStaleAndLinkedChannels(t *testing.T) {
	d, f := avatarDrive(t)
	for _, mode := range []string{"linked", "rebound", "imported", "removed", "me", "readonly"} {
		n := Node{ID: ID(), Dir: true, Chat: ID(), Name: mode}
		j := job("avatar", n)
		switch mode {
		case "linked":
			n.Linked = "channel"
		case "rebound":
			n.Chat = ID()
		case "imported":
			n.Imported = true
		case "removed":
			n.ID = ID()
		case "me":
			n.Chat = "me"
			j.Item.Chat = n.Chat
		case "readonly":
			n.ReadOnly = true
		}
		check(t, d.commit(n, j))
		step(d)
		if d.jobs[j.ID].Status != "failed" || len(f.photos) != 0 {
			t.Fatal(mode)
		}
		reject(t, d, "job", Request{ID: j.ID, Mode: "retry"})
	}
}

func TestSyncChannelAvatarRespectsFloodWait(t *testing.T) {
	d, f := avatarDrive(t)
	must(t, d, "watch", Request{Watch: Watch{Path: t.TempDir(), Name: "sync", Every: 1, Unit: "h"}})
	step(d)
	expireBudget(d)
	f.failure = Wait{Seconds: 120}
	step(d)
	n := d.child("", "sync")
	if !n.Sync || len(f.photos) != 1 || f.photos[0] != n.Chat || d.pace.Until == 0 {
		t.Fatal("sync photo not rate limited")
	}
	for _, j := range d.jobs {
		if j.Kind == "avatar" && j.Status == "waiting" && j.After*1000 >= d.pace.Until {
			return
		}
	}
	t.Fatal("server cooldown ignored")
}
