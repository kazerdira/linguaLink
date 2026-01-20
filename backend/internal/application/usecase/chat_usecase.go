package usecase

import (
	"context"
	"time"

	"github.com/lingualink/backend/internal/domain/entity"
	"github.com/lingualink/backend/internal/domain/repository"
	"github.com/lingualink/backend/internal/infrastructure/websocket"
	"github.com/lingualink/backend/internal/pkg/constants"
	"github.com/lingualink/backend/internal/pkg/errors"
	"github.com/lingualink/backend/internal/pkg/utils"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ChatUseCase defines the chat/messaging use case
type ChatUseCase interface {
	GetChats(ctx context.Context, userID primitive.ObjectID, limit, offset int) ([]*ChatOutput, error)
	GetChatByID(ctx context.Context, userID, chatID primitive.ObjectID) (*ChatDetailOutput, error)
	GetOrCreateDirectChat(ctx context.Context, userID, otherUserID primitive.ObjectID) (*ChatDetailOutput, error)
	GetMessages(ctx context.Context, userID, chatID primitive.ObjectID, limit int, beforeID *primitive.ObjectID) ([]*MessageOutput, error)
	SendMessage(ctx context.Context, userID, chatID primitive.ObjectID, input SendMessageInput) (*MessageOutput, error)
	EditMessage(ctx context.Context, userID, messageID primitive.ObjectID, content string) (*MessageOutput, error)
	DeleteMessage(ctx context.Context, userID, messageID primitive.ObjectID, forEveryone bool) error
	MarkAsRead(ctx context.Context, userID, chatID primitive.ObjectID) error
	AddReaction(ctx context.Context, userID, messageID primitive.ObjectID, emoji string) error
	RemoveReaction(ctx context.Context, userID, messageID primitive.ObjectID) error
	MuteChat(ctx context.Context, userID, chatID primitive.ObjectID, duration time.Duration) error
	UnmuteChat(ctx context.Context, userID, chatID primitive.ObjectID) error
	PinChat(ctx context.Context, userID, chatID primitive.ObjectID) error
	UnpinChat(ctx context.Context, userID, chatID primitive.ObjectID) error
	// Pinned messages
	PinMessage(ctx context.Context, userID, chatID, messageID primitive.ObjectID) error
	UnpinMessage(ctx context.Context, userID, chatID, messageID primitive.ObjectID) error
	GetPinnedMessages(ctx context.Context, userID, chatID primitive.ObjectID) ([]*MessageOutput, error)
}

// ChatOutput represents a chat in a list
type ChatOutput struct {
	ID                  string    `json:"id"`
	Type                string    `json:"type"`
	Name                string    `json:"name,omitempty"`
	AvatarURL           string    `json:"avatar_url,omitempty"`
	LastMessage         string    `json:"last_message,omitempty"`
	LastMessageAt       time.Time `json:"last_message_at,omitempty"`
	LastMessageType     string    `json:"last_message_type,omitempty"`     // Message type (text, poll, event, etc.)
	LastMessagePollID   string    `json:"last_message_poll_id,omitempty"`  // Poll ID if last message is a poll
	LastMessageEventID  string    `json:"last_message_event_id,omitempty"` // Event ID if last message is an event
	LastMessageIsEdited bool      `json:"last_message_is_edited"`
	UnreadCount         int       `json:"unread_count"`
	IsMuted             bool      `json:"is_muted"`
	IsPinned            bool      `json:"is_pinned"`
	OtherUserID         string    `json:"other_user_id,omitempty"`
	OtherUserOnline     bool      `json:"other_user_online,omitempty"`
	GroupID             string    `json:"group_id,omitempty"` // For group chats
	IsBlocked           bool      `json:"is_blocked"`         // True if either user has blocked the other
	BlockedByMe         bool      `json:"blocked_by_me"`      // True if current user blocked the other user
}

// ChatDetailOutput represents detailed chat info
type ChatDetailOutput struct {
	ID              string              `json:"id"`
	Type            string              `json:"type"`
	Name            string              `json:"name,omitempty"`
	AvatarURL       string              `json:"avatar_url,omitempty"`
	OtherUserID     string              `json:"other_user_id,omitempty"`
	OtherUserOnline bool                `json:"other_user_online,omitempty"`
	GroupID         string              `json:"group_id,omitempty"` // For group chats
	Participants    []*PublicUserOutput `json:"participants"`
	MessageCount    int64               `json:"message_count"`
	CreatedAt       time.Time           `json:"created_at"`
	IsBlocked       bool                `json:"is_blocked"`    // True if either user has blocked the other
	BlockedByMe     bool                `json:"blocked_by_me"` // True if current user blocked the other user
}

// SendMessageInput is the input for sending a message
type SendMessageInput struct {
	Type      entity.MessageType
	Content   string
	ReplyToID *primitive.ObjectID
	Metadata  *entity.MessageMetadata
}

// MessageOutput represents a message
type MessageOutput struct {
	ID           string                  `json:"id"`
	ChatID       string                  `json:"chat_id"`
	SenderID     string                  `json:"sender_id"`
	SenderName   string                  `json:"sender_name,omitempty"`
	SenderAvatar string                  `json:"sender_avatar,omitempty"`
	Type         string                  `json:"type"`
	Content      string                  `json:"content"`
	Status       string                  `json:"status"`
	Reactions    []ReactionOutput        `json:"reactions"`
	ReplyTo      *MessagePreviewOutput   `json:"reply_to,omitempty"`
	EditedAt     *time.Time              `json:"edited_at,omitempty"`
	IsForwarded  bool                    `json:"is_forwarded"`
	IsPinned     bool                    `json:"is_pinned"`
	PinnedAt     *time.Time              `json:"pinned_at,omitempty"`
	CreatedAt    time.Time               `json:"created_at"`
	Metadata     *entity.MessageMetadata `json:"metadata,omitempty"`
}

// ReactionOutput represents a reaction
type ReactionOutput struct {
	UserID string `json:"user_id"`
	Emoji  string `json:"emoji"`
}

// MessagePreviewOutput represents a message preview for replies
type MessagePreviewOutput struct {
	ID       string `json:"id"`
	SenderID string `json:"sender_id"`
	Type     string `json:"type"`
	Content  string `json:"content"`
}

// chatUseCase implements ChatUseCase
type chatUseCase struct {
	chatRepo        repository.ChatRepository
	chatMemberRepo  repository.ChatMemberRepository
	messageRepo     repository.MessageRepository
	userRepo        repository.UserRepository
	connectionRepo  repository.ConnectionRepository
	blockedRepo     repository.BlockedUserRepository
	groupRepo       repository.GroupRepository
	groupMemberRepo repository.GroupMemberRepository
	wsHub           *websocket.Hub
}

// NewChatUseCase creates a new chat use case
func NewChatUseCase(
	chatRepo repository.ChatRepository,
	chatMemberRepo repository.ChatMemberRepository,
	messageRepo repository.MessageRepository,
	userRepo repository.UserRepository,
	connectionRepo repository.ConnectionRepository,
	blockedRepo repository.BlockedUserRepository,
	groupRepo repository.GroupRepository,
	groupMemberRepo repository.GroupMemberRepository,
	wsHub *websocket.Hub,
) ChatUseCase {
	return &chatUseCase{
		chatRepo:        chatRepo,
		chatMemberRepo:  chatMemberRepo,
		messageRepo:     messageRepo,
		userRepo:        userRepo,
		connectionRepo:  connectionRepo,
		blockedRepo:     blockedRepo,
		groupRepo:       groupRepo,
		groupMemberRepo: groupMemberRepo,
		wsHub:           wsHub,
	}
}

func (uc *chatUseCase) GetChats(ctx context.Context, userID primitive.ObjectID, limit, offset int) ([]*ChatOutput, error) {
	chats, err := uc.chatRepo.GetUserChats(ctx, userID, limit, offset)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to fetch chats", 500)
	}

	output := make([]*ChatOutput, 0, len(chats))
	for _, chat := range chats {
		chatOutput := &ChatOutput{
			ID:   chat.ID.Hex(),
			Type: string(chat.Type),
		}

		if chat.LastMessageAt != nil {
			chatOutput.LastMessageAt = *chat.LastMessageAt
		}
		chatOutput.LastMessage = chat.LastMessageText
		chatOutput.LastMessageType = string(chat.LastMessageType)
		if chat.LastMessagePollID != nil {
			chatOutput.LastMessagePollID = chat.LastMessagePollID.Hex()
		}
		if chat.LastMessageEventID != nil {
			chatOutput.LastMessageEventID = chat.LastMessageEventID.Hex()
		}
		chatOutput.LastMessageIsEdited = chat.LastMessageIsEdited

		// Get member info
		member, _ := uc.chatMemberRepo.GetByChatAndUser(ctx, chat.ID, userID)
		if member != nil {
			chatOutput.UnreadCount = member.UnreadCount
			chatOutput.IsMuted = member.IsMutedNow()
			chatOutput.IsPinned = member.IsPinned
		}

		// For one-on-one chats, get other user info
		if chat.Type == entity.ChatTypeOneOnOne {
			otherUserID := chat.GetOtherParticipant(userID)
			if otherUserID != nil {
				chatOutput.OtherUserID = otherUserID.Hex()
				otherUser, _ := uc.userRepo.GetByID(ctx, *otherUserID)
				if otherUser != nil {
					chatOutput.Name = otherUser.DisplayName
					if chatOutput.Name == "" {
						chatOutput.Name = otherUser.Username
					}
					chatOutput.AvatarURL = otherUser.ProfilePictureURL
					if uc.wsHub != nil {
						// Check other user's privacy settings before showing online status
						canSeeOnline := uc.canSeeOnlineStatus(ctx, userID, *otherUserID, otherUser)
						if canSeeOnline {
							chatOutput.OtherUserOnline = uc.wsHub.IsUserOnline(*otherUserID)
						}
					}
				}

				// Check block status
				isBlocked, _ := uc.blockedRepo.IsBlockedEitherWay(ctx, userID, *otherUserID)
				blockedByMe, _ := uc.blockedRepo.IsBlocked(ctx, userID, *otherUserID)
				chatOutput.IsBlocked = isBlocked
				chatOutput.BlockedByMe = blockedByMe
			}
		} else if chat.Type == entity.ChatTypeGroup && chat.GroupID != nil {
			// For group chats, get group info
			chatOutput.GroupID = chat.GroupID.Hex()
			group, err := uc.groupRepo.GetByID(ctx, *chat.GroupID)
			if err != nil {
				// Log the error for debugging
				println("⚠️ Failed to get group for chat:", chat.ID.Hex(), "groupID:", chat.GroupID.Hex(), "error:", err.Error())
			}
			if group != nil {
				chatOutput.Name = group.Name
				chatOutput.AvatarURL = group.AvatarURL
			} else {
				println("⚠️ Group not found for chat:", chat.ID.Hex(), "groupID:", chat.GroupID.Hex())
				chatOutput.Name = "Group Chat"
			}
		}

		output = append(output, chatOutput)
	}

	return output, nil
}

