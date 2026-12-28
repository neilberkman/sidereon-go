//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
#include <stdlib.h>
enum SidereonStatus sidereon_spp_solution_rejected_sats_v2(const struct SidereonSppSolution *, SidereonSppRejectedSatV2 *, size_t, size_t *, size_t *);
*/
import "C"

import (
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"sync/atomic"
	"unsafe"
)

// SppInputsV2 is a Go-owned description of the V2 input graph. The C graph is
// materialized by each call and is never retained by C after that call.
type SppInputsV2 struct {
	Base            SPPConfig
	Models          NativeSPPModelOptions
	BeidouEnabled   bool
	BeidouAlpha     [4]float64
	BeidouBeta      [4]float64
	RobustEnabled   bool
	Robust          NativeSPPRobustConfig
	Policy          NativeSPPSolvePolicy
	GlonassChannels []NativeGlonassChannel
}

type NativeGlonassChannel struct {
	Slot    uint8
	Channel int8
}

type NativeSPPValidationOptions struct {
	MaxGDOPEnabled                                                              bool
	MaxGDOP                                                                     float64
	MaxPDOPEnabled                                                              bool
	MaxPDOP, MinPlausibleRadiusM, MaxPlausibleRadiusM, MaxConvergedResidualRMSM float64
}

type NativeSPPSolvePolicy struct {
	UseValidationOptions bool
	Validation           NativeSPPValidationOptions
	CoarseSearchEnabled  bool
	CoarseSearchSeeds    int
}

type NativeRinexSPPOptions struct {
	Ionosphere, Troposphere, InitialGuessEnabled bool
	InitialGuess                                 [4]float64
	PressureHPA, TemperatureK, RelativeHumidity  float64
	RobustEnabled                                bool
	Robust                                       NativeSPPRobustConfig
	Models                                       NativeSPPModelOptions
}

type NativeRinexSPPEpoch struct {
	Index, ObservationCount int
	Epoch                   NativeCalendarEpoch
}

type NativeSPPRejectedSatellite struct {
	SatelliteID string
	Reason      uint32
}

type NativeSPPRejectedSatelliteV2 struct {
	SatelliteID    string
	Reason         uint32
	HasSize        bool
	OrbitM, ClockM float64
}

type NativeSPPSystemClock struct {
	System    uint32
	ReceiverS float64
}

type NativeSPPSystemTDOP struct {
	System uint32
	TDOP   float64
}

type SppSolutionHandle struct {
	_      noCopy
	handle *surfaceHandle
}

// RinexSPPInputs owns a native SidereonRinexSppInputs handle. The grids of its epochs are
// in the same memory, which release frees when the last owner is closed.
type RinexSPPInputs struct {
	_       noCopy
	handle  *surfaceHandle
	owners  *atomic.Int64
	release func()
}

type RinexSPPSolutions struct {
	_      noCopy
	handle *surfaceHandle
}

type SPPBatch struct {
	_      noCopy
	handle *surfaceHandle
}

func fallbackStatusErrorLocked(status C.enum_SidereonFallbackStatus) error {
	if status == C.SIDEREON_FALLBACK_STATUS_OK {
		return nil
	}
	if uint32(status) > uint32(C.SIDEREON_FALLBACK_STATUS_UT1_OUTSIDE_COVERAGE) {
		return invalidArgument("invalid fallback status returned by native code")
	}
	required := C.sidereon_last_error_message(nil, 0)
	var detail string
	if required > 0 {
		n, err := sizeTToInt(required, "fallback error detail")
		if err != nil {
			return err
		}
		if n == int(^uint(0)>>1) {
			return errors.New("sidereon: fallback error detail is too large")
		}
		if _, err := checkedNativeAllocationSize(n+1, 1); err != nil {
			return err
		}
		buffer := make([]byte, n+1)
		written := C.sidereon_last_error_message((*C.char)(unsafe.Pointer(&buffer[0])), C.size_t(len(buffer)))
		count, err := validateTwoPassCounts("fallback error detail", n, n, uint64(written), uint64(required))
		if err != nil {
			return err
		}
		detail = string(buffer[:count])
	}
	engineErr, captureErr := currentEngineErrorLocked()
	if captureErr != nil {
		detail = appendDiagnostic(detail, "engine error capture failed: "+captureErr.Error())
	}
	return &FallbackError{Status: uint32(status), Detail: detail, Engine: engineErr}
}

func newSppHandle(pointer *C.SidereonSppSolution) (*SppSolutionHandle, error) {
	if pointer == nil {
		return nil, errNilNativeHandle
	}
	h, err := newSurfaceHandle(unsafe.Pointer(pointer), func(p unsafe.Pointer) {
		C.sidereon_spp_solution_free((*C.SidereonSppSolution)(p))
	})
	if err != nil {
		return nil, err
	}
	return &SppSolutionHandle{handle: h}, nil
}

func newRinexSPPInputs(pointer *C.SidereonRinexSppInputs) (*RinexSPPInputs, error) {
	if pointer == nil {
		return nil, errNilNativeHandle
	}
	owners := new(atomic.Int64)
	owners.Store(1)
	release := func() {
		if owners.Add(-1) == 0 {
			C.sidereon_rinex_spp_inputs_free(pointer)
		}
	}
	h, err := newSurfaceHandle(unsafe.Pointer(pointer), func(unsafe.Pointer) { release() })
	if err != nil {
		return nil, err
	}
	return &RinexSPPInputs{handle: h, owners: owners, release: release}, nil
}

func newRinexSPPSolutions(pointer *C.SidereonRinexSppSolutions) (*RinexSPPSolutions, error) {
	if pointer == nil {
		return nil, errNilNativeHandle
	}
	h, err := newSurfaceHandle(unsafe.Pointer(pointer), func(p unsafe.Pointer) {
		C.sidereon_rinex_spp_solutions_free((*C.SidereonRinexSppSolutions)(p))
	})
	if err != nil {
		return nil, err
	}
	return &RinexSPPSolutions{handle: h}, nil
}

func newSppBatch(pointer *C.SidereonSppBatch) (*SPPBatch, error) {
	if pointer == nil {
		return nil, errNilNativeHandle
	}
	h, err := newSurfaceHandle(unsafe.Pointer(pointer), func(p unsafe.Pointer) {
		C.sidereon_spp_batch_free((*C.SidereonSppBatch)(p))
	})
	if err != nil {
		return nil, err
	}
	return &SPPBatch{handle: h}, nil
}

func nativeRobust(value NativeSPPRobustConfig, dst *C.SidereonSppRobustConfig) error {
	maxOuter, err := cSize64(value.MaxOuter, "SPP robust max outer")
	if err != nil {
		return fmt.Errorf("sidereon: SPP robust max outer: %w", err)
	}
	*dst = C.SidereonSppRobustConfig{huber_k: C.double(value.HuberK), scale_floor_m: C.double(value.ScaleFloorM), max_outer: maxOuter, outer_tol_m: C.double(value.OuterToleranceM)}
	return nil
}

func nativePolicy(value NativeSPPSolvePolicy, dst *C.SidereonSppSolvePolicy) error {
	seeds, err := checkedNativeSize(value.CoarseSearchSeeds)
	if err != nil {
		return fmt.Errorf("sidereon: SPP coarse-search seeds: %w", err)
	}
	*dst = C.SidereonSppSolvePolicy{use_validation_options: C.bool(value.UseValidationOptions), coarse_search_enabled: C.bool(value.CoarseSearchEnabled), coarse_search_seeds: seeds}
	dst.validation = C.SidereonSppValidationOptions{max_gdop_enabled: C.bool(value.Validation.MaxGDOPEnabled), max_gdop: C.double(value.Validation.MaxGDOP), max_pdop_enabled: C.bool(value.Validation.MaxPDOPEnabled), max_pdop: C.double(value.Validation.MaxPDOP), min_plausible_radius_m: C.double(value.Validation.MinPlausibleRadiusM), max_plausible_radius_m: C.double(value.Validation.MaxPlausibleRadiusM), max_converged_residual_rms_m: C.double(value.Validation.MaxConvergedResidualRMSM)}
	return nil
}

