package usecase

import (
	"context"
	"time"

	"github.com/lingualink/backend/internal/domain/entity"
	"github.com/lingualink/backend/internal/domain/repository"
	"github.com/lingualink/backend/internal/pkg/constants"
	"github.com/lingualink/backend/internal/pkg/errors"
	"github.com/lingualink/backend/internal/pkg/utils"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// AuthUseCase defines the authentication use case interface
type AuthUseCase interface {
	Register(ctx context.Context, input RegisterInput) (*RegisterOutput, error)
	Login(ctx context.Context, input LoginInput) (*LoginOutput, error)
	RefreshToken(ctx context.Context, refreshToken string) (*TokenPairOutput, error)
	Logout(ctx context.Context, userID primitive.ObjectID, allDevices bool, deviceID string) error
	VerifyEmail(ctx context.Context, userID primitive.ObjectID, code string) error
	ResendVerification(ctx context.Context, userID primitive.ObjectID) error
	ForgotPassword(ctx context.Context, email string) error
	ResetPassword(ctx context.Context, token, newPassword string) error
	ChangePassword(ctx context.Context, userID primitive.ObjectID, oldPassword, newPassword string) error
	GetActiveSessions(ctx context.Context, userID primitive.ObjectID) ([]*SessionOutput, error)
	RevokeSession(ctx context.Context, userID primitive.ObjectID, deviceID string) error
}

// RegisterInput is the input for user registration
type RegisterInput struct {
	Email    string
	Password string
	Username string
}

// RegisterOutput is the output after registration
type RegisterOutput struct {
	UserID           string `json:"user_id"`
	VerificationCode string `json:"verification_code,omitempty"` // Only in dev mode
}

// LoginInput is the input for user login
type LoginInput struct {
	Email      string
	Password   string
	DeviceID   string
	DeviceName string
	DeviceType string
	IPAddress  string
	UserAgent  string
}

// LoginOutput is the output after successful login
type LoginOutput struct {
	User   *UserOutput      `json:"user"`
	Tokens *TokenPairOutput `json:"tokens"`
}

// UserOutput is the public user representation
type UserOutput struct {
	ID                string `json:"id"`
	Username          string `json:"username"`
	Email             string `json:"email"`
	DisplayName       string `json:"display_name"`
	ProfilePictureURL string `json:"profile_picture_url"`
	ProfileCompletion int    `json:"profile_completion"`
}

// TokenPairOutput represents access and refresh tokens
type TokenPairOutput struct {
	AccessToken           string    `json:"access_token"`
	RefreshToken          string    `json:"refresh_token"`
	AccessTokenExpiresAt  time.Time `json:"access_token_expires_at"`
	RefreshTokenExpiresAt time.Time `json:"refresh_token_expires_at"`
	TokenType             string    `json:"token_type"`
}

// SessionOutput represents an active session
type SessionOutput struct {
	DeviceID   string    `json:"device_id"`
	DeviceName string    `json:"device_name"`
	DeviceType string    `json:"device_type"`
	IPAddress  string    `json:"ip_address"`
	LastUsedAt time.Time `json:"last_used_at"`
	CreatedAt  time.Time `json:"created_at"`
	IsCurrent  bool      `json:"is_current"`
}

// authUseCase implements AuthUseCase
type authUseCase struct {
	userRepo repository.UserRepository
	authRepo repository.AuthRepository
	jwt      *utils.JWTManager
	config   AuthConfig
}

// AuthConfig holds auth-related configuration
type AuthConfig struct {
	RefreshExpiry time.Duration
	MaxDevices    int
	IsDevelopment bool
}

// NewAuthUseCase creates a new auth use case
func NewAuthUseCase(userRepo repository.UserRepository, authRepo repository.AuthRepository, jwt *utils.JWTManager, config AuthConfig) AuthUseCase {
	return &authUseCase{
		userRepo: userRepo,
		authRepo: authRepo,
		jwt:      jwt,
		config:   config,
	}
}

func (uc *authUseCase) Register(ctx context.Context, input RegisterInput) (*RegisterOutput, error) {
	// Validate inputs
	if err := utils.ValidateEmail(input.Email); err != nil {
		return nil, errors.ValidationError(err.Error())
	}
	if err := utils.ValidatePassword(input.Password); err != nil {
		return nil, errors.ValidationError(err.Error())
	}
	if err := utils.ValidateUsername(input.Username); err != nil {
		return nil, errors.ValidationError(err.Error())
	}

	// Normalize
	email := utils.NormalizeEmail(input.Email)
	username := utils.NormalizeUsername(input.Username)

	// Check email uniqueness
	exists, err := uc.userRepo.ExistsByEmail(ctx, email)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to check email", 500)
	}
	if exists {
		return nil, errors.ErrEmailAlreadyExists
	}

	// Check username uniqueness
	exists, err = uc.userRepo.ExistsByUsername(ctx, username)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to check username", 500)
	}
	if exists {
		return nil, errors.ErrUsernameAlreadyExists
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(input.Password)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to process password", 500)
	}

	// Create user
	user := entity.NewUser(username, email, hashedPassword)
	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to create user", 500)
	}

	// Generate verification code
	code, err := utils.GenerateOTP()
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to generate verification", 500)
	}

	// Store verification
	verification := entity.NewEmailVerification(user.ID, email, code)
	if err := uc.authRepo.CreateEmailVerification(ctx, verification); err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to create verification", 500)
	}

	// TODO: Send verification email

	output := &RegisterOutput{
		UserID: user.ID.Hex(),
	}

	// In development, include the code
	if uc.config.IsDevelopment {
		output.VerificationCode = code
	}

	return output, nil
}

