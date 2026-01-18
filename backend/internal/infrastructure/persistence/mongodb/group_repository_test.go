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

// ==================== Group Repository Tests ====================

func TestGroupRepository_Create(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupRepository(db)
	ctx := context.Background()

	creatorID := primitive.NewObjectID()
	group := &entity.Group{
		Name:          "English Learners",
		Description:   "A group for English learners",
		LanguageFocus: "en",
		Category:      entity.GroupCategoryConversation,
		CreatedBy:     creatorID,
		IsPublic:      true,
		MemberCount:   1,
	}

	err := repo.Create(ctx, group)
	require.NoError(t, err)
	assert.NotEmpty(t, group.ID)
	assert.NotZero(t, group.CreatedAt)
}

func TestGroupRepository_GetByID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupRepository(db)
	ctx := context.Background()

	group := &entity.Group{
		Name:          "Test Group",
		Description:   "Test",
		LanguageFocus: "en",
		Category:      entity.GroupCategoryConversation,
		CreatedBy:     primitive.NewObjectID(),
		IsPublic:      true,
		MemberCount:   1,
	}
	require.NoError(t, repo.Create(ctx, group))

	retrieved, err := repo.GetByID(ctx, group.ID)
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, group.ID, retrieved.ID)
	assert.Equal(t, "Test Group", retrieved.Name)
}

func TestGroupRepository_GetByInviteCode(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupRepository(db)
	ctx := context.Background()

	inviteCode := "ABC123XYZ"
	group := &entity.Group{
		Name:          "Private Group",
		Description:   "Test",
		LanguageFocus: "en",
		Category:      entity.GroupCategoryConversation,
		CreatedBy:     primitive.NewObjectID(),
		IsPublic:      false,
		InviteCode:    &inviteCode,
		MemberCount:   1,
	}
	require.NoError(t, repo.Create(ctx, group))

	retrieved, err := repo.GetByInviteCode(ctx, inviteCode)
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, group.ID, retrieved.ID)
}

func TestGroupRepository_GetPublicGroups(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupRepository(db)
	ctx := context.Background()

	// Create public groups
	for i := 0; i < 3; i++ {
		group := &entity.Group{
			Name:          "Public Group " + string(rune('A'+i)),
			Description:   "Test",
			LanguageFocus: "en",
			Category:      entity.GroupCategoryConversation,
			CreatedBy:     primitive.NewObjectID(),
			IsPublic:      true,
			MemberCount:   10 + i,
		}
		require.NoError(t, repo.Create(ctx, group))
	}

	// Create private group (should not be returned)
	privateGroup := &entity.Group{
		Name:          "Private Group",
		Description:   "Test",
		LanguageFocus: "en",
		Category:      entity.GroupCategoryConversation,
		CreatedBy:     primitive.NewObjectID(),
		IsPublic:      false,
		MemberCount:   5,
	}
	require.NoError(t, repo.Create(ctx, privateGroup))

	groups, err := repo.GetPublicGroups(ctx, "", 10, 0)
	require.NoError(t, err)
	assert.Len(t, groups, 3)
}

func TestGroupRepository_GetPublicGroups_FilterByLanguage(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupRepository(db)
	ctx := context.Background()

	// Create English groups
	for i := 0; i < 2; i++ {
		group := &entity.Group{
			Name:          "English Group " + string(rune('A'+i)),
			LanguageFocus: "en",
			Category:      entity.GroupCategoryConversation,
			CreatedBy:     primitive.NewObjectID(),
			IsPublic:      true,
			MemberCount:   1,
		}
		require.NoError(t, repo.Create(ctx, group))
	}

	// Create Spanish group
	spanishGroup := &entity.Group{
		Name:          "Spanish Group",
		LanguageFocus: "es",
		Category:      entity.GroupCategoryConversation,
		CreatedBy:     primitive.NewObjectID(),
		IsPublic:      true,
		MemberCount:   1,
	}
	require.NoError(t, repo.Create(ctx, spanishGroup))

	// Filter by English
	groups, err := repo.GetPublicGroups(ctx, "en", 10, 0)
	require.NoError(t, err)
	assert.Len(t, groups, 2)
}

