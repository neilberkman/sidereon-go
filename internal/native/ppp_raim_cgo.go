//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
#include <stdlib.h>
*/
import "C"

import (
	"runtime"
	"unsafe"
)

const (
	PppRaimStatusPassedValue              = uint32(C.SIDEREON_PPP_RAIM_STATUS_PASSED)
	PppRaimStatusFaultDetectedValue       = uint32(C.SIDEREON_PPP_RAIM_STATUS_FAULT_DETECTED)
	PppRaimStatusNotEnoughRedundancyValue = uint32(C.SIDEREON_PPP_RAIM_STATUS_NOT_ENOUGH_REDUNDANCY)

	PppRaimFdeStatusCleanValue                = uint32(C.SIDEREON_PPP_RAIM_FDE_STATUS_CLEAN)
	PppRaimFdeStatusRestoredValue             = uint32(C.SIDEREON_PPP_RAIM_FDE_STATUS_RESTORED)
	PppRaimFdeStatusCannotExcludeValue        = uint32(C.SIDEREON_PPP_RAIM_FDE_STATUS_CANNOT_EXCLUDE)
	PppRaimFdeStatusIntegrityNotRestoredValue = uint32(C.SIDEREON_PPP_RAIM_FDE_STATUS_INTEGRITY_NOT_RESTORED)
	PppRaimFdeStatusUntestedValue             = uint32(C.SIDEREON_PPP_RAIM_FDE_STATUS_UNTESTED)

	PppRaimErrorInvalidConfigValue            = uint32(C.SIDEREON_PPP_RAIM_ERROR_KIND_INVALID_CONFIG)
	PppRaimErrorInvalidResidualValue          = uint32(C.SIDEREON_PPP_RAIM_ERROR_KIND_INVALID_RESIDUAL)
	PppRaimErrorInvalidGeometryValue          = uint32(C.SIDEREON_PPP_RAIM_ERROR_KIND_INVALID_GEOMETRY)
	PppRaimErrorDOPValue                      = uint32(C.SIDEREON_PPP_RAIM_ERROR_KIND_DOP)
	PppRaimErrorSingularGeometryValue         = uint32(C.SIDEREON_PPP_RAIM_ERROR_KIND_SINGULAR_GEOMETRY)
	PppRaimErrorNumericalProtectionLevelValue = uint32(C.SIDEREON_PPP_RAIM_ERROR_KIND_NUMERICAL_PROTECTION_LEVEL)
	PppRaimErrorUnsupportedNoncentralityValue = uint32(C.SIDEREON_PPP_RAIM_ERROR_KIND_UNSUPPORTED_NONCENTRALITY)
	PppRaimErrorUnsupportedDOFValue           = uint32(C.SIDEREON_PPP_RAIM_ERROR_KIND_UNSUPPORTED_DOF)

	PppRaimFdeErrorSolveValue = uint32(C.SIDEREON_PPP_RAIM_FDE_ERROR_KIND_SOLVE)
	PppRaimFdeErrorRaimValue  = uint32(C.SIDEREON_PPP_RAIM_FDE_ERROR_KIND_RAIM)
)

type PppRaimConfig struct {
	FalseAlarmProbability      float64
	MissedDetectionProbability float64
	MeasurementSigmaM          float64
	HasChiSquareThreshold      bool
	ChiSquareThreshold         float64
}

type PppRaimGeometryRow struct {
	SatelliteID string
	LineOfSight LineOfSight
}

type PppRaimProtectionLevels struct {
	HPLM, VPLM float64
}

type PppRaimSatelliteStatistic struct {
	SatelliteID                 string
	Code, Phase, Statistic      float64
	CodeTestable, PhaseTestable bool
}

type PppRaimResultValues struct {
	Status              uint32
	Detected            bool
	TestStatistic       float64
	HasThreshold        bool
	Threshold           float64
	Redundancy          int
	SatelliteStatistics []PppRaimSatelliteStatistic
	HasMostLikelyFault  bool
	MostLikelyFault     string
	HasHPLM             bool
	HPLM                float64
	HasVPLM             bool
	VPLM                float64
}

