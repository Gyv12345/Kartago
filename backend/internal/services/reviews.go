// Review services (OpenCart: catalog/review with moderation).
package services

import (
	"errors"
	"time"

	"github.com/dulizhan/gocart/internal/models"
	"gorm.io/gorm"
)

// SubmitReviewInput is the customer review payload.
type SubmitReviewInput struct {
	Text   string `json:"text" binding:"required"`
	Rating int    `json:"rating" binding:"required,min=1,max=5"`
}

// SubmitReview creates a pending review from a logged-in customer.
func SubmitReview(db *gorm.DB, productID uint, customerID uint, author string, in *SubmitReviewInput) (*models.Review, error) {
	if in.Rating < 1 || in.Rating > 5 {
		return nil, errors.New("rating must be 1-5")
	}
	var count int64
	db.Model(&models.Product{}).Where("id = ?", productID).Count(&count)
	if count == 0 {
		return nil, errors.New("product not found")
	}
	r := models.Review{
		ProductID:  productID,
		CustomerID: &customerID,
		Author:     author,
		Text:       in.Text,
		Rating:     in.Rating,
		Status:     false, // moderation queue (OpenCart default)
		DateAdded:  time.Now(),
	}
	if err := db.Create(&r).Error; err != nil {
		return nil, err
	}
	return &r, nil
}

// ApprovedReviews lists visible reviews for a product.
func ApprovedReviews(db *gorm.DB, productID uint) []models.Review {
	items := []models.Review{}
	db.Where("product_id = ? AND status = true", productID).Order("id DESC").Limit(50).Find(&items)
	return items
}

// RatingSummary returns average rating + approved count.
func RatingSummary(db *gorm.DB, productID uint) (float64, int64) {
	var avg float64
	var total int64
	db.Model(&models.Review{}).
		Where("product_id = ? AND status = true", productID).
		Count(&total)
	if total > 0 {
		db.Model(&models.Review{}).
			Select("COALESCE(AVG(rating), 0)").
			Where("product_id = ? AND status = true", productID).
			Scan(&avg)
	}
	return avg, total
}

// AdminListReviews lists all reviews for moderation.
func AdminListReviews(db *gorm.DB, onlyPending bool) []models.Review {
	items := []models.Review{}
	q := db.Order("id DESC").Limit(200)
	if onlyPending {
		q = q.Where("status = ?", false)
	}
	q.Find(&items)
	return items
}

// SetReviewStatus approves or rejects one review.
func SetReviewStatus(db *gorm.DB, id uint, approved bool) error {
	res := db.Model(&models.Review{}).Where("id = ?", id).Update("status", approved)
	if res.RowsAffected == 0 {
		return errors.New("review not found")
	}
	return res.Error
}
