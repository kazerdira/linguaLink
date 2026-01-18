package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lingualink/backend/internal/domain/entity"
	"github.com/lingualink/backend/internal/infrastructure/http/gin/middleware"
	"github.com/lingualink/backend/internal/pkg/errors"
	"github.com/lingualink/backend/internal/pkg/utils"
)

// RegisterRequest represents the registration request body
type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Username string `json:"username" binding:"required,min=3,max=30"`
}

// LoginRequest represents the login request body
type LoginRequest struct {
	Email      string `json:"email" binding:"required,email"`
	Password   string `json:"password" binding:"required"`
	DeviceID   string `json:"device_id" binding:"required"`
	DeviceName string `json:"device_name"`
	DeviceType string `json:"device_type" binding:"required,oneof=android ios web"`
}

// RefreshRequest represents the token refresh request
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// VerifyEmailRequest represents the email verification request
type VerifyEmailRequest struct {
	Code string `json:"code" binding:"required,len=6"`
}

// RegisterHandler handles user registration
func RegisterHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req RegisterRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   errors.CodeValidation,
				"message": err.Error(),
			})
			return
		}

		// Validate email
		if err := utils.ValidateEmail(req.Email); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   errors.CodeValidation,
				"message": err.Error(),
			})
			return
		}

		// Validate password
		if err := utils.ValidatePassword(req.Password); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   errors.CodeValidation,
				"message": err.Error(),
			})
			return
		}

		// Validate username
		if err := utils.ValidateUsername(req.Username); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   errors.CodeValidation,
				"message": err.Error(),
			})
			return
		}

		// Normalize inputs
		email := utils.NormalizeEmail(req.Email)
		username := utils.NormalizeUsername(req.Username)

		// Check if email exists
		exists, err := svc.Repos.Users.ExistsByEmail(c.Request.Context(), email)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   errors.CodeInternal,
				"message": "Failed to check email availability",
			})
			return
		}
		if exists {
			c.JSON(http.StatusConflict, gin.H{
				"error":   errors.ErrEmailAlreadyExists.Code,
				"message": errors.ErrEmailAlreadyExists.Message,
			})
			return
		}

		// Check if username exists
		exists, err = svc.Repos.Users.ExistsByUsername(c.Request.Context(), username)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   errors.CodeInternal,
				"message": "Failed to check username availability",
			})
			return
		}
		if exists {
			c.JSON(http.StatusConflict, gin.H{
				"error":   errors.ErrUsernameAlreadyExists.Code,
				"message": errors.ErrUsernameAlreadyExists.Message,
			})
			return
		}

		// Hash password
		hashedPassword, err := utils.HashPassword(req.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   errors.CodeInternal,
				"message": "Failed to process password",
			})
			return
		}

		// Create user
		user := entity.NewUser(username, email, hashedPassword)
		if err := svc.Repos.Users.Create(c.Request.Context(), user); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   errors.CodeInternal,
				"message": "Failed to create user",
			})
			return
		}

		// Generate verification code
		code, err := utils.GenerateOTP()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   errors.CodeInternal,
				"message": "Failed to generate verification code",
			})
			return
		}

		// Create email verification
		verification := entity.NewEmailVerification(user.ID, email, code)
		if err := svc.Repos.Auth.CreateEmailVerification(c.Request.Context(), verification); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   errors.CodeInternal,
				"message": "Failed to create verification",
			})
			return
		}

		// TODO: Send verification email
		// For now, we'll return the code in development mode
		response := gin.H{
			"message": "Registration successful. Please verify your email.",
			"user_id": user.ID.Hex(),
		}

		if svc.Config.Environment == "development" {
			response["verification_code"] = code
		}

		c.JSON(http.StatusCreated, response)
	}
}

