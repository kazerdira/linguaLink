package usecase

import (
	"context"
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
}

type groupUseCase struct {
	groupRepo       repository.GroupRepository
	groupMemberRepo repository.GroupMemberRepository
	joinRequestRepo repository.GroupJoinRequestRepository
	userRepo        repository.UserRepository
	connectionRepo  repository.ConnectionRepository
	chatRepo        repository.ChatRepository
	chatMemberRepo  repository.ChatMemberRepository
}

func NewGroupUseCase(
	groupRepo repository.GroupRepository,
	groupMemberRepo repository.GroupMemberRepository,
	joinRequestRepo repository.GroupJoinRequestRepository,
	userRepo repository.UserRepository,
	connectionRepo repository.ConnectionRepository,
	chatRepo repository.ChatRepository,
	chatMemberRepo repository.ChatMemberRepository,
) GroupUseCase {
	return &groupUseCase{
		groupRepo:       groupRepo,
		groupMemberRepo: groupMemberRepo,
		joinRequestRepo: joinRequestRepo,
		userRepo:        userRepo,
		connectionRepo:  connectionRepo,
		chatRepo:        chatRepo,
		chatMemberRepo:  chatMemberRepo,
	}
}

// DTOs

type CreateGroupInput struct {
	Name            string               `json:"name" binding:"required,min=3,max=100"`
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
	Description  string    `json:"description"`
	LanguageCode string    `json:"language_code"`
	Category     string    `json:"category"`
	IsPublic     bool      `json:"is_public"`
	MemberCount  int       `json:"member_count"`
	MaxMembers   int       `json:"max_members"`
	AvatarURL    string    `json:"avatar_url"`
	CreatorID    string    `json:"creator_id"`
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

// CreateGroup creates a new language learning group
func (uc *groupUseCase) CreateGroup(ctx context.Context, creatorID primitive.ObjectID, input CreateGroupInput) (*GroupOutput, error) {
	// Validate creator exists
	creator, err := uc.userRepo.GetByID(ctx, creatorID)
	if err != nil || creator == nil {
		return nil, errors.ErrUserNotFound
	}

	// Create group entity
	group := &entity.Group{
		Name:            input.Name,
		Description:     input.Description,
		LanguageCode:    input.LanguageCode,
		ProficiencyFrom: input.ProficiencyFrom,
		ProficiencyTo:   input.ProficiencyTo,
		Category:        input.Category,
		IsPublic:        input.IsPublic,
		MemberCount:     1, // Creator is first member
		MaxMembers:      input.MaxMembers,
		AvatarURL:       input.AvatarURL,
		CreatorID:       creatorID,
		Tags:            input.Tags,
		Settings: entity.GroupSettings{
			JoinApproval:        input.JoinApproval,
			AllowMemberInvites:  true,
			AllowMemberPosts:    true,
			RequirePostApproval: false,
			AllowPolls:          true,
			AllowEvents:         true,
		},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Generate invite code for all groups
	group.GenerateInviteCode()

	if err := uc.groupRepo.Create(ctx, group); err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to create group", 500)
	}

	// Add creator as admin member
	member := &entity.GroupMember{
		GroupID:   group.ID,
		UserID:    creatorID,
		Role:      entity.GroupRoleAdmin,
		JoinedAt:  time.Now(),
		NotifPref: entity.NotificationPrefAll,
	}

	if err := uc.groupMemberRepo.Create(ctx, member); err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to add creator as member", 500)
	}

	// Create group chat
	chat := entity.NewGroupChat(group.ID, []primitive.ObjectID{creatorID})
	if err := uc.chatRepo.Create(ctx, chat); err != nil {
		return nil, errors.Wrap(err, errors.CodeInternal, "Failed to create group chat", 500)
	}

	// Add creator to chat
	chatMember := &entity.ChatMember{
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
		chat, err := uc.chatRepo.GetByGroupID(ctx, groupID)
		if err == nil && chat != nil {
			output.ChatID = chat.ID.Hex()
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
		return errors.ValidationError("Must request to join this group")
	}

	// Add as member
	member := &entity.GroupMember{
		GroupID:   groupID,
		UserID:    userID,
		Role:      entity.GroupRoleMember,
		JoinedAt:  time.Now(),
		NotifPref: entity.NotificationPrefAll,
	}

	if err := uc.groupMemberRepo.Create(ctx, member); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to join group", 500)
	}

	// Update member count
	if err := uc.groupRepo.UpdateMemberCount(ctx, groupID, 1); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to update member count", 500)
	}

	// Add to group chat
	chat, err := uc.chatRepo.GetByGroupID(ctx, groupID)
	if err == nil && chat != nil {
		// Add user to chat participants
		if err := uc.chatRepo.AddParticipant(ctx, chat.ID, userID); err != nil {
			// Log but don't fail - group membership is more important
		}
		// Create chat member record
		chatMember := &entity.ChatMember{
			ChatID:   chat.ID,
			UserID:   userID,
			JoinedAt: time.Now(),
		}
		uc.chatMemberRepo.Create(ctx, chatMember)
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
		return errors.ValidationError("Group creator cannot leave, delete the group instead")
	}

	member, err := uc.groupMemberRepo.GetByGroupAndUser(ctx, groupID, userID)
	if err != nil || member == nil {
		return errors.ErrNotGroupMember
	}

	if err := uc.groupMemberRepo.Delete(ctx, groupID, userID); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to leave group", 500)
	}

	// Update member count
	if err := uc.groupRepo.UpdateMemberCount(ctx, groupID, -1); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to update member count", 500)
	}

	// Remove from group chat
	chat, err := uc.chatRepo.GetByGroupID(ctx, groupID)
	if err == nil && chat != nil {
		uc.chatRepo.RemoveParticipant(ctx, chat.ID, userID)
		uc.chatMemberRepo.Delete(ctx, chat.ID, userID)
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
	// Check admin permission
	admin, err := uc.groupMemberRepo.GetByGroupAndUser(ctx, groupID, adminID)
	if err != nil || admin == nil || (admin.Role != entity.GroupRoleAdmin && admin.Role != entity.GroupRoleModerator) {
		return errors.ErrNotGroupAdmin
	}

	// Cannot kick creator
	group, _ := uc.groupRepo.GetByID(ctx, groupID)
	if group != nil && group.CreatorID == memberID {
		return errors.ValidationError("Cannot kick group creator")
	}

	member, err := uc.groupMemberRepo.GetByGroupAndUser(ctx, groupID, memberID)
	if err != nil || member == nil {
		return errors.ErrNotGroupMember
	}

	if err := uc.groupMemberRepo.Delete(ctx, groupID, memberID); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to kick member", 500)
	}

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
	// Check admin permission
	admin, err := uc.groupMemberRepo.GetByGroupAndUser(ctx, groupID, adminID)
	if err != nil || admin == nil || (admin.Role != entity.GroupRoleAdmin && admin.Role != entity.GroupRoleModerator) {
		return errors.ErrNotGroupAdmin
	}

	// Cannot ban creator
	group, _ := uc.groupRepo.GetByID(ctx, groupID)
	if group != nil && group.CreatorID == memberID {
		return errors.ValidationError("Cannot ban group creator")
	}

	if err := uc.groupMemberRepo.Ban(ctx, groupID, memberID, adminID, reason); err != nil {
		return errors.Wrap(err, errors.CodeInternal, "Failed to ban member", 500)
	}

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

// Helper functions

func (uc *groupUseCase) groupToOutput(group *entity.Group) *GroupOutput {
	return &GroupOutput{
		ID:           group.ID.Hex(),
		Name:         group.Name,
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
}
