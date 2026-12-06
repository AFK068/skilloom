package messages_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/suite"
	"go.uber.org/zap"

	domain "github.com/AFK068/skilloom/evolution/internal/domain/messages"
	"github.com/AFK068/skilloom/evolution/internal/store/messages"
	"github.com/AFK068/skilloom/evolution/internal/testcontainer"
)

type StoreSuite struct {
	suite.Suite
	pg    *testcontainer.Postgres
	store *messages.Store
}

func TestStoreSuite(t *testing.T) {
	suite.Run(t, new(StoreSuite))
}

func (s *StoreSuite) SetupSuite() {
	pg, err := testcontainer.StartPostgres(context.Background())
	s.Require().NoError(err)

	s.pg = pg
	s.store = messages.New(messages.Deps{
		DB:  pg.Client,
		Log: zap.NewNop(),
	})
}

func (s *StoreSuite) TearDownSuite() {
	if s.pg != nil {
		s.Require().NoError(s.pg.Close(context.Background()))
	}
}

func (s *StoreSuite) SetupSubTest() {
	s.Require().NoError(s.pg.Truncate(s.T().Context(), "messages", "sessions"))
}

func (s *StoreSuite) messages() []domain.Message {
	s.T().Helper()

	rows, err := s.pg.Client.Query(
		s.T().Context(),
		`SELECT event_id, session_id, role, text, captured_at
		 FROM messages
		 ORDER BY captured_at, event_id`,
	)
	s.Require().NoError(err)

	got, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Message, error) {
		var m domain.Message
		if err := row.Scan(&m.EventID, &m.SessionID, &m.Role, &m.Text, &m.CapturedAt); err != nil {
			return domain.Message{}, err
		}
		return m, nil
	})
	s.Require().NoError(err)
	return got
}
