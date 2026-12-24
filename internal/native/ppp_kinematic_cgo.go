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
	PppKinematicMotionHoldValue             = uint32(C.SIDEREON_PPP_KINEMATIC_MOTION_MODEL_KIND_HOLD)
	PppKinematicMotionConstantVelocityValue = uint32(C.SIDEREON_PPP_KINEMATIC_MOTION_MODEL_KIND_CONSTANT_VELOCITY)

	PppKinematicPositionRandomWalkValue             = uint32(C.SIDEREON_PPP_KINEMATIC_POSITION_PROCESS_NOISE_KIND_RANDOM_WALK)
	PppKinematicPositionWhiteNoiseAccelerationValue = uint32(C.SIDEREON_PPP_KINEMATIC_POSITION_PROCESS_NOISE_KIND_WHITE_NOISE_ACCELERATION)

	PppKinematicEpochUpdatedValue       = uint32(C.SIDEREON_PPP_KINEMATIC_EPOCH_STATUS_UPDATED)
	PppKinematicEpochPredictedOnlyValue = uint32(C.SIDEREON_PPP_KINEMATIC_EPOCH_STATUS_PREDICTED_ONLY)

	PppKinematicSolveErrorNoEphemerisValue        = uint32(C.SIDEREON_PPP_KINEMATIC_SOLVE_ERROR_KIND_NO_EPHEMERIS)
	PppKinematicSolveErrorSingularGeometryValue   = uint32(C.SIDEREON_PPP_KINEMATIC_SOLVE_ERROR_KIND_SINGULAR_GEOMETRY)
	PppKinematicSolveErrorInvalidSolveOptionValue = uint32(C.SIDEREON_PPP_KINEMATIC_SOLVE_ERROR_KIND_INVALID_SOLVE_OPTION)
	PppKinematicSolveErrorInvalidInputValue       = uint32(C.SIDEREON_PPP_KINEMATIC_SOLVE_ERROR_KIND_INVALID_INPUT)
	PppKinematicSolveErrorMissingCorrectionValue  = uint32(C.SIDEREON_PPP_KINEMATIC_SOLVE_ERROR_KIND_MISSING_CORRECTION)
	PppKinematicSolveErrorUT1OutsideCoverageValue = uint32(C.SIDEREON_PPP_KINEMATIC_SOLVE_ERROR_KIND_UT1_OUTSIDE_COVERAGE)
)

type PppKinematicMotionModel struct {
	Kind       uint32
	VelocityMS [3]float64
}

type PppKinematicPositionProcessNoise struct {
	Kind            uint32
	SpectralDensity float64
}

type PppKinematicProcessNoise struct {
	Position         PppKinematicPositionProcessNoise
	ClockWhiteM2S    float64
	ZTDRandomWalkM2S float64
	AmbiguityHoldM2S float64
}

type PppKinematicConfigInfo struct {
	Motion                        PppKinematicMotionModel
	ProcessNoise                  PppKinematicProcessNoise
	NewAmbiguityVarianceM2        float64
	Weights                       PppMeasurementWeights
	TropoEnabled                  bool
	EstimateZTD                   bool
	EstimateTropoGradients        bool
	InitialCovarianceElementCount int
}

type PppKinematicStateValues struct {
	PositionM    [3]float64
	ClockM       float64
	ZTDResidualM float64
	Ambiguities  []PppFloatMapEntry
	Dimension    int
	CovarianceM2 []float64
}

type PppKinematicUpdateSummaryValues struct {
	InnovationRMSM       float64
	UsedSatellites       []string
	SSRBiasExclusions    []PppSsrBiasExclusion
	UnplacedObservations []PppUnplacedObservationV2
}

type PppKinematicEpochSolution struct {
	PositionM            [3]float64
	ClockM               float64
	ZTDResidualM         float64
	PositionCovarianceM2 [3][3]float64
	InnovationRMSM       float64
	Status               uint32
	Ambiguities          []PppFloatMapEntry
	UsedSatellites       []string
	SSRBiasExclusions    []PppSsrBiasExclusion
	UnplacedObservations []PppUnplacedObservationV2
}

type PppKinematicConfig struct {
	_      noCopy
	handle *positioningHandle
}

type PppKinematicState struct {
	_      noCopy
	handle *positioningHandle
}

type PppKinematicUpdateSummary struct {
	_      noCopy
	handle *positioningHandle
}

type PppKinematicResult struct {
	_      noCopy
	handle *positioningHandle
}

