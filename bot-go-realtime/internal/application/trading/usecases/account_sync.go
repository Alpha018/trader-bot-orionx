package usecases

import (
	"context"
	"time"

	"orionx-marketdata/internal/domain/trading/entities"
	"orionx-marketdata/internal/infrastructure/orionx/graphql/private"
	"orionx-marketdata/internal/infrastructure/persistence/postgres"

	"math"

	"github.com/go-kratos/kratos/v2/log"
)

type AccountSyncUseCase struct {
	client *private.Client
	repo   *postgres.AccountRepo
	log    *log.Helper
}

func NewAccountSyncUseCase(client *private.Client, repo *postgres.AccountRepo, logger log.Logger) *AccountSyncUseCase {
	return &AccountSyncUseCase{
		client: client,
		repo:   repo,
		log:    log.NewHelper(logger),
	}
}

func (uc *AccountSyncUseCase) SyncAccountState(ctx context.Context) error {
	uc.log.Info("[Sync] Starting account state synchronization...")

	// 1. Sync Balances
	balances, err := uc.client.GetBalances(ctx)
	if err != nil {
		return err
	}

	assets := make([]entities.UserAsset, len(balances))
	history := make([]entities.UserAssetHistory, len(balances))
	now := time.Now()

	for i, b := range balances {
		// Apply decimal scaling
		scaledAmount := float64(b.Available) / math.Pow(10, float64(b.Currency.Units))

		assets[i] = entities.UserAsset{
			Currency:  b.Currency.Code,
			Amount:    scaledAmount,
			UpdatedAt: now,
		}
		history[i] = entities.UserAssetHistory{
			Timestamp: now,
			Currency:  b.Currency.Code,
			Amount:    scaledAmount,
		}
	}

	if err := uc.repo.SyncAssets(assets); err != nil {
		uc.log.Errorf("[Sync] Failed to sync assets: %v", err)
		return err
	}

	if err := uc.repo.SaveHistory(history); err != nil {
		uc.log.Errorf("[Sync] Failed to save asset history: %v", err)
		// We continue even if history fails
	}

	// 2. Sync Open Orders
	orders, err := uc.client.GetOpenOrders(ctx)
	if err != nil {
		uc.log.Errorf("[Sync] Failed to fetch open orders: %v", err)
		// We continue even if orders fail
	} else {
		domainOrders := make([]entities.UserOrder, len(orders))
		for i, o := range orders {
			scaledAmount := float64(o.Amount) / math.Pow(10, float64(o.Market.MainCurrency.Units))
			scaledPrice := float64(o.LimitPrice) / math.Pow(10, float64(o.Market.SecondaryCurrency.Units))

			domainOrders[i] = entities.UserOrder{
				ID:         o.ID,
				Market:     o.Market.Code,
				Type:       o.Type,
				Amount:     scaledAmount,
				LimitPrice: scaledPrice,
				Status:     o.Status,
				CreatedAt:  time.Unix(o.CreatedAt/1000, 0),
			}
		}
		if err := uc.repo.SyncOrders(domainOrders); err != nil {
			uc.log.Errorf("[Sync] Failed to sync orders: %v", err)
		}
	}

	uc.log.Info("[Sync] Account state synchronization completed successfully")
	return nil
}
