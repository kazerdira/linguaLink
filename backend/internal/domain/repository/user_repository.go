package repository

import (
	"context"

	"github.com/lingualink/backend/internal/domain/entity"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// UserRepository defines the interface for user data operations
type UserRepository interface {
	// Create operations
	Create(ctx context.Context, user *entity.User) error

	// Read operations
	GetByID(ctx context.Context, id primitive.ObjectID) (*entity.User, error)
	GetByEmail(ctx context.Context, email string) (*entity.User, error)
	GetByUsername(ctx context.Context, username string) (*entity.User, error)
	GetByIDs(ctx context.Context, ids []primitive.ObjectID) ([]*entity.User, error)

	// Update operations
	Update(ctx context.Context, user *entity.User) error
	UpdateLastActive(ctx context.Context, id primitive.ObjectID) error
	UpdateProfileCompletion(ctx context.Context, id primitive.ObjectID, completion int) error
	UpdatePrivacySettings(ctx context.Context, id primitive.ObjectID, settings entity.PrivacySettings) error
	UpdateNotificationPrefs(ctx context.Context, id primitive.ObjectID, prefs entity.NotificationPrefs) error
	UpdateAccountStatus(ctx context.Context, id primitive.ObjectID, status entity.AccountStatus) error
	UpdatePassword(ctx context.Context, id primitive.ObjectID, passwordHash string) error
	VerifyEmail(ctx context.Context, id primitive.ObjectID) error

	// Delete operations
	Delete(ctx context.Context, id primitive.ObjectID) error
	SoftDelete(ctx context.Context, id primitive.ObjectID) error

	// Existence checks
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	ExistsByUsername(ctx context.Context, username string) (bool, error)

	// Search operations
	Search(ctx context.Context, query string, limit, offset int) ([]*entity.User, int64, error)
	GetRecommendations(ctx context.Context, userID primitive.ObjectID, limit int) ([]*entity.User, error)
}

// LanguageProfileRepository defines the interface for language profile operations
type LanguageProfileRepository interface {
	// Create
	Create(ctx context.Context, profile *entity.LanguageProfile) error
	CreateMany(ctx context.Context, profiles []*entity.LanguageProfile) error

	// Read
	GetByUserID(ctx context.Context, userID primitive.ObjectID) ([]*entity.LanguageProfile, error)
	GetByUserIDAndCategory(ctx context.Context, userID primitive.ObjectID, category entity.LanguageCategory) ([]*entity.LanguageProfile, error)
	GetByLanguageCode(ctx context.Context, langCode string, category entity.LanguageCategory, limit, offset int) ([]*entity.LanguageProfile, error)

	// Update
	Update(ctx context.Context, profile *entity.LanguageProfile) error

	// Delete
	Delete(ctx context.Context, id primitive.ObjectID) error
	DeleteByUserID(ctx context.Context, userID primitive.ObjectID) error
}

// UserInterestsRepository defines the interface for user interests operations
type UserInterestsRepository interface {
	Create(ctx context.Context, interests *entity.UserInterests) error
	GetByUserID(ctx context.Context, userID primitive.ObjectID) (*entity.UserInterests, error)
	Update(ctx context.Context, interests *entity.UserInterests) error
	Delete(ctx context.Context, userID primitive.ObjectID) error
}

// AvailabilityRepository defines the interface for user availability operations
type AvailabilityRepository interface {
	Create(ctx context.Context, availability *entity.Availability) error
	GetByUserID(ctx context.Context, userID primitive.ObjectID) (*entity.Availability, error)
	Update(ctx context.Context, availability *entity.Availability) error
	Delete(ctx context.Context, userID primitive.ObjectID) error
	GetAvailableNow(ctx context.Context, limit int) ([]*entity.Availability, error)
}

// UserStreakRepository defines the interface for user streak operations
type UserStreakRepository interface {
	Create(ctx context.Context, streak *entity.UserStreak) error
	GetByUserID(ctx context.Context, userID primitive.ObjectID) ([]*entity.UserStreak, error)
	GetByUserIDAndType(ctx context.Context, userID primitive.ObjectID, streakType entity.StreakType) (*entity.UserStreak, error)
	Update(ctx context.Context, streak *entity.UserStreak) error
	IncrementStreak(ctx context.Context, userID primitive.ObjectID, streakType entity.StreakType) error
	ResetStreak(ctx context.Context, userID primitive.ObjectID, streakType entity.StreakType) error
}

// UserAchievementRepository defines the interface for user achievement operations
type UserAchievementRepository interface {
	Create(ctx context.Context, achievement *entity.UserAchievement) error
	GetByUserID(ctx context.Context, userID primitive.ObjectID) ([]*entity.UserAchievement, error)
	HasAchievement(ctx context.Context, userID primitive.ObjectID, achievementID string) (bool, error)
}
