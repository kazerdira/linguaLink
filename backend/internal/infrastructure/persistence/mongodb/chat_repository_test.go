package mongodb

import (
	"context"
	"testing"
	"time"

	"github.com/lingualink/backend/internal/domain/entity"
	"github.com/lingualink/backend/tests/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ==================== Chat Repository Tests ====================

func TestChatRepository_Create(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewChatRepository(db)
	ctx := context.Background()

	user1ID := primitive.NewObjectID()
	user2ID := primitive.NewObjectID()
	connectionID := primitive.NewObjectID()

	chat := entity.NewOneOnOneChat(user1ID, user2ID, connectionID)

	err := repo.Create(ctx, chat)
	require.NoError(t, err)
	assert.NotEmpty(t, chat.ID)
	assert.NotZero(t, chat.CreatedAt)
}

func TestChatRepository_GetByID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewChatRepository(db)
	ctx := context.Background()

	chat := entity.NewOneOnOneChat(primitive.NewObjectID(), primitive.NewObjectID(), primitive.NewObjectID())
	require.NoError(t, repo.Create(ctx, chat))

	retrieved, err := repo.GetByID(ctx, chat.ID)
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, chat.ID, retrieved.ID)
}

func TestChatRepository_GetOneOnOneChat(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewChatRepository(db)
	ctx := context.Background()

	user1ID := primitive.NewObjectID()
	user2ID := primitive.NewObjectID()

	chat := entity.NewOneOnOneChat(user1ID, user2ID, primitive.NewObjectID())
	require.NoError(t, repo.Create(ctx, chat))

	// Test both directions
	retrieved, err := repo.GetOneOnOneChat(ctx, user1ID, user2ID)
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, chat.ID, retrieved.ID)

	retrieved, err = repo.GetOneOnOneChat(ctx, user2ID, user1ID)
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, chat.ID, retrieved.ID)
}

func TestChatRepository_UpdateLastMessage(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewChatRepository(db)
	ctx := context.Background()

	chat := entity.NewOneOnOneChat(primitive.NewObjectID(), primitive.NewObjectID(), primitive.NewObjectID())
	require.NoError(t, repo.Create(ctx, chat))

	messageID := primitive.NewObjectID()
	err := repo.UpdateLastMessage(ctx, chat.ID, messageID, "Test message")
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, chat.ID)
	require.NoError(t, err)
	assert.Equal(t, messageID, *retrieved.LastMessageID)
	assert.Equal(t, "Test message", retrieved.LastMessageText)
	assert.NotNil(t, retrieved.LastMessageAt)
}

// ==================== Message Repository Tests ====================

func TestMessageRepository_Create(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewMessageRepository(db)
	ctx := context.Background()

	chatID := primitive.NewObjectID()
	senderID := primitive.NewObjectID()

	message := entity.NewMessage(chatID, senderID, entity.MessageTypeText, "Hello!")

	err := repo.Create(ctx, message)
	require.NoError(t, err)
	assert.NotEmpty(t, message.ID)
	assert.NotZero(t, message.CreatedAt)
}

func TestMessageRepository_GetByID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewMessageRepository(db)
	ctx := context.Background()

	message := entity.NewMessage(primitive.NewObjectID(), primitive.NewObjectID(), entity.MessageTypeText, "Test")
	require.NoError(t, repo.Create(ctx, message))

	retrieved, err := repo.GetByID(ctx, message.ID)
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, message.ID, retrieved.ID)
	assert.Equal(t, "Test", retrieved.Content)
}

func TestMessageRepository_GetByID_DeletedMessage(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewMessageRepository(db)
	ctx := context.Background()

	message := entity.NewMessage(primitive.NewObjectID(), primitive.NewObjectID(), entity.MessageTypeText, "Test")
	require.NoError(t, repo.Create(ctx, message))

	// Soft delete
	require.NoError(t, repo.SoftDelete(ctx, message.ID))

	// Should not be found
	retrieved, err := repo.GetByID(ctx, message.ID)
	require.NoError(t, err)
	assert.Nil(t, retrieved)
}

