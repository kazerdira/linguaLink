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

func setupChatUseCase(t *testing.T) (
	usecase.ChatUseCase,
	*mock_repository.MockChatRepository,
	*mock_repository.MockChatMemberRepository,
	*mock_repository.MockMessageRepository,
	*mock_repository.MockUserRepository,
	*mock_repository.MockConnectionRepository,
	*mock_repository.MockBlockedUserRepository,
	*gomock.Controller,
) {
	ctrl := gomock.NewController(t)
	chatRepo := mock_repository.NewMockChatRepository(ctrl)
	chatMemberRepo := mock_repository.NewMockChatMemberRepository(ctrl)
	messageRepo := mock_repository.NewMockMessageRepository(ctrl)
	userRepo := mock_repository.NewMockUserRepository(ctrl)
	connectionRepo := mock_repository.NewMockConnectionRepository(ctrl)
	blockedRepo := mock_repository.NewMockBlockedUserRepository(ctrl)

	// Pass nil for wsHub since we won't test websocket functionality
	chatUC := usecase.NewChatUseCase(
		chatRepo,
		chatMemberRepo,
		messageRepo,
		userRepo,
		connectionRepo,
		blockedRepo,
		nil,
	)

	return chatUC, chatRepo, chatMemberRepo, messageRepo, userRepo, connectionRepo, blockedRepo, ctrl
}

// =====================================================
// GetChats Tests
// =====================================================

func TestChatUseCase_GetChats_Success(t *testing.T) {
	chatUC, chatRepo, chatMemberRepo, _, userRepo, _, _, ctrl := setupChatUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	otherUserID := primitive.NewObjectID()
	chatID := primitive.NewObjectID()

	lastMessageTime := time.Now()
	chats := []*entity.Chat{
		{
			ID:              chatID,
			Type:            entity.ChatTypeOneOnOne,
			Participants:    []primitive.ObjectID{userID, otherUserID},
			LastMessageText: "Hello",
			LastMessageAt:   &lastMessageTime,
		},
	}

	otherUser := &entity.User{
		ID:                otherUserID,
		Username:          "otheruser",
		DisplayName:       "Other User",
		ProfilePictureURL: "https://example.com/pic.jpg",
	}

	member := &entity.ChatMember{
		ChatID:      chatID,
		UserID:      userID,
		UnreadCount: 2,
		IsPinned:    true,
	}

	chatRepo.EXPECT().GetUserChats(gomock.Any(), userID, 10, 0).Return(chats, nil)
	chatMemberRepo.EXPECT().GetByChatAndUser(gomock.Any(), chatID, userID).Return(member, nil)
	userRepo.EXPECT().GetByID(gomock.Any(), otherUserID).Return(otherUser, nil)

	output, err := chatUC.GetChats(ctx, userID, 10, 0)

	require.NoError(t, err)
	assert.Equal(t, 1, len(output))
	assert.Equal(t, chatID.Hex(), output[0].ID)
	assert.Equal(t, "Hello", output[0].LastMessage)
	assert.Equal(t, 2, output[0].UnreadCount)
	assert.True(t, output[0].IsPinned)
}

// =====================================================
// GetChatByID Tests
// =====================================================

func TestChatUseCase_GetChatByID_Success(t *testing.T) {
	chatUC, chatRepo, _, _, userRepo, _, _, ctrl := setupChatUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	otherUserID := primitive.NewObjectID()
	chatID := primitive.NewObjectID()

	chat := &entity.Chat{
		ID:           chatID,
		Type:         entity.ChatTypeOneOnOne,
		Participants: []primitive.ObjectID{userID, otherUserID},
		MessageCount: 10,
		CreatedAt:    time.Now(),
	}

	users := []*entity.User{
		{
			ID:                userID,
			Username:          "user1",
			DisplayName:       "User One",
			ProfilePictureURL: "https://example.com/pic1.jpg",
		},
		{
			ID:                otherUserID,
			Username:          "user2",
			DisplayName:       "User Two",
			ProfilePictureURL: "https://example.com/pic2.jpg",
		},
	}

	chatRepo.EXPECT().GetByID(gomock.Any(), chatID).Return(chat, nil)
	userRepo.EXPECT().GetByIDs(gomock.Any(), chat.Participants).Return(users, nil)

	output, err := chatUC.GetChatByID(ctx, userID, chatID)

	require.NoError(t, err)
	assert.Equal(t, chatID.Hex(), output.ID)
	assert.Equal(t, int64(10), output.MessageCount)
	assert.Equal(t, 2, len(output.Participants))
}

func TestChatUseCase_GetChatByID_NotFound(t *testing.T) {
	chatUC, chatRepo, _, _, _, _, _, ctrl := setupChatUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	chatID := primitive.NewObjectID()

	chatRepo.EXPECT().GetByID(gomock.Any(), chatID).Return(nil, nil)

	output, err := chatUC.GetChatByID(ctx, userID, chatID)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "not found")
}

