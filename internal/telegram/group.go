package telegram

import (
	"context"
	"errors"
	"strconv"

	"craftcloud/internal/drive"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
)

var _ drive.GroupRemote = (*Client)(nil)

// Telegram needs a document reference for each album entry. Stage the files
// sequentially, preserving their original bytes, then publish a single group.
func (c *Client) UploadGroup(ctx context.Context, items []drive.GroupItem) ([]drive.GroupResult, error) {
	if len(items) < 2 || len(items) > 10 {
		return nil, drive.ErrGroupUnsupported
	}
	peer, e := c.peer(ctx, items[0].Node.Chat)
	if e != nil {
		return nil, e
	}
	api := c.client.API()
	docs := make([]*tg.Document, 0, len(items))
	for _, item := range items {
		if item.Node.Chat != items[0].Node.Chat {
			return nil, errors.New("分组目标不一致")
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		media, err := uploadDocument(ctx, api, item.Node, item.Node.Local, item.Progress)
		if err != nil {
			return nil, err
		}
		staged, err := api.MessagesUploadMedia(ctx, &tg.MessagesUploadMediaRequest{Peer: peer, Media: media})
		if err != nil {
			return nil, groupError(err, false)
		}
		doc, ok := document(&tg.Message{Media: staged})
		if !ok || doc.Size != item.Node.Size {
			return nil, drive.ErrGroupUnsupported
		}
		docs = append(docs, doc)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	reply, err := api.MessagesSendMultiMedia(ctx, groupRequest(peer, items, docs))
	if err != nil {
		return nil, groupError(err, true)
	}
	return groupReceipts(items, docs, reply), nil
}

func groupError(err error, submitted bool) error {
	if tgerr.Is(err, "MULTI_MEDIA_TOO_LONG", "MEDIA_INVALID", "GROUPED_MEDIA_INVALID", "MEDIA_GROUPED_INVALID", "SLOWMODE_MULTI_MSGS_DISABLED") {
		return drive.ErrGroupUnsupported
	}
	return fail(err, submitted)
}

func groupRequest(peer tg.InputPeerClass, items []drive.GroupItem, docs []*tg.Document) *tg.MessagesSendMultiMediaRequest {
	req := &tg.MessagesSendMultiMediaRequest{Peer: peer}
	for i, item := range items {
		ref := new(tg.InputDocument)
		ref.FillFrom(docs[i])
		req.MultiMedia = append(req.MultiMedia, tg.InputSingleMedia{Media: &tg.InputMediaDocument{ID: ref}, RandomID: item.Random, Message: item.Node.Description()})
	}
	return req
}

func groupReceipts(items []drive.GroupItem, docs []*tg.Document, reply tg.UpdatesClass) []drive.GroupResult {
	results := make([]drive.GroupResult, len(items))
	seen := map[int]bool{}
	_, full := reply.(interface{ GetUpdates() []tg.UpdateClass })
	for i, item := range items {
		n, err := receipt(item.Node, item.Random, reply)
		if !full || err != nil || seen[n.Msg] || n.FileID != strconv.FormatInt(docs[i].ID, 10) {
			results[i] = drive.GroupResult{Node: item.Node, Err: drive.Uncertain{Err: errors.New("缺少可核对的分组回执，请先检查频道")}}
			continue
		}
		seen[n.Msg] = true
		results[i] = drive.GroupResult{Node: n}
	}
	return results
}
