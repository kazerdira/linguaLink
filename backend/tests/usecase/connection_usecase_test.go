package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/lingualink/backend/internal/application/usecase"
	"github.com/lingualink/backend/internal/domain/entity"
	mock_repository "github.com/lingualink/backend/internal/mocks"
	"github.com/lingualink/backend/internal/pkg/constants"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.uber.org/mock/gomock"
)

func setupConnectionUseCase(t *testing.T) (
	usecase.ConnectionUseCase,
	*mock_repository.MockUserRepository,
	*mock_repository.MockConnectionRequestRepository,
	*mock_repository.MockConnectionRepository,
	*mock_repository.MockConnectionSettingsRepository,
	*mock_repository.MockBlockedUserRepository,
	*mock_repository.MockChatRepository,
	*mock_repository.MockChatMemberRepository,
	*gomock.Controller,
) {
	ctrl := gomock.NewController(t)
	userRepo := mock_repository.NewMockUserRepository(ctrl)
	requestRepo := mock_repository.NewMockConnectionRequestRepository(ctrl)
	connectionRepo := mock_repository.NewMockConnectionRepository(ctrl)
	settingsRepo := mock_repository.NewMockConnectionSettingsRepository(ctrl)
	blockedRepo := mock_repository.NewMockBlockedUserRepository(ctrl)
	chatRepo := mock_repository.NewMockChatRepository(ctrl)
	chatMemberRepo := mock_repository.NewMockChatMemberRepository(ctrl)

	connectionUC := usecase.NewConnectionUseCase(
		userRepo,
		requestRepo,
		connectionRepo,
		settingsRepo,
		blockedRepo,
		chatRepo,
		chatMemberRepo,
	)

	return connectionUC, userRepo, requestRepo, connectionRepo, settingsRepo, blockedRepo, chatRepo, chatMemberRepo, ctrl
}

// =====================================================
// SendRequest Tests
// =====================================================

func TestConnectionUseCase_SendRequest_Success(t *testing.T) {
	connectionUC, _, requestRepo, connectionRepo, _, blockedRepo, _, _, ctrl := setupConnectionUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	senderID := primitive.NewObjectID()
	receiverID := primitive.NewObjectID()

	input := usecase.SendConnectionRequestInput{
		ReceiverID:    receiverID,
		Message:       "Let's practice English together!",
		LanguageFocus: "en",
	}

	blockedRepo.EXPECT().IsBlockedEitherWay(gomock.Any(), senderID, receiverID).Return(false, nil)
	connectionRepo.EXPECT().AreConnected(gomock.Any(), senderID, receiverID).Return(false, nil)
	requestRepo.EXPECT().GetBySenderAndReceiver(gomock.Any(), senderID, receiverID).Return(nil, nil)
	requestRepo.EXPECT().CountSentToday(gomock.Any(), senderID).Return(int64(0), nil)
	requestRepo.EXPECT().GetLastRequestToUser(gomock.Any(), senderID, receiverID).Return(nil, nil)
	requestRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)

	output, err := connectionUC.SendRequest(ctx, senderID, input)

	require.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, senderID.Hex(), output.SenderID)
	assert.Equal(t, receiverID.Hex(), output.ReceiverID)
	assert.Equal(t, input.Message, output.Message)
	assert.Equal(t, input.LanguageFocus, output.LanguageFocus)
}

func TestConnectionUseCase_SendRequest_CannotConnectSelf(t *testing.T) {
	connectionUC, _, _, _, _, _, _, _, ctrl := setupConnectionUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()

	input := usecase.SendConnectionRequestInput{
		ReceiverID:    userID,
		Message:       "Test",
		LanguageFocus: "en",
	}

	output, err := connectionUC.SendRequest(ctx, userID, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "Cannot")
}

