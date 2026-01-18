package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lingualink/backend/internal/infrastructure/persistence/redis"
	"github.com/lingualink/backend/internal/pkg/errors"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// RateLimiter creates a rate limiting middleware
func RateLimiter(redisClient *redis.Client, requestsPerMinute int) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get identifier (user ID if authenticated, IP otherwise)
		var identifier string
		if userID, exists := c.Get("user_id"); exists {
			// user_id is a primitive.ObjectID, convert to string
			identifier = userID.(primitive.ObjectID).Hex()
		} else {
			identifier = c.ClientIP()
		}

		// Create rate limit key
		key := "rate_limit:api:" + c.Request.URL.Path + ":" + identifier

		// Check rate limit
		exceeded, err := redisClient.CheckRateLimit(
			context.Background(),
			key,
			requestsPerMinute,
			time.Minute,
		)
		if err != nil {
			// Log error but don't block request
			c.Next()
			return
		}

		if exceeded {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":   errors.ErrRateLimited.Code,
				"message": errors.ErrRateLimited.Message,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// IPRateLimiter creates an IP-based rate limiter
func IPRateLimiter(redisClient *redis.Client, requestsPerMinute int) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		key := "rate_limit:ip:" + ip

		exceeded, err := redisClient.CheckRateLimit(
			context.Background(),
			key,
			requestsPerMinute,
			time.Minute,
		)
		if err != nil {
			c.Next()
			return
		}

		if exceeded {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":   errors.ErrRateLimited.Code,
				"message": errors.ErrRateLimited.Message,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// LoginRateLimiter creates a rate limiter specifically for login attempts
func LoginRateLimiter(redisClient *redis.Client, maxAttempts int) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		key := "rate_limit:login:" + ip

		exceeded, err := redisClient.CheckRateLimit(
			context.Background(),
			key,
			maxAttempts,
			time.Hour,
		)
		if err != nil {
			c.Next()
			return
		}

		if exceeded {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":   "LOGIN_RATE_LIMITED",
				"message": "Too many login attempts. Please try again later.",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RegistrationRateLimiter creates a rate limiter for registration
func RegistrationRateLimiter(redisClient *redis.Client, maxAttempts int) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		key := "rate_limit:register:" + ip

		exceeded, err := redisClient.CheckRateLimit(
			context.Background(),
			key,
			maxAttempts,
			time.Hour,
		)
		if err != nil {
			c.Next()
			return
		}

		if exceeded {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":   "REGISTRATION_RATE_LIMITED",
				"message": "Too many registration attempts. Please try again later.",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
