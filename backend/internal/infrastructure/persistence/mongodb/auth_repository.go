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

// Auth Repository
type authRepository struct {
	refreshTokens      *mongo.Collection
	emailVerifications *mongo.Collection
	passwordResets     *mongo.Collection
	loginAttempts      *mongo.Collection
}

func NewAuthRepository(db *mongo.Database) repository.AuthRepository {
	return &authRepository{
		refreshTokens:      db.Collection("refresh_tokens"),
		emailVerifications: db.Collection("email_verifications"),
		passwordResets:     db.Collection("password_resets"),
		loginAttempts:      db.Collection("login_attempts"),
	}
}

// Refresh Token operations
func (r *authRepository) CreateRefreshToken(ctx context.Context, token *entity.RefreshToken) error {
	token.ID = primitive.NewObjectID()
	_, err := r.refreshTokens.InsertOne(ctx, token)
	return err
}

func (r *authRepository) GetRefreshToken(ctx context.Context, tokenHash string) (*entity.RefreshToken, error) {
	var token entity.RefreshToken
	err := r.refreshTokens.FindOne(ctx, bson.M{"token": tokenHash}).Decode(&token)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &token, err
}

func (r *authRepository) GetRefreshTokensByUserID(ctx context.Context, userID primitive.ObjectID) ([]*entity.RefreshToken, error) {
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: 1}})
	cursor, err := r.refreshTokens.Find(ctx, bson.M{"user_id": userID, "is_revoked": false}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var tokens []*entity.RefreshToken
	return tokens, cursor.All(ctx, &tokens)
}

func (r *authRepository) UpdateRefreshTokenLastUsed(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.refreshTokens.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"last_used_at": time.Now()}},
	)
	return err
}

func (r *authRepository) RevokeRefreshToken(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.refreshTokens.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"is_revoked": true}},
	)
	return err
}

func (r *authRepository) RevokeAllRefreshTokens(ctx context.Context, userID primitive.ObjectID) error {
	_, err := r.refreshTokens.UpdateMany(ctx,
		bson.M{"user_id": userID},
		bson.M{"$set": bson.M{"is_revoked": true}},
	)
	return err
}

func (r *authRepository) RevokeRefreshTokenByDeviceID(ctx context.Context, userID primitive.ObjectID, deviceID string) error {
	_, err := r.refreshTokens.UpdateMany(ctx,
		bson.M{"user_id": userID, "device_id": deviceID},
		bson.M{"$set": bson.M{"is_revoked": true}},
	)
	return err
}

func (r *authRepository) DeleteExpiredRefreshTokens(ctx context.Context) (int64, error) {
	result, err := r.refreshTokens.DeleteMany(ctx, bson.M{"expires_at": bson.M{"$lte": time.Now()}})
	if err != nil {
		return 0, err
	}
	return result.DeletedCount, nil
}

func (r *authRepository) CountActiveRefreshTokens(ctx context.Context, userID primitive.ObjectID) (int64, error) {
	return r.refreshTokens.CountDocuments(ctx, bson.M{
		"user_id":    userID,
		"is_revoked": false,
		"expires_at": bson.M{"$gt": time.Now()},
	})
}

// Email Verification operations
func (r *authRepository) CreateEmailVerification(ctx context.Context, verification *entity.EmailVerification) error {
	verification.ID = primitive.NewObjectID()
	_, err := r.emailVerifications.InsertOne(ctx, verification)
	return err
}

func (r *authRepository) GetEmailVerification(ctx context.Context, userID primitive.ObjectID, code string) (*entity.EmailVerification, error) {
	var verification entity.EmailVerification
	err := r.emailVerifications.FindOne(ctx, bson.M{
		"user_id":    userID,
		"code":       code,
		"verified":   false,
		"expires_at": bson.M{"$gt": time.Now()},
	}).Decode(&verification)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &verification, err
}

func (r *authRepository) GetActiveEmailVerification(ctx context.Context, userID primitive.ObjectID) (*entity.EmailVerification, error) {
	var verification entity.EmailVerification
	err := r.emailVerifications.FindOne(ctx, bson.M{
		"user_id":    userID,
		"verified":   false,
		"expires_at": bson.M{"$gt": time.Now()},
	}).Decode(&verification)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &verification, err
}

func (r *authRepository) IncrementVerificationAttempts(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.emailVerifications.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$inc": bson.M{"attempts": 1}},
	)
	return err
}

func (r *authRepository) MarkVerificationComplete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.emailVerifications.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"verified": true}},
	)
	return err
}

func (r *authRepository) DeleteEmailVerifications(ctx context.Context, userID primitive.ObjectID) error {
	_, err := r.emailVerifications.DeleteMany(ctx, bson.M{"user_id": userID})
	return err
}

