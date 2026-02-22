package database

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"orionx-historical/internal/config"
)

func NewDB(cs *config.ConfigService) (*gorm.DB, error) {
	dsn := cs.GetDatabaseSource()
	if dsn == "" {
		return nil, gorm.ErrInvalidDB
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		return nil, err
	}

	return db, nil
}
