package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// MessageType represents the type of a message
type MessageType string

const (
	MessageTypeText   MessageType = "text"
	MessageTypeImage  MessageType = "image"
	MessageTypeVoice  MessageType = "voice"
	MessageTypeVideo  MessageType = "video"
	MessageTypeFile   MessageType = "file"
	MessageTypeSystem MessageType = "system"
	MessageTypePoll   MessageType = "poll"
	MessageTypeEvent  MessageType = "event"
)

// MessageStatus represents the delivery status of a message
type MessageStatus string

const (
	MessageStatusSending   MessageStatus = "sending"
	MessageStatusSent      MessageStatus = "sent"
	MessageStatusDelivered MessageStatus = "delivered"
	MessageStatusSeen      MessageStatus = "seen"
)

// Message represents a chat message
type Message struct {
	ID          primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	ChatID      primitive.ObjectID   `bson:"chat_id" json:"chat_id"`
	SenderID    primitive.ObjectID   `bson:"sender_id" json:"sender_id"`
	Type        MessageType          `bson:"type" json:"type"`
	Content     string               `bson:"content" json:"content"`
	Metadata    *MessageMetadata     `bson:"metadata,omitempty" json:"metadata,omitempty"`
	ReplyToID   *primitive.ObjectID  `bson:"reply_to_id,omitempty" json:"reply_to_id,omitempty"`
	ReplyTo     *MessagePreview      `bson:"reply_to,omitempty" json:"reply_to,omitempty"`
	Reactions   []Reaction           `bson:"reactions" json:"reactions"`
	Status      MessageStatus        `bson:"status" json:"status"`
	DeliveredAt *time.Time           `bson:"delivered_at,omitempty" json:"delivered_at,omitempty"`
	SeenAt      *time.Time           `bson:"seen_at,omitempty" json:"seen_at,omitempty"`
	EditedAt    *time.Time           `bson:"edited_at,omitempty" json:"edited_at,omitempty"`
	EditCount   int                  `bson:"edit_count" json:"edit_count"`
	DeletedAt   *time.Time           `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
	HiddenFor   []primitive.ObjectID `bson:"hidden_for,omitempty" json:"hidden_for,omitempty"`
	IsForwarded bool                 `bson:"is_forwarded" json:"is_forwarded"`
	IsPinned    bool                 `bson:"is_pinned" json:"is_pinned"`
	PinnedAt    *time.Time           `bson:"pinned_at,omitempty" json:"pinned_at,omitempty"`
	PinnedBy    *primitive.ObjectID  `bson:"pinned_by,omitempty" json:"pinned_by,omitempty"`
	CreatedAt   time.Time            `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time            `bson:"updated_at" json:"updated_at"`
}

// MessageMetadata contains additional metadata for different message types
type MessageMetadata struct {
	// For media messages
	MimeType     string     `bson:"mime_type,omitempty" json:"mime_type,omitempty"`
	FileSize     int64      `bson:"file_size,omitempty" json:"file_size,omitempty"`
	Duration     int        `bson:"duration,omitempty" json:"duration,omitempty"` // seconds for voice/video
	Dimensions   *Dimension `bson:"dimensions,omitempty" json:"dimensions,omitempty"`
	ThumbnailURL string     `bson:"thumbnail_url,omitempty" json:"thumbnail_url,omitempty"`
	Filename     string     `bson:"filename,omitempty" json:"filename,omitempty"`
	URL          string     `bson:"url,omitempty" json:"url,omitempty"`

	// For text messages
	Mentions         []primitive.ObjectID `bson:"mentions,omitempty" json:"mentions,omitempty"`
	LanguageDetected string               `bson:"language_detected,omitempty" json:"language_detected,omitempty"`

	// For system messages
	SystemType string `bson:"system_type,omitempty" json:"system_type,omitempty"`

	// For poll messages
	PollID string `bson:"poll_id,omitempty" json:"poll_id,omitempty"`

	// For event messages
	EventID string `bson:"event_id,omitempty" json:"event_id,omitempty"`
}

// Dimension represents width and height for images/videos
type Dimension struct {
	Width  int `bson:"width" json:"width"`
	Height int `bson:"height" json:"height"`
}

