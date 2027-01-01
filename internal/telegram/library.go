package telegram

import (
	"context"
	"errors"
	"fmt"
	"mime"
	"strconv"
	"strings"
	"time"

	"craftcloud/internal/drive"
	"github.com/gotd/td/telegram/query/dialogs"
	"github.com/gotd/td/tg"
)

var _ drive.LibraryRemote = (*Client)(nil)

func groupKey(id int64) string { return "chat:" + strconv.FormatInt(id, 10) }

func matchesPeer(chat string, peer tg.PeerClass) bool {
	switch p := peer.(type) {
	case *tg.PeerChannel:
		return chat == strconv.FormatInt(p.ChannelID, 10)
	case *tg.PeerChat:
		return chat == groupKey(p.ChatID)
	case *tg.PeerUser:
		return chat == "me"
	}
	return false
}

func blocksDocuments(b tg.ChatBannedRights) bool {
	if b.UntilDate > 0 && int64(b.UntilDate) <= time.Now().Unix() {
		return false
	}
	return b.ViewMessages || b.SendMessages || b.SendMedia || b.SendDocs
}

// Basic groups and channels have independent ID spaces. Supergroups use
// channel peers even though the UI presents them as groups.
func conversation(chat tg.ChatClass) (drive.Conversation, tg.InputPeerClass) {
	var d drive.Conversation
	switch x := chat.(type) {
	case *tg.Chat:
		if x == nil || x.ID <= 0 || x.Left || x.Deactivated || x.MigratedTo != nil {
			break
		}
		d.Chat, d.Title, d.Kind = groupKey(x.ID), x.Title, "group"
		d.CanUpload = x.Creator || !x.AdminRights.Zero() || !blocksDocuments(x.DefaultBannedRights)
		d.Protected = x.Noforwards
		return d, x.AsInputPeer()
	case *tg.Channel:
		if x == nil || x.ID <= 0 || x.Left || x.Min || x.Monoforum || x.AccessHash == 0 || x.BannedRights.ViewMessages {
			break
		}
		d.Chat, d.Title, d.Kind = strconv.FormatInt(x.ID, 10), x.Title, "channel"
		d.CanUpload = x.Creator || x.AdminRights.PostMessages
		if x.Megagroup || x.Gigagroup {
			d.Kind = "supergroup"
			d.CanUpload = x.Creator || !x.AdminRights.Zero() || (!x.Gigagroup && x.SendPaidMessagesStars == 0 && !blocksDocuments(x.BannedRights) && !blocksDocuments(x.DefaultBannedRights))
		}
		d.Protected = x.Noforwards
		return d, x.AsInputPeer()
	}
	return d, nil
}

// Explicitly request both folders. Omit pinned dialogs after the first page
// to prevent a pinned conversation from resetting pagination.
func listDialogs(ctx context.Context, api *tg.Client, stopAt string) ([]drive.Conversation, map[string]tg.InputPeerClass, error) {
	var out []drive.Conversation
	peers := map[string]tg.InputPeerClass{}
	first := true
	for _, folder := range []int{0, 1} {
		query := dialogs.QueryFunc(func(ctx context.Context, offset dialogs.Request) (tg.MessagesDialogsClass, error) {
			if !first {
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				case <-time.After(350 * time.Millisecond):
				}
			}
			first = false
			req := &tg.MessagesGetDialogsRequest{OffsetDate: offset.OffsetDate, OffsetID: offset.OffsetID, OffsetPeer: offset.OffsetPeer, Limit: offset.Limit, ExcludePinned: offset.OffsetID != 0}
			req.SetFolderID(folder)
			return api.MessagesGetDialogs(ctx, req)
		})
		it := dialogs.NewIterator(query, 100)
		for it.Next(ctx) {
			e := it.Value()
			var chat tg.ChatClass
			switch p := e.Peer.(type) {
			case *tg.InputPeerChat:
				chat, _ = e.Entities.Chat(p.ChatID)
			case *tg.InputPeerChannel:
				chat, _ = e.Entities.Channel(p.ChannelID)
			default:
				continue
			}
			entry, p := conversation(chat)
			if p == nil || peers[entry.Chat] != nil {
				continue
			}
			out = append(out, entry)
			peers[entry.Chat] = p
			if entry.Chat == stopAt {
				return out, peers, nil
			}
		}
		if err := it.Err(); err != nil {
			return nil, nil, fail(err, false)
		}
	}
	return out, peers, nil
}

func (c *Client) Dialogs(ctx context.Context) ([]drive.Conversation, error) {
	c.scanMu.Lock()
	defer c.scanMu.Unlock()
	list, peers, err := listDialogs(ctx, c.client.API(), "")
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	c.peers = peers
	c.mu.Unlock()
	return list, nil
}

