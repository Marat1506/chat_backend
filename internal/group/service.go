package group

import (
	"chat_backend/internal/user"
	"chat_backend/pkg/logging"
	"context"
	"fmt"
	"github.com/google/uuid"
	"time"
)

type Service struct {
	storage     Storage
	userService *user.Service
	logger      *logging.Logger
}

func NewService(storage Storage, userService *user.Service, logger *logging.Logger) *Service {
	return &Service{
		storage:     storage,
		userService: userService,
		logger:      logger,
	}
}
func (s *Service) FindAll(ctx context.Context, userID string) ([]Group, error) {
	if userID == "" {
		return nil, fmt.Errorf("userID is required")
	}
	return s.storage.FindAll(ctx, userID)
}
func (s *Service) CreateGroup(ctx context.Context, dto CreateGroupDTO) (*Group, error) {
	// Check if owner exists
	_, err := s.userService.FindOne(ctx, dto.OwnerID)
	if err != nil {
		return nil, fmt.Errorf("owner with ID %s not found: %w", dto.OwnerID, err)
	}

	group := &Group{
		ID:        uuid.New().String(),
		Name:      dto.Name,
		OwnerID:   dto.OwnerID,
		Users:     []string{dto.OwnerID}, // Owner is automatically a user
		Admins:    []string{dto.OwnerID}, // Owner is automatically an admin
		Banned:    []string{},
		CreatedAt: time.Now(),
	}

	if err := s.storage.Create(ctx, group); err != nil {
		return nil, fmt.Errorf("failed to create group: %w", err)
	}

	return group, nil
}

func (s *Service) AddUserToGroup(ctx context.Context, dto AddUserToGroupDTO) error {
	group, err := s.storage.GetByID(ctx, dto.GroupID)
	if err != nil {
		return fmt.Errorf("group with ID %s not found: %w", dto.GroupID, err)
	}

	// Check if user exists
	_, err = s.userService.FindOne(ctx, dto.UserID)
	if err != nil {
		return fmt.Errorf("user with ID %s not found: %w", dto.UserID, err)
	}

	// Check if user is already in the group
	for _, userID := range group.Users {
		if userID == dto.UserID {
			return fmt.Errorf("user with ID %s is already in group %s", dto.UserID, dto.GroupID)
		}
	}

	// Check if user is banned
	for _, bannedID := range group.Banned {
		if bannedID == dto.UserID {
			return fmt.Errorf("user with ID %s is banned from group %s", dto.UserID, dto.GroupID)
		}
	}

	group.Users = append(group.Users, dto.UserID)

	if err := s.storage.Update(ctx, group); err != nil {
		return fmt.Errorf("failed to add user to group: %w", err)
	}

	return nil
}

func (s *Service) RemoveUserFromGroup(ctx context.Context, dto RemoveUserFromGroupDTO) error {
	group, err := s.storage.GetByID(ctx, dto.GroupID)
	if err != nil {
		return fmt.Errorf("group with ID %s not found: %w", dto.GroupID, err)
	}

	// Check if user is owner
	if group.OwnerID == dto.UserID {
		return fmt.Errorf("cannot remove owner from group %s", dto.GroupID)
	}

	// Remove user from users slice
	newUsers := []string{}
	found := false
	for _, userID := range group.Users {
		if userID == dto.UserID {
			found = true
		} else {
			newUsers = append(newUsers, userID)
		}
	}
	if !found {
		return fmt.Errorf("user with ID %s not found in group %s", dto.UserID, dto.GroupID)
	}
	group.Users = newUsers

	// Also remove from admins if they were an admin
	newAdmins := []string{}
	for _, adminID := range group.Admins {
		if adminID != dto.UserID {
			newAdmins = append(newAdmins, adminID)
		}
	}
	group.Admins = newAdmins

	// Also remove from banned if they were banned
	newBanned := []string{}
	for _, bannedID := range group.Banned {
		if bannedID != dto.UserID {
			newBanned = append(newBanned, bannedID)
		}
	}
	group.Banned = newBanned

	if err := s.storage.Update(ctx, group); err != nil {
		return fmt.Errorf("failed to remove user from group: %w", err)
	}

	return nil
}