func fillSppBase(dst *C.SidereonSppInputs, value SPPConfig, alloc *cRtkAlloc) error {
	if value.Validation != nil && value.Validation.HasMaxGDOP {
		return invalidArgument("max_gdop cannot be applied through legacy SPP input fields; use the V2 policy")
	}
	count, err := checkedNativeSize(len(value.Observations))
	if err != nil {
		return err
	}
	for _, row := range value.Observations {
		if err := validateSPPSatelliteID(row.SatelliteID); err != nil {
			return err
		}
	}
	var observations *C.SidereonObservation
	if len(value.Observations) != 0 {
		bytes, err := checkedNativeAllocationSize(len(value.Observations), unsafe.Sizeof(C.SidereonObservation{}))
		if err != nil {
			return err
		}
		memory, err := alloc.malloc(bytes, "SPP observations")
		if err != nil {
			return err
		}
		rows := unsafe.Slice((*C.SidereonObservation)(memory), len(value.Observations))
		for i, row := range value.Observations {
			id, err := alloc.cstring(row.SatelliteID, "SPP satellite ID")
			if err != nil {
				return err
			}
			rows[i].sat_id = id
			rows[i].pseudorange_m = C.double(row.PseudorangeM)
		}
		observations = &rows[0]
	}
	*dst = C.SidereonSppInputs{observations: observations, observation_count: count, t_rx_j2000_s: C.double(value.TRxJ2000S), t_rx_second_of_day_s: C.double(value.TRxSecondOfDayS), day_of_year: C.double(value.DayOfYear), ionosphere: C.bool(value.Ionosphere), troposphere: C.bool(value.Troposphere), with_geodetic: C.bool(value.WithGeodetic), pseudorange_code: C.uint32_t(value.PseudorangeCode)}
	for i := 0; i < 4; i++ {
		dst.initial_guess[i] = C.double(value.InitialGuess[i])
		dst.klobuchar_alpha[i] = C.double(value.KlobucharAlpha[i])
		dst.klobuchar_beta[i] = C.double(value.KlobucharBeta[i])
	}
	dst.pressure_hpa = C.double(value.PressureHPA)
	dst.temperature_k = C.double(value.TemperatureK)
	dst.relative_humidity = C.double(value.RelativeHumidity)
	return nil
}

func fillSppV2(dst *C.SidereonSppInputsV2, value SppInputsV2, alloc *cRtkAlloc) error {
	if value.Base.Validation != nil {
		if value.Base.Validation.HasMaxGDOP && value.Policy.UseValidationOptions && (!value.Policy.Validation.MaxGDOPEnabled || value.Policy.Validation.MaxGDOP != value.Base.Validation.MaxGDOP) {
			return invalidArgument("conflicting max_gdop validation policies")
		}
		if !value.Policy.UseValidationOptions {
			value.Policy = sppValidationPolicy(*value.Base.Validation)
		}
		value.Base.Validation = nil
	}
	if err := nativePolicy(value.Policy, &dst.policy); err != nil {
		return err
	}
	if err := nativeRobust(value.Robust, &dst.robust); err != nil {
		return err
	}
	if err := fillSppBase(&dst.base, value.Base, alloc); err != nil {
		return err
	}
	dst.beidou_klobuchar_enabled, dst.robust_enabled = C.bool(value.BeidouEnabled), C.bool(value.RobustEnabled)
	for i := 0; i < 4; i++ {
		dst.beidou_klobuchar_alpha[i], dst.beidou_klobuchar_beta[i] = C.double(value.BeidouAlpha[i]), C.double(value.BeidouBeta[i])
	}
	if len(value.GlonassChannels) != 0 {
		bytes, err := checkedNativeAllocationSize(len(value.GlonassChannels), unsafe.Sizeof(C.SidereonGlonassChannel{}))
		if err != nil {
			return err
		}
		memory, err := alloc.malloc(bytes, "GLONASS channels")
		if err != nil {
			return err
		}
		rows := unsafe.Slice((*C.SidereonGlonassChannel)(memory), len(value.GlonassChannels))
		for i, row := range value.GlonassChannels {
			rows[i] = C.SidereonGlonassChannel{slot: C.uint8_t(row.Slot), channel: C.int8_t(row.Channel)}
		}
		dst.glonass_channels = &rows[0]
	}
	count, err := checkedNativeSize(len(value.GlonassChannels))
	if err != nil {
		return err
	}
	dst.glonass_channel_count = count
	return nil
}

func makeSppModels(value NativeSPPModelOptions) (*C.SidereonSppModelOptions, error) {
	if value.QZSSClock > 1 || value.TroposphereModel > 1 {
		return nil, invalidArgument("invalid SPP model selector")
	}
	return &C.SidereonSppModelOptions{qzss_clock: C.uint32_t(value.QZSSClock), troposphere_model: troposphereModelToC(value.TroposphereModel)}, nil
}

func makeSppBase(config SPPConfig, alloc *cRtkAlloc) (*C.SidereonSppInputsV2, error) {
	count, err := checkedNativeSize(len(config.Observations))
	if err != nil {
		return nil, err
	}
	for _, observation := range config.Observations {
		if err := validateSPPSatelliteID(observation.SatelliteID); err != nil {
			return nil, err
		}
	}
	observationBytes, err := checkedNativeAllocationSize(len(config.Observations), unsafe.Sizeof(C.SidereonObservation{}))
	if err != nil {
		return nil, err
	}
	var observations *C.SidereonObservation
	if len(config.Observations) != 0 {
		memory, e := alloc.malloc(observationBytes, "SPP observations")
		if e != nil {
			return nil, e
		}
		rows := unsafe.Slice((*C.SidereonObservation)(memory), len(config.Observations))
		for i, observation := range config.Observations {
			id, e := alloc.cstring(observation.SatelliteID, "SPP satellite ID")
			if e != nil {
				return nil, e
			}
			rows[i].sat_id = id
			rows[i].pseudorange_m = C.double(observation.PseudorangeM)
		}
		observations = &rows[0]
	}
	inputBytes, err := checkedNativeAllocationSize(1, unsafe.Sizeof(C.SidereonSppInputsV2{}))
	if err != nil {
		return nil, err
	}
	inputMemory, err := alloc.malloc(inputBytes, "SPP inputs")
	if err != nil {
		return nil, err
	}
	inputs := (*C.SidereonSppInputsV2)(inputMemory)
	var initErr error
	withCThread(func() {
		initErr = statusErrorLocked(uint32(C.sidereon_spp_inputs_v2_init(inputs)))
	})
	if initErr != nil {
		return nil, initErr
	}
	inputs.base.observations = observations
	inputs.base.observation_count = count
	inputs.base.t_rx_j2000_s = C.double(config.TRxJ2000S)
	inputs.base.t_rx_second_of_day_s = C.double(config.TRxSecondOfDayS)
	inputs.base.day_of_year = C.double(config.DayOfYear)
	for i := range config.InitialGuess {
		inputs.base.initial_guess[i] = C.double(config.InitialGuess[i])
	}
	inputs.base.ionosphere = C.bool(config.Ionosphere)
	inputs.base.troposphere = C.bool(config.Troposphere)
	inputs.base.with_geodetic = C.bool(config.WithGeodetic)
	for i := 0; i < 4; i++ {
		inputs.base.klobuchar_alpha[i] = C.double(config.KlobucharAlpha[i])
		inputs.base.klobuchar_beta[i] = C.double(config.KlobucharBeta[i])
	}
	inputs.base.pressure_hpa = C.double(config.PressureHPA)
	inputs.base.temperature_k = C.double(config.TemperatureK)
	inputs.base.relative_humidity = C.double(config.RelativeHumidity)
	inputs.base.pseudorange_code = C.uint32_t(config.PseudorangeCode)
	if config.Validation != nil {
		v := config.Validation
		policy := NativeSPPSolvePolicy{UseValidationOptions: true, Validation: NativeSPPValidationOptions{MaxGDOPEnabled: v.HasMaxGDOP, MaxGDOP: v.MaxGDOP, MaxPDOPEnabled: v.HasMaxPDOP, MaxPDOP: v.MaxPDOP, MinPlausibleRadiusM: v.MinPlausibleRadiusM, MaxPlausibleRadiusM: v.MaxPlausibleRadiusM, MaxConvergedResidualRMSM: v.MaxConvergedResidualRMSM}}
		if err := nativePolicy(policy, &inputs.policy); err != nil {
			return nil, err
		}
	}
	return inputs, nil
}

