package sidereon

import (
	"go/ast"
	"math"
	"reflect"
	"regexp"
	"testing"
)

var switchName = regexp.MustCompile(`^(Has|Use)[A-Z]|(Enabled|Present)$`)

// inputTypes returns the struct types that exported functions take, directly
// or inside another one.
func (flow *optionFlow) inputTypes() map[string]bool {
	found := map[string]bool{}
	var visit func(string)
	visit = func(name string) {
		kind := flow.structs[name]
		if kind == nil || found[name] {
			return
		}
		found[name] = true
		for _, field := range kind.Fields.List {
			visit(typeName(field.Type))
		}
	}
	for _, function := range flow.functions {
		if !function.Name.IsExported() || function.Name.Name == "Equal" {
			continue
		}
		for _, each := range parameters(function) {
			if ast.IsExported(each.kind) {
				visit(each.kind)
			}
		}
	}
	return found
}

// noSwitch gives the reason for each bool of an input type that is named like a
// switch, but states no value beside it.
var noSwitch = map[string]string{
	"ForceModelComponents.HasTwoBody":                  "is a force; its parameter alone does not select it",
	"AllanSample.Present":                              "marks a gap; the value of a gap is not read",
	"BroadcastCNAV.Present":                            "marks a record with another message; its scale is set all the same",
	"CRINEXValue.HasValue":                             "marks a missing value; the number of a missing value is not read",
	"EarthRadiationPressureOptions.MoonEclipseEnabled": "is a model",
	"EmissionMediaOptions.TroposphereEnabled":          "is a mode of modeTable",
	"EOPConversionOptions.UsePoleRates":                "is a model",
	"ExactCachePruneOptions.HasMaxAge":                 "its conversion states a value that is not zero",
	"ExactCachePruneOptions.HasPathGrace":              "names the field in its own type",
	"FDEOptions.UseValidationOptions":                  "is completed in nativeFDEOptions",
	"ForceModelComponents.HasRelativity":               "is a force",
	"ForceModelComponents.HasSolidEarthPoleTide":       "is a force",
	"ForceModelComponents.HasSolidEarthTide":           "is a force",
	"IONEXNodeGap.HasGap":                              "is a result",
	"IONEXSlantDelayEvaluation.HasDegraded":            "is a result",
	"IONEXSlantDelayEvaluation.HasHeld":                "is a result",
	"MediaPredictOptions.TroposphereEnabled":           "is a mode of modeTable",
	"PPPTroposphereOptions.Enabled":                    "is a mode of modeTable",
	"RadiationShadowOptions.MoonEclipseEnabled":        "is a model",
	"RINEXNavIonosphereRow.HasValue":                   "its conversion states a value that is not zero",
	"SP3ContinuityPolicy.ResidualToleranceEnabled":     "is a mode of modeTable",
	"SGP4FitConfig.UseVelocity":                        "is a mode of modeTable",
	"SPPMetadata.HasFinalRobustScale":                  "is a result",
	"TCAPCOptions.UseDefaultCovariance":                "is a mode of modeTable",
	"TCAPCOptionsV2.UseDefaultPrimaryCovariance":       "is a mode of modeTable",
	"TCAPCOptionsV2.UseDefaultSecondaryCovariance":     "is a mode of modeTable",
	"TECGridSamples.HeightMapsPresent":                 "marks single nodes",
	"TECGridSamples.RMSMAPsPresent":                    "marks single nodes",
	"TECGridSamples.TECMAPsPresent":                    "marks single nodes",
	"TECSample.VTECPresent":                            "marks a missing node",
}

// TestEachSwitchIsKnown finds a new bool that looks like a switch and is in no
// table, so that a value beside it would be dropped.
func TestEachSwitchIsKnown(t *testing.T) {
	flow, known := parsePackage(t), map[string]map[string][]string{}
	for kind, flags := range switchedFields {
		known[kind.Name()] = flags
	}
	flags := map[string]bool{}
	for _, each := range []map[string]string{statedBy, groupFlags} {
		for _, flag := range each {
			flags[flag] = true
		}
	}
	found := map[string]bool{}
	for name := range flow.inputTypes() {
		fields := map[string]string{}
		for _, field := range flow.structs[name].Fields.List {
			for _, each := range field.Names {
				fields[each.Name] = typeName(field.Type)
			}
		}
		for field, kind := range fields {
			if kind != "bool" || !switchName.MatchString(field) || known[name][field] != nil || flags[field] {
				continue
			}
			if len(field) > 3 && field[:3] == "Has" && fields[field[3:]] != "" {
				continue
			}
			found[name+"."+field] = true
			if noSwitch[name+"."+field] == "" {
				t.Errorf("%s.%s: add the fields it states to switchedFields, or the reason to noSwitch", name, field)
			}
		}
	}
	for name := range noSwitch {
		if !found[name] {
			t.Errorf("%s is gone from the inputs", name)
		}
	}
}

