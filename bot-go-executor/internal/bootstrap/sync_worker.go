package bootstrap

import (
	"context"
	"time"

	"orionx-executor/internal/domain/trading/service"

	"github.com/go-kratos/kratos/v2/log"
)

type SyncWorker struct {
	svc    *service.AccountSyncService
	log    *log.Helper
	ticker *time.Ticker
	stop   chan struct{}
}

func NewSyncWorker(svc *service.AccountSyncService, logger log.Logger) *SyncWorker {
	return &SyncWorker{
		svc:    svc,
		log:    log.NewHelper(log.With(logger, "module", "worker/sync")),
		ticker: time.NewTicker(1 * time.Minute),
		stop:   make(chan struct{}),
	}
}

func (w *SyncWorker) Start(ctx context.Context) error {
	w.log.Info("SyncWorker started")

	if err := w.svc.SyncBalances(ctx); err != nil {
		w.log.Errorf("Initial balance sync failed: %v", err)
	}
	if err := w.svc.SyncOpenOrders(ctx); err != nil {
		w.log.Errorf("Initial orders sync failed: %v", err)
	}

	go func() {
		for {
			select {
			case <-w.ticker.C:
				if err := w.svc.SyncBalances(ctx); err != nil {
					w.log.Errorf("Periodic balance sync failed: %v", err)
				}
				if err := w.svc.SyncOpenOrders(ctx); err != nil {
					w.log.Errorf("Periodic orders sync failed: %v", err)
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
