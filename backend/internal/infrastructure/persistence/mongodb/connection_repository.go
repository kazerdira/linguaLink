package mongodb

import (
	"context"
	"time"

	"github.com/lingualink/backend/internal/domain/entity"
	"github.com/lingualink/backend/internal/domain/repository"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Connection Request Repository
type connectionRequestRepository struct {
	collection *mongo.Collection
}

func NewConnectionRequestRepository(db *mongo.Database) repository.ConnectionRequestRepository {
	return &connectionRequestRepository{collection: db.Collection("connection_requests")}
}

func (r *connectionRequestRepository) Create(ctx context.Context, request *entity.ConnectionRequest) error {
	request.ID = primitive.NewObjectID()
	request.CreatedAt = time.Now()
	_, err := r.collection.InsertOne(ctx, request)
	return err
}

func (r *connectionRequestRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*entity.ConnectionRequest, error) {
	var request entity.ConnectionRequest
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&request)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &request, err
}

func (r *connectionRequestRepository) GetPendingByReceiverID(ctx context.Context, receiverID primitive.ObjectID, limit, offset int) ([]*entity.ConnectionRequest, error) {
	opts := options.Find().SetSkip(int64(offset)).SetLimit(int64(limit)).SetSort(bson.D{{Key: "created_at", Value: -1}})
	cursor, err := r.collection.Find(ctx, bson.M{"receiver_id": receiverID, "status": entity.ConnectionRequestPending}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var requests []*entity.ConnectionRequest
	return requests, cursor.All(ctx, &requests)
}

func (r *connectionRequestRepository) GetPendingSentByUserID(ctx context.Context, senderID primitive.ObjectID, limit, offset int) ([]*entity.ConnectionRequest, error) {
	opts := options.Find().SetSkip(int64(offset)).SetLimit(int64(limit)).SetSort(bson.D{{Key: "created_at", Value: -1}})
	cursor, err := r.collection.Find(ctx, bson.M{"sender_id": senderID, "status": entity.ConnectionRequestPending}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var requests []*entity.ConnectionRequest
	return requests, cursor.All(ctx, &requests)
}

func (r *connectionRequestRepository) GetBySenderAndReceiver(ctx context.Context, senderID, receiverID primitive.ObjectID) (*entity.ConnectionRequest, error) {
	var request entity.ConnectionRequest
	err := r.collection.FindOne(ctx, bson.M{"sender_id": senderID, "receiver_id": receiverID}).Decode(&request)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &request, err
}

func (r *connectionRequestRepository) GetPendingBySenderAndReceiver(ctx context.Context, senderID, receiverID primitive.ObjectID) (*entity.ConnectionRequest, error) {
	var request entity.ConnectionRequest
	err := r.collection.FindOne(ctx, bson.M{
		"sender_id":   senderID,
		"receiver_id": receiverID,
		"status":      entity.ConnectionRequestPending,
	}).Decode(&request)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &request, err
}

func (r *connectionRequestRepository) CountPendingByReceiverID(ctx context.Context, receiverID primitive.ObjectID) (int64, error) {
	return r.collection.CountDocuments(ctx, bson.M{"receiver_id": receiverID, "status": entity.ConnectionRequestPending})
}

func (r *connectionRequestRepository) CountPendingBySenderID(ctx context.Context, senderID primitive.ObjectID) (int64, error) {
	return r.collection.CountDocuments(ctx, bson.M{"sender_id": senderID, "status": entity.ConnectionRequestPending})
}

func (r *connectionRequestRepository) UpdateStatus(ctx context.Context, id primitive.ObjectID, status entity.ConnectionRequestStatus) error {
	now := time.Now()
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"status": status, "responded_at": now}},
	)
	return err
}

