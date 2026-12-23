//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"strings"
	"testing"
)

// dgnssFixture is the observation set of testdata/orbital/4.7/dgnss.json
// (scripts/orbital-fixtures, dynamics.py --dgnss) with a 4.6.0-style config
// whose ionosphere and troposphere corrections are on.
type dgnssFixture struct {
	golden       jsonTree
	sp3          *SP3
	basePosition [3]float64
	base, rover  []DGNSSObservation
	config       SPPConfig
}

func loadDGNSSFixture(t *testing.T) dgnssFixture {
	t.Helper()
	golden := loadEngineFixture(t, "dgnss.json")
	sp3, err := LoadSP3(readPositioningFixture(t, "trimmed.sp3"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sp3.Close() })
	f := dgnssFixture{golden: golden, sp3: sp3, basePosition: jsonVec3(t, jsonAt(t, golden, "base_position"))}
	satellites := jsonAt(t, golden, "satellites").([]any)
	for i := range satellites {
		pseudorange := jsonFloat(t, jsonAt(t, golden, "base_bits", i))
		f.base = append(f.base, DGNSSObservation{SatelliteID: satellites[i].(string), PseudorangeM: pseudorange})
		f.rover = append(f.rover, DGNSSObservation{SatelliteID: satellites[i].(string), PseudorangeM: pseudorange + jsonFloat(t, jsonAt(t, golden, "rover_offsets", i))})
	}
	f.config = SPPConfig{
		TRxJ2000S: 646272000.0, TRxSecondOfDayS: 43200.0, DayOfYear: 176.5,
		InitialGuess: [4]float64{4.5e6, 0.5e6, 4.5e6, 0}, Ionosphere: true, Troposphere: true, WithGeodetic: true,
		PressureHPA: 950.0, TemperatureK: 280.0, RelativeHumidity: 0.3,
	}
	for i := 0; i < 4; i++ {
		f.config.KlobucharAlpha[i] = jsonFloat(t, jsonAt(t, golden, "klobuchar_alpha", i))
		f.config.KlobucharBeta[i] = jsonFloat(t, jsonAt(t, golden, "klobuchar_beta", i))
	}
	for _, o := range f.rover {
		f.config.Observations = append(f.config.Observations, SPPObservation(o))
	}
	return f
}

// withoutAtmosphere returns config with the ionosphere and troposphere
// switches off. The Klobuchar and meteorology values stay, unread.
func withoutAtmosphere(config SPPConfig) SPPConfig {
	config.Ionosphere, config.Troposphere = false, false
	return config
}

func requireSPPSolutionBits(t *testing.T, label string, s SPPSolution, want any) {
	t.Helper()
	requireBits(t, label+".position", s.PositionM[:], jsonAt(t, want, "position"))
	requireBit(t, label+".clock", s.ReceiverClockS, jsonAt(t, want, "clock"))
	requireBits(t, label+".residuals", s.ResidualsM, jsonAt(t, want, "residuals"))
}

func requireDGNSSBits(t *testing.T, label string, solution *DGNSSSolution, err error, want any) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: %v", label, err)
	}
	defer func() { _ = solution.Close() }()
	s, err := solution.Solution()
	if err != nil {
		t.Fatal(err)
	}
	requireSPPSolutionBits(t, label, s, want)
	vector, length, err := solution.Baseline()
	if err != nil {
		t.Fatal(err)
	}
	requireBits(t, label+".baseline_vector", vector[:], jsonAt(t, want, "baseline_vector"))
	requireBit(t, label+".baseline", length, jsonAt(t, want, "baseline"))
}

func requireInvalidArgumentNaming(t *testing.T, label string, err error, detail string) {
	t.Helper()
	var status *StatusError
	if !errors.As(err, &status) || status.Code != StatusInvalidArgument || !strings.Contains(status.Detail, detail) {
		t.Fatalf("%s: err = %T %v, want StatusInvalidArgument naming %q", label, err, err, detail)
	}
}

