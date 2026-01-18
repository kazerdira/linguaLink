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

// ==================== Notification Repository Tests ====================

func TestNotificationRepository_Create(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewNotificationRepository(db)
	ctx := context.Background()

	notification := &entity.Notification{
		UserID:   primitive.NewObjectID(),
		Type:     entity.NotificationTypeMessage,
		Title:    "New Message",
		Body:     "You have a new message",
		Priority: entity.NotificationPriorityNormal,
		Read:     false,
		Data:     make(map[string]any),
	}

	err := repo.Create(ctx, notification)
	require.NoError(t, err)
	assert.NotEmpty(t, notification.ID)
	// Note: CreatedAt is set by the Create method, not checked here as it may vary by implementation
}

func TestNotificationRepository_CreateMany(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewNotificationRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()
	notifications := []*entity.Notification{
		{
			UserID:   userID,
			Type:     entity.NotificationTypeFollow,
			Title:    "New Follower",
			Body:     "User1 started following you",
			Priority: entity.NotificationPriorityNormal,
			Read:     false,
			Data:     make(map[string]any),
		},
		{
			UserID:   userID,
			Type:     entity.NotificationTypeReaction,
			Title:    "Message Reaction",
			Body:     "User2 reacted to your message",
			Priority: entity.NotificationPriorityLow,
			Read:     false,
			Data:     make(map[string]any),
		},
	}

	err := repo.CreateMany(ctx, notifications)
	require.NoError(t, err)

	for _, notif := range notifications {
		assert.NotEmpty(t, notif.ID)
	}
}

func TestNotificationRepository_GetByID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewNotificationRepository(db)
	ctx := context.Background()

	notification := &entity.Notification{
		UserID:   primitive.NewObjectID(),
		Type:     entity.NotificationTypeConnectionRequest,
		Title:    "Connection Request",
		Body:     "User wants to connect",
		Priority: entity.NotificationPriorityNormal,
		Read:     false,
		Data:     make(map[string]any),
	}
	require.NoError(t, repo.Create(ctx, notification))

	retrieved, err := repo.GetByID(ctx, notification.ID)
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, notification.ID, retrieved.ID)
	assert.Equal(t, "Connection Request", retrieved.Title)
}

func TestNotificationRepository_GetByUserID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewNotificationRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Create 5 notifications for user
	for i := 0; i < 5; i++ {
		notification := &entity.Notification{
			UserID:   userID,
			Type:     entity.NotificationTypeMessage,
			Title:    "Notification",
			Body:     "Test",
			Priority: entity.NotificationPriorityNormal,
			Read:     false,
			Data:     make(map[string]any),
		}
		require.NoError(t, repo.Create(ctx, notification))
	}

	// Create notifications for another user (should not be returned)
	otherUserID := primitive.NewObjectID()
	notification := &entity.Notification{
		UserID:   otherUserID,
		Type:     entity.NotificationTypeMessage,
		Title:    "Other",
		Body:     "Test",
		Priority: entity.NotificationPriorityNormal,
		Read:     false,
		Data:     make(map[string]any),
	}
	require.NoError(t, repo.Create(ctx, notification))

	notifications, err := repo.GetByUserID(ctx, userID, 10, 0)
	require.NoError(t, err)
	assert.Len(t, notifications, 5)
}

func TestNotificationRepository_GetUnreadByUserID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewNotificationRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Create unread notifications
	for i := 0; i < 3; i++ {
		notification := &entity.Notification{
			UserID:   userID,
			Type:     entity.NotificationTypeMessage,
			Title:    "Unread",
			Body:     "Test",
			Priority: entity.NotificationPriorityNormal,
			Read:     false,
			Data:     make(map[string]any),
		}
		require.NoError(t, repo.Create(ctx, notification))
	}

	// Create read notifications (should not be returned)
	for i := 0; i < 2; i++ {
		notification := &entity.Notification{
			UserID:   userID,
			Type:     entity.NotificationTypeMessage,
			Title:    "Read",
			Body:     "Test",
			Priority: entity.NotificationPriorityNormal,
			Read:     true,
			Data:     make(map[string]any),
		}
		require.NoError(t, repo.Create(ctx, notification))
	}

	unread, err := repo.GetUnreadByUserID(ctx, userID, 10)
	require.NoError(t, err)
	assert.Len(t, unread, 3)

	for _, notif := range unread {
		assert.False(t, notif.Read)
	}
}

