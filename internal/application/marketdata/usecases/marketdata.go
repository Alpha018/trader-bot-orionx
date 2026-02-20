package usecases

import (
	"orionx-marketdata/internal/domain/marketdata/entities"
	"orionx-marketdata/internal/domain/marketdata/repositories"
)

type MarketDataUseCase struct {
	obRepo    repositories.OrderBookRepository
	tradeRepo repositories.TradeRepository
	markets   []string
}

func NewMarketDataUseCase(obRepo repositories.OrderBookRepository, tradeRepo repositories.TradeRepository, markets []string) *MarketDataUseCase {
	return &MarketDataUseCase{
		obRepo:    obRepo,
		tradeRepo: tradeRepo,
		markets:   markets,
	}
}

func (uc *MarketDataUseCase) ListMarkets() []string {
	return uc.markets
}

func (uc *MarketDataUseCase) GetOrderBook(market string, depth int) (*entities.OrderBook, error) {
	return uc.obRepo.GetOrderBook(market)
}

func (uc *MarketDataUseCase) GetTrades(market string, limit int) ([]entities.Trade, error) {
	return uc.tradeRepo.GetTrades(market, limit)
}

func (uc *MarketDataUseCase) HandleOrderBookEvent(market, action, side, price, amount string) error {
	level := entities.OrderBookLevel{Price: price, Amount: amount}
	return uc.obRepo.ApplyEvent(market, side, action, level)
}

func (uc *MarketDataUseCase) HandleNewTrade(market, id, price, amount string, timestamp int64) error {
	trade := entities.Trade{ID: id, Market: market, Price: price, Amount: amount, Timestamp: timestamp}
	return uc.tradeRepo.AddTrade(market, trade)
}
