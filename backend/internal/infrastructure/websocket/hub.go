package websocket

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/lingualink/backend/internal/infrastructure/persistence/redis"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// InterServerMessage defines the payload sent over Redis
type InterServerMessage struct {
	RecipientID string      `json:"recipient_id"`
	MsgType     MessageType `json:"msg_type"`
	Data        interface{} `json:"data"`
}

// MessageType represents the type of WebSocket message
type MessageType string

const (
	MessageTypeMessage           MessageType = "message"
	MessageTypeTyping            MessageType = "typing"
	MessageTypeMessageStatus     MessageType = "message_status"
	MessageTypePresence          MessageType = "presence"
	MessageTypeReaction          MessageType = "reaction"
	MessageTypeRead              MessageType = "read"
	MessageTypePing              MessageType = "ping"
	MessageTypePong              MessageType = "pong"
	MessageTypeError             MessageType = "error"
	MessageTypeConnectionRequest MessageType = "connection_request"
	MessageTypeBlockStatus       MessageType = "block_status"
	MessageTypeConnectionChange  MessageType = "connection_change"

	// Group-specific message types
	MessageTypeGroupMessage MessageType = "group_message"
	MessageTypeGroupTyping  MessageType = "group_typing"
	MessageTypeMemberJoined MessageType = "member_joined"
	MessageTypeMemberLeft   MessageType = "member_left"
	MessageTypeGroupUpdated MessageType = "group_updated"
	MessageTypePollCreated  MessageType = "poll_created"
	MessageTypePollVote     MessageType = "poll_vote"
	MessageTypePollClosed   MessageType = "poll_closed"
	MessageTypeEventCreated MessageType = "event_created"
	MessageTypeEventRSVP    MessageType = "event_rsvp"
)

// Message represents a WebSocket message
type Message struct {
	Type       MessageType          `json:"type"`
	Data       interface{}          `json:"data,omitempty"`
	Recipients []primitive.ObjectID `json:"-"` // Internal use, not serialized
	Timestamp  time.Time            `json:"timestamp"`
}

// PresenceHandler is a callback for handling presence changes with privacy support
type PresenceHandler func(userID primitive.ObjectID, status string)

// Hub manages WebSocket connections
type Hub struct {
	// Registered clients
	clients map[primitive.ObjectID]*Client

	// Inbound messages from clients
	broadcast chan *Message

	// Register requests from clients
	register chan *Client

	// Unregister requests from clients
	unregister chan *Client

	// Mutex for thread-safe access
	mu sync.RWMutex

	// Redis Client reference
	redisClient *redis.Client

	// Presence change handler (for privacy-aware broadcasting)
	presenceHandler PresenceHandler
}

// NewHub creates a new WebSocket Hub
func NewHub(redisClient *redis.Client) *Hub {
	return &Hub{
		clients:     make(map[primitive.ObjectID]*Client),
		broadcast:   make(chan *Message, 256),
		register:    make(chan *Client),
		unregister:  make(chan *Client),
		redisClient: redisClient,
	}
}

// SetPresenceHandler sets the callback for presence changes
func (h *Hub) SetPresenceHandler(handler PresenceHandler) {
	h.presenceHandler = handler
}

// Run starts the hub's main loop
func (h *Hub) Run() {
	// Start listening for Redis broadcasts in a separate goroutine
	go h.subscribeToRedis()

	for {
		select {
		case client := <-h.register:
			h.registerClient(client)

		case client := <-h.unregister:
			h.unregisterClient(client)

		case message := <-h.broadcast:
			h.broadcastMessage(message)
		}
	}
}

func (h *Hub) registerClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	// Close existing connection for the same user (device replacement)
	if existingClient, ok := h.clients[client.UserID]; ok {
		close(existingClient.send)
		delete(h.clients, client.UserID)
	}

	h.clients[client.UserID] = client
	log.Printf("Client registered: %s", client.UserID.Hex())

	// Broadcast presence update - use handler if available, else fallback
	if h.presenceHandler != nil {
		go h.presenceHandler(client.UserID, "online")
	} else {
		go h.BroadcastPresence(client.UserID, "online")
	}
}

func (h *Hub) unregisterClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	// Only unregister if this is the current client for this user
	// (avoids closing channel twice when a new connection replaced the old one)
	if existingClient, ok := h.clients[client.UserID]; ok && existingClient == client {
		delete(h.clients, client.UserID)
		close(client.send)
		log.Printf("Client unregistered: %s", client.UserID.Hex())

		// Broadcast presence update - use handler if available, else fallback
		if h.presenceHandler != nil {
			go h.presenceHandler(client.UserID, "offline")
		} else {
			go h.BroadcastPresence(client.UserID, "offline")
		}
	}
}

