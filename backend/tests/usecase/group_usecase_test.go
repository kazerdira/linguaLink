package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/lingualink/backend/internal/application/usecase"
	"github.com/lingualink/backend/internal/domain/entity"
	mock_repository "github.com/lingualink/backend/internal/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.uber.org/mock/gomock"
)

func setupGroupUseCase(t *testing.T) (
	usecase.GroupUseCase,
	*mock_repository.MockGroupRepository,
	*mock_repository.MockGroupMemberRepository,
	*mock_repository.MockGroupJoinRequestRepository,
	*mock_repository.MockUserRepository,
	*mock_repository.MockConnectionRepository,
	*gomock.Controller,
) {
	ctrl := gomock.NewController(t)
	groupRepo := mock_repository.NewMockGroupRepository(ctrl)
	groupMemberRepo := mock_repository.NewMockGroupMemberRepository(ctrl)
	joinRequestRepo := mock_repository.NewMockGroupJoinRequestRepository(ctrl)
	userRepo := mock_repository.NewMockUserRepository(ctrl)
	connectionRepo := mock_repository.NewMockConnectionRepository(ctrl)

	groupUC := usecase.NewGroupUseCase(
		groupRepo,
		groupMemberRepo,
		joinRequestRepo,
		userRepo,
		connectionRepo,
	)

	return groupUC, groupRepo, groupMemberRepo, joinRequestRepo, userRepo, connectionRepo, ctrl
}

// =====================================================
// CreateGroup Tests
// =====================================================

func TestGroupUseCase_CreateGroup_Success(t *testing.T) {
	groupUC, groupRepo, groupMemberRepo, _, userRepo, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	creatorID := primitive.NewObjectID()
	creator := &entity.User{
		ID:       creatorID,
		Username: "creator",
	}

	input := usecase.CreateGroupInput{
		Name:            "Spanish Learners",
		Description:     "Learn Spanish together",
		LanguageCode:    "es",
		ProficiencyFrom: entity.LanguageLevelA1,
		ProficiencyTo:   entity.LanguageLevelC2,
		Category:        entity.GroupCategoryLanguageLearning,
		IsPublic:        true,
		JoinApproval:    entity.JoinApprovalOpen,
		MaxMembers:      100,
		Tags:            []string{"spanish", "beginners"},
	}

	userRepo.EXPECT().GetByID(gomock.Any(), creatorID).Return(creator, nil)
	groupRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)
	groupMemberRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)

	output, err := groupUC.CreateGroup(ctx, creatorID, input)

	require.NoError(t, err)
	assert.NotNil(t, output)
	assert.Equal(t, "Spanish Learners", output.Name)
	assert.Equal(t, 1, output.MemberCount)
	assert.Equal(t, creatorID.Hex(), output.CreatorID)
}

func TestGroupUseCase_CreateGroup_UserNotFound(t *testing.T) {
	groupUC, _, _, _, userRepo, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	creatorID := primitive.NewObjectID()
	input := usecase.CreateGroupInput{
		Name:         "Test Group",
		LanguageCode: "es",
		Category:     entity.GroupCategoryLanguageLearning,
	}

	userRepo.EXPECT().GetByID(gomock.Any(), creatorID).Return(nil, nil)

	output, err := groupUC.CreateGroup(ctx, creatorID, input)

	assert.Error(t, err)
	assert.Nil(t, output)
}

// =====================================================
// GetGroup Tests
// =====================================================

