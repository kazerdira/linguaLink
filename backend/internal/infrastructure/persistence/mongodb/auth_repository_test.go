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

func TestAuthRepository_RefreshToken_Create(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewAuthRepository(db)
	ctx := context.Background()
	userID := primitive.NewObjectID()

	token := fixtures.CreateTestRefreshToken(userID, "device-123")

	err := repo.CreateRefreshToken(ctx, token)
	require.NoError(t, err)
	assert.NotEmpty(t, token.ID)

	// Verify it was saved
	retrieved, err := repo.GetRefreshToken(ctx, token.Token)
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, userID, retrieved.UserID)
	assert.Equal(t, "device-123", retrieved.DeviceID)
	assert.False(t, retrieved.IsRevoked)
}

func TestAuthRepository_RefreshToken_GetByUserID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewAuthRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Create multiple tokens for same user
	for i := 0; i < 3; i++ {
		token := fixtures.CreateTestRefreshToken(userID, "device-"+string(rune('1'+i)))
		require.NoError(t, repo.CreateRefreshToken(ctx, token))
	}

	// Create a revoked token
	revokedToken := fixtures.CreateTestRefreshToken(userID, "device-revoked")
	require.NoError(t, repo.CreateRefreshToken(ctx, revokedToken))
	require.NoError(t, repo.RevokeRefreshToken(ctx, revokedToken.ID))

	// Get all active tokens for user
	tokens, err := repo.GetRefreshTokensByUserID(ctx, userID)
	require.NoError(t, err)
	assert.Len(t, tokens, 3) // Should not include revoked token
}

func TestAuthRepository_RefreshToken_GetNotFound(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()
	repo := NewAuthRepository(db)
	ctx := context.Background()

	// Try to get non-existent token
	token, err := repo.GetRefreshToken(ctx, "non-existent-hash")
	require.NoError(t, err)
	assert.Nil(t, token)
}

func TestAuthRepository_RefreshToken_UpdateLastUsed(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()
	repo := NewAuthRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()
	token := fixtures.CreateTestRefreshToken(userID, "device-123")
	require.NoError(t, repo.CreateRefreshToken(ctx, token))

	originalLastUsed := token.LastUsedAt

	// Wait a bit to ensure timestamp changes
	time.Sleep(10 * time.Millisecond)

	// Update last used
	err := repo.UpdateRefreshTokenLastUsed(ctx, token.ID)
	require.NoError(t, err)

	// Retrieve and verify
	updated, err := repo.GetRefreshToken(ctx, token.Token)
	require.NoError(t, err)
	assert.True(t, updated.LastUsedAt.After(originalLastUsed))
}

func TestAuthRepository_RefreshToken_Revoke(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()
	repo := NewAuthRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()
	token := fixtures.CreateTestRefreshToken(userID, "device-123")
	require.NoError(t, repo.CreateRefreshToken(ctx, token))

	// Revoke token
	err := repo.RevokeRefreshToken(ctx, token.ID)
	require.NoError(t, err)

	// Verify it's revoked
	retrieved, err := repo.GetRefreshToken(ctx, token.Token)
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.True(t, retrieved.IsRevoked)
}

func TestAuthRepository_RefreshToken_RevokeAll(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()
	repo := NewAuthRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Create multiple tokens
	for i := 0; i < 3; i++ {
		token := fixtures.CreateTestRefreshToken(userID, "device-"+string(rune('1'+i)))
		require.NoError(t, repo.CreateRefreshToken(ctx, token))
	}

	// Revoke all tokens for user
	err := repo.RevokeAllRefreshTokens(ctx, userID)
	require.NoError(t, err)

	// Verify all are revoked
	tokens, err := repo.GetRefreshTokensByUserID(ctx, userID)
	require.NoError(t, err)
	assert.Len(t, tokens, 0) // All revoked, so none should be returned
}

func TestAuthRepository_RefreshToken_RevokeByDeviceID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()
	repo := NewAuthRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Create tokens for different devices
	token1 := fixtures.CreateTestRefreshToken(userID, "device-1")
	token2 := fixtures.CreateTestRefreshToken(userID, "device-2")
	require.NoError(t, repo.CreateRefreshToken(ctx, token1))
	require.NoError(t, repo.CreateRefreshToken(ctx, token2))

	// Revoke only device-1
	err := repo.RevokeRefreshTokenByDeviceID(ctx, userID, "device-1")
	require.NoError(t, err)

	// Verify device-1 is revoked, device-2 is not
	tokens, err := repo.GetRefreshTokensByUserID(ctx, userID)
	require.NoError(t, err)
	assert.Len(t, tokens, 1)
	assert.Equal(t, "device-2", tokens[0].DeviceID)
}

