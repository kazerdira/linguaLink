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
// GroupPoll Repository Tests
// =====================================================

func TestGroupPollRepository_Create(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupPollRepository(db)
	ctx := context.Background()

	groupID := primitive.NewObjectID()
	creatorID := primitive.NewObjectID()

	poll := &entity.GroupPoll{
		GroupID:   groupID,
		CreatedBy: creatorID,
		Question:  "What topic should we discuss next?",
		Options: []entity.PollOption{
			{Index: 0, Text: "Grammar", Votes: 0},
			{Index: 1, Text: "Vocabulary", Votes: 0},
			{Index: 2, Text: "Pronunciation", Votes: 0},
		},
		AllowMultipleAnswers: false,
		IsAnonymous:          false,
		Status:               entity.PollStatusActive,
		CreatedAt:            time.Now(),
	}

	err := repo.Create(ctx, poll)
	require.NoError(t, err)
	assert.NotEqual(t, primitive.NilObjectID, poll.ID)
}

func TestGroupPollRepository_GetByID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupPollRepository(db)
	ctx := context.Background()

	groupID := primitive.NewObjectID()
	creatorID := primitive.NewObjectID()

	poll := &entity.GroupPoll{
		GroupID:   groupID,
		CreatedBy: creatorID,
		Question:  "Favorite learning method?",
		Options: []entity.PollOption{
			{Index: 0, Text: "Reading", Votes: 0},
			{Index: 1, Text: "Listening", Votes: 0},
		},
		Status:    entity.PollStatusActive,
		CreatedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, poll))

	retrieved, err := repo.GetByID(ctx, poll.ID)
	require.NoError(t, err)
	assert.Equal(t, poll.ID, retrieved.ID)
	assert.Equal(t, poll.Question, retrieved.Question)
	assert.Equal(t, 2, len(retrieved.Options))
}

func TestGroupPollRepository_GetByGroupID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupPollRepository(db)
	ctx := context.Background()

	groupID := primitive.NewObjectID()
	creatorID := primitive.NewObjectID()

	// Create 3 polls
	for i := 0; i < 3; i++ {
		poll := &entity.GroupPoll{
			GroupID:   groupID,
			CreatedBy: creatorID,
			Question:  "Poll " + string(rune(i)),
			Options: []entity.PollOption{
				{Index: 0, Text: "Option 1", Votes: 0},
			},
			Status:    entity.PollStatusActive,
			CreatedAt: time.Now(),
		}
		require.NoError(t, repo.Create(ctx, poll))
	}

	polls, err := repo.GetByGroupID(ctx, groupID, 10, 0)
	require.NoError(t, err)
	assert.Equal(t, 3, len(polls))
}

func TestGroupPollRepository_GetActiveByGroupID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupPollRepository(db)
	ctx := context.Background()

	groupID := primitive.NewObjectID()
	creatorID := primitive.NewObjectID()

	// Create 2 active polls
	for i := 0; i < 2; i++ {
		poll := &entity.GroupPoll{
			GroupID:   groupID,
			CreatedBy: creatorID,
			Question:  "Active poll",
			Options: []entity.PollOption{
				{Index: 0, Text: "Yes", Votes: 0},
				{Index: 1, Text: "No", Votes: 0},
			},
			Status:    entity.PollStatusActive,
			CreatedAt: time.Now(),
		}
		require.NoError(t, repo.Create(ctx, poll))
	}

	// Create 1 closed poll
	closedPoll := &entity.GroupPoll{
		GroupID:   groupID,
		CreatedBy: creatorID,
		Question:  "Closed poll",
		Options: []entity.PollOption{
			{Index: 0, Text: "Yes", Votes: 0},
		},
		Status:    entity.PollStatusClosed,
		CreatedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, closedPoll))

	activePolls, err := repo.GetActiveByGroupID(ctx, groupID)
	require.NoError(t, err)
	assert.Equal(t, 2, len(activePolls))
	for _, poll := range activePolls {
		assert.Equal(t, entity.PollStatusActive, poll.Status)
	}
}

