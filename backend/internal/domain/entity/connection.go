package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ConnectionRequestStatus represents the status of a connection request
type ConnectionRequestStatus string

const (
	ConnectionRequestPending   ConnectionRequestStatus = "pending"
	ConnectionRequestAccepted  ConnectionRequestStatus = "accepted"
	ConnectionRequestDeclined  ConnectionRequestStatus = "declined"
	ConnectionRequestExpired   ConnectionRequestStatus = "expired"
	ConnectionRequestCancelled ConnectionRequestStatus = "cancelled"
)

// ConnectionRequest represents a request to connect with another user
type ConnectionRequest struct {
	ID            primitive.ObjectID      `bson:"_id,omitempty" json:"id"`
	SenderID      primitive.ObjectID      `bson:"sender_id" json:"sender_id"`
	ReceiverID    primitive.ObjectID      `bson:"receiver_id" json:"receiver_id"`
	Message       string                  `bson:"message" json:"message"`               // 30-500 chars
	LanguageFocus string                  `bson:"language_focus" json:"language_focus"` // ISO code
	SuggestedTime *time.Time              `bson:"suggested_time,omitempty" json:"suggested_time,omitempty"`
	Status        ConnectionRequestStatus `bson:"status" json:"status"`
	CreatedAt     time.Time               `bson:"created_at" json:"created_at"`
	RespondedAt   *time.Time              `bson:"responded_at,omitempty" json:"responded_at,omitempty"`
	ExpiresAt     time.Time               `bson:"expires_at" json:"expires_at"`
}

// Connection represents an established connection between two users
type Connection struct {
	ID                 primitive.ObjectID  `bson:"_id,omitempty" json:"id"`
	User1ID            primitive.ObjectID  `bson:"user_1_id" json:"user_1_id"`
	User2ID            primitive.ObjectID  `bson:"user_2_id" json:"user_2_id"`
	LanguageFocus      string              `bson:"language_focus" json:"language_focus"`
	ChatID             *primitive.ObjectID `bson:"chat_id,omitempty" json:"chat_id,omitempty"`
	ConnectedAt        time.Time           `bson:"connected_at" json:"connected_at"`
	TotalMessages      int64               `bson:"total_messages" json:"total_messages"`
	LastMessageAt      *time.Time          `bson:"last_message_at,omitempty" json:"last_message_at,omitempty"`
	ConnectionStrength int                 `bson:"connection_strength" json:"connection_strength"` // 0-100
	CreatedAt          time.Time           `bson:"created_at" json:"created_at"`
	UpdatedAt          time.Time           `bson:"updated_at" json:"updated_at"`
}

// ConnectionSettings represents user-specific settings for a connection
type ConnectionSettings struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	ConnectionID primitive.ObjectID `bson:"connection_id" json:"connection_id"`
	UserID       primitive.ObjectID `bson:"user_id" json:"user_id"`
	IsFavorite   bool               `bson:"is_favorite" json:"is_favorite"`
	Notes        string             `bson:"notes" json:"notes"` // Private notes
	Nickname     string             `bson:"nickname" json:"nickname"`
	BlockedAt    *time.Time         `bson:"blocked_at,omitempty" json:"blocked_at,omitempty"`
	UpdatedAt    time.Time          `bson:"updated_at" json:"updated_at"`
}

// BlockedUser represents a blocked user relationship
type BlockedUser struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	BlockerID primitive.ObjectID `bson:"blocker_id" json:"blocker_id"`
	BlockedID primitive.ObjectID `bson:"blocked_id" json:"blocked_id"`
	Reason    BlockReason        `bson:"reason" json:"reason"`
	Notes     string             `bson:"notes" json:"notes"` // Private notes
	BlockedAt time.Time          `bson:"blocked_at" json:"blocked_at"`
}

// BlockReason represents the reason for blocking
type BlockReason string

const (
	BlockReasonSpam          BlockReason = "spam"
	BlockReasonHarassment    BlockReason = "harassment"
	BlockReasonUncomfortable BlockReason = "uncomfortable"
	BlockReasonOther         BlockReason = "other"
)

// Follow represents a follow relationship (one-way)
type Follow struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	FollowerID  primitive.ObjectID `bson:"follower_id" json:"follower_id"`
	FollowingID primitive.ObjectID `bson:"following_id" json:"following_id"`
	CreatedAt   time.Time          `bson:"created_at" json:"created_at"`
}

