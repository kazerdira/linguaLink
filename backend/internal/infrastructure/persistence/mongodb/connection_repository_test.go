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

// Helper to create a pointer to ObjectID
func objectIDPtr(id primitive.ObjectID) *primitive.ObjectID {
	return &id
}

// ==================== Connection Request Tests ====================

func TestConnectionRequestRepository_Create(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionRequestRepository(db)
	ctx := context.Background()

	senderID := primitive.NewObjectID()
	receiverID := primitive.NewObjectID()

	request := &entity.ConnectionRequest{
		SenderID:      senderID,
		ReceiverID:    receiverID,
		Message:       "Let's practice English!",
		LanguageFocus: "en",
		Status:        entity.ConnectionRequestPending,
		ExpiresAt:     time.Now().Add(7 * 24 * time.Hour),
	}

	err := repo.Create(ctx, request)
	require.NoError(t, err)
	assert.NotEmpty(t, request.ID)
	assert.NotZero(t, request.CreatedAt)
}

func TestConnectionRequestRepository_GetByID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionRequestRepository(db)
	ctx := context.Background()

	senderID := primitive.NewObjectID()
	receiverID := primitive.NewObjectID()

	request := &entity.ConnectionRequest{
		SenderID:      senderID,
		ReceiverID:    receiverID,
		Message:       "Test message",
		LanguageFocus: "en",
		Status:        entity.ConnectionRequestPending,
		ExpiresAt:     time.Now().Add(7 * 24 * time.Hour),
	}
	require.NoError(t, repo.Create(ctx, request))

	retrieved, err := repo.GetByID(ctx, request.ID)
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, request.ID, retrieved.ID)
	assert.Equal(t, senderID, retrieved.SenderID)
}

func TestConnectionRequestRepository_GetPendingByReceiverID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionRequestRepository(db)
	ctx := context.Background()

	receiverID := primitive.NewObjectID()

	// Create multiple requests
	for i := 0; i < 3; i++ {
		request := &entity.ConnectionRequest{
			SenderID:      primitive.NewObjectID(),
			ReceiverID:    receiverID,
			Message:       "Test",
			LanguageFocus: "en",
			Status:        entity.ConnectionRequestPending,
			ExpiresAt:     time.Now().Add(7 * 24 * time.Hour),
		}
		require.NoError(t, repo.Create(ctx, request))
	}

	// Create accepted request (should not be returned)
	accepted := &entity.ConnectionRequest{
		SenderID:      primitive.NewObjectID(),
		ReceiverID:    receiverID,
		Message:       "Test",
		LanguageFocus: "en",
		Status:        entity.ConnectionRequestAccepted,
		ExpiresAt:     time.Now().Add(7 * 24 * time.Hour),
	}
	require.NoError(t, repo.Create(ctx, accepted))

	requests, err := repo.GetPendingByReceiverID(ctx, receiverID, 10, 0)
	require.NoError(t, err)
	assert.Len(t, requests, 3)
}

func TestConnectionRequestRepository_GetPendingSentByUserID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionRequestRepository(db)
	ctx := context.Background()

	senderID := primitive.NewObjectID()

	// Create multiple sent requests
	for i := 0; i < 2; i++ {
		request := &entity.ConnectionRequest{
			SenderID:      senderID,
			ReceiverID:    primitive.NewObjectID(),
			Message:       "Test",
			LanguageFocus: "en",
			Status:        entity.ConnectionRequestPending,
			ExpiresAt:     time.Now().Add(7 * 24 * time.Hour),
		}
		require.NoError(t, repo.Create(ctx, request))
	}

	requests, err := repo.GetPendingSentByUserID(ctx, senderID, 10, 0)
	require.NoError(t, err)
	assert.Len(t, requests, 2)
}

func TestConnectionRequestRepository_GetBySenderAndReceiver(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionRequestRepository(db)
	ctx := context.Background()

	senderID := primitive.NewObjectID()
	receiverID := primitive.NewObjectID()

	request := &entity.ConnectionRequest{
		SenderID:      senderID,
		ReceiverID:    receiverID,
		Message:       "Test",
		LanguageFocus: "en",
		Status:        entity.ConnectionRequestPending,
		ExpiresAt:     time.Now().Add(7 * 24 * time.Hour),
	}
	require.NoError(t, repo.Create(ctx, request))

	retrieved, err := repo.GetBySenderAndReceiver(ctx, senderID, receiverID)
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, request.ID, retrieved.ID)
}

