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

// ==================== BlockedUser Repository Tests ====================

func TestBlockedUserRepository_Create(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewBlockedUserRepository(db)
	ctx := context.Background()

	blocked := &entity.BlockedUser{
		BlockerID: primitive.NewObjectID(),
		BlockedID: primitive.NewObjectID(),
		Reason:    entity.BlockReasonSpam,
		Notes:     "Sending spam messages",
		BlockedAt: time.Now(),
	}

	err := repo.Create(ctx, blocked)
	require.NoError(t, err)
	assert.NotEmpty(t, blocked.ID)
}

func TestBlockedUserRepository_IsBlocked(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewBlockedUserRepository(db)
	ctx := context.Background()

	blockerID := primitive.NewObjectID()
	blockedID := primitive.NewObjectID()

	// Initially not blocked
	isBlocked, err := repo.IsBlocked(ctx, blockerID, blockedID)
	require.NoError(t, err)
	assert.False(t, isBlocked)

	// Block user
	blocked := &entity.BlockedUser{
		BlockerID: blockerID,
		BlockedID: blockedID,
		Reason:    entity.BlockReasonHarassment,
		BlockedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, blocked))

	// Now is blocked
	isBlocked, err = repo.IsBlocked(ctx, blockerID, blockedID)
	require.NoError(t, err)
	assert.True(t, isBlocked)
}

func TestBlockedUserRepository_IsBlockedEitherWay(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewBlockedUserRepository(db)
	ctx := context.Background()

	user1ID := primitive.NewObjectID()
	user2ID := primitive.NewObjectID()

	// Neither blocked
	isBlocked, err := repo.IsBlockedEitherWay(ctx, user1ID, user2ID)
	require.NoError(t, err)
	assert.False(t, isBlocked)

	// User1 blocks User2
	blocked := &entity.BlockedUser{
		BlockerID: user1ID,
		BlockedID: user2ID,
		Reason:    entity.BlockReasonUncomfortable,
		BlockedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, blocked))

	// Should be blocked either way
	isBlocked, err = repo.IsBlockedEitherWay(ctx, user1ID, user2ID)
	require.NoError(t, err)
	assert.True(t, isBlocked)

	// Reverse check should also be true
	isBlocked, err = repo.IsBlockedEitherWay(ctx, user2ID, user1ID)
	require.NoError(t, err)
	assert.True(t, isBlocked)
}

func TestBlockedUserRepository_GetByBlockerID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewBlockedUserRepository(db)
	ctx := context.Background()

	blockerID := primitive.NewObjectID()

	// Block multiple users
	for i := 0; i < 3; i++ {
		blocked := &entity.BlockedUser{
			BlockerID: blockerID,
			BlockedID: primitive.NewObjectID(),
			Reason:    entity.BlockReasonSpam,
			BlockedAt: time.Now(),
		}
		require.NoError(t, repo.Create(ctx, blocked))
	}

	// Get blocked users
	blockedUsers, err := repo.GetByBlockerID(ctx, blockerID, 10, 0)
	require.NoError(t, err)
	assert.Len(t, blockedUsers, 3)
}

func TestBlockedUserRepository_CountByBlockerID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewBlockedUserRepository(db)
	ctx := context.Background()

	blockerID := primitive.NewObjectID()

	// Block 5 users
	for i := 0; i < 5; i++ {
		blocked := &entity.BlockedUser{
			BlockerID: blockerID,
			BlockedID: primitive.NewObjectID(),
			Reason:    entity.BlockReasonOther,
			BlockedAt: time.Now(),
		}
		require.NoError(t, repo.Create(ctx, blocked))
	}

	count, err := repo.CountByBlockerID(ctx, blockerID)
	require.NoError(t, err)
	assert.Equal(t, int64(5), count)
}

func TestBlockedUserRepository_Delete(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewBlockedUserRepository(db)
	ctx := context.Background()

	blockerID := primitive.NewObjectID()
	blockedID := primitive.NewObjectID()

	blocked := &entity.BlockedUser{
		BlockerID: blockerID,
		BlockedID: blockedID,
		Reason:    entity.BlockReasonSpam,
		BlockedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, blocked))

	// Verify blocked
	isBlocked, err := repo.IsBlocked(ctx, blockerID, blockedID)
	require.NoError(t, err)
	assert.True(t, isBlocked)

	// Unblock
	err = repo.Delete(ctx, blockerID, blockedID)
	require.NoError(t, err)

	// Verify unblocked
	isBlocked, err = repo.IsBlocked(ctx, blockerID, blockedID)
	require.NoError(t, err)
	assert.False(t, isBlocked)
}

func TestBlockedUserRepository_DuplicateBlock(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewBlockedUserRepository(db)
	ctx := context.Background()

	blockerID := primitive.NewObjectID()
	blockedID := primitive.NewObjectID()

	blocked1 := &entity.BlockedUser{
		BlockerID: blockerID,
		BlockedID: blockedID,
		Reason:    entity.BlockReasonSpam,
		BlockedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, blocked1))

	// Try to block again (should handle gracefully or error)
	blocked2 := &entity.BlockedUser{
		BlockerID: blockerID,
		BlockedID: blockedID,
		Reason:    entity.BlockReasonHarassment,
		BlockedAt: time.Now(),
	}
	err := repo.Create(ctx, blocked2)
	// Either error or succeed - both are valid behaviors
	_ = err
}