func TestConnectionUseCase_SendRequest_Blocked(t *testing.T) {
	connectionUC, _, _, _, _, blockedRepo, _, _, ctrl := setupConnectionUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	senderID := primitive.NewObjectID()
	receiverID := primitive.NewObjectID()

	input := usecase.SendConnectionRequestInput{
		ReceiverID:    receiverID,
		Message:       "Let's practice English together and improve our language skills!",
		LanguageFocus: "en",
	}

	blockedRepo.EXPECT().IsBlockedEitherWay(gomock.Any(), senderID, receiverID).Return(true, nil)

	output, err := connectionUC.SendRequest(ctx, senderID, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "FORBIDDEN")
}

func TestConnectionUseCase_SendRequest_AlreadyConnected(t *testing.T) {
	connectionUC, _, _, connectionRepo, _, blockedRepo, _, _, ctrl := setupConnectionUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	senderID := primitive.NewObjectID()
	receiverID := primitive.NewObjectID()

	input := usecase.SendConnectionRequestInput{
		ReceiverID:    receiverID,
		Message:       "Let's practice English together and improve our language skills!",
		LanguageFocus: "en",
	}

	blockedRepo.EXPECT().IsBlockedEitherWay(gomock.Any(), senderID, receiverID).Return(false, nil)
	connectionRepo.EXPECT().AreConnected(gomock.Any(), senderID, receiverID).Return(true, nil)

	output, err := connectionUC.SendRequest(ctx, senderID, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "Already connected")
}

func TestConnectionUseCase_SendRequest_PendingRequestExists(t *testing.T) {
	connectionUC, _, requestRepo, connectionRepo, _, blockedRepo, _, _, ctrl := setupConnectionUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	senderID := primitive.NewObjectID()
	receiverID := primitive.NewObjectID()

	input := usecase.SendConnectionRequestInput{
		ReceiverID:    receiverID,
		Message:       "Let's practice English together and improve our language skills!",
		LanguageFocus: "en",
	}

	existingRequest := &entity.ConnectionRequest{
		ID:         primitive.NewObjectID(),
		SenderID:   senderID,
		ReceiverID: receiverID,
		Status:     entity.ConnectionRequestPending,
		CreatedAt:  time.Now(),
		ExpiresAt:  time.Now().Add(7 * 24 * time.Hour),
	}

	blockedRepo.EXPECT().IsBlockedEitherWay(gomock.Any(), senderID, receiverID).Return(false, nil)
	connectionRepo.EXPECT().AreConnected(gomock.Any(), senderID, receiverID).Return(false, nil)
	requestRepo.EXPECT().GetBySenderAndReceiver(gomock.Any(), senderID, receiverID).Return(existingRequest, nil)

	output, err := connectionUC.SendRequest(ctx, senderID, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "pending")
}

func TestConnectionUseCase_SendRequest_DailyLimitReached(t *testing.T) {
	connectionUC, _, requestRepo, connectionRepo, _, blockedRepo, _, _, ctrl := setupConnectionUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	senderID := primitive.NewObjectID()
	receiverID := primitive.NewObjectID()

	input := usecase.SendConnectionRequestInput{
		ReceiverID:    receiverID,
		Message:       "Let's practice English together and improve our language skills!",
		LanguageFocus: "en",
	}

	blockedRepo.EXPECT().IsBlockedEitherWay(gomock.Any(), senderID, receiverID).Return(false, nil)
	connectionRepo.EXPECT().AreConnected(gomock.Any(), senderID, receiverID).Return(false, nil)
	requestRepo.EXPECT().GetBySenderAndReceiver(gomock.Any(), senderID, receiverID).Return(nil, nil)
	requestRepo.EXPECT().CountSentToday(gomock.Any(), senderID).Return(int64(constants.MaxConnectionRequestsPerDay), nil)

	output, err := connectionUC.SendRequest(ctx, senderID, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "RATE_LIMITED")
}

