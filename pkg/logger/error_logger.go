package logger

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

const (
	DefaultErrorLogPath      = "./storage/logs/error.log"
	DefaultErrorLogMaxSizeMB = 5
)

var (
	ansiPattern = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]`)

	globalMu          sync.RWMutex
	globalLogger      *FileLogger
	globalConsoleEcho = true
)

// FileLogger appends formatted error entries to a plain-text log file with optional size-based rotation.
// On Windows, Go opens the file with shared read/write access so Notepad can open it while the server runs.
type FileLogger struct {
	mu          sync.Mutex
	path        string
	maxBytes    int64
	currentSize int64
	file        *os.File
	lineEnding  string
}

// NewFileLogger opens (or creates) the log file and its parent directory.
func NewFileLogger(path string, maxSizeMB int) (*FileLogger, error) {
	cleanedPath := strings.TrimSpace(path)
	if cleanedPath == "" {
		cleanedPath = DefaultErrorLogPath
	}
	cleanedPath = filepath.Clean(cleanedPath)

	dir := filepath.Dir(cleanedPath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create error log directory %q: %w", dir, err)
		}
	}

	f, err := os.OpenFile(cleanedPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open error log file %q: %w", cleanedPath, err)
	}

	var size int64
	if info, statErr := f.Stat(); statErr == nil {
		size = info.Size()
	}

	var maxBytes int64
	if maxSizeMB > 0 {
		maxBytes = int64(maxSizeMB) * 1024 * 1024
	}

	lineEnding := "\n"
	if runtime.GOOS == "windows" {
		lineEnding = "\r\n"
	}

	return &FileLogger{
		path:        cleanedPath,
		maxBytes:    maxBytes,
		currentSize: size,
		file:        f,
		lineEnding:  lineEnding,
	}, nil
}

// Path returns the cleaned file path managed by this logger.
func (l *FileLogger) Path() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.path
}

// WriteEntry writes a timestamped, ANSI-free error entry to the file.
func (l *FileLogger) WriteEntry(msg string) error {
	if l == nil {
		return nil
	}

	entry := formatEntry(time.Now(), msg, l.lineEnding)

	l.mu.Lock()
	defer l.mu.Unlock()

	if l.file == nil {
		return nil
	}

	if l.maxBytes > 0 && l.currentSize > 0 && l.currentSize+int64(len(entry)) > l.maxBytes {
		l.rotateLocked()
	}

	n, err := l.file.WriteString(entry)
	l.currentSize += int64(n)
	return err
}

func (l *FileLogger) rotateLocked() {
	if l.file != nil {
		_ = l.file.Close()
		l.file = nil
	}

	backupPath := l.path + ".1"
	_ = os.Remove(backupPath)
	if err := os.Rename(l.path, backupPath); err == nil {
		l.currentSize = 0
	}

	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	l.file = f
	if info, statErr := f.Stat(); statErr == nil {
		l.currentSize = info.Size()
	}
}

// Close closes the underlying log file handle.
func (l *FileLogger) Close() error {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.file == nil {
		return nil
	}
	err := l.file.Close()
	l.file = nil
	return err
}

// Init configures the global error file logger. Calling Init again with the same path and size is a no-op.
func Init(path string, maxSizeMB int) error {
	cleanedPath := strings.TrimSpace(path)
	if cleanedPath == "" {
		cleanedPath = DefaultErrorLogPath
	}
	cleanedPath = filepath.Clean(cleanedPath)

	var maxBytes int64
	if maxSizeMB > 0 {
		maxBytes = int64(maxSizeMB) * 1024 * 1024
	}

	globalMu.Lock()
	defer globalMu.Unlock()

	if globalLogger != nil && globalLogger.path == cleanedPath && globalLogger.maxBytes == maxBytes {
		return nil
	}

	fl, err := NewFileLogger(cleanedPath, maxSizeMB)
	if err != nil {
		return err
	}

	old := globalLogger
	globalLogger = fl
	if old != nil {
		_ = old.Close()
	}
	return nil
}

// Close closes the global error file logger if initialized.
func Close() error {
	globalMu.Lock()
	old := globalLogger
	globalLogger = nil
	globalMu.Unlock()

	if old != nil {
		return old.Close()
	}
	return nil
}

// SetConsoleEcho controls whether Errorf/Errorln also print to the standard console logger.
// Set this to true in debug mode and false in release mode to keep the console window clean.
func SetConsoleEcho(enabled bool) {
	globalMu.Lock()
	globalConsoleEcho = enabled
	globalMu.Unlock()
}

// WriteErrorFile appends an error entry to error.log without writing to standard output.
func WriteErrorFile(format string, args ...any) {
	globalMu.RLock()
	fl := globalLogger
	globalMu.RUnlock()

	if fl == nil {
		return
	}
	_ = fl.WriteEntry(fmt.Sprintf(format, args...))
}

// Errorf writes an error message to error.log, and also prints to the console when console echo is enabled.
func Errorf(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	globalMu.RLock()
	echo := globalConsoleEcho
	globalMu.RUnlock()
	if echo {
		log.Println(msg)
	}
	WriteErrorFile("%s", msg)
}

// FatalErrorf always writes an error message to both the console and error.log regardless of console echo mode.
func FatalErrorf(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	log.Println(msg)
	WriteErrorFile("%s", msg)
}

// Errorln writes an error line to both the standard logger (console) and error.log.
func Errorln(msg string) {
	Errorf("%s", msg)
}

func formatEntry(ts time.Time, msg, lineEnding string) string {
	cleaned := ansiPattern.ReplaceAllString(msg, "")
	cleaned = strings.ReplaceAll(cleaned, "\r\n", "\n")
	cleaned = strings.ReplaceAll(cleaned, "\r", "\n")
	cleaned = strings.TrimRight(cleaned, "\n")
	if lineEnding != "\n" {
		cleaned = strings.ReplaceAll(cleaned, "\n", lineEnding)
	}
	return fmt.Sprintf("%s [ERROR] %s%s", ts.Format("2006/01/02 15:04:05"), cleaned, lineEnding)
}