func TestGroupUseCase_GetGroup_Success_AsMember(t *testing.T) {
	groupUC, groupRepo, groupMemberRepo, _, _, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	groupID := primitive.NewObjectID()
	inviteCode := "ABC123"

	group := &entity.Group{
		ID:              groupID,
		Name:            "Test Group",
		Description:     "Test Description",
		LanguageCode:    "es",
		ProficiencyFrom: entity.LanguageLevelA1,
		ProficiencyTo:   entity.LanguageLevelB2,
		Category:        entity.GroupCategoryLanguageLearning,
		IsPublic:        true,
		MemberCount:     5,
		MaxMembers:      100,
		CreatorID:       userID,
		InviteCode:      &inviteCode,
		Tags:            []string{"test"},
		Settings: entity.GroupSettings{
			JoinApproval: entity.JoinApprovalOpen,
		},
		CreatedAt: time.Now(),
	}

	member := &entity.GroupMember{
		GroupID: groupID,
		UserID:  userID,
		Role:    entity.GroupRoleMember,
	}

	groupRepo.EXPECT().GetByID(gomock.Any(), groupID).Return(group, nil)
	groupMemberRepo.EXPECT().GetByGroupAndUser(gomock.Any(), groupID, userID).Return(member, nil)

	output, err := groupUC.GetGroup(ctx, userID, groupID)

	require.NoError(t, err)
	assert.Equal(t, groupID.Hex(), output.ID)
	assert.Equal(t, "Test Group", output.Name)
	assert.True(t, output.IsMember)
	assert.Equal(t, string(entity.GroupRoleMember), output.UserRole)
	assert.Equal(t, "ABC123", output.InviteCode)
}

func TestGroupUseCase_GetGroup_Success_AsNonMember(t *testing.T) {
	groupUC, groupRepo, groupMemberRepo, _, _, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	groupID := primitive.NewObjectID()

	group := &entity.Group{
		ID:           groupID,
		Name:         "Public Group",
		LanguageCode: "fr",
		Category:     entity.GroupCategoryLanguageLearning,
		IsPublic:     true,
		MemberCount:  10,
		Settings: entity.GroupSettings{
			JoinApproval: entity.JoinApprovalOpen,
		},
	}

	groupRepo.EXPECT().GetByID(gomock.Any(), groupID).Return(group, nil)
	groupMemberRepo.EXPECT().GetByGroupAndUser(gomock.Any(), groupID, userID).Return(nil, nil)

	output, err := groupUC.GetGroup(ctx, userID, groupID)

	require.NoError(t, err)
	assert.False(t, output.IsMember)
	assert.Empty(t, output.InviteCode)
	assert.Empty(t, output.UserRole)
}

func TestGroupUseCase_GetGroup_NotFound(t *testing.T) {
	groupUC, groupRepo, _, _, _, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	groupID := primitive.NewObjectID()

	groupRepo.EXPECT().GetByID(gomock.Any(), groupID).Return(nil, nil)

	output, err := groupUC.GetGroup(ctx, userID, groupID)

	assert.Error(t, err)
	assert.Nil(t, output)
}

// =====================================================
// GetUserGroups Tests
// =====================================================

func TestGroupUseCase_GetUserGroups_Success(t *testing.T) {
	groupUC, groupRepo, groupMemberRepo, _, _, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	groupID1 := primitive.NewObjectID()
	groupID2 := primitive.NewObjectID()

	memberships := []*entity.GroupMember{
		{GroupID: groupID1, UserID: userID},
		{GroupID: groupID2, UserID: userID},
	}

	group1 := &entity.Group{ID: groupID1, Name: "Group 1", LanguageCode: "es", Category: entity.GroupCategoryLanguageLearning}
	group2 := &entity.Group{ID: groupID2, Name: "Group 2", LanguageCode: "fr", Category: entity.GroupCategoryLanguageLearning}

	groupMemberRepo.EXPECT().GetByUserID(gomock.Any(), userID).Return(memberships, nil)
	groupRepo.EXPECT().GetByID(gomock.Any(), groupID1).Return(group1, nil)
	groupRepo.EXPECT().GetByID(gomock.Any(), groupID2).Return(group2, nil)

	output, err := groupUC.GetUserGroups(ctx, userID, 10, 0)

	require.NoError(t, err)
	assert.Equal(t, 2, len(output))
	assert.Equal(t, "Group 1", output[0].Name)
	assert.Equal(t, "Group 2", output[1].Name)
}

// =====================================================
// DiscoverGroups Tests
// =====================================================

