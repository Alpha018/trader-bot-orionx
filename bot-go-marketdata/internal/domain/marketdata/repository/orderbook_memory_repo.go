package repository

import (
	"errors"
	"orionx-marketdata/internal/domain/marketdata/dto"
	"sync"
)

type OrderBookMemoryRepo struct {
	books map[string]*dto.OrderBook
	mu    sync.RWMutex
}

func NewOrderBookMemoryRepo() *OrderBookMemoryRepo {
	return &OrderBookMemoryRepo{
		books: make(map[string]*dto.OrderBook),
	}
}

func (r *OrderBookMemoryRepo) GetOrderBook(market string) (*dto.OrderBook, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ob, ok := r.books[market]
	if !ok {
		return nil, errors.New("market not found")
	}
	return ob, nil
}

func (r *OrderBookMemoryRepo) GetOrCreateOrderBook(market string) *dto.OrderBook {
	r.mu.Lock()
	defer r.mu.Unlock()
	ob, ok := r.books[market]
	if !ok {
		ob = dto.NewOrderBook(market)
		r.books[market] = ob
	}
	return ob
}

func (r *OrderBookMemoryRepo) ApplyEvent(market, side, action string, level dto.OrderBookLevel) error {
	ob := r.GetOrCreateOrderBook(market)
	ob.ApplyEvent(side, action, level)
	return nil
}
