// Command checkmalloc finds native allocations whose memory is not zeroed.
//
// A Go assignment to a pointer field also reads the old value of that field
// while the garbage collector marks. In memory from malloc the old value can be
// the address of a Go object that is gone, and the runtime then stops with
// "found bad pointer in Go heap". The cgo documentation asks for zeroed memory
// here. The module therefore allocates with C.calloc only, whatever the memory
// holds, so that no type has to be examined.
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// unzeroed are the C functions that return memory with old content. C.CBytes
// and C.CString fill what they allocate.
var unzeroed = map[string]bool{
	"malloc": true, "realloc": true, "reallocarray": true, "aligned_alloc": true,
	"posix_memalign": true, "memalign": true, "valloc": true, "pvalloc": true, "_aligned_malloc": true,
}

var preambleCall = regexp.MustCompile(`\b(\w+)\s*\(`)

func main() {
	directories := os.Args[1:]
	if len(directories) == 0 {
		fmt.Fprintln(os.Stderr, "usage: checkmalloc <directory>...")
		os.Exit(2)
	}
	files, failed := 0, false
	for _, directory := range directories {
		count, findings, err := check(directory)
		if err != nil {
			fmt.Fprintf(os.Stderr, "checkmalloc: %v\n", err)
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
	fmt.Printf("native allocations: %d files, all zeroed\n", files)
}

// check reports the uses of an allocator that does not zero in a directory's Go
// files, whatever their build constraints, and in their cgo preambles.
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
		file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
		if err != nil {
			return 0, nil, err
		}
		report := func(position token.Pos, line int, name string) {
			at := fset.Position(position)
			findings = append(findings, fmt.Sprintf("%s:%d: %s returns memory that is not zeroed: use calloc",
				strings.TrimPrefix(at.Filename, "./"), at.Line+line, name))
		}
		ast.Inspect(file, func(node ast.Node) bool {
			switch value := node.(type) {
			case *ast.GenDecl:
				for _, specification := range value.Specs {
					imported, ok := specification.(*ast.ImportSpec)
					if !ok {
						continue
					}
					if name, err := strconv.Unquote(imported.Path.Value); err != nil || name != "C" {
						continue
					}
					for _, group := range []*ast.CommentGroup{value.Doc, imported.Doc} {
						if group == nil {
							continue
						}
						for _, comment := range group.List {
							for line, text := range strings.Split(comment.Text, "\n") {
								for _, call := range preambleCall.FindAllStringSubmatch(text, -1) {
									if unzeroed[call[1]] {
										report(comment.Pos(), line, call[1])
									}
								}
							}
						}
					}
				}
			case *ast.SelectorExpr:
				if identifier, ok := value.X.(*ast.Ident); ok && identifier.Name == "C" && unzeroed[value.Sel.Name] {
					report(value.Pos(), 0, "C."+value.Sel.Name)
				}
			}
			return true
		})
	}
	sort.Strings(findings)
	return len(paths), findings, nil
}
