package entities

import "time"

type UserAsset struct {
	Currency  string
	Amount    float64
	UpdatedAt time.Time
}

type UserAssetHistory struct {
	Timestamp time.Time
	Currency  string
	Amount    float64
}

type UserOrder struct {
	ID         string
	Market     string
	Type       string // buy, sell
	Amount     float64
	LimitPrice float64
	Status     string // open, closed, canceled
	CreatedAt  time.Time
}