func TestConnectionUseCase_SendRequest_CooldownActive(t *testing.T) {
	connectionUC, _, requestRepo, connectionRepo, _, blockedRepo, _, _, ctrl := setupConnectionUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	senderID := primitive.NewObjectID()
	receiverID := primitive.NewObjectID()

	input := usecase.SendConnectionRequestInput{
		ReceiverID:    receiverID,
		Message:       "Let's practice English together and improve our language skills!",
		LanguageFocus: "en",
	}

	lastRequest := &entity.ConnectionRequest{
		ID:        primitive.NewObjectID(),
		CreatedAt: time.Now().Add(-12 * time.Hour), // Less than cooldown period
	}

	blockedRepo.EXPECT().IsBlockedEitherWay(gomock.Any(), senderID, receiverID).Return(false, nil)
	connectionRepo.EXPECT().AreConnected(gomock.Any(), senderID, receiverID).Return(false, nil)
	requestRepo.EXPECT().GetBySenderAndReceiver(gomock.Any(), senderID, receiverID).Return(nil, nil)
	requestRepo.EXPECT().CountSentToday(gomock.Any(), senderID).Return(int64(0), nil)
	requestRepo.EXPECT().GetLastRequestToUser(gomock.Any(), senderID, receiverID).Return(lastRequest, nil)

	output, err := connectionUC.SendRequest(ctx, senderID, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "RATE_LIMITED")
}

// =====================================================
// GetPendingRequests Tests
// =====================================================

func TestConnectionUseCase_GetPendingRequests_Success(t *testing.T) {
	connectionUC, _, requestRepo, _, _, _, _, _, ctrl := setupConnectionUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	requests := []*entity.ConnectionRequest{
		{
			ID:            primitive.NewObjectID(),
			SenderID:      primitive.NewObjectID(),
			ReceiverID:    userID,
			Message:       "Hello",
			LanguageFocus: "en",
			Status:        entity.ConnectionRequestPending,
			CreatedAt:     time.Now(),
			ExpiresAt:     time.Now().Add(7 * 24 * time.Hour),
		},
	}

	requestRepo.EXPECT().GetPendingByReceiverID(gomock.Any(), userID, 10, 0).Return(requests, nil)

	output, err := connectionUC.GetPendingRequests(ctx, userID, 10, 0)

	require.NoError(t, err)
	assert.Equal(t, 1, len(output))
	assert.Equal(t, requests[0].Message, output[0].Message)
}

// =====================================================
// GetSentRequests Tests
// =====================================================

func TestConnectionUseCase_GetSentRequests_Success(t *testing.T) {
	connectionUC, _, requestRepo, _, _, _, _, _, ctrl := setupConnectionUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	requests := []*entity.ConnectionRequest{
		{
			ID:            primitive.NewObjectID(),
			SenderID:      userID,
			ReceiverID:    primitive.NewObjectID(),
			Message:       "Hello",
			LanguageFocus: "en",
			Status:        entity.ConnectionRequestPending,
			CreatedAt:     time.Now(),
			ExpiresAt:     time.Now().Add(7 * 24 * time.Hour),
		},
	}

	requestRepo.EXPECT().GetPendingSentByUserID(gomock.Any(), userID, 10, 0).Return(requests, nil)

	output, err := connectionUC.GetSentRequests(ctx, userID, 10, 0)

	require.NoError(t, err)
	assert.Equal(t, 1, len(output))
	assert.Equal(t, requests[0].Message, output[0].Message)
}

// =====================================================
// AcceptRequest Tests
// =====================================================

func TestConnectionUseCase_AcceptRequest_RequestNotFound(t *testing.T) {
	connectionUC, _, requestRepo, _, _, _, _, _, ctrl := setupConnectionUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	requestID := primitive.NewObjectID()

	requestRepo.EXPECT().GetByID(gomock.Any(), requestID).Return(nil, nil)

	output, err := connectionUC.AcceptRequest(ctx, userID, requestID)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "not found")
}

