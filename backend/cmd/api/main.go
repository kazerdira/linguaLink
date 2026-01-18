package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lingualink/backend/config"
	"github.com/lingualink/backend/internal/infrastructure/http/gin/handler"
	"github.com/lingualink/backend/internal/infrastructure/http/gin/middleware"
	"github.com/lingualink/backend/internal/infrastructure/persistence/mongodb"
	"github.com/lingualink/backend/internal/infrastructure/persistence/redis"
	"github.com/lingualink/backend/internal/infrastructure/websocket"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Set Gin mode
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize MongoDB connection
	mongoClient, err := mongodb.NewClient(cfg.MongoDB.URI)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	// defer mongoClient.Disconnect(context.Background()) // Removed defer, handled explicitly on shutdown

	db := mongoClient.Database(cfg.MongoDB.Database)

	// Initialize Redis connection
	redisClient, err := redis.NewClient(cfg.Redis.URI)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	// defer redisClient.Close() // Removed defer, handled explicitly on shutdown

	// Initialize WebSocket hub
	wsHub := websocket.NewHub(redisClient)
	go wsHub.Run()

	// Initialize repositories
	repos := mongodb.NewRepositories(db)

	// Initialize services
	services := initServices(repos, redisClient, wsHub, cfg)

	// Initialize HTTP router
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.Logger())
	router.Use(middleware.CORS(cfg.CORS.AllowedOrigins))

	// Setup routes
	handler.SetupRoutes(router, services, wsHub, cfg)

	// Create HTTP server
	server := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
		IdleTimeout:  time.Duration(cfg.Server.IdleTimeout) * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Printf("🚀 Server starting on port %s", cfg.Server.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited gracefully")
}

func initServices(repos *mongodb.Repositories, redisClient *redis.Client, wsHub *websocket.Hub, cfg *config.Config) *handler.Services {
	// Services will be initialized here as we build them
	return handler.NewServices(repos, redisClient, wsHub, cfg)
}
