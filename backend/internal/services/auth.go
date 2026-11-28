// Customer accounts: register / login / profile / addresses.
package services

import (
	"errors"

	"github.com/dulizhan/gocart/internal/models"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// RegisterInput is the signup payload.
type RegisterInput struct {
	Firstname string `json:"firstname" binding:"required"`
	Lastname  string `json:"lastname" binding:"required"`
	Email     string `json:"email" binding:"required,email"`
	Telephone string `json:"telephone"`
	Password  string `json:"password" binding:"required,min=6"`
}

// Register creates a customer in the default group.
func Register(db *gorm.DB, in *RegisterInput) (*models.Customer, error) {
	var count int64
	db.Model(&models.Customer{}).Where("email = ?", in.Email).Count(&count)
	if count > 0 {
		return nil, errors.New("email already registered")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	c := models.Customer{
		CustomerGroupID: 1,
		Firstname:       in.Firstname,
		Lastname:        in.Lastname,
		Email:           in.Email,
		Telephone:       in.Telephone,
		Password:        string(hash),
		Status:          true,
	}
	if err := db.Create(&c).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

// LoginCustomer verifies credentials and returns the customer.
func LoginCustomer(db *gorm.DB, email, password string) (*models.Customer, error) {
	var c models.Customer
	if err := db.Where("email = ?", email).First(&c).Error; err != nil {
		return nil, errors.New("invalid email or password")
	}
	if !c.Status {
		return nil, errors.New("account disabled")
	}
	if bcrypt.CompareHashAndPassword([]byte(c.Password), []byte(password)) != nil {
		return nil, errors.New("invalid email or password")
	}
	return &c, nil
}

// CustomerProfile returns the customer with default address.
func CustomerProfile(db *gorm.DB, id uint) (*models.Customer, []models.Address, error) {
	var c models.Customer
	if err := db.First(&c, id).Error; err != nil {
		return nil, nil, err
	}
	addrs := []models.Address{}
	db.Where("customer_id = ?", id).Order("id").Find(&addrs)
	return &c, addrs, nil
}

// UpdateProfile mutates allowed profile fields.
func UpdateProfile(db *gorm.DB, id uint, in *ProfileInput) (*models.Customer, error) {
	var c models.Customer
	if err := db.First(&c, id).Error; err != nil {
		return nil, err
	}
	if in.Firstname != "" {
		c.Firstname = in.Firstname
	}
	if in.Lastname != "" {
		c.Lastname = in.Lastname
	}
	if in.Telephone != "" {
		c.Telephone = in.Telephone
	}
	if err := db.Save(&c).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

// ProfileInput is the editable profile payload.
type ProfileInput struct {
	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`
	Telephone string `json:"telephone"`
}

// AddressInput is the address create/edit payload.
type AddressInput struct {
	Firstname string `json:"firstname" binding:"required"`
	Lastname  string `json:"lastname" binding:"required"`
	Company   string `json:"company"`
	Address1  string `json:"address1" binding:"required"`
	Address2  string `json:"address2"`
	City      string `json:"city" binding:"required"`
	Postcode  string `json:"postcode"`
	Country   string `json:"country"`
	Province  string `json:"province"`
}

// CreateAddress adds an address owned by the customer.
func CreateAddress(db *gorm.DB, customerID uint, in *AddressInput) (*models.Address, error) {
	a := models.Address{
		CustomerID: customerID,
		Firstname:  in.Firstname,
		Lastname:   in.Lastname,
		Company:    in.Company,
		Address1:   in.Address1,
		Address2:   in.Address2,
		City:       in.City,
		Postcode:   in.Postcode,
		Country:    in.Country,
		Province:   in.Province,
	}
	if err := db.Create(&a).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

// ListAddresses returns all addresses of the customer.
func ListAddresses(db *gorm.DB, customerID uint) []models.Address {
	addrs := []models.Address{}
	db.Where("customer_id = ?", customerID).Order("id").Find(&addrs)
	return addrs
}

// DeleteAddress removes an address if owned.
func DeleteAddress(db *gorm.DB, customerID, addressID uint) error {
	res := db.Where("id = ? AND customer_id = ?", addressID, customerID).Delete(&models.Address{})
	if res.RowsAffected == 0 {
		return errors.New("address not found")
	}
	return res.Error
}

// CustomerByID fetches one customer (used by checkout identity).
func CustomerByID(db *gorm.DB, id uint) (*models.Customer, error) {
	var c models.Customer
	if err := db.First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}
