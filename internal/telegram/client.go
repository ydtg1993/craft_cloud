package telegram

import (
	"context"
	"encoding/base64"
	"errors"
	"mime"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"craftcloud/internal/drive"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/telegram/auth/qrlogin"
	"github.com/gotd/td/telegram/uploader"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
	"rsc.io/qr"
)

type Profile struct {
	ID, Name, Phone, Username string
	API                       int
	Saved                     bool
}
type Client struct {
	client     *telegram.Client
	mu, scanMu sync.Mutex
	peers      map[string]tg.InputPeerClass
	avatar     []byte
}

func loginQR(token qrlogin.Token) (string, error) {
	// The direct PNG encoder applies the scale and quiet zone. The Image
	// adapter in rsc.io/qr v0.2.0 only scales its bounds.
	code, err := qr.Encode(token.URL(), qr.M)
	if err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(code.PNG()), nil
}

func Run(ctx context.Context, v *Vault, avatar []byte, password <-chan string, show func(string, string), ready func(Profile, *Client) error) error {
	dispatcher := tg.NewUpdateDispatcher()
	login := qrlogin.OnLoginToken(dispatcher)
	c := telegram.NewClient(v.API, v.Hash, telegram.Options{UpdateHandler: dispatcher, SessionStorage: v})
	return c.Run(ctx, func(ctx context.Context) error {
		status, err := c.Auth().Status(ctx)
		if err != nil {
			return err
		}
		if !status.Authorized {
			if v.Account != "" {
				return errors.New("会话已失效，请重新扫码")
			}
			authCtx, cancel := context.WithTimeout(ctx, 3*time.Minute)
			defer cancel()
			_, err = c.QR().Auth(authCtx, login, func(_ context.Context, t qrlogin.Token) error {
				img, e := loginQR(t)
				if e != nil {
					return e
				}
				show("qr", img)
				return nil
			})
			if tgerr.Is(err, "SESSION_PASSWORD_NEEDED") || errors.Is(err, auth.ErrPasswordAuthNeeded) {
				show("password", "")
				for {
					select {
					case <-authCtx.Done():
						return authCtx.Err()
					case pass := <-password:
						_, err = c.Auth().Password(authCtx, pass)
						if errors.Is(err, auth.ErrPasswordInvalid) {
							show("password", "密码错误，请重试")
							continue
						}
					}
					break
				}
			}
			if err != nil {
				return err
			}
		}
		user, err := c.Self(ctx)
		if err != nil {
			return err
		}
		id := strconv.FormatInt(user.ID, 10)
		if v.Account != "" && v.Account != id {
			return errors.New("账号与会话不匹配")
		}
		saved := v.Activate(id) == nil
		p := Profile{id, user.FirstName + " " + user.LastName, user.Phone, user.Username, v.API, saved}
		remote := &Client{client: c, peers: map[string]tg.InputPeerClass{}, avatar: avatar}
		if err = ready(p, remote); err != nil {
			return err
		}
		<-ctx.Done()
		return ctx.Err()
	})
}
func fail(err error, uncertain bool) error {
	if err == nil {
		return nil
	}
	if tgerr.Is(err, "PEER_FLOOD", "USER_RESTRICTED", "FROZEN_METHOD_INVALID") {
		return drive.ErrAccountLimited
	}
	if t, ok := tgerr.AsFloodWait(err); ok {
		return drive.Wait{Seconds: int(t/time.Second) + 1}
	}
	if e, ok := tgerr.AsType(err, "SLOWMODE_WAIT"); ok {
		return drive.Wait{Seconds: e.Argument + 1}
	}
	if uncertain {
		if e, ok := tgerr.As(err); !ok || e.Code >= 500 || e.Type == "RANDOM_ID_DUPLICATE" {
			return drive.Uncertain{Err: err}
		}
	}
	return err
}
func channel(p tg.InputPeerClass) *tg.InputChannel {
	if ch, ok := p.(*tg.InputPeerChannel); ok {
		return &tg.InputChannel{ChannelID: ch.ChannelID, AccessHash: ch.AccessHash}
	}
	return nil
}
func (c *Client) Create(ctx context.Context, name string) (string, error) {
	result, e := c.client.API().ChannelsCreateChannel(ctx, &tg.ChannelsCreateChannelRequest{Title: name, About: "CraftCloud · " + name, Broadcast: true})
	if e != nil {
		return "", fail(e, true)
	}
	if chats, ok := result.(interface{ GetChats() []tg.ChatClass }); ok {
		for _, ch := range chats.GetChats() {
			if a, ok := ch.(*tg.Channel); ok && a.Creator && a.Broadcast && a.Title == name {
				id := strconv.FormatInt(a.ID, 10)
				p := a.AsInputPeer()
				c.mu.Lock()
				c.peers[id] = p
				c.mu.Unlock()
				return id, nil
			}
		}
	}
	return "", drive.Uncertain{Err: errors.New("未收到频道标识")}
}
func (c *Client) Rename(ctx context.Context, n drive.Node, name string) error {
	if n.Linked != "" || n.Recalled {
		return errors.New("关联目录和历史文件受保护")
	}
	peer, e := c.peer(ctx, n.Chat)
	if e != nil {
		return e
	}
	api := c.client.API()
	if n.Dir {
		if channel(peer) == nil {
			return errors.New("系统目录不能改名")
		}
		_, e = api.ChannelsEditTitle(ctx, &tg.ChannelsEditTitleRequest{Channel: channel(peer), Title: name})
	} else {
		req := &tg.MessagesEditMessageRequest{Peer: peer, ID: n.Msg}
		req.SetMessage(name)
		_, e = api.MessagesEditMessage(ctx, req)
	}
	if tgerr.Is(e, "MESSAGE_NOT_MODIFIED", "CHAT_NOT_MODIFIED") {
		return nil
	}
	return fail(e, false)
}

