// Command checkdefer finds defer statements that pass a variable which the
// function changes later. The arguments of a deferred call are evaluated at the
// defer statement, so
//
//	var allocations []unsafe.Pointer
//	defer free(allocations)
//	allocations = append(allocations, pointer)
//
// frees nothing. Such a call belongs in a function literal.
package main

import (
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	directories := os.Args[1:]
	if len(directories) == 0 {
		fmt.Fprintln(os.Stderr, "usage: checkdefer <directory>...")
		os.Exit(2)
	}
	files, failed := 0, false
	for _, directory := range directories {
		count, findings, err := check(directory)
		if err != nil {
			fmt.Fprintf(os.Stderr, "checkdefer: %v\n", err)
			os.Exit(1)
		}
		files += count
		for _, finding := range findings {
			fmt.Fprintln(os.Stderr, finding)
			failed = true
		}
	}
	if failed {
		os.Exit(1)
	}
	fmt.Printf("deferred calls: %d files, no argument changes after its defer statement\n", files)
}

// check reports the deferred calls of a directory's Go files, whatever their
// build constraints, that use a variable before the function has finished
// setting it.
func check(directory string) (int, []string, error) {
	paths, err := filepath.Glob(filepath.Join(directory, "*.go"))
	if err != nil {
		return 0, nil, err
	}
	if len(paths) == 0 {
		return 0, nil, fmt.Errorf("no Go files in %s", directory)
	}
	var findings []string
	for _, path := range paths {
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return 0, nil, err
		}
		// One file at a time and without its imports: only the local variables
		// have to resolve, so the type errors do not matter.
		info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
		config := types.Config{FakeImportC: true, Importer: noImports{importer.Default()}, Error: func(error) {}}
		_, _ = config.Check(file.Name.Name, fset, []*ast.File{file}, info)
		for _, declaration := range file.Decls {
			if function, ok := declaration.(*ast.FuncDecl); ok && function.Body != nil {
				findings = append(findings, checkBody(fset, info, function.Body)...)
			}
		}
	}
	sort.Strings(findings)
	return len(paths), findings, nil
}

type noImports struct{ types.Importer }

func (noImports) Import(path string) (*types.Package, error) {
	return nil, fmt.Errorf("%s is not imported", path)
}

func checkBody(fset *token.FileSet, info *types.Info, body *ast.BlockStmt) []string {
	// The positions at which each variable is assigned, or its address taken,
	// after its declaration.
	changes := map[types.Object][]token.Pos{}
	change := func(expression ast.Expr) {
		if identifier, ok := ast.Unparen(expression).(*ast.Ident); ok {
			if object := info.Uses[identifier]; object != nil {
				changes[object] = append(changes[object], identifier.Pos())
			}
		}
	}
	ast.Inspect(body, func(node ast.Node) bool {
		switch value := node.(type) {
		case *ast.AssignStmt:
			for _, left := range value.Lhs {
				change(left)
			}
		case *ast.RangeStmt:
			if value.Key != nil {
				change(value.Key)
			}
			if value.Value != nil {
				change(value.Value)
			}
		case *ast.UnaryExpr:
			if value.Op == token.AND {
				change(value.X)
			}
		}
		return true
	})
	var findings []string
	ast.Inspect(body, func(node ast.Node) bool {
		statement, ok := node.(*ast.DeferStmt)
		if !ok {
			return true
		}
		for _, argument := range statement.Call.Args {
			ast.Inspect(argument, func(node ast.Node) bool {
				switch value := node.(type) {
				case *ast.FuncLit:
					return false // runs with the call
				case *ast.UnaryExpr:
					if value.Op == token.AND {
						return false // the address does not change
					}
				case *ast.Ident:
					object := info.Uses[value]
					for _, position := range changes[object] {
						if object != nil && position > statement.End() {
							findings = append(findings, fmt.Sprintf(
								"%s: deferred call takes %s, which line %d changes: defer a function literal",
								strings.TrimPrefix(fset.Position(value.Pos()).String(), "./"), value.Name, fset.Position(position).Line))
							break
						}
					}
				}
				return true
			})
		}
		return true
	})
	return findings
}
