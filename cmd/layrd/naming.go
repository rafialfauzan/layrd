package main

import (
	"fmt"
	"go/token"
	"strings"
	"unicode"
)

type moduleNames struct {
	PackageName      string
	EntityName       string
	PluralEntity     string
	TableName        string
	RouteSegment     string
	HumanLower       string
	HumanTitle       string
	PluralHumanLower string
	PluralHumanTitle string
}

var reservedIdentifiers = map[string]struct{}{
	// Go predeclared identifiers
	"any": {}, "append": {}, "bool": {}, "byte": {}, "cap": {}, "clear": {},
	"close": {}, "comparable": {}, "complex": {}, "complex64": {}, "complex128": {},
	"copy": {}, "delete": {}, "error": {}, "false": {}, "float32": {}, "float64": {},
	"imag": {}, "int": {}, "int8": {}, "int16": {}, "int32": {}, "int64": {},
	"iota": {}, "len": {}, "make": {}, "max": {}, "min": {}, "new": {}, "nil": {},
	"panic": {}, "print": {}, "println": {}, "real": {}, "recover": {}, "rune": {},
	"string": {}, "true": {}, "uint": {}, "uint8": {}, "uint16": {}, "uint32": {},
	"uint64": {}, "uintptr": {},
	// Internal module type names that would collide with generated symbols
	"module": {}, "handler": {}, "service": {}, "repository": {},
}

func deriveModuleNames(raw string) (moduleNames, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return moduleNames{}, fmt.Errorf("module name cannot be empty")
	}

	words, err := splitWords(trimmed)
	if err != nil {
		return moduleNames{}, err
	}
	if len(words) == 0 {
		return moduleNames{}, fmt.Errorf("module name %q must contain at least one letter", raw)
	}

	pkgName := strings.Join(words, "")
	if !isValidPackageName(pkgName) {
		return moduleNames{}, fmt.Errorf("invalid module name %q: package name %q must start with a lowercase letter and contain only ASCII letters and digits", raw, pkgName)
	}
	if token.IsKeyword(pkgName) {
		return moduleNames{}, fmt.Errorf("invalid module name %q: %q is a reserved Go keyword", raw, pkgName)
	}
	if _, blocked := reservedIdentifiers[pkgName]; blocked {
		return moduleNames{}, fmt.Errorf("invalid module name %q: %q is a reserved identifier", raw, pkgName)
	}

	pluralWords := make([]string, len(words))
	copy(pluralWords, words)
	pluralWords[len(pluralWords)-1] = pluralizeWord(pluralWords[len(pluralWords)-1])

	humanLower := strings.Join(words, " ")
	pluralHumanLower := strings.Join(pluralWords, " ")

	return moduleNames{
		PackageName:      pkgName,
		EntityName:       toPascalCase(words),
		PluralEntity:     toPascalCase(pluralWords),
		TableName:        strings.Join(pluralWords, "_"),
		RouteSegment:     strings.Join(pluralWords, "-"),
		HumanLower:       humanLower,
		HumanTitle:       capitalizeFirst(humanLower),
		PluralHumanLower: pluralHumanLower,
		PluralHumanTitle: capitalizeFirst(pluralHumanLower),
	}, nil
}

func splitWords(input string) ([]string, error) {
	var words []string
	var current []rune

	flush := func() {
		if len(current) > 0 {
			words = append(words, strings.ToLower(string(current)))
			current = current[:0]
		}
	}

	runes := []rune(input)
	for i, r := range runes {
		switch {
		case r == '-' || r == '_' || unicode.IsSpace(r):
			flush()
		case r >= 'A' && r <= 'Z':
			if len(current) > 0 {
				prev := runes[i-1]
				nextIsLower := i+1 < len(runes) && runes[i+1] >= 'a' && runes[i+1] <= 'z'
				if (prev >= 'a' && prev <= 'z') || (prev >= '0' && prev <= '9') || ((prev >= 'A' && prev <= 'Z') && nextIsLower) {
					flush()
				}
			}
			current = append(current, unicode.ToLower(r))
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			current = append(current, r)
		default:
			return nil, fmt.Errorf("invalid character %q in module name %q (use letters, digits, '-' or '_')", r, input)
		}
	}
	flush()

	return words, nil
}

func isValidPackageName(name string) bool {
	if name == "" {
		return false
	}
	for i, r := range name {
		if i == 0 && (r < 'a' || r > 'z') {
			return false
		}
		if !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')) {
			return false
		}
	}
	return true
}

func toPascalCase(words []string) string {
	var b strings.Builder
	for _, w := range words {
		if w == "" {
			continue
		}
		b.WriteString(strings.ToUpper(w[:1]))
		if len(w) > 1 {
			b.WriteString(w[1:])
		}
	}
	return b.String()
}

func capitalizeFirst(s string) string {
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func pluralizeWord(word string) string {
	if word == "" {
		return word
	}

	switch {
	case strings.HasSuffix(word, "ss"),
		strings.HasSuffix(word, "us"),
		strings.HasSuffix(word, "x"),
		strings.HasSuffix(word, "z"),
		strings.HasSuffix(word, "ch"),
		strings.HasSuffix(word, "sh"):
		return word + "es"
	case strings.HasSuffix(word, "s"):
		return word
	case strings.HasSuffix(word, "y") && len(word) > 1 && !isASCIIVowel(word[len(word)-2]):
		return word[:len(word)-1] + "ies"
	default:
		return word + "s"
	}
}

func isASCIIVowel(b byte) bool {
	switch b {
	case 'a', 'e', 'i', 'o', 'u':
		return true
	default:
		return false
	}
}
