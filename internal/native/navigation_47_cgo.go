//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
#include <stdlib.h>
*/
import "C"

import (
	"errors"
	"runtime"
	"unsafe"
)

func DefaultBroadcastOptions() (BroadcastOptions, error) {
	var raw C.SidereonBroadcastOptionsV1
	withCThread(func() {
		raw = C.sidereon_broadcast_options_v1_default()
	})
	return BroadcastOptions{
		SelectionPolicy: uint32(raw.selection_policy),
		BeiDouFirst:     uint32(raw.beidou_first),
		BeiDouSecond:    uint32(raw.beidou_second),
	}, nil
}

func (b *BroadcastEphemeris) SetOptions(options BroadcastOptions) error {
	if b == nil || b.resource == nil {
		return ErrClosed
	}
	cOpts := C.SidereonBroadcastOptionsV1{
		selection_policy: C.uint32_t(options.SelectionPolicy),
		beidou_first:     C.uint32_t(options.BeiDouFirst),
		beidou_second:    C.uint32_t(options.BeiDouSecond),
	}
	err := b.resource.withExclusive(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_broadcast_ephemeris_set_options_v1((*C.SidereonBroadcastEphemeris)(pointer), &cOpts))
		})
	})
	runtime.KeepAlive(b)
	return err
}

func cBroadcastGroupDelays(delays NativeBroadcastGroupDelays) C.SidereonBroadcastGroupDelays {
	return C.SidereonBroadcastGroupDelays{
		has_gps_tgd_s:            C.bool(delays.HasGPSTGD),
		gps_tgd_s:                C.double(delays.GPSTGD),
		has_galileo_bgd_e5a_e1_s: C.bool(delays.HasGalileoBGDE5AE1),
		galileo_bgd_e5a_e1_s:     C.double(delays.GalileoBGDE5AE1),
		has_galileo_bgd_e5b_e1_s: C.bool(delays.HasGalileoBGDE5BE1),
		galileo_bgd_e5b_e1_s:     C.double(delays.GalileoBGDE5BE1),
		has_beidou_tgd1_s:        C.bool(delays.HasBeiDouTGD1),
		beidou_tgd1_s:            C.double(delays.BeiDouTGD1),
		has_beidou_tgd2_s:        C.bool(delays.HasBeiDouTGD2),
		beidou_tgd2_s:            C.double(delays.BeiDouTGD2),
		has_cnav_isc_l1ca_s:      C.bool(delays.HasCNAVISCL1CA),
		cnav_isc_l1ca_s:          C.double(delays.CNAVISCL1CA),
		has_cnav_isc_l2c_s:       C.bool(delays.HasCNAVISCL2C),
		cnav_isc_l2c_s:           C.double(delays.CNAVISCL2C),
		has_cnav_isc_l5i5_s:      C.bool(delays.HasCNAVISCL5I5),
		cnav_isc_l5i5_s:          C.double(delays.CNAVISCL5I5),
		has_cnav_isc_l5q5_s:      C.bool(delays.HasCNAVISCL5Q5),
		cnav_isc_l5q5_s:          C.double(delays.CNAVISCL5Q5),
		has_cnav_isc_l1cd_s:      C.bool(delays.HasCNAVISCL1CD),
		cnav_isc_l1cd_s:          C.double(delays.CNAVISCL1CD),
		has_cnav_isc_l1cp_s:      C.bool(delays.HasCNAVISCL1CP),
		cnav_isc_l1cp_s:          C.double(delays.CNAVISCL1CP),
	}
}

func BroadcastBeiDouGroupDelays(delays NativeBroadcastGroupDelays, first, second uint32) (BeiDouGroupDelay, error) {
	cDelays := cBroadcastGroupDelays(delays)
	var out C.SidereonBeidouGroupDelay
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_broadcast_beidou_group_delays(&cDelays, C.uint32_t(first), C.uint32_t(second), &out))
	})
	return BeiDouGroupDelay{
		FirstDelayM:            float64(out.first_delay_m),
		SecondDelayM:           float64(out.second_delay_m),
		FirstFrequencyHz:       float64(out.first_frequency_hz),
		SecondFrequencyHz:      float64(out.second_frequency_hz),
		HasIonosphereFreeDelay: out.has_ionosphere_free_delay != 0,
		IonosphereFreeDelayM:   float64(out.ionosphere_free_delay_m),
	}, err
}

