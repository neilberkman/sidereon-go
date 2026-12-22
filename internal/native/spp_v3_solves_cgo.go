//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
*/
import "C"

import (
	"errors"
	"runtime"
	"unsafe"
)

func sbasGridLockTargets(inputs []SppInputsV3) ([]lockTarget, error) {
	var targets []lockTarget
	for _, input := range inputs {
		if input.SBASIono == nil {
			continue
		}
		if input.SBASIono.handle == nil {
			return nil, ErrClosed
		}
		h := input.SBASIono.handle
		targets = append(targets, lockTarget{key: uintptr(unsafe.Pointer(h)), lock: h.read})
	}
	return targets, nil
}

func resolvedSBASGrid(input SppInputsV3, resolved map[uintptr]unsafe.Pointer) *C.SidereonSbasIonoGrid {
	if input.SBASIono == nil {
		return nil
	}
	return (*C.SidereonSbasIonoGrid)(resolved[uintptr(unsafe.Pointer(input.SBASIono.handle))])
}

func makeSppV3Array(values []SppInputsV3, resolved map[uintptr]unsafe.Pointer, alloc *cRtkAlloc) (*C.SidereonSppInputsV3, C.size_t, error) {
	count, err := checkedNativeSize(len(values))
	if err != nil || len(values) == 0 {
		return nil, count, err
	}
	bytes, err := checkedNativeAllocationSize(len(values), unsafe.Sizeof(C.SidereonSppInputsV3{}))
	if err != nil {
		return nil, 0, err
	}
	memory, err := alloc.malloc(bytes, "SPP V3 input array")
	if err != nil {
		return nil, 0, err
	}
	rows := unsafe.Slice((*C.SidereonSppInputsV3)(memory), len(values))
	for i, value := range values {
		if err := fillSppV3(&rows[i], value, resolvedSBASGrid(value, resolved), alloc); err != nil {
			return nil, 0, err
		}
	}
	return &rows[0], count, nil
}

func keepSppV3Alive(values []SppInputsV3) {
	for i := range values {
		runtime.KeepAlive(values[i].Base.Base.Observations)
		runtime.KeepAlive(values[i].SBASIono)
	}
}

// SolveSPPBatchV3 solves independent epochs with the complete V3 inputs. C
// refuses a per-epoch solve policy other than the default; the batch policy
// is the policy argument.
func SolveSPPBatchV3(sp3 *SP3, inputs []SppInputsV3, withGeodetic, parallel bool, policy NativeSPPSolvePolicy, nequickGArithmetic uint32) (*SPPBatch, error) {
	if sp3 == nil || sp3.handle == nil {
		return nil, ErrClosed
	}
	targets, err := sbasGridLockTargets(inputs)
	if err != nil {
		return nil, err
	}
	var cpolicy C.SidereonSppSolvePolicy
	if err := nativePolicy(policy, &cpolicy); err != nil {
		return nil, err
	}
	targets = append(targets, lockTarget{key: uintptr(unsafe.Pointer(sp3.handle)), lock: sp3.handle.with})
	alloc := new(cRtkAlloc)
	defer alloc.close()
	var out *C.SidereonSppBatch
	err = withDeduplicatedLocks(targets, func(resolved map[uintptr]unsafe.Pointer) error {
		rows, count, buildErr := makeSppV3Array(inputs, resolved, alloc)
		if buildErr != nil {
			return buildErr
		}
		sp3Pointer := (*C.SidereonSp3)(resolved[uintptr(unsafe.Pointer(sp3.handle))])
		return statusCall(func() C.enum_SidereonStatus {
			if parallel {
				if nequickGArithmetic != NequickGArithmeticExact {
					return C.sidereon_solve_spp_batch_parallel_v3_with_nequick_g_arithmetic(sp3Pointer, rows, count, C.bool(withGeodetic), &cpolicy, C.uint32_t(nequickGArithmetic), &out)
				}
				return C.sidereon_solve_spp_batch_parallel_v3(sp3Pointer, rows, count, C.bool(withGeodetic), &cpolicy, &out)
			}
			if nequickGArithmetic != NequickGArithmeticExact {
				return C.sidereon_solve_spp_batch_serial_v3_with_nequick_g_arithmetic(sp3Pointer, rows, count, C.bool(withGeodetic), &cpolicy, C.uint32_t(nequickGArithmetic), &out)
			}
			return C.sidereon_solve_spp_batch_serial_v3(sp3Pointer, rows, count, C.bool(withGeodetic), &cpolicy, &out)
		})
	})
	keepSppV3Alive(inputs)
	runtime.KeepAlive(sp3)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_spp_batch_free(out) })
		}
		return nil, err
	}
	return newSppBatch(out)
}

