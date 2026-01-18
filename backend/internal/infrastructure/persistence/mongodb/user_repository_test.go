package mongodb

import (
	"context"
	"testing"
	"time"

	"github.com/lingualink/backend/internal/domain/entity"
	"github.com/lingualink/backend/tests/fixtures"
	"github.com/lingualink/backend/tests/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ==================== Create Operations ====================

func TestUserRepository_Create(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	user := fixtures.NewUserBuilder().
		WithEmail("test@example.com").
		WithUsername("testuser").
		Build()

	err := repo.Create(ctx, user)
	require.NoError(t, err)
	assert.NotEmpty(t, user.ID)
	assert.NotZero(t, user.CreatedAt)
	assert.NotZero(t, user.UpdatedAt)

	// Verify it was saved
	retrieved, err := repo.GetByID(ctx, user.ID)
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, user.Email, retrieved.Email)
	assert.Equal(t, user.Username, retrieved.Username)
}

// ==================== Read Operations ====================

func TestUserRepository_GetByID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	user := fixtures.NewUserBuilder().
		WithEmail("test@example.com").
		WithUsername("testuser").
		Build()
	require.NoError(t, repo.Create(ctx, user))

	retrieved, err := repo.GetByID(ctx, user.ID)
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, user.ID, retrieved.ID)
	assert.Equal(t, user.Email, retrieved.Email)
}

func TestUserRepository_GetByID_NotFound(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	retrieved, err := repo.GetByID(ctx, primitive.NewObjectID())
	require.NoError(t, err)
	assert.Nil(t, retrieved)
}

func TestUserRepository_GetByEmail(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	user := fixtures.NewUserBuilder().WithEmail("test@example.com").WithUsername("testuser").Build()
	require.NoError(t, repo.Create(ctx, user))

	retrieved, err := repo.GetByEmail(ctx, "test@example.com")
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, user.ID, retrieved.ID)
	assert.Equal(t, user.Email, retrieved.Email)
}

func TestUserRepository_GetByEmail_NotFound(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	retrieved, err := repo.GetByEmail(ctx, "nonexistent@example.com")
	require.NoError(t, err)
	assert.Nil(t, retrieved)
}

func TestUserRepository_GetByUsername(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	user := fixtures.NewUserBuilder().WithEmail("test@example.com").WithUsername("testuser").Build()
	require.NoError(t, repo.Create(ctx, user))

	retrieved, err := repo.GetByUsername(ctx, "testuser")
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, user.ID, retrieved.ID)
	assert.Equal(t, user.Username, retrieved.Username)
}

func TestUserRepository_GetByUsername_NotFound(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	retrieved, err := repo.GetByUsername(ctx, "nonexistent")
	require.NoError(t, err)
	assert.Nil(t, retrieved)
}

func TestUserRepository_GetByIDs(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	// Create multiple users
	user1 := fixtures.NewUserBuilder().WithEmail("user1@example.com").WithUsername("user1").Build()
	require.NoError(t, repo.Create(ctx, user1))
	user2 := fixtures.NewUserBuilder().WithEmail("user2@example.com").WithUsername("user2").Build()
	require.NoError(t, repo.Create(ctx, user2))
	user3 := fixtures.NewUserBuilder().WithEmail("user3@example.com").WithUsername("user3").Build()
	require.NoError(t, repo.Create(ctx, user3))

	// Get by multiple IDs
	users, err := repo.GetByIDs(ctx, []primitive.ObjectID{user1.ID, user2.ID, user3.ID})
	require.NoError(t, err)
	assert.Len(t, users, 3)
}

func TestUserRepository_GetByIDs_PartialMatch(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	user1 := fixtures.NewUserBuilder().WithEmail("user1@example.com").WithUsername("user1").Build()
	require.NoError(t, repo.Create(ctx, user1))
	nonExistentID := primitive.NewObjectID()

	users, err := repo.GetByIDs(ctx, []primitive.ObjectID{user1.ID, nonExistentID})
	require.NoError(t, err)
	assert.Len(t, users, 1) // Only user1 should be returned
	assert.Equal(t, user1.ID, users[0].ID)
}

// ==================== Update Operations ====================

