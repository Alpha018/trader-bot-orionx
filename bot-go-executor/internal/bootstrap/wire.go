//go:build wireinject
// +build wireinject

package bootstrap

import (
	"orionx-executor/internal/conf"
	"orionx-executor/internal/config"
	"orionx-executor/internal/database"
	"orionx-executor/internal/domain/trading/controller"
	"orionx-executor/internal/domain/trading/provider"
	"orionx-executor/internal/domain/trading/repository"
	"orionx-executor/internal/domain/trading/service"
	"orionx-executor/internal/server"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	config.NewConfigService,
	database.NewDB,
	server.NewHTTPServer,
	server.NewGRPCServer,
	NewApp,
)

var TradingDomainProviderSet = wire.NewSet(
	repository.NewAccountDBRepo,
	provider.NewOrionxPrivateClient,
	service.NewAccountSyncService,
	NewSyncWorker,
	controller.NewTradingHandler,
	controller.NewHealthHandler,
)

func WireApp(*conf.Bootstrap, log.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(
		ProviderSet,
		TradingDomainProviderSet,
	))
}
