package redis

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// Client wraps the Redis client
type Client struct {
	*redis.Client
}

// NewClient creates a new Redis client connection
func NewClient(uri string) (*Client, error) {
	opt, err := redis.ParseURL("redis://" + uri)
	if err != nil {
		// Try as simple host:port
		opt = &redis.Options{
			Addr: uri,
		}
	}

	client := redis.NewClient(opt)

	// Ping to verify connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return &Client{Client: client}, nil
}

// Presence operations

// SetUserOnline marks a user as online
func (c *Client) SetUserOnline(ctx context.Context, userID string) error {
	key := "presence:" + userID
	return c.Set(ctx, key, "online", 2*time.Minute).Err()
}

// SetUserOffline marks a user as offline with last seen
func (c *Client) SetUserOffline(ctx context.Context, userID string) error {
	key := "presence:" + userID
	return c.Set(ctx, key, time.Now().Format(time.RFC3339), 24*time.Hour).Err()
}

// GetUserPresence gets a user's presence status
func (c *Client) GetUserPresence(ctx context.Context, userID string) (string, error) {
	key := "presence:" + userID
	val, err := c.Get(ctx, key).Result()
	if err == redis.Nil {
		return "offline", nil
	}
	if err != nil {
		return "", err
	}
	return val, nil
}

// IsUserOnline checks if a user is online
func (c *Client) IsUserOnline(ctx context.Context, userID string) (bool, error) {
	status, err := c.GetUserPresence(ctx, userID)
	if err != nil {
		return false, err
	}
	return status == "online", nil
}

// Heartbeat refreshes a user's online status
func (c *Client) Heartbeat(ctx context.Context, userID string) error {
	return c.SetUserOnline(ctx, userID)
}

// Typing operations

// SetTyping sets a user as typing in a chat
func (c *Client) SetTyping(ctx context.Context, chatID, userID string) error {
	key := "typing:" + chatID + ":" + userID
	return c.Set(ctx, key, "1", 5*time.Second).Err()
}

// ClearTyping clears a user's typing status
func (c *Client) ClearTyping(ctx context.Context, chatID, userID string) error {
	key := "typing:" + chatID + ":" + userID
	return c.Del(ctx, key).Err()
}

// IsTyping checks if a user is typing in a chat
func (c *Client) IsTyping(ctx context.Context, chatID, userID string) (bool, error) {
	key := "typing:" + chatID + ":" + userID
	exists, err := c.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return exists > 0, nil
}

// Rate limiting operations

// CheckRateLimit checks and increments a rate limit counter
// Returns true if limit is exceeded
func (c *Client) CheckRateLimit(ctx context.Context, key string, limit int, window time.Duration) (bool, error) {
	count, err := c.Incr(ctx, key).Result()
	if err != nil {
		return false, err
	}

	// Set expiry on first increment
	if count == 1 {
		c.Expire(ctx, key, window)
	}

	return count > int64(limit), nil
}

// GetRateLimitCount gets the current count for a rate limit key
func (c *Client) GetRateLimitCount(ctx context.Context, key string) (int64, error) {
	count, err := c.Get(ctx, key).Int64()
	if err == redis.Nil {
		return 0, nil
	}
	return count, err
}

// Session operations

// SetSession stores a session token
func (c *Client) SetSession(ctx context.Context, sessionID, userID string, expiry time.Duration) error {
	key := "session:" + sessionID
	return c.Set(ctx, key, userID, expiry).Err()
}

// GetSession gets a session's user ID
func (c *Client) GetSession(ctx context.Context, sessionID string) (string, error) {
	key := "session:" + sessionID
	userID, err := c.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", nil
	}
	return userID, err
}

// DeleteSession deletes a session
func (c *Client) DeleteSession(ctx context.Context, sessionID string) error {
	key := "session:" + sessionID
	return c.Del(ctx, key).Err()
}

// Cache operations

// CacheGet gets a value from cache
func (c *Client) CacheGet(ctx context.Context, key string) (string, error) {
	val, err := c.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", nil
	}
	return val, err
}

// CacheSet sets a value in cache
func (c *Client) CacheSet(ctx context.Context, key, value string, expiry time.Duration) error {
	return c.Set(ctx, key, value, expiry).Err()
}

// CacheDelete deletes a value from cache
func (c *Client) CacheDelete(ctx context.Context, key string) error {
	return c.Del(ctx, key).Err()
}

// Pub/Sub operations for real-time events

// Publish publishes a message to a channel
func (c *Client) Publish(ctx context.Context, channel string, message interface{}) error {
	return c.Client.Publish(ctx, channel, message).Err()
}

// Subscribe subscribes to a channel
func (c *Client) Subscribe(ctx context.Context, channel string) *redis.PubSub {
	return c.Client.Subscribe(ctx, channel)
}
