package desktop

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/rafialfauzan/layrd/pkg/config"
	"github.com/rafialfauzan/layrd/pkg/core"
)

// Options configures how the server runs in desktop (Windows tray/console) or headless mode.
type Options struct {
	DefaultTitle string
	IconICO      []byte
	Headless     bool
	InitApp      func() (*core.App, error)
	RunApp       func(ctx context.Context, app *core.App) error
}

var ansiEscapePattern = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`)

// BrowserURL returns the local URL opened when the user clicks "Buka di Browser".
func BrowserURL(cfg *config.Config) string {
	port := "8080"
	spaEnabled := false
	if cfg != nil {
		if trimmed := strings.TrimSpace(cfg.AppPort); trimmed != "" {
			port = trimmed
		}
		spaEnabled = cfg.SPAEnabled
	}
	if spaEnabled {
		return fmt.Sprintf("http://localhost:%s", port)
	}
	return fmt.Sprintf("http://localhost:%s/health", port)
}

// WindowTitle returns the display title used by the desktop console window and tray tooltip.
func WindowTitle(cfg *config.Config, fallback string) string {
	title := strings.TrimSpace(fallback)
	if title == "" {
		title = "Layrd Server"
	}
	if cfg == nil {
		return title
	}
	if name := strings.TrimSpace(cfg.AppName); name != "" {
		title = name
	}
	if port := strings.TrimSpace(cfg.AppPort); port != "" {
		return fmt.Sprintf("%s (:%s)", title, port)
	}
	return title
}

func stripANSI(s string) string {
	return ansiEscapePattern.ReplaceAllString(s, "")
}

func normalizeCRLF(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return strings.ReplaceAll(s, "\n", "\r\n")
}

func runHeadless(opts Options) error {
	if opts.InitApp == nil || opts.RunApp == nil {
		return fmt.Errorf("desktop runner requires InitApp and RunApp callbacks")
	}
	app, err := opts.InitApp()
	if err != nil {
		return err
	}
	return opts.RunApp(context.Background(), app)
}