func TestNotificationRepository_CountUnreadByUserID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewNotificationRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Create 7 unread notifications
	for i := 0; i < 7; i++ {
		notification := &entity.Notification{
			UserID:   userID,
			Type:     entity.NotificationTypeMessage,
			Title:    "Unread",
			Body:     "Test",
			Priority: entity.NotificationPriorityNormal,
			Read:     false,
			Data:     make(map[string]any),
		}
		require.NoError(t, repo.Create(ctx, notification))
	}

	// Create 3 read (should not count)
	for i := 0; i < 3; i++ {
		notification := &entity.Notification{
			UserID:   userID,
			Type:     entity.NotificationTypeMessage,
			Title:    "Read",
			Body:     "Test",
			Priority: entity.NotificationPriorityNormal,
			Read:     true,
			Data:     make(map[string]any),
		}
		require.NoError(t, repo.Create(ctx, notification))
	}

	count, err := repo.CountUnreadByUserID(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, int64(7), count)
}

func TestNotificationRepository_MarkAsRead(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewNotificationRepository(db)
	ctx := context.Background()

	notification := &entity.Notification{
		UserID:   primitive.NewObjectID(),
		Type:     entity.NotificationTypeMessage,
		Title:    "Test",
		Body:     "Test",
		Priority: entity.NotificationPriorityNormal,
		Read:     false,
		Data:     make(map[string]any),
	}
	require.NoError(t, repo.Create(ctx, notification))

	// Mark as read
	err := repo.MarkAsRead(ctx, notification.ID)
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, notification.ID)
	require.NoError(t, err)
	assert.True(t, retrieved.Read)
}

func TestNotificationRepository_MarkAllAsRead(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewNotificationRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Create unread notifications
	for i := 0; i < 5; i++ {
		notification := &entity.Notification{
			UserID:   userID,
			Type:     entity.NotificationTypeMessage,
			Title:    "Unread",
			Body:     "Test",
			Priority: entity.NotificationPriorityNormal,
			Read:     false,
			Data:     make(map[string]any),
		}
		require.NoError(t, repo.Create(ctx, notification))
	}

	// Mark all as read
	err := repo.MarkAllAsRead(ctx, userID)
	require.NoError(t, err)

	// Verify all are read
	count, err := repo.CountUnreadByUserID(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), count)
}

func TestNotificationRepository_Delete(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewNotificationRepository(db)
	ctx := context.Background()

	notification := &entity.Notification{
		UserID:   primitive.NewObjectID(),
		Type:     entity.NotificationTypeMessage,
		Title:    "Test",
		Body:     "Test",
		Priority: entity.NotificationPriorityNormal,
		Read:     false,
		Data:     make(map[string]any),
	}
	require.NoError(t, repo.Create(ctx, notification))

	err := repo.Delete(ctx, notification.ID)
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, notification.ID)
	require.NoError(t, err)
	assert.Nil(t, retrieved)
}

func TestNotificationRepository_DeleteByUserID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewNotificationRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Create notifications
	for i := 0; i < 5; i++ {
		notification := &entity.Notification{
			UserID:   userID,
			Type:     entity.NotificationTypeMessage,
			Title:    "Test",
			Body:     "Test",
			Priority: entity.NotificationPriorityNormal,
			Read:     false,
			Data:     make(map[string]any),
		}
		require.NoError(t, repo.Create(ctx, notification))
	}

	err := repo.DeleteByUserID(ctx, userID)
	require.NoError(t, err)

	notifications, err := repo.GetByUserID(ctx, userID, 10, 0)
	require.NoError(t, err)
	assert.Len(t, notifications, 0)
}

func TestNotificationRepository_DeleteExpired(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewNotificationRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()
	pastTime := time.Now().Add(-1 * time.Hour)

	// Create expired notification
	expiredNotification := &entity.Notification{
		UserID:    userID,
		Type:      entity.NotificationTypeMessage,
		Title:     "Expired",
		Body:      "Test",
		Priority:  entity.NotificationPriorityNormal,
		Read:      false,
		Data:      make(map[string]any),
		ExpiresAt: &pastTime,
	}
	require.NoError(t, repo.Create(ctx, expiredNotification))

	// Create non-expired notification
	futureTime := time.Now().Add(1 * time.Hour)
	activeNotification := &entity.Notification{
		UserID:    userID,
		Type:      entity.NotificationTypeMessage,
		Title:     "Active",
		Body:      "Test",
		Priority:  entity.NotificationPriorityNormal,
		Read:      false,
		Data:      make(map[string]any),
		ExpiresAt: &futureTime,
	}
	require.NoError(t, repo.Create(ctx, activeNotification))

	// Delete expired
	deleted, err := repo.DeleteExpired(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(1), deleted)

	// Verify active still exists
	retrieved, err := repo.GetByID(ctx, activeNotification.ID)
	require.NoError(t, err)
	assert.NotNil(t, retrieved)
}

