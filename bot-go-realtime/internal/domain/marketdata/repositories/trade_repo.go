package repositories

import "orionx-marketdata/internal/domain/marketdata/entities"

type TradeRepository interface {
	GetTrades(market string, limit int) ([]entities.Trade, error)
	AddTrade(market string, trade entities.Trade) error
}
