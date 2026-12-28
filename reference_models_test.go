//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	_ "embed"
	"encoding/json"
	"errors"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type referenceFloat float64

func (value *referenceFloat) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}
	bits, err := strconv.ParseUint(text, 0, 64)
	if err == nil {
		*value = referenceFloat(math.Float64frombits(bits))
	}
	return err
}

type referenceFields map[string]json.RawMessage

//go:embed scripts/orbital-fixtures/C_REVISION
var productCRevision string

func readReferenceFields(t *testing.T, section string) referenceFields {
	t.Helper()
	return referenceField[referenceFields](t, readReferenceFile(t, "reference_models.json"), section)
}

func readReferenceFile(t *testing.T, name string) referenceFields {
	t.Helper()
	contents := readPositioningFixture(t, orbitalFixtureDir+name)
	var all referenceFields
	if err := json.Unmarshal(contents, &all); err != nil {
		t.Fatal(err)
	}
	requireFixtureProvenance(t, referenceField[string](t, all, "core"), referenceField[string](t, all, "math_library"))
	if name == "products.json" {
		orbitalEqual(t, "git:sidereon-c@"+strings.TrimSpace(productCRevision))(referenceField[string](t, all, "native"), nil)
	}
	return all
}

func referenceField[T any](t *testing.T, fields referenceFields, name string) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(fields[name], &value); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return value
}

func checkReferenceFloats(t *testing.T, name string, got []float64, want []referenceFloat) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: length = %d, want %d", name, len(got), len(want))
	}
	for i, number := range want {
		expected := math.Float64bits(float64(number))
		if bits := math.Float64bits(got[i]); bits != expected {
			t.Errorf("%s[%d] = %.17g (%016x), want %.17g (%016x)", name, i, got[i], bits, number, expected)
		}
	}
}

func requireReferenceStatus(t *testing.T, err error, code StatusCode, detail string) {
	t.Helper()
	var status *StatusError
	if !errors.As(err, &status) || status.Code != code || status.Detail != detail {
		t.Fatalf("error = %v, want [%v] %q", err, code, detail)
	}
}

func TestChiSquareReferenceFixture(t *testing.T) {
	values := readReferenceFields(t, "chi2")
	for _, entry := range []struct {
		calculate   func(float64, uint64) (float64, error)
		central     string
		operation   string
		tail        string
		probability float64
		boundary    float64
	}{
		{Chi2InvAccurate, "inv_acc_095_4", "sidereon_chi2_inv_accurate", "inv_acc_tail", 0.95, 0},
		{Chi2IsfAccurate, "isf_acc_005_4", "sidereon_chi2_isf_accurate", "isf_acc_tail", 0.05, 1},
		{Chi2InvCephes, "inv_ceph_095_4", "sidereon_chi2_inv_cephes", "inv_ceph_tail", 0.95, 0},
		{Chi2IsfCephes, "isf_ceph_005_4", "sidereon_chi2_isf_cephes", "isf_ceph_tail", 0.05, 1},
	} {
		t.Run(entry.central, func(t *testing.T) {
			orbitalEqual(t, float64(referenceField[referenceFloat](t, values, entry.central)))(entry.calculate(entry.probability, 4))
			orbitalEqual(t, float64(referenceField[referenceFloat](t, values, entry.tail)))(entry.calculate(1e-300, 5))
			orbitalEqual(t, 0.0)(entry.calculate(entry.boundary, 1))
			_, err := entry.calculate(-1, 4)
			var quality *QualityError
			if !errors.As(err, &quality) || quality.Kind != QualityErrorInvalidProbability || quality.Message != entry.operation+": invalid probability" {
				t.Fatalf("invalid probability: %v", err)
			}
			_, err = entry.calculate(.5, 0)
			if !errors.As(err, &quality) || quality.Kind != QualityErrorInvalidDOF || quality.Message != entry.operation+": invalid degrees of freedom" {
				t.Fatalf("invalid degrees of freedom: %v", err)
			}
		})
	}
}

const orbitReferenceSP3 = "sp3/IGS0OPSFIN_20261200945_02H30M_15M_ORB.SP3"

