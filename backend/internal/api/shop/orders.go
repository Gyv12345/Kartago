// Shop checkout + order handlers.
package shop

import (
	"net/http"
	"strconv"

	"github.com/dulizhan/gocart/internal/middleware"
	"github.com/dulizhan/gocart/internal/models"
	"github.com/dulizhan/gocart/internal/services"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// OrderHandlers serve checkout and order endpoints.
type OrderHandlers struct {
	DB     *gorm.DB
	Secret string
}

// GetCheckout handles GET /api/v1/checkout.
func (h *OrderHandlers) GetCheckout(c *gin.Context) {
	s, err := services.CheckoutView(h.DB, middleware.CustomerIDOf(c), sessionOf(c), middleware.LanguageIDOf(c))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, s)
}

// ApplyCoupon handles POST /api/v1/checkout/coupon.
func (h *OrderHandlers) ApplyCoupon(c *gin.Context) {
	var in struct {
		Code string `json:"code"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s, err := services.CheckoutView(h.DB, middleware.CustomerIDOf(c), sessionOf(c), middleware.LanguageIDOf(c))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cp, off, cerr := services.ValidateCouponForCart(h.DB, in.Code, s.SubTotal, middleware.CustomerIDOf(c))
	if cerr != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": cerr.Error()})
		return
	}
	s.CouponCode = cp.Code
	s.CouponOff = off
	s.Total = s.SubTotal.Add(s.Shipping).Sub(off)
	c.JSON(http.StatusOK, s)
}

// PlaceOrder handles POST /api/v1/orders.
func (h *OrderHandlers) PlaceOrder(c *gin.Context) {
	var in services.CheckoutInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cur := currentCurrency(c, h.DB)
	ord, err := services.PlaceOrder(h.DB, &services.PlaceOrderInput{
		Checkout:      in,
		CustomerID:    middleware.CustomerIDOf(c),
		Session:       sessionOf(c),
		LangID:        middleware.LanguageIDOf(c),
		CurrencyCode:  cur.Code,
		CurrencyValue: cur.Value,
		IP:            c.ClientIP(),
		UserAgent:     c.GetHeader("User-Agent"),
		StoreName:     services.SettingsOf(h.DB)["config_name"],
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"order": ord})
}

// ListOrders handles GET /api/v1/account/orders.
func (h *OrderHandlers) ListOrders(c *gin.Context) {
	orders := []models.Order{}
	if err := h.DB.Where("customer_id = ?", middleware.CustomerIDOf(c)).
		Order("id DESC").Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, orders)
}

// GetOrder returns one order with lines, totals and history.
func (h *OrderHandlers) GetOrder(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var o models.Order
	err := h.DB.First(&o, id).Error
	isOwner := err == nil && o.CustomerID != nil && *o.CustomerID == middleware.CustomerIDOf(c)
	if err != nil || !isOwner {
		c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		return
	}

	prods := []models.OrderProduct{}
	h.DB.Where("order_id = ?", o.ID).Find(&prods)
	totals := []models.OrderTotal{}
	h.DB.Where("order_id = ?", o.ID).Order("sort_order").Find(&totals)
	histories := []models.OrderHistory{}
	h.DB.Where("order_id = ?", o.ID).Order("id").Find(&histories)

	c.JSON(http.StatusOK, gin.H{
		"order":    o,
		"products": prods,
		"totals":   totals,
		"history":  histories,
	})
}

// CancelOrder handles POST /api/v1/orders/:id/cancel (owner, pending only).
func (h *OrderHandlers) CancelOrder(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var o models.Order
	if err := h.DB.First(&o, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		return
	}
	isOwner := o.CustomerID != nil && *o.CustomerID == middleware.CustomerIDOf(c)
	if !isOwner {
		c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		return
	}
	if o.OrderStatusID != models.OrderStatusPending {
		c.JSON(http.StatusBadRequest, gin.H{"error": "only pending orders can be canceled"})
		return
	}
	if err := services.UpdateOrderStatus(h.DB, o.ID, models.OrderStatusCanceled, "买家取消", false); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
