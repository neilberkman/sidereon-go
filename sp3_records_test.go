//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const shortOrbit = "sp3/IGS0OPSFIN_20261200945_02H30M_15M_ORB.SP3"

// velocityOrbit is an orbit with a velocity record after every position, no
// position of G03 in the fourth epoch, and one record of an unknown satellite.
func velocityOrbit(t *testing.T) []byte {
	t.Helper()
	text := strings.Replace(string(readPositioningFixture(t, shortOrbit)), "#cP", "#cV", 1)
	var out strings.Builder
	epoch := 0
	for line := range strings.Lines(text) {
		line = strings.TrimRight(line, "\r\n")
		if strings.HasPrefix(line, "*") {
			epoch++
		}
		if line == "EOF" {
			out.WriteString("PX77      1.000000      2.000000      3.000000      4.000000\n")
		}
		if !strings.HasPrefix(line, "P") {
			out.WriteString(line + "\n")
			continue
		}
		if epoch == 4 && line[1:4] == "G03" {
			line = fmt.Sprintf("PG03%14.6f%14.6f%14.6f%s", 0.0, 0.0, 0.0, line[46:60])
		}
		fmt.Fprintf(&out, "%s\nV%s%14.6f%14.6f%14.6f%14.6f\n", line, line[1:4], 21000.5, -1500.25, 7300.125, 0.5)
	}
	return []byte(out.String())
}

func TestSP3HeaderCommentsAndSkippedRecords(t *testing.T) {
	product := orbitalResource[*SP3](t)(LoadSP3(velocityOrbit(t)))
	header := orbitalResult[SP3Header](t)(product.Header())
	epochs := orbitalResult[[]float64](t)(product.Epochs())
	if header.Version != SP3VersionC || header.DataType != SP3DataVelocity || header.EpochCount != uint64(len(epochs)) || header.Week != 2416 || header.SecondsOfWeek != 345600 ||
		header.EpochIntervalS != 900 || header.MJD != 61160 || header.MJDFraction != 0 || header.TimeScale != GPST || header.TimeSystem != "GPS" ||
		header.CoordinateSystem != "IGc20" || header.OrbitType != "HLM" || header.Agency != "IGS" || header.DataUsed == nil || *header.DataUsed != "ORBIT" || header.FileType == nil || *header.FileType != "G" ||
		!header.HasPosVelBase || header.PosVelBase != 1.25 || !header.HasClockRateBase || header.ClockRateBase != 1.025 {
		t.Errorf("header = %+v", header)
	}
	if len(header.Satellites) == 0 || header.Satellites[0].SatelliteID != "G01" || !header.Satellites[0].HasAccuracyCode {
		t.Errorf("satellites of the header = %+v", header.Satellites)
	}
	if comments := orbitalResult[[]string](t)(product.Comments()); len(comments) != 4 || comments[3] == "" {
		t.Errorf("comments = %q", comments)
	}
	if skipped := orbitalResult[int](t)(product.SkippedRecords()); skipped != 1 {
		t.Errorf("%d skipped records, want 1", skipped)
	}
	closed := orbitalResult[*SP3](t)(LoadSP3(velocityOrbit(t)))
	_ = closed.Close()
	for name, err := range map[string]error{"header": second(closed.Header()), "comments": second((*SP3)(nil).Comments()), "clocks": second(closed.ClockRecordsAt(0)), "samples": second((&SP3{}).StateSamples())} {
		if !errors.Is(err, ErrClosed) {
			t.Errorf("%s of a closed product: %v", name, err)
		}
	}
}

func TestSP3ClockWithoutAPosition(t *testing.T) {
	product := orbitalResource[*SP3](t)(LoadSP3(velocityOrbit(t)))
	record := orbitalResult[SP3ClockRecord](t)(product.ClockRecord("G03", 3))
	if record.SatelliteID != "G03" || record.ClockS == 0 || math.Abs(record.ClockS-record.ClockUS*1e-6) > 1e-18 || !record.HasVelocity || record.VelocityMPerS != [3]float64{2100.05, -150.025, 730.0125} || !record.HasClockRate || !record.HasClockRateRaw || record.ClockRateRaw != 0.5 {
		t.Errorf("record = %+v", record)
	}
	if all := orbitalResult[[]SP3ClockRecord](t)(product.ClockRecordsAt(3)); !reflect.DeepEqual(all, []SP3ClockRecord{record}) {
		t.Errorf("records = %+v", all)
	}
	if none := orbitalResult[[]SP3ClockRecord](t)(product.ClockRecordsAt(2)); len(none) != 0 {
		t.Errorf("records of an epoch with every position = %+v", none)
	}
	for _, epoch := range []int{2, 99, -1} {
		if _, err := product.ClockRecord("G03", epoch); err == nil {
			t.Errorf("a clock record at the epoch %d", epoch)
		}
	}
	if _, err := product.ClockRecordsAt(99); err == nil {
		t.Error("clock records at an epoch that is not there")
	}
}

