package admin

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/dulizhan/gocart/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// InquiryHandlers serve admin inquiry (lead) management.
type InquiryHandlers struct {
	DB *gorm.DB
}

// List handles GET /api/admin/inquiries?status=new
func (h *InquiryHandlers) List(c *gin.Context) {
	q := h.DB.Model(&models.Inquiry{}).Order("id DESC")
	if s := c.Query("status"); s != "" {
		q = q.Where("status = ?", s)
	}
	items := []models.Inquiry{}
	if err := q.Limit(200).Find(&items).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

// UpdateStatus handles POST /api/admin/inquiries/:id/status
func (h *InquiryHandlers) UpdateStatus(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var in struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	switch in.Status {
	case "new", "contacted", "won", "closed":
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status"})
		return
	}
	if err := h.DB.Model(&models.Inquiry{}).Where("id = ?", id).
		Update("status", in.Status).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// ListNotes handles GET /api/admin/inquiries/:id/notes — the follow-up
// timeline (staff notes + AI autoresponder entries).
func (h *InquiryHandlers) ListNotes(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	notes := []models.InquiryNote{}
	if err := h.DB.Where("inquiry_id = ?", id).Order("id ASC").Limit(100).Find(&notes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, notes)
}

// AddNote handles POST /api/admin/inquiries/:id/notes.
func (h *InquiryHandlers) AddNote(c *gin.Context) {
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var in struct {
		Author string `json:"author"`
		Body   string `json:"body" binding:"required"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if len(in.Body) > 4000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "too long"})
		return
	}
	note := models.InquiryNote{
		InquiryID: uint(id),
		Author:    in.Author,
		Body:      strings.TrimSpace(in.Body),
	}
	if err := h.DB.Create(&note).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, note)
}
