package server

import (
	"orionx-historical/internal/config"

	"orionx-historical/internal/domain/historical/controller"

	khttp "github.com/go-kratos/kratos/v2/transport/http"
)

func NewHTTPServer(cs *config.ConfigService, healthHandler *controller.HealthHandler) *khttp.Server {
	var opts []khttp.ServerOption
	if addr := cs.GetServerHttpAddr(); addr != "" {
		opts = append(opts, khttp.Address(addr))
	}

	srv := khttp.NewServer(opts...)

	srv.Route("/").GET("/health", healthHandler.Check)

	return srv
}
