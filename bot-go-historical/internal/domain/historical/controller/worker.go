package controller

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"

	"orionx-historical/internal/domain/historical/service"
)

type WorkerController struct {
	syncService *service.SyncService
	log         *log.Helper
}

func NewWorkerController(syncService *service.SyncService, logger log.Logger) *WorkerController {
	return &WorkerController{
		syncService: syncService,
		log:         log.NewHelper(log.With(logger, "module", "controller/worker")),
	}
}

func (w *WorkerController) Start(ctx context.Context) error {
	w.syncService.FetchAndSaveAllCandles(ctx, 500)
	w.syncService.FetchAndSaveAllTrades(ctx, 3000)

	ticker := time.NewTicker(1 * time.Minute)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				w.syncService.FetchAndSaveAllCandles(ctx, 5)
				w.syncService.FetchAndSaveAllTrades(ctx, 50)
			}
		}
	}()
	return nil
}

func (w *WorkerController) Stop(ctx context.Context) error {
	return nil
}
