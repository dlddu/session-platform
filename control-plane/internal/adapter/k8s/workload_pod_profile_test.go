package k8s

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// profileFile is the one file in this package allowed to name a workload type.
const profileFile = "workload_pod_profile.go"

// Constraint C6 (docs/constraints.md): what differs between workload types'
// pods is declared once, in workloadPodProfiles. The rest of this package reads
// a profile's fields and never compares a type by name, so a new type is one
// profile entry, not a hunt through every branch that might need it.
func TestPodAssemblyDoesNotCompareWorkloadTypes(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	isType := func(e ast.Expr) bool {
		sel, ok := e.(*ast.SelectorExpr)
		if !ok {
			return false
		}
		pkg, ok := sel.X.(*ast.Ident)
		return ok && pkg.Name == "session" && strings.HasPrefix(sel.Sel.Name, "WorkloadType")
	}
	checked := 0
	for _, path := range files {
		if path == profileFile || strings.HasSuffix(path, "_test.go") {
			continue
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		checked++
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.BinaryExpr:
				if (n.Op == token.EQL || n.Op == token.NEQ) && (isType(n.X) || isType(n.Y)) {
					t.Errorf("%s: compares a workload type by name; read a field of workloadPodProfiles instead (constraint C6)", fset.Position(n.Pos()))
				}
			case *ast.CaseClause:
				for _, e := range n.List {
					if isType(e) {
						t.Errorf("%s: switches on a workload type by name; read a field of workloadPodProfiles instead (constraint C6)", fset.Position(e.Pos()))
					}
				}
			}
			return true
		})
	}
	if checked == 0 {
		t.Fatal("scanned no Go files; the glob is wrong")
	}
}

// Every type the catalog offers has a pod profile, and no profile names a type
// the catalog does not know, so the two lists cannot drift apart.
func TestEveryWorkloadTypeHasAPodProfile(t *testing.T) {
	known := map[session.WorkloadType]bool{}
	for _, info := range session.WorkloadTypes() {
		known[info.Type] = true
		if _, ok := workloadPodProfiles[info.Type]; !ok {
			t.Errorf("workload type %q has no entry in workloadPodProfiles", info.Type)
		}
	}
	for t2 := range workloadPodProfiles {
		if !known[t2] {
			t.Errorf("workloadPodProfiles names %q, which the workload catalog does not list", t2)
		}
	}
}
