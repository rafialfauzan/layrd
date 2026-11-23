package database

import (
	"fmt"

	"gorm.io/gorm"
)

const mysqlTableOptions = " ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci"

// AutoMigrate runs GORM AutoMigrate with dialect-safe table options for PostgreSQL and MySQL.
func AutoMigrate(db *gorm.DB, models ...any) error {
	if db == nil {
		return fmt.Errorf("database connection is nil")
	}
	if len(models) == 0 {
		return fmt.Errorf("no models provided for migration")
	}

	tx := db
	if db.Dialector != nil && db.Dialector.Name() == "mysql" {
		tx = db.Set("gorm:table_options", mysqlTableOptions)
	}

	return tx.AutoMigrate(models...)
}
