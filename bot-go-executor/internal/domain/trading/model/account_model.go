package model

import "time"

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
