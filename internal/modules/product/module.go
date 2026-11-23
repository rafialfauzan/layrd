package product

import (
	"fmt"
	"log"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rafialfauzan/layrd/pkg/core"
	"github.com/rafialfauzan/layrd/pkg/database"
	"github.com/rafialfauzan/layrd/pkg/middleware"
	"github.com/rafialfauzan/layrd/pkg/utils"
	"gorm.io/gorm"
)

type Module struct {
	handler      *Handler
	tokenService *utils.TokenService
}

func NewModule(app *core.App) *Module {
	repo := NewRepository(app.DBManager.Default())
	service := NewService(repo)

	return &Module{
		handler:      NewHandler(service),
		tokenService: app.TokenService,
	}
}

func (m *Module) Name() string {
	return "ProductModule"
}

func (m *Module) RegisterRoutes(rg *gin.RouterGroup) {
	products := rg.Group("/products")
	products.Use(middleware.JWTAuth(m.tokenService))
	{
		products.GET("", m.handler.GetProducts)
		products.GET("/:id", m.handler.GetProductByID)
		products.POST("", m.handler.CreateProduct)
		products.PUT("/:id", m.handler.UpdateProduct)
		products.DELETE("/:id", m.handler.DeleteProduct)
	}
}

func (m *Module) AutoMigrate(app *core.App) error {
	return database.AutoMigrate(app.DBManager.Default(), &Product{})
}

// Seed populates starter sample products in non-production environments when the table is empty.
func (m *Module) Seed(app *core.App) error {
	if app.Config != nil && strings.EqualFold(app.Config.AppEnv, "production") {
		log.Println("[Seed] Skipping sample products in production environment")
		return nil
	}

	db := app.DBManager.Default()

	var count int64
	if err := db.Model(&Product{}).Count(&count).Error; err != nil {
		return fmt.Errorf("count existing products: %w", err)
	}
	if count > 0 {
		log.Printf("[Seed] Products table already has %d records, skipping sample seed\n", count)
		return nil
	}

	samples := initialSeedProducts()
	if err := db.Transaction(func(tx *gorm.DB) error {
		return tx.Create(&samples).Error
	}); err != nil {
		return fmt.Errorf("create seed products: %w", err)
	}

	log.Printf("[Seed] Created %d initial sample products\n", len(samples))
	return nil
}

func initialSeedProducts() []Product {
	sku1 := "PRD-001"
	sku2 := "PRD-002"
	sku3 := "PRD-003"

	return []Product{
		{
			Name:        "Kopi Arabika Gayo 250g",
			SKU:         &sku1,
			Description: "Biji kopi arabika single origin Gayo sangrai medium.",
			Price:       75000.00,
			Stock:       25,
		},
		{
			Name:        "Teh Hijau Organik 100g",
			SKU:         &sku2,
			Description: "Daun teh hijau pilihan untuk seduhan harian.",
			Price:       42000.00,
			Stock:       40,
		},
		{
			Name:        "Tumbler Stainless 500ml",
			SKU:         &sku3,
			Description: "Botol minum tahan panas dan dingin berbahan stainless steel.",
			Price:       135000.00,
			Stock:       15,
		},
	}
}
