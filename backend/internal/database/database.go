// Package database wires GORM to MySQL or PostgreSQL and applies schema
// migrations. PostgreSQL is used for the Supabase + Vercel deployment
// (DB_DRIVER=postgres); MySQL stays the local development default.
package database

import (
	"fmt"
	"log"
	"time"

	"github.com/dulizhan/gocart/internal/config"
	"github.com/dulizhan/gocart/internal/models"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Connect opens the database connection with retries, then AutoMigrates
// every model. It returns the *gorm.DB used across the app.
// Connect opens the connection and AutoMigrates every model.
func Connect(cfg config.Config) (*gorm.DB, error) {
	db, err := open(cfg)
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(allModels()...); err != nil {
		return nil, fmt.Errorf("automigrate: %w", err)
	}
	return db, nil
}

// Open opens the connection WITHOUT running migrations — used by the
// serverless entry, where cold starts must stay fast (schema is managed
// by the long-running path or manually).
func Open(cfg config.Config) (*gorm.DB, error) {
	return open(cfg)
}

func open(cfg config.Config) (*gorm.DB, error) {
	var db *gorm.DB
	var err error
	for attempt := 1; attempt <= 5; attempt++ {
		switch cfg.DBDriver {
		case "postgres":
			// Supabase pooler (port 6543, transaction mode / pgbouncer)
			// rejects prepared statements — force simple protocol.
			db, err = gorm.Open(postgres.New(postgres.Config{
				DSN: fmt.Sprintf(
					"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
					cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode,
				),
				PreferSimpleProtocol: true,
			}), &gorm.Config{})
		default: // mysql
			dsn := fmt.Sprintf(
				"%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=UTC",
				cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName,
			)
			db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
		}
		if err == nil {
			break
		}
		log.Printf("db connect attempt %d failed: %v", attempt, err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		return nil, fmt.Errorf("connecting %s: %w", cfg.DBDriver, err)
	}

	// Serverless-friendly pool limits (protect the Supabase pooler).
	if cfg.DBDriver == "postgres" {
		if sqlDB, sqlErr := db.DB(); sqlErr == nil {
			sqlDB.SetMaxOpenConns(5)
			sqlDB.SetMaxIdleConns(2)
			sqlDB.SetConnMaxIdleTime(5 * time.Minute)
		}
	}
	return db, nil
}

func allModels() []any {
	return []any{
		&models.Language{}, &models.Currency{}, &models.Setting{},
		&models.User{}, &models.UserGroup{}, &models.StockStatus{},
		&models.Category{}, &models.CategoryDescription{}, &models.CategoryPath{},
		&models.Manufacturer{}, &models.ManufacturerDescription{},
		&models.Product{}, &models.ProductDescription{}, &models.ProductImage{},
		&models.ProductSpecial{}, &models.ProductDiscount{},
		&models.Option{}, &models.OptionDescription{}, &models.OptionValue{},
		&models.OptionValueDescription{},
		&models.ProductOption{}, &models.ProductOptionValue{},
		&models.CustomerGroup{}, &models.Customer{}, &models.Address{}, &models.Wishlist{},
		&models.CartItem{},
		&models.Order{}, &models.OrderProduct{}, &models.OrderOption{},
		&models.OrderTotal{}, &models.OrderHistory{},
		&models.Review{}, &models.Coupon{}, &models.ReturnRequest{},
		&models.Subscriber{},
		&models.Inquiry{}, &models.InquiryNote{},
	}
}
