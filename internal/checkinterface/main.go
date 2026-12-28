// Command checkinterface compares interface/coverage.tsv with the features of the
// pinned engine and with the exported names of the public package.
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

	"sidereon.dev/go/v4/internal/enginefiles"
)

func main() {
	summary, problems, err := check(".")
	if err != nil {
		fmt.Fprintln(os.Stderr, "check-interface:", err)
		os.Exit(1)
	}
	if len(problems) != 0 {
		for _, problem := range problems {
			fmt.Fprintln(os.Stderr, problem)
		}
		fmt.Fprintf(os.Stderr, "check-interface: %d problems\n", len(problems))
		os.Exit(1)
	}
	fmt.Println(summary)
}

func check(root string) (string, []string, error) {
	dir, err := enginefiles.Dir(root)
	if err != nil {
		return "", nil, err
	}
	features, err := enginefiles.Table(filepath.Join(dir, "features.tsv"), "feature", "digest", "title", "items")
	if err != nil {
		return "", nil, err
	}
	if len(features) == 0 {
		return "", nil, fmt.Errorf("%s lists no feature", dir)
	}
	rows, err := enginefiles.Table(filepath.Join(root, "interface", "coverage.tsv"), "feature", "digest", "status", "names", "reason")
	if err != nil {
		return "", nil, err
	}
	names, err := exportedNames(root)
	if err != nil {
		return "", nil, err
	}
	problems, counts := compare(features, rows, names)
	return fmt.Sprintf("interface coverage: %d features; %d full, %d partial, %d absent",
		len(features), counts["full"], counts["partial"], counts["absent"]), problems, nil
}

// compare returns every row that does not agree with the features or the names,
// and the number of rows of each status.
func compare(features, rows [][]string, names map[string]bool) ([]string, map[string]int) {
	var problems []string
	problem := func(feature, format string, values ...any) {
		problems = append(problems, feature+": "+fmt.Sprintf(format, values...))
	}
	digests := make(map[string]string, len(features))
	for _, feature := range features {
		digests[feature[0]] = feature[1]
	}
	counts, seen, previous := map[string]int{}, map[string]bool{}, ""
	for _, row := range rows {
		feature, digest, status, stated, reason := row[0], row[1], row[2], strings.Fields(row[3]), strings.TrimSpace(row[4])
		if seen[feature] {
			problem(feature, "has more than one row")
			continue
		}
		seen[feature] = true
		if feature < previous {
			problem(feature, "stands after %s; the rows are sorted by feature", previous)
		}
		previous = feature
		counts[status]++
		switch current, known := digests[feature]; {
		case !known:
			problem(feature, "is no feature of the engine")
		case current != digest:
			problem(feature, "has changed in the engine; look at the row again and set the digest %s, not %s", current, digest)
		}
		switch status {
		case "full":
			if reason != "" {
				problem(feature, "is full and has a reason")
			}
		case "partial", "absent":
			if reason == "" {
				problem(feature, "is %s without a reason", status)
			}
		default:
			problem(feature, "has the unknown status %q", status)
		}
		if status != "absent" && len(stated) == 0 {
			problem(feature, "is %s and names nothing", status)
		}
		if status == "absent" && len(stated) != 0 {
			problem(feature, "is absent and names %s", strings.Join(stated, " "))
		}
		for _, name := range stated {
			if !names[name] {
				problem(feature, "names %s, which the package does not export", name)
			}
		}
	}
	for _, feature := range features {
		if !seen[feature[0]] {
			problem(feature[0], "has no row")
		}
	}
	return problems, counts
}

// exportedNames returns the exported functions, types, constants and variables of
// the package in root, and the exported methods and fields as Type.Name.
func exportedNames(root string) (map[string]bool, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	names := map[string]bool{}
	add := func(parts ...string) {
		if !slices.ContainsFunc(parts, func(part string) bool { return !ast.IsExported(part) }) {
			names[strings.Join(parts, ".")] = true
		}
	}
	set := token.NewFileSet()
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(set, filepath.Join(root, name), nil, 0)
		if err != nil {
			return nil, err
		}
		for _, declaration := range file.Decls {
			switch value := declaration.(type) {
			case *ast.FuncDecl:
				if value.Recv == nil {
					add(value.Name.Name)
				} else {
					add(typeName(value.Recv.List[0].Type), value.Name.Name)
				}
			case *ast.GenDecl:
				for _, spec := range value.Specs {
					switch spec := spec.(type) {
					case *ast.ValueSpec:
						for _, identifier := range spec.Names {
							add(identifier.Name)
						}
					case *ast.TypeSpec:
						add(spec.Name.Name)
						for _, member := range members(spec.Type) {
							add(spec.Name.Name, member)
						}
					}
				}
			}
		}
	}
	return names, nil
}

// typeName returns the name of a receiver type without pointer and type parameters.
func typeName(expression ast.Expr) string {
	switch value := expression.(type) {
	case *ast.StarExpr:
		return typeName(value.X)
	case *ast.IndexExpr:
		return typeName(value.X)
	case *ast.IndexListExpr:
		return typeName(value.X)
	case *ast.Ident:
		return value.Name
	}
	return ""
}

func members(expression ast.Expr) []string {
	var list *ast.FieldList
	switch value := expression.(type) {
	case *ast.StructType:
		list = value.Fields
	case *ast.InterfaceType:
		list = value.Methods
	default:
		return nil
	}
	var names []string
	for _, field := range list.List {
		for _, name := range field.Names {
			names = append(names, name.Name)
		}
	}
	return names
}
