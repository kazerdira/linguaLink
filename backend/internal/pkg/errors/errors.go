package errors

import (
	"errors"
	"fmt"
	"net/http"
)

// AppError represents an application error with context
type AppError struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	StatusCode int    `json:"-"`
	Err        error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s (%v)", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

// New creates a new AppError
func New(code, message string, statusCode int) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		StatusCode: statusCode,
	}
}

// Wrap wraps an existing error with AppError context
func Wrap(err error, code, message string, statusCode int) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		StatusCode: statusCode,
		Err:        err,
	}
}

// Common error codes
const (
	CodeValidation         = "VALIDATION_ERROR"
	CodeNotFound           = "NOT_FOUND"
	CodeUnauthorized       = "UNAUTHORIZED"
	CodeForbidden          = "FORBIDDEN"
	CodeConflict           = "CONFLICT"
	CodeRateLimited        = "RATE_LIMITED"
	CodeInternal           = "INTERNAL_ERROR"
	CodeBadRequest         = "BAD_REQUEST"
	CodeServiceUnavailable = "SERVICE_UNAVAILABLE"
)

// Pre-defined errors
var (
	// Authentication errors
	ErrInvalidCredentials  = New(CodeUnauthorized, "Invalid email or password", http.StatusUnauthorized)
	ErrInvalidToken        = New(CodeUnauthorized, "Invalid or expired token", http.StatusUnauthorized)
	ErrTokenExpired        = New(CodeUnauthorized, "Token has expired", http.StatusUnauthorized)
	ErrRefreshTokenRevoked = New(CodeUnauthorized, "Refresh token has been revoked", http.StatusUnauthorized)
	ErrUnauthorized        = New(CodeUnauthorized, "Unauthorized access", http.StatusUnauthorized)

	// User errors
	ErrUserNotFound          = New(CodeNotFound, "User not found", http.StatusNotFound)
	ErrEmailAlreadyExists    = New(CodeConflict, "Email already registered", http.StatusConflict)
	ErrUsernameAlreadyExists = New(CodeConflict, "Username already taken", http.StatusConflict)
	ErrAccountSuspended      = New(CodeForbidden, "Account has been suspended", http.StatusForbidden)
	ErrAccountDeactivated    = New(CodeForbidden, "Account has been deactivated", http.StatusForbidden)
	ErrEmailNotVerified      = New(CodeForbidden, "Email not verified", http.StatusForbidden)
	ErrMaxDevicesReached     = New(CodeConflict, "Maximum devices limit reached", http.StatusConflict)

	// Connection errors
	ErrConnectionNotFound   = New(CodeNotFound, "Connection not found", http.StatusNotFound)
	ErrAlreadyConnected     = New(CodeConflict, "Already connected with this user", http.StatusConflict)
	ErrPendingRequestExists = New(CodeConflict, "A pending connection request already exists", http.StatusConflict)
	ErrRequestNotFound      = New(CodeNotFound, "Connection request not found", http.StatusNotFound)
	ErrRequestExpired       = New(CodeBadRequest, "Connection request has expired", http.StatusBadRequest)
	ErrCannotConnectSelf    = New(CodeBadRequest, "Cannot connect with yourself", http.StatusBadRequest)
	ErrUserBlocked          = New(CodeForbidden, "Cannot interact with this user", http.StatusForbidden)
	ErrDailyLimitReached    = New(CodeRateLimited, "Daily connection request limit reached", http.StatusTooManyRequests)
	ErrCooldownActive       = New(CodeRateLimited, "Please wait before sending another request to this user", http.StatusTooManyRequests)

	// Chat errors
	ErrChatNotFound        = New(CodeNotFound, "Chat not found", http.StatusNotFound)
	ErrMessageNotFound     = New(CodeNotFound, "Message not found", http.StatusNotFound)
	ErrNotChatMember       = New(CodeForbidden, "You are not a member of this chat", http.StatusForbidden)
	ErrCannotEditMessage   = New(CodeForbidden, "Cannot edit this message", http.StatusForbidden)
	ErrCannotDeleteMessage = New(CodeForbidden, "Cannot delete this message", http.StatusForbidden)
	ErrMessageRateLimit    = New(CodeRateLimited, "Too many messages, please slow down", http.StatusTooManyRequests)

	// Group errors
	ErrGroupNotFound       = New(CodeNotFound, "Group not found", http.StatusNotFound)
	ErrNotGroupMember      = New(CodeForbidden, "You are not a member of this group", http.StatusForbidden)
	ErrNotGroupAdmin       = New(CodeForbidden, "Admin privileges required", http.StatusForbidden)
	ErrNotGroupCreator     = New(CodeForbidden, "Only group creator can perform this action", http.StatusForbidden)
	ErrGroupFull           = New(CodeConflict, "Group has reached maximum capacity", http.StatusConflict)
	ErrAlreadyGroupMember  = New(CodeConflict, "Already a member of this group", http.StatusConflict)
	ErrCannotRemoveSelf    = New(CodeBadRequest, "Cannot remove yourself, use leave instead", http.StatusBadRequest)
	ErrCannotRemoveCreator = New(CodeForbidden, "Cannot remove the group creator", http.StatusForbidden)
	ErrBannedFromGroup     = New(CodeForbidden, "You are banned from this group", http.StatusForbidden)
	ErrInvalidInviteCode   = New(CodeBadRequest, "Invalid invite code", http.StatusBadRequest)

	// Verification errors
	ErrVerificationCodeInvalid     = New(CodeBadRequest, "Invalid verification code", http.StatusBadRequest)
	ErrVerificationCodeExpired     = New(CodeBadRequest, "Verification code has expired", http.StatusBadRequest)
	ErrTooManyVerificationAttempts = New(CodeRateLimited, "Too many verification attempts", http.StatusTooManyRequests)

	// Upload errors
	ErrFileTooLarge    = New(CodeBadRequest, "File size exceeds limit", http.StatusBadRequest)
	ErrInvalidFileType = New(CodeBadRequest, "Invalid file type", http.StatusBadRequest)
	ErrUploadFailed    = New(CodeInternal, "Failed to upload file", http.StatusInternalServerError)

	// Rate limiting
	ErrRateLimited = New(CodeRateLimited, "Too many requests, please try again later", http.StatusTooManyRequests)

	// Internal errors
	ErrInternal    = New(CodeInternal, "An internal error occurred", http.StatusInternalServerError)
	ErrDatabase    = New(CodeInternal, "Database error", http.StatusInternalServerError)
	ErrServiceDown = New(CodeServiceUnavailable, "Service temporarily unavailable", http.StatusServiceUnavailable)
)

// Validation error helper
func ValidationError(message string) *AppError {
	return New(CodeValidation, message, http.StatusBadRequest)
}

// Not found error helper
func NotFound(resource string) *AppError {
	return New(CodeNotFound, fmt.Sprintf("%s not found", resource), http.StatusNotFound)
}

// Forbidden error helper
func Forbidden(message string) *AppError {
	return New(CodeForbidden, message, http.StatusForbidden)
}

// IsAppError checks if an error is an AppError
func IsAppError(err error) bool {
	var appErr *AppError
	return errors.As(err, &appErr)
}

// GetAppError extracts AppError from an error
func GetAppError(err error) *AppError {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	return nil
}

// GetStatusCode returns the HTTP status code for an error
func GetStatusCode(err error) int {
	if appErr := GetAppError(err); appErr != nil {
		return appErr.StatusCode
	}
	return http.StatusInternalServerError
}
