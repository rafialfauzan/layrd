package sales

import (
	"github.com/gin-gonic/gin"
	"github.com/rafialfauzan/layrd/pkg/core"
	"github.com/rafialfauzan/layrd/pkg/database"
	"github.com/rafialfauzan/layrd/pkg/middleware"
	"github.com/rafialfauzan/layrd/pkg/utils"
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
	return "SalesModule"
}

func (m *Module) RegisterRoutes(rg *gin.RouterGroup) {
	sales := rg.Group("/sales")
	sales.Use(middleware.JWTAuth(m.tokenService))
	{
		sales.GET("", m.handler.GetSales)
		sales.GET("/:id", m.handler.GetSaleByID)
		sales.POST("", m.handler.CreateSale)
	}
}

func (m *Module) AutoMigrate(app *core.App) error {
	return database.AutoMigrate(app.DBManager.Default(), &Sale{})
}
