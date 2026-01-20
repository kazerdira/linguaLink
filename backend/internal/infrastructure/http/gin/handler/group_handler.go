package handler

import (
	"net/http"
	"strconv"
	"strings"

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

// SearchGroupsHandler searches groups by name, handle, or description
func SearchGroupsHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		_, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		query := c.Query("q")
		if query == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Search query is required"})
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

		// Check if searching by handle (starts with @)
		if strings.HasPrefix(query, "@") {
			handle := strings.TrimPrefix(query, "@")
			group, err := svc.Repos.Groups.GetByHandle(c.Request.Context(), strings.ToLower(handle))
			if err != nil || group == nil {
				c.JSON(http.StatusOK, gin.H{"groups": []interface{}{}})
				return
			}
			// Only return public groups or groups user is member of
			if group.IsPublic {
				c.JSON(http.StatusOK, gin.H{"groups": []interface{}{group}})
				return
			}
			c.JSON(http.StatusOK, gin.H{"groups": []interface{}{}})
			return
		}

		// Search by name/description
		groups, err := svc.Repos.Groups.SearchGroups(c.Request.Context(), query, limit, offset)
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

		var input usecase.CreatePollInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		poll, err := svc.GroupUC.CreatePoll(c.Request.Context(), userID, groupID, input)
		if err != nil {
			handleGroupError(c, err)
			return
		}

		c.JSON(http.StatusCreated, gin.H{"poll": poll})
	}
}

func GetPollsHandler(svc *Services) gin.HandlerFunc {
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

		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
		offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

		polls, err := svc.GroupUC.GetPolls(c.Request.Context(), userID, groupID, limit, offset)
		if err != nil {
			handleGroupError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{"polls": polls})
	}
}

func GetPollHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		pollID, err := primitive.ObjectIDFromHex(c.Param("pollId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid poll ID"})
			return
		}

		poll, err := svc.GroupUC.GetPoll(c.Request.Context(), userID, pollID)
		if err != nil {
			handleGroupError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{"poll": poll})
	}
}

func VotePollHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		pollID, err := primitive.ObjectIDFromHex(c.Param("pollId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid poll ID"})
			return
		}

		var body struct {
			OptionIndices []int `json:"option_indices" binding:"required"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Option indices required"})
			return
		}

		if err := svc.GroupUC.VotePoll(c.Request.Context(), userID, pollID, body.OptionIndices); err != nil {
			handleGroupError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Vote recorded"})
	}
}

func ClosePollHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		pollID, err := primitive.ObjectIDFromHex(c.Param("pollId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid poll ID"})
			return
		}

		if err := svc.GroupUC.ClosePoll(c.Request.Context(), userID, pollID); err != nil {
			handleGroupError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Poll closed"})
	}
}

// Event handlers
func CreateEventHandler(svc *Services) gin.HandlerFunc {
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

		var input usecase.CreateEventInput
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		event, err := svc.GroupUC.CreateEvent(c.Request.Context(), userID, groupID, input)
		if err != nil {
			handleGroupError(c, err)
			return
		}

		c.JSON(http.StatusCreated, gin.H{"event": event})
	}
}

func GetEventsHandler(svc *Services) gin.HandlerFunc {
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

		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
		offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

		events, err := svc.GroupUC.GetEvents(c.Request.Context(), userID, groupID, limit, offset)
		if err != nil {
			handleGroupError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{"events": events})
	}
}

func GetEventHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		eventID, err := primitive.ObjectIDFromHex(c.Param("eventId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
			return
		}

		event, err := svc.GroupUC.GetEvent(c.Request.Context(), userID, eventID)
		if err != nil {
			handleGroupError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{"event": event})
	}
}

func RSVPEventHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		eventID, err := primitive.ObjectIDFromHex(c.Param("eventId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
			return
		}

		var body struct {
			Status string `json:"status" binding:"required,oneof=going maybe not_going"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Status must be going, maybe, or not_going"})
			return
		}

		if err := svc.GroupUC.RSVPEvent(c.Request.Context(), userID, eventID, entity.RSVPStatus(body.Status)); err != nil {
			handleGroupError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "RSVP recorded"})
	}
}

func DeleteEventHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		eventID, err := primitive.ObjectIDFromHex(c.Param("eventId"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
			return
		}

		if err := svc.GroupUC.DeleteEvent(c.Request.Context(), userID, eventID); err != nil {
			handleGroupError(c, err)
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Event deleted"})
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