func (uc *chatUseCase) GetChatByID(ctx context.Context, userID, chatID primitive.ObjectID) (*ChatDetailOutput, error) {
	chat, err := uc.chatRepo.GetByID(ctx, chatID)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to fetch chat", 500)
	}
	if chat == nil {
		return nil, errors.ErrChatNotFound
	}

	// Verify membership
	if !chat.IsParticipant(userID) {
		return nil, errors.ErrNotChatMember
	}

	// Get participants
	participants := make([]*PublicUserOutput, 0)
	users, _ := uc.userRepo.GetByIDs(ctx, chat.Participants)
	for _, u := range users {
		isOnline := false
		if uc.wsHub != nil {
			isOnline = uc.wsHub.IsUserOnline(u.ID)
		}
		participants = append(participants, &PublicUserOutput{
			ID:                u.ID.Hex(),
			Username:          u.Username,
			DisplayName:       u.DisplayName,
			ProfilePictureURL: u.ProfilePictureURL,
			IsOnline:          isOnline,
		})
	}

	output := &ChatDetailOutput{
		ID:           chat.ID.Hex(),
		Type:         string(chat.Type),
		Participants: participants,
		MessageCount: chat.MessageCount,
		CreatedAt:    chat.CreatedAt,
	}

	// For group chats, populate group info
	if chat.Type == entity.ChatTypeGroup && chat.GroupID != nil {
		output.GroupID = chat.GroupID.Hex()
		// Get group details for name and avatar
		group, err := uc.groupRepo.GetByID(ctx, *chat.GroupID)
		if err == nil && group != nil {
			output.Name = group.Name
			output.AvatarURL = group.AvatarURL
		}
	}

	// For one-on-one chats, populate the other user's info
	if chat.Type == entity.ChatTypeOneOnOne {
		otherUserID := chat.GetOtherParticipant(userID)
		if otherUserID != nil {
			output.OtherUserID = otherUserID.Hex()
			// Find the other user in participants
			for _, p := range participants {
				if p.ID == otherUserID.Hex() {
					output.Name = p.DisplayName
					if output.Name == "" {
						output.Name = p.Username
					}
					output.AvatarURL = p.ProfilePictureURL
					output.OtherUserOnline = p.IsOnline
					break
				}
			}

			// Check block status
			isBlocked, _ := uc.blockedRepo.IsBlockedEitherWay(ctx, userID, *otherUserID)
			blockedByMe, _ := uc.blockedRepo.IsBlocked(ctx, userID, *otherUserID)
			output.IsBlocked = isBlocked
			output.BlockedByMe = blockedByMe
		}
	}

	return output, nil
}

