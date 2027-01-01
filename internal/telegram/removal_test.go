package telegram

import (
	"context"
	"craftcloud/internal/drive"
	"testing"
)

func TestDeleteVectorIsolation(t *testing.T) {
	a := drive.Node{Chat: "19", Parent: "folder", Msg: 31}
	b := a
	b.Msg = 32
	id, ids, err := deleteIDs([]drive.Node{a, b, a})
	if err != nil || id != "19" || len(ids) != 2 || ids[0] != 31 || ids[1] != 32 {
		t.Fatal(id, ids, err)
	}
	for _, change := range []func(*drive.Node){
		func(n *drive.Node) { n.Chat = "20" },
		func(n *drive.Node) { n.Parent = "" },
		func(n *drive.Node) { n.Dir = true },
		func(n *drive.Node) { n.Imported = true },
		func(n *drive.Node) { n.Msg = 0 },
		func(n *drive.Node) { n.Recalled = true },
		func(n *drive.Node) { n.Linked = "channel" },
	} {
		n := b
		change(&n)
		if _, _, e := deleteIDs([]drive.Node{a, n}); e == nil {
			t.Fatal("unsafe Telegram delete vector")
		}
	}
	if err := (&Client{}).Delete(context.Background(), drive.Node{Dir: true, Chat: "19"}); err == nil {
		t.Fatal("delete must reject a channel before resolving a peer")
	}
}
