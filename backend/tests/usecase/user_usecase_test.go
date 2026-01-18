package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/lingualink/backend/internal/application/usecase"
	"github.com/lingualink/backend/internal/domain/entity"
	mock_repository "github.com/lingualink/backend/internal/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.uber.org/mock/gomock"
)

func setupUserUseCase(t *testing.T) (usecase.UserUseCase, *mock_repository.MockUserRepository, *mock_repository.MockConnectionRepository, *mock_repository.MockBlockedUserRepository, *gomock.Controller) {
	ctrl := gomock.NewController(t)
	userRepo := mock_repository.NewMockUserRepository(ctrl)
	connectionRepo := mock_repository.NewMockConnectionRepository(ctrl)
	blockedRepo := mock_repository.NewMockBlockedUserRepository(ctrl)

	userUC := usecase.NewUserUseCase(userRepo, connectionRepo, blockedRepo)
	return userUC, userRepo, connectionRepo, blockedRepo, ctrl
}

// =====================================================
// GetProfile Tests
// =====================================================

func TestUserUseCase_GetProfile_Success(t *testing.T) {
	userUC, userRepo, _, _, ctrl := setupUserUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	user := &entity.User{
		ID:                userID,
		Username:          "testuser",
		Email:             "test@example.com",
		DisplayName:       "Test User",
		Bio:               "Test bio",
		ProfilePictureURL: "https://example.com/pic.jpg",
		EmailVerified:     true,
		ProfileCompletion: 80,
		CreatedAt:         time.Now(),
		LastActive:        time.Now(),
	}

	userRepo.EXPECT().GetByID(gomock.Any(), userID).Return(user, nil)

	output, err := userUC.GetProfile(ctx, userID)

	require.NoError(t, err)
	assert.Equal(t, user.ID.Hex(), output.ID)
	assert.Equal(t, user.Username, output.Username)
	assert.Equal(t, user.Email, output.Email)
	assert.Equal(t, user.DisplayName, output.DisplayName)
	assert.Equal(t, user.ProfileCompletion, output.ProfileCompletion)
}

func TestUserUseCase_GetProfile_UserNotFound(t *testing.T) {
	userUC, userRepo, _, _, ctrl := setupUserUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()

	userRepo.EXPECT().GetByID(gomock.Any(), userID).Return(nil, nil)

	output, err := userUC.GetProfile(ctx, userID)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "not found")
}

// =====================================================
// GetUserByID Tests
// =====================================================

func TestUserUseCase_GetUserByID_Success(t *testing.T) {
	userUC, userRepo, connectionRepo, blockedRepo, ctrl := setupUserUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	viewerID := primitive.NewObjectID()
	targetID := primitive.NewObjectID()

	user := &entity.User{
		ID:                targetID,
		Username:          "targetuser",
		DisplayName:       "Target User",
		Bio:               "User bio",
		ProfilePictureURL: "https://example.com/pic.jpg",
		PrivacySettings: entity.PrivacySettings{
			ProfileVisibility:  entity.VisibilityEveryone,
			LastSeenVisibility: entity.VisibilityEveryone,
		},
	}

	blockedRepo.EXPECT().IsBlockedEitherWay(gomock.Any(), viewerID, targetID).Return(false, nil)
	userRepo.EXPECT().GetByID(gomock.Any(), targetID).Return(user, nil)
	connectionRepo.EXPECT().AreConnected(gomock.Any(), viewerID, targetID).Return(false, nil)

	output, err := userUC.GetUserByID(ctx, viewerID, targetID)

	require.NoError(t, err)
	assert.Equal(t, user.ID.Hex(), output.ID)
	assert.Equal(t, user.Username, output.Username)
	assert.Equal(t, user.DisplayName, output.DisplayName)
}

func TestUserUseCase_GetUserByID_Blocked(t *testing.T) {
	userUC, _, _, blockedRepo, ctrl := setupUserUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	viewerID := primitive.NewObjectID()
	targetID := primitive.NewObjectID()

	blockedRepo.EXPECT().IsBlockedEitherWay(gomock.Any(), viewerID, targetID).Return(true, nil)

	output, err := userUC.GetUserByID(ctx, viewerID, targetID)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "FORBIDDEN")
}

