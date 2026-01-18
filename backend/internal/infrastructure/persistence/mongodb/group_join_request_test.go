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

// ==================== GroupJoinRequest Repository Tests ====================

func TestGroupJoinRequestRepository_Create(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupJoinRequestRepository(db)
	ctx := context.Background()

	request := &entity.GroupJoinRequest{
		GroupID:   primitive.NewObjectID(),
		UserID:    primitive.NewObjectID(),
		Message:   "I'd love to join this group!",
		Status:    entity.JoinRequestStatusPending,
		CreatedAt: time.Now(),
	}

	err := repo.Create(ctx, request)
	require.NoError(t, err)
	assert.NotEmpty(t, request.ID)
}

func TestGroupJoinRequestRepository_GetByID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupJoinRequestRepository(db)
	ctx := context.Background()

	request := &entity.GroupJoinRequest{
		GroupID:   primitive.NewObjectID(),
		UserID:    primitive.NewObjectID(),
		Message:   "Test request",
		Status:    entity.JoinRequestStatusPending,
		CreatedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, request))

	retrieved, err := repo.GetByID(ctx, request.ID)
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, request.ID, retrieved.ID)
	assert.Equal(t, "Test request", retrieved.Message)
}

func TestGroupJoinRequestRepository_GetPendingByGroupID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupJoinRequestRepository(db)
	ctx := context.Background()

	groupID := primitive.NewObjectID()

	// Create pending requests
	for i := 0; i < 3; i++ {
		request := &entity.GroupJoinRequest{
			GroupID:   groupID,
			UserID:    primitive.NewObjectID(),
			Message:   "Pending request",
			Status:    entity.JoinRequestStatusPending,
			CreatedAt: time.Now(),
		}
		require.NoError(t, repo.Create(ctx, request))
	}

	// Create approved request (should not be returned)
	approvedRequest := &entity.GroupJoinRequest{
		GroupID:   groupID,
		UserID:    primitive.NewObjectID(),
		Message:   "Approved",
		Status:    entity.JoinRequestStatusApproved,
		CreatedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, approvedRequest))

	// Get pending requests
	pending, err := repo.GetPendingByGroupID(ctx, groupID, 10, 0)
	require.NoError(t, err)
	assert.Len(t, pending, 3)

	for _, req := range pending {
		assert.Equal(t, entity.JoinRequestStatusPending, req.Status)
	}
}

func TestGroupJoinRequestRepository_GetByGroupAndUser(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupJoinRequestRepository(db)
	ctx := context.Background()

	groupID := primitive.NewObjectID()
	userID := primitive.NewObjectID()

	request := &entity.GroupJoinRequest{
		GroupID:   groupID,
		UserID:    userID,
		Message:   "My request",
		Status:    entity.JoinRequestStatusPending,
		CreatedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, request))

	retrieved, err := repo.GetByGroupAndUser(ctx, groupID, userID)
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, request.ID, retrieved.ID)
	assert.Equal(t, userID, retrieved.UserID)
}

func TestGroupJoinRequestRepository_UpdateStatus(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupJoinRequestRepository(db)
	ctx := context.Background()

	adminID := primitive.NewObjectID()
	request := &entity.GroupJoinRequest{
		GroupID:   primitive.NewObjectID(),
		UserID:    primitive.NewObjectID(),
		Message:   "Please approve",
		Status:    entity.JoinRequestStatusPending,
		CreatedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, request))

	// Approve request
	err := repo.UpdateStatus(ctx, request.ID, entity.JoinRequestStatusApproved, adminID)
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, request.ID)
	require.NoError(t, err)
	assert.Equal(t, entity.JoinRequestStatusApproved, retrieved.Status)
	require.NotNil(t, retrieved.ReviewedBy)
	assert.Equal(t, adminID, *retrieved.ReviewedBy)
	assert.NotNil(t, retrieved.ReviewedAt)
}

func TestGroupJoinRequestRepository_RejectRequest(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupJoinRequestRepository(db)
	ctx := context.Background()

	adminID := primitive.NewObjectID()
	request := &entity.GroupJoinRequest{
		GroupID:   primitive.NewObjectID(),
		UserID:    primitive.NewObjectID(),
		Message:   "Request to join",
		Status:    entity.JoinRequestStatusPending,
		CreatedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, request))

	// Reject request
	err := repo.UpdateStatus(ctx, request.ID, entity.JoinRequestStatusRejected, adminID)
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, request.ID)
	require.NoError(t, err)
	assert.Equal(t, entity.JoinRequestStatusRejected, retrieved.Status)
	require.NotNil(t, retrieved.ReviewedBy)
	assert.Equal(t, adminID, *retrieved.ReviewedBy)
}

