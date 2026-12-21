package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// Calls whose string arguments reach the screen.
var screenCalls = map[string]bool{"tr": true, "trf": true, "text": true, "center": true, "btn": true, "note": true, "input": true, "check": true, "checkLabel": true, "notice": true, "ask": true, "submit": true, "txt": true, "pair": true, "New": true, "messageBox": true}

// Product names, commands and symbols that stay as written.
var untranslated = map[string]bool{"CodexSwitch": true, "VS Code": true, "Codex": true, "GitHub": true, "Git": true, "GitHub CLI": true, "Marketplace": true, "Repository ↗": true, "CODEX_HOME  /  config.toml": true, "English  /  සිංහල": true, "Codex: Open Codex Sidebar": true,
	// Button style names, not labels.
	"accent": true, "active": true, "current": true, "danger": true, "flat": true, "gear": true, "input": true, "menu": true, "more": true, "primary": true, "swatch": true}

func TestEveryScreenStringHasSinhala(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	missing := map[string]bool{}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			fn := ""
			switch v := call.Fun.(type) {
			case *ast.Ident:
				fn = v.Name
			case *ast.SelectorExpr:
				fn = v.Sel.Name
			}
			if !screenCalls[fn] {
				return true
			}
			for _, arg := range call.Args {
				lit, ok := arg.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					continue
				}
				s, err := strconv.Unquote(lit.Value)
				if err == nil && strings.IndexFunc(s, unicode.IsLetter) >= 0 && !untranslated[s] && translations[s] == "" {
					missing[s] = true
				}
			}
			return true
		})
	}
	var list []string
	for s := range missing {
		list = append(list, strconv.Quote(s))
	}
	sort.Strings(list)
	if len(list) > 0 {
		t.Fatalf("%d untranslated strings:\n%s", len(list), strings.Join(list, "\n"))
	}
}
func TestTranslatedMessages(t *testing.T) {
	old := prefs.Language
	defer func() { prefs.Language = old }()
	prefs.Language = "si"
	if s := trf("Clear recent projects for %s?", "Atlas"); !strings.Contains(s, "Atlas") || strings.Contains(s, "Clear") {
		t.Fatal(s)
	}
	for _, raw := range []string{"invalid profile ID", "cannot save portable data: disk full", "invalid or unsafe backup metadata: profile 2 has text that looks like a secret or a local path", "GitHub unreachable. Check your connection and retry"} {
		if got := localMessage(raw); got == raw || strings.Contains(got, "%!") {
			t.Fatal(got)
		}
	}
}
