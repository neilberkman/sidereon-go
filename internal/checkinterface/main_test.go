package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCompareFindsEachDisagreement(t *testing.T) {
	features := [][]string{{"a.one", "111", "", ""}, {"a.two", "222", "", ""}, {"b.three", "333", "", ""}}
	names := map[string]bool{"One": true, "Two.Run": true}
	full := []string{"a.one", "111", "full", "One", ""}
	partial := []string{"a.two", "222", "partial", "Two.Run One", "Not available yet: x."}
	absent := []string{"b.three", "333", "absent", "", "No such files here."}
	for name, test := range map[string]struct {
		rows [][]string
		want []string
	}{
		"agreement":        {[][]string{full, partial, absent}, nil},
		"no row":           {[][]string{full, partial}, []string{"b.three: has no row"}},
		"unknown feature":  {[][]string{full, partial, absent, {"c.x", "1", "full", "One", ""}}, []string{"c.x: is no feature"}},
		"digest":           {[][]string{{"a.one", "110", "full", "One", ""}, partial, absent}, []string{"a.one: has changed"}},
		"unknown name":     {[][]string{{"a.one", "111", "full", "Run", ""}, partial, absent}, []string{"a.one: names Run,"}},
		"no name":          {[][]string{{"a.one", "111", "full", "", ""}, partial, absent}, []string{"a.one: is full and names nothing"}},
		"reason with full": {[][]string{{"a.one", "111", "full", "One", "x"}, partial, absent}, []string{"a.one: is full and has a reason"}},
		"partial, no reason": {[][]string{full, {"a.two", "222", "partial", "One", " "}, absent},
			[]string{"a.two: is partial without a reason"}},
		"absent, no reason": {[][]string{full, partial, {"b.three", "333", "absent", "", ""}}, []string{"b.three: is absent without a reason"}},
		"absent with name":  {[][]string{full, partial, {"b.three", "333", "absent", "One", "x"}}, []string{"b.three: is absent and names One"}},
		"status":            {[][]string{{"a.one", "111", "done", "One", ""}, partial, absent}, []string{`a.one: has the unknown status "done"`}},
		"twice":             {[][]string{full, full, partial, absent}, []string{"a.one: has more than one row"}},
		"order":             {[][]string{partial, full, absent}, []string{"a.one: stands after a.two"}},
	} {
		problems, _ := compare(features, test.rows, names)
		if !slices.EqualFunc(problems, test.want, strings.HasPrefix) {
			t.Errorf("%s: %q, want %q", name, problems, test.want)
		}
	}
}

func TestExportedNamesLeavesOutWhatIsNotPublic(t *testing.T) {
	root := t.TempDir()
	source := `package p
type A struct { X int; y int }
type b struct{ Z int }
type I interface { M() }
func (a *A) Run() {}
func (a A) stop() {}
func (b) Run() {}
func F() {}
func g() {}
const C, d = 1, 2
var V int
type G[T any] struct{}
func (*G[T]) Get() {}
`
	for name, content := range map[string]string{"p.go": source, "p_test.go": "package p\nfunc OnlyInTests() {}\n"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	names, err := exportedNames(root)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for name := range names {
		got = append(got, name)
	}
	slices.Sort(got)
	if want := []string{"A", "A.Run", "A.X", "C", "F", "G", "G.Get", "I", "I.M", "V"}; !slices.Equal(got, want) {
		t.Fatalf("exported names %q, want %q", got, want)
	}
}