func makeSppV2(value SppInputsV2, alloc *cRtkAlloc) (*C.SidereonSppInputsV2, error) {
	dst, err := makeSppBase(value.Base, alloc)
	if err != nil {
		return nil, err
	}
	return dst, fillSppV2(dst, value, alloc)
}

func makeRinexOptions(value NativeRinexSPPOptions, alloc *cRtkAlloc) (*C.SidereonRinexSppOptions, error) {
	bytes, err := checkedNativeAllocationSize(1, unsafe.Sizeof(C.SidereonRinexSppOptions{}))
	if err != nil {
		return nil, err
	}
	memory, err := alloc.malloc(bytes, "RINEX SPP options")
	if err != nil {
		return nil, err
	}
	dst := (*C.SidereonRinexSppOptions)(memory)
	*dst = C.SidereonRinexSppOptions{ionosphere: C.bool(value.Ionosphere), troposphere: C.bool(value.Troposphere), initial_guess_enabled: C.bool(value.InitialGuessEnabled), pressure_hpa: C.double(value.PressureHPA), temperature_k: C.double(value.TemperatureK), relative_humidity: C.double(value.RelativeHumidity), robust_enabled: C.bool(value.RobustEnabled)}
	for i := 0; i < 4; i++ {
		dst.initial_guess[i] = C.double(value.InitialGuess[i])
	}
	if err := nativeRobust(value.Robust, &dst.robust); err != nil {
		return nil, err
	}
	return dst, nil
}

func makeDopplerRows(values []NativeSppDopplerObservation, alloc *cRtkAlloc) (*C.SidereonSppDopplerObservation, C.size_t, error) {
	count, err := checkedNativeSize(len(values))
	if err != nil {
		return nil, 0, err
	}
	if len(values) == 0 {
		return nil, count, nil
	}
	bytes, err := checkedNativeAllocationSize(len(values), unsafe.Sizeof(C.SidereonSppDopplerObservation{}))
	if err != nil {
		return nil, 0, err
	}
	memory, err := alloc.malloc(bytes, "SPP Doppler observations")
	if err != nil {
		return nil, 0, err
	}
	rows := unsafe.Slice((*C.SidereonSppDopplerObservation)(memory), len(values))
	for i, value := range values {
		if err := validateSPPSatelliteID(value.SatelliteID); err != nil {
			return nil, 0, err
		}
		id, err := alloc.cstring(value.SatelliteID, "SPP Doppler satellite ID")
		if err != nil {
			return nil, 0, err
		}
		rows[i] = C.SidereonSppDopplerObservation{sat_id: id, doppler_hz: C.double(value.DopplerHz), carrier_hz: C.double(value.CarrierHz), sat_clock_drift_s_s: C.double(value.SatelliteClockDriftSS)}
	}
	return &rows[0], count, nil
}

func statusCall(fn func() C.enum_SidereonStatus) error {
	var err error
	withCThread(func() { err = statusErrorLocked(uint32(fn())) })
	return err
}

func (s *SppSolutionHandle) Close() error {
	if s == nil || s.handle == nil {
		return nil
	}
	return s.handle.close()
}
func (r *RinexSPPInputs) Close() error {
	if r == nil || r.handle == nil {
		return nil
	}
	return r.handle.close()
}
func (r *RinexSPPSolutions) Close() error {
	if r == nil || r.handle == nil {
		return nil
	}
	return r.handle.close()
}
func (b *SPPBatch) Close() error {
	if b == nil || b.handle == nil {
		return nil
	}
	return b.handle.close()
}
func (r *RinexSPPInputs) Count() (int, error) {
	if r == nil || r.handle == nil {
		return 0, ErrClosed
	}
	var out C.size_t
	var op error
	err := r.handle.read(func(p unsafe.Pointer) error {
		withCThread(func() {
			op = statusErrorLocked(uint32(C.sidereon_rinex_spp_inputs_count((*C.SidereonRinexSppInputs)(p), &out)))
		})
		return op
	})
	if err != nil {
		return 0, err
	}
	return sizeTToInt(out, "RINEX SPP input count")
}

func rinexEpochFromC(value C.SidereonRinexSppEpoch) (NativeRinexSPPEpoch, error) {
	count, err := sizeTToInt(value.observation_count, "RINEX SPP observation count")
	if err != nil {
		return NativeRinexSPPEpoch{}, err
	}
	index, err := sizeTToInt(value.epoch_index, "RINEX SPP epoch index")
	if err != nil {
		return NativeRinexSPPEpoch{}, err
	}
	return NativeRinexSPPEpoch{Index: index, ObservationCount: count, Epoch: calendarEpochFromC(value.epoch)}, nil
}

func (r *RinexSPPInputs) Epoch(index int) (NativeRinexSPPEpoch, error) {
	if r == nil || r.handle == nil {
		return NativeRinexSPPEpoch{}, ErrClosed
	}
	idx, err := cSize(index, "RINEX SPP epoch index")
	if err != nil {
		return NativeRinexSPPEpoch{}, err
	}
	var out C.SidereonRinexSppEpoch
	var op error
	err = r.handle.read(func(p unsafe.Pointer) error {
		withCThread(func() {
			op = statusErrorLocked(uint32(C.sidereon_rinex_spp_inputs_epoch((*C.SidereonRinexSppInputs)(p), idx, &out)))
		})
		return op
	})
	if err != nil {
		return NativeRinexSPPEpoch{}, err
	}
	return rinexEpochFromC(out)
}

func sppBaseFromC(value C.SidereonSppInputs) (SPPConfig, error) {
	count, err := sizeTToInt(value.observation_count, "SPP observation count")
	if err != nil {
		return SPPConfig{}, err
	}
	if count > 0 && value.observations == nil {
		return SPPConfig{}, errors.New("sidereon: native SPP observations pointer is null")
	}
	if _, err := checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonObservation{})); err != nil {
		return SPPConfig{}, err
	}
	out := SPPConfig{TRxJ2000S: float64(value.t_rx_j2000_s), TRxSecondOfDayS: float64(value.t_rx_second_of_day_s), DayOfYear: float64(value.day_of_year), Ionosphere: bool(value.ionosphere), Troposphere: bool(value.troposphere), WithGeodetic: bool(value.with_geodetic), PseudorangeCode: uint32(value.pseudorange_code)}
	for i := 0; i < 4; i++ {
		out.InitialGuess[i] = float64(value.initial_guess[i])
		out.KlobucharAlpha[i] = float64(value.klobuchar_alpha[i])
		out.KlobucharBeta[i] = float64(value.klobuchar_beta[i])
	}
	out.PressureHPA = float64(value.pressure_hpa)
	out.TemperatureK = float64(value.temperature_k)
	out.RelativeHumidity = float64(value.relative_humidity)
	if count != 0 {
		rows := unsafe.Slice(value.observations, count)
		out.Observations = make([]SPPObservation, count)
		for i := range rows {
			if rows[i].sat_id == nil {
				return SPPConfig{}, errors.New("sidereon: native SPP satellite ID pointer is null")
			}
			out.Observations[i] = SPPObservation{SatelliteID: C.GoString(rows[i].sat_id), PseudorangeM: float64(rows[i].pseudorange_m)}
		}
	}
	return out, nil
}

