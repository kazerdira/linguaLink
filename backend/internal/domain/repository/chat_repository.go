package repository

import (
	"context"
	"time"

	"github.com/lingualink/backend/internal/domain/entity"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ChatRepository defines the interface for chat operations
type ChatRepository interface {
	// Chat operations
	Create(ctx context.Context, chat *entity.Chat) error
	GetByID(ctx context.Context, id primitive.ObjectID) (*entity.Chat, error)
	GetByConnectionID(ctx context.Context, connectionID primitive.ObjectID) (*entity.Chat, error)
	GetByGroupID(ctx context.Context, groupID primitive.ObjectID) (*entity.Chat, error)
	GetUserChats(ctx context.Context, userID primitive.ObjectID, limit, offset int) ([]*entity.Chat, error)
	Update(ctx context.Context, chat *entity.Chat) error
	UpdateLastMessage(ctx context.Context, chatID, messageID primitive.ObjectID, preview string, msgType entity.MessageType, pollID, eventID *primitive.ObjectID, isEdited bool) error
	Delete(ctx context.Context, id primitive.ObjectID) error

	// Check if one-on-one chat exists between two users
	GetOneOnOneChat(ctx context.Context, user1ID, user2ID primitive.ObjectID) (*entity.Chat, error)

	// Group chat participant management
	AddParticipant(ctx context.Context, chatID, userID primitive.ObjectID) error
	RemoveParticipant(ctx context.Context, chatID, userID primitive.ObjectID) error
}

// ChatMemberRepository defines the interface for chat member operations
type ChatMemberRepository interface {
	Create(ctx context.Context, member *entity.ChatMember) error
	GetByID(ctx context.Context, id primitive.ObjectID) (*entity.ChatMember, error)
	GetByChatAndUser(ctx context.Context, chatID, userID primitive.ObjectID) (*entity.ChatMember, error)
	GetByChatID(ctx context.Context, chatID primitive.ObjectID) ([]*entity.ChatMember, error)
	GetByUserID(ctx context.Context, userID primitive.ObjectID) ([]*entity.ChatMember, error)
	Update(ctx context.Context, member *entity.ChatMember) error
	UpdateUnreadCount(ctx context.Context, chatID, userID primitive.ObjectID, count int) error
	IncrementUnreadCount(ctx context.Context, chatID, userID primitive.ObjectID) error
	MarkAsRead(ctx context.Context, chatID, userID, messageID primitive.ObjectID) error
	MuteChat(ctx context.Context, chatID, userID primitive.ObjectID, mutedUntil time.Time) error
	UnmuteChat(ctx context.Context, chatID, userID primitive.ObjectID) error
	PinChat(ctx context.Context, chatID, userID primitive.ObjectID) error
	UnpinChat(ctx context.Context, chatID, userID primitive.ObjectID) error
	Delete(ctx context.Context, chatID, userID primitive.ObjectID) error
}

// MessageRepository defines the interface for message operations
type MessageRepository interface {
	// Create
	Create(ctx context.Context, message *entity.Message) error

	// Read
	GetByID(ctx context.Context, id primitive.ObjectID) (*entity.Message, error)
	GetByChatID(ctx context.Context, chatID primitive.ObjectID, limit int, beforeID *primitive.ObjectID) ([]*entity.Message, error)
	GetByChatIDAfter(ctx context.Context, chatID primitive.ObjectID, afterID primitive.ObjectID, limit int) ([]*entity.Message, error)
	GetUnreadCount(ctx context.Context, chatID, userID primitive.ObjectID, afterMessageID *primitive.ObjectID) (int64, error)

	// Update
	Update(ctx context.Context, message *entity.Message) error
	UpdateStatus(ctx context.Context, id primitive.ObjectID, status entity.MessageStatus) error
	UpdateContent(ctx context.Context, id primitive.ObjectID, content string, editCount int) error
	AddReaction(ctx context.Context, messageID, userID primitive.ObjectID, emoji string) error
	RemoveReaction(ctx context.Context, messageID, userID primitive.ObjectID) error

	// Pin/Unpin
	PinMessage(ctx context.Context, messageID, pinnedBy primitive.ObjectID) error
	UnpinMessage(ctx context.Context, messageID primitive.ObjectID) error
	GetPinnedMessages(ctx context.Context, chatID primitive.ObjectID) ([]*entity.Message, error)
	CountPinnedMessages(ctx context.Context, chatID primitive.ObjectID) (int64, error)

	// Delete
	SoftDelete(ctx context.Context, id primitive.ObjectID) error
	HardDelete(ctx context.Context, id primitive.ObjectID) error
	HideForUser(ctx context.Context, messageID, userID primitive.ObjectID) error

	// Bulk operations
	MarkAsDelivered(ctx context.Context, messageIDs []primitive.ObjectID) error
	MarkAsSeen(ctx context.Context, chatID, userID primitive.ObjectID) error
	DeleteByChatID(ctx context.Context, chatID primitive.ObjectID) error

	// Search
	Search(ctx context.Context, chatID primitive.ObjectID, query string, limit int) ([]*entity.Message, error)
	SearchGlobal(ctx context.Context, userID primitive.ObjectID, query string, limit int) ([]*entity.Message, error)

	// Stats
	CountByChatID(ctx context.Context, chatID primitive.ObjectID) (int64, error)
}

// StarredMessageRepository defines the interface for starred messages
type StarredMessageRepository interface {
	Create(ctx context.Context, userID, messageID primitive.ObjectID) error
	GetByUserID(ctx context.Context, userID primitive.ObjectID, limit, offset int) ([]primitive.ObjectID, error)
	Delete(ctx context.Context, userID, messageID primitive.ObjectID) error
	IsStarred(ctx context.Context, userID, messageID primitive.ObjectID) (bool, error)
}
