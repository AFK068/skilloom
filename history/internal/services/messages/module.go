package messages

import (
	"go.uber.org/fx"

	"github.com/AFK068/skilloom/history/internal/store"
	historystore "github.com/AFK068/skilloom/history/internal/store/history"
)

var Module = fx.Module(
	"messages",

	fx.Provide(
		func(s *historystore.Store) Store { return s },
		func(tx store.TxManager) TxManager { return tx },
		New,
	),
)
