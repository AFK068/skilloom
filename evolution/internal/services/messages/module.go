package messages

import (
	"go.uber.org/fx"

	"github.com/AFK068/skilloom/evolution/internal/store"
	messagesstore "github.com/AFK068/skilloom/evolution/internal/store/messages"
)

var Module = fx.Module(
	"messages",

	fx.Provide(
		func(s *messagesstore.Store) Store { return s },
		func(tx store.TxManager) TxManager { return tx },
		New,
	),
)
