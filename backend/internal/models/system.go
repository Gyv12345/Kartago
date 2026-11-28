// Package models defines GORM models mirroring OpenCart's oc_* schema.
// Table names keep the OpenCart naming spirit without the oc_ prefix.
package models

import (
	"time"

	"github.com/shopspring/decimal"
)

// Language is a storefront language (OpenCart: oc_language).
type Language struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:64;not null" json:"name"`    // display name, e.g. 简体中文
	Code      string    `gorm:"size:16;uniqueIndex" json:"code"` // route code, e.g. zh-cn
	Locale    string    `gorm:"size:16" json:"locale"`           // e.g. zh_CN
	IsDefault bool      `gorm:"default:false" json:"isDefault"`
	Status    bool      `gorm:"default:true" json:"status"`
	SortOrder int       `gorm:"default:0" json:"sortOrder"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Currency with a manually maintained conversion rate
// relative to the default currency (OpenCart: oc_currency).
type Currency struct {
	ID            uint            `gorm:"primaryKey" json:"id"`
	Title         string          `gorm:"size:64" json:"title"`
	Code          string          `gorm:"size:3;uniqueIndex" json:"code"`
	SymbolLeft    string          `gorm:"size:12" json:"symbolLeft"`
	SymbolRight   string          `gorm:"size:12" json:"symbolRight"`
	DecimalPlaces int             `gorm:"default:2" json:"decimalPlaces"`
	Value         decimal.Decimal `gorm:"type:decimal(15,8)" json:"value"`
	IsDefault     bool            `gorm:"default:false" json:"isDefault"`
	Status        bool            `gorm:"default:false" json:"status"`
	SortOrder     int             `gorm:"default:0" json:"sortOrder"`
	CreatedAt     time.Time       `json:"createdAt"`
	UpdatedAt     time.Time       `json:"updatedAt"`
}

// Setting is a key-value store config (OpenCart: oc_setting).
type Setting struct {
	Key   string `gorm:"primaryKey;size:191" json:"key"`
	Value string `gorm:"type:text" json:"value"`
}

// UserGroup groups admin permissions (OpenCart: oc_user_group).
type UserGroup struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Name       string    `gorm:"size:64;not null" json:"name"`
	Permission string    `gorm:"type:text" json:"permission"` // JSON array of permission strings
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

// User is an admin account (OpenCart: oc_user).
type User struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Username    string    `gorm:"size:64;uniqueIndex;not null" json:"username"`
	Password    string    `gorm:"size:255;not null" json:"-"`
	Firstname   string    `gorm:"size:64" json:"firstname"`
	Lastname    string    `gorm:"size:64" json:"lastname"`
	Email       string    `gorm:"size:191" json:"email"`
	UserGroupID uint      `gorm:"default:1" json:"userGroupId"`
	Status      bool      `gorm:"default:true" json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// StockStatus describes availability display (OpenCart: oc_stock_status).
type StockStatus struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Name string `gorm:"size:64" json:"name"`
}
