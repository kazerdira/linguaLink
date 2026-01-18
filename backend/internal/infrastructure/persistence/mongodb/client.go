package mongodb

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

// NewClient creates a new MongoDB client connection
func NewClient(uri string) (*mongo.Client, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOptions := options.Client().
		ApplyURI(uri).
		SetMaxPoolSize(100).
		SetMinPoolSize(10).
		SetMaxConnIdleTime(30 * time.Second).
		SetServerSelectionTimeout(5 * time.Second).
		SetRetryWrites(true).
		SetRetryReads(true)

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, err
	}

	// Ping to verify connection
	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		return nil, err
	}

	return client, nil
}

// CreateIndexes creates all necessary indexes for the database
func CreateIndexes(ctx context.Context, db *mongo.Database) error {
	// Users collection indexes
	usersCollection := db.Collection("users")
	_, err := usersCollection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: map[string]interface{}{"username": 1}, Options: options.Index().SetUnique(true)},
		{Keys: map[string]interface{}{"email": 1}, Options: options.Index().SetUnique(true)},
		{Keys: map[string]interface{}{"location.country": 1}},
		{Keys: map[string]interface{}{"last_active": -1}},
		{Keys: map[string]interface{}{"account_status": 1}},
	})
	if err != nil {
		return err
	}

	// Language profiles collection indexes
	langProfilesCollection := db.Collection("language_profiles")
	_, err = langProfilesCollection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: map[string]interface{}{"user_id": 1, "language_code": 1, "category": 1}},
		{Keys: map[string]interface{}{"language_code": 1, "category": 1}},
	})
	if err != nil {
		return err
	}

	// Connections collection indexes
	connectionsCollection := db.Collection("connections")
	_, err = connectionsCollection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: map[string]interface{}{"user_1_id": 1, "user_2_id": 1}, Options: options.Index().SetUnique(true)},
		{Keys: map[string]interface{}{"user_1_id": 1, "last_message_at": -1}},
		{Keys: map[string]interface{}{"user_2_id": 1, "last_message_at": -1}},
	})
	if err != nil {
		return err
	}

	// Connection requests collection indexes
	requestsCollection := db.Collection("connection_requests")
	_, err = requestsCollection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: map[string]interface{}{"receiver_id": 1, "status": 1}},
		{Keys: map[string]interface{}{"sender_id": 1, "status": 1}},
		{Keys: map[string]interface{}{"expires_at": 1}, Options: options.Index().SetExpireAfterSeconds(0)},
	})
	if err != nil {
		return err
	}

	// Chats collection indexes
	chatsCollection := db.Collection("chats")
	_, err = chatsCollection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: map[string]interface{}{"participants": 1, "last_message_at": -1}},
		{Keys: map[string]interface{}{"type": 1}},
		{Keys: map[string]interface{}{"connection_id": 1}},
		{Keys: map[string]interface{}{"group_id": 1}},
	})
	if err != nil {
		return err
	}

	// Messages collection indexes
	messagesCollection := db.Collection("messages")
	_, err = messagesCollection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: map[string]interface{}{"chat_id": 1, "created_at": -1}},
		{Keys: map[string]interface{}{"sender_id": 1}},
		{Keys: map[string]interface{}{"chat_id": 1, "status": 1}},
	})
	if err != nil {
		return err
	}

	// Groups collection indexes
	groupsCollection := db.Collection("groups")
	_, err = groupsCollection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: map[string]interface{}{"language_focus": 1, "is_public": 1}},
		{Keys: map[string]interface{}{"created_by": 1}},
		{Keys: map[string]interface{}{"invite_code": 1}, Options: options.Index().SetUnique(true).SetSparse(true)},
	})
	if err != nil {
		return err
	}

	// Group members collection indexes
	groupMembersCollection := db.Collection("group_members")
	_, err = groupMembersCollection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: map[string]interface{}{"group_id": 1, "user_id": 1}, Options: options.Index().SetUnique(true)},
		{Keys: map[string]interface{}{"user_id": 1, "role": 1}},
	})
	if err != nil {
		return err
	}

	// Notifications collection indexes
	notificationsCollection := db.Collection("notifications")
	_, err = notificationsCollection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: map[string]interface{}{"user_id": 1, "created_at": -1}},
		{Keys: map[string]interface{}{"user_id": 1, "read": 1}},
		{Keys: map[string]interface{}{"expires_at": 1}, Options: options.Index().SetExpireAfterSeconds(0)},
	})
	if err != nil {
		return err
	}

	// Refresh tokens collection indexes
	refreshTokensCollection := db.Collection("refresh_tokens")
	_, err = refreshTokensCollection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: map[string]interface{}{"user_id": 1}},
		{Keys: map[string]interface{}{"token": 1}},
		{Keys: map[string]interface{}{"expires_at": 1}, Options: options.Index().SetExpireAfterSeconds(0)},
	})
	if err != nil {
		return err
	}

	// Blocked users collection indexes
	blockedUsersCollection := db.Collection("blocked_users")
	_, err = blockedUsersCollection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: map[string]interface{}{"blocker_id": 1, "blocked_id": 1}, Options: options.Index().SetUnique(true)},
		{Keys: map[string]interface{}{"blocked_id": 1}},
	})
	if err != nil {
		return err
	}

	// Follows collection indexes
	followsCollection := db.Collection("follows")
	_, err = followsCollection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: map[string]interface{}{"follower_id": 1, "following_id": 1}, Options: options.Index().SetUnique(true)},
		{Keys: map[string]interface{}{"following_id": 1}},
	})
	if err != nil {
		return err
	}

	return nil
}
