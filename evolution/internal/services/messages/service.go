package messages

import (
	"context"

	"go.uber.org/fx"
	"go.uber.org/zap"

	domain "github.com/AFK068/skilloom/evolution/internal/domain/messages"
)

//go:generate go tool mockgen -source=$GOFILE -destination=mock/service_mock.go -package=mock

type Store interface {
	CreateSessions(ctx context.Context, sessions []domain.Session) ([]domain.Session, error)
	CreateMessages(ctx context.Context, msgs []domain.Message) error
}

type TxManager interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type Deps struct {
	fx.In

	Store Store
	Tx    TxManager
	Log   *zap.Logger
}

type Service struct {
	deps Deps
	log  *zap.Logger
}

func New(d Deps) *Service {
	return &Service{
		deps: d,
		log:  d.Log.Named("messages service"),
	}
}