func pppKinematicMotionFromC(value C.SidereonPppKinematicMotionModel) PppKinematicMotionModel {
	return PppKinematicMotionModel{Kind: uint32(value.kind), VelocityMS: [3]float64{float64(value.velocity_m_s[0]), float64(value.velocity_m_s[1]), float64(value.velocity_m_s[2])}}
}

func pppKinematicNoiseFromC(value C.SidereonPppKinematicProcessNoise) PppKinematicProcessNoise {
	return PppKinematicProcessNoise{
		Position:      PppKinematicPositionProcessNoise{Kind: uint32(value.position.kind), SpectralDensity: float64(value.position.spectral_density)},
		ClockWhiteM2S: float64(value.clock_white_m2_s), ZTDRandomWalkM2S: float64(value.ztd_random_walk_m2_s), AmbiguityHoldM2S: float64(value.ambiguity_hold_m2_s),
	}
}

func pppSsrBiasExclusionFromC(row C.SidereonPppSsrBiasExclusion) (PppSsrBiasExclusion, error) {
	index, err := sizeTToInt(row.epoch_index, "PPP SSR-bias exclusion epoch index")
	if err != nil {
		return PppSsrBiasExclusion{}, err
	}
	return PppSsrBiasExclusion{EpochIndex: index, SatelliteID: C.GoString(&row.satellite_id.bytes[0]), AmbiguityID: C.GoString(&row.ambiguity_id.bytes[0]), CodeBiasMissing: bool(row.code_bias_missing), PhaseBiasMissing: bool(row.phase_bias_missing), TransmitTimeFailure: pppTransmitTimeFailureFromC(row.transmit_time_failure), Application: pppSsrApplicationFromC(row.application)}, nil
}

func pppUnplacedObservationV2FromC(row C.SidereonPppUnplacedObservationV2) (PppUnplacedObservationV2, error) {
	index, err := sizeTToInt(row.epoch_index, "PPP unplaced-observation epoch index")
	if err != nil {
		return PppUnplacedObservationV2{}, err
	}
	reason := uint32(row.reason)
	if reason != PPPUnplacedObservationCodeNotPositiveValue && reason != PPPUnplacedObservationSsrCorrectionExceedsLimitValue && reason != PPPUnplacedObservationUnknownValue {
		return PppUnplacedObservationV2{}, invalidArgument("invalid PPP unplaced-observation reason")
	}
	return PppUnplacedObservationV2{EpochIndex: index, SatelliteID: C.GoString(&row.satellite_id.bytes[0]), AmbiguityID: C.GoString(&row.ambiguity_id.bytes[0]), Reason: reason, UnknownVariant: C.GoString(&row.unknown_variant[0]), HasSize: bool(row.has_size), OrbitM: float64(row.orbit_m), ClockM: float64(row.clock_m)}, nil
}

func releasePppKinematicConfig(pointer unsafe.Pointer) {
	withCThread(func() { C.sidereon_ppp_kinematic_config_free((*C.SidereonPppKinematicConfig)(pointer)) })
}

func releasePppKinematicState(pointer unsafe.Pointer) {
	withCThread(func() { C.sidereon_ppp_kinematic_state_free((*C.SidereonPppKinematicState)(pointer)) })
}

func releasePppKinematicUpdateSummary(pointer unsafe.Pointer) {
	withCThread(func() {
		C.sidereon_ppp_kinematic_update_summary_free((*C.SidereonPppKinematicUpdateSummary)(pointer))
	})
}

func releasePppKinematicResult(pointer unsafe.Pointer) {
	withCThread(func() { C.sidereon_ppp_kinematic_result_free((*C.SidereonPppKinematicResult)(pointer)) })
}

func newPppKinematicState(output *C.SidereonPppKinematicState, err error) (*PppKinematicState, error) {
	if err != nil {
		if output != nil {
			releasePppKinematicState(unsafe.Pointer(output))
		}
		return nil, err
	}
	if output == nil {
		return nil, missingNativeHandle("PPP kinematic state")
	}
	return &PppKinematicState{handle: newPositioningHandle(unsafe.Pointer(output), releasePppKinematicState)}, nil
}

func PppKinematicSolveErrorText(kind uint32) (string, error) {
	if kind > PppKinematicSolveErrorUT1OutsideCoverageValue {
		return "", invalidArgument("unknown PPP kinematic solve error kind")
	}
	var text string
	err := withCThreadError(func() (err error) {
		text, err = pppTextLocked("PPP kinematic solve error text", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_ppp_kinematic_solve_error_text(C.enum_SidereonPppKinematicSolveErrorKind(kind), out, n, w, r)
		})
		return err
	})
	return text, err
}

