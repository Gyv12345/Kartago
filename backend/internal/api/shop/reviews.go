// Shop handlers: reviews + returns (buyer side).
package shop

import (
	"net/http"
	"strconv"

	"github.com/dulizhan/gocart/internal/middleware"
	"github.com/dulizhan/gocart/internal/services"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ReviewHandlers serve review endpoints.
type ReviewHandlers struct {
	DB *gorm.DB
}

// GetReviews handles GET /api/v1/products/:id/reviews.
func (h *ReviewHandlers) GetReviews(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	c.JSON(http.StatusOK, gin.H{
		"reviews": services.ApprovedReviews(h.DB, uint(id)),
		"summary": ratingSummaryOf(h.DB, uint(id)),
	})
}

// ratingSummary returns {avg, count}.
func ratingSummaryOf(db *gorm.DB, productID uint) gin.H {
	avg, count := services.RatingSummary(db, productID)
	return gin.H{"avg": avg, "count": count}
}

// SubmitReview handles POST /api/v1/products/:id/reviews (auth).
func (h *ReviewHandlers) SubmitReview(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var in services.SubmitReviewInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cust, err := services.CustomerByID(h.DB, middleware.CustomerIDOf(c))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	r, err := services.SubmitReview(h.DB, uint(id), cust.ID, cust.Firstname+" "+cust.Lastname, &in)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"review": r})
}

// ReturnHandlers serve buyer return endpoints.
type ReturnHandlers struct {
	DB *gorm.DB
}

// CreateReturn handles POST /api/v1/returns (auth).
func (h *ReturnHandlers) CreateReturn(c *gin.Context) {
	var in services.CreateReturnInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	r, err := services.CreateReturn(h.DB, middleware.CustomerIDOf(c), &in)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"return": r})
}

// MyReturns handles GET /api/v1/account/returns (auth).
func (h *ReturnHandlers) MyReturns(c *gin.Context) {
	c.JSON(http.StatusOK, services.ListMyReturns(h.DB, middleware.CustomerIDOf(c)))
}

// Subscribe handles POST /api/v1/subscribe (public, footer signup).
func (h *ReturnHandlers) Subscribe(c *gin.Context) {
	var in struct {
		Email string `json:"email"`
		Phone string `json:"phone"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	s, err := services.Subscribe(h.DB, in.Email, in.Phone, "footer")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true, "subscriber": s})
}
