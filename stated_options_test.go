//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

func statedOptionsSources(t *testing.T) (*SP3, *BroadcastEphemeris) {
	t.Helper()
	sp3 := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, "trimmed.sp3")))
	nav := orbitalResource[*BroadcastEphemeris](t)(ParseBroadcastEphemeris(readPositioningFixture(t, "nav/ESBC00DNK_R_20201770000_01D_MN.rnx")))
	return sp3, nav
}

func detachedFallback(t *testing.T) func(*SourcedSolution, error) SPPSolution {
	return func(solution *SourcedSolution, err error) SPPSolution {
		t.Helper()
		solution = orbitalResource[*SourcedSolution](t)(solution, err)
		return orbitalResult[SPPSolution](t)(solution.Solution())
	}
}

func TestFallbackAppliesModelsAndLimits(t *testing.T) {
	sp3, nav := statedOptionsSources(t)
	config := usedSPPConfig()
	config.Troposphere, config.PressureHPA, config.TemperatureK, config.RelativeHumidity = true, 1013.25, 288.15, 0.5
	plain := detachedFallback(t)(SolveWithFallback([]*SP3{sp3}, nav, config, StalenessPolicyDefault()))

	models := config
	models.Models.TroposphereModel = TroposphereSaastamoinenNiell
	niell := detachedFallback(t)(SolveWithFallback([]*SP3{sp3}, nav, models, StalenessPolicyDefault()))
	if niell.PositionM == plain.PositionM {
		t.Fatal("the troposphere model has no effect in the fallback solve")
	}
	if direct := orbitalResult[SPPSolution](t)(SolveSPP(sp3, models)); direct.PositionM != niell.PositionM {
		t.Fatalf("fallback %v, direct solve %v", niell.PositionM, direct.PositionM)
	}

	limits := orbitalResult[SolutionValidationOptions](t)(SolutionValidationOptionsInit())
	accepted := config
	accepted.Validation = &limits
	if got := detachedFallback(t)(SolveWithFallback([]*SP3{sp3}, nav, accepted, StalenessPolicyDefault())); !reflect.DeepEqual(got, plain) {
		t.Fatalf("limits that accept the fix changed it: %+v, want %+v", got, plain)
	}
	for kind, change := range map[string]func(*SolutionValidationOptions){
		"degenerate_geometry_gdop": func(v *SolutionValidationOptions) { v.HasMaxGDOP, v.MaxGDOP = true, 0.01 },
		"degenerate_geometry_pdop": func(v *SolutionValidationOptions) { v.HasMaxPDOP, v.MaxPDOP = true, 0.01 },
		"implausible_position":     func(v *SolutionValidationOptions) { v.MaxPlausibleRadiusM = v.MinPlausibleRadiusM + 1 },
	} {
		for status, products := range map[FallbackStatus][]*SP3{FallbackPreciseSolve: {sp3}, FallbackBroadcastSolve: nil} {
			strict := limits
			change(&strict)
			refused := config
			refused.Validation = &strict
			if products == nil {
				epoch := broadcastEpoch(t, nav)
				epoch.Validation = &strict
				refused = epoch
			}
			solution, err := SolveWithFallback(products, nav, refused, StalenessPolicyDefault())
			if solution != nil {
				t.Fatalf("%s: a refused fix was returned", kind)
			}
			var fallback *FallbackError
			var engine *EngineError
			if !errors.As(err, &fallback) || fallback.Status != status || !errors.As(err, &engine) || engine.Family != EngineErrorFamilySpp {
				t.Fatalf("%s: %T %v, want status %d", kind, err, err, status)
			}
			cause := engine.TypedFields["cause"].Object
			for cause["kind"].String != kind {
				next, ok := cause["fields"].Object["cause"]
				if !ok {
					t.Fatalf("%s: causes %s", kind, engine.Fields)
				}
				cause = next.Object
			}
		}
	}
}

