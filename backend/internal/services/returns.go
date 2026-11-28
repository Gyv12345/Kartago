// Return-request services (OpenCart: sale/return).
package services

import (
	"errors"
	"time"

	"github.com/dulizhan/gocart/internal/models"
	"gorm.io/gorm"
)

// CreateReturnInput is the buyer's return request payload.
type CreateReturnInput struct {
	OrderProductID uint   `json:"orderProductId" binding:"required"`
	Quantity       int    `json:"quantity" binding:"required,min=1"`
	Opened         bool   `json:"opened"`
	Reason         string `json:"reason" binding:"required"`
	Comment        string `json:"comment"`
}

// CreateReturn files a return request for one order line.
// The line must belong to the customer's own order.
func CreateReturn(db *gorm.DB, customerID uint, in *CreateReturnInput) (*models.ReturnRequest, error) {
	var op models.OrderProduct
	if err := db.First(&op, in.OrderProductID).Error; err != nil {
		return nil, errors.New("order line not found")
	}
	var o models.Order
	if err := db.First(&o, op.OrderID).Error; err != nil {
		return nil, errors.New("order not found")
	}
	if o.CustomerID == nil || *o.CustomerID != customerID {
		return nil, errors.New("not your order")
	}

	var existed int64
	db.Model(&models.ReturnRequest{}).Where("order_id = ? AND product_id = ? AND status = ?",
		o.ID, op.ProductID, models.ReturnStatusPending).Count(&existed)
	if existed > 0 {
		return nil, errors.New("return already pending for this product")
	}

	r := models.ReturnRequest{
		OrderID:     o.ID,
		OrderNo:     o.OrderNo,
		CustomerID:  &customerID,
		ProductID:   op.ProductID,
		ProductName: op.Name,
		Model:       op.Model,
		Quantity:    in.Quantity,
		Opened:      in.Opened,
		Reason:      in.Reason,
		Action:      "refund",
		Status:      models.ReturnStatusPending,
		Comment:     in.Comment,
		DateOrdered: o.DateAdded,
		DateAdded:   time.Now(),
	}
	if err := db.Create(&r).Error; err != nil {
		return nil, err
	}
	return &r, nil
}

// ListMyReturns lists the customer's return requests.
func ListMyReturns(db *gorm.DB, customerID uint) []models.ReturnRequest {
	items := []models.ReturnRequest{}
	db.Where("customer_id = ?", customerID).Order("id DESC").Find(&items)
	return items
}

// AdminListReturns lists all return requests (optionally by status).
func AdminListReturns(db *gorm.DB, status string) []models.ReturnRequest {
	items := []models.ReturnRequest{}
	q := db.Order("id DESC").Limit(200)
	if status != "" {
		q = q.Where("status = ?", status)
	}
	q.Find(&items)
	return items
}

// UpdateReturnStatus transitions a return request (admin side).
func UpdateReturnStatus(db *gorm.DB, id uint, status string) (*models.ReturnRequest, error) {
	switch status {
	case models.ReturnStatusPending, models.ReturnStatusApproved,
		models.ReturnStatusRejected, models.ReturnStatusRefunded, models.ReturnStatusClosed:
	default:
		return nil, errors.New("invalid status")
	}
	var r models.ReturnRequest
	if err := db.First(&r, id).Error; err != nil {
		return nil, errors.New("return not found")
	}
	if err := db.Model(&r).Update("status", status).Error; err != nil {
		return nil, err
	}
	return &r, nil
}
