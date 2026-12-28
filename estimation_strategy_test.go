//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"math"
	"reflect"
	"slices"
	"testing"
)

func TestEstimationStrategies(t *testing.T) {
	targets := map[EstimationTechnique]EstimationTarget{
		EstimationTechniqueSPP: EstimationTargetSkyfield, EstimationTechniqueRTK: EstimationTargetRTKLIB, EstimationTechniquePPP: EstimationTargetPPPOracle,
	}
	for technique, target := range targets {
		reference := orbitalResult[EstimationStrategy](t)(ReferenceEstimationStrategy(technique))
		canonical := orbitalResult[EstimationStrategy](t)(CanonicalEstimationStrategy(technique))
		if reference != (EstimationStrategy{Technique: technique, Target: target}) || canonical != (EstimationStrategy{Technique: technique, Canonical: true}) {
			t.Errorf("strategies of %d = %+v, %+v", technique, reference, canonical)
		}
		if a, b := orbitalResult[EstimationRecipe](t)(reference.Recipe()), orbitalResult[EstimationRecipe](t)(canonical.Recipe()); a == b {
			t.Errorf("both strategies of %d have the recipe %+v", technique, a)
		}
		policy := orbitalResult[EstimationAmbiguityPolicy](t)(reference.AmbiguityPolicy(2.5, 4))
		if policy.Present != (technique != EstimationTechniqueSPP) || policy.Present && policy.RatioThreshold != 2.5 {
			t.Errorf("ambiguities of %d = %+v", technique, policy)
		}
		if _, err := (EstimationStrategy{Technique: technique, Target: EstimationTargetSciPy}).Recipe(); err == nil {
			t.Errorf("technique %d has a strategy of SciPy", technique)
		}
	}
	if policy := orbitalResult[EstimationAmbiguityPolicy](t)(SequentialAmbiguityPolicy(3)); !policy.Present || policy.RatioThreshold != 3 {
		t.Errorf("sequential ambiguities = %+v", policy)
	}
	if _, err := CanonicalEstimationStrategy(3); err == nil {
		t.Error("an unknown technique is accepted")
	}
}

func TestPositionsUnderStrategiesAndSolvers(t *testing.T) {
	nav, input := usualSolve(t)
	position := func(handle *SPPSolutionHandle, err error) SPPSolution {
		t.Helper()
		return orbitalResult[SPPSolution](t)(orbitalResource[*SPPSolutionHandle](t)(handle, err).Solution())
	}
	usual := position(SolveSPPV3(nav, input))
	reference := orbitalResult[EstimationStrategy](t)(ReferenceEstimationStrategy(EstimationTechniqueSPP))
	if got := position(SolveSPPWithStrategy(nav, input, reference, NequickGArithmeticExact)); !reflect.DeepEqual(got, usual) {
		t.Errorf("the reference strategy gives %+v, want %+v", got, usual)
	}
	canonical := orbitalResult[EstimationStrategy](t)(CanonicalEstimationStrategy(EstimationTechniqueSPP))
	if got := position(SolveSPPWithStrategy(nav, input, canonical, NequickGArithmeticExact)); distanceM(got.PositionM, usual.PositionM) > 1 {
		t.Errorf("the canonical strategy is %g m away", distanceM(got.PositionM, usual.PositionM))
	}
	// The solvers take other steps than SolveSPPV3 and stop at another place, but agree with each other.
	first := position(SolveSPPWithSolver(nav, input, SolverRecipeOwnedDeterministicTRF, NequickGArithmeticExact))
	if distanceM(first.PositionM, usual.PositionM) > 0.1 {
		t.Errorf("the solvers are %g m away", distanceM(first.PositionM, usual.PositionM))
	}
	for solver := SolverRecipeOwnedDeterministicTRF; solver <= SolverRecipeOwnedDeterministicCholesky; solver++ {
		if got := position(SolveSPPWithSolver(nav, input, solver, NequickGArithmeticExact)); distanceM(got.PositionM, first.PositionM) > 1e-4 {
			t.Errorf("solver %d is %g m away", solver, distanceM(got.PositionM, first.PositionM))
		}
	}
	if _, err := SolveSPPWithSolver(nav, input, 99, NequickGArithmeticExact); err == nil {
		t.Error("an unknown solver is accepted")
	}
	other := orbitalResult[EstimationStrategy](t)(ReferenceEstimationStrategy(EstimationTechniqueRTK))
	if _, err := SolveSPPWithStrategy(nav, input, other, NequickGArithmeticExact); err == nil {
		t.Error("a strategy for baselines is accepted for a position")
	}
	if _, err := SolveSPPWithStrategy(nil, input, reference, NequickGArithmeticExact); err == nil {
		t.Error("no source is accepted")
	}
}