// broadcastEpoch returns the first epoch of the receiver file of nav.
func broadcastEpoch(t *testing.T, nav *BroadcastEphemeris) SPPConfig {
	t.Helper()
	obs := orbitalResource[*RINEXObservation](t)(ParseRINEXObservation(readPositioningFixture(t, "obs/ESBC00DNK_R_20201770000_01D_30S_MO_trim.rnx")))
	inputs := orbitalResource[*RINEXSPPInputs](t)(SPPInputsFromRINEXObs(obs, nav, nil))
	return orbitalResult[SPPInputsV2](t)(inputs.EpochInputs(0)).Base
}

func TestFallbackV2Options(t *testing.T) {
	sp3, nav := statedOptionsSources(t)
	options := orbitalResult[FallbackOptions](t)(DefaultFallbackOptions())
	if options.Staleness != StalenessPolicyDefault() || options.NequickGArithmetic != NequickGArithmeticExact || options.Policy != nil || options.BroadcastInputs != nil {
		t.Fatalf("default options %+v", options)
	}
	config := usedSPPConfig()
	input := SPPInputsV3{Base: SPPInputsV2{Base: config}}
	want := detachedFallback(t)(SolveWithFallback([]*SP3{sp3}, nav, config, StalenessPolicyDefault()))
	for label, options := range map[string]*FallbackOptions{"nil": nil, "defaults": &options} {
		if got := detachedFallback(t)(SolveWithFallbackV2([]*SP3{sp3}, nav, input, options)); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: %+v, want %+v", label, got, want)
		}
	}

	other := input
	options.BroadcastInputs = &other
	if got := detachedFallback(t)(SolveWithFallbackV2([]*SP3{sp3}, nav, input, &options)); !reflect.DeepEqual(got, want) {
		t.Fatalf("equal broadcast inputs: %+v, want %+v", got, want)
	}
	other.Base.Base.TRxJ2000S++
	_, err := SolveWithFallbackV2([]*SP3{sp3}, nav, input, &options)
	var engine *EngineError
	if !errors.As(err, &engine) || engine.Kind != "fallback_broadcast_inputs" {
		t.Fatalf("other receive time: %T %v", err, err)
	}
	options.BroadcastInputs = nil

	inside := input
	inside.Base.Policy = SPPSolvePolicy{CoarseSearchEnabled: true, CoarseSearchSeeds: 4}
	_, err = SolveWithFallbackV2([]*SP3{sp3}, nav, inside, &options)
	var fallback *FallbackError
	if !errors.As(err, &fallback) || fallback.Status != FallbackInvalidArgument {
		t.Fatalf("policy inside the inputs: %T %v", err, err)
	}

	broadcast := broadcastEpoch(t, nav)
	broadcast.InitialGuess = [4]float64{5e7, 0, 0, 0}
	if _, err := SolveWithFallback(nil, nav, broadcast, StalenessPolicyDefault()); err == nil {
		t.Fatal("the initial guess gives a fix without a coarse search")
	}
	limits := orbitalResult[SolutionValidationOptions](t)(SolutionValidationOptionsInit())
	options.Policy = &SPPSolvePolicy{UseValidationOptions: true, Validation: limits, CoarseSearchEnabled: true, CoarseSearchSeeds: 16}
	fix := detachedFallback(t)(SolveWithFallbackV2(nil, nav, SPPInputsV3{Base: SPPInputsV2{Base: broadcast}}, &options))
	if radius := math.Sqrt(fix.PositionM[0]*fix.PositionM[0] + fix.PositionM[1]*fix.PositionM[1] + fix.PositionM[2]*fix.PositionM[2]); math.Abs(radius-6.36e6) > 3e4 {
		t.Fatalf("coarse search: radius %.0f m", radius)
	}

	if _, err := SolveWithFallbackV2([]*SP3{nil}, nav, input, nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil product: %v", err)
	}
	if _, err := SolveWithFallbackV2(nil, nil, input, nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil broadcast: %v", err)
	}
}