func (r *authRepository) DeleteExpiredEmailVerifications(ctx context.Context) (int64, error) {
	result, err := r.emailVerifications.DeleteMany(ctx, bson.M{"expires_at": bson.M{"$lte": time.Now()}})
	if err != nil {
		return 0, err
	}
	return result.DeletedCount, nil
}

// Password Reset operations
func (r *authRepository) CreatePasswordReset(ctx context.Context, reset *entity.PasswordReset) error {
	reset.ID = primitive.NewObjectID()
	_, err := r.passwordResets.InsertOne(ctx, reset)
	return err
}

func (r *authRepository) GetPasswordReset(ctx context.Context, tokenHash string) (*entity.PasswordReset, error) {
	var reset entity.PasswordReset
	err := r.passwordResets.FindOne(ctx, bson.M{
		"token":      tokenHash,
		"used":       false,
		"expires_at": bson.M{"$gt": time.Now()},
	}).Decode(&reset)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &reset, err
}

func (r *authRepository) GetActivePasswordReset(ctx context.Context, userID primitive.ObjectID) (*entity.PasswordReset, error) {
	var reset entity.PasswordReset
	err := r.passwordResets.FindOne(ctx, bson.M{
		"user_id":    userID,
		"used":       false,
		"expires_at": bson.M{"$gt": time.Now()},
	}).Decode(&reset)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &reset, err
}

func (r *authRepository) MarkPasswordResetUsed(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.passwordResets.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"used": true}},
	)
	return err
}

func (r *authRepository) DeletePasswordResets(ctx context.Context, userID primitive.ObjectID) error {
	_, err := r.passwordResets.DeleteMany(ctx, bson.M{"user_id": userID})
	return err
}

func (r *authRepository) DeleteExpiredPasswordResets(ctx context.Context) (int64, error) {
	result, err := r.passwordResets.DeleteMany(ctx, bson.M{"expires_at": bson.M{"$lte": time.Now()}})
	if err != nil {
		return 0, err
	}
	return result.DeletedCount, nil
}

// Login Attempt tracking
func (r *authRepository) CreateLoginAttempt(ctx context.Context, attempt *entity.LoginAttempt) error {
	attempt.ID = primitive.NewObjectID()
	_, err := r.loginAttempts.InsertOne(ctx, attempt)
	return err
}

func (r *authRepository) CountFailedLoginAttempts(ctx context.Context, email string, since time.Time) (int64, error) {
	return r.loginAttempts.CountDocuments(ctx, bson.M{
		"email":      email,
		"success":    false,
		"created_at": bson.M{"$gte": since},
	})
}

func (r *authRepository) CountFailedLoginAttemptsByIP(ctx context.Context, ip string, since time.Time) (int64, error) {
	return r.loginAttempts.CountDocuments(ctx, bson.M{
		"ip_address": ip,
		"success":    false,
		"created_at": bson.M{"$gte": since},
	})
}

func (r *authRepository) DeleteOldLoginAttempts(ctx context.Context, before time.Time) (int64, error) {
	result, err := r.loginAttempts.DeleteMany(ctx, bson.M{"created_at": bson.M{"$lt": before}})
	if err != nil {
		return 0, err
	}
	return result.DeletedCount, nil
}

// Notification Repository
type notificationRepository struct {
	collection *mongo.Collection
}

func NewNotificationRepository(db *mongo.Database) repository.NotificationRepository {
	return &notificationRepository{collection: db.Collection("notifications")}
}

func (r *notificationRepository) Create(ctx context.Context, notification *entity.Notification) error {
	notification.ID = primitive.NewObjectID()
	_, err := r.collection.InsertOne(ctx, notification)
	return err
}

func (r *notificationRepository) CreateMany(ctx context.Context, notifications []*entity.Notification) error {
	docs := make([]interface{}, len(notifications))
	for i, n := range notifications {
		n.ID = primitive.NewObjectID()
		docs[i] = n
	}
	_, err := r.collection.InsertMany(ctx, docs)
	return err
}

func (r *notificationRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*entity.Notification, error) {
	var notification entity.Notification
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&notification)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &notification, err
}

func (r *notificationRepository) GetByUserID(ctx context.Context, userID primitive.ObjectID, limit, offset int) ([]*entity.Notification, error) {
	opts := options.Find().SetSkip(int64(offset)).SetLimit(int64(limit)).SetSort(bson.D{{Key: "created_at", Value: -1}})
	cursor, err := r.collection.Find(ctx, bson.M{"user_id": userID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var notifications []*entity.Notification
	return notifications, cursor.All(ctx, &notifications)
}

func (r *notificationRepository) GetUnreadByUserID(ctx context.Context, userID primitive.ObjectID, limit int) ([]*entity.Notification, error) {
	opts := options.Find().SetLimit(int64(limit)).SetSort(bson.D{{Key: "created_at", Value: -1}})
	cursor, err := r.collection.Find(ctx, bson.M{"user_id": userID, "read": false}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var notifications []*entity.Notification
	return notifications, cursor.All(ctx, &notifications)
}

func (r *notificationRepository) CountUnreadByUserID(ctx context.Context, userID primitive.ObjectID) (int64, error) {
	return r.collection.CountDocuments(ctx, bson.M{"user_id": userID, "read": false})
}

func (r *notificationRepository) MarkAsRead(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"read": true}},
	)
	return err
}

