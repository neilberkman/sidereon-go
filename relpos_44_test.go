//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"sidereon.dev/go/v4/internal/native"
)

func TestRelposOptionsRequireKeyedLiterals(t *testing.T) {
	requireKeyedLiterals(t, RelposOptions{Mode: RelposModeStatic})
}

// exportedFields lists the exported fields of typ in declaration order,
// without the flags that report a stated field.
func exportedFields(typ reflect.Type) []reflect.StructField {
	var fields []reflect.StructField
	for i := range typ.NumField() {
		field := typ.Field(i)
		_, flag := typ.FieldByName(strings.TrimPrefix(field.Name, "Has"))
		if flag = flag && strings.HasPrefix(field.Name, "Has"); field.IsExported() && !flag {
			fields = append(fields, field)
		}
	}
	return fields
}

func TestRelposOptionsMatchNativeFields(t *testing.T) {
	public := exportedFields(reflect.TypeFor[RelposOptions]())
	engine := exportedFields(reflect.TypeFor[native.RelposOptions]())
	if len(public) != len(engine) {
		t.Errorf("public options have %d fields, native options have %d", len(public), len(engine))
	}
	for i := range min(len(public), len(engine)) {
		// The modes have other numbers in C and a type of their own.
		renumbered := public[i].Type == reflect.TypeFor[RelposAmbiguityMode]() && engine[i].Type == reflect.TypeFor[native.RelposAmbiguityMode]()
		if public[i].Name != engine[i].Name || public[i].Type != engine[i].Type && !renumbered {
			t.Errorf("field %d: public %s %s, native %s %s", i, public[i].Name, public[i].Type, engine[i].Name, engine[i].Type)
		}
	}
}

// sameBits reports whether a and b hold the same value, comparing floats
// by their bits.
func sameBits(a, b reflect.Value) bool {
	if !a.IsValid() || !b.IsValid() || a.Type() != b.Type() {
		return false
	}
	switch a.Kind() {
	case reflect.Array:
		for i := range a.Len() {
			if !sameBits(a.Index(i), b.Index(i)) {
				return false
			}
		}
		return true
	case reflect.Float64:
		return math.Float64bits(a.Float()) == math.Float64bits(b.Float())
	default:
		return a.Equal(b)
	}
}

func requireSameRelposOptions(t *testing.T, public RelposOptions, engine native.RelposOptions) {
	t.Helper()
	p, e := reflect.ValueOf(public), reflect.ValueOf(engine)
	for _, field := range exportedFields(p.Type()) {
		got, want := p.FieldByIndex(field.Index), e.FieldByName(field.Name)
		if field.Name == "AmbiguityMode" {
			// Its default is zero, which is another number in C.
			mode := reflect.New(want.Type()).Elem()
			mode.SetUint(uint64(relposAmbiguityModeNumbers.native(uint32(got.Uint()))))
			got = mode
		}
		if !sameBits(got, want) {
			t.Errorf("%s: public %v, native %v", field.Name, got, want)
		}
	}
}

func TestDefaultRelposOptionsMatchEngine(t *testing.T) {
	requireSameRelposOptions(t, DefaultRelposOptions(), native.DefaultRelposOptions())
}

// fillDistinct gives every leaf of v a distinct nonzero value and sets
// every boolean.
func fillDistinct(t *testing.T, v reflect.Value, next *uint64) {
	t.Helper()
	switch {
	case v.Kind() == reflect.Array:
		for i := range v.Len() {
			fillDistinct(t, v.Index(i), next)
		}
		return
	case v.Kind() == reflect.Bool:
		v.SetBool(true)
	case v.CanInt():
		v.SetInt(int64(*next))
	case v.CanUint():
		v.SetUint(*next)
	case v.CanFloat():
		v.SetFloat(float64(*next) + 0.25)
	default:
		t.Fatalf("no distinct value for kind %s", v.Kind())
	}
	*next++
}

func requireRelposOptionsRoundTrip(t *testing.T, public RelposOptions) {
	t.Helper()
	engine := relposOptionsToNative(public)
	requireSameRelposOptions(t, relposOptionsDefaults.complete(public), engine)
	requireSameRelposOptions(t, relposOptionsFromNative(engine), engine)
}