func PppKinematicConfigDefault() (*PppKinematicConfig, error) {
	var output *C.SidereonPppKinematicConfig
	if err := callStatus(func() uint32 { return uint32(C.sidereon_ppp_kinematic_config_default(&output)) }); err != nil {
		if output != nil {
			releasePppKinematicConfig(unsafe.Pointer(output))
		}
		return nil, err
	}
	if output == nil {
		return nil, missingNativeHandle("PPP kinematic configuration")
	}
	return &PppKinematicConfig{handle: newPositioningHandle(unsafe.Pointer(output), releasePppKinematicConfig)}, nil
}

func (config *PppKinematicConfig) Close() error {
	if config == nil || config.handle == nil {
		return nil
	}
	return config.handle.close()
}

func (config *PppKinematicConfig) Equal(other *PppKinematicConfig) (bool, error) {
	if config == nil || config.handle == nil || other == nil || other.handle == nil {
		return false, ErrClosed
	}
	equal, err := pppPairEqual(config.handle, other.handle, func(left, right unsafe.Pointer, out *C.bool) C.enum_SidereonStatus {
		return C.sidereon_ppp_kinematic_config_equal((*C.SidereonPppKinematicConfig)(left), (*C.SidereonPppKinematicConfig)(right), out)
	})
	runtime.KeepAlive(config)
	runtime.KeepAlive(other)
	return equal, err
}

func (config *PppKinematicConfig) Info() (result PppKinematicConfigInfo, err error) {
	if config == nil || config.handle == nil {
		return result, ErrClosed
	}
	err = pppRead(config.handle, func(pointer unsafe.Pointer) error {
		var info C.SidereonPppKinematicConfigInfo
		if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_kinematic_config_info((*C.SidereonPppKinematicConfig)(pointer), &info))); statusErr != nil {
			return statusErr
		}
		count, countErr := pppCountLocked(info.initial_covariance_element_count, "PPP kinematic initial covariance element count")
		if countErr != nil {
			return countErr
		}
		result = PppKinematicConfigInfo{
			Motion: pppKinematicMotionFromC(info.motion), ProcessNoise: pppKinematicNoiseFromC(info.process_noise),
			NewAmbiguityVarianceM2: float64(info.new_ambiguity_variance_m2),
			Weights:                PppMeasurementWeights{Code: float64(info.weights.code), Phase: float64(info.weights.phase), ElevationWeighting: bool(info.weights.elevation_weighting)},
			TropoEnabled:           bool(info.tropo_enabled), EstimateZTD: bool(info.estimate_ztd), EstimateTropoGradients: bool(info.estimate_tropo_gradients),
			InitialCovarianceElementCount: count,
		}
		return nil
	})
	runtime.KeepAlive(config)
	return result, err
}

// InitialState returns a new handle to the configured initial state.
func (config *PppKinematicConfig) InitialState() (*PppKinematicState, error) {
	if config == nil || config.handle == nil {
		return nil, ErrClosed
	}
	var output *C.SidereonPppKinematicState
	err := pppRead(config.handle, func(pointer unsafe.Pointer) error {
		return statusErrorLocked(uint32(C.sidereon_ppp_kinematic_config_initial_state((*C.SidereonPppKinematicConfig)(pointer), &output)))
	})
	runtime.KeepAlive(config)
	return newPppKinematicState(output, err)
}

func (config *PppKinematicConfig) SetDynamics(motion PppKinematicMotionModel, noise PppKinematicProcessNoise, newAmbiguityVarianceM2 float64) error {
	if config == nil || config.handle == nil {
		return ErrClosed
	}
	cMotion := C.SidereonPppKinematicMotionModel{kind: C.uint32_t(motion.Kind)}
	for axis, value := range motion.VelocityMS {
		cMotion.velocity_m_s[axis] = C.double(value)
	}
	cNoise := C.SidereonPppKinematicProcessNoise{
		position:         C.SidereonPppKinematicPositionProcessNoise{kind: C.uint32_t(noise.Position.Kind), spectral_density: C.double(noise.Position.SpectralDensity)},
		clock_white_m2_s: C.double(noise.ClockWhiteM2S), ztd_random_walk_m2_s: C.double(noise.ZTDRandomWalkM2S), ambiguity_hold_m2_s: C.double(noise.AmbiguityHoldM2S),
	}
	err := pppMutate(config.handle, func(pointer unsafe.Pointer) error {
		return statusErrorLocked(uint32(C.sidereon_ppp_kinematic_config_set_dynamics((*C.SidereonPppKinematicConfig)(pointer), cMotion, cNoise, C.double(newAmbiguityVarianceM2))))
	})
	runtime.KeepAlive(config)
	return err
}

