package config

import (
	"orionx-historical/internal/conf"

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
	return ":8000"
}

func (c *ConfigService) GetDatabaseSource() string {
	if c.bootstrap.Data != nil && c.bootstrap.Data.Database != nil {
		return c.bootstrap.Data.Database.Source
	}
	return ""
}

func (c *ConfigService) GetMarkets() []string {
	if c.bootstrap.Orionx != nil {
		return c.bootstrap.Orionx.Markets
	}
	return []string{}
}

func (c *ConfigService) GetGalaxyTradesURL() string {
	return "https://trades.galaxy.orionx.com/trades"
}

func (c *ConfigService) GetOrionxGraphQLURL() string {
	return "https://api2.orionx.com/graphql"
}

func (c *ConfigService) GetDefaultUserAgent() string {
	return "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
}

func (c *ConfigService) GetDefaultOrigin() string {
	return "https://orionx.com"
}

func (c *ConfigService) GetDefaultFingerprint() string {
	return "1234"
}