func TestConnectionRequestRepository_UpdateStatus(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionRequestRepository(db)
	ctx := context.Background()

	request := &entity.ConnectionRequest{
		SenderID:      primitive.NewObjectID(),
		ReceiverID:    primitive.NewObjectID(),
		Message:       "Test",
		LanguageFocus: "en",
		Status:        entity.ConnectionRequestPending,
		ExpiresAt:     time.Now().Add(7 * 24 * time.Hour),
	}
	require.NoError(t, repo.Create(ctx, request))

	err := repo.UpdateStatus(ctx, request.ID, entity.ConnectionRequestAccepted)
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, request.ID)
	require.NoError(t, err)
	assert.Equal(t, entity.ConnectionRequestAccepted, retrieved.Status)
	assert.NotNil(t, retrieved.RespondedAt)
}

func TestConnectionRequestRepository_CountPending(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionRequestRepository(db)
	ctx := context.Background()

	receiverID := primitive.NewObjectID()
	senderID := primitive.NewObjectID()

	// Create pending requests
	for i := 0; i < 3; i++ {
		request := &entity.ConnectionRequest{
			SenderID:      senderID,
			ReceiverID:    receiverID,
			Message:       "Test",
			LanguageFocus: "en",
			Status:        entity.ConnectionRequestPending,
			ExpiresAt:     time.Now().Add(7 * 24 * time.Hour),
		}
		require.NoError(t, repo.Create(ctx, request))
	}

	count, err := repo.CountPendingByReceiverID(ctx, receiverID)
	require.NoError(t, err)
	assert.Equal(t, int64(3), count)

	count, err = repo.CountPendingBySenderID(ctx, senderID)
	require.NoError(t, err)
	assert.Equal(t, int64(3), count)
}

func TestConnectionRequestRepository_Delete(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionRequestRepository(db)
	ctx := context.Background()

	request := &entity.ConnectionRequest{
		SenderID:      primitive.NewObjectID(),
		ReceiverID:    primitive.NewObjectID(),
		Message:       "Test",
		LanguageFocus: "en",
		Status:        entity.ConnectionRequestPending,
		ExpiresAt:     time.Now().Add(7 * 24 * time.Hour),
	}
	require.NoError(t, repo.Create(ctx, request))

	err := repo.Delete(ctx, request.ID)
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, request.ID)
	require.NoError(t, err)
	assert.Nil(t, retrieved)
}

func TestConnectionRequestRepository_ExpirePendingRequests(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionRequestRepository(db)
	ctx := context.Background()

	// Create expired request
	expiredRequest := &entity.ConnectionRequest{
		SenderID:      primitive.NewObjectID(),
		ReceiverID:    primitive.NewObjectID(),
		Message:       "Test",
		LanguageFocus: "en",
		Status:        entity.ConnectionRequestPending,
		ExpiresAt:     time.Now().Add(-24 * time.Hour), // Expired
	}
	require.NoError(t, repo.Create(ctx, expiredRequest))

	// Create valid request
	validRequest := &entity.ConnectionRequest{
		SenderID:      primitive.NewObjectID(),
		ReceiverID:    primitive.NewObjectID(),
		Message:       "Test",
		LanguageFocus: "en",
		Status:        entity.ConnectionRequestPending,
		ExpiresAt:     time.Now().Add(24 * time.Hour),
	}
	require.NoError(t, repo.Create(ctx, validRequest))

	count, err := repo.ExpirePendingRequests(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(1), count)

	// Verify expired request status changed
	retrieved, err := repo.GetByID(ctx, expiredRequest.ID)
	require.NoError(t, err)
	assert.Equal(t, entity.ConnectionRequestExpired, retrieved.Status)
}

func TestConnectionRequestRepository_CountSentToday(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionRequestRepository(db)
	ctx := context.Background()

	senderID := primitive.NewObjectID()

	// Create requests today
	for i := 0; i < 3; i++ {
		request := &entity.ConnectionRequest{
			SenderID:      senderID,
			ReceiverID:    primitive.NewObjectID(),
			Message:       "Test",
			LanguageFocus: "en",
			Status:        entity.ConnectionRequestPending,
			ExpiresAt:     time.Now().Add(7 * 24 * time.Hour),
		}
		require.NoError(t, repo.Create(ctx, request))
	}

	count, err := repo.CountSentToday(ctx, senderID)
	require.NoError(t, err)
	assert.Equal(t, int64(3), count)
}

