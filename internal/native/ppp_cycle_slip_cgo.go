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
	PppCycleSlipReasonLLIValue              = uint32(C.SIDEREON_PPP_CYCLE_SLIP_REASON_LLI)
	PppCycleSlipReasonDataGapValue          = uint32(C.SIDEREON_PPP_CYCLE_SLIP_REASON_DATA_GAP)
	PppCycleSlipReasonGeometryFreeValue     = uint32(C.SIDEREON_PPP_CYCLE_SLIP_REASON_GEOMETRY_FREE)
	PppCycleSlipReasonMelbourneWubbenaValue = uint32(C.SIDEREON_PPP_CYCLE_SLIP_REASON_MELBOURNE_WUBBENA)

	PppCycleSlipConfigErrorInvalidMelbourneWubbenaThresholdValue = uint32(C.SIDEREON_PPP_CYCLE_SLIP_CONFIG_ERROR_KIND_INVALID_MELBOURNE_WUBBENA_THRESHOLD)
	PppCycleSlipConfigErrorInvalidGeometryFreeThresholdValue     = uint32(C.SIDEREON_PPP_CYCLE_SLIP_CONFIG_ERROR_KIND_INVALID_GEOMETRY_FREE_THRESHOLD)
	PppCycleSlipConfigErrorInvalidMinimumArcLengthValue          = uint32(C.SIDEREON_PPP_CYCLE_SLIP_CONFIG_ERROR_KIND_INVALID_MINIMUM_ARC_LENGTH)
	PppCycleSlipConfigErrorInvalidRunningStatisticKFactorValue   = uint32(C.SIDEREON_PPP_CYCLE_SLIP_CONFIG_ERROR_KIND_INVALID_RUNNING_STATISTIC_K_FACTOR)
	PppCycleSlipConfigErrorInvalidMaximumGapValue                = uint32(C.SIDEREON_PPP_CYCLE_SLIP_CONFIG_ERROR_KIND_INVALID_MAXIMUM_GAP)

	PppCycleSlipCarrierPhaseErrorEqualFrequenciesValue   = uint32(C.SIDEREON_PPP_CYCLE_SLIP_CARRIER_PHASE_ERROR_KIND_EQUAL_FREQUENCIES)
	PppCycleSlipCarrierPhaseErrorInvalidFrequencyValue   = uint32(C.SIDEREON_PPP_CYCLE_SLIP_CARRIER_PHASE_ERROR_KIND_INVALID_FREQUENCY)
	PppCycleSlipCarrierPhaseErrorInvalidObservationValue = uint32(C.SIDEREON_PPP_CYCLE_SLIP_CARRIER_PHASE_ERROR_KIND_INVALID_OBSERVATION)
	PppCycleSlipCarrierPhaseErrorInvalidThresholdValue   = uint32(C.SIDEREON_PPP_CYCLE_SLIP_CARRIER_PHASE_ERROR_KIND_INVALID_THRESHOLD)

	PppCycleSlipErrorInvalidConfigValue        = uint32(C.SIDEREON_PPP_CYCLE_SLIP_ERROR_KIND_INVALID_CONFIG)
	PppCycleSlipErrorNonFiniteObservationValue = uint32(C.SIDEREON_PPP_CYCLE_SLIP_ERROR_KIND_NON_FINITE_OBSERVATION)
	PppCycleSlipErrorNonFiniteEpochTimeValue   = uint32(C.SIDEREON_PPP_CYCLE_SLIP_ERROR_KIND_NON_FINITE_EPOCH_TIME)
	PppCycleSlipErrorEpochsNotOrderedValue     = uint32(C.SIDEREON_PPP_CYCLE_SLIP_ERROR_KIND_EPOCHS_NOT_ORDERED)
	PppCycleSlipErrorInvalidFrequencyValue     = uint32(C.SIDEREON_PPP_CYCLE_SLIP_ERROR_KIND_INVALID_FREQUENCY)
	PppCycleSlipErrorEqualFrequenciesValue     = uint32(C.SIDEREON_PPP_CYCLE_SLIP_ERROR_KIND_EQUAL_FREQUENCIES)

	PppPrepCycleSlipPolicyErrorValue         = uint32(C.SIDEREON_PPP_PREP_CYCLE_SLIP_POLICY_ERROR)
	PppPrepCycleSlipPolicyDropSatelliteValue = uint32(C.SIDEREON_PPP_PREP_CYCLE_SLIP_POLICY_DROP_SATELLITE)
	PppPrepCycleSlipPolicySplitArcValue      = uint32(C.SIDEREON_PPP_PREP_CYCLE_SLIP_POLICY_SPLIT_ARC)
)

type PppCycleSlipConfig struct {
	MelbourneWubbenaThresholdCycles float64
	GeometryFreeThresholdM          float64
	MinimumArcLength                int
	RunningStatisticKFactor         float64
	MaximumGapS                     float64
}

type PppCycleSlipConvertedError struct {
	Kind           uint32
	HasConfigCause bool
	ConfigCause    uint32
}

type PppDualFrequencyObservation struct {
	SatelliteID, AmbiguityID                     string
	P1M, P2M, Phi1Cycles, Phi2Cycles, F1Hz, F2Hz float64
	HasLLI1                                      bool
	LLI1                                         int64
	HasLLI2                                      bool
	LLI2                                         int64
}

type PppDualFrequencyEpoch struct {
	HasGapTimeS  bool
	GapTimeS     float64
	GapEpoch     *ExactEpoch
	Observations []PppDualFrequencyObservation
}

type PppCycleSlipFlagObservation struct {
	SatelliteID string
	Slip        bool
	Reasons     []uint32
}

type PppCycleSlipFlagEpoch struct {
	HasGapTimeS  bool
	GapTimeS     float64
	HasGapEpoch  bool
	Observations []PppCycleSlipFlagObservation
}

type PppRunningMeanVarianceInfo struct {
	SampleCount          int
	Mean, Variance       float64
	HasStandardDeviation bool
	StandardDeviation    float64
}

type PppSatelliteCycleSlipStateInfo struct {
	HasPreviousEpochTimeS             bool
	PreviousEpochTimeS                float64
	HasPreviousEpoch                  bool
	HasPreviousMelbourneWubbenaCycles bool
	PreviousMelbourneWubbenaCycles    float64
	MelbourneWubbena                  PppRunningMeanVarianceInfo
	HasPreviousGeometryFreeM          bool
	PreviousGeometryFreeM             float64
}

type PppGeometryFreeUpdate struct {
	GeometryFreeM float64
	Slip, Reset   bool
}

type PppMelbourneWubbenaUpdate struct {
	MelbourneWubbenaCycles float64
	Slip                   bool
}

type PppFloatCycleSlipObservation struct {
	SatelliteID, AmbiguityID string
	Raw                      *PppDualFrequencyObservation
}

type PppFloatCycleSlipEpoch struct {
	HasGapTimeS  bool
	GapTimeS     float64
	GapEpoch     *ExactEpoch
	Observations []PppFloatCycleSlipObservation
}

type PppFloatCycleSlipTag struct {
	SatelliteID, AmbiguityID string
}

type PppWideLanePrepOptions struct {
	MinEpochs       int
	ToleranceCycles float64
}

type PppPreparedFloatObservation struct {
	SatelliteID, AmbiguityID string
	CodeM, PhaseM            float64
}

