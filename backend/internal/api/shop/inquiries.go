// Package shop — inquiry (lead) capture for the software-outsourcing
// storefront. Public endpoint; validates and caps lengths.
//
// After the lead is persisted, two async side effects fire (both best
// effort, failures only logged):
//  1. SMTP alert to LEAD_NOTIFY_TO so leads are never missed
//  2. AI auto-reply to the customer's email (when LLM configured and the
//     contact contains an address) — a first-pass quote + follow-up
//     questions; the reply is stored as an inquiry note for staff.
package shop

import (
	"context"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/dulizhan/gocart/internal/config"
	"github.com/dulizhan/gocart/internal/models"
	"github.com/dulizhan/gocart/internal/notify"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// InquiryHandlers serve POST /api/v1/inquiries.
type InquiryHandlers struct {
	DB   *gorm.DB
	Cfg  config.Config
	Mail notify.SMTP
	AI   notify.AI
}

// Create handles POST /api/v1/inquiries.
func (h *InquiryHandlers) Create(c *gin.Context) {
	var in struct {
		Name      string `json:"name"`
		Contact   string `json:"contact"`
		Message   string `json:"message"`
		ProductID uint   `json:"productId"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}
	name := strings.TrimSpace(in.Name)
	contact := strings.TrimSpace(in.Contact)
	message := strings.TrimSpace(in.Message)
	if name == "" || contact == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name and contact required"})
		return
	}
	if len(name) > 100 || len(contact) > 200 || len(message) > 4000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "too long"})
		return
	}

	rec := models.Inquiry{
		Name:    name,
		Contact: contact,
		Message: message,
		Status:  "new",
	}
	var prod models.Product
	if in.ProductID > 0 {
		if err := h.DB.First(&prod, in.ProductID).Error; err == nil {
			pid := in.ProductID
			rec.ProductID = &pid
			rec.Source = "product"
		} else {
			prod = models.Product{}
		}
	}
	if err := h.DB.Create(&rec).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	go h.postProcess(rec, prod, contact, message)

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

// postProcess runs the async communication half of lead capture:
// staff alert + AI first-pass reply. Never touches the HTTP response.
func (h *InquiryHandlers) postProcess(rec models.Inquiry, prod models.Product, contact, message string) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	defer func() {
		if r := recover(); r != nil {
			log.Printf("inquiry postProcess panic: %v", r)
		}
	}()

	productBrief := ""
	if prod.ID > 0 {
		productBrief = productBriefOf(h.DB, prod.ID)
	}

	// 1) staff alert — the "never miss a lead" half
	if h.Mail.Available() && h.Cfg.LeadNotifyTo != "" {
		subject := "[Kartago] 新询盘 #" + strconv.FormatUint(uint64(rec.ID), 10) + " · " + rec.Name
		body := strings.Join([]string{
			"新询盘已提交：",
			"",
			"姓名: " + rec.Name,
			"联系方式: " + rec.Contact,
			"来源: " + rec.Source,
			"商品: " + productBrief,
			"留言: " + message,
			"",
			"后台处理: /inquiries",
		}, "\n")
		if err := h.Mail.Send(h.Cfg.LeadNotifyTo, subject, body); err != nil {
			log.Printf("lead notify: %v", err)
		}
	}

	// 2) AI first-pass reply to the customer (needs an email in contact)
	custEmail := emailIn(contact)
	if custEmail == "" || !h.AI.Available() {
		return
	}
	system := strings.Join([]string{
		"You are the assistant of Kartago, a software outsourcing studio and independent-store engine.",
		"Reply to an inbound inquiry with: (1) a warm short acknowledgement, (2) a preliminary answer using ONLY the product brief given (do not invent prices, dates or capabilities beyond it), (3) 2-3 concrete follow-up questions to scope the work.",
		"Reply in the same language as the customer's message. Keep it under 180 words. Plain text, no markdown headers.",
	}, " ")
	user := strings.Join([]string{
		"Customer name: " + rec.Name,
		"Customer message: " + message,
		"Product brief: " + productBrief,
		"Studio default delivery estimate: " + settingsValue(h.DB, "delivery_estimate"),
	}, "\n")

	reply, err := h.AI.Chat(ctx, system, user)
	if err != nil {
		log.Printf("ai reply: %v", err)
		return
	}

	if err := h.Mail.Send(custEmail, "Re: your inquiry — Kartago studio", reply); err != nil {
		log.Printf("ai reply mail: %v", err)
	}
	note := models.InquiryNote{InquiryID: rec.ID, Author: "ai", Body: "AI 已自动回复客户：\n" + reply}
	if err := h.DB.Create(&note).Error; err != nil {
		log.Printf("ai note: %v", err)
	}
}

// productBrief assembles a short bilingual description for AI/alerts.
func productBriefOf(db *gorm.DB, productID uint) string {
	descs := []models.ProductDescription{}
	if err := db.Where("product_id = ?", productID).Find(&descs).Error; err != nil {
		return ""
	}
	var p models.Product
	if err := db.First(&p, productID).Error; err != nil {
		return ""
	}
	parts := []string{}
	for _, d := range descs {
		if d.Name != "" {
			parts = append(parts, d.Name+"（"+d.Description+"）")
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return "价格 $" + p.Price.String() + " · " + strings.Join(parts, " / ")
}

// settingsValue reads one key from the settings table.
func settingsValue(db *gorm.DB, key string) string {
	var s models.Setting
	if err := db.Where(map[string]any{"key": key}).First(&s).Error; err != nil {
		return ""
	}
	return s.Value
}

// emailIn extracts an email address from the free-form contact field.
func emailIn(contact string) string {
	for _, part := range strings.FieldsFunc(contact, func(r rune) bool {
		return r == ' ' || r == ',' || r == ';' || r == '/' || r == '\n'
	}) {
		if strings.Contains(part, "@") && strings.Contains(part, ".") &&
			!strings.HasPrefix(part, "@") && !strings.HasSuffix(part, "@") {
			return strings.Trim(part, "<>")
		}
	}
	return ""
}
