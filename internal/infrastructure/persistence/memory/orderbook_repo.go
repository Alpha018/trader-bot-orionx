package memory

import (
	"errors"
	"orionx-marketdata/internal/domain/marketdata/entities"
	"sync"
)

type OrderBookRepo struct {
	books map[string]*entities.OrderBook
	mu    sync.RWMutex
}

func NewOrderBookRepo() *OrderBookRepo {
	return &OrderBookRepo{
		books: make(map[string]*entities.OrderBook),
	}
}

func (r *OrderBookRepo) GetOrderBook(market string) (*entities.OrderBook, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ob, ok := r.books[market]
	if !ok {
		return nil, errors.New("market not found")
	}
	return ob, nil
}

func (r *OrderBookRepo) GetOrCreateOrderBook(market string) *entities.OrderBook {
	r.mu.Lock()
	defer r.mu.Unlock()
	ob, ok := r.books[market]
	if !ok {
		ob = entities.NewOrderBook(market)
		r.books[market] = ob
	}
	return ob
}

func (r *OrderBookRepo) ApplyEvent(market, side, action string, level entities.OrderBookLevel) error {
	ob := r.GetOrCreateOrderBook(market)
	ob.ApplyEvent(side, action, level)
	return nil
}