func TestGroupRepository_SearchGroups(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupRepository(db)
	ctx := context.Background()

	// Create groups with searchable names
	groups := []struct {
		name        string
		description string
	}{
		{"English Practice", "Daily English conversations"},
		{"Spanish Learners", "Learn Spanish together"},
		{"English Grammar", "Focus on grammar"},
	}

	for _, g := range groups {
		group := &entity.Group{
			Name:          g.name,
			Description:   g.description,
			LanguageFocus: "en",
			Category:      entity.GroupCategoryConversation,
			CreatedBy:     primitive.NewObjectID(),
			IsPublic:      true,
			MemberCount:   1,
		}
		require.NoError(t, repo.Create(ctx, group))
	}

	// Search for "English"
	results, err := repo.SearchGroups(ctx, "English", 10, 0)
	require.NoError(t, err)
	assert.Len(t, results, 2)
}

func TestGroupRepository_UpdateMemberCount(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupRepository(db)
	ctx := context.Background()

	group := &entity.Group{
		Name:          "Test Group",
		LanguageFocus: "en",
		Category:      entity.GroupCategoryConversation,
		CreatedBy:     primitive.NewObjectID(),
		IsPublic:      true,
		MemberCount:   1,
	}
	require.NoError(t, repo.Create(ctx, group))

	// Increment member count
	err := repo.UpdateMemberCount(ctx, group.ID, 5)
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, group.ID)
	require.NoError(t, err)
	assert.Equal(t, 6, retrieved.MemberCount)

	// Decrement member count
	err = repo.UpdateMemberCount(ctx, group.ID, -2)
	require.NoError(t, err)

	retrieved, err = repo.GetByID(ctx, group.ID)
	require.NoError(t, err)
	assert.Equal(t, 4, retrieved.MemberCount)
}

func TestGroupRepository_UpdateSettings(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupRepository(db)
	ctx := context.Background()

	group := &entity.Group{
		Name:          "Test Group",
		LanguageFocus: "en",
		Category:      entity.GroupCategoryConversation,
		CreatedBy:     primitive.NewObjectID(),
		IsPublic:      true,
		MemberCount:   1,
	}
	require.NoError(t, repo.Create(ctx, group))

	newSettings := entity.GroupSettings{
		AllowMemberInvites:      false,
		OnlyAdminsCanPost:       true,
		MessageApprovalRequired: true,
		AllowPolls:              false,
		AllowFileSharing:        true,
	}

	err := repo.UpdateSettings(ctx, group.ID, newSettings)
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, group.ID)
	require.NoError(t, err)
	assert.False(t, retrieved.Settings.AllowMemberInvites)
	assert.True(t, retrieved.Settings.OnlyAdminsCanPost)
	assert.True(t, retrieved.Settings.MessageApprovalRequired)
}

func TestGroupRepository_Delete(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupRepository(db)
	ctx := context.Background()

	group := &entity.Group{
		Name:          "Test Group",
		LanguageFocus: "en",
		Category:      entity.GroupCategoryConversation,
		CreatedBy:     primitive.NewObjectID(),
		IsPublic:      true,
		MemberCount:   1,
	}
	require.NoError(t, repo.Create(ctx, group))

	err := repo.Delete(ctx, group.ID)
	require.NoError(t, err)

	retrieved, err := repo.GetByID(ctx, group.ID)
	require.NoError(t, err)
	assert.Nil(t, retrieved)
}

// ==================== Group Member Repository Tests ====================

func TestGroupMemberRepository_Create(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupMemberRepository(db)
	ctx := context.Background()

	member := &entity.GroupMember{
		GroupID:  primitive.NewObjectID(),
		UserID:   primitive.NewObjectID(),
		Role:     entity.GroupRoleMember,
		JoinedAt: time.Now(),
	}

	err := repo.Create(ctx, member)
	require.NoError(t, err)
	assert.NotEmpty(t, member.ID)
}

