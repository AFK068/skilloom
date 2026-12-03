package evolution

import (
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/AFK068/skilloom/evolution/internal/store"
)

type Deps struct {
	fx.In

	DB  store.DB
	Log *zap.Logger
}

type Store struct {
	deps Deps
	log  *zap.Logger
}

func New(d Deps) *Store {
	return &Store{
		deps: d,
		log:  d.Log.Named("evolution store"),
	}
}
