// Payment method configuration: stored as a JSON array in the settings
// table under key "payment_methods" (admin-editable), consumed by the
// storefront checkout and validated at order placement.
package services

import (
	"encoding/json"
	"fmt"
	"sort"

	"github.com/dulizhan/gocart/internal/models"
	"gorm.io/gorm"
)

// Setting key holding the JSON array.
const paymentMethodsKey = "payment_methods"

// PaymentMethod is one configurable checkout payment option.
type PaymentMethod struct {
	Code    string `json:"code"`    // stable id sent as paymentCode on orders
	Enabled bool   `json:"enabled"` // off = hidden from checkout, rejected on order
	Sort    int    `json:"sort"`    // display order, ascending
	NameZh  string `json:"nameZh"`  // display name, 简体
	NameEn  string `json:"nameEn"`  // display name, English
	DescZh  string `json:"descZh"`  // one-line explanation, 简体
	DescEn  string `json:"descEn"`  // one-line explanation, English
}

// defaultPaymentMethods seeds first-boot config and any deployment that
// has never saved the setting.
func defaultPaymentMethods() []PaymentMethod {
	return []PaymentMethod{
		{Code: "whatsapp", Enabled: true, Sort: 1,
			NameZh: "WhatsApp 下单", NameEn: "Order via WhatsApp",
			DescZh: "提交订单后通过 WhatsApp 联系客服完成付款",
			DescEn: "Submit the order, then message us on WhatsApp to arrange payment"},
		{Code: "bank_transfer", Enabled: true, Sort: 2,
			NameZh: "银行转账", NameEn: "Bank Transfer",
			DescZh: "下单后转账至对公账户，客服确认到账后发货",
			DescEn: "Pay by bank transfer; ships after confirmation"},
		{Code: "cod", Enabled: true, Sort: 3,
			NameZh: "货到付款", NameEn: "Cash on Delivery",
			DescZh: "收货时向快递员支付现金",
			DescEn: "Pay the courier on arrival"},
	}
}

// PaymentMethodsOf loads the configured list, sorted by Sort then code.
// Missing/corrupt config falls back to the defaults.
func PaymentMethodsOf(db *gorm.DB) []PaymentMethod {
	var s models.Setting
	err := db.Where(map[string]any{"key": paymentMethodsKey}).First(&s).Error
	if err != nil {
		return defaultPaymentMethods()
	}
	list := []PaymentMethod{}
	if err := json.Unmarshal([]byte(s.Value), &list); err != nil || len(list) == 0 {
		return defaultPaymentMethods()
	}
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].Sort != list[j].Sort {
			return list[i].Sort < list[j].Sort
		}
		return list[i].Code < list[j].Code
	})
	return list
}

// SavePaymentMethods writes the list back to the settings table.
func SavePaymentMethods(db *gorm.DB, list []PaymentMethod) error {
	for i := range list {
		if list[i].Code == "" {
			return fmt.Errorf("payment method code is required")
		}
	}
	raw, err := json.Marshal(list)
	if err != nil {
		return err
	}
	var s models.Setting
	if err := db.Where(map[string]any{"key": paymentMethodsKey}).First(&s).Error; err != nil {
		s = models.Setting{Key: paymentMethodsKey}
	}
	s.Value = string(raw)
	return db.Save(&s).Error
}

// EnabledPaymentCodes returns the set of payment codes that may appear
// on an order right now.
func EnabledPaymentCodes(db *gorm.DB) map[string]bool {
	out := map[string]bool{}
	for _, m := range PaymentMethodsOf(db) {
		if m.Enabled {
			out[m.Code] = true
		}
	}
	return out
}

// paymentDisplay resolves the localized display title for a code.
// Falls back to the code itself when unconfigured.
func paymentDisplay(list []PaymentMethod, code string, langID uint) (name, desc string) {
	// langID: 1=zh-cn, 2=en-gb, 3=zh-tw (languages table order)
	for _, m := range list {
		if m.Code != code {
			continue
		}
		if langID == 2 {
			if m.NameEn != "" {
				name = m.NameEn
			}
			if m.DescEn != "" {
				desc = m.DescEn
			}
		} else {
			if m.NameZh != "" {
				name = m.NameZh
			}
			if m.DescZh != "" {
				desc = m.DescZh
			}
		}
		if name == "" {
			name = code
		}
		return name, desc
	}
	return code, ""
}
