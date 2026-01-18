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

// ==================== LanguageProfile Repository Tests ====================

func TestLanguageProfileRepository_Create(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewLanguageProfileRepository(db)
	ctx := context.Background()

	profile := &entity.LanguageProfile{
		UserID:         primitive.NewObjectID(),
		LanguageCode:   "es",
		LanguageName:   "Spanish",
		Category:       entity.LanguageCategoryLearning,
		Proficiency:    entity.ProficiencyIntermediate,
		Since:          time.Now(),
		Certifications: []string{},
	}

	err := repo.Create(ctx, profile)
	require.NoError(t, err)
	assert.NotEmpty(t, profile.ID)
}

func TestLanguageProfileRepository_CreateMany(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewLanguageProfileRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()
	profiles := []*entity.LanguageProfile{
		{
			UserID:         userID,
			LanguageCode:   "es",
			LanguageName:   "Spanish",
			Category:       entity.LanguageCategoryLearning,
			Proficiency:    entity.ProficiencyIntermediate,
			Since:          time.Now(),
			Certifications: []string{},
		},
		{
			UserID:         userID,
			LanguageCode:   "en",
			LanguageName:   "English",
			Category:       entity.LanguageCategoryTeaching,
			Proficiency:    entity.ProficiencyNative,
			Since:          time.Now(),
			Certifications: []string{"TOEFL"},
		},
	}

	err := repo.CreateMany(ctx, profiles)
	require.NoError(t, err)

	for _, profile := range profiles {
		assert.NotEmpty(t, profile.ID)
	}
}

func TestLanguageProfileRepository_GetByUserID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewLanguageProfileRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Create learning profile
	learningProfile := &entity.LanguageProfile{
		UserID:       userID,
		LanguageCode: "fr",
		LanguageName: "French",
		Category:     entity.LanguageCategoryLearning,
		Proficiency:  entity.ProficiencyBeginner,
		Since:        time.Now(),
	}
	require.NoError(t, repo.Create(ctx, learningProfile))

	// Create teaching profile
	teachingProfile := &entity.LanguageProfile{
		UserID:       userID,
		LanguageCode: "en",
		LanguageName: "English",
		Category:     entity.LanguageCategoryTeaching,
		Proficiency:  entity.ProficiencyNative,
		Since:        time.Now(),
	}
	require.NoError(t, repo.Create(ctx, teachingProfile))

	profiles, err := repo.GetByUserID(ctx, userID)
	require.NoError(t, err)
	assert.Len(t, profiles, 2)
}

func TestLanguageProfileRepository_GetByUserIDAndCategory(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewLanguageProfileRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Create 2 learning profiles
	for _, lang := range []string{"es", "fr"} {
		profile := &entity.LanguageProfile{
			UserID:       userID,
			LanguageCode: lang,
			LanguageName: lang,
			Category:     entity.LanguageCategoryLearning,
			Proficiency:  entity.ProficiencyBeginner,
			Since:        time.Now(),
		}
		require.NoError(t, repo.Create(ctx, profile))
	}

	// Create 1 teaching profile
	teachingProfile := &entity.LanguageProfile{
		UserID:       userID,
		LanguageCode: "en",
		LanguageName: "English",
		Category:     entity.LanguageCategoryTeaching,
		Proficiency:  entity.ProficiencyNative,
		Since:        time.Now(),
	}
	require.NoError(t, repo.Create(ctx, teachingProfile))

	// Get only learning profiles
	learningProfiles, err := repo.GetByUserIDAndCategory(ctx, userID, entity.LanguageCategoryLearning)
	require.NoError(t, err)
	assert.Len(t, learningProfiles, 2)

	// Get only teaching profiles
	teachingProfiles, err := repo.GetByUserIDAndCategory(ctx, userID, entity.LanguageCategoryTeaching)
	require.NoError(t, err)
	assert.Len(t, teachingProfiles, 1)
}