func TestConnectionUseCase_AcceptRequest_WrongReceiver(t *testing.T) {
	connectionUC, _, requestRepo, _, _, _, _, _, ctrl := setupConnectionUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	requestID := primitive.NewObjectID()
	request := &entity.ConnectionRequest{
		ID:         requestID,
		SenderID:   primitive.NewObjectID(),
		ReceiverID: primitive.NewObjectID(), // Different from userID
		Status:     entity.ConnectionRequestPending,
	}

	requestRepo.EXPECT().GetByID(gomock.Any(), requestID).Return(request, nil)

	output, err := connectionUC.AcceptRequest(ctx, userID, requestID)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "Cannot accept")
}

// =====================================================
// DeclineRequest Tests
// =====================================================

func TestConnectionUseCase_DeclineRequest_Success(t *testing.T) {
	connectionUC, _, requestRepo, _, _, _, _, _, ctrl := setupConnectionUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	requestID := primitive.NewObjectID()
	request := &entity.ConnectionRequest{
		ID:         requestID,
		SenderID:   primitive.NewObjectID(),
		ReceiverID: userID,
		Status:     entity.ConnectionRequestPending,
		CreatedAt:  time.Now(),
		ExpiresAt:  time.Now().Add(7 * 24 * time.Hour),
	}

	requestRepo.EXPECT().GetByID(gomock.Any(), requestID).Return(request, nil)
	requestRepo.EXPECT().UpdateStatus(gomock.Any(), requestID, entity.ConnectionRequestDeclined).Return(nil)

	err := connectionUC.DeclineRequest(ctx, userID, requestID)

	assert.NoError(t, err)
}

// =====================================================
// CancelRequest Tests
// =====================================================

func TestConnectionUseCase_CancelRequest_Success(t *testing.T) {
	connectionUC, _, requestRepo, _, _, _, _, _, ctrl := setupConnectionUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	requestID := primitive.NewObjectID()
	request := &entity.ConnectionRequest{
		ID:         requestID,
		SenderID:   userID,
		ReceiverID: primitive.NewObjectID(),
		Status:     entity.ConnectionRequestPending,
		CreatedAt:  time.Now(),
		ExpiresAt:  time.Now().Add(7 * 24 * time.Hour),
	}

	requestRepo.EXPECT().GetByID(gomock.Any(), requestID).Return(request, nil)
	requestRepo.EXPECT().UpdateStatus(gomock.Any(), requestID, entity.ConnectionRequestCancelled).Return(nil)

	err := connectionUC.CancelRequest(ctx, userID, requestID)

	assert.NoError(t, err)
}

// =====================================================
// GetConnections Tests
// =====================================================

func TestConnectionUseCase_GetConnections_Success(t *testing.T) {
	connectionUC, _, _, connectionRepo, settingsRepo, _, _, _, ctrl := setupConnectionUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	connectionID := primitive.NewObjectID()
	connections := []*entity.Connection{
		{
			ID:            connectionID,
			User1ID:       userID,
			User2ID:       primitive.NewObjectID(),
			LanguageFocus: "en",
			ConnectedAt:   time.Now(),
			ChatID:        primitive.NewObjectID(),
		},
	}

	connectionRepo.EXPECT().GetByUserID(gomock.Any(), userID, 10, 0).Return(connections, nil)
	settingsRepo.EXPECT().GetByConnectionAndUser(gomock.Any(), connectionID, userID).Return(nil, nil)

	output, err := connectionUC.GetConnections(ctx, userID, 10, 0)

	require.NoError(t, err)
	assert.Equal(t, 1, len(output))
}

// =====================================================
// RemoveConnection Tests
// =====================================================

func TestConnectionUseCase_RemoveConnection_Success(t *testing.T) {
	connectionUC, _, _, connectionRepo, _, _, _, _, ctrl := setupConnectionUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	connectionID := primitive.NewObjectID()
	otherUserID := primitive.NewObjectID()
	chatID := primitive.NewObjectID()

	connection := &entity.Connection{
		ID:      connectionID,
		User1ID: userID,
		User2ID: otherUserID,
		ChatID:  chatID,
	}

	connectionRepo.EXPECT().GetByID(gomock.Any(), connectionID).Return(connection, nil)
	connectionRepo.EXPECT().Delete(gomock.Any(), connectionID).Return(nil)

	err := connectionUC.RemoveConnection(ctx, userID, connectionID)

	assert.NoError(t, err)
}

