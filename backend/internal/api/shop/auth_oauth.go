package shop

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/dulizhan/gocart/internal/middleware"
	"github.com/dulizhan/gocart/internal/models"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// OAuth handlers: the shop frontend authenticates users through Supabase
// Auth (Google / GitHub), then exchanges the verified profile for a
// Kartago customer session here. The backend never sees OAuth secrets.
type OAuthHandlers struct {
	DB     *gorm.DB
	Secret string
}

// randomPassword returns 32 hex chars for OAuth-only accounts (they can
// never sign in with it).
func randomPassword() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// OAuth handles POST /api/v1/auth/oauth { email, name, provider }.
// The frontend only calls this AFTER Supabase Auth verified the
// identity; email is treated as the unique identity key.
func (h *OAuthHandlers) Callback(c *gin.Context) {
	var in struct {
		Email    string `json:"email"`
		Name     string `json:"name"`
		Provider string `json:"provider"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if email == "" || !strings.Contains(email, "@") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "valid email required"})
		return
	}
	if len(email) > 191 {
		email = email[:191]
	}

	firstname, lastname := splitName(in.Name, email)

	var cust models.Customer
	err := h.DB.Where("email = ?", email).First(&cust).Error
	if err != nil {
		// find-or-create: first login provisions the customer record
		pwd, perr := bcrypt.GenerateFromPassword([]byte(randomPassword()), bcrypt.DefaultCost)
		if perr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "hash failed"})
			return
		}
		cust = models.Customer{
			CustomerGroupID: 1,
			LanguageCode:    "zh-cn",
			Firstname:       firstname,
			Lastname:        lastname,
			Email:           email,
			Password:        string(pwd),
			Status:          true,
			Safe:            true,
			Token:           "oauth-" + in.Provider,
		}
		if err := h.DB.Create(&cust).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	}

	token, terr := middleware.IssueToken(h.Secret, cust.ID, "customer", cust.CustomerGroupID, 30*24*time.Hour)
	if terr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "token failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": token, "user": gin.H{
		"id":        cust.ID,
		"email":     cust.Email,
		"firstname": cust.Firstname,
		"lastname":  cust.Lastname,
	}})
}

// splitName splits a display name into firstname/lastname, falling back
// to the email local-part when the provider returns no name.
func splitName(name, email string) (string, string) {
	name = strings.TrimSpace(name)
	if name == "" {
		local := strings.SplitN(email, "@", 2)[0]
		return local, ""
	}
	parts := strings.Fields(name)
	if len(parts) == 1 {
		return parts[0], ""
	}
	return parts[0], strings.Join(parts[1:], " ")
}