func TestUserRepository_Update(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	user := fixtures.NewUserBuilder().WithEmail("test@example.com").WithUsername("testuser").Build()
	require.NoError(t, repo.Create(ctx, user))
	originalUpdatedAt := user.UpdatedAt

	// Wait a bit to ensure timestamp changes
	time.Sleep(10 * time.Millisecond)

	// Update user
	user.DisplayName = "Updated Name"
	user.Bio = "Updated bio"
	err := repo.Update(ctx, user)
	require.NoError(t, err)

	// Verify update
	retrieved, err := repo.GetByID(ctx, user.ID)
	require.NoError(t, err)
	assert.Equal(t, "Updated Name", retrieved.DisplayName)
	assert.Equal(t, "Updated bio", retrieved.Bio)
	assert.True(t, retrieved.UpdatedAt.After(originalUpdatedAt))
}

func TestUserRepository_UpdateLastActive(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	user := fixtures.NewUserBuilder().WithEmail("test@example.com").WithUsername("testuser").Build()
	require.NoError(t, repo.Create(ctx, user))
	originalLastActive := user.LastActive

	// Wait a bit to ensure timestamp changes
	time.Sleep(10 * time.Millisecond)

	err := repo.UpdateLastActive(ctx, user.ID)
	require.NoError(t, err)

	// Verify update
	retrieved, err := repo.GetByID(ctx, user.ID)
	require.NoError(t, err)
	assert.True(t, retrieved.LastActive.After(originalLastActive))
}

func TestUserRepository_UpdateProfileCompletion(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	user := fixtures.NewUserBuilder().WithEmail("test@example.com").WithUsername("testuser").Build()
	require.NoError(t, repo.Create(ctx, user))

	err := repo.UpdateProfileCompletion(ctx, user.ID, 75)
	require.NoError(t, err)

	// Verify update
	retrieved, err := repo.GetByID(ctx, user.ID)
	require.NoError(t, err)
	assert.Equal(t, 75, retrieved.ProfileCompletion)
}

func TestUserRepository_UpdatePrivacySettings(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	user := fixtures.NewUserBuilder().WithEmail("test@example.com").WithUsername("testuser").Build()
	require.NoError(t, repo.Create(ctx, user))

	privacySettings := entity.PrivacySettings{
		ProfileVisibility:      entity.VisibilityNobody,
		OnlineStatusVisibility: entity.VisibilityConnectionsOnly,
		LastSeenVisibility:     entity.VisibilityNobody,
		SendSeenReceipts:       false,
		SendTypingIndicator:    false,
	}

	err := repo.UpdatePrivacySettings(ctx, user.ID, privacySettings)
	require.NoError(t, err)

	// Verify update
	retrieved, err := repo.GetByID(ctx, user.ID)
	require.NoError(t, err)
	assert.Equal(t, entity.VisibilityNobody, retrieved.PrivacySettings.ProfileVisibility)
	assert.Equal(t, false, retrieved.PrivacySettings.SendSeenReceipts)
}

func TestUserRepository_UpdateNotificationPrefs(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	user := fixtures.NewUserBuilder().WithEmail("test@example.com").WithUsername("testuser").Build()
	require.NoError(t, repo.Create(ctx, user))

	notificationPrefs := entity.NotificationPrefs{
		EmailEnabled:   false,
		PushEnabled:    true,
		MessageSound:   true,
		MentionSound:   false,
		ConnectionReqs: true,
		GroupInvites:   false,
	}

	err := repo.UpdateNotificationPrefs(ctx, user.ID, notificationPrefs)
	require.NoError(t, err)

	// Verify update
	retrieved, err := repo.GetByID(ctx, user.ID)
	require.NoError(t, err)
	assert.Equal(t, false, retrieved.NotificationPrefs.EmailEnabled)
	assert.Equal(t, true, retrieved.NotificationPrefs.PushEnabled)
	assert.Equal(t, true, retrieved.NotificationPrefs.MessageSound)
}

func TestUserRepository_UpdateAccountStatus(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	user := fixtures.NewUserBuilder().WithEmail("test@example.com").WithUsername("testuser").Build()
	require.NoError(t, repo.Create(ctx, user))

	err := repo.UpdateAccountStatus(ctx, user.ID, entity.AccountStatusSuspended)
	require.NoError(t, err)

	// Verify update
	retrieved, err := repo.GetByID(ctx, user.ID)
	require.NoError(t, err)
	assert.Equal(t, entity.AccountStatusSuspended, retrieved.AccountStatus)
}