func (config *PppKinematicConfig) SetInitialState(state *PppKinematicState) error {
	if config == nil || config.handle == nil || state == nil || state.handle == nil {
		return ErrClosed
	}
	inputs := []nativeHandleInput{{positioning: config.handle, exclusive: true}, {positioning: state.handle}}
	err := withNativeHandles(inputs, func(pointers []unsafe.Pointer) error {
		return withCThreadError(func() error {
			return statusErrorLocked(uint32(C.sidereon_ppp_kinematic_config_set_initial_state((*C.SidereonPppKinematicConfig)(pointers[0]), (*C.SidereonPppKinematicState)(pointers[1]))))
		})
	})
	runtime.KeepAlive(config)
	runtime.KeepAlive(state)
	return err
}

// SetMeasurementConfig copies the weights, troposphere and correction inputs
// of a float configuration, and its correction lookup if it has one. The
// initial float state is not read.
func (config *PppKinematicConfig) SetMeasurementConfig(input PppFloatConfig) error {
	return config.set(input.CorrectionLookup, func(pointer *C.SidereonPppKinematicConfig, tables *C.SidereonPppCorrectionLookup) error {
		arena := &pppArena{}
		defer arena.close()
		cInput, err := cPppFloatConfig(input, arena, false)
		if err != nil {
			return err
		}
		if err := statusErrorLocked(uint32(C.sidereon_ppp_kinematic_config_set_measurement_config(pointer, &cInput))); err != nil || tables == nil {
			return err
		}
		return statusErrorLocked(uint32(C.sidereon_ppp_kinematic_config_set_correction_lookup(pointer, tables)))
	})
}

// SetCorrectionLookup copies the correction tables; nil removes them.
func (config *PppKinematicConfig) SetCorrectionLookup(lookup *PppCorrectionLookup) error {
	return config.set(lookup, func(pointer *C.SidereonPppKinematicConfig, tables *C.SidereonPppCorrectionLookup) error {
		return statusErrorLocked(uint32(C.sidereon_ppp_kinematic_config_set_correction_lookup(pointer, tables)))
	})
}

func (config *PppKinematicConfig) set(lookup *PppCorrectionLookup, fn func(*C.SidereonPppKinematicConfig, *C.SidereonPppCorrectionLookup) error) error {
	if config == nil || config.handle == nil || lookup != nil && lookup.handle == nil {
		return ErrClosed
	}
	inputs := []nativeHandleInput{{positioning: config.handle, exclusive: true}}
	if lookup != nil {
		inputs = append(inputs, nativeHandleInput{positioning: lookup.handle})
	}
	err := withNativeHandles(inputs, func(pointers []unsafe.Pointer) error {
		return withCThreadError(func() error {
			var tables *C.SidereonPppCorrectionLookup
			if lookup != nil {
				tables = (*C.SidereonPppCorrectionLookup)(pointers[1])
			}
			return fn((*C.SidereonPppKinematicConfig)(pointers[0]), tables)
		})
	})
	runtime.KeepAlive(config)
	runtime.KeepAlive(lookup)
	return err
}

func PppKinematicStateDefault() (*PppKinematicState, error) {
	var output *C.SidereonPppKinematicState
	err := callStatus(func() uint32 { return uint32(C.sidereon_ppp_kinematic_state_default(&output)) })
	return newPppKinematicState(output, err)
}