func (s *Service) PromoteUserToAdmin(ctx context.Context, dto PromoteUserToAdminDTO) error {
	group, err := s.storage.GetByID(ctx, dto.GroupID)
	if err != nil {
		return fmt.Errorf("group with ID %s not found: %w", dto.GroupID, err)
	}

	// Check if user is in the group
	foundUser := false
	for _, userID := range group.Users {
		if userID == dto.UserID {
			foundUser = true
			break
		}
	}
	if !foundUser {
		return fmt.Errorf("user with ID %s not found in group %s", dto.UserID, dto.GroupID)
	}

	// Check if user is already an admin
	for _, adminID := range group.Admins {
		if adminID == dto.UserID {
			return fmt.Errorf("user with ID %s is already an admin in group %s", dto.UserID, dto.GroupID)
		}
	}

	group.Admins = append(group.Admins, dto.UserID)

	if err := s.storage.Update(ctx, group); err != nil {
		return fmt.Errorf("failed to promote user to admin: %w", err)
	}

	return nil
}

func (s *Service) DemoteAdminToUser(ctx context.Context, dto DemoteAdminToUserDTO) error {
	group, err := s.storage.GetByID(ctx, dto.GroupID)
	if err != nil {
		return fmt.Errorf("group with ID %s not found: %w", dto.GroupID, err)
	}

	// Check if user is owner
	if group.OwnerID == dto.UserID {
		return fmt.Errorf("cannot demote owner from admin in group %s", dto.GroupID)
	}

	// Remove user from admins slice
	newAdmins := []string{}
	found := false
	for _, adminID := range group.Admins {
		if adminID == dto.UserID {
			found = true
		} else {
			newAdmins = append(newAdmins, adminID)
		}
	}
	if !found {
		return fmt.Errorf("user with ID %s is not an admin in group %s", dto.UserID, dto.GroupID)
	}
	group.Admins = newAdmins

	if err := s.storage.Update(ctx, group); err != nil {
		return fmt.Errorf("failed to demote admin to user: %w", err)
	}

	return nil
}

func (s *Service) BanUserFromGroup(ctx context.Context, dto BanUserFromGroupDTO) error {
	group, err := s.storage.GetByID(ctx, dto.GroupID)
	if err != nil {
		return fmt.Errorf("group with ID %s not found: %w", dto.GroupID, err)
	}

	// Check if user is owner
	if group.OwnerID == dto.UserID {
		return fmt.Errorf("cannot ban owner from group %s", dto.GroupID)
	}

	// Check if user is already banned
	for _, bannedID := range group.Banned {
		if bannedID == dto.UserID {
			return fmt.Errorf("user with ID %s is already banned from group %s", dto.UserID, dto.GroupID)
		}
	}

	// Remove user from users slice
	newUsers := []string{}
	for _, userID := range group.Users {
		if userID != dto.UserID {
			newUsers = append(newUsers, userID)
		}
	}
	group.Users = newUsers

	// Remove user from admins slice
	newAdmins := []string{}
	for _, adminID := range group.Admins {
		if adminID != dto.UserID {
			newAdmins = append(newAdmins, adminID)
		}
	}
	group.Admins = newAdmins

	group.Banned = append(group.Banned, dto.UserID)

	if err := s.storage.Update(ctx, group); err != nil {
		return fmt.Errorf("failed to ban user from group: %w", err)
	}

	return nil
}

func (s *Service) UnbanUserFromGroup(ctx context.Context, dto UnbanUserFromGroupDTO) error {
	group, err := s.storage.GetByID(ctx, dto.GroupID)
	if err != nil {
		return fmt.Errorf("group with ID %s not found: %w", dto.GroupID, err)
	}

	// Remove user from banned slice
	newBanned := []string{}
	found := false
	for _, bannedID := range group.Banned {
		if bannedID == dto.UserID {
			found = true
		} else {
			newBanned = append(newBanned, bannedID)
		}
	}
	if !found {
		return fmt.Errorf("user with ID %s is not banned from group %s", dto.UserID, dto.GroupID)
	}
	group.Banned = newBanned

	if err := s.storage.Update(ctx, group); err != nil {
		return fmt.Errorf("failed to unban user from group: %w", err)
	}

	return nil
}

func (s *Service) GetMessages(ctx context.Context, groupID string) ([]Message, error) {
	if groupID == "" {
		return nil, fmt.Errorf("groupID is required")
	}
	return s.storage.GetMessages(ctx, groupID)
}