func TestAuthRepository_RefreshToken_DeleteExpired(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()
	repo := NewAuthRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Create expired token
	expiredToken := entity.NewRefreshToken(
		userID,
		"expired-token",
		"device-expired",
		"Test Device",
		"web",
		"127.0.0.1",
		"Mozilla",
		-1*time.Hour, // Expired 1 hour ago
	)
	require.NoError(t, repo.CreateRefreshToken(ctx, expiredToken))

	// Create valid token
	validToken := fixtures.CreateTestRefreshToken(userID, "device-valid")
	require.NoError(t, repo.CreateRefreshToken(ctx, validToken))

	// Delete expired tokens
	count, err := repo.DeleteExpiredRefreshTokens(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(1), count)

	// Verify valid token still exists
	tokens, err := repo.GetRefreshTokensByUserID(ctx, userID)
	require.NoError(t, err)
	assert.Len(t, tokens, 1)
	assert.Equal(t, "device-valid", tokens[0].DeviceID)
}

func TestAuthRepository_RefreshToken_CountActive(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()
	repo := NewAuthRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Create 3 active tokens
	for i := 0; i < 3; i++ {
		token := fixtures.CreateTestRefreshToken(userID, "device-"+string(rune('1'+i)))
		require.NoError(t, repo.CreateRefreshToken(ctx, token))
	}

	// Create 1 revoked token
	revokedToken := fixtures.CreateTestRefreshToken(userID, "device-revoked")
	require.NoError(t, repo.CreateRefreshToken(ctx, revokedToken))
	require.NoError(t, repo.RevokeRefreshToken(ctx, revokedToken.ID))

	// Create 1 expired token
	expiredToken := entity.NewRefreshToken(
		userID,
		"expired-token",
		"device-expired",
		"Test Device",
		"web",
		"127.0.0.1",
		"Mozilla",
		-1*time.Hour,
	)
	require.NoError(t, repo.CreateRefreshToken(ctx, expiredToken))

	// Count active tokens
	count, err := repo.CountActiveRefreshTokens(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, int64(3), count)
}

// Email Verification Tests
func TestAuthRepository_EmailVerification_Create(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()
	repo := NewAuthRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()
	verification := &entity.EmailVerification{
		UserID:    userID,
		Email:     "test@example.com",
		Code:      "123456",
		Attempts:  0,
		Verified:  false,
		ExpiresAt: time.Now().Add(10 * time.Minute),
		CreatedAt: time.Now(),
	}

	err := repo.CreateEmailVerification(ctx, verification)
	require.NoError(t, err)
	assert.NotEmpty(t, verification.ID)
}

func TestAuthRepository_EmailVerification_GetWithCode(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()
	repo := NewAuthRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()
	verification := &entity.EmailVerification{
		UserID:    userID,
		Email:     "test@example.com",
		Code:      "123456",
		Attempts:  0,
		Verified:  false,
		ExpiresAt: time.Now().Add(10 * time.Minute),
		CreatedAt: time.Now(),
	}
	require.NoError(t, repo.CreateEmailVerification(ctx, verification))

	// Get with correct code
	retrieved, err := repo.GetEmailVerification(ctx, userID, "123456")
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, "123456", retrieved.Code)

	// Get with wrong code
	notFound, err := repo.GetEmailVerification(ctx, userID, "wrong-code")
	require.NoError(t, err)
	assert.Nil(t, notFound)
}

func TestAuthRepository_EmailVerification_GetExpired(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()
	repo := NewAuthRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Create expired verification
	verification := &entity.EmailVerification{
		UserID:    userID,
		Email:     "test@example.com",
		Code:      "123456",
		Attempts:  0,
		Verified:  false,
		ExpiresAt: time.Now().Add(-1 * time.Hour), // Expired 1 hour ago
		CreatedAt: time.Now().Add(-2 * time.Hour),
	}
	require.NoError(t, repo.CreateEmailVerification(ctx, verification))

	// Try to get expired verification
	retrieved, err := repo.GetEmailVerification(ctx, userID, "123456")
	require.NoError(t, err)
	assert.Nil(t, retrieved) // Should not return expired verification
}

func TestAuthRepository_EmailVerification_GetActive(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()
	repo := NewAuthRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Create active verification
	verification := &entity.EmailVerification{
		UserID:    userID,
		Email:     "test@example.com",
		Code:      "123456",
		Attempts:  0,
		Verified:  false,
		ExpiresAt: time.Now().Add(10 * time.Minute),
		CreatedAt: time.Now(),
	}
	require.NoError(t, repo.CreateEmailVerification(ctx, verification))

	// Get active verification
	active, err := repo.GetActiveEmailVerification(ctx, userID)
	require.NoError(t, err)
	require.NotNil(t, active)
	assert.Equal(t, userID, active.UserID)
}