type PppRaimIdentificationValues struct {
	Statistics         []PppRaimSatelliteStatistic
	HasMostLikelyFault bool
	MostLikelyFault    string
}

type PppRaimFdeInfo struct {
	Status             uint32
	ExcludedSatellites []string
}

type PppRaimResult struct {
	_      noCopy
	handle *positioningHandle
}

type PppRaimIdentification struct {
	_      noCopy
	handle *positioningHandle
}

type PppRaimFdeResult struct {
	_      noCopy
	handle *positioningHandle
}

func cPppRaimConfig(value PppRaimConfig) C.SidereonPppRaimConfig {
	return C.SidereonPppRaimConfig{
		false_alarm_probability:      C.double(value.FalseAlarmProbability),
		missed_detection_probability: C.double(value.MissedDetectionProbability),
		measurement_sigma_m:          C.double(value.MeasurementSigmaM),
		has_chi_square_threshold:     C.bool(value.HasChiSquareThreshold),
		chi_square_threshold:         C.double(value.ChiSquareThreshold),
	}
}

func cPppRaimGeometryRow(value PppRaimGeometryRow, arena *pppArena) (C.SidereonPppRaimGeometryRow, error) {
	satellite, err := arena.cstring(value.SatelliteID, "PPP RAIM geometry satellite ID")
	if err != nil {
		return C.SidereonPppRaimGeometryRow{}, err
	}
	return C.SidereonPppRaimGeometryRow{satellite_id: satellite, line_of_sight: C.SidereonLineOfSight{e_x: C.double(value.LineOfSight.EX), e_y: C.double(value.LineOfSight.EY), e_z: C.double(value.LineOfSight.EZ)}}, nil
}

func cPppRaimGeometry(values []PppRaimGeometryRow, arena *pppArena) (*C.SidereonPppRaimGeometryRow, C.size_t, error) {
	count, err := checkedNativeSize(len(values))
	if err != nil {
		return nil, 0, err
	}
	memory, err := arena.malloc(len(values), unsafe.Sizeof(C.SidereonPppRaimGeometryRow{}), "PPP RAIM geometry rows")
	if err != nil {
		return nil, 0, err
	}
	rows := unsafe.Slice((*C.SidereonPppRaimGeometryRow)(memory), len(values))
	for index, value := range values {
		if rows[index], err = cPppRaimGeometryRow(value, arena); err != nil {
			return nil, 0, err
		}
	}
	return (*C.SidereonPppRaimGeometryRow)(memory), count, nil
}

func cPppRaimResiduals(values []PppFloatResidual, arena *pppArena) (*C.SidereonPppRaimResidual, C.size_t, error) {
	count, err := checkedNativeSize(len(values))
	if err != nil {
		return nil, 0, err
	}
	memory, err := arena.malloc(len(values), unsafe.Sizeof(C.SidereonPppRaimResidual{}), "PPP RAIM residual rows")
	if err != nil {
		return nil, 0, err
	}
	rows := unsafe.Slice((*C.SidereonPppRaimResidual)(memory), len(values))
	for index, value := range values {
		epoch, conversionErr := checkedNativeSize(value.EpochIndex)
		if conversionErr != nil {
			return nil, 0, conversionErr
		}
		satellite, conversionErr := arena.cstring(value.SatelliteID, "PPP RAIM residual satellite ID")
		if conversionErr != nil {
			return nil, 0, conversionErr
		}
		ambiguity, conversionErr := arena.cstring(value.AmbiguityID, "PPP RAIM residual ambiguity ID")
		if conversionErr != nil {
			return nil, 0, conversionErr
		}
		rows[index] = C.SidereonPppRaimResidual{epoch_index: epoch, satellite_id: satellite, ambiguity_id: ambiguity, code_m: C.double(value.CodeM), phase_m: C.double(value.PhaseM), code_weight: C.double(value.CodeWeight), phase_weight: C.double(value.PhaseWeight)}
	}
	return (*C.SidereonPppRaimResidual)(memory), count, nil
}

