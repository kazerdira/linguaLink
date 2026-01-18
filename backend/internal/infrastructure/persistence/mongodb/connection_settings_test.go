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

func TestConnectionSettingsRepository_Create(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionSettingsRepository(db)
	ctx := context.Background()

	connectionID := primitive.NewObjectID()
	userID := primitive.NewObjectID()

	settings := &entity.ConnectionSettings{
		ConnectionID: connectionID,
		UserID:       userID,
		IsFavorite:   true,
		Notes:        "Great language partner",
		Nickname:     "BestBuddy",
		UpdatedAt:    time.Now(),
	}

	err := repo.Create(ctx, settings)
	require.NoError(t, err)
	assert.NotEqual(t, primitive.NilObjectID, settings.ID)
}

func TestConnectionSettingsRepository_GetByConnectionAndUser(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionSettingsRepository(db)
	ctx := context.Background()

	connectionID := primitive.NewObjectID()
	userID := primitive.NewObjectID()

	settings := &entity.ConnectionSettings{
		ConnectionID: connectionID,
		UserID:       userID,
		IsFavorite:   true,
		Notes:        "Helpful with Spanish",
		Nickname:     "SpanishPro",
		UpdatedAt:    time.Now(),
	}
	require.NoError(t, repo.Create(ctx, settings))

	retrieved, err := repo.GetByConnectionAndUser(ctx, connectionID, userID)
	require.NoError(t, err)
	assert.Equal(t, connectionID, retrieved.ConnectionID)
	assert.Equal(t, userID, retrieved.UserID)
	assert.True(t, retrieved.IsFavorite)
	assert.Equal(t, "Helpful with Spanish", retrieved.Notes)
	assert.Equal(t, "SpanishPro", retrieved.Nickname)
}

func TestConnectionSettingsRepository_Update(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionSettingsRepository(db)
	ctx := context.Background()

	connectionID := primitive.NewObjectID()
	userID := primitive.NewObjectID()

	settings := &entity.ConnectionSettings{
		ConnectionID: connectionID,
		UserID:       userID,
		IsFavorite:   false,
		Notes:        "Initial note",
		Nickname:     "",
		UpdatedAt:    time.Now(),
	}
	require.NoError(t, repo.Create(ctx, settings))

	// Update settings
	settings.IsFavorite = true
	settings.Notes = "Updated note - very helpful"
	settings.Nickname = "AwesomePartner"
	settings.UpdatedAt = time.Now()

	err := repo.Update(ctx, settings)
	require.NoError(t, err)

	retrieved, err := repo.GetByConnectionAndUser(ctx, connectionID, userID)
	require.NoError(t, err)
	assert.True(t, retrieved.IsFavorite)
	assert.Equal(t, "Updated note - very helpful", retrieved.Notes)
	assert.Equal(t, "AwesomePartner", retrieved.Nickname)
}

func TestConnectionSettingsRepository_SetFavorite(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionSettingsRepository(db)
	ctx := context.Background()

	connectionID := primitive.NewObjectID()
	userID := primitive.NewObjectID()

	settings := &entity.ConnectionSettings{
		ConnectionID: connectionID,
		UserID:       userID,
		IsFavorite:   false,
		UpdatedAt:    time.Now(),
	}
	require.NoError(t, repo.Create(ctx, settings))

	// Set as favorite
	err := repo.SetFavorite(ctx, connectionID, userID, true)
	require.NoError(t, err)

	retrieved, err := repo.GetByConnectionAndUser(ctx, connectionID, userID)
	require.NoError(t, err)
	assert.True(t, retrieved.IsFavorite)

	// Unset favorite
	err = repo.SetFavorite(ctx, connectionID, userID, false)
	require.NoError(t, err)

	retrieved, err = repo.GetByConnectionAndUser(ctx, connectionID, userID)
	require.NoError(t, err)
	assert.False(t, retrieved.IsFavorite)
}

func TestConnectionSettingsRepository_UpdateNotes(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionSettingsRepository(db)
	ctx := context.Background()

	connectionID := primitive.NewObjectID()
	userID := primitive.NewObjectID()

	settings := &entity.ConnectionSettings{
		ConnectionID: connectionID,
		UserID:       userID,
		Notes:        "Initial notes",
		UpdatedAt:    time.Now(),
	}
	require.NoError(t, repo.Create(ctx, settings))

	// Update notes
	newNotes := "Updated notes with more details about our conversations"
	err := repo.UpdateNotes(ctx, connectionID, userID, newNotes)
	require.NoError(t, err)

	retrieved, err := repo.GetByConnectionAndUser(ctx, connectionID, userID)
	require.NoError(t, err)
	assert.Equal(t, newNotes, retrieved.Notes)
}

