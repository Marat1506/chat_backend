package websocket

import (
	"chat_backend/internal/user"
	"context"
	"encoding/json"
	"fmt"
)

type Hub struct {
	// Registered clients.
	clients map[*Client]bool

	// Inbound messages from the clients.
	broadcast chan []byte

	// Register requests from the clients.
	register chan *Client

	// Unregister requests from clients.
	unregister  chan *Client
	userService *user.Service
	wsService   *Service
}

func NewHub(userService *user.Service, wsService *Service) *Hub {
	return &Hub{
		broadcast:   make(chan []byte),
		register:    make(chan *Client),
		unregister:  make(chan *Client),
		clients:     make(map[*Client]bool),
		userService: userService,
		wsService:   wsService,
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
			}
		case message := <-h.broadcast:
			var msg Message
			if err := json.Unmarshal(message, &msg); err == nil {
				// Save message to appropriate storage
				err := h.wsService.SaveMessage(context.Background(), &msg)
				if err != nil {
					fmt.Printf("Error saving message: %v\n", err)
				}

				// Broadcast logic
				for client := range h.clients {
					send := false

					if msg.GroupID != "" {
						// Group message - send to all group members
						// Здесь нужно добавить проверку, что клиент состоит в группе
						send = true
					} else {
						// Private message
						send = msg.ReceiverUUID == client.userID || msg.SenderUUID == client.userID
					}

					if send {
						select {
						case client.send <- message:
						default:
							close(client.send)
							delete(h.clients, client)
						}
					}
				}
			}
		}
	}
}