func PppRaimConfigDefault() (PppRaimConfig, error) {
	var value C.SidereonPppRaimConfig
	err := callStatus(func() uint32 { return uint32(C.sidereon_ppp_raim_config_default(&value)) })
	return PppRaimConfig{FalseAlarmProbability: float64(value.false_alarm_probability), MissedDetectionProbability: float64(value.missed_detection_probability), MeasurementSigmaM: float64(value.measurement_sigma_m), HasChiSquareThreshold: bool(value.has_chi_square_threshold), ChiSquareThreshold: float64(value.chi_square_threshold)}, err
}

func PppRaimErrorText(kind uint32) (string, error) {
	if kind > PppRaimErrorUnsupportedDOFValue {
		return "", invalidArgument("unknown PPP RAIM error kind")
	}
	var text string
	err := withCThreadError(func() (err error) {
		text, err = pppTextLocked("PPP RAIM error text", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_ppp_raim_error_text(C.enum_SidereonPppRaimErrorKind(kind), out, n, w, r)
		})
		return err
	})
	return text, err
}

func PppRaimFdeErrorText(kind uint32) (string, error) {
	if kind > PppRaimFdeErrorRaimValue {
		return "", invalidArgument("unknown PPP RAIM exclusion error kind")
	}
	var text string
	err := withCThreadError(func() (err error) {
		text, err = pppTextLocked("PPP RAIM exclusion error text", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_ppp_raim_fde_error_text(C.enum_SidereonPppRaimFdeErrorKind(kind), out, n, w, r)
		})
		return err
	})
	return text, err
}

func PppRaimGeometryRowEqual(left, right PppRaimGeometryRow) (equal bool, err error) {
	err = withCThreadError(func() error {
		arena := &pppArena{}
		defer arena.close()
		first, conversionErr := cPppRaimGeometryRow(left, arena)
		if conversionErr != nil {
			return conversionErr
		}
		second, conversionErr := cPppRaimGeometryRow(right, arena)
		if conversionErr != nil {
			return conversionErr
		}
		var value C.bool
		if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_raim_geometry_row_equal(&first, &second, &value))); statusErr != nil {
			return statusErr
		}
		equal = bool(value)
		return nil
	})
	return equal, err
}

func releasePppRaimResult(pointer unsafe.Pointer) {
	withCThread(func() { C.sidereon_ppp_raim_result_free((*C.SidereonPppRaimResult)(pointer)) })
}

func releasePppRaimIdentification(pointer unsafe.Pointer) {
	withCThread(func() { C.sidereon_ppp_raim_identification_free((*C.SidereonPppRaimIdentification)(pointer)) })
}

func releasePppRaimFdeResult(pointer unsafe.Pointer) {
	withCThread(func() { C.sidereon_ppp_raim_fde_result_free((*C.SidereonPppRaimFdeResult)(pointer)) })
}

func newPppRaimResult(output *C.SidereonPppRaimResult, err error) (*PppRaimResult, error) {
	if err != nil {
		if output != nil {
			releasePppRaimResult(unsafe.Pointer(output))
		}
		return nil, err
	}
	if output == nil {
		return nil, missingNativeHandle("PPP RAIM result")
	}
	return &PppRaimResult{handle: newPositioningHandle(unsafe.Pointer(output), releasePppRaimResult)}, nil
}

func PppRaimGlobalTest(residuals []PppFloatResidual, stateCount int, config PppRaimConfig) (*PppRaimResult, error) {
	var output *C.SidereonPppRaimResult
	err := withCThreadError(func() error {
		arena := &pppArena{}
		defer arena.close()
		rows, count, conversionErr := cPppRaimResiduals(residuals, arena)
		if conversionErr != nil {
			return conversionErr
		}
		states, conversionErr := checkedNativeSize(stateCount)
		if conversionErr != nil {
			return conversionErr
		}
		return statusErrorLocked(uint32(C.sidereon_ppp_raim_global_test(rows, count, states, cPppRaimConfig(config), &output)))
	})
	return newPppRaimResult(output, err)
}

