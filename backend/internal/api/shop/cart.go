// Shop cart handlers.
package shop

import (
	"net/http"
	"strconv"

	"github.com/dulizhan/gocart/internal/middleware"
	"github.com/dulizhan/gocart/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// CartHandlers serve /api/v1/cart endpoints.
type CartHandlers struct {
	DB *gorm.DB
}

// sessionOf reads the guest session token.
func sessionOf(c *gin.Context) string {
	return c.GetHeader("X-Session-Token")
}

// cartCount counts total quantity in the list.
func cartCount(lines []services.CartItemView) int {
	n := 0
	for _, l := range lines {
		n += l.Quantity
	}
	return n
}

// GetCart handles GET /api/v1/cart.
func (h *CartHandlers) GetCart(c *gin.Context) {
	lines, err := services.CartView(h.DB, middleware.CustomerIDOf(c), sessionOf(c), middleware.LanguageIDOf(c))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	sub := decimal.Zero
	for _, l := range lines {
		sub = sub.Add(l.LineTotal)
	}
	c.JSON(http.StatusOK, gin.H{
		"items":    lines,
		"subTotal": sub,
		"count":    cartCount(lines),
	})
}

// AddItem handles POST /api/v1/cart/items.
func (h *CartHandlers) AddItem(c *gin.Context) {
	var in struct {
		ProductId uint                      `json:"productId"`
		Quantity  int                       `json:"quantity"`
		Options   []services.CartLineOption `json:"options"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	item, err := services.AddToCart(h.DB, middleware.CustomerIDOf(c), sessionOf(c), in.ProductId, in.Quantity, in.Options)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"item": item})
}

// UpdateItem handles PUT /api/v1/cart/items/:id.
func (h *CartHandlers) UpdateItem(c *gin.Context) {
	var in struct {
		Quantity int `json:"quantity"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := services.UpdateCartQty(h.DB, middleware.CustomerIDOf(c), sessionOf(c), uint(id), in.Quantity); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// RemoveItem handles DELETE /api/v1/cart/items/:id.
func (h *CartHandlers) RemoveItem(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := services.RemoveCartItem(h.DB, middleware.CustomerIDOf(c), sessionOf(c), uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