func (r *notificationRepository) MarkAllAsRead(ctx context.Context, userID primitive.ObjectID) error {
	_, err := r.collection.UpdateMany(ctx,
		bson.M{"user_id": userID, "read": false},
		bson.M{"$set": bson.M{"read": true}},
	)
	return err
}

func (r *notificationRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (r *notificationRepository) DeleteByUserID(ctx context.Context, userID primitive.ObjectID) error {
	_, err := r.collection.DeleteMany(ctx, bson.M{"user_id": userID})
	return err
}

func (r *notificationRepository) DeleteExpired(ctx context.Context) (int64, error) {
	result, err := r.collection.DeleteMany(ctx, bson.M{"expires_at": bson.M{"$lte": time.Now()}})
	if err != nil {
		return 0, err
	}
	return result.DeletedCount, nil
}

func (r *notificationRepository) DeleteOlderThan(ctx context.Context, userID primitive.ObjectID, before time.Time) (int64, error) {
	result, err := r.collection.DeleteMany(ctx, bson.M{"user_id": userID, "created_at": bson.M{"$lt": before}})
	if err != nil {
		return 0, err
	}
	return result.DeletedCount, nil
}

// Device Token Repository
type deviceTokenRepository struct {
	collection *mongo.Collection
}

func NewDeviceTokenRepository(db *mongo.Database) repository.DeviceTokenRepository {
	return &deviceTokenRepository{collection: db.Collection("device_tokens")}
}

func (r *deviceTokenRepository) Upsert(ctx context.Context, token *entity.DeviceToken) error {
	filter := bson.M{"user_id": token.UserID, "device_id": token.DeviceID}
	update := bson.M{"$set": token}
	opts := options.Update().SetUpsert(true)
	_, err := r.collection.UpdateOne(ctx, filter, update, opts)
	return err
}

func (r *deviceTokenRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*entity.DeviceToken, error) {
	var token entity.DeviceToken
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&token)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &token, err
}

func (r *deviceTokenRepository) GetByUserID(ctx context.Context, userID primitive.ObjectID) ([]*entity.DeviceToken, error) {
	cursor, err := r.collection.Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var tokens []*entity.DeviceToken
	return tokens, cursor.All(ctx, &tokens)
}

func (r *deviceTokenRepository) GetActiveByUserID(ctx context.Context, userID primitive.ObjectID) ([]*entity.DeviceToken, error) {
	cursor, err := r.collection.Find(ctx, bson.M{"user_id": userID, "is_active": true})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var tokens []*entity.DeviceToken
	return tokens, cursor.All(ctx, &tokens)
}

func (r *deviceTokenRepository) GetByDeviceID(ctx context.Context, userID primitive.ObjectID, deviceID string) (*entity.DeviceToken, error) {
	var token entity.DeviceToken
	err := r.collection.FindOne(ctx, bson.M{"user_id": userID, "device_id": deviceID}).Decode(&token)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &token, err
}

func (r *deviceTokenRepository) UpdateLastUsed(ctx context.Context, id primitive.ObjectID) error {
	now := time.Now()
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"last_used_at": now, "updated_at": now}},
	)
	return err
}

func (r *deviceTokenRepository) Deactivate(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"is_active": false, "updated_at": time.Now()}},
	)
	return err
}

func (r *deviceTokenRepository) DeactivateByUserID(ctx context.Context, userID primitive.ObjectID) error {
	_, err := r.collection.UpdateMany(ctx,
		bson.M{"user_id": userID},
		bson.M{"$set": bson.M{"is_active": false, "updated_at": time.Now()}},
	)
	return err
}

func (r *deviceTokenRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (r *deviceTokenRepository) DeleteByDeviceID(ctx context.Context, userID primitive.ObjectID, deviceID string) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"user_id": userID, "device_id": deviceID})
	return err
}

func (r *deviceTokenRepository) DeleteInactiveOlderThan(ctx context.Context, before time.Time) (int64, error) {
	result, err := r.collection.DeleteMany(ctx, bson.M{"is_active": false, "updated_at": bson.M{"$lt": before}})
	if err != nil {
		return 0, err
	}
	return result.DeletedCount, nil
}
