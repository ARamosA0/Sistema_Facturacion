package internal_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const internalPrefix = "github.com/ARamosA0/Sistema_Facturacion/backend/internal/"

// shared packages any module may import; they must not import domains.
var shared = map[string]bool{"platform": true, "contracts": true}

// TestDomainsDoNotImportEachOther keeps modules extractable as services:
// a domain talks to another only through contracts (events/interfaces).
func TestDomainsDoNotImportEachOther(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		owner := strings.Split(filepath.ToSlash(path), "/")[0]
		f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			p, _ := strconv.Unquote(imp.Path.Value)
			if !strings.HasPrefix(p, internalPrefix) {
				continue
			}
			target := strings.Split(strings.TrimPrefix(p, internalPrefix), "/")[0]
			if target != owner && !shared[target] {
				t.Errorf("%s imports %s: %q may only import internal/platform and internal/contracts", path, p, owner)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
