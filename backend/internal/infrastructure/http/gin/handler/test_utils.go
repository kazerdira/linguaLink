package handler

import (
	"net/http/httptest"

	"github.com/gin-gonic/gin"
	"github.com/lingualink/backend/config"
	"github.com/lingualink/backend/internal/infrastructure/persistence/mongodb"
	mocks "github.com/lingualink/backend/internal/mocks"
	"github.com/lingualink/backend/internal/pkg/utils"
	"go.uber.org/mock/gomock"
)

// SetupTestContext sets up the Gin engine and mocked services for testing
func SetupTestContext(ctrl *gomock.Controller) (*gin.Context, *httptest.ResponseRecorder, *Services) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Mock repositories
	mockUserRepo := mocks.NewMockUserRepository(ctrl)
	mockAuthRepo := mocks.NewMockAuthRepository(ctrl)
	mockChatRepo := mocks.NewMockChatRepository(ctrl)
	mockGroupRepo := mocks.NewMockGroupRepository(ctrl)
	mockConnRepo := mocks.NewMockConnectionRepository(ctrl)

	// Create JWT Manager
	jwtManager := utils.NewJWTManager("access_secret", "refresh_secret", 15, 60)

	// Config
	cfg := &config.Config{
		Environment: "test",
		JWT: config.JWTConfig{
			AccessSecret:      "access_secret",
			RefreshSecret:     "refresh_secret",
			AccessExpiry:      15,
			RefreshExpiry:     60,
			MaxDevicesPerUser: 5,
		},
	}

	services := &Services{
		Repos: &mongodb.Repositories{
			Users:       mockUserRepo,
			Auth:        mockAuthRepo,
			Chats:       mockChatRepo,
			Groups:      mockGroupRepo,
			Connections: mockConnRepo,
		},
		JWTManager: jwtManager,
		Config:     cfg,
		// Redis and WSHub can be nil for basic handler tests
	}

	return c, w, services
}
