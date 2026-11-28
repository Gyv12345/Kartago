// Newsletter subscription (shop submit + admin list).
package services

import (
	"errors"
	"regexp"

	"github.com/dulizhan/gocart/internal/models"
	"gorm.io/gorm"
)

var emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

// Subscribe stores a newsletter signup (email and/or phone).
func Subscribe(db *gorm.DB, email, phone, source string) (*models.Subscriber, error) {
	if email != "" && !emailRe.MatchString(email) {
		return nil, errors.New("invalid email")
	}
	if email == "" && phone == "" {
		return nil, errors.New("email or phone required")
	}

	// dedupe: same email already subscribed → treat as success (no spam)
	if email != "" {
		var count int64
		db.Model(&models.Subscriber{}).Where("email = ?", email).Count(&count)
		if count > 0 {
			return &models.Subscriber{Email: email, Phone: phone, Source: source}, nil
		}
	}

	s := models.Subscriber{Email: email, Phone: phone, Source: source}
	if err := db.Create(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

// ListSubscribers returns the latest signups for the admin.
func ListSubscribers(db *gorm.DB, limit int) []models.Subscriber {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	items := []models.Subscriber{}
	db.Order("id DESC").Limit(limit).Find(&items)
	return items
}
