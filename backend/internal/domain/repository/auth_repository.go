package repository

import (
	"context"
	"time"

	"github.com/lingualink/backend/internal/domain/entity"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// AuthRepository defines the interface for authentication-related operations
type AuthRepository interface {
	// Refresh Token operations
	CreateRefreshToken(ctx context.Context, token *entity.RefreshToken) error
	GetRefreshToken(ctx context.Context, tokenHash string) (*entity.RefreshToken, error)
	GetRefreshTokensByUserID(ctx context.Context, userID primitive.ObjectID) ([]*entity.RefreshToken, error)
	UpdateRefreshTokenLastUsed(ctx context.Context, id primitive.ObjectID) error
	RevokeRefreshToken(ctx context.Context, id primitive.ObjectID) error
	RevokeAllRefreshTokens(ctx context.Context, userID primitive.ObjectID) error
	RevokeRefreshTokenByDeviceID(ctx context.Context, userID primitive.ObjectID, deviceID string) error
	DeleteExpiredRefreshTokens(ctx context.Context) (int64, error)
	CountActiveRefreshTokens(ctx context.Context, userID primitive.ObjectID) (int64, error)

	// Email Verification operations
	CreateEmailVerification(ctx context.Context, verification *entity.EmailVerification) error
	GetEmailVerification(ctx context.Context, userID primitive.ObjectID, code string) (*entity.EmailVerification, error)
	GetActiveEmailVerification(ctx context.Context, userID primitive.ObjectID) (*entity.EmailVerification, error)
	IncrementVerificationAttempts(ctx context.Context, id primitive.ObjectID) error
	MarkVerificationComplete(ctx context.Context, id primitive.ObjectID) error
	DeleteEmailVerifications(ctx context.Context, userID primitive.ObjectID) error
	DeleteExpiredEmailVerifications(ctx context.Context) (int64, error)

	// Password Reset operations
	CreatePasswordReset(ctx context.Context, reset *entity.PasswordReset) error
	GetPasswordReset(ctx context.Context, tokenHash string) (*entity.PasswordReset, error)
	GetActivePasswordReset(ctx context.Context, userID primitive.ObjectID) (*entity.PasswordReset, error)
	MarkPasswordResetUsed(ctx context.Context, id primitive.ObjectID) error
	DeletePasswordResets(ctx context.Context, userID primitive.ObjectID) error
	DeleteExpiredPasswordResets(ctx context.Context) (int64, error)

	// Login Attempt tracking
	CreateLoginAttempt(ctx context.Context, attempt *entity.LoginAttempt) error
	CountFailedLoginAttempts(ctx context.Context, email string, since time.Time) (int64, error)
	CountFailedLoginAttemptsByIP(ctx context.Context, ip string, since time.Time) (int64, error)
	DeleteOldLoginAttempts(ctx context.Context, before time.Time) (int64, error)
}

// NotificationRepository defines the interface for notification operations
type NotificationRepository interface {
	// Create
	Create(ctx context.Context, notification *entity.Notification) error
	CreateMany(ctx context.Context, notifications []*entity.Notification) error

	// Read
	GetByID(ctx context.Context, id primitive.ObjectID) (*entity.Notification, error)
	GetByUserID(ctx context.Context, userID primitive.ObjectID, limit, offset int) ([]*entity.Notification, error)
	GetUnreadByUserID(ctx context.Context, userID primitive.ObjectID, limit int) ([]*entity.Notification, error)
	CountUnreadByUserID(ctx context.Context, userID primitive.ObjectID) (int64, error)

	// Update
	MarkAsRead(ctx context.Context, id primitive.ObjectID) error
	MarkAllAsRead(ctx context.Context, userID primitive.ObjectID) error

	// Delete
	Delete(ctx context.Context, id primitive.ObjectID) error
	DeleteByUserID(ctx context.Context, userID primitive.ObjectID) error
	DeleteExpired(ctx context.Context) (int64, error)
	DeleteOlderThan(ctx context.Context, userID primitive.ObjectID, before time.Time) (int64, error)
}

// DeviceTokenRepository defines the interface for device token operations
type DeviceTokenRepository interface {
	// Create/Update (upsert by device ID)
	Upsert(ctx context.Context, token *entity.DeviceToken) error

	// Read
	GetByID(ctx context.Context, id primitive.ObjectID) (*entity.DeviceToken, error)
	GetByUserID(ctx context.Context, userID primitive.ObjectID) ([]*entity.DeviceToken, error)
	GetActiveByUserID(ctx context.Context, userID primitive.ObjectID) ([]*entity.DeviceToken, error)
	GetByDeviceID(ctx context.Context, userID primitive.ObjectID, deviceID string) (*entity.DeviceToken, error)

	// Update
	UpdateLastUsed(ctx context.Context, id primitive.ObjectID) error
	Deactivate(ctx context.Context, id primitive.ObjectID) error
	DeactivateByUserID(ctx context.Context, userID primitive.ObjectID) error

	// Delete
	Delete(ctx context.Context, id primitive.ObjectID) error
	DeleteByDeviceID(ctx context.Context, userID primitive.ObjectID, deviceID string) error
	DeleteInactiveOlderThan(ctx context.Context, before time.Time) (int64, error)
}