func (b *BroadcastEphemeris) BeiDouIonosphereFreeCodeAt(satellite string, receiveWholeJ2000S int64, receiveFractionS, firstM, secondM float64) (float64, error) {
	if b == nil || b.resource == nil {
		return 0, ErrClosed
	}
	var out C.double
	err := b.resource.with(func(pointer unsafe.Pointer) error {
		return withTokenError(satellite, "satellite", func(cSat *C.char) error {
			return statusErrorLocked(uint32(C.sidereon_broadcast_beidou_ionosphere_free_code_at(
				(*C.SidereonBroadcastEphemeris)(pointer),
				cSat,
				C.int64_t(receiveWholeJ2000S),
				C.double(receiveFractionS),
				C.double(firstM),
				C.double(secondM),
				&out,
			)))
		})
	})
	runtime.KeepAlive(b)
	return float64(out), err
}

func broadcastTransmissionTimeFromC(raw C.SidereonBroadcastTransmissionTime) BroadcastTransmissionTime {
	return BroadcastTransmissionTime{
		Satellite:   tokenFromC(raw.satellite),
		RecordKind:  uint32(raw.record_kind),
		RecordIndex: uint64(raw.record_index),
		HasStated:   raw.has_stated != 0,
		HasKnown:    raw.has_known != 0,
		StatedS:     float64(raw.stated_s),
		KnownS:      float64(raw.known_s),
	}
}

func copyTransmissionTimesLocked(label string, call func(*C.SidereonBroadcastTransmissionTime, C.size_t, *C.size_t, *C.size_t) C.enum_SidereonStatus) ([]BroadcastTransmissionTime, error) {
	var written, required C.size_t
	if err := statusErrorLocked(uint32(call(nil, 0, &written, &required))); err != nil {
		return nil, err
	}
	requiredInt, err := sizeTToInt(required, label+" count")
	if err != nil {
		return nil, err
	}
	if _, err := writtenToInt(written, 0, label+" query written count"); err != nil {
		return nil, err
	}
	if requiredInt == 0 {
		return []BroadcastTransmissionTime{}, nil
	}
	if _, err := checkedNativeAllocationSize(requiredInt, unsafe.Sizeof(C.SidereonBroadcastTransmissionTime{})); err != nil {
		return nil, err
	}
	buf := make([]C.SidereonBroadcastTransmissionTime, requiredInt)
	written, required = 0, 0
	if err := statusErrorLocked(uint32(call(&buf[0], C.size_t(len(buf)), &written, &required))); err != nil {
		return nil, err
	}
	count, err := validateTwoPassCounts(label, len(buf), requiredInt, uint64(written), uint64(required))
	if err != nil {
		return nil, err
	}
	out := make([]BroadcastTransmissionTime, count)
	for i := 0; i < count; i++ {
		out[i] = broadcastTransmissionTimeFromC(buf[i])
	}
	return out, nil
}

func (b *BroadcastEphemeris) TransmissionTimes() ([]BroadcastTransmissionTime, error) {
	if b == nil || b.resource == nil {
		return nil, ErrClosed
	}
	var out []BroadcastTransmissionTime
	err := b.resource.with(func(pointer unsafe.Pointer) error {
		var callErr error
		withCThread(func() {
			out, callErr = copyTransmissionTimesLocked("broadcast transmission times", func(buf *C.SidereonBroadcastTransmissionTime, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_broadcast_ephemeris_transmission_times((*C.SidereonBroadcastEphemeris)(pointer), buf, n, w, r)
			})
		})
		return callErr
	})
	runtime.KeepAlive(b)
	return out, err
}

