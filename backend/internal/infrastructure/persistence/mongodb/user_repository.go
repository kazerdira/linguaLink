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

type userRepository struct {
	collection *mongo.Collection
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *mongo.Database) repository.UserRepository {
	return &userRepository{
		collection: db.Collection("users"),
	}
}

func (r *userRepository) Create(ctx context.Context, user *entity.User) error {
	user.ID = primitive.NewObjectID()
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()
	_, err := r.collection.InsertOne(ctx, user)
	return err
}

func (r *userRepository) GetByID(ctx context.Context, id primitive.ObjectID) (*entity.User, error) {
	var user entity.User
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&user)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &user, err
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	var user entity.User
	err := r.collection.FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &user, err
}

func (r *userRepository) GetByUsername(ctx context.Context, username string) (*entity.User, error) {
	var user entity.User
	err := r.collection.FindOne(ctx, bson.M{"username": username}).Decode(&user)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &user, err
}

func (r *userRepository) GetByIDs(ctx context.Context, ids []primitive.ObjectID) ([]*entity.User, error) {
	cursor, err := r.collection.Find(ctx, bson.M{"_id": bson.M{"$in": ids}})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var users []*entity.User
	if err := cursor.All(ctx, &users); err != nil {
		return nil, err
	}
	return users, nil
}

func (r *userRepository) Update(ctx context.Context, user *entity.User) error {
	user.UpdatedAt = time.Now()
	_, err := r.collection.ReplaceOne(ctx, bson.M{"_id": user.ID}, user)
	return err
}

func (r *userRepository) UpdateLastActive(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{
			"last_active": time.Now(),
			"updated_at":  time.Now(),
		}},
	)
	return err
}

func (r *userRepository) UpdateProfileCompletion(ctx context.Context, id primitive.ObjectID, completion int) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{
			"profile_completion": completion,
			"updated_at":         time.Now(),
		}},
	)
	return err
}

func (r *userRepository) UpdatePrivacySettings(ctx context.Context, id primitive.ObjectID, settings entity.PrivacySettings) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{
			"privacy_settings": settings,
			"updated_at":       time.Now(),
		}},
	)
	return err
}

func (r *userRepository) UpdateNotificationPrefs(ctx context.Context, id primitive.ObjectID, prefs entity.NotificationPrefs) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{
			"notification_prefs": prefs,
			"updated_at":         time.Now(),
		}},
	)
	return err
}

func (r *userRepository) UpdateAccountStatus(ctx context.Context, id primitive.ObjectID, status entity.AccountStatus) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{
			"account_status": status,
			"updated_at":     time.Now(),
		}},
	)
	return err
}

func (r *userRepository) UpdatePassword(ctx context.Context, id primitive.ObjectID, passwordHash string) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{
			"password_hash": passwordHash,
			"updated_at":    time.Now(),
		}},
	)
	return err
}

func (r *userRepository) VerifyEmail(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{
			"email_verified": true,
			"updated_at":     time.Now(),
		}},
	)
	return err
}

func (r *userRepository) Delete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

func (r *userRepository) SoftDelete(ctx context.Context, id primitive.ObjectID) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{
			"account_status": entity.AccountStatusDeactivated,
			"updated_at":     time.Now(),
		}},
	)
	return err
}

func (r *userRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	count, err := r.collection.CountDocuments(ctx, bson.M{"email": email})
	return count > 0, err
}

func (r *userRepository) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	count, err := r.collection.CountDocuments(ctx, bson.M{"username": username})
	return count > 0, err
}

func (r *userRepository) Search(ctx context.Context, query string, limit, offset int) ([]*entity.User, int64, error) {
	filter := bson.M{
		"$or": []bson.M{
			{"username": bson.M{"$regex": query, "$options": "i"}},
			{"display_name": bson.M{"$regex": query, "$options": "i"}},
		},
		"account_status": entity.AccountStatusActive,
	}

	// Get total count
	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	// Get paginated results
	opts := options.Find().
		SetSkip(int64(offset)).
		SetLimit(int64(limit)).
		SetSort(bson.D{{Key: "last_active", Value: -1}})

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var users []*entity.User
	if err := cursor.All(ctx, &users); err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

func (r *userRepository) GetRecommendations(ctx context.Context, userID primitive.ObjectID, limit int) ([]*entity.User, error) {
	// Simple recommendation: get active users, excluding the requesting user
	filter := bson.M{
		"_id":            bson.M{"$ne": userID},
		"account_status": entity.AccountStatusActive,
		"email_verified": true,
	}

	opts := options.Find().
		SetLimit(int64(limit)).
		SetSort(bson.D{{Key: "last_active", Value: -1}})

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var users []*entity.User
	if err := cursor.All(ctx, &users); err != nil {
		return nil, err
	}

	return users, nil
}

// UserStreak Repository
type userStreakRepository struct {
	collection *mongo.Collection
}

func NewUserStreakRepository(db *mongo.Database) repository.UserStreakRepository {
	return &userStreakRepository{
		collection: db.Collection("user_streaks"),
	}
}

func (r *userStreakRepository) Create(ctx context.Context, streak *entity.UserStreak) error {
	streak.ID = primitive.NewObjectID()
	streak.LastActive = time.Now()
	_, err := r.collection.InsertOne(ctx, streak)
	return err
}

func (r *userStreakRepository) GetByUserID(ctx context.Context, userID primitive.ObjectID) ([]*entity.UserStreak, error) {
	cursor, err := r.collection.Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var streaks []*entity.UserStreak
	return streaks, cursor.All(ctx, &streaks)
}

func (r *userStreakRepository) GetByUserIDAndType(ctx context.Context, userID primitive.ObjectID, streakType entity.StreakType) (*entity.UserStreak, error) {
	var streak entity.UserStreak
	err := r.collection.FindOne(ctx, bson.M{"user_id": userID, "type": streakType}).Decode(&streak)
	if err == mongo.ErrNoDocuments {
		return nil, nil
	}
	return &streak, err
}

func (r *userStreakRepository) Update(ctx context.Context, streak *entity.UserStreak) error {
	streak.LastActive = time.Now()
	_, err := r.collection.ReplaceOne(ctx, bson.M{"_id": streak.ID}, streak)
	return err
}

func (r *userStreakRepository) IncrementStreak(ctx context.Context, userID primitive.ObjectID, streakType entity.StreakType) error {
	// First increment the current streak
	result, err := r.collection.UpdateOne(ctx,
		bson.M{"user_id": userID, "type": streakType},
		bson.M{
			"$inc": bson.M{"current_streak": 1},
			"$set": bson.M{"last_active": time.Now()},
		},
	)
	if err != nil || result.ModifiedCount == 0 {
		return err
	}

	// Get the updated streak to check if we need to update longest_streak
	streak, err := r.GetByUserIDAndType(ctx, userID, streakType)
	if err != nil {
		return err
	}

	// Update longest_streak if current is greater
	if streak.CurrentStreak > streak.LongestStreak {
		_, err = r.collection.UpdateOne(ctx,
			bson.M{"_id": streak.ID},
			bson.M{"$set": bson.M{"longest_streak": streak.CurrentStreak}},
		)
	}

	return err
}

func (r *userStreakRepository) ResetStreak(ctx context.Context, userID primitive.ObjectID, streakType entity.StreakType) error {
	_, err := r.collection.UpdateOne(ctx,
		bson.M{"user_id": userID, "type": streakType},
		bson.M{
			"$set": bson.M{
				"current_streak": 0,
				"last_active":    time.Now(),
			},
		},
	)
	return err
}
