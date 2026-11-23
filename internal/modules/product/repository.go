package product

import (
	"github.com/rafialfauzan/layrd/pkg/database"
	"gorm.io/gorm"
)

type Repository interface {
	database.BaseRepository[Product]
}

func NewRepository(db *gorm.DB) Repository {
	return database.NewBaseRepository[Product](db)
}
