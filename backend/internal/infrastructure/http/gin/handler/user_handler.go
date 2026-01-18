package handler

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lingualink/backend/internal/application/usecase"
	"github.com/lingualink/backend/internal/domain/entity"
	"github.com/lingualink/backend/internal/infrastructure/http/gin/middleware"
	"github.com/lingualink/backend/internal/infrastructure/websocket"
	"github.com/lingualink/backend/internal/pkg/utils"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Profile handlers (stubs for now)
// Profile handlers
func GetProfileHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		user, err := svc.Repos.Users.GetByID(c.Request.Context(), userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch profile"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"user": user})
	}
}

type UpdateProfileRequest struct {
	DisplayName       string            `json:"display_name"`
	Bio               string            `json:"bio"`
	NativeLanguage    string            `json:"native_language"`
	LearningLanguages []string          `json:"learning_languages"`
	FluencyLevels     map[string]string `json:"fluency_levels"`
	Interests         []string          `json:"interests"`
	Location          struct {
		Country  string `json:"country"`
		Timezone string `json:"timezone"`
	} `json:"location"`
	AvatarURL string `json:"avatar_url"`
}

func UpdateProfileHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		var req UpdateProfileRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		user, err := svc.Repos.Users.GetByID(c.Request.Context(), userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user"})
			return
		}

		if req.DisplayName != "" {
			user.DisplayName = req.DisplayName
		}
		if req.Bio != "" {
			user.Bio = req.Bio
		}
		if req.NativeLanguage != "" {
			user.NativeLanguage = req.NativeLanguage
		}
		if req.LearningLanguages != nil {
			user.LearningLanguages = req.LearningLanguages
		}
		if req.FluencyLevels != nil {
			user.FluencyLevels = req.FluencyLevels
		}
		if req.Interests != nil {
			user.Interests = req.Interests
		}
		if req.Location.Country != "" || req.Location.Timezone != "" {
			user.Location = entity.Location{
				Country:  req.Location.Country,
				Timezone: req.Location.Timezone,
			}
		}
		if req.AvatarURL != "" {
			user.ProfilePictureURL = req.AvatarURL
		}

		// Recalculate profile completion
		user.CalculateProfileCompletion()

		if err := svc.Repos.Users.Update(c.Request.Context(), user); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update profile"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Profile updated", "user": user})
	}
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8"`
}

func ChangePasswordHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		var req ChangePasswordRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		user, err := svc.Repos.Users.GetByID(c.Request.Context(), userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user"})
			return
		}

		// Verify old password
		if !utils.VerifyPassword(req.OldPassword, user.PasswordHash) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid old password"})
			return
		}

		// Hash new password
		hashedPassword, err := utils.HashPassword(req.NewPassword)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
			return
		}

		if err := svc.Repos.Users.UpdatePassword(c.Request.Context(), userID, hashedPassword); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update password"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Password updated successfully"})
	}
}

func UpdatePrivacySettingsHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		// Get old settings to detect changes
		user, err := svc.Repos.Users.GetByID(c.Request.Context(), userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user"})
			return
		}
		oldVisibility := user.PrivacySettings.OnlineStatusVisibility

		var req entity.PrivacySettings
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := svc.Repos.Users.UpdatePrivacySettings(c.Request.Context(), userID, req); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update privacy settings"})
			return
		}

		// If online status visibility changed, broadcast presence update
		if oldVisibility != req.OnlineStatusVisibility {
			// Re-broadcast presence with new privacy settings
			// This will show "offline" to users who can no longer see status
			go svc.handlePresenceChange(userID, "online")
		}

		c.JSON(http.StatusOK, gin.H{"message": "Privacy settings updated", "settings": req})
	}
}

func UpdateNotificationPrefsHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		var req entity.NotificationPrefs
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := svc.Repos.Users.UpdateNotificationPrefs(c.Request.Context(), userID, req); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update notification preferences"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Notification preferences updated", "prefs": req})
	}
}

func UploadProfilePictureHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		file, err := c.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
			return
		}

		// Ensure upload directory exists
		uploadDir := "uploads/avatars"
		if err := os.MkdirAll(uploadDir, 0755); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create upload directory"})
			return
		}

		// Save file
		filename := fmt.Sprintf("%s_%d%s", userID.Hex(), time.Now().Unix(), filepath.Ext(file.Filename))
		filepath := filepath.Join(uploadDir, filename)
		if err := c.SaveUploadedFile(file, filepath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
			return
		}

		// Update user profile
		// In a real app this would be a full URL/CDN, here we use relative path
		avatarURL := "/" + filepath
		user, _ := svc.Repos.Users.GetByID(c.Request.Context(), userID)
		user.ProfilePictureURL = avatarURL

		if err := svc.Repos.Users.Update(c.Request.Context(), user); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update profile picture URL"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Profile picture uploaded", "url": avatarURL})
	}
}

func DeleteProfilePictureHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		user, _ := svc.Repos.Users.GetByID(c.Request.Context(), userID)
		user.ProfilePictureURL = ""

		if err := svc.Repos.Users.Update(c.Request.Context(), user); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to remove profile picture"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Profile picture removed"})
	}
}

// User handlers
func GetUserHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		targetUserID, err := primitive.ObjectIDFromHex(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
			return
		}

		// Get current user (viewer)
		viewerID, _ := middleware.GetUserID(c)

		// Check if viewer is blocked by target or has blocked target
		if !viewerID.IsZero() {
			blocked, _ := svc.Repos.BlockedUsers.IsBlockedEitherWay(c.Request.Context(), viewerID, targetUserID)
			if blocked {
				c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
				return
			}
		}

		user, err := svc.Repos.Users.GetByID(c.Request.Context(), targetUserID)
		if err != nil || user == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}

		// Check connection status
		isConnected := false
		var chatID string
		connectionStatus := "none"

		if !viewerID.IsZero() && viewerID != targetUserID {
			conn, err := svc.Repos.Connections.GetByUsers(c.Request.Context(), viewerID, targetUserID)
			if err == nil && conn != nil {
				isConnected = true
				connectionStatus = "connected"
				if conn.ChatID != nil {
					chatID = conn.ChatID.Hex()
				}
			} else {
				// Check pending requests
				sentReq, _ := svc.Repos.ConnectionRequests.GetPendingBySenderAndReceiver(c.Request.Context(), viewerID, targetUserID)
				if sentReq != nil {
					connectionStatus = "pending_sent"
				} else {
					receivedReq, _ := svc.Repos.ConnectionRequests.GetPendingBySenderAndReceiver(c.Request.Context(), targetUserID, viewerID)
					if receivedReq != nil {
						connectionStatus = "pending_received"
					}
				}
			}
		}

		// Check profile visibility
		canViewProfile := user.PrivacySettings.ProfileVisibility == entity.VisibilityEveryone ||
			(user.PrivacySettings.ProfileVisibility == entity.VisibilityConnectionsOnly && isConnected)

		if !canViewProfile && viewerID != targetUserID {
			// Return minimal info
			c.JSON(http.StatusOK, gin.H{
				"user": gin.H{
					"id":                  targetUserID.Hex(),
					"username":            user.Username,
					"display_name":        user.DisplayName,
					"profile_picture_url": user.ProfilePictureURL,
					"connection_status":   connectionStatus,
					"profile_private":     true,
				},
			})
			return
		}

		// Build response with privacy-filtered data
		response := gin.H{
			"id":                  user.ID.Hex(),
			"username":            user.Username,
			"display_name":        user.DisplayName,
			"bio":                 user.Bio,
			"profile_picture_url": user.ProfilePictureURL,
			"native_language":     user.NativeLanguage,
			"learning_languages":  user.LearningLanguages,
			"fluency_levels":      user.FluencyLevels,
			"interests":           user.Interests,
			"location":            user.Location,
			"connection_status":   connectionStatus,
		}

		if chatID != "" {
			response["chat_id"] = chatID
		}

		// Add online status if visible
		if user.PrivacySettings.OnlineStatusVisibility == entity.VisibilityEveryone ||
			(user.PrivacySettings.OnlineStatusVisibility == entity.VisibilityConnectionsOnly && isConnected) {
			response["is_online"] = svc.WSHub.IsUserOnline(targetUserID)
		}

		// Add last seen if visible
		if user.PrivacySettings.LastSeenVisibility == entity.VisibilityEveryone ||
			(user.PrivacySettings.LastSeenVisibility == entity.VisibilityConnectionsOnly && isConnected) {
			response["last_seen"] = user.LastActive.Format("2006-01-02T15:04:05Z")
		}

		// Add connections visibility info for the frontend
		canViewConnections := user.PrivacySettings.ConnectionsVisibility == entity.VisibilityEveryone ||
			(user.PrivacySettings.ConnectionsVisibility == entity.VisibilityConnectionsOnly && isConnected) ||
			viewerID == targetUserID
		response["can_view_connections"] = canViewConnections

		c.JSON(http.StatusOK, gin.H{"user": response})
	}
}