func TestGroupPollRepository_Update(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupPollRepository(db)
	ctx := context.Background()

	poll := &entity.GroupPoll{
		GroupID:   primitive.NewObjectID(),
		CreatedBy: primitive.NewObjectID(),
		Question:  "Original question",
		Options: []entity.PollOption{
			{Index: 0, Text: "Option 1", Votes: 0},
		},
		Status:    entity.PollStatusActive,
		CreatedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, poll))

	// Update poll
	poll.Question = "Updated question"
	poll.Options = append(poll.Options, entity.PollOption{Index: 1, Text: "Option 2", Votes: 0})

	err := repo.Update(ctx, poll)
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, poll.ID)
	require.NoError(t, err)
	assert.Equal(t, "Updated question", retrieved.Question)
	assert.Equal(t, 2, len(retrieved.Options))
}

func TestGroupPollRepository_Close(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupPollRepository(db)
	ctx := context.Background()

	poll := &entity.GroupPoll{
		GroupID:   primitive.NewObjectID(),
		CreatedBy: primitive.NewObjectID(),
		Question:  "Poll to close",
		Options: []entity.PollOption{
			{Index: 0, Text: "Yes", Votes: 5},
		},
		Status:    entity.PollStatusActive,
		CreatedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, poll))

	err := repo.Close(ctx, poll.ID)
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, poll.ID)
	require.NoError(t, err)
	assert.Equal(t, entity.PollStatusClosed, retrieved.Status)
}

func TestGroupPollRepository_IncrementVote(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupPollRepository(db)
	ctx := context.Background()

	poll := &entity.GroupPoll{
		GroupID:   primitive.NewObjectID(),
		CreatedBy: primitive.NewObjectID(),
		Question:  "Vote count test",
		Options: []entity.PollOption{
			{Index: 0, Text: "Option A", Votes: 0},
			{Index: 1, Text: "Option B", Votes: 0},
		},
		Status:    entity.PollStatusActive,
		CreatedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, poll))

	// Increment votes
	err := repo.IncrementVote(ctx, poll.ID, 0)
	require.NoError(t, err)

	err = repo.IncrementVote(ctx, poll.ID, 1)
	require.NoError(t, err)

	err = repo.IncrementVote(ctx, poll.ID, 1)
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, poll.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, retrieved.Options[0].Votes)
	assert.Equal(t, 2, retrieved.Options[1].Votes)
}

func TestGroupPollRepository_DecrementVote(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupPollRepository(db)
	ctx := context.Background()

	poll := &entity.GroupPoll{
		GroupID:   primitive.NewObjectID(),
		CreatedBy: primitive.NewObjectID(),
		Question:  "Decrement test",
		Options: []entity.PollOption{
			{Index: 0, Text: "Option A", Votes: 5},
		},
		Status:    entity.PollStatusActive,
		CreatedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, poll))

	err := repo.DecrementVote(ctx, poll.ID, 0)
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, poll.ID)
	require.NoError(t, err)
	assert.Equal(t, 4, retrieved.Options[0].Votes)
}

func TestGroupPollRepository_Delete(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupPollRepository(db)
	ctx := context.Background()

	poll := &entity.GroupPoll{
		GroupID:   primitive.NewObjectID(),
		CreatedBy: primitive.NewObjectID(),
		Question:  "Poll to delete",
		Options: []entity.PollOption{
			{Index: 0, Text: "Yes", Votes: 0},
		},
		Status:    entity.PollStatusActive,
		CreatedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, poll))

	err := repo.Delete(ctx, poll.ID)
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, poll.ID)
	assert.Error(t, err)
	assert.Nil(t, retrieved)
}

func TestGroupPoll_MultipleChoice(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupPollRepository(db)
	ctx := context.Background()

	poll := &entity.GroupPoll{
		GroupID:   primitive.NewObjectID(),
		CreatedBy: primitive.NewObjectID(),
		Question:  "Select all that apply",
		Options: []entity.PollOption{
			{Index: 0, Text: "Option 1", Votes: 0},
			{Index: 1, Text: "Option 2", Votes: 0},
			{Index: 2, Text: "Option 3", Votes: 0},
		},
		AllowMultipleAnswers: true,
		IsAnonymous:          false,
		Status:               entity.PollStatusActive,
		CreatedAt:            time.Now(),
	}
	require.NoError(t, repo.Create(ctx, poll))

	retrieved, err := repo.GetByID(ctx, poll.ID)
	require.NoError(t, err)
	assert.True(t, retrieved.AllowMultipleAnswers)
}

