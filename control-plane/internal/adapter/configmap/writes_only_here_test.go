package configmap_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// Constraint C5 (docs/constraints.md): session records are written only through
// this package's Store, so every write goes through its compare-and-swap and
// Lease. envtest checks the CAS inside the store; this checks that nothing
// outside it writes ConfigMaps at all. Outside this package a ConfigMaps(...)
// call may only be chained straight into a read.
func TestConfigMapWritesStayInStore(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	here, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	reads := map[string]bool{"Get": true, "List": true, "Watch": true}
	checked := 0
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if abs, _ := filepath.Abs(path); abs == here {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			return err
		}
		checked++
		var stack []ast.Node
		ast.Inspect(file, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return false
			}
			if call, ok := n.(*ast.CallExpr); ok {
				if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "ConfigMaps" {
					next, ok := stack[len(stack)-1].(*ast.SelectorExpr)
					if !ok || !reads[next.Sel.Name] {
						t.Errorf("%s: ConfigMaps(...) used for something other than a read; write session records through configmap.Store (constraint C5)", path)
					}
				}
			}
			stack = append(stack, n)
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked == 0 {
		t.Fatal("scanned no Go files; the walk root is wrong")
	}
}
