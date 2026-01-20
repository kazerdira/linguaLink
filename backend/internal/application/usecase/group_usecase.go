package usecase

import (
	"context"
	"strings"
	"time"

	"github.com/lingualink/backend/internal/domain/entity"
	"github.com/lingualink/backend/internal/domain/repository"
	"github.com/lingualink/backend/internal/pkg/errors"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// GroupUseCase defines the interface for group business logic
type GroupUseCase interface {
	// Group CRUD
	CreateGroup(ctx context.Context, creatorID primitive.ObjectID, input CreateGroupInput) (*GroupOutput, error)
	GetGroup(ctx context.Context, userID, groupID primitive.ObjectID) (*GroupDetailOutput, error)
	GetUserGroups(ctx context.Context, userID primitive.ObjectID, limit, offset int) ([]*GroupOutput, error)
	DiscoverGroups(ctx context.Context, userID primitive.ObjectID, langCode string, limit, offset int) ([]*GroupOutput, error)
	UpdateGroup(ctx context.Context, userID, groupID primitive.ObjectID, input UpdateGroupInput) (*GroupOutput, error)
	DeleteGroup(ctx context.Context, userID, groupID primitive.ObjectID) error

	// Group Membership
	JoinGroup(ctx context.Context, userID, groupID primitive.ObjectID, inviteCode *string) error
	LeaveGroup(ctx context.Context, userID, groupID primitive.ObjectID) error
	GetGroupMembers(ctx context.Context, userID, groupID primitive.ObjectID, limit, offset int) ([]*GroupMemberOutput, error)
	KickMember(ctx context.Context, adminID, groupID, memberID primitive.ObjectID, reason string) error
	UpdateMemberRole(ctx context.Context, adminID, groupID, memberID primitive.ObjectID, role entity.GroupRole) error
	BanMember(ctx context.Context, adminID, groupID, memberID primitive.ObjectID, reason string) error
	UnbanMember(ctx context.Context, adminID, groupID, memberID primitive.ObjectID) error

	// Join Requests
	RequestJoinGroup(ctx context.Context, userID, groupID primitive.ObjectID, message string) error
	GetJoinRequests(ctx context.Context, adminID, groupID primitive.ObjectID, limit, offset int) ([]*JoinRequestOutput, error)
	ApproveJoinRequest(ctx context.Context, adminID, requestID primitive.ObjectID) error
	RejectJoinRequest(ctx context.Context, adminID, requestID primitive.ObjectID, reason string) error

	// Polls
	CreatePoll(ctx context.Context, userID, groupID primitive.ObjectID, input CreatePollInput) (*PollOutput, error)
	GetPolls(ctx context.Context, userID, groupID primitive.ObjectID, limit, offset int) ([]*PollOutput, error)
	GetPoll(ctx context.Context, userID, pollID primitive.ObjectID) (*PollOutput, error)
	VotePoll(ctx context.Context, userID, pollID primitive.ObjectID, optionIndices []int) error
	ClosePoll(ctx context.Context, userID, pollID primitive.ObjectID) error

	// Events
	CreateEvent(ctx context.Context, userID, groupID primitive.ObjectID, input CreateEventInput) (*EventOutput, error)
	GetEvents(ctx context.Context, userID, groupID primitive.ObjectID, limit, offset int) ([]*EventOutput, error)
	GetEvent(ctx context.Context, userID, eventID primitive.ObjectID) (*EventOutput, error)
	RSVPEvent(ctx context.Context, userID, eventID primitive.ObjectID, status entity.RSVPStatus) error
	DeleteEvent(ctx context.Context, userID, eventID primitive.ObjectID) error
}

type groupUseCase struct {
	groupRepo       repository.GroupRepository
	groupMemberRepo repository.GroupMemberRepository
	joinRequestRepo repository.GroupJoinRequestRepository
	pollRepo        repository.GroupPollRepository
	voteRepo        repository.PollVoteRepository
	eventRepo       repository.GroupEventRepository
	rsvpRepo        repository.EventRSVPRepository
	userRepo        repository.UserRepository
	connectionRepo  repository.ConnectionRepository
	chatRepo        repository.ChatRepository
	chatMemberRepo  repository.ChatMemberRepository
	messageRepo     repository.MessageRepository
}

func NewGroupUseCase(
	groupRepo repository.GroupRepository,
	groupMemberRepo repository.GroupMemberRepository,
	joinRequestRepo repository.GroupJoinRequestRepository,
	pollRepo repository.GroupPollRepository,
	voteRepo repository.PollVoteRepository,
	eventRepo repository.GroupEventRepository,
	rsvpRepo repository.EventRSVPRepository,
	userRepo repository.UserRepository,
	connectionRepo repository.ConnectionRepository,
	chatRepo repository.ChatRepository,
	chatMemberRepo repository.ChatMemberRepository,
	messageRepo repository.MessageRepository,
) GroupUseCase {
	return &groupUseCase{
		groupRepo:       groupRepo,
		groupMemberRepo: groupMemberRepo,
		joinRequestRepo: joinRequestRepo,
		pollRepo:        pollRepo,
		voteRepo:        voteRepo,
		eventRepo:       eventRepo,
		rsvpRepo:        rsvpRepo,
		userRepo:        userRepo,
		connectionRepo:  connectionRepo,
		chatRepo:        chatRepo,
		chatMemberRepo:  chatMemberRepo,
		messageRepo:     messageRepo,
	}
}

// DTOs

type CreateGroupInput struct {
	Name            string               `json:"name" binding:"required,min=3,max=100"`
	Handle          string               `json:"handle" binding:"required,min=3,max=30,alphanum"` // Unique handle like mySpanishGrammar
	Description     string               `json:"description" binding:"max=500"`
	LanguageCode    string               `json:"language_code" binding:"required,len=2"`
	ProficiencyFrom entity.LanguageLevel `json:"proficiency_from"`
	ProficiencyTo   entity.LanguageLevel `json:"proficiency_to"`
	Category        entity.GroupCategory `json:"category" binding:"required"`
	IsPublic        bool                 `json:"is_public"`
	JoinApproval    entity.JoinApproval  `json:"join_approval"`
	MaxMembers      int                  `json:"max_members"`
	AvatarURL       string               `json:"avatar_url"`
	Tags            []string             `json:"tags"`
}

type UpdateGroupInput struct {
	Name         *string              `json:"name,omitempty" binding:"omitempty,min=3,max=100"`
	Description  *string              `json:"description,omitempty" binding:"omitempty,max=500"`
	IsPublic     *bool                `json:"is_public,omitempty"`
	JoinApproval *entity.JoinApproval `json:"join_approval,omitempty"`
	MaxMembers   *int                 `json:"max_members,omitempty"`
	AvatarURL    *string              `json:"avatar_url,omitempty"`
}

type GroupOutput struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Handle       string    `json:"handle"`
	Description  string    `json:"description"`
	LanguageCode string    `json:"language_code"`
	Category     string    `json:"category"`
	IsPublic     bool      `json:"is_public"`
	MemberCount  int       `json:"member_count"`
	MaxMembers   int       `json:"max_members"`
	AvatarURL    string    `json:"avatar_url"`
	CreatorID    string    `json:"creator_id"`
	ChatID       string    `json:"chat_id,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

type GroupDetailOutput struct {
	GroupOutput
	ProficiencyFrom string   `json:"proficiency_from"`
	ProficiencyTo   string   `json:"proficiency_to"`
	JoinApproval    string   `json:"join_approval"`
	Tags            []string `json:"tags"`
	InviteCode      string   `json:"invite_code,omitempty"`
	UserRole        string   `json:"user_role,omitempty"`
	IsMember        bool     `json:"is_member"`
	ChatID          string   `json:"chat_id,omitempty"`
}

type JoinRequestOutput struct {
	ID        string    `json:"id"`
	GroupID   string    `json:"group_id"`
	UserID    string    `json:"user_id"`
	Username  string    `json:"username"`
	Message   string    `json:"message"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type GroupMemberOutput struct {
	UserID    string    `json:"user_id"`
	Username  string    `json:"username"`
	AvatarURL string    `json:"avatar_url"`
	Role      string    `json:"role"`
	JoinedAt  time.Time `json:"joined_at"`
	IsBanned  bool      `json:"is_banned"`
}

// Poll DTOs
type CreatePollInput struct {
	Question             string   `json:"question" binding:"required,min=3,max=200"`
	Options              []string `json:"options" binding:"required,min=2,max=10"`
	AllowMultipleAnswers bool     `json:"allow_multiple_answers"`
	IsAnonymous          bool     `json:"is_anonymous"`
	DurationHours        int      `json:"duration_hours"` // 0 = no expiration
}

type PollOutput struct {
	ID                   string             `json:"id"`
	GroupID              string             `json:"group_id"`
	CreatedBy            string             `json:"created_by"`
	CreatorName          string             `json:"creator_name"`
	Question             string             `json:"question"`
	Options              []PollOptionOutput `json:"options"`
	AllowMultipleAnswers bool               `json:"allow_multiple_answers"`
	IsAnonymous          bool               `json:"is_anonymous"`
	Status               string             `json:"status"`
	TotalVotes           int                `json:"total_votes"`
	UserVotes            []int              `json:"user_votes,omitempty"` // Current user's votes
	ClosesAt             *time.Time         `json:"closes_at,omitempty"`
	CreatedAt            time.Time          `json:"created_at"`
}

type PollOptionOutput struct {
	Index      int     `json:"index"`
	Text       string  `json:"text"`
	Votes      int     `json:"votes"`
	Percentage float64 `json:"percentage"`
}

// Event DTOs
type CreateEventInput struct {
	Title           string           `json:"title" binding:"required,min=3,max=100"`
	Description     string           `json:"description" binding:"max=500"`
	ScheduledTime   time.Time        `json:"scheduled_time" binding:"required"`
	Duration        int              `json:"duration"` // minutes
	EventType       entity.EventType `json:"event_type"`
	MaxParticipants *int             `json:"max_participants"`
}

type EventOutput struct {
	ID              string    `json:"id"`
	GroupID         string    `json:"group_id"`
	Title           string    `json:"title"`
	Description     string    `json:"description"`
	ScheduledTime   time.Time `json:"scheduled_time"`
	Duration        int       `json:"duration"`
	EventType       string    `json:"event_type"`
	MaxParticipants *int      `json:"max_participants,omitempty"`
	CreatedBy       string    `json:"created_by"`
	CreatorName     string    `json:"creator_name"`
	GoingCount      int       `json:"going_count"`
	MaybeCount      int       `json:"maybe_count"`
	UserRSVP        string    `json:"user_rsvp,omitempty"` // Current user's RSVP
	CreatedAt       time.Time `json:"created_at"`
}

// CreateGroup creates a new language learning group
func (uc *groupUseCase) CreateGroup(ctx context.Context, creatorID primitive.ObjectID, input CreateGroupInput) (*GroupOutput, error) {
	// Validate creator exists
	creator, err := uc.userRepo.GetByID(ctx, creatorID)
	if err != nil || creator == nil {
		return nil, errors.ErrUserNotFound
	}

	// Validate and normalize handle (lowercase, no @)
	handle := strings.ToLower(strings.TrimPrefix(input.Handle, "@"))
	if len(handle) < 3 || len(handle) > 30 {
		return nil, errors.ValidationError("Handle must be 3-30 characters")
	}
	// Check if handle contains only alphanumeric and underscores
	for _, c := range handle {
		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '_') {
			return nil, errors.ValidationError("Handle can only contain letters, numbers, and underscores")
		}
	}

	// Check handle uniqueness
	existingGroup, _ := uc.groupRepo.GetByHandle(ctx, handle)
	if existingGroup != nil {
		return nil, errors.ValidationError("This handle is already taken")
	}

	// Set default max members if not provided
	maxMembers := input.MaxMembers
	if maxMembers <= 0 {
		maxMembers = 100
	}

	// Create group entity with generated ID
	group := &entity.Group{
		ID:              primitive.NewObjectID(),
		Name:            input.Name,
		Handle:          handle,
		Description:     input.Description,
		LanguageCode:    input.LanguageCode,
		ProficiencyFrom: input.ProficiencyFrom,
		ProficiencyTo:   input.ProficiencyTo,
		Category:        input.Category,
		IsPublic:        input.IsPublic,
		MemberCount:     1, // Creator is first member
		MaxMembers:      maxMembers,
		AvatarURL:       input.AvatarURL,
		CreatorID:       creatorID,
		Tags:            input.Tags,
		Settings: entity.GroupSettings{
			JoinApproval:        input.JoinApproval,
			AllowMemberInvites:  true,
			AllowMemberPosts:    true,
			OnlyAdminsCanPost:   false,
			RequirePostApproval: false,
			AllowPolls:          true,
			AllowEvents:         true,
			AllowFileSharing:    true,
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Generate invite code for all groups
	if err := group.GenerateInviteCode(); err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to generate invite code", 500)
	}

	// Create group chat FIRST (so we can link it)
	chat := entity.NewGroupChat(group.ID, []primitive.ObjectID{creatorID})
	if err := uc.chatRepo.Create(ctx, chat); err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to create group chat", 500)
	}

	// Link chat to group
	group.ChatID = chat.ID

	// Now save the group with ChatID
	if err := uc.groupRepo.Create(ctx, group); err != nil {
		// Cleanup: delete the chat we created
		uc.chatRepo.Delete(ctx, chat.ID)
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to create group", 500)
	}

	// Add creator as admin member
	member := &entity.GroupMember{
		ID:        primitive.NewObjectID(),
		GroupID:   group.ID,
		UserID:    creatorID,
		Role:      entity.GroupRoleAdmin,
		JoinedAt:  time.Now(),
		NotifPref: entity.NotificationPrefAll,
	}

	println("📝 CreateGroup: Creating GroupMember - memberID=", member.ID.Hex(), "groupID=", member.GroupID.Hex(), "userID=", member.UserID.Hex())

	if err := uc.groupMemberRepo.Create(ctx, member); err != nil {
		println("❌ CreateGroup: Failed to create GroupMember:", err.Error())
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to add creator as member", 500)
	}
	println("✅ CreateGroup: GroupMember created successfully")

	// Add creator to chat members
	chatMember := &entity.ChatMember{
		ID:       primitive.NewObjectID(),
		ChatID:   chat.ID,
		UserID:   creatorID,
		JoinedAt: time.Now(),
	}
	if err := uc.chatMemberRepo.Create(ctx, chatMember); err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to add creator to chat", 500)
	}

	return uc.groupToOutput(group), nil
}

