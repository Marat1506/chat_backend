package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"time"
)

const (
	// Time allowed to write a message to the peer.
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer.
	pongWait = 60 * time.Second

	// Send pings to peer with this period. Must be less than pongWait.
	pingPeriod = (pongWait * 9) / 10

	// Maximum message size allowed from peer.
	maxMessageSize = 512
)

// Client is a middleman between the websocket connection and the hub.

type Client struct {
	hub *Hub
	// The websocket connection.
	conn *websocket.Conn
	// Buffered channel of outbound messages.
	send chan []byte
	// User ID from JWT token
	userID string
}

// readPump pumps messages from the websocket connection to the hub.
//
// The application runs readPump in a goroutine for each individual connection.
// The application ensures that there is at most one reader per connection by
// invoking websocket.Conn.ReadMessage in a goroutine.
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, messageBytes, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				fmt.Errorf("WebSocket error: %v", err)
			}
			break // Выходим из цикла при любой ошибке чтения
		}

		var msg Message
		if err := json.Unmarshal(messageBytes, &msg); err != nil {
			fmt.Errorf("Failed to unmarshal message: %v", err)
			continue
		}

		// Валидация обязательных полей
		if msg.GroupID == "" && msg.ReceiverUUID == "" {
			fmt.Errorf("Message must have either group_id or receiver_uuid")
			continue
		}

		msg.ID = uuid.New().String()
		msg.SenderUUID = c.userID
		msg.Timestamp = time.Now()

		// Получаем информацию об отправителе
		if sender, err := c.hub.userService.FindOne(context.Background(), c.userID); err == nil {
			msg.SenderName = sender.Username
		}

		// Для личных сообщений получаем имя получателя
		if msg.ReceiverUUID != "" {
			if receiver, err := c.hub.userService.FindOne(context.Background(), msg.ReceiverUUID); err == nil {
				msg.ReceiverName = receiver.Username
			}
		}

		// Определяем тип сообщения
		if msg.GroupID != "" {
			msg.MessageType = "group"
		} else {
			msg.MessageType = "private"
		}

		updatedMessageBytes, err := json.Marshal(msg)
		if err != nil {
			fmt.Errorf("Failed to marshal message: %v", err)
			continue
		}

		c.hub.broadcast <- updatedMessageBytes
	}
}

// writePump pumps messages from the hub to the websocket connection.
//
// A goroutine running writePump is started for each connection.
// The application ensures that there is at most one writer to a connection by
// invoking websocket.Conn.WriteMessage in a goroutine.
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