func TestConnectionSettingsRepository_Delete(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionSettingsRepository(db)
	ctx := context.Background()

	connectionID := primitive.NewObjectID()
	userID := primitive.NewObjectID()

	settings := &entity.ConnectionSettings{
		ConnectionID: connectionID,
		UserID:       userID,
		IsFavorite:   true,
		UpdatedAt:    time.Now(),
	}
	require.NoError(t, repo.Create(ctx, settings))

	err := repo.Delete(ctx, connectionID, userID)
	require.NoError(t, err)

	retrieved, err := repo.GetByConnectionAndUser(ctx, connectionID, userID)
	require.NoError(t, err) // GetByConnectionAndUser returns nil, nil when not found
	assert.Nil(t, retrieved)
}

func TestConnectionSettings_MultipleUsersPerConnection(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionSettingsRepository(db)
	ctx := context.Background()

	connectionID := primitive.NewObjectID()
	user1ID := primitive.NewObjectID()
	user2ID := primitive.NewObjectID()

	// User1's settings for the connection
	settings1 := &entity.ConnectionSettings{
		ConnectionID: connectionID,
		UserID:       user1ID,
		IsFavorite:   true,
		Notes:        "User1's notes",
		Nickname:     "User1Nickname",
		UpdatedAt:    time.Now(),
	}
	require.NoError(t, repo.Create(ctx, settings1))

	// User2's settings for the same connection
	settings2 := &entity.ConnectionSettings{
		ConnectionID: connectionID,
		UserID:       user2ID,
		IsFavorite:   false,
		Notes:        "User2's notes",
		Nickname:     "User2Nickname",
		UpdatedAt:    time.Now(),
	}
	require.NoError(t, repo.Create(ctx, settings2))

	// Verify both settings are independent
	retrieved1, err := repo.GetByConnectionAndUser(ctx, connectionID, user1ID)
	require.NoError(t, err)
	assert.True(t, retrieved1.IsFavorite)
	assert.Equal(t, "User1's notes", retrieved1.Notes)

	retrieved2, err := repo.GetByConnectionAndUser(ctx, connectionID, user2ID)
	require.NoError(t, err)
	assert.False(t, retrieved2.IsFavorite)
	assert.Equal(t, "User2's notes", retrieved2.Notes)
}

func TestConnectionSettings_NicknameFlow(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionSettingsRepository(db)
	ctx := context.Background()

	connectionID := primitive.NewObjectID()
	userID := primitive.NewObjectID()

	settings := &entity.ConnectionSettings{
		ConnectionID: connectionID,
		UserID:       userID,
		Nickname:     "OriginalNickname",
		UpdatedAt:    time.Now(),
	}
	require.NoError(t, repo.Create(ctx, settings))

	// Update nickname
	settings.Nickname = "NewNickname"
	settings.UpdatedAt = time.Now()
	err := repo.Update(ctx, settings)
	require.NoError(t, err)

	retrieved, err := repo.GetByConnectionAndUser(ctx, connectionID, userID)
	require.NoError(t, err)
	assert.Equal(t, "NewNickname", retrieved.Nickname)

	// Clear nickname
	settings.Nickname = ""
	settings.UpdatedAt = time.Now()
	err = repo.Update(ctx, settings)
	require.NoError(t, err)

	retrieved, err = repo.GetByConnectionAndUser(ctx, connectionID, userID)
	require.NoError(t, err)
	assert.Equal(t, "", retrieved.Nickname)
}

func TestConnectionSettings_PrivateNotes(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewConnectionSettingsRepository(db)
	ctx := context.Background()

	connectionID := primitive.NewObjectID()
	user1ID := primitive.NewObjectID()
	user2ID := primitive.NewObjectID()

	// Each user has private notes about the connection
	settings1 := &entity.ConnectionSettings{
		ConnectionID: connectionID,
		UserID:       user1ID,
		Notes:        "Private note: They prefer formal conversation",
		UpdatedAt:    time.Now(),
	}
	require.NoError(t, repo.Create(ctx, settings1))

	settings2 := &entity.ConnectionSettings{
		ConnectionID: connectionID,
		UserID:       user2ID,
		Notes:        "Private note: Very patient with mistakes",
		UpdatedAt:    time.Now(),
	}
	require.NoError(t, repo.Create(ctx, settings2))

	// Verify notes are private and independent
	retrieved1, err := repo.GetByConnectionAndUser(ctx, connectionID, user1ID)
	require.NoError(t, err)
	assert.Contains(t, retrieved1.Notes, "formal conversation")

	retrieved2, err := repo.GetByConnectionAndUser(ctx, connectionID, user2ID)
	require.NoError(t, err)
	assert.Contains(t, retrieved2.Notes, "patient with mistakes")
	assert.NotEqual(t, retrieved1.Notes, retrieved2.Notes)
}
