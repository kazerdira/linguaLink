package fixtures

import (
	"fmt"
	"time"

	"github.com/lingualink/backend/internal/domain/entity"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

// CreateTestUser creates a user for testing with default values
func CreateTestUser(username, email, password string) *entity.User {
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost) // Use MinCost for faster tests

	user := entity.NewUser(username, email, string(hash))
	user.DisplayName = username
	user.EmailVerified = false
	user.ProfileCompletion = 20
	user.Location = entity.Location{
		Country:  "US",
		Timezone: "America/New_York",
	}

	return user
}

// CreateVerifiedTestUser creates a verified user for testing
func CreateVerifiedTestUser(username, email, password string) *entity.User {
	user := CreateTestUser(username, email, password)
	user.EmailVerified = true
	user.ProfileCompletion = 50
	return user
}

// CreateTestUsers creates multiple test users
func CreateTestUsers(count int) []*entity.User {
	users := make([]*entity.User, count)
	for i := 0; i < count; i++ {
		users[i] = CreateTestUser(
			fmt.Sprintf("user%d", i+1),
			fmt.Sprintf("user%d@example.com", i+1),
			"Password123!",
		)
	}
	return users
}

// CreateTestConnection creates a connection between two users
func CreateTestConnection(user1ID, user2ID primitive.ObjectID) *entity.Connection {
	chatID := primitive.NewObjectID()
	conn := &entity.Connection{
		ID:                 primitive.NewObjectID(),
		User1ID:            user1ID,
		User2ID:            user2ID,
		LanguageFocus:      "en",
		ChatID:             &chatID,
		ConnectedAt:        time.Now(),
		ConnectionStrength: 50,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}
	return conn
}

// CreateTestConnectionRequest creates a connection request
func CreateTestConnectionRequest(senderID, receiverID primitive.ObjectID) *entity.ConnectionRequest {
	return &entity.ConnectionRequest{
		ID:            primitive.NewObjectID(),
		SenderID:      senderID,
		ReceiverID:    receiverID,
		Message:       "Hi! I'd like to practice English with you.",
		LanguageFocus: "en",
		Status:        entity.ConnectionRequestPending,
		CreatedAt:     time.Now(),
		ExpiresAt:     time.Now().Add(7 * 24 * time.Hour), // 7 days
	}
}

// CreateTestMessage creates a test message
func CreateTestMessage(chatID, senderID primitive.ObjectID, content string) *entity.Message {
	return entity.NewMessage(chatID, senderID, entity.MessageTypeText, content)
}

// CreateTestChat creates a one-on-one chat
func CreateTestChat(user1ID, user2ID, connectionID primitive.ObjectID) *entity.Chat {
	return entity.NewOneOnOneChat(user1ID, user2ID, connectionID)
}