// GetGroup retrieves group details
func (uc *groupUseCase) GetGroup(ctx context.Context, userID, groupID primitive.ObjectID) (*GroupDetailOutput, error) {
	group, err := uc.groupRepo.GetByID(ctx, groupID)
	if err != nil || group == nil {
		return nil, errors.ErrGroupNotFound
	}

	// Check if user is member
	member, _ := uc.groupMemberRepo.GetByGroupAndUser(ctx, groupID, userID)
	isMember := member != nil

	output := &GroupDetailOutput{
		GroupOutput:     *uc.groupToOutput(group),
		ProficiencyFrom: string(group.ProficiencyFrom),
		ProficiencyTo:   string(group.ProficiencyTo),
		JoinApproval:    string(group.Settings.JoinApproval),
		Tags:            group.Tags,
		IsMember:        isMember,
	}

	if member != nil {
		output.UserRole = string(member.Role)
		// Only members can see invite code
		if group.InviteCode != nil {
			output.InviteCode = *group.InviteCode
		}
		// Get chat ID for members
		println("🔍 GetGroup: Looking for chat with groupID:", groupID.Hex())
		chat, err := uc.chatRepo.GetByGroupID(ctx, groupID)
		if err != nil {
			println("❌ GetGroup: Error getting chat by groupID:", err.Error())
		}
		if chat != nil {
			println("✅ GetGroup: Found chat:", chat.ID.Hex())
			output.ChatID = chat.ID.Hex()
		} else {
			println("⚠️ GetGroup: No chat found for groupID:", groupID.Hex())
			// Fallback: try using group.ChatID
			if !group.ChatID.IsZero() {
				println("✅ GetGroup: Using group.ChatID fallback:", group.ChatID.Hex())
				output.ChatID = group.ChatID.Hex()
			}
		}
	}

	return output, nil
}

