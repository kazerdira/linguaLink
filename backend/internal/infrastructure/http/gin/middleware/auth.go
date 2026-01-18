package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/lingualink/backend/internal/pkg/errors"
	"github.com/lingualink/backend/internal/pkg/utils"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// AuthMiddleware creates a middleware that validates JWT tokens
func AuthMiddleware(jwtManager *utils.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   errors.ErrUnauthorized.Code,
				"message": "Authorization header required",
			})
			c.Abort()
			return
		}

		// Extract token from "Bearer <token>"
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   errors.ErrUnauthorized.Code,
				"message": "Invalid authorization header format",
			})
			c.Abort()
			return
		}

		token := parts[1]

		// Validate token
		claims, err := jwtManager.ValidateAccessToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   errors.ErrInvalidToken.Code,
				"message": errors.ErrInvalidToken.Message,
			})
			c.Abort()
			return
		}

		// Extract user ID
		userID, err := primitive.ObjectIDFromHex(claims.UserID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":   errors.ErrInvalidToken.Code,
				"message": "Invalid user ID in token",
			})
			c.Abort()
			return
		}

		// Set user info in context
		c.Set("user_id", userID)
		c.Set("username", claims.Username)
		c.Set("display_name", claims.DisplayName)
		c.Set("email", claims.Email)
		c.Set("claims", claims)

		c.Next()
	}
}

// OptionalAuthMiddleware extracts user info if token is present but doesn't require it
func OptionalAuthMiddleware(jwtManager *utils.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Next()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.Next()
			return
		}

		token := parts[1]
		claims, err := jwtManager.ValidateAccessToken(token)
		if err != nil {
			c.Next()
			return
		}

		userID, err := primitive.ObjectIDFromHex(claims.UserID)
		if err != nil {
			c.Next()
			return
		}

		c.Set("user_id", userID)
		c.Set("username", claims.Username)
		c.Set("display_name", claims.DisplayName)
		c.Set("email", claims.Email)
		c.Set("claims", claims)

		c.Next()
	}
}

// GetUserID extracts the user ID from the context
func GetUserID(c *gin.Context) (primitive.ObjectID, bool) {
	userID, exists := c.Get("user_id")
	if !exists {
		return primitive.NilObjectID, false
	}
	return userID.(primitive.ObjectID), true
}

// GetUsername extracts the username from the context
func GetUsername(c *gin.Context) (string, bool) {
	username, exists := c.Get("username")
	if !exists {
		return "", false
	}
	return username.(string), true
}

// GetDisplayName extracts the display name from the context
func GetDisplayName(c *gin.Context) (string, bool) {
	displayName, exists := c.Get("display_name")
	if !exists {
		return "", false
	}
	return displayName.(string), true
}

// MustGetUserID extracts the user ID or returns an error response
func MustGetUserID(c *gin.Context) primitive.ObjectID {
	userID, exists := GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error":   errors.ErrUnauthorized.Code,
			"message": errors.ErrUnauthorized.Message,
		})
		c.Abort()
		return primitive.NilObjectID
	}
	return userID
}
