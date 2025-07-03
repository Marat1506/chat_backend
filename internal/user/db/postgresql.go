package db

import (
	"chat_backend/internal/user"
	"chat_backend/pkg/client/postgresql"
	"chat_backend/pkg/logging"
	"context"
	"fmt"
	"github.com/jackc/pgconn"
	"github.com/jackc/pgx/v4"
	"golang.org/x/crypto/bcrypt"
	"strings"
)

func formatQuery(q string) string {
	return strings.ReplaceAll(strings.ReplaceAll(q, "\t", ""), "\n", " ")
}

type storage struct {
	client postgresql.Client
	logger *logging.Logger
}

func (s *storage) Login(ctx context.Context, email string, password string) (*user.User, error) {
	q := `SELECT id, email, username, password FROM users WHERE email = $1`

	s.logger.Trace("SQL запрос %s", formatQuery(q))

	var u user.User
	err := s.client.QueryRow(ctx, q, email).Scan(
		&u.ID,
		&u.Email,
		&u.Username,
		&u.Password,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("неверный email или пароль")
		}

		if pgErr, ok := err.(*pgconn.PgError); ok {
			newErr := fmt.Errorf("SQL ошибка: %s, Detail: %s", pgErr.Message, pgErr.Detail)
			s.logger.Error(newErr)
			return nil, newErr
		}

		return nil, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
	if err != nil {
		return nil, fmt.Errorf("неверный email или пароль")
	}

	return &u, nil
}

func (s *storage) Create(ctx context.Context, user *user.User) (*user.User, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("ошибка при хешировании пароля: %v", err)
	}
	user.Password = string(hashedPassword)

	q := `INSERT INTO users (email, username, password) VALUES ($1, $2, $3) RETURNING id`

	s.logger.Trace("SQL запрос: %s", formatQuery(q))
	if err := s.client.QueryRow(ctx, q, user.Email, user.Username, user.Password).Scan(&user.ID); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok {
			newErr := fmt.Errorf("SQL ошибка: %s, Detail: %s", pgErr.Message, pgErr.Detail)
			s.logger.Error(newErr)
			return nil, newErr
		}
		return nil, err
	}
	return user, nil
}

func (s *storage) FindAll(ctx context.Context) ([]user.User, error) {
	q := `SELECT id, email, username, password FROM users`

	s.logger.Trace("SQL запрос: %s", formatQuery(q))

	rows, err := s.client.Query(ctx, q)
	if err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok {
			newErr := fmt.Errorf("SQL ошибка: %s, Detail: %s", pgErr.Message, pgErr.Detail)
			s.logger.Error(newErr)
			return nil, newErr
		}
		return nil, err
	}
	defer rows.Close()

	var users []user.User
	for rows.Next() {
		var u user.User
		err := rows.Scan(
			&u.ID,
			&u.Email,
			&u.Username,
			&u.Password,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func (s *storage) FindOne(ctx context.Context, id string) (user.User, error) {
	q := `SELECT id, email, username, password FROM users WHERE id = $1`
	s.logger.Trace("SQL запрос: %s", formatQuery(q))
	var u user.User
	err := s.client.QueryRow(ctx, q, id).Scan(&u.ID, &u.Email, &u.Username, &u.Password)
	if err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok {
			newErr := fmt.Errorf("SQL ошибка: %s, Detail: %s", pgErr.Message, pgErr.Detail)
			s.logger.Error(newErr)
			return user.User{}, newErr
		}
		return user.User{}, err
	}
	return u, nil
}

func (s *storage) Update(ctx context.Context, user user.User) error {
	//TODO implement me
	panic("implement me")
}

func (s *storage) Delete(ctx context.Context, id string) error {
	//TODO implement me
	panic("implement me")
}

func NewStorage(client postgresql.Client, logger *logging.Logger) user.Storage {
	return &storage{
		client: client,
		logger: logger,
	}
}
