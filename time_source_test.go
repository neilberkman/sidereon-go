package sidereon

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// The native library converts between time representations. The tests in this
// file read the Go sources and refuse the constants and forms of a conversion
// written out in Go: the length of a day or week, epochs as Julian dates or
// second counts, steps of 1e6 and 1e9, the count of a time.Time split into its
// parts, and arithmetic on the parts of a two-part Julian date.

// allowedTimeSource gives the reason for each line that may hold such a form.
// An entry whose line is gone is an error.
var allowedTimeSource = map[[2]string]string{
	{"catalog.go", "if when.Nanosecond() != 0 {"}:                                                                                            "rounds up to a whole second of the same clock",
	{"catalog.go", "when = when.Add(time.Second - time.Duration(when.Nanosecond()))"}:                                                        "rounds up to a whole second of the same clock",
	{"time_convert.go", "v, err := native.InstantFromUTCUnixTime(uint32(target), value.Unix(), uint32(value.Nanosecond()))"}:                 "both fields of the Go time go to the library as they are",
	{"time_convert.go", "v, err := native.TimeScalesFromUTCUnixTime(value.Unix(), uint32(value.Nanosecond()))"}:                              "both fields of the Go time go to the library as they are",
	{"internal/native/time_convert_cgo.go", "C.SIDEREON_TIME_SCALE_UTC, C.int64_t(value.Unix()), C.uint32_t(value.Nanosecond()), &instant,"}: "both fields of the Go time go to the library as they are",
	{"internal/native/time_formats_types.go", "GPSEpochJDValue  float64 = 2444244.5"}:                                                        "public constant of the C header",
	{"internal/native/time_formats_types.go", "GPSEpochMJDValue int64   = 44244"}:                                                            "public constant of the C header",
	{"internal/native/time_formats_types.go", "GPSEpochJDNValue int64   = 2444245"}:                                                          "public constant of the C header",
	{"internal/native/time_formats_types.go", "CCSDSEpochJDValue            float64 = 2436204.5"}:                                            "public constant of the C header",
}

// timeConstants are numbers that a conversion needs and nothing else does.
var timeConstants = map[string]string{
	"86400": "length of a day", "604800": "length of a week",
	"86400000": "length of a day", "86400000000": "length of a day", "86400000000000": "length of a day",
	"51544": "Modified Julian date of J2000", "51544.5": "Modified Julian date of J2000", "51545": "Modified Julian date of J2000",
	"40587": "Modified Julian date of the Unix epoch", "44244": "Modified Julian date of the GPS epoch",
	"946728000": "J2000 in Unix seconds", "946727935": "J2000 in Unix seconds",
	"315964800": "GPS epoch in Unix seconds", "630763200": "J2000 in GPS seconds",
	"719162": "days before the Unix epoch", "719163": "days before the Unix epoch",
}

var (
	datePartName  = regexp.MustCompile(`^(?i:.*(jd|julian)(whole|fraction)|(ut1|tt|tdb)fraction)$`)
	goTimeCounter = map[string]bool{"Unix": true, "UnixNano": true, "UnixMicro": true, "UnixMilli": true, "Nanosecond": true, "YearDay": true}
)

func timeLiteral(node ast.Expr, names map[string]constant.Value) constant.Value {
	switch value := node.(type) {
	case *ast.ParenExpr:
		return timeLiteral(value.X, names)
	case *ast.CallExpr: // a conversion such as float64(1e6)
		if name, ok := value.Fun.(*ast.Ident); ok && len(value.Args) == 1 && regexp.MustCompile(`^(u?int|float)\d*$`).MatchString(name.Name) {
			return timeLiteral(value.Args[0], names)
		}
	case *ast.Ident:
		return names[value.Name]
	case *ast.BasicLit:
		if value.Kind == token.INT || value.Kind == token.FLOAT {
			return constant.ToFloat(constant.MakeFromLiteral(value.Value, value.Kind, 0))
		}
	}
	return nil
}

func isUnitStep(value constant.Value) bool {
	if value == nil {
		return false
	}
	for _, step := range []string{"1e6", "1e9", "1e-6", "1e-9"} {
		if constant.Compare(value, token.EQL, constant.MakeFromLiteral(step, token.FLOAT, 0)) {
			return true
		}
	}
	return false
}

// numericConstants collects the named constants of a file, so that a step
// hidden behind a name is found.
func numericConstants(file *ast.File) map[string]constant.Value {
	names := map[string]constant.Value{}
	ast.Inspect(file, func(node ast.Node) bool {
		spec, ok := node.(*ast.ValueSpec)
		if !ok {
			return true
		}
		for i, name := range spec.Names {
			if i < len(spec.Values) {
				if value := timeLiteral(spec.Values[i], nil); value != nil {
					names[name.Name] = value
				}
			}
		}
		return true
	})
	return names
}

func partOfDate(node ast.Expr) bool {
	switch value := node.(type) {
	case *ast.ParenExpr:
		return partOfDate(value.X)
	case *ast.Ident:
		return datePartName.MatchString(value.Name)
	case *ast.SelectorExpr:
		if value.Sel.Name == "Whole" || value.Sel.Name == "Fraction" {
			return true
		}
		return datePartName.MatchString(value.Sel.Name)
	}
	return false
}

type timeFinding struct {
	line int
	form string
	text string
}

