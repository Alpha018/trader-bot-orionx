package server

import (
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/grpc"

	v1 "orionx-executor/api/trading/v1"
	"orionx-executor/internal/config"
	"orionx-executor/internal/domain/trading/controller"
)

func NewGRPCServer(cs *config.ConfigService, trading *controller.TradingHandler, logger log.Logger) *grpc.Server {
	var opts = []grpc.ServerOption{
		grpc.Middleware(
			recovery.Recovery(),
		),
	}
	addr := cs.GetServerGrpcAddr()
	if addr != "" {
		opts = append(opts, grpc.Address(addr))
	}

	srv := grpc.NewServer(opts...)
	v1.RegisterTradingExecutorServer(srv, trading)
	return srv
}