func TestLanguageProfileRepository_GetByLanguageCode(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewLanguageProfileRepository(db)
	ctx := context.Background()

	// Create Spanish learners
	for i := 0; i < 3; i++ {
		profile := &entity.LanguageProfile{
			UserID:       primitive.NewObjectID(),
			LanguageCode: "es",
			LanguageName: "Spanish",
			Category:     entity.LanguageCategoryLearning,
			Proficiency:  entity.ProficiencyIntermediate,
			Since:        time.Now(),
		}
		require.NoError(t, repo.Create(ctx, profile))
	}

	// Create Spanish teachers
	for i := 0; i < 2; i++ {
		profile := &entity.LanguageProfile{
			UserID:       primitive.NewObjectID(),
			LanguageCode: "es",
			LanguageName: "Spanish",
			Category:     entity.LanguageCategoryTeaching,
			Proficiency:  entity.ProficiencyNative,
			Since:        time.Now(),
		}
		require.NoError(t, repo.Create(ctx, profile))
	}

	// Find Spanish learners
	learners, err := repo.GetByLanguageCode(ctx, "es", entity.LanguageCategoryLearning, 10, 0)
	require.NoError(t, err)
	assert.Len(t, learners, 3)

	// Find Spanish teachers
	teachers, err := repo.GetByLanguageCode(ctx, "es", entity.LanguageCategoryTeaching, 10, 0)
	require.NoError(t, err)
	assert.Len(t, teachers, 2)
}

func TestLanguageProfileRepository_Update(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewLanguageProfileRepository(db)
	ctx := context.Background()

	profile := &entity.LanguageProfile{
		UserID:         primitive.NewObjectID(),
		LanguageCode:   "fr",
		LanguageName:   "French",
		Category:       entity.LanguageCategoryLearning,
		Proficiency:    entity.ProficiencyBeginner,
		Since:          time.Now(),
		Certifications: []string{},
	}
	require.NoError(t, repo.Create(ctx, profile))

	// Progress to intermediate
	profile.Proficiency = entity.ProficiencyIntermediate
	profile.Certifications = []string{"DELF B1"}

	err := repo.Update(ctx, profile)
	require.NoError(t, err)

	// Verify update
	profiles, err := repo.GetByUserID(ctx, profile.UserID)
	require.NoError(t, err)
	require.Len(t, profiles, 1)
	assert.Equal(t, entity.ProficiencyIntermediate, profiles[0].Proficiency)
	assert.Contains(t, profiles[0].Certifications, "DELF B1")
}

func TestLanguageProfileRepository_Delete(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewLanguageProfileRepository(db)
	ctx := context.Background()

	profile := &entity.LanguageProfile{
		UserID:       primitive.NewObjectID(),
		LanguageCode: "de",
		LanguageName: "German",
		Category:     entity.LanguageCategoryLearning,
		Proficiency:  entity.ProficiencyBeginner,
		Since:        time.Now(),
	}
	require.NoError(t, repo.Create(ctx, profile))

	err := repo.Delete(ctx, profile.ID)
	require.NoError(t, err)

	profiles, err := repo.GetByUserID(ctx, profile.UserID)
	require.NoError(t, err)
	assert.Len(t, profiles, 0)
}

func TestLanguageProfileRepository_DeleteByUserID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewLanguageProfileRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Create multiple profiles for user
	for _, lang := range []string{"es", "fr", "de"} {
		profile := &entity.LanguageProfile{
			UserID:       userID,
			LanguageCode: lang,
			LanguageName: lang,
			Category:     entity.LanguageCategoryLearning,
			Proficiency:  entity.ProficiencyBeginner,
			Since:        time.Now(),
		}
		require.NoError(t, repo.Create(ctx, profile))
	}

	err := repo.DeleteByUserID(ctx, userID)
	require.NoError(t, err)

	profiles, err := repo.GetByUserID(ctx, userID)
	require.NoError(t, err)
	assert.Len(t, profiles, 0)
}

// ==================== UserStreak Repository Tests ====================

func TestUserStreakRepository_Create(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserStreakRepository(db)
	ctx := context.Background()

	streak := &entity.UserStreak{
		UserID:        primitive.NewObjectID(),
		Type:          entity.StreakTypeDailyPractice,
		CurrentStreak: 1,
		LongestStreak: 1,
		LastActive:    time.Now(),
		FreezeUsed:    false,
	}

	err := repo.Create(ctx, streak)
	require.NoError(t, err)
	assert.NotEmpty(t, streak.ID)
}

