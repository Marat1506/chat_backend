package group

import (
	"context"
)

type Storage interface {
	Create(ctx context.Context, group *Group) error
	FindAll(ctx context.Context, userID string) ([]Group, error)
	GetByID(ctx context.Context, groupID string) (*Group, error)
	Update(ctx context.Context, group *Group) error
	Delete(ctx context.Context, groupID string) error
	GetMessages(ctx context.Context, groupID string) ([]Message, error)
}
