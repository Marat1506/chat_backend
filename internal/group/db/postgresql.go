package db

import (
	"chat_backend/internal/group"
	"chat_backend/pkg/client/postgresql"
	"context"
	"fmt"
	"time"
)

type db struct {
	client postgresql.Client
}

func NewStorage(client postgresql.Client) group.Storage {
	return &db{client: client}
}

func (d *db) Create(ctx context.Context, group *group.Group) error {
	query := `INSERT INTO groups (id, name, owner_id, users, admins, banned, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := d.client.Exec(ctx, query, group.ID, group.Name, group.OwnerID, group.Users, group.Admins, group.Banned, group.CreatedAt.Unix())
	if err != nil {
		return fmt.Errorf("failed to create group: %w", err)
	}
	return nil
}

func (d *db) FindAll(ctx context.Context, userID string) ([]group.Group, error) {
	query := `
        SELECT id, name, owner_id, users, admins, banned, created_at 
        FROM groups 
        WHERE $1 = ANY(users) OR $1 = ANY(admins) OR $1 = owner_id
        ORDER BY created_at DESC
    `

	rows, err := d.client.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch groups: %w", err)
	}
	defer rows.Close()

	var groups []group.Group

	for rows.Next() {
		var grp group.Group
		var createdAtUnix int64
		var users, admins, banned []string

		err := rows.Scan(
			&grp.ID,
			&grp.Name,
			&grp.OwnerID,
			&users,
			&admins,
			&banned,
			&createdAtUnix,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan group row: %w", err)
		}

		grp.Users = users
		grp.Admins = admins
		grp.Banned = banned
		grp.CreatedAt = time.Unix(createdAtUnix, 0)

		groups = append(groups, grp)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error after scanning groups: %w", err)
	}

	return groups, nil
}

func (d *db) GetByID(ctx context.Context, groupID string) (*group.Group, error) {
	query := `SELECT id, name, owner_id, users, admins, banned, created_at FROM groups WHERE id = $1`
	var grp group.Group
	var createdAtUnix int64
	var users, admins, banned []string

	err := d.client.QueryRow(ctx, query, groupID).Scan(&grp.ID, &grp.Name, &grp.OwnerID, &users, &admins, &banned, &createdAtUnix)
	if err != nil {
		return nil, fmt.Errorf("failed to get group by ID: %w", err)
	}

	grp.Users = users
	grp.Admins = admins
	grp.Banned = banned
	grp.CreatedAt = time.Unix(createdAtUnix, 0)

	return &grp, nil
}

func (d *db) Update(ctx context.Context, group *group.Group) error {
	query := `UPDATE groups SET name = $1, owner_id = $2, users = $3, admins = $4, banned = $5, created_at = $6 WHERE id = $7`
	_, err := d.client.Exec(ctx, query, group.Name, group.OwnerID, group.Users, group.Admins, group.Banned, group.CreatedAt.Unix(), group.ID)
	if err != nil {
		return fmt.Errorf("failed to update group: %w", err)
	}
	return nil
}

func (d *db) Delete(ctx context.Context, groupID string) error {
	query := `DELETE FROM groups WHERE id = $1`
	_, err := d.client.Exec(ctx, query, groupID)
	if err != nil {
		return fmt.Errorf("failed to delete group: %w", err)
	}
	return nil
}

// Add this to your ./group/db/postgresql.go file

func (d *db) GetMessages(ctx context.Context, groupID string) ([]group.Message, error) {
	query := `
        SELECT id, group_id, sender_uuid, sender_name, text, timestamp
        FROM group_messages 
        WHERE group_id = $1
        ORDER BY timestamp ASC
    `

	rows, err := d.client.Query(ctx, query, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch group messages: %w", err)
	}
	defer rows.Close()

	var messages []group.Message

	for rows.Next() {
		var msg group.Message
		var createdAtUnix int64

		err := rows.Scan(
			&msg.ID,
			&msg.GroupID,
			&msg.SenderUUID,
			&msg.SenderName,
			&msg.Text,
			&createdAtUnix,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan message row: %w", err)
		}

		msg.Timestamp = time.Unix(createdAtUnix, 0)
		messages = append(messages, msg)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error after scanning messages: %w", err)
	}

	return messages, nil
}