func (r *RinexSPPInputs) EpochInputs(index int) (SppInputsV2, error) {
	if r == nil || r.handle == nil {
		return SppInputsV2{}, ErrClosed
	}
	idx, err := cSize(index, "RINEX SPP epoch index")
	if err != nil {
		return SppInputsV2{}, err
	}
	var out C.SidereonSppInputsV2
	var result SppInputsV2
	var op error
	err = r.handle.read(func(p unsafe.Pointer) error {
		withCThread(func() {
			op = statusErrorLocked(uint32(C.sidereon_rinex_spp_inputs_epoch_inputs((*C.SidereonRinexSppInputs)(p), idx, &out)))
			if op == nil {
				result, op = sppInputsV2FromC(out)
			}
		})
		return op
	})
	if err != nil {
		return SppInputsV2{}, err
	}
	return result, nil
}

// EpochInputsV3 copies the assembled V3 inputs of one epoch, including the
// Galileo NeQuick-G coefficients, QZSS clock, and troposphere model of the
// assembly.
func (r *RinexSPPInputs) EpochInputsV3(index int) (SppInputsV3, error) {
	if r == nil || r.handle == nil {
		return SppInputsV3{}, ErrClosed
	}
	idx, err := cSize(index, "RINEX SPP epoch index")
	if err != nil {
		return SppInputsV3{}, err
	}
	var out C.SidereonSppInputsV3
	var result SppInputsV3
	var op error
	err = r.handle.read(func(p unsafe.Pointer) error {
		withCThread(func() {
			op = statusErrorLocked(uint32(C.sidereon_rinex_spp_inputs_epoch_inputs_v3((*C.SidereonRinexSppInputs)(p), idx, &out)))
			if op == nil {
				result, op = sppInputsV3FromC(out)
			}
			if op == nil && out.sbas_iono != nil {
				result.SBASIono, op = r.ownGrid(out.sbas_iono)
			}
		})
		return op
	})
	if err != nil {
		return SppInputsV3{}, err
	}
	return result, nil
}

// ownGrid gives a grid of the inputs a handle, which keeps their memory after Close.
func (r *RinexSPPInputs) ownGrid(pointer *C.SidereonSbasIonoGrid) (*SBASIonoGrid, error) {
	release := r.release
	r.owners.Add(1)
	handle, err := newSurfaceHandle(unsafe.Pointer(pointer), func(unsafe.Pointer) { release() })
	if err != nil {
		release()
		return nil, err
	}
	return &SBASIonoGrid{handle: handle, assembled: true}, nil
}

func sppInputsV2FromC(out C.SidereonSppInputsV2) (SppInputsV2, error) {
	base, err := sppBaseFromC(out.base)
	if err != nil {
		return SppInputsV2{}, err
	}
	maxOuter, err := sizeTToInt(out.robust.max_outer, "SPP robust max outer")
	if err != nil {
		return SppInputsV2{}, err
	}
	seeds, err := sizeTToInt(out.policy.coarse_search_seeds, "SPP coarse-search seeds")
	if err != nil {
		return SppInputsV2{}, err
	}
	result := SppInputsV2{Base: base, BeidouEnabled: bool(out.beidou_klobuchar_enabled), RobustEnabled: bool(out.robust_enabled), Robust: NativeSPPRobustConfig{HuberK: float64(out.robust.huber_k), ScaleFloorM: float64(out.robust.scale_floor_m), MaxOuter: uint64(maxOuter), OuterToleranceM: float64(out.robust.outer_tol_m)}, Policy: NativeSPPSolvePolicy{UseValidationOptions: bool(out.policy.use_validation_options), CoarseSearchEnabled: bool(out.policy.coarse_search_enabled), CoarseSearchSeeds: seeds, Validation: NativeSPPValidationOptions{MaxGDOPEnabled: bool(out.policy.validation.max_gdop_enabled), MaxGDOP: float64(out.policy.validation.max_gdop), MaxPDOPEnabled: bool(out.policy.validation.max_pdop_enabled), MaxPDOP: float64(out.policy.validation.max_pdop), MinPlausibleRadiusM: float64(out.policy.validation.min_plausible_radius_m), MaxPlausibleRadiusM: float64(out.policy.validation.max_plausible_radius_m), MaxConvergedResidualRMSM: float64(out.policy.validation.max_converged_residual_rms_m)}}}
	for i := 0; i < 4; i++ {
		result.BeidouAlpha[i], result.BeidouBeta[i] = float64(out.beidou_klobuchar_alpha[i]), float64(out.beidou_klobuchar_beta[i])
	}
	channelCount, err := sizeTToInt(out.glonass_channel_count, "GLONASS channel count")
	if err != nil {
		return SppInputsV2{}, err
	}
	if channelCount > 0 && out.glonass_channels == nil {
		return SppInputsV2{}, errors.New("sidereon: native GLONASS channels pointer is null")
	}
	if _, err := checkedNativeAllocationSize(channelCount, unsafe.Sizeof(C.SidereonGlonassChannel{})); err != nil {
		return SppInputsV2{}, err
	}
	if channelCount != 0 {
		rows := unsafe.Slice(out.glonass_channels, channelCount)
		result.GlonassChannels = make([]NativeGlonassChannel, channelCount)
		for i := range rows {
			result.GlonassChannels[i] = NativeGlonassChannel{Slot: uint8(rows[i].slot), Channel: int8(rows[i].channel)}
		}
	}
	return result, nil
}

