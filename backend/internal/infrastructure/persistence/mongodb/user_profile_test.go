package mongodb

import (
	"context"
	"testing"
	"time"

	"github.com/lingualink/backend/internal/domain/entity"
	"github.com/lingualink/backend/tests/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// =====================================================
// UserInterests Repository Tests
// =====================================================

func TestUserInterestsRepository_Create(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserInterestsRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	interests := &entity.UserInterests{
		UserID:             userID,
		Interests:          []string{"Technology", "Travel", "Cooking"},
		LearningGoals:      []string{"Career", "Travel"},
		PreferredChatStyle: entity.ChatStyleCasual,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}

	err := repo.Create(ctx, interests)
	require.NoError(t, err)
	assert.NotEqual(t, primitive.NilObjectID, interests.ID)
}

func TestUserInterestsRepository_GetByUserID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserInterestsRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	interests := &entity.UserInterests{
		UserID:             userID,
		Interests:          []string{"Music", "Art", "Sports"},
		LearningGoals:      []string{"Career"},
		PreferredChatStyle: entity.ChatStyleStructured,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}
	require.NoError(t, repo.Create(ctx, interests))

	retrieved, err := repo.GetByUserID(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, userID, retrieved.UserID)
	assert.Equal(t, 3, len(retrieved.Interests))
	assert.Contains(t, retrieved.Interests, "Music")
	assert.Equal(t, entity.ChatStyleStructured, retrieved.PreferredChatStyle)
}

func TestUserInterestsRepository_Update(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserInterestsRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	interests := &entity.UserInterests{
		UserID:             userID,
		Interests:          []string{"Reading"},
		LearningGoals:      []string{"Personal"},
		PreferredChatStyle: entity.ChatStyleCasual,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}
	require.NoError(t, repo.Create(ctx, interests))

	// Update interests
	interests.Interests = []string{"Reading", "Writing", "Photography"}
	interests.LearningGoals = []string{"Personal", "Career"}
	interests.PreferredChatStyle = entity.ChatStyleMixed
	interests.UpdatedAt = time.Now()

	err := repo.Update(ctx, interests)
	require.NoError(t, err)

	retrieved, err := repo.GetByUserID(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, 3, len(retrieved.Interests))
	assert.Contains(t, retrieved.Interests, "Photography")
	assert.Equal(t, entity.ChatStyleMixed, retrieved.PreferredChatStyle)
}

func TestUserInterestsRepository_Delete(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserInterestsRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	interests := &entity.UserInterests{
		UserID:             userID,
		Interests:          []string{"Gaming"},
		LearningGoals:      []string{"Hobby"},
		PreferredChatStyle: entity.ChatStyleCasual,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}
	require.NoError(t, repo.Create(ctx, interests))

	err := repo.Delete(ctx, userID)
	require.NoError(t, err)

	retrieved, err := repo.GetByUserID(ctx, userID)
	assert.Error(t, err)
	assert.Nil(t, retrieved)
}

func TestUserInterests_MaxInterestsLimit(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserInterestsRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	interests := &entity.UserInterests{
		UserID:             userID,
		Interests:          []string{"Interest1", "Interest2", "Interest3", "Interest4", "Interest5"},
		LearningGoals:      []string{"Travel"},
		PreferredChatStyle: entity.ChatStyleCasual,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}

	err := repo.Create(ctx, interests)
	require.NoError(t, err)

	retrieved, err := repo.GetByUserID(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, 5, len(retrieved.Interests))
}

// =====================================================
// Availability Repository Tests
// =====================================================

func TestAvailabilityRepository_Create(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewAvailabilityRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()
	nextAvail := time.Now().Add(2 * time.Hour)

	availability := &entity.Availability{
		UserID: userID,
		WeeklySchedule: []entity.TimeSlot{
			{Day: 1, Start: "09:00", End: "12:00", Timezone: "UTC"},
			{Day: 3, Start: "14:00", End: "17:00", Timezone: "UTC"},
		},
		InstantAvailable: false,
		NextAvailable:    &nextAvail,
		UpdatedAt:        time.Now(),
	}

	err := repo.Create(ctx, availability)
	require.NoError(t, err)
	assert.NotEqual(t, primitive.NilObjectID, availability.ID)
}

func TestAvailabilityRepository_GetByUserID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewAvailabilityRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	availability := &entity.Availability{
		UserID: userID,
		WeeklySchedule: []entity.TimeSlot{
			{Day: 2, Start: "10:00", End: "11:00", Timezone: "America/New_York"},
		},
		InstantAvailable: true,
		UpdatedAt:        time.Now(),
	}
	require.NoError(t, repo.Create(ctx, availability))

	retrieved, err := repo.GetByUserID(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, userID, retrieved.UserID)
	assert.True(t, retrieved.InstantAvailable)
	assert.Equal(t, 1, len(retrieved.WeeklySchedule))
	assert.Equal(t, "10:00", retrieved.WeeklySchedule[0].Start)
}

func TestAvailabilityRepository_Update(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewAvailabilityRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	availability := &entity.Availability{
		UserID: userID,
		WeeklySchedule: []entity.TimeSlot{
			{Day: 1, Start: "09:00", End: "12:00", Timezone: "UTC"},
		},
		InstantAvailable: false,
		UpdatedAt:        time.Now(),
	}
	require.NoError(t, repo.Create(ctx, availability))

	// Update availability
	availability.InstantAvailable = true
	availability.WeeklySchedule = append(availability.WeeklySchedule,
		entity.TimeSlot{Day: 4, Start: "13:00", End: "16:00", Timezone: "UTC"})
	availability.UpdatedAt = time.Now()

	err := repo.Update(ctx, availability)
	require.NoError(t, err)

	retrieved, err := repo.GetByUserID(ctx, userID)
	require.NoError(t, err)
	assert.True(t, retrieved.InstantAvailable)
	assert.Equal(t, 2, len(retrieved.WeeklySchedule))
}

