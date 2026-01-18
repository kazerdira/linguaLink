package helpers

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/lingualink/backend/config"
	"github.com/lingualink/backend/internal/infrastructure/persistence/redis"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// TestConfig returns a test configuration
func TestConfig() *config.Config {
	return &config.Config{
		Environment: "test",
		Server: config.ServerConfig{
			Port:         "8080",
			ReadTimeout:  30,
			WriteTimeout: 30,
			IdleTimeout:  120,
		},
		MongoDB: config.MongoDBConfig{
			URI:      "mongodb://localhost:27017",
			Database: "lingualink_test",
		},
		Redis: config.RedisConfig{
			URI:      "localhost:6379",
			Password: "",
			DB:       0,
		},
		JWT: config.JWTConfig{
			AccessSecret:      "test-access-secret-key",
			RefreshSecret:     "test-refresh-secret-key",
			AccessExpiry:      15 * time.Minute,
			RefreshExpiry:     720 * time.Hour, // 30 days
			MaxDevicesPerUser: 5,
		},
		CORS: config.CORSConfig{
			AllowedOrigins: []string{"http://localhost:3000"},
			AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
			AllowedHeaders: []string{"Authorization", "Content-Type"},
		},
		RateLimit: config.RateLimitConfig{
			RequestsPerMinute:  100,
			MessagesPerHour:    100,
			ConnectionsPerDay:  50,
			RegistrationsPerIP: 5,
		},
		Upload: config.UploadConfig{
			MaxImageSize:    10485760, // 10MB
			MaxVideoSize:    52428800, // 50MB
			MaxVoiceSize:    10485760, // 10MB
			MaxFileSize:     26214400, // 25MB
			StoragePath:     "./uploads_test",
			AllowedImageExt: []string{".jpg", ".jpeg", ".png", ".gif", ".webp"},
			AllowedVideoExt: []string{".mp4", ".webm", ".mov"},
			AllowedFileExt:  []string{".pdf", ".doc", ".docx", ".txt"},
		},
	}
}

// SetupTestMongoDatabase creates a unique test database and returns it with cleanup
// Each test gets its own isolated database
func SetupTestMongoDatabase(t *testing.T) (*mongo.Database, func()) {
	ctx := context.Background()

	// Try to connect to MongoDB
	client, err := mongo.Connect(ctx, options.Client().
		ApplyURI("mongodb://localhost:27017").
		SetServerSelectionTimeout(2*time.Second))

	if err != nil {
		t.Skipf("MongoDB not available, skipping test: %v", err)
		return nil, func() {}
	}

	// Ping to verify connection
	err = client.Ping(ctx, nil)
	if err != nil {
		t.Skipf("MongoDB not available, skipping test: %v", err)
		return nil, func() {}
	}

	// Use test name for database name (unique per test)
	dbName := "test_" + t.Name()
	db := client.Database(dbName)

	// Cleanup function
	cleanup := func() {
		_ = db.Drop(context.Background())
		_ = client.Disconnect(context.Background())
	}

	return db, cleanup
}

// SetupTestRedis creates a miniredis instance for testing
func SetupTestRedis(t *testing.T) (*redis.Client, func()) {
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("Failed to start miniredis: %v", err)
	}

	client, err := redis.NewClient(mr.Addr())
	if err != nil {
		mr.Close()
		t.Fatalf("Failed to create redis client: %v", err)
	}

	cleanup := func() {
		client.Close()
		mr.Close()
	}

	return client, cleanup
}

// WaitForCondition waits for a condition to be true or timeout
func WaitForCondition(timeout time.Duration, checkInterval time.Duration, condition func() bool) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if condition() {
			return true
		}
		time.Sleep(checkInterval)
	}
	return false
}
