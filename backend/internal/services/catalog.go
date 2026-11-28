// Catalog services: category tree, product listing/detail.
package services

import (
	"github.com/dulizhan/gocart/internal/models"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// TreeNode is a localized category tree node.
type TreeNode struct {
	ID       uint        `json:"id"`
	Name     string      `json:"name"`
	Image    string      `json:"image"`
	ParentID *uint       `json:"parentId"`
	Children []*TreeNode `json:"children"`
}

// CategoryTree returns enabled categories with children, localized.
// Names fall back to the default language when a translation is missing
// (e.g. admin only filled the Chinese name, storefront is in English).
func CategoryTree(db *gorm.DB, langID uint) []*TreeNode {
	cats := []models.Category{}
	db.Where("status = ?", true).Order("sort_order").Find(&cats)

	descs := []models.CategoryDescription{}
	db.Find(&descs)
	type localized struct {
		name, desc string
	}
	byCat := map[uint]map[uint]*localized{}
	for i := range descs {
		d := &descs[i]
		m, ok := byCat[d.CategoryID]
		if !ok {
			m = map[uint]*localized{}
			byCat[d.CategoryID] = m
		}
		m[d.LanguageID] = &localized{name: d.Name, desc: d.Description}
	}
	pick := func(catID uint) *localized {
		m := byCat[catID]
		if m == nil {
			return nil
		}
		if l, ok := m[langID]; ok && l.name != "" {
			return l
		}
		if l, ok := m[1]; ok && l.name != "" {
			return l // fallback: default language
		}
		for _, l := range m {
			return l
		}
		return nil
	}

	nodes := map[uint]*TreeNode{}
	roots := []*TreeNode{}
	for _, c := range cats {
		name := ""
		if l := pick(c.ID); l != nil {
			name = l.name
		}
		nodes[c.ID] = &TreeNode{
			ID: c.ID, Name: name, Image: c.Image,
			ParentID: c.ParentID, Children: []*TreeNode{},
		}
	}
	for _, c := range cats {
		n := nodes[c.ID]
		if c.ParentID == nil {
			roots = append(roots, n)
			continue
		}
		if p, ok := nodes[*c.ParentID]; ok {
			p.Children = append(p.Children, n)
		} else {
			roots = append(roots, n)
		}
	}
	return roots
}

// ListProducts filters/paginates products, localized. Filters mirror
// OpenCart's catalog search: category branch, manufacturer, keyword,
// price range, stock-only, sort.
func ListProducts(db *gorm.DB, langID uint, f ProductFilter) ([]models.Product, int64, error) {
	q := db.Model(&models.Product{}).
		Where("products.status = ?", true).
		Joins("LEFT JOIN product_descriptions pd ON pd.product_id = products.id AND pd.language_id = ?", langID).
		Joins("LEFT JOIN product_categories pc ON pc.product_id = products.id").
		Joins("LEFT JOIN category_paths cp ON cp.category_id = pc.category_id")

	if f.CategoryID > 0 {
		q = q.Where("cp.path_id = ?", f.CategoryID)
	}
	if f.ManufacturerID > 0 {
		q = q.Where("products.manufacturer_id = ?", f.ManufacturerID)
	}
	if f.Keyword != "" {
		kw := "%" + f.Keyword + "%"
		q = q.Where("pd.name LIKE ? OR pd.description LIKE ?", kw, kw)
	}
	if !f.PriceMin.IsZero() {
		q = q.Where("products.price >= ?", f.PriceMin)
	}
	if !f.PriceMax.IsZero() {
		q = q.Where("products.price <= ?", f.PriceMax)
	}
	if f.InStockOnly {
		q = q.Where("products.quantity > 0")
	}

	// DISTINCT count tolerates the category_paths join multiplying rows;
	// isolated session keeps COUNT from leaking into the Find below.
	var total int64
	if err := q.Session(&gorm.Session{}).Distinct("products.id").Count(&total).Error; err != nil {
		return nil, 0, err
	}

	switch f.Sort {
	case "price_asc":
		q = q.Order("products.price ASC")
	case "price_desc":
		q = q.Order("products.price DESC")
	case "name":
		q = q.Order("pd.name ASC")
	case "oldest":
		q = q.Order("products.date_added ASC")
	default:
		q = q.Order("products.date_added DESC")
	}

	items := []models.Product{}
	page, limit := f.Pagination()
	err := q.Session(&gorm.Session{}).
		Group("products.id").
		Preload("Descriptions", "language_id = ?", langID).
		Preload("Images").
		Preload("Specials").
		Preload("Discounts").
		Preload("Options").
		Offset((page - 1) * limit).Limit(limit).
		Find(&items).Error
	if err != nil {
		return nil, 0, err
	}
	ResolveProducts(db, items, langID)
	return items, total, nil
}

// ProductFilter describes shop product listing filters.
type ProductFilter struct {
	CategoryID     uint
	ManufacturerID uint
	Keyword        string
	PriceMin       decimal.Decimal
	PriceMax       decimal.Decimal
	InStockOnly    bool
	Sort           string
	Page           int
	Limit          int
}

// Pagination normalizes page/limit bounds.
func (f *ProductFilter) Pagination() (page, limit int) {
	page = f.Page
	if page < 1 {
		page = 1
	}
	limit = f.Limit
	if limit < 1 || limit > 60 {
		limit = 12
	}
	return page, limit
}

// ProductDetail loads one product fully preloaded + localized.
func ProductDetail(db *gorm.DB, id uint, langID uint) (*models.Product, error) {
	var p models.Product
	err := db.
		Preload("Descriptions").
		Preload("Images").
		Preload("Specials").
		Preload("Discounts").
		Preload("Options").Preload("Options.Option").Preload("Options.Option.Descriptions").
		Preload("Options.Values").Preload("Options.Values.OptionValue").Preload("Options.Values.OptionValue.Descriptions").
		First(&p, id).Error
	if err != nil {
		return nil, err
	}
	if !p.Status {
		return nil, gorm.ErrRecordNotFound
	}
	items := []models.Product{p}
	ResolveProducts(db, items, langID)
	p = items[0]
	return &p, nil
}

// RelatedProducts returns products marked related (OpenCart
// product_related), falling back to same-category products.
func RelatedProducts(db *gorm.DB, id uint, langID uint, limit int) []models.Product {
	var relatedIDs []uint
	db.Table("product_related").
		Where("product_id = ?", id).
		Pluck("product_related_id", &relatedIDs)
	if len(relatedIDs) == 0 {
		// fallback: best-viewed products from the same category
		db.Table("product_categories pc").
			Joins("JOIN products p ON p.id = pc.product_id AND p.id != ? AND p.status = true", id).
			Order("p.viewed DESC").
			Limit(limit).
			Pluck("pc.product_id", &relatedIDs)
	}
	items := []models.Product{}
	q := db.Preload("Descriptions", "language_id = ?", langID).
		Preload("Images").
		Where("status = ? AND id IN ?", true, relatedIDs).
		Limit(limit).
		Find(&items)
	if q.Error != nil {
		return []models.Product{}
	}
	ResolveProducts(db, items, langID)
	return items
}

// ResolveProducts fills localized Name/Description, effective price,
// special price and stock labels on each product. Missing translations
// fall back to the default language.
func ResolveProducts(db *gorm.DB, items []models.Product, langID uint) {
	for i := range items {
		p := &items[i]
		fallback := ""
		for _, d := range p.Descriptions {
			if d.LanguageID == 1 {
				fallback = d.Name
				break
			}
		}
		for _, d := range p.Descriptions {
			if d.LanguageID == langID && d.Name != "" {
				p.Name = d.Name
				p.Description = d.Description
				break
			}
		}
		if p.Name == "" {
			p.Name = fallback
		}
		p.HasOptions = len(p.Options) > 0
		p.EffectivePrice = EffectivePrice(p)
		p.SpecialPrice = SpecialPriceOf(p)
	}
}