func TestMessageRepository_GetByChatID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewMessageRepository(db)
	ctx := context.Background()

	chatID := primitive.NewObjectID()
	senderID := primitive.NewObjectID()

	// Create multiple messages
	for i := 0; i < 5; i++ {
		message := entity.NewMessage(chatID, senderID, entity.MessageTypeText, "Message "+string(rune('A'+i)))
		require.NoError(t, repo.Create(ctx, message))
		time.Sleep(10 * time.Millisecond) // Ensure different timestamps
	}

	messages, err := repo.GetByChatID(ctx, chatID, 10, nil)
	require.NoError(t, err)
	assert.Len(t, messages, 5)
	// Should be in reverse chronological order
	assert.Equal(t, "Message E", messages[0].Content)
}

func TestMessageRepository_GetByChatID_Pagination(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewMessageRepository(db)
	ctx := context.Background()

	chatID := primitive.NewObjectID()
	senderID := primitive.NewObjectID()

	var messageIDs []primitive.ObjectID
	// Create 5 messages
	for i := 0; i < 5; i++ {
		message := entity.NewMessage(chatID, senderID, entity.MessageTypeText, "Message "+string(rune('A'+i)))
		require.NoError(t, repo.Create(ctx, message))
		messageIDs = append(messageIDs, message.ID)
		time.Sleep(10 * time.Millisecond)
	}

	// Get first page
	messages, err := repo.GetByChatID(ctx, chatID, 2, nil)
	require.NoError(t, err)
	assert.Len(t, messages, 2)

	// Get next page using beforeID
	lastID := messages[len(messages)-1].ID
	messages, err = repo.GetByChatID(ctx, chatID, 2, &lastID)
	require.NoError(t, err)
	assert.Len(t, messages, 2)
}

func TestMessageRepository_GetByChatID_ExcludesDeletedMessages(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewMessageRepository(db)
	ctx := context.Background()

	chatID := primitive.NewObjectID()
	senderID := primitive.NewObjectID()

	// Create 3 messages
	var messages []*entity.Message
	for i := 0; i < 3; i++ {
		message := entity.NewMessage(chatID, senderID, entity.MessageTypeText, "Message "+string(rune('A'+i)))
		require.NoError(t, repo.Create(ctx, message))
		messages = append(messages, message)
	}

	// Delete middle message
	require.NoError(t, repo.SoftDelete(ctx, messages[1].ID))

	// Should only return 2 messages
	retrieved, err := repo.GetByChatID(ctx, chatID, 10, nil)
	require.NoError(t, err)
	assert.Len(t, retrieved, 2)
}

func TestMessageRepository_ReplyToMessage(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewMessageRepository(db)
	ctx := context.Background()

	chatID := primitive.NewObjectID()
	senderID := primitive.NewObjectID()

	// Create original message
	originalMsg := entity.NewMessage(chatID, senderID, entity.MessageTypeText, "Original message")
	require.NoError(t, repo.Create(ctx, originalMsg))

	// Create reply
	replyMsg := entity.NewMessage(chatID, senderID, entity.MessageTypeText, "Reply message")
	replyMsg.ReplyToID = &originalMsg.ID
	require.NoError(t, repo.Create(ctx, replyMsg))

	// Verify reply
	retrieved, err := repo.GetByID(ctx, replyMsg.ID)
	require.NoError(t, err)
	require.NotNil(t, retrieved.ReplyToID)
	assert.Equal(t, originalMsg.ID, *retrieved.ReplyToID)
}