func TestChatUseCase_GetChatByID_NotMember(t *testing.T) {
	chatUC, chatRepo, _, _, _, _, _, ctrl := setupChatUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	chatID := primitive.NewObjectID()
	otherUserID := primitive.NewObjectID()

	chat := &entity.Chat{
		ID:           chatID,
		Type:         entity.ChatTypeOneOnOne,
		Participants: []primitive.ObjectID{otherUserID},
	}

	chatRepo.EXPECT().GetByID(gomock.Any(), chatID).Return(chat, nil)

	output, err := chatUC.GetChatByID(ctx, userID, chatID)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "not")
}

// =====================================================
// GetMessages Tests
// =====================================================

func TestChatUseCase_GetMessages_Success(t *testing.T) {
	chatUC, chatRepo, _, messageRepo, _, _, _, ctrl := setupChatUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	chatID := primitive.NewObjectID()

	chat := &entity.Chat{
		ID:           chatID,
		Type:         entity.ChatTypeOneOnOne,
		Participants: []primitive.ObjectID{userID},
	}

	messages := []*entity.Message{
		{
			ID:        primitive.NewObjectID(),
			ChatID:    chatID,
			SenderID:  userID,
			Type:      entity.MessageTypeText,
			Content:   "Hello",
			Status:    entity.MessageStatusDelivered,
			CreatedAt: time.Now(),
		},
	}

	chatRepo.EXPECT().GetByID(gomock.Any(), chatID).Return(chat, nil)
	messageRepo.EXPECT().GetByChatID(gomock.Any(), chatID, 50, nil).Return(messages, nil)

	output, err := chatUC.GetMessages(ctx, userID, chatID, 50, nil)

	require.NoError(t, err)
	assert.Equal(t, 1, len(output))
	assert.Equal(t, "Hello", output[0].Content)
}

func TestChatUseCase_GetMessages_NotMember(t *testing.T) {
	chatUC, chatRepo, _, _, _, _, _, ctrl := setupChatUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	chatID := primitive.NewObjectID()
	otherUserID := primitive.NewObjectID()

	chat := &entity.Chat{
		ID:           chatID,
		Type:         entity.ChatTypeOneOnOne,
		Participants: []primitive.ObjectID{otherUserID},
	}

	chatRepo.EXPECT().GetByID(gomock.Any(), chatID).Return(chat, nil)

	output, err := chatUC.GetMessages(ctx, userID, chatID, 50, nil)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "not")
}

// =====================================================
// SendMessage Tests
// =====================================================

func TestChatUseCase_SendMessage_Success(t *testing.T) {
	chatUC, chatRepo, chatMemberRepo, messageRepo, _, connectionRepo, _, ctrl := setupChatUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	otherUserID := primitive.NewObjectID()
	chatID := primitive.NewObjectID()
	connectionID := primitive.NewObjectID()

	chat := &entity.Chat{
		ID:           chatID,
		Type:         entity.ChatTypeOneOnOne,
		Participants: []primitive.ObjectID{userID, otherUserID},
		ConnectionID: &connectionID,
	}

	input := usecase.SendMessageInput{
		Type:    entity.MessageTypeText,
		Content: "Hello, how are you?",
	}

	chatRepo.EXPECT().GetByID(gomock.Any(), chatID).Return(chat, nil)
	messageRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)
	chatRepo.EXPECT().UpdateLastMessage(gomock.Any(), chatID, gomock.Any(), gomock.Any()).Return(nil)
	chatMemberRepo.EXPECT().IncrementUnreadCount(gomock.Any(), chatID, otherUserID).Return(nil)
	connectionRepo.EXPECT().IncrementMessageCount(gomock.Any(), connectionID).Return(nil)

	output, err := chatUC.SendMessage(ctx, userID, chatID, input)

	require.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, chatID.Hex(), output.ChatID)
	assert.Equal(t, userID.Hex(), output.SenderID)
	assert.Equal(t, "Hello, how are you?", output.Content)
}

func TestChatUseCase_SendMessage_NotMember(t *testing.T) {
	chatUC, chatRepo, _, _, _, _, _, ctrl := setupChatUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	chatID := primitive.NewObjectID()
	otherUserID := primitive.NewObjectID()

	chat := &entity.Chat{
		ID:           chatID,
		Type:         entity.ChatTypeOneOnOne,
		Participants: []primitive.ObjectID{otherUserID},
	}

	input := usecase.SendMessageInput{
		Type:    entity.MessageTypeText,
		Content: "Hello",
	}

	chatRepo.EXPECT().GetByID(gomock.Any(), chatID).Return(chat, nil)

	output, err := chatUC.SendMessage(ctx, userID, chatID, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "not")
}