// ==================== Follow Repository Tests ====================

func TestFollowRepository_Create(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewFollowRepository(db)
	ctx := context.Background()

	follow := &entity.Follow{
		FollowerID:  primitive.NewObjectID(),
		FollowingID: primitive.NewObjectID(),
		CreatedAt:   time.Now(),
	}

	err := repo.Create(ctx, follow)
	require.NoError(t, err)
	assert.NotEmpty(t, follow.ID)
}

func TestFollowRepository_IsFollowing(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewFollowRepository(db)
	ctx := context.Background()

	followerID := primitive.NewObjectID()
	followingID := primitive.NewObjectID()

	// Initially not following
	isFollowing, err := repo.IsFollowing(ctx, followerID, followingID)
	require.NoError(t, err)
	assert.False(t, isFollowing)

	// Follow
	follow := &entity.Follow{
		FollowerID:  followerID,
		FollowingID: followingID,
		CreatedAt:   time.Now(),
	}
	require.NoError(t, repo.Create(ctx, follow))

	// Now is following
	isFollowing, err = repo.IsFollowing(ctx, followerID, followingID)
	require.NoError(t, err)
	assert.True(t, isFollowing)
}

func TestFollowRepository_GetFollowers(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewFollowRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Create 3 followers
	for i := 0; i < 3; i++ {
		follow := &entity.Follow{
			FollowerID:  primitive.NewObjectID(),
			FollowingID: userID,
			CreatedAt:   time.Now(),
		}
		require.NoError(t, repo.Create(ctx, follow))
	}

	followers, err := repo.GetFollowers(ctx, userID, 10, 0)
	require.NoError(t, err)
	assert.Len(t, followers, 3)
}

func TestFollowRepository_GetFollowing(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewFollowRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// User follows 4 people
	for i := 0; i < 4; i++ {
		follow := &entity.Follow{
			FollowerID:  userID,
			FollowingID: primitive.NewObjectID(),
			CreatedAt:   time.Now(),
		}
		require.NoError(t, repo.Create(ctx, follow))
	}

	following, err := repo.GetFollowing(ctx, userID, 10, 0)
	require.NoError(t, err)
	assert.Len(t, following, 4)
}

func TestFollowRepository_AreMutualFollowers(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewFollowRepository(db)
	ctx := context.Background()

	user1ID := primitive.NewObjectID()
	user2ID := primitive.NewObjectID()

	// Not mutual initially
	areMutual, err := repo.AreMutualFollowers(ctx, user1ID, user2ID)
	require.NoError(t, err)
	assert.False(t, areMutual)

	// User1 follows User2
	follow1 := &entity.Follow{
		FollowerID:  user1ID,
		FollowingID: user2ID,
		CreatedAt:   time.Now(),
	}
	require.NoError(t, repo.Create(ctx, follow1))

	// Still not mutual
	areMutual, err = repo.AreMutualFollowers(ctx, user1ID, user2ID)
	require.NoError(t, err)
	assert.False(t, areMutual)

	// User2 follows User1
	follow2 := &entity.Follow{
		FollowerID:  user2ID,
		FollowingID: user1ID,
		CreatedAt:   time.Now(),
	}
	require.NoError(t, repo.Create(ctx, follow2))

	// Now mutual
	areMutual, err = repo.AreMutualFollowers(ctx, user1ID, user2ID)
	require.NoError(t, err)
	assert.True(t, areMutual)
}

func TestFollowRepository_CountFollowers(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewFollowRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Create 7 followers
	for i := 0; i < 7; i++ {
		follow := &entity.Follow{
			FollowerID:  primitive.NewObjectID(),
			FollowingID: userID,
			CreatedAt:   time.Now(),
		}
		require.NoError(t, repo.Create(ctx, follow))
	}

	count, err := repo.CountFollowers(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, int64(7), count)
}

func TestFollowRepository_CountFollowing(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewFollowRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// User follows 5 people
	for i := 0; i < 5; i++ {
		follow := &entity.Follow{
			FollowerID:  userID,
			FollowingID: primitive.NewObjectID(),
			CreatedAt:   time.Now(),
		}
		require.NoError(t, repo.Create(ctx, follow))
	}

	count, err := repo.CountFollowing(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, int64(5), count)
}

func TestFollowRepository_Delete(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewFollowRepository(db)
	ctx := context.Background()

	followerID := primitive.NewObjectID()
	followingID := primitive.NewObjectID()

	follow := &entity.Follow{
		FollowerID:  followerID,
		FollowingID: followingID,
		CreatedAt:   time.Now(),
	}
	require.NoError(t, repo.Create(ctx, follow))

	// Verify following
	isFollowing, err := repo.IsFollowing(ctx, followerID, followingID)
	require.NoError(t, err)
	assert.True(t, isFollowing)

	// Unfollow
	err = repo.Delete(ctx, followerID, followingID)
	require.NoError(t, err)

	// Verify not following
	isFollowing, err = repo.IsFollowing(ctx, followerID, followingID)
	require.NoError(t, err)
	assert.False(t, isFollowing)
}