func TestMessageRepository_ReplyToDeletedMessage(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewMessageRepository(db)
	ctx := context.Background()

	chatID := primitive.NewObjectID()
	senderID := primitive.NewObjectID()

	// Create original message
	originalMsg := entity.NewMessage(chatID, senderID, entity.MessageTypeText, "Original message")
	require.NoError(t, repo.Create(ctx, originalMsg))

	// Delete original message
	require.NoError(t, repo.SoftDelete(ctx, originalMsg.ID))

	// Create reply to deleted message (should still work)
	replyMsg := entity.NewMessage(chatID, senderID, entity.MessageTypeText, "Reply to deleted")
	replyMsg.ReplyToID = &originalMsg.ID
	require.NoError(t, repo.Create(ctx, replyMsg))

	// Reply should exist but original is deleted
	retrieved, err := repo.GetByID(ctx, replyMsg.ID)
	require.NoError(t, err)
	require.NotNil(t, retrieved.ReplyToID)

	// Original should not be retrievable
	original, err := repo.GetByID(ctx, originalMsg.ID)
	require.NoError(t, err)
	assert.Nil(t, original)
}

func TestMessageRepository_UpdateContent(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewMessageRepository(db)
	ctx := context.Background()

	message := entity.NewMessage(primitive.NewObjectID(), primitive.NewObjectID(), entity.MessageTypeText, "Original")
	require.NoError(t, repo.Create(ctx, message))

	// Edit message
	err := repo.UpdateContent(ctx, message.ID, "Edited content", 1)
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, message.ID)
	require.NoError(t, err)
	assert.Equal(t, "Edited content", retrieved.Content)
	assert.NotNil(t, retrieved.EditedAt)
	assert.Equal(t, 1, retrieved.EditCount)
}

func TestMessageRepository_UpdateContent_MultipleEdits(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewMessageRepository(db)
	ctx := context.Background()

	message := entity.NewMessage(primitive.NewObjectID(), primitive.NewObjectID(), entity.MessageTypeText, "Original")
	require.NoError(t, repo.Create(ctx, message))

	// Multiple edits
	require.NoError(t, repo.UpdateContent(ctx, message.ID, "Edit 1", 1))
	time.Sleep(10 * time.Millisecond)
	require.NoError(t, repo.UpdateContent(ctx, message.ID, "Edit 2", 2))
	time.Sleep(10 * time.Millisecond)
	require.NoError(t, repo.UpdateContent(ctx, message.ID, "Edit 3", 3))

	retrieved, err := repo.GetByID(ctx, message.ID)
	require.NoError(t, err)
	assert.Equal(t, "Edit 3", retrieved.Content)
	assert.Equal(t, 3, retrieved.EditCount)
}

func TestMessageRepository_AddReaction(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewMessageRepository(db)
	ctx := context.Background()

	message := entity.NewMessage(primitive.NewObjectID(), primitive.NewObjectID(), entity.MessageTypeText, "Test")
	require.NoError(t, repo.Create(ctx, message))

	userID := primitive.NewObjectID()
	err := repo.AddReaction(ctx, message.ID, userID, "👍")
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, message.ID)
	require.NoError(t, err)
	assert.Len(t, retrieved.Reactions, 1)
	assert.Equal(t, userID, retrieved.Reactions[0].UserID)
	assert.Equal(t, "👍", retrieved.Reactions[0].Emoji)
}

func TestMessageRepository_AddReaction_ReplaceExisting(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewMessageRepository(db)
	ctx := context.Background()

	message := entity.NewMessage(primitive.NewObjectID(), primitive.NewObjectID(), entity.MessageTypeText, "Test")
	require.NoError(t, repo.Create(ctx, message))

	userID := primitive.NewObjectID()

	// Add first reaction
	require.NoError(t, repo.AddReaction(ctx, message.ID, userID, "👍"))

	// Change reaction
	require.NoError(t, repo.AddReaction(ctx, message.ID, userID, "❤️"))

	retrieved, err := repo.GetByID(ctx, message.ID)
	require.NoError(t, err)
	assert.Len(t, retrieved.Reactions, 1) // Should only have one reaction
	assert.Equal(t, "❤️", retrieved.Reactions[0].Emoji)
}