func TestUserUseCase_GetUserByID_UserNotFound(t *testing.T) {
	userUC, userRepo, _, blockedRepo, ctrl := setupUserUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	viewerID := primitive.NewObjectID()
	targetID := primitive.NewObjectID()

	blockedRepo.EXPECT().IsBlockedEitherWay(gomock.Any(), viewerID, targetID).Return(false, nil)
	userRepo.EXPECT().GetByID(gomock.Any(), targetID).Return(nil, nil)

	output, err := userUC.GetUserByID(ctx, viewerID, targetID)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "not found")
}

// =====================================================
// UpdateProfile Tests
// =====================================================

func TestUserUseCase_UpdateProfile_Success(t *testing.T) {
	userUC, userRepo, _, _, ctrl := setupUserUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	displayName := "New Display Name"
	bio := "New bio"

	user := &entity.User{
		ID:          userID,
		Username:    "testuser",
		DisplayName: "Old Name",
		Bio:         "Old bio",
	}

	input := usecase.UpdateProfileInput{
		DisplayName: &displayName,
		Bio:         &bio,
	}

	userRepo.EXPECT().GetByID(gomock.Any(), userID).Return(user, nil)
	userRepo.EXPECT().Update(gomock.Any(), gomock.Any()).Return(nil)

	err := userUC.UpdateProfile(ctx, userID, input)

	assert.NoError(t, err)
}