func (uc *chatUseCase) GetOrCreateDirectChat(ctx context.Context, userID, otherUserID primitive.ObjectID) (*ChatDetailOutput, error) {
	// Don't allow chatting with yourself
	if userID == otherUserID {
		return nil, errors.ValidationError("Cannot create chat with yourself")
	}

	// Check if the other user exists
	otherUser, err := uc.userRepo.GetByID(ctx, otherUserID)
	if err != nil || otherUser == nil {
		return nil, errors.ErrUserNotFound
	}

	// Verify they are connected (friends)
	// A Connection record only exists if the users are already friends (request was accepted)
	conn, err := uc.connectionRepo.GetByUsers(ctx, userID, otherUserID)
	if err != nil || conn == nil {
		return nil, errors.New(errors.CodeForbidden, "You can only chat with connected friends", 403)
	}

	// Try to find existing one-on-one chat
	chat, err := uc.chatRepo.GetOneOnOneChat(ctx, userID, otherUserID)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to check for existing chat", 500)
	}

	// If chat doesn't exist, create it
	if chat == nil {
		chat = &entity.Chat{
			ID:           primitive.NewObjectID(),
			Type:         entity.ChatTypeOneOnOne,
			Participants: []primitive.ObjectID{userID, otherUserID},
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}

		if err := uc.chatRepo.Create(ctx, chat); err != nil {
			return nil, errors.Wrap(err, errors.CodeInternal, "Failed to create chat", 500)
		}

		// Create chat members for both users
		now := time.Now()
		member1 := &entity.ChatMember{
			ID:       primitive.NewObjectID(),
			ChatID:   chat.ID,
			UserID:   userID,
			JoinedAt: now,
		}
		member2 := &entity.ChatMember{
			ID:       primitive.NewObjectID(),
			ChatID:   chat.ID,
			UserID:   otherUserID,
			JoinedAt: now,
		}

		if err := uc.chatMemberRepo.Create(ctx, member1); err != nil {
			return nil, errors.Wrap(err, errors.CodeInternal, "Failed to create chat member", 500)
		}
		if err := uc.chatMemberRepo.Create(ctx, member2); err != nil {
			return nil, errors.Wrap(err, errors.CodeInternal, "Failed to create chat member", 500)
		}
	}

	// Return the chat details
	return uc.GetChatByID(ctx, userID, chat.ID)
}

