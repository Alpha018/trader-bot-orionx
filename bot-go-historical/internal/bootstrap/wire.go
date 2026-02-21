//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package bootstrap

import (
	"orionx-marketdata/internal/conf"
	"orionx-marketdata/internal/domain/marketdata/repositories"
	public4 "orionx-marketdata/internal/infrastructure/orionx/rest/public"
	"orionx-marketdata/internal/infrastructure/persistence/postgres"
	"orionx-marketdata/internal/interfaces/worker"
	"orionx-marketdata/internal/server"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
	"gorm.io/gorm"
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
	wirePersistedTradeRepo,
	wire.Bind(new(repositories.TradeRepository), new(*postgres.PersistedTradeRepo)),
)

func wireRestClient() *public4.RestClient {
	return public4.NewRestClient()
}

func wirePersistedTradeRepo(db *gorm.DB) *postgres.PersistedTradeRepo {
	return postgres.NewPersistedTradeRepo(db)
}

func wireMarkets(c *conf.Orionx) []string {
	return c.Markets
}

// WireApp init kratos application.
func WireApp(*conf.Server, *conf.Orionx, *conf.Data, log.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(
		ProviderSet,
		RepositoryProviderSet,

		wireRestClient,

		worker.NewMarketDataWorker,
		wireMarkets,
	))
}