func TestRelposOptionsRoundTrip(t *testing.T) {
	fields := exportedFields(reflect.TypeFor[RelposOptions]())
	t.Run("every field", func(t *testing.T) {
		var public RelposOptions
		next := uint64(1)
		value := reflect.ValueOf(&public).Elem()
		for _, field := range fields {
			fillDistinct(t, value.FieldByIndex(field.Index), &next)
		}
		requireRelposOptionsRoundTrip(t, public)
	})
	// One field at a time, so a dropped or crossed boolean also shows.
	for _, field := range fields {
		t.Run(field.Name, func(t *testing.T) {
			var public RelposOptions
			next := uint64(1)
			fillDistinct(t, reflect.ValueOf(&public).Elem().FieldByIndex(field.Index), &next)
			requireRelposOptionsRoundTrip(t, public)
		})
	}
}

func TestRTKLIBSatelliteNumbersFixture(t *testing.T) {
	fx := readReferenceFields(t, "relpos")
	type satelliteID struct {
		System string
		PRN    uint16
	}
	systems := map[string]GNSSSystem{
		"Gps":     GNSSSystemGPS,
		"Glonass": GNSSSystemGLONASS,
		"Galileo": GNSSSystemGalileo,
		"BeiDou":  GNSSSystemBeiDou,
		"Qzss":    GNSSSystemQZSS,
		"Navic":   GNSSSystemNavIC,
		"Sbas":    GNSSSystemSBAS,
	}
	ids := referenceField[[]satelliteID](t, fx, "satellite_ids")
	orbitalEqual(t, RTKLIBMaxSat)(len(ids), nil)
	for i, want := range ids {
		sat := uint64(i + 1)
		wantSystem, ok := systems[want.System]
		if !ok {
			t.Fatalf("satellite %d has unknown system %q", sat, want.System)
		}
		system, prn, err := RTKLIBSatelliteSystem(sat)
		if err != nil || system != wantSystem || prn != want.PRN {
			t.Errorf("satellite %d = (%d, %d, %v), want %s PRN %d", sat, system, prn, err, want.System, want.PRN)
		}
		if got, err := RTKLIBSatelliteNumber(wantSystem, want.PRN); err != nil || got != sat {
			t.Errorf("%s PRN %d = (%d, %v), want satellite %d", want.System, want.PRN, got, err, sat)
		}
	}
	if _, _, err := RTKLIBSatelliteSystem(0); err == nil {
		t.Fatal("accepted satellite zero")
	}
	if _, err := RTKLIBSatelliteNumber(GNSSSystemGPS, 0); err == nil {
		t.Fatal("accepted PRN zero")
	}
	for _, status := range []RelposStatus{RelposStatusNone, RelposStatusFixed, RelposStatusFloat, RelposStatusDifferential, RelposStatusSingle} {
		if got, ok := RelposStatusFromRTKLIBCode(status.RTKLIBCode()); !ok || got != status {
			t.Fatalf("code %d decoded as %d, %t", status, got, ok)
		}
	}
	if _, ok := RelposStatusFromRTKLIBCode(3); ok {
		t.Fatal("accepted unknown solution code")
	}
}

