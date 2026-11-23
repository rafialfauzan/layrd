package sales

import (
	"time"

	"github.com/rafialfauzan/layrd/internal/modules/product"
	"github.com/rafialfauzan/layrd/internal/modules/user"
)

type Sale struct {
	ID        uint            `gorm:"primaryKey" json:"id"`
	UserID    uint            `gorm:"not null;index" json:"user_id"`
	User      user.User       `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"-"`
	ProductID uint            `gorm:"not null;index" json:"product_id"`
	Product   product.Product `gorm:"foreignKey:ProductID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"-"`
	Quantity  int             `gorm:"not null;check:chk_sales_quantity_positive,quantity >= 1" json:"quantity"`
	UnitPrice float64         `gorm:"type:decimal(12,2);not null;check:chk_sales_unit_price_non_negative,unit_price >= 0" json:"unit_price"`
	CreatedAt time.Time       `gorm:"not null;index" json:"created_at"`
}

func (Sale) TableName() string {
	return "sales"
}

type CreateSaleRequest struct {
	ProductID uint `json:"product_id" binding:"required,gt=0"`
	Quantity  int  `json:"quantity" binding:"required,gte=1,lte=2147483647"`
}

type SaleResponse struct {
	ID          uint      `json:"id"`
	UserID      uint      `json:"user_id"`
	Username    string    `json:"username"`
	ProductID   uint      `json:"product_id"`
	ProductName string    `json:"product_name"`
	Quantity    int       `json:"quantity"`
	UnitPrice   float64   `json:"unit_price"`
	Total       float64   `json:"total"`
	CreatedAt   time.Time `json:"created_at"`
}
