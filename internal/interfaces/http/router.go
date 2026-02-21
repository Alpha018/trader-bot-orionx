package http

import (
	handlers "orionx-marketdata/internal/interfaces/http/public"

	"github.com/go-kratos/kratos/v2/transport/http"
)

func RegisterRoutes(srv *http.Server, health *handlers.HealthHandler, markets *handlers.MarketsHandler, ob *handlers.OrderBookHandler, trades *handlers.TradesHandler) {
	route := srv.Route("/")
	route.GET("/health", health.Check)
	route.GET("/markets", markets.List)
	route.GET("/orderbook/{market}", ob.Get)
	route.GET("/trades/{market}", trades.Get)
}
