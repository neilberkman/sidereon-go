package sidereon

import (
	"go/ast"
	"go/constant"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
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
	{"catalog.go", "if when.Nanosecond() != 0 {"}:                                                                                                            "rounds up to a whole second of the same clock",
	{"catalog.go", "when = when.Add(time.Second - time.Duration(when.Nanosecond()))"}:                                                                        "rounds up to a whole second of the same clock",
	{"time_convert.go", "v, err := native.InstantFromUTCUnixTime(uint32(target), value.Unix(), uint32(value.Nanosecond()))"}:                                 "both fields of the Go time go to the library as they are",
	{"time_convert.go", "v, err := native.TimeScalesFromUTCUnixTime(value.Unix(), uint32(value.Nanosecond()))"}:                                              "both fields of the Go time go to the library as they are",
	{"time_tables.go", "scales, reason, err := native.TimeScalesFromUTCUnixTimeWithTables(value.Unix(), uint32(value.Nanosecond()), handle, permissiveUT1)"}: "both fields of the Go time go to the library as they are",
	{"omm_satellite.go", "value.EpochJ2000S = epochS + minutes*60.0"}:                                                                                        "the library returns the state at a count of minutes without its epoch",
	{"internal/native/time_convert_cgo.go", "C.SIDEREON_TIME_SCALE_UTC, C.int64_t(value.Unix()), C.uint32_t(value.Nanosecond()), &instant,"}:                 "both fields of the Go time go to the library as they are",
	{"internal/native/time_formats_types.go", "GPSEpochJDValue  float64 = 2444244.5"}:                                                                        "public constant of the C header",
	{"internal/native/time_formats_types.go", "GPSEpochMJDValue int64   = 44244"}:                                                                            "public constant of the C header",
	{"internal/native/time_formats_types.go", "GPSEpochJDNValue int64   = 2444245"}:                                                                          "public constant of the C header",
	{"internal/native/time_formats_types.go", "CCSDSEpochJDValue            float64 = 2436204.5"}:                                                            "public constant of the C header",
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
	"32.184": "TT minus TAI", "51.184": "TT minus GPS time",
}

// scaleOffsets are whole seconds between time scales. They are ordinary
// numbers, so they count only beside the name of a time scale.
var scaleOffsets = map[float64]bool{14: true, 18: true, 19: true, 33: true, 37: true}

var (
	datePartName  = regexp.MustCompile(`^(?i:.*(jd|julian)(whole|fraction)|(ut1|tt|tdb|day)?fraction|whole)$`)
	numberType    = regexp.MustCompile(`^(u?int|float)\d*$`)
	counterName   = regexp.MustCompile(`^(us|ns|ms|(?i:unix.*|.*(micros|nanos|millis|micro|nano|milli)(seconds)?))$|[a-z\d](US|NS|MS|Us|Ns|Ms)$`)
	scaleName     = regexp.MustCompile(`^(?i:(tai|tt|tdb|utc|gps|gpst|gst|bdt|glonasst|qzsst|unix)(s|sec|secs|seconds?|jd|time)?)$`)
	timeUnitName  = regexp.MustCompile(`^(?i:.*(minutes?|mins|hours?|seconds?|secs)|(minutes?|hours?|seconds?)(since|of|from|to|per).*)$`)
	goTimeCounter = map[string]bool{"Unix": true, "UnixNano": true, "UnixMicro": true, "UnixMilli": true, "Nanosecond": true, "YearDay": true}
)

