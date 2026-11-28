package models

import (
	"time"

	"github.com/shopspring/decimal"
)

// Option types (OpenCart: oc_option.type).
const (
	OptionSelect   = "select"
	OptionRadio    = "radio"
	OptionCheckbox = "checkbox"
	OptionText     = "text"
	OptionTextarea = "textarea"
	OptionDate     = "date"
)

// Option is an option template, e.g. 颜色 (OpenCart: oc_option).
type Option struct {
	ID           uint                `gorm:"primaryKey" json:"id"`
	Type         string              `gorm:"size:32;not null" json:"type"`
	SortOrder    int                 `gorm:"default:0" json:"sortOrder"`
	Status       bool                `gorm:"default:true" json:"status"`
	CreatedAt    time.Time           `json:"createdAt"`
	UpdatedAt    time.Time           `json:"updatedAt"`
	Descriptions []OptionDescription `gorm:"foreignKey:OptionID" json:"descriptions,omitempty"`
	Values       []OptionValue       `gorm:"foreignKey:OptionID" json:"values,omitempty"`
}

// OptionDescription (OpenCart: oc_option_description).
type OptionDescription struct {
	OptionID   uint   `gorm:"primaryKey" json:"optionId"`
	LanguageID uint   `gorm:"primaryKey" json:"languageId"`
	Name       string `gorm:"size:128;not null" json:"name"`
}

// OptionValue is a choice of an option, e.g. 红色 (OpenCart: oc_option_value).
type OptionValue struct {
	ID           uint                     `gorm:"primaryKey" json:"id"`
	OptionID     uint                     `gorm:"index" json:"optionId"`
	SortOrder    int                      `gorm:"default:0" json:"sortOrder"`
	Status       bool                     `gorm:"default:true" json:"status"`
	Descriptions []OptionValueDescription `gorm:"foreignKey:OptionValueID" json:"descriptions,omitempty"`
}

// OptionValueDescription (OpenCart: oc_option_value_description).
type OptionValueDescription struct {
	OptionValueID uint   `gorm:"primaryKey" json:"optionValueId"`
	LanguageID    uint   `gorm:"primaryKey" json:"languageId"`
	Name          string `gorm:"size:128;not null" json:"name"`
}

// ProductOption links an option to a product
// (OpenCart: oc_product_option).
type ProductOption struct {
	ID        uint                 `gorm:"primaryKey" json:"id"`
	ProductID uint                 `gorm:"index" json:"productId"`
	OptionID  uint                 `json:"optionId"`
	Value     string               `gorm:"size:255" json:"value"`
	Required  bool                 `gorm:"default:false" json:"required"`
	Option    *Option              `json:"option,omitempty"`
	Values    []ProductOptionValue `gorm:"foreignKey:ProductOptionID" json:"values,omitempty"`
}

// ProductOptionValue is a product-specific option choice with
// price modifier and optional per-variant stock
// (OpenCart: oc_product_option_value).
type ProductOptionValue struct {
	ID              uint            `gorm:"primaryKey" json:"id"`
	ProductOptionID uint            `gorm:"index" json:"productOptionId"`
	OptionValueID   *uint           `json:"optionValueId"`
	Quantity        int             `gorm:"default:0" json:"quantity"`
	Subtract        bool            `gorm:"default:true" json:"subtract"`
	Price           decimal.Decimal `gorm:"type:decimal(15,4);not null" json:"price"`
	PricePrefix     string          `gorm:"size:2" json:"pricePrefix"`
	OptionValue     *OptionValue    `gorm:"foreignKey:OptionValueID" json:"optionValue,omitempty"`
}
