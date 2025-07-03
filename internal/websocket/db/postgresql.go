package db

import (
	"chat_backend/internal/websocket"
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

type db struct {
	client *pgxpool.Pool
}

func NewStorage(client *pgxpool.Pool) websocket.Storage {
	return &db{client: client}
}

func (d *db) CreatePrivateMessage(ctx context.Context, message *websocket.Message) error {
	query := `INSERT INTO messages (id, sender_uuid, sender_name, receiver_uuid, receiver_name, text, image_url, timestamp) 
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := d.client.Exec(ctx, query,
		message.ID,
		message.SenderUUID,
		message.SenderName,
		message.ReceiverUUID,
		message.ReceiverName,
		message.Text,
		message.ImageURL,
		message.Timestamp.Unix())
	if err != nil {
		return fmt.Errorf("failed to create private message: %w", err)
	}
	return nil
}

func (d *db) CreateGroupMessage(ctx context.Context, message *websocket.Message) error {
	query := `INSERT INTO group_messages (id, sender_uuid, sender_name, group_id, text, image_url, timestamp) 
	          VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := d.client.Exec(ctx, query,
		message.ID,
		message.SenderUUID,
		message.SenderName,
		message.GroupID,
		message.Text,
		message.ImageURL,
		message.Timestamp.Unix())
	if err != nil {
		return fmt.Errorf("failed to create group message: %w", err)
	}
	return nil
}

func (d *db) GetPrivateMessages(ctx context.Context, senderUUID, receiverUUID string, limit, offset int) ([]websocket.Message, error) {
	query := `SELECT id, sender_uuid, sender_name, receiver_uuid, receiver_name, text, image_url, timestamp 
	          FROM messages 
	          WHERE ((sender_uuid = $1 AND receiver_uuid = $2) OR (sender_uuid = $2 AND receiver_uuid = $1))
	          ORDER BY timestamp DESC 
	          LIMIT $3 OFFSET $4`

	rows, err := d.client.Query(ctx, query, senderUUID, receiverUUID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get private messages: %w", err)
	}
	defer rows.Close()

	var messages []websocket.Message
	for rows.Next() {
		var msg websocket.Message
		var createdAtUnix int64
		if err := rows.Scan(
			&msg.ID,
			&msg.SenderUUID,
			&msg.SenderName,
			&msg.ReceiverUUID,
			&msg.ReceiverName,
			&msg.Text,
			&msg.ImageURL,
			&createdAtUnix); err != nil {
			return nil, fmt.Errorf("failed to scan private message: %w", err)
		}
		msg.Timestamp = time.Unix(createdAtUnix, 0)
		msg.MessageType = "private"
		messages = append(messages, msg)
	}

	return messages, nil
}

func (d *db) GetGroupMessages(ctx context.Context, groupID string, limit, offset int) ([]websocket.Message, error) {
	query := `SELECT id, sender_uuid, sender_name, group_id, text, image_url, timestamp 
	          FROM group_messages 
	          WHERE group_id = $1
	          ORDER BY timestamp DESC 
	          LIMIT $2 OFFSET $3`

	rows, err := d.client.Query(ctx, query, groupID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get group messages: %w", err)
	}
	defer rows.Close()

	var messages []websocket.Message
	for rows.Next() {
		var msg websocket.Message
		var createdAtUnix int64
		if err := rows.Scan(
			&msg.ID,
			&msg.SenderUUID,
			&msg.SenderName,
			&msg.GroupID,
			&msg.Text,
			&msg.ImageURL,
			&createdAtUnix); err != nil {
			return nil, fmt.Errorf("failed to scan group message: %w", err)
		}
		msg.Timestamp = time.Unix(createdAtUnix, 0)
		msg.MessageType = "group"
		messages = append(messages, msg)
	}

	return messages, nil
}
