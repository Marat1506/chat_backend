package group

import (
	"time"
)

type Group struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	OwnerID   string    `json:"owner_id"`
	Users     []string  `json:"users"`
	Admins    []string  `json:"admins"`
	Banned    []string  `json:"banned"`
	CreatedAt time.Time `json:"created_at"`
}

type Message struct {
	ID         string    `json:"id"`
	GroupID    string    `json:"group_id"`
	SenderUUID string    `json:"sender_uuid"`
	SenderName string    `json:"sender_name"`
	Text       string    `json:"text"`
	Timestamp  time.Time `json:"timestamp"`
}
