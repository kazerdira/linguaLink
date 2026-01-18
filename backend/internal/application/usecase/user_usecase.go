package usecase

import (
	"context"

	"github.com/lingualink/backend/internal/domain/entity"
	"github.com/lingualink/backend/internal/domain/repository"
	"github.com/lingualink/backend/internal/pkg/errors"
	"github.com/lingualink/backend/internal/pkg/utils"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// UserUseCase defines the user management use case interface
type UserUseCase interface {
	GetProfile(ctx context.Context, userID primitive.ObjectID) (*UserProfileOutput, error)
	GetUserByID(ctx context.Context, viewerID, targetID primitive.ObjectID) (*PublicUserOutput, error)
	UpdateProfile(ctx context.Context, userID primitive.ObjectID, input UpdateProfileInput) error
	UpdatePrivacySettings(ctx context.Context, userID primitive.ObjectID, settings entity.PrivacySettings) error
	UpdateNotificationPrefs(ctx context.Context, userID primitive.ObjectID, prefs entity.NotificationPrefs) error
	SearchUsers(ctx context.Context, query string, limit, offset int) ([]*PublicUserOutput, int64, error)
	GetRecommendations(ctx context.Context, userID primitive.ObjectID, limit int) ([]*PublicUserOutput, error)
	DeactivateAccount(ctx context.Context, userID primitive.ObjectID) error
}

// UserProfileOutput is the full user profile for the authenticated user
type UserProfileOutput struct {
	ID                string                   `json:"id"`
	Username          string                   `json:"username"`
	Email             string                   `json:"email"`
	DisplayName       string                   `json:"display_name"`
	Bio               string                   `json:"bio"`
	ProfilePictureURL string                   `json:"profile_picture_url"`
	NativeLanguage    string                   `json:"native_language"`
	LearningLanguages []string                 `json:"learning_languages"`
	FluencyLevels     map[string]string        `json:"fluency_levels"`
	Interests         []string                 `json:"interests"`
	Location          entity.Location          `json:"location"`
	EmailVerified     bool                     `json:"email_verified"`
	ProfileCompletion int                      `json:"profile_completion"`
	PrivacySettings   entity.PrivacySettings   `json:"privacy_settings"`
	NotificationPrefs entity.NotificationPrefs `json:"notification_prefs"`
	CreatedAt         string                   `json:"created_at"`
	LastActive        string                   `json:"last_active"`
}

// PublicUserOutput is the public user representation for other users
type PublicUserOutput struct {
	ID                string          `json:"id"`
	Username          string          `json:"username"`
	DisplayName       string          `json:"display_name"`
	Bio               string          `json:"bio"`
	ProfilePictureURL string          `json:"profile_picture_url"`
	Location          entity.Location `json:"location,omitempty"`
	IsOnline          bool            `json:"is_online"`
	LastSeen          string          `json:"last_seen,omitempty"`
	// Connection status: "none", "pending_sent", "pending_received", "connected"
	ConnectionStatus string `json:"connection_status,omitempty"`
	// ChatID if connected (for "Say Hi" feature)
	ChatID string `json:"chat_id,omitempty"`
}

// UpdateProfileInput is the input for updating profile
type UpdateProfileInput struct {
	DisplayName       *string          `json:"display_name,omitempty"`
	Bio               *string          `json:"bio,omitempty"`
	ProfilePictureURL *string          `json:"profile_picture_url,omitempty"`
	Location          *entity.Location `json:"location,omitempty"`
}

// userUseCase implements UserUseCase
type userUseCase struct {
	userRepo       repository.UserRepository
	connectionRepo repository.ConnectionRepository
	blockedRepo    repository.BlockedUserRepository
}

// NewUserUseCase creates a new user use case
func NewUserUseCase(
	userRepo repository.UserRepository,
	connectionRepo repository.ConnectionRepository,
	blockedRepo repository.BlockedUserRepository,
) UserUseCase {
	return &userUseCase{
		userRepo:       userRepo,
		connectionRepo: connectionRepo,
		blockedRepo:    blockedRepo,
	}
}

func (uc *userUseCase) GetProfile(ctx context.Context, userID primitive.ObjectID) (*UserProfileOutput, error) {
	user, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to fetch profile", 500)
	}
	if user == nil {
		return nil, errors.ErrUserNotFound
	}

	return &UserProfileOutput{
		ID:                user.ID.Hex(),
		Username:          user.Username,
		Email:             user.Email,
		DisplayName:       user.DisplayName,
		Bio:               user.Bio,
		ProfilePictureURL: user.ProfilePictureURL,
		NativeLanguage:    user.NativeLanguage,
		LearningLanguages: user.LearningLanguages,
		FluencyLevels:     user.FluencyLevels,
		Interests:         user.Interests,
		Location:          user.Location,
		EmailVerified:     user.EmailVerified,
		ProfileCompletion: user.ProfileCompletion,
		PrivacySettings:   user.PrivacySettings,
		NotificationPrefs: user.NotificationPrefs,
		CreatedAt:         user.CreatedAt.Format("2006-01-02T15:04:05Z"),
		LastActive:        user.LastActive.Format("2006-01-02T15:04:05Z"),
	}, nil
}

