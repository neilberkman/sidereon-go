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
		// The reference values have the model of RTKLIB, which reads no weather.
		Models: SPPModelOptions{TroposphereModel: TroposphereRTKLIB},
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
// switches off and without the values that only they apply.
func withoutAtmosphere(config SPPConfig) SPPConfig {
	config.Ionosphere, config.Troposphere = false, false
	config.KlobucharAlpha, config.KlobucharBeta = [4]float64{}, [4]float64{}
	config.PressureHPA, config.TemperatureK, config.RelativeHumidity = 0, 0, 0
	config.Models = SPPModelOptions{}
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
// atmospheric corrections off. The robust loss and the ionosphere-free code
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

	s, err := solve(withoutAtmosphere(f.config))
	requireDGNSSBits(t, "v1", s, err, single)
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
	_, err = solveV2(fromInit)
	requireInvalidArgumentNaming(t, "v2 with the corrections of SPPInputsV2Init", err, "Base.Ionosphere")
	fromInit.Base.Ionosphere, fromInit.Base.Troposphere = false, false
	s, err = solveV2(fromInit)
	requireDGNSSBits(t, "v2 from SPPInputsV2Init", s, err, single)
	defaultValidation := initial.Policy.Validation
	withDefaultValidation := withoutAtmosphere(f.config)
	withDefaultValidation.Validation = &defaultValidation
	s, err = solve(withDefaultValidation)
	requireDGNSSBits(t, "v1 default validation", s, err, single)

	s, err = solveV2(SPPInputsV2{
		Base: withoutAtmosphere(f.config), RobustEnabled: true,
		Robust: SPPRobustConfig{HuberK: 1.0, ScaleFloorM: 2.0, MaxOuter: 50, OuterToleranceM: 1e-3},
	})
	requireDGNSSBits(t, "v2 robust", s, err, robustCase)

	ionosphereFree := withoutAtmosphere(f.config)
	ionosphereFree.PseudorangeCode = PseudorangeCodeIonosphereFree
	s, err = solve(ionosphereFree)
	requireDGNSSBits(t, "v1 ionosphere-free", s, err, free)
	s, err = solveV2(SPPInputsV2{Base: ionosphereFree})
	requireDGNSSBits(t, "v2 ionosphere-free", s, err, free)

	unknownCode := withoutAtmosphere(f.config)
	unknownCode.PseudorangeCode = PseudorangeCode(99)
	_, err = solve(unknownCode)
	requireInvalidArgumentNaming(t, "v1 unknown code", err, "pseudorange_code")
	_, err = solveV2(SPPInputsV2{Base: unknownCode})
	requireInvalidArgumentNaming(t, "v2 unknown code", err, "pseudorange_code")

	if _, err := SolveDGNSSPositionV2(nil, f.basePosition, f.base, f.rover, SPPInputsV2{Base: f.config}); err != ErrClosed {
		t.Fatalf("nil SP3 error = %v", err)
	}
}

