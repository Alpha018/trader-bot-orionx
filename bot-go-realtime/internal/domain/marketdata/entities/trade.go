package entities

import (
	"sync"
)

type Trade struct {
	ID        string
	Market    string
	Type      string // "buy" or "sell"
	Price     float64
	Amount    float64
	Timestamp int64
}

// TradeBuffer implements a ring buffer for recent trades
type TradeBuffer struct {
	Market string
	Trades []Trade
	head   int
	count  int
	size   int
	mu     sync.RWMutex
}

func NewTradeBuffer(market string, size int) *TradeBuffer {
	if size <= 0 {
		size = 100
	}
	return &TradeBuffer{
		Market: market,
		Trades: make([]Trade, size),
		size:   size,
	}
}

func (tb *TradeBuffer) AddTrade(t Trade) {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	tb.Trades[tb.head] = t
	tb.head = (tb.head + 1) % tb.size
	if tb.count < tb.size {
		tb.count++
	}
}

// GetLatest returns up to 'limit' trades, most recent first
func (tb *TradeBuffer) GetLatest(limit int) []Trade {
	tb.mu.RLock()
	defer tb.mu.RUnlock()

	if limit <= 0 || limit > tb.count {
		limit = tb.count
	}

	res := make([]Trade, 0, limit)
	idx := tb.head - 1
	if idx < 0 {
		idx = tb.size - 1
	}

	for i := 0; i < limit; i++ {
		res = append(res, tb.Trades[idx])
		idx--
		if idx < 0 {
			idx = tb.size - 1
		}
	}

	return res
}