// TestModelsReachEverySolve checks that a stated model changes each solve that
// takes it, that both places for it mean the same, and that two different
// models are refused.
func TestModelsReachEverySolve(t *testing.T) {
	_, nav := statedOptionsSources(t)
	config := broadcastEpoch(t, nav)
	config.Troposphere = true
	fde := orbitalResult[FDEOptions](t)(DefaultFDEOptions())
	robust := SPPRobustConfig{HuberK: 1.345, ScaleFloorM: 1, MaxOuter: 100, OuterToleranceM: .0001}
	ssr := orbitalResource[*SSRCorrectionStore](t)(NewSSRCorrectionStore(SSRReferencePointAntennaPhaseCenter))
	sbas := orbitalResource[*SBASCorrectionStore](t)(NewSBASCorrectionStore())
	fdeFix := func(result *FDEResult, err error) (SPPSolution, error) {
		if err != nil {
			return SPPSolution{}, err
		}
		solution, solveErr := result.Solution()
		return solution, errors.Join(solveErr, result.Close())
	}
	for name, solve := range map[string]func(SPPConfig) (SPPSolution, error){
		"broadcast": func(c SPPConfig) (SPPSolution, error) { return SolveBroadcast(nav, c) },
		"broadcast Doppler": func(c SPPConfig) (SPPSolution, error) {
			result, err := SolveBroadcastWithDopplerVelocity(nav, c, nil)
			return result.Receiver, err
		},
		"broadcast Doppler V2": func(c SPPConfig) (SPPSolution, error) {
			result, err := SolveBroadcastWithDopplerVelocityV2(nav, SPPInputsV2{Base: c}, nil, nil)
			return result.Receiver, err
		},
		"FDE":        func(c SPPConfig) (SPPSolution, error) { return fdeFix(SolveFDEBroadcast(nav, c, fde)) },
		"robust FDE": func(c SPPConfig) (SPPSolution, error) { return fdeFix(SolveRobustFDEBroadcast(nav, c, robust, fde)) },
		"SSR": func(c SPPConfig) (SPPSolution, error) {
			return ssr.SolveBroadcast(nav, c, 120, SSRFallbackToBroadcast, false, 0)
		},
		"SBAS": func(c SPPConfig) (SPPSolution, error) {
			return sbas.SolveBroadcast(nav, "S23", SBASMixedAugmentation, c)
		},
		"fallback": func(c SPPConfig) (SPPSolution, error) {
			solution, err := SolveWithFallback(nil, nav, c, StalenessPolicyDefault())
			if err != nil {
				return SPPSolution{}, err
			}
			fix, fixErr := solution.Solution()
			return fix, errors.Join(fixErr, solution.Close())
		},
	} {
		plain := orbitalResult[SPPSolution](t)(solve(config))
		stated := config
		stated.Models.TroposphereModel = TroposphereSaastamoinenNiell
		if niell := orbitalResult[SPPSolution](t)(solve(stated)); niell.PositionM == plain.PositionM {
			t.Errorf("%s: the troposphere model has no effect", name)
		}
		limits := orbitalResult[SolutionValidationOptions](t)(SolutionValidationOptionsInit())
		limits.HasMaxPDOP, limits.MaxPDOP = true, 0.01
		stated = config
		stated.Validation = &limits
		if _, err := solve(stated); err == nil {
			t.Errorf("%s: the PDOP limit has no effect", name)
		}
	}

	niell := SPPModelOptions{TroposphereModel: TroposphereSaastamoinenNiell}
	inner, outer := SPPInputsV2{Base: config}, SPPInputsV2{Base: config, Models: niell}
	inner.Base.Models = niell
	left := orbitalResource[*SPPSolutionHandle](t)(SolveSPPV3(EphemerisSourceFromBroadcast(nav), SPPInputsV3{Base: inner}))
	right := orbitalResource[*SPPSolutionHandle](t)(SolveSPPV3(EphemerisSourceFromBroadcast(nav), SPPInputsV3{Base: outer}))
	if a, b := orbitalResult[SPPSolution](t)(left.Solution()), orbitalResult[SPPSolution](t)(right.Solution()); a.PositionM != b.PositionM {
		t.Fatalf("Base.Models gives %v, Models gives %v", a.PositionM, b.PositionM)
	}
	outer.Base.Models = SPPModelOptions{QZSSClock: QZSSClockSeparate}
	_, err := SolveSPPV3(EphemerisSourceFromBroadcast(nav), SPPInputsV3{Base: outer})
	requireStatusCode(t, "two different models", err, StatusInvalidArgument)
	_, _, err = SolveStaticPositionBroadcast(nav, []StaticPositionEpoch{{Inputs: inner}}, nil)
	requireStatusCode(t, "models of one static epoch", err, StatusInvalidArgument)
}