// =====================================================
// EditMessage Tests
// =====================================================

func TestChatUseCase_EditMessage_Success(t *testing.T) {
	chatUC, chatRepo, _, messageRepo, _, _, _, ctrl := setupChatUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	messageID := primitive.NewObjectID()
	chatID := primitive.NewObjectID()

	message := &entity.Message{
		ID:        messageID,
		ChatID:    chatID,
		SenderID:  userID,
		Type:      entity.MessageTypeText,
		Content:   "Original message",
		CreatedAt: time.Now(),
	}

	chat := &entity.Chat{
		ID:           chatID,
		Participants: []primitive.ObjectID{userID},
	}

	messageRepo.EXPECT().GetByID(gomock.Any(), messageID).Return(message, nil)
	messageRepo.EXPECT().Update(gomock.Any(), gomock.Any()).Return(nil)
	chatRepo.EXPECT().GetByID(gomock.Any(), chatID).Return(chat, nil)

	output, err := chatUC.EditMessage(ctx, userID, messageID, "Edited message")

	require.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, "Edited message", output.Content)
	assert.NotNil(t, output.EditedAt)
}

func TestChatUseCase_EditMessage_NotOwner(t *testing.T) {
	chatUC, _, _, messageRepo, _, _, _, ctrl := setupChatUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	otherUserID := primitive.NewObjectID()
	messageID := primitive.NewObjectID()

	message := &entity.Message{
		ID:        messageID,
		SenderID:  otherUserID,
		Type:      entity.MessageTypeText,
		Content:   "Original message",
		CreatedAt: time.Now(),
	}

	messageRepo.EXPECT().GetByID(gomock.Any(), messageID).Return(message, nil)

	output, err := chatUC.EditMessage(ctx, userID, messageID, "Edited message")

	assert.Error(t, err)
	assert.Nil(t, output)
}

// =====================================================
// DeleteMessage Tests
// =====================================================

func TestChatUseCase_DeleteMessage_ForEveryone(t *testing.T) {
	chatUC, chatRepo, _, messageRepo, _, _, _, ctrl := setupChatUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	messageID := primitive.NewObjectID()
	chatID := primitive.NewObjectID()

	message := &entity.Message{
		ID:        messageID,
		ChatID:    chatID,
		SenderID:  userID,
		Type:      entity.MessageTypeText,
		Content:   "Message to delete",
		CreatedAt: time.Now(),
	}

	chat := &entity.Chat{
		ID:           chatID,
		Participants: []primitive.ObjectID{userID},
	}

	messageRepo.EXPECT().GetByID(gomock.Any(), messageID).Return(message, nil)
	messageRepo.EXPECT().SoftDelete(gomock.Any(), messageID).Return(nil)
	chatRepo.EXPECT().GetByID(gomock.Any(), chatID).Return(chat, nil)

	err := chatUC.DeleteMessage(ctx, userID, messageID, true)

	assert.NoError(t, err)
}

func TestChatUseCase_DeleteMessage_ForSelf(t *testing.T) {
	chatUC, _, _, messageRepo, _, _, _, ctrl := setupChatUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	messageID := primitive.NewObjectID()

	message := &entity.Message{
		ID:        messageID,
		SenderID:  primitive.NewObjectID(),
		Type:      entity.MessageTypeText,
		Content:   "Message to delete",
		CreatedAt: time.Now(),
	}

	messageRepo.EXPECT().GetByID(gomock.Any(), messageID).Return(message, nil)
	messageRepo.EXPECT().HideForUser(gomock.Any(), messageID, userID).Return(nil)

	err := chatUC.DeleteMessage(ctx, userID, messageID, false)

	assert.NoError(t, err)
}

// =====================================================
// MarkAsRead Tests
// =====================================================

func TestChatUseCase_MarkAsRead_Success(t *testing.T) {
	chatUC, chatRepo, chatMemberRepo, messageRepo, _, _, _, ctrl := setupChatUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	chatID := primitive.NewObjectID()
	lastMessageID := primitive.NewObjectID()

	chat := &entity.Chat{
		ID:            chatID,
		Type:          entity.ChatTypeOneOnOne,
		Participants:  []primitive.ObjectID{userID},
		LastMessageID: &lastMessageID,
	}

	chatRepo.EXPECT().GetByID(gomock.Any(), chatID).Return(chat, nil)
	messageRepo.EXPECT().MarkAsSeen(gomock.Any(), chatID, userID).Return(nil)
	chatMemberRepo.EXPECT().MarkAsRead(gomock.Any(), chatID, userID, lastMessageID).Return(nil)

	err := chatUC.MarkAsRead(ctx, userID, chatID)

	assert.NoError(t, err)
}

// =====================================================
// AddReaction Tests
// =====================================================