// GetUserGroups retrieves groups user is member of
func (uc *groupUseCase) GetUserGroups(ctx context.Context, userID primitive.ObjectID, limit, offset int) ([]*GroupOutput, error) {
	memberships, err := uc.groupMemberRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to get user groups", 500)
	}

	var outputs []*GroupOutput
	for _, membership := range memberships {
		group, err := uc.groupRepo.GetByID(ctx, membership.GroupID)
		if err == nil && group != nil {
			outputs = append(outputs, uc.groupToOutput(group))
		}
	}

	return outputs, nil
}

// DiscoverGroups finds public groups user can join
func (uc *groupUseCase) DiscoverGroups(ctx context.Context, userID primitive.ObjectID, langCode string, limit, offset int) ([]*GroupOutput, error) {
	groups, err := uc.groupRepo.GetPublicGroups(ctx, langCode, limit, offset)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to discover groups", 500)
	}

	var outputs []*GroupOutput
	for _, group := range groups {
		// Exclude groups user is already member of
		isMember, _ := uc.groupMemberRepo.IsMember(ctx, group.ID, userID)
		if !isMember {
			outputs = append(outputs, uc.groupToOutput(group))
		}
	}

	return outputs, nil
}

// UpdateGroup updates group details
func (uc *groupUseCase) UpdateGroup(ctx context.Context, userID, groupID primitive.ObjectID, input UpdateGroupInput) (*GroupOutput, error) {
	group, err := uc.groupRepo.GetByID(ctx, groupID)
	if err != nil || group == nil {
		return nil, errors.ErrGroupNotFound
	}

	// Check if user is admin
	member, err := uc.groupMemberRepo.GetByGroupAndUser(ctx, groupID, userID)
	if err != nil || member == nil || member.Role != entity.GroupRoleAdmin {
		return nil, errors.ErrNotGroupAdmin
	}

	// Apply updates
	if input.Name != nil {
		group.Name = *input.Name
	}
	if input.Description != nil {
		group.Description = *input.Description
	}
	if input.IsPublic != nil {
		group.IsPublic = *input.IsPublic
	}
	if input.JoinApproval != nil {
		group.Settings.JoinApproval = *input.JoinApproval
	}
	if input.MaxMembers != nil {
		group.MaxMembers = *input.MaxMembers
	}
	if input.AvatarURL != nil {
		group.AvatarURL = *input.AvatarURL
	}

	group.UpdatedAt = time.Now()

	if err := uc.groupRepo.Update(ctx, group); err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to update group", 500)
	}

	return uc.groupToOutput(group), nil
}

// DeleteGroup deletes a group (admin only)
func (uc *groupUseCase) DeleteGroup(ctx context.Context, userID, groupID primitive.ObjectID) error {
	group, err := uc.groupRepo.GetByID(ctx, groupID)
	if err != nil || group == nil {
		return errors.ErrGroupNotFound
	}

	// Only creator can delete
	if group.CreatorID != userID {
		return errors.ErrNotGroupCreator
	}

	// Delete all members
	if err := uc.groupMemberRepo.DeleteByGroupID(ctx, groupID); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to delete members", 500)
	}

	// Delete group
	if err := uc.groupRepo.Delete(ctx, groupID); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to delete group", 500)
	}

	return nil
}