func NewPppKinematicState(positionM [3]float64, clockM, ztdResidualM float64, ambiguities []PppFloatMapEntry, covarianceM2 []float64) (*PppKinematicState, error) {
	var output *C.SidereonPppKinematicState
	err := withCThreadError(func() error {
		arena := &pppArena{}
		defer arena.close()
		ambiguityCount, countErr := checkedNativeSize(len(ambiguities))
		if countErr != nil {
			return countErr
		}
		covarianceCount, countErr := checkedNativeSize(len(covarianceM2))
		if countErr != nil {
			return countErr
		}
		memory, allocationErr := arena.malloc(len(ambiguities), unsafe.Sizeof(C.SidereonPppKinematicAmbiguity{}), "PPP kinematic ambiguities")
		if allocationErr != nil {
			return allocationErr
		}
		rows := unsafe.Slice((*C.SidereonPppKinematicAmbiguity)(memory), len(ambiguities))
		for index, ambiguity := range ambiguities {
			id, conversionErr := arena.cstring(ambiguity.ID, "PPP kinematic ambiguity ID")
			if conversionErr != nil {
				return conversionErr
			}
			rows[index] = C.SidereonPppKinematicAmbiguity{ambiguity_id: id, value_m: C.double(ambiguity.Value)}
		}
		covariance, allocationErr := arena.malloc(len(covarianceM2), unsafe.Sizeof(C.double(0)), "PPP kinematic covariance")
		if allocationErr != nil {
			return allocationErr
		}
		copy(unsafe.Slice((*float64)(covariance), len(covarianceM2)), covarianceM2)
		position := [3]C.double{C.double(positionM[0]), C.double(positionM[1]), C.double(positionM[2])}
		return statusErrorLocked(uint32(C.sidereon_ppp_kinematic_state_new(&position[0], C.double(clockM), C.double(ztdResidualM), (*C.SidereonPppKinematicAmbiguity)(memory), ambiguityCount, (*C.double)(covariance), covarianceCount, &output)))
	})
	return newPppKinematicState(output, err)
}

func (state *PppKinematicState) Close() error {
	if state == nil || state.handle == nil {
		return nil
	}
	return state.handle.close()
}

func (state *PppKinematicState) Equal(other *PppKinematicState) (bool, error) {
	if state == nil || state.handle == nil || other == nil || other.handle == nil {
		return false, ErrClosed
	}
	equal, err := pppPairEqual(state.handle, other.handle, func(left, right unsafe.Pointer, out *C.bool) C.enum_SidereonStatus {
		return C.sidereon_ppp_kinematic_state_equal((*C.SidereonPppKinematicState)(left), (*C.SidereonPppKinematicState)(right), out)
	})
	runtime.KeepAlive(state)
	runtime.KeepAlive(other)
	return equal, err
}

func (state *PppKinematicState) Values() (result PppKinematicStateValues, err error) {
	if state == nil || state.handle == nil {
		return result, ErrClosed
	}
	err = pppRead(state.handle, func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonPppKinematicState)(pointer)
		var info C.SidereonPppKinematicStateInfo
		if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_kinematic_state_info(handle, &info))); statusErr != nil {
			return statusErr
		}
		ambiguities, countErr := pppCountLocked(info.ambiguity_count, "PPP kinematic ambiguity count")
		if countErr != nil {
			return countErr
		}
		dimension, countErr := pppCountLocked(info.dimension, "PPP kinematic state dimension")
		if countErr != nil {
			return countErr
		}
		elements, countErr := pppCountLocked(info.covariance_element_count, "PPP kinematic covariance element count")
		if countErr != nil {
			return countErr
		}
		out := PppKinematicStateValues{
			PositionM: [3]float64{float64(info.position_m[0]), float64(info.position_m[1]), float64(info.position_m[2])},
			ClockM:    float64(info.clock_m), ZTDResidualM: float64(info.ztd_residual_m),
			Ambiguities: make([]PppFloatMapEntry, ambiguities), Dimension: dimension,
		}
		for index := range out.Ambiguities {
			id, textErr := pppTextLocked("PPP kinematic ambiguity ID", func(buffer *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_ppp_kinematic_state_ambiguity_id(handle, C.size_t(index), buffer, n, w, r)
			})
			if textErr != nil {
				return textErr
			}
			var value C.double
			if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_kinematic_state_ambiguity_m(handle, C.size_t(index), &value))); statusErr != nil {
				return statusErr
			}
			out.Ambiguities[index] = PppFloatMapEntry{ID: id, Value: float64(value)}
		}
		var written, required C.size_t
		if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_kinematic_state_covariance(handle, nil, 0, &written, &required))); statusErr != nil {
			return statusErr
		}
		count, countErr := validateNativeQuery("PPP kinematic covariance", uint64(written), uint64(required))
		if countErr != nil {
			return countErr
		}
		if count != elements {
			return invalidArgument("native PPP kinematic covariance size disagrees with the state")
		}
		if _, sizeErr := checkedNativeAllocationSize(count, unsafe.Sizeof(C.double(0))); sizeErr != nil {
			return sizeErr
		}
		covariance := make([]C.double, count)
		var buffer *C.double
		if count != 0 {
			buffer = &covariance[0]
		}
		written, required = 0, 0
		if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_kinematic_state_covariance(handle, buffer, C.size_t(count), &written, &required))); statusErr != nil {
			return statusErr
		}
		actual, countErr := validateTwoPassCounts("PPP kinematic covariance", count, count, uint64(written), uint64(required))
		if countErr != nil {
			return countErr
		}
		out.CovarianceM2 = make([]float64, actual)
		for index := range out.CovarianceM2 {
			out.CovarianceM2[index] = float64(covariance[index])
		}
		result = out
		return nil
	})
	runtime.KeepAlive(state)
	return result, err
}