func TestGroupMemberRepository_GetByGroupAndUser(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupMemberRepository(db)
	ctx := context.Background()

	groupID := primitive.NewObjectID()
	userID := primitive.NewObjectID()

	member := &entity.GroupMember{
		GroupID:  groupID,
		UserID:   userID,
		Role:     entity.GroupRoleMember,
		JoinedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, member))

	retrieved, err := repo.GetByGroupAndUser(ctx, groupID, userID)
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, member.ID, retrieved.ID)
}

func TestGroupMemberRepository_GetByGroupID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupMemberRepository(db)
	ctx := context.Background()

	groupID := primitive.NewObjectID()

	// Create active members
	for i := 0; i < 3; i++ {
		member := &entity.GroupMember{
			GroupID:  groupID,
			UserID:   primitive.NewObjectID(),
			Role:     entity.GroupRoleMember,
			JoinedAt: time.Now(),
		}
		require.NoError(t, repo.Create(ctx, member))
	}

	// Create banned member (should not be returned)
	bannedMember := &entity.GroupMember{
		GroupID:  groupID,
		UserID:   primitive.NewObjectID(),
		Role:     entity.GroupRoleMember,
		IsBanned: true,
		JoinedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, bannedMember))

	members, err := repo.GetByGroupID(ctx, groupID, 10, 0)
	require.NoError(t, err)
	assert.Len(t, members, 3)
}

func TestGroupMemberRepository_IsMember(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupMemberRepository(db)
	ctx := context.Background()

	groupID := primitive.NewObjectID()
	userID := primitive.NewObjectID()

	// Initially not a member
	isMember, err := repo.IsMember(ctx, groupID, userID)
	require.NoError(t, err)
	assert.False(t, isMember)

	// Add as member
	member := &entity.GroupMember{
		GroupID:  groupID,
		UserID:   userID,
		Role:     entity.GroupRoleMember,
		JoinedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, member))

	// Now is a member
	isMember, err = repo.IsMember(ctx, groupID, userID)
	require.NoError(t, err)
	assert.True(t, isMember)
}

func TestGroupMemberRepository_UpdateRole(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupMemberRepository(db)
	ctx := context.Background()

	groupID := primitive.NewObjectID()
	userID := primitive.NewObjectID()

	member := &entity.GroupMember{
		GroupID:  groupID,
		UserID:   userID,
		Role:     entity.GroupRoleMember,
		JoinedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, member))

	// Promote to moderator
	err := repo.UpdateRole(ctx, groupID, userID, entity.GroupRoleModerator)
	require.NoError(t, err)

	retrieved, err := repo.GetByGroupAndUser(ctx, groupID, userID)
	require.NoError(t, err)
	assert.Equal(t, entity.GroupRoleModerator, retrieved.Role)
}

func TestGroupMemberRepository_GetAdminsByGroupID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupMemberRepository(db)
	ctx := context.Background()

	groupID := primitive.NewObjectID()

	// Create creator
	creator := &entity.GroupMember{
		GroupID:  groupID,
		UserID:   primitive.NewObjectID(),
		Role:     entity.GroupRoleCreator,
		JoinedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, creator))

	// Create admin
	admin := &entity.GroupMember{
		GroupID:  groupID,
		UserID:   primitive.NewObjectID(),
		Role:     entity.GroupRoleAdmin,
		JoinedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, admin))

	// Create regular members
	for i := 0; i < 3; i++ {
		member := &entity.GroupMember{
			GroupID:  groupID,
			UserID:   primitive.NewObjectID(),
			Role:     entity.GroupRoleMember,
			JoinedAt: time.Now(),
		}
		require.NoError(t, repo.Create(ctx, member))
	}

	admins, err := repo.GetAdminsByGroupID(ctx, groupID)
	require.NoError(t, err)
	assert.Len(t, admins, 2) // Creator + Admin
}