func TestSP3SamplesWithVelocityAndForPositioning(t *testing.T) {
	product := orbitalResource[*SP3](t)(LoadSP3(velocityOrbit(t)))
	states := orbitalResult[[]PreciseEphemerisStateSample](t)(product.StateSamples())
	if len(states) == 0 || states[0].Satellite != "G01" || states[0].TimeScale != GPST || states[0].VelocityECEFMS != [3]float64{2100.05, -150.025, 730.0125} || !states[0].HasClockRate {
		t.Fatalf("%d states, first %+v", len(states), states[:min(1, len(states))])
	}
	samples := orbitalResult[[]PreciseEphemerisSampleV2](t)(product.PreciseSamplesV2())
	accuracies := orbitalResult[[]PreciseEphemerisAccuracySampleV2](t)(product.PositioningAccuracySamples())
	if len(samples) == 0 || len(samples) != len(accuracies) {
		t.Fatalf("%d samples and %d accuracies", len(samples), len(accuracies))
	}
	for i := range samples {
		if samples[i].Satellite != accuracies[i].Satellite || samples[i].Epoch != accuracies[i].Epoch {
			t.Fatalf("accuracy %d is of %+v, want %+v", i, accuracies[i], samples[i])
		}
	}
	plain := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, shortOrbit)))
	if none := orbitalResult[[]PreciseEphemerisStateSample](t)(plain.StateSamples()); len(none) != 0 {
		t.Errorf("%d states of a product without velocities", len(none))
	}

	scales := orbitalResult[TimeScales](t)(TimeScalesFromUTC(CivilDateTime{Year: 2026, Month: 4, Day: 30, Hour: 9, Minute: 44, Second: 42}))
	oriented := OrientedPreciseEphemerisStateSample{Sample: states[0], TimeScales: scales, PolarMotionRad: [2]float64{1e-6, 2e-6}, PermissiveOrientationUT1: true}
	state := orbitalResult[CartesianState](t)(oriented.ToECI())
	norm := func(v [3]float64) float64 { return math.Hypot(math.Hypot(v[0], v[1]), v[2]) }
	if math.Abs(norm(state.PositionKm)*1000-norm(states[0].PositionECEFM)) > 1e-5 || state.VelocityKmPerS == ([3]float64{2.10005, -0.150025, 0.7300125}) {
		t.Errorf("inertial state = %+v of %+v", state, states[0])
	}
	// Away from the poles the rotation of the Earth adds up to 0.0729 km/s per 1000 km.
	if math.Abs(norm(state.VelocityKmPerS)-norm(states[0].VelocityECEFMS)/1000) > 7.292115e-5*norm(state.PositionKm) {
		t.Errorf("inertial velocity = %v", state.VelocityKmPerS)
	}
	oriented.Sample.VelocityECEFMS[2] = math.NaN()
	_, err := oriented.ToECI()
	requireInvalidArgumentNaming(t, "a velocity that is not a number", err, "velocity_ecef_m_s")
}