func TestUserRepository_UpdatePassword(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	user := fixtures.NewUserBuilder().WithEmail("test@example.com").WithUsername("testuser").Build()
	require.NoError(t, repo.Create(ctx, user))
	newPasswordHash := "$2a$10$newHashValue"

	err := repo.UpdatePassword(ctx, user.ID, newPasswordHash)
	require.NoError(t, err)

	// Verify update
	retrieved, err := repo.GetByID(ctx, user.ID)
	require.NoError(t, err)
	assert.Equal(t, newPasswordHash, retrieved.PasswordHash)
}

func TestUserRepository_VerifyEmail(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	// Create user with unverified email
	user := fixtures.NewUserBuilder().
		WithEmail("test@example.com").
		WithUsername("testuser").
		Build()
	user.EmailVerified = false
	require.NoError(t, repo.Create(ctx, user))

	// Verify email
	err := repo.VerifyEmail(ctx, user.ID)
	require.NoError(t, err)

	// Check verification
	retrieved, err := repo.GetByID(ctx, user.ID)
	require.NoError(t, err)
	assert.True(t, retrieved.EmailVerified)
}

// ==================== Delete Operations ====================

func TestUserRepository_Delete(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	user := fixtures.NewUserBuilder().WithEmail("test@example.com").WithUsername("testuser").Build()
	require.NoError(t, repo.Create(ctx, user))

	// Delete user
	err := repo.Delete(ctx, user.ID)
	require.NoError(t, err)

	// Verify deletion
	retrieved, err := repo.GetByID(ctx, user.ID)
	require.NoError(t, err)
	assert.Nil(t, retrieved)
}

func TestUserRepository_SoftDelete(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	user := fixtures.NewUserBuilder().WithEmail("test@example.com").WithUsername("testuser").Build()
	require.NoError(t, repo.Create(ctx, user))

	// Soft delete user
	err := repo.SoftDelete(ctx, user.ID)
	require.NoError(t, err)

	// Verify user still exists but is deactivated
	retrieved, err := repo.GetByID(ctx, user.ID)
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, entity.AccountStatusDeactivated, retrieved.AccountStatus)
}

// ==================== Existence Checks ====================

func TestUserRepository_ExistsByEmail(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	user := fixtures.NewUserBuilder().WithEmail("test@example.com").WithUsername("testuser").Build()
	require.NoError(t, repo.Create(ctx, user))

	// Check existing email
	exists, err := repo.ExistsByEmail(ctx, "test@example.com")
	require.NoError(t, err)
	assert.True(t, exists)

	// Check non-existing email
	exists, err = repo.ExistsByEmail(ctx, "nonexistent@example.com")
	require.NoError(t, err)
	assert.False(t, exists)
}

func TestUserRepository_ExistsByUsername(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	user := fixtures.NewUserBuilder().WithEmail("test@example.com").WithUsername("testuser").Build()
	require.NoError(t, repo.Create(ctx, user))

	// Check existing username
	exists, err := repo.ExistsByUsername(ctx, "testuser")
	require.NoError(t, err)
	assert.True(t, exists)

	// Check non-existing username
	exists, err = repo.ExistsByUsername(ctx, "nonexistent")
	require.NoError(t, err)
	assert.False(t, exists)
}

// ==================== Search Operations ====================

func TestUserRepository_Search(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	// Create test users
	user1 := fixtures.NewUserBuilder().
		WithEmail("alice@example.com").
		WithUsername("alice123").
		WithDisplayName("Alice Wonder").
		Build()
	require.NoError(t, repo.Create(ctx, user1))

	user2 := fixtures.NewUserBuilder().
		WithEmail("bob@example.com").
		WithUsername("bob456").
		WithDisplayName("Bob Builder").
		Build()
	require.NoError(t, repo.Create(ctx, user2))

	// Search by username
	users, total, err := repo.Search(ctx, "alice", 10, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, users, 1)
	assert.Equal(t, "alice123", users[0].Username)

	// Search by display name
	users, total, err = repo.Search(ctx, "Builder", 10, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, users, 1)
	assert.Equal(t, "bob456", users[0].Username)
}

