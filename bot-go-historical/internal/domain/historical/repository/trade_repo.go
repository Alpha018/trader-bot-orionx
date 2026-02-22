package repository

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"orionx-historical/internal/domain/historical/dto"
	"orionx-historical/internal/domain/historical/model"
)

func fromTradeEntity(t dto.Trade) *model.TradeModel {
	return &model.TradeModel{
		ID:        t.ID,
		Market:    t.Market,
		Type:      t.Type,
		Price:     t.Price,
		Amount:    t.Amount,
		Timestamp: t.Timestamp,
	}
}

type TradeRepo struct {
	db         *gorm.DB
	tradeChan  chan *model.TradeModel
	batchSize  int
	flushTimer time.Duration
}

func NewTradeRepo(db *gorm.DB) *TradeRepo {
	_ = db.AutoMigrate(&model.TradeModel{})

	r := &TradeRepo{
		db:         db,
		tradeChan:  make(chan *model.TradeModel, 5000),
		batchSize:  100,
		flushTimer: 2 * time.Second,
	}

	go r.startBatchProcessor()
	return r
}

func (r *TradeRepo) AddTrade(market string, trade dto.Trade) error {
	mod := fromTradeEntity(trade)
	mod.Market = market

	select {
	case r.tradeChan <- mod:
		return nil
	default:
		return gorm.ErrInvalidData
	}
}

func (r *TradeRepo) GetTrades(market string, limit int) ([]dto.Trade, error) {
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

func (r *TradeRepo) startBatchProcessor() {
	var batch []*model.TradeModel
	ticker := time.NewTicker(r.flushTimer)
	defer ticker.Stop()

	flush := func() {
		if len(batch) == 0 {
			return
		}

		r.db.Clauses(clause.OnConflict{DoNothing: true}).CreateInBatches(batch, len(batch))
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
