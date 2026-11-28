// Package services holds business logic shared by the shop and admin APIs.
package services

import (
	"github.com/dulizhan/gocart/internal/models"
	"gorm.io/gorm"
)

// MetaResponse is the frontend boot payload: languages, currencies,
// public settings and stock status labels.
type MetaResponse struct {
	Languages     []models.Language    `json:"languages"`
	Currencies    []models.Currency    `json:"currencies"`
	StockStatuses []models.StockStatus `json:"stockStatuses"`
	Settings      map[string]string    `json:"settings"`
}

// GetMeta returns the storefront boot payload.
func GetMeta(db *gorm.DB) *MetaResponse {
	res := &MetaResponse{
		Languages:     []models.Language{},
		Currencies:    []models.Currency{},
		StockStatuses: []models.StockStatus{},
		Settings:      map[string]string{},
	}
	db.Where("status = ?", true).Order("sort_order").Find(&res.Languages)
	db.Where("status = ?", true).Order("sort_order").Find(&res.Currencies)
	db.Find(&res.StockStatuses)
	rows := []models.Setting{}
	db.Find(&rows)
	for _, s := range rows {
		res.Settings[s.Key] = s.Value
	}
	return res
}