func timeLiteral(node ast.Expr, names map[string]constant.Value) constant.Value {
	switch value := node.(type) {
	case *ast.ParenExpr:
		return timeLiteral(value.X, names)
	case *ast.CallExpr: // a conversion such as float64(1e6), or a power of ten
		if name, ok := value.Fun.(*ast.Ident); ok && len(value.Args) == 1 && numberType.MatchString(name.Name) {
			return timeLiteral(value.Args[0], names)
		}
		if function, ok := value.Fun.(*ast.SelectorExpr); ok && (function.Sel.Name == "Pow10" && len(value.Args) == 1 || function.Sel.Name == "Pow" && len(value.Args) == 2) {
			if function.Sel.Name == "Pow" {
				base := timeLiteral(value.Args[0], names)
				if base == nil || !constant.Compare(base, token.EQL, constant.MakeInt64(10)) {
					return nil
				}
			}
			if power := timeLiteral(value.Args[len(value.Args)-1], names); power != nil {
				return constant.ToFloat(constant.MakeFromLiteral("1e"+power.ExactString(), token.FLOAT, 0))
			}
		}
	case *ast.BinaryExpr:
		if factor, whole := constantFactor(value, names); whole {
			return factor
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

// constantFactor multiplies the constants of a chain of products and
// quotients. whole reports that the chain holds nothing else.
func constantFactor(node ast.Expr, names map[string]constant.Value) (factor constant.Value, whole bool) {
	one := constant.ToFloat(constant.MakeInt64(1))
	switch value := node.(type) {
	case *ast.ParenExpr:
		return constantFactor(value.X, names)
	case *ast.BinaryExpr:
		if value.Op != token.MUL && value.Op != token.QUO {
			return one, false
		}
		left, leftWhole := constantFactor(value.X, names)
		right, rightWhole := constantFactor(value.Y, names)
		if value.Op == token.QUO && constant.Sign(right) == 0 {
			return one, false
		}
		return constant.BinaryOp(left, value.Op, right), leftWhole && rightWhole
	}
	if value := timeLiteral(node, names); value != nil && value.Kind() != constant.Unknown {
		return value, true
	}
	return one, false
}

func timeConstant(value constant.Value) string {
	number, _ := constant.Float64Val(value)
	return timeConstants[strconv.FormatFloat(number, 'f', -1, 64)]
}

// named reports whether an identifier in the expression matches the pattern.
func named(node ast.Expr, pattern *regexp.Regexp) (found bool) {
	ast.Inspect(node, func(node ast.Node) bool {
		if name, ok := node.(*ast.Ident); ok && pattern.MatchString(name.Name) {
			found = true
		}
		return !found
	})
	return found
}

// countsTime reports whether the expression holds a name for minutes, hours or
// seconds of time. A unit of the time package, such as time.Minute, is none.
func countsTime(node ast.Expr) (found bool) {
	ast.Inspect(node, func(node ast.Node) bool {
		switch value := node.(type) {
		case *ast.SelectorExpr:
			if owner, ok := value.X.(*ast.Ident); ok && owner.Name == "time" {
				return false
			}
		case *ast.Ident:
			found = found || timeUnitName.MatchString(value.Name) && !strings.Contains(strings.ToLower(value.Name), "arc")
		}
		return !found
	})
	return found
}

// isMinuteStep reports the number of seconds, minutes or hours in a unit.
func isMinuteStep(value constant.Value) bool {
	number, _ := constant.Float64Val(value)
	for _, step := range []float64{24, 60, 1440, 3600} {
		if number == step || number == 1/step {
			return true
		}
	}
	return false
}

func isThousand(value constant.Value) bool {
	return value != nil && (constant.Compare(value, token.EQL, constant.MakeInt64(1000)) || constant.Compare(value, token.EQL, constant.MakeFromLiteral("1e-3", token.FLOAT, 0)))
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
			if form := timeConstant(number); form != "" {
				add(value, form)
			}
			if quotient, exact := constant.Float64Val(number); exact {
				// 1957 to 2100; a multiple of a half is a day boundary or noon.
				if quotient >= 2.4e6 && quotient < 2.5e6 && quotient*2 == float64(int64(quotient*2)) {
					add(value, "Julian date")
				}
			}
		case *ast.BinaryExpr:
			switch value.Op {
			case token.MUL, token.QUO, token.REM:
				left, right := timeLiteral(value.X, names), timeLiteral(value.Y, names)
				if isUnitStep(left) || isUnitStep(right) {
					add(value, "step of 1e6 or 1e9")
				}
				if isThousand(left) && named(value.Y, counterName) || isThousand(right) && named(value.X, counterName) {
					add(value, "step of 1000 on a count")
				}
				if factor, _ := constantFactor(value, names); constant.Sign(factor) != 0 {
					inverse := constant.BinaryOp(constant.ToFloat(constant.MakeInt64(1)), token.QUO, factor)
					if form := timeConstant(factor) + timeConstant(inverse); form != "" {
						add(value, form)
					} else if isUnitStep(factor) {
						add(value, "step of 1e6 or 1e9")
					} else if isMinuteStep(factor) && countsTime(value) {
						add(value, "step of 24 or 60 on a count of time")
					}
				}
				fallthrough
			case token.ADD, token.SUB:
				if partOfDate(value.X) || partOfDate(value.Y) {
					add(value, "arithmetic on a two-part date")
				}
				if value.Op == token.ADD || value.Op == token.SUB {
					for _, side := range [][2]ast.Expr{{value.X, value.Y}, {value.Y, value.X}} {
						if number := timeLiteral(side[0], names); number != nil && named(side[1], scaleName) {
							if offset, _ := constant.Float64Val(number); scaleOffsets[offset] {
								add(value, "seconds between time scales")
							}
						}
					}
				}
			}
		case *ast.AssignStmt:
			switch value.Tok {
			case token.MUL_ASSIGN, token.QUO_ASSIGN, token.REM_ASSIGN:
				right := timeLiteral(value.Rhs[0], names)
				if isUnitStep(right) {
					add(value, "step of 1e6 or 1e9")
				}
				if right != nil && timeConstant(right) != "" {
					add(value, timeConstant(right))
				}
				if isThousand(right) && named(value.Lhs[0], counterName) {
					add(value, "step of 1000 on a count")
				}
				if right != nil && isMinuteStep(right) && countsTime(value.Lhs[0]) {
					add(value, "step of 24 or 60 on a count of time")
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
			function, ok := value.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			switch function.Sel.Name {
			case "Seconds", "Milliseconds", "Microseconds", "Nanoseconds", "Hours":
				if inner, ok := function.X.(*ast.CallExpr); ok {
					if difference, ok := inner.Fun.(*ast.SelectorExpr); ok && (difference.Sel.Name == "Sub" || difference.Sel.Name == "Since") {
						add(function.Sel, "count since a Go time")
					}
				}
			case "Date":
				if len(value.Args) == 8 && timeLiteral(value.Args[0], names) != nil {
					add(value, "epoch as a Go time")
				}
			case "Mul64", "Div64", "Mul32", "Div32":
				for _, argument := range value.Args {
					if number := timeLiteral(argument, names); isUnitStep(number) || isThousand(number) {
						add(value, "step of 1000, 1e6 or 1e9")
					}
				}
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
		"_ = seconds / (24.0 * 3600.0)",
		"_ = hours * 60 * 60 * 24",
		"_ = 24 * hours * 60 * 60",
		"_ = seconds / 3600 / 24",
		"_ = weeks * 7 * 24 * 3600",
		"_ = us * 1_000",
		"_ = us / 1_000",
		"_ = unixMillis * 1e3",
		"_ = valueNS / 1000",
		"_ = seconds * 1000 * 1000",
		"us *= 1_000",
		"hi, lo := bits.Mul64(us, 1_000)",
		"_ = ns / int64(math.Pow(10, 9))",
		"_ = ns / int64(math.Pow10(9))",
		"_ = 8.64e4 * d",
		"_ = t - 9.46728e8",
		"_ = 2.451545e6 + x",
		"_ = 2.4515445e6 + x",
		"_ = tai + 32.184",
		"_ = gps - 51.184",
		"_ = unix + 18",
		"_ = gpsSeconds - 18",
		"_ = tai - 37",
		"_ = gps + 19",
		"_ = bdt + 14",
		"_ = whole + fraction",
		"_ = (whole - 2) + fraction",
		"_ = day + dayFraction",
		"const day = 24 * 3600\n_ = seconds / day",
		"_ = value.Sub(epoch).Seconds()",
		"_ = time.Date(1980, time.January, 6, 0, 0, 0, 0, time.UTC)",
		"_ = time.Date(2000, 1, 1, 12, 0, 0, 0, time.UTC)",
		"_ = value.UnixMilli()",
		"_ = time.Unix(seconds, nanos*1000)",
		"_ = epochS + minutes*60.0",
		"_ = 60 * minutesSinceEpoch",
		"_ = value.Minutes * 60",
		"_ = float64(offsetMinutes) * 60",
		"_ = seconds / 60",
		"_ = elapsedSeconds / 3600.0",
		"_ = hours * 3600",
		"_ = hours * 60 * 60",
		"_ = minutes / 1440",
		"_ = hour * 60",
		"minutes *= 60",
		"const perMinute = 60.0\n_ = minutes * perMinute",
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
		"_ = heightM / 1000",
		"_ = angle * 3600",
		"_ = count + 18",
		"_ = satellites - 19",
		"_ = 60 * time.Second",
		"_ = 60 * time.Minute",
		"_ = 24 * time.Hour",
		"_ = arcMinutes * 60",
		"_ = arcseconds / 3600",
		"_ = width * 60",
		"_ = elapsed.Seconds()",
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
