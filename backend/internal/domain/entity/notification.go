package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// NotificationType represents the type of notification
type NotificationType string

const (
	NotificationTypeMessage            NotificationType = "message"
	NotificationTypeConnectionRequest  NotificationType = "connection_request"
	NotificationTypeConnectionAccepted NotificationType = "connection_accepted"
	NotificationTypeGroupInvite        NotificationType = "group_invite"
	NotificationTypeMention            NotificationType = "mention"
	NotificationTypeReaction           NotificationType = "reaction"
	NotificationTypeFollow             NotificationType = "follow"
	NotificationTypeEventReminder      NotificationType = "event_reminder"
	NotificationTypeAnnouncement       NotificationType = "announcement"
	NotificationTypeSystem             NotificationType = "system"
)

// NotificationPriority represents the priority of a notification
type NotificationPriority string

const (
	NotificationPriorityLow    NotificationPriority = "low"
	NotificationPriorityNormal NotificationPriority = "normal"
	NotificationPriorityHigh   NotificationPriority = "high"
	NotificationPriorityUrgent NotificationPriority = "urgent"
)

// Notification represents a notification to a user
type Notification struct {
	ID        primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	UserID    primitive.ObjectID   `bson:"user_id" json:"user_id"`
	Type      NotificationType     `bson:"type" json:"type"`
	Title     string               `bson:"title" json:"title"`
	Body      string               `bson:"body" json:"body"`
	IconURL   string               `bson:"icon_url" json:"icon_url"`
	Deeplink  string               `bson:"deeplink" json:"deeplink"`
	Data      map[string]any       `bson:"data" json:"data"`
	Priority  NotificationPriority `bson:"priority" json:"priority"`
	Read      bool                 `bson:"read" json:"read"`
	CreatedAt time.Time            `bson:"created_at" json:"created_at"`
	ExpiresAt *time.Time           `bson:"expires_at,omitempty" json:"expires_at,omitempty"`
}

// DeviceToken represents a device's push notification token
type DeviceToken struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID     primitive.ObjectID `bson:"user_id" json:"user_id"`
	Token      string             `bson:"token" json:"token"`
	DeviceID   string             `bson:"device_id" json:"device_id"`
	DeviceType string             `bson:"device_type" json:"device_type"` // "android", "ios", "web"
	DeviceName string             `bson:"device_name" json:"device_name"`
	IsActive   bool               `bson:"is_active" json:"is_active"`
	LastUsedAt time.Time          `bson:"last_used_at" json:"last_used_at"`
	CreatedAt  time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt  time.Time          `bson:"updated_at" json:"updated_at"`
}

// NewNotification creates a new notification
func NewNotification(userID primitive.ObjectID, notifType NotificationType, title, body string) *Notification {
	return &Notification{
		ID:        primitive.NewObjectID(),
		UserID:    userID,
		Type:      notifType,
		Title:     title,
		Body:      body,
		Priority:  NotificationPriorityNormal,
		Read:      false,
		Data:      make(map[string]any),
		CreatedAt: time.Now(),
	}
}

// WithDeeplink sets the notification deeplink
func (n *Notification) WithDeeplink(deeplink string) *Notification {
	n.Deeplink = deeplink
	return n
}

// WithData adds data to the notification
func (n *Notification) WithData(key string, value any) *Notification {
	n.Data[key] = value
	return n
}

// WithPriority sets the notification priority
func (n *Notification) WithPriority(priority NotificationPriority) *Notification {
	n.Priority = priority
	return n
}

// WithExpiry sets the notification expiry
func (n *Notification) WithExpiry(duration time.Duration) *Notification {
	expiry := time.Now().Add(duration)
	n.ExpiresAt = &expiry
	return n
}

// MarkAsRead marks the notification as read
func (n *Notification) MarkAsRead() {
	n.Read = true
}

// IsExpired checks if the notification has expired
func (n *Notification) IsExpired() bool {
	if n.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*n.ExpiresAt)
}

// NewDeviceToken creates a new device token
func NewDeviceToken(userID primitive.ObjectID, token, deviceID, deviceType, deviceName string) *DeviceToken {
	now := time.Now()
	return &DeviceToken{
		ID:         primitive.NewObjectID(),
		UserID:     userID,
		Token:      token,
		DeviceID:   deviceID,
		DeviceType: deviceType,
		DeviceName: deviceName,
		IsActive:   true,
		LastUsedAt: now,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
}

// Deactivate deactivates the device token
func (dt *DeviceToken) Deactivate() {
	dt.IsActive = false
	dt.UpdatedAt = time.Now()
}

// UpdateLastUsed updates the last used timestamp
func (dt *DeviceToken) UpdateLastUsed() {
	dt.LastUsedAt = time.Now()
	dt.UpdatedAt = time.Now()
}