func TestRTKLIBRelposFixture(t *testing.T) {
	fx := readReferenceFields(t, "relpos")
	options := DefaultRelposOptions()
	options.Dynamics = true
	_, err := NewRTKLIBRelpos(options)
	requireModelError(t, err, EngineErrorFamilyRelpos, "invalid_options")
	options.Dynamics = false
	options.Frequencies = 1
	options.Systems = 1 << GNSSSystemGPS
	options.AmbiguityMode = RelposAmbiguityOff
	options.GLONASSAmbiguityMode = RelposGLONASSOff
	options.BaseECEFM = [3]float64{6378137, 0, 0}
	filter := orbitalResource[*RTKLIBRelpos](t)(NewRTKLIBRelpos(options))
	epoch := RTKLIBEpoch{WholeJ2000S: 646272000, FractionS: .25}
	fix := NewRelposRoverFix(true, epoch, options.BaseECEFM)
	orbitalEqual(t, RelposStatusSingle)(fix.Status, nil)
	orbitalEqual(t, RelposStatusNone)(NewRelposRoverFix(false, epoch, options.BaseECEFM).Status, nil)
	var observations []RelposObservation
	positions := referenceField[[][3]float64](t, fx, "positions")
	for _, receiver := range []RelposReceiver{RelposRover, RelposBase} {
		for i, position := range positions {
			row := NewRelposObservation(GNSSSystemGPS, uint16(i+1), receiver, epoch)
			orbitalEqual(t, int32(-1))(row.SatelliteHealth, nil)
			row.SatellitePositionM = position
			row.SatelliteHealth = 0
			row.Codes[0] = 1
			row.FrequencyHz[0] = 1575420000
			row.PseudorangeM[0] = 21000000 + float64(i)*500000
			row.CarrierPhaseCycles[0] = 110000000 + float64(i)*2500000
			if receiver == RelposRover {
				angle := orbitalResult[AzimuthElevationRad](t)(AzimuthElevationRTKLIB(options.BaseECEFM, position))
				fix.AzimuthElevationRad = append(fix.AzimuthElevationRad, angle)
				row.PseudorangeM[0] += .125 * float64(i)
				row.CarrierPhaseCycles[0] += .625 * float64(i)
			}
			observations = append(observations, row)
		}
	}
	input := NewRelposEpoch(observations, fix)
	orbitalEqual(t, true)(filter.Update(input))
	result := orbitalResult[RelposSolution](t)(filter.Solution())
	orbitalEqual(t, options.BaseECEFM)(result.BaseECEFM, nil)
	orbitalEqual(t, referenceField[RelposStatus](t, fx, "status"))(result.Status, nil)
	orbitalEqual(t, referenceField[uint8](t, fx, "satellites"))(result.Satellites, nil)
	orbitalEqual(t, referenceField[int32](t, fx, "fix_count"))(result.FixCount, nil)
	orbitalEqual(t, referenceField[uint64](t, fx, "epochs"))(result.RelativeEpochs, nil)
	checkReferenceFloats(t, "ratio", []float64{float64(result.Ratio)}, []referenceFloat{referenceField[referenceFloat](t, fx, "ratio")})
	checkReferenceVector(t, fx, "position", result.PositionECEFM)
	checkReferenceVector(t, fx, "fixed_state", result.FixedState)
	checkReferenceFloats(t, "fixed covariance", result.FixedCovariance[:], referenceField[[]referenceFloat](t, fx, "fixed_covariance"))
	valid := referenceField[[]uint64](t, fx, "valid")
	for sat := uint64(1); sat <= RTKLIBMaxSat; sat++ {
		orbitalEqual(t, slices.Contains(valid, sat))(filter.ValidSatellite(sat, 0))
	}
	checkBuffer := func(fields referenceFields, key string, n int, values []float64) {
		t.Helper()
		want := make([]referenceFloat, n)
		for k, v := range referenceField[map[string]referenceFloat](t, fields, key) {
			i, err := strconv.Atoi(k)
			if err != nil {
				t.Fatal(err)
			}
			want[i] = v
		}
		checkReferenceFloats(t, key, values, want)
	}
	const n = 3 + RTKLIBMaxSat
	state := orbitalResult[[]float64](t)(filter.State())
	checkBuffer(fx, "state", n, state)
	checkBuffer(fx, "covariance", n*n, orbitalResult[[]float64](t)(filter.Covariance()))
	state[0] = math.NaN()
	short := input
	short.RoverFix.AzimuthElevationRad = fix.AzimuthElevationRad[:len(positions)-1]
	_, err = filter.Update(short)
	requireModelError(t, err, EngineErrorFamilyRelpos, "rover_angles")
	orbitalEqual(t, result)(filter.Solution())
	invalid := input
	invalid.Observations = slices.Clone(observations)
	invalid.Observations[0].PseudorangeM[0] = math.NaN()
	_, err = filter.Update(invalid)
	requireModelError(t, err, EngineErrorFamilyRelpos, "non_finite_observation")
	orbitalEqual(t, result)(filter.Solution())
	checkBuffer(fx, "state", n, orbitalResult[[]float64](t)(filter.State()))
	checkBuffer(fx, "covariance", n*n, orbitalResult[[]float64](t)(filter.Covariance()))

	// At the next epoch only the first rover signal loses lock.
	next := referenceField[referenceFields](t, fx, "next")
	input.RoverFix.Time = orbitalResult[RTKLIBEpoch](t)(epoch.CheckedAddSeconds(30))
	for i := range input.Observations {
		input.Observations[i].Time = input.RoverFix.Time
	}
	input.Observations[0].LLI[0] = 1
	orbitalEqual(t, true)(filter.Update(input))
	result = orbitalResult[RelposSolution](t)(filter.Solution())
	orbitalEqual(t, referenceField[RelposStatus](t, next, "status"))(result.Status, nil)
	orbitalEqual(t, referenceField[uint64](t, next, "epochs"))(result.RelativeEpochs, nil)
	checkReferenceVector(t, next, "position", result.PositionECEFM)
	checkBuffer(next, "state", n, orbitalResult[[]float64](t)(filter.State()))
	checkBuffer(next, "covariance", n*n, orbitalResult[[]float64](t)(filter.Covariance()))
	if err := filter.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := filter.State(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed state error = %v", err)
	}
}