func makeSppBatchInputV3Array(values []SppInputsV3, resolved map[uintptr]unsafe.Pointer, alloc *cRtkAlloc) (*C.SidereonSppBatchInputV3, C.size_t, error) {
	count, err := checkedNativeSize(len(values))
	if err != nil || len(values) == 0 {
		return nil, count, err
	}
	bytes, err := checkedNativeAllocationSize(len(values), unsafe.Sizeof(C.SidereonSppBatchInputV3{}))
	if err != nil {
		return nil, 0, err
	}
	memory, err := alloc.malloc(bytes, "SPP V3 batch input array")
	if err != nil {
		return nil, 0, err
	}
	rows := unsafe.Slice((*C.SidereonSppBatchInputV3)(memory), len(values))
	for i, value := range values {
		row := &rows[i]
		if err := callStatus(func() uint32 { return uint32(C.sidereon_spp_batch_input_v3_init(row)) }); err != nil {
			return nil, 0, err
		}
		if err := fillSppV3(&row.inputs, value, resolvedSBASGrid(value, resolved), alloc); err != nil {
			return nil, 0, err
		}
	}
	return &rows[0], count, nil
}

// SolveSPPBatchV3Serial solves independent epochs serially, each with its
// own complete V3 inputs, geodetic flag (Base.Base.WithGeodetic), and solve
// policy (Base.Policy).
func SolveSPPBatchV3Serial(sp3 *SP3, inputs []SppInputsV3, nequickGArithmetic uint32) (*SPPBatch, error) {
	if sp3 == nil || sp3.handle == nil {
		return nil, ErrClosed
	}
	targets, err := sbasGridLockTargets(inputs)
	if err != nil {
		return nil, err
	}
	targets = append(targets, lockTarget{key: uintptr(unsafe.Pointer(sp3.handle)), lock: sp3.handle.with})
	alloc := new(cRtkAlloc)
	defer alloc.close()
	var out *C.SidereonSppBatch
	err = withDeduplicatedLocks(targets, func(resolved map[uintptr]unsafe.Pointer) error {
		rows, count, buildErr := makeSppBatchInputV3Array(inputs, resolved, alloc)
		if buildErr != nil {
			return buildErr
		}
		sp3Pointer := (*C.SidereonSp3)(resolved[uintptr(unsafe.Pointer(sp3.handle))])
		return statusCall(func() C.enum_SidereonStatus {
			if nequickGArithmetic != NequickGArithmeticExact {
				return C.sidereon_solve_spp_batch_v3_serial_with_nequick_g_arithmetic(sp3Pointer, rows, count, C.uint32_t(nequickGArithmetic), &out)
			}
			return C.sidereon_solve_spp_batch_v3_serial(sp3Pointer, rows, count, &out)
		})
	})
	keepSppV3Alive(inputs)
	runtime.KeepAlive(sp3)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_spp_batch_free(out) })
		}
		return nil, err
	}
	return newSppBatch(out)
}

// SolveSPPV3AtExactEpoch solves one epoch at an exact receive epoch against
// any ephemeris source with the complete V3 inputs.
func SolveSPPV3AtExactEpoch(src EphemerisSourceRef, input SppInputsV3, receiveEpoch *ExactEpoch, nequickGArithmetic uint32) (*SppSolutionHandle, error) {
	if receiveEpoch == nil || receiveEpoch.handle == nil {
		return nil, ErrClosed
	}
	targets, err := sbasGridLockTargets([]SppInputsV3{input})
	if err != nil {
		return nil, err
	}
	epochKey := uintptr(unsafe.Pointer(receiveEpoch.handle))
	targets = append(targets, lockTarget{key: epochKey, lock: receiveEpoch.handle.with})
	alloc := new(cRtkAlloc)
	defer alloc.close()
	var out *C.SidereonSppSolution
	err = withEphemerisSourceRef(src, targets, func(ref *C.SidereonEphemerisSourceRef, resolved map[uintptr]unsafe.Pointer) error {
		cInput, buildErr := makeSppV3(input, resolvedSBASGrid(input, resolved), alloc)
		if buildErr != nil {
			return buildErr
		}
		return statusCall(func() C.enum_SidereonStatus {
			if nequickGArithmetic != NequickGArithmeticExact {
				return C.sidereon_solve_spp_v3_at_exact_epoch_with_nequick_g_arithmetic(ref, cInput, (*C.SidereonExactEpoch)(resolved[epochKey]), C.uint32_t(nequickGArithmetic), &out)
			}
			return C.sidereon_solve_spp_v3_at_exact_epoch(ref, cInput, (*C.SidereonExactEpoch)(resolved[epochKey]), &out)
		})
	})
	keepSppV3Alive([]SppInputsV3{input})
	runtime.KeepAlive(receiveEpoch)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_spp_solution_free(out) })
		}
		return nil, err
	}
	return newSppHandle(out)
}

