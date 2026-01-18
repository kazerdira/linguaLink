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

// =====================================================
// UserInterests Repository
// =====================================================

type userInterestsRepository struct {
	collection *mongo.Collection
}

func NewUserInterestsRepository(db *mongo.Database) repository.UserInterestsRepository {
	return &userInterestsRepository{
		collection: db.Collection("user_interests"),
	}
}

func (r *userInterestsRepository) Create(ctx context.Context, interests *entity.UserInterests) error {
	interests.CreatedAt = time.Now()
	interests.UpdatedAt = time.Now()
	result, err := r.collection.InsertOne(ctx, interests)
	if err != nil {
		return err
	}
	interests.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *userInterestsRepository) GetByUserID(ctx context.Context, userID primitive.ObjectID) (*entity.UserInterests, error) {
	var interests entity.UserInterests
	err := r.collection.FindOne(ctx, bson.M{"user_id": userID}).Decode(&interests)
	if err != nil {
		return nil, err
	}
	return &interests, nil
}

func (r *userInterestsRepository) Update(ctx context.Context, interests *entity.UserInterests) error {
	interests.UpdatedAt = time.Now()
	_, err := r.collection.ReplaceOne(ctx, bson.M{"_id": interests.ID}, interests)
	return err
}

func (r *userInterestsRepository) Delete(ctx context.Context, userID primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"user_id": userID})
	return err
}

// =====================================================
// Availability Repository
// =====================================================

type availabilityRepository struct {
	collection *mongo.Collection
}

func NewAvailabilityRepository(db *mongo.Database) repository.AvailabilityRepository {
	return &availabilityRepository{
		collection: db.Collection("availability"),
	}
}

func (r *availabilityRepository) Create(ctx context.Context, availability *entity.Availability) error {
	availability.UpdatedAt = time.Now()
	result, err := r.collection.InsertOne(ctx, availability)
	if err != nil {
		return err
	}
	availability.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *availabilityRepository) GetByUserID(ctx context.Context, userID primitive.ObjectID) (*entity.Availability, error) {
	var availability entity.Availability
	err := r.collection.FindOne(ctx, bson.M{"user_id": userID}).Decode(&availability)
	if err != nil {
		return nil, err
	}
	return &availability, nil
}

func (r *availabilityRepository) Update(ctx context.Context, availability *entity.Availability) error {
	availability.UpdatedAt = time.Now()
	_, err := r.collection.ReplaceOne(ctx, bson.M{"_id": availability.ID}, availability)
	return err
}

func (r *availabilityRepository) Delete(ctx context.Context, userID primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"user_id": userID})
	return err
}

func (r *availabilityRepository) GetAvailableNow(ctx context.Context, limit int) ([]*entity.Availability, error) {
	opts := options.Find().SetLimit(int64(limit))
	cursor, err := r.collection.Find(ctx, bson.M{"instant_available": true}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var availabilities []*entity.Availability
	if err := cursor.All(ctx, &availabilities); err != nil {
		return nil, err
	}
	return availabilities, nil
}

// =====================================================
// UserAchievement Repository
// =====================================================

type userAchievementRepository struct {
	collection *mongo.Collection
}

func NewUserAchievementRepository(db *mongo.Database) repository.UserAchievementRepository {
	return &userAchievementRepository{
		collection: db.Collection("user_achievements"),
	}
}

func (r *userAchievementRepository) Create(ctx context.Context, achievement *entity.UserAchievement) error {
	achievement.UnlockedAt = time.Now()
	result, err := r.collection.InsertOne(ctx, achievement)
	if err != nil {
		return err
	}
	achievement.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *userAchievementRepository) GetByUserID(ctx context.Context, userID primitive.ObjectID) ([]*entity.UserAchievement, error) {
	cursor, err := r.collection.Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var achievements []*entity.UserAchievement
	if err := cursor.All(ctx, &achievements); err != nil {
		return nil, err
	}
	return achievements, nil
}

func (r *userAchievementRepository) HasAchievement(ctx context.Context, userID primitive.ObjectID, achievementID string) (bool, error) {
	count, err := r.collection.CountDocuments(ctx, bson.M{
		"user_id":        userID,
		"achievement_id": achievementID,
	})
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