// NewConnectionRequest creates a new connection request
func NewConnectionRequest(senderID, receiverID primitive.ObjectID, message, languageFocus string) *ConnectionRequest {
	now := time.Now()
	return &ConnectionRequest{
		ID:            primitive.NewObjectID(),
		SenderID:      senderID,
		ReceiverID:    receiverID,
		Message:       message,
		LanguageFocus: languageFocus,
		Status:        ConnectionRequestPending,
		CreatedAt:     now,
		ExpiresAt:     now.Add(7 * 24 * time.Hour), // Expires in 7 days
	}
}

// Accept accepts the connection request
func (cr *ConnectionRequest) Accept() {
	now := time.Now()
	cr.Status = ConnectionRequestAccepted
	cr.RespondedAt = &now
}

// Decline declines the connection request
func (cr *ConnectionRequest) Decline() {
	now := time.Now()
	cr.Status = ConnectionRequestDeclined
	cr.RespondedAt = &now
}

// Cancel cancels the connection request (by sender)
func (cr *ConnectionRequest) Cancel() {
	cr.Status = ConnectionRequestCancelled
}

// IsExpired checks if the request has expired
func (cr *ConnectionRequest) IsExpired() bool {
	return time.Now().After(cr.ExpiresAt) && cr.Status == ConnectionRequestPending
}

// IsPending checks if the request is still pending
func (cr *ConnectionRequest) IsPending() bool {
	return cr.Status == ConnectionRequestPending && !cr.IsExpired()
}

// NewConnection creates a new connection from an accepted request
func NewConnection(request *ConnectionRequest) *Connection {
	now := time.Now()
	return &Connection{
		ID:                 primitive.NewObjectID(),
		User1ID:            request.SenderID,
		User2ID:            request.ReceiverID,
		LanguageFocus:      request.LanguageFocus,
		ChatID:             nil, // Chat will be created on-demand when users start messaging
		ConnectedAt:        now,
		TotalMessages:      0,
		ConnectionStrength: 0,
		CreatedAt:          now,
		UpdatedAt:          now,
	}
}

// InvolvesUser checks if a user is part of this connection
func (c *Connection) InvolvesUser(userID primitive.ObjectID) bool {
	return c.User1ID == userID || c.User2ID == userID
}

// GetOtherUser returns the other user in the connection
func (c *Connection) GetOtherUser(userID primitive.ObjectID) primitive.ObjectID {
	if c.User1ID == userID {
		return c.User2ID
	}
	return c.User1ID
}

// IncrementMessages increments the message count and updates strength
func (c *Connection) IncrementMessages() {
	c.TotalMessages++
	now := time.Now()
	c.LastMessageAt = &now
	c.UpdatedAt = now
	c.updateStrength(1) // +1 for each message
}

// updateStrength updates connection strength
func (c *Connection) updateStrength(delta int) {
	c.ConnectionStrength += delta
	if c.ConnectionStrength > 100 {
		c.ConnectionStrength = 100
	}
	if c.ConnectionStrength < 0 {
		c.ConnectionStrength = 0
	}
}

// DecayStrength reduces strength due to inactivity
func (c *Connection) DecayStrength(daysSinceLastMessage int) {
	if daysSinceLastMessage >= 7 {
		c.updateStrength(-5)
		c.UpdatedAt = time.Now()
	}
}

// NewConnectionSettings creates new connection settings for a user
func NewConnectionSettings(connectionID, userID primitive.ObjectID) *ConnectionSettings {
	return &ConnectionSettings{
		ID:           primitive.NewObjectID(),
		ConnectionID: connectionID,
		UserID:       userID,
		IsFavorite:   false,
		UpdatedAt:    time.Now(),
	}
}

// NewBlockedUser creates a new blocked user entry
func NewBlockedUser(blockerID, blockedID primitive.ObjectID, reason BlockReason) *BlockedUser {
	return &BlockedUser{
		ID:        primitive.NewObjectID(),
		BlockerID: blockerID,
		BlockedID: blockedID,
		Reason:    reason,
		BlockedAt: time.Now(),
	}
}

// NewFollow creates a new follow relationship
func NewFollow(followerID, followingID primitive.ObjectID) *Follow {
	return &Follow{
		ID:          primitive.NewObjectID(),
		FollowerID:  followerID,
		FollowingID: followingID,
		CreatedAt:   time.Now(),
	}
}
