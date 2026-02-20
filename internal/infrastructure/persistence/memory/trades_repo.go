package memory

import (
	"errors"
	"orionx-marketdata/internal/domain/marketdata/entities"
	"sync"
)

type TradeRepo struct {
	buffers map[string]*entities.TradeBuffer
	mu      sync.RWMutex
	size    int
}

func NewTradeRepo(bufferSize int) *TradeRepo {
	return &TradeRepo{
		buffers: make(map[string]*entities.TradeBuffer),
		size:    bufferSize,
	}
}

func (r *TradeRepo) GetTrades(market string, limit int) ([]entities.Trade, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tb, ok := r.buffers[market]
	if !ok {
		return nil, errors.New("market not found")
	}
	return tb.GetLatest(limit), nil
}

func (r *TradeRepo) AddTrade(market string, trade entities.Trade) error {
	r.mu.Lock()
	tb, ok := r.buffers[market]
	if !ok {
		tb = entities.NewTradeBuffer(market, r.size)
		r.buffers[market] = tb
	}
	r.mu.Unlock()

	tb.AddTrade(trade)
	return nil
}