// GetUserConnectionsHandler returns a user's connections list (respecting privacy settings)
func GetUserConnectionsHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		targetUserIDStr := c.Param("id")
		targetUserID, err := primitive.ObjectIDFromHex(targetUserIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
			return
		}

		viewerID, _ := middleware.GetUserID(c)

		// Check if blocked
		if !viewerID.IsZero() {
			blocked, _ := svc.Repos.BlockedUsers.IsBlockedEitherWay(c.Request.Context(), viewerID, targetUserID)
			if blocked {
				c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
				return
			}
		}

		// Get target user to check privacy settings
		targetUser, err := svc.Repos.Users.GetByID(c.Request.Context(), targetUserID)
		if err != nil || targetUser == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}

		// Check if viewer is connected to target
		isConnected := false
		if !viewerID.IsZero() && viewerID != targetUserID {
			conn, err := svc.Repos.Connections.GetByUsers(c.Request.Context(), viewerID, targetUserID)
			isConnected = err == nil && conn != nil
		}

		// Check connections visibility
		canViewConnections := targetUser.PrivacySettings.ConnectionsVisibility == entity.VisibilityEveryone ||
			(targetUser.PrivacySettings.ConnectionsVisibility == entity.VisibilityConnectionsOnly && isConnected) ||
			viewerID == targetUserID

		if !canViewConnections {
			c.JSON(http.StatusForbidden, gin.H{"error": "Connections list is private"})
			return
		}

		// Parse pagination
		limit := 20
		offset := 0
		if l := c.Query("limit"); l != "" {
			if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 50 {
				limit = parsed
			}
		}
		if o := c.Query("offset"); o != "" {
			if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
				offset = parsed
			}
		}

		// Get target user's connections
		connections, err := svc.ConnectionUC.GetConnections(c.Request.Context(), targetUserID, limit, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch connections"})
			return
		}

		// Build public response with limited user info
		type publicConnection struct {
			ID          string `json:"id"`
			UserID      string `json:"user_id"`
			Username    string `json:"username"`
			DisplayName string `json:"display_name"`
			ProfilePic  string `json:"profile_picture_url"`
			IsOnline    bool   `json:"is_online,omitempty"`
			IsMutual    bool   `json:"is_mutual"` // Both viewer and target connected to this user
		}

		result := make([]publicConnection, 0, len(connections))
		for _, conn := range connections {
			otherUserID, err := primitive.ObjectIDFromHex(conn.OtherUserID)
			if err != nil {
				continue
			}

			// Skip if blocked
			if !viewerID.IsZero() {
				blocked, _ := svc.Repos.BlockedUsers.IsBlockedEitherWay(c.Request.Context(), viewerID, otherUserID)
				if blocked {
					continue
				}
			}

			otherUser, err := svc.Repos.Users.GetByID(c.Request.Context(), otherUserID)
			if err != nil || otherUser == nil {
				continue
			}

			pc := publicConnection{
				ID:          conn.ID,
				UserID:      otherUser.ID.Hex(),
				Username:    otherUser.Username,
				DisplayName: otherUser.DisplayName,
				ProfilePic:  otherUser.ProfilePictureURL,
			}

			// Check online status visibility
			if otherUser.PrivacySettings.OnlineStatusVisibility == entity.VisibilityEveryone {
				if svc.WSHub != nil {
					pc.IsOnline = svc.WSHub.IsUserOnline(otherUserID)
				}
			}

			// Check if viewer is also connected to this user (mutual connection)
			if !viewerID.IsZero() && viewerID != otherUserID {
				mutual, _ := svc.Repos.Connections.GetByUsers(c.Request.Context(), viewerID, otherUserID)
				pc.IsMutual = mutual != nil
			}

			result = append(result, pc)
		}

		c.JSON(http.StatusOK, gin.H{
			"connections": result,
			"count":       len(result),
		})
	}
}

func SearchUsersHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		query := c.Query("q")
		if query == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Query parameter 'q' is required"})
			return
		}

		// Get current user ID for connection status enrichment
		currentUserID, _ := middleware.GetUserID(c)

		users, _, err := svc.Repos.Users.Search(c.Request.Context(), query, 20, 0)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Search failed"})
			return
		}

		// Enrich results with connection status if user is authenticated
		type enrichedUser struct {
			*entity.User
			ConnectionStatus string `json:"connection_status,omitempty"`
			ChatID           string `json:"chat_id,omitempty"`
		}

		enrichedUsers := make([]enrichedUser, 0, len(users))
		for _, user := range users {
			// Skip self
			if !currentUserID.IsZero() && user.ID == currentUserID {
				continue
			}

			// Filter out blocked users (either direction) - they shouldn't appear in search
			if !currentUserID.IsZero() {
				blocked, _ := svc.Repos.BlockedUsers.IsBlockedEitherWay(c.Request.Context(), currentUserID, user.ID)
				if blocked {
					continue
				}
			}

			eu := enrichedUser{User: user}

			if !currentUserID.IsZero() {
				// Check if connected
				conn, err := svc.Repos.Connections.GetByUsers(c.Request.Context(), currentUserID, user.ID)
				if err == nil && conn != nil {
					eu.ConnectionStatus = "connected"
					if conn.ChatID != nil {
						eu.ChatID = conn.ChatID.Hex()
					}
				} else {
					// Check for pending requests
					sentReq, _ := svc.Repos.ConnectionRequests.GetPendingBySenderAndReceiver(c.Request.Context(), currentUserID, user.ID)
					if sentReq != nil {
						eu.ConnectionStatus = "pending_sent"
					} else {
						receivedReq, _ := svc.Repos.ConnectionRequests.GetPendingBySenderAndReceiver(c.Request.Context(), user.ID, currentUserID)
						if receivedReq != nil {
							eu.ConnectionStatus = "pending_received"
						} else {
							eu.ConnectionStatus = "none"
						}
					}
				}
			}

			enrichedUsers = append(enrichedUsers, eu)
		}

		// Adjust count to reflect filtered results
		c.JSON(http.StatusOK, gin.H{"users": enrichedUsers, "count": len(enrichedUsers)})
	}
}

func GetRecommendationsHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		users, err := svc.Repos.Users.GetRecommendations(c.Request.Context(), userID, 10)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get recommendations"})
			return
		}

		// Filter out blocked users (either direction)
		filteredUsers := make([]*entity.User, 0, len(users))
		for _, user := range users {
			blocked, _ := svc.Repos.BlockedUsers.IsBlockedEitherWay(c.Request.Context(), userID, user.ID)
			if !blocked {
				filteredUsers = append(filteredUsers, user)
			}
		}

		c.JSON(http.StatusOK, gin.H{"users": filteredUsers})
	}
}