type PppPreparedFloatEpoch struct {
	EpochIndex   int
	Observations []PppPreparedFloatObservation
}

type PppWideLaneInteger struct {
	ID     string
	Cycles int64
}

type PppSplitArc struct {
	SatelliteID, AmbiguityID       string
	StartEpochIndex, EndEpochIndex int
	EpochCount                     int
}

type PppWideLanePrepValues struct {
	Epochs            []PppPreparedFloatEpoch
	WavelengthsM      []PppFloatMapEntry
	OffsetsM          []PppFloatMapEntry
	WideLaneCycles    []PppWideLaneInteger
	DroppedSatellites []string
	SplitArcs         []PppSplitArc
}

type PppCycleSlipDetection struct {
	_      noCopy
	handle *positioningHandle
}

type PppRunningMeanVariance struct {
	_      noCopy
	handle *positioningHandle
}

type PppSatelliteCycleSlipState struct {
	_      noCopy
	handle *positioningHandle
}

type PppFloatCycleSlipTaggedResult struct {
	_      noCopy
	handle *positioningHandle
}

type PppWideLanePrepResult struct {
	_      noCopy
	handle *positioningHandle
}

// pppRead runs fn with a shared lock on handle and the calling goroutine
// pinned to one C thread, so a refusal and its detail are read together.
func pppRead(handle *positioningHandle, fn func(unsafe.Pointer) error) error {
	if handle == nil {
		return ErrClosed
	}
	return handle.with(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error { return fn(pointer) })
	})
}

// pppMutate is pppRead with exclusive access for calls that change the handle.
func pppMutate(handle *positioningHandle, fn func(unsafe.Pointer) error) error {
	if handle == nil {
		return ErrClosed
	}
	return handle.withExclusive(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error { return fn(pointer) })
	})
}

func pppPairEqual(left, right *positioningHandle, call func(left, right unsafe.Pointer, out *C.bool) C.enum_SidereonStatus) (equal bool, err error) {
	if left == nil || right == nil {
		return false, ErrClosed
	}
	err = withPositioningPair(left, right, func(first, second unsafe.Pointer) error {
		return withCThreadError(func() error {
			var value C.bool
			if statusErr := statusErrorLocked(uint32(call(first, second, &value))); statusErr != nil {
				return statusErr
			}
			equal = bool(value)
			return nil
		})
	})
	return equal, err
}

func pppTextLocked(label string, call nativeBytesCall) (string, error) {
	text, err := copyNativeBytesLocked(label, call)
	return string(text), err
}

func pppCountLocked(value C.size_t, label string) (int, error) {
	return sizeTToInt(value, label)
}

// withOptionalExactEpochs holds every present epoch for the duration of fn
// and passes their pointers in input order, with nil for an absent epoch.
func withOptionalExactEpochs(epochs []*ExactEpoch, others []nativeHandleInput, fn func(epochs, others []unsafe.Pointer) error) error {
	inputs := append([]nativeHandleInput(nil), others...)
	positions := make([]int, len(epochs))
	for index, epoch := range epochs {
		positions[index] = -1
		if epoch == nil {
			continue
		}
		if epoch.handle == nil {
			return ErrClosed
		}
		positions[index] = len(inputs)
		inputs = append(inputs, nativeHandleInput{positioning: epoch.handle})
	}
	err := withNativeHandles(inputs, func(pointers []unsafe.Pointer) error {
		resolved := make([]unsafe.Pointer, len(epochs))
		for index, position := range positions {
			if position >= 0 {
				resolved[index] = pointers[position]
			}
		}
		return withCThreadError(func() error { return fn(resolved, pointers[:len(others)]) })
	})
	runtime.KeepAlive(epochs)
	return err
}

func cPppCycleSlipConfig(value PppCycleSlipConfig) (C.SidereonPppCycleSlipConfig, error) {
	minimum, err := checkedNativeSize(value.MinimumArcLength)
	if err != nil {
		return C.SidereonPppCycleSlipConfig{}, err
	}
	return C.SidereonPppCycleSlipConfig{
		melbourne_wubbena_threshold_cycles: C.double(value.MelbourneWubbenaThresholdCycles),
		geometry_free_threshold_m:          C.double(value.GeometryFreeThresholdM),
		minimum_arc_length:                 minimum,
		running_statistic_k_factor:         C.double(value.RunningStatisticKFactor),
		maximum_gap_s:                      C.double(value.MaximumGapS),
	}, nil
}

func cPppCycleSlipObservation(value PppDualFrequencyObservation, arena *pppArena) (C.SidereonPppCycleSlipObservation, error) {
	satellite, err := arena.cstring(value.SatelliteID, "PPP dual-frequency satellite ID")
	if err != nil {
		return C.SidereonPppCycleSlipObservation{}, err
	}
	ambiguity, err := arena.cstring(value.AmbiguityID, "PPP dual-frequency ambiguity ID")
	if err != nil {
		return C.SidereonPppCycleSlipObservation{}, err
	}
	return C.SidereonPppCycleSlipObservation{
		satellite_id: satellite, ambiguity_id: ambiguity,
		p1_m: C.double(value.P1M), p2_m: C.double(value.P2M),
		phi1_cyc: C.double(value.Phi1Cycles), phi2_cyc: C.double(value.Phi2Cycles),
		f1_hz: C.double(value.F1Hz), f2_hz: C.double(value.F2Hz),
		has_lli1: C.bool(value.HasLLI1), lli1: C.int64_t(value.LLI1),
		has_lli2: C.bool(value.HasLLI2), lli2: C.int64_t(value.LLI2),
	}, nil
}

func cPppCycleSlipObservations(values []PppDualFrequencyObservation, arena *pppArena) (*C.SidereonPppCycleSlipObservation, C.size_t, error) {
	count, err := checkedNativeSize(len(values))
	if err != nil {
		return nil, 0, err
	}
	memory, err := arena.malloc(len(values), unsafe.Sizeof(C.SidereonPppCycleSlipObservation{}), "PPP dual-frequency observations")
	if err != nil {
		return nil, 0, err
	}
	rows := unsafe.Slice((*C.SidereonPppCycleSlipObservation)(memory), len(values))
	for index, value := range values {
		if rows[index], err = cPppCycleSlipObservation(value, arena); err != nil {
			return nil, 0, err
		}
	}
	return (*C.SidereonPppCycleSlipObservation)(memory), count, nil
}

func pppDualFrequencyGapEpochs(values []PppDualFrequencyEpoch) []*ExactEpoch {
	epochs := make([]*ExactEpoch, len(values))
	for index, value := range values {
		epochs[index] = value.GapEpoch
	}
	return epochs
}

func cPppCycleSlipEpoch(value PppDualFrequencyEpoch, exact unsafe.Pointer, arena *pppArena) (C.SidereonPppCycleSlipEpoch, error) {
	observations, count, err := cPppCycleSlipObservations(value.Observations, arena)
	if err != nil {
		return C.SidereonPppCycleSlipEpoch{}, err
	}
	return C.SidereonPppCycleSlipEpoch{
		has_gap_time_s: C.bool(value.HasGapTimeS), gap_time_s: C.double(value.GapTimeS),
		gap_epoch:    (*C.SidereonExactEpoch)(exact),
		observations: observations, observation_count: count,
	}, nil
}

