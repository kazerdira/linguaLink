package entity

import (
	"crypto/rand"
	"math/big"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// GroupCategory represents the category of a group
type GroupCategory string

const (
	GroupCategoryConversation     GroupCategory = "conversation_practice"
	GroupCategoryStudyGroup       GroupCategory = "study_group"
	GroupCategoryCulturalExchange GroupCategory = "cultural_exchange"
	GroupCategoryLanguageLearning GroupCategory = "language_learning"
	GroupCategoryTeaching         GroupCategory = "teaching"
	GroupCategoryCasual           GroupCategory = "casual"
)

// LanguageLevel represents proficiency level
type LanguageLevel string

const (
	LanguageLevelA1 LanguageLevel = "A1"
	LanguageLevelA2 LanguageLevel = "A2"
	LanguageLevelB1 LanguageLevel = "B1"
	LanguageLevelB2 LanguageLevel = "B2"
	LanguageLevelC1 LanguageLevel = "C1"
	LanguageLevelC2 LanguageLevel = "C2"
)

// JoinApproval represents how users can join a group
type JoinApproval string

const (
	JoinApprovalOpen       JoinApproval = "open"        // Anyone can join
	JoinApprovalRequest    JoinApproval = "request"     // Request needed
	JoinApprovalInviteOnly JoinApproval = "invite_only" // Invite code required
)

// Group represents a group chat
type Group struct {
	ID                primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name              string             `bson:"name" json:"name"`
	Handle            string             `bson:"handle" json:"handle"` // Unique identifier like @mySpanishGrammar (immutable after creation)
	Description       string             `bson:"description" json:"description"`
	AvatarURL         string             `bson:"avatar_url" json:"avatar_url"`
	ProfilePictureURL string             `bson:"profile_picture_url" json:"profile_picture_url"` // Alias for AvatarURL
	LanguageCode      string             `bson:"language_code" json:"language_code"`             // ISO code
	LanguageFocus     string             `bson:"language_focus" json:"language_focus"`           // Alias for LanguageCode
	ProficiencyFrom   LanguageLevel      `bson:"proficiency_from" json:"proficiency_from"`
	ProficiencyTo     LanguageLevel      `bson:"proficiency_to" json:"proficiency_to"`
	Category          GroupCategory      `bson:"category" json:"category"`
	CreatorID         primitive.ObjectID `bson:"creator_id" json:"creator_id"`
	CreatedBy         primitive.ObjectID `bson:"created_by" json:"created_by"` // Alias for CreatorID
	MemberCount       int                `bson:"member_count" json:"member_count"`
	MaxMembers        int                `bson:"max_members" json:"max_members"`
	IsPublic          bool               `bson:"is_public" json:"is_public"`
	Tags              []string           `bson:"tags" json:"tags"`
	Settings          GroupSettings      `bson:"settings" json:"settings"`
	ChatID            primitive.ObjectID `bson:"chat_id,omitempty" json:"chat_id,omitempty"`
	InviteCode        *string            `bson:"invite_code,omitempty" json:"invite_code,omitempty"`
	InviteCodeExpires *time.Time         `bson:"invite_code_expires,omitempty" json:"invite_code_expires,omitempty"`
	CreatedAt         time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt         time.Time          `bson:"updated_at" json:"updated_at"`
}

// GroupSettings contains configurable settings for a group
type GroupSettings struct {
	JoinApproval            JoinApproval `bson:"join_approval" json:"join_approval"`
	AllowMemberInvites      bool         `bson:"allow_member_invites" json:"allow_member_invites"`
	AllowMemberPosts        bool         `bson:"allow_member_posts" json:"allow_member_posts"`
	OnlyAdminsCanPost       bool         `bson:"only_admins_can_post" json:"only_admins_can_post"`
	RequirePostApproval     bool         `bson:"require_post_approval" json:"require_post_approval"`
	MessageApprovalRequired bool         `bson:"message_approval_required" json:"message_approval_required"`
	AllowPolls              bool         `bson:"allow_polls" json:"allow_polls"`
	AllowEvents             bool         `bson:"allow_events" json:"allow_events"`
	AllowFileSharing        bool         `bson:"allow_file_sharing" json:"allow_file_sharing"`
}

// GroupMember represents a member of a group
type GroupMember struct {
	ID                     primitive.ObjectID  `bson:"_id,omitempty" json:"id"`
	GroupID                primitive.ObjectID  `bson:"group_id" json:"group_id"`
	UserID                 primitive.ObjectID  `bson:"user_id" json:"user_id"`
	Role                   GroupRole           `bson:"role" json:"role"`
	JoinedAt               time.Time           `bson:"joined_at" json:"joined_at"`
	LastReadMessageID      *primitive.ObjectID `bson:"last_read_message_id,omitempty" json:"last_read_message_id,omitempty"`
	NotificationPreference NotificationPref    `bson:"notification_preference" json:"notification_preference"`
	NotifPref              NotificationPref    `bson:"notif_pref" json:"notif_pref"` // Alias
	Nickname               string              `bson:"nickname" json:"nickname"`
	Strikes                int                 `bson:"strikes" json:"strikes"`
	IsBanned               bool                `bson:"is_banned" json:"is_banned"`
	BannedAt               *time.Time          `bson:"banned_at,omitempty" json:"banned_at,omitempty"`
	BannedBy               *primitive.ObjectID `bson:"banned_by,omitempty" json:"banned_by,omitempty"`
	BanReason              string              `bson:"ban_reason,omitempty" json:"ban_reason,omitempty"`
}

// GroupRole represents a member's role in a group
type GroupRole string

const (
	GroupRoleCreator   GroupRole = "creator"
	GroupRoleAdmin     GroupRole = "admin"
	GroupRoleModerator GroupRole = "moderator"
	GroupRoleMember    GroupRole = "member"
)

// GroupJoinRequest represents a request to join a public group
type GroupJoinRequest struct {
	ID         primitive.ObjectID  `bson:"_id,omitempty" json:"id"`
	GroupID    primitive.ObjectID  `bson:"group_id" json:"group_id"`
	UserID     primitive.ObjectID  `bson:"user_id" json:"user_id"`
	Message    string              `bson:"message" json:"message"`
	Status     JoinRequestStatus   `bson:"status" json:"status"`
	ReviewedBy *primitive.ObjectID `bson:"reviewed_by,omitempty" json:"reviewed_by,omitempty"`
	CreatedAt  time.Time           `bson:"created_at" json:"created_at"`
	ReviewedAt *time.Time          `bson:"reviewed_at,omitempty" json:"reviewed_at,omitempty"`
}

// JoinRequestStatus represents the status of a join request
type JoinRequestStatus string

const (
	JoinRequestStatusPending  JoinRequestStatus = "pending"
	JoinRequestStatusApproved JoinRequestStatus = "approved"
	JoinRequestStatusRejected JoinRequestStatus = "rejected"
)

// GroupPoll represents a poll in a group
type GroupPoll struct {
	ID                   primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	GroupID              primitive.ObjectID `bson:"group_id" json:"group_id"`
	CreatedBy            primitive.ObjectID `bson:"created_by" json:"created_by"`
	Question             string             `bson:"question" json:"question"`
	Options              []PollOption       `bson:"options" json:"options"`
	AllowMultipleAnswers bool               `bson:"allow_multiple_answers" json:"allow_multiple_answers"`
	IsAnonymous          bool               `bson:"is_anonymous" json:"is_anonymous"`
	Status               PollStatus         `bson:"status" json:"status"`
	ClosesAt             *time.Time         `bson:"closes_at,omitempty" json:"closes_at,omitempty"`
	CreatedAt            time.Time          `bson:"created_at" json:"created_at"`
}

// PollOption represents an option in a poll
type PollOption struct {
	Index int    `bson:"index" json:"index"`
	Text  string `bson:"text" json:"text"`
	Votes int    `bson:"votes" json:"votes"`
}

// PollStatus represents the status of a poll
type PollStatus string

const (
	PollStatusActive PollStatus = "active"
	PollStatusClosed PollStatus = "closed"
)

// PollVote represents a vote on a poll
type PollVote struct {
	ID            primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	PollID        primitive.ObjectID `bson:"poll_id" json:"poll_id"`
	UserID        primitive.ObjectID `bson:"user_id" json:"user_id"`
	OptionIndices []int              `bson:"option_indices" json:"option_indices"`
	VotedAt       time.Time          `bson:"voted_at" json:"voted_at"`
}

// GroupEvent represents a scheduled event in a group
type GroupEvent struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	GroupID         primitive.ObjectID `bson:"group_id" json:"group_id"`
	Title           string             `bson:"title" json:"title"`
	Description     string             `bson:"description" json:"description"`
	ScheduledTime   time.Time          `bson:"scheduled_time" json:"scheduled_time"`
	Duration        int                `bson:"duration" json:"duration"` // minutes
	EventType       EventType          `bson:"event_type" json:"event_type"`
	MaxParticipants *int               `bson:"max_participants,omitempty" json:"max_participants,omitempty"`
	CreatedBy       primitive.ObjectID `bson:"created_by" json:"created_by"`
	CreatedAt       time.Time          `bson:"created_at" json:"created_at"`
}