func (r *connectionRequestRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (r *connectionRequestRepository) ExpirePendingRequests(ctx context.Context) (int64, error) {
	result, err := r.collection.UpdateMany(ctx,
		bson.M{"status": entity.ConnectionRequestPending, "expires_at": bson.M{"$lte": time.Now()}},
		bson.M{"$set": bson.M{"status": entity.ConnectionRequestExpired}},
	)
	if err != nil {
		return 0, err
	}
	return result.ModifiedCount, nil
}

func (r *connectionRequestRepository) CountSentToday(ctx context.Context, senderID primitive.ObjectID) (int64, error) {
	startOfDay := time.Now().Truncate(24 * time.Hour)
	return r.collection.CountDocuments(ctx, bson.M{"sender_id": senderID, "created_at": bson.M{"$gte": startOfDay}})
}

func (r *connectionRequestRepository) GetLastRequestToUser(ctx context.Context, senderID, receiverID primitive.ObjectID) (*entity.ConnectionRequest, error) {
	opts := options.FindOne().SetSort(bson.D{{Key: "created_at", Value: -1}})
	var request entity.ConnectionRequest
	err := r.collection.FindOne(ctx, bson.M{"sender_id": senderID, "receiver_id": receiverID}, opts).Decode(&request)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &request, err
}

// Connection Repository
type connectionRepository struct {
	collection *mongo.Collection
}

func NewConnectionRepository(db *mongo.Database) repository.ConnectionRepository {
	return &connectionRepository{collection: db.Collection("connections")}
}

func (r *connectionRepository) Create(ctx context.Context, connection *entity.Connection) error {
	connection.ID = primitive.NewObjectID()
	connection.CreatedAt = time.Now()
	connection.UpdatedAt = time.Now()
	_, err := r.collection.InsertOne(ctx, connection)
	return err
}

func (r *connectionRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*entity.Connection, error) {
	var connection entity.Connection
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&connection)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &connection, err
}

func (r *connectionRepository) GetByUsers(ctx context.Context, user1ID, user2ID primitive.ObjectID) (*entity.Connection, error) {
	var connection entity.Connection
	err := r.collection.FindOne(ctx, bson.M{
		"$or": []bson.M{
			{"user_1_id": user1ID, "user_2_id": user2ID},
			{"user_1_id": user2ID, "user_2_id": user1ID},
		},
	}).Decode(&connection)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &connection, err
}

func (r *connectionRepository) GetByUserID(ctx context.Context, userID primitive.ObjectID, limit, offset int) ([]*entity.Connection, error) {
	opts := options.Find().SetSkip(int64(offset)).SetLimit(int64(limit)).SetSort(bson.D{{Key: "last_message_at", Value: -1}})
	cursor, err := r.collection.Find(ctx, bson.M{
		"$or": []bson.M{{"user_1_id": userID}, {"user_2_id": userID}},
	}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var connections []*entity.Connection
	return connections, cursor.All(ctx, &connections)
}

func (r *connectionRepository) GetFavoritesByUserID(ctx context.Context, userID primitive.ObjectID) ([]*entity.Connection, error) {
	// This needs to join with connection_settings - simplified for now
	return r.GetByUserID(ctx, userID, 100, 0)
}

func (r *connectionRepository) AreConnected(ctx context.Context, user1ID, user2ID primitive.ObjectID) (bool, error) {
	count, err := r.collection.CountDocuments(ctx, bson.M{
		"$or": []bson.M{
			{"user_1_id": user1ID, "user_2_id": user2ID},
			{"user_1_id": user2ID, "user_2_id": user1ID},
		},
	})
	return count > 0, err
}

func (r *connectionRepository) CountByUserID(ctx context.Context, userID primitive.ObjectID) (int64, error) {
	return r.collection.CountDocuments(ctx, bson.M{
		"$or": []bson.M{{"user_1_id": userID}, {"user_2_id": userID}},
	})
}

func (r *connectionRepository) Update(ctx context.Context, connection *entity.Connection) error {
	connection.UpdatedAt = time.Now()
	_, err := r.collection.ReplaceOne(ctx, bson.M{"_id": connection.ID}, connection)
	return err
}

func (r *connectionRepository) IncrementMessageCount(ctx context.Context, id primitive.ObjectID) error {
	now := time.Now()
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$inc": bson.M{"total_messages": 1}, "$set": bson.M{"last_message_at": now, "updated_at": now}},
	)
	return err
}

