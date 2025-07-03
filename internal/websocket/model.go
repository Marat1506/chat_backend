package websocket

import (
	"time"
)

type Message struct {
	ID           string    `json:"id"`
	SenderUUID   string    `json:"sender_uuid"`
	SenderName   string    `json:"sender_name"`
	ReceiverUUID string    `json:"receiver_uuid,omitempty"` // omitempty для групповых сообщений
	ReceiverName string    `json:"receiver_name,omitempty"`
	GroupID      string    `json:"group_id,omitempty"` // Добавляем поле для ID группы
	Text         string    `json:"text,omitempty"`
	ImageURL     string    `json:"image_url,omitempty"`
	Timestamp    time.Time `json:"timestamp"`
	MessageType  string    `json:"message_type"` // "private" или "group"
}
