package user

import (
	"chat_backend/pkg/jwt"
	"chat_backend/pkg/logging"
	"context"
)

type Service struct {
	storage Storage
	logger  *logging.Logger
}

type RegistrationResponse struct {
	Success bool   `json:"success"`
	Token   string `json:"token"`
	Text    string `json:"text"`
}
type LoginResponse struct {
	Success bool   `json:"success"`
	Token   string `json:"token"`
	UserID  string `json:"user_id"`
}

func NewService(storage Storage, logger *logging.Logger) *Service {
	return &Service{
		storage: storage,
		logger:  logger,
	}
}

func (s *Service) CreateUser(ctx context.Context, dto CreateUserDto) (*RegistrationResponse, error) {
	user := &User{
		Email:    dto.Email,
		Username: dto.Username,
		Password: dto.Password,
	}
	user, err := s.storage.Create(ctx, user)
	if err != nil {
		return nil, err
	}
	token, err := jwt.GenerateToken(user.ID, user.Email)
	if err != nil {
		s.logger.Error("Ошибка генерации токена", err)
		return nil, err
	}
	return &RegistrationResponse{
		Success: true,
		Token:   token,
		Text:    "регистрация прошла успешно",
	}, nil

}

func (s *Service) Login(ctx context.Context, email, password string) (*LoginResponse, error) {
	user, err := s.storage.Login(ctx, email, password)
	if err != nil {
		return nil, err
	}
	token, err := jwt.GenerateToken(user.ID, user.Email)
	if err != nil {
		s.logger.Error("Ошибка генерации токена", err)
		return nil, err
	}
	return &LoginResponse{
		Success: true,
		Token:   token,
		UserID:  user.ID,
	}, nil
}

func (s *Service) FindOne(ctx context.Context, id string) (*User, error) {
	user, err := s.storage.FindOne(ctx, id)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *Service) FindAll(ctx context.Context) ([]User, error) {
	users, err := s.storage.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	return users, nil
}