// EventType represents the type of event
type EventType string

const (
	EventTypeConversation EventType = "conversation_session"
	EventTypeLesson       EventType = "lesson"
	EventTypeStudyGroup   EventType = "study_group"
	EventTypeSocial       EventType = "social"
)

// EventRSVP represents an RSVP to an event
type EventRSVP struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	EventID     primitive.ObjectID `bson:"event_id" json:"event_id"`
	UserID      primitive.ObjectID `bson:"user_id" json:"user_id"`
	Status      RSVPStatus         `bson:"status" json:"status"`
	RespondedAt time.Time          `bson:"responded_at" json:"responded_at"`
}

// RSVPStatus represents the RSVP status
type RSVPStatus string

const (
	RSVPGoing    RSVPStatus = "going"
	RSVPMaybe    RSVPStatus = "maybe"
	RSVPNotGoing RSVPStatus = "not_going"
)

// NewGroup creates a new group
func NewGroup(name, description, langFocus string, category GroupCategory, createdBy primitive.ObjectID, isPublic bool) *Group {
	now := time.Now()
	return &Group{
		ID:            primitive.NewObjectID(),
		Name:          name,
		Description:   description,
		LanguageFocus: langFocus,
		Category:      category,
		CreatedBy:     createdBy,
		MemberCount:   1, // Creator is first member
		MaxMembers:    100,
		IsPublic:      isPublic,
		Settings: GroupSettings{
			AllowMemberInvites:      true,
			OnlyAdminsCanPost:       false,
			MessageApprovalRequired: false,
			AllowPolls:              true,
			AllowFileSharing:        true,
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// NewGroupMember creates a new group member
func NewGroupMember(groupID, userID primitive.ObjectID, role GroupRole) *GroupMember {
	return &GroupMember{
		ID:                     primitive.NewObjectID(),
		GroupID:                groupID,
		UserID:                 userID,
		Role:                   role,
		JoinedAt:               time.Now(),
		NotificationPreference: NotificationPrefAll,
		Strikes:                0,
		IsBanned:               false,
	}
}

// CanPost checks if a member can post messages
func (gm *GroupMember) CanPost(groupSettings GroupSettings) bool {
	if gm.IsBanned {
		return false
	}
	if groupSettings.OnlyAdminsCanPost {
		return gm.IsAdmin()
	}
	return true
}

// IsAdmin checks if the member is an admin or higher
func (gm *GroupMember) IsAdmin() bool {
	return gm.Role == GroupRoleCreator || gm.Role == GroupRoleAdmin
}

// IsModerator checks if the member is a moderator or higher
func (gm *GroupMember) IsModerator() bool {
	return gm.IsAdmin() || gm.Role == GroupRoleModerator
}

// CanRemoveMember checks if this member can remove another member
func (gm *GroupMember) CanRemoveMember(targetRole GroupRole) bool {
	if !gm.IsModerator() {
		return false
	}
	// Moderators can only remove regular members
	if gm.Role == GroupRoleModerator && targetRole != GroupRoleMember {
		return false
	}
	// Admins can remove moderators and members
	if gm.Role == GroupRoleAdmin && targetRole == GroupRoleCreator {
		return false
	}
	return true
}

// AddStrike adds a strike to the member
func (gm *GroupMember) AddStrike() {
	gm.Strikes++
}

// Ban bans the member from the group
func (gm *GroupMember) Ban(bannedBy primitive.ObjectID, reason string) {
	now := time.Now()
	gm.IsBanned = true
	gm.BannedAt = &now
	gm.BannedBy = &bannedBy
	gm.BanReason = reason
}

// Unban unbans the member
func (gm *GroupMember) Unban() {
	gm.IsBanned = false
	gm.BannedAt = nil
	gm.BannedBy = nil
	gm.BanReason = ""
}

// GenerateInviteCode generates a random invite code for the group
func (g *Group) GenerateInviteCode() error {
	// Charset without confusing characters (0,O,1,I removed)
	const charset = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	code := make([]byte, 6)
	for i := range code {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return err
		}
		code[i] = charset[num.Int64()]
	}
	codeStr := string(code)
	g.InviteCode = &codeStr
	return nil
}
