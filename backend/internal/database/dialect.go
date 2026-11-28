// Dialect helpers so hand-written SQL fragments work on both MySQL and
// PostgreSQL (the Supabase deployment target).
package database

import (
	"fmt"

	"gorm.io/gorm"
)

// IsPostgres reports whether the active GORM dialector is PostgreSQL.
func IsPostgres(db *gorm.DB) bool {
	return db.Dialector.Name() == "postgres"
}

// DateFmt renders SQL that formats a timestamp column as YYYY-MM-DD.
func DateFmt(db *gorm.DB, col string) string {
	if IsPostgres(db) {
		return "to_char(" + col + ", 'YYYY-MM-DD')"
	}
	return "DATE_FORMAT(" + col + ", '%Y-%m-%d')"
}

// TodayCond renders SQL comparing a date column to "today" (local date).
func TodayCond(db *gorm.DB, col string) string {
	if IsPostgres(db) {
		return col + "::date = CURRENT_DATE"
	}
	return "DATE(" + col + ") = CURDATE()"
}

// DaysAgo renders SQL for "col >= now - n days".
func DaysAgo(db *gorm.DB, col string, days int) string {
	if IsPostgres(db) {
		return fmt.Sprintf("%s >= NOW() - INTERVAL '%d days'", col, days)
	}
	return fmt.Sprintf("%s >= DATE_SUB(NOW(), INTERVAL %d DAY)", col, days)
}
