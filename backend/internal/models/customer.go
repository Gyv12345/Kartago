package models

import "time"

// CustomerGroup (OpenCart: oc_customer_group; name kept single-language for simplicity).
type CustomerGroup struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:128;not null" json:"name"`
	SortOrder int       `gorm:"default:0" json:"sortOrder"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Customer (OpenCart: oc_customer).
type Customer struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	CustomerGroupID uint      `gorm:"default:1" json:"customerGroupId"`
	LanguageCode    string    `gorm:"size:16" json:"languageCode"`
	Firstname       string    `gorm:"size:64;not null" json:"firstname"`
	Lastname        string    `gorm:"size:64;not null" json:"lastname"`
	Email           string    `gorm:"size:191;uniqueIndex;not null" json:"email"`
	Telephone       string    `gorm:"size:32" json:"telephone"`
	Password        string    `gorm:"size:255;not null" json:"-"`
	Newsletter      bool      `gorm:"default:false" json:"newsletter"`
	Status          bool      `gorm:"default:true" json:"status"`
	Safe            bool      `gorm:"default:false" json:"safe"`
	Token           string    `gorm:"size:255" json:"token"`
	AddressID       *uint     `gorm:"index" json:"addressId"`
	CreatedAt       time.Time `json:"createdAt"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

// Address simplifies OpenCart's country/zone lookup tables into two
// plain string fields (country/province).
type Address struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	CustomerID uint      `gorm:"index;not null" json:"-"`
	Firstname  string    `gorm:"size:64;not null" json:"firstname"`
	Lastname   string    `gorm:"size:64;not null" json:"lastname"`
	Company    string    `gorm:"size:128" json:"company"`
	Address1   string    `gorm:"size:128;not null" json:"address1"`
	Address2   string    `gorm:"size:128" json:"address2"`
	City       string    `gorm:"size:64;not null" json:"city"`
	Postcode   string    `gorm:"size:16" json:"postcode"`
	Country    string    `gorm:"size:128" json:"country"`
	Province   string    `gorm:"size:128" json:"province"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

// Wishlist entry (OpenCart: oc_customer_wishlist).
type Wishlist struct {
	ID         uint `gorm:"primaryKey" json:"id"`
	CustomerID uint `gorm:"index;not null" json:"-"`
	ProductID  uint `gorm:"index;not null" json:"productId"`
}
