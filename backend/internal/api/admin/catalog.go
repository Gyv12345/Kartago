// Admin catalog management: products / categories / manufacturers CRUD
// with bilingual descriptions and image upload.
package admin

import (
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"time"

	"github.com/dulizhan/gocart/internal/models"
	"github.com/dulizhan/gocart/internal/storage"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// CatalogHandlers serve admin catalog endpoints.
type CatalogHandlers struct {
	DB    *gorm.DB
	Store storage.Store
}

// ListProducts handles GET /api/admin/products.
func (h *CatalogHandlers) ListProducts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	kw := c.Query("q")

	q := h.DB.Model(&models.Product{})
	if kw != "" {
		q = q.Joins("JOIN product_descriptions pd ON pd.product_id = products.id").
			Where("pd.name LIKE ? OR products.model LIKE ?", "%"+kw+"%", "%"+kw+"%")
	}
	var total int64
	q.Session(&gorm.Session{}).Distinct("products.id").Count(&total)

	items := []models.Product{}
	q.Group("products.id").
		Preload("Descriptions").
		Preload("Images").
		Preload("Categories").
		Order("id DESC").
		Offset((page - 1) * limit).Limit(limit).
		Find(&items)

	c.JSON(http.StatusOK, gin.H{"items": items, "total": total, "page": page, "limit": limit})
}

// GetProduct handles GET /api/admin/products/:id.
func (h *CatalogHandlers) GetProduct(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var p models.Product
	if err := h.DB.
		Preload("Descriptions").
		Preload("Images").
		Preload("Specials").
		Preload("Discounts").
		Preload("Categories").
		First(&p, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	c.JSON(http.StatusOK, p)
}

// productPayload is the admin product form (descriptions zh + en).
type productPayload struct {
	Model          string  `json:"model" binding:"required"`
	Quantity       int     `json:"quantity"`
	Price          float64 `json:"price" binding:"required"`
	Status         bool    `json:"status"`
	Image          string  `json:"image"`
	ManufacturerID *uint   `json:"manufacturerId"`
	CategoryIDs    []uint  `json:"categoryIds"`
	Subtract       *bool   `json:"subtract"`
	NameZh         string  `json:"nameZh" binding:"required"`
	DescZh         string  `json:"descZh"`
	NameEn         string  `json:"nameEn"`
	DescEn         string  `json:"descEn"`
	NameTw         string  `json:"nameTw"`
	DescTw         string  `json:"descTw"`
}

func (f *productPayload) subtractFlag() bool {
	return f.Subtract == nil || *f.Subtract
}

// CreateProduct handles POST /api/admin/products.
func (h *CatalogHandlers) CreateProduct(c *gin.Context) {
	var in productPayload
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	now := time.Now()
	p := models.Product{
		Model: in.Model, Quantity: in.Quantity,
		Price:  decimal.NewFromFloat(in.Price),
		Status: in.Status, Image: in.Image,
		ManufacturerID: in.ManufacturerID,
		Subtract:       in.subtractFlag(), Minimum: 1, Shipping: true,
		StockStatusID: 1, DateAvailable: &now, DateAdded: now,
	}
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&p).Error; err != nil {
			return err
		}
		return saveProductI18n(tx, p.ID, &in)
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"product": p})
}

// UpdateProduct handles PUT /api/admin/products/:id.
func (h *CatalogHandlers) UpdateProduct(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var in productPayload
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var p models.Product
	if err := h.DB.First(&p, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}
	p.Model = in.Model
	p.Quantity = in.Quantity
	p.Price = decimal.NewFromFloat(in.Price)
	p.Status = in.Status
	p.Image = in.Image
	p.ManufacturerID = in.ManufacturerID
	p.Subtract = in.subtractFlag()

	err := h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(&p).Error; err != nil {
			return err
		}
		if err := tx.Where("product_id = ?", p.ID).Delete(&models.ProductDescription{}).Error; err != nil {
			return err
		}
		if err := saveProductI18n(tx, p.ID, &in); err != nil {
			return err
		}
		// replace category links
		if err := tx.Model(&p).Association("Categories").Clear(); err != nil {
			return err
		}
		if len(in.CategoryIDs) > 0 {
			cats := []models.Category{}
			tx.Where("id IN ?", in.CategoryIDs).Find(&cats)
			return tx.Model(&p).Association("Categories").Append(&cats)
		}
		return nil
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"product": p})
}

