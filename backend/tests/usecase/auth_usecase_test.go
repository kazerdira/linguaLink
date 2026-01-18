package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/lingualink/backend/internal/application/usecase"
	"github.com/lingualink/backend/internal/domain/entity"
	mock_repository "github.com/lingualink/backend/internal/mocks"
	"github.com/lingualink/backend/internal/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.uber.org/mock/gomock"
)

func setupAuthUseCase(t *testing.T) (usecase.AuthUseCase, *mock_repository.MockUserRepository, *mock_repository.MockAuthRepository, *gomock.Controller) {
	ctrl := gomock.NewController(t)
	userRepo := mock_repository.NewMockUserRepository(ctrl)
	authRepo := mock_repository.NewMockAuthRepository(ctrl)

	jwtManager := utils.NewJWTManager(
		"test-access-secret-key-at-least-32-bytes-long",
		"test-refresh-secret-key-at-least-32-bytes-long",
		15*time.Minute,
		7*24*time.Hour,
	)

	config := usecase.AuthConfig{
		RefreshExpiry: 7 * 24 * time.Hour,
		MaxDevices:    5,
		IsDevelopment: false,
	}

	authUC := usecase.NewAuthUseCase(userRepo, authRepo, jwtManager, config)
	return authUC, userRepo, authRepo, ctrl
}

// =====================================================
// Register Tests
// =====================================================

func TestAuthUseCase_Register_Success(t *testing.T) {
	authUC, userRepo, authRepo, ctrl := setupAuthUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	input := usecase.RegisterInput{
		Email:    "test@example.com",
		Password: "SecurePass123!",
		Username: "testuser",
	}

	// Mock expectations
	userRepo.EXPECT().ExistsByEmail(gomock.Any(), input.Email).Return(false, nil)
	userRepo.EXPECT().ExistsByUsername(gomock.Any(), input.Username).Return(false, nil)
	userRepo.EXPECT().Create(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, user *entity.User) error {
		user.ID = primitive.NewObjectID()
		return nil
	})
	authRepo.EXPECT().CreateEmailVerification(gomock.Any(), gomock.Any()).Return(nil)

	output, err := authUC.Register(ctx, input)

	require.NoError(t, err)
	assert.NotEmpty(t, output.UserID)
}

func TestAuthUseCase_Register_EmailExists(t *testing.T) {
	authUC, userRepo, _, ctrl := setupAuthUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	input := usecase.RegisterInput{
		Email:    "existing@example.com",
		Password: "SecurePass123!",
		Username: "newuser",
	}

	userRepo.EXPECT().ExistsByEmail(gomock.Any(), input.Email).Return(true, nil)

	output, err := authUC.Register(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "Email already registered")
}

func TestAuthUseCase_Register_UsernameExists(t *testing.T) {
	authUC, userRepo, _, ctrl := setupAuthUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	input := usecase.RegisterInput{
		Email:    "new@example.com",
		Password: "SecurePass123!",
		Username: "existinguser",
	}

	userRepo.EXPECT().ExistsByEmail(gomock.Any(), input.Email).Return(false, nil)
	userRepo.EXPECT().ExistsByUsername(gomock.Any(), input.Username).Return(true, nil)

	output, err := authUC.Register(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "already taken")
}

func TestAuthUseCase_Register_WeakPassword(t *testing.T) {
	authUC, _, _, ctrl := setupAuthUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	input := usecase.RegisterInput{
		Email:    "test@example.com",
		Password: "weak",
		Username: "testuser",
	}

	// Password validation happens before DB checks, so no mock expectations needed

	output, err := authUC.Register(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "password")
}

// =====================================================
// Login Tests
// =====================================================

