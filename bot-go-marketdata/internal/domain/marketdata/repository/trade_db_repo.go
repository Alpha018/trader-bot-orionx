package repository

import (
	"time"

	"gorm.io/gorm"

	"orionx-marketdata/internal/domain/marketdata/dto"
	"orionx-marketdata/internal/domain/marketdata/model"
)

type TradeDBRepo struct {
	db         *gorm.DB
	tradeChan  chan *model.TradeModel
	batchSize  int
	flushTimer time.Duration
}

func NewTradeDBRepo(db *gorm.DB) *TradeDBRepo {
	_ = db.AutoMigrate(&model.TradeModel{})

	r := &TradeDBRepo{
		db:         db,
		tradeChan:  make(chan *model.TradeModel, 5000),
		batchSize:  100,
		flushTimer: 2 * time.Second,
	}

	go r.startBatchProcessor()
	return r
}

func (r *TradeDBRepo) AddTrade(market string, trade dto.Trade) error {
	m := &model.TradeModel{
		ID:        trade.ID,
		Market:    market,
		Type:      trade.Type,
		Price:     trade.Price,
		Amount:    trade.Amount,
		Timestamp: trade.Timestamp,
	}

	select {
	case r.tradeChan <- m:
		return nil
	default:
		return gorm.ErrInvalidData
	}
}

func (r *TradeDBRepo) GetTrades(market string, limit int) ([]dto.Trade, error) {
	var models []model.TradeModel
	err := r.db.Where("market = ?", market).Order("timestamp desc").Limit(limit).Find(&models).Error
	if err != nil {
		return nil, err
	}

	res := make([]dto.Trade, len(models))
	for i, m := range models {
		res[i] = dto.Trade{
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

func (r *TradeDBRepo) startBatchProcessor() {
	var batch []*model.TradeModel
	ticker := time.NewTicker(r.flushTimer)
	defer ticker.Stop()

	flush := func() {
		if len(batch) == 0 {
			return
		}

		r.db.CreateInBatches(batch, len(batch))
		batch = make([]*model.TradeModel, 0, r.batchSize)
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
