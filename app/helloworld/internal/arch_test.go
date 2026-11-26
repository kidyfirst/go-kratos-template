// Package internal_test enforces the layering, dependency inversion, and DO/PO
// encapsulation rules declared in AGENTS.md via Go AST inspection.
package internal_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode"
)

func TestArchitectureContract(t *testing.T) {
	t.Run("service_never_imports_data_or_storage_drivers", func(t *testing.T) {
		assertForbiddenImports(t, "service", true, []string{
			"/internal/data",
			"gorm.io/",
			"github.com/redis/",
			"database/sql",
		})
	})

	t.Run("biz_never_imports_outer_layers_or_protobuf_runtime", func(t *testing.T) {
		assertForbiddenImports(t, "biz", true, []string{
			"/internal/service",
			"/internal/data",
			"/internal/server",
			"/transport/http",
			"/transport/grpc",
			"gorm.io/",
			"github.com/redis/",
			"database/sql",
			"google.golang.org/protobuf/",
		})
	})

	t.Run("data_production_code_never_imports_service_or_idl_dtos", func(t *testing.T) {
		assertForbiddenImports(t, "data", false, []string{
			"/internal/service",
			"github.com/atreus-go/idl/",
		})
	})

	t.Run("biz_domain_objects_have_no_transport_or_storage_tags", func(t *testing.T) {
		fset := token.NewFileSet()
		entries, err := os.ReadDir("biz")
		if err != nil {
			t.Fatalf("read biz dir: %v", err)
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
				continue
			}
			path := filepath.Join("biz", entry.Name())
			file, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				t.Fatalf("parse %s: %v", path, err)
			}
			ast.Inspect(file, func(n ast.Node) bool {
				ts, ok := n.(*ast.TypeSpec)
				if !ok {
					return true
				}
				st, ok := ts.Type.(*ast.StructType)
				if !ok || st.Fields == nil {
					return true
				}
				for _, field := range st.Fields.List {
					if field.Tag != nil && strings.Trim(field.Tag.Value, "`") != "" {
						t.Errorf("%s: DO struct %s must not declare struct tags (%s)", path, ts.Name.Name, field.Tag.Value)
					}
				}
				return true
			})
		}
	})

	t.Run("data_pos_are_unexported_and_repo_constructors_return_biz_interfaces", func(t *testing.T) {
		fset := token.NewFileSet()
		entries, err := os.ReadDir("data")
		if err != nil {
			t.Fatalf("read data dir: %v", err)
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
				continue
			}
			path := filepath.Join("data", entry.Name())
			file, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				t.Fatalf("parse %s: %v", path, err)
			}
			for _, decl := range file.Decls {
				switch d := decl.(type) {
				case *ast.GenDecl:
					for _, spec := range d.Specs {
						ts, ok := spec.(*ast.TypeSpec)
						if !ok {
							continue
						}
						if strings.HasSuffix(ts.Name.Name, "PO") && unicode.IsUpper(rune(ts.Name.Name[0])) {
							t.Errorf("%s: PO type %s must remain unexported inside data package", path, ts.Name.Name)
						}
					}
				case *ast.FuncDecl:
					if d.Recv == nil && strings.HasPrefix(d.Name.Name, "New") && strings.HasSuffix(d.Name.Name, "Repo") {
						if d.Type.Results == nil || len(d.Type.Results.List) != 1 {
							t.Errorf("%s: %s must return a single biz.*Repo interface", path, d.Name.Name)
							continue
						}
						sel, ok := d.Type.Results.List[0].Type.(*ast.SelectorExpr)
						ident, identOK := sel.X.(*ast.Ident)
						if !ok || !identOK || ident.Name != "biz" {
							t.Errorf("%s: %s must return biz.<Resource>Repo interface, not a concrete type", path, d.Name.Name)
						}
					}
				}
			}
		}
	})
}

func assertForbiddenImports(t *testing.T, dir string, includeTests bool, forbidden []string) {
	t.Helper()
	fset := token.NewFileSet()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		if !includeTests && strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parse imports of %s: %v", path, err)
		}
		for _, imp := range file.Imports {
			impPath := strings.Trim(imp.Path.Value, `"`)
			for _, rule := range forbidden {
				if strings.Contains(impPath, rule) {
					t.Errorf("layering violation in %s: import %q matches forbidden rule %q (see AGENTS.md)", path, impPath, rule)
				}
			}
		}
	}
}
