// Place-order transaction + coupon validation
// (OpenCart: checkout/confirm + coupon library).
package services

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/dulizhan/gocart/internal/models"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// PlaceOrderInput bundles checkout identity + cart identity.
type PlaceOrderInput struct {
	Checkout      CheckoutInput
	CustomerID    uint
	Session       string
	LangID        uint
	CurrencyCode  string
	CurrencyValue decimal.Decimal
	IP            string
	UserAgent     string
	StoreName     string
}

// validCoupon checks date window / min total / usage.
func validCoupon(db *gorm.DB, code string, subTotal decimal.Decimal, customerID uint) (*models.Coupon, error) {
	var cp models.Coupon
	err := db.Where("code = ? AND status = true", code).First(&cp).Error
	if err != nil {
		return nil, errors.New("coupon not found")
	}
	now := time.Now()
	if cp.DateStart != nil && now.Before(*cp.DateStart) {
		return nil, errors.New("coupon not active yet")
	}
	if cp.DateEnd != nil && now.After(*cp.DateEnd) {
		return nil, errors.New("coupon expired")
	}
	if cp.Total.GreaterThan(decimal.Zero) && subTotal.LessThan(cp.Total) {
		return nil, fmt.Errorf("coupon requires subtotal >= %s", cp.Total)
	}
	if cp.Logged && customerID == 0 {
		return nil, errors.New("coupon requires login")
	}
	return &cp, nil
}

// couponDiscount computes the discount amount for a coupon.
func couponDiscount(cp *models.Coupon, subTotal decimal.Decimal) decimal.Decimal {
	if cp.Type == models.CouponTypePercent {
		return subTotal.Mul(cp.Discount).Div(decimal.NewFromInt(100))
	}
	// fixed: capped at subtotal
	if cp.Discount.GreaterThan(subTotal) {
		return subTotal
	}
	return cp.Discount
}

// ValidateCouponForCart is the exported coupon check for checkout preview.
func ValidateCouponForCart(db *gorm.DB, code string, subTotal decimal.Decimal, customerID uint) (*models.Coupon, decimal.Decimal, error) {
	cp, err := validCoupon(db, code, subTotal, customerID)
	if err != nil {
		return nil, decimal.Zero, err
	}
	return cp, couponDiscount(cp, subTotal), nil
}

