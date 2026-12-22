package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCheck(t *testing.T) {
	for _, tc := range []struct {
		name, preamble, body, want string
	}{
		{"malloc", "", "p := C.malloc(8); _ = p", "sample.go:6: C.malloc returns"},
		{"as a value", "", "allocate := C.malloc; _ = allocate", "C.malloc returns"},
		{"in a literal", "", "func() { _ = C.realloc(nil, 8) }()", "C.realloc returns"},
		{"in the preamble", "static void *block(void) {\n\treturn malloc (8);\n}", "_ = C.block()", "sample.go:5: malloc returns"},
		{"in a macro", "#define ALLOCATE malloc", "_ = C.calloc(1, 8)", "sample.go:4: malloc returns"},
		{"named in a comment", "#include <malloc.h>\n// not malloc(8)\nstatic const char *name = \"malloc\";", "_ = C.name", ""},
		{"calloc", "static void *block(void) { return calloc(1, 8); }", "_ = C.calloc(1, 8)", ""},
		{"copies", "", "_ = C.CBytes(nil); _ = C.CString(\"\")", ""},
		{"a method of that name", "", "var arena struct{ malloc func(int) }; arena.malloc(8)", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			directory := t.TempDir()
			source := "//go:build never\n\npackage sample\n/* " + tc.preamble + " */\nimport \"C\"\nfunc sample() { " + tc.body + " }\n"
			if err := os.WriteFile(filepath.Join(directory, "sample.go"), []byte(source), 0o600); err != nil {
				t.Fatal(err)
			}
			_, _, findings, err := check(directory)
			if err != nil {
				t.Fatal(err)
			}
			if (tc.want == "") != (len(findings) == 0) || !strings.Contains(strings.Join(findings, "\n"), tc.want) {
				t.Fatalf("findings = %q, want %q", findings, tc.want)
			}
		})
	}
}

func TestCheckReadsTheWholeModule(t *testing.T) {
	root := t.TempDir()
	write := func(name, source string) {
		t.Helper()
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(source), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("plain.go", "package sample\n")
	if _, _, _, err := check(root); err == nil {
		t.Fatal("a module without cgo files passed")
	}
	bad := "package other\nimport \"C\"\nvar _ = C.malloc\n"
	write("internal/other/other.go", bad)
	write("internal/other/block.c", "/* one\ntwo */\nvoid *block(void) { return malloc(8); }\n")
	write("include/block.h", "static void *(*allocate)(size_t) = malloc;\n")
	for _, skipped := range []string{"testdata/a.go", "_old/a.go", ".cache/a.go", "target/a.go", "nested/a.go"} {
		write(skipped, bad)
	}
	write("nested/go.mod", "module nested\n")
	goFiles, others, findings, err := check(root)
	if err != nil {
		t.Fatal(err)
	}
	const rest = " returns memory that is not zeroed: use calloc"
	want := []string{
		filepath.FromSlash("include/block.h") + ":1: malloc" + rest,
		filepath.FromSlash("internal/other/block.c") + ":3: malloc" + rest,
		filepath.FromSlash("internal/other/other.go") + ":3: C.malloc" + rest,
	}
	if goFiles != 1 || others != 2 || !slices.Equal(findings, want) {
		t.Fatalf("files %d and %d, findings %q", goFiles, others, findings)
	}
}