func cPppCycleSlipEpochs(values []PppDualFrequencyEpoch, exact []unsafe.Pointer, arena *pppArena) (*C.SidereonPppCycleSlipEpoch, C.size_t, error) {
	count, err := checkedNativeSize(len(values))
	if err != nil {
		return nil, 0, err
	}
	memory, err := arena.malloc(len(values), unsafe.Sizeof(C.SidereonPppCycleSlipEpoch{}), "PPP dual-frequency epochs")
	if err != nil {
		return nil, 0, err
	}
	rows := unsafe.Slice((*C.SidereonPppCycleSlipEpoch)(memory), len(values))
	for index, value := range values {
		if rows[index], err = cPppCycleSlipEpoch(value, exact[index], arena); err != nil {
			return nil, 0, err
		}
	}
	return (*C.SidereonPppCycleSlipEpoch)(memory), count, nil
}

func cCycleSlipOptions(value CycleSlipOptions) C.SidereonCycleSlipOptions {
	return C.SidereonCycleSlipOptions{gf_threshold_m: C.double(value.GFThresholdM), mw_threshold_cycles: C.double(value.MWThresholdCycles), min_arc_gap_s: C.double(value.MinArcGapS)}
}

func pppRunningMeanVarianceInfoFromC(value C.SidereonPppRunningMeanVarianceInfo) (PppRunningMeanVarianceInfo, error) {
	count, err := sizeTToInt(value.sample_count, "PPP running-statistic sample count")
	return PppRunningMeanVarianceInfo{SampleCount: count, Mean: float64(value.mean), Variance: float64(value.variance), HasStandardDeviation: bool(value.has_standard_deviation), StandardDeviation: float64(value.standard_deviation)}, err
}

func PppCycleSlipConfigDefault() (PppCycleSlipConfig, error) {
	var value C.SidereonPppCycleSlipConfig
	if err := callStatus(func() uint32 { return uint32(C.sidereon_ppp_cycle_slip_config_default(&value)) }); err != nil {
		return PppCycleSlipConfig{}, err
	}
	minimum, err := checkedNativeCount(uint64(value.minimum_arc_length))
	return PppCycleSlipConfig{MelbourneWubbenaThresholdCycles: float64(value.melbourne_wubbena_threshold_cycles), GeometryFreeThresholdM: float64(value.geometry_free_threshold_m), MinimumArcLength: minimum, RunningStatisticKFactor: float64(value.running_statistic_k_factor), MaximumGapS: float64(value.maximum_gap_s)}, err
}

func PppCycleSlipConfigValidate(config PppCycleSlipConfig) error {
	value, err := cPppCycleSlipConfig(config)
	if err != nil {
		return err
	}
	return callStatus(func() uint32 { return uint32(C.sidereon_ppp_cycle_slip_config_validate(value)) })
}

func PppCycleSlipConfigErrorText(kind uint32) (string, error) {
	if kind > PppCycleSlipConfigErrorInvalidMaximumGapValue {
		return "", invalidArgument("unknown PPP cycle-slip configuration error kind")
	}
	var text string
	err := withCThreadError(func() (err error) {
		text, err = pppTextLocked("PPP cycle-slip configuration error text", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_ppp_cycle_slip_config_error_text(C.enum_SidereonPppCycleSlipConfigErrorKind(kind), out, n, w, r)
		})
		return err
	})
	return text, err
}

func PppCycleSlipErrorText(kind uint32) (string, error) {
	if kind > PppCycleSlipErrorEqualFrequenciesValue {
		return "", invalidArgument("unknown PPP cycle-slip error kind")
	}
	var text string
	err := withCThreadError(func() (err error) {
		text, err = pppTextLocked("PPP cycle-slip error text", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_ppp_cycle_slip_error_text(C.enum_SidereonPppCycleSlipErrorKind(kind), out, n, w, r)
		})
		return err
	})
	return text, err
}

func pppCycleSlipConvertedErrorFromC(value C.SidereonPppCycleSlipConvertedError) PppCycleSlipConvertedError {
	return PppCycleSlipConvertedError{Kind: uint32(value.kind), HasConfigCause: bool(value.has_config_cause), ConfigCause: uint32(value.config_cause)}
}

func PppCycleSlipErrorFromCarrierPhase(kind uint32) (PppCycleSlipConvertedError, error) {
	if kind > PppCycleSlipCarrierPhaseErrorInvalidThresholdValue {
		return PppCycleSlipConvertedError{}, invalidArgument("unknown carrier-phase error kind")
	}
	var value C.SidereonPppCycleSlipConvertedError
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_ppp_cycle_slip_error_from_carrier_phase(C.enum_SidereonPppCycleSlipCarrierPhaseErrorKind(kind), &value))
	})
	return pppCycleSlipConvertedErrorFromC(value), err
}

func PppCycleSlipErrorFromConfig(kind uint32) (PppCycleSlipConvertedError, error) {
	if kind > PppCycleSlipConfigErrorInvalidMaximumGapValue {
		return PppCycleSlipConvertedError{}, invalidArgument("unknown PPP cycle-slip configuration error kind")
	}
	var value C.SidereonPppCycleSlipConvertedError
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_ppp_cycle_slip_error_from_config(C.enum_SidereonPppCycleSlipConfigErrorKind(kind), &value))
	})
	return pppCycleSlipConvertedErrorFromC(value), err
}

func pppDualFrequencyScalar(observation PppDualFrequencyObservation, call func(*C.SidereonPppCycleSlipObservation, *C.double) C.enum_SidereonStatus) (result float64, err error) {
	err = withCThreadError(func() error {
		arena := &pppArena{}
		defer arena.close()
		input, conversionErr := cPppCycleSlipObservation(observation, arena)
		if conversionErr != nil {
			return conversionErr
		}
		var value C.double
		if statusErr := statusErrorLocked(uint32(call(&input, &value))); statusErr != nil {
			return statusErr
		}
		result = float64(value)
		return nil
	})
	return result, err
}

func PppGeometryFreeM(observation PppDualFrequencyObservation) (float64, error) {
	return pppDualFrequencyScalar(observation, func(input *C.SidereonPppCycleSlipObservation, out *C.double) C.enum_SidereonStatus {
		return C.sidereon_ppp_geometry_free_m(input, out)
	})
}

func PppMelbourneWubbenaCycles(observation PppDualFrequencyObservation) (float64, error) {
	return pppDualFrequencyScalar(observation, func(input *C.SidereonPppCycleSlipObservation, out *C.double) C.enum_SidereonStatus {
		return C.sidereon_ppp_melbourne_wubbena_cycles(input, out)
	})
}

func PppDualFrequencyObservationEqual(left, right PppDualFrequencyObservation) (equal bool, err error) {
	err = withCThreadError(func() error {
		arena := &pppArena{}
		defer arena.close()
		first, conversionErr := cPppCycleSlipObservation(left, arena)
		if conversionErr != nil {
			return conversionErr
		}
		second, conversionErr := cPppCycleSlipObservation(right, arena)
		if conversionErr != nil {
			return conversionErr
		}
		var value C.bool
		if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_dual_frequency_observation_equal(&first, &second, &value))); statusErr != nil {
			return statusErr
		}
		equal = bool(value)
		return nil
	})
	return equal, err
}