func TestBaselinesUnderAStrategy(t *testing.T) {
	config := syntheticRTKFixedConfig(t)
	reference := orbitalResult[EstimationStrategy](t)(ReferenceEstimationStrategy(EstimationTechniqueRTK))
	float := RTKFloatConfig{Epochs: config.Epochs, BaseECEFM: config.BaseECEFM, AmbiguityIDs: config.AmbiguityIDs, InitialBaselineM: config.InitialBaselineM, Model: config.Model, Options: config.FloatOptions}
	wantFloat := orbitalResult[RTKFloatMetadata](t)(orbitalResource[*RTKFloatSolution](t)(SolveRTKFloat(float)).Metadata())
	if got := orbitalResult[RTKFloatMetadata](t)(orbitalResource[*RTKFloatSolution](t)(SolveRTKFloatWithStrategy(float, reference)).Metadata()); !reflect.DeepEqual(got, wantFloat) {
		t.Errorf("float = %+v, want %+v", got, wantFloat)
	}
	want := orbitalResult[RTKFixedMetadata](t)(orbitalResource[*RTKFixedSolution](t)(SolveRTKFixed(config)).Metadata())
	if got := orbitalResult[RTKFixedMetadata](t)(orbitalResource[*RTKFixedSolution](t)(SolveRTKFixedWithStrategy(config, reference)).Metadata()); !reflect.DeepEqual(got, want) {
		t.Errorf("fixed = %+v, want %+v", got, want)
	}
	other := orbitalResult[EstimationStrategy](t)(ReferenceEstimationStrategy(EstimationTechniqueSPP))
	if _, err := SolveRTKFloatWithStrategy(float, other); err == nil {
		t.Error("a strategy for positions is accepted for a baseline")
	}
	if _, err := SolveRTKFixedWithStrategy(config, other); err == nil {
		t.Error("a strategy for positions is accepted for a fixed baseline")
	}
}

func TestPrecisePositionsUnderAStrategy(t *testing.T) {
	sp3, floatConfig, fixedConfig, _ := pppFixture(t)
	reference := orbitalResult[EstimationStrategy](t)(ReferenceEstimationStrategy(EstimationTechniquePPP))
	usual := orbitalResource[*PPPFloatSolution](t)(SolvePPPFloat(sp3, floatConfig))
	stated := orbitalResource[*PPPFloatSolution](t)(SolvePPPFloatWithStrategy(sp3, floatConfig, reference))
	if got, want := orbitalResult[PPPFloatMetadata](t)(stated.Metadata()), orbitalResult[PPPFloatMetadata](t)(usual.Metadata()); !reflect.DeepEqual(got, want) {
		t.Errorf("float = %+v, want %+v", got, want)
	}
	usualFixed := orbitalResource[*PPPFixedSolution](t)(SolvePPPFixed(sp3, usual, fixedConfig))
	fixed := orbitalResource[*PPPFixedSolution](t)(SolvePPPFixedWithStrategy(sp3, stated, fixedConfig, reference))
	if got, want := orbitalResult[PPPFixedMetadata](t)(fixed.Metadata()), orbitalResult[PPPFixedMetadata](t)(usualFixed.Metadata()); !reflect.DeepEqual(got, want) {
		t.Errorf("fixed = %+v, want %+v", got, want)
	}
	residuals := orbitalResult[[]PPPFloatResidual](t)(fixed.Residuals())
	if len(residuals) != len(floatConfig.Epochs[0].Observations) {
		t.Errorf("%d residuals of the fixed solution", len(residuals))
	}
	behind := orbitalResource[*PPPFloatSolution](t)(fixed.FloatSolution())
	if got, want := orbitalResult[PPPFloatMetadata](t)(behind.Metadata()), orbitalResult[PPPFloatMetadata](t)(stated.Metadata()); !reflect.DeepEqual(got, want) {
		t.Errorf("float solution of the fixed one = %+v, want %+v", got, want)
	}
	canonicalOfSPP := orbitalResult[EstimationStrategy](t)(CanonicalEstimationStrategy(EstimationTechniqueSPP))
	if _, err := SolvePPPFloatWithStrategy(sp3, floatConfig, canonicalOfSPP); err == nil {
		t.Error("a strategy of another technique is accepted")
	}
}