func TestGroupUseCase_DiscoverGroups_Success(t *testing.T) {
	groupUC, groupRepo, groupMemberRepo, _, _, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	group1ID := primitive.NewObjectID()
	group2ID := primitive.NewObjectID()

	groups := []*entity.Group{
		{ID: group1ID, Name: "Public Group 1", IsPublic: true, LanguageCode: "es", Category: entity.GroupCategoryLanguageLearning},
		{ID: group2ID, Name: "Public Group 2", IsPublic: true, LanguageCode: "es", Category: entity.GroupCategoryLanguageLearning},
	}

	groupRepo.EXPECT().GetPublicGroups(gomock.Any(), "es", 10, 0).Return(groups, nil)
	groupMemberRepo.EXPECT().IsMember(gomock.Any(), group1ID, userID).Return(false, nil)
	groupMemberRepo.EXPECT().IsMember(gomock.Any(), group2ID, userID).Return(false, nil)

	output, err := groupUC.DiscoverGroups(ctx, userID, "es", 10, 0)

	require.NoError(t, err)
	assert.Equal(t, 2, len(output))
}

func TestGroupUseCase_DiscoverGroups_ExcludesJoinedGroups(t *testing.T) {
	groupUC, groupRepo, groupMemberRepo, _, _, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	group1ID := primitive.NewObjectID()
	group2ID := primitive.NewObjectID()

	groups := []*entity.Group{
		{ID: group1ID, Name: "Already Joined", IsPublic: true, LanguageCode: "es", Category: entity.GroupCategoryLanguageLearning},
		{ID: group2ID, Name: "Available Group", IsPublic: true, LanguageCode: "es", Category: entity.GroupCategoryLanguageLearning},
	}

	groupRepo.EXPECT().GetPublicGroups(gomock.Any(), "es", 10, 0).Return(groups, nil)
	groupMemberRepo.EXPECT().IsMember(gomock.Any(), group1ID, userID).Return(true, nil) // Already member
	groupMemberRepo.EXPECT().IsMember(gomock.Any(), group2ID, userID).Return(false, nil)

	output, err := groupUC.DiscoverGroups(ctx, userID, "es", 10, 0)

	require.NoError(t, err)
	assert.Equal(t, 1, len(output))
	assert.Equal(t, "Available Group", output[0].Name)
}

// =====================================================
// UpdateGroup Tests
// =====================================================

func TestGroupUseCase_UpdateGroup_Success(t *testing.T) {
	groupUC, groupRepo, groupMemberRepo, _, _, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	adminID := primitive.NewObjectID()
	groupID := primitive.NewObjectID()

	group := &entity.Group{
		ID:          groupID,
		Name:        "Old Name",
		Description: "Old Description",
	}

	admin := &entity.GroupMember{
		GroupID: groupID,
		UserID:  adminID,
		Role:    entity.GroupRoleAdmin,
	}

	newName := "New Name"
	newDesc := "New Description"
	input := usecase.UpdateGroupInput{
		Name:        &newName,
		Description: &newDesc,
	}

	groupRepo.EXPECT().GetByID(gomock.Any(), groupID).Return(group, nil)
	groupMemberRepo.EXPECT().GetByGroupAndUser(gomock.Any(), groupID, adminID).Return(admin, nil)
	groupRepo.EXPECT().Update(gomock.Any(), gomock.Any()).Return(nil)

	output, err := groupUC.UpdateGroup(ctx, adminID, groupID, input)

	require.NoError(t, err)
	assert.Equal(t, "New Name", output.Name)
}

func TestGroupUseCase_UpdateGroup_NotAdmin(t *testing.T) {
	groupUC, groupRepo, groupMemberRepo, _, _, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	groupID := primitive.NewObjectID()

	group := &entity.Group{ID: groupID, Name: "Test"}
	member := &entity.GroupMember{
		GroupID: groupID,
		UserID:  userID,
		Role:    entity.GroupRoleMember, // Not admin
	}

	groupRepo.EXPECT().GetByID(gomock.Any(), groupID).Return(group, nil)
	groupMemberRepo.EXPECT().GetByGroupAndUser(gomock.Any(), groupID, userID).Return(member, nil)

	newName := "New Name"
	input := usecase.UpdateGroupInput{Name: &newName}

	output, err := groupUC.UpdateGroup(ctx, userID, groupID, input)

	assert.Error(t, err)
	assert.Nil(t, output)
}