// JoinGroup adds user to a group
func (uc *groupUseCase) JoinGroup(ctx context.Context, userID, groupID primitive.ObjectID, inviteCode *string) error {
	group, err := uc.groupRepo.GetByID(ctx, groupID)
	if err != nil || group == nil {
		return errors.ErrGroupNotFound
	}

	// Check if already member
	isMember, _ := uc.groupMemberRepo.IsMember(ctx, groupID, userID)
	if isMember {
		return errors.ValidationError("Already a member of this group")
	}

	// Check if user is banned
	existingMember, _ := uc.groupMemberRepo.GetByGroupAndUser(ctx, groupID, userID)
	if existingMember != nil && existingMember.IsBanned {
		return errors.ValidationError("You are banned from this group")
	}

	// Check if group is full
	if group.MaxMembers > 0 && group.MemberCount >= group.MaxMembers {
		return errors.ValidationError("Group is full")
	}

	// Validate join permission
	switch group.Settings.JoinApproval {
	case entity.JoinApprovalInviteOnly:
		if inviteCode == nil || group.InviteCode == nil || *inviteCode != *group.InviteCode {
			return errors.ErrInvalidInviteCode
		}
	case entity.JoinApprovalRequest:
		// If has valid invite code, allow direct join
		if inviteCode != nil && group.InviteCode != nil && *inviteCode == *group.InviteCode {
			// Valid invite code bypasses approval
		} else {
			return errors.ValidationError("This group requires approval. Use RequestJoinGroup instead.")
		}
	}

	// Add as member
	member := &entity.GroupMember{
		ID:        primitive.NewObjectID(),
		GroupID:   groupID,
		UserID:    userID,
		Role:      entity.GroupRoleMember,
		JoinedAt:  time.Now(),
		NotifPref: entity.NotificationPrefAll,
	}

	if err := uc.groupMemberRepo.Create(ctx, member); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to join group", 500)
	}

	// Add to group chat using helper
	if err := uc.addUserToGroupChat(ctx, group, userID); err != nil {
		// Rollback group member
		uc.groupMemberRepo.Delete(ctx, groupID, userID)
		return err
	}

	// Update member count
	if err := uc.groupRepo.UpdateMemberCount(ctx, groupID, 1); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to update member count", 500)
	}

	return nil
}

// LeaveGroup removes user from group
func (uc *groupUseCase) LeaveGroup(ctx context.Context, userID, groupID primitive.ObjectID) error {
	group, err := uc.groupRepo.GetByID(ctx, groupID)
	if err != nil || group == nil {
		return errors.ErrGroupNotFound
	}

	// Creator cannot leave
	if group.CreatorID == userID {
		return errors.ValidationError("Group creator cannot leave. Transfer ownership or delete the group.")
	}

	member, err := uc.groupMemberRepo.GetByGroupAndUser(ctx, groupID, userID)
	if err != nil || member == nil {
		return errors.ErrNotGroupMember
	}

	if err := uc.groupMemberRepo.Delete(ctx, groupID, userID); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to leave group", 500)
	}

	// Remove from group chat using helper
	uc.removeUserFromGroupChat(ctx, group, userID)

	// Update member count
	if err := uc.groupRepo.UpdateMemberCount(ctx, groupID, -1); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to update member count", 500)
	}

	return nil
}

// GetGroupMembers retrieves members of a group
func (uc *groupUseCase) GetGroupMembers(ctx context.Context, userID, groupID primitive.ObjectID, limit, offset int) ([]*GroupMemberOutput, error) {
	// Verify user is a member or group is public
	group, err := uc.groupRepo.GetByID(ctx, groupID)
	if err != nil || group == nil {
		return nil, errors.ErrGroupNotFound
	}

	isMember, _ := uc.groupMemberRepo.IsMember(ctx, groupID, userID)
	if !isMember && !group.IsPublic {
		return nil, errors.ErrNotGroupMember
	}

	members, err := uc.groupMemberRepo.GetByGroupID(ctx, groupID, limit, offset)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to get members", 500)
	}

	var outputs []*GroupMemberOutput
	for _, member := range members {
		user, _ := uc.userRepo.GetByID(ctx, member.UserID)
		username := ""
		avatarURL := ""
		if user != nil {
			username = user.Username
			avatarURL = user.ProfilePictureURL
		}

		outputs = append(outputs, &GroupMemberOutput{
			UserID:    member.UserID.Hex(),
			Username:  username,
			AvatarURL: avatarURL,
			Role:      string(member.Role),
			JoinedAt:  member.JoinedAt,
			IsBanned:  member.IsBanned,
		})
	}

	return outputs, nil
}

// KickMember removes a member from group (admin only)
func (uc *groupUseCase) KickMember(ctx context.Context, adminID, groupID, memberID primitive.ObjectID, reason string) error {
	group, err := uc.groupRepo.GetByID(ctx, groupID)
	if err != nil || group == nil {
		return errors.ErrGroupNotFound
	}

	// Check admin permission
	admin, err := uc.groupMemberRepo.GetByGroupAndUser(ctx, groupID, adminID)
	if err != nil || admin == nil || (admin.Role != entity.GroupRoleAdmin && admin.Role != entity.GroupRoleModerator) {
		return errors.ErrNotGroupAdmin
	}

	// Cannot kick creator
	if group.CreatorID == memberID {
		return errors.ValidationError("Cannot kick group creator")
	}

	member, err := uc.groupMemberRepo.GetByGroupAndUser(ctx, groupID, memberID)
	if err != nil || member == nil {
		return errors.ErrNotGroupMember
	}

	// Check role hierarchy - can't kick someone with equal or higher role
	if !canModerate(admin.Role, member.Role) {
		return errors.ValidationError("Cannot kick member with equal or higher role")
	}

	if err := uc.groupMemberRepo.Delete(ctx, groupID, memberID); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to kick member", 500)
	}

	// Remove from group chat using helper
	uc.removeUserFromGroupChat(ctx, group, memberID)

	// Update member count
	if err := uc.groupRepo.UpdateMemberCount(ctx, groupID, -1); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to update member count", 500)
	}

	return nil
}

// UpdateMemberRole changes a member's role (admin only)
func (uc *groupUseCase) UpdateMemberRole(ctx context.Context, adminID, groupID, memberID primitive.ObjectID, role entity.GroupRole) error {
	// Check admin permission
	admin, err := uc.groupMemberRepo.GetByGroupAndUser(ctx, groupID, adminID)
	if err != nil || admin == nil || admin.Role != entity.GroupRoleAdmin {
		return errors.ErrNotGroupAdmin
	}

	// Cannot change creator role
	group, _ := uc.groupRepo.GetByID(ctx, groupID)
	if group != nil && group.CreatorID == memberID {
		return errors.ValidationError("Cannot change creator's role")
	}

	member, err := uc.groupMemberRepo.GetByGroupAndUser(ctx, groupID, memberID)
	if err != nil || member == nil {
		return errors.ErrNotGroupMember
	}

	if err := uc.groupMemberRepo.UpdateRole(ctx, groupID, memberID, role); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to update role", 500)
	}

	return nil
}