func TestAuthRepository_EmailVerification_IncrementAttempts(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()
	repo := NewAuthRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()
	verification := &entity.EmailVerification{
		UserID:    userID,
		Email:     "test@example.com",
		Code:      "123456",
		Attempts:  0,
		Verified:  false,
		ExpiresAt: time.Now().Add(10 * time.Minute),
		CreatedAt: time.Now(),
	}
	require.NoError(t, repo.CreateEmailVerification(ctx, verification))

	// Increment attempts multiple times
	for i := 1; i <= 3; i++ {
		err := repo.IncrementVerificationAttempts(ctx, verification.ID)
		require.NoError(t, err)

		// Verify count
		active, err := repo.GetActiveEmailVerification(ctx, userID)
		require.NoError(t, err)
		assert.Equal(t, i, active.Attempts)
	}
}

func TestAuthRepository_EmailVerification_MarkComplete(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()
	repo := NewAuthRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()
	verification := &entity.EmailVerification{
		UserID:    userID,
		Email:     "test@example.com",
		Code:      "123456",
		Attempts:  1,
		Verified:  false,
		ExpiresAt: time.Now().Add(10 * time.Minute),
		CreatedAt: time.Now(),
	}
	require.NoError(t, repo.CreateEmailVerification(ctx, verification))

	// Mark as complete
	err := repo.MarkVerificationComplete(ctx, verification.ID)
	require.NoError(t, err)

	// Try to get active verification (should return nil since it's verified)
	active, err := repo.GetActiveEmailVerification(ctx, userID)
	require.NoError(t, err)
	assert.Nil(t, active)
}

func TestAuthRepository_EmailVerification_Delete(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()
	repo := NewAuthRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Create multiple verifications
	for i := 0; i < 3; i++ {
		verification := &entity.EmailVerification{
			UserID:    userID,
			Email:     "test@example.com",
			Code:      "12345" + string(rune('0'+i)),
			Attempts:  0,
			Verified:  false,
			ExpiresAt: time.Now().Add(10 * time.Minute),
			CreatedAt: time.Now(),
		}
		require.NoError(t, repo.CreateEmailVerification(ctx, verification))
	}

	// Delete all for user
	err := repo.DeleteEmailVerifications(ctx, userID)
	require.NoError(t, err)

	// Verify none exist
	active, err := repo.GetActiveEmailVerification(ctx, userID)
	require.NoError(t, err)
	assert.Nil(t, active)
}

func TestAuthRepository_EmailVerification_DeleteExpired(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()
	repo := NewAuthRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Create expired verification
	expiredVerification := &entity.EmailVerification{
		UserID:    userID,
		Email:     "test@example.com",
		Code:      "expired",
		Attempts:  0,
		Verified:  false,
		ExpiresAt: time.Now().Add(-1 * time.Hour),
		CreatedAt: time.Now().Add(-2 * time.Hour),
	}
	require.NoError(t, repo.CreateEmailVerification(ctx, expiredVerification))

	// Create valid verification
	validVerification := &entity.EmailVerification{
		UserID:    userID,
		Email:     "test@example.com",
		Code:      "valid",
		Attempts:  0,
		Verified:  false,
		ExpiresAt: time.Now().Add(10 * time.Minute),
		CreatedAt: time.Now(),
	}
	require.NoError(t, repo.CreateEmailVerification(ctx, validVerification))

	// Delete expired
	count, err := repo.DeleteExpiredEmailVerifications(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(1), count)

	// Verify valid still exists
	active, err := repo.GetActiveEmailVerification(ctx, userID)
	require.NoError(t, err)
	require.NotNil(t, active)
	assert.Equal(t, "valid", active.Code)
}

// Password Reset Tests
func TestAuthRepository_PasswordReset_Create(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()
	repo := NewAuthRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()
	reset := &entity.PasswordReset{
		UserID:    userID,
		Token:     "hashed-reset-token",
		Used:      false,
		ExpiresAt: time.Now().Add(1 * time.Hour),
		CreatedAt: time.Now(),
	}

	err := repo.CreatePasswordReset(ctx, reset)
	require.NoError(t, err)
	assert.NotEmpty(t, reset.ID)
}

func TestAuthRepository_PasswordReset_Get(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()
	repo := NewAuthRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()
	reset := &entity.PasswordReset{
		UserID:    userID,
		Token:     "hashed-reset-token",
		Used:      false,
		ExpiresAt: time.Now().Add(1 * time.Hour),
		CreatedAt: time.Now(),
	}
	require.NoError(t, repo.CreatePasswordReset(ctx, reset))

	// Get with token
	retrieved, err := repo.GetPasswordReset(ctx, "hashed-reset-token")
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, userID, retrieved.UserID)

	// Get with wrong token
	notFound, err := repo.GetPasswordReset(ctx, "wrong-token")
	require.NoError(t, err)
	assert.Nil(t, notFound)
}

