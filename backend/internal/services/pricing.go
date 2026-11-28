// Package services — pricing logic learned from OpenCart's cart
// library: lowest of base price, valid specials, valid quantity
// discounts wins.
package services

import (
	"time"

	"github.com/dulizhan/gocart/internal/models"
	"github.com/shopspring/decimal"
)

// priceForQuantity returns the best unit price for a quantity,
// checking date-valid specials and quantity discounts.
func priceForQuantity(p *models.Product, qty int) decimal.Decimal {
	now := time.Now()

	best := p.Price
	for _, sp := range p.Specials {
		if !validWindow(sp.DateStart, sp.DateEnd, now) {
			continue
		}
		if sp.Price.LessThan(best) {
			best = sp.Price
		}
	}
	for _, d := range p.Discounts {
		if qty < d.Quantity || !validWindow(d.DateStart, d.DateEnd, now) {
			continue
		}
		if d.Price.LessThan(best) {
			best = d.Price
		}
	}
	return best
}

// EffectivePrice is the unit price at qty=1 (list/special).
func EffectivePrice(p *models.Product) decimal.Decimal {
	return priceForQuantity(p, 1)
}

// SpecialPriceOf returns the active special price, zero when none.
func SpecialPriceOf(p *models.Product) decimal.Decimal {
	now := time.Now()
	best := decimal.Zero
	for _, sp := range p.Specials {
		if !validWindow(sp.DateStart, sp.DateEnd, now) {
			continue
		}
		if best.IsZero() || sp.Price.LessThan(best) {
			best = sp.Price
		}
	}
	return best
}

// validWindow checks a start/end date window against now.
func validWindow(start *time.Time, end *time.Time, now time.Time) bool {
	if start != nil && now.Before(*start) {
		return false
	}
	if end != nil && now.After(*end) {
		return false
	}
	return true
}
