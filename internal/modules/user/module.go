package user

import (
	"errors"
	"fmt"
	"log"
	"net/mail"
	"strings"

	"github.com/rafialfauzan/layrd/pkg/config"
	"github.com/rafialfauzan/layrd/pkg/core"
	"github.com/rafialfauzan/layrd/pkg/database"
	"github.com/rafialfauzan/layrd/pkg/middleware"
	"github.com/rafialfauzan/layrd/pkg/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const (
	defaultSeedAdminUsername = "admin"
	defaultSeedAdminEmail    = "admin@layrd.local"
	defaultSeedAdminPassword = "admin12345"
)

type Module struct {
	handler      *Handler
	repo         Repository
	tokenService *utils.TokenService
}

func NewModule(app *core.App) *Module {
	db := app.DBManager.Default()
	repo := NewRepository(db)
	service := NewService(repo)
	handler := NewHandler(service, app.Config, app.TokenService)

	return &Module{
		handler:      handler,
		repo:         repo,
		tokenService: app.TokenService,
	}
}

func (m *Module) Name() string {
	return "UserModule"
}

func (m *Module) RegisterRoutes(rg *gin.RouterGroup) {
	rg.POST("/auth/login", m.handler.Login)

	users := rg.Group("/users")
	users.Use(middleware.JWTAuth(m.tokenService))
	{
		users.GET("", m.handler.GetUsers)
		users.GET("/:id", m.handler.GetUserByID)
		users.POST("", m.handler.CreateUser)
		users.PUT("/:id", m.handler.UpdateUser)
		users.DELETE("/:id", m.handler.DeleteUser)
		users.POST("/:id/avatar", m.handler.UploadAvatar)
	}
}

// AutoMigrate migrates the user schema when explicitly invoked by the migration command.
func (m *Module) AutoMigrate(app *core.App) error {
	return database.AutoMigrate(app.DBManager.Default(), &User{})
}

// Seed creates an idempotent initial admin account when explicitly invoked.
func (m *Module) Seed(app *core.App) error {
	username, email, password, err := resolveSeedAdmin(app.Config)
	if err != nil {
		return err
	}

	db := app.DBManager.Default()

	var existing User
	err = db.Unscoped().
		Where("username = ? OR email = ?", username, email).
		First(&existing).Error
	switch {
	case err == nil:
		log.Printf("[Seed] Initial admin user already exists (username=%s, email=%s), skipping\n", existing.Username, existing.Email)
		return nil
	case !errors.Is(err, gorm.ErrRecordNotFound):
		return fmt.Errorf("check existing seed admin user: %w", err)
	}

	hashedPassword, err := utils.HashPassword(password)
	if err != nil {
		return fmt.Errorf("hash seed admin password: %w", err)
	}

	admin := &User{
		Username: username,
		Email:    email,
		Password: hashedPassword,
		Role:     "admin",
		IsActive: true,
	}
	if err := db.Create(admin).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			log.Printf("[Seed] Initial admin user already exists (username=%s, email=%s), skipping\n", username, email)
			return nil
		}
		return fmt.Errorf("create seed admin user: %w", err)
	}

	log.Printf("[Seed] Created initial admin user (username=%s, email=%s, role=%s)\n", admin.Username, admin.Email, admin.Role)
	return nil
}

func resolveSeedAdmin(cfg *config.Config) (username, email, password string, err error) {
	if cfg == nil {
		return "", "", "", fmt.Errorf("application configuration is nil")
	}

	username = strings.TrimSpace(cfg.Seed.AdminUsername)
	if username == "" {
		username = defaultSeedAdminUsername
	}
	if len(username) < 3 || len(username) > 100 {
		return "", "", "", fmt.Errorf("SEED_ADMIN_USERNAME must be between 3 and 100 characters")
	}

	email = strings.TrimSpace(cfg.Seed.AdminEmail)
	if email == "" {
		email = defaultSeedAdminEmail
	}
	if len(email) > 150 {
		return "", "", "", fmt.Errorf("SEED_ADMIN_EMAIL must be at most 150 characters")
	}
	parsedEmail, parseErr := mail.ParseAddress(email)
	if parseErr != nil || parsedEmail.Address != email {
		return "", "", "", fmt.Errorf("SEED_ADMIN_EMAIL must be a valid email address")
	}

	password = cfg.Seed.AdminPassword
	if strings.EqualFold(cfg.AppEnv, "production") {
		if password == "" || password == defaultSeedAdminPassword {
			return "", "", "", fmt.Errorf("SEED_ADMIN_PASSWORD must be explicitly configured in production")
		}
	} else if password == "" {
		password = defaultSeedAdminPassword
	}

	if len(password) < 8 || len(password) > 72 {
		return "", "", "", fmt.Errorf("SEED_ADMIN_PASSWORD must be between 8 and 72 bytes")
	}

	return username, email, password, nil
}