func (r *RinexSPPSolutions) Count() (int, error) {
	if r == nil || r.handle == nil {
		return 0, ErrClosed
	}
	var out C.size_t
	var op error
	err := r.handle.read(func(p unsafe.Pointer) error {
		withCThread(func() {
			op = statusErrorLocked(uint32(C.sidereon_rinex_spp_solutions_count((*C.SidereonRinexSppSolutions)(p), &out)))
		})
		return op
	})
	if err != nil {
		return 0, err
	}
	return sizeTToInt(out, "RINEX SPP solution count")
}
func (r *RinexSPPSolutions) Epoch(index int) (NativeRinexSPPEpoch, error) {
	if r == nil || r.handle == nil {
		return NativeRinexSPPEpoch{}, ErrClosed
	}
	idx, err := cSize(index, "RINEX SPP epoch index")
	if err != nil {
		return NativeRinexSPPEpoch{}, err
	}
	var out C.SidereonRinexSppEpoch
	var op error
	err = r.handle.read(func(p unsafe.Pointer) error {
		withCThread(func() {
			op = statusErrorLocked(uint32(C.sidereon_rinex_spp_solutions_epoch((*C.SidereonRinexSppSolutions)(p), idx, &out)))
		})
		return op
	})
	if err != nil {
		return NativeRinexSPPEpoch{}, err
	}
	return rinexEpochFromC(out)
}
func (r *RinexSPPSolutions) SolutionOK(index int) (bool, error) {
	if r == nil || r.handle == nil {
		return false, ErrClosed
	}
	idx, err := cSize(index, "RINEX SPP epoch index")
	if err != nil {
		return false, err
	}
	var out C.bool
	var op error
	err = r.handle.read(func(p unsafe.Pointer) error {
		withCThread(func() {
			op = statusErrorLocked(uint32(C.sidereon_rinex_spp_solution_ok((*C.SidereonRinexSppSolutions)(p), idx, &out)))
		})
		return op
	})
	return bool(out), err
}
func (r *RinexSPPSolutions) SolutionError(index int) (string, error) {
	if r == nil || r.handle == nil {
		return "", ErrClosed
	}
	idx, err := cSize(index, "RINEX SPP epoch index")
	if err != nil {
		return "", err
	}
	var out string
	var op error
	err = r.handle.read(func(p unsafe.Pointer) error {
		withCThread(func() {
			var w, req C.size_t
			status := C.sidereon_rinex_spp_solution_error((*C.SidereonRinexSppSolutions)(p), idx, nil, 0, &w, &req)
			if e := statusErrorLocked(uint32(status)); e != nil {
				op = e
				return
			}
			n, e := validateNativeQuery("RINEX SPP solution error", uint64(w), uint64(req))
			if e != nil {
				op = e
				return
			}
			if _, e = checkedNativeAllocationSize(n, unsafe.Sizeof(byte(0))); e != nil {
				op = e
				return
			}
			buf := make([]byte, n)
			var ptr *C.uint8_t
			if n > 0 {
				ptr = (*C.uint8_t)(unsafe.Pointer(&buf[0]))
			}
			// The native fill call owns both output counters; never let the
			// query values masquerade as the fill result if an implementation
			// fails to write them.
			w, req = 0, 0
			status = C.sidereon_rinex_spp_solution_error((*C.SidereonRinexSppSolutions)(p), idx, ptr, C.size_t(n), &w, &req)
			if e := statusErrorLocked(uint32(status)); e != nil {
				op = e
				return
			}
			m, e := validateNativeOutput("RINEX SPP solution error", n, uint64(w), uint64(req))
			if e != nil {
				op = e
				return
			}
			out = string(buf[:m])
		})
		return op
	})
	return out, err
}
func (r *RinexSPPSolutions) Solution(index int) (*SppSolutionHandle, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	idx, err := cSize(index, "RINEX SPP epoch index")
	if err != nil {
		return nil, err
	}
	var out *C.SidereonSppSolution
	var op error
	err = r.handle.read(func(p unsafe.Pointer) error {
		withCThread(func() {
			status := C.sidereon_rinex_spp_solution((*C.SidereonRinexSppSolutions)(p), idx, &out)
			op = statusErrorLocked(uint32(status))
			if op != nil && out != nil {
				C.sidereon_spp_solution_free(out)
				out = nil
			}
		})
		return op
	})
	if err != nil {
		return nil, err
	}
	return newSppHandle(out)
}

func (b *SPPBatch) Count() (int, error) {
	if b == nil || b.handle == nil {
		return 0, ErrClosed
	}
	var out C.size_t
	var op error
	err := b.handle.read(func(p unsafe.Pointer) error {
		withCThread(func() { op = statusErrorLocked(uint32(C.sidereon_spp_batch_count((*C.SidereonSppBatch)(p), &out))) })
		return op
	})
	if err != nil {
		return 0, err
	}
	return sizeTToInt(out, "SPP batch count")
}
func (b *SPPBatch) EpochOK(index int) (bool, error) {
	if b == nil || b.handle == nil {
		return false, ErrClosed
	}
	idx, err := cSize(index, "SPP batch epoch index")
	if err != nil {
		return false, err
	}
	var out C.bool
	var op error
	err = b.handle.read(func(p unsafe.Pointer) error {
		withCThread(func() {
			op = statusErrorLocked(uint32(C.sidereon_spp_batch_epoch_ok((*C.SidereonSppBatch)(p), idx, &out)))
		})
		return op
	})
	return bool(out), err
}
func (b *SPPBatch) Error(index int) (string, error) {
	if b == nil || b.handle == nil {
		return "", ErrClosed
	}
	idx, err := cSize(index, "SPP batch epoch index")
	if err != nil {
		return "", err
	}
	var out string
	var op error
	err = b.handle.read(func(p unsafe.Pointer) error {
		withCThread(func() {
			var w, req C.size_t
			status := C.sidereon_spp_batch_error((*C.SidereonSppBatch)(p), idx, nil, 0, &w, &req)
			if e := statusErrorLocked(uint32(status)); e != nil {
				op = e
				return
			}
			n, e := validateNativeQuery("SPP batch error", uint64(w), uint64(req))
			if e != nil {
				op = e
				return
			}
			if _, e = checkedNativeAllocationSize(n, unsafe.Sizeof(byte(0))); e != nil {
				op = e
				return
			}
			buf := make([]byte, n)
			var ptr *C.uint8_t
			if n > 0 {
				ptr = (*C.uint8_t)(unsafe.Pointer(&buf[0]))
			}
			w, req = 0, 0
			status = C.sidereon_spp_batch_error((*C.SidereonSppBatch)(p), idx, ptr, C.size_t(n), &w, &req)
			if e := statusErrorLocked(uint32(status)); e != nil {
				op = e
				return
			}
			m, e := validateNativeOutput("SPP batch error", n, uint64(w), uint64(req))
			if e != nil {
				op = e
				return
			}
			out = string(buf[:m])
		})
		return op
	})
	return out, err
}
func sppRowEngineErrorLocked(
	label string,
	infoQuery func(*C.SidereonEngineErrorInfo) C.enum_SidereonStatus,
	payloadQuery func(*C.uint8_t, C.size_t, *C.size_t, *C.size_t) C.enum_SidereonStatus,
) (*EngineError, error) {
	var info C.SidereonEngineErrorInfo
	status := infoQuery(&info)
	if infoErr := bareStatusErrorLocked(uint32(status)); infoErr != nil {
		return &EngineError{
			Family:       EngineErrorFamilyUnknown,
			FamilyName:   "unknown",
			CaptureError: fmt.Errorf("sidereon: %s error info query failed: %w", label, infoErr),
		}, infoErr
	}
	family := EngineErrorFamily(info.family)
	payloadLen := uint64(info.payload_len)

	if family == EngineErrorFamilyNone && payloadLen == 0 {
		return nil, nil
	}

	var preCaptureErr error
	if family == EngineErrorFamilyNone && payloadLen > 0 {
		preCaptureErr = errors.New("sidereon: family none reported non-zero payload length")
	} else if family != EngineErrorFamilyNone && payloadLen == 0 {
		preCaptureErr = errors.New("sidereon: non-none family reported zero payload length")
	}

	payload, payloadErr := copyNativeBytesLockedWithStatus(
		label+" error payload",
		payloadQuery,
		bareStatusErrorLocked,
	)
	if payloadErr != nil {
		err := fmt.Errorf("sidereon: %s error payload capture failed: %w", label, payloadErr)
		if preCaptureErr != nil {
			err = errors.Join(preCaptureErr, err)
		}
		return &EngineError{
			Family:       family,
			FamilyName:   family.Name(),
			CaptureError: err,
		}, err
	}

	expectedLength, lengthErr := sizeTToInt(info.payload_len, label+" error payload length")
	if lengthErr == nil && expectedLength != len(payload) {
		lengthErr = fmt.Errorf("sidereon: %s error payload length mismatch: summary=%d payload=%d", label, expectedLength, len(payload))
	}
	if lengthErr != nil {
		if preCaptureErr != nil {
			lengthErr = errors.Join(preCaptureErr, lengthErr)
		}
		return &EngineError{
			Family:       family,
			FamilyName:   family.Name(),
			Payload:      append(json.RawMessage(nil), payload...),
			CaptureError: lengthErr,
		}, lengthErr
	}

	decoded, decodeErr := DecodeSchema1EnginePayload(family, payload)
	if preCaptureErr != nil {
		if decoded != nil {
			if decoded.CaptureError != nil {
				decoded.CaptureError = errors.Join(preCaptureErr, decoded.CaptureError)
			} else {
				decoded.CaptureError = preCaptureErr
			}
		}
		if decodeErr == nil {
			decodeErr = preCaptureErr
		} else {
			decodeErr = errors.Join(preCaptureErr, decodeErr)
		}
	}
	return decoded, decodeErr
}

