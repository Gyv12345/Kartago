// Package middleware — language negotiation middleware.
package middleware

import (
	"strings"

	"github.com/dulizhan/gocart/internal/models"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const ctxLanguageID = "languageId"

// Language resolves ?lang= or Accept-Language to a language id and
// stores it in the request context (defaults to the default language).
func Language(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var lang models.Language
		code := c.Query("lang")
		if code == "" {
			code = c.GetHeader("Accept-Language")
			if code != "" {
				code = strings.Split(code, ",")[0]
				code = strings.ToLower(strings.TrimSpace(code))
				switch {
				case strings.HasPrefix(code, "zh-tw"), strings.HasPrefix(code, "zh-hk"),
					strings.HasPrefix(code, "zh-hant"), strings.HasPrefix(code, "zh-mo"):
					code = "zh-tw"
				case strings.HasPrefix(code, "zh"):
					code = "zh-cn"
				case strings.HasPrefix(code, "en"):
					code = "en-gb"
				default:
					code = ""
				}
			}
		}
		if code != "" {
			if err := db.Where("code = ?", code).First(&lang).Error; err != nil {
				lang = models.Language{}
			}
		}
		if lang.ID == 0 {
			db.Where("is_default = ?", true).First(&lang)
		}
		c.Set(ctxLanguageID, lang.ID)
		c.Next()
	}
}

// LanguageIDOf returns the resolved language id.
func LanguageIDOf(c *gin.Context) uint {
	if v, ok := c.Get(ctxLanguageID); ok {
		if id, ok := v.(uint); ok {
			return id
		}
	}
	return 1
}