func TestSampleEphemerisAndCompareWithAReference(t *testing.T) {
	product := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, shortOrbit)))
	epochs := orbitalResult[[]float64](t)(product.Epochs())
	satellites := []string{"G01", "G13"}
	want := orbitalResult[[]EphemerisSampleRow](t)(product.EphemerisSample(satellites, epochs[5], epochs[6], 300))
	for name, source := range map[string]EphemerisSource{"product": product, "reference": EphemerisSourceFromSP3(product)} {
		if rows := orbitalResult[[]EphemerisSampleRow](t)(SampleEphemeris(source, satellites, epochs[5], epochs[6], 300, 0)); len(rows) != 8 || !reflect.DeepEqual(rows, want) {
			t.Errorf("samples of the %s = %+v, want %+v", name, rows, want)
		}
	}
	if want[7].Status != EphemerisSampleGap && want[4].Status != EphemerisSampleGap {
		t.Error("no satellite has a gap")
	}
	if rows := orbitalResult[[]EphemerisSampleRow](t)(SampleEphemeris(product, satellites, epochs[5], epochs[6], 300, 8)); len(rows) != 8 {
		t.Errorf("%d rows, want 8", len(rows))
	}
	_, err := SampleEphemeris(product, satellites, epochs[5], epochs[6], 300, 7)
	requireInvalidArgumentNaming(t, "more rows than allowed", err, "max_rows")
	_, err = SampleEphemeris(product, nil, epochs[5], epochs[6], 300, 0)
	requireInvalidArgumentNaming(t, "no satellites", err, "satellites must not be empty")
	if _, err := SampleEphemeris(nil, satellites, epochs[5], epochs[6], 300, 0); err == nil {
		t.Error("no source is accepted")
	}

	var reference []ReferenceState
	for i, row := range want[:4] {
		row.PositionECEFM[0] -= 3 * float64(i)
		row.PositionECEFM[2] += 4 * float64(i)
		reference = append(reference, ReferenceState{EpochJ2000S: row.EpochJ2000S, PositionECEFM: row.PositionECEFM, HasClock: i != 2, ClockS: row.ClockS + 1e-9})
	}
	reference[2].ClockS = 0
	comparison := orbitalResult[InterpolationComparison](t)(ComparePositionSeries(product, "G01", reference))
	rows := comparison.Divergences
	if len(rows) != 4 || math.Abs(comparison.MaxPositionDifferenceM-15) > 1e-6 || math.Abs(comparison.RMSPositionDifferenceM-5*math.Sqrt(3.5)) > 1e-6 || !comparison.HasMaxClockDifference || math.Abs(comparison.MaxClockDifferenceS-1e-9) > 1e-15 {
		t.Fatalf("comparison = %+v", comparison)
	}
	if rows[2].HasReferenceClock || rows[2].HasClockDifference || !rows[2].HasInterpolatedClock || math.Abs(rows[3].PositionDifferenceM[0]-9) > 1e-6 || rows[3].InterpolatedPositionM != want[3].PositionECEFM || rows[3].PositionDistanceM != comparison.MaxPositionDifferenceM {
		t.Errorf("divergences = %+v", rows)
	}
	if _, err := ComparePositionSeries(product, "G01", nil); err == nil {
		t.Error("an empty series is accepted")
	}
	last := reference[3]
	all := orbitalResult[[]float64](t)(product.Epochs())
	last.EpochJ2000S = all[len(all)-1] + 300
	requireStatusCode(t, "an epoch past the last record", second(ComparePositionSeries(product, "G01", []ReferenceState{last})), StatusSolve)
	if err := product.SetExtrapolation(true); err != nil {
		t.Fatal(err)
	}
	if got := orbitalResult[InterpolationComparison](t)(ComparePositionSeries(product, "G01", []ReferenceState{last})); len(got.Divergences) != 1 {
		t.Errorf("comparison past the last record = %+v", got)
	}
	if err := product.SetExtrapolation(false); err != nil {
		t.Fatal(err)
	}
	reference[0].EpochJ2000S = 0
	if _, err := ComparePositionSeries(product, "G01", reference); err == nil {
		t.Error("an epoch outside the source is accepted")
	}
	own := errors.New("no orbit here")
	functions := &EphemerisFunctions{State: func(string, float64, float64) (EphemerisFunctionState, error) { return EphemerisFunctionState{}, own }}
	if _, err := ComparePositionSeries(functions, "G01", reference); !errors.Is(err, own) {
		t.Errorf("error of a function = %v", err)
	}
}

func TestContinuityOfSamplesOutsideAProduct(t *testing.T) {
	product := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, shortOrbit)))
	samples := orbitalResult[[]PreciseEphemerisSampleV2](t)(product.PreciseSamplesV2())
	policy := orbitalResult[SP3ContinuityPolicy](t)(DefaultSP3ContinuityPolicy(SP3OrbitClassMEOGNSS))
	report := func(data []byte, err error) (value map[string]any) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	if got, want := report(CheckSampleContinuityJSON(samples, policy)), report(product.ContinuityReportJSON(policy)); !reflect.DeepEqual(got, want) || len(got["defects"].([]any)) != 0 {
		t.Errorf("report of the samples = %v, want %v", got, want)
	}
	samples[40].PositionECEFM[0] += 5e6
	if defects := report(CheckSampleContinuityJSON(samples, policy))["defects"].([]any); len(defects) == 0 {
		t.Error("a jump of 5000 km is not found")
	}
	_, err := CheckSampleContinuityJSON(nil, policy)
	requireInvalidArgumentNaming(t, "no samples", err, "samples must not be empty")
	policy.SpeedBoundKind, policy.ExplicitMaxSpeedMPS = SP3SpeedBoundExplicit, math.NaN()
	if _, err := CheckSampleContinuityJSON(samples, policy); err == nil {
		t.Error("a speed that is not a number is accepted")
	}
}