func (uc *chatUseCase) GetMessages(ctx context.Context, userID, chatID primitive.ObjectID, limit int, beforeID *primitive.ObjectID) ([]*MessageOutput, error) {
	// Verify membership
	chat, err := uc.chatRepo.GetByID(ctx, chatID)
	if err != nil || chat == nil {
		return nil, errors.ErrChatNotFound
	}
	if !chat.IsParticipant(userID) {
		return nil, errors.ErrNotChatMember
	}

	messages, err := uc.messageRepo.GetByChatID(ctx, chatID, limit, beforeID)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to fetch messages", 500)
	}

	// For group chats, we need sender info for each message
	isGroupChat := chat.Type == entity.ChatTypeGroup

	// Cache sender info to avoid repeated DB calls
	senderCache := make(map[primitive.ObjectID]*entity.User)

	output := make([]*MessageOutput, 0, len(messages))
	for _, m := range messages {
		msg := uc.messageToOutput(m)

		// Add sender info for group chats
		if isGroupChat {
			sender, exists := senderCache[m.SenderID]
			if !exists {
				sender, _ = uc.userRepo.GetByID(ctx, m.SenderID)
				senderCache[m.SenderID] = sender
			}
			if sender != nil {
				msg.SenderName = sender.DisplayName
				msg.SenderAvatar = sender.ProfilePictureURL
			}
		}

		output = append(output, msg)
	}

	return output, nil
}

