package config

import (
	"orionx-executor/internal/conf"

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
	return ":8003"
}

func (c *ConfigService) GetServerGrpcAddr() string {
	if c.bootstrap.Server != nil && c.bootstrap.Server.Grpc != nil {
		return c.bootstrap.Server.Grpc.Addr
	}
	return ":9000"
}

func (c *ConfigService) GetDatabaseSource() string {
	if c.bootstrap.Data != nil && c.bootstrap.Data.Database != nil {
		return c.bootstrap.Data.Database.Source
	}
	return ""
}

func (c *ConfigService) GetApiKey() string {
	if c.bootstrap.Orionx != nil {
		return c.bootstrap.Orionx.ApiKey
	}
	return ""
}

func (c *ConfigService) GetSecretKey() string {
	if c.bootstrap.Orionx != nil {
		return c.bootstrap.Orionx.SecretKey
	}
	return ""
}