func (r *connectionRepository) UpdateConnectionStrength(ctx context.Context, id primitive.ObjectID, strength int) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"connection_strength": strength, "updated_at": time.Now()}},
	)
	return err
}

func (r *connectionRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (r *connectionRepository) DeleteByUsers(ctx context.Context, user1ID, user2ID primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{
		"$or": []bson.M{
			{"user_1_id": user1ID, "user_2_id": user2ID},
			{"user_1_id": user2ID, "user_2_id": user1ID},
		},
	})
	return err
}

func (r *connectionRepository) GetMutualConnections(ctx context.Context, user1ID, user2ID primitive.ObjectID, limit int) ([]*entity.Connection, error) {
	// This is a complex query - simplified implementation
	return nil, nil
}

// Blocked User Repository
type blockedUserRepository struct {
	collection *mongo.Collection
}

func NewBlockedUserRepository(db *mongo.Database) repository.BlockedUserRepository {
	return &blockedUserRepository{collection: db.Collection("blocked_users")}
}

func (r *blockedUserRepository) Create(ctx context.Context, blocked *entity.BlockedUser) error {
	blocked.ID = primitive.NewObjectID()
	blocked.BlockedAt = time.Now()
	_, err := r.collection.InsertOne(ctx, blocked)
	return err
}

func (r *blockedUserRepository) GetByBlockerID(ctx context.Context, blockerID primitive.ObjectID, limit, offset int) ([]*entity.BlockedUser, error) {
	opts := options.Find().SetSkip(int64(offset)).SetLimit(int64(limit))
	cursor, err := r.collection.Find(ctx, bson.M{"blocker_id": blockerID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var blocked []*entity.BlockedUser
	return blocked, cursor.All(ctx, &blocked)
}

func (r *blockedUserRepository) IsBlocked(ctx context.Context, blockerID, blockedID primitive.ObjectID) (bool, error) {
	count, err := r.collection.CountDocuments(ctx, bson.M{"blocker_id": blockerID, "blocked_id": blockedID})
	return count > 0, err
}

func (r *blockedUserRepository) IsBlockedEitherWay(ctx context.Context, user1ID, user2ID primitive.ObjectID) (bool, error) {
	count, err := r.collection.CountDocuments(ctx, bson.M{
		"$or": []bson.M{
			{"blocker_id": user1ID, "blocked_id": user2ID},
			{"blocker_id": user2ID, "blocked_id": user1ID},
		},
	})
	return count > 0, err
}

func (r *blockedUserRepository) Delete(ctx context.Context, blockerID, blockedID primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"blocker_id": blockerID, "blocked_id": blockedID})
	return err
}

func (r *blockedUserRepository) CountByBlockerID(ctx context.Context, blockerID primitive.ObjectID) (int64, error) {
	return r.collection.CountDocuments(ctx, bson.M{"blocker_id": blockerID})
}

// Follow Repository
type followRepository struct {
	collection *mongo.Collection
}

func NewFollowRepository(db *mongo.Database) repository.FollowRepository {
	return &followRepository{collection: db.Collection("follows")}
}

func (r *followRepository) Create(ctx context.Context, follow *entity.Follow) error {
	follow.ID = primitive.NewObjectID()
	follow.CreatedAt = time.Now()
	_, err := r.collection.InsertOne(ctx, follow)
	return err
}

