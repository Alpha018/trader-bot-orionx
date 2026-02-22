package bootstrap

import (
	"context"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	khttp "github.com/go-kratos/kratos/v2/transport/http"

	"orionx-marketdata/internal/domain/marketdata/provider"
)

func NewApp(logger log.Logger, hs *khttp.Server, wsClient *provider.Client) *kratos.App {
	return kratos.New(
		kratos.Name("orionx-marketdata"),
		kratos.Version("0.1.0"),
		kratos.Logger(logger),
		kratos.Server(
			hs,
		),
		kratos.BeforeStart(func(ctx context.Context) error {
			if err := wsClient.Start(ctx); err != nil {
				return err
			}
			return nil
		}),
		kratos.BeforeStop(func(ctx context.Context) error {
			return wsClient.Stop(ctx)
		}),
	)
}