func PppDualFrequencyEpochEqual(left, right PppDualFrequencyEpoch) (equal bool, err error) {
	err = withOptionalExactEpochs([]*ExactEpoch{left.GapEpoch, right.GapEpoch}, nil, func(exact, _ []unsafe.Pointer) error {
		arena := &pppArena{}
		defer arena.close()
		first, conversionErr := cPppCycleSlipEpoch(left, exact[0], arena)
		if conversionErr != nil {
			return conversionErr
		}
		second, conversionErr := cPppCycleSlipEpoch(right, exact[1], arena)
		if conversionErr != nil {
			return conversionErr
		}
		var value C.bool
		if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_dual_frequency_epoch_equal(&first, &second, &value))); statusErr != nil {
			return statusErr
		}
		equal = bool(value)
		return nil
	})
	return equal, err
}

func releasePppCycleSlipDetection(pointer unsafe.Pointer) {
	withCThread(func() { C.sidereon_ppp_cycle_slip_detection_free((*C.SidereonPppCycleSlipDetection)(pointer)) })
}

func PppDetectCycleSlips(epochs []PppDualFrequencyEpoch, config PppCycleSlipConfig) (*PppCycleSlipDetection, error) {
	var output *C.SidereonPppCycleSlipDetection
	err := withOptionalExactEpochs(pppDualFrequencyGapEpochs(epochs), nil, func(exact, _ []unsafe.Pointer) error {
		arena := &pppArena{}
		defer arena.close()
		rows, count, conversionErr := cPppCycleSlipEpochs(epochs, exact, arena)
		if conversionErr != nil {
			return conversionErr
		}
		cConfig, conversionErr := cPppCycleSlipConfig(config)
		if conversionErr != nil {
			return conversionErr
		}
		return statusErrorLocked(uint32(C.sidereon_ppp_detect_cycle_slips(rows, count, cConfig, &output)))
	})
	if err != nil {
		if output != nil {
			releasePppCycleSlipDetection(unsafe.Pointer(output))
		}
		return nil, err
	}
	if output == nil {
		return nil, missingNativeHandle("PPP cycle-slip detection")
	}
	return &PppCycleSlipDetection{handle: newPositioningHandle(unsafe.Pointer(output), releasePppCycleSlipDetection)}, nil
}

func (detection *PppCycleSlipDetection) Close() error {
	if detection == nil || detection.handle == nil {
		return nil
	}
	return detection.handle.close()
}

func (detection *PppCycleSlipDetection) Equal(other *PppCycleSlipDetection) (bool, error) {
	if detection == nil || detection.handle == nil || other == nil || other.handle == nil {
		return false, ErrClosed
	}
	equal, err := pppPairEqual(detection.handle, other.handle, func(left, right unsafe.Pointer, out *C.bool) C.enum_SidereonStatus {
		return C.sidereon_ppp_cycle_slip_detection_equal((*C.SidereonPppCycleSlipDetection)(left), (*C.SidereonPppCycleSlipDetection)(right), out)
	})
	runtime.KeepAlive(detection)
	runtime.KeepAlive(other)
	return equal, err
}

func (detection *PppCycleSlipDetection) Epochs() (result []PppCycleSlipFlagEpoch, err error) {
	if detection == nil || detection.handle == nil {
		return nil, ErrClosed
	}
	err = pppRead(detection.handle, func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonPppCycleSlipDetection)(pointer)
		var epochCount C.size_t
		if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_cycle_slip_detection_epoch_count(handle, &epochCount))); statusErr != nil {
			return statusErr
		}
		epochs, countErr := pppCountLocked(epochCount, "PPP cycle-slip epoch count")
		if countErr != nil {
			return countErr
		}
		result = make([]PppCycleSlipFlagEpoch, epochs)
		for epoch := range result {
			var info C.SidereonPppCycleSlipFlagEpochInfo
			if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_cycle_slip_detection_epoch_info(handle, C.size_t(epoch), &info))); statusErr != nil {
				return statusErr
			}
			observations, countErr := pppCountLocked(info.observation_count, "PPP cycle-slip observation count")
			if countErr != nil {
				return countErr
			}
			row := PppCycleSlipFlagEpoch{HasGapTimeS: bool(info.has_gap_time_s), GapTimeS: float64(info.gap_time_s), HasGapEpoch: bool(info.has_gap_epoch), Observations: make([]PppCycleSlipFlagObservation, observations)}
			for observation := range row.Observations {
				var flag C.SidereonPppCycleSlipFlagObservationInfo
				if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_cycle_slip_detection_observation_info(handle, C.size_t(epoch), C.size_t(observation), &flag))); statusErr != nil {
					return statusErr
				}
				reasons, countErr := pppCountLocked(flag.reason_count, "PPP cycle-slip reason count")
				if countErr != nil {
					return countErr
				}
				satellite, textErr := pppTextLocked("PPP cycle-slip satellite ID", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
					return C.sidereon_ppp_cycle_slip_detection_observation_satellite_id(handle, C.size_t(epoch), C.size_t(observation), out, n, w, r)
				})
				if textErr != nil {
					return textErr
				}
				value := PppCycleSlipFlagObservation{SatelliteID: satellite, Slip: bool(flag.slip), Reasons: make([]uint32, reasons)}
				for reason := range value.Reasons {
					var kind C.enum_SidereonPppCycleSlipReason
					if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_cycle_slip_detection_observation_reason(handle, C.size_t(epoch), C.size_t(observation), C.size_t(reason), &kind))); statusErr != nil {
						return statusErr
					}
					value.Reasons[reason] = uint32(kind)
				}
				row.Observations[observation] = value
			}
			result[epoch] = row
		}
		return nil
	})
	runtime.KeepAlive(detection)
	return result, err
}

// GapEpoch returns a new exact epoch for one flagged epoch, or nil when the
// flagged epoch carries none.
func (detection *PppCycleSlipDetection) GapEpoch(index int) (*ExactEpoch, error) {
	if detection == nil || detection.handle == nil {
		return nil, ErrClosed
	}
	position, err := checkedNativeSize(index)
	if err != nil {
		return nil, err
	}
	var output *C.SidereonExactEpoch
	err = pppRead(detection.handle, func(pointer unsafe.Pointer) error {
		return statusErrorLocked(uint32(C.sidereon_ppp_cycle_slip_detection_epoch_exact_epoch((*C.SidereonPppCycleSlipDetection)(pointer), position, &output)))
	})
	runtime.KeepAlive(detection)
	if err != nil || output == nil {
		if output != nil {
			releaseExactEpoch(unsafe.Pointer(output))
		}
		return nil, err
	}
	return newExactEpoch(output)
}

func releasePppRunningMeanVariance(pointer unsafe.Pointer) {
	withCThread(func() { C.sidereon_ppp_running_mean_variance_free((*C.SidereonPppRunningMeanVariance)(pointer)) })
}

func NewPppRunningMeanVariance() (*PppRunningMeanVariance, error) {
	var output *C.SidereonPppRunningMeanVariance
	if err := callStatus(func() uint32 { return uint32(C.sidereon_ppp_running_mean_variance_new(&output)) }); err != nil {
		if output != nil {
			releasePppRunningMeanVariance(unsafe.Pointer(output))
		}
		return nil, err
	}
	if output == nil {
		return nil, missingNativeHandle("PPP running statistic")
	}
	return &PppRunningMeanVariance{handle: newPositioningHandle(unsafe.Pointer(output), releasePppRunningMeanVariance)}, nil
}

