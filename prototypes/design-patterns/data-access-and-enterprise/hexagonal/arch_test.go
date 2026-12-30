package main

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The dependency rule, enforced: the inside never imports the outside.
func TestDependenciesPointInward(t *testing.T) {
	const prefix = "prototypes/design-patterns/data-access-and-enterprise/hexagonal/internal/"
	allowed := map[string][]string{"domain": {}, "port": {"domain"}, "service": {"domain", "port"}}
	for layer, ok := range allowed {
		files, err := filepath.Glob("internal/" + layer + "/*.go")
		if err != nil || len(files) == 0 {
			t.Fatal(layer, err)
		}
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			ast, err := parser.ParseFile(token.NewFileSet(), f, nil, parser.ImportsOnly)
			if err != nil {
				t.Fatal(err)
			}
			for _, imp := range ast.Imports {
				path, _ := strconv.Unquote(imp.Path.Value)
				if dep, ours := strings.CutPrefix(path, prefix); ours && !slices.Contains(ok, dep) {
					t.Errorf("%s must not import %s", f, dep)
				}
				if path == "net/http" || path == "database/sql" {
					t.Errorf("%s: infrastructure import %s in the core", f, path)
				}
			}
		}
	}
}