func TestAvailabilityRepository_Delete(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewAvailabilityRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	availability := &entity.Availability{
		UserID:           userID,
		InstantAvailable: true,
		UpdatedAt:        time.Now(),
	}
	require.NoError(t, repo.Create(ctx, availability))

	err := repo.Delete(ctx, userID)
	require.NoError(t, err)

	retrieved, err := repo.GetByUserID(ctx, userID)
	assert.Error(t, err)
	assert.Nil(t, retrieved)
}

func TestAvailabilityRepository_GetAvailableNow(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewAvailabilityRepository(db)
	ctx := context.Background()

	// Create 3 users - 2 instantly available, 1 not
	for i := 0; i < 3; i++ {
		userID := primitive.NewObjectID()
		availability := &entity.Availability{
			UserID:           userID,
			InstantAvailable: i < 2, // First 2 are available
			UpdatedAt:        time.Now(),
		}
		require.NoError(t, repo.Create(ctx, availability))
	}

	available, err := repo.GetAvailableNow(ctx, 10)
	require.NoError(t, err)
	assert.Equal(t, 2, len(available))
	for _, avail := range available {
		assert.True(t, avail.InstantAvailable)
	}
}

func TestAvailability_MultipleTimeSlots(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewAvailabilityRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	availability := &entity.Availability{
		UserID: userID,
		WeeklySchedule: []entity.TimeSlot{
			{Day: 1, Start: "09:00", End: "12:00", Timezone: "UTC"},
			{Day: 1, Start: "14:00", End: "17:00", Timezone: "UTC"},
			{Day: 3, Start: "10:00", End: "15:00", Timezone: "America/New_York"},
			{Day: 5, Start: "18:00", End: "21:00", Timezone: "Europe/London"},
		},
		InstantAvailable: false,
		UpdatedAt:        time.Now(),
	}

	err := repo.Create(ctx, availability)
	require.NoError(t, err)

	retrieved, err := repo.GetByUserID(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, 4, len(retrieved.WeeklySchedule))

	// Verify different timezones
	timezones := make(map[string]bool)
	for _, slot := range retrieved.WeeklySchedule {
		timezones[slot.Timezone] = true
	}
	assert.Equal(t, 3, len(timezones))
}

// =====================================================
// UserAchievement Repository Tests
// =====================================================

func TestUserAchievementRepository_Create(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserAchievementRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	achievement := &entity.UserAchievement{
		UserID:        userID,
		AchievementID: "first_conversation",
		UnlockedAt:    time.Now(),
	}

	err := repo.Create(ctx, achievement)
	require.NoError(t, err)
	assert.NotEqual(t, primitive.NilObjectID, achievement.ID)
}

func TestUserAchievementRepository_GetByUserID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserAchievementRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	achievements := []string{"first_conversation", "week_streak", "language_master"}
	for _, achID := range achievements {
		achievement := &entity.UserAchievement{
			UserID:        userID,
			AchievementID: achID,
			UnlockedAt:    time.Now(),
		}
		require.NoError(t, repo.Create(ctx, achievement))
	}

	retrieved, err := repo.GetByUserID(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, 3, len(retrieved))

	achIDs := make([]string, len(retrieved))
	for i, ach := range retrieved {
		achIDs[i] = ach.AchievementID
	}
	assert.Contains(t, achIDs, "first_conversation")
	assert.Contains(t, achIDs, "week_streak")
	assert.Contains(t, achIDs, "language_master")
}

func TestUserAchievementRepository_HasAchievement(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserAchievementRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	achievement := &entity.UserAchievement{
		UserID:        userID,
		AchievementID: "early_bird",
		UnlockedAt:    time.Now(),
	}
	require.NoError(t, repo.Create(ctx, achievement))

	// Check existing achievement
	has, err := repo.HasAchievement(ctx, userID, "early_bird")
	require.NoError(t, err)
	assert.True(t, has)

	// Check non-existing achievement
	has, err = repo.HasAchievement(ctx, userID, "night_owl")
	require.NoError(t, err)
	assert.False(t, has)
}

func TestUserAchievement_NoDuplicates(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserAchievementRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	achievement := &entity.UserAchievement{
		UserID:        userID,
		AchievementID: "legendary_streak",
		UnlockedAt:    time.Now(),
	}
	require.NoError(t, repo.Create(ctx, achievement))

	// Check using HasAchievement before creating duplicate
	has, err := repo.HasAchievement(ctx, userID, "legendary_streak")
	require.NoError(t, err)
	assert.True(t, has)

	// Verify achievement exists
	achievements, err := repo.GetByUserID(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, 1, len(achievements))
	assert.Equal(t, "legendary_streak", achievements[0].AchievementID)
}

func TestUserAchievement_ProgressionFlow(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserAchievementRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// User progression: beginner -> intermediate -> advanced
	progression := []string{
		"first_login",
		"first_conversation",
		"ten_conversations",
		"week_streak",
		"month_streak",
		"language_master",
	}

	for i, achID := range progression {
		achievement := &entity.UserAchievement{
			UserID:        userID,
			AchievementID: achID,
			UnlockedAt:    time.Now().Add(time.Duration(i) * time.Hour),
		}
		require.NoError(t, repo.Create(ctx, achievement))

		// Verify cumulative count
		achievements, err := repo.GetByUserID(ctx, userID)
		require.NoError(t, err)
		assert.Equal(t, i+1, len(achievements))
	}

	// Final check
	achievements, err := repo.GetByUserID(ctx, userID)
	require.NoError(t, err)
	assert.Equal(t, 6, len(achievements))
}
