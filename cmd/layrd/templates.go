package main

type templateData struct {
	moduleNames
	GoModule string
	Public   bool
}

type moduleFileTemplate struct {
	Filename string
	Template string
}

var moduleTemplates = []moduleFileTemplate{
	{
		Filename: "model.go",
		Template: modelTemplate,
	},
	{
		Filename: "repository.go",
		Template: repositoryTemplate,
	},
	{
		Filename: "service.go",
		Template: serviceTemplate,
	},
	{
		Filename: "handler.go",
		Template: handlerTemplate,
	},
	{
		Filename: "module.go",
		Template: moduleTemplate,
	},
}

const modelTemplate = `package {{.PackageName}}

import "time"

type {{.EntityName}} struct {
	ID          uint      {{bt}}gorm:"primaryKey" json:"id"{{bt}}
	Name        string    {{bt}}gorm:"size:150;not null;index" json:"name"{{bt}}
	Description string    {{bt}}gorm:"type:text" json:"description"{{bt}}
	CreatedAt   time.Time {{bt}}gorm:"not null" json:"created_at"{{bt}}
	UpdatedAt   time.Time {{bt}}gorm:"not null" json:"updated_at"{{bt}}
}

func ({{.EntityName}}) TableName() string {
	return "{{.TableName}}"
}

type Create{{.EntityName}}Request struct {
	Name        string {{bt}}json:"name" binding:"required,min=1,max=150"{{bt}}
	Description string {{bt}}json:"description" binding:"omitempty,max=2000"{{bt}}
}

type Update{{.EntityName}}Request struct {
	Name        *string {{bt}}json:"name" binding:"omitempty,min=1,max=150"{{bt}}
	Description *string {{bt}}json:"description" binding:"omitempty,max=2000"{{bt}}
}
`

const repositoryTemplate = `package {{.PackageName}}

import (
	"{{.GoModule}}/pkg/database"
	"gorm.io/gorm"
)

type Repository interface {
	database.BaseRepository[{{.EntityName}}]
}

func NewRepository(db *gorm.DB) Repository {
	return database.NewBaseRepository[{{.EntityName}}](db)
}
`

const serviceTemplate = `package {{.PackageName}}

import (
	"context"
	"errors"
	"strings"
)

var (
	ErrInvalid{{.EntityName}} = errors.New("invalid {{.HumanLower}} data")
	ErrEmptyUpdate            = errors.New("{{.HumanLower}} update has no fields")
)

type Service interface {
	Get{{.PluralEntity}}(ctx context.Context, page, limit int) ([]{{.EntityName}}, int64, error)
	Get{{.EntityName}}ByID(ctx context.Context, id uint) (*{{.EntityName}}, error)
	Create{{.EntityName}}(ctx context.Context, req *Create{{.EntityName}}Request) (*{{.EntityName}}, error)
	Update{{.EntityName}}(ctx context.Context, id uint, req *Update{{.EntityName}}Request) (*{{.EntityName}}, error)
	Delete{{.EntityName}}(ctx context.Context, id uint) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Get{{.PluralEntity}}(ctx context.Context, page, limit int) ([]{{.EntityName}}, int64, error) {
	return s.repo.FindAll(ctx, page, limit, nil, "id desc")
}

func (s *service) Get{{.EntityName}}ByID(ctx context.Context, id uint) (*{{.EntityName}}, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *service) Create{{.EntityName}}(ctx context.Context, req *Create{{.EntityName}}Request) (*{{.EntityName}}, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, ErrInvalid{{.EntityName}}
	}

	item := &{{.EntityName}}{
		Name:        name,
		Description: strings.TrimSpace(req.Description),
	}
	if err := s.repo.Create(ctx, item); err != nil {
		return nil, err
	}

	return item, nil
}

func (s *service) Update{{.EntityName}}(ctx context.Context, id uint, req *Update{{.EntityName}}Request) (*{{.EntityName}}, error) {
	item, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	updated := false
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, ErrInvalid{{.EntityName}}
		}
		item.Name = name
		updated = true
	}
	if req.Description != nil {
		item.Description = strings.TrimSpace(*req.Description)
		updated = true
	}
	if !updated {
		return nil, ErrEmptyUpdate
	}

	if err := s.repo.Update(ctx, item); err != nil {
		return nil, err
	}

	return item, nil
}

func (s *service) Delete{{.EntityName}}(ctx context.Context, id uint) error {
	return s.repo.Delete(ctx, id)
}
`