// =====================================================
// DeleteGroup Tests
// =====================================================

func TestGroupUseCase_DeleteGroup_Success(t *testing.T) {
	groupUC, groupRepo, groupMemberRepo, _, _, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	creatorID := primitive.NewObjectID()
	groupID := primitive.NewObjectID()

	group := &entity.Group{
		ID:        groupID,
		CreatorID: creatorID,
	}

	groupRepo.EXPECT().GetByID(gomock.Any(), groupID).Return(group, nil)
	groupMemberRepo.EXPECT().DeleteByGroupID(gomock.Any(), groupID).Return(nil)
	groupRepo.EXPECT().Delete(gomock.Any(), groupID).Return(nil)

	err := groupUC.DeleteGroup(ctx, creatorID, groupID)

	assert.NoError(t, err)
}

func TestGroupUseCase_DeleteGroup_NotCreator(t *testing.T) {
	groupUC, groupRepo, _, _, _, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	creatorID := primitive.NewObjectID()
	otherUserID := primitive.NewObjectID()
	groupID := primitive.NewObjectID()

	group := &entity.Group{
		ID:        groupID,
		CreatorID: creatorID,
	}

	groupRepo.EXPECT().GetByID(gomock.Any(), groupID).Return(group, nil)

	err := groupUC.DeleteGroup(ctx, otherUserID, groupID)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "creator")
}

// =====================================================
// JoinGroup Tests
// =====================================================

func TestGroupUseCase_JoinGroup_Success_PublicOpen(t *testing.T) {
	groupUC, groupRepo, groupMemberRepo, _, _, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	groupID := primitive.NewObjectID()

	group := &entity.Group{
		ID:          groupID,
		IsPublic:    true,
		MemberCount: 5,
		MaxMembers:  100,
		Settings: entity.GroupSettings{
			JoinApproval: entity.JoinApprovalOpen,
		},
	}

	groupRepo.EXPECT().GetByID(gomock.Any(), groupID).Return(group, nil)
	groupMemberRepo.EXPECT().IsMember(gomock.Any(), groupID, userID).Return(false, nil)
	groupMemberRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)
	groupRepo.EXPECT().UpdateMemberCount(gomock.Any(), groupID, 1).Return(nil)

	err := groupUC.JoinGroup(ctx, userID, groupID, nil)

	assert.NoError(t, err)
}

func TestGroupUseCase_JoinGroup_WithInviteCode(t *testing.T) {
	groupUC, groupRepo, groupMemberRepo, _, _, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	groupID := primitive.NewObjectID()
	inviteCode := "ABC123"

	group := &entity.Group{
		ID:          groupID,
		IsPublic:    false,
		MemberCount: 5,
		MaxMembers:  100,
		InviteCode:  &inviteCode,
		Settings: entity.GroupSettings{
			JoinApproval: entity.JoinApprovalInviteOnly,
		},
	}

	groupRepo.EXPECT().GetByID(gomock.Any(), groupID).Return(group, nil)
	groupMemberRepo.EXPECT().IsMember(gomock.Any(), groupID, userID).Return(false, nil)
	groupMemberRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)
	groupRepo.EXPECT().UpdateMemberCount(gomock.Any(), groupID, 1).Return(nil)

	err := groupUC.JoinGroup(ctx, userID, groupID, &inviteCode)

	assert.NoError(t, err)
}