func PppPredictKinematicState(state *PppKinematicState, dtS float64, activeAmbiguityIDs []string, config *PppKinematicConfig) error {
	if state == nil || state.handle == nil || config == nil || config.handle == nil {
		return ErrClosed
	}
	inputs := []nativeHandleInput{{positioning: state.handle, exclusive: true}, {positioning: config.handle}}
	err := withNativeHandles(inputs, func(pointers []unsafe.Pointer) error {
		return withCThreadError(func() error {
			arena := &pppArena{}
			defer arena.close()
			count, countErr := checkedNativeSize(len(activeAmbiguityIDs))
			if countErr != nil {
				return countErr
			}
			memory, allocationErr := arena.malloc(len(activeAmbiguityIDs), unsafe.Sizeof((*C.char)(nil)), "PPP kinematic active ambiguity IDs")
			if allocationErr != nil {
				return allocationErr
			}
			ids := unsafe.Slice((**C.char)(memory), len(activeAmbiguityIDs))
			for index, id := range activeAmbiguityIDs {
				text, conversionErr := arena.cstring(id, "PPP kinematic active ambiguity ID")
				if conversionErr != nil {
					return conversionErr
				}
				ids[index] = text
			}
			return statusErrorLocked(uint32(C.sidereon_ppp_predict_kinematic_state((*C.SidereonPppKinematicState)(pointers[0]), C.double(dtS), (**C.char)(memory), count, (*C.SidereonPppKinematicConfig)(pointers[1]))))
		})
	})
	runtime.KeepAlive(state)
	runtime.KeepAlive(config)
	return err
}

func PppCorrectKinematicState(sp3 *SP3, epochIndex int, epoch PppEpoch, state *PppKinematicState, config *PppKinematicConfig) (*PppKinematicUpdateSummary, error) {
	if sp3 == nil || sp3.handle == nil || state == nil || state.handle == nil || config == nil || config.handle == nil {
		return nil, ErrClosed
	}
	position, err := checkedNativeSize(epochIndex)
	if err != nil {
		return nil, err
	}
	var output *C.SidereonPppKinematicUpdateSummary
	inputs := []nativeHandleInput{{positioning: sp3.handle}, {positioning: state.handle, exclusive: true}, {positioning: config.handle}}
	err = withNativeHandles(inputs, func(pointers []unsafe.Pointer) error {
		return withCThreadError(func() error {
			arena := &pppArena{}
			defer arena.close()
			epochs, _, conversionErr := cPppEpochs([]PppEpoch{epoch}, arena)
			if conversionErr != nil {
				return conversionErr
			}
			return statusErrorLocked(uint32(C.sidereon_ppp_correct_kinematic_state((*C.SidereonSp3)(pointers[0]), position, epochs, (*C.SidereonPppKinematicState)(pointers[1]), (*C.SidereonPppKinematicConfig)(pointers[2]), &output)))
		})
	})
	runtime.KeepAlive(sp3)
	runtime.KeepAlive(state)
	runtime.KeepAlive(config)
	if err != nil {
		if output != nil {
			releasePppKinematicUpdateSummary(unsafe.Pointer(output))
		}
		return nil, err
	}
	if output == nil {
		return nil, missingNativeHandle("PPP kinematic update summary")
	}
	return &PppKinematicUpdateSummary{handle: newPositioningHandle(unsafe.Pointer(output), releasePppKinematicUpdateSummary)}, nil
}

func (summary *PppKinematicUpdateSummary) Close() error {
	if summary == nil || summary.handle == nil {
		return nil
	}
	return summary.handle.close()
}

func (summary *PppKinematicUpdateSummary) Equal(other *PppKinematicUpdateSummary) (bool, error) {
	if summary == nil || summary.handle == nil || other == nil || other.handle == nil {
		return false, ErrClosed
	}
	equal, err := pppPairEqual(summary.handle, other.handle, func(left, right unsafe.Pointer, out *C.bool) C.enum_SidereonStatus {
		return C.sidereon_ppp_kinematic_update_summary_equal((*C.SidereonPppKinematicUpdateSummary)(left), (*C.SidereonPppKinematicUpdateSummary)(right), out)
	})
	runtime.KeepAlive(summary)
	runtime.KeepAlive(other)
	return equal, err
}

