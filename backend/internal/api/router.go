// Package api wires HTTP routes to handlers.
package api

import (
	"net/http"

	"github.com/dulizhan/gocart/internal/api/admin"
	"github.com/dulizhan/gocart/internal/api/shop"
	"github.com/dulizhan/gocart/internal/config"
	"github.com/dulizhan/gocart/internal/middleware"
	"github.com/dulizhan/gocart/internal/notify"
	"github.com/dulizhan/gocart/internal/services"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Register mounts shop + admin routes onto the engine.
func Register(r *gin.Engine, db *gorm.DB, cfg config.Config) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// shared meta for frontend boot (languages/currencies/settings)
	v1 := r.Group("/api/v1")
	v1.Use(middleware.Language(db), middleware.OptionalCustomer(cfg.JWTSecret))
	v1.GET("/meta", func(c *gin.Context) {
		c.JSON(http.StatusOK, services.GetMeta(db))
	})

	catalog := &shop.Catalog{DB: db}
	v1.GET("/categories", catalog.ListCategories)
	v1.GET("/manufacturers", catalog.ListManufacturers)
	v1.GET("/products", catalog.ListProducts)
	v1.GET("/products/:id", catalog.GetProduct)

	// auth (public)
	auth := &shop.Auth{DB: db, Secret: cfg.JWTSecret}
	v1.POST("/auth/register", auth.Register)
	v1.POST("/auth/login", auth.Login)
	oauthH := &shop.OAuthHandlers{DB: db, Secret: cfg.JWTSecret}
	v1.POST("/auth/oauth", oauthH.Callback)

	// cart (guest + customer)
	cartH := &shop.CartHandlers{DB: db}
	v1.GET("/cart", cartH.GetCart)
	v1.POST("/cart/items", cartH.AddItem)
	v1.PUT("/cart/items/:id", cartH.UpdateItem)
	v1.DELETE("/cart/items/:id", cartH.RemoveItem)

	// checkout + orders
	shopOrders := &shop.OrderHandlers{DB: db, Secret: cfg.JWTSecret}
	v1.GET("/checkout", shopOrders.GetCheckout)
	v1.POST("/checkout/coupon", shopOrders.ApplyCoupon)
	v1.POST("/orders", shopOrders.PlaceOrder)

	// reviews: public read; newsletter signup public
	reviewH := &shop.ReviewHandlers{DB: db}
	returnH := &shop.ReturnHandlers{DB: db}
	v1.GET("/products/:id/reviews", reviewH.GetReviews)
	v1.POST("/subscribe", returnH.Subscribe)

	// inquiries (public lead capture)
	inqH := &shop.InquiryHandlers{
		DB:   db,
		Cfg:  cfg,
		Mail: notify.SMTP{Host: cfg.SMTPHost, Port: cfg.SMTPPort, User: cfg.SMTPUser, Pass: cfg.SMTPPass, From: cfg.SMTPFrom},
		AI:   notify.AI{BaseURL: cfg.LLMBaseURL, Key: cfg.LLMAPIKey, Model: cfg.LLMModel},
	}
	v1.POST("/inquiries", inqH.Create)

	// account (auth required)
	authed := v1.Group("")
	authed.Use(middleware.RequireCustomer(cfg.JWTSecret))
	acct := &shop.Account{DB: db}
	authed.GET("/account", acct.Profile)
	authed.PUT("/account", acct.UpdateProfile)
	authed.POST("/account/addresses", acct.AddAddress)
	authed.DELETE("/account/addresses/:id", acct.DeleteAddress)
	authed.GET("/account/orders", shopOrders.ListOrders)
	authed.GET("/account/orders/:id", shopOrders.GetOrder)
	authed.POST("/orders/:id/cancel", shopOrders.CancelOrder)
	authed.POST("/products/:id/reviews", reviewH.SubmitReview)

	// returns (auth required)
	authed.POST("/returns", returnH.CreateReturn)
	authed.GET("/account/returns", returnH.MyReturns)

	// admin API
	adm := r.Group("/api/admin")
	admin.Register(adm, db, cfg)
}