func (statistic *PppRunningMeanVariance) Close() error {
	if statistic == nil || statistic.handle == nil {
		return nil
	}
	return statistic.handle.close()
}

func (statistic *PppRunningMeanVariance) Push(value float64) error {
	if statistic == nil || statistic.handle == nil {
		return ErrClosed
	}
	err := pppMutate(statistic.handle, func(pointer unsafe.Pointer) error {
		return statusErrorLocked(uint32(C.sidereon_ppp_running_mean_variance_push((*C.SidereonPppRunningMeanVariance)(pointer), C.double(value))))
	})
	runtime.KeepAlive(statistic)
	return err
}

func (statistic *PppRunningMeanVariance) Info() (result PppRunningMeanVarianceInfo, err error) {
	if statistic == nil || statistic.handle == nil {
		return result, ErrClosed
	}
	err = pppRead(statistic.handle, func(pointer unsafe.Pointer) error {
		var info C.SidereonPppRunningMeanVarianceInfo
		if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_running_mean_variance_info((*C.SidereonPppRunningMeanVariance)(pointer), &info))); statusErr != nil {
			return statusErr
		}
		var conversionErr error
		result, conversionErr = pppRunningMeanVarianceInfoFromC(info)
		return conversionErr
	})
	runtime.KeepAlive(statistic)
	return result, err
}

func (statistic *PppRunningMeanVariance) Equal(other *PppRunningMeanVariance) (bool, error) {
	if statistic == nil || statistic.handle == nil || other == nil || other.handle == nil {
		return false, ErrClosed
	}
	equal, err := pppPairEqual(statistic.handle, other.handle, func(left, right unsafe.Pointer, out *C.bool) C.enum_SidereonStatus {
		return C.sidereon_ppp_running_mean_variance_equal((*C.SidereonPppRunningMeanVariance)(left), (*C.SidereonPppRunningMeanVariance)(right), out)
	})
	runtime.KeepAlive(statistic)
	runtime.KeepAlive(other)
	return equal, err
}

func releasePppSatelliteCycleSlipState(pointer unsafe.Pointer) {
	withCThread(func() {
		C.sidereon_ppp_satellite_cycle_slip_state_free((*C.SidereonPppSatelliteCycleSlipState)(pointer))
	})
}

func NewPppSatelliteCycleSlipState() (*PppSatelliteCycleSlipState, error) {
	var output *C.SidereonPppSatelliteCycleSlipState
	if err := callStatus(func() uint32 { return uint32(C.sidereon_ppp_satellite_cycle_slip_state_new(&output)) }); err != nil {
		if output != nil {
			releasePppSatelliteCycleSlipState(unsafe.Pointer(output))
		}
		return nil, err
	}
	if output == nil {
		return nil, missingNativeHandle("PPP satellite cycle-slip state")
	}
	return &PppSatelliteCycleSlipState{handle: newPositioningHandle(unsafe.Pointer(output), releasePppSatelliteCycleSlipState)}, nil
}

func (state *PppSatelliteCycleSlipState) Close() error {
	if state == nil || state.handle == nil {
		return nil
	}
	return state.handle.close()
}

func (state *PppSatelliteCycleSlipState) Info() (result PppSatelliteCycleSlipStateInfo, err error) {
	if state == nil || state.handle == nil {
		return result, ErrClosed
	}
	err = pppRead(state.handle, func(pointer unsafe.Pointer) error {
		var info C.SidereonPppSatelliteCycleSlipStateInfo
		if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_satellite_cycle_slip_state_info((*C.SidereonPppSatelliteCycleSlipState)(pointer), &info))); statusErr != nil {
			return statusErr
		}
		statistic, conversionErr := pppRunningMeanVarianceInfoFromC(info.melbourne_wubbena)
		if conversionErr != nil {
			return conversionErr
		}
		result = PppSatelliteCycleSlipStateInfo{
			HasPreviousEpochTimeS: bool(info.has_previous_epoch_time_s), PreviousEpochTimeS: float64(info.previous_epoch_time_s),
			HasPreviousEpoch:                  bool(info.has_previous_epoch),
			HasPreviousMelbourneWubbenaCycles: bool(info.has_previous_melbourne_wubbena_cycles), PreviousMelbourneWubbenaCycles: float64(info.previous_melbourne_wubbena_cycles),
			MelbourneWubbena:         statistic,
			HasPreviousGeometryFreeM: bool(info.has_previous_geometry_free_m), PreviousGeometryFreeM: float64(info.previous_geometry_free_m),
		}
		return nil
	})
	runtime.KeepAlive(state)
	return result, err
}

// PreviousEpoch returns a new exact epoch, or nil when the state holds none.
func (state *PppSatelliteCycleSlipState) PreviousEpoch() (*ExactEpoch, error) {
	if state == nil || state.handle == nil {
		return nil, ErrClosed
	}
	var output *C.SidereonExactEpoch
	err := pppRead(state.handle, func(pointer unsafe.Pointer) error {
		return statusErrorLocked(uint32(C.sidereon_ppp_satellite_cycle_slip_state_previous_epoch((*C.SidereonPppSatelliteCycleSlipState)(pointer), &output)))
	})
	runtime.KeepAlive(state)
	if err != nil || output == nil {
		if output != nil {
			releaseExactEpoch(unsafe.Pointer(output))
		}
		return nil, err
	}
	return newExactEpoch(output)
}

func (state *PppSatelliteCycleSlipState) ResetArc() error {
	if state == nil || state.handle == nil {
		return ErrClosed
	}
	err := pppMutate(state.handle, func(pointer unsafe.Pointer) error {
		return statusErrorLocked(uint32(C.sidereon_ppp_satellite_cycle_slip_state_reset_arc((*C.SidereonPppSatelliteCycleSlipState)(pointer))))
	})
	runtime.KeepAlive(state)
	return err
}

func (state *PppSatelliteCycleSlipState) Equal(other *PppSatelliteCycleSlipState) (bool, error) {
	if state == nil || state.handle == nil || other == nil || other.handle == nil {
		return false, ErrClosed
	}
	equal, err := pppPairEqual(state.handle, other.handle, func(left, right unsafe.Pointer, out *C.bool) C.enum_SidereonStatus {
		return C.sidereon_ppp_satellite_cycle_slip_state_equal((*C.SidereonPppSatelliteCycleSlipState)(left), (*C.SidereonPppSatelliteCycleSlipState)(right), out)
	})
	runtime.KeepAlive(state)
	runtime.KeepAlive(other)
	return equal, err
}

func (state *PppSatelliteCycleSlipState) UpdateGeometryFree(observation PppDualFrequencyObservation, hasEpochTimeS bool, epochTimeS float64, epoch *ExactEpoch, config PppCycleSlipConfig) (result PppGeometryFreeUpdate, err error) {
	if state == nil || state.handle == nil {
		return result, ErrClosed
	}
	others := []nativeHandleInput{{positioning: state.handle, exclusive: true}}
	err = withOptionalExactEpochs([]*ExactEpoch{epoch}, others, func(exact, pointers []unsafe.Pointer) error {
		arena := &pppArena{}
		defer arena.close()
		input, conversionErr := cPppCycleSlipObservation(observation, arena)
		if conversionErr != nil {
			return conversionErr
		}
		cConfig, conversionErr := cPppCycleSlipConfig(config)
		if conversionErr != nil {
			return conversionErr
		}
		var out C.SidereonPppGeometryFreeUpdate
		if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_update_geometry_free((*C.SidereonPppSatelliteCycleSlipState)(pointers[0]), &input, C.bool(hasEpochTimeS), C.double(epochTimeS), (*C.SidereonExactEpoch)(exact[0]), cConfig, &out))); statusErr != nil {
			return statusErr
		}
		result = PppGeometryFreeUpdate{GeometryFreeM: float64(out.geometry_free_m), Slip: bool(out.slip), Reset: bool(out.reset)}
		return nil
	})
	runtime.KeepAlive(state)
	return result, err
}