func PppRaimGlobalTestWithGeometry(residuals []PppFloatResidual, geometry []PppRaimGeometryRow, config PppRaimConfig) (*PppRaimResult, error) {
	var output *C.SidereonPppRaimResult
	err := withCThreadError(func() error {
		arena := &pppArena{}
		defer arena.close()
		rows, count, conversionErr := cPppRaimResiduals(residuals, arena)
		if conversionErr != nil {
			return conversionErr
		}
		lines, lineCount, conversionErr := cPppRaimGeometry(geometry, arena)
		if conversionErr != nil {
			return conversionErr
		}
		return statusErrorLocked(uint32(C.sidereon_ppp_raim_global_test_with_geometry(rows, count, lines, lineCount, cPppRaimConfig(config), &output)))
	})
	return newPppRaimResult(output, err)
}

func PppRaimPerSatelliteStatistics(residuals []PppFloatResidual, geometry []PppRaimGeometryRow, config PppRaimConfig) (*PppRaimIdentification, error) {
	var output *C.SidereonPppRaimIdentification
	err := withCThreadError(func() error {
		arena := &pppArena{}
		defer arena.close()
		rows, count, conversionErr := cPppRaimResiduals(residuals, arena)
		if conversionErr != nil {
			return conversionErr
		}
		lines, lineCount, conversionErr := cPppRaimGeometry(geometry, arena)
		if conversionErr != nil {
			return conversionErr
		}
		return statusErrorLocked(uint32(C.sidereon_ppp_raim_per_satellite_statistics(rows, count, lines, lineCount, cPppRaimConfig(config), &output)))
	})
	if err != nil {
		if output != nil {
			releasePppRaimIdentification(unsafe.Pointer(output))
		}
		return nil, err
	}
	if output == nil {
		return nil, missingNativeHandle("PPP RAIM identification")
	}
	return &PppRaimIdentification{handle: newPositioningHandle(unsafe.Pointer(output), releasePppRaimIdentification)}, nil
}

const (
	pppRaimProtectionBrown = iota
	pppRaimProtectionBrownWeighted
	pppRaimProtectionFaultFree
)

func pppRaimProtection(mode int, geometry []PppRaimGeometryRow, weights []float64, receiver Geodetic, config PppRaimConfig) (result PppRaimProtectionLevels, err error) {
	if mode != pppRaimProtectionBrown && len(weights) != len(geometry) {
		return result, invalidArgument("PPP RAIM weights must have one entry per geometry row")
	}
	err = withCThreadError(func() error {
		arena := &pppArena{}
		defer arena.close()
		lines, count, conversionErr := cPppRaimGeometry(geometry, arena)
		if conversionErr != nil {
			return conversionErr
		}
		var cWeights *C.double
		if mode != pppRaimProtectionBrown {
			memory, allocationErr := arena.malloc(len(weights), unsafe.Sizeof(C.double(0)), "PPP RAIM weights")
			if allocationErr != nil {
				return allocationErr
			}
			copy(unsafe.Slice((*float64)(memory), len(weights)), weights)
			cWeights = (*C.double)(memory)
		}
		var out C.SidereonPppRaimProtectionLevels
		var status C.enum_SidereonStatus
		switch mode {
		case pppRaimProtectionBrown:
			status = C.sidereon_ppp_raim_protection_levels(lines, count, cGeo(receiver), cPppRaimConfig(config), &out)
		case pppRaimProtectionBrownWeighted:
			status = C.sidereon_ppp_raim_protection_levels_with_weights(lines, cWeights, count, cGeo(receiver), cPppRaimConfig(config), &out)
		default:
			status = C.sidereon_ppp_raim_fault_free_accuracy_bounds(lines, cWeights, count, cGeo(receiver), cPppRaimConfig(config), &out)
		}
		if statusErr := statusErrorLocked(uint32(status)); statusErr != nil {
			return statusErr
		}
		result = PppRaimProtectionLevels{HPLM: float64(out.hpl_m), VPLM: float64(out.vpl_m)}
		return nil
	})
	return result, err
}

