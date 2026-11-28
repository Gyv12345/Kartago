// Admin order + customer management.
package admin

import (
	"net/http"
	"strconv"

	"github.com/dulizhan/gocart/internal/models"
	"github.com/dulizhan/gocart/internal/services"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// OrderHandlers serve admin order endpoints.
type OrderHandlers struct {
	DB *gorm.DB
}

// ListOrders handles GET /api/admin/orders.
func (h *OrderHandlers) ListOrders(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	status := c.Query("status")
	kw := c.Query("q")

	q := h.DB.Model(&models.Order{})
	if status != "" {
		if sid, err := strconv.ParseUint(status, 10, 32); err == nil {
			q = q.Where("order_status_id = ?", sid)
		}
	}
	if kw != "" {
		q = q.Where("order_no LIKE ? OR email LIKE ? OR CONCAT(firstname, lastname) LIKE ?",
			"%"+kw+"%", "%"+kw+"%", "%"+kw+"%")
	}
	var total int64
	q.Session(&gorm.Session{}).Count(&total)

	items := []models.Order{}
	q.Order("id DESC").Offset((page - 1) * limit).Limit(limit).Find(&items)
	c.JSON(http.StatusOK, gin.H{"items": items, "total": total, "page": page, "limit": limit})
}

// GetOrder handles GET /api/admin/orders/:id.
func (h *OrderHandlers) GetOrder(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	o, prods, totals, histories, err := services.OrderWithDetail(h.DB, uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	// attach option snapshots per line
	for i := range prods {
		opts := []models.OrderOption{}
		h.DB.Where("order_product_id = ?", prods[i].ID).Find(&opts)
		prods[i].Options = opts
	}
	c.JSON(http.StatusOK, gin.H{"order": o, "products": prods, "totals": totals, "history": histories})
}

// UpdateStatus handles POST /api/admin/orders/:id/status.
func (h *OrderHandlers) UpdateStatus(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var in struct {
		StatusID uint   `json:"statusId" binding:"required"`
		Comment  string `json:"comment"`
		Notify   bool   `json:"notify"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := services.UpdateOrderStatus(h.DB, uint(id), in.StatusID, in.Comment, in.Notify); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// CustomerHandlers serve admin customer endpoints.
type CustomerHandlers struct {
	DB *gorm.DB
}

// ListCustomers handles GET /api/admin/customers.
func (h *CustomerHandlers) ListCustomers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	kw := c.Query("q")

	q := h.DB.Model(&models.Customer{})
	if kw != "" {
		q = q.Where("email LIKE ? OR CONCAT(firstname, lastname) LIKE ?", "%"+kw+"%", "%"+kw+"%")
	}
	var total int64
	q.Session(&gorm.Session{}).Count(&total)

	customers := []models.Customer{}
	q.Order("id DESC").Offset((page - 1) * limit).Limit(limit).Find(&customers)

	// fill order counts per customer
	ids := make([]uint, 0, len(customers))
	for _, c := range customers {
		ids = append(ids, c.ID)
	}
	counts := map[uint]int64{}
	if len(ids) > 0 {
		type cntRow struct {
			CustomerID *uint
			C          int64
		}
		crows := []cntRow{}
		h.DB.Model(&models.Order{}).
			Select("customer_id, COUNT(*) as c").
			Where("customer_id IN ?", ids).
			Group("customer_id").
			Scan(&crows)
		for _, cr := range crows {
			if cr.CustomerID != nil {
				counts[*cr.CustomerID] = cr.C
			}
		}
	}
	items := []gin.H{}
	for i := range customers {
		c := customers[i]
		items = append(items, gin.H{
			"id": c.ID, "email": c.Email, "firstname": c.Firstname, "lastname": c.Lastname,
			"telephone": c.Telephone, "status": c.Status, "createdAt": c.CreatedAt,
			"orderCount": counts[c.ID],
		})
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "total": total, "page": page, "limit": limit})
}

// GetCustomer handles GET /api/admin/customers/:id.
func (h *CustomerHandlers) GetCustomer(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var cust models.Customer
	if err := h.DB.First(&cust, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	addrs := []models.Address{}
	h.DB.Where("customer_id = ?", id).Find(&addrs)
	orders := []models.Order{}
	h.DB.Where("customer_id = ?", id).Order("id DESC").Limit(20).Find(&orders)
	c.JSON(http.StatusOK, gin.H{"customer": cust, "addresses": addrs, "orders": orders})
}
