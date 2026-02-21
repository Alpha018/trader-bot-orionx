package bootstrap

import (
	"context"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	khttp "github.com/go-kratos/kratos/v2/transport/http"

	ws "orionx-marketdata/internal/infrastructure/orionx/ws/public"
)

func NewApp(logger log.Logger, hs *khttp.Server, gs *grpc.Server, wsClient *ws.Client, syncWorker *SyncWorker) *kratos.App {
	return kratos.New(
		kratos.Name("orionx-marketdata"),
		kratos.Version("0.1.0"),
		kratos.Logger(logger),
		kratos.Server(
			hs,
			gs,
		),
		// Use kratos BeforeStart to wait for WS to be ready, but here we just start the client
		kratos.BeforeStart(func(ctx context.Context) error {
			if err := wsClient.Start(ctx); err != nil {
				return err
			}
			if err := syncWorker.Start(ctx); err != nil {
				return err
			}
			return nil
		}),
		kratos.BeforeStop(func(ctx context.Context) error {
			_ = syncWorker.Stop(ctx)
			return wsClient.Stop(ctx)
		}),
	)
}
