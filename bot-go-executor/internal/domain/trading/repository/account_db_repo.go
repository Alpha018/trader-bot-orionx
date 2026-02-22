package repository

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"orionx-executor/internal/domain/trading/dto"
	"orionx-executor/internal/domain/trading/model"
)

type AccountDBRepo struct {
	db *gorm.DB
}

func NewAccountDBRepo(db *gorm.DB) *AccountDBRepo {
	_ = db.AutoMigrate(&model.UserAssetModel{}, &model.UserOrderModel{}, &model.UserAssetHistoryModel{})
	return &AccountDBRepo{db: db}
}

func (r *AccountDBRepo) SaveBalances(ctx context.Context, balances map[string]*dto.UserAsset) error {
	models := make([]model.UserAssetModel, 0, len(balances))
	for _, a := range balances {
		models = append(models, model.UserAssetModel{
			Currency:  a.Currency,
			Amount:    a.Amount,
			UpdatedAt: a.UpdatedAt,
		})
	}

	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&models).Error
}

func (r *AccountDBRepo) SaveOrders(ctx context.Context, orders map[string]*dto.UserOrder) error {
	if len(orders) == 0 {
		return nil
	}

	models := make([]model.UserOrderModel, 0, len(orders))
	for _, o := range orders {
		models = append(models, model.UserOrderModel{
			ID:         o.ID,
			Market:     o.Market,
			Type:       o.Type,
			Amount:     o.Amount,
			LimitPrice: o.LimitPrice,
			Status:     o.Status,
			CreatedAt:  o.CreatedAt,
		})
	}

	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&models).Error
}

func (r *AccountDBRepo) SaveHistory(ctx context.Context, assets []dto.UserAssetHistory) error {
	if len(assets) == 0 {
		return nil
	}

	models := make([]model.UserAssetHistoryModel, len(assets))
	for i, a := range assets {
		models[i] = model.UserAssetHistoryModel{
			Timestamp: a.Timestamp,
			Currency:  a.Currency,
			Amount:    a.Amount,
		}
	}

	return r.db.WithContext(ctx).Create(&models).Error
}