func PppRaimProtectionLevelsCompute(geometry []PppRaimGeometryRow, receiver Geodetic, config PppRaimConfig) (PppRaimProtectionLevels, error) {
	return pppRaimProtection(pppRaimProtectionBrown, geometry, nil, receiver, config)
}

func PppRaimProtectionLevelsWithWeights(geometry []PppRaimGeometryRow, weights []float64, receiver Geodetic, config PppRaimConfig) (PppRaimProtectionLevels, error) {
	return pppRaimProtection(pppRaimProtectionBrownWeighted, geometry, weights, receiver, config)
}

func PppRaimFaultFreeAccuracyBounds(geometry []PppRaimGeometryRow, weights []float64, receiver Geodetic, config PppRaimConfig) (PppRaimProtectionLevels, error) {
	return pppRaimProtection(pppRaimProtectionFaultFree, geometry, weights, receiver, config)
}

func pppRaimFde(sp3 *SP3, config PppFloatConfig, raim PppRaimConfig, solve bool) (*PppRaimFdeResult, error) {
	if sp3 == nil || sp3.handle == nil {
		return nil, ErrClosed
	}
	var output *C.SidereonPppRaimFdeResult
	err := pppRead(sp3.handle, func(pointer unsafe.Pointer) error {
		arena := &pppArena{}
		defer arena.close()
		legacy, conversionErr := cPppFloatConfig(config, arena, true)
		if conversionErr != nil {
			return conversionErr
		}
		v2 := C.SidereonPppFloatConfigV2{legacy: legacy, estimate_residual_ionosphere: C.bool(config.EstimateResidualIonosphere)}
		if solve {
			return statusErrorLocked(uint32(C.sidereon_ppp_solve_float_epoch_with_raim((*C.SidereonSp3)(pointer), &v2, cPppRaimConfig(raim), &output)))
		}
		return statusErrorLocked(uint32(C.sidereon_ppp_raim_fde_float_epoch((*C.SidereonSp3)(pointer), &v2, cPppRaimConfig(raim), &output)))
	})
	runtime.KeepAlive(sp3)
	if err != nil {
		if output != nil {
			releasePppRaimFdeResult(unsafe.Pointer(output))
		}
		return nil, err
	}
	if output == nil {
		return nil, missingNativeHandle("PPP RAIM exclusion result")
	}
	return &PppRaimFdeResult{handle: newPositioningHandle(unsafe.Pointer(output), releasePppRaimFdeResult)}, nil
}

func PppRaimFdeFloatEpoch(sp3 *SP3, config PppFloatConfig, raim PppRaimConfig) (*PppRaimFdeResult, error) {
	return pppRaimFde(sp3, config, raim, false)
}

func PppSolveFloatEpochWithRaim(sp3 *SP3, config PppFloatConfig, raim PppRaimConfig) (*PppRaimFdeResult, error) {
	return pppRaimFde(sp3, config, raim, true)
}

func pppRaimStatisticFromC(value C.SidereonPppRaimSatelliteStatistic, satellite string) PppRaimSatelliteStatistic {
	return PppRaimSatelliteStatistic{SatelliteID: satellite, Code: float64(value.code), Phase: float64(value.phase), Statistic: float64(value.statistic), CodeTestable: bool(value.code_testable), PhaseTestable: bool(value.phase_testable)}
}

func (result *PppRaimResult) Close() error {
	if result == nil || result.handle == nil {
		return nil
	}
	return result.handle.close()
}

func (result *PppRaimResult) Equal(other *PppRaimResult) (bool, error) {
	if result == nil || result.handle == nil || other == nil || other.handle == nil {
		return false, ErrClosed
	}
	equal, err := pppPairEqual(result.handle, other.handle, func(left, right unsafe.Pointer, out *C.bool) C.enum_SidereonStatus {
		return C.sidereon_ppp_raim_result_equal((*C.SidereonPppRaimResult)(left), (*C.SidereonPppRaimResult)(right), out)
	})
	runtime.KeepAlive(result)
	runtime.KeepAlive(other)
	return equal, err
}