func TestNotificationRepository_DeleteOlderThan(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewNotificationRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Create notifications at specific times using a batch
	oldTime := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	recentTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	// Directly insert with specific CreatedAt times (bypassing Create's timestamp override)
	collection := db.Collection("notifications")

	oldNotif := &entity.Notification{
		ID:        primitive.NewObjectID(),
		UserID:    userID,
		Type:      entity.NotificationTypeMessage,
		Title:     "Old",
		Body:      "Test",
		Priority:  entity.NotificationPriorityNormal,
		Read:      true,
		Data:      make(map[string]any),
		CreatedAt: oldTime,
	}
	_, err := collection.InsertOne(ctx, oldNotif)
	require.NoError(t, err)

	newNotif := &entity.Notification{
		ID:        primitive.NewObjectID(),
		UserID:    userID,
		Type:      entity.NotificationTypeMessage,
		Title:     "New",
		Body:      "Test",
		Priority:  entity.NotificationPriorityNormal,
		Read:      false,
		Data:      make(map[string]any),
		CreatedAt: recentTime,
	}
	_, err = collection.InsertOne(ctx, newNotif)
	require.NoError(t, err)

	// Delete older than cutoff (between old and recent)
	cutoffTime := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	deleted, err := repo.DeleteOlderThan(ctx, userID, cutoffTime)
	require.NoError(t, err)
	assert.Equal(t, int64(1), deleted)

	// Verify new still exists
	notifications, err := repo.GetByUserID(ctx, userID, 10, 0)
	require.NoError(t, err)
	assert.Len(t, notifications, 1)
	assert.Equal(t, "New", notifications[0].Title)
}

// ==================== Complex Scenarios ====================

func TestNotification_ReadWorkflow(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewNotificationRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Create notifications
	for i := 0; i < 10; i++ {
		notification := &entity.Notification{
			UserID:   userID,
			Type:     entity.NotificationTypeMessage,
			Title:    "Message",
			Body:     "Test",
			Priority: entity.NotificationPriorityNormal,
			Read:     false,
			Data:     make(map[string]any),
		}
		require.NoError(t, repo.Create(ctx, notification))
	}

	// Check unread count
	unreadCount, err := repo.CountUnreadByUserID(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, int64(10), unreadCount)

	// User reads all notifications
	err = repo.MarkAllAsRead(ctx, userID)
	require.NoError(t, err)

	// Unread count should be 0
	unreadCount, err = repo.CountUnreadByUserID(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), unreadCount)
}

func TestNotification_PriorityFiltering(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewNotificationRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Create notifications with different priorities
	priorities := []entity.NotificationPriority{
		entity.NotificationPriorityLow,
		entity.NotificationPriorityNormal,
		entity.NotificationPriorityHigh,
		entity.NotificationPriorityUrgent,
	}

	for _, priority := range priorities {
		notification := &entity.Notification{
			UserID:   userID,
			Type:     entity.NotificationTypeSystem,
			Title:    string(priority),
			Body:     "Test",
			Priority: priority,
			Read:     false,
			Data:     make(map[string]any),
		}
		require.NoError(t, repo.Create(ctx, notification))
	}

	// Get all notifications
	notifications, err := repo.GetByUserID(ctx, userID, 10, 0)
	require.NoError(t, err)
	assert.Len(t, notifications, 4)

	// Verify priorities are preserved
	priorityMap := make(map[entity.NotificationPriority]bool)
	for _, notif := range notifications {
		priorityMap[notif.Priority] = true
	}
	assert.Len(t, priorityMap, 4)
}

func TestNotification_BulkCreateAndRead(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewNotificationRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Bulk create notifications
	notifications := make([]*entity.Notification, 0, 20)
	for i := 0; i < 20; i++ {
		notifications = append(notifications, &entity.Notification{
			UserID:   userID,
			Type:     entity.NotificationTypeFollow,
			Title:    "Bulk notification",
			Body:     "Test",
			Priority: entity.NotificationPriorityNormal,
			Read:     false,
			Data:     make(map[string]any),
		})
	}

	err := repo.CreateMany(ctx, notifications)
	require.NoError(t, err)

	// Verify count
	count, err := repo.CountUnreadByUserID(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, int64(20), count)

	// Mark all as read
	err = repo.MarkAllAsRead(ctx, userID)
	require.NoError(t, err)

	// Verify all read
	count, err = repo.CountUnreadByUserID(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), count)
}