func TestUserStreakRepository_GetByUserID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserStreakRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Create different streak types
	streakTypes := []entity.StreakType{
		entity.StreakTypeDailyPractice,
		entity.StreakTypeWeeklyGoal,
		entity.StreakTypeConnectionEngagement,
	}

	for _, streakType := range streakTypes {
		streak := &entity.UserStreak{
			UserID:        userID,
			Type:          streakType,
			CurrentStreak: 5,
			LongestStreak: 10,
			LastActive:    time.Now(),
			FreezeUsed:    false,
		}
		require.NoError(t, repo.Create(ctx, streak))
	}

	streaks, err := repo.GetByUserID(ctx, userID)
	require.NoError(t, err)
	assert.Len(t, streaks, 3)
}

func TestUserStreakRepository_GetByUserIDAndType(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserStreakRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	streak := &entity.UserStreak{
		UserID:        userID,
		Type:          entity.StreakTypeDailyPractice,
		CurrentStreak: 7,
		LongestStreak: 15,
		LastActive:    time.Now(),
		FreezeUsed:    false,
	}
	require.NoError(t, repo.Create(ctx, streak))

	retrieved, err := repo.GetByUserIDAndType(ctx, userID, entity.StreakTypeDailyPractice)
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, 7, retrieved.CurrentStreak)
	assert.Equal(t, 15, retrieved.LongestStreak)
}

func TestUserStreakRepository_IncrementStreak(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserStreakRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	streak := &entity.UserStreak{
		UserID:        userID,
		Type:          entity.StreakTypeDailyPractice,
		CurrentStreak: 5,
		LongestStreak: 8,
		LastActive:    time.Now(),
		FreezeUsed:    false,
	}
	require.NoError(t, repo.Create(ctx, streak))

	// Increment streak
	err := repo.IncrementStreak(ctx, userID, entity.StreakTypeDailyPractice)
	require.NoError(t, err)

	retrieved, err := repo.GetByUserIDAndType(ctx, userID, entity.StreakTypeDailyPractice)
	require.NoError(t, err)
	assert.Equal(t, 6, retrieved.CurrentStreak)

	// Increment again - should update longest
	for i := 0; i < 3; i++ {
		require.NoError(t, repo.IncrementStreak(ctx, userID, entity.StreakTypeDailyPractice))
	}

	retrieved, err = repo.GetByUserIDAndType(ctx, userID, entity.StreakTypeDailyPractice)
	require.NoError(t, err)
	assert.Equal(t, 9, retrieved.CurrentStreak)
	assert.Equal(t, 9, retrieved.LongestStreak) // Should update longest
}

func TestUserStreakRepository_ResetStreak(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserStreakRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	streak := &entity.UserStreak{
		UserID:        userID,
		Type:          entity.StreakTypeDailyPractice,
		CurrentStreak: 10,
		LongestStreak: 15,
		LastActive:    time.Now(),
		FreezeUsed:    false,
	}
	require.NoError(t, repo.Create(ctx, streak))

	// Reset streak
	err := repo.ResetStreak(ctx, userID, entity.StreakTypeDailyPractice)
	require.NoError(t, err)

	retrieved, err := repo.GetByUserIDAndType(ctx, userID, entity.StreakTypeDailyPractice)
	require.NoError(t, err)
	assert.Equal(t, 0, retrieved.CurrentStreak)
	assert.Equal(t, 15, retrieved.LongestStreak) // Longest should remain
}

// ==================== Complex Scenarios ====================