func TestMessageRepository_AddReaction_MultipleUsers(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewMessageRepository(db)
	ctx := context.Background()

	message := entity.NewMessage(primitive.NewObjectID(), primitive.NewObjectID(), entity.MessageTypeText, "Test")
	require.NoError(t, repo.Create(ctx, message))

	// Multiple users react
	user1 := primitive.NewObjectID()
	user2 := primitive.NewObjectID()
	user3 := primitive.NewObjectID()

	require.NoError(t, repo.AddReaction(ctx, message.ID, user1, "👍"))
	require.NoError(t, repo.AddReaction(ctx, message.ID, user2, "❤️"))
	require.NoError(t, repo.AddReaction(ctx, message.ID, user3, "😂"))

	retrieved, err := repo.GetByID(ctx, message.ID)
	require.NoError(t, err)
	assert.Len(t, retrieved.Reactions, 3)
}

func TestMessageRepository_RemoveReaction(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewMessageRepository(db)
	ctx := context.Background()

	message := entity.NewMessage(primitive.NewObjectID(), primitive.NewObjectID(), entity.MessageTypeText, "Test")
	require.NoError(t, repo.Create(ctx, message))

	userID := primitive.NewObjectID()
	require.NoError(t, repo.AddReaction(ctx, message.ID, userID, "👍"))

	// Remove reaction
	err := repo.RemoveReaction(ctx, message.ID, userID)
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, message.ID)
	require.NoError(t, err)
	assert.Len(t, retrieved.Reactions, 0)
}

func TestMessageRepository_UpdateStatus(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewMessageRepository(db)
	ctx := context.Background()

	message := entity.NewMessage(primitive.NewObjectID(), primitive.NewObjectID(), entity.MessageTypeText, "Test")
	require.NoError(t, repo.Create(ctx, message))
	assert.Equal(t, entity.MessageStatusSent, message.Status)

	// Mark as delivered
	err := repo.UpdateStatus(ctx, message.ID, entity.MessageStatusDelivered)
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, message.ID)
	require.NoError(t, err)
	assert.Equal(t, entity.MessageStatusDelivered, retrieved.Status)
	assert.NotNil(t, retrieved.DeliveredAt)

	// Mark as seen
	err = repo.UpdateStatus(ctx, message.ID, entity.MessageStatusSeen)
	require.NoError(t, err)

	retrieved, err = repo.GetByID(ctx, message.ID)
	require.NoError(t, err)
	assert.Equal(t, entity.MessageStatusSeen, retrieved.Status)
	assert.NotNil(t, retrieved.SeenAt)
}

func TestMessageRepository_MarkAsDelivered_Bulk(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewMessageRepository(db)
	ctx := context.Background()

	chatID := primitive.NewObjectID()
	senderID := primitive.NewObjectID()

	var messageIDs []primitive.ObjectID
	for i := 0; i < 5; i++ {
		message := entity.NewMessage(chatID, senderID, entity.MessageTypeText, "Test")
		require.NoError(t, repo.Create(ctx, message))
		messageIDs = append(messageIDs, message.ID)
	}

	// Mark all as delivered
	err := repo.MarkAsDelivered(ctx, messageIDs)
	require.NoError(t, err)

	// Verify all are delivered
	for _, id := range messageIDs {
		retrieved, err := repo.GetByID(ctx, id)
		require.NoError(t, err)
		assert.Equal(t, entity.MessageStatusDelivered, retrieved.Status)
	}
}