func (uc *authUseCase) Login(ctx context.Context, input LoginInput) (*LoginOutput, error) {
	email := utils.NormalizeEmail(input.Email)

	// Get user
	user, err := uc.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to fetch user", 500)
	}
	if user == nil {
		return nil, errors.ErrInvalidCredentials
	}

	// Verify password
	if !utils.VerifyPassword(input.Password, user.PasswordHash) {
		// Record failed attempt
		uc.authRepo.CreateLoginAttempt(ctx, entity.NewLoginAttempt(email, input.IPAddress, false))
		return nil, errors.ErrInvalidCredentials
	}

	// Check account status
	switch user.AccountStatus {
	case entity.AccountStatusSuspended:
		return nil, errors.ErrAccountSuspended
	case entity.AccountStatusDeactivated:
		return nil, errors.ErrAccountDeactivated
	}

	// Check email verification
	if !user.EmailVerified {
		return nil, errors.ErrEmailNotVerified
	}

	// Check device limit
	activeTokens, err := uc.authRepo.CountActiveRefreshTokens(ctx, user.ID)
	if err == nil && int(activeTokens) >= uc.config.MaxDevices {
		// Revoke oldest token
		tokens, _ := uc.authRepo.GetRefreshTokensByUserID(ctx, user.ID)
		if len(tokens) > 0 {
			uc.authRepo.RevokeRefreshToken(ctx, tokens[0].ID)
		}
	}

	// Generate tokens
	tokenPair, hashedRefresh, err := uc.jwt.GenerateTokenPair(user.ID, user.Username, user.DisplayName, user.Email)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to generate tokens", 500)
	}

	// Store refresh token
	refreshToken := entity.NewRefreshToken(
		user.ID,
		hashedRefresh,
		input.DeviceID,
		input.DeviceName,
		input.DeviceType,
		input.IPAddress,
		input.UserAgent,
		uc.config.RefreshExpiry,
	)
	if err := uc.authRepo.CreateRefreshToken(ctx, refreshToken); err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to create session", 500)
	}

	// Record successful login
	uc.authRepo.CreateLoginAttempt(ctx, entity.NewLoginAttempt(email, input.IPAddress, true))

	// Update last active
	uc.userRepo.UpdateLastActive(ctx, user.ID)

	return &LoginOutput{
		User: &UserOutput{
			ID:                user.ID.Hex(),
			Username:          user.Username,
			Email:             user.Email,
			DisplayName:       user.DisplayName,
			ProfilePictureURL: user.ProfilePictureURL,
			ProfileCompletion: user.ProfileCompletion,
		},
		Tokens: &TokenPairOutput{
			AccessToken:           tokenPair.AccessToken,
			RefreshToken:          tokenPair.RefreshToken,
			AccessTokenExpiresAt:  tokenPair.AccessTokenExpiresAt,
			RefreshTokenExpiresAt: tokenPair.RefreshTokenExpiresAt,
			TokenType:             "Bearer",
		},
	}, nil
}