func solveDopplerV3(primaryKey uintptr, primaryLock func(func(unsafe.Pointer) error) error, broadcast bool, input SppInputsV3, observations []NativeSppDopplerObservation, options *DopplerVelocityOptions, nequickGArithmetic uint32) (NativeSppDopplerResult, error) {
	targets, err := sbasGridLockTargets([]SppInputsV3{input})
	if err != nil {
		return NativeSppDopplerResult{}, err
	}
	targets = append(targets, lockTarget{key: primaryKey, lock: primaryLock})
	alloc := new(cRtkAlloc)
	defer alloc.close()
	rows, count, err := makeDopplerRows(observations, alloc)
	if err != nil {
		return NativeSppDopplerResult{}, err
	}
	var result NativeSppDopplerResult
	err = withDeduplicatedLocks(targets, func(resolved map[uintptr]unsafe.Pointer) error {
		cInput, buildErr := makeSppV3(input, resolvedSBASGrid(input, resolved), alloc)
		if buildErr != nil {
			return buildErr
		}
		cOptsPtr, cOpts := cDopplerVelocityOptions(options)
		if cOptsPtr != nil {
			cOptsPtr = &cOpts
		}
		return withCThreadError(func() error {
			var out *C.SidereonSppDopplerSolution
			var status C.enum_SidereonStatus
			if broadcast {
				if nequickGArithmetic != NequickGArithmeticExact {
					status = C.sidereon_solve_broadcast_with_doppler_velocity_v3_with_nequick_g_arithmetic((*C.SidereonBroadcastEphemeris)(resolved[primaryKey]), cInput, rows, count, cOptsPtr, C.uint32_t(nequickGArithmetic), &out)
				} else {
					status = C.sidereon_solve_broadcast_with_doppler_velocity_v3((*C.SidereonBroadcastEphemeris)(resolved[primaryKey]), cInput, rows, count, cOptsPtr, &out)
				}
			} else {
				if nequickGArithmetic != NequickGArithmeticExact {
					status = C.sidereon_solve_spp_with_doppler_velocity_v3_with_nequick_g_arithmetic((*C.SidereonSp3)(resolved[primaryKey]), cInput, rows, count, cOptsPtr, C.uint32_t(nequickGArithmetic), &out)
				} else {
					status = C.sidereon_solve_spp_with_doppler_velocity_v3((*C.SidereonSp3)(resolved[primaryKey]), cInput, rows, count, cOptsPtr, &out)
				}
			}
			if err := statusErrorLocked(uint32(status)); err != nil {
				if out != nil {
					C.sidereon_spp_doppler_solution_free(out)
				}
				return err
			}
			if out == nil {
				return errors.New("sidereon: native SPP Doppler solve returned no solution")
			}
			defer C.sidereon_spp_doppler_solution_free(out)
			var readErr error
			result, readErr = readSPPDopplerResultLocked(out)
			return readErr
		})
	})
	keepSppV3Alive([]SppInputsV3{input})
	if err != nil {
		return NativeSppDopplerResult{}, err
	}
	return result, nil
}

// SolveSPPWithDopplerV3 solves SPP and Doppler velocity from an SP3 product
// with the complete V3 inputs.
func SolveSPPWithDopplerV3(sp3 *SP3, input SppInputsV3, observations []NativeSppDopplerObservation, options *DopplerVelocityOptions, nequickGArithmetic uint32) (NativeSppDopplerResult, error) {
	if sp3 == nil || sp3.handle == nil {
		return NativeSppDopplerResult{}, ErrClosed
	}
	result, err := solveDopplerV3(uintptr(unsafe.Pointer(sp3.handle)), sp3.handle.with, false, input, observations, options, nequickGArithmetic)
	runtime.KeepAlive(sp3)
	return result, err
}