func (uc *chatUseCase) SendMessage(ctx context.Context, userID, chatID primitive.ObjectID, input SendMessageInput) (*MessageOutput, error) {
	// Validate
	if err := utils.ValidateMessageContent(input.Content); err != nil {
		return nil, errors.ValidationError(err.Error())
	}

	// Verify membership
	chat, err := uc.chatRepo.GetByID(ctx, chatID)
	if err != nil || chat == nil {
		return nil, errors.ErrChatNotFound
	}
	if !chat.IsParticipant(userID) {
		return nil, errors.ErrNotChatMember
	}

	// Check if blocked (for one-on-one chats)
	if chat.Type == entity.ChatTypeOneOnOne {
		otherUserID := chat.GetOtherParticipant(userID)
		if otherUserID != nil {
			isBlocked, _ := uc.blockedRepo.IsBlockedEitherWay(ctx, userID, *otherUserID)
			if isBlocked {
				return nil, errors.ErrUserBlocked
			}
		}
	}

	// Check group-specific permissions
	if chat.Type == entity.ChatTypeGroup && chat.GroupID != nil {
		if err := uc.checkGroupMessagePermission(ctx, *chat.GroupID, userID); err != nil {
			return nil, err
		}
	}

	// Create message
	message := entity.NewMessage(chatID, userID, input.Type, input.Content)
	message.Metadata = input.Metadata
	message.ReplyToID = input.ReplyToID

	// Handle reply
	if input.ReplyToID != nil {
		replyTo, _ := uc.messageRepo.GetByID(ctx, *input.ReplyToID)
		if replyTo != nil {
			message.ReplyTo = replyTo.GetPreview(100)
		}
	}

	if err := uc.messageRepo.Create(ctx, message); err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to send message", 500)
	}

	// Update chat last message
	preview := input.Content
	if len(preview) > 100 {
		preview = preview[:100] + "..."
	}
	uc.chatRepo.UpdateLastMessage(ctx, chatID, message.ID, preview, input.Type, nil, nil, false)

	// Increment unread for other participants
	for _, participantID := range chat.Participants {
		if participantID != userID {
			uc.chatMemberRepo.IncrementUnreadCount(ctx, chatID, participantID)
		}
	}

	// Update connection strength
	if chat.ConnectionID != nil {
		uc.connectionRepo.IncrementMessageCount(ctx, *chat.ConnectionID)
	}

	// Broadcast via WebSocket
	output := uc.messageToOutput(message)
	// Add sender info for notifications
	sender, _ := uc.userRepo.GetByID(ctx, userID)
	if sender != nil {
		output.SenderName = sender.DisplayName
		output.SenderAvatar = sender.ProfilePictureURL
	}
	if uc.wsHub != nil {
		uc.wsHub.BroadcastMessage(chat.Participants, output)
	}

	return output, nil
}

func (uc *chatUseCase) EditMessage(ctx context.Context, userID, messageID primitive.ObjectID, content string) (*MessageOutput, error) {
	if err := utils.ValidateMessageContent(content); err != nil {
		return nil, errors.ValidationError(err.Error())
	}

	message, err := uc.messageRepo.GetByID(ctx, messageID)
	if err != nil || message == nil {
		return nil, errors.ErrMessageNotFound
	}

	if !message.CanBeEditedBy(userID) {
		return nil, errors.ErrCannotEditMessage
	}

	if !message.Edit(content) {
		return nil, errors.ValidationError("Edit limit reached")
	}

	if err := uc.messageRepo.Update(ctx, message); err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to edit message", 500)
	}

	// If edited message is the last message in the chat, update chat's preview
	chat, _ := uc.chatRepo.GetByID(ctx, message.ChatID)
	if chat != nil {
		if chat.LastMessageID != nil && *chat.LastMessageID == messageID {
			preview := content
			if len(preview) > 100 {
				preview = preview[:100] + "..."
			}
			// Keep existing message type info when editing
			uc.chatRepo.UpdateLastMessage(ctx, chat.ID, messageID, preview, chat.LastMessageType, chat.LastMessagePollID, chat.LastMessageEventID, true)
		}

		// Increment unread count for other participants (they haven't seen the edit)
		for _, participantID := range chat.Participants {
			if participantID != userID {
				uc.chatMemberRepo.IncrementUnreadCount(ctx, message.ChatID, participantID)
			}
		}

		// Broadcast update
		if uc.wsHub != nil {
			output := uc.messageToOutput(message)
			uc.wsHub.SendToUsers(chat.Participants, websocket.MessageTypeMessage, map[string]interface{}{
				"action":  "edited",
				"message": output,
			})
		}
	}

	return uc.messageToOutput(message), nil
}

