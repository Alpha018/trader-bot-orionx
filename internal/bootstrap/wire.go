//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package bootstrap

import (
	"orionx-marketdata/internal/application/marketdata/usecases"
	"orionx-marketdata/internal/conf"
	"orionx-marketdata/internal/domain/marketdata/repositories"
	"orionx-marketdata/internal/infrastructure/orionx/ws"
	"orionx-marketdata/internal/infrastructure/persistence/memory"
	"orionx-marketdata/internal/interfaces/http/handlers"
	"orionx-marketdata/internal/server"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
)

// ProviderSet is bootstrap providers.
var ProviderSet = wire.NewSet(
	server.NewHTTPServer,
	NewApp,
)

// RepositoryProviderSet
var RepositoryProviderSet = wire.NewSet(
	memory.NewOrderBookRepo,
	wire.Bind(new(repositories.OrderBookRepository), new(*memory.OrderBookRepo)),
	memory.NewTradeRepo,
	wire.Bind(new(repositories.TradeRepository), new(*memory.TradeRepo)),
)

func wireWSClient(c *conf.Orionx, uc *usecases.MarketDataUseCase, logger log.Logger) (*ws.Client, error) {
	return ws.NewClient(c.PusherKey, c.Cluster, c.Markets, uc, logger)
}

func wireTradeRepo(c *conf.Orionx) *memory.TradeRepo {
	return memory.NewTradeRepo(int(c.Trades.BufferSize))
}

// WireApp init kratos application.
func WireApp(*conf.Server, *conf.Orionx, log.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(
		ProviderSet,
		RepositoryProviderSet,
		wireTradeRepo, // overrides memory.NewTradeRepo to pass size

		usecases.NewMarketDataUseCase,

		func(c *conf.Orionx, obRepo repositories.OrderBookRepository, tradeRepo repositories.TradeRepository) *usecases.MarketDataUseCase {
			return usecases.NewMarketDataUseCase(obRepo, tradeRepo, c.Markets)
		},

		handlers.NewHealthHandler,
		handlers.NewMarketsHandler,
		handlers.NewOrderBookHandler,
		handlers.NewTradesHandler,

		wireWSClient,
	))
}
