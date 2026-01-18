package repository

import (
	"context"
	"time"

	"github.com/lingualink/backend/internal/domain/entity"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ConnectionRequestRepository defines the interface for connection request operations
type ConnectionRequestRepository interface {
	// Create
	Create(ctx context.Context, request *entity.ConnectionRequest) error

	// Read
	GetByID(ctx context.Context, id primitive.ObjectID) (*entity.ConnectionRequest, error)
	GetPendingByReceiverID(ctx context.Context, receiverID primitive.ObjectID, limit, offset int) ([]*entity.ConnectionRequest, error)
	GetPendingSentByUserID(ctx context.Context, senderID primitive.ObjectID, limit, offset int) ([]*entity.ConnectionRequest, error)
	GetBySenderAndReceiver(ctx context.Context, senderID, receiverID primitive.ObjectID) (*entity.ConnectionRequest, error)
	GetPendingBySenderAndReceiver(ctx context.Context, senderID, receiverID primitive.ObjectID) (*entity.ConnectionRequest, error)
	CountPendingByReceiverID(ctx context.Context, receiverID primitive.ObjectID) (int64, error)
	CountPendingBySenderID(ctx context.Context, senderID primitive.ObjectID) (int64, error)

	// Update
	UpdateStatus(ctx context.Context, id primitive.ObjectID, status entity.ConnectionRequestStatus) error

	// Delete
	Delete(ctx context.Context, id primitive.ObjectID) error

	// Cleanup
	ExpirePendingRequests(ctx context.Context) (int64, error)

	// Rate limiting checks
	CountSentToday(ctx context.Context, senderID primitive.ObjectID) (int64, error)
	GetLastRequestToUser(ctx context.Context, senderID, receiverID primitive.ObjectID) (*entity.ConnectionRequest, error)
}

// ConnectionRepository defines the interface for connection operations
type ConnectionRepository interface {
	// Create
	Create(ctx context.Context, connection *entity.Connection) error

	// Read
	GetByID(ctx context.Context, id primitive.ObjectID) (*entity.Connection, error)
	GetByUsers(ctx context.Context, user1ID, user2ID primitive.ObjectID) (*entity.Connection, error)
	GetByUserID(ctx context.Context, userID primitive.ObjectID, limit, offset int) ([]*entity.Connection, error)
	GetFavoritesByUserID(ctx context.Context, userID primitive.ObjectID) ([]*entity.Connection, error)
	AreConnected(ctx context.Context, user1ID, user2ID primitive.ObjectID) (bool, error)
	CountByUserID(ctx context.Context, userID primitive.ObjectID) (int64, error)

	// Update
	Update(ctx context.Context, connection *entity.Connection) error
	IncrementMessageCount(ctx context.Context, id primitive.ObjectID) error
	UpdateConnectionStrength(ctx context.Context, id primitive.ObjectID, strength int) error

	// Delete
	Delete(ctx context.Context, id primitive.ObjectID) error
	DeleteByUsers(ctx context.Context, user1ID, user2ID primitive.ObjectID) error

	// Get mutual connections
	GetMutualConnections(ctx context.Context, user1ID, user2ID primitive.ObjectID, limit int) ([]*entity.Connection, error)
}

// ConnectionSettingsRepository defines the interface for connection settings operations
type ConnectionSettingsRepository interface {
	Create(ctx context.Context, settings *entity.ConnectionSettings) error
	GetByConnectionAndUser(ctx context.Context, connectionID, userID primitive.ObjectID) (*entity.ConnectionSettings, error)
	Update(ctx context.Context, settings *entity.ConnectionSettings) error
	SetFavorite(ctx context.Context, connectionID, userID primitive.ObjectID, isFavorite bool) error
	UpdateNotes(ctx context.Context, connectionID, userID primitive.ObjectID, notes string) error
	Delete(ctx context.Context, connectionID, userID primitive.ObjectID) error
}

// BlockedUserRepository defines the interface for blocked user operations
type BlockedUserRepository interface {
	Create(ctx context.Context, blocked *entity.BlockedUser) error
	GetByBlockerID(ctx context.Context, blockerID primitive.ObjectID, limit, offset int) ([]*entity.BlockedUser, error)
	IsBlocked(ctx context.Context, blockerID, blockedID primitive.ObjectID) (bool, error)
	IsBlockedEitherWay(ctx context.Context, user1ID, user2ID primitive.ObjectID) (bool, error)
	Delete(ctx context.Context, blockerID, blockedID primitive.ObjectID) error
	CountByBlockerID(ctx context.Context, blockerID primitive.ObjectID) (int64, error)
}

// FollowRepository defines the interface for follow operations
type FollowRepository interface {
	Create(ctx context.Context, follow *entity.Follow) error
	GetFollowers(ctx context.Context, userID primitive.ObjectID, limit, offset int) ([]*entity.Follow, error)
	GetFollowing(ctx context.Context, userID primitive.ObjectID, limit, offset int) ([]*entity.Follow, error)
	IsFollowing(ctx context.Context, followerID, followingID primitive.ObjectID) (bool, error)
	AreMutualFollowers(ctx context.Context, user1ID, user2ID primitive.ObjectID) (bool, error)
	Delete(ctx context.Context, followerID, followingID primitive.ObjectID) error
	CountFollowers(ctx context.Context, userID primitive.ObjectID) (int64, error)
	CountFollowing(ctx context.Context, userID primitive.ObjectID) (int64, error)
	GetNewFollowersSince(ctx context.Context, userID primitive.ObjectID, since time.Time) ([]*entity.Follow, error)
}