const handlerTemplate = `package {{.PackageName}}

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"{{.GoModule}}/pkg/database"
	"{{.GoModule}}/pkg/logger"
	"{{.GoModule}}/pkg/response"
)

const max{{.EntityName}}PageSize = 100

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Get{{.PluralEntity}}(c *gin.Context) {
	page, err := parseQueryInt(c, "page", 1)
	if err != nil || page < 1 {
		response.BadRequest(c, "Page must be a positive integer", nil)
		return
	}
	limit, err := parseQueryInt(c, "limit", 10)
	if err != nil || limit < 1 || limit > max{{.EntityName}}PageSize {
		response.BadRequest(c, "Limit must be between 1 and 100", nil)
		return
	}
	if page-1 > int(^uint(0)>>1)/limit {
		response.BadRequest(c, "Page is too large", nil)
		return
	}

	items, total, err := h.service.Get{{.PluralEntity}}(c.Request.Context(), page, limit)
	if err != nil {
		logger.Errorf("[{{.EntityName}}] Failed to fetch {{.PluralHumanLower}}: %v", err)
		response.InternalError(c, "Failed to fetch {{.PluralHumanLower}}", nil)
		return
	}

	response.Paginated(c, "{{.PluralHumanTitle}} retrieved successfully", items, page, limit, total)
}

func (h *Handler) Get{{.EntityName}}ByID(c *gin.Context) {
	id, ok := parse{{.EntityName}}ID(c)
	if !ok {
		return
	}

	item, err := h.service.Get{{.EntityName}}ByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, database.ErrRecordNotFound) {
			response.NotFound(c, "{{.HumanTitle}} not found")
			return
		}
		logger.Errorf("[{{.EntityName}}] Failed to fetch {{.HumanLower}}: %v", err)
		response.InternalError(c, "Failed to fetch {{.HumanLower}}", nil)
		return
	}

	response.OK(c, "{{.HumanTitle}} retrieved successfully", item)
}

func (h *Handler) Create{{.EntityName}}(c *gin.Context) {
	var req Create{{.EntityName}}Request
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid {{.HumanLower}} data", nil)
		return
	}

	item, err := h.service.Create{{.EntityName}}(c.Request.Context(), &req)
	if err != nil {
		if errors.Is(err, ErrInvalid{{.EntityName}}) {
			response.BadRequest(c, "Invalid {{.HumanLower}} data", nil)
			return
		}
		logger.Errorf("[{{.EntityName}}] Failed to create {{.HumanLower}}: %v", err)
		response.InternalError(c, "Failed to create {{.HumanLower}}", nil)
		return
	}

	response.Created(c, "{{.HumanTitle}} created successfully", item)
}

func (h *Handler) Update{{.EntityName}}(c *gin.Context) {
	id, ok := parse{{.EntityName}}ID(c)
	if !ok {
		return
	}

	var req Update{{.EntityName}}Request
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid {{.HumanLower}} data", nil)
		return
	}

	item, err := h.service.Update{{.EntityName}}(c.Request.Context(), id, &req)
	if err != nil {
		switch {
		case errors.Is(err, database.ErrRecordNotFound):
			response.NotFound(c, "{{.HumanTitle}} not found")
		case errors.Is(err, ErrInvalid{{.EntityName}}), errors.Is(err, ErrEmptyUpdate):
			response.BadRequest(c, "Invalid {{.HumanLower}} data", nil)
		default:
			logger.Errorf("[{{.EntityName}}] Failed to update {{.HumanLower}}: %v", err)
			response.InternalError(c, "Failed to update {{.HumanLower}}", nil)
		}
		return
	}

	response.OK(c, "{{.HumanTitle}} updated successfully", item)
}

func (h *Handler) Delete{{.EntityName}}(c *gin.Context) {
	id, ok := parse{{.EntityName}}ID(c)
	if !ok {
		return
	}

	if err := h.service.Delete{{.EntityName}}(c.Request.Context(), id); err != nil {
		if errors.Is(err, database.ErrRecordNotFound) {
			response.NotFound(c, "{{.HumanTitle}} not found")
			return
		}
		logger.Errorf("[{{.EntityName}}] Failed to delete {{.HumanLower}}: %v", err)
		response.InternalError(c, "Failed to delete {{.HumanLower}}", nil)
		return
	}

	response.OK(c, "{{.HumanTitle}} deleted successfully", nil)
}

func parse{{.EntityName}}ID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize)
	if err != nil || id == 0 {
		response.BadRequest(c, "Invalid {{.HumanLower}} ID", nil)
		return 0, false
	}
	return uint(id), true
}

func parseQueryInt(c *gin.Context, key string, defaultValue int) (int, error) {
	value := c.Query(key)
	if value == "" {
		return defaultValue, nil
	}
	return strconv.Atoi(value)
}
`

const moduleTemplate = `package {{.PackageName}}

import (
	"github.com/gin-gonic/gin"
	"{{.GoModule}}/pkg/core"
	"{{.GoModule}}/pkg/database"
{{- if not .Public}}
	"{{.GoModule}}/pkg/middleware"
	"{{.GoModule}}/pkg/utils"
{{- end}}
)

type Module struct {
	handler      *Handler
{{- if not .Public}}
	tokenService *utils.TokenService
{{- end}}
}

func NewModule(app *core.App) *Module {
	repo := NewRepository(app.DBManager.Default())
	service := NewService(repo)

	return &Module{
		handler:      NewHandler(service),
{{- if not .Public}}
		tokenService: app.TokenService,
{{- end}}
	}
}

func (m *Module) Name() string {
	return "{{.EntityName}}Module"
}

func (m *Module) RegisterRoutes(rg *gin.RouterGroup) {
	routes := rg.Group("/{{.RouteSegment}}")
{{- if not .Public}}
	routes.Use(middleware.JWTAuth(m.tokenService))
{{- end}}
	{
		routes.GET("", m.handler.Get{{.PluralEntity}})
		routes.GET("/:id", m.handler.Get{{.EntityName}}ByID)
		routes.POST("", m.handler.Create{{.EntityName}})
		routes.PUT("/:id", m.handler.Update{{.EntityName}})
		routes.DELETE("/:id", m.handler.Delete{{.EntityName}})
	}
}

func (m *Module) AutoMigrate(app *core.App) error {
	return database.AutoMigrate(app.DBManager.Default(), &{{.EntityName}}{})
}

// Seed populates initial data for this module when explicitly invoked via migrate -seed.
func (m *Module) Seed(app *core.App) error {
	return nil
}
`
