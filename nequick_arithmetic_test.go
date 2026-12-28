//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"bytes"
	"testing"
)

// nequickSolve is one solve: without a choice when arithmetic is nil.
type nequickSolve struct {
	name, key string
	run       func(t *testing.T, arithmetic *NequickGArithmetic) (SPPSolution, error)
}

func requireSPPBits(t *testing.T, label string, got SPPSolution, want any) {
	t.Helper()
	if position, ok := want.([]any); ok { // a static solve
		requireBitVec3(t, label+" position", got.PositionM, position)
		return
	}
	requireBitVec3(t, label+" position", got.PositionM, jsonAt(t, want, "position"))
	requireBit(t, label+" clock", got.ReceiverClockS, jsonAt(t, want, "clock"))
	requireBitSlice(t, label+" residuals", got.ResidualsM, jsonAt(t, want, "residuals"))
}

// checkNequickSolves compares every solve without a choice, with each choice,
// and with an unknown one. The generator checks that exact and fast differ.
func checkNequickSolves(t *testing.T, solves []nequickSolve, exact, fast func(key string) any) {
	t.Helper()
	for _, solve := range solves {
		t.Run(solve.name, func(t *testing.T) {
			for _, tc := range []struct {
				label      string
				arithmetic *NequickGArithmetic
				want       any
			}{
				{"default", nil, exact(solve.key)},
				{"exact", new(NequickGArithmetic), exact(solve.key)},
				{"fast", nequickChoice(NequickGArithmeticFast), fast(solve.key)},
			} {
				got, err := solve.run(t, tc.arithmetic)
				if err != nil {
					t.Fatalf("%s: %v", tc.label, err)
				}
				requireSPPBits(t, tc.label, got, tc.want)
			}
			_, err := solve.run(t, nequickChoice(2))
			requireStatusCode(t, "unknown arithmetic", err, StatusInvalidArgument)
		})
	}
}

func nequickChoice(arithmetic NequickGArithmetic) *NequickGArithmetic { return &arithmetic }

func nequickSolution(t *testing.T, handle *SPPSolutionHandle, err error) (SPPSolution, error) {
	t.Helper()
	if err != nil {
		return SPPSolution{}, err
	}
	defer func() { _ = handle.Close() }()
	return handle.Solution()
}

func nequickFDE(t *testing.T, result *FDEResult, err error) (SPPSolution, error) {
	t.Helper()
	if err != nil {
		return SPPSolution{}, err
	}
	defer func() { _ = result.Close() }()
	return result.Solution()
}

func nequickBatch(t *testing.T, batch *SPPBatch, err error) (SPPSolution, error) {
	t.Helper()
	if err != nil {
		return SPPSolution{}, err
	}
	defer func() { _ = batch.Close() }()
	handle, err := batch.Solution(0)
	return nequickSolution(t, handle, err)
}

// scipyStep states the start and the step behind the expected static positions.
var scipyStep = StaticPositionOptions{InitialPositionM: [3]float64{100, 0, 0}, Subproblem: TrustRegionSubproblemSciPy}

func nequickStatic(t *testing.T, solution *StaticPositionSolution, err error) (SPPSolution, error) {
	t.Helper()
	if err != nil {
		return SPPSolution{}, err
	}
	defer func() { _ = solution.Close() }()
	position, err := solution.Position()
	return SPPSolution{PositionM: position}, err
}

// selectAsRTKLIB makes nav select the records of the reference values.
func selectAsRTKLIB(t *testing.T, nav *BroadcastEphemeris) *BroadcastEphemeris {
	t.Helper()
	if err := nav.SetOptions(BroadcastOptions{SelectionPolicy: BroadcastSelectionRTKLIBNearestReference}); err != nil {
		t.Fatal(err)
	}
	return nav
}

// rtklibTroposphere returns the default options with the troposphere model of
// the reference values.
func rtklibTroposphere(t *testing.T) RINEXSPPOptions {
	t.Helper()
	options := orbitalResult[RINEXSPPOptions](t)(RINEXSPPOptionsInit())
	options.Models.TroposphereModel = TroposphereRTKLIB
	return options
}