func (summary *PppKinematicUpdateSummary) Values() (result PppKinematicUpdateSummaryValues, err error) {
	if summary == nil || summary.handle == nil {
		return result, ErrClosed
	}
	err = pppRead(summary.handle, func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonPppKinematicUpdateSummary)(pointer)
		var info C.SidereonPppKinematicUpdateSummaryInfo
		if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_kinematic_update_summary_info(handle, &info))); statusErr != nil {
			return statusErr
		}
		used, countErr := pppCountLocked(info.used_satellite_count, "PPP kinematic used satellite count")
		if countErr != nil {
			return countErr
		}
		exclusions, countErr := pppCountLocked(info.ssr_bias_exclusion_count, "PPP kinematic SSR-bias exclusion count")
		if countErr != nil {
			return countErr
		}
		unplaced, countErr := pppCountLocked(info.unplaced_observation_count, "PPP kinematic unplaced observation count")
		if countErr != nil {
			return countErr
		}
		out := PppKinematicUpdateSummaryValues{InnovationRMSM: float64(info.innovation_rms_m), UsedSatellites: make([]string, used), SSRBiasExclusions: make([]PppSsrBiasExclusion, exclusions), UnplacedObservations: make([]PppUnplacedObservationV2, unplaced)}
		for index := range out.UsedSatellites {
			satellite, textErr := pppTextLocked("PPP kinematic used satellite ID", func(buffer *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_ppp_kinematic_update_summary_used_satellite(handle, C.size_t(index), buffer, n, w, r)
			})
			if textErr != nil {
				return textErr
			}
			out.UsedSatellites[index] = satellite
		}
		for index := range out.SSRBiasExclusions {
			var row C.SidereonPppSsrBiasExclusion
			if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_kinematic_update_summary_ssr_bias_exclusion(handle, C.size_t(index), &row))); statusErr != nil {
				return statusErr
			}
			value, conversionErr := pppSsrBiasExclusionFromC(row)
			if conversionErr != nil {
				return conversionErr
			}
			out.SSRBiasExclusions[index] = value
		}
		for index := range out.UnplacedObservations {
			var row C.SidereonPppUnplacedObservationV2
			if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_kinematic_update_summary_unplaced_observation(handle, C.size_t(index), &row))); statusErr != nil {
				return statusErr
			}
			value, conversionErr := pppUnplacedObservationV2FromC(row)
			if conversionErr != nil {
				return conversionErr
			}
			out.UnplacedObservations[index] = value
		}
		result = out
		return nil
	})
	runtime.KeepAlive(summary)
	return result, err
}

func PppSolveKinematic(sp3 *SP3, epochs []PppEpoch, config *PppKinematicConfig) (*PppKinematicResult, error) {
	if sp3 == nil || sp3.handle == nil || config == nil || config.handle == nil {
		return nil, ErrClosed
	}
	var output *C.SidereonPppKinematicResult
	inputs := []nativeHandleInput{{positioning: sp3.handle}, {positioning: config.handle}}
	err := withNativeHandles(inputs, func(pointers []unsafe.Pointer) error {
		return withCThreadError(func() error {
			arena := &pppArena{}
			defer arena.close()
			rows, count, conversionErr := cPppEpochs(epochs, arena)
			if conversionErr != nil {
				return conversionErr
			}
			return statusErrorLocked(uint32(C.sidereon_ppp_solve_kinematic_ppp((*C.SidereonSp3)(pointers[0]), rows, count, (*C.SidereonPppKinematicConfig)(pointers[1]), &output)))
		})
	})
	runtime.KeepAlive(sp3)
	runtime.KeepAlive(config)
	if err != nil {
		if output != nil {
			releasePppKinematicResult(unsafe.Pointer(output))
		}
		return nil, err
	}
	if output == nil {
		return nil, missingNativeHandle("PPP kinematic result")
	}
	return &PppKinematicResult{handle: newPositioningHandle(unsafe.Pointer(output), releasePppKinematicResult)}, nil
}

func (result *PppKinematicResult) Close() error {
	if result == nil || result.handle == nil {
		return nil
	}
	return result.handle.close()
}

func (result *PppKinematicResult) Equal(other *PppKinematicResult) (bool, error) {
	if result == nil || result.handle == nil || other == nil || other.handle == nil {
		return false, ErrClosed
	}
	equal, err := pppPairEqual(result.handle, other.handle, func(left, right unsafe.Pointer, out *C.bool) C.enum_SidereonStatus {
		return C.sidereon_ppp_kinematic_result_equal((*C.SidereonPppKinematicResult)(left), (*C.SidereonPppKinematicResult)(right), out)
	})
	runtime.KeepAlive(result)
	runtime.KeepAlive(other)
	return equal, err
}