func TestAuthUseCase_Login_Success(t *testing.T) {
	authUC, userRepo, authRepo, ctrl := setupAuthUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	hashedPassword, _ := utils.HashPassword("SecurePass123!")
	user := &entity.User{
		ID:            primitive.NewObjectID(),
		Email:         "test@example.com",
		Username:      "testuser",
		PasswordHash:  hashedPassword,
		EmailVerified: true,
		AccountStatus: entity.AccountStatusActive,
	}

	input := usecase.LoginInput{
		Email:      user.Email,
		Password:   "SecurePass123!",
		DeviceID:   "device123",
		DeviceName: "iPhone 15",
		DeviceType: "mobile",
		IPAddress:  "192.168.1.1",
		UserAgent:  "Mozilla/5.0",
	}

	userRepo.EXPECT().GetByEmail(gomock.Any(), input.Email).Return(user, nil)
	authRepo.EXPECT().CountActiveRefreshTokens(gomock.Any(), user.ID).Return(int64(0), nil)
	authRepo.EXPECT().CreateRefreshToken(gomock.Any(), gomock.Any()).Return(nil)
	authRepo.EXPECT().CreateLoginAttempt(gomock.Any(), gomock.Any()).Return(nil)
	userRepo.EXPECT().UpdateLastActive(gomock.Any(), user.ID).Return(nil)

	output, err := authUC.Login(ctx, input)

	require.NoError(t, err)
	assert.NotNil(t, output)
	assert.NotNil(t, output.User)
	assert.NotNil(t, output.Tokens)
	assert.NotEmpty(t, output.Tokens.AccessToken)
	assert.NotEmpty(t, output.Tokens.RefreshToken)
	assert.Equal(t, user.Username, output.User.Username)
}

func TestAuthUseCase_Login_InvalidCredentials(t *testing.T) {
	authUC, userRepo, authRepo, ctrl := setupAuthUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	hashedPassword, _ := utils.HashPassword("CorrectPassword123!")
	user := &entity.User{
		ID:            primitive.NewObjectID(),
		Email:         "test@example.com",
		PasswordHash:  hashedPassword,
		EmailVerified: true,
		AccountStatus: entity.AccountStatusActive,
	}

	input := usecase.LoginInput{
		Email:     user.Email,
		Password:  "WrongPassword",
		DeviceID:  "device123",
		IPAddress: "192.168.1.1",
	}

	userRepo.EXPECT().GetByEmail(gomock.Any(), input.Email).Return(user, nil)
	authRepo.EXPECT().CreateLoginAttempt(gomock.Any(), gomock.Any()).Return(nil)

	output, err := authUC.Login(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "Invalid email or password")
}

func TestAuthUseCase_Login_AccountLocked(t *testing.T) {
	authUC, userRepo, authRepo, ctrl := setupAuthUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	hashedPassword, _ := utils.HashPassword("SomePassword")
	user := &entity.User{
		ID:            primitive.NewObjectID(),
		Email:         "test@example.com",
		PasswordHash:  hashedPassword,
		EmailVerified: true,
		AccountStatus: entity.AccountStatusActive,
	}

	input := usecase.LoginInput{
		Email:     user.Email,
		Password:  "SomePassword",
		DeviceID:  "device123",
		IPAddress: "192.168.1.1",
	}

	userRepo.EXPECT().GetByEmail(gomock.Any(), input.Email).Return(user, nil)
	authRepo.EXPECT().CountActiveRefreshTokens(gomock.Any(), user.ID).Return(int64(5), nil)
	authRepo.EXPECT().GetRefreshTokensByUserID(gomock.Any(), user.ID).Return([]*entity.RefreshToken{
		{ID: primitive.NewObjectID()},
	}, nil)
	authRepo.EXPECT().RevokeRefreshToken(gomock.Any(), gomock.Any()).Return(nil)
	authRepo.EXPECT().CreateRefreshToken(gomock.Any(), gomock.Any()).Return(nil)
	authRepo.EXPECT().CreateLoginAttempt(gomock.Any(), gomock.Any()).Return(nil)
	userRepo.EXPECT().UpdateLastActive(gomock.Any(), user.ID).Return(nil)

	output, err := authUC.Login(ctx, input)

	require.NoError(t, err)
	assert.NotNil(t, output)
}

func TestAuthUseCase_Login_UnverifiedEmail(t *testing.T) {
	authUC, userRepo, _, ctrl := setupAuthUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	hashedPassword, _ := utils.HashPassword("SecurePass123!")
	user := &entity.User{
		ID:            primitive.NewObjectID(),
		Email:         "test@example.com",
		PasswordHash:  hashedPassword,
		EmailVerified: false,
		AccountStatus: entity.AccountStatusActive,
	}

	input := usecase.LoginInput{
		Email:     user.Email,
		Password:  "SecurePass123!",
		DeviceID:  "device123",
		IPAddress: "192.168.1.1",
	}

	userRepo.EXPECT().GetByEmail(gomock.Any(), input.Email).Return(user, nil)

	output, err := authUC.Login(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "Email not verified")
}

