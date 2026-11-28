package models

import "time"

// Subscriber is a newsletter/email-or-sms signup
// (Burrow-style "subscribe to unlock free shipping").
type Subscriber struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Email     string    `gorm:"size:191;index" json:"email"`
	Phone     string    `gorm:"size:32;index" json:"phone"`
	Source    string    `gorm:"size:32" json:"source"` // footer | checkout
	CreatedAt time.Time `json:"createdAt"`
}
