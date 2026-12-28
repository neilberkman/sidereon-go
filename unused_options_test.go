//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import "testing"

// TestOptionsWithoutEffectAreRefused checks calls that share an options type
// with others and read fewer of its fields. The defaults are accepted, a stated
// value is refused by its name.
func TestOptionsWithoutEffectAreRefused(t *testing.T) {
	sp3, nav, _ := loadTestSP3AndNav(t)
	config := broadcastEpoch(t, nav)
	solution := orbitalResource[*SPPSolutionHandle](t)(SolveSPPV3(EphemerisSourceFromBroadcast(nav), SPPInputsV3{Base: SPPInputsV2{Base: config}}))
	fde := orbitalResult[FDEOptions](t)(DefaultFDEOptions())
	accepted := orbitalResource[*FDEResult](t)(SolveFDEBroadcast(nav, config, fde))
	raims := map[string]func(FDEOptions) error{
		"solution":          func(options FDEOptions) error { _, err := solution.RAIM(options); return err },
		"RAIMForSolution":   func(options FDEOptions) error { _, err := RAIMForSolution(solution, options); return err },
		"result of the FDE": func(options FDEOptions) error { _, err := accepted.RAIM(options); return err },
	}
	none, three, rms := uint64(0), uint64(3), 5.0
	for name, raim := range raims {
		for _, options := range []FDEOptions{{}, fde, {PFA: 1e-3}} {
			if err := raim(options); err != nil {
				t.Errorf("%s with %+v: %v", name, options, err)
			}
		}
		requireInvalidArgumentNaming(t, name, raim(FDEOptions{MaxExclusions: &three}), "FDEOptions.MaxExclusions")
		requireInvalidArgumentNaming(t, name, raim(FDEOptions{MaxExclusions: &none}), "FDEOptions.MaxExclusions")
		requireInvalidArgumentNaming(t, name, raim(FDEOptions{MaxExclusionRMSM: &rms}), "FDEOptions.MaxExclusionRMSM")
		stated := FDEOptions{UseValidationOptions: !fde.UseValidationOptions, HasUseValidationOptions: true}
		requireInvalidArgumentNaming(t, name, raim(stated), "FDEOptions.UseValidationOptions")
	}

	observables := orbitalResult[ObservablesOptions](t)(NewObservablesOptions())
	if _, err := sp3.PredictRanges(nil, &observables); err != nil {
		t.Errorf("ranges with the default options: %v", err)
	}
	observables.CarrierHz = 1176.45e6
	_, err := sp3.PredictRanges(nil, &observables)
	requireInvalidArgumentNaming(t, "ranges", err, "ObservablesOptions.CarrierHz")
	_, err = (*PreciseEphemerisSamples)(nil).PredictRanges(nil, &observables)
	requireInvalidArgumentNaming(t, "ranges of samples", err, "ObservablesOptions.CarrierHz")

	gps := SatelliteSelection{Kind: SatelliteSelectionKindSystem, System: GNSSSystemGPS}
	_, err = ClockSeriesJumps("G01", nil, &ClockJumpOptions{Satellites: gps})
	requireInvalidArgumentNaming(t, "clock series", err, "ClockJumpOptions.Satellites")
	_, err = PostEventBroadcastSeed(nav, nil, nil, &BroadcastEventOptions{Satellites: gps})
	requireInvalidArgumentNaming(t, "seed after an event", err, "BroadcastEventOptions.Satellites")
	_, err = RepairRINEXNav(nil, &RINEXRepairOptions{Program: "x"})
	requireInvalidArgumentNaming(t, "navigation repair", err, "RINEXRepairOptions.Program")
	_, err = AssessPredictionContinuity(EphemerisSourceRef{}, EphemerisSourceRef{}, nil, PredictionSpan{}, &PredictionQualityOptions{SISREWeights: SISREWeights{Radial: 1}})
	requireInvalidArgumentNaming(t, "continuity of predictions", err, "PredictionQualityOptions.SISREWeights")
	_, err = ScoreOrbitWithHermiteReference(nil, nil, nil, OrbitScoreOptions{VelocityHalfStepS: 7})
	requireInvalidArgumentNaming(t, "Hermite reference", err, "OrbitScoreOptions.VelocityHalfStepS")
	_, err = EclipseSeasonGeometry(AttitudeSample{}, &SeasonOptions{TimeToleranceS: 3})
	requireInvalidArgumentNaming(t, "season geometry", err, "SeasonOptions.TimeToleranceS")
	_, err = FindGNSSTurnSeasons(&GNSSAttitudeLaw{}, &OrbitAttitudeTrajectory{}, 0, 1, &SeasonOptions{LimitKind: EclipseSeasonLimitUmbra})
	requireInvalidArgumentNaming(t, "turn seasons", err, "SeasonOptions.LimitKind")
	noPasses := orbitalResult[SeasonOptions](t)(DefaultSeasonOptions())
	noPasses.ShadowPasses = false
	for name, use := range map[string]string{"season geometry": seasonGeometry, "turn seasons": turnSeasons} {
		if err := checkModes(use, &noPasses); err != nil {
			t.Errorf("%s without shadow passes: %v", name, err)
		}
	}
}
