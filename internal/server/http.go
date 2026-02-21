package server

import (
	"orionx-marketdata/internal/conf"
	"orionx-marketdata/internal/interfaces/http"
	handlers "orionx-marketdata/internal/interfaces/http/public"
	"time"

	khttp "github.com/go-kratos/kratos/v2/transport/http"
)

func NewHTTPServer(c *conf.Server, health *handlers.HealthHandler, markets *handlers.MarketsHandler, ob *handlers.OrderBookHandler, trades *handlers.TradesHandler) *khttp.Server {
	var opts []khttp.ServerOption
	if c.Http.Addr != "" {
		opts = append(opts, khttp.Address(c.Http.Addr))
	}
	if c.Http.Timeout != "" {
		if d, err := time.ParseDuration(c.Http.Timeout); err == nil {
			opts = append(opts, khttp.Timeout(d))
		}
	}
	srv := khttp.NewServer(opts...)
	http.RegisterRoutes(srv, health, markets, ob, trades)
	return srv
}
