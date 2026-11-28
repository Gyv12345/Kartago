package models

import "time"

// Review (OpenCart: oc_review, moderation-first workflow).
type Review struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	ProductID  uint      `gorm:"index;not null" json:"productId"`
	CustomerID *uint     `gorm:"index" json:"customerId"`
	Author     string    `gorm:"size:64;not null" json:"author"`
	Text       string    `gorm:"type:text;not null" json:"text"`
	Rating     int       `gorm:"not null" json:"rating"`
	Status     bool      `gorm:"default:false" json:"status"`
	DateAdded  time.Time `json:"dateAdded"`
}