func (h *Hub) broadcastMessage(message *Message) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, recipientID := range message.Recipients {
		if client, ok := h.clients[recipientID]; ok {
			select {
			case client.send <- message:
			default:
				// Client's send channel is full, close it
				close(client.send)
				delete(h.clients, client.UserID)
			}
		}
	}
}

// Register registers a client with the hub
func (h *Hub) Register(client *Client) {
	h.register <- client
}

// Unregister unregisters a client from the hub
func (h *Hub) Unregister(client *Client) {
	h.unregister <- client
}

// SendToUser sends a message to a specific user
func (h *Hub) SendToUser(userID primitive.ObjectID, msgType MessageType, data interface{}) {
	h.mu.RLock()
	client, ok := h.clients[userID]
	h.mu.RUnlock()

	if ok {
		message := &Message{
			Type:      msgType,
			Data:      data,
			Timestamp: time.Now(),
		}
		select {
		case client.send <- message:
		default:
			// Client's send channel is full, close it
			close(client.send)
			h.mu.Lock()
			delete(h.clients, userID)
			h.mu.Unlock()
		}
	} else {
		// User is NOT on this server. Publish to Redis so other servers can check.
		payload := InterServerMessage{
			RecipientID: userID.Hex(),
			MsgType:     msgType,
			Data:        data,
		}

		payloadBytes, err := json.Marshal(payload)
		if err == nil {
			// Publish to global channel
			// Use background context for async publishing
			h.redisClient.Publish(context.Background(), "server_broadcast", payloadBytes)
		} else {
			log.Printf("Error marshalling redis payload: %v", err)
		}
	}
}

// New method: Listen for messages from other servers
func (h *Hub) subscribeToRedis() {
	ctx := context.Background()
	pubsub := h.redisClient.Subscribe(ctx, "server_broadcast")
	defer pubsub.Close()

	ch := pubsub.Channel()

	for msg := range ch {
		var payload InterServerMessage
		if err := json.Unmarshal([]byte(msg.Payload), &payload); err != nil {
			log.Printf("Error unmarshalling redis message: %v", err)
			continue
		}

		// Convert string ID back to ObjectID
		objID, err := primitive.ObjectIDFromHex(payload.RecipientID)
		if err != nil {
			continue
		}

		// Check if the recipient is connected to THIS server
		h.mu.RLock()
		client, ok := h.clients[objID]
		h.mu.RUnlock()

		if ok {
			// Found them locally! Send the message.
			select {
			case client.send <- &Message{
				Type:      payload.MsgType,
				Data:      payload.Data,
				Timestamp: time.Now(),
			}:
			default:
				close(client.send)
				// Use lock for deletion to be safe
				h.mu.Lock()
				delete(h.clients, objID)
				h.mu.Unlock()
			}
		}
	}
}

// SendToUsers sends a message to multiple users
func (h *Hub) SendToUsers(userIDs []primitive.ObjectID, msgType MessageType, data interface{}) {
	message := &Message{
		Type:       msgType,
		Data:       data,
		Recipients: userIDs,
		Timestamp:  time.Now(),
	}
	h.broadcast <- message
}

// BroadcastMessage sends a message to chat participants
func (h *Hub) BroadcastMessage(participants []primitive.ObjectID, data interface{}) {
	h.SendToUsers(participants, MessageTypeMessage, data)
}

// BroadcastTyping sends a typing indicator to chat participants
func (h *Hub) BroadcastTyping(chatID string, userID primitive.ObjectID, userName string, isTyping bool, recipients []primitive.ObjectID) {
	data := map[string]interface{}{
		"chat_id":   chatID,
		"user_id":   userID.Hex(),
		"user_name": userName,
		"is_typing": isTyping,
	}
	h.SendToUsers(recipients, MessageTypeTyping, data)
}

// BroadcastMessageStatus sends a message status update
func (h *Hub) BroadcastMessageStatus(messageID string, chatID string, status string, userID primitive.ObjectID, recipients []primitive.ObjectID) {
	data := map[string]interface{}{
		"message_id": messageID,
		"chat_id":    chatID,
		"status":     status,
		"user_id":    userID.Hex(),
		"timestamp":  time.Now(),
	}
	h.SendToUsers(recipients, MessageTypeMessageStatus, data)
}

