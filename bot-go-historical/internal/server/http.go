package server

import (
	"orionx-historical/internal/config"

	khttp "github.com/go-kratos/kratos/v2/transport/http"
)

func NewHTTPServer(cs *config.ConfigService) *khttp.Server {
	var opts []khttp.ServerOption
	if addr := cs.GetServerHttpAddr(); addr != "" {
		opts = append(opts, khttp.Address(addr))
	}

	srv := khttp.NewServer(opts...)
	return srv
}
