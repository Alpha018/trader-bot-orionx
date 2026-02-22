package service

import (
	"context"
	"fmt"
	"strconv"

	"github.com/go-kratos/kratos/v2/log"

	"orionx-historical/internal/config"
	"orionx-historical/internal/domain/historical/dto"
	"orionx-historical/internal/domain/historical/provider"
	"orionx-historical/internal/domain/historical/repository"
)

type SyncService struct {
	candleRepo *repository.CandleRepo
	tradeRepo  *repository.TradeRepo
	galaxyAPI  *provider.GalaxyAPI
	markets    []string
	log        *log.Helper
}

func NewSyncService(
	candleRepo *repository.CandleRepo,
	tradeRepo *repository.TradeRepo,
	galaxyAPI *provider.GalaxyAPI,
	cs *config.ConfigService,
	logger log.Logger,
) *SyncService {
	return &SyncService{
		candleRepo: candleRepo,
		tradeRepo:  tradeRepo,
		galaxyAPI:  galaxyAPI,
		markets:    cs.GetMarkets(),
		log:        log.NewHelper(log.With(logger, "module", "service/sync")),
	}
}

func (s *SyncService) FetchAndSaveAllCandles(ctx context.Context, limit int) {
	for _, market := range s.markets {
		s.fetchAndSaveCandles(ctx, market, limit)
	}
}

func (s *SyncService) FetchAndSaveAllTrades(ctx context.Context, limit int) {
	for _, market := range s.markets {
		s.fetchAndSaveHistoricalTrades(ctx, market, limit)
	}
}

func (s *SyncService) fetchAndSaveCandles(ctx context.Context, market string, limit int) {
	resp, err := s.galaxyAPI.GetMarketCandles(ctx, market, limit)
	if err != nil {
		return
	}

	var candlesToSave []*dto.Candle
	for _, stat := range resp {
		open, _ := strconv.ParseFloat(stat.Open, 64)
		high, _ := strconv.ParseFloat(stat.High, 64)
		low, _ := strconv.ParseFloat(stat.Low, 64)
		cls, _ := strconv.ParseFloat(stat.Close, 64)
		vol, _ := strconv.ParseFloat(stat.Volume, 64)

		id := stat.ID
		if id == "" {
			id = fmt.Sprintf("%s:%d", market, stat.Time)
		}

		c := &dto.Candle{
			ID:        id,
			Market:    market,
			Timestamp: stat.Time,
			Open:      open,
			High:      high,
			Low:       low,
			Close:     cls,
			Volume:    vol,
		}
		candlesToSave = append(candlesToSave, c)
	}

	if len(candlesToSave) > 0 {
		_ = s.candleRepo.SaveCandles(ctx, candlesToSave)
	}
}

func (s *SyncService) fetchAndSaveHistoricalTrades(ctx context.Context, market string, limit int) {
	resp, err := s.galaxyAPI.GetMarketTrades(ctx, market, limit)
	if err != nil {
		return
	}

	for _, rawTrade := range resp {
		side := "buy"
		if rawTrade.Sell {
			side = "sell"
		}

		tradeID := rawTrade.ID
		if tradeID == "" {
			tradeID = fmt.Sprintf("%s-%d-%.2f-%.2f", market, rawTrade.Time, rawTrade.Price, rawTrade.Amount)
		}

		trade := dto.Trade{
			ID:        tradeID,
			Market:    market,
			Type:      side,
			Price:     rawTrade.Price,
			Amount:    rawTrade.Amount,
			Timestamp: rawTrade.Time,
		}

		_ = s.tradeRepo.AddTrade(market, trade)
	}
}