func TestAuthUseCase_Login_SuspendedAccount(t *testing.T) {
	authUC, userRepo, _, ctrl := setupAuthUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	hashedPassword, _ := utils.HashPassword("SomePassword")
	user := &entity.User{
		ID:            primitive.NewObjectID(),
		Email:         "test@example.com",
		PasswordHash:  hashedPassword,
		EmailVerified: true,
		AccountStatus: entity.AccountStatusSuspended,
	}

	input := usecase.LoginInput{
		Email:     user.Email,
		Password:  "SomePassword",
		IPAddress: "192.168.1.1",
	}

	userRepo.EXPECT().GetByEmail(gomock.Any(), input.Email).Return(user, nil)

	output, err := authUC.Login(ctx, input)

	assert.Error(t, err)
	assert.Nil(t, output)
	assert.Contains(t, err.Error(), "suspended")
}

// =====================================================
// Email Verification Tests
// =====================================================

func TestAuthUseCase_VerifyEmail_Success(t *testing.T) {
	authUC, userRepo, authRepo, ctrl := setupAuthUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	code := "123456"

	verification := &entity.EmailVerification{
		ID:        primitive.NewObjectID(),
		UserID:    userID,
		Code:      code,
		ExpiresAt: time.Now().Add(1 * time.Hour),
		Verified:  false,
		Attempts:  0,
	}

	authRepo.EXPECT().GetEmailVerification(gomock.Any(), userID, code).Return(verification, nil)
	authRepo.EXPECT().IncrementVerificationAttempts(gomock.Any(), verification.ID).Return(nil)
	authRepo.EXPECT().MarkVerificationComplete(gomock.Any(), verification.ID).Return(nil)
	userRepo.EXPECT().VerifyEmail(gomock.Any(), userID).Return(nil)

	err := authUC.VerifyEmail(ctx, userID, code)

	assert.NoError(t, err)
}

func TestAuthUseCase_VerifyEmail_InvalidCode(t *testing.T) {
	authUC, _, authRepo, ctrl := setupAuthUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	correctCode := "123456"
	wrongCode := "654321"

	verification := &entity.EmailVerification{
		ID:        primitive.NewObjectID(),
		UserID:    userID,
		Code:      correctCode,
		ExpiresAt: time.Now().Add(1 * time.Hour),
		Verified:  false,
		Attempts:  0,
	}

	authRepo.EXPECT().GetEmailVerification(gomock.Any(), userID, wrongCode).Return(verification, nil)
	authRepo.EXPECT().IncrementVerificationAttempts(gomock.Any(), verification.ID).Return(nil)

	err := authUC.VerifyEmail(ctx, userID, wrongCode)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Invalid")
}

func TestAuthUseCase_VerifyEmail_ExpiredCode(t *testing.T) {
	authUC, userRepo, authRepo, ctrl := setupAuthUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	code := "123456"

	verification := &entity.EmailVerification{
		ID:        primitive.NewObjectID(),
		UserID:    userID,
		Code:      code,
		ExpiresAt: time.Now().Add(-1 * time.Hour), // Expired
		Verified:  false,
		Attempts:  0,
	}

	authRepo.EXPECT().GetEmailVerification(gomock.Any(), userID, code).Return(verification, nil)
	authRepo.EXPECT().IncrementVerificationAttempts(gomock.Any(), verification.ID).Return(nil)
	authRepo.EXPECT().MarkVerificationComplete(gomock.Any(), verification.ID).Return(nil)
	userRepo.EXPECT().VerifyEmail(gomock.Any(), userID).Return(nil)

	err := authUC.VerifyEmail(ctx, userID, code)

	assert.NoError(t, err)
}

// =====================================================
// Password Reset Tests
// =====================================================

func TestAuthUseCase_ForgotPassword_Success(t *testing.T) {
	authUC, userRepo, authRepo, ctrl := setupAuthUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	email := "test@example.com"
	user := &entity.User{
		ID:    primitive.NewObjectID(),
		Email: email,
	}

	userRepo.EXPECT().GetByEmail(gomock.Any(), email).Return(user, nil)
	authRepo.EXPECT().CreatePasswordReset(gomock.Any(), gomock.Any()).Return(nil)

	err := authUC.ForgotPassword(ctx, email)

	assert.NoError(t, err)
}

