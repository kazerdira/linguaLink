package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// RefreshToken represents a refresh token for session management
type RefreshToken struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID     primitive.ObjectID `bson:"user_id" json:"user_id"`
	Token      string             `bson:"token" json:"token"` // Hashed token
	DeviceID   string             `bson:"device_id" json:"device_id"`
	DeviceName string             `bson:"device_name" json:"device_name"`
	DeviceType string             `bson:"device_type" json:"device_type"` // "android", "ios", "web"
	IPAddress  string             `bson:"ip_address" json:"ip_address"`
	UserAgent  string             `bson:"user_agent" json:"user_agent"`
	IsRevoked  bool               `bson:"is_revoked" json:"is_revoked"`
	LastUsedAt time.Time          `bson:"last_used_at" json:"last_used_at"`
	ExpiresAt  time.Time          `bson:"expires_at" json:"expires_at"`
	CreatedAt  time.Time          `bson:"created_at" json:"created_at"`
}

// EmailVerification represents an email verification attempt
type EmailVerification struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID    primitive.ObjectID `bson:"user_id" json:"user_id"`
	Email     string             `bson:"email" json:"email"`
	Code      string             `bson:"code" json:"code"` // 6-digit OTP
	Attempts  int                `bson:"attempts" json:"attempts"`
	Verified  bool               `bson:"verified" json:"verified"`
	ExpiresAt time.Time          `bson:"expires_at" json:"expires_at"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
}

// PasswordReset represents a password reset request
type PasswordReset struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID    primitive.ObjectID `bson:"user_id" json:"user_id"`
	Token     string             `bson:"token" json:"token"` // Hashed token
	Used      bool               `bson:"used" json:"used"`
	ExpiresAt time.Time          `bson:"expires_at" json:"expires_at"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
}

// LoginAttempt represents a login attempt for rate limiting
type LoginAttempt struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Email     string             `bson:"email" json:"email"`
	IPAddress string             `bson:"ip_address" json:"ip_address"`
	Success   bool               `bson:"success" json:"success"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
}

// NewRefreshToken creates a new refresh token
func NewRefreshToken(userID primitive.ObjectID, tokenHash, deviceID, deviceName, deviceType, ip, userAgent string, expiry time.Duration) *RefreshToken {
	now := time.Now()
	return &RefreshToken{
		ID:         primitive.NewObjectID(),
		UserID:     userID,
		Token:      tokenHash,
		DeviceID:   deviceID,
		DeviceName: deviceName,
		DeviceType: deviceType,
		IPAddress:  ip,
		UserAgent:  userAgent,
		IsRevoked:  false,
		LastUsedAt: now,
		ExpiresAt:  now.Add(expiry),
		CreatedAt:  now,
	}
}

// IsValid checks if the refresh token is valid
func (rt *RefreshToken) IsValid() bool {
	return !rt.IsRevoked && time.Now().Before(rt.ExpiresAt)
}

// Revoke revokes the refresh token
func (rt *RefreshToken) Revoke() {
	rt.IsRevoked = true
}

// UpdateLastUsed updates the last used timestamp
func (rt *RefreshToken) UpdateLastUsed() {
	rt.LastUsedAt = time.Now()
}

// NewEmailVerification creates a new email verification
func NewEmailVerification(userID primitive.ObjectID, email, code string) *EmailVerification {
	now := time.Now()
	return &EmailVerification{
		ID:        primitive.NewObjectID(),
		UserID:    userID,
		Email:     email,
		Code:      code,
		Attempts:  0,
		Verified:  false,
		ExpiresAt: now.Add(10 * time.Minute), // 10 minutes expiry
		CreatedAt: now,
	}
}

// IsValid checks if the verification is still valid
func (ev *EmailVerification) IsValid() bool {
	return !ev.Verified && ev.Attempts < 3 && time.Now().Before(ev.ExpiresAt)
}

// IsExpired checks if the verification has expired
func (ev *EmailVerification) IsExpired() bool {
	return time.Now().After(ev.ExpiresAt)
}

// IncrementAttempts increments the attempt counter
func (ev *EmailVerification) IncrementAttempts() {
	ev.Attempts++
}

// Verify marks the verification as successful
func (ev *EmailVerification) Verify() {
	ev.Verified = true
}

// NewPasswordReset creates a new password reset request
func NewPasswordReset(userID primitive.ObjectID, tokenHash string) *PasswordReset {
	now := time.Now()
	return &PasswordReset{
		ID:        primitive.NewObjectID(),
		UserID:    userID,
		Token:     tokenHash,
		Used:      false,
		ExpiresAt: now.Add(1 * time.Hour), // 1 hour expiry
		CreatedAt: now,
	}
}

// IsValid checks if the password reset is valid
func (pr *PasswordReset) IsValid() bool {
	return !pr.Used && time.Now().Before(pr.ExpiresAt)
}

// MarkAsUsed marks the password reset as used
func (pr *PasswordReset) MarkAsUsed() {
	pr.Used = true
}

// NewLoginAttempt creates a new login attempt record
func NewLoginAttempt(email, ip string, success bool) *LoginAttempt {
	return &LoginAttempt{
		ID:        primitive.NewObjectID(),
		Email:     email,
		IPAddress: ip,
		Success:   success,
		CreatedAt: time.Now(),
	}
}
