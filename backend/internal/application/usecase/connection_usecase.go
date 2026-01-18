package usecase

import (
	"context"
	"time"

	"github.com/lingualink/backend/internal/domain/entity"
	"github.com/lingualink/backend/internal/domain/repository"
	"github.com/lingualink/backend/internal/pkg/constants"
	"github.com/lingualink/backend/internal/pkg/errors"
	"github.com/lingualink/backend/internal/pkg/utils"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ConnectionUseCase defines the connection management use case
type ConnectionUseCase interface {
	SendRequest(ctx context.Context, senderID primitive.ObjectID, input SendConnectionRequestInput) (*ConnectionRequestOutput, error)
	GetPendingRequests(ctx context.Context, userID primitive.ObjectID, limit, offset int) ([]*ConnectionRequestOutput, error)
	GetSentRequests(ctx context.Context, userID primitive.ObjectID, limit, offset int) ([]*ConnectionRequestOutput, error)
	AcceptRequest(ctx context.Context, userID, requestID primitive.ObjectID) (*ConnectionOutput, error)
	DeclineRequest(ctx context.Context, userID, requestID primitive.ObjectID) error
	CancelRequest(ctx context.Context, userID, requestID primitive.ObjectID) error
	CancelRequestByTargetUser(ctx context.Context, senderID, targetUserID primitive.ObjectID) error
	GetConnections(ctx context.Context, userID primitive.ObjectID, limit, offset int) ([]*ConnectionOutput, error)
	RemoveConnection(ctx context.Context, userID, connectionID primitive.ObjectID) error
	ToggleFavorite(ctx context.Context, userID, connectionID primitive.ObjectID) error
	BlockUser(ctx context.Context, blockerID, blockedID primitive.ObjectID, reason entity.BlockReason) error
	UnblockUser(ctx context.Context, blockerID, blockedID primitive.ObjectID) error
	GetBlockedUsers(ctx context.Context, userID primitive.ObjectID, limit, offset int) ([]*BlockedUserOutput, error)
}

// SendConnectionRequestInput is the input for sending a connection request
type SendConnectionRequestInput struct {
	ReceiverID    primitive.ObjectID
	Message       string
	LanguageFocus string
}

// ConnectionRequestOutput represents a connection request
type ConnectionRequestOutput struct {
	ID            string    `json:"id"`
	SenderID      string    `json:"sender_id"`
	ReceiverID    string    `json:"receiver_id"`
	Message       string    `json:"message"`
	LanguageFocus string    `json:"language_focus"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	ExpiresAt     time.Time `json:"expires_at"`
	// Embedded user info
	User *PublicUserOutput `json:"user,omitempty"`
}

// ConnectionOutput represents a connection
type ConnectionOutput struct {
	ID                 string    `json:"id"`
	OtherUserID        string    `json:"other_user_id"`
	LanguageFocus      string    `json:"language_focus"`
	ConnectedAt        time.Time `json:"connected_at"`
	TotalMessages      int64     `json:"total_messages"`
	LastMessageAt      time.Time `json:"last_message_at,omitempty"`
	ConnectionStrength int       `json:"connection_strength"`
	IsFavorite         bool      `json:"is_favorite"`
	ChatID             string    `json:"chat_id"`
	// Embedded user info
	User *PublicUserOutput `json:"user,omitempty"`
}

// BlockedUserOutput represents a blocked user
type BlockedUserOutput struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Username  string    `json:"username"`
	BlockedAt time.Time `json:"blocked_at"`
}

// connectionUseCase implements ConnectionUseCase
type connectionUseCase struct {
	userRepo       repository.UserRepository
	requestRepo    repository.ConnectionRequestRepository
	connectionRepo repository.ConnectionRepository
	settingsRepo   repository.ConnectionSettingsRepository
	blockedRepo    repository.BlockedUserRepository
	chatRepo       repository.ChatRepository
	chatMemberRepo repository.ChatMemberRepository
}

// NewConnectionUseCase creates a new connection use case
func NewConnectionUseCase(
	userRepo repository.UserRepository,
	requestRepo repository.ConnectionRequestRepository,
	connectionRepo repository.ConnectionRepository,
	settingsRepo repository.ConnectionSettingsRepository,
	blockedRepo repository.BlockedUserRepository,
	chatRepo repository.ChatRepository,
	chatMemberRepo repository.ChatMemberRepository,
) ConnectionUseCase {
	return &connectionUseCase{
		userRepo:       userRepo,
		requestRepo:    requestRepo,
		connectionRepo: connectionRepo,
		settingsRepo:   settingsRepo,
		blockedRepo:    blockedRepo,
		chatRepo:       chatRepo,
		chatMemberRepo: chatMemberRepo,
	}
}

func (uc *connectionUseCase) SendRequest(ctx context.Context, senderID primitive.ObjectID, input SendConnectionRequestInput) (*ConnectionRequestOutput, error) {
	// Validate
	if senderID == input.ReceiverID {
		return nil, errors.ErrCannotConnectSelf
	}

	if err := utils.ValidateConnectionMessage(input.Message); err != nil {
		return nil, errors.ValidationError(err.Error())
	}

	// Language focus is optional, but if provided must be valid
	if input.LanguageFocus != "" {
		if err := utils.ValidateLanguageCode(input.LanguageFocus); err != nil {
			return nil, errors.ValidationError(err.Error())
		}
	}

	// Check if blocked
	blocked, err := uc.blockedRepo.IsBlockedEitherWay(ctx, senderID, input.ReceiverID)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to check access", 500)
	}
	if blocked {
		return nil, errors.ErrUserBlocked
	}

	// Check if already connected
	connected, err := uc.connectionRepo.AreConnected(ctx, senderID, input.ReceiverID)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to check connection", 500)
	}
	if connected {
		return nil, errors.ErrAlreadyConnected
	}

	// Check for existing pending request
	existing, err := uc.requestRepo.GetBySenderAndReceiver(ctx, senderID, input.ReceiverID)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to check requests", 500)
	}
	if existing != nil && existing.IsPending() {
		return nil, errors.ErrPendingRequestExists
	}

	// Check daily limit
	sentToday, err := uc.requestRepo.CountSentToday(ctx, senderID)
	if err == nil && sentToday >= constants.MaxConnectionRequestsPerDay {
		return nil, errors.ErrDailyLimitReached
	}

	// Check cooldown
	lastRequest, _ := uc.requestRepo.GetLastRequestToUser(ctx, senderID, input.ReceiverID)
	if lastRequest != nil {
		cooldown := time.Duration(constants.ConnectionRequestCooldownDays) * 24 * time.Hour
		if time.Since(lastRequest.CreatedAt) < cooldown {
			return nil, errors.ErrCooldownActive
		}
	}

	// Create request
	request := entity.NewConnectionRequest(senderID, input.ReceiverID, input.Message, input.LanguageFocus)
	if err := uc.requestRepo.Create(ctx, request); err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to create request", 500)
	}

	return &ConnectionRequestOutput{
		ID:            request.ID.Hex(),
		SenderID:      request.SenderID.Hex(),
		ReceiverID:    request.ReceiverID.Hex(),
		Message:       request.Message,
		LanguageFocus: request.LanguageFocus,
		Status:        string(request.Status),
		CreatedAt:     request.CreatedAt,
		ExpiresAt:     request.ExpiresAt,
	}, nil
}

func (uc *connectionUseCase) GetPendingRequests(ctx context.Context, userID primitive.ObjectID, limit, offset int) ([]*ConnectionRequestOutput, error) {
	requests, err := uc.requestRepo.GetPendingByReceiverID(ctx, userID, limit, offset)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to fetch requests", 500)
	}

	output := make([]*ConnectionRequestOutput, 0, len(requests))
	for _, r := range requests {
		reqOutput := &ConnectionRequestOutput{
			ID:            r.ID.Hex(),
			SenderID:      r.SenderID.Hex(),
			ReceiverID:    r.ReceiverID.Hex(),
			Message:       r.Message,
			LanguageFocus: r.LanguageFocus,
			Status:        string(r.Status),
			CreatedAt:     r.CreatedAt,
			ExpiresAt:     r.ExpiresAt,
		}

		// Fetch sender info
		sender, err := uc.userRepo.GetByID(ctx, r.SenderID)
		if err == nil && sender != nil {
			reqOutput.User = &PublicUserOutput{
				ID:                sender.ID.Hex(),
				Username:          sender.Username,
				DisplayName:       sender.DisplayName,
				ProfilePictureURL: sender.ProfilePictureURL,
				Bio:               sender.Bio,
			}
		}

		output = append(output, reqOutput)
	}

	return output, nil
}

func (uc *connectionUseCase) GetSentRequests(ctx context.Context, userID primitive.ObjectID, limit, offset int) ([]*ConnectionRequestOutput, error) {
	requests, err := uc.requestRepo.GetPendingSentByUserID(ctx, userID, limit, offset)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to fetch requests", 500)
	}

	output := make([]*ConnectionRequestOutput, 0, len(requests))
	for _, r := range requests {
		output = append(output, &ConnectionRequestOutput{
			ID:            r.ID.Hex(),
			SenderID:      r.SenderID.Hex(),
			ReceiverID:    r.ReceiverID.Hex(),
			Message:       r.Message,
			LanguageFocus: r.LanguageFocus,
			Status:        string(r.Status),
			CreatedAt:     r.CreatedAt,
			ExpiresAt:     r.ExpiresAt,
		})
	}

	return output, nil
}

func (uc *connectionUseCase) AcceptRequest(ctx context.Context, userID, requestID primitive.ObjectID) (*ConnectionOutput, error) {
	request, err := uc.requestRepo.GetByID(ctx, requestID)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to fetch request", 500)
	}
	if request == nil {
		return nil, errors.ErrRequestNotFound
	}

	// Verify receiver
	if request.ReceiverID != userID {
		return nil, errors.Forbidden("Cannot accept this request")
	}

	// Check status
	if !request.IsPending() {
		if request.IsExpired() {
			return nil, errors.ErrRequestExpired
		}
		return nil, errors.ValidationError("Request is no longer pending")
	}

	// Accept request
	request.Accept()
	uc.requestRepo.UpdateStatus(ctx, requestID, entity.ConnectionRequestAccepted)

	// Create connection (without chat - chat will be created on-demand when users start messaging)
	connection := entity.NewConnection(request)
	if err := uc.connectionRepo.Create(ctx, connection); err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to create connection", 500)
	}

	// Create settings for both users
	uc.settingsRepo.Create(ctx, entity.NewConnectionSettings(connection.ID, request.SenderID))
	uc.settingsRepo.Create(ctx, entity.NewConnectionSettings(connection.ID, request.ReceiverID))

	return &ConnectionOutput{
		ID:                 connection.ID.Hex(),
		OtherUserID:        request.SenderID.Hex(),
		LanguageFocus:      connection.LanguageFocus,
		ConnectedAt:        connection.ConnectedAt,
		ConnectionStrength: connection.ConnectionStrength,
		ChatID:             "", // No chat yet - will be created when users start messaging
	}, nil
}

func (uc *connectionUseCase) DeclineRequest(ctx context.Context, userID, requestID primitive.ObjectID) error {
	request, err := uc.requestRepo.GetByID(ctx, requestID)
	if err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to fetch request", 500)
	}
	if request == nil {
		return errors.ErrRequestNotFound
	}

	if request.ReceiverID != userID {
		return errors.Forbidden("Cannot decline this request")
	}

	if !request.IsPending() {
		return errors.ValidationError("Request is no longer pending")
	}

	return uc.requestRepo.UpdateStatus(ctx, requestID, entity.ConnectionRequestDeclined)
}

func (uc *connectionUseCase) CancelRequest(ctx context.Context, userID, requestID primitive.ObjectID) error {
	request, err := uc.requestRepo.GetByID(ctx, requestID)
	if err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to fetch request", 500)
	}
	if request == nil {
		return errors.ErrRequestNotFound
	}

	if request.SenderID != userID {
		return errors.Forbidden("Cannot cancel this request")
	}

	if !request.IsPending() {
		return errors.ValidationError("Request is no longer pending")
	}

	return uc.requestRepo.UpdateStatus(ctx, requestID, entity.ConnectionRequestCancelled)
}

func (uc *connectionUseCase) CancelRequestByTargetUser(ctx context.Context, senderID, targetUserID primitive.ObjectID) error {
	// Find the pending request from sender to target
	request, err := uc.requestRepo.GetPendingBySenderAndReceiver(ctx, senderID, targetUserID)
	if err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to fetch request", 500)
	}
	if request == nil {
		return errors.ErrRequestNotFound
	}

	return uc.requestRepo.UpdateStatus(ctx, request.ID, entity.ConnectionRequestCancelled)
}

func (uc *connectionUseCase) GetConnections(ctx context.Context, userID primitive.ObjectID, limit, offset int) ([]*ConnectionOutput, error) {
	connections, err := uc.connectionRepo.GetByUserID(ctx, userID, limit, offset)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to fetch connections", 500)
	}

	output := make([]*ConnectionOutput, 0, len(connections))
	for _, c := range connections {
		otherUserID := c.GetOtherUser(userID)

		conn := &ConnectionOutput{
			ID:                 c.ID.Hex(),
			OtherUserID:        otherUserID.Hex(),
			LanguageFocus:      c.LanguageFocus,
			ConnectedAt:        c.ConnectedAt,
			TotalMessages:      c.TotalMessages,
			ConnectionStrength: c.ConnectionStrength,
		}

		// Handle optional ChatID (nil when chat not yet created)
		if c.ChatID != nil {
			conn.ChatID = c.ChatID.Hex()
		}

		if c.LastMessageAt != nil {
			conn.LastMessageAt = *c.LastMessageAt
		}

		// Check if favorite
		settings, _ := uc.settingsRepo.GetByConnectionAndUser(ctx, c.ID, userID)
		if settings != nil {
			conn.IsFavorite = settings.IsFavorite
		}

		output = append(output, conn)
	}

	return output, nil
}

func (uc *connectionUseCase) RemoveConnection(ctx context.Context, userID, connectionID primitive.ObjectID) error {
	connection, err := uc.connectionRepo.GetByID(ctx, connectionID)
	if err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to fetch connection", 500)
	}
	if connection == nil {
		return errors.ErrConnectionNotFound
	}

	if !connection.InvolvesUser(userID) {
		return errors.Forbidden("Cannot remove this connection")
	}

	return uc.connectionRepo.Delete(ctx, connectionID)
}

func (uc *connectionUseCase) ToggleFavorite(ctx context.Context, userID, connectionID primitive.ObjectID) error {
	settings, err := uc.settingsRepo.GetByConnectionAndUser(ctx, connectionID, userID)
	if err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to fetch settings", 500)
	}
	if settings == nil {
		return errors.ErrConnectionNotFound
	}

	return uc.settingsRepo.SetFavorite(ctx, connectionID, userID, !settings.IsFavorite)
}

func (uc *connectionUseCase) BlockUser(ctx context.Context, blockerID, blockedID primitive.ObjectID, reason entity.BlockReason) error {
	if blockerID == blockedID {
		return errors.ValidationError("Cannot block yourself")
	}

	// Check if already blocked
	blocked, err := uc.blockedRepo.IsBlocked(ctx, blockerID, blockedID)
	if err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to check block status", 500)
	}
	if blocked {
		return errors.ValidationError("User is already blocked")
	}

	// Create block
	block := entity.NewBlockedUser(blockerID, blockedID, reason)
	if err := uc.blockedRepo.Create(ctx, block); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to block user", 500)
	}

	// Remove connection if exists
	uc.connectionRepo.DeleteByUsers(ctx, blockerID, blockedID)

	return nil
}

func (uc *connectionUseCase) UnblockUser(ctx context.Context, blockerID, blockedID primitive.ObjectID) error {
	return uc.blockedRepo.Delete(ctx, blockerID, blockedID)
}

func (uc *connectionUseCase) GetBlockedUsers(ctx context.Context, userID primitive.ObjectID, limit, offset int) ([]*BlockedUserOutput, error) {
	blocked, err := uc.blockedRepo.GetByBlockerID(ctx, userID, limit, offset)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to fetch blocked users", 500)
	}

	output := make([]*BlockedUserOutput, 0, len(blocked))
	for _, b := range blocked {
		user, _ := uc.userRepo.GetByID(ctx, b.BlockedID)
		username := ""
		if user != nil {
			username = user.Username
		}

		output = append(output, &BlockedUserOutput{
			ID:        b.ID.Hex(),
			UserID:    b.BlockedID.Hex(),
			Username:  username,
			BlockedAt: b.BlockedAt,
		})
	}

	return output, nil
}
