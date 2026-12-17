package main

import (
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path"
	"sort"
	"strconv"
	"strings"
)

type textEdit struct {
	start int
	end   int
	text  string
}

func wireModuleDependency(depsPath, goModule, pkgName string) (bool, error) {
	info, err := os.Stat(depsPath)
	if err != nil {
		return false, fmt.Errorf("stat %s: %w", depsPath, err)
	}

	src, err := os.ReadFile(depsPath)
	if err != nil {
		return false, fmt.Errorf("read %s: %w", depsPath, err)
	}

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, depsPath, src, parser.ParseComments)
	if err != nil {
		return false, fmt.Errorf("parse %s: %w", depsPath, err)
	}

	importPath := goModule + "/internal/modules/" + pkgName
	pkgIdent := pkgName
	alreadyImported := false

	for _, spec := range file.Imports {
		unquoted, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		if unquoted == importPath {
			alreadyImported = true
			if spec.Name != nil {
				if spec.Name.Name == "_" || spec.Name.Name == "." {
					return false, fmt.Errorf("import %q uses unsupported alias %q in %s", importPath, spec.Name.Name, depsPath)
				}
				pkgIdent = spec.Name.Name
			}
			continue
		}

		existingIdent := path.Base(unquoted)
		if spec.Name != nil {
			existingIdent = spec.Name.Name
		}
		if existingIdent == pkgName {
			return false, fmt.Errorf("package identifier %q is already used by import %q in %s", pkgName, unquoted, depsPath)
		}
	}

	appParamName, regCall, err := findRegisterModuleCall(file)
	if err != nil {
		return false, fmt.Errorf("%s: %w", depsPath, err)
	}

	alreadyRegistered := hasModuleRegistration(regCall, pkgIdent)
	if alreadyImported && alreadyRegistered {
		return false, nil
	}

	var edits []textEdit

	if !alreadyImported {
		importEdits := buildImportEdits(fset, file, src, goModule, importPath)
		edits = append(edits, importEdits...)
	}

	if !alreadyRegistered {
		callEdits := buildRegisterCallEdits(fset, src, regCall, pkgIdent, appParamName)
		edits = append(edits, callEdits...)
	}

	updated, err := applyEdits(src, edits)
	if err != nil {
		return false, fmt.Errorf("apply edits to %s: %w", depsPath, err)
	}

	formatted, err := format.Source(updated)
	if err != nil {
		return false, fmt.Errorf("format updated %s: %w", depsPath, err)
	}

	if _, err := parser.ParseFile(token.NewFileSet(), depsPath, formatted, parser.ParseComments); err != nil {
		return false, fmt.Errorf("validate updated %s: %w", depsPath, err)
	}

	if err := os.WriteFile(depsPath, formatted, info.Mode().Perm()); err != nil {
		return false, fmt.Errorf("write %s: %w", depsPath, err)
	}

	return true, nil
}

func findRegisterModuleCall(file *ast.File) (string, *ast.CallExpr, error) {
	var targetFunc *ast.FuncDecl
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if ok && fn.Recv == nil && fn.Name.Name == "registerDependencies" {
			targetFunc = fn
			break
		}
	}
	if targetFunc == nil || targetFunc.Body == nil {
		return "", nil, fmt.Errorf("function registerDependencies not found")
	}

	appParamName := "app"
	if targetFunc.Type.Params != nil && len(targetFunc.Type.Params.List) > 0 && len(targetFunc.Type.Params.List[0].Names) > 0 {
		appParamName = targetFunc.Type.Params.List[0].Names[0].Name
	}

	var regCall *ast.CallExpr
	ast.Inspect(targetFunc.Body, func(n ast.Node) bool {
		if regCall != nil {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "RegisterModule" {
			return true
		}
		if ident, ok := sel.X.(*ast.Ident); ok && ident.Name == appParamName {
			regCall = call
			return false
		}
		return true
	})

	if regCall == nil {
		return "", nil, fmt.Errorf("call %s.RegisterModule(...) not found inside registerDependencies", appParamName)
	}

	return appParamName, regCall, nil
}

func hasModuleRegistration(call *ast.CallExpr, pkgIdent string) bool {
	for _, arg := range call.Args {
		argCall, ok := arg.(*ast.CallExpr)
		if !ok {
			continue
		}
		sel, ok := argCall.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "NewModule" {
			continue
		}
		if ident, ok := sel.X.(*ast.Ident); ok && ident.Name == pkgIdent {
			return true
		}
	}
	return false
}