func TestResidualDiagnostics(t *testing.T) {
	probability := 0.05
	got := orbitalResult[ResidualDiagnostics](t)(ResidualDiagnosticsOf([]float64{1, -2, 2}, []float64{4, 1, 0.25}, 1, &probability))
	if !slices.Equal(got.NormalizedResiduals, []float64{2, -2, 1}) || got.ParameterCount != 1 || got.DegreesOfFreedom != 2 || got.WeightedSumSquares != 9 || math.Abs(got.RMSM-math.Sqrt(3)) > 1e-15 || !got.HasReducedChiSquare || got.ReducedChiSquare != 4.5 {
		t.Errorf("diagnostics = %+v", got)
	}
	// The quantile of two degrees of freedom is -2 ln(p).
	if !got.HasWorstIndex || got.WorstIndex > 1 || !got.HasChiSquareThreshold || math.Abs(got.ChiSquareThreshold+2*math.Log(probability)) > 1e-9 || got.Consistent {
		t.Errorf("test of the residuals = %+v", got)
	}
	plain := orbitalResult[ResidualDiagnostics](t)(ResidualDiagnosticsOf([]float64{1, -2}, nil, 2, nil))
	if !slices.Equal(plain.NormalizedResiduals, []float64{1, -2}) || plain.DegreesOfFreedom != 0 || plain.HasReducedChiSquare || plain.HasChiSquareThreshold {
		t.Errorf("diagnostics without weights = %+v", plain)
	}
	for name, weights := range map[string][]float64{"an empty list": {}, "a missing weight": {1}, "a negative weight": {1, -1}} {
		if _, err := ResidualDiagnosticsOf([]float64{1, -2}, weights, 1, nil); err == nil {
			t.Errorf("%s is accepted", name)
		}
	}
	if _, err := ResidualDiagnosticsOf([]float64{1}, nil, -1, nil); err == nil {
		t.Error("a negative number of parameters is accepted")
	}
}

func TestValidateSolutionValues(t *testing.T) {
	nav, input := usualSolve(t)
	values := SolutionValuesOf(orbitalResult[SPPSolution](t)(orbitalResource[*SPPSolutionHandle](t)(SolveSPPV3(nav, input)).Solution()))
	if !values.HasPDOP || !values.HasSingleClockGDOP {
		t.Fatalf("values = %+v", values)
	}
	if err := ValidateSolutionValues(values, SolutionValidationOptions{}); err != nil {
		t.Errorf("a solution is refused: %v", err)
	}
	refusals := map[string]func(*SolutionValues, *SolutionValidationOptions){
		"no dilution of precision": func(v *SolutionValues, _ *SolutionValidationOptions) { v.HasPDOP, v.PDOP = false, 0 },
		"a PDOP over the limit":    func(v *SolutionValues, o *SolutionValidationOptions) { o.HasMaxPDOP, o.MaxPDOP = true, v.PDOP/2 },
		"a GDOP over the limit": func(v *SolutionValues, o *SolutionValidationOptions) {
			o.HasMaxGDOP, o.MaxGDOP = true, v.SingleClockGDOP/2
		},
		"a limit without a GDOP": func(v *SolutionValues, o *SolutionValidationOptions) {
			v.HasSingleClockGDOP, v.SingleClockGDOP = false, 0
			o.HasMaxGDOP, o.MaxGDOP = true, 100
		},
		"a position inside the Earth": func(v *SolutionValues, _ *SolutionValidationOptions) { v.PositionECEFM = [3]float64{1, 1, 1} },
	}
	for name, change := range refusals {
		changed, options := values, SolutionValidationOptions{}
		change(&changed, &options)
		if err := ValidateSolutionValues(changed, options); err == nil {
			t.Errorf("%s is accepted", name)
		}
	}
}