func TestChatUseCase_AddReaction_Success(t *testing.T) {
	chatUC, chatRepo, _, messageRepo, _, _, _, ctrl := setupChatUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	messageID := primitive.NewObjectID()
	chatID := primitive.NewObjectID()

	message := &entity.Message{
		ID:        messageID,
		ChatID:    chatID,
		Type:      entity.MessageTypeText,
		Content:   "Test message",
		Reactions: []entity.Reaction{},
	}

	chat := &entity.Chat{
		ID:           chatID,
		Participants: []primitive.ObjectID{userID},
	}

	messageRepo.EXPECT().GetByID(gomock.Any(), messageID).Return(message, nil)
	messageRepo.EXPECT().AddReaction(gomock.Any(), messageID, userID, "👍").Return(nil)
	chatRepo.EXPECT().GetByID(gomock.Any(), chatID).Return(chat, nil)

	err := chatUC.AddReaction(ctx, userID, messageID, "👍")

	assert.NoError(t, err)
}

// =====================================================
// RemoveReaction Tests
// =====================================================

func TestChatUseCase_RemoveReaction_Success(t *testing.T) {
	chatUC, chatRepo, _, messageRepo, _, _, _, ctrl := setupChatUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	messageID := primitive.NewObjectID()
	chatID := primitive.NewObjectID()

	message := &entity.Message{
		ID:      messageID,
		ChatID:  chatID,
		Type:    entity.MessageTypeText,
		Content: "Test message",
		Reactions: []entity.Reaction{
			{UserID: userID, Emoji: "👍"},
		},
	}

	chat := &entity.Chat{
		ID:           chatID,
		Participants: []primitive.ObjectID{userID},
	}

	messageRepo.EXPECT().GetByID(gomock.Any(), messageID).Return(message, nil)
	messageRepo.EXPECT().RemoveReaction(gomock.Any(), messageID, userID).Return(nil)
	chatRepo.EXPECT().GetByID(gomock.Any(), chatID).Return(chat, nil)

	err := chatUC.RemoveReaction(ctx, userID, messageID)

	assert.NoError(t, err)
}

// =====================================================
// MuteChat Tests
// =====================================================

func TestChatUseCase_MuteChat_Success(t *testing.T) {
	chatUC, _, chatMemberRepo, _, _, _, _, ctrl := setupChatUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	chatID := primitive.NewObjectID()

	member := &entity.ChatMember{
		ChatID: chatID,
		UserID: userID,
	}

	chatMemberRepo.EXPECT().GetByChatAndUser(gomock.Any(), chatID, userID).Return(member, nil)
	chatMemberRepo.EXPECT().Update(gomock.Any(), gomock.Any()).Return(nil)

	err := chatUC.MuteChat(ctx, userID, chatID, 24*time.Hour)

	assert.NoError(t, err)
}

// =====================================================
// UnmuteChat Tests
// =====================================================

func TestChatUseCase_UnmuteChat_Success(t *testing.T) {
	chatUC, _, chatMemberRepo, _, _, _, _, ctrl := setupChatUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	chatID := primitive.NewObjectID()

	member := &entity.ChatMember{
		ChatID: chatID,
		UserID: userID,
	}

	chatMemberRepo.EXPECT().GetByChatAndUser(gomock.Any(), chatID, userID).Return(member, nil)
	chatMemberRepo.EXPECT().Update(gomock.Any(), gomock.Any()).Return(nil)

	err := chatUC.UnmuteChat(ctx, userID, chatID)

	assert.NoError(t, err)
}

// =====================================================
// PinChat Tests
// =====================================================

func TestChatUseCase_PinChat_Success(t *testing.T) {
	chatUC, _, chatMemberRepo, _, _, _, _, ctrl := setupChatUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	chatID := primitive.NewObjectID()

	member := &entity.ChatMember{
		ChatID: chatID,
		UserID: userID,
	}

	chatMemberRepo.EXPECT().GetByChatAndUser(gomock.Any(), chatID, userID).Return(member, nil)
	chatMemberRepo.EXPECT().Update(gomock.Any(), gomock.Any()).Return(nil)

	err := chatUC.PinChat(ctx, userID, chatID)

	assert.NoError(t, err)
}

// =====================================================
// UnpinChat Tests
// =====================================================

func TestChatUseCase_UnpinChat_Success(t *testing.T) {
	chatUC, _, chatMemberRepo, _, _, _, _, ctrl := setupChatUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	chatID := primitive.NewObjectID()

	member := &entity.ChatMember{
		ChatID: chatID,
		UserID: userID,
	}

	chatMemberRepo.EXPECT().GetByChatAndUser(gomock.Any(), chatID, userID).Return(member, nil)
	chatMemberRepo.EXPECT().Update(gomock.Any(), gomock.Any()).Return(nil)

	err := chatUC.UnpinChat(ctx, userID, chatID)

	assert.NoError(t, err)
}