func TestAuthRepository_PasswordReset_GetActive(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()
	repo := NewAuthRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()
	reset := &entity.PasswordReset{
		UserID:    userID,
		Token:     "hashed-reset-token",
		Used:      false,
		ExpiresAt: time.Now().Add(1 * time.Hour),
		CreatedAt: time.Now(),
	}
	require.NoError(t, repo.CreatePasswordReset(ctx, reset))

	// Get active reset
	active, err := repo.GetActivePasswordReset(ctx, userID)
	require.NoError(t, err)
	require.NotNil(t, active)
	assert.Equal(t, userID, active.UserID)
	assert.False(t, active.Used)
}

func TestAuthRepository_PasswordReset_MarkUsed(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()
	repo := NewAuthRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()
	reset := &entity.PasswordReset{
		UserID:    userID,
		Token:     "hashed-reset-token",
		Used:      false,
		ExpiresAt: time.Now().Add(1 * time.Hour),
		CreatedAt: time.Now(),
	}
	require.NoError(t, repo.CreatePasswordReset(ctx, reset))

	// Mark as used
	err := repo.MarkPasswordResetUsed(ctx, reset.ID)
	require.NoError(t, err)

	// Try to get active (should return nil since it's used)
	active, err := repo.GetActivePasswordReset(ctx, userID)
	require.NoError(t, err)
	assert.Nil(t, active)
}

// Login Attempt Tests
func TestAuthRepository_LoginAttempt_Create(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()
	repo := NewAuthRepository(db)
	ctx := context.Background()

	attempt := &entity.LoginAttempt{
		Email:     "test@example.com",
		IPAddress: "192.168.1.1",
		Success:   false,
		CreatedAt: time.Now(),
	}

	err := repo.CreateLoginAttempt(ctx, attempt)
	require.NoError(t, err)
	assert.NotEmpty(t, attempt.ID)
}

func TestAuthRepository_LoginAttempt_CountFailed(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()
	repo := NewAuthRepository(db)
	ctx := context.Background()

	email := "test@example.com"

	// Create 3 failed attempts
	for i := 0; i < 3; i++ {
		attempt := &entity.LoginAttempt{
			Email:     email,
			IPAddress: "192.168.1.1",
			Success:   false,
			CreatedAt: time.Now(),
		}
		require.NoError(t, repo.CreateLoginAttempt(ctx, attempt))
	}

	// Create 1 successful attempt
	successAttempt := &entity.LoginAttempt{
		Email:     email,
		IPAddress: "192.168.1.1",
		Success:   true,
		CreatedAt: time.Now(),
	}
	require.NoError(t, repo.CreateLoginAttempt(ctx, successAttempt))

	// Count failed attempts in last hour
	count, err := repo.CountFailedLoginAttempts(ctx, email, time.Now().Add(-1*time.Hour))
	require.NoError(t, err)
	assert.Equal(t, int64(3), count)
}

func TestAuthRepository_LoginAttempt_CountByIP(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()
	repo := NewAuthRepository(db)
	ctx := context.Background()

	ip := "192.168.1.1"

	// Create failed attempts from different emails but same IP
	for i := 0; i < 5; i++ {
		attempt := &entity.LoginAttempt{
			Email:     "test" + string(rune('0'+i)) + "@example.com",
			IPAddress: ip,
			Success:   false,
			CreatedAt: time.Now(),
		}
		require.NoError(t, repo.CreateLoginAttempt(ctx, attempt))
	}

	// Count failed attempts from IP
	count, err := repo.CountFailedLoginAttemptsByIP(ctx, ip, time.Now().Add(-1*time.Hour))
	require.NoError(t, err)
	assert.Equal(t, int64(5), count)
}

func TestAuthRepository_LoginAttempt_DeleteOld(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()
	repo := NewAuthRepository(db)
	ctx := context.Background()

	// Create old attempt
	oldAttempt := &entity.LoginAttempt{
		Email:     "test@example.com",
		IPAddress: "192.168.1.1",
		Success:   false,
		CreatedAt: time.Now().Add(-48 * time.Hour), // 2 days ago
	}
	require.NoError(t, repo.CreateLoginAttempt(ctx, oldAttempt))

	// Create recent attempt
	recentAttempt := &entity.LoginAttempt{
		Email:     "test@example.com",
		IPAddress: "192.168.1.1",
		Success:   false,
		CreatedAt: time.Now(),
	}
	require.NoError(t, repo.CreateLoginAttempt(ctx, recentAttempt))

	// Delete attempts older than 24 hours
	count, err := repo.DeleteOldLoginAttempts(ctx, time.Now().Add(-24*time.Hour))
	require.NoError(t, err)
	assert.Equal(t, int64(1), count)
}