// PlaceOrder runs the whole checkout in one transaction:
// reprice cart -> validate coupon -> create order rows -> decrement
// stock -> increment coupon usage -> clear cart.
func PlaceOrder(db *gorm.DB, in *PlaceOrderInput) (*models.Order, error) {
	// payment method must exist and be enabled (admin-configurable)
	if !EnabledPaymentCodes(db)[in.Checkout.PaymentCode] {
		return nil, fmt.Errorf("payment method unavailable: %s", in.Checkout.PaymentCode)
	}
	methods := PaymentMethodsOf(db)
	langID := in.LangID
	if langID == 0 {
		langID = 1
	}

	var order *models.Order
	err := db.Transaction(func(tx *gorm.DB) error {
		lines, err := CartView(tx, in.CustomerID, in.Session, langID)
		if err != nil {
			return err
		}
		if len(lines) == 0 {
			return errors.New("cart is empty")
		}

		sub := decimal.Zero
		for _, l := range lines {
			sub = sub.Add(l.LineTotal)
		}

		ship, _, _, err := shippingCostFor(tx, sub)
		if err != nil {
			return err
		}

		// coupon
		couponOff := decimal.Zero
		var coupon *models.Coupon
		if in.Checkout.CouponCode != "" {
			coupon, err = validCoupon(tx, in.Checkout.CouponCode, sub, in.CustomerID)
			if err != nil {
				return err
			}
			couponOff = couponDiscount(coupon, sub)
		}

		total := sub.Add(ship).Sub(couponOff)
		if total.LessThanOrEqual(decimal.Zero) {
			return errors.New("order total must be positive")
		}

		// stock validation
		for _, l := range lines {
			var p models.Product
			if err := tx.First(&p, l.ProductID).Error; err != nil {
				return fmt.Errorf("product %d missing", l.ProductID)
			}
			if p.Subtract && p.Quantity < l.Quantity {
				return fmt.Errorf("insufficient stock for %s", p.Name)
			}
		}

		// create order (totals stored in selected currency, OpenCart style)
		payName, _ := paymentDisplay(methods, in.Checkout.PaymentCode, in.LangID)
	o := models.Order{
			OrderNo:         fmt.Sprintf("GO%s%04d", time.Now().Format("20060102150405"), in.CustomerID%10000),
			OrderStatusID:   models.OrderStatusPending,
			StoreName:       in.StoreName,
			Firstname:       in.Checkout.Firstname,
			Lastname:        in.Checkout.Lastname,
			Email:           in.Checkout.Email,
			Telephone:       in.Checkout.Telephone,
			Comment:         in.Checkout.Comment,
			PaymentAddress:  addrLine(in.Checkout.Address1, in.Checkout.Address2, in.Checkout.City, in.Checkout.Province, in.Checkout.Country, in.Checkout.Postcode),
			ShippingAddress: addrLine(in.Checkout.Address1, in.Checkout.Address2, in.Checkout.City, in.Checkout.Province, in.Checkout.Country, in.Checkout.Postcode),
			ShippingMethod:  "flat",
			ShippingCode:    "flat.flat",
			ShippingCost:    ship,
			PaymentMethod:   payName,
			PaymentCode:     in.Checkout.PaymentCode,
			CurrencyCode:    in.CurrencyCode,
			CurrencyValue:   in.CurrencyValue,
			LanguageCode:    "zh-cn",
			IP:              in.IP,
			UserAgent:       in.UserAgent,
			Total:           total,
			DateAdded:       time.Now(),
			DateModified:    time.Now(),
		}
		if in.CustomerID > 0 {
			o.CustomerID = &in.CustomerID
		}

		if err := tx.Create(&o).Error; err != nil {
			return err
		}

		// line items + option snapshots + stock decrement
		for _, l := range lines {
			op := models.OrderProduct{
				OrderID: o.ID, ProductID: &l.ProductID,
				Name: l.Name, Model: l.Model,
				Quantity: l.Quantity,
				Price:    l.UnitPrice, Total: l.LineTotal,
			}
			if err := tx.Create(&op).Error; err != nil {
				return err
			}
			for _, ov := range l.Options {
				oo := models.OrderOption{
					OrderProductID: op.ID, Name: ov.Name, Value: ov.Value,
				}
				if err := tx.Create(&oo).Error; err != nil {
					return err
				}
			}
			if err := tx.Model(&models.Product{}).Where("id = ?", l.ProductID).
				UpdateColumn("quantity", gorm.Expr("quantity - ?", l.Quantity)).Error; err != nil {
				return err
			}
		}

		// order totals rows (OpenCart order_total style)
		shipTitle := "运费"
		if ship.IsZero() {
			shipTitle = "免运费"
		}
		totals := []models.OrderTotal{
			{OrderID: o.ID, Code: "sub_total", Title: "商品小计", Value: sub, SortOrder: 1},
			{OrderID: o.ID, Code: "shipping", Title: shipTitle, Value: ship, SortOrder: 2},
		}
		if coupon != nil {
			totals = append(totals, models.OrderTotal{OrderID: o.ID, Code: "coupon", Title: "优惠券 " + coupon.Code, Value: couponOff.Neg(), SortOrder: 3})
		}
		totals = append(totals, models.OrderTotal{OrderID: o.ID, Code: "total", Title: "订单总额", Value: total, SortOrder: 4})
		if err := tx.Create(&totals).Error; err != nil {
			return err
		}

		// order history: initial pending entry
		h := models.OrderHistory{
			OrderID: o.ID, OrderStatusID: models.OrderStatusPending,
			Comment: "订单创建", DateAdded: time.Now(),
		}
		if err := tx.Create(&h).Error; err != nil {
			return err
		}

		// coupon usage
		if coupon != nil {
			if err := tx.Model(&models.Coupon{}).Where("id = ?", coupon.ID).
				UpdateColumn("total_used", gorm.Expr("total_used + 1")).Error; err != nil {
				return err
			}
		}

		// clear cart
		if err := cartScope(tx, in.CustomerID, in.Session).Delete(&models.CartItem{}).Error; err != nil {
			return err
		}

		order = &o
		return nil
	})

	if err != nil {
		return nil, err
	}
	return order, nil
}

// addrLine renders the address snapshot line (OpenCart payment_* fields).
func addrLine(a1, a2, city, prov, country, postcode string) string {
	parts := []string{}
	for _, s := range []string{a1, a2, city, prov, country, postcode} {
		if s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, " ")
}