// =====================================================
// PollVote Repository Tests
// =====================================================

func TestPollVoteRepository_Create(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewPollVoteRepository(db)
	ctx := context.Background()

	pollID := primitive.NewObjectID()
	userID := primitive.NewObjectID()

	vote := &entity.PollVote{
		PollID:        pollID,
		UserID:        userID,
		OptionIndices: []int{0},
		VotedAt:       time.Now(),
	}

	err := repo.Create(ctx, vote)
	require.NoError(t, err)
	assert.NotEqual(t, primitive.NilObjectID, vote.ID)
}

func TestPollVoteRepository_GetByPollAndUser(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewPollVoteRepository(db)
	ctx := context.Background()

	pollID := primitive.NewObjectID()
	userID := primitive.NewObjectID()

	vote := &entity.PollVote{
		PollID:        pollID,
		UserID:        userID,
		OptionIndices: []int{1, 2},
		VotedAt:       time.Now(),
	}
	require.NoError(t, repo.Create(ctx, vote))

	retrieved, err := repo.GetByPollAndUser(ctx, pollID, userID)
	require.NoError(t, err)
	assert.Equal(t, pollID, retrieved.PollID)
	assert.Equal(t, userID, retrieved.UserID)
	assert.Equal(t, []int{1, 2}, retrieved.OptionIndices)
}

func TestPollVoteRepository_GetByPollID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewPollVoteRepository(db)
	ctx := context.Background()

	pollID := primitive.NewObjectID()

	// Create 3 votes
	for i := 0; i < 3; i++ {
		vote := &entity.PollVote{
			PollID:        pollID,
			UserID:        primitive.NewObjectID(),
			OptionIndices: []int{i % 2},
			VotedAt:       time.Now(),
		}
		require.NoError(t, repo.Create(ctx, vote))
	}

	votes, err := repo.GetByPollID(ctx, pollID)
	require.NoError(t, err)
	assert.Equal(t, 3, len(votes))
}

func TestPollVoteRepository_Update(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewPollVoteRepository(db)
	ctx := context.Background()

	vote := &entity.PollVote{
		PollID:        primitive.NewObjectID(),
		UserID:        primitive.NewObjectID(),
		OptionIndices: []int{0},
		VotedAt:       time.Now(),
	}
	require.NoError(t, repo.Create(ctx, vote))

	// Change vote
	vote.OptionIndices = []int{1}
	vote.VotedAt = time.Now()

	err := repo.Update(ctx, vote)
	require.NoError(t, err)

	retrieved, err := repo.GetByPollAndUser(ctx, vote.PollID, vote.UserID)
	require.NoError(t, err)
	assert.Equal(t, []int{1}, retrieved.OptionIndices)
}

func TestPollVoteRepository_Delete(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewPollVoteRepository(db)
	ctx := context.Background()

	pollID := primitive.NewObjectID()
	userID := primitive.NewObjectID()

	vote := &entity.PollVote{
		PollID:        pollID,
		UserID:        userID,
		OptionIndices: []int{0},
		VotedAt:       time.Now(),
	}
	require.NoError(t, repo.Create(ctx, vote))

	err := repo.Delete(ctx, pollID, userID)
	require.NoError(t, err)

	retrieved, err := repo.GetByPollAndUser(ctx, pollID, userID)
	assert.Error(t, err)
	assert.Nil(t, retrieved)
}

func TestPollVoteRepository_CountByPollID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewPollVoteRepository(db)
	ctx := context.Background()

	pollID := primitive.NewObjectID()

	// Create 5 votes
	for i := 0; i < 5; i++ {
		vote := &entity.PollVote{
			PollID:        pollID,
			UserID:        primitive.NewObjectID(),
			OptionIndices: []int{0},
			VotedAt:       time.Now(),
		}
		require.NoError(t, repo.Create(ctx, vote))
	}

	count, err := repo.CountByPollID(ctx, pollID)
	require.NoError(t, err)
	assert.Equal(t, int64(5), count)
}

