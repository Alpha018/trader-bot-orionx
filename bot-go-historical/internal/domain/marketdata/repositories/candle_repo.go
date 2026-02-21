package repositories

import (
	"context"

	"orionx-marketdata/internal/domain/marketdata/entities"
)

type CandleRepository interface {
	// SaveCandle saves or updates a single candle
	SaveCandle(ctx context.Context, candle *entities.Candle) error

	// SaveCandles saves a batch of candles
	SaveCandles(ctx context.Context, candles []*entities.Candle) error

	// GetLatestCandle returns the most recent candle for a given market
	GetLatestCandle(ctx context.Context, market string) (*entities.Candle, error)

	// GetAggregatedCandles returns grouped candles based on interval (e.g. h1, d1)
	GetAggregatedCandles(ctx context.Context, market, interval string, limit int) ([]*entities.Candle, error)
}