// TestDGNSSSolvesMatchTheEngine pins both DGNSS solves to sidereon-core's
// dgnss::solve_position by bits. The engine solves the corrected rover with the
// atmospheric corrections off, so the 4.6.0-style config (corrections on, with
// Klobuchar coefficients and meteorology) and the same config with the
// switches off give the engine's bits; the generator asserts that the engine
// agrees with itself on both. The robust loss and the ionosphere-free code
// reach the solve.
func TestDGNSSSolvesMatchTheEngine(t *testing.T) {
	f := loadDGNSSFixture(t)
	single := jsonAt(t, f.golden, "cases", 0)
	robustCase := jsonAt(t, f.golden, "cases", 1)
	free := jsonAt(t, f.golden, "cases", 2)
	solve := func(config SPPConfig) (*DGNSSSolution, error) {
		return SolveDGNSSPosition(f.sp3, f.basePosition, f.base, f.rover, config)
	}
	solveV2 := func(input SPPInputsV2) (*DGNSSSolution, error) {
		return SolveDGNSSPositionV2(f.sp3, f.basePosition, f.base, f.rover, input)
	}

	s, err := solve(f.config)
	requireDGNSSBits(t, "v1 corrections on", s, err, single)
	s, err = solve(withoutAtmosphere(f.config))
	requireDGNSSBits(t, "v1 corrections off", s, err, single)
	s, err = solveV2(SPPInputsV2{Base: withoutAtmosphere(f.config)})
	requireDGNSSBits(t, "v2", s, err, single)

	// SPPInputsV2Init's policy is the default and is accepted.
	initial, err := SPPInputsV2Init()
	if err != nil {
		t.Fatal(err)
	}
	if !initial.Policy.UseValidationOptions {
		t.Fatal("SPPInputsV2Init policy does not use validation options")
	}
	fromInit := initial
	observations, guess := f.config.Observations, f.config.InitialGuess
	fromInit.Base.Observations, fromInit.Base.InitialGuess = observations, guess
	fromInit.Base.TRxJ2000S, fromInit.Base.TRxSecondOfDayS, fromInit.Base.DayOfYear = f.config.TRxJ2000S, f.config.TRxSecondOfDayS, f.config.DayOfYear
	fromInit.Base.WithGeodetic = true
	s, err = solveV2(fromInit)
	requireDGNSSBits(t, "v2 from SPPInputsV2Init", s, err, single)
	defaultValidation := initial.Policy.Validation
	withDefaultValidation := f.config
	withDefaultValidation.Validation = &defaultValidation
	s, err = solve(withDefaultValidation)
	requireDGNSSBits(t, "v1 default validation", s, err, single)

	s, err = solveV2(SPPInputsV2{
		Base: withoutAtmosphere(f.config), RobustEnabled: true,
		Robust: SPPRobustConfig{HuberK: 1.0, ScaleFloorM: 2.0, MaxOuter: 50, OuterToleranceM: 1e-3},
	})
	requireDGNSSBits(t, "v2 robust", s, err, robustCase)

	ionosphereFree := f.config
	ionosphereFree.PseudorangeCode = PseudorangeCodeIonosphereFree
	s, err = solve(ionosphereFree)
	requireDGNSSBits(t, "v1 ionosphere-free", s, err, free)
	s, err = solveV2(SPPInputsV2{Base: withoutAtmosphere(ionosphereFree)})
	requireDGNSSBits(t, "v2 ionosphere-free", s, err, free)

	unknownCode := f.config
	unknownCode.PseudorangeCode = PseudorangeCode(99)
	_, err = solve(unknownCode)
	requireInvalidArgumentNaming(t, "v1 unknown code", err, "pseudorange_code")
	_, err = solveV2(SPPInputsV2{Base: withoutAtmosphere(unknownCode)})
	requireInvalidArgumentNaming(t, "v2 unknown code", err, "pseudorange_code")

	if _, err := SolveDGNSSPositionV2(nil, f.basePosition, f.base, f.rover, SPPInputsV2{Base: f.config}); err != ErrClosed {
		t.Fatalf("nil SP3 error = %v", err)
	}
}

