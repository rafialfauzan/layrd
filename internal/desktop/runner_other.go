//go:build !windows

package desktop

// Run starts the application directly in terminal/daemon mode on non-Windows platforms.
func Run(opts Options) error {
	return runHeadless(opts)
}
