package main

import (
	"context"
	_ "embed"
	"flag"
	"log"
	"os"

	"github.com/rafialfauzan/layrd/internal/bootstrap"
	"github.com/rafialfauzan/layrd/internal/desktop"
	"github.com/rafialfauzan/layrd/pkg/core"
	"github.com/rafialfauzan/layrd/pkg/logger"
)

//go:embed icon.ico
var appIconICO []byte

func main() {
	noTray := flag.Bool("no-tray", false, "run server in headless terminal mode without desktop console/system tray")
	flag.Parse()

	if err := logger.Init(os.Getenv("ERROR_LOG_PATH"), logger.DefaultErrorLogMaxSizeMB); err != nil {
		log.Printf("[Logger] Warning: failed to initialize error.log: %v\n", err)
	}
	defer logger.Close()

	err := desktop.Run(desktop.Options{
		DefaultTitle: "Layrd Server",
		IconICO:      appIconICO,
		Headless:     *noTray,
		InitApp:      bootstrap.Initialize,
		RunApp: func(ctx context.Context, app *core.App) error {
			return app.RunContext(ctx)
		},
	})
	if err != nil {
		logger.FatalErrorf("Application terminated with error: %v", err)
		os.Exit(1)
	}
}