func TestRTKLIBPositioningFixture(t *testing.T) {
	values := readReferenceFields(t, "rtklib")
	epoch := orbitalResult[RTKLIBEpoch](t)(NewRTKLIBEpoch(646272000, .25))
	whole, fraction := epoch.Parts()
	if whole != 646272000 || fraction != .25 || epoch != (RTKLIBEpoch{WholeJ2000S: 646272000, FractionS: .25}) {
		t.Fatalf("epoch = %+v", epoch)
	}
	next := orbitalResult[RTKLIBEpoch](t)(epoch.CheckedAddSeconds(1.875))
	orbitalEqual(t, RTKLIBEpoch{WholeJ2000S: 646272002, FractionS: .125})(next, nil)
	orbitalEqual(t, 1.875)(next.SecondsSince(epoch))
	orbitalEqual(t, -1.875)(epoch.SecondsSince(next))
	orbitalEqual(t, RTKLIBEpoch{WholeJ2000S: 646315212, FractionS: .5})(RTKLIBEpochFromCivil(2020, 6, 25, 0, 0, 12.5))

	sp3 := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, orbitReferenceSP3)))
	probe := orbitalResult[RTKLIBEpoch](t)(RTKLIBEpochFromCivil(2026, 4, 30, 11, 0, .25))
	sp3Want := referenceField[referenceFields](t, values, "sp3")
	state := orbitalResult[SP3State](t)(sp3.PositionRTKLIB("G01", probe))
	orbitalEqual(t, true)(state.HasVelocity && state.HasClock && state.HasClockRate, nil)
	checkReferenceFloats(t, "position", state.PositionM[:], referenceField[[]referenceFloat](t, sp3Want, "position_m"))
	checkReferenceFloats(t, "velocity", state.VelocityMPerS[:], referenceField[[]referenceFloat](t, sp3Want, "velocity_m_s"))
	orbitalEqual(t, float64(referenceField[referenceFloat](t, sp3Want, "clock_s")))(state.ClockS, nil)
	orbitalEqual(t, float64(referenceField[referenceFloat](t, sp3Want, "clock_rate_s_s")))(state.ClockRateSPerS, nil)
	tx, transmitted, err := sp3.TransmitStateRTKLIB("G01", probe, 21500000)
	orbitalEqual(t, decodeRTKLIBEpoch(t, sp3Want, "tx_epoch_parts"))(tx, err)
	checkReferenceFloats(t, "transmit position", transmitted.PositionM[:], referenceField[[]referenceFloat](t, sp3Want, "tx_position_m"))
	orbitalEqual(t, true)(transmitted.HasClock, nil)
	orbitalEqual(t, float64(referenceField[referenceFloat](t, sp3Want, "tx_clock_s")))(transmitted.ClockS, nil)

	_, err = NewRTKLIBEpoch(0, 1)
	requireReferenceStatus(t, err, StatusInvalidArgument, "sidereon_rtklib_epoch_new: fraction_s must be in [0, 1)")
	_, err = RTKLIBEpochFromCivil(2020, 2, 30, 0, 0, 0)
	requireReferenceStatus(t, err, StatusInvalidArgument, "sidereon_rtklib_epoch_from_civil: invalid civil date or time")
	_, err = (RTKLIBEpoch{WholeJ2000S: math.MaxInt64}).CheckedAddSeconds(1)
	requireReferenceStatus(t, err, StatusInvalidArgument, "sidereon_rtklib_epoch_checked_add_seconds: seconds addition overflowed or was non-finite")
	_, err = (RTKLIBEpoch{FractionS: 2}).CheckedAddSeconds(0)
	requireReferenceStatus(t, err, StatusInvalidArgument, "sidereon_rtklib_epoch_checked_add_seconds: invalid epoch fraction_s 2")
	_, err = epoch.SecondsSince(RTKLIBEpoch{FractionS: -1})
	requireReferenceStatus(t, err, StatusInvalidArgument, "sidereon_rtklib_epoch_seconds_since: invalid earlier fraction_s -1")
	_, err = sp3.PositionRTKLIB("G99", probe)
	requireReferenceStatus(t, err, StatusInvalidArgument, "sidereon_sp3_position_rtklib: interpolation at j2000 second 830818800.25: unknown satellite: G99")
	_, err = sp3.PositionRTKLIB("G01", RTKLIBEpoch{})
	requireReferenceStatus(t, err, StatusSolve, "sidereon_sp3_position_rtklib: interpolation at j2000 second 0: epoch out of range")
	_, _, err = sp3.TransmitStateRTKLIB("G01", probe, -1)
	requireReferenceStatus(t, err, StatusInvalidArgument, "sidereon_sp3_transmit_state_rtklib: interpolation at j2000 second 830818800.25: invalid input: pseudorange must be finite and positive")

}