func TestPollVote_ChangeVoteFlow(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	pollRepo := NewGroupPollRepository(db)
	voteRepo := NewPollVoteRepository(db)
	ctx := context.Background()

	// Create poll
	poll := &entity.GroupPoll{
		GroupID:   primitive.NewObjectID(),
		CreatedBy: primitive.NewObjectID(),
		Question:  "Favorite language?",
		Options: []entity.PollOption{
			{Index: 0, Text: "Spanish", Votes: 0},
			{Index: 1, Text: "French", Votes: 0},
			{Index: 2, Text: "Japanese", Votes: 0},
		},
		Status:    entity.PollStatusActive,
		CreatedAt: time.Now(),
	}
	require.NoError(t, pollRepo.Create(ctx, poll))

	userID := primitive.NewObjectID()

	// User votes for Spanish
	vote := &entity.PollVote{
		PollID:        poll.ID,
		UserID:        userID,
		OptionIndices: []int{0},
		VotedAt:       time.Now(),
	}
	require.NoError(t, voteRepo.Create(ctx, vote))
	require.NoError(t, pollRepo.IncrementVote(ctx, poll.ID, 0))

	// User changes vote to French
	require.NoError(t, pollRepo.DecrementVote(ctx, poll.ID, 0))
	vote.OptionIndices = []int{1}
	vote.VotedAt = time.Now()
	require.NoError(t, voteRepo.Update(ctx, vote))
	require.NoError(t, pollRepo.IncrementVote(ctx, poll.ID, 1))

	// Verify final state
	updatedPoll, err := pollRepo.GetByID(ctx, poll.ID)
	require.NoError(t, err)
	assert.Equal(t, 0, updatedPoll.Options[0].Votes)
	assert.Equal(t, 1, updatedPoll.Options[1].Votes)

	updatedVote, err := voteRepo.GetByPollAndUser(ctx, poll.ID, userID)
	require.NoError(t, err)
	assert.Equal(t, []int{1}, updatedVote.OptionIndices)
}

// =====================================================
// GroupEvent Repository Tests
// =====================================================

func TestGroupEventRepository_Create(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupEventRepository(db)
	ctx := context.Background()

	groupID := primitive.NewObjectID()
	creatorID := primitive.NewObjectID()
	scheduledTime := time.Now().Add(24 * time.Hour)

	event := &entity.GroupEvent{
		GroupID:         groupID,
		Title:           "Spanish Conversation Practice",
		Description:     "Let's practice conversational Spanish",
		ScheduledTime:   scheduledTime,
		Duration:        60,
		EventType:       entity.EventTypeConversation,
		MaxParticipants: intPtr(10),
		CreatedBy:       creatorID,
		CreatedAt:       time.Now(),
	}

	err := repo.Create(ctx, event)
	require.NoError(t, err)
	assert.NotEqual(t, primitive.NilObjectID, event.ID)
}

func TestGroupEventRepository_GetByID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupEventRepository(db)
	ctx := context.Background()

	event := &entity.GroupEvent{
		GroupID:       primitive.NewObjectID(),
		Title:         "Grammar Workshop",
		Description:   "Deep dive into grammar",
		ScheduledTime: time.Now().Add(48 * time.Hour),
		Duration:      90,
		EventType:     entity.EventTypeLesson,
		CreatedBy:     primitive.NewObjectID(),
		CreatedAt:     time.Now(),
	}
	require.NoError(t, repo.Create(ctx, event))

	retrieved, err := repo.GetByID(ctx, event.ID)
	require.NoError(t, err)
	assert.Equal(t, event.ID, retrieved.ID)
	assert.Equal(t, "Grammar Workshop", retrieved.Title)
	assert.Equal(t, 90, retrieved.Duration)
}

func TestGroupEventRepository_GetByGroupID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupEventRepository(db)
	ctx := context.Background()

	groupID := primitive.NewObjectID()

	// Create 3 events
	for i := 0; i < 3; i++ {
		event := &entity.GroupEvent{
			GroupID:       groupID,
			Title:         "Event " + string(rune(i)),
			Description:   "Test event",
			ScheduledTime: time.Now().Add(time.Duration(i) * 24 * time.Hour),
			Duration:      60,
			EventType:     entity.EventTypeSocial,
			CreatedBy:     primitive.NewObjectID(),
			CreatedAt:     time.Now(),
		}
		require.NoError(t, repo.Create(ctx, event))
	}

	events, err := repo.GetByGroupID(ctx, groupID, 10, 0)
	require.NoError(t, err)
	assert.Equal(t, 3, len(events))
}

