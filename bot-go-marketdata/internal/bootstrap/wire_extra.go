package bootstrap

import (
	"orionx-marketdata/internal/config"
	"orionx-marketdata/internal/domain/marketdata/repository"
)

func wireTradeRepo(cs *config.ConfigService) *repository.TradeMemoryRepo {
	return repository.NewTradeMemoryRepo(cs.GetTradesBufferSize())
}