func TestLanguageProfile_MatchingFlow(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewLanguageProfileRepository(db)
	ctx := context.Background()

	// User A: Learning Spanish, Teaching English
	userA := primitive.NewObjectID()
	require.NoError(t, repo.Create(ctx, &entity.LanguageProfile{
		UserID:       userA,
		LanguageCode: "es",
		LanguageName: "Spanish",
		Category:     entity.LanguageCategoryLearning,
		Proficiency:  entity.ProficiencyBeginner,
		Since:        time.Now(),
	}))
	require.NoError(t, repo.Create(ctx, &entity.LanguageProfile{
		UserID:       userA,
		LanguageCode: "en",
		LanguageName: "English",
		Category:     entity.LanguageCategoryTeaching,
		Proficiency:  entity.ProficiencyNative,
		Since:        time.Now(),
	}))

	// User B: Teaching Spanish, Learning English
	userB := primitive.NewObjectID()
	require.NoError(t, repo.Create(ctx, &entity.LanguageProfile{
		UserID:       userB,
		LanguageCode: "es",
		LanguageName: "Spanish",
		Category:     entity.LanguageCategoryTeaching,
		Proficiency:  entity.ProficiencyNative,
		Since:        time.Now(),
	}))
	require.NoError(t, repo.Create(ctx, &entity.LanguageProfile{
		UserID:       userB,
		LanguageCode: "en",
		LanguageName: "English",
		Category:     entity.LanguageCategoryLearning,
		Proficiency:  entity.ProficiencyIntermediate,
		Since:        time.Now(),
	}))

	// Find Spanish teachers (for User A)
	spanishTeachers, err := repo.GetByLanguageCode(ctx, "es", entity.LanguageCategoryTeaching, 10, 0)
	require.NoError(t, err)
	assert.Len(t, spanishTeachers, 1)
	assert.Equal(t, userB, spanishTeachers[0].UserID)
}

func TestUserStreak_StreakMaintenance(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewUserStreakRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Start streak
	streak := &entity.UserStreak{
		UserID:        userID,
		Type:          entity.StreakTypeDailyPractice,
		CurrentStreak: 0,
		LongestStreak: 0,
		LastActive:    time.Now(),
		FreezeUsed:    false,
	}
	require.NoError(t, repo.Create(ctx, streak))

	// Build streak over multiple days
	for day := 1; day <= 10; day++ {
		err := repo.IncrementStreak(ctx, userID, entity.StreakTypeDailyPractice)
		require.NoError(t, err)
	}

	retrieved, err := repo.GetByUserIDAndType(ctx, userID, entity.StreakTypeDailyPractice)
	require.NoError(t, err)
	assert.Equal(t, 10, retrieved.CurrentStreak)
	assert.Equal(t, 10, retrieved.LongestStreak)

	// User misses a day - streak resets
	err = repo.ResetStreak(ctx, userID, entity.StreakTypeDailyPractice)
	require.NoError(t, err)

	retrieved, err = repo.GetByUserIDAndType(ctx, userID, entity.StreakTypeDailyPractice)
	require.NoError(t, err)
	assert.Equal(t, 0, retrieved.CurrentStreak)
	assert.Equal(t, 10, retrieved.LongestStreak) // Best record preserved
}

func TestLanguageProfile_ProgressionPath(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewLanguageProfileRepository(db)
	ctx := context.Background()

	userID := primitive.NewObjectID()

	// Start as beginner
	profile := &entity.LanguageProfile{
		UserID:         userID,
		LanguageCode:   "ja",
		LanguageName:   "Japanese",
		Category:       entity.LanguageCategoryLearning,
		Proficiency:    entity.ProficiencyBeginner,
		Since:          time.Now(),
		Certifications: []string{},
	}
	require.NoError(t, repo.Create(ctx, profile))

	// Progress to intermediate
	profile.Proficiency = entity.ProficiencyIntermediate
	profile.Certifications = append(profile.Certifications, "JLPT N4")
	require.NoError(t, repo.Update(ctx, profile))

	// Further progress
	profile.Proficiency = entity.ProficiencyAdvanced
	profile.Certifications = append(profile.Certifications, "JLPT N2")
	require.NoError(t, repo.Update(ctx, profile))

	// Verify final state
	profiles, err := repo.GetByUserID(ctx, userID)
	require.NoError(t, err)
	require.Len(t, profiles, 1)
	assert.Equal(t, entity.ProficiencyAdvanced, profiles[0].Proficiency)
	assert.Len(t, profiles[0].Certifications, 2)
	assert.Contains(t, profiles[0].Certifications, "JLPT N4")
	assert.Contains(t, profiles[0].Certifications, "JLPT N2")
}
