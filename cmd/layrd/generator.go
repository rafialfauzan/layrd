package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"text/template"
)

type generateOptions struct {
	Name   string
	Public bool
}

type generatedFile struct {
	RelPath string
	AbsPath string
	Content []byte
}

type generateResult struct {
	Names        moduleNames
	Public       bool
	CreatedFiles []string
	WiredDeps    bool
	DepsRelPath  string
}

func generateModule(opts generateOptions) (*generateResult, error) {
	names, err := deriveModuleNames(opts.Name)
	if err != nil {
		return nil, err
	}

	cwd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("get working directory: %w", err)
	}

	projectRoot, err := findProjectRoot(cwd)
	if err != nil {
		return nil, err
	}

	goModule, err := readGoModulePath(filepath.Join(projectRoot, "go.mod"))
	if err != nil {
		return nil, err
	}

	depsRelPath := filepath.ToSlash(filepath.Join("internal", "bootstrap", "dependencies.go"))
	depsAbsPath := filepath.Join(projectRoot, "internal", "bootstrap", "dependencies.go")
	if _, err := os.Stat(depsAbsPath); err != nil {
		return nil, fmt.Errorf("bootstrap dependencies file not found at %s: %w", depsRelPath, err)
	}

	moduleRelDir := filepath.ToSlash(filepath.Join("internal", "modules", names.PackageName))
	moduleAbsDir := filepath.Join(projectRoot, "internal", "modules", names.PackageName)
	if _, err := os.Stat(moduleAbsDir); err == nil {
		return nil, fmt.Errorf("module directory %s already exists", moduleRelDir)
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("check module directory %s: %w", moduleRelDir, err)
	}

	data := templateData{
		moduleNames: names,
		GoModule:    goModule,
		Public:      opts.Public,
	}

	files, err := renderModuleFiles(moduleAbsDir, moduleRelDir, data)
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(moduleAbsDir, 0o755); err != nil {
		return nil, fmt.Errorf("create module directory %s: %w", moduleRelDir, err)
	}

	committed := false
	defer func() {
		if !committed {
			_ = os.RemoveAll(moduleAbsDir)
		}
	}()

	created := make([]string, 0, len(files))
	for _, f := range files {
		if err := os.WriteFile(f.AbsPath, f.Content, 0o644); err != nil {
			return nil, fmt.Errorf("write %s: %w", f.RelPath, err)
		}
		created = append(created, f.RelPath)
	}

	wired, err := wireModuleDependency(depsAbsPath, goModule, names.PackageName)
	if err != nil {
		return nil, fmt.Errorf("wire module into %s: %w", depsRelPath, err)
	}

	committed = true
	return &generateResult{
		Names:        names,
		Public:       opts.Public,
		CreatedFiles: created,
		WiredDeps:    wired,
		DepsRelPath:  depsRelPath,
	}, nil
}

func renderModuleFiles(moduleAbsDir, moduleRelDir string, data templateData) ([]generatedFile, error) {
	funcs := template.FuncMap{
		"bt": func() string { return "`" },
	}

	files := make([]generatedFile, 0, len(moduleTemplates))
	for _, spec := range moduleTemplates {
		tmpl, err := template.New(spec.Filename).Funcs(funcs).Parse(spec.Template)
		if err != nil {
			return nil, fmt.Errorf("parse template %s: %w", spec.Filename, err)
		}

		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, data); err != nil {
			return nil, fmt.Errorf("render template %s: %w", spec.Filename, err)
		}

		formatted, err := format.Source(buf.Bytes())
		if err != nil {
			return nil, fmt.Errorf("format generated %s: %w", spec.Filename, err)
		}

		files = append(files, generatedFile{
			RelPath: moduleRelDir + "/" + spec.Filename,
			AbsPath: filepath.Join(moduleAbsDir, spec.Filename),
			Content: formatted,
		})
	}

	return files, nil
}

func findProjectRoot(startDir string) (string, error) {
	dir := startDir
	for {
		goModPath := filepath.Join(dir, "go.mod")
		if info, err := os.Stat(goModPath); err == nil && !info.IsDir() {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("could not locate go.mod from %s", startDir)
		}
		dir = parent
	}
}

func readGoModulePath(goModPath string) (string, error) {
	f, err := os.Open(goModPath)
	if err != nil {
		return "", fmt.Errorf("open %s: %w", goModPath, err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		if idx := strings.Index(line, "//"); idx >= 0 {
			line = strings.TrimSpace(line[:idx])
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == "module" {
			modPath := fields[1]
			if unquoted, err := strconv.Unquote(modPath); err == nil {
				modPath = unquoted
			}
			if modPath == "" {
				return "", fmt.Errorf("empty module path in %s", goModPath)
			}
			return modPath, nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("read %s: %w", goModPath, err)
	}

	return "", fmt.Errorf("module directive not found in %s", goModPath)
}
