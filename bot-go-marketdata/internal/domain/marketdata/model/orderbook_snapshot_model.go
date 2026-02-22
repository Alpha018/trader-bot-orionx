package model

import "time"

type OrderbookSnapshotModel struct {
	ID        uint      `gorm:"primaryKey;autoIncrement"`
	Market    string    `gorm:"index;column:market"`
	Bids      []byte    `gorm:"type:jsonb"`
	Asks      []byte    `gorm:"type:jsonb"`
	Timestamp time.Time `gorm:"index;column:timestamp"`
}

func (OrderbookSnapshotModel) TableName() string {
	return "orderbook_snapshots"
}