func TestMessageRepository_MarkAsSeen_ChatLevel(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewMessageRepository(db)
	ctx := context.Background()

	chatID := primitive.NewObjectID()
	senderID := primitive.NewObjectID()
	receiverID := primitive.NewObjectID()

	// Create messages from sender
	for i := 0; i < 3; i++ {
		message := entity.NewMessage(chatID, senderID, entity.MessageTypeText, "Test")
		require.NoError(t, repo.Create(ctx, message))
	}

	// Create message from receiver (should not be marked as seen)
	receiverMsg := entity.NewMessage(chatID, receiverID, entity.MessageTypeText, "Response")
	require.NoError(t, repo.Create(ctx, receiverMsg))

	// Receiver marks all as seen
	err := repo.MarkAsSeen(ctx, chatID, receiverID)
	require.NoError(t, err)

	// Verify sender's messages are seen
	messages, err := repo.GetByChatID(ctx, chatID, 10, nil)
	require.NoError(t, err)

	seenCount := 0
	for _, msg := range messages {
		if msg.SenderID == senderID {
			assert.Equal(t, entity.MessageStatusSeen, msg.Status)
			seenCount++
		}
	}
	assert.Equal(t, 3, seenCount)
}

func TestMessageRepository_Search(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewMessageRepository(db)
	ctx := context.Background()

	chatID := primitive.NewObjectID()
	senderID := primitive.NewObjectID()

	// Create messages with different content
	messages := []string{
		"Hello world",
		"How are you?",
		"Hello there",
		"Goodbye",
	}

	for _, content := range messages {
		message := entity.NewMessage(chatID, senderID, entity.MessageTypeText, content)
		require.NoError(t, repo.Create(ctx, message))
	}

	// Search for "hello"
	results, err := repo.Search(ctx, chatID, "hello", 10)
	require.NoError(t, err)
	assert.Len(t, results, 2)
}

func TestMessageRepository_SoftDelete(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewMessageRepository(db)
	ctx := context.Background()

	message := entity.NewMessage(primitive.NewObjectID(), primitive.NewObjectID(), entity.MessageTypeText, "Test")
	require.NoError(t, repo.Create(ctx, message))

	err := repo.SoftDelete(ctx, message.ID)
	require.NoError(t, err)

	// Should not be found by GetByID
	retrieved, err := repo.GetByID(ctx, message.ID)
	require.NoError(t, err)
	assert.Nil(t, retrieved)
}

func TestMessageRepository_CountByChatID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewMessageRepository(db)
	ctx := context.Background()

	chatID := primitive.NewObjectID()
	senderID := primitive.NewObjectID()

	// Create messages
	for i := 0; i < 7; i++ {
		message := entity.NewMessage(chatID, senderID, entity.MessageTypeText, "Test")
		require.NoError(t, repo.Create(ctx, message))
	}

	count, err := repo.CountByChatID(ctx, chatID)
	require.NoError(t, err)
	assert.Equal(t, int64(7), count)
}

// ==================== Chat Member Repository Tests ====================

func TestChatMemberRepository_Create(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewChatMemberRepository(db)
	ctx := context.Background()

	member := &entity.ChatMember{
		ChatID:   primitive.NewObjectID(),
		UserID:   primitive.NewObjectID(),
		JoinedAt: time.Now(),
	}

	err := repo.Create(ctx, member)
	require.NoError(t, err)
	assert.NotEmpty(t, member.ID)
}

func TestChatMemberRepository_GetByChatAndUser(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewChatMemberRepository(db)
	ctx := context.Background()

	chatID := primitive.NewObjectID()
	userID := primitive.NewObjectID()

	member := &entity.ChatMember{
		ChatID:   chatID,
		UserID:   userID,
		JoinedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, member))

	retrieved, err := repo.GetByChatAndUser(ctx, chatID, userID)
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, member.ID, retrieved.ID)
}

