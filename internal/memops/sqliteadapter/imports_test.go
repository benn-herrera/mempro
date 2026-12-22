package sqliteadapter_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// adapterImportPath is the adapter package's import path.
const adapterImportPath = "mempro/internal/memops/sqliteadapter"

// adapterImporters are the directories, relative to the repository root,
// whose packages may import the adapter: the adapter itself with its test
// support, and internal/memops/backend, which opens it.
var adapterImporters = []string{"internal/memops/sqliteadapter", "internal/memops/backend"}

// TestStoreAdapterImports enforces the ARCHITECTURE port-and-adapter rule:
// outside the adapter, its test support and internal/memops/backend, no
// Go file, tests included, imports the adapter. The oracle is each file's
// import list.
func TestStoreAdapterImports(t *testing.T) {
	const root = "../../.."
	fset := token.NewFileSet()
	for _, sourceRoot := range []string{"cmd", "internal", "opencode-plugin"} {
		base := filepath.Join(root, sourceRoot)
		err := filepath.WalkDir(base, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				t.Errorf("%s: walk: %v", path, err)
				return nil
			}
			rel, _ := filepath.Rel(root, path)
			if d.IsDir() {
				name := d.Name()
				if allowedImporter(rel) || name == "testdata" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") {
				return nil
			}
			f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
			if err != nil {
				t.Errorf("%s: parse: %v", rel, err)
				return nil
			}
			for _, imp := range f.Imports {
				if p, err := strconv.Unquote(imp.Path.Value); err == nil && p == adapterImportPath {
					t.Errorf("%s:%d imports %s", rel, fset.Position(imp.Pos()).Line, adapterImportPath)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", base, err)
		}
	}
}

func allowedImporter(rel string) bool {
	return slices.Contains(adapterImporters, filepath.ToSlash(rel))
}