// LoginHandler handles user login
func LoginHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   errors.CodeValidation,
				"message": err.Error(),
			})
			return
		}

		email := utils.NormalizeEmail(req.Email)

		// Get user by email
		user, err := svc.Repos.Users.GetByEmail(c.Request.Context(), email)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   errors.ErrInvalidCredentials.Code,
				"message": errors.ErrInvalidCredentials.Message,
			})
			return
		}

		// Verify password
		if !utils.VerifyPassword(req.Password, user.PasswordHash) {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   errors.ErrInvalidCredentials.Code,
				"message": errors.ErrInvalidCredentials.Message,
			})
			return
		}

		// Check account status
		if user.AccountStatus == entity.AccountStatusSuspended {
			c.JSON(http.StatusForbidden, gin.H{
				"error":   errors.ErrAccountSuspended.Code,
				"message": errors.ErrAccountSuspended.Message,
			})
			return
		}

		if user.AccountStatus == entity.AccountStatusDeactivated {
			c.JSON(http.StatusForbidden, gin.H{
				"error":   errors.ErrAccountDeactivated.Code,
				"message": errors.ErrAccountDeactivated.Message,
			})
			return
		}

		// Check email verification
		if !user.EmailVerified {
			c.JSON(http.StatusForbidden, gin.H{
				"error":   errors.ErrEmailNotVerified.Code,
				"message": errors.ErrEmailNotVerified.Message,
			})
			return
		}

		// Check device limit
		activeTokens, err := svc.Repos.Auth.CountActiveRefreshTokens(c.Request.Context(), user.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   errors.CodeInternal,
				"message": "Failed to check active sessions",
			})
			return
		}

		if int(activeTokens) >= svc.Config.JWT.MaxDevicesPerUser {
			// Revoke the oldest token to make room
			tokens, err := svc.Repos.Auth.GetRefreshTokensByUserID(c.Request.Context(), user.ID)
			if err == nil && len(tokens) > 0 {
				svc.Repos.Auth.RevokeRefreshToken(c.Request.Context(), tokens[0].ID)
			}
		}

		// Generate tokens
		tokenPair, hashedRefreshToken, err := svc.JWTManager.GenerateTokenPair(user.ID, user.Username, user.DisplayName, user.Email)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   errors.CodeInternal,
				"message": "Failed to generate tokens",
			})
			return
		}

		// Store refresh token
		refreshToken := entity.NewRefreshToken(
			user.ID,
			hashedRefreshToken,
			req.DeviceID,
			req.DeviceName,
			req.DeviceType,
			c.ClientIP(),
			c.Request.UserAgent(),
			svc.Config.JWT.RefreshExpiry,
		)
		if err := svc.Repos.Auth.CreateRefreshToken(c.Request.Context(), refreshToken); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   errors.CodeInternal,
				"message": "Failed to create session",
			})
			return
		}

		// Update last active
		svc.Repos.Users.UpdateLastActive(c.Request.Context(), user.ID)

		c.JSON(http.StatusOK, gin.H{
			"user": gin.H{
				"id":                  user.ID.Hex(),
				"username":            user.Username,
				"email":               user.Email,
				"display_name":        user.DisplayName,
				"profile_picture_url": user.ProfilePictureURL,
				"profile_completion":  user.ProfileCompletion,
			},
			"tokens": tokenPair,
		})
	}
}

// RefreshTokenHandler handles token refresh
func RefreshTokenHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req RefreshRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   errors.CodeValidation,
				"message": err.Error(),
			})
			return
		}

		// Hash the provided token
		hashedToken := utils.HashToken(req.RefreshToken)

		// Get the stored token
		storedToken, err := svc.Repos.Auth.GetRefreshToken(c.Request.Context(), hashedToken)
		if err != nil || storedToken == nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   errors.ErrInvalidToken.Code,
				"message": errors.ErrInvalidToken.Message,
			})
			return
		}

		// Validate token
		if !storedToken.IsValid() {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   errors.ErrRefreshTokenRevoked.Code,
				"message": errors.ErrRefreshTokenRevoked.Message,
			})
			return
		}

		// Get user
		user, err := svc.Repos.Users.GetByID(c.Request.Context(), storedToken.UserID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   errors.ErrUserNotFound.Code,
				"message": errors.ErrUserNotFound.Message,
			})
			return
		}

		// Revoke old token (token rotation)
		svc.Repos.Auth.RevokeRefreshToken(c.Request.Context(), storedToken.ID)

		// Generate new tokens
		tokenPair, hashedRefreshToken, err := svc.JWTManager.GenerateTokenPair(user.ID, user.Username, user.DisplayName, user.Email)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   errors.CodeInternal,
				"message": "Failed to generate tokens",
			})
			return
		}

		// Store new refresh token
		newRefreshToken := entity.NewRefreshToken(
			user.ID,
			hashedRefreshToken,
			storedToken.DeviceID,
			storedToken.DeviceName,
			storedToken.DeviceType,
			c.ClientIP(),
			c.Request.UserAgent(),
			svc.Config.JWT.RefreshExpiry,
		)
		if err := svc.Repos.Auth.CreateRefreshToken(c.Request.Context(), newRefreshToken); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   errors.CodeInternal,
				"message": "Failed to create session",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"tokens": tokenPair,
		})
	}
}

