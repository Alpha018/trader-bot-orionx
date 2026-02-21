package usecases

import (
	"orionx-marketdata/internal/domain/marketdata/entities"
	"orionx-marketdata/internal/domain/marketdata/repositories"
)

type MarketDataUseCase struct {
	obRepo       repositories.OrderBookRepository
	memTradeRepo repositories.TradeRepository
	dbTradeRepo  repositories.TradeRepository
	markets      []string
}

func NewMarketDataUseCase(obRepo repositories.OrderBookRepository, memTradeRepo repositories.TradeRepository, dbTradeRepo repositories.TradeRepository, markets []string) *MarketDataUseCase {
	return &MarketDataUseCase{
		obRepo:       obRepo,
		memTradeRepo: memTradeRepo,
		dbTradeRepo:  dbTradeRepo,
		markets:      markets,
	}
}

func (uc *MarketDataUseCase) ListMarkets() []string {
	return uc.markets
}

func (uc *MarketDataUseCase) GetOrderBook(market string, depth int) (*entities.OrderBook, error) {
	return uc.obRepo.GetOrderBook(market)
}

func (uc *MarketDataUseCase) GetTrades(market string, limit int) ([]entities.Trade, error) {
	return uc.memTradeRepo.GetTrades(market, limit)
}

func (uc *MarketDataUseCase) HandleOrderBookEvent(market, action, side, price, amount string) error {
	level := entities.OrderBookLevel{Price: price, Amount: amount}
	return uc.obRepo.ApplyEvent(market, side, action, level)
}

func (uc *MarketDataUseCase) HandleNewTrade(market, id, side string, price, amount float64, timestamp int64) error {
	trade := entities.Trade{ID: id, Market: market, Type: side, Price: price, Amount: amount, Timestamp: timestamp}
	_ = uc.dbTradeRepo.AddTrade(market, trade) // Keep going even if batcher fails
	return uc.memTradeRepo.AddTrade(market, trade)
}
