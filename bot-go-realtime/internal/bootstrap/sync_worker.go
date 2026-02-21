package bootstrap

import (
	"context"
	"time"

	"orionx-marketdata/internal/application/trading/usecases"

	"github.com/go-kratos/kratos/v2/log"
)

type SyncWorker struct {
	uc     *usecases.AccountSyncUseCase
	log    *log.Helper
	ticker *time.Ticker
	stop   chan struct{}
}

func NewSyncWorker(uc *usecases.AccountSyncUseCase, logger log.Logger) *SyncWorker {
	return &SyncWorker{
		uc:     uc,
		log:    log.NewHelper(logger),
		ticker: time.NewTicker(1 * time.Minute), // Sync every minute
		stop:   make(chan struct{}),
	}
}

func (w *SyncWorker) Start(ctx context.Context) error {
	w.log.Info("SyncWorker started")

	// Initial sync
	if err := w.uc.SyncAccountState(ctx); err != nil {
		w.log.Errorf("Initial sync failed: %v", err)
	}

	go func() {
		for {
			select {
			case <-w.ticker.C:
				if err := w.uc.SyncAccountState(ctx); err != nil {
					w.log.Errorf("Periodic sync failed: %v", err)
				}
			case <-w.stop:
				w.ticker.Stop()
				return
			case <-ctx.Done():
				w.ticker.Stop()
				return
			}
		}
	}()
	return nil
}

func (w *SyncWorker) Stop(ctx context.Context) error {
	w.log.Info("SyncWorker stopping")
	close(w.stop)
	return nil
}