// SolveBroadcastWithDopplerV3 solves SPP and Doppler velocity from broadcast
// ephemerides with the complete V3 inputs.
func SolveBroadcastWithDopplerV3(broadcast *BroadcastEphemeris, input SppInputsV3, observations []NativeSppDopplerObservation, options *DopplerVelocityOptions, nequickGArithmetic uint32) (NativeSppDopplerResult, error) {
	if broadcast == nil || broadcast.resource == nil {
		return NativeSppDopplerResult{}, ErrClosed
	}
	result, err := solveDopplerV3(uintptr(unsafe.Pointer(broadcast.resource)), broadcast.resource.with, true, input, observations, options, nequickGArithmetic)
	runtime.KeepAlive(broadcast)
	return result, err
}

// dgnssV3PolicyRefusedByC reports whether C refuses the solve policy of
// inputs, which it checks before anything else.
func dgnssV3PolicyRefusedByC(inputs *C.SidereonSppInputsV3) bool {
	return dgnssPolicyRefusedByC(&inputs.base) || refuseDgnssPolicy(&inputs.base) != nil
}

// SolveDgnssPositionV3 solves with the complete V3 inputs. The QZSS clock,
// robust loss, pseudorange code, and GLONASS channels reach the solve. The
// DGNSS solve applies no atmospheric correction, so the ionosphere and
// troposphere switches, BeiDou Klobuchar, Galileo NeQuick-G, an SBAS grid,
// and a troposphere model other than the default are refused; C refuses a
// solve policy other than the default.
func SolveDgnssPositionV3(sp3 *SP3, basePosition [3]float64, base, rover []DgnssCodeObservation, value SppInputsV3) (*DgnssSolution, error) {
	if sp3 == nil || sp3.handle == nil {
		return nil, ErrClosed
	}
	targets, err := sbasGridLockTargets([]SppInputsV3{value})
	if err != nil {
		return nil, err
	}
	sp3Key := uintptr(unsafe.Pointer(sp3.handle))
	targets = append(targets, lockTarget{key: sp3Key, lock: sp3.handle.with})
	alloc := new(cRtkAlloc)
	defer alloc.close()
	baseObservations, err := makeDgnssObservations(base, alloc)
	if err != nil {
		return nil, err
	}
	roverObservations, err := makeDgnssObservations(rover, alloc)
	if err != nil {
		return nil, err
	}
	baseCount, err := checkedNativeSize(len(base))
	if err != nil {
		return nil, err
	}
	roverCount, err := checkedNativeSize(len(rover))
	if err != nil {
		return nil, err
	}
	var basePositionC [3]C.double
	for i := range basePosition {
		basePositionC[i] = C.double(basePosition[i])
	}
	var pointer *C.SidereonDgnssSolution
	err = withDeduplicatedLocks(targets, func(resolved map[uintptr]unsafe.Pointer) error {
		inputs, buildErr := makeSppV3(value, resolvedSBASGrid(value, resolved), alloc)
		if buildErr != nil {
			return buildErr
		}
		if !dgnssV3PolicyRefusedByC(inputs) {
			if err := refuseDgnssV3Atmosphere(value, inputs); err != nil {
				return err
			}
		}
		return withCThreadError(func() error {
			status := C.sidereon_dgnss_position_solve_v3((*C.SidereonSp3)(resolved[sp3Key]), &basePositionC[0], baseObservations, baseCount, roverObservations, roverCount, inputs, &pointer)
			if err := statusErrorLocked(uint32(status)); err != nil {
				if pointer != nil {
					C.sidereon_dgnss_solution_free(pointer)
					pointer = nil
				}
				return err
			}
			return nil
		})
	})
	keepSppV3Alive([]SppInputsV3{value})
	runtime.KeepAlive(sp3)
	if err != nil {
		return nil, err
	}
	return newDgnssSolution(pointer)
}