func decodeRTKLIBEpoch(t *testing.T, fields referenceFields, key string) RTKLIBEpoch {
	t.Helper()
	parts := referenceField[[2]json.RawMessage](t, fields, key)
	return RTKLIBEpoch{
		WholeJ2000S: referenceField[int64](t, referenceFields{"whole": parts[0]}, "whole"),
		FractionS:   float64(referenceField[referenceFloat](t, referenceFields{"fraction": parts[1]}, "fraction")),
	}
}

func checkReferenceDOP(t *testing.T, name string, got DOP, want []referenceFloat) {
	t.Helper()
	checkReferenceFloats(t, name, []float64{got.GDOP, got.PDOP, got.HDOP, got.VDOP, got.TDOP}, want)
}

func TestRTKLIBSPPFixture(t *testing.T) {
	values := referenceField[referenceFields](t, readReferenceFields(t, "rtklib"), "spp")
	source := orbitalResource[*BroadcastEphemeris](t)(ParseBroadcastEphemeris(readPositioningFixture(t, "nav/ESBC00DNK_R_20201770000_01D_MN.rnx")))
	config := RTKLIBSPPInputs{
		InitialPositionM: [3]float64{3546000, 527000, 5231000}, Ionosphere: true, Troposphere: true,
	}
	bySatellite := make(map[string]SPPObservation)
	for _, row := range referenceField[[][2]string](t, values, "observations") {
		u, err := strconv.ParseUint(row[1], 0, 64)
		if err != nil {
			t.Fatal(err)
		}
		obs := SPPObservation{SatelliteID: row[0], PseudorangeM: math.Float64frombits(u)}
		config.Observations = append(config.Observations, obs)
		bySatellite[obs.SatelliteID] = obs
	}
	epoch := decodeRTKLIBEpoch(t, values, "rx_epoch_parts")
	defaults := DefaultRTKLIBSPPOptions()
	orbitalEqual(t, RTKLIBSPPOptions{ElevationMaskRad: math.Pi / 18, HasElevationMaskRad: true, FaultExclusion: RTKLIBFaultExclusionOff})(defaults, nil)
	orbitalEqual(t, RTKLIBFaultExclusion(1))(RTKLIBFaultExclusionOnFailure, nil)
	orbitalEqual(t, RTKLIBFaultExclusion(2))(RTKLIBFaultExclusionAlways, nil)
	nominal := orbitalResult[RTKLIBSPPSolution](t)(SolveRTKLIB(source, config, epoch, nil))
	checkRTKLIBSPPSolution(t, nominal, referenceField[referenceFields](t, values, "nominal"))
	faulted := config
	faulted.Observations = slices.Clone(config.Observations)
	faulted.Observations[0].PseudorangeM += 500
	always := defaults
	always.FaultExclusion = RTKLIBFaultExclusionAlways
	excluded := orbitalResult[RTKLIBSPPSolution](t)(SolveRTKLIB(source, faulted, epoch, &always))
	checkRTKLIBSPPSolution(t, excluded, referenceField[referenceFields](t, values, "excluded_always"))

	invalid := defaults
	invalid.ElevationMaskRad = math.NaN()
	_, err := SolveRTKLIB(source, config, epoch, &invalid)
	requireOrbitalError[*RTKLIBSPPError](t, err, StatusInvalidArgument, "invalid_input", "{}")
	assertOrbitalErrorText[*RTKLIBSPPError](t, err, "unsupported RTKLIB SPP input")
	var badMask *RTKLIBSPPError
	errors.As(err, &badMask)
	invalid = defaults
	invalid.FaultExclusion = RTKLIBFaultExclusion(99)
	_, err = SolveRTKLIB(source, config, epoch, &invalid)
	requireReferenceStatus(t, err, StatusInvalidArgument, "sidereon_solve_rtklib: invalid fault_exclusion 99")

	other := config
	other.Ionosphere = true
	// A period this long has no night, in which all coefficients give one delay.
	other.KlobucharAlpha, other.KlobucharBeta = [4]float64{4e-8}, [4]float64{4e5}
	if got := orbitalResult[RTKLIBSPPSolution](t)(SolveRTKLIB(source, other, epoch, nil)); got.PositionM == nominal.PositionM {
		t.Error("stated coefficients do not change the position")
	}

	unsupported := config
	unsupported.PseudorangeCode = PseudorangeCodeIonosphereFree
	_, err = SolveRTKLIB(source, unsupported, epoch, nil)
	requireOrbitalError[*RTKLIBSPPError](t, err, StatusInvalidArgument, "invalid_input", "{}")
	var badCode *RTKLIBSPPError
	errors.As(err, &badCode)
	orbitalEqual(t, true)(badMask.Equal(badCode), nil)
	unsupported.PseudorangeCode = PseudorangeCode(99)
	_, err = SolveRTKLIB(source, unsupported, epoch, nil)
	requireReferenceStatus(t, err, StatusInvalidArgument, "sidereon_solve_rtklib: unknown pseudorange_code 99")
	orbitalEqual(t, PseudorangeCodeSingleFrequency)(config.PseudorangeCode, nil)

	few := config
	few.Observations = config.Observations[:2]
	_, err = SolveRTKLIB(source, few, epoch, nil)
	requireOrbitalError[*RTKLIBSPPError](t, err, StatusSolve, "singular", "{}")
	var singular *RTKLIBSPPError
	errors.As(err, &singular)
	orbitalEqual(t, false)(badMask.Equal(singular), nil)

	poor := config
	poor.Observations = []SPPObservation{bySatellite["G02"], bySatellite["G05"], bySatellite["G09"], bySatellite["G30"]}
	_, err = SolveRTKLIB(source, poor, epoch, &RTKLIBSPPOptions{HasElevationMaskRad: true})
	requireOrbitalError[*RTKLIBSPPError](t, err, StatusSolve, "gdop", "{}")

	divergent := config
	divergent.Ionosphere, divergent.Troposphere = false, false
	divergent.Observations = slices.Clone(config.Observations)
	for i := range divergent.Observations {
		delta := 2e6
		if i%2 != 0 {
			delta = -delta
		}
		divergent.Observations[i].PseudorangeM += delta
	}
	_, err = SolveRTKLIB(source, divergent, epoch, &RTKLIBSPPOptions{ElevationMaskRad: -math.Pi})
	requireOrbitalError[*RTKLIBSPPError](t, err, StatusSolve, "iteration_limit", "{}")
}