func TestGroupJoinRequestRepository_CountPendingByGroupID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupJoinRequestRepository(db)
	ctx := context.Background()

	groupID := primitive.NewObjectID()

	// Create 5 pending requests
	for i := 0; i < 5; i++ {
		request := &entity.GroupJoinRequest{
			GroupID:   groupID,
			UserID:    primitive.NewObjectID(),
			Message:   "Pending",
			Status:    entity.JoinRequestStatusPending,
			CreatedAt: time.Now(),
		}
		require.NoError(t, repo.Create(ctx, request))
	}

	// Create 2 approved (should not count)
	for i := 0; i < 2; i++ {
		request := &entity.GroupJoinRequest{
			GroupID:   groupID,
			UserID:    primitive.NewObjectID(),
			Message:   "Approved",
			Status:    entity.JoinRequestStatusApproved,
			CreatedAt: time.Now(),
		}
		require.NoError(t, repo.Create(ctx, request))
	}

	count, err := repo.CountPendingByGroupID(ctx, groupID)
	require.NoError(t, err)
	assert.Equal(t, int64(5), count)
}

func TestGroupJoinRequestRepository_Delete(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupJoinRequestRepository(db)
	ctx := context.Background()

	request := &entity.GroupJoinRequest{
		GroupID:   primitive.NewObjectID(),
		UserID:    primitive.NewObjectID(),
		Message:   "To delete",
		Status:    entity.JoinRequestStatusPending,
		CreatedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, request))

	err := repo.Delete(ctx, request.ID)
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, request.ID)
	require.NoError(t, err)
	assert.Nil(t, retrieved)
}

// ==================== Complex Scenarios ====================

func TestGroupJoinRequest_ApprovalWorkflow(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupJoinRequestRepository(db)
	ctx := context.Background()

	groupID := primitive.NewObjectID()
	userID := primitive.NewObjectID()
	adminID := primitive.NewObjectID()

	// User submits request
	request := &entity.GroupJoinRequest{
		GroupID:   groupID,
		UserID:    userID,
		Message:   "I want to join to improve my English!",
		Status:    entity.JoinRequestStatusPending,
		CreatedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, request))

	// Check pending count
	pendingCount, err := repo.CountPendingByGroupID(ctx, groupID)
	require.NoError(t, err)
	assert.Equal(t, int64(1), pendingCount)

	// Admin reviews and approves
	err = repo.UpdateStatus(ctx, request.ID, entity.JoinRequestStatusApproved, adminID)
	require.NoError(t, err)

	// Pending count should decrease
	pendingCount, err = repo.CountPendingByGroupID(ctx, groupID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), pendingCount)

	// Request should be marked approved
	retrieved, err := repo.GetByID(ctx, request.ID)
	require.NoError(t, err)
	assert.Equal(t, entity.JoinRequestStatusApproved, retrieved.Status)
	assert.NotNil(t, retrieved.ReviewedAt)
}

func TestGroupJoinRequest_DuplicateRequestPrevention(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupJoinRequestRepository(db)
	ctx := context.Background()

	groupID := primitive.NewObjectID()
	userID := primitive.NewObjectID()

	// First request
	request1 := &entity.GroupJoinRequest{
		GroupID:   groupID,
		UserID:    userID,
		Message:   "First request",
		Status:    entity.JoinRequestStatusPending,
		CreatedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, request1))

	// Check if user already has pending request
	existingRequest, err := repo.GetByGroupAndUser(ctx, groupID, userID)
	require.NoError(t, err)
	require.NotNil(t, existingRequest)

	// Business logic should prevent duplicate pending requests
	assert.Equal(t, entity.JoinRequestStatusPending, existingRequest.Status)
}

func TestGroupJoinRequest_BulkApproval(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupJoinRequestRepository(db)
	ctx := context.Background()

	groupID := primitive.NewObjectID()
	adminID := primitive.NewObjectID()

	// Create multiple pending requests
	requests := make([]*entity.GroupJoinRequest, 0, 5)
	for i := 0; i < 5; i++ {
		request := &entity.GroupJoinRequest{
			GroupID:   groupID,
			UserID:    primitive.NewObjectID(),
			Message:   "Bulk request",
			Status:    entity.JoinRequestStatusPending,
			CreatedAt: time.Now(),
		}
		require.NoError(t, repo.Create(ctx, request))
		requests = append(requests, request)
	}

	// Admin approves all
	for _, req := range requests {
		err := repo.UpdateStatus(ctx, req.ID, entity.JoinRequestStatusApproved, adminID)
		require.NoError(t, err)
	}

	// Verify all approved
	pending, err := repo.GetPendingByGroupID(ctx, groupID, 10, 0)
	require.NoError(t, err)
	assert.Len(t, pending, 0)

	// Verify count
	count, err := repo.CountPendingByGroupID(ctx, groupID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), count)
}
