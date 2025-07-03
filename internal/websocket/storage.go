package websocket

import (
	"context"
)

type Storage interface {
	CreatePrivateMessage(ctx context.Context, message *Message) error
	CreateGroupMessage(ctx context.Context, message *Message) error
	GetPrivateMessages(ctx context.Context, user1UUID, user2UUID string, limit, offset int) ([]Message, error)
	GetGroupMessages(ctx context.Context, groupID string, limit, offset int) ([]Message, error)
}