func buildImportEdits(fset *token.FileSet, file *ast.File, src []byte, goModule, importPath string) []textEdit {
	var importDecl *ast.GenDecl
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if ok && gen.Tok == token.IMPORT {
			importDecl = gen
			break
		}
	}

	if importDecl == nil {
		pkgEnd := fset.Position(file.Name.End()).Offset
		return []textEdit{{
			start: pkgEnd,
			end:   pkgEnd,
			text:  fmt.Sprintf("\n\nimport %q\n", importPath),
		}}
	}

	if !importDecl.Lparen.IsValid() && len(importDecl.Specs) > 0 {
		tokEnd := fset.Position(importDecl.TokPos).Offset + len("import")
		specStart := fset.Position(importDecl.Specs[0].Pos()).Offset
		declEnd := fset.Position(importDecl.End()).Offset
		return []textEdit{
			{
				start: tokEnd,
				end:   specStart,
				text:  " (\n\t",
			},
			{
				start: declEnd,
				end:   declEnd,
				text:  fmt.Sprintf("\n\t%q\n)", importPath),
			},
		}
	}

	prefix := goModule + "/"
	var lastProjectSpec *ast.ImportSpec

	for _, rawSpec := range importDecl.Specs {
		spec, ok := rawSpec.(*ast.ImportSpec)
		if !ok {
			continue
		}
		unquoted, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		if !strings.HasPrefix(unquoted, prefix) {
			continue
		}
		if unquoted > importPath {
			insertPos := spec.Pos()
			if spec.Doc != nil {
				insertPos = spec.Doc.Pos()
			}
			offset := fset.Position(insertPos).Offset
			return []textEdit{{
				start: offset,
				end:   offset,
				text:  fmt.Sprintf("%q\n\t", importPath),
			}}
		}
		lastProjectSpec = spec
	}

	if lastProjectSpec != nil {
		endPos := lastProjectSpec.End()
		if lastProjectSpec.Comment != nil {
			endPos = lastProjectSpec.Comment.End()
		}
		offset := fset.Position(endPos).Offset
		return []textEdit{{
			start: offset,
			end:   offset,
			text:  fmt.Sprintf("\n\t%q", importPath),
		}}
	}

	rparenOffset := fset.Position(importDecl.Rparen).Offset
	insertText := fmt.Sprintf("\t%q\n", importPath)
	if !precededByNewline(src, rparenOffset) {
		insertText = "\n" + insertText
	}
	return []textEdit{{
		start: rparenOffset,
		end:   rparenOffset,
		text:  insertText,
	}}
}

func buildRegisterCallEdits(fset *token.FileSet, src []byte, call *ast.CallExpr, pkgIdent, appParamName string) []textEdit {
	expr := fmt.Sprintf("%s.NewModule(%s)", pkgIdent, appParamName)
	lparenOffset := fset.Position(call.Lparen).Offset
	rparenOffset := fset.Position(call.Rparen).Offset

	if len(call.Args) == 0 {
		return []textEdit{{
			start: rparenOffset,
			end:   rparenOffset,
			text:  "\n\t" + expr + ",\n",
		}}
	}

	lastArg := call.Args[len(call.Args)-1]
	lastEnd := fset.Position(lastArg.End()).Offset
	singleLine := fset.Position(call.Lparen).Line == fset.Position(call.Rparen).Line
	hasComma := hasCommaOutsideComments(src[lastEnd:rparenOffset])

	if hasComma {
		if singleLine {
			return []textEdit{
				{
					start: lparenOffset + 1,
					end:   lparenOffset + 1,
					text:  "\n\t",
				},
				{
					start: rparenOffset,
					end:   rparenOffset,
					text:  "\n\t" + expr + ",\n",
				},
			}
		}

		insertText := "\t" + expr + ",\n"
		if !precededByNewline(src, rparenOffset) {
			insertText = "\n" + insertText
		}
		return []textEdit{{
			start: rparenOffset,
			end:   rparenOffset,
			text:  insertText,
		}}
	}

	var edits []textEdit
	if singleLine {
		edits = append(edits, textEdit{
			start: lparenOffset + 1,
			end:   lparenOffset + 1,
			text:  "\n\t",
		})
	}
	edits = append(edits, textEdit{
		start: lastEnd,
		end:   lastEnd,
		text:  ",\n\t" + expr + ",\n",
	})
	return edits
}

func hasCommaOutsideComments(b []byte) bool {
	for i := 0; i < len(b); i++ {
		if b[i] == '/' && i+1 < len(b) {
			if b[i+1] == '/' {
				for i += 2; i < len(b) && b[i] != '\n'; i++ {
				}
				continue
			}
			if b[i+1] == '*' {
				for i += 2; i+1 < len(b); i++ {
					if b[i] == '*' && b[i+1] == '/' {
						i++
						break
					}
				}
				continue
			}
		}
		if b[i] == ',' {
			return true
		}
	}
	return false
}

func precededByNewline(src []byte, offset int) bool {
	for i := offset - 1; i >= 0; i-- {
		switch src[i] {
		case ' ', '\t', '\r':
			continue
		case '\n':
			return true
		default:
			return false
		}
	}
	return false
}

func applyEdits(src []byte, edits []textEdit) ([]byte, error) {
	sorted := make([]textEdit, len(edits))
	copy(sorted, edits)

	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].start != sorted[j].start {
			return sorted[i].start > sorted[j].start
		}
		return sorted[i].end > sorted[j].end
	})

	out := make([]byte, len(src))
	copy(out, src)

	prevStart := len(out) + 1
	for _, e := range sorted {
		if e.start < 0 || e.end < e.start || e.end > len(out) {
			return nil, fmt.Errorf("invalid edit range [%d:%d]", e.start, e.end)
		}
		if e.end > prevStart {
			return nil, fmt.Errorf("overlapping edit range [%d:%d]", e.start, e.end)
		}
		prevStart = e.start

		next := make([]byte, 0, len(out)-(e.end-e.start)+len(e.text))
		next = append(next, out[:e.start]...)
		next = append(next, e.text...)
		next = append(next, out[e.end:]...)
		out = next
	}

	return out, nil
}
