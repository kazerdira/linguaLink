package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/lingualink/backend/internal/domain/entity"
	mocks "github.com/lingualink/backend/internal/mocks"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.uber.org/mock/gomock"
)

func TestGetProfile(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	c, w, svc := SetupTestContext(ctrl)
	mockUserRepo := svc.Repos.Users.(*mocks.MockUserRepository)

	userID := primitive.NewObjectID()
	user := &entity.User{
		ID:          userID,
		Username:    "testuser",
		Email:       "test@example.com",
		DisplayName: "Test User",
	}

	// Setup context with authenticated user
	c.Set("user_id", userID)
	c.Request = httptest.NewRequest(http.MethodGet, "/profile", nil)

	// Expectation
	mockUserRepo.EXPECT().GetByID(gomock.Any(), userID).Return(user, nil)

	// Execute
	handler := GetProfileHandler(svc)
	handler(c)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(t, err)

	userData := response["user"].(map[string]interface{})
	assert.Equal(t, "testuser", userData["username"])
}

func TestUpdateProfile(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	c, w, svc := SetupTestContext(ctrl)
	mockUserRepo := svc.Repos.Users.(*mocks.MockUserRepository)

	userID := primitive.NewObjectID()
	user := &entity.User{
		ID:          userID,
		Username:    "testuser",
		DisplayName: "Old Name",
	}

	// Payload
	reqBody := map[string]interface{}{
		"display_name": "New Name",
		"bio":          "New Bio",
		"location": map[string]string{
			"country":  "Test Country",
			"timezone": "UTC",
		},
	}
	bodyBytes, _ := json.Marshal(reqBody)
	c.Request = httptest.NewRequest(http.MethodPut, "/profile", bytes.NewBuffer(bodyBytes))
	c.Set("user_id", userID)

	// Expectations
	mockUserRepo.EXPECT().GetByID(gomock.Any(), userID).Return(user, nil)
	mockUserRepo.EXPECT().Update(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx interface{}, u *entity.User) error {
		assert.Equal(t, "New Name", u.DisplayName)
		assert.Equal(t, "New Bio", u.Bio)
		assert.Equal(t, "Test Country", u.Location.Country)
		return nil
	})

	// Execute
	handler := UpdateProfileHandler(svc)
	handler(c)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestSearchUsers(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	c, w, svc := SetupTestContext(ctrl)
	mockUserRepo := svc.Repos.Users.(*mocks.MockUserRepository)

	users := []*entity.User{
		{Username: "user1"},
		{Username: "user2"},
	}

	c.Request = httptest.NewRequest(http.MethodGet, "/users/search?q=test", nil)
	// Only need query param 'q'

	// Expectations
	mockUserRepo.EXPECT().Search(gomock.Any(), "test", 20, 0).Return(users, int64(2), nil)

	// Execute
	handler := SearchUsersHandler(svc)
	handler(c)

	// Assert
	assert.Equal(t, http.StatusOK, w.Code)
	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, float64(2), response["count"])
}
