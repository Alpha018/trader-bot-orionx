package server

import (
	"orionx-executor/internal/config"
	"orionx-executor/internal/domain/trading/controller"

	khttp "github.com/go-kratos/kratos/v2/transport/http"
)

func RegisterRoutes(srv *khttp.Server, health *controller.HealthHandler) {
	route := srv.Route("/")
	route.GET("/health", health.Check)
}

func NewHTTPServer(cs *config.ConfigService, health *controller.HealthHandler) *khttp.Server {
	var opts []khttp.ServerOption
	addr := cs.GetServerHttpAddr()
	if addr != "" {
		opts = append(opts, khttp.Address(addr))
	}
	srv := khttp.NewServer(opts...)
	RegisterRoutes(srv, health)
	return srv
}
