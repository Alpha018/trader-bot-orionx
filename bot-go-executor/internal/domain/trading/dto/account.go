package dto

import "time"

type UserAsset struct {
	Currency  string
	Amount    float64
	UpdatedAt time.Time
}

type UserOrder struct {
	ID         string
	Market     string
	Type       string
	Amount     float64
	LimitPrice float64
	Status     string
	CreatedAt  time.Time
}

type UserAssetHistory struct {
	Timestamp time.Time
	Currency  string
	Amount    float64
}
