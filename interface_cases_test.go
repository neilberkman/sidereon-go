//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"sidereon.dev/go/v4/internal/enginefiles"
)

// TestInterfaceCases runs the shared cases of the pinned engine. Each case names
// a call, and the adapter of that call uses the public package only.
func TestInterfaceCases(t *testing.T) {
	dir, err := enginefiles.Dir(".")
	if err != nil {
		t.Fatal(err)
	}
	exceptions, err := enginefiles.Table(filepath.Join("interface", "case-exceptions.tsv"), "case", "what", "reason")
	if err != nil {
		t.Fatal(err)
	}
	cases, err := readCases(dir)
	if err != nil {
		t.Fatal(err)
	}
	problems, ran := runCases(dir, cases, exceptions, caseAdapters)
	for _, problem := range problems {
		t.Error(problem)
	}
	t.Logf("%d of %d interface cases ran", ran, len(cases))
}

// interfaceCase is one file of the cases folder.
type interfaceCase struct {
	Format  int
	ID      string
	Feature string
	Title   string
	Call    string
	Input   map[string]any
	Options map[string]any
	Expect  struct {
		Values map[string]any
		Error  *struct{ Kind, Field string }
	}
}

func readCases(dir string) ([]interfaceCase, error) {
	var cases []interfaceCase
	err := filepath.WalkDir(filepath.Join(dir, "cases"), func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || filepath.Ext(path) != ".json" {
			return err
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		decoder := json.NewDecoder(bytes.NewReader(content))
		decoder.UseNumber()
		decoder.DisallowUnknownFields()
		var one interfaceCase
		if err := decoder.Decode(&one); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if one.Format != 1 || one.ID == "" || (len(one.Expect.Values) == 0) == (one.Expect.Error == nil) {
			return fmt.Errorf("%s is no case of format 1 with values or an error", path)
		}
		cases = append(cases, one)
		return nil
	})
	return cases, err
}

// caseAdapter makes the call of a case and returns its results by name.
type caseAdapter func(in, options *members) map[string]any

// refusal is a refused call: one of the kinds of CALLS.md and the input it names.
type refusal struct{ kind, field, text string }

func (r refusal) Error() string { return r.kind + " " + r.field + ": " + r.text }

// wholeCase stands in the column "what" of an exception for a case that the
// package has no function for.
const wholeCase = "call"

// runCases returns what does not agree and the number of cases that ran. An
// exception names a value, "error" or "call", and has to be needed.
func runCases(dir string, cases []interfaceCase, exceptions [][]string, adapters map[string]caseAdapter) ([]string, int) {
	var problems []string
	excepted, used := map[[2]string]bool{}, map[[2]string]bool{}
	for _, row := range exceptions {
		key := [2]string{row[0], row[1]}
		if excepted[key] {
			problems = append(problems, fmt.Sprintf("%s: the exception for %s stands twice", row[0], row[1]))
		}
		if strings.TrimSpace(row[2]) == "" {
			problems = append(problems, fmt.Sprintf("%s: the exception for %s has no reason", row[0], row[1]))
		}
		excepted[key] = true
	}
	if len(cases) == 0 {
		problems = append(problems, "there are no interface cases")
	}
	ran, seen := 0, map[string]bool{}
	read, unread := map[string]map[string]bool{}, []disagreement{}
	for _, one := range cases {
		if seen[one.ID] {
			problems = append(problems, one.ID+": the name stands twice")
		}
		seen[one.ID] = true
		adapter, known := adapters[one.Call]
		if !known {
			problems = append(problems, fmt.Sprintf("%s: unknown call %s", one.ID, one.Call))
			continue
		}
		whole := [2]string{one.ID, wholeCase}
		if adapter == nil {
			if used[whole] = excepted[whole]; !excepted[whole] {
				problems = append(problems, fmt.Sprintf("%s: the package has no function for %s", one.ID, one.Call))
			}
			continue
		}
		ran++
		found, run := checkCase(dir, one, adapter)
		names, missed := run.reads()
		if read[one.Call] == nil {
			read[one.Call] = map[string]bool{}
		}
		for _, name := range names {
			read[one.Call][name] = true
		}
		for _, name := range missed {
			if run.incomplete {
				unread = append(unread, disagreement{one.ID, one.Call, name})
			} else {
				found = append(found, disagreement{one.ID, "input", "the adapter does not read " + name})
			}
		}
		for _, one := range found {
			key := [2]string{one.id, one.what}
			if excepted[key] {
				used[key] = true
				continue
			}
			problems = append(problems, fmt.Sprintf("%s: %s: %s", one.id, one.what, one.text))
		}
	}
	// A call without a required input ends at that input. The members after it
	// have to be read in another case of the same call.
	for _, one := range unread {
		if !read[one.what][one.text] {
			problems = append(problems, fmt.Sprintf("%s: input: the adapter does not read %s", one.id, one.text))
		}
	}
	for _, row := range exceptions {
		if !used[[2]string{row[0], row[1]}] {
			problems = append(problems, fmt.Sprintf("%s: the exception for %s is not needed", row[0], row[1]))
		}
	}
	return problems, ran
}