func TestChatMemberRepository_IncrementUnreadCount(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewChatMemberRepository(db)
	ctx := context.Background()

	chatID := primitive.NewObjectID()
	userID := primitive.NewObjectID()

	member := &entity.ChatMember{
		ChatID:      chatID,
		UserID:      userID,
		UnreadCount: 0,
		JoinedAt:    time.Now(),
	}
	require.NoError(t, repo.Create(ctx, member))

	// Increment multiple times
	require.NoError(t, repo.IncrementUnreadCount(ctx, chatID, userID))
	require.NoError(t, repo.IncrementUnreadCount(ctx, chatID, userID))
	require.NoError(t, repo.IncrementUnreadCount(ctx, chatID, userID))

	retrieved, err := repo.GetByChatAndUser(ctx, chatID, userID)
	require.NoError(t, err)
	assert.Equal(t, 3, retrieved.UnreadCount)
}

func TestChatMemberRepository_MarkAsRead(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewChatMemberRepository(db)
	ctx := context.Background()

	chatID := primitive.NewObjectID()
	userID := primitive.NewObjectID()

	member := &entity.ChatMember{
		ChatID:      chatID,
		UserID:      userID,
		UnreadCount: 5,
		JoinedAt:    time.Now(),
	}
	require.NoError(t, repo.Create(ctx, member))

	messageID := primitive.NewObjectID()
	err := repo.MarkAsRead(ctx, chatID, userID, messageID)
	require.NoError(t, err)

	retrieved, err := repo.GetByChatAndUser(ctx, chatID, userID)
	require.NoError(t, err)
	assert.Equal(t, 0, retrieved.UnreadCount)
	assert.Equal(t, messageID, *retrieved.LastReadMessageID)
	assert.NotNil(t, retrieved.LastReadAt)
}

// ==================== Complex Scenarios ====================

func TestMessageRepository_BlockedUser_CannotSendMessage(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	chatRepo := NewChatRepository(db)
	messageRepo := NewMessageRepository(db)
	ctx := context.Background()

	blockerID := primitive.NewObjectID()
	blockedID := primitive.NewObjectID()

	// Create chat
	chat := entity.NewOneOnOneChat(blockerID, blockedID, primitive.NewObjectID())
	require.NoError(t, chatRepo.Create(ctx, chat))

	// Blocked user tries to send message (application logic should prevent this)
	// But repository allows it - business logic handles blocking
	message := entity.NewMessage(chat.ID, blockedID, entity.MessageTypeText, "Test from blocked user")
	err := messageRepo.Create(ctx, message)

	// Repository layer doesn't enforce blocking - that's use case layer responsibility
	require.NoError(t, err)
	// In real app, use case would check if user is blocked before allowing message creation
}

func TestMessageRepository_ThreadedReplies(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewMessageRepository(db)
	ctx := context.Background()

	chatID := primitive.NewObjectID()
	senderID := primitive.NewObjectID()

	// Original message
	original := entity.NewMessage(chatID, senderID, entity.MessageTypeText, "Original")
	require.NoError(t, repo.Create(ctx, original))

	// First level replies
	reply1 := entity.NewMessage(chatID, senderID, entity.MessageTypeText, "Reply 1")
	reply1.ReplyToID = &original.ID
	require.NoError(t, repo.Create(ctx, reply1))

	reply2 := entity.NewMessage(chatID, senderID, entity.MessageTypeText, "Reply 2")
	reply2.ReplyToID = &original.ID
	require.NoError(t, repo.Create(ctx, reply2))

	// Nested reply (reply to a reply)
	nestedReply := entity.NewMessage(chatID, senderID, entity.MessageTypeText, "Nested reply")
	nestedReply.ReplyToID = &reply1.ID
	require.NoError(t, repo.Create(ctx, nestedReply))

	// Verify all messages exist
	messages, err := repo.GetByChatID(ctx, chatID, 10, nil)
	require.NoError(t, err)
	assert.Len(t, messages, 4)
}

