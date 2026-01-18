package handler

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestGetChatsHandler(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		defer ctrl.Finish()

		c, w, services := SetupTestContext(ctrl)

		c.Request, _ = http.NewRequest(http.MethodGet, "/chats", nil)

		// Execute
		GetChatsHandler(services)(c)

		// Assert
		assert.Equal(t, http.StatusOK, w.Code)
		// Logic is TODO, so just check it returns 200
	})
}
