package telegram

import (
	"context"
	"errors"
	"time"

	"github.com/gotd/td/telegram/uploader"
	"github.com/gotd/td/tg"
)

// Re-read the channel on each attempt. A previous edit might have succeeded
// before a timeout, or the owner may have chosen a different photo meanwhile.
func (c *Client) ownedChannel(ctx context.Context, chat string) (*tg.Channel, error) {
	peer, err := c.peer(ctx, chat)
	if err != nil {
		return nil, fail(err, false)
	}
	ch := channel(peer)
	if ch == nil {
		return nil, errors.New("无效的频道")
	}
	result, err := c.client.API().ChannelsGetChannels(ctx, []tg.InputChannelClass{ch})
	if err != nil {
		return nil, fail(err, false)
	}
	for _, entity := range result.GetChats() {
		if v, ok := entity.(*tg.Channel); ok && v.ID == ch.ChannelID && v.Creator && v.Broadcast {
			return v, nil
		}
	}
	return nil, errors.New("当前账号不是频道创建者")
}

func (c *Client) SetChannelAvatar(ctx context.Context, chat string) error {
	if len(c.avatar) == 0 {
		return errors.New("缺少频道头像资源")
	}
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	ch, err := c.ownedChannel(ctx, chat)
	if err != nil {
		return err
	}
	if _, empty := ch.Photo.(*tg.ChatPhotoEmpty); !empty {
		return nil
	}
	api := c.client.API()
	file, err := uploader.NewUploader(api).FromBytes(ctx, "cc.png", c.avatar)
	if err != nil {
		return fail(err, false)
	}
	_, err = api.ChannelsEditPhoto(ctx, &tg.ChannelsEditPhotoRequest{
		Channel: ch.AsInput(), Photo: &tg.InputChatUploadedPhoto{File: file},
	})
	return fail(err, false)
}