// BroadcastReaction sends a reaction update
func (h *Hub) BroadcastReaction(messageID string, chatID string, userID primitive.ObjectID, emoji string, removed bool, recipients []primitive.ObjectID) {
	data := map[string]interface{}{
		"message_id": messageID,
		"chat_id":    chatID,
		"user_id":    userID.Hex(),
		"emoji":      emoji,
		"removed":    removed,
	}
	h.SendToUsers(recipients, MessageTypeReaction, data)
}

// BroadcastPresence sends a presence update to all connected clients
// DEPRECATED: Use BroadcastPresenceToUsers for privacy-aware broadcasting
func (h *Hub) BroadcastPresence(userID primitive.ObjectID, status string) {
	data := map[string]interface{}{
		"user_id":   userID.Hex(),
		"status":    status,
		"is_online": status == "online",
	}

	if status == "offline" {
		data["last_seen"] = time.Now()
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	message := &Message{
		Type:      MessageTypePresence,
		Data:      data,
		Timestamp: time.Now(),
	}

	// Send to all connected clients
	for _, client := range h.clients {
		select {
		case client.send <- message:
		default:
		}
	}
}

// BroadcastPresenceToUsers sends a presence update only to specific users (privacy-aware)
func (h *Hub) BroadcastPresenceToUsers(userID primitive.ObjectID, status string, recipients []primitive.ObjectID) {
	data := map[string]interface{}{
		"user_id":   userID.Hex(),
		"status":    status,
		"is_online": status == "online",
	}

	if status == "offline" {
		data["last_seen"] = time.Now()
	}

	h.SendToUsers(recipients, MessageTypePresence, data)
}

// IsUserOnline checks if a user is currently connected
func (h *Hub) IsUserOnline(userID primitive.ObjectID) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	_, ok := h.clients[userID]
	return ok
}

// GetOnlineUsers returns a list of online user IDs from a given list
func (h *Hub) GetOnlineUsers(userIDs []primitive.ObjectID) []primitive.ObjectID {
	h.mu.RLock()
	defer h.mu.RUnlock()

	online := make([]primitive.ObjectID, 0)
	for _, userID := range userIDs {
		if _, ok := h.clients[userID]; ok {
			online = append(online, userID)
		}
	}
	return online
}

// GetConnectedCount returns the number of connected clients
func (h *Hub) GetConnectedCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// ==================== Group-specific broadcast methods ====================

// BroadcastGroupMessage sends a message to group chat participants
func (h *Hub) BroadcastGroupMessage(groupID string, participants []primitive.ObjectID, data interface{}) {
	h.SendToUsers(participants, MessageTypeGroupMessage, data)
}

// BroadcastGroupTyping sends a typing indicator to group chat participants
func (h *Hub) BroadcastGroupTyping(groupID string, chatID string, userID primitive.ObjectID, userName string, isTyping bool, recipients []primitive.ObjectID) {
	data := map[string]interface{}{
		"group_id":  groupID,
		"chat_id":   chatID,
		"user_id":   userID.Hex(),
		"user_name": userName,
		"is_typing": isTyping,
	}
	h.SendToUsers(recipients, MessageTypeGroupTyping, data)
}

// BroadcastMemberJoined notifies group members when someone joins
func (h *Hub) BroadcastMemberJoined(groupID string, userID primitive.ObjectID, userName string, avatarURL string, recipients []primitive.ObjectID) {
	data := map[string]interface{}{
		"group_id":   groupID,
		"user_id":    userID.Hex(),
		"user_name":  userName,
		"avatar_url": avatarURL,
		"joined_at":  time.Now(),
	}
	h.SendToUsers(recipients, MessageTypeMemberJoined, data)
}

// BroadcastMemberLeft notifies group members when someone leaves
func (h *Hub) BroadcastMemberLeft(groupID string, userID primitive.ObjectID, userName string, recipients []primitive.ObjectID) {
	data := map[string]interface{}{
		"group_id":  groupID,
		"user_id":   userID.Hex(),
		"user_name": userName,
		"left_at":   time.Now(),
	}
	h.SendToUsers(recipients, MessageTypeMemberLeft, data)
}

// BroadcastGroupUpdated notifies group members when group info is updated
func (h *Hub) BroadcastGroupUpdated(groupID string, updateType string, recipients []primitive.ObjectID) {
	data := map[string]interface{}{
		"group_id":    groupID,
		"update_type": updateType,
		"updated_at":  time.Now(),
	}
	h.SendToUsers(recipients, MessageTypeGroupUpdated, data)
}

// SerializeMessage serializes a message to JSON
func SerializeMessage(msg *Message) ([]byte, error) {
	return json.Marshal(msg)
}