func sppBatchRowEngineErrorLocked(p *C.SidereonSppBatch, idx C.size_t) (*EngineError, error) {
	return sppRowEngineErrorLocked("SPP batch",
		func(info *C.SidereonEngineErrorInfo) C.enum_SidereonStatus {
			return C.sidereon_spp_batch_error_info(p, idx, info)
		},
		func(out *C.uint8_t, capacity C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_spp_batch_error_payload(p, idx, out, capacity, written, required)
		})
}

func rinexSPPRowEngineErrorLocked(p *C.SidereonRinexSppSolutions, idx C.size_t) (*EngineError, error) {
	return sppRowEngineErrorLocked("RINEX SPP solution",
		func(info *C.SidereonEngineErrorInfo) C.enum_SidereonStatus {
			return C.sidereon_rinex_spp_solution_error_info(p, idx, info)
		},
		func(out *C.uint8_t, capacity C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_rinex_spp_solution_error_payload(p, idx, out, capacity, written, required)
		})
}

func (r *RinexSPPSolutions) EngineError(index int) (*EngineError, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	idx, err := cSize(index, "RINEX SPP epoch index")
	if err != nil {
		return nil, err
	}
	var out *EngineError
	var op error
	err = r.handle.read(func(p unsafe.Pointer) error {
		withCThread(func() {
			out, op = rinexSPPRowEngineErrorLocked((*C.SidereonRinexSppSolutions)(p), idx)
		})
		return op
	})
	if err != nil {
		return out, err
	}
	return out, nil
}

func (b *SPPBatch) EngineError(index int) (*EngineError, error) {
	if b == nil || b.handle == nil {
		return nil, ErrClosed
	}
	idx, err := cSize(index, "SPP batch epoch index")
	if err != nil {
		return nil, err
	}
	var out *EngineError
	var op error
	err = b.handle.read(func(p unsafe.Pointer) error {
		withCThread(func() {
			out, op = sppBatchRowEngineErrorLocked((*C.SidereonSppBatch)(p), idx)
		})
		return op
	})
	if err != nil {
		return out, err
	}
	return out, nil
}

func (b *SPPBatch) Solution(index int) (*SppSolutionHandle, error) {
	if b == nil || b.handle == nil {
		return nil, ErrClosed
	}
	idx, err := cSize(index, "SPP batch epoch index")
	if err != nil {
		return nil, err
	}
	var out *C.SidereonSppSolution
	var op error
	err = b.handle.read(func(p unsafe.Pointer) error {
		withCThread(func() {
			status := C.sidereon_spp_batch_solution((*C.SidereonSppBatch)(p), idx, &out)
			if status == C.SIDEREON_STATUS_OK {
				return
			}
			if status == C.SIDEREON_STATUS_SOLVE {
				err := bareStatusErrorLocked(uint32(status))
				if out != nil {
					C.sidereon_spp_solution_free(out)
					out = nil
				}
				if statusErr, ok := err.(*StatusError); ok {
					rowEngineErr, rowErr := sppBatchRowEngineErrorLocked((*C.SidereonSppBatch)(p), idx)
					if rowEngineErr != nil {
						statusErr.Engine = rowEngineErr
					}
					if rowErr != nil {
						if statusErr.Engine == nil {
							statusErr.Engine = &EngineError{
								Family:       EngineErrorFamilyUnknown,
								FamilyName:   "unknown",
								CaptureError: rowErr,
							}
						} else if statusErr.Engine.CaptureError == nil {
							statusErr.Engine.CaptureError = rowErr
						} else if !errors.Is(statusErr.Engine.CaptureError, rowErr) {
							statusErr.Engine.CaptureError = errors.Join(statusErr.Engine.CaptureError, rowErr)
						}
					}
					op = statusErr
				} else {
					op = err
				}
				return
			}
			err := statusErrorLocked(uint32(status))
			if out != nil {
				C.sidereon_spp_solution_free(out)
				out = nil
			}
			op = err
		})
		return op
	})
	if err != nil {
		return nil, err
	}
	return newSppHandle(out)
}

func (s *SppSolutionHandle) Solution() (SPPSolution, error) {
	if s == nil || s.handle == nil {
		return SPPSolution{}, ErrClosed
	}
	var out SPPSolution
	err := s.handle.read(func(p unsafe.Pointer) error {
		var e error
		withCThread(func() { out, e = readSPPSolutionLocked((*C.SidereonSppSolution)(p)) })
		return e
	})
	return out, err
}
func (s *SppSolutionHandle) covariance(enu bool) ([9]float64, error) {
	if s == nil || s.handle == nil {
		return [9]float64{}, ErrClosed
	}
	var out [9]float64
	var op error
	err := s.handle.read(func(p unsafe.Pointer) error {
		withCThread(func() {
			var ptr *C.double
			if len(out) > 0 {
				ptr = (*C.double)(unsafe.Pointer(&out[0]))
			}
			if enu {
				op = statusErrorLocked(uint32(C.sidereon_spp_solution_position_covariance_enu_m2((*C.SidereonSppSolution)(p), ptr, 9)))
			} else {
				op = statusErrorLocked(uint32(C.sidereon_spp_solution_position_covariance_ecef_m2((*C.SidereonSppSolution)(p), ptr, 9)))
			}
		})
		return op
	})
	return out, err
}
func (s *SppSolutionHandle) CovarianceECEFM2() ([9]float64, error) { return s.covariance(false) }
func (s *SppSolutionHandle) CovarianceENUM2() ([9]float64, error)  { return s.covariance(true) }
func (s *SppSolutionHandle) RejectedSatellites() ([]NativeSPPRejectedSatellite, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	var out []NativeSPPRejectedSatellite
	var op error
	err := s.handle.read(func(p unsafe.Pointer) error {
		withCThread(func() {
			var w, req C.size_t
			status := C.sidereon_spp_solution_rejected_sats((*C.SidereonSppSolution)(p), nil, 0, &w, &req)
			if e := statusErrorLocked(uint32(status)); e != nil {
				op = e
				return
			}
			n, e := validateNativeQuery("SPP rejected satellites", uint64(w), uint64(req))
			if e != nil {
				op = e
				return
			}
			if _, e = checkedNativeAllocationSize(n, unsafe.Sizeof(C.SidereonSppRejectedSat{})); e != nil {
				op = e
				return
			}
			rows := make([]C.SidereonSppRejectedSat, n)
			var ptr *C.SidereonSppRejectedSat
			if n > 0 {
				ptr = &rows[0]
			}
			w, req = 0, 0
			status = C.sidereon_spp_solution_rejected_sats((*C.SidereonSppSolution)(p), ptr, C.size_t(n), &w, &req)
			if e := statusErrorLocked(uint32(status)); e != nil {
				op = e
				return
			}
			m, e := validateNativeOutput("SPP rejected satellites", n, uint64(w), uint64(req))
			if e != nil {
				op = e
				return
			}
			out = make([]NativeSPPRejectedSatellite, m)
			for i := range out {
				out[i] = NativeSPPRejectedSatellite{SatelliteID: tokenFromC(rows[i].sat_id), Reason: uint32(rows[i].reason)}
				if out[i].Reason > 3 {
					op = invalidArgument("invalid SPP rejection reason returned by native code")
					return
				}
			}
		})
		return op
	})
	return out, err
}

