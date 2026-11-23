package bootstrap

import (
	"github.com/rafialfauzan/layrd/internal/modules/user"
	"github.com/rafialfauzan/layrd/pkg/core"
)

func registerDependencies(app *core.App) error {
	// Registration order also controls migration and seeding order:
	// users and products must be migrated before sales due to foreign key references.
	return app.RegisterModule(
		user.NewModule(app),
	)
}