func (result *PppRaimResult) Values() (values PppRaimResultValues, err error) {
	if result == nil || result.handle == nil {
		return values, ErrClosed
	}
	err = pppRead(result.handle, func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonPppRaimResult)(pointer)
		var info C.SidereonPppRaimResultInfo
		if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_raim_result_info(handle, &info))); statusErr != nil {
			return statusErr
		}
		count, countErr := pppCountLocked(info.satellite_statistic_count, "PPP RAIM statistic count")
		if countErr != nil {
			return countErr
		}
		redundancy := int64(info.redundancy)
		if int64(int(redundancy)) != redundancy {
			return invalidArgument("native PPP RAIM redundancy does not fit in int")
		}
		out := PppRaimResultValues{
			Status: uint32(info.status), Detected: bool(info.detected), TestStatistic: float64(info.test_statistic),
			HasThreshold: bool(info.has_threshold), Threshold: float64(info.threshold), Redundancy: int(redundancy),
			SatelliteStatistics: make([]PppRaimSatelliteStatistic, count), HasMostLikelyFault: bool(info.has_most_likely_fault),
			HasHPLM: bool(info.has_hpl_m), HPLM: float64(info.hpl_m), HasVPLM: bool(info.has_vpl_m), VPLM: float64(info.vpl_m),
		}
		for index := range out.SatelliteStatistics {
			var statistic C.SidereonPppRaimSatelliteStatistic
			if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_raim_result_satellite_statistic(handle, C.size_t(index), &statistic))); statusErr != nil {
				return statusErr
			}
			satellite, textErr := pppTextLocked("PPP RAIM statistic satellite ID", func(buffer *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_ppp_raim_result_satellite_id(handle, C.size_t(index), buffer, n, w, r)
			})
			if textErr != nil {
				return textErr
			}
			out.SatelliteStatistics[index] = pppRaimStatisticFromC(statistic, satellite)
		}
		if out.HasMostLikelyFault {
			fault, textErr := pppTextLocked("PPP RAIM most likely fault", func(buffer *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_ppp_raim_result_most_likely_fault(handle, buffer, n, w, r)
			})
			if textErr != nil {
				return textErr
			}
			out.MostLikelyFault = fault
		}
		values = out
		return nil
	})
	runtime.KeepAlive(result)
	return values, err
}

func (identification *PppRaimIdentification) Close() error {
	if identification == nil || identification.handle == nil {
		return nil
	}
	return identification.handle.close()
}

func (identification *PppRaimIdentification) Equal(other *PppRaimIdentification) (bool, error) {
	if identification == nil || identification.handle == nil || other == nil || other.handle == nil {
		return false, ErrClosed
	}
	equal, err := pppPairEqual(identification.handle, other.handle, func(left, right unsafe.Pointer, out *C.bool) C.enum_SidereonStatus {
		return C.sidereon_ppp_raim_identification_equal((*C.SidereonPppRaimIdentification)(left), (*C.SidereonPppRaimIdentification)(right), out)
	})
	runtime.KeepAlive(identification)
	runtime.KeepAlive(other)
	return equal, err
}

func (identification *PppRaimIdentification) Values() (values PppRaimIdentificationValues, err error) {
	if identification == nil || identification.handle == nil {
		return values, ErrClosed
	}
	err = pppRead(identification.handle, func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonPppRaimIdentification)(pointer)
		var statisticCount C.size_t
		var hasFault C.bool
		if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_raim_identification_info(handle, &statisticCount, &hasFault))); statusErr != nil {
			return statusErr
		}
		count, countErr := pppCountLocked(statisticCount, "PPP RAIM identification statistic count")
		if countErr != nil {
			return countErr
		}
		out := PppRaimIdentificationValues{Statistics: make([]PppRaimSatelliteStatistic, count), HasMostLikelyFault: bool(hasFault)}
		for index := range out.Statistics {
			var statistic C.SidereonPppRaimSatelliteStatistic
			if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_raim_identification_statistic(handle, C.size_t(index), &statistic))); statusErr != nil {
				return statusErr
			}
			satellite, textErr := pppTextLocked("PPP RAIM identification satellite ID", func(buffer *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_ppp_raim_identification_satellite_id(handle, C.size_t(index), buffer, n, w, r)
			})
			if textErr != nil {
				return textErr
			}
			out.Statistics[index] = pppRaimStatisticFromC(statistic, satellite)
		}
		if out.HasMostLikelyFault {
			fault, textErr := pppTextLocked("PPP RAIM identification most likely fault", func(buffer *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_ppp_raim_identification_most_likely_fault(handle, buffer, n, w, r)
			})
			if textErr != nil {
				return textErr
			}
			out.MostLikelyFault = fault
		}
		values = out
		return nil
	})
	runtime.KeepAlive(identification)
	return values, err
}

