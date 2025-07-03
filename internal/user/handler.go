package user

import (
	apperror "chat_backend/internal/aperror"
	"chat_backend/internal/handlers"
	"chat_backend/pkg/logging"
	"encoding/json"
	"fmt"
	"github.com/julienschmidt/httprouter"
	"net/http"
)

const (
	userSigninURL = "/users/signin"
	userURL       = "/users/:uuid"
	userLoginURL  = "/users/login"
	findAllUsers  = "/users"
	findOneUser   = "/users/findone"
)

type handler struct {
	logger  *logging.Logger
	service *Service
}

func (h handler) Register(router *httprouter.Router) {
	router.HandlerFunc(http.MethodPost, userSigninURL, apperror.Middleware(h.CreateUser))
	router.HandlerFunc(http.MethodPost, userLoginURL, apperror.Middleware(h.Login))
	router.HandlerFunc(http.MethodGet, findAllUsers, apperror.Middleware(h.FindAll))
	router.HandlerFunc(http.MethodGet, findOneUser, apperror.Middleware(h.FindOne))

}

func NewHandler(service *Service, logger *logging.Logger) handlers.Handler {
	return &handler{
		logger:  logger,
		service: service,
	}

}

func (h handler) CreateUser(w http.ResponseWriter, r *http.Request) error {
	var dto CreateUserDto
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		h.logger.Error("Ошибка - невалидные параметры")

		return err
	}

	h.logger.Info("INFO = ", dto)

	user, err := h.service.CreateUser(r.Context(), dto)
	if err != nil {
		h.logger.Error("Ошибка при создании пользователя", err)
		return err
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
	return nil

}

func (h handler) Login(w http.ResponseWriter, r *http.Request) error {
	var dto LoginDto
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		h.logger.Error("Ошибка - невалидные параметры")

		return err
	}

	h.logger.Info("INFO = ", dto)
	response, err := h.service.Login(r.Context(), dto.Email, dto.Password)

	if err != nil {
		h.logger.Error("ошибка при входе в аккаунт", err)
		return err
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)

	return nil

}

func (h handler) FindAll(w http.ResponseWriter, r *http.Request) error {
	users, err := h.service.FindAll(r.Context())
	if err != nil {
		return err
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(users)
	return nil
}

func (h handler) FindOne(w http.ResponseWriter, r *http.Request) error {
	id := r.URL.Query().Get("uuid") // Получаем UUID из query-параметра
	if id == "" {
		return fmt.Errorf("параметр uuid обязателен")
	}
	h.logger.Info("INFO = ", id)
	user, err := h.service.FindOne(r.Context(), id)
	if err != nil {
		h.logger.Error(err)
		return err
	}
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(user)
	return nil
}
