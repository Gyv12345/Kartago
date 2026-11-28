package models

import (
	"time"

	"github.com/shopspring/decimal"
)

// Category (OpenCart: oc_category + oc_category_description + oc_category_path).
type Category struct {
	ID           uint                  `gorm:"primaryKey" json:"id"`
	Image        string                `gorm:"size:255" json:"image"`
	ParentID     *uint                 `gorm:"index" json:"parentId"`
	Top          bool                  `gorm:"default:false" json:"top"` // show in top navigation
	SortOrder    int                   `gorm:"default:0" json:"sortOrder"`
	Status       bool                  `gorm:"default:false" json:"status"`
	CreatedAt    time.Time             `json:"createdAt"`
	UpdatedAt    time.Time             `json:"updatedAt"`
	Descriptions []CategoryDescription `gorm:"foreignKey:CategoryID" json:"descriptions,omitempty"`
	Children     []*Category           `gorm:"-" json:"children,omitempty"`
	Name         string                `gorm:"-" json:"name"`
	Description  string                `gorm:"-" json:"description"`
}

type CategoryDescription struct {
	CategoryID  uint   `gorm:"primaryKey" json:"categoryId"`
	LanguageID  uint   `gorm:"primaryKey" json:"languageId"`
	Name        string `gorm:"size:128;not null" json:"name"`
	Description string `gorm:"type:text" json:"description"`
}

// CategoryPath stores the ancestor chain for breadcrumb and
// descendant filtering (OpenCart: oc_category_path).
type CategoryPath struct {
	CategoryID uint `gorm:"primaryKey" json:"categoryId"`
	PathID     uint `gorm:"primaryKey" json:"pathId"`
	Level      int  `json:"level"`
}

// Manufacturer (OpenCart: oc_manufacturer).
type Manufacturer struct {
	ID           uint                      `gorm:"primaryKey" json:"id"`
	Name         string                    `gorm:"size:128;not null" json:"name"`
	Image        string                    `gorm:"size:255" json:"image"`
	SortOrder    int                       `gorm:"default:0" json:"sortOrder"`
	CreatedAt    time.Time                 `json:"createdAt"`
	UpdatedAt    time.Time                 `json:"updatedAt"`
	Descriptions []ManufacturerDescription `gorm:"foreignKey:ManufacturerID" json:"descriptions,omitempty"`
}

// ManufacturerDescription carries per-language brand names
// (OpenCart splits oc_manufacturer / oc_manufacturer_description).
type ManufacturerDescription struct {
	ManufacturerID uint   `gorm:"primaryKey" json:"manufacturerId"`
	LanguageID     uint   `gorm:"primaryKey" json:"languageId"`
	Name           string `gorm:"size:128;not null" json:"name"`
}

// Product (OpenCart: oc_product).
type Product struct {
	ID             uint                 `gorm:"primaryKey" json:"id"`
	Model          string               `gorm:"size:64;not null" json:"model"`
	Quantity       int                  `gorm:"not null;default:0" json:"quantity"`
	StockStatusID  uint                 `gorm:"default:1" json:"stockStatusId"`
	Image          string               `gorm:"size:255" json:"image"`
	ManufacturerID *uint                `gorm:"index" json:"manufacturerId"`
	Price          decimal.Decimal      `gorm:"type:decimal(15,4);not null" json:"price"`
	TaxClassID     *uint                `json:"taxClassId"` // reserved, tax out of scope for phase 1
	Subtract       bool                 `gorm:"default:true" json:"subtract"`
	Minimum        int                  `gorm:"default:1" json:"minimum"`
	Shipping       bool                 `gorm:"default:true" json:"shipping"`
	DateAvailable  *time.Time           `json:"dateAvailable"`
	Status         bool                 `gorm:"default:true" json:"status"`
	SortOrder      int                  `gorm:"default:0" json:"sortOrder"`
	Viewed         uint                 `gorm:"default:0" json:"viewed"`
	DateAdded      time.Time            `json:"dateAdded"`
	Descriptions   []ProductDescription `gorm:"foreignKey:ProductID" json:"descriptions,omitempty"`
	Images         []ProductImage       `gorm:"foreignKey:ProductID" json:"images,omitempty"`
	Specials       []ProductSpecial     `gorm:"foreignKey:ProductID" json:"specials,omitempty"`
	Discounts      []ProductDiscount    `gorm:"foreignKey:ProductID" json:"discounts,omitempty"`
	Categories     []Category           `gorm:"many2many:product_categories" json:"categories,omitempty"`
	Related        []Product            `gorm:"many2many:product_related;joinForeignKey:ProductID;References:ID" json:"related,omitempty"`
	Options        []ProductOption      `gorm:"foreignKey:ProductID" json:"options,omitempty"`
	// runtime-resolved localized fields (not columns)
	Name           string          `gorm:"-" json:"name"`
	Description    string          `gorm:"-" json:"description"`
	SpecialPrice   decimal.Decimal `gorm:"-" json:"specialPrice"`
	EffectivePrice decimal.Decimal `gorm:"-" json:"effectivePrice"`
	HasOptions     bool            `gorm:"-" json:"hasOptions"`
}

// ProductDescription is the per-language copy of a product
// (OpenCart: oc_product_description).
type ProductDescription struct {
	ProductID   uint   `gorm:"primaryKey" json:"productId"`
	LanguageID  uint   `gorm:"primaryKey" json:"languageId"`
	Name        string `gorm:"size:255;not null" json:"name"`
	Tag         string `gorm:"size:255" json:"tag"`
	Description string `gorm:"type:text" json:"description"`
}

// ProductImage is a gallery image (OpenCart: oc_product_image).
type ProductImage struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	ProductID uint   `gorm:"index" json:"-"`
	Image     string `gorm:"size:255" json:"image"`
	SortOrder int    `gorm:"default:0" json:"sortOrder"`
}

// ProductSpecial is a limited-time sale price
// (OpenCart: oc_product_special).
type ProductSpecial struct {
	ID        uint            `gorm:"primaryKey" json:"id"`
	ProductID uint            `gorm:"index" json:"productId"`
	Price     decimal.Decimal `gorm:"type:decimal(15,4);not null" json:"price"`
	Priority  int             `gorm:"default:0" json:"priority"`
	DateStart *time.Time      `json:"dateStart"`
	DateEnd   *time.Time      `json:"dateEnd"`
}

// ProductDiscount is a quantity-tier price
// (OpenCart: oc_product_discount).
type ProductDiscount struct {
	ID        uint            `gorm:"primaryKey" json:"id"`
	ProductID uint            `gorm:"index" json:"productId"`
	Quantity  int             `gorm:"not null" json:"quantity"`
	Price     decimal.Decimal `gorm:"type:decimal(15,4);not null" json:"price"`
	Priority  int             `gorm:"default:0" json:"priority"`
	DateStart *time.Time      `json:"dateStart"`
	DateEnd   *time.Time      `json:"dateEnd"`
}