// CreateTestGroup creates a test group
func CreateTestGroup(creatorID primitive.ObjectID, name, languageFocus string) *entity.Group {
	chatID := primitive.NewObjectID()
	return &entity.Group{
		ID:            primitive.NewObjectID(),
		Name:          name,
		Description:   "Test group for " + languageFocus + " learners",
		LanguageFocus: languageFocus,
		Category:      entity.GroupCategoryConversation,
		CreatedBy:     creatorID,
		MemberCount:   1,
		MaxMembers:    50,
		IsPublic:      true,
		ChatID:        chatID,
		Settings: entity.GroupSettings{
			AllowMemberInvites:      true,
			OnlyAdminsCanPost:       false,
			MessageApprovalRequired: false,
			AllowPolls:              true,
			AllowFileSharing:        true,
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// CreateTestLanguageProfile creates a language profile
func CreateTestLanguageProfile(userID primitive.ObjectID, languageCode string, category entity.LanguageCategory, proficiency entity.Proficiency) *entity.LanguageProfile {
	return &entity.LanguageProfile{
		ID:           primitive.NewObjectID(),
		UserID:       userID,
		LanguageCode: languageCode,
		Category:     category,
		Proficiency:  proficiency,
		Since:        time.Now().Add(-365 * 24 * time.Hour), // Started 1 year ago
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
}

// CreateTestRefreshToken creates a refresh token for testing
func CreateTestRefreshToken(userID primitive.ObjectID, deviceID string) *entity.RefreshToken {
	return entity.NewRefreshToken(
		userID,
		"hashed-token-"+deviceID,
		deviceID,
		"Test Device",
		"web",
		"127.0.0.1",
		"Mozilla/5.0 (Test)",
		30*24*time.Hour, // 30 days
	)
}

// GenerateInviteCode generates a random invite code for groups
func GenerateInviteCode() string {
	// Simple implementation for testing
	return fmt.Sprintf("TEST%d", time.Now().Unix())
}

// UserBuilder provides a fluent interface for building test users
type UserBuilder struct {
	user *entity.User
}

// NewUserBuilder creates a new UserBuilder with default values
func NewUserBuilder() *UserBuilder {
	return &UserBuilder{
		user: CreateTestUser("testuser", "test@example.com", "Password123!"),
	}
}

// WithID sets the user ID
func (b *UserBuilder) WithID(id primitive.ObjectID) *UserBuilder {
	b.user.ID = id
	return b
}

// WithUsername sets the username
func (b *UserBuilder) WithUsername(username string) *UserBuilder {
	b.user.Username = username
	return b
}

// WithEmail sets the email
func (b *UserBuilder) WithEmail(email string) *UserBuilder {
	b.user.Email = email
	return b
}

// WithPassword sets the password hash
func (b *UserBuilder) WithPassword(password string) *UserBuilder {
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	b.user.PasswordHash = string(hash)
	return b
}

// Verified marks the user as email verified
func (b *UserBuilder) Verified() *UserBuilder {
	b.user.EmailVerified = true
	return b
}

// WithProfileCompletion sets profile completion percentage
func (b *UserBuilder) WithProfileCompletion(completion int) *UserBuilder {
	b.user.ProfileCompletion = completion
	return b
}

// WithDisplayName sets the display name
func (b *UserBuilder) WithDisplayName(displayName string) *UserBuilder {
	b.user.DisplayName = displayName
	return b
}

// WithBio sets the bio
func (b *UserBuilder) WithBio(bio string) *UserBuilder {
	b.user.Bio = bio
	return b
}

// WithLocation sets the location
func (b *UserBuilder) WithLocation(country, timezone string) *UserBuilder {
	b.user.Location = entity.Location{
		Country:  country,
		Timezone: timezone,
	}
	return b
}

// WithAccountStatus sets the account status
func (b *UserBuilder) WithAccountStatus(status entity.AccountStatus) *UserBuilder {
	b.user.AccountStatus = status
	return b
}

// Build returns the constructed user
func (b *UserBuilder) Build() *entity.User {
	return b.user
}

// MessageBuilder provides a fluent interface for building test messages
type MessageBuilder struct {
	message *entity.Message
}

// NewMessageBuilder creates a new MessageBuilder
func NewMessageBuilder(chatID, senderID primitive.ObjectID) *MessageBuilder {
	return &MessageBuilder{
		message: CreateTestMessage(chatID, senderID, "Test message"),
	}
}

// WithContent sets the message content
func (b *MessageBuilder) WithContent(content string) *MessageBuilder {
	b.message.Content = content
	return b
}

// WithType sets the message type
func (b *MessageBuilder) WithType(msgType entity.MessageType) *MessageBuilder {
	b.message.Type = msgType
	return b
}

// WithReplyTo sets the reply reference
func (b *MessageBuilder) WithReplyTo(replyToID primitive.ObjectID) *MessageBuilder {
	b.message.ReplyToID = &replyToID
	return b
}

// WithReaction adds a reaction
func (b *MessageBuilder) WithReaction(userID primitive.ObjectID, emoji string) *MessageBuilder {
	b.message.Reactions = append(b.message.Reactions, entity.Reaction{
		UserID:    userID,
		Emoji:     emoji,
		CreatedAt: time.Now(),
	})
	return b
}

// AsEdited marks the message as edited
func (b *MessageBuilder) AsEdited() *MessageBuilder {
	now := time.Now()
	b.message.EditedAt = &now
	b.message.EditCount = 1
	return b
}

// Build returns the constructed message
func (b *MessageBuilder) Build() *entity.Message {
	return b.message
}
