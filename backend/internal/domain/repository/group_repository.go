package repository

import (
	"context"

	"github.com/lingualink/backend/internal/domain/entity"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// GroupRepository defines the interface for group operations
type GroupRepository interface {
	// Create
	Create(ctx context.Context, group *entity.Group) error

	// Read
	GetByID(ctx context.Context, id primitive.ObjectID) (*entity.Group, error)
	GetByHandle(ctx context.Context, handle string) (*entity.Group, error)
	GetByInviteCode(ctx context.Context, code string) (*entity.Group, error)
	GetByCreator(ctx context.Context, creatorID primitive.ObjectID, limit, offset int) ([]*entity.Group, error)
	GetPublicGroups(ctx context.Context, langCode string, limit, offset int) ([]*entity.Group, error)
	SearchGroups(ctx context.Context, query string, limit, offset int) ([]*entity.Group, error)

	// Update
	Update(ctx context.Context, group *entity.Group) error
	UpdateMemberCount(ctx context.Context, id primitive.ObjectID, delta int) error
	UpdateSettings(ctx context.Context, id primitive.ObjectID, settings entity.GroupSettings) error
	UpdateInviteCode(ctx context.Context, id primitive.ObjectID, code string, expiry *primitive.DateTime) error

	// Delete
	Delete(ctx context.Context, id primitive.ObjectID) error
}

// GroupMemberRepository defines the interface for group member operations
type GroupMemberRepository interface {
	// Create
	Create(ctx context.Context, member *entity.GroupMember) error

	// Read
	GetByID(ctx context.Context, id primitive.ObjectID) (*entity.GroupMember, error)
	GetByGroupAndUser(ctx context.Context, groupID, userID primitive.ObjectID) (*entity.GroupMember, error)
	GetByGroupID(ctx context.Context, groupID primitive.ObjectID, limit, offset int) ([]*entity.GroupMember, error)
	GetByUserID(ctx context.Context, userID primitive.ObjectID) ([]*entity.GroupMember, error)
	GetAdminsByGroupID(ctx context.Context, groupID primitive.ObjectID) ([]*entity.GroupMember, error)
	GetModeratorsByGroupID(ctx context.Context, groupID primitive.ObjectID) ([]*entity.GroupMember, error)
	IsMember(ctx context.Context, groupID, userID primitive.ObjectID) (bool, error)
	CountByGroupID(ctx context.Context, groupID primitive.ObjectID) (int64, error)

	// Update
	Update(ctx context.Context, member *entity.GroupMember) error
	UpdateRole(ctx context.Context, groupID, userID primitive.ObjectID, role entity.GroupRole) error
	UpdateNotificationPref(ctx context.Context, groupID, userID primitive.ObjectID, pref entity.NotificationPref) error
	AddStrike(ctx context.Context, groupID, userID primitive.ObjectID) error
	Ban(ctx context.Context, groupID, userID, bannedBy primitive.ObjectID, reason string) error
	Unban(ctx context.Context, groupID, userID primitive.ObjectID) error

	// Delete
	Delete(ctx context.Context, groupID, userID primitive.ObjectID) error
	DeleteByGroupID(ctx context.Context, groupID primitive.ObjectID) error
}

// GroupJoinRequestRepository defines the interface for group join request operations
type GroupJoinRequestRepository interface {
	Create(ctx context.Context, request *entity.GroupJoinRequest) error
	GetByID(ctx context.Context, id primitive.ObjectID) (*entity.GroupJoinRequest, error)
	GetPendingByGroupID(ctx context.Context, groupID primitive.ObjectID, limit, offset int) ([]*entity.GroupJoinRequest, error)
	GetByGroupAndUser(ctx context.Context, groupID, userID primitive.ObjectID) (*entity.GroupJoinRequest, error)
	UpdateStatus(ctx context.Context, id primitive.ObjectID, status entity.JoinRequestStatus, reviewedBy primitive.ObjectID) error
	Delete(ctx context.Context, id primitive.ObjectID) error
	CountPendingByGroupID(ctx context.Context, groupID primitive.ObjectID) (int64, error)
}

// GroupPollRepository defines the interface for group poll operations
type GroupPollRepository interface {
	Create(ctx context.Context, poll *entity.GroupPoll) error
	GetByID(ctx context.Context, id primitive.ObjectID) (*entity.GroupPoll, error)
	GetByGroupID(ctx context.Context, groupID primitive.ObjectID, limit, offset int) ([]*entity.GroupPoll, error)
	GetActiveByGroupID(ctx context.Context, groupID primitive.ObjectID) ([]*entity.GroupPoll, error)
	Update(ctx context.Context, poll *entity.GroupPoll) error
	Close(ctx context.Context, id primitive.ObjectID) error
	IncrementVote(ctx context.Context, pollID primitive.ObjectID, optionIndex int) error
	DecrementVote(ctx context.Context, pollID primitive.ObjectID, optionIndex int) error
	Delete(ctx context.Context, id primitive.ObjectID) error
}

// PollVoteRepository defines the interface for poll vote operations
type PollVoteRepository interface {
	Create(ctx context.Context, vote *entity.PollVote) error
	GetByPollAndUser(ctx context.Context, pollID, userID primitive.ObjectID) (*entity.PollVote, error)
	GetByPollID(ctx context.Context, pollID primitive.ObjectID) ([]*entity.PollVote, error)
	Update(ctx context.Context, vote *entity.PollVote) error
	Delete(ctx context.Context, pollID, userID primitive.ObjectID) error
	CountByPollID(ctx context.Context, pollID primitive.ObjectID) (int64, error)
}

// GroupEventRepository defines the interface for group event operations
type GroupEventRepository interface {
	Create(ctx context.Context, event *entity.GroupEvent) error
	GetByID(ctx context.Context, id primitive.ObjectID) (*entity.GroupEvent, error)
	GetByGroupID(ctx context.Context, groupID primitive.ObjectID, limit, offset int) ([]*entity.GroupEvent, error)
	GetUpcomingByGroupID(ctx context.Context, groupID primitive.ObjectID, limit int) ([]*entity.GroupEvent, error)
	Update(ctx context.Context, event *entity.GroupEvent) error
	Delete(ctx context.Context, id primitive.ObjectID) error
}

// EventRSVPRepository defines the interface for event RSVP operations
type EventRSVPRepository interface {
	Create(ctx context.Context, rsvp *entity.EventRSVP) error
	GetByEventAndUser(ctx context.Context, eventID, userID primitive.ObjectID) (*entity.EventRSVP, error)
	GetByEventID(ctx context.Context, eventID primitive.ObjectID) ([]*entity.EventRSVP, error)
	GetGoingByEventID(ctx context.Context, eventID primitive.ObjectID) ([]*entity.EventRSVP, error)
	Update(ctx context.Context, rsvp *entity.EventRSVP) error
	Delete(ctx context.Context, eventID, userID primitive.ObjectID) error
	CountByEventIDAndStatus(ctx context.Context, eventID primitive.ObjectID, status entity.RSVPStatus) (int64, error)
}