func TestConnectionRequestRepository_GetLastRequestToUser(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionRequestRepository(db)
	ctx := context.Background()

	senderID := primitive.NewObjectID()
	receiverID := primitive.NewObjectID()

	// Create multiple requests to same user
	var lastRequest *entity.ConnectionRequest
	for i := 0; i < 3; i++ {
		request := &entity.ConnectionRequest{
			SenderID:      senderID,
			ReceiverID:    receiverID,
			Message:       "Test",
			LanguageFocus: "en",
			Status:        entity.ConnectionRequestPending,
			ExpiresAt:     time.Now().Add(7 * 24 * time.Hour),
		}
		require.NoError(t, repo.Create(ctx, request))
		lastRequest = request
		time.Sleep(10 * time.Millisecond) // Ensure different timestamps
	}

	retrieved, err := repo.GetLastRequestToUser(ctx, senderID, receiverID)
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, lastRequest.ID, retrieved.ID)
}

// ==================== Connection Tests ====================

func TestConnectionRepository_Create(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionRepository(db)
	ctx := context.Background()

	user1ID := primitive.NewObjectID()
	user2ID := primitive.NewObjectID()
	chatID := primitive.NewObjectID()

	connection := &entity.Connection{
		User1ID:            user1ID,
		User2ID:            user2ID,
		LanguageFocus:      "en",
		ChatID:             objectIDPtr(chatID),
		ConnectedAt:        time.Now(),
		ConnectionStrength: 50,
	}

	err := repo.Create(ctx, connection)
	require.NoError(t, err)
	assert.NotEmpty(t, connection.ID)
	assert.NotZero(t, connection.CreatedAt)
}

func TestConnectionRepository_GetByID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionRepository(db)
	ctx := context.Background()

	connection := &entity.Connection{
		User1ID:            primitive.NewObjectID(),
		User2ID:            primitive.NewObjectID(),
		LanguageFocus:      "en",
		ChatID:             objectIDPtr(primitive.NewObjectID()),
		ConnectedAt:        time.Now(),
		ConnectionStrength: 50,
	}
	require.NoError(t, repo.Create(ctx, connection))

	retrieved, err := repo.GetByID(ctx, connection.ID)
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, connection.ID, retrieved.ID)
}

func TestConnectionRepository_GetByUsers(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionRepository(db)
	ctx := context.Background()

	user1ID := primitive.NewObjectID()
	user2ID := primitive.NewObjectID()

	connection := &entity.Connection{
		User1ID:            user1ID,
		User2ID:            user2ID,
		LanguageFocus:      "en",
		ChatID:             objectIDPtr(primitive.NewObjectID()),
		ConnectedAt:        time.Now(),
		ConnectionStrength: 50,
	}
	require.NoError(t, repo.Create(ctx, connection))

	// Test both directions
	retrieved, err := repo.GetByUsers(ctx, user1ID, user2ID)
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, connection.ID, retrieved.ID)

	retrieved, err = repo.GetByUsers(ctx, user2ID, user1ID)
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, connection.ID, retrieved.ID)
}

func TestConnectionRepository_GetByUserID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Create connections where user is user1
	for i := 0; i < 2; i++ {
		connection := &entity.Connection{
			User1ID:            userID,
			User2ID:            primitive.NewObjectID(),
			LanguageFocus:      "en",
			ChatID:             objectIDPtr(primitive.NewObjectID()),
			ConnectedAt:        time.Now(),
			ConnectionStrength: 50,
		}
		require.NoError(t, repo.Create(ctx, connection))
	}

	// Create connection where user is user2
	connection := &entity.Connection{
		User1ID:            primitive.NewObjectID(),
		User2ID:            userID,
		LanguageFocus:      "en",
		ChatID:             objectIDPtr(primitive.NewObjectID()),
		ConnectedAt:        time.Now(),
		ConnectionStrength: 50,
	}
	require.NoError(t, repo.Create(ctx, connection))

	connections, err := repo.GetByUserID(ctx, userID, 10, 0)
	require.NoError(t, err)
	assert.Len(t, connections, 3)
}