// BanMember bans a member from the group
func (uc *groupUseCase) BanMember(ctx context.Context, adminID, groupID, memberID primitive.ObjectID, reason string) error {
	group, err := uc.groupRepo.GetByID(ctx, groupID)
	if err != nil || group == nil {
		return errors.ErrGroupNotFound
	}

	// Check admin permission
	admin, err := uc.groupMemberRepo.GetByGroupAndUser(ctx, groupID, adminID)
	if err != nil || admin == nil || (admin.Role != entity.GroupRoleAdmin && admin.Role != entity.GroupRoleModerator) {
		return errors.ErrNotGroupAdmin
	}

	// Cannot ban creator
	if group.CreatorID == memberID {
		return errors.ValidationError("Cannot ban group creator")
	}

	member, err := uc.groupMemberRepo.GetByGroupAndUser(ctx, groupID, memberID)
	if err != nil || member == nil {
		return errors.ErrNotGroupMember
	}

	// Check role hierarchy - can't ban someone with equal or higher role
	if !canModerate(admin.Role, member.Role) {
		return errors.ValidationError("Cannot ban member with equal or higher role")
	}

	if err := uc.groupMemberRepo.Ban(ctx, groupID, memberID, adminID, reason); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to ban member", 500)
	}

	// Remove from group chat using helper
	uc.removeUserFromGroupChat(ctx, group, memberID)

	// Decrease member count (banned = not active member)
	uc.groupRepo.UpdateMemberCount(ctx, groupID, -1)

	return nil
}

// UnbanMember unbans a member
func (uc *groupUseCase) UnbanMember(ctx context.Context, adminID, groupID, memberID primitive.ObjectID) error {
	// Check admin permission
	admin, err := uc.groupMemberRepo.GetByGroupAndUser(ctx, groupID, adminID)
	if err != nil || admin == nil || admin.Role != entity.GroupRoleAdmin {
		return errors.ErrNotGroupAdmin
	}

	if err := uc.groupMemberRepo.Unban(ctx, groupID, memberID); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to unban member", 500)
	}

	return nil
}

// RequestJoinGroup creates a join request
func (uc *groupUseCase) RequestJoinGroup(ctx context.Context, userID, groupID primitive.ObjectID, message string) error {
	group, err := uc.groupRepo.GetByID(ctx, groupID)
	if err != nil || group == nil {
		return errors.ErrGroupNotFound
	}

	// Check if already member
	isMember, _ := uc.groupMemberRepo.IsMember(ctx, groupID, userID)
	if isMember {
		return errors.ValidationError("Already a member of this group")
	}

	// Check if already has pending request
	existingRequest, _ := uc.joinRequestRepo.GetByGroupAndUser(ctx, groupID, userID)
	if existingRequest != nil && existingRequest.Status == entity.JoinRequestStatusPending {
		return errors.ValidationError("Already have a pending join request")
	}

	request := &entity.GroupJoinRequest{
		GroupID:   groupID,
		UserID:    userID,
		Message:   message,
		Status:    entity.JoinRequestStatusPending,
		CreatedAt: time.Now(),
	}

	if err := uc.joinRequestRepo.Create(ctx, request); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to create join request", 500)
	}

	return nil
}

// GetJoinRequests retrieves pending join requests (admin only)
func (uc *groupUseCase) GetJoinRequests(ctx context.Context, adminID, groupID primitive.ObjectID, limit, offset int) ([]*JoinRequestOutput, error) {
	// Check admin permission
	admin, err := uc.groupMemberRepo.GetByGroupAndUser(ctx, groupID, adminID)
	if err != nil || admin == nil || (admin.Role != entity.GroupRoleAdmin && admin.Role != entity.GroupRoleModerator) {
		return nil, errors.ErrNotGroupAdmin
	}

	requests, err := uc.joinRequestRepo.GetPendingByGroupID(ctx, groupID, limit, offset)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to get join requests", 500)
	}

	var outputs []*JoinRequestOutput
	for _, req := range requests {
		user, _ := uc.userRepo.GetByID(ctx, req.UserID)
		username := ""
		if user != nil {
			username = user.Username
		}

		outputs = append(outputs, &JoinRequestOutput{
			ID:        req.ID.Hex(),
			GroupID:   req.GroupID.Hex(),
			UserID:    req.UserID.Hex(),
			Username:  username,
			Message:   req.Message,
			Status:    string(req.Status),
			CreatedAt: req.CreatedAt,
		})
	}

	return outputs, nil
}

// ApproveJoinRequest approves a join request
func (uc *groupUseCase) ApproveJoinRequest(ctx context.Context, adminID, requestID primitive.ObjectID) error {
	request, err := uc.joinRequestRepo.GetByID(ctx, requestID)
	if err != nil || request == nil {
		return errors.ValidationError("Join request not found")
	}

	// Check admin permission
	admin, err := uc.groupMemberRepo.GetByGroupAndUser(ctx, request.GroupID, adminID)
	if err != nil || admin == nil || (admin.Role != entity.GroupRoleAdmin && admin.Role != entity.GroupRoleModerator) {
		return errors.ErrNotGroupAdmin
	}

	// Check group capacity
	group, _ := uc.groupRepo.GetByID(ctx, request.GroupID)
	if group != nil && group.MaxMembers > 0 && group.MemberCount >= group.MaxMembers {
		return errors.ValidationError("Group is full")
	}

	// Add as member
	member := &entity.GroupMember{
		GroupID:   request.GroupID,
		UserID:    request.UserID,
		Role:      entity.GroupRoleMember,
		JoinedAt:  time.Now(),
		NotifPref: entity.NotificationPrefAll,
	}

	if err := uc.groupMemberRepo.Create(ctx, member); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to add member", 500)
	}

	// Update request status
	if err := uc.joinRequestRepo.UpdateStatus(ctx, requestID, entity.JoinRequestStatusApproved, adminID); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to update request", 500)
	}

	// Update member count
	if err := uc.groupRepo.UpdateMemberCount(ctx, request.GroupID, 1); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to update member count", 500)
	}

	// Add to group chat (critical - user needs chat access)
	chat, err := uc.chatRepo.GetByGroupID(ctx, request.GroupID)
	if err == nil && chat != nil {
		// Add user to chat participants
		uc.chatRepo.AddParticipant(ctx, chat.ID, request.UserID)
		// Create chat member record
		chatMember := &entity.ChatMember{
			ChatID:   chat.ID,
			UserID:   request.UserID,
			JoinedAt: time.Now(),
		}
		uc.chatMemberRepo.Create(ctx, chatMember)
	}

	return nil
}

