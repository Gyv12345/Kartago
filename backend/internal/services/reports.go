// Report services (OpenCart: reports — sales, products viewed, low stock).
package services

import (
	"strconv"
	"time"

	"github.com/dulizhan/gocart/internal/database"
	"github.com/dulizhan/gocart/internal/models"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// DailySalesRow is one day of revenue + orders.
type DailySalesRow struct {
	Date   string          `json:"date"`
	Orders int64           `json:"orders"`
	Sales  decimal.Decimal `json:"sales"`
}

// ProductsViewedRow ranks products by view counter.
type ProductsViewedRow struct {
	ProductID uint            `json:"productId"`
	Name      string          `json:"name"`
	Model     string          `json:"model"`
	Viewed    uint            `json:"viewed"`
	Price     decimal.Decimal `json:"price"`
}

// LowStockRow flags products at or below the threshold.
type LowStockRow struct {
	ProductID uint            `json:"productId"`
	Name      string          `json:"name"`
	Model     string          `json:"model"`
	Quantity  int             `json:"quantity"`
	Price     decimal.Decimal `json:"price"`
}

// SalesReport aggregates daily revenue over the last N days.
func SalesReport(db *gorm.DB, days int) []DailySalesRow {
	if days <= 0 || days > 365 {
		days = 30
	}
	since := time.Now().AddDate(0, 0, -days)

	rows := []DailySalesRow{}
	dayExpr := database.DateFmt(db, "date_added")
	db.Model(&models.Order{}).
		Select(dayExpr+" as date, COUNT(*) as orders, SUM(total) as sales").
		Where("date_added >= ? AND order_status_id NOT IN ?", since, []uint{models.OrderStatusCanceled}).
		Group(dayExpr).
		Order("date").
		Scan(&rows)
	return rows
}

// ProductsViewedReport ranks by oc_product.viewed.
func ProductsViewedReport(db *gorm.DB, langID uint, limit int) []ProductsViewedRow {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows := []ProductsViewedRow{}
	db.Table("products p").
		Select("p.id as product_id, pd.name, p.model, p.viewed, p.price").
		Joins("LEFT JOIN product_descriptions pd ON pd.product_id = p.id AND pd.language_id = ?", langID).
		Where("p.status = true").
		Order("p.viewed DESC").
		Limit(limit).
		Scan(&rows)
	return rows
}

// LowStockReport lists products at/below the configured threshold.
func LowStockReport(db *gorm.DB, langID uint, limit int) []LowStockRow {
	threshold := 5
	s := SettingsOf(db)
	if v, ok := s["report_low_stock_threshold"]; ok {
		if n, err := strconv.Atoi(v); err == nil {
			threshold = n
		}
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows := []LowStockRow{}
	db.Table("products p").
		Select("p.id as product_id, pd.name, p.model, p.quantity, p.price").
		Joins("LEFT JOIN product_descriptions pd ON pd.product_id = p.id AND pd.language_id = ?", langID).
		Where("p.status = true AND p.quantity <= ?", threshold).
		Order("p.quantity ASC").
		Limit(limit).
		Scan(&rows)
	return rows
}