// nequickInputs returns six GPS and two Galileo satellites of the first
// assembled epoch, with the first coefficient replaced by ai0.
func nequickInputs(t *testing.T, nav *BroadcastEphemeris, obs *RINEXObservation, ai0 float64) SPPInputsV3 {
	t.Helper()
	options := rtklibTroposphere(t).WithGalileoIonosphere(GalileoNeQuickG)
	assembled := orbitalResource[*RINEXSPPInputs](t)(SPPInputsFromRINEXObsV2(obs, nav, &options))
	input := orbitalResult[SPPInputsV3](t)(assembled.EpochInputsV3(0))
	input.GalileoNeQuick.AI0 = ai0
	left := map[byte]int{'G': 6, 'E': 2}
	var kept []SPPObservation
	for _, row := range input.Base.Base.Observations {
		if left[row.SatelliteID[0]] > 0 {
			left[row.SatelliteID[0]]--
			kept = append(kept, row)
		}
	}
	if len(kept) != 8 {
		t.Fatalf("%d observations, want 8", len(kept))
	}
	input.Base.Base.Observations = kept
	return input
}

// nequickSourceSolves returns the solves that take any ephemeris source.
func nequickSourceSolves(t *testing.T, source EphemerisSourceRef, input SPPInputsV3) []nequickSolve {
	t.Helper()
	epoch := orbitalResource[*ExactEpoch](t)(ExactEpochFromJ2000Seconds(input.Base.Base.TRxJ2000S))
	var placement SPPPlacementOptions
	for _, row := range input.Base.Base.Observations {
		placement.Pseudoranges = append(placement.Pseudoranges, SPPPlacementPseudorange{Satellite: row.SatelliteID, PseudorangeM: row.PseudorangeM})
	}
	fde := orbitalResult[FDEOptions](t)(DefaultFDEOptions())
	robust := orbitalResult[SPPInputsV2](t)(SPPInputsV2Init()).Robust
	return []nequickSolve{
		{"SolveSPPV3", "spp", func(t *testing.T, a *NequickGArithmetic) (SPPSolution, error) {
			if a == nil {
				handle, err := SolveSPPV3(source, input)
				return nequickSolution(t, handle, err)
			}
			handle, err := SolveSPPV3WithNequickGArithmetic(source, input, *a)
			return nequickSolution(t, handle, err)
		}},
		{"SolveSPPV3AtExactEpoch", "exact_epoch", func(t *testing.T, a *NequickGArithmetic) (SPPSolution, error) {
			if a == nil {
				handle, err := SolveSPPV3AtExactEpoch(source, input, epoch)
				return nequickSolution(t, handle, err)
			}
			handle, err := SolveSPPV3AtExactEpochWithNequickGArithmetic(source, input, epoch, *a)
			return nequickSolution(t, handle, err)
		}},
		{"SolveSPPWithPlacementPseudoranges", "placement", func(t *testing.T, a *NequickGArithmetic) (SPPSolution, error) {
			if a == nil {
				handle, err := SolveSPPWithPlacementPseudoranges(source, input, placement)
				return nequickSolution(t, handle, err)
			}
			handle, err := SolveSPPWithPlacementPseudorangesWithNequickGArithmetic(source, input, placement, *a)
			return nequickSolution(t, handle, err)
		}},
		{"SolveFDEWithSource", "fde", func(t *testing.T, a *NequickGArithmetic) (SPPSolution, error) {
			if a == nil {
				result, err := SolveFDEWithSource(source, input, fde)
				return nequickFDE(t, result, err)
			}
			result, err := SolveFDEWithSourceWithNequickGArithmetic(source, input, fde, *a)
			return nequickFDE(t, result, err)
		}},
		{"SolveRobustFDEWithSource", "robust_fde", func(t *testing.T, a *NequickGArithmetic) (SPPSolution, error) {
			if a == nil {
				result, err := SolveRobustFDEWithSource(source, input, robust, fde)
				return nequickFDE(t, result, err)
			}
			result, err := SolveRobustFDEWithSourceWithNequickGArithmetic(source, input, robust, fde, *a)
			return nequickFDE(t, result, err)
		}},
	}
}

