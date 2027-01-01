package telegram

import (
	"errors"
	"testing"

	"craftcloud/internal/drive"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
)

func TestGroupedDocumentsAndReceipts(t *testing.T) {
	input := []drive.GroupItem{
		{Node: drive.Node{ID: "a", Chat: "42", Name: "a.txt", Size: 7, CaptionMode: "custom", Caption: "第一份"}, Random: 991},
		{Node: drive.Node{ID: "b", Chat: "42", Name: "b.txt", Size: 7, CaptionMode: "template", Caption: "备案 {name}"}, Random: 992},
		{Node: drive.Node{ID: "c", Chat: "42", Name: "c.txt", Size: 7, CaptionMode: "custom"}, Random: 993},
	}
	docs := []*tg.Document{{ID: 21, Size: 7}, {ID: 22, Size: 7}, {ID: 23, Size: 7}}
	req := groupRequest(&tg.InputPeerChannel{ChannelID: 42}, input, docs)
	if req.MultiMedia[0].Message != "第一份" || req.MultiMedia[1].Message != "备案 b.txt" || req.MultiMedia[2].Message != "" {
		t.Fatal("lost per-file caption")
	}
	for i, m := range req.MultiMedia {
		if m.RandomID != input[i].Random || m.Media.(*tg.InputMediaDocument).ID.(*tg.InputDocument).ID != docs[i].ID {
			t.Fatal("lost media or random id")
		}
	}
	// Telegram may return message references out of order. The last item has no acknowledgement.
	reply := &tg.Updates{Updates: []tg.UpdateClass{
		&tg.UpdateNewChannelMessage{Message: &tg.Message{ID: 12, PeerID: &tg.PeerChannel{ChannelID: 42}, Media: &tg.MessageMediaDocument{Document: docs[1]}}},
		&tg.UpdateMessageID{RandomID: 991, ID: 11},
		&tg.UpdateNewChannelMessage{Message: &tg.Message{ID: 11, PeerID: &tg.PeerChannel{ChannelID: 42}, Media: &tg.MessageMediaDocument{Document: docs[0]}}},
		&tg.UpdateMessageID{RandomID: 992, ID: 12},
	}}
	got := groupReceipts(input, docs, reply)
	var uncertain drive.Uncertain
	if got[0].Node.Msg != 11 || got[1].Node.Msg != 12 || !errors.As(got[2].Err, &uncertain) {
		t.Fatal(got)
	}
	docs[0] = &tg.Document{ID: 99, Size: 7}
	if !errors.As(groupReceipts(input, docs, reply)[0].Err, &uncertain) {
		t.Fatal("accepted mismatched document")
	}
}
func TestGroupRateErrors(t *testing.T) {
	for _, code := range []string{"FLOOD_WAIT_72", "FLOOD_PREMIUM_WAIT_72", "SLOWMODE_WAIT_72"} {
		var w drive.Wait
		if !errors.As(groupError(tgerr.New(420, code), true), &w) || w.Seconds < 72 {
			t.Fatal(code, w)
		}
	}
	if !errors.Is(groupError(tgerr.New(400, "MEDIA_INVALID"), true), drive.ErrGroupUnsupported) {
		t.Fatal("expected fallback")
	}
	if !errors.Is(groupError(tgerr.New(400, "PEER_FLOOD"), true), drive.ErrAccountLimited) {
		t.Fatal("did not pause on restriction")
	}
	for _, err := range []error{tgerr.New(500, "RANDOM_ID_DUPLICATE"), errors.New("connection dropped")} {
		var u drive.Uncertain
		if !errors.As(groupError(err, true), &u) {
			t.Fatal("ambiguous send should require review")
		}
	}
}
