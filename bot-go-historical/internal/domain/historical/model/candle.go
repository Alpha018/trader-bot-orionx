package model

type CandleModel struct {
	ID        string  `gorm:"primaryKey;column:_id"`
	Market    string  `gorm:"index;column:market"`
	Timestamp int64   `gorm:"index;column:timestamp"`
	Open      float64 `gorm:"column:open"`
	High      float64 `gorm:"column:high"`
	Low       float64 `gorm:"column:low"`
	Close     float64 `gorm:"column:close"`
	Volume    float64 `gorm:"column:volume"`
}

func (CandleModel) TableName() string {
	return "candles"
}