// TestDGNSSRefusesInputsItDoesNotApply pins the refusals of inputs the DGNSS
// solve does not apply: the atmospheric switches of SolveDGNSSPositionV2, a
// solve policy or validation other than the default, and model options. An
// enabled max GDOP keeps C's own refusal. Fields that are read only in a mode
// that is off are not checked.
func TestDGNSSRefusesInputsItDoesNotApply(t *testing.T) {
	f := loadDGNSSFixture(t)
	plain := withoutAtmosphere(f.config)
	solve := func(config SPPConfig) error {
		s, err := SolveDGNSSPosition(f.sp3, f.basePosition, f.base, f.rover, config)
		if err == nil {
			_ = s.Close()
		}
		return err
	}
	solveV2 := func(input SPPInputsV2) error {
		s, err := SolveDGNSSPositionV2(f.sp3, f.basePosition, f.base, f.rover, input)
		if err == nil {
			_ = s.Close()
		}
		return err
	}
	initial, err := SPPInputsV2Init()
	if err != nil {
		t.Fatal(err)
	}
	limits := initial.Policy.Validation
	policy := func(edit func(*SolutionValidationOptions)) SPPSolvePolicy {
		v := limits
		edit(&v)
		return SPPSolvePolicy{UseValidationOptions: true, Validation: v}
	}

	atmospheric := []struct {
		name  string
		input SPPInputsV2
		field string
	}{
		{"ionosphere", SPPInputsV2{Base: SPPConfig{Ionosphere: true}}, "Base.Ionosphere"},
		{"troposphere", SPPInputsV2{Base: SPPConfig{Troposphere: true}}, "Base.Troposphere"},
		{"BeiDou Klobuchar", SPPInputsV2{BeidouKlobucharEnabled: true}, "BeidouKlobucharEnabled"},
	}
	for _, c := range atmospheric {
		input := c.input
		input.Base.Observations, input.Base.TRxJ2000S, input.Base.TRxSecondOfDayS = plain.Observations, plain.TRxJ2000S, plain.TRxSecondOfDayS
		input.Base.DayOfYear, input.Base.InitialGuess = plain.DayOfYear, plain.InitialGuess
		requireInvalidArgumentNaming(t, "v2 "+c.name, solveV2(input), c.field)
	}

	policies := []struct {
		name   string
		policy SPPSolvePolicy
		field  string
	}{
		{"max plausible radius", policy(func(v *SolutionValidationOptions) { v.MaxPlausibleRadiusM = 1 }), "MaxPlausibleRadiusM"},
		{"min plausible radius", policy(func(v *SolutionValidationOptions) { v.MinPlausibleRadiusM = 1 }), "MinPlausibleRadiusM"},
		{"max residual RMS", policy(func(v *SolutionValidationOptions) { v.MaxConvergedResidualRMSM = 1e-9 }), "MaxConvergedResidualRMSM"},
		{"max PDOP", policy(func(v *SolutionValidationOptions) { v.HasMaxPDOP, v.MaxPDOP = true, 1e-6 }), "MaxPDOP"},
		{"coarse search", SPPSolvePolicy{CoarseSearchEnabled: true, CoarseSearchSeeds: 3}, "CoarseSearchEnabled"},
	}
	for _, c := range policies {
		requireInvalidArgumentNaming(t, "v2 "+c.name, solveV2(SPPInputsV2{Base: plain, Policy: c.policy}), c.field)
		if c.policy.UseValidationOptions {
			validation := c.policy.Validation
			viaBase := plain
			viaBase.Validation = &validation
			requireInvalidArgumentNaming(t, "v2 base "+c.name, solveV2(SPPInputsV2{Base: viaBase}), c.field)
			config := f.config
			config.Validation = &validation
			requireInvalidArgumentNaming(t, "v1 "+c.name, solve(config), c.field)
		}
	}

	// Limits are read only with UseValidationOptions, and the seed count only
	// with coarse search: values left there are not checked.
	unread := SPPSolvePolicy{Validation: SolutionValidationOptions{MaxPlausibleRadiusM: 1, HasMaxPDOP: true, MaxPDOP: 1e-6}, CoarseSearchSeeds: 3}
	if err := solveV2(SPPInputsV2{Base: plain, Policy: unread}); err != nil {
		t.Fatalf("v2 unread policy fields: %v", err)
	}

	// A GDOP limit is refused like every other stated limit.
	maxGDOP := limits
	maxGDOP.HasMaxGDOP, maxGDOP.MaxGDOP = true, 1e-6
	maxGDOP.MaxPlausibleRadiusM = 1
	gdopConfig := f.config
	gdopConfig.Validation = &maxGDOP
	gdopConfig.Models = SPPModelOptions{TroposphereModel: TroposphereSaastamoinenNiell}
	requireInvalidArgumentNaming(t, "v1 max GDOP", solve(gdopConfig), "policy.validation")
	requireInvalidArgumentNaming(t, "v2 max GDOP", solveV2(SPPInputsV2{Base: SPPConfig{Ionosphere: true}, Policy: SPPSolvePolicy{UseValidationOptions: true, Validation: maxGDOP}}), "policy.validation")

	withModels := f.config
	withModels.Models = SPPModelOptions{TroposphereModel: TroposphereSaastamoinenNiell}
	requireInvalidArgumentNaming(t, "v1 models", solve(withModels), "model options")
	requireInvalidArgumentNaming(t, "v2 models", solveV2(SPPInputsV2{Base: plain, Models: SPPModelOptions{QZSSClock: QZSSClockSeparate}}), "model options")
}