// RejectJoinRequest rejects a join request
func (uc *groupUseCase) RejectJoinRequest(ctx context.Context, adminID, requestID primitive.ObjectID, reason string) error {
	request, err := uc.joinRequestRepo.GetByID(ctx, requestID)
	if err != nil || request == nil {
		return errors.ValidationError("Join request not found")
	}

	// Check admin permission
	admin, err := uc.groupMemberRepo.GetByGroupAndUser(ctx, request.GroupID, adminID)
	if err != nil || admin == nil || (admin.Role != entity.GroupRoleAdmin && admin.Role != entity.GroupRoleModerator) {
		return errors.ErrNotGroupAdmin
	}

	if err := uc.joinRequestRepo.UpdateStatus(ctx, requestID, entity.JoinRequestStatusRejected, adminID); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to update request", 500)
	}

	return nil
}

// Helper: add user to group chat
func (uc *groupUseCase) addUserToGroupChat(ctx context.Context, group *entity.Group, userID primitive.ObjectID) error {
	if group.ChatID.IsZero() {
		// Try to find chat by group ID as fallback
		chat, err := uc.chatRepo.GetByGroupID(ctx, group.ID)
		if err != nil || chat == nil {
			return errors.Wrap(nil, errors.CodeInternal, "Group has no chat", 500)
		}
		group.ChatID = chat.ID
	}

	// Add to chat participants
	if err := uc.chatRepo.AddParticipant(ctx, group.ChatID, userID); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to add to chat", 500)
	}

	// Create chat member record
	chatMember := &entity.ChatMember{
		ID:       primitive.NewObjectID(),
		ChatID:   group.ChatID,
		UserID:   userID,
		JoinedAt: time.Now(),
	}
	if err := uc.chatMemberRepo.Create(ctx, chatMember); err != nil {
		// Rollback participant add
		uc.chatRepo.RemoveParticipant(ctx, group.ChatID, userID)
		return errors.Wrap(err, errors.CodeInternal, "Failed to create chat member", 500)
	}

	return nil
}

// Helper: remove user from group chat
func (uc *groupUseCase) removeUserFromGroupChat(ctx context.Context, group *entity.Group, userID primitive.ObjectID) {
	if group.ChatID.IsZero() {
		// Try to find chat by group ID as fallback
		chat, _ := uc.chatRepo.GetByGroupID(ctx, group.ID)
		if chat != nil {
			group.ChatID = chat.ID
		} else {
			return
		}
	}
	uc.chatRepo.RemoveParticipant(ctx, group.ChatID, userID)
	uc.chatMemberRepo.Delete(ctx, group.ChatID, userID)
}

// Helper: check if role A can moderate role B (higher role can moderate lower)
func canModerate(moderator, target entity.GroupRole) bool {
	roleWeight := map[entity.GroupRole]int{
		entity.GroupRoleCreator:   4,
		entity.GroupRoleAdmin:     3,
		entity.GroupRoleModerator: 2,
		entity.GroupRoleMember:    1,
	}
	return roleWeight[moderator] > roleWeight[target]
}

// Helper functions

func (uc *groupUseCase) groupToOutput(group *entity.Group) *GroupOutput {
	output := &GroupOutput{
		ID:           group.ID.Hex(),
		Name:         group.Name,
		Handle:       group.Handle,
		Description:  group.Description,
		LanguageCode: group.LanguageCode,
		Category:     string(group.Category),
		IsPublic:     group.IsPublic,
		MemberCount:  group.MemberCount,
		MaxMembers:   group.MaxMembers,
		AvatarURL:    group.AvatarURL,
		CreatorID:    group.CreatorID.Hex(),
		CreatedAt:    group.CreatedAt,
	}
	if !group.ChatID.IsZero() {
		output.ChatID = group.ChatID.Hex()
	}
	return output
}

// ==================== Poll Methods ====================

func (uc *groupUseCase) CreatePoll(ctx context.Context, userID, groupID primitive.ObjectID, input CreatePollInput) (*PollOutput, error) {
	// Check user is a member
	member, err := uc.groupMemberRepo.GetByGroupAndUser(ctx, groupID, userID)
	if err != nil || member == nil {
		return nil, errors.ErrNotGroupMember
	}

	// Get the group to find its chat ID
	group, err := uc.groupRepo.GetByID(ctx, groupID)
	if err != nil || group == nil {
		return nil, errors.NotFound("Group not found")
	}

	// Create poll options
	options := make([]entity.PollOption, len(input.Options))
	for i, opt := range input.Options {
		options[i] = entity.PollOption{
			Index: i,
			Text:  opt,
			Votes: 0,
		}
	}

	poll := &entity.GroupPoll{
		ID:                   primitive.NewObjectID(),
		GroupID:              groupID,
		CreatedBy:            userID,
		Question:             input.Question,
		Options:              options,
		AllowMultipleAnswers: input.AllowMultipleAnswers,
		IsAnonymous:          input.IsAnonymous,
		Status:               entity.PollStatusActive,
		CreatedAt:            time.Now(),
	}

	if input.DurationHours > 0 {
		closesAt := time.Now().Add(time.Duration(input.DurationHours) * time.Hour)
		poll.ClosesAt = &closesAt
	}

	if err := uc.pollRepo.Create(ctx, poll); err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to create poll", 500)
	}

	// Create a poll message in the group chat
	if !group.ChatID.IsZero() {
		now := time.Now()
		pollMessage := &entity.Message{
			ID:       primitive.NewObjectID(),
			ChatID:   group.ChatID,
			SenderID: userID,
			Type:     entity.MessageTypePoll,
			Content:  "📊 " + input.Question,
			Metadata: &entity.MessageMetadata{
				PollID: poll.ID.Hex(),
			},
			Status:    entity.MessageStatusSent,
			Reactions: []entity.Reaction{},
			CreatedAt: now,
			UpdatedAt: now,
		}
		// Create message (ignore error - poll was still created successfully)
		_ = uc.messageRepo.Create(ctx, pollMessage)

		// Update chat's last message with poll info
		_ = uc.chatRepo.UpdateLastMessage(ctx, group.ChatID, pollMessage.ID, pollMessage.Content, entity.MessageTypePoll, &poll.ID, nil, false)
	}

	return uc.pollToOutput(ctx, poll, userID)
}