type uploadProgress struct{ fn drive.Progress }

func (p uploadProgress) Chunk(ctx context.Context, s uploader.ProgressState) error {
	p.fn(s.Uploaded, s.Total)
	return ctx.Err()
}
func (c *Client) Upload(ctx context.Context, n drive.Node, path string, r int64, progress drive.Progress) (drive.Node, error) {
	peer, e := c.peer(ctx, n.Chat)
	if e != nil {
		return n, e
	}
	api := c.client.API()
	media, e := uploadDocument(ctx, api, n, path, progress)
	if e != nil {
		return n, e
	}
	reply, e := api.MessagesSendMedia(ctx, &tg.MessagesSendMediaRequest{Peer: peer, Media: media, Message: n.Description(), RandomID: r})
	if e != nil {
		return n, fail(e, true)
	}
	return receipt(n, r, reply)
}
func uploadDocument(ctx context.Context, api *tg.Client, n drive.Node, path string, progress drive.Progress) (*tg.InputMediaUploadedDocument, error) {
	f, e := uploader.NewUploader(api).WithProgress(uploadProgress{progress}).FromPath(ctx, path)
	if e != nil {
		return nil, fail(e, false)
	}
	typ := mime.TypeByExtension(filepath.Ext(n.Name))
	if typ == "" {
		typ = "application/octet-stream"
	}
	media := &tg.InputMediaUploadedDocument{File: f, MimeType: typ, ForceFile: true, Attributes: []tg.DocumentAttributeClass{&tg.DocumentAttributeFilename{FileName: n.Name}}}
	return media, nil
}

func receipt(n drive.Node, r int64, reply tg.UpdatesClass) (drive.Node, error) {
	if x, ok := reply.(*tg.UpdateShortSentMessage); ok && x.ID > 0 {
		if doc, ok := document(&tg.Message{Media: x.Media}); ok && doc.Size == n.Size {
			n.Msg = x.ID
			n.FileID = strconv.FormatInt(doc.ID, 10)
			return n, nil
		}
	}
	if items, ok := reply.(interface{ GetUpdates() []tg.UpdateClass }); ok {
		var expected int
		for _, update := range items.GetUpdates() {
			if x, ok := update.(*tg.UpdateMessageID); ok && x.RandomID == r {
				expected = x.ID
				break
			}
		}
		for _, update := range items.GetUpdates() {
			var m tg.MessageClass
			switch x := update.(type) {
			case *tg.UpdateNewChannelMessage:
				m = x.Message
			case *tg.UpdateNewMessage:
				m = x.Message
			}
			if msg, ok := m.(*tg.Message); ok && msg.ID == expected && expected > 0 {
				if !matchesPeer(n.Chat, msg.PeerID) {
					continue
				}
				if doc, ok := document(msg); ok && doc.Size == n.Size {
					n.Msg = msg.ID
					n.FileID = strconv.FormatInt(doc.ID, 10)
					return n, nil
				}
			}
		}
	}
	return n, drive.Uncertain{Err: errors.New("上传结果待核对，请检查频道")}
}
func document(msg *tg.Message) (*tg.Document, bool) {
	if m, ok := msg.Media.(*tg.MessageMediaDocument); ok {
		doc, ok := m.Document.(*tg.Document)
		return doc, ok
	}
	return nil, false
}
func (c *Client) Download(ctx context.Context, n drive.Node, path string, progress drive.Progress) error {
	peer, e := c.peer(ctx, n.Chat)
	if e != nil {
		return e
	}
	api := c.client.API()
	ids := []tg.InputMessageClass{&tg.InputMessageID{ID: n.Msg}}
	var res tg.MessagesMessagesClass
	if ch := channel(peer); ch != nil {
		res, e = api.ChannelsGetMessages(ctx, &tg.ChannelsGetMessagesRequest{Channel: ch, ID: ids})
	} else {
		res, e = api.MessagesGetMessages(ctx, ids)
	}
	if e != nil {
		return fail(e, false)
	}
	if list, ok := res.AsModified(); ok {
		if protected(n.Chat, list.GetChats()) {
			return errors.New("此会话限制保存内容或已不可访问")
		}
		for _, entry := range list.GetMessages() {
			if m, ok := entry.(*tg.Message); ok && m.ID == n.Msg && matchesPeer(n.Chat, m.PeerID) {
				f, location := attachment(m)
				if location == nil || f.FileID != n.FileID || f.Size != n.Size {
					return errors.New("文件受保护或远端文件与本地索引不一致")
				}
				_, e = c.client.Download(location).WithSize(f.Size).WithProgress(func(done, total int64) { progress(done, n.Size) }).ToPath(ctx, path)
				return fail(e, false)
			}
		}
	}
	return errors.New("无法获取对应文件消息")
}
