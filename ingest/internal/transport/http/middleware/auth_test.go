package middleware_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"github.com/AFK068/skilloom/ingest/internal/domain/principal"
	"github.com/AFK068/skilloom/ingest/internal/services/auth"
	"github.com/AFK068/skilloom/ingest/internal/transport/http/middleware"
	"github.com/AFK068/skilloom/ingest/internal/transport/http/middleware/mock"
)

func TestAuthHandle(t *testing.T) {
	t.Parallel()

	t.Run("ok", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		want := principal.Principal{
			UserID:  uuid.MustParse("11111111-1111-1111-1111-111111111111"),
			SpaceID: uuid.MustParse("22222222-2222-2222-2222-222222222222"),
		}
		authenticator := mock.NewMockAuthenticator(gomock.NewController(t))
		authenticator.EXPECT().Authenticate(gomock.Any(), "secret-token").Return(want, nil)
		mw := middleware.NewAuth(middleware.AuthDeps{Auth: authenticator, Log: zap.NewNop()})

		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodGet, "/test", http.NoBody)
		c.Request.Header.Set("Authorization", "Bearer secret-token")

		// ACT
		mw.Handle(c)

		// ASSERT
		got, ok := middleware.Principal(c)
		assert.False(t, c.IsAborted())
		assert.True(t, ok)
		assert.Equal(t, want, got)
	})

	t.Run("missing or invalid header", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		authenticator := mock.NewMockAuthenticator(gomock.NewController(t))
		mw := middleware.NewAuth(middleware.AuthDeps{Auth: authenticator, Log: zap.NewNop()})

		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodGet, "/test", http.NoBody)

		// ACT
		mw.Handle(c)

		// ASSERT
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		assert.True(t, c.IsAborted())
	})

	t.Run("invalid token", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		authenticator := mock.NewMockAuthenticator(gomock.NewController(t))
		authenticator.EXPECT().
			Authenticate(gomock.Any(), "bad-token").
			Return(principal.Principal{}, auth.ErrUnauthorized)
		mw := middleware.NewAuth(middleware.AuthDeps{Auth: authenticator, Log: zap.NewNop()})

		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodGet, "/test", http.NoBody)
		c.Request.Header.Set("Authorization", "Bearer bad-token")

		// ACT
		mw.Handle(c)

		// ASSERT
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
		assert.True(t, c.IsAborted())
	})

	t.Run("internal error", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		authenticator := mock.NewMockAuthenticator(gomock.NewController(t))
		authenticator.EXPECT().
			Authenticate(gomock.Any(), "secret-token").
			Return(principal.Principal{}, errors.New("redis down"))
		mw := middleware.NewAuth(middleware.AuthDeps{Auth: authenticator, Log: zap.NewNop()})

		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodGet, "/test", http.NoBody)
		c.Request.Header.Set("Authorization", "Bearer secret-token")

		// ACT
		mw.Handle(c)

		// ASSERT
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
		assert.True(t, c.IsAborted())
	})
}
