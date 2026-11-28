package models

import (
	"time"

	"github.com/shopspring/decimal"
)

// Inquiry is a quote request submitted from the shop (product page CTA
// or contact form). Leads are listed in the admin console.
type Inquiry struct {
	ID        uint            `gorm:"primaryKey" json:"id"`
	Name      string          `json:"name"`
	Contact   string          `json:"contact"`
	ProductID *uint           `json:"productId"`
	Product   *Product        `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	Message   string          `json:"message"`
	Budget    decimal.Decimal `json:"budget"`
	Source    string          `json:"source"` // product | contact | whatsapp
	Status    string          `json:"status"` // new | contacted | won | closed
	CreatedAt time.Time       `json:"createdAt"`
}

// InquiryNote is a follow-up entry on a lead: staff notes and the AI
// autoresponder's reply live here, forming the conversation timeline.
type InquiryNote struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	InquiryID uint      `gorm:"index;not null" json:"inquiryId"`
	Author    string    `gorm:"size:64" json:"author"` // admin username or "ai"
	Body      string    `gorm:"type:text" json:"body"`
	CreatedAt time.Time `json:"createdAt"`
}
