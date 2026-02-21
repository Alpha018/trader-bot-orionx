//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package bootstrap

import (
	"orionx-marketdata/internal/application/marketdata/usecases"
	"orionx-marketdata/internal/conf"
	"orionx-marketdata/internal/domain/marketdata/repositories"
	gql "orionx-marketdata/internal/infrastructure/orionx/graphql/public"
	"orionx-marketdata/internal/infrastructure/orionx/rest/public"
	ws "orionx-marketdata/internal/infrastructure/orionx/ws/public"
	"orionx-marketdata/internal/infrastructure/persistence/memory"
	"orionx-marketdata/internal/infrastructure/persistence/postgres"
	handlers "orionx-marketdata/internal/interfaces/http/public"
	"orionx-marketdata/internal/interfaces/worker"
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
	postgres.NewDB,
	postgres.NewCandleRepo,
)

func wireWSClient(c *conf.Orionx, uc *usecases.MarketDataUseCase, logger log.Logger) (*ws.Client, error) {
	return ws.NewClient(c.PusherKey, c.Cluster, c.Markets, uc, logger)
}

func wireGraphQLClient(c *conf.Orionx) *gql.Client {
	return gql.NewGraphQLClient(c.ApiKey, c.SecretKey)
}

func wireRestClient() *public.RestClient {
	return public.NewRestClient()
}

func wireTradeRepo(c *conf.Orionx) *memory.TradeRepo {
	return memory.NewTradeRepo(int(c.Trades.BufferSize))
}

func wireMarketDataUseCase(c *conf.Orionx, obRepo repositories.OrderBookRepository, tradeRepo repositories.TradeRepository) *usecases.MarketDataUseCase {
	return usecases.NewMarketDataUseCase(obRepo, tradeRepo, c.Markets)
}

func wireMarkets(c *conf.Orionx) []string {
	return c.Markets
}

// WireApp init kratos application.
func WireApp(*conf.Server, *conf.Orionx, *conf.Data, log.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(
		ProviderSet,
		RepositoryProviderSet,
		memory.NewOrderBookRepo,
		wire.Bind(new(repositories.OrderBookRepository), new(*memory.OrderBookRepo)),
		wireTradeRepo,
		wire.Bind(new(repositories.TradeRepository), new(*memory.TradeRepo)),

		wireMarketDataUseCase,

		handlers.NewHealthHandler,
		handlers.NewMarketsHandler,
		handlers.NewOrderBookHandler,
		handlers.NewTradesHandler,

		wireWSClient,
		wireRestClient,

		worker.NewCandleWorker,
		wireMarkets,
	))
}
