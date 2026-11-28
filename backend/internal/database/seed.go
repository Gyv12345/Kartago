// Package database — seed orchestration and system seed data.
package database

import (
	"fmt"
	"log"

	"github.com/dulizhan/gocart/internal/models"
	"gorm.io/gorm"
)

// Seed populates baseline data when the database is empty
// (mirrors OpenCart's install seed).
func Seed(db *gorm.DB) error {
	var count int64
	if err := db.Model(&models.Language{}).Count(&count).Error; err != nil {
		return fmt.Errorf("count languages: %w", err)
	}
	if count > 0 {
		return nil // already seeded
	}
	log.Println("empty database detected, running seed...")

	return db.Transaction(func(tx *gorm.DB) error {
		if err := seedSystem(tx); err != nil {
			return err
		}
		if err := seedStudio(tx); err != nil {
			return err
		}
		return nil
	})
}
