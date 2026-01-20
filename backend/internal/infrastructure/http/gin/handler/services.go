package handler

import (
	"context"
	"log"

	"github.com/lingualink/backend/config"
	"github.com/lingualink/backend/internal/application/usecase"
	"github.com/lingualink/backend/internal/domain/entity"
	"github.com/lingualink/backend/internal/infrastructure/persistence/mongodb"
	"github.com/lingualink/backend/internal/infrastructure/persistence/redis"
	"github.com/lingualink/backend/internal/infrastructure/websocket"
	"github.com/lingualink/backend/internal/pkg/utils"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Services holds all the services used by handlers
type Services struct {
	Repos        *mongodb.Repositories
	Redis        *redis.Client
	WSHub        *websocket.Hub
	JWTManager   *utils.JWTManager
	Config       *config.Config
	ConnectionUC usecase.ConnectionUseCase
	ChatUC       usecase.ChatUseCase
	GroupUC      usecase.GroupUseCase
}

// NewServices creates a new Services instance
func NewServices(repos *mongodb.Repositories, redisClient *redis.Client, wsHub *websocket.Hub, cfg *config.Config) *Services {
	jwtManager := utils.NewJWTManager(
		cfg.JWT.AccessSecret,
		cfg.JWT.RefreshSecret,
		cfg.JWT.AccessExpiry,
		cfg.JWT.RefreshExpiry,
	)

	// Initialize connection use case
	connectionUC := usecase.NewConnectionUseCase(
		repos.Users,
		repos.ConnectionRequests,
		repos.Connections,
		repos.ConnectionSettings,
		repos.BlockedUsers,
		repos.Chats,
		repos.ChatMembers,
	)

	// Initialize chat use case
	chatUC := usecase.NewChatUseCase(
		repos.Chats,
		repos.ChatMembers,
		repos.Messages,
		repos.Users,
		repos.Connections,
		repos.BlockedUsers,
		repos.Groups,
		repos.GroupMembers,
		wsHub,
	)

	// Initialize group use case
	groupUC := usecase.NewGroupUseCase(
		repos.Groups,
		repos.GroupMembers,
		repos.GroupJoinRequests,
		repos.GroupPolls,
		repos.PollVotes,
		repos.GroupEvents,
		repos.EventRSVPs,
		repos.Users,
		repos.Connections,
		repos.Chats,
		repos.ChatMembers,
		repos.Messages,
	)

	svc := &Services{
		Repos:        repos,
		Redis:        redisClient,
		WSHub:        wsHub,
		JWTManager:   jwtManager,
		Config:       cfg,
		ConnectionUC: connectionUC,
		ChatUC:       chatUC,
		GroupUC:      groupUC,
	}

	// Set up privacy-aware presence handler
	wsHub.SetPresenceHandler(svc.handlePresenceChange)

	return svc
}

// handlePresenceChange broadcasts presence based on user privacy settings
func (s *Services) handlePresenceChange(userID primitive.ObjectID, status string) {
	ctx := context.Background()

	// Get user to check privacy settings
	user, err := s.Repos.Users.GetByID(ctx, userID)
	if err != nil || user == nil {
		log.Printf("Failed to get user for presence: %v", err)
		// Fallback to broadcasting to all
		s.WSHub.BroadcastPresence(userID, status)
		return
	}

	visibility := user.PrivacySettings.OnlineStatusVisibility
	if visibility == "" {
		visibility = entity.VisibilityEveryone // Default
	}

	// Get user's connections for filtering
	connections, _ := s.Repos.Connections.GetByUserID(ctx, userID, 1000, 0)
	connectionIDs := make(map[primitive.ObjectID]bool)
	for _, conn := range connections {
		otherUserID := conn.GetOtherUser(userID)
		connectionIDs[otherUserID] = true
	}

	switch visibility {
	case entity.VisibilityNobody:
		// Broadcast "offline" to everyone (hide real status)
		s.WSHub.BroadcastPresence(userID, "offline")
		log.Printf("Presence for %s broadcast as offline to everyone (privacy: nobody)", userID.Hex())

	case entity.VisibilityConnectionsOnly:
		// Broadcast real status to connections
		if len(connectionIDs) > 0 {
			recipients := make([]primitive.ObjectID, 0, len(connectionIDs))
			for id := range connectionIDs {
				recipients = append(recipients, id)
			}
			s.WSHub.BroadcastPresenceToUsers(userID, status, recipients)
			log.Printf("Presence for %s broadcast to %d connections", userID.Hex(), len(recipients))
		}
		// Broadcast "offline" to non-connections (they shouldn't see status)
		// This is handled implicitly - non-connections won't receive the update

	case entity.VisibilityEveryone:
		fallthrough
	default:
		// Broadcast real status to everyone
		s.WSHub.BroadcastPresence(userID, status)
		log.Printf("Presence for %s broadcast to everyone", userID.Hex())
	}
}
