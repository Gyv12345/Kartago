// Admin marketing + system management: coupons, returns moderation,
// review moderation, reports, settings, currencies, admin users.
package admin

import (
	"net/http"
	"strconv"
	"time"

	"github.com/dulizhan/gocart/internal/middleware"
	"github.com/dulizhan/gocart/internal/models"
	"github.com/dulizhan/gocart/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// CouponHandlers serve admin coupon endpoints.
type CouponHandlers struct {
	DB *gorm.DB
}

// ListCoupons handles GET /api/admin/coupons.
func (h *CouponHandlers) ListCoupons(c *gin.Context) {
	items := []models.Coupon{}
	h.DB.Order("id DESC").Find(&items)
	c.JSON(http.StatusOK, items)
}

// SaveCoupon handles POST/PUT coupons.
func (h *CouponHandlers) SaveCoupon(c *gin.Context) {
	var in struct {
		ID       uint    `json:"id"`
		Name     string  `json:"name" binding:"required"`
		Code     string  `json:"code" binding:"required"`
		Type     string  `json:"type" binding:"required"`
		Discount float64 `json:"discount" binding:"required"`
		Total    float64 `json:"total"`
		Logged   bool    `json:"logged"`
		Shipping bool    `json:"shipping"`
		Status   bool    `json:"status"`
		Days     int     `json:"validDays"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	now := time.Now()
	end := now.AddDate(0, 0, in.Days)
	cp := models.Coupon{
		Name: in.Name, Code: in.Code,
		Type:     in.Type,
		Discount: decimal.NewFromFloat(in.Discount),
		Total:    decimal.NewFromFloat(in.Total),
		Logged:   in.Logged, Shipping: in.Shipping,
		Status:    in.Status,
		DateStart: &now, DateEnd: &end,
	}
	if in.ID > 0 {
		if err := h.DB.First(&cp, in.ID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		cp.Name = in.Name
		cp.Code = in.Code
		cp.Type = in.Type
		cp.Discount = decimal.NewFromFloat(in.Discount)
		cp.Total = decimal.NewFromFloat(in.Total)
		cp.Logged = in.Logged
		cp.Shipping = in.Shipping
		cp.Status = in.Status
		h.DB.Save(&cp)
	} else {
		if err := h.DB.Create(&cp).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}
	c.JSON(http.StatusOK, cp)
}

// DeleteCoupon handles DELETE /api/admin/coupons/:id.
func (h *CouponHandlers) DeleteCoupon(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	h.DB.Delete(&models.Coupon{}, id)
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// ReturnHandlers serve admin return moderation.
type ReturnHandlers struct {
	DB *gorm.DB
}

// ListReturns handles GET /api/admin/returns?status=pending.
func (h *ReturnHandlers) ListReturns(c *gin.Context) {
	c.JSON(http.StatusOK, services.AdminListReturns(h.DB, c.Query("status")))
}

// UpdateReturn handles POST /api/admin/returns/:id/status.
func (h *ReturnHandlers) UpdateReturn(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var in struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	r, err := services.UpdateReturnStatus(h.DB, uint(id), in.Status)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, r)
}

// ReviewHandlers serve admin review moderation.
type ReviewHandlers struct {
	DB *gorm.DB
}

// ListReviews handles GET /api/admin/reviews?pending=1.
func (h *ReviewHandlers) ListReviews(c *gin.Context) {
	c.JSON(http.StatusOK, services.AdminListReviews(h.DB, c.Query("pending") == "1"))
}

// UpdateReview handles POST /api/admin/reviews/:id/status.
func (h *ReviewHandlers) UpdateReview(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var in struct {
		Approved bool `json:"approved"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := services.SetReviewStatus(h.DB, uint(id), in.Approved); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// ReportHandlers serve admin report endpoints.
type ReportHandlers struct {
	DB *gorm.DB
}

// Sales handles GET /api/admin/reports/sales?days=30.
func (h *ReportHandlers) Sales(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "30"))
	c.JSON(http.StatusOK, services.SalesReport(h.DB, days))
}

// ProductsViewed handles GET /api/admin/reports/viewed.
func (h *ReportHandlers) ProductsViewed(c *gin.Context) {
	langID := uint(1)
	if v, ok := c.Get("languageId"); ok {
		if id, ok := v.(uint); ok {
			langID = id
		}
	}
	c.JSON(http.StatusOK, services.ProductsViewedReport(h.DB, langID, 20))
}

// LowStock handles GET /api/admin/reports/low-stock.
func (h *ReportHandlers) LowStock(c *gin.Context) {
	langID := uint(1)
	if v, ok := c.Get("languageId"); ok {
		if id, ok := v.(uint); ok {
			langID = id
		}
	}
	c.JSON(http.StatusOK, services.LowStockReport(h.DB, langID, 50))
}

// SettingsHandlers serve admin settings + currencies.
type SettingsHandlers struct {
	DB *gorm.DB
}

// GetSettings handles GET /api/admin/settings.
func (h *SettingsHandlers) GetSettings(c *gin.Context) {
	c.JSON(http.StatusOK, services.SettingsOf(h.DB))
}

// UpdateSettings handles PUT /api/admin/settings.
func (h *SettingsHandlers) UpdateSettings(c *gin.Context) {
	var in map[string]string
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		for k, v := range in {
			var s models.Setting
			if err := tx.Where(map[string]any{"key": k}).First(&s).Error; err != nil {
				s = models.Setting{Key: k, Value: v}
			} else {
				s.Value = v
			}
			if err := tx.Save(&s).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// ListCurrencies handles GET /api/admin/currencies.
func (h *SettingsHandlers) ListCurrencies(c *gin.Context) {
	items := []models.Currency{}
	h.DB.Order("sort_order").Find(&items)
	c.JSON(http.StatusOK, items)
}

// UpdateCurrency handles PUT /api/admin/currencies/:id (rate editing).
func (h *SettingsHandlers) UpdateCurrency(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var in struct {
		Value float64 `json:"value" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var cur models.Currency
	if err := h.DB.First(&cur, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	cur.Value = decimal.NewFromFloat(in.Value)
	if err := h.DB.Save(&cur).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, cur)
}

// ListAdminUsers handles GET /api/admin/users.
func (h *SettingsHandlers) ListAdminUsers(c *gin.Context) {
	items := []models.User{}
	h.DB.Find(&items)
	c.JSON(http.StatusOK, items)
}

// SaveAdminUser handles POST /api/admin/users.
func (h *SettingsHandlers) SaveAdminUser(c *gin.Context) {
	var in struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required,min=6"`
		Email    string `json:"email"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	hash, herr := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if herr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "hash failed"})
		return
	}
	u := models.User{
		Username: in.Username, Password: string(hash),
		Email: in.Email, UserGroupID: 1, Status: true,
	}
	if err := h.DB.Create(&u).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, u)
}

// ListSubscribers handles GET /api/admin/subscribers.
func (h *SettingsHandlers) ListSubscribers(c *gin.Context) {
	c.JSON(http.StatusOK, services.ListSubscribers(h.DB, 50))
}

var _ = middleware.CustomerIDOf

// ListPaymentMethods handles GET /api/admin/payment_methods.
func (h *SettingsHandlers) ListPaymentMethods(c *gin.Context) {
	c.JSON(http.StatusOK, services.PaymentMethodsOf(h.DB))
}

// SavePaymentMethods handles PUT /api/admin/payment_methods (full list).
func (h *SettingsHandlers) SavePaymentMethods(c *gin.Context) {
	var list []services.PaymentMethod
	if err := c.ShouldBindJSON(&list); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := services.SavePaymentMethods(h.DB, list); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, services.PaymentMethodsOf(h.DB))
}

// ListLanguages handles GET /api/admin/languages (all rows, any status).
func (h *SettingsHandlers) ListLanguages(c *gin.Context) {
	rows := []models.Language{}
	h.DB.Order("sort_order").Order("id").Find(&rows)
	c.JSON(http.StatusOK, rows)
}

// SaveLanguage handles POST/PUT /api/admin/languages — create or update.
// Languages are never deleted (descriptions reference their ids);
// disable with status=false instead.
func (h *SettingsHandlers) SaveLanguage(c *gin.Context) {
	var in models.Language
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if in.Code == "" || in.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "code and name are required"})
		return
	}
	if id := c.Param("id"); id != "" {
		var cur models.Language
		if err := h.DB.First(&cur, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "language not found"})
			return
		}
		cur.Name, cur.Code, cur.Locale, cur.Status, cur.SortOrder =
			in.Name, in.Code, in.Locale, in.Status, in.SortOrder
		if err := h.DB.Model(&cur).Updates(map[string]any{
			"name": cur.Name, "code": cur.Code, "locale": cur.Locale,
			"status": cur.Status, "sort_order": cur.SortOrder,
		}).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, cur)
		return
	}
	if err := h.DB.Create(&in).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, in)
}
