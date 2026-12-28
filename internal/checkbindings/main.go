// Command checkbindings prints the C functions that internal packages call and no
// exported function of the public package reaches.
//
// The search follows names, not types: a call of a method leads to every method of
// that name. It can therefore take an unreached function for a reached one, and
// never the other way round.
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func main() {
	unreached, err := unreachedFunctions(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, "checkbindings:", err)
		os.Exit(1)
	}
	for _, name := range unreached {
		fmt.Println(name)
	}
}

// unit is one declaration with the names it uses.
type unit struct {
	uses  map[string]bool
	calls map[string]bool
}

type graph struct {
	units map[string][]*unit
	roots []*unit
}

func unreachedFunctions(root string) ([]string, error) {
	g := graph{units: map[string][]*unit{}}
	if err := g.addFolder(root, true); err != nil {
		return nil, err
	}
	internal := filepath.Join(root, "internal")
	err := filepath.WalkDir(internal, func(path string, entry os.DirEntry, err error) error {
		if err != nil || !entry.IsDir() {
			return err
		}
		return g.addFolder(path, false)
	})
	if err != nil {
		return nil, err
	}
	reached, all := map[*unit]bool{}, map[string]bool{}
	for _, units := range g.units {
		for _, one := range units {
			for name := range one.calls {
				all[name] = true
			}
		}
	}
	pending := g.roots
	for len(pending) != 0 {
		one := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if reached[one] {
			continue
		}
		reached[one] = true
		for name := range one.calls {
			delete(all, name)
		}
		for name := range one.uses {
			pending = append(pending, g.units[name]...)
		}
	}
	names := make([]string, 0, len(all))
	for name := range all {
		names = append(names, name)
	}
	slices.Sort(names)
	return names, nil
}

func (g *graph) addFolder(folder string, public bool) error {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return err
	}
	set := token.NewFileSet()
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(set, filepath.Join(folder, name), nil, 0)
		if err != nil {
			return err
		}
		for _, declaration := range file.Decls {
			g.addDeclaration(declaration, public)
		}
	}
	return nil
}

func (g *graph) addDeclaration(declaration ast.Decl, public bool) {
	switch value := declaration.(type) {
	case *ast.FuncDecl:
		// init runs without a call.
		root := value.Name.Name == "init" || public && ast.IsExported(value.Name.Name)
		g.add(value, root, value.Name.Name)
	case *ast.GenDecl:
		for _, spec := range value.Specs {
			switch spec := spec.(type) {
			case *ast.ValueSpec:
				for _, name := range spec.Names {
					// The value of a variable is computed at the start.
					g.add(spec, value.Tok == token.VAR, name.Name)
				}
			case *ast.TypeSpec:
				g.add(spec, false, spec.Name.Name)
			}
		}
	}
}

func (g *graph) add(node ast.Node, root bool, name string) {
	one := &unit{uses: map[string]bool{}, calls: map[string]bool{}}
	ast.Inspect(node, func(node ast.Node) bool {
		switch value := node.(type) {
		case *ast.SelectorExpr:
			if base, ok := value.X.(*ast.Ident); ok && base.Name == "C" {
				if strings.HasPrefix(value.Sel.Name, "sidereon_") {
					one.calls[value.Sel.Name] = true
				}
				return false
			}
		case *ast.Ident:
			one.uses[value.Name] = true
		}
		return true
	})
	g.units[name] = append(g.units[name], one)
	if root {
		g.roots = append(g.roots, one)
	}
}
