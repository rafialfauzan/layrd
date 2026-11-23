package bootstrap

import (
	"context"
	"fmt"

	"github.com/rafialfauzan/layrd/pkg/config"
	"github.com/rafialfauzan/layrd/pkg/core"
	"github.com/rafialfauzan/layrd/pkg/logger"
)

func Run() error {
	return RunContext(context.Background())
}

func RunContext(ctx context.Context) error {
	app, err := Initialize()
	if err != nil {
		return err
	}

	return app.RunContext(ctx)
}

func Initialize() (*core.App, error) {
	app, err := initializeApp()
	if err != nil {
		return nil, fmt.Errorf("initialize application: %w", err)
	}
	return app, nil
}

func initializeApp() (*core.App, error) {
	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, fmt.Errorf("load configuration: %w", err)
	}
	if err := logger.Init(cfg.ErrorLogPath, cfg.ErrorLogMaxSizeMB); err != nil {
		return nil, fmt.Errorf("initialize error logger: %w", err)
	}

	app := core.NewApp(cfg)
	initialized := false
	defer func() {
		if !initialized {
			app.DBManager.CloseAll()
		}
	}()

	if err := registerRoutes(app); err != nil {
		return nil, fmt.Errorf("register routes: %w", err)
	}

	if err := app.InitDatabases(); err != nil {
		return nil, fmt.Errorf("initialize databases: %w", err)
	}

	if err := setupStorage(app); err != nil {
		return nil, err
	}

	if err := registerDependencies(app); err != nil {
		return nil, fmt.Errorf("register dependencies: %w", err)
	}

	initialized = true
	return app, nil
}

type MigrateOptions struct {
	Seed     bool
	SeedOnly bool
}

func Migrate() error {
	return MigrateWithOptions(MigrateOptions{})
}

func MigrateWithOptions(opts MigrateOptions) error {
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}
	if err := logger.Init(cfg.ErrorLogPath, cfg.ErrorLogMaxSizeMB); err != nil {
		return fmt.Errorf("initialize error logger: %w", err)
	}

	app := core.NewApp(cfg)
	if err := app.InitDatabases(); err != nil {
		app.DBManager.CloseAll()
		return fmt.Errorf("initialize databases: %w", err)
	}
	defer app.DBManager.CloseAll()

	if err := registerDependencies(app); err != nil {
		return fmt.Errorf("register dependencies: %w", err)
	}
	if !opts.SeedOnly {
		if err := app.MigrateModules(); err != nil {
			return fmt.Errorf("run migrations: %w", err)
		}
	}
	if opts.Seed || opts.SeedOnly {
		if err := app.SeedModules(); err != nil {
			return fmt.Errorf("run seeders: %w", err)
		}
	}

	return nil
}
