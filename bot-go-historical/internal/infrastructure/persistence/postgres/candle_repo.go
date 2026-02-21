package postgres

import (
	"context"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"orionx-marketdata/internal/domain/marketdata/entities"
	"orionx-marketdata/internal/domain/marketdata/repositories"
)

// CandleModel es el modelo GORM para las velas en la tabla de serie de tiempo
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

// TableName overrides the table name used by GORM
func (CandleModel) TableName() string {
	return "candles"
}

// fromEntity transforma la entidad del dominio al modelo de GORM
func fromEntity(c *entities.Candle) *CandleModel {
	return &CandleModel{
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

// toEntity transforma el modelo de GORM a la entidad de dominio
func (m *CandleModel) toEntity() *entities.Candle {
	return &entities.Candle{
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

type candleRepo struct {
	db *gorm.DB
}

// NewCandleRepo initializes the PostgreSQL implementation of CandleRepository
func NewCandleRepo(db *gorm.DB) repositories.CandleRepository {
	// Auto Migrate the struct to ensure the table exists
	_ = db.AutoMigrate(&CandleModel{})
	return &candleRepo{db: db}
}

func (r *candleRepo) SaveCandle(ctx context.Context, candle *entities.Candle) error {
	model := fromEntity(candle)
	// Upsert: On conflict update all columns (useful if we partially closed a candle and then got final volume)
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(model).Error
}

func (r *candleRepo) SaveCandles(ctx context.Context, candles []*entities.Candle) error {
	models := make([]*CandleModel, len(candles))
	for i, c := range candles {
		models[i] = fromEntity(c)
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		UpdateAll: true,
	}).CreateInBatches(models, 100).Error
}

func (r *candleRepo) GetLatestCandle(ctx context.Context, market string) (*entities.Candle, error) {
	var model CandleModel
	err := r.db.WithContext(ctx).Where("market = ?", market).Order("timestamp desc").First(&model).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil // Return nil, nil for not found instead of err
		}
		return nil, err
	}
	return model.toEntity(), nil
}

func (r *candleRepo) GetAggregatedCandles(ctx context.Context, market, interval string, limit int) ([]*entities.Candle, error) {
	// For now, this is a placeholder. In TimescaleDB, we would query continuous aggregates.
	// Since we are storing m1, returning m1 if interval is "m1".
	// Otherwise, we would group by time_bucket(interval, timestamp).

	if interval != "m1" {
		return nil, fmt.Errorf("aggregated queries for interval %s are not fully implemented yet without Timescale View", interval)
	}

	var models []CandleModel
	err := r.db.WithContext(ctx).
		Where("market = ?", market).
		Order("timestamp desc").
		Limit(limit).
		Find(&models).Error

	if err != nil {
		return nil, err
	}

	candles := make([]*entities.Candle, len(models))
	for i, m := range models {
		candles[i] = m.toEntity()
	}
	return candles, nil
}
