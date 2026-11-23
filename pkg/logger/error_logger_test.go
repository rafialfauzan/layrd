package logger

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFileLoggerCreatesDirectoryStripsANSIAndAllowsConcurrentRead(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "storage", "logs", "error.log")

	fl, err := NewFileLogger(logPath, 5)
	if err != nil {
		t.Fatalf("NewFileLogger() error = %v", err)
	}
	defer fl.Close()

	if err := fl.WriteEntry("\x1b[31m[DB] connection refused\x1b[0m\nline 2"); err != nil {
		t.Fatalf("WriteEntry() error = %v", err)
	}

	// Verify another reader (such as Notepad on Windows) can read while the logger keeps the file open.
	raw, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("os.ReadFile() while logger open error = %v", err)
	}
	content := string(raw)
	if strings.Contains(content, "\x1b[") {
		t.Fatalf("expected ANSI escape codes to be stripped, got %q", content)
	}
	if !strings.Contains(content, "[ERROR] [DB] connection refused") || !strings.Contains(content, "line 2") {
		t.Fatalf("unexpected error.log content: %q", content)
	}
}

func TestFileLoggerRotatesWhenExceedingMaxBytes(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "error.log")

	fl, err := NewFileLogger(logPath, 1)
	if err != nil {
		t.Fatalf("NewFileLogger() error = %v", err)
	}
	defer fl.Close()

	fl.maxBytes = 80
	if err := fl.WriteEntry("first error entry that fills the initial small limit comfortably"); err != nil {
		t.Fatalf("first WriteEntry() error = %v", err)
	}
	if err := fl.WriteEntry("second error entry triggers rotation"); err != nil {
		t.Fatalf("second WriteEntry() error = %v", err)
	}

	backupData, err := os.ReadFile(logPath + ".1")
	if err != nil {
		t.Fatalf("expected rotated backup file %s.1: %v", logPath, err)
	}
	if !strings.Contains(string(backupData), "first error entry") {
		t.Fatalf("rotated backup missing first entry: %q", string(backupData))
	}

	activeData, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read active error.log: %v", err)
	}
	if !strings.Contains(string(activeData), "second error entry") {
		t.Fatalf("active error.log missing second entry: %q", string(activeData))
	}
}

func TestConsoleEchoRespectsDebugMode(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "error.log")
	if err := Init(logPath, 5); err != nil {
		t.Fatalf("Init() error = %v", err)
	}
	defer Close()

	origOut := log.Writer()
	defer func() {
		log.SetOutput(origOut)
		SetConsoleEcho(true)
	}()

	var consoleBuf bytes.Buffer
	log.SetOutput(&consoleBuf)

	SetConsoleEcho(false)
	Errorf("[User] runtime failure")
	if consoleBuf.Len() != 0 {
		t.Fatalf("expected no console output when console echo is disabled, got %q", consoleBuf.String())
	}

	FatalErrorf("[Fatal] startup failure")
	if !strings.Contains(consoleBuf.String(), "[Fatal] startup failure") {
		t.Fatalf("expected FatalErrorf to print to console, got %q", consoleBuf.String())
	}

	raw, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("os.ReadFile() error = %v", err)
	}
	content := string(raw)
	if !strings.Contains(content, "[User] runtime failure") || !strings.Contains(content, "[Fatal] startup failure") {
		t.Fatalf("expected both errors in error.log, got %q", content)
	}
}
