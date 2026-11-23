package sales

import (
	"context"
	"errors"
	"fmt"

	"github.com/rafialfauzan/layrd/internal/modules/product"
	"github.com/rafialfauzan/layrd/pkg/database"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository interface {
	List(ctx context.Context, page, limit int) ([]SaleResponse, int64, error)
	FindByID(ctx context.Context, id uint) (*SaleResponse, error)
	Create(ctx context.Context, userID, productID uint, quantity int) (*SaleResponse, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db: db}
}

func (r *repository) List(ctx context.Context, page, limit int) ([]SaleResponse, int64, error) {
	var total int64
	if err := r.db.WithContext(ctx).Model(&Sale{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var sales []SaleResponse
	offset := (page - 1) * limit
	if err := saleQuery(r.db.WithContext(ctx)).
		Select(saleSelect).
		Order("sales.id DESC").
		Offset(offset).
		Limit(limit).
		Scan(&sales).Error; err != nil {
		return nil, 0, err
	}

	return sales, total, nil
}

func (r *repository) FindByID(ctx context.Context, id uint) (*SaleResponse, error) {
	var sale SaleResponse
	err := saleQuery(r.db.WithContext(ctx)).
		Select(saleSelect).
		Where("sales.id = ?", id).
		Take(&sale).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, database.ErrRecordNotFound
	}
	if err != nil {
		return nil, err
	}
	return &sale, nil
}

func (r *repository) Create(ctx context.Context, userID, productID uint, quantity int) (*SaleResponse, error) {
	var created SaleResponse
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var item product.Product
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&item, productID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return database.ErrRecordNotFound
		}
		if err != nil {
			return err
		}
		if item.Stock < quantity {
			return ErrInsufficientStock
		}

		update := tx.Model(&product.Product{}).
			Where("id = ? AND stock >= ?", productID, quantity).
			Update("stock", gorm.Expr("stock - ?", quantity))
		if update.Error != nil {
			return update.Error
		}
		if update.RowsAffected != 1 {
			return ErrInsufficientStock
		}

		sale := Sale{
			UserID:    userID,
			ProductID: productID,
			Quantity:  quantity,
			UnitPrice: item.Price,
		}
		if err := tx.Create(&sale).Error; err != nil {
			return err
		}

		return saleQuery(tx).
			Select(saleSelect).
			Where("sales.id = ?", sale.ID).
			Take(&created).Error
	})
	if err != nil {
		return nil, fmt.Errorf("create sale transaction: %w", err)
	}

	return &created, nil
}

const saleSelect = "sales.id, sales.user_id, users.username AS username, sales.product_id, products.name AS product_name, sales.quantity, sales.unit_price, sales.quantity * sales.unit_price AS total, sales.created_at"

func saleQuery(db *gorm.DB) *gorm.DB {
	return db.Model(&Sale{}).
		Joins("LEFT JOIN users ON users.id = sales.user_id").
		Joins("LEFT JOIN products ON products.id = sales.product_id")
}
