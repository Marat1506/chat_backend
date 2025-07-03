package websocket

import (
	apperror "chat_backend/internal/aperror"
	"chat_backend/internal/user"
	"chat_backend/pkg/jwt"
	"chat_backend/pkg/logging"
	"encoding/json"
	"fmt"
	"github.com/gorilla/websocket"
	"github.com/julienschmidt/httprouter"
	"net/http"
	"os"
	"strconv"
	"strings"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

const (
	getMessages = "/messages"
)

type handler struct {
	logger      *logging.Logger
	hub         *Hub
	userService *user.Service
	wsService   *Service
}

func (h handler) Register(router *httprouter.Router) {
	router.HandlerFunc(http.MethodGet, getMessages, apperror.Middleware(h.GetMessages))
	router.GET("/images/*filepath", func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		// Добавляем логирование для отладки
		filePath := "./images/" + p.ByName("filepath")
		fmt.Println("Attempting to serve file:", filePath)

		// Проверяем существование файла
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			http.Error(w, "File not found", http.StatusNotFound)
			return
		}

		// Устанавливаем правильные заголовки
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Cache-Control", "public, max-age=31536000")

		http.ServeFile(w, r, filePath)
	})
}

func NewHandler(logger *logging.Logger, hub *Hub, userService *user.Service, wsService *Service) *handler {
	return &handler{
		logger:      logger,
		hub:         hub,
		userService: userService,
		wsService:   wsService,
	}
}

func (h handler) GetMessages(w http.ResponseWriter, r *http.Request) error {
	// Получаем параметры
	senderUUID := r.URL.Query().Get("sender_uuid")
	receiverUUID := r.URL.Query().Get("receiver_uuid")
	groupID := r.URL.Query().Get("group_id")

	limit, offset := getPaginationParams(r)

	if groupID == "" && (senderUUID == "" || receiverUUID == "") {
		return fmt.Errorf("either group_id or both sender_uuid and receiver_uuid are required")
	}

	messages, err := h.wsService.GetMessages(r.Context(), senderUUID, receiverUUID, groupID, limit, offset)
	if err != nil {
		h.logger.Error("Failed to get messages", err)
		return err
	}

	w.WriteHeader(http.StatusOK)
	return json.NewEncoder(w).Encode(messages)
}

func getPaginationParams(r *http.Request) (limit, offset int) {
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit = 50
	offset = 0

	if limitStr != "" {
		limit, _ = strconv.Atoi(limitStr)
	}
	if offsetStr != "" {
		offset, _ = strconv.Atoi(offsetStr)
	}

	return
}
func (h *handler) ServeWs(w http.ResponseWriter, r *http.Request) {
	// Получаем токен из query параметра
	tokenString := r.URL.Query().Get("token")
	fmt.Println("tokenString = ", tokenString)
	if tokenString == "" {
		// Пробуем получить из заголовка (для обратной совместимости)
		authHeader := r.Header.Get("Authorization")
		if authHeader != "" {
			tokenString = strings.TrimPrefix(authHeader, "Bearer ")
		} else {
			h.logger.Error("No token provided")
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
	}
	claims, err := jwt.ParseToken(tokenString)
	if err != nil {
		h.logger.Errorf("Failed to parse token: %v", err)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	upgrader.CheckOrigin = func(r *http.Request) bool {
		return true
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.logger.Errorf("Failed to upgrade connection: %v", err)
		return
	}

	client := &Client{
		hub:    h.hub,
		conn:   conn,
		send:   make(chan []byte, 256),
		userID: claims.UserID,
	}
	client.hub.register <- client

	// Отправляем приветственное сообщение
	welcomeMsg := map[string]interface{}{
		"type":    "welcome",
		"message": "Connected to chat",
		"user_id": claims.UserID,
	}
	welcomeBytes, _ := json.Marshal(welcomeMsg)
	client.send <- welcomeBytes

	go client.writePump()
	go client.readPump()
}