func (result *PppRaimFdeResult) Close() error {
	if result == nil || result.handle == nil {
		return nil
	}
	return result.handle.close()
}

func (result *PppRaimFdeResult) Equal(other *PppRaimFdeResult) (bool, error) {
	if result == nil || result.handle == nil || other == nil || other.handle == nil {
		return false, ErrClosed
	}
	equal, err := pppPairEqual(result.handle, other.handle, func(left, right unsafe.Pointer, out *C.bool) C.enum_SidereonStatus {
		return C.sidereon_ppp_raim_fde_result_equal((*C.SidereonPppRaimFdeResult)(left), (*C.SidereonPppRaimFdeResult)(right), out)
	})
	runtime.KeepAlive(result)
	runtime.KeepAlive(other)
	return equal, err
}

func (result *PppRaimFdeResult) Info() (info PppRaimFdeInfo, err error) {
	if result == nil || result.handle == nil {
		return info, ErrClosed
	}
	err = pppRead(result.handle, func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonPppRaimFdeResult)(pointer)
		var fixed C.SidereonPppRaimFdeInfo
		if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_raim_fde_result_info(handle, &fixed))); statusErr != nil {
			return statusErr
		}
		count, countErr := pppCountLocked(fixed.excluded_satellite_count, "PPP RAIM excluded satellite count")
		if countErr != nil {
			return countErr
		}
		out := PppRaimFdeInfo{Status: uint32(fixed.status), ExcludedSatellites: make([]string, count)}
		for index := range out.ExcludedSatellites {
			satellite, textErr := pppTextLocked("PPP RAIM excluded satellite ID", func(buffer *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_ppp_raim_fde_result_excluded_satellite(handle, C.size_t(index), buffer, n, w, r)
			})
			if textErr != nil {
				return textErr
			}
			out.ExcludedSatellites[index] = satellite
		}
		info = out
		return nil
	})
	runtime.KeepAlive(result)
	return info, err
}

// Raim returns a new handle to the final RAIM result.
func (result *PppRaimFdeResult) Raim() (*PppRaimResult, error) {
	if result == nil || result.handle == nil {
		return nil, ErrClosed
	}
	var output *C.SidereonPppRaimResult
	err := pppRead(result.handle, func(pointer unsafe.Pointer) error {
		return statusErrorLocked(uint32(C.sidereon_ppp_raim_fde_result_raim((*C.SidereonPppRaimFdeResult)(pointer), &output)))
	})
	runtime.KeepAlive(result)
	return newPppRaimResult(output, err)
}

// Solution returns a new handle to the final float solution.
func (result *PppRaimFdeResult) Solution() (*PppFloatSolution, error) {
	if result == nil || result.handle == nil {
		return nil, ErrClosed
	}
	var output *C.SidereonPppFloatSolution
	err := pppRead(result.handle, func(pointer unsafe.Pointer) error {
		return statusErrorLocked(uint32(C.sidereon_ppp_raim_fde_result_solution((*C.SidereonPppRaimFdeResult)(pointer), &output)))
	})
	runtime.KeepAlive(result)
	if err != nil {
		if output != nil {
			releasePppFloatSolution(unsafe.Pointer(output))
		}
		return nil, err
	}
	return newPppFloatSolution(output)
}