func checkRTKLIBSPPSolution(t *testing.T, got RTKLIBSPPSolution, want referenceFields) {
	t.Helper()
	checkReferenceFloats(t, "receiver", got.PositionM[:], referenceField[[]referenceFloat](t, want, "position_m"))
	checkReferenceFloats(t, "clocks", got.InterSystemClockS[:], referenceField[[]referenceFloat](t, want, "inter_system_clock_s"))
	checkReferenceFloats(t, "residuals", got.ResidualsM, referenceField[[]referenceFloat](t, want, "residuals_m"))
	checkReferenceFloats(t, "variances", got.VariancesM2, referenceField[[]referenceFloat](t, want, "variances_m2"))
	checkReferenceDOP(t, "dop", got.DOP, referenceField[[]referenceFloat](t, want, "dop"))
	orbitalEqual(t, float64(referenceField[referenceFloat](t, want, "gps_clock_s")))(got.GPSClockS, nil)
	orbitalEqual(t, float64(referenceField[referenceFloat](t, want, "chi_square")))(got.ChiSquare, nil)
	orbitalEqual(t, referenceField[uint64](t, want, "iterations"))(got.Iterations, nil)
	excluded := referenceField[*string](t, want, "excluded")
	orbitalEqual(t, excluded != nil)(got.HasExcluded, nil)
	if excluded == nil {
		orbitalEqual(t, "")(got.Excluded, nil)
	} else {
		orbitalEqual(t, *excluded)(got.Excluded, nil)
	}
	if sats := referenceField[[]string](t, want, "used_satellites"); !slices.Equal(got.UsedSatellites, sats) {
		t.Errorf("satellites = %v, want %v", got.UsedSatellites, sats)
	}
}