func refuseDgnssV3Atmosphere(value SppInputsV3, inputs *C.SidereonSppInputsV3) error {
	var defaults C.SidereonSppInputsV3
	if err := callStatus(func() uint32 { return uint32(C.sidereon_spp_inputs_v3_init(&defaults)) }); err != nil {
		return err
	}
	atmospheric := func(field, want string) error {
		return invalidArgument("the DGNSS solve applies no atmospheric correction; " + field + " must be " + want)
	}
	switch {
	case value.Base.Base.Ionosphere:
		return atmospheric("Base.Base.Ionosphere", "false")
	case value.Base.Base.Troposphere:
		return atmospheric("Base.Base.Troposphere", "false")
	case value.Base.BeidouEnabled:
		return atmospheric("Base.BeidouKlobucharEnabled", "false")
	case value.GalileoNeQuickPresent:
		return atmospheric("GalileoNeQuickEnabled", "false")
	case value.SBASIono != nil:
		return atmospheric("SBASIono", "nil")
	case inputs.models.troposphere_model != defaults.models.troposphere_model:
		return atmospheric("the troposphere model", "the default")
	}
	return nil
}

// StaticPositionEpochV3Init returns the default V3 static-position epoch
// inputs.
func StaticPositionEpochV3Init() (SppInputsV3, error) {
	var raw C.SidereonStaticPositionEpochV3
	if err := callStatus(func() uint32 { return uint32(C.sidereon_static_position_epoch_v3_init(&raw)) }); err != nil {
		return SppInputsV3{}, err
	}
	base, err := sppInputsV2FromC(raw.inputs.base)
	if err != nil {
		return SppInputsV3{}, err
	}
	base.Models = NativeSPPModelOptions{QZSSClock: uint32(raw.inputs.models.qzss_clock), TroposphereModel: uint32(raw.inputs.models.troposphere_model)}
	return SppInputsV3{
		Base:                  base,
		PseudorangeCode:       uint32(raw.inputs.base.base.pseudorange_code),
		GalileoNeQuickPresent: bool(raw.inputs.galileo_nequick.present),
		GalileoNeQuickAI0:     float64(raw.inputs.galileo_nequick.ai0),
		GalileoNeQuickAI1:     float64(raw.inputs.galileo_nequick.ai1),
		GalileoNeQuickAI2:     float64(raw.inputs.galileo_nequick.ai2),
	}, nil
}

func makeStaticEpochsV3(values []StaticPositionEpochV3Input, resolved map[uintptr]unsafe.Pointer, arena *staticArena) (*C.SidereonStaticPositionEpochV3, C.size_t, error) {
	count, err := checkedNativeSize(len(values))
	if err != nil || len(values) == 0 {
		return nil, count, err
	}
	memory, err := arena.calloc(len(values), unsafe.Sizeof(C.SidereonStaticPositionEpochV3{}), "static position V3 epochs")
	if err != nil {
		return nil, 0, err
	}
	rows := unsafe.Slice((*C.SidereonStaticPositionEpochV3)(memory), len(values))
	for index, value := range values {
		row := &rows[index]
		if err := callStatus(func() uint32 { return uint32(C.sidereon_static_position_epoch_v3_init(row)) }); err != nil {
			return nil, 0, err
		}
		if err := fillSppV3(&row.inputs, value.Inputs, resolvedSBASGrid(value.Inputs, resolved), &arena.alloc); err != nil {
			return nil, 0, err
		}
		if len(value.Weights) != 0 {
			weightCount, err := checkedNativeSize(len(value.Weights))
			if err != nil {
				return nil, 0, err
			}
			weightMemory, err := arena.calloc(len(value.Weights), unsafe.Sizeof(C.double(0)), "static position weights")
			if err != nil {
				return nil, 0, err
			}
			weights := unsafe.Slice((*C.double)(weightMemory), len(value.Weights))
			for i, weight := range value.Weights {
				weights[i] = C.double(weight)
			}
			row.weights = &weights[0]
			row.weight_count = weightCount
		}
	}
	return &rows[0], count, nil
}