// TestNequickGArithmeticBitExact compares the default, the exact and the fast
// NeQuick-G arithmetic of the direct calls and of every solve that takes the
// choice with the engine's results.
func TestNequickGArithmeticBitExact(t *testing.T) {
	fx := loadEngineFixture(t, "nequick_arithmetic.json")
	navText := readPositioningFixture(t, "nav/ESBC00DNK_R_20201770000_01D_MN.rnx")
	nav := selectAsRTKLIB(t, orbitalResource[*BroadcastEphemeris](t)(ParseBroadcastEphemeris(navText)))
	obs := orbitalResource[*RINEXObservation](t)(ParseRINEXObservation(readPositioningFixture(t, "obs/ESBC00DNK_R_20201770000_01D_30S_MO_trim.rnx")))
	fde := orbitalResult[FDEOptions](t)(DefaultFDEOptions())
	robust := orbitalResult[SPPInputsV2](t)(SPPInputsV2Init()).Robust
	engine := func(section, arithmetic string) func(string) any {
		return func(key string) any { return jsonAt(t, fx, section, "solves", key, arithmetic) }
	}

	t.Run("direct", func(t *testing.T) {
		ray := NequickGRay{Month: 6, UTCHours: 12.5, StationLonDeg: 9, StationLatDeg: 45, StationHeightM: 100, SatelliteLonDeg: 40, SatelliteLatDeg: 20, SatelliteHeightM: 2.3222e7}
		const ai0, ai1, ai2, frequencyHz = 80.0, 0.1, 0.05, 1_575_420_000.0
		check := func(label string, want any) func(float64, error) {
			return func(got float64, err error) {
				t.Helper()
				if err != nil {
					t.Fatalf("%s: %v", label, err)
				}
				requireBit(t, label, got, want)
			}
		}
		stec, delay := jsonAt(t, fx, "direct", "stec_tecu"), jsonAt(t, fx, "direct", "delay_m")
		check("default TEC", jsonAt(t, stec, "exact"))(NequickGStecTecu(ai0, ai1, ai2, ray))
		check("exact TEC", jsonAt(t, stec, "exact"))(NequickGStecTecuWithArithmetic(ai0, ai1, ai2, ray, NequickGArithmeticExact))
		check("fast TEC", jsonAt(t, stec, "fast"))(NequickGStecTecuWithArithmetic(ai0, ai1, ai2, ray, NequickGArithmeticFast))
		check("default delay", jsonAt(t, delay, "exact"))(NequickGDelayM(ai0, ai1, ai2, ray, frequencyHz))
		check("exact delay", jsonAt(t, delay, "exact"))(NequickGDelayMWithArithmetic(ai0, ai1, ai2, ray, frequencyHz, NequickGArithmeticExact))
		check("fast delay", jsonAt(t, delay, "fast"))(NequickGDelayMWithArithmetic(ai0, ai1, ai2, ray, frequencyHz, NequickGArithmeticFast))
		_, err := NequickGStecTecuWithArithmetic(ai0, ai1, ai2, ray, 2)
		requireStatusCode(t, "unknown arithmetic", err, StatusInvalidArgument)
		_, err = NequickGDelayMWithArithmetic(ai0, ai1, ai2, ray, frequencyHz, 2)
		requireStatusCode(t, "unknown arithmetic", err, StatusInvalidArgument)
	})

	t.Run("broadcast", func(t *testing.T) {
		input := nequickInputs(t, nav, obs, jsonFloat(t, jsonAt(t, fx, "broadcast", "ai0")))
		solves := nequickSourceSolves(t, EphemerisSourceFromBroadcast(nav), input)
		solves = append(solves,
			nequickSolve{"SolveFDEBroadcastV2", "fde", func(t *testing.T, a *NequickGArithmetic) (SPPSolution, error) {
				if a == nil {
					result, err := SolveFDEBroadcastV2(nav, input, fde)
					return nequickFDE(t, result, err)
				}
				result, err := SolveFDEBroadcastV2WithNequickGArithmetic(nav, input, fde, *a)
				return nequickFDE(t, result, err)
			}},
			nequickSolve{"SolveRobustFDEBroadcastV2", "robust_fde", func(t *testing.T, a *NequickGArithmetic) (SPPSolution, error) {
				if a == nil {
					result, err := SolveRobustFDEBroadcastV2(nav, input, robust, fde)
					return nequickFDE(t, result, err)
				}
				result, err := SolveRobustFDEBroadcastV2WithNequickGArithmetic(nav, input, robust, fde, *a)
				return nequickFDE(t, result, err)
			}},
			nequickSolve{"SolveBroadcastWithDopplerVelocityV3", "doppler", func(_ *testing.T, a *NequickGArithmetic) (SPPSolution, error) {
				if a == nil {
					solution, err := SolveBroadcastWithDopplerVelocityV3(nav, input, nil, nil)
					return solution.Receiver, err
				}
				solution, err := SolveBroadcastWithDopplerVelocityV3WithNequickGArithmetic(nav, input, nil, nil, *a)
				return solution.Receiver, err
			}},
			nequickSolve{"SolveStaticPositionBroadcastV3", "static", func(t *testing.T, a *NequickGArithmetic) (SPPSolution, error) {
				epochs := []StaticPositionEpochV3{{Inputs: input}}
				if a == nil {
					solution, _, err := SolveStaticPositionBroadcastV3(nav, epochs, &scipyStep)
					return nequickStatic(t, solution, err)
				}
				solution, _, err := SolveStaticPositionBroadcastV3WithNequickGArithmetic(nav, epochs, &scipyStep, *a)
				return nequickStatic(t, solution, err)
			}},
		)
		checkNequickSolves(t, solves, engine("broadcast", "exact"), engine("broadcast", "fast"))
	})

	t.Run("SP3", func(t *testing.T) {
		sp3 := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, "rtk/GBM0MGXRAP_20201770000_01D_05M_ORB_120epoch.sp3")))
		input := nequickInputs(t, nav, obs, jsonFloat(t, jsonAt(t, fx, "sp3", "ai0")))
		inputs, policy := []SPPInputsV3{input}, input.Base.Policy
		solves := nequickSourceSolves(t, EphemerisSourceFromSP3(sp3), input)
		solves = append(solves,
			nequickSolve{"SolveSPPBatchSerialV3", "batch_serial", func(t *testing.T, a *NequickGArithmetic) (SPPSolution, error) {
				if a == nil {
					batch, err := SolveSPPBatchSerialV3(sp3, inputs, false, policy)
					return nequickBatch(t, batch, err)
				}
				batch, err := SolveSPPBatchSerialV3WithNequickGArithmetic(sp3, inputs, false, policy, *a)
				return nequickBatch(t, batch, err)
			}},
			nequickSolve{"SolveSPPBatchParallelV3", "batch_parallel", func(t *testing.T, a *NequickGArithmetic) (SPPSolution, error) {
				if a == nil {
					batch, err := SolveSPPBatchParallelV3(sp3, inputs, false, policy)
					return nequickBatch(t, batch, err)
				}
				batch, err := SolveSPPBatchParallelV3WithNequickGArithmetic(sp3, inputs, false, policy, *a)
				return nequickBatch(t, batch, err)
			}},
			nequickSolve{"SolveSPPBatchV3Serial", "batch_serial", func(t *testing.T, a *NequickGArithmetic) (SPPSolution, error) {
				if a == nil {
					batch, err := SolveSPPBatchV3Serial(sp3, inputs)
					return nequickBatch(t, batch, err)
				}
				batch, err := SolveSPPBatchV3SerialWithNequickGArithmetic(sp3, inputs, *a)
				return nequickBatch(t, batch, err)
			}},
			nequickSolve{"SolveFDEV2", "fde", func(t *testing.T, a *NequickGArithmetic) (SPPSolution, error) {
				if a == nil {
					result, err := SolveFDEV2(sp3, input, fde)
					return nequickFDE(t, result, err)
				}
				result, err := SolveFDEV2WithNequickGArithmetic(sp3, input, fde, *a)
				return nequickFDE(t, result, err)
			}},
			nequickSolve{"SolveRobustFDEV2", "robust_fde", func(t *testing.T, a *NequickGArithmetic) (SPPSolution, error) {
				if a == nil {
					result, err := SolveRobustFDEV2(sp3, input, robust, fde)
					return nequickFDE(t, result, err)
				}
				result, err := SolveRobustFDEV2WithNequickGArithmetic(sp3, input, robust, fde, *a)
				return nequickFDE(t, result, err)
			}},
			nequickSolve{"SolveSPPWithDopplerVelocityV3", "doppler", func(_ *testing.T, a *NequickGArithmetic) (SPPSolution, error) {
				if a == nil {
					solution, err := SolveSPPWithDopplerVelocityV3(sp3, input, nil, nil)
					return solution.Receiver, err
				}
				solution, err := SolveSPPWithDopplerVelocityV3WithNequickGArithmetic(sp3, input, nil, nil, *a)
				return solution.Receiver, err
			}},
			nequickSolve{"SolveStaticPositionSP3V3", "static", func(t *testing.T, a *NequickGArithmetic) (SPPSolution, error) {
				epochs := []StaticPositionEpochV3{{Inputs: input}}
				if a == nil {
					solution, _, err := SolveStaticPositionSP3V3(sp3, epochs, &scipyStep)
					return nequickStatic(t, solution, err)
				}
				solution, _, err := SolveStaticPositionSP3V3WithNequickGArithmetic(sp3, epochs, &scipyStep, *a)
				return nequickStatic(t, solution, err)
			}},
		)
		checkNequickSolves(t, solves, engine("sp3", "exact"), engine("sp3", "fast"))
	})

	// Assembled inputs take the choice with the solve, or epoch by epoch.
	t.Run("assembled", func(t *testing.T) {
		options := rtklibTroposphere(t).WithGalileoIonosphere(GalileoNeQuickG)
		changed := selectAsRTKLIB(t, orbitalResource[*BroadcastEphemeris](t)(ParseBroadcastEphemeris(nequickNavigation(t, fx, navText))))
		assembled := orbitalResource[*RINEXSPPInputs](t)(SPPInputsFromRINEXObsV2(obs, changed, &options))
		want := jsonAt(t, fx, "rinex", "nequick")
		solutions, err := assembled.Solve(changed, false, nil)
		checkNequickEpochs(t, solutions, err, jsonAt(t, want, "exact"))
		solutions, err = assembled.SolveWithNequickGArithmetic(changed, false, nil, NequickGArithmeticExact)
		checkNequickEpochs(t, solutions, err, jsonAt(t, want, "exact"))
		solutions, err = assembled.SolveWithNequickGArithmetic(changed, false, nil, NequickGArithmeticFast)
		checkNequickEpochs(t, solutions, err, jsonAt(t, want, "fast"))
		_, err = assembled.SolveWithNequickGArithmetic(changed, false, nil, 2)
		requireStatusCode(t, "unknown arithmetic", err, StatusInvalidArgument)
		for index, row := range jsonAt(t, want, "fast").([]any) {
			input := orbitalResult[SPPInputsV3](t)(assembled.EpochInputsV3(index))
			handle, err := SolveSPPV3WithNequickGArithmetic(EphemerisSourceFromBroadcast(changed), input, NequickGArithmeticFast)
			got, err := nequickSolution(t, handle, err)
			if err != nil {
				t.Fatal(err)
			}
			requireSPPBits(t, "fast epoch", got, row)
		}
	})
}