func TestRTKLIBGeometryAndLoadingFixture(t *testing.T) {
	values := readReferenceFields(t, "rtklib")
	receiver := [3]float64{3546000, 527000, 5231000}
	positions := [][3]float64{
		{20200000, 13000000, 21500000}, {-21300000, 14500000, 20700000},
		{15200000, -22000000, 19500000}, {-18200000, -16000000, 21000000},
		{22000000, -12000000, 20200000}, {-12000000, 23000000, 18000000},
	}
	want := referenceField[[][]referenceFloat](t, values, "azel")
	wantChecked := referenceField[[][]referenceFloat](t, values, "try_azel")
	angles := make([]AzimuthElevationRad, len(positions))
	for i, position := range positions {
		angles[i] = orbitalResult[AzimuthElevationRad](t)(AzimuthElevationRTKLIB(receiver, position))
		checkReferenceFloats(t, "azimuth and elevation", []float64{angles[i].AzimuthRad, angles[i].ElevationRad}, want[i])
		checked := orbitalResult[AzimuthElevationRad](t)(TryAzimuthElevationRTKLIB(receiver, position))
		checkReferenceFloats(t, "checked azimuth and elevation", []float64{checked.AzimuthRad, checked.ElevationRad}, wantChecked[i])
	}
	undefined := orbitalResult[AzimuthElevationRad](t)(AzimuthElevationRTKLIB(receiver, receiver))
	if !math.IsNaN(undefined.AzimuthRad) || !math.IsNaN(undefined.ElevationRad) {
		t.Fatalf("coincident azimuth and elevation = %+v, want NaNs", undefined)
	}
	_, geometryErr := TryAzimuthElevationRTKLIB(receiver, receiver)
	requireOrbitalFamily(t, geometryErr, StatusInvalidArgument, EngineErrorFamilyDOP, "invalid_input",
		`{"field":"satellite","reason":"coincident with receiver"}`)
	_, geometryErr = TryAzimuthElevationRTKLIB(receiver, [3]float64{math.Inf(1), 0, 0})
	requireOrbitalFamily(t, geometryErr, StatusInvalidArgument, EngineErrorFamilyDOP, "invalid_input",
		`{"field":"satellite","reason":"not finite"}`)
	checkReferenceDOP(t, "dop zero mask", orbitalResult[DOP](t)(DOPRTKLIB(angles, 0)), referenceField[[]referenceFloat](t, values, "dop_0"))
	checkReferenceDOP(t, "dop ten degrees", orbitalResult[DOP](t)(DOPRTKLIB(angles, math.Pi/18)), referenceField[[]referenceFloat](t, values, "dop_10"))
	orbitalEqual(t, DOP{})(DOPRTKLIB(nil, 0))
	blq := referenceOceanLoading()
	displacement := orbitalResult[[3]float64](t)(OceanTideLoadingRTKLIB(receiver, 2024, 6, 15, 12.5, blq))
	checkReferenceFloats(t, "HARDISP", displacement[:], referenceField[[]referenceFloat](t, values, "ocean_tide_m"))
	_, err := OceanTideLoadingRTKLIB(receiver, 1969, 6, 15, 12.5, blq)
	requireReferenceStatus(t, err, StatusInvalidArgument, "sidereon_ocean_tide_loading_rtklib: invalid solid-earth tide input year: out of range")
	var tide *StationTideError
	if !errors.As(err, &tide) || tide.Kind != 1 || tide.InputKind != 5 || !tide.HasField || tide.Field != "year" || tide.HasReason {
		t.Fatalf("HARDISP year refusal = %+v", tide)
	}
}

