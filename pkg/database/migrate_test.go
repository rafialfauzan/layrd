package database

import (
	"testing"

	"gorm.io/gorm"
)

func TestAutoMigrateValidation(t *testing.T) {
	if err := AutoMigrate(nil, &struct{}{}); err == nil {
		t.Fatal("AutoMigrate(nil, ...) error = nil, want error")
	}

	if err := AutoMigrate(&gorm.DB{}); err == nil {
		t.Fatal("AutoMigrate(db) without models error = nil, want error")
	}
}
