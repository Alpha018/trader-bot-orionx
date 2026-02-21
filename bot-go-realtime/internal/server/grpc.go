package server

import (
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/grpc"

	v1 "orionx-marketdata/api/trading/v1"
	"orionx-marketdata/internal/conf"
	igrpc "orionx-marketdata/internal/interfaces/grpc"
)

// NewGRPCServer new a gRPC server.
func NewGRPCServer(c *conf.Server, trading *igrpc.TradingService, logger log.Logger) *grpc.Server {
	var opts = []grpc.ServerOption{
		grpc.Middleware(
			recovery.Recovery(),
		),
	}
	if c.Grpc != nil && c.Grpc.Addr != "" {
		opts = append(opts, grpc.Address(c.Grpc.Addr))
	}
	if c.Grpc != nil && c.Grpc.Timeout != nil {
		opts = append(opts, grpc.Timeout(c.Grpc.Timeout.AsDuration()))
	}
	srv := grpc.NewServer(opts...)
	v1.RegisterTradingExecutorServer(srv, trading)
	return srv
}