func (s *SppSolutionHandle) RejectedSatellitesV2() ([]NativeSPPRejectedSatelliteV2, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	var result []NativeSPPRejectedSatelliteV2
	var operationErr error
	err := s.handle.read(func(pointer unsafe.Pointer) error {
		withCThread(func() {
			var written, required C.size_t
			status := C.sidereon_spp_solution_rejected_sats_v2((*C.SidereonSppSolution)(pointer), nil, 0, &written, &required)
			if operationErr = statusErrorLocked(uint32(status)); operationErr != nil {
				return
			}
			count, countErr := validateNativeQuery("SPP rejected satellites V2", uint64(written), uint64(required))
			if countErr != nil {
				operationErr = countErr
				return
			}
			if _, countErr = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonSppRejectedSatV2{})); countErr != nil {
				operationErr = countErr
				return
			}
			rows := make([]C.SidereonSppRejectedSatV2, count)
			var output *C.SidereonSppRejectedSatV2
			if count > 0 {
				output = &rows[0]
			}
			written, required = 0, 0
			status = C.sidereon_spp_solution_rejected_sats_v2((*C.SidereonSppSolution)(pointer), output, C.size_t(count), &written, &required)
			if operationErr = statusErrorLocked(uint32(status)); operationErr != nil {
				return
			}
			rowCount, countErr := validateTwoPassCounts("SPP rejected satellites V2", count, count, uint64(written), uint64(required))
			if countErr != nil {
				operationErr = countErr
				return
			}
			result = make([]NativeSPPRejectedSatelliteV2, rowCount)
			for rowIndex, row := range rows[:rowCount] {
				if uint32(row.reason) > uint32(C.SIDEREON_SPP_REJECTION_REASON_NON_POSITIVE_PSEUDORANGE) {
					operationErr = invalidArgument("invalid SPP rejection reason returned by native code")
					return
				}
				result[rowIndex] = NativeSPPRejectedSatelliteV2{SatelliteID: tokenFromC(row.sat_id), Reason: uint32(row.reason), HasSize: bool(row.has_size), OrbitM: float64(row.orbit_m), ClockM: float64(row.clock_m)}
			}
		})
		return operationErr
	})
	return result, err
}
func (s *SppSolutionHandle) ReceiverClockDrift() (float64, bool, error) {
	if s == nil || s.handle == nil {
		return 0, false, ErrClosed
	}
	var present C.bool
	var value C.double
	var op error
	err := s.handle.read(func(p unsafe.Pointer) error {
		withCThread(func() {
			op = statusErrorLocked(uint32(C.sidereon_spp_solution_rx_clock_drift_s_s((*C.SidereonSppSolution)(p), &present, &value)))
		})
		return op
	})
	return float64(value), bool(present), err
}
func (s *SppSolutionHandle) SystemClocks() ([]NativeSPPSystemClock, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	var out []NativeSPPSystemClock
	var op error
	err := s.handle.read(func(p unsafe.Pointer) error {
		withCThread(func() {
			var w, req C.size_t
			status := C.sidereon_spp_solution_system_clocks((*C.SidereonSppSolution)(p), nil, 0, &w, &req)
			if e := statusErrorLocked(uint32(status)); e != nil {
				op = e
				return
			}
			n, e := validateNativeQuery("SPP system clocks", uint64(w), uint64(req))
			if e != nil {
				op = e
				return
			}
			if _, e = checkedNativeAllocationSize(n, unsafe.Sizeof(C.SidereonSppSystemClock{})); e != nil {
				op = e
				return
			}
			rows := make([]C.SidereonSppSystemClock, n)
			var ptr *C.SidereonSppSystemClock
			if n > 0 {
				ptr = &rows[0]
			}
			w, req = 0, 0
			status = C.sidereon_spp_solution_system_clocks((*C.SidereonSppSolution)(p), ptr, C.size_t(n), &w, &req)
			if e := statusErrorLocked(uint32(status)); e != nil {
				op = e
				return
			}
			m, e := validateNativeOutput("SPP system clocks", n, uint64(w), uint64(req))
			if e != nil {
				op = e
				return
			}
			out = make([]NativeSPPSystemClock, m)
			for i := range out {
				out[i] = NativeSPPSystemClock{System: uint32(rows[i].system), ReceiverS: float64(rows[i].rx_clock_s)}
				if out[i].System > 6 {
					op = invalidArgument("invalid GNSS system returned by native code")
					return
				}
			}
		})
		return op
	})
	return out, err
}
func (s *SppSolutionHandle) SystemTDOPs() ([]NativeSPPSystemTDOP, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	var out []NativeSPPSystemTDOP
	var op error
	err := s.handle.read(func(p unsafe.Pointer) error {
		withCThread(func() {
			var w, req C.size_t
			status := C.sidereon_spp_solution_system_tdops((*C.SidereonSppSolution)(p), nil, 0, &w, &req)
			if e := statusErrorLocked(uint32(status)); e != nil {
				op = e
				return
			}
			n, e := validateNativeQuery("SPP system TDOPs", uint64(w), uint64(req))
			if e != nil {
				op = e
				return
			}
			if _, e = checkedNativeAllocationSize(n, unsafe.Sizeof(C.SidereonSppSystemTdop{})); e != nil {
				op = e
				return
			}
			rows := make([]C.SidereonSppSystemTdop, n)
			var ptr *C.SidereonSppSystemTdop
			if n > 0 {
				ptr = &rows[0]
			}
			w, req = 0, 0
			status = C.sidereon_spp_solution_system_tdops((*C.SidereonSppSolution)(p), ptr, C.size_t(n), &w, &req)
			if e := statusErrorLocked(uint32(status)); e != nil {
				op = e
				return
			}
			m, e := validateNativeOutput("SPP system TDOPs", n, uint64(w), uint64(req))
			if e != nil {
				op = e
				return
			}
			out = make([]NativeSPPSystemTDOP, m)
			for i := range out {
				out[i] = NativeSPPSystemTDOP{System: uint32(rows[i].system), TDOP: float64(rows[i].tdop)}
				if out[i].System > 6 {
					op = invalidArgument("invalid GNSS system returned by native code")
					return
				}
			}
		})
		return op
	})
	return out, err
}

func RINEXSPPOptionsInit() (NativeRinexSPPOptions, error) {
	var c C.SidereonRinexSppOptions
	var err error
	withCThread(func() { err = statusErrorLocked(uint32(C.sidereon_rinex_spp_options_init(&c))) })
	if err != nil {
		return NativeRinexSPPOptions{}, err
	}
	out := NativeRinexSPPOptions{Ionosphere: bool(c.ionosphere), Troposphere: bool(c.troposphere), InitialGuessEnabled: bool(c.initial_guess_enabled), PressureHPA: float64(c.pressure_hpa), TemperatureK: float64(c.temperature_k), RelativeHumidity: float64(c.relative_humidity), RobustEnabled: bool(c.robust_enabled), Robust: NativeSPPRobustConfig{HuberK: float64(c.robust.huber_k), ScaleFloorM: float64(c.robust.scale_floor_m), MaxOuter: uint64(c.robust.max_outer), OuterToleranceM: float64(c.robust.outer_tol_m)}}
	for i := 0; i < 4; i++ {
		out.InitialGuess[i] = float64(c.initial_guess[i])
	}
	return out, nil
}
func SPPInputsV2Init() (SppInputsV2, error) {
	var c C.SidereonSppInputsV2
	if err := statusCall(func() C.enum_SidereonStatus { return C.sidereon_spp_inputs_v2_init(&c) }); err != nil {
		return SppInputsV2{}, err
	}
	return sppInputsV2FromC(c)
}

