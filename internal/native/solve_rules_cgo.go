//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
*/
import "C"

import (
	"runtime"
	"unsafe"
)

// KlobucharGPS20040101 returns the GPS set that RTKLIB takes without one.
func KlobucharGPS20040101() (alpha, beta [4]float64, err error) {
	var value C.SidereonKlobucharAlphaBeta
	err = callStatus(func() uint32 { return uint32(C.sidereon_klobuchar_gps_2004_01_01(&value)) })
	if err != nil {
		return alpha, beta, err
	}
	for i := range alpha {
		alpha[i], beta[i] = float64(value.alpha[i]), float64(value.beta[i])
	}
	return alpha, beta, nil
}

// readSPPDiagnosticsLocked reads the residual RMS and the ionosphere models.
func readSPPDiagnosticsLocked(solution *C.SidereonSppSolution) (float64, []SystemIonosphere, error) {
	var rms C.double
	if err := statusErrorLocked(uint32(C.sidereon_spp_solution_residual_rms_m(solution, &rms))); err != nil {
		return 0, nil, err
	}
	rows, err := copyRowsLocked("SPP ionosphere models", func(out *C.SidereonSystemIonosphere, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_spp_solution_ionosphere_models(solution, out, length, written, required)
	})
	if err != nil {
		return 0, nil, err
	}
	models := make([]SystemIonosphere, len(rows))
	for i, row := range rows {
		models[i] = SystemIonosphere{System: uint32(row.system), Model: uint32(row.model)}
	}
	return float64(rms), models, nil
}

// AlmanacSearchDefaultValues returns the engine's steps and tolerance.
func AlmanacSearchDefaultValues() (AlmanacSearchDefaults, error) {
	var value C.SidereonAlmanacSearchDefaults
	withCThread(func() { value = C.sidereon_almanac_search_defaults() })
	return AlmanacSearchDefaults{StepSeconds: float64(value.step_seconds), TransitStepSeconds: float64(value.transit_step_seconds), TimeToleranceSeconds: float64(value.time_tolerance_seconds)}, nil
}

// AtmosphereReferenceIndices returns F10.7, its average and Ap for a quiet Sun.
func AtmosphereReferenceIndices() (f107, f107a, ap float64, err error) {
	var value C.SidereonAtmosphereReferenceIndices
	withCThread(func() { value = C.sidereon_atmosphere_reference_indices() })
	return float64(value.f107), float64(value.f107a), float64(value.ap), nil
}

// StandardMagnitudeRangeKm returns the range of standard magnitudes.
func StandardMagnitudeRangeKm() (float64, error) {
	var value C.double
	withCThread(func() { value = C.sidereon_standard_magnitude_range_km() })
	return float64(value), nil
}

// CCSDSDefaultVersions returns the versions of a new OEM, OPM and TDM.
func CCSDSDefaultVersions() (oem, opm, tdm string, err error) {
	withCThread(func() {
		oem = C.GoString(C.sidereon_oem_default_version())
		opm = C.GoString(C.sidereon_opm_default_version())
		tdm = C.GoString(C.sidereon_tdm_default_version())
	})
	return oem, opm, tdm, nil
}

// PPPWeightsFromSigmas returns the weights of stated standard deviations.
func PPPWeightsFromSigmas(codeM, phaseM float64, elevation bool) (PppMeasurementWeights, error) {
	var value C.SidereonPppMeasurementWeights
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_ppp_measurement_weights_from_sigmas(C.double(codeM), C.double(phaseM), C.bool(elevation), &value))
	})
	if err != nil {
		return PppMeasurementWeights{}, err
	}
	return PppMeasurementWeights{Code: float64(value.code), Phase: float64(value.phase), ElevationWeighting: bool(value.elevation_weighting)}, nil
}

// StalenessS returns the largest age of a correction that the store takes.
func (s *SSRCorrectionStore) StalenessS() (float64, error) {
	if s == nil || s.resource == nil {
		return 0, ErrClosed
	}
	var value C.double
	err := s.resource.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_ssr_store_staleness_s((*C.SidereonSsrCorrectionStore)(pointer), &value))
		})
	})
	runtime.KeepAlive(s)
	return float64(value), err
}

// SetStalenessS sets the largest age of a correction that the store takes.
func (s *SSRCorrectionStore) SetStalenessS(value float64) error {
	if s == nil || s.resource == nil {
		return ErrClosed
	}
	err := s.resource.withExclusive(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_ssr_store_set_staleness_s((*C.SidereonSsrCorrectionStore)(pointer), C.double(value)))
		})
	})
	runtime.KeepAlive(s)
	return err
}

// GalileoUsesGPSKlobuchar returns the mark that states the GPS set for Galileo.
func GalileoUsesGPSKlobuchar() (ai0, ai1, ai2 float64, err error) {
	var value C.SidereonGalileoNequickCoeffs
	err = callStatus(func() uint32 { return uint32(C.sidereon_galileo_nequick_use_gps_klobuchar(&value)) })
	return float64(value.ai0), float64(value.ai1), float64(value.ai2), err
}