// TestPseudorangeCodeReachesSPPAndFDE pins SPPConfig.PseudorangeCode on the
// SP3 single-point and FDE solves, with the ionosphere and troposphere
// corrections on, to sidereon-core's positioning::solve_with_policy and
// quality::fde_spp by bits. The FDE cases also pin that the Klobuchar
// coefficients of config reach the FDE solve. The broadcast case pins the code
// on the legacy broadcast entry point.
func TestPseudorangeCodeReachesSPPAndFDE(t *testing.T) {
	f := loadDGNSSFixture(t)
	options, err := DefaultFDEOptions()
	if err != nil {
		t.Fatal(err)
	}
	for i, code := range []PseudorangeCode{PseudorangeCodeSingleFrequency, PseudorangeCodeIonosphereFree} {
		config := f.config
		config.PseudorangeCode = code
		label := jsonAt(t, f.golden, "spp", i, "name").(string)

		s, err := SolveSPP(f.sp3, config)
		if err != nil {
			t.Fatalf("SolveSPP %s: %v", label, err)
		}
		requireSPPSolutionBits(t, "SolveSPP "+label, s, jsonAt(t, f.golden, "spp", i))

		handle, err := SolveSPPV2(f.sp3, SPPInputsV2{Base: config})
		if err != nil {
			t.Fatalf("SolveSPPV2 %s: %v", label, err)
		}
		s, err = handle.Solution()
		_ = handle.Close()
		if err != nil {
			t.Fatal(err)
		}
		requireSPPSolutionBits(t, "SolveSPPV2 "+label, s, jsonAt(t, f.golden, "spp", i))

		result, err := SolveFDE(f.sp3, config, options)
		if err != nil {
			t.Fatalf("SolveFDE %s: %v", label, err)
		}
		s, err = result.Solution()
		_ = result.Close()
		if err != nil {
			t.Fatal(err)
		}
		requireSPPSolutionBits(t, "SolveFDE "+label, s, jsonAt(t, f.golden, "fde", i))
	}

	// The legacy broadcast entry point, at the first ESBC epoch as RINEX
	// assembly with its defaults gives it, against positioning::solve_broadcast.
	_, nav, obs := loadTestSP3AndNav(t)
	assembled, err := SPPInputsFromRINEXObs(obs, nav, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = assembled.Close() })
	epoch, err := assembled.EpochInputs(0)
	if err != nil {
		t.Fatal(err)
	}
	if epoch.Base.PseudorangeCode != PseudorangeCodeSingleFrequency {
		t.Fatalf("assembled PseudorangeCode = %v", epoch.Base.PseudorangeCode)
	}
	for i, code := range []PseudorangeCode{PseudorangeCodeSingleFrequency, PseudorangeCodeIonosphereFree} {
		config := epoch.Base
		config.PseudorangeCode = code
		s, err := SolveBroadcast(nav, config)
		if err != nil {
			t.Fatalf("SolveBroadcast %v: %v", code, err)
		}
		requireSPPSolutionBits(t, "SolveBroadcast "+jsonAt(t, f.golden, "broadcast", i, "name").(string), s, jsonAt(t, f.golden, "broadcast", i))
	}

	unknown := f.config
	unknown.PseudorangeCode = PseudorangeCode(99)
	_, err = SolveSPP(f.sp3, unknown)
	requireInvalidArgumentNaming(t, "SolveSPP unknown code", err, "pseudorange_code")
	_, err = SolveFDE(f.sp3, unknown, options)
	requireInvalidArgumentNaming(t, "SolveFDE unknown code", err, "pseudorange_code")
}

// TestFDEPassesKlobucharCoefficients pins that the Klobuchar coefficients of
// SPPConfig reach SolveFDE: with the ionosphere and troposphere corrections on,
// the FDE solve matches sidereon-core's quality::fde_spp by bits. (The
// meteorology is passed as well; the RTKLIB troposphere of this entry point
// does not read it.)
func TestFDEPassesKlobucharCoefficients(t *testing.T) {
	f := loadDGNSSFixture(t)
	options, err := DefaultFDEOptions()
	if err != nil {
		t.Fatal(err)
	}
	result, err := SolveFDE(f.sp3, f.config, options)
	if err != nil {
		t.Fatal(err)
	}
	s, err := result.Solution()
	_ = result.Close()
	if err != nil {
		t.Fatal(err)
	}
	requireSPPSolutionBits(t, "SolveFDE", s, jsonAt(t, f.golden, "fde", 0))
}