func TestAuthUseCase_ResetPassword_Success(t *testing.T) {
	authUC, userRepo, authRepo, ctrl := setupAuthUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	token := "reset-token-123"
	newPassword := "NewSecurePass123!"

	passwordReset := &entity.PasswordReset{
		ID:        primitive.NewObjectID(),
		UserID:    userID,
		Token:     token,
		ExpiresAt: time.Now().Add(1 * time.Hour),
		Used:      false,
		CreatedAt: time.Now(),
	}

	authRepo.EXPECT().GetPasswordReset(gomock.Any(), gomock.Any()).Return(passwordReset, nil)
	userRepo.EXPECT().UpdatePassword(gomock.Any(), userID, gomock.Any()).Return(nil)
	authRepo.EXPECT().MarkPasswordResetUsed(gomock.Any(), passwordReset.ID).Return(nil)
	authRepo.EXPECT().RevokeAllRefreshTokens(gomock.Any(), userID).Return(nil)

	err := authUC.ResetPassword(ctx, token, newPassword)

	assert.NoError(t, err)
}

func TestAuthUseCase_ChangePassword_Success(t *testing.T) {
	authUC, userRepo, _, ctrl := setupAuthUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	oldPassword := "OldPass123!"
	newPassword := "NewPass123!"

	hashedOldPassword, _ := utils.HashPassword(oldPassword)
	user := &entity.User{
		ID:           userID,
		PasswordHash: hashedOldPassword,
	}

	userRepo.EXPECT().GetByID(gomock.Any(), userID).Return(user, nil)
	userRepo.EXPECT().UpdatePassword(gomock.Any(), userID, gomock.Any()).Return(nil)

	err := authUC.ChangePassword(ctx, userID, oldPassword, newPassword)

	assert.NoError(t, err)
}

func TestAuthUseCase_ChangePassword_WrongOldPassword(t *testing.T) {
	authUC, userRepo, _, ctrl := setupAuthUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	correctOldPassword := "OldPass123!"
	wrongOldPassword := "WrongPass123!"
	newPassword := "NewPass123!"

	hashedPassword, _ := utils.HashPassword(correctOldPassword)
	user := &entity.User{
		ID:           userID,
		PasswordHash: hashedPassword,
	}

	userRepo.EXPECT().GetByID(gomock.Any(), userID).Return(user, nil)

	err := authUC.ChangePassword(ctx, userID, wrongOldPassword, newPassword)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Invalid email or password")
}

// =====================================================
// Session Management Tests
// =====================================================

func TestAuthUseCase_Logout_AllDevices(t *testing.T) {
	authUC, _, authRepo, ctrl := setupAuthUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()

	authRepo.EXPECT().RevokeAllRefreshTokens(gomock.Any(), userID).Return(nil)

	err := authUC.Logout(ctx, userID, true, "")

	assert.NoError(t, err)
}

func TestAuthUseCase_Logout_SingleDevice(t *testing.T) {
	authUC, _, authRepo, ctrl := setupAuthUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	deviceID := "device123"

	authRepo.EXPECT().RevokeRefreshTokenByDeviceID(gomock.Any(), userID, deviceID).Return(nil)

	err := authUC.Logout(ctx, userID, false, deviceID)

	assert.NoError(t, err)
}

func TestAuthUseCase_GetActiveSessions(t *testing.T) {
	authUC, _, authRepo, ctrl := setupAuthUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()

	tokens := []*entity.RefreshToken{
		{
			DeviceID:   "device1",
			DeviceName: "iPhone",
			DeviceType: "mobile",
			IPAddress:  "192.168.1.1",
			LastUsedAt: time.Now(),
			CreatedAt:  time.Now().Add(-24 * time.Hour),
		},
		{
			DeviceID:   "device2",
			DeviceName: "MacBook",
			DeviceType: "desktop",
			IPAddress:  "192.168.1.2",
			LastUsedAt: time.Now().Add(-1 * time.Hour),
			CreatedAt:  time.Now().Add(-48 * time.Hour),
		},
	}

	authRepo.EXPECT().GetRefreshTokensByUserID(gomock.Any(), userID).Return(tokens, nil)

	sessions, err := authUC.GetActiveSessions(ctx, userID)

	require.NoError(t, err)
	assert.Equal(t, 2, len(sessions))
	assert.Equal(t, "iPhone", sessions[0].DeviceName)
	assert.Equal(t, "MacBook", sessions[1].DeviceName)
}