func TestCubicClockSamples(t *testing.T) {
	product := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, shortOrbit)))
	samples := orbitalResult[[]PreciseEphemerisSampleV2](t)(product.PreciseSamplesV2())
	accuracies := orbitalResult[[]PreciseEphemerisAccuracySampleV2](t)(product.PositioningAccuracySamples())
	at := orbitalResult[[]float64](t)(product.Epochs())[5] + 450
	state := func(source *PreciseEphemerisSamples, err error) EphemerisSampleRow {
		t.Helper()
		return orbitalResult[[]EphemerisSampleRow](t)(orbitalResource[*PreciseEphemerisSamples](t)(source, err).Sample([]string{"G01"}, at, at, 1))[0]
	}
	linear := state(BuildPreciseEphemerisSamplesV2(samples))
	for _, variances := range [][]PreciseEphemerisAccuracySampleV2{nil, accuracies} {
		cubic := state(BuildPreciseEphemerisSamplesCubicClock(samples, variances))
		if cubic.PositionECEFM != linear.PositionECEFM || cubic.ClockS == linear.ClockS || math.Abs(cubic.ClockS-linear.ClockS) > 1e-9 {
			t.Errorf("cubic clock = %+v, straight %+v", cubic, linear)
		}
	}
	_, err := BuildPreciseEphemerisSamplesCubicClock([]PreciseEphemerisSampleV2{samples[0], samples[0]}, nil)
	var refused *PreciseSamplesValidationError
	if !errors.As(err, &refused) || !refused.HasSatellite || refused.Satellite != samples[0].Satellite {
		t.Errorf("one epoch twice: %v", err)
	}
	if _, err := BuildPreciseEphemerisSamplesCubicClock(samples, accuracies[1:]); err == nil {
		t.Error("a missing accuracy is accepted")
	}
}

func TestStoreGivesBackItsProduct(t *testing.T) {
	product := orbitalResource[*SP3](t)(LoadSP3(velocityOrbit(t)))
	data, _, err := product.ArtifactBytes()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "orbit.store")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	for mapped, open := range map[bool]func() (*PreciseInterpolantArtifact, PreciseInterpolantArtifactError, error){
		false: func() (*PreciseInterpolantArtifact, PreciseInterpolantArtifactError, error) {
			return OpenPreciseInterpolantArtifact(data)
		},
		true: func() (*PreciseInterpolantArtifact, PreciseInterpolantArtifactError, error) {
			return OpenPreciseInterpolantArtifactFile(path)
		},
	} {
		store, _, err := open()
		if err != nil {
			t.Fatal(err)
		}
		closeAfterTest(t, store)
		if got := orbitalResult[bool](t)(store.IsMemoryMapped()); got != mapped {
			t.Errorf("mapped = %v, want %v", got, mapped)
		}
		epochs := orbitalResult[[]ClockEpoch](t)(store.ProductEpochs())
		if want := orbitalResult[[]float64](t)(product.Epochs()); len(epochs) != len(want) || epochs[0].Scale != GPST {
			t.Errorf("%d epochs, want %d", len(epochs), len(want))
		}
		records := orbitalResult[[]PreciseStoreRecord](t)(store.ProductRecords("G03"))
		for i, record := range records {
			if record.EpochIndex != i || !record.HasClock || record.HasPosition != (i != 3) {
				t.Errorf("record %d = %+v", i, record)
			}
		}
		if len(records) != len(epochs) {
			t.Errorf("%d records, want %d", len(records), len(epochs))
		}
		_, err = store.ProductRecords("E01")
		requireInvalidArgumentNaming(t, "a satellite that is not in the store", err, "E01")
		_ = store.Close()
		if _, err := store.IsMemoryMapped(); !errors.Is(err, ErrClosed) {
			t.Errorf("a closed store: %v", err)
		}
	}
}
