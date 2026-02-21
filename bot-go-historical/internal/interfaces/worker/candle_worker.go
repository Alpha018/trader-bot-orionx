package worker

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/go-kratos/kratos/v2/log"

	"orionx-marketdata/internal/domain/marketdata/entities"
	"orionx-marketdata/internal/domain/marketdata/repositories"
	"orionx-marketdata/internal/infrastructure/orionx/rest/public"
)

type MarketDataWorker struct {
	candleRepo repositories.CandleRepository
	tradeRepo  repositories.TradeRepository
	restClient *public.RestClient
	markets    []string
	log        *log.Helper
}

func NewMarketDataWorker(candleRepo repositories.CandleRepository, tradeRepo repositories.TradeRepository, restClient *public.RestClient, markets []string, logger log.Logger) *MarketDataWorker {
	return &MarketDataWorker{
		candleRepo: candleRepo,
		tradeRepo:  tradeRepo,
		restClient: restClient,
		markets:    markets,
		log:        log.NewHelper(log.With(logger, "module", "worker/marketdata")),
	}
}

func (w *MarketDataWorker) Start(ctx context.Context) error {
	w.log.Infof("Starting Historical MarketData Worker for markets: %v", w.markets)

	// Inyectar Backfill Masivo al iniciar el worker
	w.log.Info("Starting Initial Backfill process (Trades & Candles)...")
	w.fetchAndSaveAllCandles(ctx, 500) // Deep backfill de 500 velas
	w.fetchAndSaveAllTrades(ctx, 3000) // Deep backfill de últimos 3000 trades
	w.log.Info("Initial Backfill completed.")

	ticker := time.NewTicker(1 * time.Minute)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				w.log.Info("Stopping MarketData Worker")
				return
			case <-ticker.C:
				w.fetchAndSaveAllCandles(ctx, 5)
				// También podemos consultar trades recientes si el WS falló
				w.fetchAndSaveAllTrades(ctx, 50)
			}
		}
	}()
	return nil
}

func (w *MarketDataWorker) Stop(ctx context.Context) error {
	return nil
}

func (w *MarketDataWorker) fetchAndSaveAllCandles(ctx context.Context, limit int) {
	for _, market := range w.markets {
		w.fetchAndSaveCandles(ctx, market, limit)
	}
}

func (w *MarketDataWorker) fetchAndSaveAllTrades(ctx context.Context, limit int) {
	for _, market := range w.markets {
		w.fetchAndSaveHistoricalTrades(ctx, market, limit)
	}
}

func (w *MarketDataWorker) fetchAndSaveCandles(ctx context.Context, market string, limit int) {
	resp, err := w.restClient.GetMarketCandles(ctx, market, limit)
	if err != nil {
		w.log.Errorf("Failed to fetch candles for %s: %v", market, err)
		return
	}

	var candlesToSave []*entities.Candle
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

		c := &entities.Candle{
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
		err = w.candleRepo.SaveCandles(ctx, candlesToSave)
		if err != nil {
			w.log.Errorf("Failed to save candles for %s: %v", market, err)
		} else {
			w.log.Infof("Saved %d m1 candles for %s", len(candlesToSave), market)
		}
	} else {
		w.log.Warnf("No candles records returned from API for %s (check market status or connectivity)", market)
	}
}

func (w *MarketDataWorker) fetchAndSaveHistoricalTrades(ctx context.Context, market string, limit int) {
	w.log.Infof("Attempting to fetch %d historical trades for %s", limit, market)
	resp, err := w.restClient.GetMarketTrades(ctx, market, limit)
	if err != nil {
		w.log.Errorf("Failed to fetch historical trades for %s: %v", market, err)
		return
	}

	w.log.Infof("Received %d raw historical trades from API for %s", len(resp), market)

	savedCount := 0
	for _, rawTrade := range resp {
		side := "buy"
		if rawTrade.Sell {
			side = "sell"
		}

		tradeID := rawTrade.ID
		if tradeID == "" {
			// Create a deterministic UUID replacement based on actual trade data
			// This circumvents the fact that Orionx public GraphQL omits the _id field
			tradeID = fmt.Sprintf("%s-%d-%.2f-%.2f", market, rawTrade.Time, rawTrade.Price, rawTrade.Amount)
		}

		trade := entities.Trade{
			ID:        tradeID,
			Market:    market,
			Type:      side,
			Price:     rawTrade.Price,
			Amount:    rawTrade.Amount,
			Timestamp: rawTrade.Time,
		}

		err := w.tradeRepo.AddTrade(market, trade)
		if err != nil {
			w.log.Errorf("Failed to save historical trade %s for %s: %v", trade.ID, market, err)
			continue
		}
		savedCount++
	}

	if savedCount > 0 {
		w.log.Infof("Backfilled %d historical trades for %s", savedCount, market)
	} else {
		w.log.Warnf("No historical trades returned or saved for %s", market)
	}
}