func (c *Client) peer(ctx context.Context, id string) (tg.InputPeerClass, error) {
	if id == "me" {
		return &tg.InputPeerSelf{}, nil
	}
	c.mu.Lock()
	p := c.peers[id]
	c.mu.Unlock()
	if p != nil {
		return p, nil
	}
	// Rehydrate access hashes after a restart without saving them in the index.
	c.scanMu.Lock()
	defer c.scanMu.Unlock()
	c.mu.Lock()
	p = c.peers[id]
	c.mu.Unlock()
	if p != nil {
		return p, nil
	}
	_, peers, err := listDialogs(ctx, c.client.API(), id)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	for key, p := range peers {
		c.peers[key] = p
	}
	c.mu.Unlock()
	if p := peers[id]; p != nil {
		return p, nil
	}
	return nil, errors.New("群组或频道不可用，请检查账号和访问权限")
}

func protected(chat string, chats []tg.ChatClass) bool {
	for _, entity := range chats {
		switch x := entity.(type) {
		case *tg.Chat:
			if chat == groupKey(x.ID) {
				return x.Noforwards || x.Left || x.Deactivated
			}
		case *tg.Channel:
			if chat == strconv.FormatInt(x.ID, 10) {
				return x.Noforwards || x.Left
			}
		case *tg.ChatForbidden:
			if chat == groupKey(x.ID) {
				return true
			}
		case *tg.ChannelForbidden:
			if chat == strconv.FormatInt(x.ID, 10) {
				return true
			}
		}
	}
	return false
}

func (c *Client) History(ctx context.Context, chat string, before, after int) (drive.HistoryPage, error) {
	peer, err := c.peer(ctx, chat)
	if err != nil {
		return drive.HistoryPage{}, err
	}
	res, err := c.client.API().MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{Peer: peer, OffsetID: before, MinID: after, Limit: 100})
	if err != nil {
		return drive.HistoryPage{}, fail(err, false)
	}
	return historyPage(chat, before, after, res)
}

func historyPage(chat string, before, after int, res tg.MessagesMessagesClass) (drive.HistoryPage, error) {
	var page drive.HistoryPage
	list, ok := res.AsModified()
	if !ok {
		return page, errors.New("未收到历史记录")
	}
	if protected(chat, list.GetChats()) {
		return page, errors.New("此会话限制保存内容或已不可访问")
	}
	for _, raw := range list.GetMessages() {
		id := raw.GetID()
		if id <= after || before != 0 && id >= before {
			continue
		}
		page.Count++
		page.Newest = max(page.Newest, id)
		if page.Next == 0 || id < page.Next {
			page.Next = id
		}
		m, ok := raw.(*tg.Message)
		if !ok || !matchesPeer(chat, m.PeerID) {
			continue
		}
		n, loc := attachment(m)
		if loc == nil {
			continue
		}
		n.Chat = chat
		page.Files = append(page.Files, n)
	}
	// A short slice may still have older messages. Only a complete response,
	// the lower bound or an empty page guarantees that we're done.
	if _, complete := res.(*tg.MessagesMessages); complete || page.Next <= after+1 {
		page.Next = 0
	}
	return page, nil
}

// Resolve the same representation for history and for a later download with
// a fresh file_reference. Never save ephemeral media or protected messages.
func attachment(m *tg.Message) (drive.Node, tg.InputFileLocationClass) {
	n := drive.Node{Msg: m.ID, Caption: m.Message, Time: int64(m.Date)}
	if m.Noforwards || m.TTLPeriod != 0 || m.ID <= 0 {
		return n, nil
	}
	switch media := m.Media.(type) {
	case *tg.MessageMediaDocument:
		doc, ok := media.Document.(*tg.Document)
		if !ok || media.TTLSeconds != 0 || doc.Size < 0 {
			return n, nil
		}
		n.Size = doc.Size
		n.FileID = strconv.FormatInt(doc.ID, 10)
		for _, attr := range doc.Attributes {
			if a, ok := attr.(*tg.DocumentAttributeFilename); ok {
				n.Name = a.FileName
				break
			}
		}
		if strings.TrimSpace(n.Name) == "" {
			ext := ".bin"
			if exts, err := mime.ExtensionsByType(doc.MimeType); err == nil && len(exts) > 0 {
				ext = exts[0]
			}
			n.Name = fmt.Sprintf("file-%d%s", m.ID, ext)
		}
		return n, doc.AsInputDocumentFileLocation("")
	case *tg.MessageMediaPhoto:
		p, ok := media.Photo.(*tg.Photo)
		if !ok || media.TTLSeconds != 0 {
			return n, nil
		}
		var kind string
		maxPixels := int64(0)
		for _, raw := range p.Sizes {
			var typ string
			var w, h, size int
			switch s := raw.(type) {
			case *tg.PhotoSize:
				typ, w, h, size = s.Type, s.W, s.H, s.Size
			case *tg.PhotoSizeProgressive:
				typ, w, h = s.Type, s.W, s.H
				for _, v := range s.Sizes {
					size = max(size, v)
				}
			default:
				continue
			}
			if pixels := int64(w) * int64(h); typ != "" && size > 0 && pixels > maxPixels {
				maxPixels, kind, n.Size = pixels, typ, int64(size)
			}
		}
		if kind == "" {
			return n, nil
		}
		n.Name = fmt.Sprintf("photo-%d.jpg", m.ID)
		n.FileID = "photo:" + strconv.FormatInt(p.ID, 10)
		return n, p.AsInputPhotoFileLocation(kind)
	}
	return n, nil
}
