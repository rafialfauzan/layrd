package core

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rafialfauzan/layrd/pkg/config"
)

type migrationTestModule struct {
	migrated bool
	seeded   bool
}

func (*migrationTestModule) Name() string                    { return "migration-test" }
func (*migrationTestModule) RegisterRoutes(*gin.RouterGroup) {}
func (m *migrationTestModule) AutoMigrate(*App) error {
	m.migrated = true
	return nil
}
func (m *migrationTestModule) Seed(*App) error {
	m.seeded = true
	return nil
}

func TestModuleMigrationsAreExplicit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	app := NewApp(&config.Config{GinMode: gin.TestMode, APIPrefix: "/api"})
	module := &migrationTestModule{}

	if err := app.RegisterModule(module); err != nil {
		t.Fatalf("RegisterModule() error = %v", err)
	}
	if module.migrated {
		t.Fatal("module migrated during registration")
	}
	if module.seeded {
		t.Fatal("module seeded during registration")
	}
	if err := app.MigrateModules(); err != nil {
		t.Fatalf("MigrateModules() error = %v", err)
	}
	if !module.migrated {
		t.Fatal("MigrateModules() did not invoke the module migrator")
	}
	if module.seeded {
		t.Fatal("MigrateModules() unexpectedly invoked the module seeder")
	}
	if err := app.SeedModules(); err != nil {
		t.Fatalf("SeedModules() error = %v", err)
	}
	if !module.seeded {
		t.Fatal("SeedModules() did not invoke the module seeder")
	}
}

type failingInitializerModule struct {
	err error
}

func (*failingInitializerModule) Name() string                    { return "failing-initializer" }
func (*failingInitializerModule) RegisterRoutes(*gin.RouterGroup) {}
func (m *failingInitializerModule) Init(*App) error               { return m.err }

func TestRegisterModuleReturnsInitializerError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	app := NewApp(&config.Config{GinMode: gin.TestMode, APIPrefix: "/api"})
	wantErr := errors.New("initialization failed")

	err := app.RegisterModule(&failingInitializerModule{err: wantErr})
	if !errors.Is(err, wantErr) {
		t.Fatalf("RegisterModule() error = %v, want %v", err, wantErr)
	}
}

func TestInitDatabasesSkipsOptionalDatabaseOnFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	app := NewApp(&config.Config{
		GinMode: gin.TestMode,
		Databases: map[string]config.DatabaseConfig{
			"optional_fail": {
				Name:     "optional_fail",
				Driver:   "unsupported_driver",
				Optional: true,
			},
		},
	})

	err := app.InitDatabases()
	if err != nil {
		t.Fatalf("InitDatabases() should not fail when an optional database fails to connect, got: %v", err)
	}
	if app.DBManager.Has("optional_fail") {
		t.Fatal("DBManager should not register optional_fail when connection fails")
	}
}

func TestPureAPIReturnsJSON404(t *testing.T) {
	gin.SetMode(gin.TestMode)
	app := NewApp(&config.Config{
		GinMode:    gin.TestMode,
		APIPrefix:  "/api/v1",
		SPAEnabled: false,
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/unknown-page", nil)
	app.Router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), `"code":404`) {
		t.Fatalf("expected JSON 404 response, got %s", w.Body.String())
	}
}

func TestSPAFallbackToIndexHTML(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Create a temporary mock dist directory
	tempDir, err := os.MkdirTemp("", "spa-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	indexContent := "<html><body>Vue App Mock</body></html>"
	if err := os.WriteFile(filepath.Join(tempDir, "index.html"), []byte(indexContent), 0644); err != nil {
		t.Fatalf("failed to write index.html: %v", err)
	}

	app := NewApp(&config.Config{
		GinMode:     gin.TestMode,
		APIPrefix:   "/api/v1",
		StorageURL:  "/storage",
		SPAEnabled:  true,
	})
	app.SetupSPA(tempDir)

	// Web page route should fallback to index.html
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/dashboard/users", nil)
	app.Router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for SPA fallback, got %d", w.Code)
	}
	if w.Body.String() != indexContent {
		t.Fatalf("expected index.html body, got %s", w.Body.String())
	}

	// API route should NOT fallback to index.html
	wAPI := httptest.NewRecorder()
	reqAPI, _ := http.NewRequest(http.MethodGet, "/api/v1/non-existent", nil)
	app.Router.ServeHTTP(wAPI, reqAPI)

	if wAPI.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown API route, got %d", wAPI.Code)
	}
	if strings.Contains(wAPI.Body.String(), "Vue App Mock") {
		t.Fatal("API route unexpectedly fell back to index.html")
	}
}