func TestUserUseCase_UpdateProfile_UserNotFound(t *testing.T) {
	userUC, userRepo, _, _, ctrl := setupUserUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	displayName := "New Name"

	input := usecase.UpdateProfileInput{
		DisplayName: &displayName,
	}

	userRepo.EXPECT().GetByID(gomock.Any(), userID).Return(nil, nil)

	err := userUC.UpdateProfile(ctx, userID, input)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestUserUseCase_UpdateProfile_OnlyDisplayName(t *testing.T) {
	userUC, userRepo, _, _, ctrl := setupUserUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	displayName := "New Display Name"

	user := &entity.User{
		ID:          userID,
		Username:    "testuser",
		DisplayName: "Old Name",
		Bio:         "Existing bio",
	}

	input := usecase.UpdateProfileInput{
		DisplayName: &displayName,
	}

	userRepo.EXPECT().GetByID(gomock.Any(), userID).Return(user, nil)
	userRepo.EXPECT().Update(gomock.Any(), gomock.Any()).Return(nil)

	err := userUC.UpdateProfile(ctx, userID, input)

	assert.NoError(t, err)
}

func TestUserUseCase_UpdateProfile_WithProfilePicture(t *testing.T) {
	userUC, userRepo, _, _, ctrl := setupUserUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	pictureURL := "https://example.com/new-pic.jpg"

	user := &entity.User{
		ID:          userID,
		Username:    "testuser",
		DisplayName: "Test User",
	}

	input := usecase.UpdateProfileInput{
		ProfilePictureURL: &pictureURL,
	}

	userRepo.EXPECT().GetByID(gomock.Any(), userID).Return(user, nil)
	userRepo.EXPECT().Update(gomock.Any(), gomock.Any()).Return(nil)

	err := userUC.UpdateProfile(ctx, userID, input)

	assert.NoError(t, err)
}

// =====================================================
// UpdatePrivacySettings Tests
// =====================================================

func TestUserUseCase_UpdatePrivacySettings_Success(t *testing.T) {
	userUC, userRepo, _, _, ctrl := setupUserUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	settings := entity.PrivacySettings{
		ProfileVisibility:  entity.VisibilityConnectionsOnly,
		LastSeenVisibility: entity.VisibilityNobody,
	}

	userRepo.EXPECT().UpdatePrivacySettings(gomock.Any(), userID, settings).Return(nil)

	err := userUC.UpdatePrivacySettings(ctx, userID, settings)

	assert.NoError(t, err)
}

// =====================================================
// UpdateNotificationPrefs Tests
// =====================================================

func TestUserUseCase_UpdateNotificationPrefs_Success(t *testing.T) {
	userUC, userRepo, _, _, ctrl := setupUserUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	prefs := entity.NotificationPrefs{
		PushEnabled:    true,
		EmailEnabled:   true,
		MessageSound:   true,
		MentionSound:   false,
		ConnectionReqs: true,
		GroupInvites:   false,
	}

	userRepo.EXPECT().UpdateNotificationPrefs(gomock.Any(), userID, prefs).Return(nil)

	err := userUC.UpdateNotificationPrefs(ctx, userID, prefs)

	assert.NoError(t, err)
}

// =====================================================
// SearchUsers Tests
// =====================================================

func TestUserUseCase_SearchUsers_Success(t *testing.T) {
	userUC, userRepo, _, _, ctrl := setupUserUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	users := []*entity.User{
		{
			ID:          primitive.NewObjectID(),
			Username:    "user1",
			DisplayName: "User One",
		},
		{
			ID:          primitive.NewObjectID(),
			Username:    "user2",
			DisplayName: "User Two",
		},
	}

	userRepo.EXPECT().Search(gomock.Any(), "test", 10, 0).Return(users, int64(2), nil)

	results, total, err := userUC.SearchUsers(ctx, "test", 10, 0)

	require.NoError(t, err)
	assert.Equal(t, 2, len(results))
	assert.Equal(t, int64(2), total)
	assert.Equal(t, users[0].Username, results[0].Username)
}

func TestUserUseCase_SearchUsers_EmptyResults(t *testing.T) {
	userUC, userRepo, _, _, ctrl := setupUserUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userRepo.EXPECT().Search(gomock.Any(), "nonexistent", 10, 0).Return([]*entity.User{}, int64(0), nil)

	results, total, err := userUC.SearchUsers(ctx, "nonexistent", 10, 0)

	require.NoError(t, err)
	assert.Equal(t, 0, len(results))
	assert.Equal(t, int64(0), total)
}

func TestUserUseCase_SearchUsers_WithPagination(t *testing.T) {
	userUC, userRepo, _, _, ctrl := setupUserUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	users := []*entity.User{
		{
			ID:          primitive.NewObjectID(),
			Username:    "user3",
			DisplayName: "User Three",
		},
	}

	userRepo.EXPECT().Search(gomock.Any(), "test", 10, 20).Return(users, int64(25), nil)

	results, total, err := userUC.SearchUsers(ctx, "test", 10, 20)

	require.NoError(t, err)
	assert.Equal(t, 1, len(results))
	assert.Equal(t, int64(25), total)
}

// =====================================================
// GetRecommendations Tests
// =====================================================

func TestUserUseCase_GetRecommendations_Success(t *testing.T) {
	userUC, userRepo, _, _, ctrl := setupUserUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	users := []*entity.User{
		{
			ID:          primitive.NewObjectID(),
			Username:    "recommended1",
			DisplayName: "Recommended User 1",
		},
		{
			ID:          primitive.NewObjectID(),
			Username:    "recommended2",
			DisplayName: "Recommended User 2",
		},
	}

	userRepo.EXPECT().GetRecommendations(gomock.Any(), userID, 5).Return(users, nil)

	results, err := userUC.GetRecommendations(ctx, userID, 5)

	require.NoError(t, err)
	assert.Equal(t, 2, len(results))
	assert.Equal(t, users[0].Username, results[0].Username)
}

func TestUserUseCase_GetRecommendations_Empty(t *testing.T) {
	userUC, userRepo, _, _, ctrl := setupUserUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()

	userRepo.EXPECT().GetRecommendations(gomock.Any(), userID, 10).Return([]*entity.User{}, nil)

	results, err := userUC.GetRecommendations(ctx, userID, 10)

	require.NoError(t, err)
	assert.Equal(t, 0, len(results))
}

// =====================================================
// DeactivateAccount Tests
// =====================================================

func TestUserUseCase_DeactivateAccount_Success(t *testing.T) {
	userUC, userRepo, _, _, ctrl := setupUserUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()

	userRepo.EXPECT().SoftDelete(gomock.Any(), userID).Return(nil)

	err := userUC.DeactivateAccount(ctx, userID)

	assert.NoError(t, err)
}