func (uc *userUseCase) GetUserByID(ctx context.Context, viewerID, targetID primitive.ObjectID) (*PublicUserOutput, error) {
	// Check if blocked
	blocked, err := uc.blockedRepo.IsBlockedEitherWay(ctx, viewerID, targetID)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to check access", 500)
	}
	if blocked {
		return nil, errors.ErrUserBlocked
	}

	user, err := uc.userRepo.GetByID(ctx, targetID)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to fetch user", 500)
	}
	if user == nil {
		return nil, errors.ErrUserNotFound
	}

	// Check if connected for visibility
	isConnected, _ := uc.connectionRepo.AreConnected(ctx, viewerID, targetID)

	// Check profile visibility
	if !user.CanBeSeenBy(viewerID, isConnected) {
		return nil, errors.ErrUserNotFound // Don't reveal user exists
	}

	output := &PublicUserOutput{
		ID:                user.ID.Hex(),
		Username:          user.Username,
		DisplayName:       user.DisplayName,
		Bio:               user.Bio,
		ProfilePictureURL: user.ProfilePictureURL,
	}

	// Add location if visible
	if user.PrivacySettings.ProfileVisibility == entity.VisibilityEveryone ||
		(user.PrivacySettings.ProfileVisibility == entity.VisibilityConnectionsOnly && isConnected) {
		output.Location = user.Location
	}

	// Add last seen if visible
	if user.PrivacySettings.LastSeenVisibility == entity.VisibilityEveryone ||
		(user.PrivacySettings.LastSeenVisibility == entity.VisibilityConnectionsOnly && isConnected) {
		output.LastSeen = user.LastActive.Format("2006-01-02T15:04:05Z")
	}

	return output, nil
}

func (uc *userUseCase) UpdateProfile(ctx context.Context, userID primitive.ObjectID, input UpdateProfileInput) error {
	user, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil || user == nil {
		return errors.ErrUserNotFound
	}

	// Update fields
	if input.DisplayName != nil {
		if err := utils.ValidateDisplayName(*input.DisplayName); err != nil {
			return errors.ValidationError(err.Error())
		}
		user.DisplayName = *input.DisplayName
	}
	if input.Bio != nil {
		if err := utils.ValidateBio(*input.Bio); err != nil {
			return errors.ValidationError(err.Error())
		}
		user.Bio = *input.Bio
	}
	if input.ProfilePictureURL != nil {
		user.ProfilePictureURL = *input.ProfilePictureURL
	}
	if input.Location != nil {
		user.Location = *input.Location
	}

	// Recalculate profile completion
	user.CalculateProfileCompletion()

	return uc.userRepo.Update(ctx, user)
}

func (uc *userUseCase) UpdatePrivacySettings(ctx context.Context, userID primitive.ObjectID, settings entity.PrivacySettings) error {
	return uc.userRepo.UpdatePrivacySettings(ctx, userID, settings)
}

func (uc *userUseCase) UpdateNotificationPrefs(ctx context.Context, userID primitive.ObjectID, prefs entity.NotificationPrefs) error {
	return uc.userRepo.UpdateNotificationPrefs(ctx, userID, prefs)
}

func (uc *userUseCase) SearchUsers(ctx context.Context, query string, limit, offset int) ([]*PublicUserOutput, int64, error) {
	users, total, err := uc.userRepo.Search(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, errors.Wrap(err, errors.CodeInternal, "Search failed", 500)
	}

	output := make([]*PublicUserOutput, 0, len(users))
	for _, u := range users {
		output = append(output, &PublicUserOutput{
			ID:                u.ID.Hex(),
			Username:          u.Username,
			DisplayName:       u.DisplayName,
			Bio:               u.Bio,
			ProfilePictureURL: u.ProfilePictureURL,
		})
	}

	return output, total, nil
}

func (uc *userUseCase) GetRecommendations(ctx context.Context, userID primitive.ObjectID, limit int) ([]*PublicUserOutput, error) {
	users, err := uc.userRepo.GetRecommendations(ctx, userID, limit)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to get recommendations", 500)
	}

	output := make([]*PublicUserOutput, 0, len(users))
	for _, u := range users {
		output = append(output, &PublicUserOutput{
			ID:                u.ID.Hex(),
			Username:          u.Username,
			DisplayName:       u.DisplayName,
			Bio:               u.Bio,
			ProfilePictureURL: u.ProfilePictureURL,
			Location:          u.Location,
		})
	}

	return output, nil
}

func (uc *userUseCase) DeactivateAccount(ctx context.Context, userID primitive.ObjectID) error {
	return uc.userRepo.SoftDelete(ctx, userID)
}