func (r *followRepository) GetFollowers(ctx context.Context, userID primitive.ObjectID, limit, offset int) ([]*entity.Follow, error) {
	opts := options.Find().SetSkip(int64(offset)).SetLimit(int64(limit)).SetSort(bson.D{{Key: "created_at", Value: -1}})
	cursor, err := r.collection.Find(ctx, bson.M{"following_id": userID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var follows []*entity.Follow
	return follows, cursor.All(ctx, &follows)
}

func (r *followRepository) GetFollowing(ctx context.Context, userID primitive.ObjectID, limit, offset int) ([]*entity.Follow, error) {
	opts := options.Find().SetSkip(int64(offset)).SetLimit(int64(limit)).SetSort(bson.D{{Key: "created_at", Value: -1}})
	cursor, err := r.collection.Find(ctx, bson.M{"follower_id": userID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var follows []*entity.Follow
	return follows, cursor.All(ctx, &follows)
}

func (r *followRepository) IsFollowing(ctx context.Context, followerID, followingID primitive.ObjectID) (bool, error) {
	count, err := r.collection.CountDocuments(ctx, bson.M{"follower_id": followerID, "following_id": followingID})
	return count > 0, err
}

func (r *followRepository) AreMutualFollowers(ctx context.Context, user1ID, user2ID primitive.ObjectID) (bool, error) {
	count, err := r.collection.CountDocuments(ctx, bson.M{
		"$or": []bson.M{
			{"follower_id": user1ID, "following_id": user2ID},
			{"follower_id": user2ID, "following_id": user1ID},
		},
	})
	return count >= 2, err
}

func (r *followRepository) Delete(ctx context.Context, followerID, followingID primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"follower_id": followerID, "following_id": followingID})
	return err
}

func (r *followRepository) CountFollowers(ctx context.Context, userID primitive.ObjectID) (int64, error) {
	return r.collection.CountDocuments(ctx, bson.M{"following_id": userID})
}

func (r *followRepository) CountFollowing(ctx context.Context, userID primitive.ObjectID) (int64, error) {
	return r.collection.CountDocuments(ctx, bson.M{"follower_id": userID})
}

func (r *followRepository) GetNewFollowersSince(ctx context.Context, userID primitive.ObjectID, since time.Time) ([]*entity.Follow, error) {
	cursor, err := r.collection.Find(ctx, bson.M{"following_id": userID, "created_at": bson.M{"$gte": since}})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var follows []*entity.Follow
	return follows, cursor.All(ctx, &follows)
}

// Connection Settings Repository
type connectionSettingsRepository struct {
	collection *mongo.Collection
}

func NewConnectionSettingsRepository(db *mongo.Database) repository.ConnectionSettingsRepository {
	return &connectionSettingsRepository{collection: db.Collection("connection_settings")}
}

func (r *connectionSettingsRepository) Create(ctx context.Context, settings *entity.ConnectionSettings) error {
	settings.ID = primitive.NewObjectID()
	settings.UpdatedAt = time.Now()
	_, err := r.collection.InsertOne(ctx, settings)
	return err
}

func (r *connectionSettingsRepository) GetByConnectionAndUser(ctx context.Context, connectionID, userID primitive.ObjectID) (*entity.ConnectionSettings, error) {
	var settings entity.ConnectionSettings
	err := r.collection.FindOne(ctx, bson.M{"connection_id": connectionID, "user_id": userID}).Decode(&settings)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &settings, err
}

func (r *connectionSettingsRepository) Update(ctx context.Context, settings *entity.ConnectionSettings) error {
	settings.UpdatedAt = time.Now()
	_, err := r.collection.ReplaceOne(ctx, bson.M{"_id": settings.ID}, settings)
	return err
}

func (r *connectionSettingsRepository) SetFavorite(ctx context.Context, connectionID, userID primitive.ObjectID, isFavorite bool) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"connection_id": connectionID, "user_id": userID},
		bson.M{"$set": bson.M{"is_favorite": isFavorite, "updated_at": time.Now()}},
	)
	return err
}

func (r *connectionSettingsRepository) UpdateNotes(ctx context.Context, connectionID, userID primitive.ObjectID, notes string) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"connection_id": connectionID, "user_id": userID},
		bson.M{"$set": bson.M{"notes": notes, "updated_at": time.Now()}},
	)
	return err
}

func (r *connectionSettingsRepository) Delete(ctx context.Context, connectionID, userID primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"connection_id": connectionID, "user_id": userID})
	return err
}
