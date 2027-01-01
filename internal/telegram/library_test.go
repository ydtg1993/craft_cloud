package telegram

import (
	"context"
	"errors"
	"testing"

	"craftcloud/internal/drive"
	"github.com/gotd/td/bin"
	"github.com/gotd/td/tg"
)

type dialogRPC struct{ requests int }

func (s *dialogRPC) Invoke(_ context.Context, in bin.Encoder, out bin.Decoder) error {
	r, ok := in.(*tg.MessagesGetDialogsRequest)
	if !ok {
		return errors.New("unexpected RPC")
	}
	box := out.(*tg.MessagesDialogsBox)
	folder, set := r.GetFolderID()
	if !set || r.Limit != 100 {
		return errors.New("missing folder or page size")
	}
	s.requests++
	p := &tg.PeerChannel{ChannelID: 42}
	switch s.requests {
	case 1:
		if folder != 0 {
			return errors.New("regular dialogs missing")
		}
		ch := &tg.Channel{ID: 42, Title: "team", Broadcast: true}
		ch.SetAccessHash(123)
		box.Dialogs = &tg.MessagesDialogsSlice{Count: 3, Dialogs: []tg.DialogClass{&tg.Dialog{Peer: &tg.PeerUser{UserID: 7}}, &tg.Dialog{Peer: p}},
			Chats:    []tg.ChatClass{ch},
			Messages: []tg.MessageClass{&tg.Message{ID: 16, Date: 40, PeerID: p}}}
	case 2:
		if folder != 0 || r.OffsetID != 16 || !r.ExcludePinned {
			return errors.New("bad dialog continuation")
		}
		box.Dialogs = &tg.MessagesDialogs{Dialogs: []tg.DialogClass{&tg.Dialog{Peer: &tg.PeerChat{ChatID: 42}}},
			Chats: []tg.ChatClass{&tg.Chat{ID: 42, Title: "team"}}}
	case 3:
		if folder != 1 {
			return errors.New("archive missing")
		}
		box.Dialogs = &tg.MessagesDialogs{Dialogs: []tg.DialogClass{&tg.Dialog{Peer: &tg.PeerChannel{ChannelID: 73}}},
			Chats: []tg.ChatClass{&tg.Channel{ID: 73, Title: "archived", Megagroup: true, AccessHash: 223}}}
	default:
		return errors.New("extra RPC")
	}
	return nil
}

func TestDialogPaginationAndArchive(t *testing.T) {
	s := new(dialogRPC)
	list, peers, err := listDialogs(context.Background(), tg.NewClient(s), "")
	if err != nil || len(list) != 3 || list[0].CanUpload || !list[1].CanUpload || list[2].Kind != "supergroup" || s.requests != 3 {
		t.Fatal(list, err)
	}
	if peers["42"].(*tg.InputPeerChannel).AccessHash != 123 || peers["chat:42"].(*tg.InputPeerChat).ChatID != 42 {
		t.Fatal("colliding peers")
	}
}

func TestDialogPermissions(t *testing.T) {
	for _, c := range []tg.ChatClass{
		&tg.Chat{ID: 8, Left: true}, &tg.Chat{ID: 9, MigratedTo: &tg.InputChannel{}},
		&tg.Channel{ID: 4, AccessHash: 1, Min: true}, &tg.Channel{ID: 9, AccessHash: 1, Left: true},
		&tg.ChannelForbidden{ID: 43}, &tg.ChatForbidden{ID: 6},
	} {
		if _, p := conversation(c); p != nil {
			t.Fatal(c)
		}
	}
	for _, c := range []tg.ChatClass{
		&tg.Chat{ID: 2, DefaultBannedRights: tg.ChatBannedRights{SendDocs: true}},
		&tg.Channel{ID: 2, AccessHash: 1, Megagroup: true, BannedRights: tg.ChatBannedRights{SendMedia: true}},
		&tg.Channel{ID: 2, AccessHash: 1, Megagroup: true, DefaultBannedRights: tg.ChatBannedRights{SendDocs: true}},
		&tg.Channel{ID: 2, AccessHash: 1, Broadcast: true, AdminRights: tg.ChatAdminRights{ChangeInfo: true}},
	} {
		if d, p := conversation(c); p == nil || d.CanUpload {
			t.Fatal(d)
		}
	}
	d, _ := conversation(&tg.Channel{ID: 3, AccessHash: 1, Broadcast: true, AdminRights: tg.ChatAdminRights{PostMessages: true}})
	if !d.CanUpload {
		t.Fatal(d)
	}
	d, _ = conversation(&tg.Chat{ID: 8, Noforwards: true})
	if !d.Protected {
		t.Fatal("missing content protection")
	}
}

