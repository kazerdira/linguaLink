package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/lingualink/backend/config"
	"github.com/lingualink/backend/internal/infrastructure/http/gin/middleware"
	"github.com/lingualink/backend/internal/infrastructure/websocket"
	"github.com/lingualink/backend/internal/pkg/constants"
)

// SetupRoutes configures all API routes
func SetupRoutes(router *gin.Engine, services *Services, wsHub *websocket.Hub, cfg *config.Config) {
	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"version": constants.APIVersion,
		})
	})

	// API v1 routes
	api := router.Group(constants.APIPrefix)
	{
		// Public routes (no auth required)
		public := api.Group("")
		{
			// Auth routes
			auth := public.Group("/auth")
			{
				auth.POST("/register", middleware.RegistrationRateLimiter(services.Redis, cfg.RateLimit.RegistrationsPerIP), RegisterHandler(services))
				auth.POST("/login", middleware.LoginRateLimiter(services.Redis, constants.MaxLoginAttemptsPerHour), LoginHandler(services))
				auth.POST("/refresh", RefreshTokenHandler(services))
				auth.POST("/verify-email", VerifyEmailHandler(services))
				auth.POST("/resend-verification", ResendVerificationHandler(services))
				auth.POST("/forgot-password", ForgotPasswordHandler(services))
				auth.POST("/reset-password", ResetPasswordHandler(services))
			}

			// Check username/email availability
			public.GET("/check-username/:username", CheckUsernameHandler(services))
			public.GET("/check-email/:email", CheckEmailHandler(services))
		}

		// Protected routes (auth required)
		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware(services.JWTManager))
		protected.Use(middleware.RateLimiter(services.Redis, cfg.RateLimit.RequestsPerMinute))
		{
			// Auth
			protected.POST("/auth/logout", LogoutHandler(services))
			protected.GET("/auth/sessions", GetSessionsHandler(services))
			protected.DELETE("/auth/sessions/:device_id", RevokeSessionHandler(services))

			// Profile
			profile := protected.Group("/profile")
			{
				profile.GET("", GetProfileHandler(services))
				profile.PUT("", UpdateProfileHandler(services))
				profile.PUT("/password", ChangePasswordHandler(services))
				profile.PUT("/privacy", UpdatePrivacySettingsHandler(services))
				profile.PUT("/notifications", UpdateNotificationPrefsHandler(services))
				profile.POST("/picture", UploadProfilePictureHandler(services))
				profile.DELETE("/picture", DeleteProfilePictureHandler(services))
			}

			// Users
			users := protected.Group("/users")
			{
				users.GET("/search", SearchUsersHandler(services))
				users.GET("/recommendations", GetRecommendationsHandler(services))
				users.GET("/:id", GetUserHandler(services))
				users.GET("/:id/connections", GetUserConnectionsHandler(services))
			}

			// Languages
			languages := protected.Group("/languages")
			{
				languages.GET("", GetLanguageProfilesHandler(services))
				languages.POST("", AddLanguageProfileHandler(services))
				languages.PUT("/:id", UpdateLanguageProfileHandler(services))
				languages.DELETE("/:id", DeleteLanguageProfileHandler(services))
			}

			// Connections
			connections := protected.Group("/connections")
			{
				connections.GET("", GetConnectionsHandler(services))
				connections.GET("/:id", GetConnectionHandler(services))
				connections.DELETE("/:id", RemoveConnectionHandler(services))
				connections.PUT("/:id/favorite", ToggleFavoriteHandler(services))
				connections.PUT("/:id/notes", UpdateConnectionNotesHandler(services))

				// Connection requests
				requests := connections.Group("/requests")
				{
					requests.GET("", GetConnectionRequestsHandler(services))
					requests.GET("/sent", GetSentConnectionRequestsHandler(services))
					requests.POST("", SendConnectionRequestHandler(services))
					requests.POST("/:id/accept", AcceptConnectionRequestHandler(services))
					requests.POST("/:id/decline", DeclineConnectionRequestHandler(services))
					requests.DELETE("/:id", CancelConnectionRequestHandler(services))
					requests.DELETE("/to/:user_id", CancelConnectionRequestByTargetHandler(services))
				}
			}

			// Blocking
			blocked := protected.Group("/blocked")
			{
				blocked.GET("", GetBlockedUsersHandler(services))
				blocked.POST("/:user_id", BlockUserHandler(services))
				blocked.DELETE("/:user_id", UnblockUserHandler(services))
			}

			// Following
			following := protected.Group("/following")
			{
				following.GET("", GetFollowingHandler(services))
				following.GET("/followers", GetFollowersHandler(services))
				following.POST("/:user_id", FollowUserHandler(services))
				following.DELETE("/:user_id", UnfollowUserHandler(services))
			}

			// Chats
			chats := protected.Group("/chats")
			{
				chats.GET("", GetChatsHandler(services))
				chats.POST("/direct/:userId", GetOrCreateDirectChatHandler(services)) // Get or create direct chat with user
				chats.GET("/:id", GetChatHandler(services))
				chats.GET("/:id/messages", GetMessagesHandler(services))
				chats.POST("/:id/messages", SendMessageHandler(services))
				chats.PUT("/:id/read", MarkChatAsReadHandler(services))
				chats.PUT("/:id/mute", MuteChatHandler(services))
				chats.PUT("/:id/unmute", UnmuteChatHandler(services))
				chats.PUT("/:id/pin", PinChatHandler(services))
				chats.PUT("/:id/unpin", UnpinChatHandler(services))
				chats.DELETE("/:id", DeleteChatHandler(services))

				// Message actions
				chats.PUT("/:id/messages/:message_id", EditMessageHandler(services))
				chats.DELETE("/:id/messages/:message_id", DeleteMessageHandler(services))
				chats.POST("/:id/messages/:message_id/react", ReactToMessageHandler(services))
				chats.DELETE("/:id/messages/:message_id/react", RemoveReactionHandler(services))
				chats.POST("/:id/messages/:message_id/pin", PinMessageHandler(services))
				chats.DELETE("/:id/messages/:message_id/pin", UnpinMessageHandler(services))

				// Pinned messages
				chats.GET("/:id/pinned", GetPinnedMessagesHandler(services))
			}

			// Groups
			groups := protected.Group("/groups")
			{
				groups.GET("", GetUserGroupsHandler(services))
				groups.GET("/discover", DiscoverGroupsHandler(services))
				groups.GET("/search", SearchGroupsHandler(services))
				groups.POST("", CreateGroupHandler(services))
				groups.POST("/join-by-code", JoinGroupByCodeHandler(services))
				groups.GET("/:id", GetGroupHandler(services))
				groups.PUT("/:id", UpdateGroupHandler(services))
				groups.DELETE("/:id", DeleteGroupHandler(services))
				groups.POST("/:id/join", JoinGroupHandler(services))
				groups.POST("/:id/leave", LeaveGroupHandler(services))
				groups.GET("/:id/members", GetGroupMembersHandler(services))
				groups.POST("/:id/members", AddGroupMemberHandler(services))
				groups.DELETE("/:id/members/:user_id", RemoveGroupMemberHandler(services))
				groups.PUT("/:id/members/:user_id/role", UpdateMemberRoleHandler(services))

				// Polls
				groups.GET("/:id/polls", GetPollsHandler(services))
				groups.POST("/:id/polls", CreatePollHandler(services))
				groups.GET("/:id/polls/:pollId", GetPollHandler(services))
				groups.POST("/:id/polls/:pollId/vote", VotePollHandler(services))
				groups.POST("/:id/polls/:pollId/close", ClosePollHandler(services))

				// Events
				groups.GET("/:id/events", GetEventsHandler(services))
				groups.POST("/:id/events", CreateEventHandler(services))
				groups.GET("/:id/events/:eventId", GetEventHandler(services))
				groups.POST("/:id/events/:eventId/rsvp", RSVPEventHandler(services))
				groups.DELETE("/:id/events/:eventId", DeleteEventHandler(services))
			}

			// Notifications
			notifications := protected.Group("/notifications")
			{
				notifications.GET("", GetNotificationsHandler(services))
				notifications.GET("/unread/count", GetUnreadCountHandler(services))
				notifications.PUT("/:id/read", MarkNotificationReadHandler(services))
				notifications.PUT("/read-all", MarkAllNotificationsReadHandler(services))
				notifications.DELETE("/:id", DeleteNotificationHandler(services))
			}

			// Device tokens for push notifications
			devices := protected.Group("/devices")
			{
				devices.POST("", RegisterDeviceHandler(services))
				devices.DELETE("/:device_id", UnregisterDeviceHandler(services))
			}

			// WebSocket endpoint
			protected.GET("/ws", WebSocketHandler(services, wsHub))
		}
	}
}
