package clock_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// sourceRoots are the Go source roots, relative to the repository root.
var sourceRoots = []string{"cmd", "internal", "opencode-plugin"}

// clockFuncs are the time package's clock reads.
var clockFuncs = map[string]bool{"Now": true, "Since": true, "Until": true}

// TestNoDirectClockReads enforces CONVENTIONS "All clock reads use
// `internal/clock`": no Go file outside internal/clock, tests included,
// reads the time package clock directly. The oracle is the Go syntax tree,
// so a comment naming time.Now is not a read.
func TestNoDirectClockReads(t *testing.T) {
	const root = "../.."
	fset := token.NewFileSet()
	for _, sourceRoot := range sourceRoots {
		base := filepath.Join(root, sourceRoot)
		err := filepath.WalkDir(base, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				t.Errorf("%s: walk: %v", path, err)
				return nil
			}
			if d.IsDir() {
				name := d.Name()
				rel, _ := filepath.Rel(root, path)
				if rel == "internal/clock" || name == "testdata" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") {
				return nil
			}
			rel, _ := filepath.Rel(root, path)
			f, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				t.Errorf("%s: parse: %v", rel, err)
				return nil
			}
			timeName, dotLine := timeImport(f, fset)
			switch {
			case dotLine > 0:
				t.Errorf("%s:%d: dot import of \"time\"", rel, dotLine)
			case timeName == "":
			default:
				ast.Inspect(f, func(n ast.Node) bool {
					sel, ok := n.(*ast.SelectorExpr)
					if !ok {
						return true
					}
					id, ok := sel.X.(*ast.Ident)
					if !ok || id.Name != timeName || !clockFuncs[sel.Sel.Name] {
						return true
					}
					t.Errorf("%s:%d: %s.%s", rel, fset.Position(sel.Pos()).Line, timeName, sel.Sel.Name)
					return true
				})
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", base, err)
		}
	}
}

// timeImport returns the file's local name for import path "time", or the
// line of a dot import of it, which is itself a clock read.
func timeImport(f *ast.File, fset *token.FileSet) (name string, dotLine int) {
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil || p != "time" {
			continue
		}
		if imp.Name == nil {
			return "time", 0
		}
		if imp.Name.Name == "." {
			return "", fset.Position(imp.Pos()).Line
		}
		return imp.Name.Name, 0
	}
	return "", 0
}