func (uc *chatUseCase) DeleteMessage(ctx context.Context, userID, messageID primitive.ObjectID, forEveryone bool) error {
	message, err := uc.messageRepo.GetByID(ctx, messageID)
	if err != nil || message == nil {
		return errors.ErrMessageNotFound
	}

	if forEveryone {
		if !message.CanBeDeletedForEveryoneBy(userID) {
			return errors.ErrCannotDeleteMessage
		}

		if err := uc.messageRepo.SoftDelete(ctx, messageID); err != nil {
			return errors.Wrap(err, errors.CodeInternal, "Failed to delete message", 500)
		}

		// If deleted message was the last message, update chat preview to previous message
		chat, _ := uc.chatRepo.GetByID(ctx, message.ChatID)
		if chat != nil {
			if chat.LastMessageID != nil && *chat.LastMessageID == messageID {
				// Find the previous message (most recent non-deleted)
				prevMessages, _ := uc.messageRepo.GetByChatID(ctx, message.ChatID, 1, nil)
				if len(prevMessages) > 0 {
					prevMsg := prevMessages[0]
					preview := prevMsg.Content
					if len(preview) > 100 {
						preview = preview[:100] + "..."
					}
					isEdited := prevMsg.EditedAt != nil
					// Get poll/event IDs from prev message metadata
					var pollID, eventID *primitive.ObjectID
					if prevMsg.Metadata != nil {
						if prevMsg.Metadata.PollID != "" {
							if pid, err := primitive.ObjectIDFromHex(prevMsg.Metadata.PollID); err == nil {
								pollID = &pid
							}
						}
						if prevMsg.Metadata.EventID != "" {
							if eid, err := primitive.ObjectIDFromHex(prevMsg.Metadata.EventID); err == nil {
								eventID = &eid
							}
						}
					}
					uc.chatRepo.UpdateLastMessage(ctx, chat.ID, prevMsg.ID, preview, prevMsg.Type, pollID, eventID, isEdited)
				} else {
					// No more messages, clear the preview
					uc.chatRepo.UpdateLastMessage(ctx, chat.ID, primitive.NilObjectID, "", entity.MessageTypeText, nil, nil, false)
				}
			}

			// Broadcast deletion
			if uc.wsHub != nil {
				uc.wsHub.SendToUsers(chat.Participants, websocket.MessageTypeMessage, map[string]interface{}{
					"action":     "deleted",
					"message_id": messageID.Hex(),
					"chat_id":    message.ChatID.Hex(),
				})
			}
		}
	} else {
		// Delete for self only - hide the message for this user
		if err := uc.messageRepo.HideForUser(ctx, messageID, userID); err != nil {
			return errors.Wrap(err, errors.CodeInternal, "Failed to hide message", 500)
		}
	}

	return nil
}

func (uc *chatUseCase) MarkAsRead(ctx context.Context, userID, chatID primitive.ObjectID) error {
	chat, err := uc.chatRepo.GetByID(ctx, chatID)
	if err != nil || chat == nil {
		return errors.ErrChatNotFound
	}
	if !chat.IsParticipant(userID) {
		return errors.ErrNotChatMember
	}

	// Mark messages as seen
	uc.messageRepo.MarkAsSeen(ctx, chatID, userID)

	// Reset unread count
	if chat.LastMessageID != nil {
		uc.chatMemberRepo.MarkAsRead(ctx, chatID, userID, *chat.LastMessageID)

		// Broadcast read receipt to other participants
		if uc.wsHub != nil {
			for _, participantID := range chat.Participants {
				if participantID != userID {
					uc.wsHub.BroadcastMessageStatus(
						chat.LastMessageID.Hex(),
						chatID.Hex(),
						"seen",
						userID,
						[]primitive.ObjectID{participantID},
					)
				}
			}
		}
	}

	return nil
}

func (uc *chatUseCase) AddReaction(ctx context.Context, userID, messageID primitive.ObjectID, emoji string) error {
	message, err := uc.messageRepo.GetByID(ctx, messageID)
	if err != nil || message == nil {
		return errors.ErrMessageNotFound
	}

	if err := uc.messageRepo.AddReaction(ctx, messageID, userID, emoji); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to add reaction", 500)
	}

	// Broadcast reaction
	chat, _ := uc.chatRepo.GetByID(ctx, message.ChatID)
	if chat != nil && uc.wsHub != nil {
		uc.wsHub.BroadcastReaction(messageID.Hex(), message.ChatID.Hex(), userID, emoji, false, chat.Participants)
	}

	return nil
}

func (uc *chatUseCase) RemoveReaction(ctx context.Context, userID, messageID primitive.ObjectID) error {
	message, err := uc.messageRepo.GetByID(ctx, messageID)
	if err != nil || message == nil {
		return errors.ErrMessageNotFound
	}

	if err := uc.messageRepo.RemoveReaction(ctx, messageID, userID); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to remove reaction", 500)
	}

	// Broadcast
	chat, _ := uc.chatRepo.GetByID(ctx, message.ChatID)
	if chat != nil && uc.wsHub != nil {
		uc.wsHub.BroadcastReaction(messageID.Hex(), message.ChatID.Hex(), userID, "", true, chat.Participants)
	}

	return nil
}

func (uc *chatUseCase) MuteChat(ctx context.Context, userID, chatID primitive.ObjectID, duration time.Duration) error {
	member, err := uc.chatMemberRepo.GetByChatAndUser(ctx, chatID, userID)
	if err != nil || member == nil {
		return errors.ErrNotChatMember
	}

	member.Mute(duration)
	return uc.chatMemberRepo.Update(ctx, member)
}

