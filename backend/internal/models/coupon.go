package models

import (
	"time"

	"github.com/shopspring/decimal"
)

// Coupon types (OpenCart: oc_coupon.type).
const (
	CouponTypePercent = "percent"
	CouponTypeFixed   = "fixed"
)

// Coupon (OpenCart: oc_coupon).
type Coupon struct {
	ID              uint            `gorm:"primaryKey" json:"id"`
	Name            string          `gorm:"size:128;not null" json:"name"`
	Code            string          `gorm:"size:32;uniqueIndex;not null" json:"code"`
	Type            string          `gorm:"size:16;not null" json:"type"`
	Discount        decimal.Decimal `gorm:"type:decimal(15,4);not null" json:"discount"`
	Total           decimal.Decimal `gorm:"type:decimal(15,4)" json:"total"`
	Logged          bool            `gorm:"default:false" json:"logged"`
	Shipping        bool            `gorm:"default:false" json:"shipping"`
	TotalUsed       uint            `gorm:"not null;default:0" json:"totalUsed"`
	DateStart       *time.Time      `json:"dateStart"`
	DateEnd         *time.Time      `json:"dateEnd"`
	UsesPerCustomer int             `gorm:"default:0" json:"usesPerCustomer"`
	Status          bool            `gorm:"default:true" json:"status"`
	CreatedAt       time.Time       `json:"createdAt"`
	UpdatedAt       time.Time       `json:"updatedAt"`
}