// TestDGNSSAppliesPoliciesAndRefusesTheAtmosphere checks that the limits, the
// coarse search and the QZSS clock reach the rover solve, and that the
// atmospheric switches and the values only they apply are refused by name.
func TestDGNSSAppliesPoliciesAndRefusesTheAtmosphere(t *testing.T) {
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
	solveV3 := func(input SPPInputsV3) error {
		s, err := SolveDGNSSPositionV3(f.sp3, f.basePosition, f.base, f.rover, input)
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

	for field, state := range map[string]func(*SPPConfig){
		"Ionosphere":     func(v *SPPConfig) { v.Ionosphere = true },
		"Troposphere":    func(v *SPPConfig) { v.Troposphere = true },
		"KlobucharAlpha": func(v *SPPConfig) { v.KlobucharAlpha[1] = 1e-8 },
		"PressureHPA":    func(v *SPPConfig) { v.PressureHPA = 900 },
	} {
		config := plain
		state(&config)
		requireInvalidArgumentNaming(t, "v1 "+field, solve(config), "SPPConfig."+field)
	}

	// A policy applies to the rover solve: what it refuses gives no solution.
	policies := []struct {
		name   string
		policy SPPSolvePolicy
	}{
		{"max plausible radius", policy(func(v *SolutionValidationOptions) { v.MaxPlausibleRadiusM = v.MinPlausibleRadiusM + 1 })},
		{"min plausible radius", policy(func(v *SolutionValidationOptions) { v.MinPlausibleRadiusM = v.MaxPlausibleRadiusM - 1 })},
		{"max residual RMS", policy(func(v *SolutionValidationOptions) { v.MaxConvergedResidualRMSM = 1e-15 })},
		{"max PDOP", policy(func(v *SolutionValidationOptions) { v.HasMaxPDOP, v.MaxPDOP = true, 1e-6 })},
		{"max GDOP", policy(func(v *SolutionValidationOptions) { v.HasMaxGDOP, v.MaxGDOP = true, 1e-6 })},
	}
	for _, c := range policies {
		requireStatusCode(t, "v2 "+c.name, solveV2(SPPInputsV2{Base: plain, Policy: c.policy}), StatusSolve)
		requireStatusCode(t, "v3 "+c.name, solveV3(SPPInputsV3{Base: SPPInputsV2{Base: plain, Policy: c.policy}}), StatusSolve)
		validation := c.policy.Validation
		config := plain
		config.Validation = &validation
		requireStatusCode(t, "v2 base "+c.name, solveV2(SPPInputsV2{Base: config}), StatusSolve)
		requireStatusCode(t, "v1 "+c.name, solve(config), StatusSolve)
	}
	// A limit is stated without its switches too.
	requireStatusCode(t, "v2 limit without the switch", solveV2(SPPInputsV2{Base: plain, Policy: SPPSolvePolicy{Validation: SolutionValidationOptions{MaxPDOP: 1e-6}}}), StatusSolve)
	// The coarse search finds the rover from a start that gives no fix.
	far := plain
	far.InitialGuess = [4]float64{5e7, 0, 0, 0}
	if err := solve(far); err == nil {
		t.Error("the initial guess gives a fix without a coarse search")
	}
	if err := solveV2(SPPInputsV2{Base: far, Policy: SPPSolvePolicy{CoarseSearchSeeds: 16}}); err != nil {
		t.Errorf("coarse search: %v", err)
	}

	// The QZSS clock model reaches the rover solve; without a QZSS satellite it
	// changes nothing.
	separate := plain
	separate.Models = SPPModelOptions{QZSSClock: QZSSClockSeparate}
	if err := errors.Join(solve(separate), solveV2(SPPInputsV2{Base: plain, Models: separate.Models})); err != nil {
		t.Errorf("QZSS clock: %v", err)
	}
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
		if code == PseudorangeCodeIonosphereFree {
			_, err := SolveSPP(f.sp3, config)
			requireInvalidArgumentNaming(t, "SolveSPP with the ionosphere", err, "onosphere")
			config.Ionosphere, config.KlobucharAlpha, config.KlobucharBeta = false, [4]float64{}, [4]float64{}
		}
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
		if code == PseudorangeCodeIonosphereFree {
			config.Ionosphere, config.KlobucharAlpha, config.KlobucharBeta = false, [4]float64{}, [4]float64{}
		}
		config.Models.TroposphereModel = TroposphereRTKLIB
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
// the FDE solve matches sidereon-core's quality::fde_spp by bits.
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

// withoutIonosphere returns inputs with the ionosphere switched off and without
// the coefficients that only it applies.
func withoutIonosphere(inputs SPPInputsV2) SPPInputsV2 {
	inputs.Base.Ionosphere, inputs.Base.KlobucharAlpha, inputs.Base.KlobucharBeta = false, [4]float64{}, [4]float64{}
	inputs.BeidouKlobucharEnabled, inputs.BeidouKlobucharAlpha, inputs.BeidouKlobucharBeta = false, [4]float64{}, [4]float64{}
	return inputs
}
