package config

import (
	"orionx-marketdata/internal/conf"

	"github.com/go-kratos/kratos/v2/log"
)

type ConfigService struct {
	bootstrap *conf.Bootstrap
	log       *log.Helper
}

func NewConfigService(bootstrap *conf.Bootstrap, logger log.Logger) *ConfigService {
	return &ConfigService{
		bootstrap: bootstrap,
		log:       log.NewHelper(log.With(logger, "module", "config")),
	}
}

func (c *ConfigService) GetServerHttpAddr() string {
	if c.bootstrap.Server != nil && c.bootstrap.Server.Http != nil {
		return c.bootstrap.Server.Http.Addr
	}
	return ":8002"
}

func (c *ConfigService) GetDatabaseSource() string {
	if c.bootstrap.Data != nil && c.bootstrap.Data.Database != nil {
		return c.bootstrap.Data.Database.Source
	}
	return ""
}

func (c *ConfigService) GetPusherKey() string {
	if c.bootstrap.Orionx != nil {
		return c.bootstrap.Orionx.PusherKey
	}
	return ""
}

func (c *ConfigService) GetCluster() string {
	if c.bootstrap.Orionx != nil {
		return c.bootstrap.Orionx.Cluster
	}
	return ""
}

func (c *ConfigService) GetMarkets() []string {
	if c.bootstrap.Orionx != nil {
		return c.bootstrap.Orionx.Markets
	}
	return []string{}
}

func (c *ConfigService) GetTradesBufferSize() int {
	if c.bootstrap.Orionx != nil && c.bootstrap.Orionx.Trades != nil {
		return int(c.bootstrap.Orionx.Trades.BufferSize)
	}
	return 100
}
