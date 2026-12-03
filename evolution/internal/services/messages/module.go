package messages

import (
	"go.uber.org/fx"

	"github.com/AFK068/skilloom/evolution/internal/store"
	evolutionstore "github.com/AFK068/skilloom/evolution/internal/store/evolution"
)

var Module = fx.Module(
	"messages",

	fx.Provide(
		func(s *evolutionstore.Store) Store { return s },
		func(tx store.TxManager) TxManager { return tx },
		New,
	),
)