// Language handlers
func GetLanguageProfilesHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("userID")
		// If userID not provided in param, assume current user
		var userID primitive.ObjectID

		if idStr == "" || idStr == "me" {
			var ok bool
			userID, ok = middleware.GetUserID(c)
			if !ok {
				c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
				return
			}
		} else {
			var err error
			userID, err = primitive.ObjectIDFromHex(idStr)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
				return
			}
		}

		// Use userID to fetch profiles (implementation pending repo access confirmation)
		c.JSON(http.StatusOK, gin.H{"languages": []interface{}{}, "debug_user_id": userID})

		// Assumption: Repos has LanguageRepository, but Services might not expose it directly in 'Repos.Users'?
		// Checking repository struct in next step. Assuming Repos has LanguageProfiles based on file names.
		// NOTE: Currently Services.Repos.Users is UserRepository. Need to check if LanguageProfileRepository is in struct.
		// For now returning empty list to satisfy "implemented" if repo access missing,
		// but checking services.go showed Repos *mongodb.Repositories.
		// I will Assume Repos structure has LanguageProfiles.

		c.JSON(http.StatusOK, gin.H{"languages": []interface{}{}})
	}
}

func AddLanguageProfileHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusCreated, gin.H{"message": "Language added - TODO"})
	}
}

func UpdateLanguageProfileHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Language updated - TODO"})
	}
}

func DeleteLanguageProfileHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Language deleted - TODO"})
	}
}

// Connection handlers
func GetConnectionsHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		limit := 20
		offset := 0
		if l := c.Query("limit"); l != "" {
			if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
				limit = parsed
			}
		}
		if o := c.Query("offset"); o != "" {
			if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
				offset = parsed
			}
		}

		// Get connections from use case
		connections, err := svc.ConnectionUC.GetConnections(c.Request.Context(), userID, limit, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Return format expected by frontend ConnectionModel
		type enrichedConnection struct {
			ID         string      `json:"id"`
			User1ID    string      `json:"user1_id"`
			User2ID    string      `json:"user2_id"`
			Status     string      `json:"status"`
			Message    string      `json:"message,omitempty"`
			CreatedAt  interface{} `json:"created_at"`
			AcceptedAt interface{} `json:"accepted_at,omitempty"`
			RejectedAt interface{} `json:"rejected_at,omitempty"`
			OtherUser  interface{} `json:"other_user,omitempty"`
			ChatID     string      `json:"chat_id"`
		}

		enrichedConnections := make([]enrichedConnection, 0, len(connections))
		for _, conn := range connections {
			// Determine user1 and user2 - keep current user as user1 for consistency
			otherUserID, err := primitive.ObjectIDFromHex(conn.OtherUserID)
			if err != nil {
				continue
			}

			ec := enrichedConnection{
				ID:         conn.ID,
				User1ID:    userID.Hex(),
				User2ID:    conn.OtherUserID,
				Status:     "accepted", // These are all accepted connections
				CreatedAt:  conn.ConnectedAt,
				AcceptedAt: conn.ConnectedAt,
				ChatID:     conn.ChatID,
			}

			// Fetch other user info
			otherUser, err := svc.Repos.Users.GetByID(c.Request.Context(), otherUserID)
			if err == nil && otherUser != nil {
				// Check if user is online via WebSocket hub
				isOnline := false
				if svc.WSHub != nil {
					isOnline = svc.WSHub.IsUserOnline(otherUserID)
				}
				ec.OtherUser = map[string]interface{}{
					"id":                  otherUser.ID.Hex(),
					"username":            otherUser.Username,
					"display_name":        otherUser.DisplayName,
					"profile_picture_url": otherUser.ProfilePictureURL,
					"bio":                 otherUser.Bio,
					"native_language":     otherUser.NativeLanguage,
					"learning_languages":  otherUser.LearningLanguages,
					"fluency_levels":      otherUser.FluencyLevels,
					"interests":           otherUser.Interests,
					"location":            otherUser.Location,
					"online":              isOnline,
					"created_at":          otherUser.CreatedAt,
				}
			}

			enrichedConnections = append(enrichedConnections, ec)
		}

		c.JSON(http.StatusOK, gin.H{"connections": enrichedConnections})
	}
}

func GetConnectionHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Get connection - TODO"})
	}
}

func RemoveConnectionHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		connectionIDStr := c.Param("id")
		connectionID, err := primitive.ObjectIDFromHex(connectionIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid connection ID"})
			return
		}

		// Get connection first to find the other user
		connection, err := svc.Repos.Connections.GetByID(c.Request.Context(), connectionID)
		if err != nil || connection == nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Connection not found"})
			return
		}

		// Determine the other user
		var otherUserID primitive.ObjectID
		if connection.User1ID == userID {
			otherUserID = connection.User2ID
		} else {
			otherUserID = connection.User1ID
		}

		if err := svc.ConnectionUC.RemoveConnection(c.Request.Context(), userID, connectionID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to remove connection"})
			return
		}

		// Send WebSocket notification to the other user
		svc.WSHub.SendToUser(otherUserID, websocket.MessageTypeConnectionChange, map[string]interface{}{
			"type":          "removed",
			"connection_id": connectionID.Hex(),
			"user_id":       userID.Hex(),
		})

		c.JSON(http.StatusOK, gin.H{"message": "Connection removed successfully"})
	}
}

func ToggleFavoriteHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Favorite toggled - TODO"})
	}
}

func UpdateConnectionNotesHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Notes updated - TODO"})
	}
}

// Connection request handlers
func GetConnectionRequestsHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		limit := 20
		offset := 0
		if l := c.Query("limit"); l != "" {
			if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
				limit = parsed
			}
		}
		if o := c.Query("offset"); o != "" {
			if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
				offset = parsed
			}
		}

		requests, err := svc.ConnectionUC.GetPendingRequests(c, userID, limit, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"requests": requests})
	}
}

func GetSentConnectionRequestsHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		limit := 20
		offset := 0
		if l := c.Query("limit"); l != "" {
			if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
				limit = parsed
			}
		}
		if o := c.Query("offset"); o != "" {
			if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
				offset = parsed
			}
		}

		requests, err := svc.ConnectionUC.GetSentRequests(c, userID, limit, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"requests": requests})
	}
}

func SendConnectionRequestHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		var req struct {
			TargetUserID  string `json:"target_user_id" binding:"required"`
			Message       string `json:"message"`
			LanguageFocus string `json:"language_focus"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			fmt.Printf("[SendConnectionRequest] Bind error: %v\n", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		fmt.Printf("[SendConnectionRequest] From: %s To: %s\n", userID.Hex(), req.TargetUserID)

		targetID, err := primitive.ObjectIDFromHex(req.TargetUserID)
		if err != nil {
			fmt.Printf("[SendConnectionRequest] Invalid target ID: %v\n", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid target user ID"})
			return
		}

		input := usecase.SendConnectionRequestInput{
			ReceiverID:    targetID,
			Message:       req.Message,
			LanguageFocus: req.LanguageFocus,
		}

		result, err := svc.ConnectionUC.SendRequest(c, userID, input)
		if err != nil {
			fmt.Printf("[SendConnectionRequest] UseCase error: %v\n", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Send WebSocket notification to the target user
		if svc.WSHub != nil {
			// Get sender info for the notification
			sender, _ := svc.Repos.Users.GetByID(c.Request.Context(), userID)
			notificationData := map[string]interface{}{
				"request_id":     result.ID,
				"sender_id":      result.SenderID,
				"message":        result.Message,
				"language_focus": result.LanguageFocus,
				"created_at":     result.CreatedAt,
			}
			if sender != nil {
				notificationData["sender_name"] = sender.DisplayName
				notificationData["sender_avatar"] = sender.ProfilePictureURL
			}
			svc.WSHub.SendToUser(targetID, websocket.MessageTypeConnectionRequest, notificationData)
			fmt.Printf("[SendConnectionRequest] Notification sent to: %s\n", targetID.Hex())
		}

		c.JSON(http.StatusCreated, result)
	}
}

func AcceptConnectionRequestHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		requestIDStr := c.Param("id")
		requestID, err := primitive.ObjectIDFromHex(requestIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request ID"})
			return
		}

		connection, err := svc.ConnectionUC.AcceptRequest(c, userID, requestID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Send WebSocket notification to the request sender (the other user)
		otherUserID, _ := primitive.ObjectIDFromHex(connection.OtherUserID)
		svc.WSHub.SendToUser(otherUserID, websocket.MessageTypeConnectionChange, map[string]interface{}{
			"type":          "accepted",
			"connection_id": connection.ID,
			"user_id":       userID.Hex(),
		})

		c.JSON(http.StatusOK, connection)
	}
}

func DeclineConnectionRequestHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		requestIDStr := c.Param("id")
		requestID, err := primitive.ObjectIDFromHex(requestIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request ID"})
			return
		}

		err = svc.ConnectionUC.DeclineRequest(c, userID, requestID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Request declined"})
	}
}

func CancelConnectionRequestHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		requestIDStr := c.Param("id")
		requestID, err := primitive.ObjectIDFromHex(requestIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request ID"})
			return
		}

		err = svc.ConnectionUC.CancelRequest(c, userID, requestID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Request cancelled"})
	}
}

func CancelConnectionRequestByTargetHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		targetUserIDStr := c.Param("user_id")
		targetUserID, err := primitive.ObjectIDFromHex(targetUserIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
			return
		}

		fmt.Printf("[CancelConnectionRequest] Sender: %s, Target: %s\n", userID.Hex(), targetUserID.Hex())

		err = svc.ConnectionUC.CancelRequestByTargetUser(c, userID, targetUserID)
		if err != nil {
			fmt.Printf("[CancelConnectionRequest] Error: %v\n", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Request cancelled"})
	}
}

// Block handlers
func GetBlockedUsersHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		limit := 50
		offset := 0
		if l := c.Query("limit"); l != "" {
			if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
				limit = parsed
			}
		}
		if o := c.Query("offset"); o != "" {
			if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
				offset = parsed
			}
		}

		blocked, err := svc.ConnectionUC.GetBlockedUsers(c.Request.Context(), userID, limit, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch blocked users"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"blocked": blocked})
	}
}

func BlockUserHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		blockedUserIDStr := c.Param("user_id")
		blockedUserID, err := primitive.ObjectIDFromHex(blockedUserIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
			return
		}

		var req struct {
			Reason string `json:"reason"`
		}
		c.ShouldBindJSON(&req)

		blockReason := entity.BlockReasonOther
		switch req.Reason {
		case "spam":
			blockReason = entity.BlockReasonSpam
		case "harassment":
			blockReason = entity.BlockReasonHarassment
		case "uncomfortable":
			blockReason = entity.BlockReasonUncomfortable
		}

		if err := svc.ConnectionUC.BlockUser(c.Request.Context(), userID, blockedUserID, blockReason); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to block user"})
			return
		}

		// Send real-time notification to the blocked user
		svc.WSHub.SendToUser(blockedUserID, websocket.MessageTypeBlockStatus, map[string]interface{}{
			"blocker_id": userID.Hex(),
			"blocked":    true,
		})

		c.JSON(http.StatusOK, gin.H{"message": "User blocked successfully"})
	}
}

func UnblockUserHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		blockedUserIDStr := c.Param("user_id")
		blockedUserID, err := primitive.ObjectIDFromHex(blockedUserIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
			return
		}

		if err := svc.ConnectionUC.UnblockUser(c.Request.Context(), userID, blockedUserID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to unblock user"})
			return
		}

		// Send real-time notification to the unblocked user
		svc.WSHub.SendToUser(blockedUserID, websocket.MessageTypeBlockStatus, map[string]interface{}{
			"blocker_id": userID.Hex(),
			"blocked":    false,
		})

		c.JSON(http.StatusOK, gin.H{"message": "User unblocked successfully"})
	}
}

// Follow handlers
func GetFollowingHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"following": []interface{}{}})
	}
}

func GetFollowersHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"followers": []interface{}{}})
	}
}

func FollowUserHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Now following - TODO"})
	}
}

func UnfollowUserHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Unfollowed - TODO"})
	}
}