func TestHistoryDocumentPhotoAndPrivacy(t *testing.T) {
	peer := &tg.PeerChat{ChatID: 41}
	doc := &tg.MessageMediaDocument{Document: &tg.Document{ID: 21, Size: 7, Attributes: []tg.DocumentAttributeClass{&tg.DocumentAttributeFilename{FileName: "a.txt"}}}}
	photo := &tg.MessageMediaPhoto{Photo: &tg.Photo{ID: 22, Sizes: []tg.PhotoSizeClass{
		&tg.PhotoSize{W: 40, H: 40, Type: "s", Size: 340},
		&tg.PhotoSizeProgressive{W: 800, H: 800, Type: "y", Sizes: []int{2048, 5080}},
	}}}
	pic := &tg.Message{ID: 18, PeerID: peer, Media: photo}
	messages := []tg.MessageClass{
		&tg.Message{ID: 19, PeerID: peer, Date: 32, Media: doc, Message: "memo"}, pic,
		&tg.Message{ID: 17, PeerID: peer, Noforwards: true, Media: doc},
		&tg.Message{ID: 16, PeerID: peer, Media: &tg.MessageMediaPhoto{Photo: photo.Photo, TTLSeconds: 3}},
		&tg.Message{ID: 15, PeerID: &tg.PeerChannel{ChannelID: 41}, Media: doc},
		&tg.Message{ID: 14, PeerID: peer, TTLPeriod: 200, Media: doc},
		&tg.MessageService{ID: 13, PeerID: peer},
		&tg.Message{ID: 10, PeerID: peer, Media: doc},
	}
	page, err := historyPage("chat:41", 20, 10, &tg.MessagesMessagesSlice{Messages: messages, Count: 300})
	if err != nil || len(page.Files) != 2 || page.Newest != 19 || page.Next != 13 {
		t.Fatal(page, err)
	}
	if f := page.Files[0]; f.Name != "a.txt" || f.Caption != "memo" || f.Chat != "chat:41" || f.Msg != 19 || f.FileID != "21" {
		t.Fatal(f)
	}
	f, location := attachment(pic)
	if f.Size != 5080 || f.Name != "photo-18.jpg" || location.(*tg.InputPhotoFileLocation).ThumbSize != "y" {
		t.Fatal(f)
	}
	if _, err := historyPage("chat:41", 0, 0, &tg.MessagesMessages{Messages: messages, Chats: []tg.ChatClass{&tg.Chat{ID: 41, Noforwards: true}}}); err == nil {
		t.Fatal("indexed protected chat")
	}
}

func TestBasicGroupReceipt(t *testing.T) {
	media := &tg.MessageMediaDocument{Document: &tg.Document{ID: 7, Size: 3}}
	msg := &tg.Message{ID: 8, PeerID: &tg.PeerChat{ChatID: 42}, Media: media}
	reply := &tg.Updates{Updates: []tg.UpdateClass{&tg.UpdateMessageID{ID: 8, RandomID: 19}, &tg.UpdateNewMessage{Message: msg}}}
	for _, chat := range []string{"42", "me", "chat:43", "chat:42"} {
		n, err := receipt(drive.Node{Chat: chat, Size: 3}, 19, reply)
		if (err == nil) != (chat == "chat:42") || err == nil && n.Msg != 8 {
			t.Fatal(n, err)
		}
	}
}
