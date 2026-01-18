package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// AccountStatus represents the status of a user account
type AccountStatus string

const (
	AccountStatusActive      AccountStatus = "active"
	AccountStatusSuspended   AccountStatus = "suspended"
	AccountStatusDeactivated AccountStatus = "deactivated"
)

// User represents a user in the system
type User struct {
	ID                primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Username          string             `bson:"username" json:"username"`
	Email             string             `bson:"email" json:"email"`
	PasswordHash      string             `bson:"password_hash" json:"-"`
	DisplayName       string             `bson:"display_name" json:"display_name"`
	Bio               string             `bson:"bio" json:"bio"`
	ProfilePictureURL string             `bson:"profile_picture_url" json:"profile_picture_url"`
	NativeLanguage    string             `bson:"native_language" json:"native_language"`
	LearningLanguages []string           `bson:"learning_languages" json:"learning_languages"`
	FluencyLevels     map[string]string  `bson:"fluency_levels" json:"fluency_levels"`
	Interests         []string           `bson:"interests" json:"interests"`
	Location          Location           `bson:"location" json:"location"`
	AgeVerified       bool               `bson:"age_verified" json:"age_verified"`
	EmailVerified     bool               `bson:"email_verified" json:"email_verified"`
	PhoneVerified     bool               `bson:"phone_verified" json:"phone_verified"`
	AccountStatus     AccountStatus      `bson:"account_status" json:"account_status"`
	ProfileCompletion int                `bson:"profile_completion" json:"profile_completion"`
	PrivacySettings   PrivacySettings    `bson:"privacy_settings" json:"privacy_settings"`
	NotificationPrefs NotificationPrefs  `bson:"notification_prefs" json:"notification_prefs"`
	CreatedAt         time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt         time.Time          `bson:"updated_at" json:"updated_at"`
	LastActive        time.Time          `bson:"last_active" json:"last_active"`
}

// Location represents a user's location
type Location struct {
	Country  string `bson:"country" json:"country"`
	Timezone string `bson:"timezone" json:"timezone"`
}

// PrivacySettings contains all privacy-related settings for a user
type PrivacySettings struct {
	ProfileVisibility      Visibility `bson:"profile_visibility" json:"profile_visibility"`
	OnlineStatusVisibility Visibility `bson:"online_status_visibility" json:"online_status_visibility"`
	LastSeenVisibility     Visibility `bson:"last_seen_visibility" json:"last_seen_visibility"`
	AvailabilityVisibility Visibility `bson:"availability_visibility" json:"availability_visibility"`
	ConnectionsVisibility  Visibility `bson:"connections_visibility" json:"connections_visibility"`
	SendSeenReceipts       bool       `bson:"send_seen_receipts" json:"send_seen_receipts"`
	SendTypingIndicator    bool       `bson:"send_typing_indicator" json:"send_typing_indicator"`
	AllowMessageForwarding bool       `bson:"allow_message_forwarding" json:"allow_message_forwarding"`
}

// Visibility represents who can see certain information
type Visibility string

const (
	VisibilityEveryone        Visibility = "everyone"
	VisibilityConnectionsOnly Visibility = "connections"
	VisibilityNobody          Visibility = "nobody"
)

// NotificationPrefs contains notification preferences
type NotificationPrefs struct {
	PushEnabled    bool `bson:"push_enabled" json:"push_enabled"`
	EmailEnabled   bool `bson:"email_enabled" json:"email_enabled"`
	MessageSound   bool `bson:"message_sound" json:"message_sound"`
	MentionSound   bool `bson:"mention_sound" json:"mention_sound"`
	ConnectionReqs bool `bson:"connection_reqs" json:"connection_reqs"`
	GroupInvites   bool `bson:"group_invites" json:"group_invites"`
}

// NewUser creates a new user with default settings
func NewUser(username, email, passwordHash string) *User {
	now := time.Now()
	return &User{
		ID:                primitive.NewObjectID(),
		Username:          username,
		Email:             email,
		PasswordHash:      passwordHash,
		LearningLanguages: []string{},
		FluencyLevels:     map[string]string{},
		Interests:         []string{},
		AccountStatus:     AccountStatusActive,
		PrivacySettings: PrivacySettings{
			ProfileVisibility:      VisibilityEveryone,
			OnlineStatusVisibility: VisibilityEveryone,
			LastSeenVisibility:     VisibilityEveryone,
			AvailabilityVisibility: VisibilityConnectionsOnly,
			ConnectionsVisibility:  VisibilityConnectionsOnly,
			SendSeenReceipts:       true,
			SendTypingIndicator:    true,
			AllowMessageForwarding: true,
		},
		NotificationPrefs: NotificationPrefs{
			PushEnabled:    true,
			EmailEnabled:   true,
			MessageSound:   true,
			MentionSound:   true,
			ConnectionReqs: true,
			GroupInvites:   true,
		},
		CreatedAt:  now,
		UpdatedAt:  now,
		LastActive: now,
	}
}

// UpdateLastActive updates the user's last active timestamp
func (u *User) UpdateLastActive() {
	u.LastActive = time.Now()
	u.UpdatedAt = time.Now()
}

// CalculateProfileCompletion calculates profile completion percentage
func (u *User) CalculateProfileCompletion() int {
	completion := 0
	total := 10

	if u.DisplayName != "" {
		completion++
	}
	if u.Bio != "" {
		completion++
	}
	if u.ProfilePictureURL != "" {
		completion++
	}
	if u.NativeLanguage != "" {
		completion++
	}
	if len(u.LearningLanguages) > 0 {
		completion++
	}
	if u.Location.Country != "" {
		completion++
	}
	if u.Location.Timezone != "" {
		completion++
	}
	if u.EmailVerified {
		completion++
	}
	if u.PhoneVerified {
		completion++
	}
	if u.AgeVerified {
		completion++
	}

	u.ProfileCompletion = (completion * 100) / total
	return u.ProfileCompletion
}

// IsActive returns true if the user account is active
func (u *User) IsActive() bool {
	return u.AccountStatus == AccountStatusActive
}

// CanBeSeenBy checks if this user's profile can be seen by another user
func (u *User) CanBeSeenBy(viewerID primitive.ObjectID, isConnected bool) bool {
	switch u.PrivacySettings.ProfileVisibility {
	case VisibilityEveryone:
		return true
	case VisibilityConnectionsOnly:
		return isConnected
	case VisibilityNobody:
		return u.ID == viewerID
	default:
		return false
	}
}
