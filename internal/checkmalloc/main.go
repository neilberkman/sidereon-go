// Command checkmalloc finds native allocations whose memory is not zeroed.
//
// A Go assignment to a pointer field also reads the old value of that field
// while the garbage collector marks. In memory from malloc the old value can be
// the address of a Go object that is gone, and the runtime then stops with
// "found bad pointer in Go heap". The cgo documentation asks for zeroed memory
// here. The module therefore allocates with calloc only, whatever the memory
// holds, so that no type has to be examined.
//
// The command reads every Go file of the module that imports "C", whatever its
// build constraints, and every C source and header.
package main

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// unzeroed are the C functions that return memory with old content. C.CBytes
// and C.CString fill what they allocate.
var unzeroed = map[string]bool{
	"malloc": true, "realloc": true, "reallocarray": true, "aligned_alloc": true,
	"posix_memalign": true, "memalign": true, "valloc": true, "pvalloc": true, "_aligned_malloc": true,
}

// cFiles are the extensions of the files cgo compiles or includes.
var cFiles = map[string]bool{
	".c": true, ".cc": true, ".cpp": true, ".cxx": true, ".m": true,
	".h": true, ".hh": true, ".hpp": true, ".hxx": true,
}

var (
	// notCode are the parts of C source that name no function: comments,
	// literals and include directives.
	notCode = regexp.MustCompile(`(?s)/\*.*?\*/|//[^\n]*|"(?:\\.|[^"\\\n])*"|'(?:\\.|[^'\\\n])*'|(?m:^[ \t]*#[ \t]*include[^\n]*)`)
	word    = regexp.MustCompile(`\w+`)
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: checkmalloc <module directory>")
		os.Exit(2)
	}
	goFiles, others, findings, err := check(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "checkmalloc: %v\n", err)
		os.Exit(1)
	}
	for _, finding := range findings {
		fmt.Fprintln(os.Stderr, finding)
	}
	if len(findings) != 0 {
		os.Exit(1)
	}
	fmt.Printf("native allocations: %d cgo files and %d C files, all zeroed\n", goFiles, others)
}

// check reports the uses of an allocator that does not zero below root, and
// counts the cgo and C files read. Like the go command it leaves out testdata,
// other modules, and names that start with a dot or an underscore. Build output
// in target directories is left out too.
func check(root string) (goFiles, others int, findings []string, err error) {
	report := func(path string, line int, name string) {
		if relative, err := filepath.Rel(root, path); err == nil {
			path = relative
		}
		findings = append(findings, fmt.Sprintf("%s:%d: %s returns memory that is not zeroed: use calloc", path, line, name))
	}
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := entry.Name()
		if entry.IsDir() {
			if path == root {
				return nil
			}
			if name == "testdata" || name == "target" || name[0] == '.' || name[0] == '_' {
				return filepath.SkipDir
			}
			if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil {
				return filepath.SkipDir
			}
			return nil
		}
		switch extension := filepath.Ext(name); {
		case extension == ".go":
			cgo, err := checkGo(path, report)
			if cgo {
				goFiles++
			}
			return err
		case cFiles[extension]:
			source, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			others++
			checkC(string(source), func(line int, name string) { report(path, line, name) })
		}
		return nil
	})
	if err == nil && goFiles == 0 {
		err = errors.New("no Go file imports \"C\"")
	}
	return goFiles, others, findings, err
}

// checkGo examines a Go file and its cgo preamble, and tells whether it imports
// "C".
func checkGo(path string, report func(path string, line int, name string)) (bool, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		return false, err
	}
	cgo := false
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
				cgo = true
				for _, group := range []*ast.CommentGroup{value.Doc, imported.Doc} {
					if group == nil {
						continue
					}
					for _, comment := range group.List {
						text := strings.TrimSuffix(comment.Text[2:], "*/")
						first := fset.PositionFor(comment.Pos(), false).Line
						checkC(text, func(line int, name string) { report(path, first+line-1, name) })
					}
				}
			}
		case *ast.SelectorExpr:
			if identifier, ok := value.X.(*ast.Ident); ok && identifier.Name == "C" && unzeroed[value.Sel.Name] {
				report(path, fset.PositionFor(value.Pos(), false).Line, "C."+value.Sel.Name)
			}
		}
		return true
	})
	return cgo, nil
}

// checkC reports the names of the allocators in C source, called or not, since
// a macro or a function pointer can stand for one.
func checkC(source string, report func(line int, name string)) {
	code := notCode.ReplaceAllStringFunc(source, func(text string) string {
		return " " + strings.Repeat("\n", strings.Count(text, "\n"))
	})
	for index, text := range strings.Split(code, "\n") {
		for _, name := range word.FindAllString(text, -1) {
			if unzeroed[name] {
				report(index+1, name)
			}
		}
	}
}