type disagreement struct{ id, what, text string }

// checkCase makes one call and compares every stated result.
func checkCase(dir string, one interfaceCase, adapter caseAdapter) (found []disagreement, run *caseRun) {
	differs := func(what, format string, values ...any) {
		found = append(found, disagreement{one.ID, what, fmt.Sprintf(format, values...)})
	}
	run = &caseRun{dir: dir}
	in, options := newMembers(run, "input", one.Input), newMembers(run, "options", one.Options)
	got, err := callAdapter(adapter, in, options)
	if closeErr := run.close(); closeErr != nil {
		differs("error", "%v", closeErr)
	}
	want := one.Expect.Error
	switch {
	case err != nil && want == nil:
		differs("error", "refused with %v", err)
		return found, run
	case err == nil && want != nil:
		differs("error", "accepted, want %s %s", want.Kind, want.Field)
		return found, run
	case want != nil:
		if refused := classify(err); refused.kind != want.Kind || want.Field != "" && refused.field != want.Field {
			differs("error", "%s %q, want %s %q: %v", refused.kind, refused.field, want.Kind, want.Field, err)
		}
		return found, run
	}
	names := make([]string, 0, len(one.Expect.Values))
	for name := range one.Expect.Values {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		value, present := got[name]
		if !present {
			differs(name, "the package does not return it")
		} else if text := difference(value, one.Expect.Values[name]); text != "" {
			differs(name, "%s", text)
		}
	}
	return found, run
}

// callAdapter returns the error that an adapter ends with through must.
func callAdapter(adapter caseAdapter, in, options *members) (values map[string]any, err error) {
	defer func() {
		switch cause := recover().(type) {
		case nil:
		case refusedCall:
			err = cause.err
		default:
			panic(cause)
		}
	}()
	return adapter(in, options), nil
}

type refusedCall struct{ err error }

func refuse(err error) { panic(refusedCall{err}) }

// must returns the value of a call and ends the adapter with its error.
func must[T any](value T, err error) T {
	if err != nil {
		refuse(err)
	}
	return value
}

// difference compares a result with its expected value and returns "" when they
// agree. A float64 is compared by its bits.
func difference(got, want any) string {
	switch value := got.(type) {
	case nil:
		if want == nil {
			return ""
		}
	case float64:
		if text, ok := want.(string); ok && text == fmt.Sprintf("f64:%016x", math.Float64bits(value)) {
			return ""
		}
		return fmt.Sprintf("%v (f64:%016x), want %v", value, math.Float64bits(value), want)
	case bool, string:
		if got == want {
			return ""
		}
	case int64:
		if number, ok := want.(json.Number); ok && number.String() == strconv.FormatInt(value, 10) {
			return ""
		}
	case map[string]any:
		stated, ok := want.(map[string]any)
		if !ok || len(stated) != len(value) {
			break
		}
		for name, member := range value {
			expected, present := stated[name]
			if !present {
				return fmt.Sprintf("%s is not expected", name)
			}
			if text := difference(member, expected); text != "" {
				return name + ": " + text
			}
		}
		return ""
	default:
		list, stated := reflect.ValueOf(got), reflect.ValueOf(want)
		if list.Kind() != reflect.Slice && list.Kind() != reflect.Array {
			return fmt.Sprintf("the adapter returns a %T", got)
		}
		if want == nil || stated.Kind() != reflect.Slice {
			break
		}
		if list.Len() != stated.Len() {
			return fmt.Sprintf("%d members %v, want %d %v", list.Len(), got, stated.Len(), want)
		}
		for i := range list.Len() {
			if text := difference(list.Index(i).Interface(), stated.Index(i).Interface()); text != "" {
				return fmt.Sprintf("[%d] %s", i, text)
			}
		}
		return ""
	}
	return fmt.Sprintf("%v, want %v", got, want)
}

