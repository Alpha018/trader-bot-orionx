package service

import (
	"log"
	"time"

	"orionx-marketdata/internal/config"
	"orionx-marketdata/internal/domain/marketdata/dto"
	"orionx-marketdata/internal/domain/marketdata/repository"
)

type MarketDataService struct {
	cs           *config.ConfigService
	obRepo       *repository.OrderBookMemoryRepo
	memTradeRepo *repository.TradeMemoryRepo
	dbTradeRepo  *repository.TradeDBRepo
	snapRepo     *repository.OrderbookSnapshotDBRepo
	markets      []string
}

func NewMarketDataService(
	cs *config.ConfigService,
	obRepo *repository.OrderBookMemoryRepo,
	memTradeRepo *repository.TradeMemoryRepo,
	dbTradeRepo *repository.TradeDBRepo,
	snapRepo *repository.OrderbookSnapshotDBRepo,
) *MarketDataService {
	svc := &MarketDataService{
		cs:           cs,
		obRepo:       obRepo,
		memTradeRepo: memTradeRepo,
		dbTradeRepo:  dbTradeRepo,
		snapRepo:     snapRepo,
		markets:      cs.GetMarkets(),
	}

	svc.startSnapshotter()
	return svc
}

func (svc *MarketDataService) startSnapshotter() {
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			for _, market := range svc.markets {
				ob, err := svc.obRepo.GetOrderBook(market)
				if err != nil || ob == nil {
					continue
				}

				bids, asks := ob.Snapshot(100)

				if len(bids) > 0 || len(asks) > 0 {
					err := svc.snapRepo.SaveSnapshot(market, bids, asks)
					if err != nil {
						log.Printf("Error saving orderbook snapshot for %s: %v", market, err)
					}
				}
			}
		}
	}()
}

func (svc *MarketDataService) ListMarkets() []string {
	return svc.markets
}

func (svc *MarketDataService) GetOrderBook(market string, depth int) (*dto.OrderBook, error) {
	return svc.obRepo.GetOrderBook(market)
}

func (svc *MarketDataService) GetTrades(market string, limit int) ([]dto.Trade, error) {
	return svc.memTradeRepo.GetTrades(market, limit)
}

func (svc *MarketDataService) HandleOrderBookEvent(market, action, side, price, amount string) error {
	level := dto.OrderBookLevel{Price: price, Amount: amount}
	return svc.obRepo.ApplyEvent(market, side, action, level)
}

func (svc *MarketDataService) HandleNewTrade(market, id, side string, price, amount float64, timestamp int64) error {
	trade := dto.Trade{ID: id, Market: market, Type: side, Price: price, Amount: amount, Timestamp: timestamp}
	_ = svc.dbTradeRepo.AddTrade(market, trade)
	return svc.memTradeRepo.AddTrade(market, trade)
}
