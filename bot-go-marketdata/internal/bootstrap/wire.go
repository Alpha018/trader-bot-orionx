//go:build wireinject
// +build wireinject

package bootstrap

import (
	"orionx-marketdata/internal/conf"
	"orionx-marketdata/internal/config"
	"orionx-marketdata/internal/database"
	"orionx-marketdata/internal/domain/marketdata/controller"
	"orionx-marketdata/internal/domain/marketdata/provider"
	"orionx-marketdata/internal/domain/marketdata/repository"
	"orionx-marketdata/internal/domain/marketdata/service"
	"orionx-marketdata/internal/server"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	config.NewConfigService,
	database.NewDB,
	server.NewHTTPServer,
	NewApp,
)

var MarketDataDomainProviderSet = wire.NewSet(
	repository.NewOrderBookMemoryRepo,
	repository.NewOrderbookSnapshotDBRepo,
	repository.NewTradeDBRepo,
	wireTradeRepo,
	provider.NewClient,
	service.NewMarketDataService,
	controller.NewHealthHandler,
	controller.NewMarketsHandler,
	controller.NewOrderBookHandler,
	controller.NewTradesHandler,
)

func WireApp(*conf.Bootstrap, log.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(
		ProviderSet,
		MarketDataDomainProviderSet,
	))
}
