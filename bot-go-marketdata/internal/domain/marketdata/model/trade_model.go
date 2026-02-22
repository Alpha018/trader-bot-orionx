package model

type TradeModel struct {
	ID        string  `gorm:"primaryKey;column:_id"`
	Market    string  `gorm:"index;column:market"`
	Type      string  `gorm:"index;column:type"`
	Price     float64 `gorm:"column:price;type:double precision"`
	Amount    float64 `gorm:"column:amount;type:double precision"`
	Timestamp int64   `gorm:"index;column:timestamp"`
}

func (TradeModel) TableName() string {
	return "trade_events"
}
