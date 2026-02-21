package bootstrap

import (
	"context"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	khttp "github.com/go-kratos/kratos/v2/transport/http"

	"orionx-marketdata/internal/interfaces/worker"
)

func NewApp(logger log.Logger, hs *khttp.Server, marketDataWorker *worker.MarketDataWorker) *kratos.App {
	return kratos.New(
		kratos.Name("orionx-marketdata"),
		kratos.Version("0.1.0"),
		kratos.Logger(logger),
		kratos.Server(
			hs,
		),
		// Start the worker for historical data fetching
		kratos.BeforeStart(func(ctx context.Context) error {
			return marketDataWorker.Start(ctx)
		}),
		kratos.BeforeStop(func(ctx context.Context) error {
			return marketDataWorker.Stop(ctx)
		}),
	)
}