func (result *PppKinematicResult) Epochs() (solutions []PppKinematicEpochSolution, err error) {
	if result == nil || result.handle == nil {
		return nil, ErrClosed
	}
	err = pppRead(result.handle, func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonPppKinematicResult)(pointer)
		var epochCount C.size_t
		if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_kinematic_result_epoch_count(handle, &epochCount))); statusErr != nil {
			return statusErr
		}
		epochs, countErr := pppCountLocked(epochCount, "PPP kinematic epoch count")
		if countErr != nil {
			return countErr
		}
		out := make([]PppKinematicEpochSolution, epochs)
		for epoch := range out {
			position := C.size_t(epoch)
			var info C.SidereonPppKinematicEpochSolutionInfo
			if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_kinematic_result_epoch_info(handle, position, &info))); statusErr != nil {
				return statusErr
			}
			status := uint32(info.status)
			if status != PppKinematicEpochUpdatedValue && status != PppKinematicEpochPredictedOnlyValue {
				return invalidArgument("invalid PPP kinematic epoch status")
			}
			counts := [4]int{}
			for index, value := range [4]C.size_t{info.ambiguity_count, info.used_satellite_count, info.ssr_bias_exclusion_count, info.unplaced_observation_count} {
				count, countErr := pppCountLocked(value, "PPP kinematic epoch count")
				if countErr != nil {
					return countErr
				}
				counts[index] = count
			}
			row := PppKinematicEpochSolution{
				PositionM: [3]float64{float64(info.position_m[0]), float64(info.position_m[1]), float64(info.position_m[2])},
				ClockM:    float64(info.clock_m), ZTDResidualM: float64(info.ztd_residual_m), InnovationRMSM: float64(info.innovation_rms_m), Status: status,
				Ambiguities: make([]PppFloatMapEntry, counts[0]), UsedSatellites: make([]string, counts[1]),
				SSRBiasExclusions: make([]PppSsrBiasExclusion, counts[2]), UnplacedObservations: make([]PppUnplacedObservationV2, counts[3]),
			}
			for i := range 3 {
				for j := range 3 {
					row.PositionCovarianceM2[i][j] = float64(info.position_covariance_m2[i][j])
				}
			}
			for index := range row.Ambiguities {
				id, textErr := pppTextLocked("PPP kinematic epoch ambiguity ID", func(buffer *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
					return C.sidereon_ppp_kinematic_result_ambiguity_id(handle, position, C.size_t(index), buffer, n, w, r)
				})
				if textErr != nil {
					return textErr
				}
				var value C.double
				if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_kinematic_result_ambiguity_m(handle, position, C.size_t(index), &value))); statusErr != nil {
					return statusErr
				}
				row.Ambiguities[index] = PppFloatMapEntry{ID: id, Value: float64(value)}
			}
			for index := range row.UsedSatellites {
				satellite, textErr := pppTextLocked("PPP kinematic epoch used satellite ID", func(buffer *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
					return C.sidereon_ppp_kinematic_result_used_satellite(handle, position, C.size_t(index), buffer, n, w, r)
				})
				if textErr != nil {
					return textErr
				}
				row.UsedSatellites[index] = satellite
			}
			for index := range row.SSRBiasExclusions {
				var exclusion C.SidereonPppSsrBiasExclusion
				if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_kinematic_result_ssr_bias_exclusion(handle, position, C.size_t(index), &exclusion))); statusErr != nil {
					return statusErr
				}
				value, conversionErr := pppSsrBiasExclusionFromC(exclusion)
				if conversionErr != nil {
					return conversionErr
				}
				row.SSRBiasExclusions[index] = value
			}
			for index := range row.UnplacedObservations {
				var unplaced C.SidereonPppUnplacedObservationV2
				if statusErr := statusErrorLocked(uint32(C.sidereon_ppp_kinematic_result_unplaced_observation(handle, position, C.size_t(index), &unplaced))); statusErr != nil {
					return statusErr
				}
				value, conversionErr := pppUnplacedObservationV2FromC(unplaced)
				if conversionErr != nil {
					return conversionErr
				}
				row.UnplacedObservations[index] = value
			}
			out[epoch] = row
		}
		solutions = out
		return nil
	})
	runtime.KeepAlive(result)
	return solutions, err
}