func TestGroupEventRepository_GetUpcomingByGroupID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupEventRepository(db)
	ctx := context.Background()

	groupID := primitive.NewObjectID()

	// Create 2 upcoming events
	for i := 1; i <= 2; i++ {
		event := &entity.GroupEvent{
			GroupID:       groupID,
			Title:         "Upcoming Event",
			Description:   "Future event",
			ScheduledTime: time.Now().Add(time.Duration(i) * 24 * time.Hour),
			Duration:      60,
			EventType:     entity.EventTypeConversation,
			CreatedBy:     primitive.NewObjectID(),
			CreatedAt:     time.Now(),
		}
		require.NoError(t, repo.Create(ctx, event))
	}

	// Create 1 past event
	pastEvent := &entity.GroupEvent{
		GroupID:       groupID,
		Title:         "Past Event",
		Description:   "Past event",
		ScheduledTime: time.Now().Add(-24 * time.Hour),
		Duration:      60,
		EventType:     entity.EventTypeConversation,
		CreatedBy:     primitive.NewObjectID(),
		CreatedAt:     time.Now(),
	}
	require.NoError(t, repo.Create(ctx, pastEvent))

	upcoming, err := repo.GetUpcomingByGroupID(ctx, groupID, 10)
	require.NoError(t, err)
	assert.Equal(t, 2, len(upcoming))
	for _, event := range upcoming {
		assert.True(t, event.ScheduledTime.After(time.Now()))
	}
}

func TestGroupEventRepository_Update(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupEventRepository(db)
	ctx := context.Background()

	event := &entity.GroupEvent{
		GroupID:       primitive.NewObjectID(),
		Title:         "Original Title",
		Description:   "Original description",
		ScheduledTime: time.Now().Add(24 * time.Hour),
		Duration:      60,
		EventType:     entity.EventTypeConversation,
		CreatedBy:     primitive.NewObjectID(),
		CreatedAt:     time.Now(),
	}
	require.NoError(t, repo.Create(ctx, event))

	// Update event
	event.Title = "Updated Title"
	event.Description = "Updated description"
	event.Duration = 90

	err := repo.Update(ctx, event)
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, event.ID)
	require.NoError(t, err)
	assert.Equal(t, "Updated Title", retrieved.Title)
	assert.Equal(t, "Updated description", retrieved.Description)
	assert.Equal(t, 90, retrieved.Duration)
}

func TestGroupEventRepository_Delete(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupEventRepository(db)
	ctx := context.Background()

	event := &entity.GroupEvent{
		GroupID:       primitive.NewObjectID(),
		Title:         "Event to delete",
		Description:   "Test",
		ScheduledTime: time.Now().Add(24 * time.Hour),
		Duration:      60,
		EventType:     entity.EventTypeSocial,
		CreatedBy:     primitive.NewObjectID(),
		CreatedAt:     time.Now(),
	}
	require.NoError(t, repo.Create(ctx, event))

	err := repo.Delete(ctx, event.ID)
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, event.ID)
	assert.Error(t, err)
	assert.Nil(t, retrieved)
}

func TestGroupEvent_MaxParticipants(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupEventRepository(db)
	ctx := context.Background()

	event := &entity.GroupEvent{
		GroupID:         primitive.NewObjectID(),
		Title:           "Limited Event",
		Description:     "Only 5 participants",
		ScheduledTime:   time.Now().Add(24 * time.Hour),
		Duration:        60,
		EventType:       entity.EventTypeStudyGroup,
		MaxParticipants: intPtr(5),
		CreatedBy:       primitive.NewObjectID(),
		CreatedAt:       time.Now(),
	}
	require.NoError(t, repo.Create(ctx, event))

	retrieved, err := repo.GetByID(ctx, event.ID)
	require.NoError(t, err)
	require.NotNil(t, retrieved.MaxParticipants)
	assert.Equal(t, 5, *retrieved.MaxParticipants)
}

// =====================================================
// EventRSVP Repository Tests
// =====================================================

