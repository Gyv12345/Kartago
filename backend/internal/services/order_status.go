// Order status transitions (OpenCart: sale/order history + stock
// subtract/restore rules).
package services

import (
	"errors"
	"time"

	"github.com/dulizhan/gocart/internal/models"
	"gorm.io/gorm"
)

// UpdateOrderStatus transitions an order and writes history.
// Canceling a pending order restores stock.
func UpdateOrderStatus(db *gorm.DB, orderID uint, statusID uint, comment string, notify bool) error {
	var o models.Order
	if err := db.First(&o, orderID).Error; err != nil {
		return errors.New("order not found")
	}
	if o.OrderStatusID == statusID {
		return nil // no-op
	}

	err := db.Transaction(func(tx *gorm.DB) error {
		if statusID == models.OrderStatusCanceled && o.OrderStatusID == models.OrderStatusPending {
			// restore stock for canceled pending orders
			lines := []models.OrderProduct{}
			tx.Where("order_id = ?", orderID).Find(&lines)
			for _, l := range lines {
				if l.ProductID == nil {
					continue
				}
				tx.Model(&models.Product{}).Where("id = ?", *l.ProductID).
					UpdateColumn("quantity", gorm.Expr("quantity + ?", l.Quantity))
			}
		}
		tx.Model(&models.Order{}).Where("id = ?", orderID).
			Update("order_status_id", statusID)
		h := models.OrderHistory{
			OrderID: orderID, OrderStatusID: statusID,
			Notify: notify, Comment: comment, DateAdded: time.Now(),
		}
		return tx.Create(&h).Error
	})
	return err
}

// OrderWithDetail loads order + products (+options) for admin views.
func OrderWithDetail(db *gorm.DB, orderID uint) (*models.Order, []models.OrderProduct, []models.OrderTotal, []models.OrderHistory, error) {
	var o models.Order
	if err := db.First(&o, orderID).Error; err != nil {
		return nil, nil, nil, nil, err
	}
	prods := []models.OrderProduct{}
	db.Where("order_id = ?", orderID).Find(&prods)
	totals := []models.OrderTotal{}
	db.Where("order_id = ?", orderID).Order("sort_order").Find(&totals)
	histories := []models.OrderHistory{}
	db.Where("order_id = ?", orderID).Order("id").Find(&histories)
	return &o, prods, totals, histories, nil
}