func TestGroupUseCase_JoinGroup_InvalidInviteCode(t *testing.T) {
	groupUC, groupRepo, groupMemberRepo, _, _, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	groupID := primitive.NewObjectID()
	correctCode := "ABC123"
	wrongCode := "WRONG"

	group := &entity.Group{
		ID:         groupID,
		InviteCode: &correctCode,
		Settings: entity.GroupSettings{
			JoinApproval: entity.JoinApprovalInviteOnly,
		},
	}

	groupRepo.EXPECT().GetByID(gomock.Any(), groupID).Return(group, nil)
	groupMemberRepo.EXPECT().IsMember(gomock.Any(), groupID, userID).Return(false, nil)

	err := groupUC.JoinGroup(ctx, userID, groupID, &wrongCode)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invite code")
}

func TestGroupUseCase_JoinGroup_AlreadyMember(t *testing.T) {
	groupUC, groupRepo, groupMemberRepo, _, _, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	groupID := primitive.NewObjectID()

	group := &entity.Group{ID: groupID, Settings: entity.GroupSettings{JoinApproval: entity.JoinApprovalOpen}}

	groupRepo.EXPECT().GetByID(gomock.Any(), groupID).Return(group, nil)
	groupMemberRepo.EXPECT().IsMember(gomock.Any(), groupID, userID).Return(true, nil)

	err := groupUC.JoinGroup(ctx, userID, groupID, nil)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Already")
}

func TestGroupUseCase_JoinGroup_GroupFull(t *testing.T) {
	groupUC, groupRepo, groupMemberRepo, _, _, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	groupID := primitive.NewObjectID()

	group := &entity.Group{
		ID:          groupID,
		MemberCount: 10,
		MaxMembers:  10, // Full
		Settings:    entity.GroupSettings{JoinApproval: entity.JoinApprovalOpen},
	}

	groupRepo.EXPECT().GetByID(gomock.Any(), groupID).Return(group, nil)
	groupMemberRepo.EXPECT().IsMember(gomock.Any(), groupID, userID).Return(false, nil)

	err := groupUC.JoinGroup(ctx, userID, groupID, nil)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "full")
}

// =====================================================
// LeaveGroup Tests
// =====================================================

func TestGroupUseCase_LeaveGroup_Success(t *testing.T) {
	groupUC, groupRepo, groupMemberRepo, _, _, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	creatorID := primitive.NewObjectID()
	groupID := primitive.NewObjectID()

	group := &entity.Group{
		ID:        groupID,
		CreatorID: creatorID, // Different from userID
	}

	member := &entity.GroupMember{
		GroupID: groupID,
		UserID:  userID,
	}

	groupRepo.EXPECT().GetByID(gomock.Any(), groupID).Return(group, nil)
	groupMemberRepo.EXPECT().GetByGroupAndUser(gomock.Any(), groupID, userID).Return(member, nil)
	groupMemberRepo.EXPECT().Delete(gomock.Any(), groupID, userID).Return(nil)
	groupRepo.EXPECT().UpdateMemberCount(gomock.Any(), groupID, -1).Return(nil)

	err := groupUC.LeaveGroup(ctx, userID, groupID)

	assert.NoError(t, err)
}

func TestGroupUseCase_LeaveGroup_CreatorCannotLeave(t *testing.T) {
	groupUC, groupRepo, _, _, _, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	creatorID := primitive.NewObjectID()
	groupID := primitive.NewObjectID()

	group := &entity.Group{
		ID:        groupID,
		CreatorID: creatorID,
	}

	groupRepo.EXPECT().GetByID(gomock.Any(), groupID).Return(group, nil)

	err := groupUC.LeaveGroup(ctx, creatorID, groupID)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "creator")
}

// =====================================================
// KickMember Tests
// =====================================================