func TestEventRSVPRepository_Create(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewEventRSVPRepository(db)
	ctx := context.Background()

	eventID := primitive.NewObjectID()
	userID := primitive.NewObjectID()

	rsvp := &entity.EventRSVP{
		EventID:     eventID,
		UserID:      userID,
		Status:      entity.RSVPGoing,
		RespondedAt: time.Now(),
	}

	err := repo.Create(ctx, rsvp)
	require.NoError(t, err)
	assert.NotEqual(t, primitive.NilObjectID, rsvp.ID)
}

func TestEventRSVPRepository_GetByEventAndUser(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewEventRSVPRepository(db)
	ctx := context.Background()

	eventID := primitive.NewObjectID()
	userID := primitive.NewObjectID()

	rsvp := &entity.EventRSVP{
		EventID:     eventID,
		UserID:      userID,
		Status:      entity.RSVPMaybe,
		RespondedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, rsvp))

	retrieved, err := repo.GetByEventAndUser(ctx, eventID, userID)
	require.NoError(t, err)
	assert.Equal(t, eventID, retrieved.EventID)
	assert.Equal(t, userID, retrieved.UserID)
	assert.Equal(t, entity.RSVPMaybe, retrieved.Status)
}

func TestEventRSVPRepository_GetByEventID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewEventRSVPRepository(db)
	ctx := context.Background()

	eventID := primitive.NewObjectID()

	// Create 3 RSVPs
	statuses := []entity.RSVPStatus{entity.RSVPGoing, entity.RSVPMaybe, entity.RSVPNotGoing}
	for _, status := range statuses {
		rsvp := &entity.EventRSVP{
			EventID:     eventID,
			UserID:      primitive.NewObjectID(),
			Status:      status,
			RespondedAt: time.Now(),
		}
		require.NoError(t, repo.Create(ctx, rsvp))
	}

	rsvps, err := repo.GetByEventID(ctx, eventID)
	require.NoError(t, err)
	assert.Equal(t, 3, len(rsvps))
}

func TestEventRSVPRepository_GetGoingByEventID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewEventRSVPRepository(db)
	ctx := context.Background()

	eventID := primitive.NewObjectID()

	// Create 2 "going" RSVPs
	for i := 0; i < 2; i++ {
		rsvp := &entity.EventRSVP{
			EventID:     eventID,
			UserID:      primitive.NewObjectID(),
			Status:      entity.RSVPGoing,
			RespondedAt: time.Now(),
		}
		require.NoError(t, repo.Create(ctx, rsvp))
	}

	// Create 1 "maybe" and 1 "not going"
	for _, status := range []entity.RSVPStatus{entity.RSVPMaybe, entity.RSVPNotGoing} {
		rsvp := &entity.EventRSVP{
			EventID:     eventID,
			UserID:      primitive.NewObjectID(),
			Status:      status,
			RespondedAt: time.Now(),
		}
		require.NoError(t, repo.Create(ctx, rsvp))
	}

	going, err := repo.GetGoingByEventID(ctx, eventID)
	require.NoError(t, err)
	assert.Equal(t, 2, len(going))
	for _, rsvp := range going {
		assert.Equal(t, entity.RSVPGoing, rsvp.Status)
	}
}

func TestEventRSVPRepository_Update(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewEventRSVPRepository(db)
	ctx := context.Background()

	rsvp := &entity.EventRSVP{
		EventID:     primitive.NewObjectID(),
		UserID:      primitive.NewObjectID(),
		Status:      entity.RSVPMaybe,
		RespondedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, rsvp))

	// Change RSVP to "going"
	rsvp.Status = entity.RSVPGoing
	rsvp.RespondedAt = time.Now()

	err := repo.Update(ctx, rsvp)
	require.NoError(t, err)

	retrieved, err := repo.GetByEventAndUser(ctx, rsvp.EventID, rsvp.UserID)
	require.NoError(t, err)
	assert.Equal(t, entity.RSVPGoing, retrieved.Status)
}

func TestEventRSVPRepository_Delete(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewEventRSVPRepository(db)
	ctx := context.Background()

	eventID := primitive.NewObjectID()
	userID := primitive.NewObjectID()

	rsvp := &entity.EventRSVP{
		EventID:     eventID,
		UserID:      userID,
		Status:      entity.RSVPGoing,
		RespondedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, rsvp))

	err := repo.Delete(ctx, eventID, userID)
	require.NoError(t, err)

	retrieved, err := repo.GetByEventAndUser(ctx, eventID, userID)
	assert.Error(t, err)
	assert.Nil(t, retrieved)
}