func TestDopplerAndRangeRate(t *testing.T) {
	const carrier = 1575.42e6
	rate := orbitalResult[float64](t)(DopplerToRangeRate(1000, carrier))
	if want := -1000 * testLightSpeedMPerS / carrier; math.Abs(rate-want) > 1e-12*math.Abs(want) {
		t.Errorf("range rate = %g m/s, want %g", rate, want)
	}
	if doppler := orbitalResult[float64](t)(RangeRateToDoppler(rate, carrier)); math.Abs(doppler-1000) > 1e-9 {
		t.Errorf("Doppler = %g Hz", doppler)
	}
	for _, bad := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if _, err := DopplerToRangeRate(1, bad); err == nil {
			t.Errorf("the carrier %g is accepted", bad)
		}
		if _, err := RangeRateToDoppler(1, bad); err == nil {
			t.Errorf("the carrier %g is accepted for a Doppler shift", bad)
		}
	}
}

func TestARAIMGeometryOfASolution(t *testing.T) {
	nav, input := usualSolve(t)
	handle := orbitalResource[*SPPSolutionHandle](t)(SolveSPPV3(nav, input))
	solution := orbitalResult[SPPSolution](t)(handle.Solution())
	geometry, _, err := ARAIMGeometryFromSolution(handle, nav, input.Base.Base.TRxJ2000S)
	if err != nil {
		t.Fatal(err)
	}
	satellites := []string{}
	for _, row := range geometry.Rows {
		satellites = append(satellites, row.SatelliteID)
		if norm := math.Sqrt(row.LineOfSight.EX*row.LineOfSight.EX + row.LineOfSight.EY*row.LineOfSight.EY + row.LineOfSight.EZ*row.LineOfSight.EZ); math.Abs(norm-1) > 1e-12 || row.ElevationRad <= 0 {
			t.Errorf("row %+v", row)
		}
	}
	if !slices.Equal(satellites, solution.UsedSatelliteIDs) || len(geometry.ClockSystems) == 0 {
		t.Errorf("satellites %v, clocks %v, want %v", satellites, geometry.ClockSystems, solution.UsedSatelliteIDs)
	}
	model := ARAIMSatelliteModel{SigmaURAM: 1, SigmaUREM: 0.5, NominalBiasM: 0.75, SatelliteFaultProbability: 1e-5}
	ism := ARAIMISM{}
	for _, system := range geometry.ClockSystems {
		ism.Constellations = append(ism.Constellations, ARAIMConstellationISM{System: system, ConstellationFaultProbability: 1e-4, DefaultSatellite: model})
	}
	allocation := orbitalResult[ARAIMAllocation](t)(ARAIMAllocationLPV200())
	allocation.MaxFaultOrder = 1
	modes := orbitalResult[[]ARAIMFaultHypothesis](t)(EnumerateARAIMFaultModes(geometry, ism, allocation))
	if len(modes) < len(satellites)+1 || len(modes[0].ExcludedSatellites) != 0 || modes[0].HasExcludedConstellation {
		t.Fatalf("fault modes = %+v", modes)
	}
	single, constellations := map[string]bool{}, 0
	for _, mode := range modes[1:] {
		if mode.HasExcludedConstellation {
			constellations++
		} else if len(mode.ExcludedSatellites) == 1 {
			single[mode.ExcludedSatellites[0]] = true
		}
		if mode.Prior <= 0 || mode.Prior >= 1 {
			t.Errorf("mode %+v", mode)
		}
	}
	if len(single) != len(satellites) || constellations != len(ism.Constellations) {
		t.Errorf("%d satellites and %d constellations have a mode", len(single), constellations)
	}
	report := orbitalResource[*ARAIMResult](t)(RunARAIM(geometry, ism, allocation))
	if summary := orbitalResult[ARAIMSummary](t)(report.Summary()); summary.FaultModeCount != len(modes) {
		t.Errorf("%d fault modes, the protection levels have %d", len(modes), summary.FaultModeCount)
	}
	allocation.MaxFaultOrder = -1
	if _, err := EnumerateARAIMFaultModes(geometry, ism, allocation); err == nil {
		t.Error("a negative order of faults is accepted")
	}
	if _, _, err := ARAIMGeometryFromSolution(nil, nav, 0); err != ErrClosed {
		t.Errorf("no solution: %v", err)
	}
}
