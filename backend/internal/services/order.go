// Checkout + order services (OpenCart: checkout library, oc_order*).
package services

import (
	"errors"

	"github.com/dulizhan/gocart/internal/models"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// CheckoutSummary is the totals preview shown on checkout.
type CheckoutSummary struct {
	Lines      []CartItemView  `json:"lines"`
	SubTotal   decimal.Decimal `json:"subTotal"`
	Shipping   decimal.Decimal `json:"shipping"`
	CouponCode string          `json:"couponCode,omitempty"`
	CouponOff  decimal.Decimal `json:"couponOff"`
	Total      decimal.Decimal `json:"total"`
	FreeShipAt decimal.Decimal `json:"freeShipAt"`

	// enabled payment methods, localized for the viewer's language
	PaymentMethods []PaymentMethodView `json:"paymentMethods"`
}

// PaymentMethodView is one checkout payment tile in the viewer language.
type PaymentMethodView struct {
	Code string `json:"code"`
	Name string `json:"name"`
	Desc string `json:"desc"`
}

// CheckoutInput is the place-order payload.
type CheckoutInput struct {
	Firstname string `json:"firstname" binding:"required"`
	Lastname  string `json:"lastname" binding:"required"`
	Email     string `json:"email" binding:"required,email"`
	Telephone string `json:"telephone" binding:"required"`
	// shipping address snapshot
	Address1    string `json:"address1" binding:"required"`
	Address2    string `json:"address2"`
	City        string `json:"city" binding:"required"`
	Postcode    string `json:"postcode"`
	Country     string `json:"country"`
	Province    string `json:"province"`
	PaymentCode string `json:"paymentCode" binding:"required"` // bank_transfer | cod
	Comment     string `json:"comment"`
	CouponCode  string `json:"couponCode"`
}

// SettingsOf loads key-value settings into a map.
func SettingsOf(db *gorm.DB) map[string]string {
	rows := []models.Setting{}
	db.Find(&rows)
	m := map[string]string{}
	for _, s := range rows {
		m[s.Key] = s.Value
	}
	return m
}

// shippingCostFor computes flat rate shipping with free threshold.
func shippingCostFor(db *gorm.DB, subTotal decimal.Decimal) (decimal.Decimal, decimal.Decimal, bool, error) {
	s := SettingsOf(db)
	rate, err := decimal.NewFromString(s["shipping_flat_rate"])
	if err != nil {
		rate = decimal.NewFromInt(15)
	}
	free, ferr := decimal.NewFromString(s["shipping_free_threshold"])
	if ferr != nil {
		free = decimal.NewFromInt(299)
	}
	if subTotal.Cmp(free) >= 0 {
		return decimal.Zero, free, true, nil
	}
	return rate, free, false, nil
}

// CheckoutView builds the totals preview for the current cart.
func CheckoutView(db *gorm.DB, customerID uint, session string, langID uint) (*CheckoutSummary, error) {
	lines, err := CartView(db, customerID, session, langID)
	if err != nil {
		return nil, err
	}
	if len(lines) == 0 {
		return nil, errors.New("cart is empty")
	}

	sub := decimal.Zero
	for _, l := range lines {
		sub = sub.Add(l.LineTotal)
	}

	ship, freeAt, _, err := shippingCostFor(db, sub)
	if err != nil {
		return nil, err
	}

	all := PaymentMethodsOf(db)
	methods := []PaymentMethodView{}
	for _, m := range all {
		if !m.Enabled {
			continue
		}
		name, desc := paymentDisplay(all, m.Code, langID)
		methods = append(methods, PaymentMethodView{Code: m.Code, Name: name, Desc: desc})
	}

	return &CheckoutSummary{
		Lines: lines, SubTotal: sub,
		Shipping: ship, FreeShipAt: freeAt,
		Total: sub.Add(ship),
		PaymentMethods: methods,
	}, nil
}