func RINEXNavFrameTransmissionTimes(data []byte) ([]BroadcastTransmissionTime, error) {
	var out []BroadcastTransmissionTime
	err := withInputError(data, func(input *C.uint8_t, length C.size_t) error {
		var callErr error
		out, callErr = copyTransmissionTimesLocked("RINEX nav frame transmission times", func(buf *C.SidereonBroadcastTransmissionTime, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_rinex_nav_frame_transmission_times(input, length, buf, n, w, r)
		})
		return callErr
	})
	return out, err
}

func SolveSPPWithPlacementPseudoranges(src EphemerisSourceRef, input SppInputsV3, placement SPPPlacementOptions, nequickGArithmetic uint32) (*SppSolutionHandle, error) {
	placementCount, err := checkedNativeSize(len(placement.Pseudoranges))
	if err != nil {
		return nil, err
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	var allocs []unsafe.Pointer
	defer func() { freeNativeAllocs(allocs) }()
	var rowsPtr *C.SidereonSppPlacementPseudorange
	if len(placement.Pseudoranges) != 0 {
		size, sizeErr := checkedNativeAllocationSize(len(placement.Pseudoranges), unsafe.Sizeof(C.SidereonSppPlacementPseudorange{}))
		if sizeErr != nil {
			return nil, sizeErr
		}
		mem := C.calloc(1, C.size_t(size))
		if mem == nil {
			return nil, errors.New("sidereon: unable to allocate SPP placement pseudoranges")
		}
		allocs = append(allocs, mem)
		dst := unsafe.Slice((*C.SidereonSppPlacementPseudorange)(mem), len(placement.Pseudoranges))
		for i, row := range placement.Pseudoranges {
			satPtr, satErr := copyNativeCString(row.Satellite, "placement satellite")
			if satErr != nil {
				return nil, satErr
			}
			allocs = append(allocs, satPtr)
			dst[i] = C.SidereonSppPlacementPseudorange{
				satellite:     (*C.char)(satPtr),
				pseudorange_m: C.double(row.PseudorangeM),
			}
		}
		rowsPtr = &dst[0]
	}
	var biasCorrected C.uint8_t
	if placement.BeiDouIFBiasCorrected {
		biasCorrected = 1
	}
	cPlacement := C.SidereonSppPlacementOptionsV1{
		pseudoranges:             rowsPtr,
		count:                    placementCount,
		beidou_if_bias_corrected: biasCorrected,
	}
	var out *C.SidereonSppSolution
	err = withOptionalSBASIonoGrid(input.SBASIono, func(gridPtr *C.SidereonSbasIonoGrid) error {
		cInput, buildErr := makeSppV3(input, gridPtr, alloc)
		if buildErr != nil {
			return buildErr
		}
		return withEphemerisSourceRef(src, nil, func(ref *C.SidereonEphemerisSourceRef, _ map[uintptr]unsafe.Pointer) error {
			return statusCall(func() C.enum_SidereonStatus {
				if nequickGArithmetic != NequickGArithmeticExact {
					return C.sidereon_solve_spp_with_placement_pseudoranges_with_nequick_g_arithmetic(ref, cInput, &cPlacement, C.uint32_t(nequickGArithmetic), &out)
				}
				return C.sidereon_solve_spp_with_placement_pseudoranges(ref, cInput, &cPlacement, &out)
			})
		})
	})
	runtime.KeepAlive(input.Base.Base.Observations)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_spp_solution_free(out) })
		}
		return nil, err
	}
	return newSppHandle(out)
}

func cDopplerVelocityOptions(options *DopplerVelocityOptions) (*C.SidereonDopplerVelocityOptionsV1, C.SidereonDopplerVelocityOptionsV1) {
	if options == nil {
		return nil, C.SidereonDopplerVelocityOptionsV1{}
	}
	raw := C.SidereonDopplerVelocityOptionsV1{
		earth_rotation: C.uint32_t(options.EarthRotation),
	}
	return &raw, raw
}