func (uc *chatUseCase) UnmuteChat(ctx context.Context, userID, chatID primitive.ObjectID) error {
	member, err := uc.chatMemberRepo.GetByChatAndUser(ctx, chatID, userID)
	if err != nil || member == nil {
		return errors.ErrNotChatMember
	}

	member.Unmute()
	return uc.chatMemberRepo.Update(ctx, member)
}

func (uc *chatUseCase) PinChat(ctx context.Context, userID, chatID primitive.ObjectID) error {
	member, err := uc.chatMemberRepo.GetByChatAndUser(ctx, chatID, userID)
	if err != nil || member == nil {
		return errors.ErrNotChatMember
	}

	member.IsPinned = true
	return uc.chatMemberRepo.Update(ctx, member)
}

func (uc *chatUseCase) UnpinChat(ctx context.Context, userID, chatID primitive.ObjectID) error {
	member, err := uc.chatMemberRepo.GetByChatAndUser(ctx, chatID, userID)
	if err != nil || member == nil {
		return errors.ErrNotChatMember
	}

	member.IsPinned = false
	return uc.chatMemberRepo.Update(ctx, member)
}

func (uc *chatUseCase) messageToOutput(m *entity.Message) *MessageOutput {
	output := &MessageOutput{
		ID:          m.ID.Hex(),
		ChatID:      m.ChatID.Hex(),
		SenderID:    m.SenderID.Hex(),
		Type:        string(m.Type),
		Content:     m.Content,
		Status:      string(m.Status),
		IsForwarded: m.IsForwarded,
		IsPinned:    m.IsPinned,
		PinnedAt:    m.PinnedAt,
		CreatedAt:   m.CreatedAt,
		Metadata:    m.Metadata,
	}

	if m.EditedAt != nil {
		output.EditedAt = m.EditedAt
	}

	// Map reactions
	output.Reactions = make([]ReactionOutput, 0, len(m.Reactions))
	for _, r := range m.Reactions {
		output.Reactions = append(output.Reactions, ReactionOutput{
			UserID: r.UserID.Hex(),
			Emoji:  r.Emoji,
		})
	}

	// Map reply preview
	if m.ReplyTo != nil {
		output.ReplyTo = &MessagePreviewOutput{
			ID:       m.ReplyTo.ID.Hex(),
			SenderID: m.ReplyTo.SenderID.Hex(),
			Type:     string(m.ReplyTo.Type),
			Content:  m.ReplyTo.Content,
		}
	}

	return output
}

// canSeeOnlineStatus checks if viewerID can see the online status of targetUser
func (uc *chatUseCase) canSeeOnlineStatus(ctx context.Context, viewerID, targetUserID primitive.ObjectID, targetUser *entity.User) bool {
	visibility := targetUser.PrivacySettings.OnlineStatusVisibility
	if visibility == "" {
		visibility = entity.VisibilityEveryone // Default
	}

	switch visibility {
	case entity.VisibilityNobody:
		return false
	case entity.VisibilityConnectionsOnly:
		// Check if viewer is a connection of target
		conn, _ := uc.connectionRepo.GetByUsers(ctx, viewerID, targetUserID)
		return conn != nil
	case entity.VisibilityEveryone:
		return true
	default:
		return true
	}
}

// checkGroupMessagePermission verifies user can send messages in group chat
func (uc *chatUseCase) checkGroupMessagePermission(ctx context.Context, groupID, userID primitive.ObjectID) error {
	println("🔍 checkGroupMessagePermission: groupID=", groupID.Hex(), "userID=", userID.Hex())
	
	// Get group member record
	member, err := uc.groupMemberRepo.GetByGroupAndUser(ctx, groupID, userID)
	if err != nil {
		println("❌ checkGroupMessagePermission: Error getting member:", err.Error())
		return errors.ErrNotGroupMember
	}
	if member == nil {
		println("❌ checkGroupMessagePermission: Member is nil - user is not a group member")
		return errors.ErrNotGroupMember
	}
	println("✅ checkGroupMessagePermission: Found member with role:", string(member.Role))

	// Check if banned
	if member.IsBanned {
		return errors.New(errors.CodeForbidden, "You are banned from this group", 403)
	}

	// Get group settings
	group, err := uc.groupRepo.GetByID(ctx, groupID)
	if err != nil || group == nil {
		return errors.ErrGroupNotFound
	}

	// Check if only admins can post
	if group.Settings.OnlyAdminsCanPost && !member.IsAdmin() {
		return errors.New(errors.CodeForbidden, "Only admins can post in this group", 403)
	}

	// Check if member posts are allowed
	if !group.Settings.AllowMemberPosts && member.Role == entity.GroupRoleMember {
		return errors.New(errors.CodeForbidden, "Members cannot post in this group", 403)
	}

	return nil
}