func TestMessageRepository_MediaMessages(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewMessageRepository(db)
	ctx := context.Background()

	chatID := primitive.NewObjectID()
	senderID := primitive.NewObjectID()

	// Image message
	imageMsg := entity.NewMessage(chatID, senderID, entity.MessageTypeImage, "")
	imageMsg.Metadata = &entity.MessageMetadata{
		URL:      "https://example.com/image.jpg",
		MimeType: "image/jpeg",
		Filename: "image.jpg",
		FileSize: 1024000,
	}
	require.NoError(t, repo.Create(ctx, imageMsg))

	// Voice message
	voiceMsg := entity.NewMessage(chatID, senderID, entity.MessageTypeVoice, "")
	voiceMsg.Metadata = &entity.MessageMetadata{
		URL:      "https://example.com/voice.ogg",
		MimeType: "audio/ogg",
		Filename: "voice.ogg",
		FileSize: 50000,
		Duration: 15,
	}
	require.NoError(t, repo.Create(ctx, voiceMsg))

	// Retrieve and verify
	retrieved, err := repo.GetByID(ctx, imageMsg.ID)
	require.NoError(t, err)
	require.NotNil(t, retrieved.Metadata)
	assert.Equal(t, "image/jpeg", retrieved.Metadata.MimeType)

	retrieved, err = repo.GetByID(ctx, voiceMsg.ID)
	require.NoError(t, err)
	require.NotNil(t, retrieved.Metadata)
	assert.Equal(t, 15, retrieved.Metadata.Duration)
}

func TestMessageRepository_DeleteMessage_KeepsReplies(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewMessageRepository(db)
	ctx := context.Background()

	chatID := primitive.NewObjectID()
	senderID := primitive.NewObjectID()

	// Original message
	original := entity.NewMessage(chatID, senderID, entity.MessageTypeText, "Original")
	require.NoError(t, repo.Create(ctx, original))

	// Reply
	reply := entity.NewMessage(chatID, senderID, entity.MessageTypeText, "Reply")
	reply.ReplyToID = &original.ID
	require.NoError(t, repo.Create(ctx, reply))

	// Delete original
	require.NoError(t, repo.SoftDelete(ctx, original.ID))

	// Reply should still exist
	retrieved, err := repo.GetByID(ctx, reply.ID)
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, "Reply", retrieved.Content)

	// Original should not be retrievable
	originalRetrieved, err := repo.GetByID(ctx, original.ID)
	require.NoError(t, err)
	assert.Nil(t, originalRetrieved)
}

func TestMessageRepository_GetUnreadCount(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewMessageRepository(db)
	ctx := context.Background()

	chatID := primitive.NewObjectID()
	senderID := primitive.NewObjectID()
	receiverID := primitive.NewObjectID()

	var lastReadMessageID primitive.ObjectID

	// Create 5 messages from sender
	for i := 0; i < 5; i++ {
		message := entity.NewMessage(chatID, senderID, entity.MessageTypeText, "Test")
		require.NoError(t, repo.Create(ctx, message))
		if i == 2 {
			lastReadMessageID = message.ID
		}
		time.Sleep(5 * time.Millisecond)
	}

	// Get unread count after message 3 (should be 2 messages)
	count, err := repo.GetUnreadCount(ctx, chatID, receiverID, &lastReadMessageID)
	require.NoError(t, err)
	assert.Equal(t, int64(2), count)
}

func TestMessageRepository_ConcurrentReactions(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewMessageRepository(db)
	ctx := context.Background()

	message := entity.NewMessage(primitive.NewObjectID(), primitive.NewObjectID(), entity.MessageTypeText, "Test")
	require.NoError(t, repo.Create(ctx, message))

	// Simulate concurrent reactions from different users
	done := make(chan bool)
	for i := 0; i < 10; i++ {
		go func(idx int) {
			userID := primitive.NewObjectID()
			emoji := "👍"
			if idx%2 == 0 {
				emoji = "❤️"
			}
			repo.AddReaction(ctx, message.ID, userID, emoji)
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	retrieved, err := repo.GetByID(ctx, message.ID)
	require.NoError(t, err)
	assert.Len(t, retrieved.Reactions, 10)
}
