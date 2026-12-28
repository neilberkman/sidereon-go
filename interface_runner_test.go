//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon_test

import (
	"encoding/json"
	"math"
	"slices"
	"strings"
	"testing"
)

// TestInterfaceRunnerFindsEachDisagreement checks the runner with made-up calls.
func TestInterfaceRunnerFindsEachDisagreement(t *testing.T) {
	adapters := map[string]caseAdapter{
		"values": func(in, options *members) map[string]any {
			return map[string]any{"x": in.float("x"), "n": int64(3), "on": options.has("on") && options.on("on"),
				"list": []string{"G01"}, "none": nil, "set": map[string]any{"a": []float64{1}}}
		},
		"refuse": func(in, _ *members) map[string]any { return map[string]any{"x": in.float("missing")} },
		"reject": func(in, _ *members) map[string]any {
			in.float("x")
			refuse(refusal{"parse", "", "x"})
			return nil
		},
		"missing": nil,
	}
	read := func(text string) interfaceCase {
		var one interfaceCase
		decoder := json.NewDecoder(strings.NewReader(text))
		decoder.UseNumber()
		if err := decoder.Decode(&one); err != nil {
			t.Fatal(err)
		}
		return one
	}
	good := `{"id":"a","call":"values","input":{"x":1.5},"options":{"on":true},"expect":{"values":{"x":"f64:3ff8000000000000","n":3,"on":true,"list":["G01"],"none":null,"set":{"a":["f64:3ff0000000000000"]}}}}`
	for name, test := range map[string]struct {
		text       string
		exceptions [][]string
		want       []string
	}{
		"agreement":                     {good, nil, nil},
		"bits":                          {strings.Replace(good, "3ff8000000000000", "3ff8000000000001", 1), nil, []string{"a: x: 1.5"}},
		"float as number":               {strings.Replace(good, `"f64:3ff8000000000000"`, "1.5", 1), nil, []string{"a: x: 1.5"}},
		"integer":                       {strings.Replace(good, `"n":3`, `"n":4`, 1), nil, []string{"a: n: 3, want 4"}},
		"boolean":                       {strings.Replace(good, `"on":true,"list"`, `"on":false,"list"`, 1), nil, []string{"a: on: true, want false"}},
		"list":                          {strings.Replace(good, `["G01"]`, `["G01","G02"]`, 1), nil, []string{"a: list: 1 members"}},
		"null":                          {strings.Replace(good, `"none":null`, `"none":1`, 1), nil, []string{"a: none: "}},
		"nested":                        {strings.Replace(good, `["f64:3ff0000000000000"]`, `null`, 1), nil, []string{"a: set: a: "}},
		"not returned":                  {strings.Replace(good, `"none"`, `"other"`, 1), nil, []string{"a: other: the package does not return it"}},
		"excepted":                      {strings.Replace(good, `"none"`, `"other"`, 1), [][]string{{"a", "other", "why"}}, nil},
		"not needed":                    {good, [][]string{{"a", "x", "why"}}, []string{"a: the exception for x is not needed"}},
		"unknown case":                  {good, [][]string{{"b", "x", "why"}}, []string{"b: the exception for x is not needed"}},
		"no reason":                     {strings.Replace(good, `"none"`, `"other"`, 1), [][]string{{"a", "other", " "}}, []string{"a: the exception for other has no reason"}},
		"unread option":                 {strings.Replace(good, `{"on":true}`, `{"on":true,"off":true}`, 1), nil, []string{"a: input: the adapter does not read options.off"}},
		"unread option of a refusal":    {`{"id":"a","call":"reject","input":{"x":1},"options":{"off":true},"expect":{"error":{"kind":"parse"}}}`, nil, []string{"a: input: the adapter does not read options.off"}},
		"unread input of a refusal":     {`{"id":"a","call":"reject","input":{"x":1,"y":2},"expect":{"error":{"kind":"parse"}}}`, nil, []string{"a: input: the adapter does not read input.y"}},
		"refusal":                       {`{"id":"a","call":"reject","input":{"x":1},"expect":{"error":{"kind":"parse"}}}`, nil, nil},
		"unread beside a missing input": {`{"id":"a","call":"refuse","input":{"y":1},"expect":{"error":{"kind":"invalid_input"}}}`, nil, []string{"a: input: the adapter does not read input.y"}},
		"unknown call":                  {strings.Replace(good, `"values"`, `"nothing"`, 1), nil, []string{"a: unknown call nothing"}},
		"no function":                   {strings.Replace(good, `"values"`, `"missing"`, 1), nil, []string{"a: the package has no function"}},
		"no function, excepted": {strings.Replace(good, `"values"`, `"missing"`, 1),
			[][]string{{"a", "call", "why"}}, nil},
		"refused":        {`{"id":"a","call":"refuse","input":{},"expect":{"values":{"x":1}}}`, nil, []string{"a: error: refused with"}},
		"accepted":       {`{"id":"a","call":"values","input":{"x":1},"expect":{"error":{"kind":"parse"}}}`, nil, []string{"a: error: accepted"}},
		"expected error": {`{"id":"a","call":"refuse","input":{},"expect":{"error":{"kind":"invalid_input","field":"missing"}}}`, nil, nil},
		"other kind":     {`{"id":"a","call":"refuse","input":{},"expect":{"error":{"kind":"parse"}}}`, nil, []string{"a: error: invalid_input"}},
		"other field":    {`{"id":"a","call":"refuse","input":{},"expect":{"error":{"kind":"invalid_input","field":"x"}}}`, nil, []string{"a: error: invalid_input"}},
	} {
		problems, _ := runCases("", []interfaceCase{read(test.text)}, test.exceptions, adapters)
		if !slices.EqualFunc(problems, test.want, strings.HasPrefix) {
			t.Errorf("%s: %q, want %q", name, problems, test.want)
		}
	}
	if problems, ran := runCases("", nil, nil, adapters); ran != 0 || len(problems) != 1 {
		t.Errorf("no cases: %q", problems)
	}
	if value := number("x", "f64:8000000000000000"); value != 0 || !math.Signbit(value) {
		t.Errorf("negative zero = %v", value)
	}
}
