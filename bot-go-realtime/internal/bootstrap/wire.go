//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package bootstrap

import (
	"orionx-marketdata/internal/application/marketdata/usecases"
	"orionx-marketdata/internal/application/trading/usecases"
	"orionx-marketdata/internal/conf"
	"orionx-marketdata/internal/domain/marketdata/repositories"
	"orionx-marketdata/internal/infrastructure/orionx/graphql/private"
	gql "orionx-marketdata/internal/infrastructure/orionx/graphql/public"
	"orionx-marketdata/internal/infrastructure/orionx/rest/public"
	ws "orionx-marketdata/internal/infrastructure/orionx/ws/public"
	"orionx-marketdata/internal/infrastructure/persistence/memory"
	"orionx-marketdata/internal/infrastructure/persistence/postgres"
	"orionx-marketdata/internal/interfaces/grpc"
	handlers "orionx-marketdata/internal/interfaces/http/public"
	"orionx-marketdata/internal/server"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
	"gorm.io/gorm"
)

// ProviderSet is bootstrap providers.
var ProviderSet = wire.NewSet(
	server.NewHTTPServer,
	server.NewGRPCServer,
	grpc.NewTradingService,
	wirePrivateClient,
	usecases.NewAccountSyncUseCase,
	NewSyncWorker,
	NewApp,
)

// RepositoryProviderSet
var RepositoryProviderSet = wire.NewSet(
	postgres.NewDB,
	postgres.NewCandleRepo,
	postgres.NewAccountRepo,
)

func wireWSClient(c *conf.Orionx, uc *usecases.MarketDataUseCase, logger log.Logger) (*ws.Client, error) {
	return ws.NewClient(c.PusherKey, c.Cluster, c.Markets, uc, logger)
}

func wireGraphQLClient(c *conf.Orionx) *gql.Client {
	return gql.NewGraphQLClient(c.ApiKey, c.SecretKey)
}

func wirePrivateClient(c *conf.Orionx) *private.Client {
	return private.NewPrivateClient(c.ApiKey, c.SecretKey)
}

func wireRestClient() *public.RestClient {
	return public.NewRestClient()
}

func wireTradeRepo(c *conf.Orionx) *memory.TradeRepo {
	return memory.NewTradeRepo(int(c.Trades.BufferSize))
}

func wirePersistedTradeRepo(db *gorm.DB) *postgres.PersistedTradeRepo {
	return postgres.NewPersistedTradeRepo(db)
}

func wireMarketDataUseCase(c *conf.Orionx, obRepo repositories.OrderBookRepository, memTradeRepo *memory.TradeRepo, dbTradeRepo *postgres.PersistedTradeRepo) *usecases.MarketDataUseCase {
	return usecases.NewMarketDataUseCase(obRepo, memTradeRepo, dbTradeRepo, c.Markets)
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
		wirePersistedTradeRepo,
		wireMarketDataUseCase,

		handlers.NewHealthHandler,
		handlers.NewMarketsHandler,
		handlers.NewOrderBookHandler,
		handlers.NewTradesHandler,

		wireWSClient,
		wireRestClient,

		wireMarkets,
	))
}
