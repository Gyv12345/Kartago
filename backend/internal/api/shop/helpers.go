// Shared shop handler helpers.
package shop

import (
	"github.com/dulizhan/gocart/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// currentCurrency resolves the request currency (query ?currency= or
// default currency from settings).
func currentCurrency(c *gin.Context, db *gorm.DB) models.Currency {
	if code := c.Query("currency"); code != "" {
		var cur models.Currency
		if err := db.Where("code = ?", code).First(&cur).Error; err == nil {
			return cur
		}
	}
	var cur models.Currency
	db.Where("is_default = ?", true).First(&cur)
	return cur
}