// saveProductI18n writes zh+en+tw descriptions and category links on create.
func saveProductI18n(tx *gorm.DB, productID uint, in *productPayload) error {
	descs := []models.ProductDescription{
		{ProductID: productID, LanguageID: 1, Name: in.NameZh, Description: in.DescZh},
	}
	if in.NameEn != "" {
		descs = append(descs, models.ProductDescription{ProductID: productID, LanguageID: 2, Name: in.NameEn, Description: in.DescEn})
	}
	if in.NameTw != "" {
		descs = append(descs, models.ProductDescription{ProductID: productID, LanguageID: 3, Name: in.NameTw, Description: in.DescTw})
	}
	if err := tx.Create(&descs).Error; err != nil {
		return err
	}
	if len(in.CategoryIDs) > 0 {
		cats := []models.Category{}
		tx.Where("id IN ?", in.CategoryIDs).Find(&cats)
		var p models.Product
		p.ID = productID
		return tx.Model(&p).Association("Categories").Append(&cats)
	}
	return nil
}

// DeleteProduct handles DELETE /api/admin/products/:id.
func (h *CatalogHandlers) DeleteProduct(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	h.DB.Transaction(func(tx *gorm.DB) error {
		var p models.Product
		if err := tx.First(&p, id).Error; err != nil {
			return err
		}
		tx.Where("product_id = ?", id).Delete(&models.ProductDescription{})
		tx.Where("product_id = ?", id).Delete(&models.ProductImage{})
		tx.Model(&p).Association("Categories").Clear()
		return tx.Delete(&p).Error
	})
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// UploadImage handles POST /api/admin/upload (multipart "file").
// The configured storage.Store decides where bytes land: local
// uploads/, any S3-compatible bucket, or Supabase Storage.
func (h *CatalogHandlers) UploadImage(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing file"})
		return
	}
	ext := filepath.Ext(file.Filename)
	allowed := map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".webp": true, ".gif": true, ".svg": true}
	if !allowed[ext] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "unsupported type"})
		return
	}
	name := time.Now().Format("20060102150405") + "-" + strconv.FormatInt(time.Now().UnixNano()%1e6, 10) + ext

	f, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	data, err := io.ReadAll(f)
	f.Close()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	url, err := h.Store.Put(c.Request.Context(), "catalog/"+name, contentTypeOf(ext), data)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"url": url})
}

// contentTypeOf maps an image extension to its MIME type.
func contentTypeOf(ext string) string {
	switch ext {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	case ".gif":
		return "image/gif"
	default:
		return "application/octet-stream"
	}
}

// ListCategories handles GET /api/admin/categories (flat with parent).
func (h *CatalogHandlers) ListCategories(c *gin.Context) {
	cats := []models.Category{}
	h.DB.Preload("Descriptions").Order("sort_order").Find(&cats)
	c.JSON(http.StatusOK, cats)
}

