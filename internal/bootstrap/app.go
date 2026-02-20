package bootstrap

import (
	"context"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	khttp "github.com/go-kratos/kratos/v2/transport/http"

	"orionx-marketdata/internal/infrastructure/orionx/ws"
)

func NewApp(logger log.Logger, hs *khttp.Server, wsClient *ws.Client) *kratos.App {
	return kratos.New(
		kratos.Name("orionx-marketdata"),
		kratos.Version("0.1.0"),
		kratos.Logger(logger),
		kratos.Server(
			hs,
		),
		// Use kratos BeforeStart to wait for WS to be ready, but here we just start the client
		kratos.BeforeStart(func(ctx context.Context) error {
			return wsClient.Start(ctx)
		}),
		kratos.BeforeStop(func(ctx context.Context) error {
			return wsClient.Stop(ctx)
		}),
	)
}
