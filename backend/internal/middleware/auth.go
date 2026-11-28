// Package middleware provides JWT auth for customers and admins.
package middleware

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type claims struct {
	UserID  uint   `json:"uid"`
	Scope   string `json:"scope"` // "customer" | "admin"
	GroupID uint   `json:"gid"`
	jwt.RegisteredClaims
}

// IssueToken signs a JWT for a customer or admin user.
func IssueToken(secret string, userID uint, scope string, groupID uint, ttl time.Duration) (string, error) {
	cl := claims{
		UserID: userID, Scope: scope, GroupID: groupID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, cl)
	return t.SignedString([]byte(secret))
}

const (
	ctxCustomerID = "customerId"
	ctxUserID     = "adminUserId"
	ctxGroupID    = "adminGroupId"
)

// RequireCustomer enforces a valid customer JWT.
func RequireCustomer(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr := extractBearer(c)
		if tokenStr == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		id, err := parseToken(tokenStr, secret, "customer")
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		c.Set(ctxCustomerID, id)
		c.Next()
	}
}

// RequireAdmin enforces a valid admin JWT.
func RequireAdmin(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenStr := extractBearer(c)
		if tokenStr == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		id, gid, err := parseAdminToken(tokenStr, secret)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		c.Set(ctxUserID, id)
		c.Set(ctxGroupID, gid)
		c.Next()
	}
}

// OptionalCustomer attaches customer id when a token is present but
// lets guests through (used by cart endpoints).
func OptionalCustomer(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if tokenStr := extractBearer(c); tokenStr != "" {
			if id, err := parseToken(tokenStr, secret, "customer"); err == nil {
				c.Set(ctxCustomerID, id)
			}
		}
		c.Next()
	}
}

// CustomerIDOf returns the authenticated customer id (0 when guest).
func CustomerIDOf(c *gin.Context) uint {
	if v, ok := c.Get(ctxCustomerID); ok {
		if id, ok := v.(uint); ok {
			return id
		}
	}
	return 0
}

// AdminIDOf returns the authenticated admin user id.
func AdminIDOf(c *gin.Context) uint {
	if v, ok := c.Get(ctxUserID); ok {
		if id, ok := v.(uint); ok {
			return id
		}
	}
	return 0
}

// AdminGroupIDOf returns the admin's user group id.
func AdminGroupIDOf(c *gin.Context) uint {
	if v, ok := c.Get(ctxGroupID); ok {
		if id, ok := v.(uint); ok {
			return id
		}
	}
	return 0
}

func extractBearer(c *gin.Context) string {
	h := c.GetHeader("Authorization")
	if !strings.HasPrefix(h, "Bearer ") {
		return ""
	}
	return strings.TrimPrefix(h, "Bearer ")
}

func parseToken(tokenStr string, secret string, scope string) (uint, error) {
	var cl claims
	_, err := jwt.ParseWithClaims(tokenStr, &cl, func(t *jwt.Token) (any, error) {
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil {
		return 0, errors.New("invalid token")
	}
	if cl.Scope != scope {
		return 0, errors.New("invalid scope")
	}
	return cl.UserID, nil
}

func parseAdminToken(tokenStr string, secret string) (uint, uint, error) {
	var cl claims
	_, err := jwt.ParseWithClaims(tokenStr, &cl, func(t *jwt.Token) (any, error) {
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil {
		return 0, 0, errors.New("invalid token")
	}
	if cl.Scope != "admin" {
		return 0, 0, errors.New("invalid scope")
	}
	return cl.UserID, cl.GroupID, nil
}
