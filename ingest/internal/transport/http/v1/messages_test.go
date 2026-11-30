package v1_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"github.com/AFK068/skilloom/ingest/internal/domain/message"
	"github.com/AFK068/skilloom/ingest/internal/domain/principal"
	"github.com/AFK068/skilloom/ingest/internal/services/messages"
	v1 "github.com/AFK068/skilloom/ingest/internal/transport/http/v1"
	"github.com/AFK068/skilloom/ingest/internal/transport/http/v1/mock"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func postMessage(svc v1.MessagesService, p *principal.Principal, body string) *httptest.ResponseRecorder {
	r := gin.New()
	group := r.Group("/v1")
	if p != nil {
		group.Use(func(c *gin.Context) {
			c.Set("principal", *p)
			c.Next()
		})
	}
	v1.NewMessagesHandler(v1.MessagesDeps{Messages: svc, Log: zap.NewNop()}).Register(group)

	req := httptest.NewRequest(http.MethodPost, "/v1/messages", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestMessagesHandlerCreate(t *testing.T) {
	t.Parallel()

	p := principal.Principal{
		UserID:  uuid.MustParse("11111111-1111-1111-1111-111111111111"),
		SpaceID: uuid.MustParse("22222222-2222-2222-2222-222222222222"),
	}
	validBody := `{
		"event_id": "33333333-3333-3333-3333-333333333333",
		"harness": "claude",
		"session_id": "sess-1",
		"role": "user",
		"text": "hello world",
		"captured_at": "2026-11-28T12:00:00Z",
		"meta": {"source": "cli"}
	}`
	wantMsg := message.Message{
		EventID:    uuid.MustParse("33333333-3333-3333-3333-333333333333"),
		Harness:    "claude",
		SessionID:  "sess-1",
		Role:       "user",
		Text:       "hello world",
		CapturedAt: time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC),
		Meta:       json.RawMessage(`{"source": "cli"}`),
	}

	t.Run("ok", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		svc := mock.NewMockMessagesService(gomock.NewController(t))
		svc.EXPECT().SaveMessages(gomock.Any(), p, []message.Message{wantMsg}).Return(nil)

		// ACT
		rec := postMessage(svc, &p, validBody)

		// ASSERT
		assert.Equal(t, http.StatusAccepted, rec.Code)
	})

	t.Run("missing principal", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		svc := mock.NewMockMessagesService(gomock.NewController(t))

		// ACT
		rec := postMessage(svc, nil, validBody)

		// ASSERT
		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("invalid body", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		svc := mock.NewMockMessagesService(gomock.NewController(t))

		// ACT
		rec := postMessage(svc, &p, "{")

		// ASSERT
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("invalid message", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		svc := mock.NewMockMessagesService(gomock.NewController(t))
		svc.EXPECT().SaveMessages(gomock.Any(), p, gomock.Any()).Return(messages.ErrInvalidMessage)

		// ACT
		rec := postMessage(svc, &p, validBody)

		// ASSERT
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("internal error", func(t *testing.T) {
		t.Parallel()

		// ARRANGE
		svc := mock.NewMockMessagesService(gomock.NewController(t))
		svc.EXPECT().SaveMessages(gomock.Any(), p, gomock.Any()).Return(errors.New("nats down"))

		// ACT
		rec := postMessage(svc, &p, validBody)

		// ASSERT
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}