func (uc *groupUseCase) GetPolls(ctx context.Context, userID, groupID primitive.ObjectID, limit, offset int) ([]*PollOutput, error) {
	// Check user is a member
	member, err := uc.groupMemberRepo.GetByGroupAndUser(ctx, groupID, userID)
	if err != nil || member == nil {
		return nil, errors.ErrNotGroupMember
	}

	polls, err := uc.pollRepo.GetByGroupID(ctx, groupID, limit, offset)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to get polls", 500)
	}

	outputs := make([]*PollOutput, len(polls))
	for i, poll := range polls {
		output, _ := uc.pollToOutput(ctx, poll, userID)
		outputs[i] = output
	}

	return outputs, nil
}

func (uc *groupUseCase) GetPoll(ctx context.Context, userID, pollID primitive.ObjectID) (*PollOutput, error) {
	poll, err := uc.pollRepo.GetByID(ctx, pollID)
	if err != nil || poll == nil {
		return nil, errors.NotFound("Poll not found")
	}

	// Check user is a member
	member, err := uc.groupMemberRepo.GetByGroupAndUser(ctx, poll.GroupID, userID)
	if err != nil || member == nil {
		return nil, errors.ErrNotGroupMember
	}

	return uc.pollToOutput(ctx, poll, userID)
}

func (uc *groupUseCase) VotePoll(ctx context.Context, userID, pollID primitive.ObjectID, optionIndices []int) error {
	poll, err := uc.pollRepo.GetByID(ctx, pollID)
	if err != nil || poll == nil {
		return errors.NotFound("Poll not found")
	}

	if poll.Status != entity.PollStatusActive {
		return errors.ValidationError("Poll is closed")
	}

	if poll.ClosesAt != nil && time.Now().After(*poll.ClosesAt) {
		// Auto-close expired poll
		uc.pollRepo.Close(ctx, pollID)
		return errors.ValidationError("Poll has expired")
	}

	// Check user is a member
	member, err := uc.groupMemberRepo.GetByGroupAndUser(ctx, poll.GroupID, userID)
	if err != nil || member == nil {
		return errors.ErrNotGroupMember
	}

	// Validate option indices
	for _, idx := range optionIndices {
		if idx < 0 || idx >= len(poll.Options) {
			return errors.ValidationError("Invalid option index")
		}
	}

	if !poll.AllowMultipleAnswers && len(optionIndices) > 1 {
		return errors.ValidationError("Only one vote allowed")
	}

	// Check if user already voted
	existingVote, _ := uc.voteRepo.GetByPollAndUser(ctx, pollID, userID)
	if existingVote != nil {
		// Remove old votes
		for _, oldIdx := range existingVote.OptionIndices {
			uc.pollRepo.DecrementVote(ctx, pollID, oldIdx)
		}
		// Update vote
		existingVote.OptionIndices = optionIndices
		existingVote.VotedAt = time.Now()
		if err := uc.voteRepo.Update(ctx, existingVote); err != nil {
			return errors.Wrap(err, errors.CodeInternal, "Failed to update vote", 500)
		}
	} else {
		// Create new vote
		vote := &entity.PollVote{
			ID:            primitive.NewObjectID(),
			PollID:        pollID,
			UserID:        userID,
			OptionIndices: optionIndices,
			VotedAt:       time.Now(),
		}
		if err := uc.voteRepo.Create(ctx, vote); err != nil {
			return errors.Wrap(err, errors.CodeInternal, "Failed to record vote", 500)
		}
	}

	// Increment new votes
	for _, idx := range optionIndices {
		uc.pollRepo.IncrementVote(ctx, pollID, idx)
	}

	return nil
}

func (uc *groupUseCase) ClosePoll(ctx context.Context, userID, pollID primitive.ObjectID) error {
	poll, err := uc.pollRepo.GetByID(ctx, pollID)
	if err != nil || poll == nil {
		return errors.NotFound("Poll not found")
	}

	// Only creator or admin can close
	if poll.CreatedBy != userID {
		member, _ := uc.groupMemberRepo.GetByGroupAndUser(ctx, poll.GroupID, userID)
		if member == nil || (member.Role != entity.GroupRoleAdmin && member.Role != entity.GroupRoleCreator) {
			return errors.ErrUnauthorized
		}
	}

	return uc.pollRepo.Close(ctx, pollID)
}

func (uc *groupUseCase) pollToOutput(ctx context.Context, poll *entity.GroupPoll, userID primitive.ObjectID) (*PollOutput, error) {
	// Calculate total votes
	totalVotes := 0
	for _, opt := range poll.Options {
		totalVotes += opt.Votes
	}

	// Build options output
	options := make([]PollOptionOutput, len(poll.Options))
	for i, opt := range poll.Options {
		percentage := 0.0
		if totalVotes > 0 {
			percentage = float64(opt.Votes) / float64(totalVotes) * 100
		}
		options[i] = PollOptionOutput{
			Index:      opt.Index,
			Text:       opt.Text,
			Votes:      opt.Votes,
			Percentage: percentage,
		}
	}

	// Get creator name
	creatorName := ""
	creator, _ := uc.userRepo.GetByID(ctx, poll.CreatedBy)
	if creator != nil {
		creatorName = creator.DisplayName
	}

	// Get user's votes
	var userVotes []int
	vote, _ := uc.voteRepo.GetByPollAndUser(ctx, poll.ID, userID)
	if vote != nil {
		userVotes = vote.OptionIndices
	}

	return &PollOutput{
		ID:                   poll.ID.Hex(),
		GroupID:              poll.GroupID.Hex(),
		CreatedBy:            poll.CreatedBy.Hex(),
		CreatorName:          creatorName,
		Question:             poll.Question,
		Options:              options,
		AllowMultipleAnswers: poll.AllowMultipleAnswers,
		IsAnonymous:          poll.IsAnonymous,
		Status:               string(poll.Status),
		TotalVotes:           totalVotes,
		UserVotes:            userVotes,
		ClosesAt:             poll.ClosesAt,
		CreatedAt:            poll.CreatedAt,
	}, nil
}

// ==================== Event Methods ====================