func timeFindings(source []byte) ([]timeFinding, error) {
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, "source.go", source, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	lines, names, seen := strings.Split(string(source), "\n"), numericConstants(file), map[timeFinding]bool{}
	add := func(node ast.Node, form string) {
		line := files.Position(node.Pos()).Line
		seen[timeFinding{line, form, strings.TrimSpace(lines[line-1])}] = true
	}
	ast.Inspect(file, func(node ast.Node) bool {
		switch value := node.(type) {
		case *ast.BasicLit:
			number := timeLiteral(value, nil)
			if number == nil {
				return true
			}
			if form := timeConstants[number.ExactString()]; form != "" {
				add(value, form)
			}
			if quotient, exact := constant.Float64Val(number); exact {
				if form := timeConstants[fmt.Sprint(quotient)]; form != "" {
					add(value, form)
				}
				// 1957 to 2100; a multiple of a half is a day boundary or noon.
				if quotient >= 2.4e6 && quotient < 2.5e6 && quotient*2 == float64(int64(quotient*2)) {
					add(value, "Julian date")
				}
			}
		case *ast.BinaryExpr:
			switch value.Op {
			case token.MUL, token.QUO, token.REM:
				if isUnitStep(timeLiteral(value.X, names)) || isUnitStep(timeLiteral(value.Y, names)) {
					add(value, "step of 1e6 or 1e9")
				}
				fallthrough
			case token.ADD, token.SUB:
				if partOfDate(value.X) || partOfDate(value.Y) {
					add(value, "arithmetic on a two-part date")
				}
			}
		case *ast.AssignStmt:
			switch value.Tok {
			case token.MUL_ASSIGN, token.QUO_ASSIGN, token.REM_ASSIGN:
				if isUnitStep(timeLiteral(value.Rhs[0], names)) {
					add(value, "step of 1e6 or 1e9")
				}
				fallthrough
			case token.ADD_ASSIGN, token.SUB_ASSIGN:
				if partOfDate(value.Lhs[0]) || partOfDate(value.Rhs[0]) {
					add(value, "arithmetic on a two-part date")
				}
			}
		case *ast.CallExpr:
			if method, ok := value.Fun.(*ast.SelectorExpr); ok && len(value.Args) == 0 && goTimeCounter[method.Sel.Name] {
				add(method.Sel, "count of a Go time")
			}
		}
		return true
	})
	result := make([]timeFinding, 0, len(seen))
	for finding := range seen {
		result = append(result, finding)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].line < result[j].line || result[i].line == result[j].line && result[i].form < result[j].form
	})
	return result, nil
}

func TestTimeConversionsAreNotWrittenInGo(t *testing.T) {
	used, count := map[[2]string]bool{}, 0
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if name := entry.Name(); path != "." && (strings.HasPrefix(name, ".") || name == "testdata" || name == "third_party_source") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		count++
		found, err := timeFindings(source)
		if err != nil {
			return err
		}
		for _, finding := range found {
			key := [2]string{filepath.ToSlash(path), finding.text}
			if allowedTimeSource[key] != "" {
				used[key] = true
				continue
			}
			t.Errorf("%s:%d: %s: %s", key[0], finding.line, finding.form, finding.text)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if count < 100 {
		t.Fatalf("read only %d sources", count)
	}
	for key := range allowedTimeSource {
		if !used[key] {
			t.Errorf("%s: the allowed line is gone: %s", key[0], key[1])
		}
	}
	if t.Failed() {
		t.Log("convert times with the native library, or add the line with its reason to allowedTimeSource")
	}
}

func TestTimeConversionCheckFindsPlantedCases(t *testing.T) {
	planted := []string{
		"_ = seconds / 86_400.0",
		"_ = seconds % 86400",
		"_ = days * 604800",
		"_ = jd - 2451545.0",
		"_ = (jd - 2440587.5) * factor",
		"_ = mjd + 2_400_000.5",
		"_ = mjd - 51544.5",
		"_ = seconds + 946_728_000",
		"_ = unix - 315964800",
		"_ = float64(us) / 1e6",
		"_ = float64(us) * 1.0e-6",
		"_ = seconds * 1_000_000",
		"_ = seconds * int64(1_000_000_000)",
		"seconds *= 1e9",
		"const perSecond = int64(1_000_000)\n_ = seconds * perSecond",
		"_ = value.Unix()",
		"_ = value.UnixNano()",
		"_ = value.Nanosecond() / 1_000",
		"_ = value.YearDay()",
		"_ = date.Whole + date.Fraction",
		"_ = 0.5 + epoch.JulianWhole",
		"_ = scales.TTFraction * day",
		"jdFraction -= 0.5",
	}
	for _, code := range planted {
		found, err := timeFindings([]byte("package p\nfunc f() {\n" + code + "\n}\n"))
		if err != nil {
			t.Fatal(err)
		}
		if len(found) == 0 {
			t.Errorf("not recognized: %s", code)
		}
	}
	for _, code := range []string{
		"// a day has 86400 s",
		`_ = "2451545.0"`,
		"const maxEpochs = 1_000_000",
		"_ = tolerance < 1e-6",
		"_ = time.UnixMicro(count)",
		"_ = pair{date.Whole, date.Fraction}",
		"_ = angle * 1e-3",
	} {
		found, err := timeFindings([]byte("package p\nfunc f() {\n" + code + "\n}\n"))
		if err != nil {
			t.Fatal(err)
		}
		if len(found) != 0 {
			t.Errorf("wrongly reported: %s: %v", code, found)
		}
	}
}
