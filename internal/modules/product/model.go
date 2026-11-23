package product

import "time"

type Product struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:150;not null;index;check:chk_products_name_not_empty,char_length(trim(name)) > 0" json:"name"`
	SKU         *string   `gorm:"size:100;uniqueIndex;check:chk_products_sku_not_empty,sku IS NULL OR char_length(trim(sku)) > 0" json:"sku,omitempty"`
	Description string    `gorm:"type:text" json:"description"`
	Price       float64   `gorm:"type:decimal(12,2);not null;check:chk_products_price_non_negative,price >= 0" json:"price"`
	Stock       int       `gorm:"not null;default:0;check:chk_products_stock_non_negative,stock >= 0" json:"stock"`
	CreatedAt   time.Time `gorm:"not null" json:"created_at"`
	UpdatedAt   time.Time `gorm:"not null" json:"updated_at"`
}

func (Product) TableName() string {
	return "products"
}

type CreateProductRequest struct {
	Name        string  `json:"name" binding:"required,min=1,max=150"`
	SKU         string  `json:"sku" binding:"omitempty,max=100"`
	Description string  `json:"description" binding:"omitempty,max=2000"`
	Price       *float64 `json:"price" binding:"required,gte=0,lte=9999999999.99"`
	Stock       int     `json:"stock" binding:"omitempty,gte=0,lte=2147483647"`
}

type UpdateProductRequest struct {
	Name        *string  `json:"name" binding:"omitempty,min=1,max=150"`
	SKU         *string  `json:"sku" binding:"omitempty,max=100"`
	Description *string  `json:"description" binding:"omitempty,max=2000"`
	Price       *float64 `json:"price" binding:"omitempty,gte=0,lte=9999999999.99"`
	Stock       *int     `json:"stock" binding:"omitempty,gte=0,lte=2147483647"`
}
