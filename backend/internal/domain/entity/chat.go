package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ChatType represents the type of chat
type ChatType string

const (
	ChatTypeOneOnOne ChatType = "one_on_one"
	ChatTypeGroup    ChatType = "group"
)

// Chat represents a conversation between users
type Chat struct {
	ID                  primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	Type                ChatType             `bson:"type" json:"type"`
	Participants        []primitive.ObjectID `bson:"participants" json:"participants"`
	ConnectionID        *primitive.ObjectID  `bson:"connection_id,omitempty" json:"connection_id,omitempty"` // For one-on-one
	GroupID             *primitive.ObjectID  `bson:"group_id,omitempty" json:"group_id,omitempty"`           // For group chats
	LastMessageID       *primitive.ObjectID  `bson:"last_message_id,omitempty" json:"last_message_id,omitempty"`
	LastMessageAt       *time.Time           `bson:"last_message_at,omitempty" json:"last_message_at,omitempty"`
	LastMessageText     string               `bson:"last_message_text,omitempty" json:"last_message_text,omitempty"` // Preview
	LastMessageType     MessageType          `bson:"last_message_type,omitempty" json:"last_message_type,omitempty"` // Type of last message
	LastMessagePollID   *primitive.ObjectID  `bson:"last_message_poll_id,omitempty" json:"last_message_poll_id,omitempty"`
	LastMessageEventID  *primitive.ObjectID  `bson:"last_message_event_id,omitempty" json:"last_message_event_id,omitempty"`
	LastMessageIsEdited bool                 `bson:"last_message_is_edited" json:"last_message_is_edited"`
	MessageCount        int64                `bson:"message_count" json:"message_count"`
	CreatedAt           time.Time            `bson:"created_at" json:"created_at"`
	UpdatedAt           time.Time            `bson:"updated_at" json:"updated_at"`
}

// ChatMember represents a participant's specific settings in a chat
type ChatMember struct {
	ID                     primitive.ObjectID  `bson:"_id,omitempty" json:"id"`
	ChatID                 primitive.ObjectID  `bson:"chat_id" json:"chat_id"`
	UserID                 primitive.ObjectID  `bson:"user_id" json:"user_id"`
	LastReadMessageID      *primitive.ObjectID `bson:"last_read_message_id,omitempty" json:"last_read_message_id,omitempty"`
	LastReadAt             *time.Time          `bson:"last_read_at,omitempty" json:"last_read_at,omitempty"`
	UnreadCount            int                 `bson:"unread_count" json:"unread_count"`
	IsMuted                bool                `bson:"is_muted" json:"is_muted"`
	MutedUntil             *time.Time          `bson:"muted_until,omitempty" json:"muted_until,omitempty"`
	NotificationPreference NotificationPref    `bson:"notification_preference" json:"notification_preference"`
	IsPinned               bool                `bson:"is_pinned" json:"is_pinned"`
	IsArchived             bool                `bson:"is_archived" json:"is_archived"`
	CustomWallpaper        string              `bson:"custom_wallpaper,omitempty" json:"custom_wallpaper,omitempty"`
	JoinedAt               time.Time           `bson:"joined_at" json:"joined_at"`
	LeftAt                 *time.Time          `bson:"left_at,omitempty" json:"left_at,omitempty"`
}

// NotificationPref represents notification preferences for a chat
type NotificationPref string

const (
	NotificationPrefAll          NotificationPref = "all"
	NotificationPrefMentionsOnly NotificationPref = "mentions_only"
	NotificationPrefMuted        NotificationPref = "muted"
)

// NewOneOnOneChat creates a new one-on-one chat
func NewOneOnOneChat(user1ID, user2ID, connectionID primitive.ObjectID) *Chat {
	now := time.Now()
	return &Chat{
		ID:           primitive.NewObjectID(),
		Type:         ChatTypeOneOnOne,
		Participants: []primitive.ObjectID{user1ID, user2ID},
		ConnectionID: &connectionID,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

// NewGroupChat creates a new group chat
func NewGroupChat(groupID primitive.ObjectID, participants []primitive.ObjectID) *Chat {
	now := time.Now()
	return &Chat{
		ID:           primitive.NewObjectID(),
		Type:         ChatTypeGroup,
		Participants: participants,
		GroupID:      &groupID,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

// IsParticipant checks if a user is a participant in the chat
func (c *Chat) IsParticipant(userID primitive.ObjectID) bool {
	for _, p := range c.Participants {
		if p == userID {
			return true
		}
	}
	return false
}

// GetOtherParticipant returns the other participant in a one-on-one chat
func (c *Chat) GetOtherParticipant(userID primitive.ObjectID) *primitive.ObjectID {
	if c.Type != ChatTypeOneOnOne {
		return nil
	}

	for _, p := range c.Participants {
		if p != userID {
			return &p
		}
	}
	return nil
}

// UpdateLastMessage updates the last message info
func (c *Chat) UpdateLastMessage(messageID primitive.ObjectID, messageText string, messageType MessageType, pollID, eventID *primitive.ObjectID) {
	now := time.Now()
	c.LastMessageID = &messageID
	c.LastMessageAt = &now
	c.LastMessageText = messageText
	if len(c.LastMessageText) > 100 {
		c.LastMessageText = c.LastMessageText[:100] + "..."
	}
	c.LastMessageType = messageType
	c.LastMessagePollID = pollID
	c.LastMessageEventID = eventID
	c.MessageCount++
	c.UpdatedAt = now
}

// NewChatMember creates a new chat member
func NewChatMember(chatID, userID primitive.ObjectID) *ChatMember {
	now := time.Now()
	return &ChatMember{
		ID:                     primitive.NewObjectID(),
		ChatID:                 chatID,
		UserID:                 userID,
		UnreadCount:            0,
		IsMuted:                false,
		NotificationPreference: NotificationPrefAll,
		IsPinned:               false,
		IsArchived:             false,
		JoinedAt:               now,
	}
}

// Mute mutes the chat for a duration
func (cm *ChatMember) Mute(duration time.Duration) {
	cm.IsMuted = true
	if duration > 0 {
		until := time.Now().Add(duration)
		cm.MutedUntil = &until
	} else {
		cm.MutedUntil = nil // Muted indefinitely
	}
}

// Unmute unmutes the chat
func (cm *ChatMember) Unmute() {
	cm.IsMuted = false
	cm.MutedUntil = nil
}

// IsMutedNow checks if the chat is currently muted
func (cm *ChatMember) IsMutedNow() bool {
	if !cm.IsMuted {
		return false
	}
	if cm.MutedUntil == nil {
		return true // Muted indefinitely
	}
	return time.Now().Before(*cm.MutedUntil)
}

// MarkAsRead marks messages as read up to a certain message
func (cm *ChatMember) MarkAsRead(messageID primitive.ObjectID) {
	now := time.Now()
	cm.LastReadMessageID = &messageID
	cm.LastReadAt = &now
	cm.UnreadCount = 0
}

// IncrementUnread increments the unread count
func (cm *ChatMember) IncrementUnread() {
	cm.UnreadCount++
}
