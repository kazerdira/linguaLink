package config

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/viper"
)

// Config holds all configuration for the application
type Config struct {
	Environment string
	Server      ServerConfig
	MongoDB     MongoDBConfig
	Redis       RedisConfig
	JWT         JWTConfig
	CORS        CORSConfig
	RateLimit   RateLimitConfig
	Upload      UploadConfig
}

type ServerConfig struct {
	Port         string
	ReadTimeout  int
	WriteTimeout int
	IdleTimeout  int
}

type MongoDBConfig struct {
	URI      string
	Database string
}

type RedisConfig struct {
	URI      string
	Password string
	DB       int
}

type JWTConfig struct {
	AccessSecret      string
	RefreshSecret     string
	AccessExpiry      time.Duration
	RefreshExpiry     time.Duration
	MaxDevicesPerUser int
}

type CORSConfig struct {
	AllowedOrigins []string
	AllowedMethods []string
	AllowedHeaders []string
}

type RateLimitConfig struct {
	RequestsPerMinute  int
	MessagesPerHour    int
	ConnectionsPerDay  int
	RegistrationsPerIP int
}

type UploadConfig struct {
	MaxImageSize    int64  // bytes
	MaxVideoSize    int64  // bytes
	MaxVoiceSize    int64  // bytes
	MaxFileSize     int64  // bytes
	StoragePath     string
	AllowedImageExt []string
	AllowedVideoExt []string
	AllowedFileExt  []string
}

// Load reads configuration from file and environment variables
func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./config")
	viper.AddConfigPath(".")

	// Set defaults
	setDefaults()

	// Read config file
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
		// Config file not found, use defaults and env vars
	}

	// Override with environment variables
	viper.AutomaticEnv()
	bindEnvVars()

	config := &Config{
		Environment: viper.GetString("environment"),
		Server: ServerConfig{
			Port:         viper.GetString("server.port"),
			ReadTimeout:  viper.GetInt("server.read_timeout"),
			WriteTimeout: viper.GetInt("server.write_timeout"),
			IdleTimeout:  viper.GetInt("server.idle_timeout"),
		},
		MongoDB: MongoDBConfig{
			URI:      viper.GetString("mongodb.uri"),
			Database: viper.GetString("mongodb.database"),
		},
		Redis: RedisConfig{
			URI:      viper.GetString("redis.uri"),
			Password: viper.GetString("redis.password"),
			DB:       viper.GetInt("redis.db"),
		},
		JWT: JWTConfig{
			AccessSecret:      viper.GetString("jwt.access_secret"),
			RefreshSecret:     viper.GetString("jwt.refresh_secret"),
			AccessExpiry:      viper.GetDuration("jwt.access_expiry"),
			RefreshExpiry:     viper.GetDuration("jwt.refresh_expiry"),
			MaxDevicesPerUser: viper.GetInt("jwt.max_devices_per_user"),
		},
		CORS: CORSConfig{
			AllowedOrigins: viper.GetStringSlice("cors.allowed_origins"),
			AllowedMethods: viper.GetStringSlice("cors.allowed_methods"),
			AllowedHeaders: viper.GetStringSlice("cors.allowed_headers"),
		},
		RateLimit: RateLimitConfig{
			RequestsPerMinute:  viper.GetInt("rate_limit.requests_per_minute"),
			MessagesPerHour:    viper.GetInt("rate_limit.messages_per_hour"),
			ConnectionsPerDay:  viper.GetInt("rate_limit.connections_per_day"),
			RegistrationsPerIP: viper.GetInt("rate_limit.registrations_per_ip"),
		},
		Upload: UploadConfig{
			MaxImageSize:    viper.GetInt64("upload.max_image_size"),
			MaxVideoSize:    viper.GetInt64("upload.max_video_size"),
			MaxVoiceSize:    viper.GetInt64("upload.max_voice_size"),
			MaxFileSize:     viper.GetInt64("upload.max_file_size"),
			StoragePath:     viper.GetString("upload.storage_path"),
			AllowedImageExt: viper.GetStringSlice("upload.allowed_image_ext"),
			AllowedVideoExt: viper.GetStringSlice("upload.allowed_video_ext"),
			AllowedFileExt:  viper.GetStringSlice("upload.allowed_file_ext"),
		},
	}

	// Validate required fields
	if err := validate(config); err != nil {
		return nil, err
	}

	return config, nil
}

