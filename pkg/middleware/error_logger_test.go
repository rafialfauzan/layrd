package middleware

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/rafialfauzan/layrd/pkg/logger"
	"github.com/rafialfauzan/layrd/pkg/response"
)

func TestErrorLoggerRecordsAll4xxAnd5xxAndSkips2xx(t *testing.T) {
	gin.SetMode(gin.TestMode)

	logPath := filepath.Join(t.TempDir(), "storage", "logs", "error.log")
	if err := logger.Init(logPath, 5); err != nil {
		t.Fatalf("logger.Init() error = %v", err)
	}
	defer logger.Close()

	router := gin.New()
	router.Use(RequestID())
	router.Use(ErrorLogger())
	router.Use(Recovery(false))

	router.GET("/ok", func(c *gin.Context) {
		response.OK(c, "ok", nil)
	})
	router.GET("/bad", func(c *gin.Context) {
		response.BadRequest(c, "Invalid query", nil)
	})
	router.GET("/boom", func(c *gin.Context) {
		panic("unexpected failure")
	})

	for _, path := range []string{"/ok", "/bad?x=1", "/boom"} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	}

	raw, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("os.ReadFile(%q) error = %v", logPath, err)
	}
	content := string(raw)

	if strings.Contains(content, "path=/ok") {
		t.Fatalf("expected 200 OK request not to be logged in error.log, got %q", content)
	}
	if !strings.Contains(content, "status=400") || !strings.Contains(content, `message="Invalid query"`) {
		t.Fatalf("expected 400 BadRequest to be logged in error.log, got %q", content)
	}
	if !strings.Contains(content, "[Panic Recovered]") || !strings.Contains(content, "status=500") {
		t.Fatalf("expected panic and 500 InternalError to be logged in error.log, got %q", content)
	}
}
