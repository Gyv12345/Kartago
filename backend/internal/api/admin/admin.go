// Package admin contains the operations-facing API handlers.
package admin

import (
	"log"

	"github.com/dulizhan/gocart/internal/config"
	"github.com/dulizhan/gocart/internal/middleware"
	"github.com/dulizhan/gocart/internal/storage"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// Register mounts all admin routes under /api/admin.
func Register(adm *gin.RouterGroup, db *gorm.DB, cfg config.Config) {
	// login is public
	authH := &AuthHandlers{DB: db, Secret: cfg.JWTSecret}
	adm.POST("/login", authH.Login)

	// everything below requires an admin JWT
	g := adm.Group("")
	g.Use(middleware.RequireAdmin(cfg.JWTSecret))

	dash := &DashboardHandlers{DB: db}
	g.GET("/dashboard", dash.Summary)

	store, err := storage.New(cfg.Storage())
	if err != nil {
		// misconfigured s3/supabase must not take the whole admin down:
		// fall back to local disk and say so loudly.
		log.Printf("storage: %v — falling back to local uploads/", err)
		store, _ = storage.NewLocal(cfg.UploadDir)
	}

	cat := &CatalogHandlers{
		DB:    db,
		Store: store,
	}
	g.GET("/products", cat.ListProducts)
	g.GET("/products/:id", cat.GetProduct)
	g.POST("/products", cat.CreateProduct)
	g.PUT("/products/:id", cat.UpdateProduct)
	g.DELETE("/products/:id", cat.DeleteProduct)
	g.POST("/upload", cat.UploadImage)
	g.GET("/categories", cat.ListCategories)
	g.POST("/categories", cat.SaveCategory)
	g.PUT("/categories/:id", cat.SaveCategory)
	g.DELETE("/categories/:id", cat.DeleteCategory)
	g.GET("/manufacturers", cat.ListManufacturers)
	g.POST("/manufacturers", cat.SaveManufacturer)
	g.PUT("/manufacturers/:id", cat.SaveManufacturer)
	g.DELETE("/manufacturers/:id", cat.DeleteManufacturer)

	orders := &OrderHandlers{DB: db}
	g.GET("/orders", orders.ListOrders)
	g.GET("/orders/:id", orders.GetOrder)
	g.POST("/orders/:id/status", orders.UpdateStatus)

	customers := &CustomerHandlers{DB: db}
	g.GET("/customers", customers.ListCustomers)
	g.GET("/customers/:id", customers.GetCustomer)

	coupons := &CouponHandlers{DB: db}
	g.GET("/coupons", coupons.ListCoupons)
	g.POST("/coupons", coupons.SaveCoupon)
	g.PUT("/coupons/:id", coupons.SaveCoupon)
	g.DELETE("/coupons/:id", coupons.DeleteCoupon)

	returns := &ReturnHandlers{DB: db}
	g.GET("/returns", returns.ListReturns)
	g.POST("/returns/:id/status", returns.UpdateReturn)

	reviews := &ReviewHandlers{DB: db}
	g.GET("/reviews", reviews.ListReviews)
	g.POST("/reviews/:id/status", reviews.UpdateReview)

	reports := &ReportHandlers{DB: db}
	g.GET("/reports/sales", reports.Sales)
	g.GET("/reports/viewed", reports.ProductsViewed)
	g.GET("/reports/low-stock", reports.LowStock)

	settings := &SettingsHandlers{DB: db}
	g.GET("/settings", settings.GetSettings)
	g.PUT("/settings", settings.UpdateSettings)
	g.GET("/currencies", settings.ListCurrencies)
	g.PUT("/currencies/:id", settings.UpdateCurrency)
	g.GET("/payment_methods", settings.ListPaymentMethods)
	g.PUT("/payment_methods", settings.SavePaymentMethods)
	g.GET("/languages", settings.ListLanguages)
	g.POST("/languages", settings.SaveLanguage)
	g.PUT("/languages/:id", settings.SaveLanguage)
	g.GET("/users", settings.ListAdminUsers)
	g.POST("/users", settings.SaveAdminUser)
	g.GET("/subscribers", settings.ListSubscribers)

	inquiries := &InquiryHandlers{DB: db}
	g.GET("/inquiries", inquiries.List)
	g.POST("/inquiries/:id/status", inquiries.UpdateStatus)
	g.GET("/inquiries/:id/notes", inquiries.ListNotes)
	g.POST("/inquiries/:id/notes", inquiries.AddNote)
}
