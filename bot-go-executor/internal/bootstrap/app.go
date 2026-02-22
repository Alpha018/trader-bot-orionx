package bootstrap

import (
	"context"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
)

func NewApp(logger log.Logger, hs *khttp.Server, gs *grpc.Server, syncWorker *SyncWorker) *kratos.App {
	return kratos.New(
		kratos.Name("orionx-executor"),
		kratos.Version("0.1.0"),
		kratos.Logger(logger),
		kratos.Server(
			hs,
			gs,
		),
		kratos.BeforeStart(func(ctx context.Context) error {
			if err := syncWorker.Start(ctx); err != nil {
				return err
			}
			return nil
		}),
		kratos.BeforeStop(func(ctx context.Context) error {
			return syncWorker.Stop(ctx)
		}),
	)
}
