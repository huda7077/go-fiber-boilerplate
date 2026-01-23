package database

import (
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/huda7077/go-fiber-boilerplate/internal/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	DB         *gorm.DB
	once       sync.Once
	connectErr error
)

func Connect() (*gorm.DB, error) {
	once.Do(func() {
		cfg := config.Cfg
		dbCfg := cfg.DB

		dsn := fmt.Sprintf(
			"host=%s user=%s password=%s dbname=%s port=%d sslmode=%s TimeZone=%s",
			dbCfg.Host, dbCfg.User, dbCfg.Password, dbCfg.Name,
			dbCfg.Port, dbCfg.SSLMode, dbCfg.TimeZone,
		)

		logLevel := logger.Warn
		if cfg.IsDevelopment() {
			logLevel = logger.Info
		}

		gormLogger := logger.NewSlogLogger(slog.Default(), logger.Config{
			SlowThreshold:             300 * time.Millisecond,
			LogLevel:                  logLevel,
			IgnoreRecordNotFoundError: true,
			ParameterizedQueries:      true,
			Colorful:                  cfg.IsDevelopment(),
		})

		db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger:      gormLogger,
			PrepareStmt: true,
		})
		if err != nil {
			connectErr = fmt.Errorf("failed to open gorm: %w", err)
			return
		}

		sqlDB, err := db.DB()
		if err != nil {
			connectErr = err
			return
		}

		if err = sqlDB.Ping(); err != nil {
			connectErr = err
			return
		}

		// Values set for my VPS
		sqlDB.SetMaxOpenConns(20)
		sqlDB.SetMaxIdleConns(5)
		sqlDB.SetConnMaxLifetime(15 * time.Minute)
		sqlDB.SetConnMaxIdleTime(5 * time.Minute)

		if !fiber.IsChild() {
			slog.Info("database connected successfully")
		}

		DB = db
	})

	return DB, connectErr
}

func MustConnect() *gorm.DB {
	db, err := Connect()
	if err != nil {
		slog.Error("cannot connect to database - application cannot start", "error", err)
		os.Exit(1)
	}
	return db
}