func setDefaults() {
	// Environment
	viper.SetDefault("environment", "development")

	// Server
	viper.SetDefault("server.port", "8080")
	viper.SetDefault("server.read_timeout", 30)
	viper.SetDefault("server.write_timeout", 30)
	viper.SetDefault("server.idle_timeout", 120)

	// MongoDB
	viper.SetDefault("mongodb.uri", "mongodb://localhost:27017")
	viper.SetDefault("mongodb.database", "lingualink")

	// Redis
	viper.SetDefault("redis.uri", "localhost:6379")
	viper.SetDefault("redis.password", "")
	viper.SetDefault("redis.db", 0)

	// JWT
	viper.SetDefault("jwt.access_expiry", "15m")
	viper.SetDefault("jwt.refresh_expiry", "720h") // 30 days
	viper.SetDefault("jwt.max_devices_per_user", 5)

	// CORS
	viper.SetDefault("cors.allowed_origins", []string{"*"})
	viper.SetDefault("cors.allowed_methods", []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"})
	viper.SetDefault("cors.allowed_headers", []string{"Authorization", "Content-Type"})

	// Rate Limiting
	viper.SetDefault("rate_limit.requests_per_minute", 100)
	viper.SetDefault("rate_limit.messages_per_hour", 100)
	viper.SetDefault("rate_limit.connections_per_day", 50)
	viper.SetDefault("rate_limit.registrations_per_ip", 5)

	// Upload limits
	viper.SetDefault("upload.max_image_size", 10*1024*1024)       // 10MB
	viper.SetDefault("upload.max_video_size", 50*1024*1024)       // 50MB
	viper.SetDefault("upload.max_voice_size", 10*1024*1024)       // 10MB
	viper.SetDefault("upload.max_file_size", 25*1024*1024)        // 25MB
	viper.SetDefault("upload.storage_path", "./uploads")
	viper.SetDefault("upload.allowed_image_ext", []string{".jpg", ".jpeg", ".png", ".webp", ".gif"})
	viper.SetDefault("upload.allowed_video_ext", []string{".mp4", ".webm", ".mov"})
	viper.SetDefault("upload.allowed_file_ext", []string{".pdf", ".docx", ".txt", ".epub", ".pptx"})
}

func bindEnvVars() {
	// Bind environment variables with prefix LINGUALINK_
	envMappings := map[string]string{
		"LINGUALINK_ENV":              "environment",
		"LINGUALINK_PORT":             "server.port",
		"LINGUALINK_MONGODB_URI":      "mongodb.uri",
		"LINGUALINK_MONGODB_DATABASE": "mongodb.database",
		"LINGUALINK_REDIS_URI":        "redis.uri",
		"LINGUALINK_REDIS_PASSWORD":   "redis.password",
		"LINGUALINK_JWT_ACCESS":       "jwt.access_secret",
		"LINGUALINK_JWT_REFRESH":      "jwt.refresh_secret",
	}

	for env, key := range envMappings {
		if val := os.Getenv(env); val != "" {
			viper.Set(key, val)
		}
	}
}

func validate(cfg *Config) error {
	if cfg.JWT.AccessSecret == "" {
		// Generate default for development
		if cfg.Environment == "development" {
			cfg.JWT.AccessSecret = "dev-access-secret-change-in-production"
			cfg.JWT.RefreshSecret = "dev-refresh-secret-change-in-production"
		} else {
			return fmt.Errorf("JWT secrets are required in production")
		}
	}

	return nil
}