// =====================================================
// BlockUser Tests
// =====================================================

func TestConnectionUseCase_BlockUser_Success(t *testing.T) {
	connectionUC, _, _, connectionRepo, _, blockedRepo, _, _, ctrl := setupConnectionUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	blockerID := primitive.NewObjectID()
	blockedID := primitive.NewObjectID()

	blockedRepo.EXPECT().IsBlocked(gomock.Any(), blockerID, blockedID).Return(false, nil)
	blockedRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)
	connectionRepo.EXPECT().DeleteByUsers(gomock.Any(), blockerID, blockedID).Return(nil)

	err := connectionUC.BlockUser(ctx, blockerID, blockedID, entity.BlockReasonHarassment)

	assert.NoError(t, err)
}

func TestConnectionUseCase_BlockUser_CannotBlockSelf(t *testing.T) {
	connectionUC, _, _, _, _, _, _, _, ctrl := setupConnectionUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()

	err := connectionUC.BlockUser(ctx, userID, userID, entity.BlockReasonHarassment)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Cannot")
}

// =====================================================
// UnblockUser Tests
// =====================================================

func TestConnectionUseCase_UnblockUser_Success(t *testing.T) {
	connectionUC, _, _, _, _, blockedRepo, _, _, ctrl := setupConnectionUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	blockerID := primitive.NewObjectID()
	blockedID := primitive.NewObjectID()

	blockedRepo.EXPECT().Delete(gomock.Any(), blockerID, blockedID).Return(nil)

	err := connectionUC.UnblockUser(ctx, blockerID, blockedID)

	assert.NoError(t, err)
}

// =====================================================
// GetBlockedUsers Tests
// =====================================================

func TestConnectionUseCase_GetBlockedUsers_Success(t *testing.T) {
	connectionUC, userRepo, _, _, _, blockedRepo, _, _, ctrl := setupConnectionUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	blockedUserID := primitive.NewObjectID()
	blockedUser := &entity.User{
		ID:       blockedUserID,
		Username: "blockeduser",
	}
	blocked := []*entity.BlockedUser{
		{
			ID:        primitive.NewObjectID(),
			BlockerID: userID,
			BlockedID: blockedUserID,
			Reason:    entity.BlockReasonHarassment,
			BlockedAt: time.Now(),
		},
	}

	blockedRepo.EXPECT().GetByBlockerID(gomock.Any(), userID, 10, 0).Return(blocked, nil)
	userRepo.EXPECT().GetByID(gomock.Any(), blockedUserID).Return(blockedUser, nil)

	output, err := connectionUC.GetBlockedUsers(ctx, userID, 10, 0)

	require.NoError(t, err)
	assert.Equal(t, 1, len(output))
}

// =====================================================
// ToggleFavorite Tests
// =====================================================

func TestConnectionUseCase_ToggleFavorite_Success(t *testing.T) {
	connectionUC, _, _, _, settingsRepo, _, _, _, ctrl := setupConnectionUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	connectionID := primitive.NewObjectID()

	settings := &entity.ConnectionSettings{
		ID:           primitive.NewObjectID(),
		ConnectionID: connectionID,
		UserID:       userID,
		IsFavorite:   false,
	}

	settingsRepo.EXPECT().GetByConnectionAndUser(gomock.Any(), connectionID, userID).Return(settings, nil)
	settingsRepo.EXPECT().SetFavorite(gomock.Any(), connectionID, userID, true).Return(nil)

	err := connectionUC.ToggleFavorite(ctx, userID, connectionID)

	assert.NoError(t, err)
}
