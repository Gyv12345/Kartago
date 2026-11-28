// System seed: languages, currencies, settings, admin, coupons.
package database

import (
	"fmt"
	"log"
	"time"

	"github.com/dulizhan/gocart/internal/models"
	"github.com/shopspring/decimal"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func seedSystem(tx *gorm.DB) error {
	// languages
	languages := []models.Language{
		{ID: 1, Name: "简体中文", Code: "zh-cn", Locale: "zh_CN", IsDefault: true, Status: true},
		{ID: 2, Name: "English", Code: "en-gb", Locale: "en_GB", Status: true, SortOrder: 1},
		{ID: 3, Name: "繁體中文", Code: "zh-tw", Locale: "zh_TW", Status: true, SortOrder: 2},
	}
	if err := tx.Create(&languages).Error; err != nil {
		return fmt.Errorf("seed languages: %w", err)
	}

	// currencies (rates relative to USD=1 — USD is the base for quoting;
	// day rate $50 anchors to ¥300 / HK$300 via the 6.0 rate)
	eur := decimal.NewFromFloat(0.92)
	currencies := []models.Currency{
		{ID: 1, Title: "CNY 人民币", Code: "CNY", SymbolLeft: "¥", DecimalPlaces: 0, Value: decimal.NewFromFloat(6.0), Status: true},
		{ID: 2, Title: "US Dollar", Code: "USD", SymbolLeft: "$", DecimalPlaces: 0, Value: decimal.NewFromInt(1), IsDefault: true, Status: true, SortOrder: 1},
		{ID: 3, Title: "Euro", Code: "EUR", SymbolLeft: "€", DecimalPlaces: 0, Value: eur, Status: true, SortOrder: 2},
		{ID: 4, Title: "HKD 港币", Code: "HKD", SymbolLeft: "HK$", DecimalPlaces: 0, Value: decimal.NewFromFloat(6.0), Status: true, SortOrder: 3},
	}
	if err := tx.Create(&currencies).Error; err != nil {
		return fmt.Errorf("seed currencies: %w", err)
	}

	// stock statuses
	stockStatuses := []models.StockStatus{
		{ID: 1, Name: "有现货"},
		{ID: 2, Name: "预售"},
		{ID: 3, Name: "缺货"},
		{ID: 4, Name: "2-3天发货"},
	}
	if err := tx.Create(&stockStatuses).Error; err != nil {
		return fmt.Errorf("seed stock statuses: %w", err)
	}

	// settings
	settings := []models.Setting{
		{Key: "config_name", Value: "Kartago Home"},
		{Key: "config_meta_title", Value: "Kartago Home — 独立站引擎演示站"},
		{Key: "config_meta_description", Value: "现代家具独立站：客厅/餐厅/卧室/灯饰/家居饰品"},
		{Key: "config_language", Value: "zh-cn"},
		{Key: "config_currency", Value: "CNY"},
		{Key: "config_theme", Value: "lv"},
		{Key: "whatsapp_number", Value: "8613800000000"},
		{Key: "shipping_flat_rate", Value: "15"},
		{Key: "shipping_free_threshold", Value: "299"},
		{Key: "report_low_stock_threshold", Value: "5"},
		{Key: "review_approval_required", Value: "true"},
	}
	if err := tx.Create(&settings).Error; err != nil {
		return fmt.Errorf("seed settings: %w", err)
	}

	// admin group + user
	group := models.UserGroup{
		ID:         1,
		Name:       "Administrator",
		Permission: `["*"]`,
	}
	if err := tx.Create(&group).Error; err != nil {
		return fmt.Errorf("seed user group: %w", err)
	}

	adminHash, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	admin := models.User{
		ID:          1,
		Username:    "admin",
		Password:    string(adminHash),
		Firstname:   "管理",
		Lastname:    "员",
		Email:       "admin@gocart.dev",
		UserGroupID: 1,
		Status:      true,
	}
	if err := tx.Create(&admin).Error; err != nil {
		return fmt.Errorf("seed admin: %w", err)
	}

	// customer group + demo customer
	cg := models.CustomerGroup{ID: 1, Name: "默认客户组", SortOrder: 0}
	if err := tx.Create(&cg).Error; err != nil {
		return fmt.Errorf("seed customer group: %w", err)
	}

	demoHash, _ := bcrypt.GenerateFromPassword([]byte("demo1234"), bcrypt.DefaultCost)
	demo := models.Customer{
		ID:              1,
		CustomerGroupID: 1,
		LanguageCode:    "zh-cn",
		Firstname:       "演示",
		Lastname:        "客户",
		Email:           "demo@gocart.dev",
		Telephone:       "13800000000",
		Password:        string(demoHash),
		Newsletter:      false,
		Status:          true,
	}
	if err := tx.Create(&demo).Error; err != nil {
		return fmt.Errorf("seed demo customer: %w", err)
	}

	now := time.Now()
	in30 := time.Now().AddDate(0, 1, 0)
	coupons := []models.Coupon{
		{
			Name: "新客立减10%",
			Code: "NEW10",
			Type: models.CouponTypePercent, Discount: decimal.NewFromInt(10),
			Total:     decimal.NewFromInt(100),
			Logged:    true,
			DateStart: &now, DateEnd: &in30,
			Status: true,
		},
		{
			Name:      "满300减50",
			Code:      "SAVE50",
			Type:      models.CouponTypeFixed,
			Discount:  decimal.NewFromInt(50),
			Total:     decimal.NewFromInt(300),
			Shipping:  false,
			DateStart: &now, DateEnd: &in30, Status: true,
		},
	}
	if err := tx.Create(&coupons).Error; err != nil {
		return fmt.Errorf("seed coupons: %w", err)
	}

	log.Printf("system seed done: admin/admin123, demo@gocart.dev/demo1234")
	return nil
}
