package server

import (
	"orionx-marketdata/internal/config"
	"orionx-marketdata/internal/domain/marketdata/controller"

	khttp "github.com/go-kratos/kratos/v2/transport/http"
)

func RegisterRoutes(srv *khttp.Server, health *controller.HealthHandler, markets *controller.MarketsHandler, ob *controller.OrderBookHandler, trades *controller.TradesHandler) {
	route := srv.Route("/")
	route.GET("/health", health.Check)
	route.GET("/markets", markets.List)
	route.GET("/orderbook/{market}", ob.Get)
	route.GET("/trades/{market}", trades.Get)
}

func NewHTTPServer(cs *config.ConfigService, health *controller.HealthHandler, markets *controller.MarketsHandler, ob *controller.OrderBookHandler, trades *controller.TradesHandler) *khttp.Server {
	var opts []khttp.ServerOption
	addr := cs.GetServerHttpAddr()
	if addr != "" {
		opts = append(opts, khttp.Address(addr))
	}
	srv := khttp.NewServer(opts...)
	RegisterRoutes(srv, health, markets, ob, trades)
	return srv
}
