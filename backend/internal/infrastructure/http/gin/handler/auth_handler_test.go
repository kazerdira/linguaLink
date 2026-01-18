package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/lingualink/backend/internal/domain/entity"
	mocks "github.com/lingualink/backend/internal/mocks"
	"github.com/lingualink/backend/internal/pkg/utils"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/mock/gomock"
)

func TestRegisterHandler(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		c, w, services := SetupTestContext(ctrl)

		req := RegisterRequest{
			Username: "testuser",
			Email:    "test@example.com",
			Password: "Password123!",
		}

		jsonBytes, _ := json.Marshal(req)
		c.Request, _ = http.NewRequest(http.MethodPost, "/auth/register", bytes.NewBuffer(jsonBytes))
		c.Request.Header.Set("Content-Type", "application/json")

		mockUserRepo := services.Repos.Users.(*mocks.MockUserRepository)
		mockAuthRepo := services.Repos.Auth.(*mocks.MockAuthRepository)

		// Expectations
		mockUserRepo.EXPECT().ExistsByEmail(gomock.Any(), req.Email).Return(false, nil)
		mockUserRepo.EXPECT().ExistsByUsername(gomock.Any(), req.Username).Return(false, nil)
		mockUserRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)
		mockAuthRepo.EXPECT().CreateEmailVerification(gomock.Any(), gomock.Any()).Return(nil)

		// Execute
		RegisterHandler(services)(c)

		// Assert
		assert.Equal(t, http.StatusCreated, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, "Registration successful. Please verify your email.", response["message"])
		assert.NotEmpty(t, response["user_id"])
		// Since we are in test mode (environment: test), code might not be returned depending on logic.
		// Logic checked: if svc.Config.Environment == "development". Test config has "test".
	})

	t.Run("Invalid Payload", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		c, w, services := SetupTestContext(ctrl)

		req := RegisterRequest{
			Username: "tu", // Too short
			Email:    "invalid-email",
			Password: "123", // Too short
		}

		jsonBytes, _ := json.Marshal(req)
		c.Request, _ = http.NewRequest(http.MethodPost, "/auth/register", bytes.NewBuffer(jsonBytes))

		// Execute
		RegisterHandler(services)(c)

		// Assert
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("Email Already Exists", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		c, w, services := SetupTestContext(ctrl)

		req := RegisterRequest{
			Username: "testuser",
			Email:    "existing@example.com",
			Password: "Password123!",
		}

		jsonBytes, _ := json.Marshal(req)
		c.Request, _ = http.NewRequest(http.MethodPost, "/auth/register", bytes.NewBuffer(jsonBytes))

		mockUserRepo := services.Repos.Users.(*mocks.MockUserRepository)

		// Expectations
		mockUserRepo.EXPECT().ExistsByEmail(gomock.Any(), req.Email).Return(true, nil)

		// Execute
		RegisterHandler(services)(c)

		// Assert
		assert.Equal(t, http.StatusConflict, w.Code)
	})

	t.Run("Database Error", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		c, w, services := SetupTestContext(ctrl)

		req := RegisterRequest{
			Username: "testuser",
			Email:    "test@example.com",
			Password: "Password123!",
		}

		jsonBytes, _ := json.Marshal(req)
		c.Request, _ = http.NewRequest(http.MethodPost, "/auth/register", bytes.NewBuffer(jsonBytes))

		mockUserRepo := services.Repos.Users.(*mocks.MockUserRepository)

		// Expectations
		mockUserRepo.EXPECT().ExistsByEmail(gomock.Any(), req.Email).Return(false, errors.New("db error"))

		// Execute
		RegisterHandler(services)(c)

		// Assert
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

func TestLoginHandler(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		c, w, services := SetupTestContext(ctrl)

		// Setup test password
		password := "Password123!"
		hashedPassword, _ := utils.HashPassword(password)

		user := &entity.User{
			ID:            primitive.NewObjectID(),
			Email:         "test@example.com",
			Username:      "testuser",
			PasswordHash:  hashedPassword,
			EmailVerified: true,
			AccountStatus: entity.AccountStatusActive,
		}

		req := LoginRequest{
			Email:      "test@example.com",
			Password:   password,
			DeviceID:   "device-123",
			DeviceType: "android",
		}

		jsonBytes, _ := json.Marshal(req)
		c.Request, _ = http.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer(jsonBytes))
		c.Request.Header.Set("Content-Type", "application/json")
		c.Request.RemoteAddr = "127.0.0.1:12345"

		mockUserRepo := services.Repos.Users.(*mocks.MockUserRepository)
		mockAuthRepo := services.Repos.Auth.(*mocks.MockAuthRepository)

		// Expectations
		mockUserRepo.EXPECT().GetByEmail(gomock.Any(), req.Email).Return(user, nil)
		mockAuthRepo.EXPECT().CountActiveRefreshTokens(gomock.Any(), user.ID).Return(int64(0), nil)
		mockAuthRepo.EXPECT().CreateRefreshToken(gomock.Any(), gomock.Any()).Return(nil)
		mockUserRepo.EXPECT().UpdateLastActive(gomock.Any(), user.ID).Return(nil)

		// Execute
		LoginHandler(services)(c)

		// Assert
		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.NotNil(t, response["tokens"])
		assert.NotNil(t, response["user"])
	})

	t.Run("Invalid Credentials", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		c, w, services := SetupTestContext(ctrl)

		req := LoginRequest{
			Email:      "test@example.com",
			Password:   "WrongPass",
			DeviceID:   "device-123",
			DeviceType: "android",
		}

		jsonBytes, _ := json.Marshal(req)
		c.Request, _ = http.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer(jsonBytes))

		mockUserRepo := services.Repos.Users.(*mocks.MockUserRepository)

		// Expectations
		mockUserRepo.EXPECT().GetByEmail(gomock.Any(), req.Email).Return(nil, mongo.ErrNoDocuments) // User not found

		// Execute
		LoginHandler(services)(c)

		// Assert
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}
