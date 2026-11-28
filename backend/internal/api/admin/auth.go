// Admin auth + dashboard handlers.
package admin

import (
	"net/http"
	"time"

	"github.com/dulizhan/gocart/internal/database"
	"github.com/dulizhan/gocart/internal/middleware"
	"github.com/dulizhan/gocart/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// AuthHandlers serve /api/admin/auth endpoints.
type AuthHandlers struct {
	DB     *gorm.DB
	Secret string
}

// Login handles POST /api/admin/login.
func (h *AuthHandlers) Login(c *gin.Context) {
	var in struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var u models.User
	if err := h.DB.Where("username = ?", in.Username).First(&u).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	if !u.Status {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "account disabled"})
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(in.Password)) != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	token, _ := middleware.IssueToken(h.Secret, u.ID, "admin", u.UserGroupID, 12*time.Hour)
	c.JSON(http.StatusOK, gin.H{"token": token, "user": u})
}

// DashboardHandlers serve /api/admin/dashboard.
type DashboardHandlers struct {
	DB *gorm.DB
}

// Summary handles GET /api/admin/dashboard.
func (h *DashboardHandlers) Summary(c *gin.Context) {
	var totalOrders, totalCustomers, ordersToday int64
	var totalSales float64

	h.DB.Model(&models.Order{}).
		Where("order_status_id NOT IN ?", []uint{models.OrderStatusCanceled}).
		Select("COALESCE(SUM(total),0)").Scan(&totalSales)
	h.DB.Model(&models.Order{}).Count(&totalOrders)
	h.DB.Model(&models.Customer{}).Count(&totalCustomers)
	h.DB.Model(&models.Order{}).
		Where(database.TodayCond(h.DB, "date_added")).Count(&ordersToday)

	// 30-day trend (daily orders + sales)
	type trendRow struct {
		Date   string          `json:"date"`
		Orders int64           `json:"orders"`
		Sales  decimal.Decimal `json:"sales"`
	}
	trend := []trendRow{}
	dayExpr := database.DateFmt(h.DB, "date_added")
	h.DB.Model(&models.Order{}).
		Select(dayExpr+" as date, COUNT(*) as orders, COALESCE(SUM(total),0) as sales").
		Where(database.DaysAgo(h.DB, "date_added", 30)+" AND order_status_id NOT IN ?", []uint{models.OrderStatusCanceled}).
		Group(dayExpr).
		Order("date").
		Scan(&trend)

	// pending work queues
	var pendingReturns, pendingReviews int64
	h.DB.Model(&models.ReturnRequest{}).Where("status = ?", models.ReturnStatusPending).Count(&pendingReturns)
	h.DB.Model(&models.Review{}).Where("status = ?", false).Count(&pendingReviews)

	c.JSON(http.StatusOK, gin.H{
		"totalSales":     totalSales,
		"totalOrders":    totalOrders,
		"totalCustomers": totalCustomers,
		"ordersToday":    ordersToday,
		"trend":          trend,
		"pendingReturns": pendingReturns,
		"pendingReviews": pendingReviews,
	})
}