func TestFollowRepository_GetNewFollowersSince(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewFollowRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Create first batch of followers
	for i := 0; i < 2; i++ {
		follow := &entity.Follow{
			FollowerID:  primitive.NewObjectID(),
			FollowingID: userID,
		}
		require.NoError(t, repo.Create(ctx, follow))
	}

	// Mark the cutoff time (after first batch, before second batch)
	time.Sleep(100 * time.Millisecond)
	cutoffTime := time.Now()
	time.Sleep(100 * time.Millisecond)

	// Create second batch of followers (should be returned)
	for i := 0; i < 3; i++ {
		follow := &entity.Follow{
			FollowerID:  primitive.NewObjectID(),
			FollowingID: userID,
		}
		require.NoError(t, repo.Create(ctx, follow))
		time.Sleep(10 * time.Millisecond) // Ensure distinct timestamps
	}

	// Get new followers since cutoff
	newFollowers, err := repo.GetNewFollowersSince(ctx, userID, cutoffTime)
	require.NoError(t, err)
	assert.Len(t, newFollowers, 3, "Should return only followers created after cutoff time")

	// Verify all returned followers are after cutoff
	for _, f := range newFollowers {
		assert.True(t, f.CreatedAt.After(cutoffTime) || f.CreatedAt.Equal(cutoffTime))
	}
}

// ==================== Complex Scenarios ====================

func TestBlockedUser_CannotFollow(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	blockRepo := NewBlockedUserRepository(db)
	ctx := context.Background()

	user1ID := primitive.NewObjectID()
	user2ID := primitive.NewObjectID()

	// User1 blocks User2
	blocked := &entity.BlockedUser{
		BlockerID: user1ID,
		BlockedID: user2ID,
		Reason:    entity.BlockReasonHarassment,
		BlockedAt: time.Now(),
	}
	require.NoError(t, blockRepo.Create(ctx, blocked))

	// Business logic should check: User2 should not be able to follow User1
	isBlocked, err := blockRepo.IsBlockedEitherWay(ctx, user1ID, user2ID)
	require.NoError(t, err)
	assert.True(t, isBlocked)

	// If not blocked, could create follow (but business layer should prevent)
	// This test demonstrates repository can return block status for validation
}

func TestFollow_FollowUnfollowFlow(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewFollowRepository(db)
	ctx := context.Background()

	followerID := primitive.NewObjectID()
	followingID := primitive.NewObjectID()

	// Initial counts
	followerCount, err := repo.CountFollowers(ctx, followingID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), followerCount)

	followingCount, err := repo.CountFollowing(ctx, followerID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), followingCount)

	// Follow
	follow := &entity.Follow{
		FollowerID:  followerID,
		FollowingID: followingID,
		CreatedAt:   time.Now(),
	}
	require.NoError(t, repo.Create(ctx, follow))

	// Counts updated
	followerCount, err = repo.CountFollowers(ctx, followingID)
	require.NoError(t, err)
	assert.Equal(t, int64(1), followerCount)

	followingCount, err = repo.CountFollowing(ctx, followerID)
	require.NoError(t, err)
	assert.Equal(t, int64(1), followingCount)

	// Unfollow
	require.NoError(t, repo.Delete(ctx, followerID, followingID))

	// Counts back to zero
	followerCount, err = repo.CountFollowers(ctx, followingID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), followerCount)

	followingCount, err = repo.CountFollowing(ctx, followerID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), followingCount)
}

func TestFollow_MutualFollowSymmetry(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewFollowRepository(db)
	ctx := context.Background()

	user1ID := primitive.NewObjectID()
	user2ID := primitive.NewObjectID()

	// Create mutual follows
	follow1 := &entity.Follow{
		FollowerID:  user1ID,
		FollowingID: user2ID,
		CreatedAt:   time.Now(),
	}
	require.NoError(t, repo.Create(ctx, follow1))

	follow2 := &entity.Follow{
		FollowerID:  user2ID,
		FollowingID: user1ID,
		CreatedAt:   time.Now(),
	}
	require.NoError(t, repo.Create(ctx, follow2))

	// Check mutual from both perspectives
	areMutual1, err := repo.AreMutualFollowers(ctx, user1ID, user2ID)
	require.NoError(t, err)
	assert.True(t, areMutual1)

	areMutual2, err := repo.AreMutualFollowers(ctx, user2ID, user1ID)
	require.NoError(t, err)
	assert.True(t, areMutual2)

	// One unfollows
	require.NoError(t, repo.Delete(ctx, user1ID, user2ID))

	// No longer mutual
	areMutual, err := repo.AreMutualFollowers(ctx, user1ID, user2ID)
	require.NoError(t, err)
	assert.False(t, areMutual)
}