// probe returns a value that states something and differs from the given one.
func probe(t *testing.T, kind reflect.Type, other reflect.Value) reflect.Value {
	t.Helper()
	value := reflect.New(kind).Elem()
	for _, number := range []int64{1, 2, 3} {
		setProbe(value, number)
		if !value.IsZero() && !sameValue(value, other) {
			return value
		}
	}
	t.Fatalf("no probe for %s", kind)
	return value
}

func setProbe(value reflect.Value, number int64) {
	switch value.Kind() {
	case reflect.Bool:
		value.SetBool(number == 1)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		value.SetInt(number)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		value.SetUint(uint64(number))
	case reflect.Float32, reflect.Float64:
		value.SetFloat(float64(number) + 0.5)
	case reflect.String:
		value.SetString("G0" + string(rune('0'+number)))
	case reflect.Array:
		setProbe(value.Index(0), number)
	case reflect.Slice:
		value.Set(reflect.MakeSlice(value.Type(), int(number), int(number)))
	case reflect.Map:
		value.Set(reflect.MakeMap(value.Type()))
		key, item := reflect.New(value.Type().Key()).Elem(), reflect.New(value.Type().Elem()).Elem()
		setProbe(key, number)
		setProbe(item, number)
		value.SetMapIndex(key, item)
	case reflect.Pointer:
		value.Set(reflect.New(value.Type().Elem()))
	case reflect.Struct:
		for i := range value.NumField() {
			if field := value.Field(i); field.CanSet() && field.Kind() != reflect.Bool && field.Kind() != reflect.Func && field.Kind() != reflect.Interface {
				setProbe(field, number)
				return
			}
		}
	}
}

// TestSwitchesAreStatedByTheirValues goes over switchedFields: a value that is
// not zero turns its switch on, a zero, NaN or empty one does not, and the
// switch alone stays on.
func TestSwitchesAreStatedByTheirValues(t *testing.T) {
	for kind, flags := range switchedFields {
		plans := map[string]switchPlan{}
		for _, plan := range switchesOf(kind).switches {
			plans[plan.name] = plan
		}
		for flag, fields := range flags {
			if plan := plans[flag]; len(plan.fields) != len(fields) {
				t.Errorf("%s.%s: found %d of %v", kind.Name(), flag, len(plan.fields), fields)
				continue
			}
			for _, field := range fields {
				value := reflect.New(kind).Elem()
				target := value.FieldByName(field)
				target.Set(probe(t, target.Type(), reflect.Zero(target.Type())))
				stateSwitches(value, reflect.Value{}, false)
				if !value.FieldByName(flag).Bool() {
					t.Errorf("%s.%s does not turn %s on", kind.Name(), field, flag)
				}
				if target.Kind() == reflect.Float64 {
					target.SetFloat(math.NaN())
					value.FieldByName(flag).SetBool(false)
					stateSwitches(value, reflect.Value{}, false)
					if value.FieldByName(flag).Bool() {
						t.Errorf("%s.%s: NaN turns %s on", kind.Name(), field, flag)
					}
				}
			}
			empty := reflect.New(kind).Elem()
			stateSwitches(empty, reflect.Value{}, false)
			if empty.FieldByName(flag).Bool() {
				t.Errorf("%s.%s is on without a value", kind.Name(), flag)
			}
			empty.FieldByName(flag).SetBool(true)
			stateSwitches(empty, reflect.Value{}, false)
			if !empty.FieldByName(flag).Bool() {
				t.Errorf("%s.%s: a stated zero is lost", kind.Name(), flag)
			}
		}
	}
}
