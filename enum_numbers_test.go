package sidereon

import (
	"errors"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"strings"
	"testing"
)

const numbersFile = "enum_numbers.go"

// parseBuildFiles returns the files of this build without its tests.
func parseBuildFiles(t *testing.T, files *token.FileSet) []*ast.File {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var parsed []*ast.File
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		if match, err := build.Default.MatchFile(".", name); err != nil {
			t.Fatal(err)
		} else if !match {
			continue
		}
		file, err := parser.ParseFile(files, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		parsed = append(parsed, file)
	}
	return parsed
}

type noImports struct{}

func (noImports) Import(string) (*types.Package, error) { return nil, errors.New("not needed") }

// plainNumbers returns the places outside enum_numbers.go that turn a renumbered
// constant into a number, or a number into the constant, without the functions of
// that file, and the number of calls of those functions.
func plainNumbers(t *testing.T, files *token.FileSet, parsed []*ast.File) (places []string, calls int) {
	t.Helper()
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{}}
	config := types.Config{Importer: noImports{}, Error: func(error) {}, FakeImportC: true}
	checked, _ := config.Check("sidereon", files, parsed, info)

	renumbered, converters, tables := map[types.Type]types.Object{}, map[types.Object]bool{}, map[types.Object]bool{}
	for _, file := range parsed {
		if files.Position(file.Pos()).Filename != numbersFile {
			continue
		}
		for _, declaration := range file.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if !ok || function.Recv != nil {
				continue
			}
			object := checked.Scope().Lookup(function.Name.Name)
			signature := object.Type().(*types.Signature)
			kind := signature.Params().At(0).Type()
			if strings.HasPrefix(function.Name.Name, "public") {
				kind = signature.Results().At(0).Type()
			}
			converters[object] = true
			ast.Inspect(function.Body, func(node ast.Node) bool {
				if name, ok := node.(*ast.Ident); ok && strings.HasSuffix(name.Name, "Numbers") {
					table := info.Uses[name]
					if other := renumbered[kind]; other != nil && other != table {
						t.Errorf("%v has the tables %s and %s", kind, other.Name(), name.Name)
					}
					renumbered[kind], tables[table] = table, true
				}
				return true
			})
		}
	}
	for _, name := range checked.Scope().Names() {
		object := checked.Scope().Lookup(name)
		if _, ok := object.(*types.Var); ok && strings.HasSuffix(name, "Numbers") && !tables[object] {
			t.Errorf("no function converts with %s", name)
		}
	}

	for _, file := range parsed {
		if files.Position(file.Pos()).Filename == numbersFile {
			continue
		}
		ast.Inspect(file, func(node ast.Node) bool {
			if name, ok := node.(*ast.Ident); ok {
				object := info.Uses[name]
				if tables[object] {
					places = append(places, files.Position(name.Pos()).String()+": "+name.Name)
				}
				if converters[object] {
					calls++
				}
			}
			call, ok := node.(*ast.CallExpr)
			if !ok || len(call.Args) != 1 {
				return true
			}
			to, value := info.Types[call.Fun], info.Types[call.Args[0]]
			conversion := to.IsType()
			if selector, ok := call.Fun.(*ast.SelectorExpr); ok {
				// Nothing in the native package takes a type of this one.
				if name, ok := selector.X.(*ast.Ident); ok && name.Name == "native" {
					conversion = true
				}
			}
			if conversion && value.Value == nil && (renumbered[value.Type] != nil || to.IsType() && renumbered[to.Type] != nil) {
				places = append(places, files.Position(call.Pos()).String()+": "+types.ExprString(call))
			}
			return true
		})
	}
	return places, calls
}

// Each call that passes a renumbered constant to the library, or returns one,
// uses the table of its type.
func TestRenumberedConstantsPassThroughTheirTables(t *testing.T) {
	files := token.NewFileSet()
	parsed := parseBuildFiles(t, files)
	places, calls := plainNumbers(t, files, parsed)
	for _, place := range places {
		t.Errorf("without its table: %s", place)
	}
	if calls == 0 {
		t.Fatal("no converting call found")
	}

	// The check finds each call that passes the plain number.
	planted := 0
	for _, file := range parsed {
		if files.Position(file.Pos()).Filename == numbersFile {
			continue
		}
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			name, ok := call.Fun.(*ast.Ident)
			if !ok {
				return true
			}
			if kind := strings.TrimPrefix(name.Name, "native"); kind != name.Name && renumberedName(parsed, files, name.Name) {
				name.Name = "uint32"
				planted++
			} else if kind := strings.TrimPrefix(name.Name, "public"); kind != name.Name && renumberedName(parsed, files, name.Name) {
				name.Name = kind
				planted++
			}
			return true
		})
	}
	t.Logf("%d converting calls", calls)
	if found, _ := plainNumbers(t, files, parsed); planted != calls || len(found) != planted {
		t.Errorf("%d calls, %d with a plain number, %d found", calls, planted, len(found))
	}
}

func renumberedName(parsed []*ast.File, files *token.FileSet, name string) bool {
	for _, file := range parsed {
		if files.Position(file.Pos()).Filename == numbersFile {
			for _, declaration := range file.Decls {
				if function, ok := declaration.(*ast.FuncDecl); ok && function.Recv == nil && function.Name.Name == name {
					return true
				}
			}
		}
	}
	return false
}