func TestEmbeddedSPAServesAssetsAndFallsBackWithoutServingAPIRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	app := NewApp(&config.Config{
		GinMode:    gin.TestMode,
		APIPrefix:  "/api/v1",
		StorageURL: "/storage",
	})
	dist := fstest.MapFS{
		"index.html":       {Data: []byte("<html>embedded app</html>")},
		"assets/app.js":    {Data: []byte("console.log('embedded')")},
		"favicon.ico":      {Data: []byte("icon")},
	}
	if err := app.SetupSPAFS(dist); err != nil {
		t.Fatalf("SetupSPAFS() error = %v", err)
	}

	tests := []struct {
		path       string
		wantStatus int
		wantBody   string
	}{
		{path: "/", wantStatus: http.StatusOK, wantBody: "<html>embedded app</html>"},
		{path: "/sales", wantStatus: http.StatusOK, wantBody: "<html>embedded app</html>"},
		{path: "/assets/app.js", wantStatus: http.StatusOK, wantBody: "console.log('embedded')"},
		{path: "/favicon.ico", wantStatus: http.StatusOK, wantBody: "icon"},
		{path: "/api/v1/missing", wantStatus: http.StatusNotFound, wantBody: `"code":404`},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			app.Router.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d; body: %s", w.Code, tt.wantStatus, w.Body.String())
			}
			if !strings.Contains(w.Body.String(), tt.wantBody) {
				t.Fatalf("body = %q, want it to contain %q", w.Body.String(), tt.wantBody)
			}
		})
	}
}

func TestWebSocketCanBeDisabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	app := NewApp(&config.Config{
		GinMode:   gin.TestMode,
		WSEnabled: false,
		WSPath:    "/ws",
	})
	app.SetupWebSocketRoute("/ws")

	if app.WSHub != nil {
		t.Fatal("WSHub should be nil when WSEnabled is false")
	}

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/ws", nil)
	app.Router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for disabled /ws route, got %d", w.Code)
	}
}

func TestRunContextGracefulShutdown(t *testing.T) {
	gin.SetMode(gin.TestMode)
	app := NewApp(&config.Config{
		AppName:   "TestApp",
		AppEnv:    "test",
		AppPort:   "0",
		GinMode:   gin.TestMode,
		APIPrefix: "/api/v1",
	})

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	if err := app.RunContext(ctx); err != nil {
		t.Fatalf("RunContext() error = %v", err)
	}
}

func TestHTTPLoggingOnlyEnabledInDebugMode(t *testing.T) {
	origWriter := gin.DefaultWriter
	origMode := gin.Mode()
	defer func() {
		gin.DefaultWriter = origWriter
		gin.SetMode(origMode)
	}()

	t.Run("release mode omits HTTP access logs", func(t *testing.T) {
		var buf bytes.Buffer
		gin.DefaultWriter = &buf

		app := NewApp(&config.Config{GinMode: gin.ReleaseMode, APIPrefix: "/api/v1"})
		w := httptest.NewRecorder()
		app.Router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))

		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
		}
		if buf.Len() != 0 {
			t.Fatalf("expected no HTTP logs in release mode, got %q", buf.String())
		}
	})

	t.Run("debug mode logs HTTP requests", func(t *testing.T) {
		var buf bytes.Buffer
		gin.DefaultWriter = &buf

		app := NewApp(&config.Config{GinMode: gin.DebugMode, APIPrefix: "/api/v1"})
		w := httptest.NewRecorder()
		app.Router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))

		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
		}
		if !strings.Contains(buf.String(), "/health") {
			t.Fatalf("expected HTTP log containing /health in debug mode, got %q", buf.String())
		}
	})
}
