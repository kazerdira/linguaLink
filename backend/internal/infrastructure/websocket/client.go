package websocket

import (
	"encoding/json"
	"log"
	"time"

	"github.com/gorilla/websocket"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	// Time allowed to write a message to the peer
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer
	pongWait = 60 * time.Second

	// Send pings to peer with this period (must be less than pongWait)
	pingPeriod = (pongWait * 9) / 10

	// Maximum message size allowed from peer
	maxMessageSize = 512 * 1024 // 512KB
)

// Client represents a WebSocket client connection
type Client struct {
	hub      *Hub
	conn     *websocket.Conn
	send     chan *Message
	UserID   primitive.ObjectID
	UserName string
}

// NewClient creates a new WebSocket client
func NewClient(hub *Hub, conn *websocket.Conn, userID primitive.ObjectID, userName string) *Client {
	return &Client{
		hub:      hub,
		conn:     conn,
		send:     make(chan *Message, 256),
		UserID:   userID,
		UserName: userName,
	}
}

// ReadPump pumps messages from the WebSocket connection to the hub
func (c *Client) ReadPump() {
	defer func() {
		c.hub.Unregister(c)
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		// Handle incoming message
		c.handleMessage(message)
	}
}

// WritePump pumps messages from the hub to the WebSocket connection
func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// Hub closed the channel
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			data, err := json.Marshal(message)
			if err != nil {
				log.Printf("Error marshaling message: %v", err)
				continue
			}

			if err := c.conn.WriteMessage(websocket.TextMessage, data); err != nil {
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

// handleMessage handles incoming WebSocket messages from the client
func (c *Client) handleMessage(data []byte) {
	var msg map[string]interface{}
	if err := json.Unmarshal(data, &msg); err != nil {
		log.Printf("Error unmarshaling message: %v", err)
		return
	}

	msgType, ok := msg["type"].(string)
	if !ok {
		return
	}

	switch MessageType(msgType) {
	case MessageTypePing:
		c.handlePing()

	case MessageTypeTyping:
		c.handleTyping(msg)

	case MessageTypeRead:
		c.handleRead(msg)

	case MessageTypeReaction:
		// Reactions are handled via HTTP API, WebSocket just echoes for real-time
		// The actual reaction persistence is done through POST /chats/:id/messages/:msgId/react
		log.Printf("Reaction message received via WebSocket from user %s (handled via API)", c.UserID.Hex())

	default:
		log.Printf("Unknown message type: %s", msgType)
	}
}

func (c *Client) handlePing() {
	message := &Message{
		Type:      MessageTypePong,
		Timestamp: time.Now(),
	}
	c.send <- message
}

func (c *Client) handleTyping(msg map[string]interface{}) {
	data, ok := msg["data"].(map[string]interface{})
	if !ok {
		return
	}

	chatID, _ := data["chat_id"].(string)
	isTyping, _ := data["is_typing"].(bool)
	recipientIDs, _ := data["recipient_ids"].([]interface{})

	recipients := make([]primitive.ObjectID, 0)
	for _, id := range recipientIDs {
		if idStr, ok := id.(string); ok {
			if oid, err := primitive.ObjectIDFromHex(idStr); err == nil {
				recipients = append(recipients, oid)
			}
		}
	}

	if len(recipients) > 0 {
		c.hub.BroadcastTyping(chatID, c.UserID, c.UserName, isTyping, recipients)
	}
}

func (c *Client) handleRead(msg map[string]interface{}) {
	// Handle read receipts
	data, ok := msg["data"].(map[string]interface{})
	if !ok {
		return
	}

	messageID, _ := data["message_id"].(string)
	chatID, _ := data["chat_id"].(string)
	recipientIDs, _ := data["recipient_ids"].([]interface{})

	recipients := make([]primitive.ObjectID, 0)
	for _, id := range recipientIDs {
		if idStr, ok := id.(string); ok {
			if oid, err := primitive.ObjectIDFromHex(idStr); err == nil {
				recipients = append(recipients, oid)
			}
		}
	}

	if len(recipients) > 0 {
		c.hub.BroadcastMessageStatus(messageID, chatID, "seen", c.UserID, recipients)
	}
}

// SendError sends an error message to the client
func (c *Client) SendError(code, message string) {
	errMsg := &Message{
		Type: MessageTypeError,
		Data: map[string]interface{}{
			"code":    code,
			"message": message,
		},
		Timestamp: time.Now(),
	}
	c.send <- errMsg
}
