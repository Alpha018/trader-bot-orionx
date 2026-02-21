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

type CandleWorker struct {
	repo       repositories.CandleRepository
	restClient *public.RestClient
	markets    []string
	log        *log.Helper
}

func NewCandleWorker(repo repositories.CandleRepository, restClient *public.RestClient, markets []string, logger log.Logger) *CandleWorker {
	return &CandleWorker{
		repo:       repo,
		restClient: restClient,
		markets:    markets,
		log:        log.NewHelper(log.With(logger, "module", "worker/candle")),
	}
}

func (w *CandleWorker) Start(ctx context.Context) error {
	w.log.Infof("Starting Candle Worker for markets: %v", w.markets)

	// First run to catch up recent history (limit 100 on start)
	w.fetchAndSaveAll(ctx, 100)

	// Iniciar ticker para correr cada 1 minuto (idealmente al empezar el minuto, pero simple ticker basta)
	ticker := time.NewTicker(1 * time.Minute)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				w.log.Info("Stopping Candle Worker")
				return
			case <-ticker.C:
				// En cada tick normal, solo pedimos las últimas velas para asegurar la completitud
				w.fetchAndSaveAll(ctx, 5)
			}
		}
	}()
	return nil
}

func (w *CandleWorker) Stop(ctx context.Context) error {
	return nil
}

func (w *CandleWorker) fetchAndSaveAll(ctx context.Context, limit int) {
	for _, market := range w.markets {
		w.fetchAndSave(ctx, market, limit)
	}
}

func (w *CandleWorker) fetchAndSave(ctx context.Context, market string, limit int) {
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
		err = w.repo.SaveCandles(ctx, candlesToSave)
		if err != nil {
			w.log.Errorf("Failed to save candles for %s: %v", market, err)
		} else {
			w.log.Infof("Saved %d m1 candles for %s", len(candlesToSave), market)
		}
	} else {
		w.log.Warnf("No candles records returned from API for %s (check market status or connectivity)", market)
	}
}