// SaveCategory handles POST/PUT for categories (bilingual).
func (h *CatalogHandlers) SaveCategory(c *gin.Context) {
	var in struct {
		ID            uint   `json:"id"`
		ParentID      *uint  `json:"parentId"`
		SortOrder     int    `json:"sortOrder"`
		Status        bool   `json:"status"`
		Top           bool   `json:"top"`
		NameZh        string `json:"nameZh" binding:"required"`
		DescriptionZh string `json:"descriptionZh"`
		NameEn        string `json:"nameEn"`
		DescriptionEn string `json:"descriptionEn"`
		NameTw        string `json:"nameTw"`
		DescriptionTw string `json:"descriptionTw"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.DB.Transaction(func(tx *gorm.DB) error {
		// update touches only business columns — partial loads must never
		// write zero timestamps back (manual SQL rows lack created_at)
		if in.ID > 0 {
			if err := tx.Model(&models.Category{}).Where("id = ?", in.ID).Updates(map[string]any{
				"parent_id":  in.ParentID,
				"sort_order": in.SortOrder,
				"status":     in.Status,
				"top":        in.Top,
			}).Error; err != nil {
				return err
			}
		} else {
			cat := models.Category{
				ParentID: in.ParentID, SortOrder: in.SortOrder,
				Status: in.Status, Top: in.Top,
			}
			if err := tx.Create(&cat).Error; err != nil {
				return err
			}
			in.ID = cat.ID
		}
		// refresh paths: self + ancestors
		if err := rebuildCategoryPaths(tx, in.ID, in.ParentID); err != nil {
			return err
		}
		// rewrite descriptions
		if err := tx.Where("category_id = ?", in.ID).Delete(&models.CategoryDescription{}).Error; err != nil {
			return err
		}
		descs := []models.CategoryDescription{
			{CategoryID: in.ID, LanguageID: 1, Name: in.NameZh, Description: in.DescriptionZh},
		}
		if in.NameEn != "" {
			descs = append(descs, models.CategoryDescription{CategoryID: in.ID, LanguageID: 2, Name: in.NameEn, Description: in.DescriptionEn})
		}
		if in.NameTw != "" {
			descs = append(descs, models.CategoryDescription{CategoryID: in.ID, LanguageID: 3, Name: in.NameTw, Description: in.DescriptionTw})
		}
		return tx.Create(&descs).Error
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// DeleteCategory handles DELETE /api/admin/categories/:id.
func (h *CatalogHandlers) DeleteCategory(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	h.DB.Transaction(func(tx *gorm.DB) error {
		var kids int64
		tx.Model(&models.Category{}).Where("parent_id = ?", id).Count(&kids)
		if kids > 0 {
			return errors.New("has child categories")
		}
		tx.Where("category_id = ?", id).Delete(&models.CategoryDescription{})
		tx.Where("category_id = ?", id).Delete(&models.CategoryPath{})
		return tx.Delete(&models.Category{}, id).Error
	})
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// rebuildCategoryPaths rewrites category_paths rows for one category.
func rebuildCategoryPaths(tx *gorm.DB, categoryID uint, parentID *uint) error {
	tx.Where("category_id = ?", categoryID).Delete(&models.CategoryPath{})
	rows := []models.CategoryPath{{CategoryID: categoryID, PathID: categoryID, Level: 0}}
	if parentID != nil {
		ancestors := []models.CategoryPath{}
		tx.Where("category_id = ?", *parentID).Order("level").Find(&ancestors)
		for _, a := range ancestors {
			rows = append(rows, models.CategoryPath{CategoryID: categoryID, PathID: a.PathID, Level: a.Level + 1})
		}
	}
	return tx.Create(&rows).Error
}

// ListManufacturers handles GET /api/admin/manufacturers (with
// bilingual descriptions).
func (h *CatalogHandlers) ListManufacturers(c *gin.Context) {
	items := []models.Manufacturer{}
	h.DB.Preload("Descriptions").Order("id").Find(&items)
	c.JSON(http.StatusOK, items)
}

// SaveManufacturer handles POST/PUT manufacturers (trilingual names).
func (h *CatalogHandlers) SaveManufacturer(c *gin.Context) {
	var in struct {
		ID     uint   `json:"id"`
		Name   string `json:"name"`
		NameZh string `json:"nameZh"`
		NameEn string `json:"nameEn"`
		NameTw string `json:"nameTw"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// back-compat: plain "name" fills whichever language is empty
	if in.NameZh == "" && in.NameEn == "" && in.Name != "" {
		in.NameZh = in.Name
	}
	if in.NameZh == "" && in.NameEn == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name required"})
		return
	}
	fallback := in.NameZh
	if fallback == "" {
		fallback = in.NameEn
	}

	err := h.DB.Transaction(func(tx *gorm.DB) error {
		if in.ID > 0 {
			if err := tx.Model(&models.Manufacturer{}).Where("id = ?", in.ID).
				Update("name", fallback).Error; err != nil {
				return err
			}
		} else {
			m := models.Manufacturer{Name: fallback}
			if err := tx.Create(&m).Error; err != nil {
				return err
			}
			in.ID = m.ID
		}
		// rewrite bilingual descriptions
		if err := tx.Where("manufacturer_id = ?", in.ID).Delete(&models.ManufacturerDescription{}).Error; err != nil {
			return err
		}
		descs := []models.ManufacturerDescription{
			{ManufacturerID: in.ID, LanguageID: 1, Name: in.NameZh},
			{ManufacturerID: in.ID, LanguageID: 2, Name: in.NameEn},
			{ManufacturerID: in.ID, LanguageID: 3, Name: in.NameTw},
		}
		return tx.Create(&descs).Error
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var m models.Manufacturer
	h.DB.Preload("Descriptions").First(&m, in.ID)
	c.JSON(http.StatusOK, m)
}

// DeleteManufacturer handles DELETE /api/admin/manufacturers/:id.
func (h *CatalogHandlers) DeleteManufacturer(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	h.DB.Transaction(func(tx *gorm.DB) error {
		tx.Where("manufacturer_id = ?", id).Delete(&models.ManufacturerDescription{})
		return tx.Delete(&models.Manufacturer{}, id).Error
	})
	c.JSON(http.StatusOK, gin.H{"ok": true})
}
