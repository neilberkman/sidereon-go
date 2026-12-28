//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"testing"

	"sidereon.dev/go/v4/internal/native"
)

func TestRAIMPreservesQualityErrorKinds(t *testing.T) {
	ids := []string{"G01", "G02", "G03", "G04", "G05"}
	residuals := []float64{0, 0, 0, 0, 0}
	_, _, err := RAIM(RAIMInput{SatelliteIDs: ids, ResidualsM: residuals}, RAIMOptions{})
	var quality *QualityError
	if !errors.As(err, &quality) || quality.Kind != QualityErrorMissingVariances {
		t.Fatalf("missing-variance error = %T %v", err, err)
	}
	_, _, err = RAIM(RAIMInput{SatelliteIDs: ids, ResidualsM: residuals, VariancesM2: []float64{1, 1, math.NaN(), 1, 1}}, RAIMOptions{PFA: 1e-3})
	if !errors.As(err, &quality) || quality.Kind != QualityErrorInvalidVariance {
		t.Fatalf("invalid-variance error = %T %v", err, err)
	}
	if _, _, err := RAIM(RAIMInput{SatelliteIDs: ids, ResidualsM: residuals}, RAIMOptions{WeightsMode: FDEWeightsUnit}); err != nil {
		t.Fatalf("unit-weight RAIM without variances: %v", err)
	}
	invalidVariances := []float64{math.NaN()}
	if _, _, err := RAIM(RAIMInput{SatelliteIDs: ids, ResidualsM: residuals, VariancesM2: invalidVariances}, RAIMOptions{WeightsMode: FDEWeightsUnit}); err != nil {
		t.Fatalf("unit-weight RAIM with variances: %v", err)
	}
	weights := map[string]float64{}
	for _, satellite := range ids {
		weights[satellite] = 1
	}
	if _, _, err := RAIM(RAIMInput{SatelliteIDs: ids, ResidualsM: residuals, VariancesM2: invalidVariances}, RAIMOptions{WeightsMode: FDEWeightsBySatellite, Weights: weights}); err != nil {
		t.Fatalf("by-satellite RAIM with variances: %v", err)
	}
	delete(weights, ids[2])
	for _, stated := range []map[string]float64{weights, nil} {
		_, _, err = RAIM(RAIMInput{SatelliteIDs: ids, ResidualsM: residuals}, RAIMOptions{WeightsMode: FDEWeightsBySatellite, Weights: stated})
		if !errors.As(err, &quality) || quality.Kind != QualityErrorInvalidWeight {
			t.Fatalf("a satellite without a weight = %T %v", err, err)
		}
	}
	_, _, err = RAIM(RAIMInput{SatelliteIDs: ids, ResidualsM: residuals, VariancesM2: invalidVariances}, RAIMOptions{WeightsMode: FDEWeightsSolution})
	if !errors.As(err, &quality) || quality.Kind != QualityErrorInvalidVariance {
		t.Fatalf("solution-weight variance-length error = %T %v", err, err)
	}
	_, _, err = RAIM(RAIMInput{SatelliteIDs: ids, ResidualsM: residuals, VariancesM2: invalidVariances}, RAIMOptions{PFA: 1, WeightsMode: FDEWeightsSolution})
	if !errors.As(err, &quality) || quality.Kind != QualityErrorInvalidProbability {
		t.Fatalf("invalid probability precedence = %T %v", err, err)
	}
}

func TestPublicErrorKeepsUnresolvedRecordWhenRAIMCountCannotConvert(t *testing.T) {
	input := &native.NativeFDEUnresolvedError{
		Reason:      1,
		HasExcluded: true,
		Excluded:    []string{"G08"},
		HasRAIM:     true,
		RAIM: native.NativeRaimResult{
			FaultDetected: true, TestStatistic: 12.5, HasThreshold: true, Threshold: 4.0,
			HasReducedChiSquare: true, ReducedChiSquare: 3.25, RMSM: 2.5, DOF: 4,
			Testable: true, NormalizedResidualCount: ^uint64(0),
			HasWorstSatellite: true, WorstSatellite: "G08",
		},
		Cause: &native.StatusError{Code: 5, Text: "fault unresolved"},
	}
	got := publicError(input)
	var unresolved *FDEUnresolvedError
	if !errors.As(got, &unresolved) {
		t.Fatalf("translated error = %T %v, want FDEUnresolvedError", got, got)
	}
	if unresolved.Reason != FDEUnresolvedExclusionBudgetExhausted || !unresolved.HasExcluded || len(unresolved.Excluded) != 1 || !unresolved.HasRAIM || unresolved.CaptureError == nil {
		t.Fatalf("translated partial unresolved record = %+v", unresolved)
	}
	if !unresolved.RAIM.FaultDetected || unresolved.RAIM.TestStatistic != 12.5 || !unresolved.RAIM.HasThreshold || unresolved.RAIM.Threshold != 4 || !unresolved.RAIM.HasReducedChiSquare || unresolved.RAIM.ReducedChiSquare != 3.25 || unresolved.RAIM.RMSM != 2.5 || unresolved.RAIM.DOF != 4 || !unresolved.RAIM.Testable || !unresolved.RAIM.HasWorstSatellite || unresolved.RAIM.WorstSatellite != "G08" {
		t.Fatalf("RAIM summary lost when row count conversion failed: %+v", unresolved.RAIM)
	}
}