func TestEventRSVPRepository_CountByEventIDAndStatus(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewEventRSVPRepository(db)
	ctx := context.Background()

	eventID := primitive.NewObjectID()

	// Create 3 "going", 2 "maybe", 1 "not going"
	counts := map[entity.RSVPStatus]int{
		entity.RSVPGoing:    3,
		entity.RSVPMaybe:    2,
		entity.RSVPNotGoing: 1,
	}

	for status, count := range counts {
		for i := 0; i < count; i++ {
			rsvp := &entity.EventRSVP{
				EventID:     eventID,
				UserID:      primitive.NewObjectID(),
				Status:      status,
				RespondedAt: time.Now(),
			}
			require.NoError(t, repo.Create(ctx, rsvp))
		}
	}

	// Verify counts
	goingCount, err := repo.CountByEventIDAndStatus(ctx, eventID, entity.RSVPGoing)
	require.NoError(t, err)
	assert.Equal(t, int64(3), goingCount)

	maybeCount, err := repo.CountByEventIDAndStatus(ctx, eventID, entity.RSVPMaybe)
	require.NoError(t, err)
	assert.Equal(t, int64(2), maybeCount)

	notGoingCount, err := repo.CountByEventIDAndStatus(ctx, eventID, entity.RSVPNotGoing)
	require.NoError(t, err)
	assert.Equal(t, int64(1), notGoingCount)
}

func TestEventRSVP_ChangeResponseFlow(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewEventRSVPRepository(db)
	ctx := context.Background()

	eventID := primitive.NewObjectID()
	userID := primitive.NewObjectID()

	// User initially RSVPs as "maybe"
	rsvp := &entity.EventRSVP{
		EventID:     eventID,
		UserID:      userID,
		Status:      entity.RSVPMaybe,
		RespondedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, rsvp))

	// User changes to "going"
	rsvp.Status = entity.RSVPGoing
	rsvp.RespondedAt = time.Now()
	require.NoError(t, repo.Update(ctx, rsvp))

	retrieved, err := repo.GetByEventAndUser(ctx, eventID, userID)
	require.NoError(t, err)
	assert.Equal(t, entity.RSVPGoing, retrieved.Status)

	// User changes to "not going"
	rsvp.Status = entity.RSVPNotGoing
	rsvp.RespondedAt = time.Now()
	require.NoError(t, repo.Update(ctx, rsvp))

	retrieved, err = repo.GetByEventAndUser(ctx, eventID, userID)
	require.NoError(t, err)
	assert.Equal(t, entity.RSVPNotGoing, retrieved.Status)
}

func TestGroupEvent_FullEventFlow(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	eventRepo := NewGroupEventRepository(db)
	rsvpRepo := NewEventRSVPRepository(db)
	ctx := context.Background()

	// Create event with max 3 participants
	event := &entity.GroupEvent{
		GroupID:         primitive.NewObjectID(),
		Title:           "Limited Study Session",
		Description:     "Small group session",
		ScheduledTime:   time.Now().Add(24 * time.Hour),
		Duration:        60,
		EventType:       entity.EventTypeStudyGroup,
		MaxParticipants: intPtr(3),
		CreatedBy:       primitive.NewObjectID(),
		CreatedAt:       time.Now(),
	}
	require.NoError(t, eventRepo.Create(ctx, event))

	// 3 users RSVP as "going"
	for i := 0; i < 3; i++ {
		rsvp := &entity.EventRSVP{
			EventID:     event.ID,
			UserID:      primitive.NewObjectID(),
			Status:      entity.RSVPGoing,
			RespondedAt: time.Now(),
		}
		require.NoError(t, rsvpRepo.Create(ctx, rsvp))
	}

	// Verify count
	goingCount, err := rsvpRepo.CountByEventIDAndStatus(ctx, event.ID, entity.RSVPGoing)
	require.NoError(t, err)
	assert.Equal(t, int64(3), goingCount)
	assert.Equal(t, *event.MaxParticipants, int(goingCount))
}

// Helper function
func intPtr(i int) *int {
	return &i
}