func TestUserRepository_Search_Pagination(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	// Create multiple users
	for i := 1; i <= 5; i++ {
		user := fixtures.NewUserBuilder().
			WithEmail("user" + string(rune('0'+i)) + "@example.com").
			WithUsername("user" + string(rune('0'+i))).
			Build()
		require.NoError(t, repo.Create(ctx, user))
	}

	// First page
	users, total, err := repo.Search(ctx, "user", 2, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(5), total)
	assert.Len(t, users, 2)

	// Second page
	users, total, err = repo.Search(ctx, "user", 2, 2)
	require.NoError(t, err)
	assert.Equal(t, int64(5), total)
	assert.Len(t, users, 2)

	// Third page
	users, total, err = repo.Search(ctx, "user", 2, 4)
	require.NoError(t, err)
	assert.Equal(t, int64(5), total)
	assert.Len(t, users, 1)
}

func TestUserRepository_Search_ExcludeInactiveUsers(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	// Create active user
	activeUser := fixtures.NewUserBuilder().
		WithEmail("active@example.com").
		WithUsername("activeuser").
		Build()
	activeUser.AccountStatus = entity.AccountStatusActive
	require.NoError(t, repo.Create(ctx, activeUser))

	// Create inactive user
	inactiveUser := fixtures.NewUserBuilder().
		WithEmail("inactive@example.com").
		WithUsername("inactiveuser").
		Build()
	inactiveUser.AccountStatus = entity.AccountStatusDeactivated
	require.NoError(t, repo.Create(ctx, inactiveUser))

	// Search should only return active users
	users, total, err := repo.Search(ctx, "user", 10, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(1), total)
	assert.Len(t, users, 1)
	assert.Equal(t, "activeuser", users[0].Username)
}

func TestUserRepository_GetRecommendations(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	// Create current user
	currentUser := fixtures.NewUserBuilder().WithEmail("current@example.com").WithUsername("currentuser").Build()
	currentUser.EmailVerified = true
	require.NoError(t, repo.Create(ctx, currentUser))

	// Create other users
	for i := 1; i <= 5; i++ {
		user := fixtures.NewUserBuilder().
			WithEmail("user" + string(rune('0'+i)) + "@example.com").
			WithUsername("user" + string(rune('0'+i))).
			Build()
		user.EmailVerified = true
		user.AccountStatus = entity.AccountStatusActive
		require.NoError(t, repo.Create(ctx, user))
	}

	// Get recommendations
	recommendations, err := repo.GetRecommendations(ctx, currentUser.ID, 3)
	require.NoError(t, err)
	assert.Len(t, recommendations, 3)

	// Verify current user is not in recommendations
	for _, rec := range recommendations {
		assert.NotEqual(t, currentUser.ID, rec.ID)
	}
}

func TestUserRepository_GetRecommendations_ExcludeUnverified(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserRepository(db)
	ctx := context.Background()

	currentUser := fixtures.NewUserBuilder().WithEmail("current@example.com").WithUsername("currentuser").Build()
	currentUser.EmailVerified = true
	require.NoError(t, repo.Create(ctx, currentUser))

	// Create verified user
	verifiedUser := fixtures.NewUserBuilder().
		WithEmail("verified@example.com").
		WithUsername("verified").
		Build()
	verifiedUser.EmailVerified = true
	verifiedUser.AccountStatus = entity.AccountStatusActive
	require.NoError(t, repo.Create(ctx, verifiedUser))

	// Create unverified user
	unverifiedUser := fixtures.NewUserBuilder().
		WithEmail("unverified@example.com").
		WithUsername("unverified").
		Build()
	unverifiedUser.EmailVerified = false
	unverifiedUser.AccountStatus = entity.AccountStatusActive
	require.NoError(t, repo.Create(ctx, unverifiedUser))

	// Get recommendations - should only include verified users
	recommendations, err := repo.GetRecommendations(ctx, currentUser.ID, 10)
	require.NoError(t, err)
	assert.Len(t, recommendations, 1)
	assert.Equal(t, "verified", recommendations[0].Username)
}