// VerifyEmailHandler handles email verification
func VerifyEmailHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Email string `json:"email" binding:"required,email"`
			Code  string `json:"code" binding:"required,len=6"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   errors.CodeValidation,
				"message": err.Error(),
			})
			return
		}

		email := utils.NormalizeEmail(req.Email)

		// Get user by email
		user, err := svc.Repos.Users.GetByEmail(c.Request.Context(), email)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"error":   errors.CodeNotFound,
				"message": "User not found",
			})
			return
		}

		// Check if already verified
		if user.EmailVerified {
			c.JSON(http.StatusOK, gin.H{
				"message": "Email already verified",
			})
			return
		}

		// Get verification record
		verification, err := svc.Repos.Auth.GetEmailVerification(c.Request.Context(), user.ID, req.Code)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   errors.CodeValidation,
				"message": "Invalid or expired verification code",
			})
			return
		}

		// Check if expired (24 hours)
		if verification.IsExpired() {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   errors.CodeValidation,
				"message": "Verification code has expired",
			})
			return
		}

		// Verify the email
		if err := svc.Repos.Users.VerifyEmail(c.Request.Context(), user.ID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   errors.CodeInternal,
				"message": "Failed to verify email",
			})
			return
		}

		// Delete verification records for this user
		svc.Repos.Auth.DeleteEmailVerifications(c.Request.Context(), user.ID)

		c.JSON(http.StatusOK, gin.H{
			"message": "Email verified successfully",
		})
	}
}

// ResendVerificationHandler handles resending verification email
func ResendVerificationHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Email string `json:"email" binding:"required,email"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   errors.CodeValidation,
				"message": err.Error(),
			})
			return
		}

		email := utils.NormalizeEmail(req.Email)

		// Get user by email
		user, err := svc.Repos.Users.GetByEmail(c.Request.Context(), email)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"error":   errors.CodeNotFound,
				"message": "User not found",
			})
			return
		}

		// Check if already verified
		if user.EmailVerified {
			c.JSON(http.StatusOK, gin.H{
				"message": "Email already verified",
			})
			return
		}

		// Delete old verification codes
		svc.Repos.Auth.DeleteEmailVerifications(c.Request.Context(), user.ID)

		// Generate new verification code
		code, err := utils.GenerateOTP()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   errors.CodeInternal,
				"message": "Failed to generate verification code",
			})
			return
		}

		// Create new email verification
		verification := entity.NewEmailVerification(user.ID, email, code)
		if err := svc.Repos.Auth.CreateEmailVerification(c.Request.Context(), verification); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   errors.CodeInternal,
				"message": "Failed to create verification",
			})
			return
		}

		// TODO: Send verification email
		// For now, return code in development mode
		response := gin.H{
			"message": "Verification code sent successfully",
		}

		if svc.Config.Environment == "development" {
			response["verification_code"] = code
		}

		c.JSON(http.StatusOK, response)
	}
}

// ForgotPasswordHandler handles password reset request
func ForgotPasswordHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: Implement
		c.JSON(http.StatusOK, gin.H{"message": "Password reset email sent"})
	}
}

// ResetPasswordHandler handles password reset
func ResetPasswordHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: Implement
		c.JSON(http.StatusOK, gin.H{"message": "Password reset successful"})
	}
}

// CheckUsernameHandler checks username availability
func CheckUsernameHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		username := utils.NormalizeUsername(c.Param("username"))

		if err := utils.ValidateUsername(username); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"available": false,
				"message":   err.Error(),
			})
			return
		}

		exists, err := svc.Repos.Users.ExistsByUsername(c.Request.Context(), username)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   errors.CodeInternal,
				"message": "Failed to check username",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"available": !exists,
			"username":  username,
		})
	}
}

// CheckEmailHandler checks email availability
func CheckEmailHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		email := utils.NormalizeEmail(c.Param("email"))

		if err := utils.ValidateEmail(email); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"available": false,
				"message":   err.Error(),
			})
			return
		}

		exists, err := svc.Repos.Users.ExistsByEmail(c.Request.Context(), email)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error":   errors.CodeInternal,
				"message": "Failed to check email",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"available": !exists,
			"email":     utils.MaskEmail(email),
		})
	}
}

// LogoutHandler handles user logout
func LogoutHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, _ := middleware.GetUserID(c)

		// Revoke all tokens for this user (full logout)
		svc.Repos.Auth.RevokeAllRefreshTokens(c.Request.Context(), userID)

		c.JSON(http.StatusOK, gin.H{
			"message": "Logged out successfully",
		})
	}
}

// GetSessionsHandler gets active sessions
func GetSessionsHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: Implement
		c.JSON(http.StatusOK, gin.H{"sessions": []interface{}{}})
	}
}

// RevokeSessionHandler revokes a specific session
func RevokeSessionHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		// TODO: Implement
		c.JSON(http.StatusOK, gin.H{"message": "Session revoked"})
	}
}
