package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestUnreachedFunctionsAreThoseWithoutAPublicCaller(t *testing.T) {
	root := t.TempDir()
	for name, content := range map[string]string{
		"public.go": `package p
import "p/internal/native"
var table = native.Table()
func Open() *Handle { return wrap(native.Open()) }
func wrap(h *native.Handle) *Handle { return &Handle{h} }
type Handle struct{ inner *native.Handle }
func (h *Handle) Value() int { return h.inner.Read() }
func (h *Handle) hidden() { native.Hidden() }
`,
		"public_test.go": "package p\nfunc OnlyInTests() { native.Tested() }\n",
		"internal/native/native.go": `package native
type Handle struct{}
func init() { C.sidereon_start() }
func Table() int { return int(C.sidereon_table()) }
func Open() *Handle { C.sidereon_open(); release(); return nil }
func release() { C.sidereon_free() }
func (h *Handle) Read() int { return int(C.sidereon_read()) }
func (h *Handle) Never() { C.sidereon_never() }
func Hidden() { C.sidereon_hidden() }
func Tested() { C.sidereon_tested() }
`,
	} {
		file := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := unreachedFunctions(root)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"sidereon_hidden", "sidereon_never", "sidereon_tested"}; !slices.Equal(got, want) {
		t.Fatalf("unreached functions %q, want %q", got, want)
	}
}