func TestGroupMemberRepository_AddStrike(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupMemberRepository(db)
	ctx := context.Background()

	groupID := primitive.NewObjectID()
	userID := primitive.NewObjectID()

	member := &entity.GroupMember{
		GroupID:  groupID,
		UserID:   userID,
		Role:     entity.GroupRoleMember,
		Strikes:  0,
		JoinedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, member))

	// Add strikes
	require.NoError(t, repo.AddStrike(ctx, groupID, userID))
	require.NoError(t, repo.AddStrike(ctx, groupID, userID))
	require.NoError(t, repo.AddStrike(ctx, groupID, userID))

	retrieved, err := repo.GetByGroupAndUser(ctx, groupID, userID)
	require.NoError(t, err)
	assert.Equal(t, 3, retrieved.Strikes)
}

func TestGroupMemberRepository_Ban(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupMemberRepository(db)
	ctx := context.Background()

	groupID := primitive.NewObjectID()
	userID := primitive.NewObjectID()
	adminID := primitive.NewObjectID()

	member := &entity.GroupMember{
		GroupID:  groupID,
		UserID:   userID,
		Role:     entity.GroupRoleMember,
		JoinedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, member))

	// Ban member
	err := repo.Ban(ctx, groupID, userID, adminID, "Spam")
	require.NoError(t, err)

	retrieved, err := repo.GetByGroupAndUser(ctx, groupID, userID)
	require.NoError(t, err)
	assert.True(t, retrieved.IsBanned)
	assert.Equal(t, "Spam", retrieved.BanReason)
	assert.Equal(t, adminID, *retrieved.BannedBy)
	assert.NotNil(t, retrieved.BannedAt)
}

func TestGroupMemberRepository_Unban(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupMemberRepository(db)
	ctx := context.Background()

	groupID := primitive.NewObjectID()
	userID := primitive.NewObjectID()
	adminID := primitive.NewObjectID()

	member := &entity.GroupMember{
		GroupID:  groupID,
		UserID:   userID,
		Role:     entity.GroupRoleMember,
		JoinedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, member))

	// Ban then unban
	require.NoError(t, repo.Ban(ctx, groupID, userID, adminID, "Spam"))
	require.NoError(t, repo.Unban(ctx, groupID, userID))

	retrieved, err := repo.GetByGroupAndUser(ctx, groupID, userID)
	require.NoError(t, err)
	assert.False(t, retrieved.IsBanned)
	assert.Empty(t, retrieved.BanReason)
}

func TestGroupMemberRepository_BannedMember_NotInList(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupMemberRepository(db)
	ctx := context.Background()

	groupID := primitive.NewObjectID()
	userID := primitive.NewObjectID()
	adminID := primitive.NewObjectID()

	member := &entity.GroupMember{
		GroupID:  groupID,
		UserID:   userID,
		Role:     entity.GroupRoleMember,
		JoinedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, member))

	// Ban member
	require.NoError(t, repo.Ban(ctx, groupID, userID, adminID, "Spam"))

	// Banned member should not appear in group member list
	members, err := repo.GetByGroupID(ctx, groupID, 10, 0)
	require.NoError(t, err)
	assert.Len(t, members, 0)

	// But should still be retrievable directly
	retrieved, err := repo.GetByGroupAndUser(ctx, groupID, userID)
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.True(t, retrieved.IsBanned)
}

