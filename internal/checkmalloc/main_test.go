package main

import (
	"os"
	"path/filepath"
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
			_, findings, err := check(directory)
			if err != nil {
				t.Fatal(err)
			}
			if (tc.want == "") != (len(findings) == 0) || !strings.Contains(strings.Join(findings, "\n"), tc.want) {
				t.Fatalf("findings = %q, want %q", findings, tc.want)
			}
		})
	}
}