func (state *PppSatelliteCycleSlipState) UpdateMelbourneWubbena(observation PppDualFrequencyObservation, config PppCycleSlipConfig) (result PppMelbourneWubbenaUpdate, err error) {
	if state == nil || state.handle == nil {
		return result, ErrClosed
	}
	err = pppMutate(state.handle, func(pointer unsafe.Pointer) error {
		arena := &pppArena{}
		defer arena.close()
		input, conversionErr := cPppCycleSlipObservation(observation, arena)
		if conversionErr != nil {
			return conversionErr
		}
		cConfig, conversionErr := cPppCycleSlipConfig(config)
		if conversionErr != nil {
			return conversionErr
		}
		var out C.SidereonPppMelbourneWubbenaUpdate
		if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_update_melbourne_wubbena((*C.SidereonPppSatelliteCycleSlipState)(pointer), &input, cConfig, &out))); statusErr != nil {
			return statusErr
		}
		result = PppMelbourneWubbenaUpdate{MelbourneWubbenaCycles: float64(out.melbourne_wubbena_cycles), Slip: bool(out.slip)}
		return nil
	})
	runtime.KeepAlive(state)
	return result, err
}

func cPppFloatCycleSlipObservation(value PppFloatCycleSlipObservation, arena *pppArena) (C.SidereonPppFloatCycleSlipObservation, error) {
	satellite, err := arena.cstring(value.SatelliteID, "PPP float cycle-slip satellite ID")
	if err != nil {
		return C.SidereonPppFloatCycleSlipObservation{}, err
	}
	ambiguity, err := arena.cstring(value.AmbiguityID, "PPP float cycle-slip ambiguity ID")
	if err != nil {
		return C.SidereonPppFloatCycleSlipObservation{}, err
	}
	out := C.SidereonPppFloatCycleSlipObservation{satellite_id: satellite, ambiguity_id: ambiguity}
	if value.Raw != nil {
		memory, allocationErr := arena.malloc(1, unsafe.Sizeof(C.SidereonPppCycleSlipObservation{}), "PPP float cycle-slip raw observation")
		if allocationErr != nil {
			return out, allocationErr
		}
		raw := (*C.SidereonPppCycleSlipObservation)(memory)
		if *raw, err = cPppCycleSlipObservation(*value.Raw, arena); err != nil {
			return out, err
		}
		out.raw = raw
	}
	return out, nil
}

func cPppFloatCycleSlipEpoch(value PppFloatCycleSlipEpoch, exact unsafe.Pointer, arena *pppArena) (C.SidereonPppFloatCycleSlipEpoch, error) {
	count, err := checkedNativeSize(len(value.Observations))
	if err != nil {
		return C.SidereonPppFloatCycleSlipEpoch{}, err
	}
	memory, err := arena.malloc(len(value.Observations), unsafe.Sizeof(C.SidereonPppFloatCycleSlipObservation{}), "PPP float cycle-slip observations")
	if err != nil {
		return C.SidereonPppFloatCycleSlipEpoch{}, err
	}
	rows := unsafe.Slice((*C.SidereonPppFloatCycleSlipObservation)(memory), len(value.Observations))
	for index, observation := range value.Observations {
		if rows[index], err = cPppFloatCycleSlipObservation(observation, arena); err != nil {
			return C.SidereonPppFloatCycleSlipEpoch{}, err
		}
	}
	return C.SidereonPppFloatCycleSlipEpoch{
		has_gap_time_s: C.bool(value.HasGapTimeS), gap_time_s: C.double(value.GapTimeS),
		gap_epoch:    (*C.SidereonExactEpoch)(exact),
		observations: (*C.SidereonPppFloatCycleSlipObservation)(memory), observation_count: count,
	}, nil
}

func PppFloatCycleSlipObservationEqual(left, right PppFloatCycleSlipObservation) (equal bool, err error) {
	err = withCThreadError(func() error {
		arena := &pppArena{}
		defer arena.close()
		first, conversionErr := cPppFloatCycleSlipObservation(left, arena)
		if conversionErr != nil {
			return conversionErr
		}
		second, conversionErr := cPppFloatCycleSlipObservation(right, arena)
		if conversionErr != nil {
			return conversionErr
		}
		var value C.bool
		if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_float_cycle_slip_observation_equal(&first, &second, &value))); statusErr != nil {
			return statusErr
		}
		equal = bool(value)
		return nil
	})
	return equal, err
}

func PppFloatCycleSlipEpochEqual(left, right PppFloatCycleSlipEpoch) (equal bool, err error) {
	err = withOptionalExactEpochs([]*ExactEpoch{left.GapEpoch, right.GapEpoch}, nil, func(exact, _ []unsafe.Pointer) error {
		arena := &pppArena{}
		defer arena.close()
		first, conversionErr := cPppFloatCycleSlipEpoch(left, exact[0], arena)
		if conversionErr != nil {
			return conversionErr
		}
		second, conversionErr := cPppFloatCycleSlipEpoch(right, exact[1], arena)
		if conversionErr != nil {
			return conversionErr
		}
		var value C.bool
		if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_float_cycle_slip_epoch_equal(&first, &second, &value))); statusErr != nil {
			return statusErr
		}
		equal = bool(value)
		return nil
	})
	return equal, err
}

func releasePppFloatCycleSlipTaggedResult(pointer unsafe.Pointer) {
	withCThread(func() {
		C.sidereon_ppp_float_cycle_slip_tagged_result_free((*C.SidereonPppFloatCycleSlipTaggedResult)(pointer))
	})
}

func PppSplitFloatCycleSlipEpochs(epochs []PppFloatCycleSlipEpoch, options CycleSlipOptions) (*PppFloatCycleSlipTaggedResult, error) {
	exactEpochs := make([]*ExactEpoch, len(epochs))
	for index, epoch := range epochs {
		exactEpochs[index] = epoch.GapEpoch
	}
	var output *C.SidereonPppFloatCycleSlipTaggedResult
	err := withOptionalExactEpochs(exactEpochs, nil, func(exact, _ []unsafe.Pointer) error {
		arena := &pppArena{}
		defer arena.close()
		count, countErr := checkedNativeSize(len(epochs))
		if countErr != nil {
			return countErr
		}
		memory, allocationErr := arena.malloc(len(epochs), unsafe.Sizeof(C.SidereonPppFloatCycleSlipEpoch{}), "PPP float cycle-slip epochs")
		if allocationErr != nil {
			return allocationErr
		}
		rows := unsafe.Slice((*C.SidereonPppFloatCycleSlipEpoch)(memory), len(epochs))
		for index, epoch := range epochs {
			row, conversionErr := cPppFloatCycleSlipEpoch(epoch, exact[index], arena)
			if conversionErr != nil {
				return conversionErr
			}
			rows[index] = row
		}
		return statusErrorLocked(uint32(C.sidereon_ppp_split_float_cycle_slip_epochs((*C.SidereonPppFloatCycleSlipEpoch)(memory), count, cCycleSlipOptions(options), &output)))
	})
	if err != nil {
		if output != nil {
			releasePppFloatCycleSlipTaggedResult(unsafe.Pointer(output))
		}
		return nil, err
	}
	if output == nil {
		return nil, missingNativeHandle("PPP float cycle-slip tagging")
	}
	return &PppFloatCycleSlipTaggedResult{handle: newPositioningHandle(unsafe.Pointer(output), releasePppFloatCycleSlipTaggedResult)}, nil
}

