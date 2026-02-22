package repository

import (
	"errors"
	"orionx-marketdata/internal/domain/marketdata/dto"
	"sync"
)

type TradeMemoryRepo struct {
	buffers map[string]*dto.TradeBuffer
	mu      sync.RWMutex
	size    int
}

func NewTradeMemoryRepo(bufferSize int) *TradeMemoryRepo {
	return &TradeMemoryRepo{
		buffers: make(map[string]*dto.TradeBuffer),
		size:    bufferSize,
	}
}

func (r *TradeMemoryRepo) GetTrades(market string, limit int) ([]dto.Trade, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tb, ok := r.buffers[market]
	if !ok {
		return nil, errors.New("market not found")
	}
	return tb.GetLatest(limit), nil
}

func (r *TradeMemoryRepo) AddTrade(market string, trade dto.Trade) error {
	r.mu.Lock()
	tb, ok := r.buffers[market]
	if !ok {
		tb = dto.NewTradeBuffer(market, r.size)
		r.buffers[market] = tb
	}
	r.mu.Unlock()

	tb.AddTrade(trade)
	return nil
}
