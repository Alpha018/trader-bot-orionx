package service

import (
	"context"
	"time"

	"orionx-executor/internal/domain/trading/dto"
	"orionx-executor/internal/domain/trading/provider"
	"orionx-executor/internal/domain/trading/repository"

	"github.com/go-kratos/kratos/v2/log"
)

type AccountSyncService struct {
	client *provider.OrionxPrivateClient
	repo   *repository.AccountDBRepo
	log    *log.Helper
}

func NewAccountSyncService(client *provider.OrionxPrivateClient, repo *repository.AccountDBRepo, logger log.Logger) *AccountSyncService {
	return &AccountSyncService{
		client: client,
		repo:   repo,
		log:    log.NewHelper(log.With(logger, "module", "service/sync")),
	}
}

func (svc *AccountSyncService) SyncBalances(ctx context.Context) error {
	assets, err := svc.client.GetBalances(ctx)
	if err != nil {
		svc.log.Errorf("Failed to fetch balances: %v", err)
		return err
	}

	balances := make(map[string]*dto.UserAsset)
	var historyEntries []dto.UserAssetHistory
	now := time.Now()

	for _, b := range assets {
		if b.Amount > 0 {
			svc.log.Infof("Mapped Non-Zero Balance: %f %s", b.Amount, b.Currency)

			balances[b.Currency] = &dto.UserAsset{
				Currency:  b.Currency,
				Amount:    b.Amount,
				UpdatedAt: now,
			}

			historyEntries = append(historyEntries, dto.UserAssetHistory{
				Timestamp: now,
				Currency:  b.Currency,
				Amount:    b.Amount,
			})
		}
	}

	if err := svc.repo.SaveBalances(ctx, balances); err != nil {
		svc.log.Errorf("Failed to save balances to memory: %v", err)
	}

	if len(historyEntries) > 0 {
		if err := svc.repo.SaveHistory(ctx, historyEntries); err != nil {
			svc.log.Errorf("Failed to save historical snapshot: %v", err)
		}
	}

	return nil
}

func (svc *AccountSyncService) SyncOpenOrders(ctx context.Context) error {
	orders, err := svc.client.GetOpenOrders(ctx)
	if err != nil {
		svc.log.Errorf("Failed to fetch open orders: %v", err)
		return err
	}

	mappedOrders := make(map[string]*dto.UserOrder)
	for _, o := range orders {
		mappedOrders[o.ID] = o
	}

	if err := svc.repo.SaveOrders(ctx, mappedOrders); err != nil {
		svc.log.Errorf("Failed to sync orders to memory: %v", err)
		return err
	}

	return nil
}