func (uc *groupUseCase) CreateEvent(ctx context.Context, userID, groupID primitive.ObjectID, input CreateEventInput) (*EventOutput, error) {
	// Check user is a member
	member, err := uc.groupMemberRepo.GetByGroupAndUser(ctx, groupID, userID)
	if err != nil || member == nil {
		return nil, errors.ErrNotGroupMember
	}

	// Get the group to find its chat ID
	group, err := uc.groupRepo.GetByID(ctx, groupID)
	if err != nil || group == nil {
		return nil, errors.NotFound("Group not found")
	}

	event := &entity.GroupEvent{
		ID:              primitive.NewObjectID(),
		GroupID:         groupID,
		Title:           input.Title,
		Description:     input.Description,
		ScheduledTime:   input.ScheduledTime,
		Duration:        input.Duration,
		EventType:       input.EventType,
		MaxParticipants: input.MaxParticipants,
		CreatedBy:       userID,
		CreatedAt:       time.Now(),
	}

	if err := uc.eventRepo.Create(ctx, event); err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to create event", 500)
	}

	// Create an event message in the group chat
	if !group.ChatID.IsZero() {
		now := time.Now()
		eventMessage := &entity.Message{
			ID:       primitive.NewObjectID(),
			ChatID:   group.ChatID,
			SenderID: userID,
			Type:     entity.MessageTypeEvent,
			Content:  "📅 " + input.Title,
			Metadata: &entity.MessageMetadata{
				EventID: event.ID.Hex(),
			},
			Status:    entity.MessageStatusSent,
			Reactions: []entity.Reaction{},
			CreatedAt: now,
			UpdatedAt: now,
		}
		// Create message (ignore error - event was still created successfully)
		_ = uc.messageRepo.Create(ctx, eventMessage)

		// Update chat's last message with event info
		_ = uc.chatRepo.UpdateLastMessage(ctx, group.ChatID, eventMessage.ID, eventMessage.Content, entity.MessageTypeEvent, nil, &event.ID, false)
	}

	return uc.eventToOutput(ctx, event, userID)
}

func (uc *groupUseCase) GetEvents(ctx context.Context, userID, groupID primitive.ObjectID, limit, offset int) ([]*EventOutput, error) {
	// Check user is a member
	member, err := uc.groupMemberRepo.GetByGroupAndUser(ctx, groupID, userID)
	if err != nil || member == nil {
		return nil, errors.ErrNotGroupMember
	}

	events, err := uc.eventRepo.GetByGroupID(ctx, groupID, limit, offset)
	if err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to get events", 500)
	}

	outputs := make([]*EventOutput, len(events))
	for i, event := range events {
		output, _ := uc.eventToOutput(ctx, event, userID)
		outputs[i] = output
	}

	return outputs, nil
}

func (uc *groupUseCase) GetEvent(ctx context.Context, userID, eventID primitive.ObjectID) (*EventOutput, error) {
	event, err := uc.eventRepo.GetByID(ctx, eventID)
	if err != nil || event == nil {
		return nil, errors.NotFound("Event not found")
	}

	// Check user is a member
	member, err := uc.groupMemberRepo.GetByGroupAndUser(ctx, event.GroupID, userID)
	if err != nil || member == nil {
		return nil, errors.ErrNotGroupMember
	}

	return uc.eventToOutput(ctx, event, userID)
}

func (uc *groupUseCase) RSVPEvent(ctx context.Context, userID, eventID primitive.ObjectID, status entity.RSVPStatus) error {
	event, err := uc.eventRepo.GetByID(ctx, eventID)
	if err != nil || event == nil {
		return errors.NotFound("Event not found")
	}

	// Check user is a member
	member, err := uc.groupMemberRepo.GetByGroupAndUser(ctx, event.GroupID, userID)
	if err != nil || member == nil {
		return errors.ErrNotGroupMember
	}

	// Check max participants for "going" status
	if status == entity.RSVPGoing && event.MaxParticipants != nil {
		goingCount, _ := uc.rsvpRepo.CountByEventIDAndStatus(ctx, eventID, entity.RSVPGoing)
		if int(goingCount) >= *event.MaxParticipants {
			return errors.ValidationError("Event is full")
		}
	}

	// Check if RSVP exists
	existingRSVP, _ := uc.rsvpRepo.GetByEventAndUser(ctx, eventID, userID)
	if existingRSVP != nil {
		existingRSVP.Status = status
		existingRSVP.RespondedAt = time.Now()
		return uc.rsvpRepo.Update(ctx, existingRSVP)
	}

	rsvp := &entity.EventRSVP{
		ID:          primitive.NewObjectID(),
		EventID:     eventID,
		UserID:      userID,
		Status:      status,
		RespondedAt: time.Now(),
	}

	return uc.rsvpRepo.Create(ctx, rsvp)
}

func (uc *groupUseCase) DeleteEvent(ctx context.Context, userID, eventID primitive.ObjectID) error {
	event, err := uc.eventRepo.GetByID(ctx, eventID)
	if err != nil || event == nil {
		return errors.NotFound("Event not found")
	}

	// Only creator or admin can delete
	if event.CreatedBy != userID {
		member, _ := uc.groupMemberRepo.GetByGroupAndUser(ctx, event.GroupID, userID)
		if member == nil || (member.Role != entity.GroupRoleAdmin && member.Role != entity.GroupRoleCreator) {
			return errors.ErrUnauthorized
		}
	}

	return uc.eventRepo.Delete(ctx, eventID)
}

func (uc *groupUseCase) eventToOutput(ctx context.Context, event *entity.GroupEvent, userID primitive.ObjectID) (*EventOutput, error) {
	// Get creator name
	creatorName := ""
	creator, _ := uc.userRepo.GetByID(ctx, event.CreatedBy)
	if creator != nil {
		creatorName = creator.DisplayName
	}

	// Get counts
	goingCount, _ := uc.rsvpRepo.CountByEventIDAndStatus(ctx, event.ID, entity.RSVPGoing)
	maybeCount, _ := uc.rsvpRepo.CountByEventIDAndStatus(ctx, event.ID, entity.RSVPMaybe)

	// Get user's RSVP
	userRSVP := ""
	rsvp, _ := uc.rsvpRepo.GetByEventAndUser(ctx, event.ID, userID)
	if rsvp != nil {
		userRSVP = string(rsvp.Status)
	}

	return &EventOutput{
		ID:              event.ID.Hex(),
		GroupID:         event.GroupID.Hex(),
		Title:           event.Title,
		Description:     event.Description,
		ScheduledTime:   event.ScheduledTime,
		Duration:        event.Duration,
		EventType:       string(event.EventType),
		MaxParticipants: event.MaxParticipants,
		CreatedBy:       event.CreatedBy.Hex(),
		CreatorName:     creatorName,
		GoingCount:      int(goingCount),
		MaybeCount:      int(maybeCount),
		UserRSVP:        userRSVP,
		CreatedAt:       event.CreatedAt,
	}, nil
}
