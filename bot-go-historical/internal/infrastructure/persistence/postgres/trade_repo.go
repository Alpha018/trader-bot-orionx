package postgres

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"orionx-marketdata/internal/domain/marketdata/entities"
)

// TradeModel is the GORM representation of a raw websocket Trade
type TradeModel struct {
	ID        string  `gorm:"primaryKey;column:_id"`
	Market    string  `gorm:"index;column:market"`
	Type      string  `gorm:"index;column:type"` // buy or sell
	Price     float64 `gorm:"column:price;type:double precision"`
	Amount    float64 `gorm:"column:amount;type:double precision"`
	Timestamp int64   `gorm:"index;column:timestamp"`
}

func (TradeModel) TableName() string {
	return "trade_events"
}

func fromTradeEntity(t entities.Trade) *TradeModel {
	return &TradeModel{
		ID:        t.ID,
		Market:    t.Market,
		Type:      t.Type,
		Price:     t.Price,
		Amount:    t.Amount,
		Timestamp: t.Timestamp,
	}
}

// PersistedTradeRepo handles database operations with batching for extreme throughput.
type PersistedTradeRepo struct {
	db         *gorm.DB
	tradeChan  chan *TradeModel
	batchSize  int
	flushTimer time.Duration
}

// NewPersistedTradeRepo creates a postgres-backed Trade repository with internal buffering.
// It automatically spins up a background goroutine to execute batch inserts.
func NewPersistedTradeRepo(db *gorm.DB) *PersistedTradeRepo {
	_ = db.AutoMigrate(&TradeModel{})

	r := &PersistedTradeRepo{
		db:         db,
		tradeChan:  make(chan *TradeModel, 5000), // Buffer size to absorb bursts
		batchSize:  100,                          // Max items per INSERT
		flushTimer: 2 * time.Second,              // Max wait time before forcing an INSERT
	}

	go r.startBatchProcessor()
	return r
}

// AddTrade queues a trade for asynchronous batch insertion
func (r *PersistedTradeRepo) AddTrade(market string, trade entities.Trade) error {
	model := fromTradeEntity(trade)
	model.Market = market

	select {
	case r.tradeChan <- model:
		// Successfully queued
		return nil
	default:
		// Buffer is completely full (system overloaded), drop the trade to survive.
		// In a real prod environment we should log a severe warning here.
		return gorm.ErrInvalidData
	}
}

// GetTrades implements the repository interface, but reading from DB is not optimal for latency.
// Usually, reads are served from Memory Repo and DB is just for historical storage.
func (r *PersistedTradeRepo) GetTrades(market string, limit int) ([]entities.Trade, error) {
	var models []TradeModel
	err := r.db.Where("market = ?", market).Order("timestamp desc").Limit(limit).Find(&models).Error
	if err != nil {
		return nil, err
	}

	res := make([]entities.Trade, len(models))
	for i, m := range models {
		res[i] = entities.Trade{
			ID:        m.ID,
			Market:    m.Market,
			Type:      m.Type,
			Price:     m.Price,
			Amount:    m.Amount,
			Timestamp: m.Timestamp,
		}
	}
	return res, nil
}

// startBatchProcessor runs infinitely aggregating trades and flushing them to postgres efficiently.
func (r *PersistedTradeRepo) startBatchProcessor() {
	var batch []*TradeModel
	ticker := time.NewTicker(r.flushTimer)
	defer ticker.Stop()

	flush := func() {
		if len(batch) == 0 {
			return
		}

		// Bulk insert ignores conflicts if a trade is somehow duplicated via WS
		// Using map to easily deduplicate before DB if needed, but OnConflict is safer
		r.db.Clauses(clause.OnConflict{DoNothing: true}).CreateInBatches(batch, len(batch))

		batch = make([]*TradeModel, 0, r.batchSize) // Reset memory
	}

	for {
		select {
		case trade := <-r.tradeChan:
			batch = append(batch, trade)
			if len(batch) >= r.batchSize {
				flush()
				ticker.Reset(r.flushTimer)
			}
		case <-ticker.C:
			flush()
		}
	}
}