// MessagePreview is a minimal preview of a message for replies
type MessagePreview struct {
	ID       primitive.ObjectID `bson:"id" json:"id"`
	SenderID primitive.ObjectID `bson:"sender_id" json:"sender_id"`
	Type     MessageType        `bson:"type" json:"type"`
	Content  string             `bson:"content" json:"content"` // Truncated for preview
}

// Reaction represents a reaction to a message
type Reaction struct {
	UserID    primitive.ObjectID `bson:"user_id" json:"user_id"`
	Emoji     string             `bson:"emoji" json:"emoji"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
}

// NewMessage creates a new message
func NewMessage(chatID, senderID primitive.ObjectID, msgType MessageType, content string) *Message {
	now := time.Now()
	return &Message{
		ID:        primitive.NewObjectID(),
		ChatID:    chatID,
		SenderID:  senderID,
		Type:      msgType,
		Content:   content,
		Status:    MessageStatusSent,
		Reactions: []Reaction{},
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// CanBeEditedBy checks if the message can be edited by the given user
func (m *Message) CanBeEditedBy(userID primitive.ObjectID) bool {
	if m.SenderID != userID || m.DeletedAt != nil {
		return false
	}

	// Edit window: 15 minutes, max 5 edits
	editWindow := 15 * time.Minute
	return time.Since(m.CreatedAt) < editWindow && m.EditCount < 5
}

// CanBeDeletedForEveryoneBy checks if the message can be deleted for everyone
func (m *Message) CanBeDeletedForEveryoneBy(userID primitive.ObjectID) bool {
	if m.SenderID != userID {
		return false
	}

	// Delete window: 24 hours
	deleteWindow := 24 * time.Hour
	return time.Since(m.CreatedAt) < deleteWindow
}

// MarkAsDelivered marks the message as delivered
func (m *Message) MarkAsDelivered() {
	if m.Status == MessageStatusSent {
		now := time.Now()
		m.Status = MessageStatusDelivered
		m.DeliveredAt = &now
		m.UpdatedAt = now
	}
}

// MarkAsSeen marks the message as seen
func (m *Message) MarkAsSeen() {
	if m.Status != MessageStatusSeen {
		now := time.Now()
		m.Status = MessageStatusSeen
		m.SeenAt = &now
		m.UpdatedAt = now
	}
}

// Edit edits the message content
func (m *Message) Edit(newContent string) bool {
	if m.EditCount >= 5 {
		return false
	}

	now := time.Now()
	m.Content = newContent
	m.EditedAt = &now
	m.EditCount++
	m.UpdatedAt = now

	// Reset status to "sent" - recipient hasn't seen the edited content yet
	m.Status = MessageStatusSent
	m.DeliveredAt = nil
	m.SeenAt = nil

	return true
}

// SoftDelete marks the message as deleted
func (m *Message) SoftDelete() {
	now := time.Now()
	m.DeletedAt = &now
	m.UpdatedAt = now
}

// AddReaction adds a reaction from a user
func (m *Message) AddReaction(userID primitive.ObjectID, emoji string) {
	// Remove existing reaction from this user first
	m.RemoveReaction(userID)

	// Add new reaction
	m.Reactions = append(m.Reactions, Reaction{
		UserID:    userID,
		Emoji:     emoji,
		CreatedAt: time.Now(),
	})
	m.UpdatedAt = time.Now()
}

// RemoveReaction removes a user's reaction
func (m *Message) RemoveReaction(userID primitive.ObjectID) {
	for i, r := range m.Reactions {
		if r.UserID == userID {
			m.Reactions = append(m.Reactions[:i], m.Reactions[i+1:]...)
			m.UpdatedAt = time.Now()
			return
		}
	}
}

// GetPreview returns a preview of the message for replies
func (m *Message) GetPreview(maxLength int) *MessagePreview {
	content := m.Content
	if len(content) > maxLength {
		content = content[:maxLength] + "..."
	}

	return &MessagePreview{
		ID:       m.ID,
		SenderID: m.SenderID,
		Type:     m.Type,
		Content:  content,
	}
}

// IsDeleted returns true if the message is deleted
func (m *Message) IsDeleted() bool {
	return m.DeletedAt != nil
}
