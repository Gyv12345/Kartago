// Studio seed: software-outsourcing storefront content — six service
// categories and 24 trilingual case products, from seeddata/cases.json
// (go:embed). Replaces the furniture demo seed.
package database

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"time"

	"github.com/dulizhan/gocart/internal/models"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

//go:embed seeddata/cases.json
var studioSeedJSON []byte

type studioSeedCat struct {
	ID     uint   `json:"id"`
	Zh     string `json:"zh"`
	En     string `json:"en"`
	Tw     string `json:"tw"`
	DescZh string `json:"descZh"`
	DescEn string `json:"descEn"`
	DescTw string `json:"descTw"`
}

type studioSeedCase struct {
	ID     uint    `json:"id"`
	Slug   string  `json:"slug"`
	CatID  uint    `json:"catId"`
	Price  float64 `json:"price"`
	Zh     string  `json:"zh"`
	En     string  `json:"en"`
	Tw     string  `json:"tw"`
	DescZh string  `json:"descZh"`
	DescEn string  `json:"descEn"`
	DescTw string  `json:"descTw"`
}

type studioSeedDoc struct {
	Categories []studioSeedCat  `json:"categories"`
	Cases      []studioSeedCase `json:"cases"`
}

// seedStudio writes the outsourcing catalog.
func seedStudio(tx *gorm.DB) error {
	var doc studioSeedDoc
	if err := json.Unmarshal(studioSeedJSON, &doc); err != nil {
		return fmt.Errorf("parse seeddata/cases.json: %w", err)
	}

	cats := []models.Category{}
	descs := []models.CategoryDescription{}
	paths := []models.CategoryPath{}
	for _, c := range doc.Categories {
		cats = append(cats, models.Category{ID: c.ID, Top: true, Status: true, SortOrder: int(c.ID)})
		descs = append(descs,
			models.CategoryDescription{CategoryID: c.ID, LanguageID: 1, Name: c.Zh, Description: c.DescZh},
			models.CategoryDescription{CategoryID: c.ID, LanguageID: 2, Name: c.En, Description: c.DescEn},
			models.CategoryDescription{CategoryID: c.ID, LanguageID: 3, Name: c.Tw, Description: c.DescTw},
		)
		paths = append(paths, models.CategoryPath{CategoryID: c.ID, PathID: c.ID, Level: 0})
	}
	if err := tx.Create(&cats).Error; err != nil {
		return fmt.Errorf("seed studio categories: %w", err)
	}
	if err := tx.Create(&descs).Error; err != nil {
		return fmt.Errorf("seed studio category descriptions: %w", err)
	}
	if err := tx.Create(&paths).Error; err != nil {
		return fmt.Errorf("seed studio category paths: %w", err)
	}

	now := time.Now()
	coverByCat := map[uint]string{
		1: "fullstack", 2: "ecommerce", 3: "mobile",
		4: "ai", 5: "desktop", 6: "automation",
	}
	for i, s := range doc.Cases {
		dateAdded := now.AddDate(0, 0, -(len(doc.Cases) - i))
		cover := coverByCat[s.CatID]
		if cover == "" {
			cover = "fullstack"
		}
		p := models.Product{
			ID: s.ID, Model: s.Slug, Quantity: 99, StockStatusID: 1,
			Image:    fmt.Sprintf("/covers/%s.svg", cover),
			Price:    decimal.NewFromFloat(s.Price),
			Subtract: false, Minimum: 1, Shipping: false,
			DateAvailable: &dateAdded, Status: true, DateAdded: dateAdded,
			Viewed: uint(300 - (s.ID-1)*10),
		}
		if err := tx.Create(&p).Error; err != nil {
			return fmt.Errorf("seed studio product %d: %w", s.ID, err)
		}
		cat := models.Category{ID: s.CatID}
		if err := tx.Model(&p).Association("Categories").Append(&cat); err != nil {
			return fmt.Errorf("link case %d to category: %w", s.ID, err)
		}
		descs := []models.ProductDescription{
			{ProductID: s.ID, LanguageID: 1, Name: s.Zh, Description: s.DescZh},
			{ProductID: s.ID, LanguageID: 2, Name: s.En, Description: s.DescEn},
			{ProductID: s.ID, LanguageID: 3, Name: s.Tw, Description: s.DescTw},
		}
		if err := tx.Create(&descs).Error; err != nil {
			return fmt.Errorf("seed studio product descs %d: %w", s.ID, err)
		}
	}
	return nil
}
