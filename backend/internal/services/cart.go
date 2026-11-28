// Cart services: server-persisted cart for guests and customers
// (OpenCart: oc_cart + cart library pricing).
package services

import (
	"encoding/json"
	"errors"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/dulizhan/gocart/internal/models"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// CartLineOption is one chosen option on a cart line.
type CartLineOption struct {
	ProductOptionID      uint    `json:"productOptionId"`
	ProductOptionValueID uint    `json:"productOptionValueId"`
	Text                 *string `json:"text,omitempty"`
}

// CartOptionView is a resolved option label pair.
type CartOptionView struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// CartItemView is the API shape of a cart line with live pricing.
type CartItemView struct {
	ID        uint             `json:"id"`
	ProductID uint             `json:"productId"`
	Name      string           `json:"name"`
	Model     string           `json:"model"`
	Image     string           `json:"image"`
	Quantity  int              `json:"quantity"`
	Options   []CartOptionView `json:"options"`
	UnitPrice decimal.Decimal  `json:"unitPrice"`
	LineTotal decimal.Decimal  `json:"lineTotal"`
	Stock     int              `json:"stock"`
	Minimum   int              `json:"minimum"`
}

// cartScope returns the query scoped to customer or guest session.
func cartScope(db *gorm.DB, customerID uint, session string) *gorm.DB {
	if customerID > 0 {
		return db.Where("customer_id = ?", customerID)
	}
	return db.Where("session_id = ?", session)
}

// resolveOptions validates chosen options against product config.
// Returns display labels, price delta and a canonical signature
// used to merge identical lines.
func resolveOptions(db *gorm.DB, productID uint, langID uint, chosen []CartLineOption) ([]CartOptionView, decimal.Decimal, string, error) {
	labels := []CartOptionView{}
	delta := decimal.Zero

	if len(chosen) == 0 {
		return labels, delta, "[]", nil
	}

	// load this product's option config
	poRows := []models.ProductOption{}
	db.Preload("Option").Preload("Option.Descriptions").
		Preload("Values").Preload("Values.OptionValue").Preload("Values.OptionValue.Descriptions").
		Where("product_id = ?", productID).Find(&poRows)

	for _, ch := range chosen {
		var po *models.ProductOption
		for i := range poRows {
			if poRows[i].ID == ch.ProductOptionID {
				po = &poRows[i]
				break
			}
		}
		if po == nil {
			return nil, decimal.Zero, "", errors.New("invalid option")
		}

		name := firstDesc(po.Option.Descriptions)
		value := ""
		if ch.ProductOptionValueID > 0 {
			pov := findPOV(po, ch.ProductOptionValueID)
			if pov == nil {
				return nil, decimal.Zero, "", errors.New("invalid option value")
			}
			value = povValueName(pov)
			if pov.PricePrefix == "-" {
				delta = delta.Sub(pov.Price)
			} else {
				delta = delta.Add(pov.Price)
			}
		} else if ch.Text != nil {
			value = *ch.Text
		}
		labels = append(labels, CartOptionView{Name: name, Value: value})
	}

	sig := canonicalSignature(labels)
	return labels, delta, sig, nil
}

// canonicalSignature builds a stable merge signature from labels.
func canonicalSignature(labels []CartOptionView) string {
	parts := []string{}
	for _, l := range labels {
		parts = append(parts, l.Name+"="+l.Value)
	}
	sort.Strings(parts)
	return strings.Join(parts, "|")
}

func firstDesc(descs []models.OptionDescription) string {
	if len(descs) == 0 {
		return ""
	}
	return descs[0].Name
}

func findPOV(po *models.ProductOption, id uint) *models.ProductOptionValue {
	for i := range po.Values {
		if po.Values[i].ID == id {
			return &po.Values[i]
		}
	}
	return nil
}

func povValueName(pov *models.ProductOptionValue) string {
	if pov.OptionValue != nil && len(pov.OptionValue.Descriptions) > 0 {
		return pov.OptionValue.Descriptions[0].Name
	}
	return ""
}

// loadCartItems returns raw cart rows for the identity.
func loadCartItems(db *gorm.DB, customerID uint, session string) []models.CartItem {
	items := []models.CartItem{}
	cartScope(db, customerID, session).Order("date_added").Find(&items)
	return items
}

// parseLineOptions decodes stored option JSON.
func parseLineOptions(raw string) []CartLineOption {
	opts := []CartLineOption{}
	_ = json.Unmarshal([]byte(raw), &opts)
	return opts
}

// AddToCart validates product/options and adds or merges a cart line.
func AddToCart(db *gorm.DB, customerID uint, session string, productID uint, qty int, chosen []CartLineOption) (*models.CartItem, error) {
	if qty < 1 {
		qty = 1
	}
	var p models.Product
	if err := db.First(&p, productID).Error; err != nil {
		return nil, errors.New("product not found")
	}
	if !p.Status {
		return nil, errors.New("product unavailable")
	}

	_, delta, sig, err := resolveOptions(db, productID, 1, chosen)
	if err != nil {
		return nil, err
	}

	// validate per-option-value stock (each color/size has its own stock)
	if err := checkOptionStock(db, productID, chosen); err != nil {
		return nil, err
	}

	// merge with an identical existing line
	items := loadCartItems(db, customerID, session)
	for i := range items {
		if items[i].ProductID != productID {
			continue
		}
		if lineSignature(parseLineOptions(items[i].Options)) == sig {
			items[i].Quantity += qty
			if err := db.Save(&items[i]).Error; err != nil {
				return nil, err
			}
			return &items[i], nil
		}
	}

	unit := priceForQuantity(&p, qty).Add(delta)
	item := models.CartItem{
		ProductID: productID,
		Quantity:  qty,
		Options:   mustJSON(chosen),
		Price:     unit,
		DateAdded: time.Now(),
	}
	if customerID > 0 {
		item.CustomerID = &customerID
	} else {
		item.SessionID = session
	}
	return &item, db.Create(&item).Error
}

// checkOptionStock validates that every chosen option value has stock
// (per-SKU inventory, e.g. each color is stocked separately).
func checkOptionStock(db *gorm.DB, productID uint, chosen []CartLineOption) error {
	if len(chosen) == 0 {
		return nil
	}
	poRows := []models.ProductOption{}
	db.Preload("Values").
		Where("product_id = ?", productID).Find(&poRows)

	for _, ch := range chosen {
		if ch.ProductOptionValueID == 0 {
			continue // free-text options carry no stock
		}
		var pov *models.ProductOptionValue
		for i := range poRows {
			if poRows[i].ID == ch.ProductOptionID {
				for j := range poRows[i].Values {
					if poRows[i].Values[j].ID == ch.ProductOptionValueID {
						pov = &poRows[i].Values[j]
						break
					}
				}
				break
			}
		}
		if pov == nil {
			return errors.New("invalid option value")
		}
		if pov.Subtract && pov.Quantity <= 0 {
			return errors.New("selected option is out of stock")
		}
	}
	return nil
}

// OptionStockView exposes per-SKU stock for the storefront detail page.
type OptionStockView struct {
	ProductOptionValueID uint `json:"productOptionValueId"`
	Quantity             int  `json:"quantity"`
	Available            bool `json:"available"`
}

// OptionStocks returns stock per option value for one product.
func OptionStocks(db *gorm.DB, productID uint) []OptionStockView {
	rows := []OptionStockView{}
	poRows := []models.ProductOption{}
	db.Preload("Values").
		Where("product_id = ?", productID).Find(&poRows)
	for _, po := range poRows {
		for _, v := range po.Values {
			rows = append(rows, OptionStockView{
				ProductOptionValueID: v.ID,
				Quantity:             v.Quantity,
				Available:            !v.Subtract || v.Quantity > 0,
			})
		}
	}
	return rows
}

// lineSignature canonicalizes stored options for merge comparison.
func lineSignature(opts []CartLineOption) string {
	parts := []string{}
	for _, o := range opts {
		if o.ProductOptionValueID > 0 {
			parts = append(parts, itoa(o.ProductOptionID)+"="+itoa(o.ProductOptionValueID))
		} else if o.Text != nil {
			parts = append(parts, itoa(o.ProductOptionID)+"="+*o.Text)
		}
	}
	sort.Strings(parts)
	return strings.Join(parts, "|")
}

func itoa(n uint) string {
	return strconv.FormatUint(uint64(n), 10)
}

// UpdateCartQty updates one line's quantity (0 removes it).
func UpdateCartQty(db *gorm.DB, customerID uint, session string, itemID uint, qty int) error {
	var item models.CartItem
	if err := cartScope(db, customerID, session).First(&item, itemID).Error; err != nil {
		return errors.New("cart item not found")
	}
	if qty <= 0 {
		return db.Delete(&item).Error
	}
	return db.Model(&item).Update("quantity", qty).Error
}

// RemoveCartItem deletes one line.
func RemoveCartItem(db *gorm.DB, customerID uint, session string, itemID uint) error {
	var item models.CartItem
	if err := cartScope(db, customerID, session).First(&item, itemID).Error; err != nil {
		return errors.New("cart item not found")
	}
	return db.Delete(&item).Error
}

// CartView returns localized cart lines with live repricing.
func CartView(db *gorm.DB, customerID uint, session string, langID uint) ([]CartItemView, error) {
	items := loadCartItems(db, customerID, session)
	views := []CartItemView{}
	for i := range items {
		v, err := buildCartItemView(db, &items[i], langID)
		if err != nil {
			// product deleted since add: drop the line
			db.Delete(&items[i])
			continue
		}
		views = append(views, v)
	}
	return views, nil
}

// buildCartItemView reprices one line at current catalog state.
func buildCartItemView(db *gorm.DB, it *models.CartItem, langID uint) (CartItemView, error) {
	var p models.Product
	if err := db.
		Preload("Descriptions", "language_id = ?", langID).
		Preload("Specials").Preload("Discounts").
		First(&p, it.ProductID).Error; err != nil {
		return CartItemView{}, err
	}

	for _, d := range p.Descriptions {
		if d.LanguageID == langID {
			p.Name = d.Name
			break
		}
	}

	chosen := parseLineOptions(it.Options)
	labels, delta, _, err := resolveOptions(db, it.ProductID, langID, chosen)
	if err != nil {
		return CartItemView{}, err
	}
	unit := priceForQuantity(&p, it.Quantity).Add(delta)

	return CartItemView{
		ID:        it.ID,
		ProductID: p.ID,
		Name:      p.Name,
		Model:     p.Model,
		Image:     p.Image,
		Quantity:  it.Quantity,
		Options:   labels,
		UnitPrice: unit,
		LineTotal: unit.Mul(decimal.NewFromInt(int64(it.Quantity))),
		Stock:     p.Quantity,
		Minimum:   p.Minimum,
	}, nil
}

// mustJSON marshals or panics (option payload is validated upstream).
func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