func SolveSPPWithDopplerV2(sp3 *SP3, input SppInputsV2, observations []NativeSppDopplerObservation, options *DopplerVelocityOptions) (NativeSppDopplerResult, error) {
	if sp3 == nil || sp3.handle == nil {
		return NativeSppDopplerResult{}, ErrClosed
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	cinput, err := makeSppV2(input, alloc)
	if err != nil {
		return NativeSppDopplerResult{}, err
	}
	rows, count, err := makeDopplerRows(observations, alloc)
	if err != nil {
		return NativeSppDopplerResult{}, err
	}
	var out *C.SidereonSppDopplerSolution
	var result NativeSppDopplerResult
	err = sp3.handle.with(func(p unsafe.Pointer) error {
		cOptsPtr, cOpts := cDopplerVelocityOptions(options)
		if cOptsPtr != nil {
			cOptsPtr = &cOpts
		}
		return withCThreadError(func() error {
			status := C.sidereon_solve_spp_with_doppler_velocity_v2((*C.SidereonSp3)(p), cinput, rows, count, cOptsPtr, &out)
			if err := statusErrorLocked(uint32(status)); err != nil {
				if out != nil {
					C.sidereon_spp_doppler_solution_free(out)
					out = nil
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
	runtime.KeepAlive(sp3)
	if err != nil {
		return NativeSppDopplerResult{}, err
	}
	return result, nil
}

func SolveBroadcastWithDopplerV2(broadcast *BroadcastEphemeris, input SppInputsV2, observations []NativeSppDopplerObservation, options *DopplerVelocityOptions) (NativeSppDopplerResult, error) {
	if broadcast == nil || broadcast.resource == nil {
		return NativeSppDopplerResult{}, ErrClosed
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	cinput, err := makeSppV2(input, alloc)
	if err != nil {
		return NativeSppDopplerResult{}, err
	}
	rows, count, err := makeDopplerRows(observations, alloc)
	if err != nil {
		return NativeSppDopplerResult{}, err
	}
	var out *C.SidereonSppDopplerSolution
	var result NativeSppDopplerResult
	err = broadcast.resource.with(func(p unsafe.Pointer) error {
		cOptsPtr, cOpts := cDopplerVelocityOptions(options)
		if cOptsPtr != nil {
			cOptsPtr = &cOpts
		}
		return withCThreadError(func() error {
			status := C.sidereon_solve_broadcast_with_doppler_velocity_v2((*C.SidereonBroadcastEphemeris)(p), cinput, rows, count, cOptsPtr, &out)
			if err := statusErrorLocked(uint32(status)); err != nil {
				if out != nil {
					C.sidereon_spp_doppler_solution_free(out)
					out = nil
				}
				return err
			}
			if out == nil {
				return errors.New("sidereon: native broadcast Doppler solve returned no solution")
			}
			defer C.sidereon_spp_doppler_solution_free(out)
			var readErr error
			result, readErr = readSPPDopplerResultLocked(out)
			return readErr
		})
	})
	runtime.KeepAlive(broadcast)
	if err != nil {
		return NativeSppDopplerResult{}, err
	}
	return result, nil
}

func (g *SBASIonoGrid) SetVarianceModel(model uint32) error {
	if g == nil || g.handle == nil {
		return ErrClosed
	}
	err := g.handle.write(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_sbas_iono_grid_set_variance_model((*C.SidereonSbasIonoGrid)(pointer), C.uint32_t(model)))
		})
	})
	runtime.KeepAlive(g)
	return err
}

func (g *SBASIonoGrid) SlantVarianceM2WithModel(receiver Geodetic, elevationRad, azimuthRad, frequencyHz, tJ2000S float64, model uint32) (float64, bool, error) {
	if g == nil || g.handle == nil {
		return 0, false, ErrClosed
	}
	geo := cGeo(receiver)
	var out C.double
	var hasValue C.uint8_t
	err := g.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_sbas_iono_grid_slant_variance_m2_with_model(
				(*C.SidereonSbasIonoGrid)(pointer),
				geo,
				C.double(elevationRad),
				C.double(azimuthRad),
				C.double(frequencyHz),
				C.double(tJ2000S),
				C.uint32_t(model),
				&out,
				&hasValue,
			))
		})
	})
	runtime.KeepAlive(g)
	return float64(out), hasValue != 0, err
}
