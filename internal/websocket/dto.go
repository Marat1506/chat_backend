package websocket

type MessageDTO struct {
	ID           string `json:"id"`
	SenderUUID   string `json:"sender_uuid"`
	SenderName   string `json:"sender_name"`
	ReceiverUUID string `json:"receiver_uuid,omitempty"`
	ReceiverName string `json:"receiver_name,omitempty"`
	GroupID      string `json:"group_id,omitempty"`
	Text         string `json:"text,omitempty"`
	ImageURL     string `json:"image_url,omitempty"`
	Timestamp    int64  `json:"timestamp"`
	MessageType  string `json:"message_type"`
}