// nequickNavigation returns the navigation file with the first coefficient of
// the reference.
func nequickNavigation(t *testing.T, fx any, navText []byte) []byte {
	t.Helper()
	changed := bytes.Replace(navText, []byte("2.8250e+01"), []byte(jsonAt(t, fx, "rinex", "nav_ai0").(string)), 1)
	if bytes.Equal(changed, navText) {
		t.Fatal("the navigation file has no such coefficient")
	}
	return changed
}

func checkNequickEpochs(t *testing.T, solutions *RINEXSPPSolutions, err error, want any) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = solutions.Close() }()
	rows := want.([]any)
	if count, err := solutions.Count(); err != nil || count != len(rows) {
		t.Fatalf("Count = %d, %v, want %d", count, err, len(rows))
	}
	for index, row := range rows {
		handle, err := solutions.Solution(index)
		got, err := nequickSolution(t, handle, err)
		if err != nil {
			t.Fatal(err)
		}
		requireSPPBits(t, "epoch", got, row)
	}
}

// TestRINEXSolvesTakeNequickGArithmeticBitExact does the same for the RINEX
// solves. With the GPS model for Galileo the choice changes nothing, and an
// unknown one is still refused.
func TestRINEXSolvesTakeNequickGArithmeticBitExact(t *testing.T) {
	fx := loadEngineFixture(t, "nequick_arithmetic.json")
	navText := readPositioningFixture(t, "nav/ESBC00DNK_R_20201770000_01D_MN.rnx")
	nav := selectAsRTKLIB(t, orbitalResource[*BroadcastEphemeris](t)(ParseBroadcastEphemeris(nequickNavigation(t, fx, navText))))
	obs := orbitalResource[*RINEXObservation](t)(ParseRINEXObservation(readPositioningFixture(t, "obs/ESBC00DNK_R_20201770000_01D_30S_MO_trim.rnx")))
	source := EphemerisSourceFromBroadcast(nav)
	for _, tc := range []struct {
		name        string
		model       GalileoIonosphereModel
		exact, fast any
	}{
		{"NeQuick-G", GalileoNeQuickG, jsonAt(t, fx, "rinex", "nequick", "exact"), jsonAt(t, fx, "rinex", "nequick", "fast")},
		{"Klobuchar", GalileoGPSKlobuchar, jsonAt(t, fx, "rinex", "klobuchar"), nil},
	} {
		v2 := rtklibTroposphere(t).WithGalileoIonosphere(tc.model)
		v3 := orbitalResult[RINEXSPPOptionsV3](t)(RINEXSPPOptionsV3Init())
		v3.Base = v2
		for _, solve := range []struct {
			name string
			base func() (*RINEXSPPSolutions, error)
			with func(NequickGArithmetic) (*RINEXSPPSolutions, error)
		}{
			{
				"SolveSPPFromRINEXObsV2",
				func() (*RINEXSPPSolutions, error) { return SolveSPPFromRINEXObsV2(nav, obs, &v2, false, nil) },
				func(a NequickGArithmetic) (*RINEXSPPSolutions, error) {
					return SolveSPPFromRINEXObsV2WithNequickGArithmetic(nav, obs, &v2, false, nil, a)
				},
			},
			{
				"SolveSPPFromRINEXObsV3",
				func() (*RINEXSPPSolutions, error) { return SolveSPPFromRINEXObsV3(nav, obs, &v3, false, nil) },
				func(a NequickGArithmetic) (*RINEXSPPSolutions, error) {
					return SolveSPPFromRINEXObsV3WithNequickGArithmetic(nav, obs, &v3, false, nil, a)
				},
			},
			{
				"SolveSPPFromRINEXObsWithSourceV2",
				func() (*RINEXSPPSolutions, error) {
					return SolveSPPFromRINEXObsWithSourceV2(source, obs, &v2, false, nil)
				},
				func(a NequickGArithmetic) (*RINEXSPPSolutions, error) {
					return SolveSPPFromRINEXObsWithSourceV2WithNequickGArithmetic(source, obs, &v2, false, nil, a)
				},
			},
			{
				"SolveSPPFromRINEXObsWithSourceV3",
				func() (*RINEXSPPSolutions, error) {
					return SolveSPPFromRINEXObsWithSourceV3(source, obs, &v3, false, nil)
				},
				func(a NequickGArithmetic) (*RINEXSPPSolutions, error) {
					return SolveSPPFromRINEXObsWithSourceV3WithNequickGArithmetic(source, obs, &v3, false, nil, a)
				},
			},
		} {
			t.Run(tc.name+"/"+solve.name, func(t *testing.T) {
				solutions, err := solve.base()
				checkNequickEpochs(t, solutions, err, tc.exact)
				solutions, err = solve.with(NequickGArithmeticExact)
				checkNequickEpochs(t, solutions, err, tc.exact)
				solutions, err = solve.with(NequickGArithmeticFast)
				if tc.model == GalileoNeQuickG {
					checkNequickEpochs(t, solutions, err, tc.fast)
				} else {
					requireInvalidArgumentNaming(t, "fast without NeQuick-G", err, "nequick_g_arithmetic")
				}
				_, err = solve.with(2)
				requireStatusCode(t, "unknown arithmetic", err, StatusInvalidArgument)
			})
		}
	}
}
