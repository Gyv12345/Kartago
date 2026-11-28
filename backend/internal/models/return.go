package models

import "time"

// Return statuses.
const (
	ReturnStatusPending  = "pending"
	ReturnStatusApproved = "approved"
	ReturnStatusRejected = "rejected"
	ReturnStatusRefunded = "refunded"
	ReturnStatusClosed   = "closed"
)

// ReturnRequest (OpenCart: oc_return).
type ReturnRequest struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	OrderID     uint      `gorm:"index;not null" json:"orderId"`
	OrderNo     string    `gorm:"size:32;not null" json:"orderNo"`
	CustomerID  *uint     `gorm:"index" json:"customerId"`
	ProductID   *uint     `gorm:"index" json:"productId"`
	ProductName string    `gorm:"size:255;not null" json:"productName"`
	Model       string    `gorm:"size:64" json:"model"`
	Quantity    int       `gorm:"not null" json:"quantity"`
	Opened      bool      `gorm:"default:false" json:"opened"`
	Reason      string    `gorm:"size:255" json:"reason"`
	Action      string    `gorm:"size:64" json:"action"`
	Status      string    `gorm:"size:32;not null" json:"status"`
	Comment     string    `gorm:"type:text" json:"comment"`
	DateOrdered time.Time `json:"dateOrdered"`
	DateAdded   time.Time `json:"dateAdded"`
	UpdatedAt   time.Time `json:"updatedAt"`
}