func TestGroupUseCase_KickMember_Success(t *testing.T) {
	groupUC, groupRepo, groupMemberRepo, _, _, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	adminID := primitive.NewObjectID()
	memberID := primitive.NewObjectID()
	creatorID := primitive.NewObjectID()
	groupID := primitive.NewObjectID()

	group := &entity.Group{
		ID:        groupID,
		CreatorID: creatorID,
	}

	admin := &entity.GroupMember{
		GroupID: groupID,
		UserID:  adminID,
		Role:    entity.GroupRoleAdmin,
	}

	member := &entity.GroupMember{
		GroupID: groupID,
		UserID:  memberID,
		Role:    entity.GroupRoleMember,
	}

	groupMemberRepo.EXPECT().GetByGroupAndUser(gomock.Any(), groupID, adminID).Return(admin, nil)
	groupRepo.EXPECT().GetByID(gomock.Any(), groupID).Return(group, nil)
	groupMemberRepo.EXPECT().GetByGroupAndUser(gomock.Any(), groupID, memberID).Return(member, nil)
	groupMemberRepo.EXPECT().Delete(gomock.Any(), groupID, memberID).Return(nil)
	groupRepo.EXPECT().UpdateMemberCount(gomock.Any(), groupID, -1).Return(nil)

	err := groupUC.KickMember(ctx, adminID, groupID, memberID, "Violation")

	assert.NoError(t, err)
}

func TestGroupUseCase_KickMember_NotAdmin(t *testing.T) {
	groupUC, _, groupMemberRepo, _, _, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	memberID := primitive.NewObjectID()
	groupID := primitive.NewObjectID()

	user := &entity.GroupMember{
		GroupID: groupID,
		UserID:  userID,
		Role:    entity.GroupRoleMember, // Not admin
	}

	groupMemberRepo.EXPECT().GetByGroupAndUser(gomock.Any(), groupID, userID).Return(user, nil)

	err := groupUC.KickMember(ctx, userID, groupID, memberID, "test")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Admin")
}

func TestGroupUseCase_KickMember_CannotKickCreator(t *testing.T) {
	groupUC, groupRepo, groupMemberRepo, _, _, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	adminID := primitive.NewObjectID()
	creatorID := primitive.NewObjectID()
	groupID := primitive.NewObjectID()

	group := &entity.Group{
		ID:        groupID,
		CreatorID: creatorID,
	}

	admin := &entity.GroupMember{
		GroupID: groupID,
		UserID:  adminID,
		Role:    entity.GroupRoleAdmin,
	}

	groupMemberRepo.EXPECT().GetByGroupAndUser(gomock.Any(), groupID, adminID).Return(admin, nil)
	groupRepo.EXPECT().GetByID(gomock.Any(), groupID).Return(group, nil)

	err := groupUC.KickMember(ctx, adminID, groupID, creatorID, "test")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "creator")
}

// =====================================================
// UpdateMemberRole Tests
// =====================================================

func TestGroupUseCase_UpdateMemberRole_Success(t *testing.T) {
	groupUC, groupRepo, groupMemberRepo, _, _, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	adminID := primitive.NewObjectID()
	memberID := primitive.NewObjectID()
	creatorID := primitive.NewObjectID()
	groupID := primitive.NewObjectID()

	group := &entity.Group{
		ID:        groupID,
		CreatorID: creatorID,
	}

	admin := &entity.GroupMember{
		GroupID: groupID,
		UserID:  adminID,
		Role:    entity.GroupRoleAdmin,
	}

	member := &entity.GroupMember{
		GroupID: groupID,
		UserID:  memberID,
		Role:    entity.GroupRoleMember,
	}

	groupMemberRepo.EXPECT().GetByGroupAndUser(gomock.Any(), groupID, adminID).Return(admin, nil)
	groupRepo.EXPECT().GetByID(gomock.Any(), groupID).Return(group, nil)
	groupMemberRepo.EXPECT().GetByGroupAndUser(gomock.Any(), groupID, memberID).Return(member, nil)
	groupMemberRepo.EXPECT().UpdateRole(gomock.Any(), groupID, memberID, entity.GroupRoleModerator).Return(nil)

	err := groupUC.UpdateMemberRole(ctx, adminID, groupID, memberID, entity.GroupRoleModerator)

	assert.NoError(t, err)
}