func TestGroupMemberRepository_CountByGroupID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupMemberRepository(db)
	ctx := context.Background()

	groupID := primitive.NewObjectID()

	// Create 5 active members
	for i := 0; i < 5; i++ {
		member := &entity.GroupMember{
			GroupID:  groupID,
			UserID:   primitive.NewObjectID(),
			Role:     entity.GroupRoleMember,
			JoinedAt: time.Now(),
		}
		require.NoError(t, repo.Create(ctx, member))
	}

	// Create 2 banned members (should not count)
	for i := 0; i < 2; i++ {
		member := &entity.GroupMember{
			GroupID:  groupID,
			UserID:   primitive.NewObjectID(),
			Role:     entity.GroupRoleMember,
			IsBanned: true,
			JoinedAt: time.Now(),
		}
		require.NoError(t, repo.Create(ctx, member))
	}

	count, err := repo.CountByGroupID(ctx, groupID)
	require.NoError(t, err)
	assert.Equal(t, int64(5), count)
}

func TestGroupMemberRepository_Delete(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupMemberRepository(db)
	ctx := context.Background()

	groupID := primitive.NewObjectID()
	userID := primitive.NewObjectID()

	member := &entity.GroupMember{
		GroupID:  groupID,
		UserID:   userID,
		Role:     entity.GroupRoleMember,
		JoinedAt: time.Now(),
	}
	require.NoError(t, repo.Create(ctx, member))

	err := repo.Delete(ctx, groupID, userID)
	require.NoError(t, err)

	retrieved, err := repo.GetByGroupAndUser(ctx, groupID, userID)
	require.NoError(t, err)
	assert.Nil(t, retrieved)
}

func TestGroupMemberRepository_DeleteByGroupID(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupMemberRepository(db)
	ctx := context.Background()

	groupID := primitive.NewObjectID()

	// Create multiple members
	for i := 0; i < 5; i++ {
		member := &entity.GroupMember{
			GroupID:  groupID,
			UserID:   primitive.NewObjectID(),
			Role:     entity.GroupRoleMember,
			JoinedAt: time.Now(),
		}
		require.NoError(t, repo.Create(ctx, member))
	}

	// Delete all members
	err := repo.DeleteByGroupID(ctx, groupID)
	require.NoError(t, err)

	members, err := repo.GetByGroupID(ctx, groupID, 10, 0)
	require.NoError(t, err)
	assert.Len(t, members, 0)
}

// ==================== Complex Scenarios ====================

func TestGroup_MemberJoinLeaveFlow(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	groupRepo := NewGroupRepository(db)
	memberRepo := NewGroupMemberRepository(db)
	ctx := context.Background()

	// Create group
	group := &entity.Group{
		Name:          "Test Group",
		LanguageFocus: "en",
		Category:      entity.GroupCategoryConversation,
		CreatedBy:     primitive.NewObjectID(),
		IsPublic:      true,
		MemberCount:   1,
	}
	require.NoError(t, groupRepo.Create(ctx, group))

	userID := primitive.NewObjectID()

	// User joins
	member := &entity.GroupMember{
		GroupID:  group.ID,
		UserID:   userID,
		Role:     entity.GroupRoleMember,
		JoinedAt: time.Now(),
	}
	require.NoError(t, memberRepo.Create(ctx, member))
	require.NoError(t, groupRepo.UpdateMemberCount(ctx, group.ID, 1))

	// Verify membership
	isMember, err := memberRepo.IsMember(ctx, group.ID, userID)
	require.NoError(t, err)
	assert.True(t, isMember)

	// User leaves
	require.NoError(t, memberRepo.Delete(ctx, group.ID, userID))
	require.NoError(t, groupRepo.UpdateMemberCount(ctx, group.ID, -1))

	// Verify no longer member
	isMember, err = memberRepo.IsMember(ctx, group.ID, userID)
	require.NoError(t, err)
	assert.False(t, isMember)
}

