package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/lingualink/backend/internal/application/usecase"
	"github.com/lingualink/backend/internal/domain/entity"
	"github.com/lingualink/backend/internal/infrastructure/http/gin/middleware"
	apperrors "github.com/lingualink/backend/internal/pkg/errors"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ==================== Group CRUD Handlers ====================

func GetUserGroupsHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		limit := 20
		offset := 0
		if l, err := strconv.Atoi(c.Query("limit")); err == nil && l > 0 && l <= 100 {
			limit = l
		}
		if o, err := strconv.Atoi(c.Query("offset")); err == nil && o >= 0 {
			offset = o
		}

		groups, err := svc.GroupUC.GetUserGroups(c.Request.Context(), userID, limit, offset)
		if err != nil {
			handleGroupError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{"groups": groups})
	}
}

func DiscoverGroupsHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		langCode := c.Query("language")
		limit := 20
		offset := 0
		if l, err := strconv.Atoi(c.Query("limit")); err == nil && l > 0 && l <= 100 {
			limit = l
		}
		if o, err := strconv.Atoi(c.Query("offset")); err == nil && o >= 0 {
			offset = o
		}

		groups, err := svc.GroupUC.DiscoverGroups(c.Request.Context(), userID, langCode, limit, offset)
		if err != nil {
			handleGroupError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{"groups": groups})
	}
}

func CreateGroupHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		var input usecase.CreateGroupInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
			return
		}

		group, err := svc.GroupUC.CreateGroup(c.Request.Context(), userID, input)
		if err != nil {
			handleGroupError(c, err)
			return
		}

		c.JSON(http.StatusCreated, gin.H{"group": group})
	}
}

func GetGroupHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		groupID, err := primitive.ObjectIDFromHex(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid group ID"})
			return
		}

		group, err := svc.GroupUC.GetGroup(c.Request.Context(), userID, groupID)
		if err != nil {
			handleGroupError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{"group": group})
	}
}

func UpdateGroupHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		groupID, err := primitive.ObjectIDFromHex(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid group ID"})
			return
		}

		var input usecase.UpdateGroupInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
			return
		}

		group, err := svc.GroupUC.UpdateGroup(c.Request.Context(), userID, groupID, input)
		if err != nil {
			handleGroupError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{"group": group})
	}
}

func DeleteGroupHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		groupID, err := primitive.ObjectIDFromHex(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid group ID"})
			return
		}

		if err := svc.GroupUC.DeleteGroup(c.Request.Context(), userID, groupID); err != nil {
			handleGroupError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Group deleted successfully"})
	}
}

// ==================== Membership Handlers ====================

// JoinGroupByCodeHandler allows joining a group using only the invite code
func JoinGroupByCodeHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		var body struct {
			InviteCode string `json:"invite_code" binding:"required"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invite code is required"})
			return
		}

		// Look up group by invite code
		group, err := svc.Repos.Groups.GetByInviteCode(c.Request.Context(), body.InviteCode)
		if err != nil || group == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Invalid invite code"})
			return
		}

		// Join the group
		if err := svc.GroupUC.JoinGroup(c.Request.Context(), userID, group.ID, &body.InviteCode); err != nil {
			handleGroupError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message":  "Joined group successfully",
			"group_id": group.ID.Hex(),
			"name":     group.Name,
		})
	}
}

func JoinGroupHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		groupID, err := primitive.ObjectIDFromHex(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid group ID"})
			return
		}

		var body struct {
			InviteCode *string `json:"invite_code"`
		}
		c.ShouldBindJSON(&body) // Optional body

		if err := svc.GroupUC.JoinGroup(c.Request.Context(), userID, groupID, body.InviteCode); err != nil {
			handleGroupError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Joined group successfully"})
	}
}

func LeaveGroupHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		groupID, err := primitive.ObjectIDFromHex(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid group ID"})
			return
		}

		if err := svc.GroupUC.LeaveGroup(c.Request.Context(), userID, groupID); err != nil {
			handleGroupError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Left group successfully"})
	}
}

func GetGroupMembersHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		groupID, err := primitive.ObjectIDFromHex(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid group ID"})
			return
		}

		limit := 50
		offset := 0
		if l, err := strconv.Atoi(c.Query("limit")); err == nil && l > 0 && l <= 100 {
			limit = l
		}
		if o, err := strconv.Atoi(c.Query("offset")); err == nil && o >= 0 {
			offset = o
		}

		members, err := svc.GroupUC.GetGroupMembers(c.Request.Context(), userID, groupID, limit, offset)
		if err != nil {
			handleGroupError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{"members": members})
	}
}

func AddGroupMemberHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		// This would typically be for inviting members - stub for now
		c.JSON(http.StatusNotImplemented, gin.H{"error": "Invite functionality not yet implemented"})
	}
}

func RemoveGroupMemberHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		groupID, err := primitive.ObjectIDFromHex(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid group ID"})
			return
		}

		memberID, err := primitive.ObjectIDFromHex(c.Param("user_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
			return
		}

		var body struct {
			Reason string `json:"reason"`
		}
		c.ShouldBindJSON(&body)

		if err := svc.GroupUC.KickMember(c.Request.Context(), userID, groupID, memberID, body.Reason); err != nil {
			handleGroupError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Member removed successfully"})
	}
}

func UpdateMemberRoleHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		groupID, err := primitive.ObjectIDFromHex(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid group ID"})
			return
		}

		memberID, err := primitive.ObjectIDFromHex(c.Param("user_id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
			return
		}

		var body struct {
			Role string `json:"role" binding:"required"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
			return
		}

		role := entity.GroupRole(body.Role)
		if err := svc.GroupUC.UpdateMemberRole(c.Request.Context(), userID, groupID, memberID, role); err != nil {
			handleGroupError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Role updated successfully"})
	}
}

// Poll handlers
func CreatePollHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusCreated, gin.H{"message": "Poll created - TODO"})
	}
}

func VotePollHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Vote recorded - TODO"})
	}
}

func ClosePollHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Poll closed - TODO"})
	}
}

// Event handlers
func CreateEventHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusCreated, gin.H{"message": "Event created - TODO"})
	}
}

func RSVPEventHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "RSVP recorded - TODO"})
	}
}

// Notification handlers
func GetNotificationsHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"notifications": []interface{}{}})
	}
}

func GetUnreadCountHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"count": 0})
	}
}

func MarkNotificationReadHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Notification marked read - TODO"})
	}
}

func MarkAllNotificationsReadHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "All notifications marked read - TODO"})
	}
}

func DeleteNotificationHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Notification deleted - TODO"})
	}
}

// Device handlers
func RegisterDeviceHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusCreated, gin.H{"message": "Device registered - TODO"})
	}
}

func UnregisterDeviceHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Device unregistered - TODO"})
	}
}

// ==================== Helper Functions ====================

func handleGroupError(c *gin.Context, err error) {
	if appErr, ok := err.(*apperrors.AppError); ok {
		c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
		return
	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
}