func SolveSPPFromRINEXObs(broadcast *BroadcastEphemeris, obs *RinexObs, options *NativeRinexSPPOptions, withGeodetic bool, policy *NativeSPPSolvePolicy) (*RinexSPPSolutions, error) {
	if broadcast == nil || broadcast.resource == nil || obs == nil || obs.resource == nil {
		return nil, ErrClosed
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	var coptions *C.SidereonRinexSppOptions
	var err error
	if options != nil {
		coptions, err = makeRinexOptions(*options, alloc)
		if err != nil {
			return nil, err
		}
	}
	models := NativeSPPModelOptions{}
	if options != nil {
		models = options.Models
	}
	cmodels, err := makeSppModels(models)
	if err != nil {
		return nil, err
	}
	var cpolicy *C.SidereonSppSolvePolicy
	if policy != nil {
		bytes, e := checkedNativeAllocationSize(1, unsafe.Sizeof(C.SidereonSppSolvePolicy{}))
		if e != nil {
			return nil, e
		}
		memory, e := alloc.malloc(bytes, "SPP solve policy")
		if e != nil {
			return nil, e
		}
		cpolicy = (*C.SidereonSppSolvePolicy)(memory)
		if e = nativePolicy(*policy, cpolicy); e != nil {
			return nil, e
		}
	}
	var out *C.SidereonRinexSppSolutions
	err = withNativeHandles([]nativeHandleInput{{resource: broadcast.resource}, {resource: obs.resource}}, func(pointers []unsafe.Pointer) error {
		var operationErr error
		withCThread(func() {
			status := C.sidereon_solve_spp_from_rinex_obs_with_models((*C.SidereonBroadcastEphemeris)(pointers[0]), (*C.SidereonRinexObs)(pointers[1]), coptions, cmodels, C.bool(withGeodetic), cpolicy, &out)
			operationErr = statusErrorLocked(uint32(status))
		})
		return operationErr
	})
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_rinex_spp_solutions_free(out) })
		}
		return nil, err
	}
	return newRinexSPPSolutions(out)
}

func SPPInputsFromRINEXObs(obs *RinexObs, broadcast *BroadcastEphemeris, options *NativeRinexSPPOptions) (*RinexSPPInputs, error) {
	if obs == nil || obs.resource == nil || broadcast == nil || broadcast.resource == nil {
		return nil, ErrClosed
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	var coptions *C.SidereonRinexSppOptions
	var err error
	if options != nil {
		coptions, err = makeRinexOptions(*options, alloc)
		if err != nil {
			return nil, err
		}
	}
	models := NativeSPPModelOptions{}
	if options != nil {
		models = options.Models
	}
	cmodels, err := makeSppModels(models)
	if err != nil {
		return nil, err
	}
	var out *C.SidereonRinexSppInputs
	err = withNativeHandles([]nativeHandleInput{{resource: obs.resource}, {resource: broadcast.resource}}, func(pointers []unsafe.Pointer) error {
		var operationErr error
		withCThread(func() {
			status := C.sidereon_spp_inputs_from_rinex_obs_with_models((*C.SidereonRinexObs)(pointers[0]), (*C.SidereonBroadcastEphemeris)(pointers[1]), coptions, cmodels, &out)
			operationErr = statusErrorLocked(uint32(status))
		})
		return operationErr
	})
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_rinex_spp_inputs_free(out) })
		}
		return nil, err
	}
	return newRinexSPPInputs(out)
}

// FallbackOptionsInit returns the native defaults of the fallback solve.
func FallbackOptionsInit() (FallbackOptions, error) {
	var raw C.SidereonFallbackOptions
	if err := callStatus(func() uint32 {
		return uint32(C.sidereon_fallback_options_init(&raw))
	}); err != nil {
		return FallbackOptions{}, err
	}
	return FallbackOptions{
		Staleness:          StalenessPolicy{MaxStalenessS: float64(raw.staleness.max_staleness_s)},
		NequickGArithmetic: uint32(raw.nequick_g_arithmetic),
	}, nil
}

// SolveWithFallback solves over the precise products and takes the fallback source
// where they do not reach.
func SolveWithFallback(precise []*SP3, fallback EphemerisSourceRef, input SppInputsV3, options *FallbackOptions) (*SourcedSolution, error) {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	grids := []SppInputsV3{input}
	if options != nil && options.BroadcastInputs != nil {
		grids = append(grids, *options.BroadcastInputs)
	}
	targets, err := sbasGridLockTargets(grids)
	if err != nil {
		return nil, err
	}
	keys := make([]uintptr, len(precise))
	for i, item := range precise {
		if item == nil || item.handle == nil {
			return nil, ErrClosed
		}
		keys[i] = uintptr(unsafe.Pointer(item.handle))
		targets = append(targets, lockTarget{key: keys[i], lock: item.handle.with})
	}
	count, err := checkedNativeSize(len(precise))
	if err != nil {
		return nil, err
	}
	var array **C.SidereonSp3
	if len(precise) != 0 {
		bytes, err := checkedNativeAllocationSize(len(precise), unsafe.Sizeof((*C.SidereonSp3)(nil)))
		if err != nil {
			return nil, err
		}
		memory, err := alloc.malloc(bytes, "precise SP3 pointers")
		if err != nil {
			return nil, err
		}
		array = (**C.SidereonSp3)(memory)
	}
	var out *C.SidereonSourcedSolution
	err = withEphemerisSourceRef(fallback, targets, func(ref *C.SidereonEphemerisSourceRef, resolved map[uintptr]unsafe.Pointer) error {
		if array != nil {
			rows := unsafe.Slice(array, len(keys))
			for i, key := range keys {
				rows[i] = (*C.SidereonSp3)(resolved[key])
			}
		}
		return withCThreadError(func() error {
			cinput, err := makeSppV3(input, resolvedSBASGrid(input, resolved), alloc)
			if err != nil {
				return err
			}
			coptions, err := makeFallbackOptions(options, resolved, alloc)
			if err != nil {
				return err
			}
			return fallbackStatusErrorLocked(C.sidereon_solve_with_fallback_with_source(array, count, ref, cinput, coptions, &out))
		})
	})
	runtime.KeepAlive(precise)
	keepSppV3Alive(grids)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_sourced_solution_free(out) })
		}
		return nil, err
	}
	if out == nil {
		return nil, missingNativeHandle("fallback solution")
	}
	return &SourcedSolution{handle: newPositioningHandle(unsafe.Pointer(out), releaseSourcedSolution)}, nil
}

func makeFallbackOptions(options *FallbackOptions, resolved map[uintptr]unsafe.Pointer, alloc *cRtkAlloc) (*C.SidereonFallbackOptions, error) {
	if options == nil {
		return nil, nil
	}
	memory, err := alloc.malloc(unsafe.Sizeof(C.SidereonFallbackOptions{}), "fallback options")
	if err != nil {
		return nil, err
	}
	dst := (*C.SidereonFallbackOptions)(memory)
	if err := statusErrorLocked(uint32(C.sidereon_fallback_options_init(dst))); err != nil {
		return nil, err
	}
	dst.staleness.max_staleness_s = C.double(options.Staleness.MaxStalenessS)
	dst.nequick_g_arithmetic = C.uint32_t(options.NequickGArithmetic)
	if options.Policy != nil {
		memory, err := alloc.malloc(unsafe.Sizeof(C.SidereonSppSolvePolicy{}), "fallback solve policy")
		if err != nil {
			return nil, err
		}
		policy := (*C.SidereonSppSolvePolicy)(memory)
		if err := nativePolicy(*options.Policy, policy); err != nil {
			return nil, err
		}
		dst.policy = policy
	}
	if options.BroadcastInputs != nil {
		inputs, err := makeSppV3(*options.BroadcastInputs, resolvedSBASGrid(*options.BroadcastInputs, resolved), alloc)
		if err != nil {
			return nil, err
		}
		dst.broadcast_inputs = inputs
	}
	return dst, nil
}

func sppValidationPolicy(v NativeSolutionValidationOptions) NativeSPPSolvePolicy {
	return NativeSPPSolvePolicy{UseValidationOptions: true, Validation: NativeSPPValidationOptions{MaxGDOPEnabled: v.HasMaxGDOP, MaxGDOP: v.MaxGDOP, MaxPDOPEnabled: v.HasMaxPDOP, MaxPDOP: v.MaxPDOP, MinPlausibleRadiusM: v.MinPlausibleRadiusM, MaxPlausibleRadiusM: v.MaxPlausibleRadiusM, MaxConvergedResidualRMSM: v.MaxConvergedResidualRMSM}}
}