// caseRun holds what one case opened and which members it read. It is incomplete
// when the case leaves out a required input.
type caseRun struct {
	dir        string
	open       []io.Closer
	groups     []*members
	incomplete bool
}

func (r *caseRun) close() error {
	var errs []error
	for _, one := range slices.Backward(r.open) {
		errs = append(errs, one.Close())
	}
	return errors.Join(errs...)
}

// reads returns the names of the stated members that the adapter read and of
// those that it did not read.
func (r *caseRun) reads() (read, unread []string) {
	for _, group := range r.groups {
		for name := range group.values {
			if path := group.path + "." + name; group.read[name] {
				read = append(read, path)
			} else {
				unread = append(unread, path)
			}
		}
	}
	slices.Sort(unread)
	return read, slices.Compact(unread)
}

// closing keeps a product open until the end of the case.
func closing[T io.Closer](in *members, product T, err error) T {
	must(product, err)
	in.run.open = append(in.run.open, product)
	return product
}

// members gives access to the members of one object of a case.
type members struct {
	run    *caseRun
	path   string
	values map[string]any
	read   map[string]bool
}

func newMembers(run *caseRun, path string, values map[string]any) *members {
	group := &members{run: run, path: path, values: values, read: map[string]bool{}}
	run.groups = append(run.groups, group)
	return group
}

// has reports whether the case states the member.
func (m *members) has(name string) bool {
	_, stated := m.values[name]
	return stated
}

// need returns a member and refuses the call when it is not stated.
func (m *members) need(name string) any {
	if !m.has(name) {
		m.run.incomplete = true
		refuse(refusal{"invalid_input", name, "not stated"})
	}
	m.read[name] = true
	return m.values[name]
}

func asType[T any](name string, value any) T {
	typed, ok := value.(T)
	if !ok {
		panic(fmt.Sprintf("%s is a %T: %v", name, value, value))
	}
	return typed
}

func (m *members) text(name string) string { return asType[string](name, m.need(name)) }
func (m *members) on(name string) bool     { return asType[bool](name, m.need(name)) }
func (m *members) float(name string) float64 {
	return number(name, m.need(name))
}

func (m *members) integer(name string) int {
	value, err := strconv.Atoi(asType[json.Number](name, m.need(name)).String())
	if err != nil {
		panic(fmt.Sprintf("%s: %v", name, err))
	}
	return value
}

func (m *members) object(name string) *members {
	return newMembers(m.run, m.path+"."+name, asType[map[string]any](name, m.need(name)))
}

func (m *members) list(name string) []any { return asType[[]any](name, m.need(name)) }

func (m *members) objects(name string) []*members {
	rows := m.list(name)
	groups := make([]*members, len(rows))
	for i, row := range rows {
		groups[i] = newMembers(m.run, m.path+"."+name, asType[map[string]any](name, row))
	}
	return groups
}

// texts returns an empty list as one that is not nil.
func (m *members) texts(name string) []string {
	rows := m.list(name)
	values := make([]string, len(rows))
	for i, row := range rows {
		values[i] = asType[string](name, row)
	}
	return values
}

func (m *members) floats(name string) []float64 { return numbers(name, m.need(name)) }

func (m *members) triple(name string) [3]float64 { return [3]float64(m.floats(name)) }

func numbers(name string, value any) []float64 {
	rows := asType[[]any](name, value)
	values := make([]float64, len(rows))
	for i, row := range rows {
		values[i] = number(name, row)
	}
	return values
}

func number(name string, value any) float64 {
	if text, ok := value.(string); ok {
		hexadecimal, found := strings.CutPrefix(text, "f64:")
		bits, err := strconv.ParseUint(hexadecimal, 16, 64)
		if !found || len(hexadecimal) != 16 || err != nil {
			panic(fmt.Sprintf("%s: %q is no number", name, text))
		}
		return math.Float64frombits(bits)
	}
	parsed, err := asType[json.Number](name, value).Float64()
	if err != nil {
		panic(fmt.Sprintf("%s: %v", name, err))
	}
	return parsed
}

// content returns the bytes of a file or text member.
func (m *members) content(name string) []byte { return fileContent(m.object(name)) }

func fileContent(stated *members) []byte {
	if stated.has("text") {
		return []byte(stated.text("text"))
	}
	name := filepath.FromSlash(stated.text("file"))
	if !filepath.IsLocal(name) {
		panic(fmt.Sprintf("the file %q lies outside the folder", name))
	}
	return must(os.ReadFile(filepath.Join(stated.run.dir, name)))
}