func TestGroupUseCase_UpdateMemberRole_CannotChangeCreator(t *testing.T) {
	groupUC, groupRepo, groupMemberRepo, _, _, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	adminID := primitive.NewObjectID()
	creatorID := primitive.NewObjectID()
	groupID := primitive.NewObjectID()

	group := &entity.Group{
		ID:        groupID,
		CreatorID: creatorID,
	}

	admin := &entity.GroupMember{
		GroupID: groupID,
		UserID:  adminID,
		Role:    entity.GroupRoleAdmin,
	}

	groupMemberRepo.EXPECT().GetByGroupAndUser(gomock.Any(), groupID, adminID).Return(admin, nil)
	groupRepo.EXPECT().GetByID(gomock.Any(), groupID).Return(group, nil)

	err := groupUC.UpdateMemberRole(ctx, adminID, groupID, creatorID, entity.GroupRoleMember)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "creator")
}

// =====================================================
// BanMember Tests
// =====================================================

func TestGroupUseCase_BanMember_Success(t *testing.T) {
	groupUC, groupRepo, groupMemberRepo, _, _, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	adminID := primitive.NewObjectID()
	memberID := primitive.NewObjectID()
	creatorID := primitive.NewObjectID()
	groupID := primitive.NewObjectID()

	group := &entity.Group{
		ID:        groupID,
		CreatorID: creatorID,
	}

	admin := &entity.GroupMember{
		GroupID: groupID,
		UserID:  adminID,
		Role:    entity.GroupRoleAdmin,
	}

	groupMemberRepo.EXPECT().GetByGroupAndUser(gomock.Any(), groupID, adminID).Return(admin, nil)
	groupRepo.EXPECT().GetByID(gomock.Any(), groupID).Return(group, nil)
	groupMemberRepo.EXPECT().Ban(gomock.Any(), groupID, memberID, adminID, "Spam").Return(nil)

	err := groupUC.BanMember(ctx, adminID, groupID, memberID, "Spam")

	assert.NoError(t, err)
}

// =====================================================
// RequestJoinGroup Tests
// =====================================================

func TestGroupUseCase_RequestJoinGroup_Success(t *testing.T) {
	groupUC, groupRepo, groupMemberRepo, joinRequestRepo, _, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	groupID := primitive.NewObjectID()

	group := &entity.Group{
		ID: groupID,
		Settings: entity.GroupSettings{
			JoinApproval: entity.JoinApprovalRequest,
		},
	}

	groupRepo.EXPECT().GetByID(gomock.Any(), groupID).Return(group, nil)
	groupMemberRepo.EXPECT().IsMember(gomock.Any(), groupID, userID).Return(false, nil)
	joinRequestRepo.EXPECT().GetByGroupAndUser(gomock.Any(), groupID, userID).Return(nil, nil)
	joinRequestRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)

	err := groupUC.RequestJoinGroup(ctx, userID, groupID, "I want to join!")

	assert.NoError(t, err)
}

func TestGroupUseCase_RequestJoinGroup_AlreadyMember(t *testing.T) {
	groupUC, groupRepo, groupMemberRepo, _, _, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	userID := primitive.NewObjectID()
	groupID := primitive.NewObjectID()

	group := &entity.Group{ID: groupID}

	groupRepo.EXPECT().GetByID(gomock.Any(), groupID).Return(group, nil)
	groupMemberRepo.EXPECT().IsMember(gomock.Any(), groupID, userID).Return(true, nil)

	err := groupUC.RequestJoinGroup(ctx, userID, groupID, "test")

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "Already")
}

// =====================================================
// GetJoinRequests Tests
// =====================================================