func solveStaticPositionV3(primaryKey uintptr, primaryLock func(func(unsafe.Pointer) error) error, broadcast bool, epochs []StaticPositionEpochV3Input, options *StaticPositionOptionsInput, nequickGArithmetic uint32) (*StaticPositionSolution, uint32, error) {
	inputs := make([]SppInputsV3, len(epochs))
	for i := range epochs {
		inputs[i] = epochs[i].Inputs
	}
	targets, err := sbasGridLockTargets(inputs)
	if err != nil {
		return nil, 0, err
	}
	targets = append(targets, lockTarget{key: primaryKey, lock: primaryLock})
	arena := new(staticArena)
	defer arena.close()
	optionMemory, err := arena.calloc(1, unsafe.Sizeof(C.SidereonStaticPositionOptionsV2{}), "static-position V2 options")
	if err != nil {
		return nil, 0, err
	}
	optionPointer := (*C.SidereonStaticPositionOptionsV2)(optionMemory)
	if err := callStatus(func() uint32 { return uint32(C.sidereon_static_position_options_v2_init(optionPointer)) }); err != nil {
		return nil, 0, err
	}
	if options != nil {
		baseOptions, optionErr := makeStaticOptions(*options, arena)
		if optionErr != nil {
			return nil, 0, optionErr
		}
		optionPointer.base = *baseOptions
		models, modelErr := makeSppModels(options.Models)
		if modelErr != nil {
			return nil, 0, modelErr
		}
		optionPointer.models = *models
	}
	var kind C.enum_SidereonStaticPositionErrorKind
	var pointer *C.SidereonStaticPositionSolution
	err = withDeduplicatedLocks(targets, func(resolved map[uintptr]unsafe.Pointer) error {
		epochPointer, epochCount, buildErr := makeStaticEpochsV3(epochs, resolved, arena)
		if buildErr != nil {
			return buildErr
		}
		return withCThreadError(func() error {
			var status C.enum_SidereonStatus
			if broadcast {
				if nequickGArithmetic != NequickGArithmeticExact {
					status = C.sidereon_solve_static_position_broadcast_v3_with_nequick_g_arithmetic((*C.SidereonBroadcastEphemeris)(resolved[primaryKey]), epochPointer, epochCount, optionPointer, C.uint32_t(nequickGArithmetic), &kind, &pointer)
				} else {
					status = C.sidereon_solve_static_position_broadcast_v3((*C.SidereonBroadcastEphemeris)(resolved[primaryKey]), epochPointer, epochCount, optionPointer, &kind, &pointer)
				}
			} else {
				if nequickGArithmetic != NequickGArithmeticExact {
					status = C.sidereon_solve_static_position_sp3_v3_with_nequick_g_arithmetic((*C.SidereonSp3)(resolved[primaryKey]), epochPointer, epochCount, optionPointer, C.uint32_t(nequickGArithmetic), &kind, &pointer)
				} else {
					status = C.sidereon_solve_static_position_sp3_v3((*C.SidereonSp3)(resolved[primaryKey]), epochPointer, epochCount, optionPointer, &kind, &pointer)
				}
			}
			if e := statusErrorLocked(uint32(status)); e != nil {
				if pointer != nil {
					C.sidereon_static_position_solution_free(pointer)
					pointer = nil
				}
				return e
			}
			return nil
		})
	})
	keepSppV3Alive(inputs)
	if kindErr := validateStaticPositionErrorKind(uint32(kind)); kindErr != nil {
		if pointer != nil {
			C.sidereon_static_position_solution_free(pointer)
		}
		return nil, 0, kindErr
	}
	if err != nil {
		return nil, uint32(kind), err
	}
	if pointer == nil {
		return nil, uint32(kind), errors.New("sidereon: native static-position solve returned no solution")
	}
	h, err := newStaticPositionSolution(pointer)
	if err != nil {
		C.sidereon_static_position_solution_free(pointer)
		return nil, 0, err
	}
	return h, uint32(kind), nil
}

// SolveStaticPositionSP3V3 solves a static position from an SP3 product with
// V3 epochs.
func SolveStaticPositionSP3V3(source *SP3, epochs []StaticPositionEpochV3Input, options *StaticPositionOptionsInput, nequickGArithmetic uint32) (*StaticPositionSolution, uint32, error) {
	if source == nil || source.handle == nil {
		return nil, 0, ErrClosed
	}
	h, kind, err := solveStaticPositionV3(uintptr(unsafe.Pointer(source.handle)), source.handle.with, false, epochs, options, nequickGArithmetic)
	runtime.KeepAlive(source)
	runtime.KeepAlive(epochs)
	return h, kind, err
}

// SolveStaticPositionBroadcastV3 solves a static position from broadcast
// ephemerides with V3 epochs.
func SolveStaticPositionBroadcastV3(source *BroadcastEphemeris, epochs []StaticPositionEpochV3Input, options *StaticPositionOptionsInput, nequickGArithmetic uint32) (*StaticPositionSolution, uint32, error) {
	if source == nil || source.resource == nil {
		return nil, 0, ErrClosed
	}
	h, kind, err := solveStaticPositionV3(uintptr(unsafe.Pointer(source.resource)), source.resource.with, true, epochs, options, nequickGArithmetic)
	runtime.KeepAlive(source)
	runtime.KeepAlive(epochs)
	return h, kind, err
}
