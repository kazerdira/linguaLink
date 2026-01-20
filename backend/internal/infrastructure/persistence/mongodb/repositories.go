package mongodb

import (
	"github.com/lingualink/backend/internal/domain/repository"
	"go.mongodb.org/mongo-driver/mongo"
)

// Repositories contains all repository implementations
type Repositories struct {
	Users              repository.UserRepository
	LanguageProfiles   repository.LanguageProfileRepository
	Chats              repository.ChatRepository
	ChatMembers        repository.ChatMemberRepository
	Messages           repository.MessageRepository
	ConnectionRequests repository.ConnectionRequestRepository
	Connections        repository.ConnectionRepository
	ConnectionSettings repository.ConnectionSettingsRepository
	BlockedUsers       repository.BlockedUserRepository
	Follows            repository.FollowRepository
	Groups             repository.GroupRepository
	GroupMembers       repository.GroupMemberRepository
	GroupJoinRequests  repository.GroupJoinRequestRepository
	GroupPolls         repository.GroupPollRepository
	PollVotes          repository.PollVoteRepository
	GroupEvents        repository.GroupEventRepository
	EventRSVPs         repository.EventRSVPRepository
	Auth               repository.AuthRepository
	Notifications      repository.NotificationRepository
	DeviceTokens       repository.DeviceTokenRepository
}

// NewRepositories creates all repository implementations
func NewRepositories(db *mongo.Database) *Repositories {
	return &Repositories{
		Users:              NewUserRepository(db),
		LanguageProfiles:   NewLanguageProfileRepository(db),
		Chats:              NewChatRepository(db),
		ChatMembers:        NewChatMemberRepository(db),
		Messages:           NewMessageRepository(db),
		ConnectionRequests: NewConnectionRequestRepository(db),
		Connections:        NewConnectionRepository(db),
		ConnectionSettings: NewConnectionSettingsRepository(db),
		BlockedUsers:       NewBlockedUserRepository(db),
		Follows:            NewFollowRepository(db),
		Groups:             NewGroupRepository(db),
		GroupMembers:       NewGroupMemberRepository(db),
		GroupJoinRequests:  NewGroupJoinRequestRepository(db),
		GroupPolls:         NewGroupPollRepository(db),
		PollVotes:          NewPollVoteRepository(db),
		GroupEvents:        NewGroupEventRepository(db),
		EventRSVPs:         NewEventRSVPRepository(db),
		Auth:               NewAuthRepository(db),
		Notifications:      NewNotificationRepository(db),
		DeviceTokens:       NewDeviceTokenRepository(db),
	}
}
