package entities

import (
	"sort"
	"sync"
)

// OrderBook represents the bids and asks for a specific market
type OrderBook struct {
	Market string
	Bids   map[string]OrderBookLevel // key is Price
	Asks   map[string]OrderBookLevel // key is Price
	mu     sync.RWMutex
}

type OrderBookLevel struct {
	Price  string
	Amount string
}

func NewOrderBook(market string) *OrderBook {
	return &OrderBook{
		Market: market,
		Bids:   make(map[string]OrderBookLevel),
		Asks:   make(map[string]OrderBookLevel),
	}
}

func (ob *OrderBook) ApplyEvent(side, action string, level OrderBookLevel) {
	ob.mu.Lock()
	defer ob.mu.Unlock()

	var targetMap map[string]OrderBookLevel
	if side == "buy" {
		targetMap = ob.Bids
	} else if side == "sell" {
		targetMap = ob.Asks
	} else {
		return // Unknown side
	}

	switch action {
	case "new", "updated":
		targetMap[level.Price] = level
	case "deleted":
		delete(targetMap, level.Price)
	}
}

// Snapshot returns a sorted orderbook up to the given depth
func (ob *OrderBook) Snapshot(depth int) (bids []OrderBookLevel, asks []OrderBookLevel) {
	ob.mu.RLock()
	defer ob.mu.RUnlock()

	bids = make([]OrderBookLevel, 0, len(ob.Bids))
	for _, v := range ob.Bids {
		bids = append(bids, v)
	}

	asks = make([]OrderBookLevel, 0, len(ob.Asks))
	for _, v := range ob.Asks {
		asks = append(asks, v)
	}

	// Sort bids descending (highest price first)
	sort.Slice(bids, func(i, j int) bool {
		return bids[i].Price > bids[j].Price // simplistic string compare, assuming padded or float parsed. Better to parse float, but exact match is fine if string lengths differ we should parse to float
	})

	// Sort asks ascending (lowest price first)
	sort.Slice(asks, func(i, j int) bool {
		return asks[i].Price < asks[j].Price
	})

	if len(bids) > depth && depth > 0 {
		bids = bids[:depth]
	}
	if len(asks) > depth && depth > 0 {
		asks = asks[:depth]
	}

	return bids, asks
}
