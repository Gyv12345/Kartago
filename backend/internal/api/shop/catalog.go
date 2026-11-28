// Package shop contains the buyer-facing API handlers.
package shop

import (
	"log"
	"net/http"
	"strconv"

	"github.com/dulizhan/gocart/internal/middleware"
	"github.com/dulizhan/gocart/internal/models"
	"github.com/dulizhan/gocart/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// Catalog holds shop catalog handlers.
type Catalog struct {
	DB *gorm.DB
}

// ListCategories returns the localized category tree.
func (h *Catalog) ListCategories(c *gin.Context) {
	langID := middleware.LanguageIDOf(c)
	c.JSON(http.StatusOK, services.CategoryTree(h.DB, langID))
}

// ListManufacturers returns brand names localized for the current
// language, falling back to the default language.
func (h *Catalog) ListManufacturers(c *gin.Context) {
	langID := middleware.LanguageIDOf(c)
	items := []models.Manufacturer{}
	if err := h.DB.Preload("Descriptions").Order("name").Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	type brand struct {
		ID   uint   `json:"id"`
		Name string `json:"name"`
	}
	out := []brand{}
	for _, m := range items {
		name := ""
		found := false
		for _, d := range m.Descriptions {
			if d.LanguageID == langID && d.Name != "" {
				name = d.Name
				found = true
				break
			}
		}
		if !found {
			for _, d := range m.Descriptions {
				if d.LanguageID == 1 && d.Name != "" {
					name = d.Name
					break
				}
			}
		}
		if name == "" {
			name = m.Name
		}
		out = append(out, brand{ID: m.ID, Name: name})
	}
	c.JSON(http.StatusOK, out)
}

// query helper: parse an optional uint query param.
func queryUint(c *gin.Context, key string) uint {
	v := c.Query(key)
	if v == "" {
		return 0
	}
	n, err := strconv.ParseUint(v, 10, 32)
	if err != nil {
		return 0
	}
	return uint(n)
}

// ListProducts handles GET /api/v1/products with filters.
func (h *Catalog) ListProducts(c *gin.Context) {
	f := services.ProductFilter{
		CategoryID:     queryUint(c, "category"),
		ManufacturerID: queryUint(c, "manufacturer"),
		Keyword:        c.Query("q"),
		InStockOnly:    c.Query("inStock") == "1",
		Sort:           c.Query("sort"),
		Page:           int(queryUint(c, "page")),
		Limit:          int(queryUint(c, "limit")),
	}
	if v := c.Query("priceMin"); v != "" {
		if d, err := decimal.NewFromString(v); err == nil {
			f.PriceMin = d
		}
	}
	if v := c.Query("priceMax"); v != "" {
		if d, err := decimal.NewFromString(v); err == nil {
			f.PriceMax = d
		}
	}

	items, total, err := services.ListProducts(h.DB, middleware.LanguageIDOf(c), f)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	page, limit := f.Pagination()
	c.JSON(http.StatusOK, gin.H{
		"items": items,
		"total": total,
		"page":  page,
		"limit": limit,
	})
}

// GetProduct handles GET /api/v1/products/:id.
func (h *Catalog) GetProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	langID := middleware.LanguageIDOf(c)

	p, derr := services.ProductDetail(h.DB, uint(id), langID)
	if derr != nil {
		log.Printf("product detail %d: %v", id, derr)
		c.JSON(http.StatusNotFound, gin.H{"error": "product not found"})
		return
	}

	// OpenCart behavior: detail view increments oc_product.viewed
	h.DB.Model(&models.Product{}).Where("id = ?", id).
		UpdateColumn("viewed", gorm.Expr("viewed + 1"))

	related := services.RelatedProducts(h.DB, uint(id), langID, 8)

	c.JSON(http.StatusOK, gin.H{
		"product":      p,
		"related":      related,
		"optionStocks": services.OptionStocks(h.DB, uint(id)),
	})
}