func TestGroup_StrikeSystemLeadingToBan(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	memberRepo := NewGroupMemberRepository(db)
	ctx := context.Background()

	groupID := primitive.NewObjectID()
	userID := primitive.NewObjectID()
	adminID := primitive.NewObjectID()

	member := &entity.GroupMember{
		GroupID:  groupID,
		UserID:   userID,
		Role:     entity.GroupRoleMember,
		JoinedAt: time.Now(),
	}
	require.NoError(t, memberRepo.Create(ctx, member))

	// Accumulate strikes (e.g., 3 strikes = ban)
	for i := 0; i < 3; i++ {
		require.NoError(t, memberRepo.AddStrike(ctx, groupID, userID))
	}

	retrieved, err := memberRepo.GetByGroupAndUser(ctx, groupID, userID)
	require.NoError(t, err)
	assert.Equal(t, 3, retrieved.Strikes)

	// Ban after 3 strikes
	require.NoError(t, memberRepo.Ban(ctx, groupID, userID, adminID, "3 strikes"))

	// Verify banned
	retrieved, err = memberRepo.GetByGroupAndUser(ctx, groupID, userID)
	require.NoError(t, err)
	assert.True(t, retrieved.IsBanned)
	assert.Equal(t, 3, retrieved.Strikes) // Strikes should remain
}

func TestGroup_PrivacySettings(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	repo := NewGroupRepository(db)
	ctx := context.Background()

	// Create private group
	inviteCode := "SECRET123"
	privateGroup := &entity.Group{
		Name:          "Private Group",
		LanguageFocus: "en",
		Category:      entity.GroupCategoryConversation,
		CreatedBy:     primitive.NewObjectID(),
		IsPublic:      false,
		InviteCode:    &inviteCode,
		MemberCount:   1,
	}
	require.NoError(t, repo.Create(ctx, privateGroup))

	// Should not appear in public group listings
	publicGroups, err := repo.GetPublicGroups(ctx, "", 10, 0)
	require.NoError(t, err)

	// Ensure private group is not in the list
	for _, g := range publicGroups {
		assert.NotEqual(t, privateGroup.ID, g.ID)
	}

	// But should be accessible via invite code
	retrieved, err := repo.GetByInviteCode(ctx, "SECRET123")
	require.NoError(t, err)
	require.NotNil(t, retrieved)
	assert.Equal(t, privateGroup.ID, retrieved.ID)
}

func TestGroup_RoleHierarchy(t *testing.T) {
	db, cleanup := helpers.SetupTestMongoDatabase(t)
	defer cleanup()

	memberRepo := NewGroupMemberRepository(db)
	ctx := context.Background()

	groupID := primitive.NewObjectID()

	// Create members with different roles
	creator := &entity.GroupMember{
		GroupID:  groupID,
		UserID:   primitive.NewObjectID(),
		Role:     entity.GroupRoleCreator,
		JoinedAt: time.Now(),
	}
	require.NoError(t, memberRepo.Create(ctx, creator))

	admin := &entity.GroupMember{
		GroupID:  groupID,
		UserID:   primitive.NewObjectID(),
		Role:     entity.GroupRoleAdmin,
		JoinedAt: time.Now(),
	}
	require.NoError(t, memberRepo.Create(ctx, admin))

	moderator := &entity.GroupMember{
		GroupID:  groupID,
		UserID:   primitive.NewObjectID(),
		Role:     entity.GroupRoleModerator,
		JoinedAt: time.Now(),
	}
	require.NoError(t, memberRepo.Create(ctx, moderator))

	member := &entity.GroupMember{
		GroupID:  groupID,
		UserID:   primitive.NewObjectID(),
		Role:     entity.GroupRoleMember,
		JoinedAt: time.Now(),
	}
	require.NoError(t, memberRepo.Create(ctx, member))

	// Get admins (creator + admin only)
	admins, err := memberRepo.GetAdminsByGroupID(ctx, groupID)
	require.NoError(t, err)
	assert.Len(t, admins, 2)

	// Get moderators (creator + admin + moderator)
	moderators, err := memberRepo.GetModeratorsByGroupID(ctx, groupID)
	require.NoError(t, err)
	assert.Len(t, moderators, 3)

	// Get all members (4 total)
	allMembers, err := memberRepo.GetByGroupID(ctx, groupID, 10, 0)
	require.NoError(t, err)
	assert.Len(t, allMembers, 4)
}