func (uc *authUseCase) RefreshToken(ctx context.Context, refreshToken string) (*TokenPairOutput, error) {
	// Hash the token
	hashedToken := utils.HashToken(refreshToken)

	// Get stored token
	storedToken, err := uc.authRepo.GetRefreshToken(ctx, hashedToken)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to validate token", 500)
	}
	if storedToken == nil {
		return nil, errors.ErrInvalidToken
	}

	// Validate
	if !storedToken.IsValid() {
		return nil, errors.ErrRefreshTokenRevoked
	}

	// Get user
	user, err := uc.userRepo.GetByID(ctx, storedToken.UserID)
	if err != nil || user == nil {
		return nil, errors.ErrUserNotFound
	}

	// Revoke old token (rotation)
	uc.authRepo.RevokeRefreshToken(ctx, storedToken.ID)

	// Generate new tokens
	tokenPair, hashedRefresh, err := uc.jwt.GenerateTokenPair(user.ID, user.Username, user.DisplayName, user.Email)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to generate tokens", 500)
	}

	// Store new refresh token
	newToken := entity.NewRefreshToken(
		user.ID,
		hashedRefresh,
		storedToken.DeviceID,
		storedToken.DeviceName,
		storedToken.DeviceType,
		storedToken.IPAddress,
		storedToken.UserAgent,
		uc.config.RefreshExpiry,
	)
	if err := uc.authRepo.CreateRefreshToken(ctx, newToken); err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to create session", 500)
	}

	return &TokenPairOutput{
		AccessToken:           tokenPair.AccessToken,
		RefreshToken:          tokenPair.RefreshToken,
		AccessTokenExpiresAt:  tokenPair.AccessTokenExpiresAt,
		RefreshTokenExpiresAt: tokenPair.RefreshTokenExpiresAt,
		TokenType:             "Bearer",
	}, nil
}

func (uc *authUseCase) Logout(ctx context.Context, userID primitive.ObjectID, allDevices bool, deviceID string) error {
	if allDevices {
		return uc.authRepo.RevokeAllRefreshTokens(ctx, userID)
	}
	return uc.authRepo.RevokeRefreshTokenByDeviceID(ctx, userID, deviceID)
}

func (uc *authUseCase) VerifyEmail(ctx context.Context, userID primitive.ObjectID, code string) error {
	// Get verification
	verification, err := uc.authRepo.GetEmailVerification(ctx, userID, code)
	if err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to verify", 500)
	}
	if verification == nil {
		return errors.ErrVerificationCodeInvalid
	}

	// Check attempts
	if verification.Attempts >= constants.MaxEmailVerificationAttempts {
		return errors.ErrTooManyVerificationAttempts
	}

	// Increment attempts
	uc.authRepo.IncrementVerificationAttempts(ctx, verification.ID)

	// Verify code
	if verification.Code != code {
		return errors.ErrVerificationCodeInvalid
	}

	// Mark as verified
	if err := uc.authRepo.MarkVerificationComplete(ctx, verification.ID); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to complete verification", 500)
	}

	// Update user
	if err := uc.userRepo.VerifyEmail(ctx, userID); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to update user", 500)
	}

	return nil
}

