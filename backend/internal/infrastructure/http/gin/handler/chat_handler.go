package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/lingualink/backend/internal/application/usecase"
	"github.com/lingualink/backend/internal/domain/entity"
	"github.com/lingualink/backend/internal/infrastructure/http/gin/middleware"
	ws "github.com/lingualink/backend/internal/infrastructure/websocket"
	apperrors "github.com/lingualink/backend/internal/pkg/errors"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins in development
	},
}

// Chat handlers
func GetChatsHandler(svc *Services) gin.HandlerFunc {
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

		chats, err := svc.ChatUC.GetChats(c.Request.Context(), userID, limit, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch chats"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"chats": chats})
	}
}

func GetOrCreateDirectChatHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		otherUserIDStr := c.Param("userId")
		otherUserID, err := primitive.ObjectIDFromHex(otherUserIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
			return
		}

		chat, err := svc.ChatUC.GetOrCreateDirectChat(c.Request.Context(), userID, otherUserID)
		if err != nil {
			if appErr, ok := err.(*apperrors.AppError); ok {
				c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get or create chat"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"chat": chat})
	}
}

func GetChatHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		chatIDStr := c.Param("id")
		chatID, err := primitive.ObjectIDFromHex(chatIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid chat ID"})
			return
		}

		chat, err := svc.ChatUC.GetChatByID(c.Request.Context(), userID, chatID)
		if err != nil {
			// Try to get AppError for proper status code
			if appErr, ok := err.(*apperrors.AppError); ok {
				c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch chat"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"chat": chat})
	}
}

func GetMessagesHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		chatIDStr := c.Param("id")
		chatID, err := primitive.ObjectIDFromHex(chatIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid chat ID"})
			return
		}

		limit := 50
		if l, err := strconv.Atoi(c.Query("limit")); err == nil && l > 0 && l <= 100 {
			limit = l
		}

		var beforeID *primitive.ObjectID
		if before := c.Query("before"); before != "" {
			if id, err := primitive.ObjectIDFromHex(before); err == nil {
				beforeID = &id
			}
		}

		messages, err := svc.ChatUC.GetMessages(c.Request.Context(), userID, chatID, limit, beforeID)
		if err != nil {
			// Try to get AppError for proper status code
			if appErr, ok := err.(*apperrors.AppError); ok {
				c.JSON(appErr.StatusCode, gin.H{"error": appErr.Message})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch messages"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"messages": messages})
	}
}

func SendMessageHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		chatIDStr := c.Param("id")
		chatID, err := primitive.ObjectIDFromHex(chatIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid chat ID"})
			return
		}

		var req struct {
			Type      string `json:"type"`
			Content   string `json:"content" binding:"required"`
			ReplyToID string `json:"reply_to_id,omitempty"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Content is required"})
			return
		}

		input := usecase.SendMessageInput{
			Type:    entity.MessageTypeText,
			Content: req.Content,
		}
		if req.Type != "" {
			input.Type = entity.MessageType(req.Type)
		}
		if req.ReplyToID != "" {
			if replyID, err := primitive.ObjectIDFromHex(req.ReplyToID); err == nil {
				input.ReplyToID = &replyID
			}
		}

		message, err := svc.ChatUC.SendMessage(c.Request.Context(), userID, chatID, input)
		if err != nil {
			println("❌ SendMessage error:", err.Error())
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"message": message})
	}
}

func MarkChatAsReadHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		chatIDStr := c.Param("id")
		chatID, err := primitive.ObjectIDFromHex(chatIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid chat ID"})
			return
		}

		if err := svc.ChatUC.MarkAsRead(c.Request.Context(), userID, chatID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mark as read"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Marked as read"})
	}
}

func MuteChatHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		chatIDStr := c.Param("id")
		chatID, err := primitive.ObjectIDFromHex(chatIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid chat ID"})
			return
		}

		// Default mute duration: 8 hours (0 = forever)
		var req struct {
			Duration int `json:"duration_hours"`
		}
		c.ShouldBindJSON(&req)

		duration := time.Duration(req.Duration) * time.Hour

		if err := svc.ChatUC.MuteChat(c.Request.Context(), userID, chatID, duration); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mute chat"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Chat muted"})
	}
}

func UnmuteChatHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		chatIDStr := c.Param("id")
		chatID, err := primitive.ObjectIDFromHex(chatIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid chat ID"})
			return
		}

		if err := svc.ChatUC.UnmuteChat(c.Request.Context(), userID, chatID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to unmute chat"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Chat unmuted"})
	}
}

func PinChatHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		chatIDStr := c.Param("id")
		chatID, err := primitive.ObjectIDFromHex(chatIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid chat ID"})
			return
		}

		if err := svc.ChatUC.PinChat(c.Request.Context(), userID, chatID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to pin chat"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Chat pinned"})
	}
}

func UnpinChatHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		chatIDStr := c.Param("id")
		chatID, err := primitive.ObjectIDFromHex(chatIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid chat ID"})
			return
		}

		if err := svc.ChatUC.UnpinChat(c.Request.Context(), userID, chatID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to unpin chat"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Chat unpinned"})
	}
}

func DeleteChatHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Note: Full delete implementation would need a DeleteChat method in use case
		c.JSON(http.StatusOK, gin.H{"message": "Chat deleted - TODO"})
	}
}

func EditMessageHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		messageIDStr := c.Param("message_id")
		messageID, err := primitive.ObjectIDFromHex(messageIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid message ID"})
			return
		}

		var req struct {
			Content string `json:"content" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Content is required"})
			return
		}

		message, err := svc.ChatUC.EditMessage(c.Request.Context(), userID, messageID, req.Content)
		if err != nil {
			// Check for specific errors
			errStr := err.Error()
			if errStr == "message not found" || errStr == "Message not found" {
				c.JSON(http.StatusNotFound, gin.H{"error": "Message not found"})
				return
			}
			if errStr == "cannot edit message" || errStr == "Cannot edit this message" {
				c.JSON(http.StatusForbidden, gin.H{"error": "Cannot edit message (time limit or edit count exceeded)"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to edit message"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": message})
	}
}

func DeleteMessageHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		messageIDStr := c.Param("message_id")
		messageID, err := primitive.ObjectIDFromHex(messageIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid message ID"})
			return
		}

		var req struct {
			ForEveryone bool `json:"for_everyone"`
		}
		c.ShouldBindJSON(&req)

		if err := svc.ChatUC.DeleteMessage(c.Request.Context(), userID, messageID, req.ForEveryone); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete message"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Message deleted"})
	}
}

func ReactToMessageHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		messageIDStr := c.Param("message_id")
		messageID, err := primitive.ObjectIDFromHex(messageIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid message ID"})
			return
		}

		var req struct {
			Emoji string `json:"emoji" binding:"required"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Emoji is required"})
			return
		}

		if err := svc.ChatUC.AddReaction(c.Request.Context(), userID, messageID, req.Emoji); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add reaction"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Reaction added"})
	}
}

func RemoveReactionHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		messageIDStr := c.Param("message_id")
		messageID, err := primitive.ObjectIDFromHex(messageIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid message ID"})
			return
		}

		if err := svc.ChatUC.RemoveReaction(c.Request.Context(), userID, messageID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to remove reaction"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Reaction removed"})
	}
}

// PinMessageHandler pins a message in a chat
func PinMessageHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		chatIDStr := c.Param("id")
		chatID, err := primitive.ObjectIDFromHex(chatIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid chat ID"})
			return
		}

		messageIDStr := c.Param("message_id")
		messageID, err := primitive.ObjectIDFromHex(messageIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid message ID"})
			return
		}

		if err := svc.ChatUC.PinMessage(c.Request.Context(), userID, chatID, messageID); err != nil {
			status := http.StatusInternalServerError
			if err.Error() == "Only admins can pin messages" {
				status = http.StatusForbidden
			} else if err.Error() == "Maximum pinned messages limit reached" {
				status = http.StatusBadRequest
			}
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Message pinned"})
	}
}

// UnpinMessageHandler unpins a message in a chat
func UnpinMessageHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		chatIDStr := c.Param("id")
		chatID, err := primitive.ObjectIDFromHex(chatIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid chat ID"})
			return
		}

		messageIDStr := c.Param("message_id")
		messageID, err := primitive.ObjectIDFromHex(messageIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid message ID"})
			return
		}

		if err := svc.ChatUC.UnpinMessage(c.Request.Context(), userID, chatID, messageID); err != nil {
			status := http.StatusInternalServerError
			if err.Error() == "Only admins can unpin messages" {
				status = http.StatusForbidden
			}
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Message unpinned"})
	}
}

// GetPinnedMessagesHandler returns all pinned messages in a chat
func GetPinnedMessagesHandler(svc *Services) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		chatIDStr := c.Param("id")
		chatID, err := primitive.ObjectIDFromHex(chatIDStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid chat ID"})
			return
		}

		messages, err := svc.ChatUC.GetPinnedMessages(c.Request.Context(), userID, chatID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"messages": messages})
	}
}

// WebSocket handler
func WebSocketHandler(svc *Services, hub *ws.Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		// Fetch user from database to get accurate display name
		var displayName string
		user, err := svc.Repos.Users.GetByID(c.Request.Context(), userID)
		if err == nil && user != nil && user.DisplayName != "" {
			displayName = user.DisplayName
		}
		if displayName == "" {
			displayName, _ = middleware.GetUsername(c)
		}
		if displayName == "" {
			displayName = "User"
		}

		// Upgrade HTTP connection to WebSocket
		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			return
		}

		// Create client with display name
		client := ws.NewClient(hub, conn, userID, displayName)

		// Register client with hub
		hub.Register(client)

		// Update presence in Redis
		svc.Redis.SetUserOnline(c.Request.Context(), userID.Hex())

		// Start read and write pumps
		go client.WritePump()
		go client.ReadPump()
	}
}
