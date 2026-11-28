// Shop handlers: auth, cart, orders.
package shop

import (
	"net/http"
	"strconv"
	"time"

	"github.com/dulizhan/gocart/internal/middleware"
	"github.com/dulizhan/gocart/internal/services"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Auth handlers.
type Auth struct {
	DB     *gorm.DB
	Secret string
}

// Register handles POST /api/v1/auth/register.
func (h *Auth) Register(c *gin.Context) {
	var in services.RegisterInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cust, err := services.Register(h.DB, &in)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	token, _ := middleware.IssueToken(h.Secret, cust.ID, "customer", 1, 30*24*time.Hour)
	c.JSON(http.StatusOK, gin.H{"token": token, "customer": cust})
}

// Login handles POST /api/v1/auth/login.
func (h *Auth) Login(c *gin.Context) {
	var in struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cust, err := services.LoginCustomer(h.DB, in.Email, in.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	token, _ := middleware.IssueToken(h.Secret, cust.ID, "customer", 1, 30*24*time.Hour)
	c.JSON(http.StatusOK, gin.H{"token": token, "customer": cust})
}

// Account handlers.
type Account struct {
	DB *gorm.DB
}

// Profile handles GET /api/v1/account.
func (h *Account) Profile(c *gin.Context) {
	id := middleware.CustomerIDOf(c)
	cust, addrs, err := services.CustomerProfile(h.DB, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"customer": cust, "addresses": addrs})
}

// UpdateProfile handles PUT /api/v1/account.
func (h *Account) UpdateProfile(c *gin.Context) {
	var in services.ProfileInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cust, err := services.UpdateProfile(h.DB, middleware.CustomerIDOf(c), &in)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"customer": cust})
}

// AddAddress handles POST /api/v1/account/addresses.
func (h *Account) AddAddress(c *gin.Context) {
	var in services.AddressInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	a, err := services.CreateAddress(h.DB, middleware.CustomerIDOf(c), &in)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, a)
}

// DeleteAddress handles DELETE /api/v1/account/addresses/:id.
func (h *Account) DeleteAddress(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := services.DeleteAddress(h.DB, middleware.CustomerIDOf(c), uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
