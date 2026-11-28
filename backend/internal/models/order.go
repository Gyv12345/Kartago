package models

import (
	"time"

	"github.com/shopspring/decimal"
)

// Order statuses (OpenCart default status IDs).
const (
	OrderStatusPending    uint = 1
	OrderStatusProcessing uint = 2
	OrderStatusShipped    uint = 3
	OrderStatusComplete   uint = 5
	OrderStatusCanceled   uint = 7
	OrderStatusRefunded   uint = 11
)

// CartItem (OpenCart: oc_cart) — owned by customer or guest session.
type CartItem struct {
	ID         uint            `gorm:"primaryKey" json:"id"`
	CustomerID *uint           `gorm:"index" json:"-"`
	SessionID  string          `gorm:"size:64;index" json:"-"`
	ProductID  uint            `gorm:"index;not null" json:"productId"`
	Quantity   int             `gorm:"not null" json:"quantity"`
	Options    string          `gorm:"type:text" json:"options"`
	Price      decimal.Decimal `gorm:"type:decimal(15,4);not null" json:"price"`
	DateAdded  time.Time       `json:"dateAdded"`
}

// Order (OpenCart: oc_order), payment/shipping addresses inlined as
// snapshot like OpenCart.
type Order struct {
	ID              uint            `gorm:"primaryKey" json:"id"`
	OrderNo         string          `gorm:"size:32;uniqueIndex;not null" json:"orderNo"`
	OrderStatusID   uint            `gorm:"default:1" json:"orderStatusId"`
	CustomerID      *uint           `gorm:"index" json:"customerId"`
	StoreName       string          `gorm:"size:128" json:"storeName"`
	Firstname       string          `gorm:"size:64;not null" json:"firstname"`
	Lastname        string          `gorm:"size:64;not null" json:"lastname"`
	Email           string          `gorm:"size:191;not null" json:"email"`
	Telephone       string          `gorm:"size:32" json:"telephone"`
	Comment         string          `gorm:"type:text" json:"comment"`
	PaymentAddress  string          `gorm:"size:255;not null" json:"paymentAddress"`
	ShippingAddress string          `gorm:"size:255;not null" json:"shippingAddress"`
	ShippingMethod  string          `gorm:"size:128" json:"shippingMethod"`
	ShippingCode    string          `gorm:"size:32" json:"shippingCode"`
	ShippingCost    decimal.Decimal `gorm:"type:decimal(15,4);not null" json:"shippingCost"`
	PaymentMethod   string          `gorm:"size:128" json:"paymentMethod"`
	PaymentCode     string          `gorm:"size:32" json:"paymentCode"`
	CurrencyCode    string          `gorm:"size:3;not null" json:"currencyCode"`
	CurrencyValue   decimal.Decimal `gorm:"type:decimal(15,8);not null" json:"currencyValue"`
	LanguageCode    string          `gorm:"size:16" json:"languageCode"`
	IP              string          `gorm:"size:64" json:"ip"`
	UserAgent       string          `gorm:"size:255" json:"userAgent"`
	Total           decimal.Decimal `gorm:"type:decimal(15,4);not null" json:"total"`
	DateAdded       time.Time       `json:"dateAdded"`
	DateModified    time.Time       `json:"dateModified"`
}

// OrderProduct is a line snapshot (OpenCart: oc_order_product).
type OrderProduct struct {
	ID        uint            `gorm:"primaryKey" json:"id"`
	OrderID   uint            `gorm:"index;not null" json:"orderId"`
	ProductID *uint           `gorm:"index" json:"productId"`
	Name      string          `gorm:"size:255;not null" json:"name"`
	Model     string          `gorm:"size:64" json:"model"`
	Quantity  int             `gorm:"not null" json:"quantity"`
	Price     decimal.Decimal `gorm:"type:decimal(15,4);not null" json:"price"`
	Total     decimal.Decimal `gorm:"type:decimal(15,4);not null" json:"total"`
	Options   []OrderOption   `gorm:"-" json:"options,omitempty"`
}

// OrderOption is the option snapshot on a line item
// (OpenCart: oc_order_option).
type OrderOption struct {
	ID                   uint   `gorm:"primaryKey" json:"id"`
	OrderProductID       uint   `gorm:"index;not null" json:"orderProductId"`
	ProductOptionID      *uint  `json:"productOptionId"`
	ProductOptionValueID *uint  `json:"productOptionValueId"`
	Name                 string `gorm:"size:128;not null" json:"name"`
	Value                string `gorm:"size:255" json:"value"`
}

// OrderTotal row (OpenCart: oc_order_total).
type OrderTotal struct {
	ID        uint            `gorm:"primaryKey" json:"id"`
	OrderID   uint            `gorm:"index;not null" json:"orderId"`
	Code      string          `gorm:"size:32;not null" json:"code"`
	Title     string          `gorm:"size:255" json:"title"`
	Value     decimal.Decimal `gorm:"type:decimal(15,4);not null" json:"value"`
	SortOrder int             `gorm:"default:0" json:"sortOrder"`
}

// OrderHistory entry (OpenCart: oc_order_history).
type OrderHistory struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	OrderID       uint      `gorm:"index;not null" json:"orderId"`
	OrderStatusID uint      `gorm:"not null" json:"orderStatusId"`
	Notify        bool      `gorm:"default:false" json:"notify"`
	Comment       string    `gorm:"type:text" json:"comment"`
	DateAdded     time.Time `json:"dateAdded"`
}