func (uc *authUseCase) ResendVerification(ctx context.Context, userID primitive.ObjectID) error {
	// Get user
	user, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil || user == nil {
		return errors.ErrUserNotFound
	}

	if user.EmailVerified {
		return errors.ValidationError("Email already verified")
	}

	// Delete existing verifications
	uc.authRepo.DeleteEmailVerifications(ctx, userID)

	// Generate new code
	code, err := utils.GenerateOTP()
	if err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to generate code", 500)
	}

	// Create verification
	verification := entity.NewEmailVerification(userID, user.Email, code)
	if err := uc.authRepo.CreateEmailVerification(ctx, verification); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to create verification", 500)
	}

	// TODO: Send email

	return nil
}

func (uc *authUseCase) ForgotPassword(ctx context.Context, email string) error {
	email = utils.NormalizeEmail(email)

	user, err := uc.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to process request", 500)
	}

	// Don't reveal if user exists
	if user == nil {
		return nil
	}

	// Generate token
	token, err := utils.GenerateRandomString(32)
	if err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to generate token", 500)
	}

	hashedToken := utils.HashToken(token)

	// Store reset
	reset := entity.NewPasswordReset(user.ID, hashedToken)
	if err := uc.authRepo.CreatePasswordReset(ctx, reset); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to create reset", 500)
	}

	// TODO: Send email with token

	return nil
}

func (uc *authUseCase) ResetPassword(ctx context.Context, token, newPassword string) error {
	if err := utils.ValidatePassword(newPassword); err != nil {
		return errors.ValidationError(err.Error())
	}

	hashedToken := utils.HashToken(token)

	// Get reset
	reset, err := uc.authRepo.GetPasswordReset(ctx, hashedToken)
	if err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to validate token", 500)
	}
	if reset == nil || !reset.IsValid() {
		return errors.ErrInvalidToken
	}

	// Hash new password
	hashedPassword, err := utils.HashPassword(newPassword)
	if err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to process password", 500)
	}

	// Update password
	if err := uc.userRepo.UpdatePassword(ctx, reset.UserID, hashedPassword); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to update password", 500)
	}

	// Mark as used
	uc.authRepo.MarkPasswordResetUsed(ctx, reset.ID)

	// Revoke all tokens for security
	uc.authRepo.RevokeAllRefreshTokens(ctx, reset.UserID)

	return nil
}

func (uc *authUseCase) ChangePassword(ctx context.Context, userID primitive.ObjectID, oldPassword, newPassword string) error {
	// Get user
	user, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil || user == nil {
		return errors.ErrUserNotFound
	}

	// Verify old password
	if !utils.VerifyPassword(oldPassword, user.PasswordHash) {
		return errors.ErrInvalidCredentials
	}

	// Validate new password
	if err := utils.ValidatePassword(newPassword); err != nil {
		return errors.ValidationError(err.Error())
	}

	// Hash new password
	hashedPassword, err := utils.HashPassword(newPassword)
	if err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to process password", 500)
	}

	// Update
	return uc.userRepo.UpdatePassword(ctx, userID, hashedPassword)
}

func (uc *authUseCase) GetActiveSessions(ctx context.Context, userID primitive.ObjectID) ([]*SessionOutput, error) {
	tokens, err := uc.authRepo.GetRefreshTokensByUserID(ctx, userID)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to fetch sessions", 500)
	}

	sessions := make([]*SessionOutput, 0, len(tokens))
	for _, t := range tokens {
		sessions = append(sessions, &SessionOutput{
			DeviceID:   t.DeviceID,
			DeviceName: t.DeviceName,
			DeviceType: t.DeviceType,
			IPAddress:  t.IPAddress,
			LastUsedAt: t.LastUsedAt,
			CreatedAt:  t.CreatedAt,
		})
	}

	return sessions, nil
}

func (uc *authUseCase) RevokeSession(ctx context.Context, userID primitive.ObjectID, deviceID string) error {
	return uc.authRepo.RevokeRefreshTokenByDeviceID(ctx, userID, deviceID)
}
