package repository

import (
	"context"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"orionx-historical/internal/domain/historical/dto"
	"orionx-historical/internal/domain/historical/model"
)

func fromEntity(c *dto.Candle) *model.CandleModel {
	return &model.CandleModel{
		ID:        c.ID,
		Market:    c.Market,
		Timestamp: c.Timestamp,
		Open:      c.Open,
		High:      c.High,
		Low:       c.Low,
		Close:     c.Close,
		Volume:    c.Volume,
	}
}

func toEntity(m *model.CandleModel) *dto.Candle {
	return &dto.Candle{
		ID:        m.ID,
		Market:    m.Market,
		Timestamp: m.Timestamp,
		Open:      m.Open,
		High:      m.High,
		Low:       m.Low,
		Close:     m.Close,
		Volume:    m.Volume,
	}
}

type CandleRepo struct {
	db *gorm.DB
}

func NewCandleRepo(db *gorm.DB) *CandleRepo {
	_ = db.AutoMigrate(&model.CandleModel{})
	return &CandleRepo{db: db}
}

func (r *CandleRepo) SaveCandle(ctx context.Context, candle *dto.Candle) error {
	mod := fromEntity(candle)
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(mod).Error
}

func (r *CandleRepo) SaveCandles(ctx context.Context, candles []*dto.Candle) error {
	models := make([]*model.CandleModel, len(candles))
	for i, c := range candles {
		models[i] = fromEntity(c)
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		UpdateAll: true,
	}).CreateInBatches(models, 100).Error
}

func (r *CandleRepo) GetLatestCandle(ctx context.Context, market string) (*dto.Candle, error) {
	var mod model.CandleModel
	err := r.db.WithContext(ctx).Where("market = ?", market).Order("timestamp desc").First(&mod).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return toEntity(&mod), nil
}

func (r *CandleRepo) GetAggregatedCandles(ctx context.Context, market, interval string, limit int) ([]*dto.Candle, error) {
	if interval != "m1" {
		return nil, fmt.Errorf("aggregated queries for interval %s are not fully implemented yet without Timescale View", interval)
	}

	var models []model.CandleModel
	err := r.db.WithContext(ctx).
		Where("market = ?", market).
		Order("timestamp desc").
		Limit(limit).
		Find(&models).Error

	if err != nil {
		return nil, err
	}

	candles := make([]*dto.Candle, len(models))
	for i, m := range models {
		mCopy := m
		candles[i] = toEntity(&mCopy)
	}
	return candles, nil
}