// PinMessage pins a message in a chat
func (uc *chatUseCase) PinMessage(ctx context.Context, userID, chatID, messageID primitive.ObjectID) error {
	// Verify user is a member of this chat
	member, err := uc.chatMemberRepo.GetByChatAndUser(ctx, chatID, userID)
	if err != nil || member == nil {
		return errors.ErrChatNotFound
	}

	// Get chat to check if it's a group chat
	chat, err := uc.chatRepo.GetByID(ctx, chatID)
	if err != nil || chat == nil {
		return errors.ErrChatNotFound
	}

	// For group chats, check if user has permission to pin
	if chat.Type == entity.ChatTypeGroup && chat.GroupID != nil {
		groupMember, err := uc.groupMemberRepo.GetByGroupAndUser(ctx, *chat.GroupID, userID)
		if err != nil || groupMember == nil {
			return errors.ErrNotGroupMember
		}
		// Only admins/creators can pin messages in groups
		if !groupMember.IsAdmin() {
			return errors.New(errors.CodeForbidden, "Only admins can pin messages", 403)
		}

		// Check max pinned messages limit for groups
		pinnedCount, err := uc.messageRepo.CountPinnedMessages(ctx, chatID)
		if err != nil {
			return err
		}
		if pinnedCount >= int64(constants.MaxPinnedMessagesPerGroup) {
			return errors.New(errors.CodeValidation, "Maximum pinned messages limit reached", 400)
		}
	}

	// Get message to verify it belongs to this chat
	message, err := uc.messageRepo.GetByID(ctx, messageID)
	if err != nil || message == nil {
		return errors.ErrMessageNotFound
	}
	if message.ChatID != chatID {
		return errors.ErrMessageNotFound
	}

	// Pin the message
	return uc.messageRepo.PinMessage(ctx, messageID, userID)
}

// UnpinMessage unpins a message in a chat
func (uc *chatUseCase) UnpinMessage(ctx context.Context, userID, chatID, messageID primitive.ObjectID) error {
	// Verify user is a member of this chat
	member, err := uc.chatMemberRepo.GetByChatAndUser(ctx, chatID, userID)
	if err != nil || member == nil {
		return errors.ErrChatNotFound
	}

	// Get chat to check if it's a group chat
	chat, err := uc.chatRepo.GetByID(ctx, chatID)
	if err != nil || chat == nil {
		return errors.ErrChatNotFound
	}

	// For group chats, check if user has permission to unpin
	if chat.Type == entity.ChatTypeGroup && chat.GroupID != nil {
		groupMember, err := uc.groupMemberRepo.GetByGroupAndUser(ctx, *chat.GroupID, userID)
		if err != nil || groupMember == nil {
			return errors.ErrNotGroupMember
		}
		// Only admins/creators can unpin messages in groups
		if !groupMember.IsAdmin() {
			return errors.New(errors.CodeForbidden, "Only admins can unpin messages", 403)
		}
	}

	// Get message to verify it belongs to this chat
	message, err := uc.messageRepo.GetByID(ctx, messageID)
	if err != nil || message == nil {
		return errors.ErrMessageNotFound
	}
	if message.ChatID != chatID {
		return errors.ErrMessageNotFound
	}

	// Unpin the message
	return uc.messageRepo.UnpinMessage(ctx, messageID)
}

// GetPinnedMessages returns all pinned messages in a chat
func (uc *chatUseCase) GetPinnedMessages(ctx context.Context, userID, chatID primitive.ObjectID) ([]*MessageOutput, error) {
	// Verify user is a member of this chat
	member, err := uc.chatMemberRepo.GetByChatAndUser(ctx, chatID, userID)
	if err != nil || member == nil {
		return nil, errors.ErrChatNotFound
	}

	// Get pinned messages
	messages, err := uc.messageRepo.GetPinnedMessages(ctx, chatID)
	if err != nil {
		return nil, err
	}

	// Convert to output
	outputs := make([]*MessageOutput, 0, len(messages))
	for _, m := range messages {
		output := uc.messageToOutput(m)

		// Add sender info
		sender, err := uc.userRepo.GetByID(ctx, m.SenderID)
		if err == nil && sender != nil {
			output.SenderName = sender.DisplayName
			output.SenderAvatar = sender.ProfilePictureURL
		}

		outputs = append(outputs, output)
	}

	return outputs, nil
}
