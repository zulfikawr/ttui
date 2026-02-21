package telegram

import (
	"context"

	"github.com/gotd/td/tg"
)

type Client struct {
	Raw *tg.Client
}

func NewClient(raw *tg.Client) *Client {
	return &Client{Raw: raw}
}

// GetDialogs fetches the recent chat list
func (c *Client) GetDialogs(ctx context.Context, limit int) ([]tg.DialogClass, []tg.UserClass, []tg.ChatClass, error) {
	resp, err := c.Raw.MessagesGetDialogs(ctx, &tg.MessagesGetDialogsRequest{
		Limit:      limit,
		OffsetPeer: &tg.InputPeerEmpty{},
	})
	if err != nil {
		return nil, nil, nil, err
	}

	switch dlg := resp.(type) {
	case *tg.MessagesDialogs:
		return dlg.Dialogs, dlg.Users, dlg.Chats, nil
	case *tg.MessagesDialogsSlice:
		return dlg.Dialogs, dlg.Users, dlg.Chats, nil
	default:
		return nil, nil, nil, nil
	}
}

// GetHistory fetches messages from a specific peer
func (c *Client) GetHistory(ctx context.Context, peer tg.InputPeerClass, limit int) (tg.MessagesMessagesClass, error) {
	return c.Raw.MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{
		Peer:  peer,
		Limit: limit,
	})
}