func TestGroupUseCase_GetJoinRequests_Success(t *testing.T) {
	groupUC, _, groupMemberRepo, joinRequestRepo, userRepo, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	adminID := primitive.NewObjectID()
	groupID := primitive.NewObjectID()
	requesterID := primitive.NewObjectID()

	admin := &entity.GroupMember{
		GroupID: groupID,
		UserID:  adminID,
		Role:    entity.GroupRoleAdmin,
	}

	requests := []*entity.GroupJoinRequest{
		{
			ID:        primitive.NewObjectID(),
			GroupID:   groupID,
			UserID:    requesterID,
			Message:   "Please let me join",
			Status:    entity.JoinRequestStatusPending,
			CreatedAt: time.Now(),
		},
	}

	requester := &entity.User{
		ID:       requesterID,
		Username: "requester",
	}

	groupMemberRepo.EXPECT().GetByGroupAndUser(gomock.Any(), groupID, adminID).Return(admin, nil)
	joinRequestRepo.EXPECT().GetPendingByGroupID(gomock.Any(), groupID, 10, 0).Return(requests, nil)
	userRepo.EXPECT().GetByID(gomock.Any(), requesterID).Return(requester, nil)

	output, err := groupUC.GetJoinRequests(ctx, adminID, groupID, 10, 0)

	require.NoError(t, err)
	assert.Equal(t, 1, len(output))
	assert.Equal(t, "requester", output[0].Username)
}

// =====================================================
// ApproveJoinRequest Tests
// =====================================================

func TestGroupUseCase_ApproveJoinRequest_Success(t *testing.T) {
	groupUC, groupRepo, groupMemberRepo, joinRequestRepo, _, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	adminID := primitive.NewObjectID()
	requestID := primitive.NewObjectID()
	groupID := primitive.NewObjectID()
	userID := primitive.NewObjectID()

	request := &entity.GroupJoinRequest{
		ID:      requestID,
		GroupID: groupID,
		UserID:  userID,
		Status:  entity.JoinRequestStatusPending,
	}

	admin := &entity.GroupMember{
		GroupID: groupID,
		UserID:  adminID,
		Role:    entity.GroupRoleAdmin,
	}

	group := &entity.Group{
		ID:          groupID,
		MemberCount: 5,
		MaxMembers:  100,
	}

	joinRequestRepo.EXPECT().GetByID(gomock.Any(), requestID).Return(request, nil)
	groupMemberRepo.EXPECT().GetByGroupAndUser(gomock.Any(), groupID, adminID).Return(admin, nil)
	groupRepo.EXPECT().GetByID(gomock.Any(), groupID).Return(group, nil)
	groupMemberRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)
	joinRequestRepo.EXPECT().UpdateStatus(gomock.Any(), requestID, entity.JoinRequestStatusApproved, adminID).Return(nil)
	groupRepo.EXPECT().UpdateMemberCount(gomock.Any(), groupID, 1).Return(nil)

	err := groupUC.ApproveJoinRequest(ctx, adminID, requestID)

	assert.NoError(t, err)
}

// =====================================================
// RejectJoinRequest Tests
// =====================================================

func TestGroupUseCase_RejectJoinRequest_Success(t *testing.T) {
	groupUC, _, groupMemberRepo, joinRequestRepo, _, _, ctrl := setupGroupUseCase(t)
	defer ctrl.Finish()
	ctx := context.Background()

	adminID := primitive.NewObjectID()
	requestID := primitive.NewObjectID()
	groupID := primitive.NewObjectID()
	userID := primitive.NewObjectID()

	request := &entity.GroupJoinRequest{
		ID:      requestID,
		GroupID: groupID,
		UserID:  userID,
		Status:  entity.JoinRequestStatusPending,
	}

	admin := &entity.GroupMember{
		GroupID: groupID,
		UserID:  adminID,
		Role:    entity.GroupRoleAdmin,
	}

	joinRequestRepo.EXPECT().GetByID(gomock.Any(), requestID).Return(request, nil)
	groupMemberRepo.EXPECT().GetByGroupAndUser(gomock.Any(), groupID, adminID).Return(admin, nil)
	joinRequestRepo.EXPECT().UpdateStatus(gomock.Any(), requestID, entity.JoinRequestStatusRejected, adminID).Return(nil)

	err := groupUC.RejectJoinRequest(ctx, adminID, requestID, "Not a good fit")

	assert.NoError(t, err)
}