func (tagged *PppFloatCycleSlipTaggedResult) Close() error {
	if tagged == nil || tagged.handle == nil {
		return nil
	}
	return tagged.handle.close()
}

func (tagged *PppFloatCycleSlipTaggedResult) Equal(other *PppFloatCycleSlipTaggedResult) (bool, error) {
	if tagged == nil || tagged.handle == nil || other == nil || other.handle == nil {
		return false, ErrClosed
	}
	equal, err := pppPairEqual(tagged.handle, other.handle, func(left, right unsafe.Pointer, out *C.bool) C.enum_SidereonStatus {
		return C.sidereon_ppp_float_cycle_slip_tagged_result_equal((*C.SidereonPppFloatCycleSlipTaggedResult)(left), (*C.SidereonPppFloatCycleSlipTaggedResult)(right), out)
	})
	runtime.KeepAlive(tagged)
	runtime.KeepAlive(other)
	return equal, err
}

func (tagged *PppFloatCycleSlipTaggedResult) Epochs() (result [][]PppFloatCycleSlipTag, err error) {
	if tagged == nil || tagged.handle == nil {
		return nil, ErrClosed
	}
	err = pppRead(tagged.handle, func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonPppFloatCycleSlipTaggedResult)(pointer)
		var epochCount C.size_t
		if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_float_cycle_slip_tagged_result_epoch_count(handle, &epochCount))); statusErr != nil {
			return statusErr
		}
		epochs, countErr := pppCountLocked(epochCount, "PPP tagged float epoch count")
		if countErr != nil {
			return countErr
		}
		result = make([][]PppFloatCycleSlipTag, epochs)
		for epoch := range result {
			var info C.SidereonPppFloatCycleSlipTaggedEpochInfo
			if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_float_cycle_slip_tagged_result_epoch_info(handle, C.size_t(epoch), &info))); statusErr != nil {
				return statusErr
			}
			observations, countErr := pppCountLocked(info.observation_count, "PPP tagged float observation count")
			if countErr != nil {
				return countErr
			}
			rows := make([]PppFloatCycleSlipTag, observations)
			for observation := range rows {
				satellite, textErr := pppTextLocked("PPP tagged float satellite ID", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
					return C.sidereon_ppp_float_cycle_slip_tagged_result_satellite_id(handle, C.size_t(epoch), C.size_t(observation), out, n, w, r)
				})
				if textErr != nil {
					return textErr
				}
				ambiguity, textErr := pppTextLocked("PPP tagged float ambiguity ID", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
					return C.sidereon_ppp_float_cycle_slip_tagged_result_ambiguity_id(handle, C.size_t(epoch), C.size_t(observation), out, n, w, r)
				})
				if textErr != nil {
					return textErr
				}
				rows[observation] = PppFloatCycleSlipTag{SatelliteID: satellite, AmbiguityID: ambiguity}
			}
			result[epoch] = rows
		}
		return nil
	})
	runtime.KeepAlive(tagged)
	return result, err
}

func PppWideLanePrepOptionsNew(minEpochs int, toleranceCycles float64) (PppWideLanePrepOptions, error) {
	minimum, err := checkedNativeSize(minEpochs)
	if err != nil {
		return PppWideLanePrepOptions{}, err
	}
	var value C.SidereonPppWideLanePrepOptions
	if err := callStatus(func() uint32 {
		return uint32(C.sidereon_ppp_wide_lane_prep_options_new(minimum, C.double(toleranceCycles), &value))
	}); err != nil {
		return PppWideLanePrepOptions{}, err
	}
	count, err := checkedNativeCount(uint64(value.min_epochs))
	return PppWideLanePrepOptions{MinEpochs: count, ToleranceCycles: float64(value.tolerance_cycles)}, err
}

func releasePppWideLanePrepResult(pointer unsafe.Pointer) {
	withCThread(func() { C.sidereon_ppp_wide_lane_prep_result_free((*C.SidereonPppWideLanePrepResult)(pointer)) })
}

func PppPrepareWidelaneFixedEpochs(epochs []PppDualFrequencyEpoch, wideLane PppWideLanePrepOptions, policy uint32, options CycleSlipOptions) (*PppWideLanePrepResult, error) {
	if policy > PppPrepCycleSlipPolicySplitArcValue {
		return nil, invalidArgument("unknown PPP preparation cycle-slip policy")
	}
	var output *C.SidereonPppWideLanePrepResult
	err := withOptionalExactEpochs(pppDualFrequencyGapEpochs(epochs), nil, func(exact, _ []unsafe.Pointer) error {
		arena := &pppArena{}
		defer arena.close()
		rows, count, conversionErr := cPppCycleSlipEpochs(epochs, exact, arena)
		if conversionErr != nil {
			return conversionErr
		}
		minimum, conversionErr := checkedNativeSize(wideLane.MinEpochs)
		if conversionErr != nil {
			return conversionErr
		}
		cWideLane := C.SidereonPppWideLanePrepOptions{min_epochs: minimum, tolerance_cycles: C.double(wideLane.ToleranceCycles)}
		return statusErrorLocked(uint32(C.sidereon_ppp_prepare_widelane_fixed_epochs(rows, count, cWideLane, C.uint32_t(policy), cCycleSlipOptions(options), &output)))
	})
	if err != nil {
		if output != nil {
			releasePppWideLanePrepResult(unsafe.Pointer(output))
		}
		return nil, err
	}
	if output == nil {
		return nil, missingNativeHandle("PPP wide-lane preparation")
	}
	return &PppWideLanePrepResult{handle: newPositioningHandle(unsafe.Pointer(output), releasePppWideLanePrepResult)}, nil
}

func (prepared *PppWideLanePrepResult) Close() error {
	if prepared == nil || prepared.handle == nil {
		return nil
	}
	return prepared.handle.close()
}

func (prepared *PppWideLanePrepResult) Equal(other *PppWideLanePrepResult) (bool, error) {
	if prepared == nil || prepared.handle == nil || other == nil || other.handle == nil {
		return false, ErrClosed
	}
	equal, err := pppPairEqual(prepared.handle, other.handle, func(left, right unsafe.Pointer, out *C.bool) C.enum_SidereonStatus {
		return C.sidereon_ppp_wide_lane_prep_result_equal((*C.SidereonPppWideLanePrepResult)(left), (*C.SidereonPppWideLanePrepResult)(right), out)
	})
	runtime.KeepAlive(prepared)
	runtime.KeepAlive(other)
	return equal, err
}

type pppWideLaneTextCall func(*C.SidereonPppWideLanePrepResult, C.size_t, *C.uint8_t, C.size_t, *C.size_t, *C.size_t) C.enum_SidereonStatus