func TestConnectionRepository_AreConnected(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionRepository(db)
	ctx := context.Background()

	user1ID := primitive.NewObjectID()
	user2ID := primitive.NewObjectID()

	// Initially not connected
	connected, err := repo.AreConnected(ctx, user1ID, user2ID)
	require.NoError(t, err)
	assert.False(t, connected)

	// Create connection
	connection := &entity.Connection{
		User1ID:            user1ID,
		User2ID:            user2ID,
		LanguageFocus:      "en",
		ChatID:             objectIDPtr(primitive.NewObjectID()),
		ConnectedAt:        time.Now(),
		ConnectionStrength: 50,
	}
	require.NoError(t, repo.Create(ctx, connection))

	// Now connected (both directions)
	connected, err = repo.AreConnected(ctx, user1ID, user2ID)
	require.NoError(t, err)
	assert.True(t, connected)

	connected, err = repo.AreConnected(ctx, user2ID, user1ID)
	require.NoError(t, err)
	assert.True(t, connected)
}

func TestConnectionRepository_CountByUserID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Create connections
	for i := 0; i < 5; i++ {
		connection := &entity.Connection{
			User1ID:            userID,
			User2ID:            primitive.NewObjectID(),
			LanguageFocus:      "en",
			ChatID:             objectIDPtr(primitive.NewObjectID()),
			ConnectedAt:        time.Now(),
			ConnectionStrength: 50,
		}
		require.NoError(t, repo.Create(ctx, connection))
	}

	count, err := repo.CountByUserID(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, int64(5), count)
}

func TestConnectionRepository_Update(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionRepository(db)
	ctx := context.Background()

	connection := &entity.Connection{
		User1ID:            primitive.NewObjectID(),
		User2ID:            primitive.NewObjectID(),
		LanguageFocus:      "en",
		ChatID:             objectIDPtr(primitive.NewObjectID()),
		ConnectedAt:        time.Now(),
		ConnectionStrength: 50,
	}
	require.NoError(t, repo.Create(ctx, connection))

	connection.ConnectionStrength = 75
	err := repo.Update(ctx, connection)
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, connection.ID)
	require.NoError(t, err)
	assert.Equal(t, 75, retrieved.ConnectionStrength)
}

func TestConnectionRepository_IncrementMessageCount(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionRepository(db)
	ctx := context.Background()

	connection := &entity.Connection{
		User1ID:            primitive.NewObjectID(),
		User2ID:            primitive.NewObjectID(),
		LanguageFocus:      "en",
		ChatID:             objectIDPtr(primitive.NewObjectID()),
		ConnectedAt:        time.Now(),
		ConnectionStrength: 50,
		TotalMessages:      10,
	}
	require.NoError(t, repo.Create(ctx, connection))

	err := repo.IncrementMessageCount(ctx, connection.ID)
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, connection.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(11), retrieved.TotalMessages)
}

func TestConnectionRepository_UpdateConnectionStrength(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionRepository(db)
	ctx := context.Background()

	connection := &entity.Connection{
		User1ID:            primitive.NewObjectID(),
		User2ID:            primitive.NewObjectID(),
		LanguageFocus:      "en",
		ChatID:             objectIDPtr(primitive.NewObjectID()),
		ConnectedAt:        time.Now(),
		ConnectionStrength: 50,
	}
	require.NoError(t, repo.Create(ctx, connection))

	err := repo.UpdateConnectionStrength(ctx, connection.ID, 85)
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, connection.ID)
	require.NoError(t, err)
	assert.Equal(t, 85, retrieved.ConnectionStrength)
}

func TestConnectionRepository_Delete(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionRepository(db)
	ctx := context.Background()

	connection := &entity.Connection{
		User1ID:            primitive.NewObjectID(),
		User2ID:            primitive.NewObjectID(),
		LanguageFocus:      "en",
		ChatID:             objectIDPtr(primitive.NewObjectID()),
		ConnectedAt:        time.Now(),
		ConnectionStrength: 50,
	}
	require.NoError(t, repo.Create(ctx, connection))

	err := repo.Delete(ctx, connection.ID)
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, connection.ID)
	require.NoError(t, err)
	assert.Nil(t, retrieved)
}

func TestConnectionRepository_DeleteByUsers(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionRepository(db)
	ctx := context.Background()

	user1ID := primitive.NewObjectID()
	user2ID := primitive.NewObjectID()

	connection := &entity.Connection{
		User1ID:            user1ID,
		User2ID:            user2ID,
		LanguageFocus:      "en",
		ChatID:             objectIDPtr(primitive.NewObjectID()),
		ConnectedAt:        time.Now(),
		ConnectionStrength: 50,
	}
	require.NoError(t, repo.Create(ctx, connection))

	err := repo.DeleteByUsers(ctx, user1ID, user2ID)
	require.NoError(t, err)

	retrieved, err := repo.GetByUsers(ctx, user1ID, user2ID)
	require.NoError(t, err)
	assert.Nil(t, retrieved)
}
