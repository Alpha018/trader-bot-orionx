package postgres

import (
	"time"

	"orionx-marketdata/internal/domain/trading/entities"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserAssetModel struct {
	Currency  string    `gorm:"primaryKey;column:currency"`
	Amount    float64   `gorm:"column:amount;type:double precision"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func (UserAssetModel) TableName() string {
	return "user_assets"
}

type UserAssetHistoryModel struct {
	ID        uint      `gorm:"primaryKey;autoIncrement"`
	Timestamp time.Time `gorm:"index;column:timestamp"`
	Currency  string    `gorm:"index;column:currency"`
	Amount    float64   `gorm:"column:amount;type:double precision"`
}

func (UserAssetHistoryModel) TableName() string {
	return "user_asset_history"
}

type UserOrderModel struct {
	ID         string    `gorm:"primaryKey;column:_id"`
	Market     string    `gorm:"index;column:market"`
	Type       string    `gorm:"column:type"`
	Amount     float64   `gorm:"column:amount;type:double precision"`
	LimitPrice float64   `gorm:"column:limit_price;type:double precision"`
	Status     string    `gorm:"index;column:status"`
	CreatedAt  time.Time `gorm:"column:created_at"`
}

func (UserOrderModel) TableName() string {
	return "user_orders"
}

type AccountRepo struct {
	db *gorm.DB
}

func NewAccountRepo(db *gorm.DB) *AccountRepo {
	_ = db.AutoMigrate(&UserAssetModel{}, &UserOrderModel{}, &UserAssetHistoryModel{})
	return &AccountRepo{db: db}
}

func (r *AccountRepo) SyncAssets(assets []entities.UserAsset) error {
	models := make([]UserAssetModel, len(assets))
	for i, a := range assets {
		models[i] = UserAssetModel{
			Currency:  a.Currency,
			Amount:    a.Amount,
			UpdatedAt: a.UpdatedAt,
		}
	}

	return r.db.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&models).Error
}

func (r *AccountRepo) SyncOrders(orders []entities.UserOrder) error {
	if len(orders) == 0 {
		return nil
	}

	models := make([]UserOrderModel, len(orders))
	for i, o := range orders {
		models[i] = UserOrderModel{
			ID:         o.ID,
			Market:     o.Market,
			Type:       o.Type,
			Amount:     o.Amount,
			LimitPrice: o.LimitPrice,
			Status:     o.Status,
			CreatedAt:  o.CreatedAt,
		}
	}

	return r.db.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(&models).Error
}

func (r *AccountRepo) SaveHistory(assets []entities.UserAssetHistory) error {
	if len(assets) == 0 {
		return nil
	}

	models := make([]UserAssetHistoryModel, len(assets))
	for i, a := range assets {
		models[i] = UserAssetHistoryModel{
			Timestamp: a.Timestamp,
			Currency:  a.Currency,
			Amount:    a.Amount,
		}
	}

	return r.db.Create(&models).Error
}