func referenceOceanLoading() OceanLoadingBLQ {
	return OceanLoadingBLQ{
		AmplitudeM: [3][11]float64{
			{.00462, .00171, .00105, .00046, .00208, .00109, .00068, .00029, .00051, .00028, .00026},
			{.00148, .00046, .00033, .00013, .00055, .00044, .00018, .00011, .00017, .00009, .00008},
			{.00112, .00039, .00024, .00011, .00035, .00022, .00011, .00006, .00010, .00005, .00004},
		},
		PhaseDeg: [3][11]float64{
			{-63.7, -33.2, -85.2, -31.1, -67.3, -152.9, -69.5, 160.2, 6, 3.1, 1.5},
			{57.1, 86.2, 34, 88.5, 92.3, 12.1, 89.4, -27.5, -173.4, -176.2, -178.1},
			{64.2, 95.3, 41.6, 97.2, 54.8, -45.2, 51.3, -98.1, 15.2, 9.8, 4.1},
		},
	}
}

func TestDefaultPositioningAndTideFixture(t *testing.T) {
	fx := readReferenceFields(t, "default_models")
	sp3 := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, "trimmed.sp3")))
	result := orbitalResult[SPPSolution](t)(SolveSPP(sp3, usedSPPConfig()))
	spp := referenceField[referenceFields](t, fx, "spp")
	checkReferenceVector(t, spp, "position", result.PositionM)
	checkReferenceFloats(t, "residuals", result.ResidualsM, referenceField[[]referenceFloat](t, spp, "residuals"))
	orbitalEqual(t, float64(referenceField[referenceFloat](t, spp, "clock")))(result.ReceiverClockS, nil)
	orbitalEqual(t, referenceField[int](t, spp, "iterations"))(result.Metadata.Iterations, nil)
	orbitalEqual(t, float64(referenceField[referenceFloat](t, fx, "chi_square_inverse")))(ChiSquareInverse(.999, 1))
	orbitalEqual(t, float64(referenceField[referenceFloat](t, fx, "chi_square_inverse_survival")))(ChiSquareInverseSurvival(1e-15, 8))

	tide := orbitalResult[[3]float64](t)(SolidEarthTide(
		[3]float64{4075578.385, 931852.890, 4801570.154},
		[3]float64{137859926952.015, 54228127881.435, 23509422341.696},
		[3]float64{-179996231.920342, -312468450.131567, -169288918.592160},
		2009, 4, 13, 0,
	))
	checkReferenceVector(t, fx, "solid_earth_tide", tide)
}

func TestDefaultReducedOrbitFixture(t *testing.T) {
	fx := referenceField[referenceFields](t, readReferenceFields(t, "default_models"), "reduced")
	var samples []ECEFSample
	for hour, row := range referenceField[[][]referenceFloat](t, fx, "samples") {
		x, y, z := float64(row[0]), float64(row[1]), float64(row[2])
		samples = append(samples, ECEFSample{Epoch: CalendarEpoch{Year: 2020, Month: 6, Day: 25, Hour: hour}, XM: x, YM: y, ZM: z})
	}
	fit, stats, err := ReducedOrbitFit(samples, UTC, ReducedOrbitCircularSecular)
	if err != nil {
		t.Fatal(err)
	}
	checkReferenceFloats(t, "elements", []float64{fit.SemiMajorAxisM, fit.InclinationRad, fit.RAANRad, fit.RAANRateRadS,
		fit.RAANRateJ2RadS, fit.ArgumentOfLatitudeRad, fit.MeanMotionRadS}, referenceField[[]referenceFloat](t, fx, "elements"))
	orbitalEqual(t, float64(referenceField[referenceFloat](t, fx, "rms")))(stats.RMSM, nil)
	orbitalEqual(t, float64(referenceField[referenceFloat](t, fx, "max")))(stats.MaxM, nil)
	orbitalEqual(t, 12)(stats.SampleCount, nil)
}
