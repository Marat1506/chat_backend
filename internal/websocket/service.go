package websocket

import (
	"chat_backend/pkg/logging"
	"context"
	"time"
)

type Service struct {
	storage Storage
	logger  *logging.Logger
}

func NewService(storage Storage, logger *logging.Logger) *Service {
	return &Service{
		storage: storage,
		logger:  logger,
	}
}

func (s *Service) SaveMessage(ctx context.Context, message *Message) error {
	message.Timestamp = time.Now()

	if message.GroupID != "" {
		message.MessageType = "group"
		return s.storage.CreateGroupMessage(ctx, message)
	} else {
		message.MessageType = "private"
		return s.storage.CreatePrivateMessage(ctx, message)
	}
}

func (s *Service) GetMessages(ctx context.Context, senderUUID, receiverUUID, groupID string, limit, offset int) ([]Message, error) {
	if groupID != "" {
		return s.storage.GetGroupMessages(ctx, groupID, limit, offset)
	}
	return s.storage.GetPrivateMessages(ctx, senderUUID, receiverUUID, limit, offset)
}