func pppWideLaneTextLocked(handle *C.SidereonPppWideLanePrepResult, index int, label string, call pppWideLaneTextCall) (string, error) {
	return pppTextLocked(label, func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return call(handle, C.size_t(index), out, n, w, r)
	})
}

func (prepared *PppWideLanePrepResult) Values() (result PppWideLanePrepValues, err error) {
	if prepared == nil || prepared.handle == nil {
		return result, ErrClosed
	}
	err = pppRead(prepared.handle, func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonPppWideLanePrepResult)(pointer)
		var info C.SidereonPppWideLanePrepResultInfo
		if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_wide_lane_prep_result_info(handle, &info))); statusErr != nil {
			return statusErr
		}
		counts := [6]int{}
		for index, value := range [6]C.size_t{info.epoch_count, info.wavelength_count, info.offset_count, info.wide_lane_count, info.dropped_satellite_count, info.split_arc_count} {
			count, countErr := pppCountLocked(value, "PPP wide-lane preparation count")
			if countErr != nil {
				return countErr
			}
			counts[index] = count
		}
		values := PppWideLanePrepValues{
			Epochs: make([]PppPreparedFloatEpoch, counts[0]), WavelengthsM: make([]PppFloatMapEntry, counts[1]), OffsetsM: make([]PppFloatMapEntry, counts[2]),
			WideLaneCycles: make([]PppWideLaneInteger, counts[3]), DroppedSatellites: make([]string, counts[4]), SplitArcs: make([]PppSplitArc, counts[5]),
		}
		for epoch := range values.Epochs {
			var epochInfo C.SidereonPppPreparedFloatEpochInfo
			if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_wide_lane_prep_result_epoch_info(handle, C.size_t(epoch), &epochInfo))); statusErr != nil {
				return statusErr
			}
			epochIndex, countErr := pppCountLocked(epochInfo.epoch_index, "PPP prepared epoch index")
			if countErr != nil {
				return countErr
			}
			observations, countErr := pppCountLocked(epochInfo.observation_count, "PPP prepared observation count")
			if countErr != nil {
				return countErr
			}
			row := PppPreparedFloatEpoch{EpochIndex: epochIndex, Observations: make([]PppPreparedFloatObservation, observations)}
			for observation := range row.Observations {
				var numbers C.SidereonPppPreparedFloatObservationInfo
				if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_wide_lane_prep_result_observation_info(handle, C.size_t(epoch), C.size_t(observation), &numbers))); statusErr != nil {
					return statusErr
				}
				satellite, textErr := pppTextLocked("PPP prepared satellite ID", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
					return C.sidereon_ppp_wide_lane_prep_result_observation_satellite_id(handle, C.size_t(epoch), C.size_t(observation), out, n, w, r)
				})
				if textErr != nil {
					return textErr
				}
				ambiguity, textErr := pppTextLocked("PPP prepared ambiguity ID", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
					return C.sidereon_ppp_wide_lane_prep_result_observation_ambiguity_id(handle, C.size_t(epoch), C.size_t(observation), out, n, w, r)
				})
				if textErr != nil {
					return textErr
				}
				row.Observations[observation] = PppPreparedFloatObservation{SatelliteID: satellite, AmbiguityID: ambiguity, CodeM: float64(numbers.code_m), PhaseM: float64(numbers.phase_m)}
			}
			values.Epochs[epoch] = row
		}
		for index := range values.WavelengthsM {
			key, textErr := pppWideLaneTextLocked(handle, index, "PPP narrow-lane wavelength key", func(h *C.SidereonPppWideLanePrepResult, i C.size_t, out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_ppp_wide_lane_prep_result_wavelength_key(h, i, out, n, w, r)
			})
			if textErr != nil {
				return textErr
			}
			var value C.double
			if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_wide_lane_prep_result_wavelength_m(handle, C.size_t(index), &value))); statusErr != nil {
				return statusErr
			}
			values.WavelengthsM[index] = PppFloatMapEntry{ID: key, Value: float64(value)}
		}
		for index := range values.OffsetsM {
			key, textErr := pppWideLaneTextLocked(handle, index, "PPP narrow-lane offset key", func(h *C.SidereonPppWideLanePrepResult, i C.size_t, out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_ppp_wide_lane_prep_result_offset_key(h, i, out, n, w, r)
			})
			if textErr != nil {
				return textErr
			}
			var value C.double
			if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_wide_lane_prep_result_offset_m(handle, C.size_t(index), &value))); statusErr != nil {
				return statusErr
			}
			values.OffsetsM[index] = PppFloatMapEntry{ID: key, Value: float64(value)}
		}
		for index := range values.WideLaneCycles {
			key, textErr := pppWideLaneTextLocked(handle, index, "PPP wide-lane key", func(h *C.SidereonPppWideLanePrepResult, i C.size_t, out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_ppp_wide_lane_prep_result_wide_lane_key(h, i, out, n, w, r)
			})
			if textErr != nil {
				return textErr
			}
			var value C.int64_t
			if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_wide_lane_prep_result_wide_lane_cycles(handle, C.size_t(index), &value))); statusErr != nil {
				return statusErr
			}
			values.WideLaneCycles[index] = PppWideLaneInteger{ID: key, Cycles: int64(value)}
		}
		for index := range values.DroppedSatellites {
			satellite, textErr := pppWideLaneTextLocked(handle, index, "PPP dropped satellite ID", func(h *C.SidereonPppWideLanePrepResult, i C.size_t, out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_ppp_wide_lane_prep_result_dropped_satellite(h, i, out, n, w, r)
			})
			if textErr != nil {
				return textErr
			}
			values.DroppedSatellites[index] = satellite
		}
		for index := range values.SplitArcs {
			var arc C.SidereonPppSplitArcInfo
			if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_wide_lane_prep_result_split_arc_info(handle, C.size_t(index), &arc))); statusErr != nil {
				return statusErr
			}
			satellite, textErr := pppWideLaneTextLocked(handle, index, "PPP split-arc satellite ID", func(h *C.SidereonPppWideLanePrepResult, i C.size_t, out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_ppp_wide_lane_prep_result_split_arc_satellite_id(h, i, out, n, w, r)
			})
			if textErr != nil {
				return textErr
			}
			ambiguity, textErr := pppWideLaneTextLocked(handle, index, "PPP split-arc ambiguity ID", func(h *C.SidereonPppWideLanePrepResult, i C.size_t, out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_ppp_wide_lane_prep_result_split_arc_ambiguity_id(h, i, out, n, w, r)
			})
			if textErr != nil {
				return textErr
			}
			start, countErr := pppCountLocked(arc.start_epoch_index, "PPP split-arc start epoch index")
			if countErr != nil {
				return countErr
			}
			end, countErr := pppCountLocked(arc.end_epoch_index, "PPP split-arc end epoch index")
			if countErr != nil {
				return countErr
			}
			samples, countErr := pppCountLocked(arc.n_epochs, "PPP split-arc sample count")
			if countErr != nil {
				return countErr
			}
			values.SplitArcs[index] = PppSplitArc{SatelliteID: satellite, AmbiguityID: ambiguity, StartEpochIndex: start, EndEpochIndex: end, EpochCount: samples}
		}
		result = values
		return nil
	})
	runtime.KeepAlive(prepared)
	return result, err
}
