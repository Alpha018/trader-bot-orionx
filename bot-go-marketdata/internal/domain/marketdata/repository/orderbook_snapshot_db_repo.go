package repository

import (
	"encoding/json"
	"time"

	"gorm.io/gorm"

	"orionx-marketdata/internal/domain/marketdata/dto"
	"orionx-marketdata/internal/domain/marketdata/model"
)

type OrderbookSnapshotDBRepo struct {
	db *gorm.DB
}

func NewOrderbookSnapshotDBRepo(db *gorm.DB) *OrderbookSnapshotDBRepo {
	_ = db.AutoMigrate(&model.OrderbookSnapshotModel{})
	return &OrderbookSnapshotDBRepo{db: db}
}

func (r *OrderbookSnapshotDBRepo) SaveSnapshot(market string, bids, asks []dto.OrderBookLevel) error {
	bidsJSON, err := json.Marshal(bids)
	if err != nil {
		return err
	}

	asksJSON, err := json.Marshal(asks)
	if err != nil {
		return err
	}

	m := &model.OrderbookSnapshotModel{
		Market:    market,
		Bids:      bidsJSON,
		Asks:      asksJSON,
		Timestamp: time.Now().UTC(),
	}

	return r.db.Create(m).Error
}