func TestStatedProbabilityIsUsedOrRefused(t *testing.T) {
	_, nav := statedOptionsSources(t)
	config := broadcastEpoch(t, nav)
	solution := orbitalResource[*SPPSolutionHandle](t)(SolveSPPV3(EphemerisSourceFromBroadcast(nav), SPPInputsV3{Base: SPPInputsV2{Base: config}}))
	defaults := orbitalResult[FDEOptions](t)(DefaultFDEOptions())
	accepted := orbitalResource[*FDEResult](t)(SolveFDEBroadcast(nav, config, defaults))
	residuals := RAIMInput{SatelliteIDs: []string{"G01", "G02", "G03", "G04", "G05", "G06"}, ResidualsM: []float64{1, -1, .5, .2, -.3, .1}}
	rows := []RangeFDERow{{ID: "a", ResidualM: 1, DesignRow: []float64{1}, Weight: 1}, {ID: "b", ResidualM: 1.1, DesignRow: []float64{1}, Weight: 1}, {ID: "c", ResidualM: .9, DesignRow: []float64{1}, Weight: 1}}
	for name, test := range map[string]func(float64, bool) (float64, error){
		"solution": func(pfa float64, stated bool) (float64, error) {
			result, err := solution.RAIM(FDEOptions{PFA: pfa, HasPFA: stated})
			return result.Threshold, err
		},
		"FDE result": func(pfa float64, stated bool) (float64, error) {
			result, err := accepted.RAIM(FDEOptions{PFA: pfa, HasPFA: stated})
			return result.Threshold, err
		},
		"standalone": func(pfa float64, stated bool) (float64, error) {
			result, _, err := RAIM(residuals, RAIMOptions{PFA: pfa, HasPFA: stated, WeightsMode: FDEWeightsUnit})
			return result.Threshold, err
		},
		"FDE": func(pfa float64, stated bool) (float64, error) {
			result, err := SolveFDEBroadcast(nav, config, FDEOptions{PFA: pfa, HasPFA: stated})
			if err != nil {
				return 0, err
			}
			raim, _, raimErr := result.AcceptedRAIM()
			return raim.Threshold, errors.Join(raimErr, result.Close())
		},
		"range FDE": func(pfa float64, stated bool) (float64, error) {
			result, err := RunRangeFDE(rows, RangeFDEOptions{PFA: pfa, HasPFA: stated})
			if err != nil {
				return 0, err
			}
			output, outputErr := result.Output()
			return output.Global.Threshold, errors.Join(outputErr, result.Close())
		},
	} {
		unset := orbitalResult[float64](t)(test(0, false))
		if same := orbitalResult[float64](t)(test(defaults.PFA, true)); same != unset || unset <= 0 {
			t.Errorf("%s: threshold %g without a probability, %g with the default", name, unset, same)
		}
		if other := orbitalResult[float64](t)(test(1e-6, false)); other <= unset {
			t.Errorf("%s: threshold %g at 1e-6, %g at the default", name, other, unset)
		}
		if threshold, err := test(0, true); err == nil {
			t.Errorf("%s: a stated zero gave threshold %g", name, threshold)
		}
	}
}
