package repositories

import "orionx-marketdata/internal/domain/marketdata/entities"

type OrderBookRepository interface {
	GetOrderBook(market string) (*entities.OrderBook, error)
	ApplyEvent(market, side, action string, level entities.OrderBookLevel) error
}
