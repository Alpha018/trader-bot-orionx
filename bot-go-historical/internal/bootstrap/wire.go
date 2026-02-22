//go:build wireinject
// +build wireinject

package bootstrap

import (
	"orionx-historical/internal/conf"
	"orionx-historical/internal/config"
	"orionx-historical/internal/database"
	"orionx-historical/internal/domain/historical/controller"
	"orionx-historical/internal/domain/historical/provider"
	"orionx-historical/internal/domain/historical/repository"
	"orionx-historical/internal/domain/historical/service"
	"orionx-historical/internal/server"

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

var HistoricalDomainProviderSet = wire.NewSet(
	repository.NewCandleRepo,
	repository.NewTradeRepo,
	provider.NewGalaxyAPI,
	service.NewSyncService,
	controller.NewWorkerController,
	controller.NewHealthHandler,
)

func WireApp(*conf.Bootstrap, log.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(
		ProviderSet,
		HistoricalDomainProviderSet,
	))
}
