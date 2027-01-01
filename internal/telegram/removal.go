package telegram

import (
	"context"
	"errors"
	"strconv"

	"craftcloud/internal/drive"
	"github.com/gotd/td/tg"
	"github.com/gotd/td/tgerr"
)

func (c *Client) LeaveChannel(ctx context.Context, id string) error {
	peer, err := c.peer(ctx, id)
	if err != nil {
		return fail(err, false)
	}
	ch := channel(peer)
	if ch == nil || strconv.FormatInt(ch.ChannelID, 10) != id {
		return errors.New("目标不是频道")
	}
	_, err = c.client.API().ChannelsLeaveChannel(ctx, ch)
	if tgerr.Is(err, "USER_CREATOR") {
		return errors.New("创建者无法直接退出频道。可在 Telegram 转让所有权，或选择“从我的文件移除”。")
	}
	if err != nil {
		return fail(err, true)
	}
	c.mu.Lock()
	delete(c.peers, id)
	c.mu.Unlock()
	return nil
}

func deleteIDs(nodes []drive.Node) (string, []int, error) {
	if len(nodes) == 0 || len(nodes) > 10 {
		return "", nil, errors.New("无效的删除批次")
	}
	chat := nodes[0].Chat
	var ids []int
	seen := map[int]bool{}
	for _, n := range nodes {
		if chat == "" || n.Chat != chat || n.Dir || n.Parent == "" || n.Linked != "" || n.Recalled || n.Imported || n.ReadOnly || n.Msg <= 0 {
			return "", nil, errors.New("删除批次包含不同会话或受保护的项目")
		}
		if !seen[n.Msg] {
			ids = append(ids, n.Msg)
			seen[n.Msg] = true
		}
	}
	return chat, ids, nil
}
func (c *Client) Delete(ctx context.Context, n drive.Node) error {
	return c.DeleteGroup(ctx, []drive.Node{n})
}
func (c *Client) DeleteGroup(ctx context.Context, nodes []drive.Node) error {
	id, ids, err := deleteIDs(nodes)
	if err != nil {
		return err
	}
	peer, err := c.peer(ctx, id)
	if err != nil {
		return fail(err, false)
	}
	api := c.client.API()
	if ch := channel(peer); ch != nil && id == strconv.FormatInt(ch.ChannelID, 10) {
		_, err = api.ChannelsDeleteMessages(ctx, &tg.ChannelsDeleteMessagesRequest{Channel: ch, ID: ids})
	} else {
		// This RPC has no peer field. Never fall back to it for a channel.
		basic, group := peer.(*tg.InputPeerChat)
		_, self := peer.(*tg.InputPeerSelf)
		if !(group && id == groupKey(basic.ChatID) || self && id == "me") {
			return errors.New("删除目标与会话不匹配")
		}
		_, err = api.MessagesDeleteMessages(ctx, &tg.MessagesDeleteMessagesRequest{ID: ids, Revoke: true})
	}
	return fail(err, true)
}
