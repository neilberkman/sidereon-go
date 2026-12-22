package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheck(t *testing.T) {
	const helpers = "package sample\n\nimport \"C\"\n\nfunc free([]int) {}\nfunc fill(*[]int) {}\nfunc one(int) {}\n"
	for _, tc := range []struct {
		name, body, want string
	}{
		{"appended later", "var a []int; defer free(a); a = append(a, 1)", "takes a"},
		{"filled through its address", "var a []int; defer free(a); fill(&a)", "takes a"},
		{"changed in a literal", "var a []int; defer free(a); func() { a = nil }()", "takes a"},
		{"part of an expression", "var a []int; defer one(len(a)); a = append(a, 1)", "takes a"},
		{"in a literal", "var a []int; defer func() { free(a) }(); a = append(a, 1)", ""},
		{"address", "var a []int; defer fill(&a); a = append(a, 1)", ""},
		{"set before", "var a []int; a = append(a, 1); defer free(a)", ""},
		{"elements set later", "a := make([]int, 1); defer free(a); a[0] = 1", ""},
		{"another variable of that name", "var a []int; defer free(a); { a := 1; a = 2; one(a) }", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			directory := t.TempDir()
			source := helpers + "\nfunc sample() { " + tc.body + " }\n"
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
