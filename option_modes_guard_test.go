package sidereon

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"sort"
	"strings"
	"testing"
)

// optionFlow follows the parameters of the package's functions to checkModes.
type optionFlow struct {
	functions map[string]*ast.FuncDecl
	structs   map[string]*ast.StructType
	checked   map[string]map[int]bool
}

func parsePackage(t *testing.T) *optionFlow {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	flow := &optionFlow{functions: map[string]*ast.FuncDecl{}, structs: map[string]*ast.StructType{}, checked: map[string]map[int]bool{}}
	for _, entry := range entries {
		if name := entry.Name(); !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), entry.Name(), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, declaration := range file.Decls {
			switch each := declaration.(type) {
			case *ast.FuncDecl:
				if each.Body != nil {
					flow.functions[functionName(each)] = each
				}
			case *ast.GenDecl:
				for _, spec := range each.Specs {
					if kind, ok := spec.(*ast.TypeSpec); ok {
						if fields, ok := kind.Type.(*ast.StructType); ok {
							flow.structs[kind.Name.Name] = fields
						}
					}
				}
			}
		}
	}
	return flow
}

func functionName(function *ast.FuncDecl) string {
	if function.Recv == nil || len(function.Recv.List) == 0 {
		return function.Name.Name
	}
	return typeName(function.Recv.List[0].Type) + "." + function.Name.Name
}

func typeName(expression ast.Expr) string {
	switch each := expression.(type) {
	case *ast.Ident:
		return each.Name
	case *ast.StarExpr:
		return typeName(each.X)
	case *ast.ArrayType:
		return typeName(each.Elt)
	case *ast.Ellipsis:
		return typeName(each.Elt)
	}
	return ""
}

// hasModes reports whether a named type is in the table or contains one that is.
func (flow *optionFlow) hasModes(name string, seen map[string]bool) bool {
	for kind := range modeTable {
		if kind.Name() == name {
			return true
		}
	}
	fields := flow.structs[name]
	if fields == nil || seen[name] {
		return false
	}
	seen[name] = true
	for _, field := range fields.Fields.List {
		exported := len(field.Names) == 0
		for _, each := range field.Names {
			exported = exported || each.IsExported()
		}
		if exported && flow.hasModes(typeName(field.Type), seen) {
			return true
		}
	}
	return false
}

type parameter struct{ name, kind string }

func parameters(function *ast.FuncDecl) []parameter {
	var result []parameter
	for _, field := range function.Type.Params.List {
		if len(field.Names) == 0 {
			result = append(result, parameter{kind: typeName(field.Type)})
		}
		for _, name := range field.Names {
			result = append(result, parameter{name.Name, typeName(field.Type)})
		}
	}
	return result
}

// sources returns the parameters that an expression passes on as a whole.
func sources(expression ast.Expr, aliases map[string]map[string]bool) map[string]bool {
	found := map[string]bool{}
	ast.Inspect(expression, func(node ast.Node) bool {
		switch each := node.(type) {
		case *ast.SelectorExpr:
			return false
		case *ast.CallExpr:
			for _, argument := range each.Args {
				for name := range sources(argument, aliases) {
					found[name] = true
				}
			}
			return false
		case *ast.KeyValueExpr:
			for name := range sources(each.Value, aliases) {
				found[name] = true
			}
			return false
		case *ast.Ident:
			for name := range aliases[each.Name] {
				found[name] = true
			}
		}
		return true
	})
	return found
}

func (flow *optionFlow) checkedParameters(function *ast.FuncDecl) map[string]bool {
	// A conversion that does not check needs a check beside it, also where
	// another branch of the function has one.
	aliases, checked, converted, direct := map[string]map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, each := range parameters(function) {
		aliases[each.name] = map[string]bool{each.name: true}
	}
	alias := func(target ast.Expr, names map[string]bool) {
		name, ok := target.(*ast.Ident)
		if !ok || name.Name == "_" {
			return
		}
		if aliases[name.Name] == nil {
			aliases[name.Name] = map[string]bool{}
		}
		for each := range names {
			aliases[name.Name][each] = true
		}
	}
	ast.Inspect(function.Body, func(node ast.Node) bool {
		switch each := node.(type) {
		case *ast.AssignStmt:
			if len(each.Lhs) == len(each.Rhs) {
				for i, target := range each.Lhs {
					alias(target, sources(each.Rhs[i], aliases))
				}
			}
		case *ast.RangeStmt:
			if each.Value != nil {
				alias(each.Value, sources(each.X, aliases))
			}
		case *ast.CallExpr:
			var targets []string
			switch called := each.Fun.(type) {
			case *ast.Ident:
				targets = []string{called.Name}
			case *ast.SelectorExpr:
				if owner, ok := called.X.(*ast.Ident); ok && owner.Name == "native" {
					return true
				}
				for name := range flow.functions {
					if strings.HasSuffix(name, "."+called.Sel.Name) {
						targets = append(targets, name)
					}
				}
				if len(targets) > 1 {
					return true
				}
			}
			for i, argument := range each.Args {
				for _, target := range targets {
					for name := range sources(argument, aliases) {
						switch {
						case target == "checkModes" && i > 0:
							direct[name], checked[name] = true, true
						case flow.checked[target][i]:
							checked[name] = true
						case strings.HasPrefix(target, "native") && target != "nativeEphemerisSourceRef" && target != "nativeSource":
							converted[name] = true
						}
					}
				}
			}
		}
		return true
	})
	for name := range converted {
		if !direct[name] {
			delete(checked, name)
		}
	}
	return checked
}

// unchecked returns the options with modes that an exported function takes
// without a way to checkModes.
func (flow *optionFlow) unchecked() []string {
	for changed := true; changed; {
		changed = false
		for name, function := range flow.functions {
			checked := flow.checkedParameters(function)
			for i, each := range parameters(function) {
				if checked[each.name] && !flow.checked[name][i] {
					if flow.checked[name] == nil {
						flow.checked[name] = map[int]bool{}
					}
					flow.checked[name][i], changed = true, true
				}
			}
		}
	}
	var missing []string
	for name, function := range flow.functions {
		// Equal compares two values and solves nothing.
		if !function.Name.IsExported() || function.Name.Name == "Equal" {
			continue
		}
		for i, each := range parameters(function) {
			if flow.hasModes(each.kind, map[string]bool{}) && !flow.checked[name][i] {
				missing = append(missing, name+"("+each.name+" "+each.kind+")")
			}
		}
	}
	sort.Strings(missing)
	return missing
}

func TestFunctionsCheckTheModesOfTheirOptions(t *testing.T) {
	for _, each := range parsePackage(t).unchecked() {
		// ComputeAllanDeviations checks the input that NewAllanInput builds.
		if each == "NewAllanInput(options AllanOptions)" {
			continue
		}
		t.Errorf("%s does not reach checkModes", each)
	}
}
