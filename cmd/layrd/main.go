package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		printUsage(stderr)
		return fmt.Errorf("missing command")
	}

	switch args[0] {
	case "make:module":
		return runMakeModule(args[1:], stdout, stderr)
	case "help", "-h", "--help":
		printUsage(stdout)
		return nil
	default:
		printUsage(stderr)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func runMakeModule(args []string, stdout, stderr io.Writer) error {
	var opts generateOptions
	var positional []string

	for _, arg := range args {
		switch arg {
		case "-h", "--help":
			printMakeModuleUsage(stdout)
			return nil
		case "--public", "-public":
			opts.Public = true
		default:
			if strings.HasPrefix(arg, "-") {
				printMakeModuleUsage(stderr)
				return fmt.Errorf("unknown flag %q", arg)
			}
			positional = append(positional, arg)
		}
	}

	if len(positional) == 0 {
		printMakeModuleUsage(stderr)
		return fmt.Errorf("module name is required")
	}
	if len(positional) > 1 {
		printMakeModuleUsage(stderr)
		return fmt.Errorf("expected a single module name, got %d arguments", len(positional))
	}

	opts.Name = positional[0]

	result, err := generateModule(opts)
	if err != nil {
		return err
	}

	fmt.Fprintf(stdout, "Module %s created successfully!\n\n", result.Names.EntityName)
	fmt.Fprintln(stdout, "Created files:")
	for _, f := range result.CreatedFiles {
		fmt.Fprintf(stdout, "  + %s\n", f)
	}

	if result.WiredDeps {
		fmt.Fprintf(stdout, "\nUpdated:\n  ~ %s (registered %s.NewModule(app))\n", result.DepsRelPath, result.Names.PackageName)
	} else {
		fmt.Fprintf(stdout, "\nBootstrap:\n  = %s (%s.NewModule(app) already registered)\n", result.DepsRelPath, result.Names.PackageName)
	}

	authLabel := "JWT protected"
	if result.Public {
		authLabel = "public (no JWT middleware)"
	}

	fmt.Fprintf(stdout, "\nEndpoints (%s):\n", authLabel)
	fmt.Fprintf(stdout, "  GET    /api/v1/%s\n", result.Names.RouteSegment)
	fmt.Fprintf(stdout, "  GET    /api/v1/%s/:id\n", result.Names.RouteSegment)
	fmt.Fprintf(stdout, "  POST   /api/v1/%s\n", result.Names.RouteSegment)
	fmt.Fprintf(stdout, "  PUT    /api/v1/%s/:id\n", result.Names.RouteSegment)
	fmt.Fprintf(stdout, "  DELETE /api/v1/%s/:id\n", result.Names.RouteSegment)
	fmt.Fprintln(stdout, "\nNext steps:")
	fmt.Fprintf(stdout, "  1. Customize fields in internal/modules/%s/model.go\n", result.Names.PackageName)
	fmt.Fprintln(stdout, "  2. Run `go run ./cmd/migrate` to migrate the new table")

	return nil
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "Layrd CLI - Module scaffolding tool")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  go run ./cmd/layrd <command> [arguments]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Commands:")
	fmt.Fprintln(w, "  make:module <name> [--public]   Generate a new module and wire it into internal/bootstrap/dependencies.go")
	fmt.Fprintln(w, "  help                            Show this help message")
}

func printMakeModuleUsage(w io.Writer) {
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  go run ./cmd/layrd make:module <name> [--public]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Flags:")
	fmt.Fprintln(w, "  --public    Register module routes without JWT authentication middleware")
}
