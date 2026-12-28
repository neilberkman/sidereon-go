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

// RINEXSPPOptionsV3Init reads native defaults from sidereon_rinex_spp_options_v3_init.
func RINEXSPPOptionsV3Init() (NativeRinexSPPOptionsV3, error) {
	var raw C.SidereonRinexSppOptionsV3
	if err := callStatus(func() uint32 { return uint32(C.sidereon_rinex_spp_options_v3_init(&raw)) }); err != nil {
		return NativeRinexSPPOptionsV3{}, err
	}
	base := raw.base.base
	out := NativeRinexSPPOptionsV3{
		Base: NativeRinexSPPOptions{
			Ionosphere:          bool(base.ionosphere),
			Troposphere:         bool(base.troposphere),
			InitialGuessEnabled: bool(base.initial_guess_enabled),
			PressureHPA:         float64(base.pressure_hpa),
			TemperatureK:        float64(base.temperature_k),
			RelativeHumidity:    float64(base.relative_humidity),
			RobustEnabled:       bool(base.robust_enabled),
			Robust: NativeSPPRobustConfig{
				HuberK:          float64(base.robust.huber_k),
				ScaleFloorM:     float64(base.robust.scale_floor_m),
				MaxOuter:        uint64(base.robust.max_outer),
				OuterToleranceM: float64(base.robust.outer_tol_m),
			},
			Models: NativeSPPModelOptions{
				QZSSClock:        uint32(raw.base.models.qzss_clock),
				TroposphereModel: troposphereModelFromC(raw.base.models.troposphere_model),
			},
		},
		GalileoIonosphere:          uint32(raw.base.galileo_ionosphere),
		ReplaceDefaultSignalPolicy: bool(raw.replace_default_signal_policy),
		SatellitesEnabled:          bool(raw.satellites_enabled),
	}
	for i := 0; i < 4; i++ {
		out.Base.InitialGuess[i] = float64(base.initial_guess[i])
	}
	return out, nil
}

func allocCStringArray(values []string, label string, alloc *cRtkAlloc) (**C.char, C.size_t, error) {
	count, err := checkedNativeSize(len(values))
	if err != nil || len(values) == 0 {
		return nil, count, err
	}
	bytes, err := checkedNativeAllocationSize(len(values), unsafe.Sizeof((*C.char)(nil)))
	if err != nil {
		return nil, 0, err
	}
	memory, err := alloc.malloc(bytes, label)
	if err != nil {
		return nil, 0, err
	}
	ptrs := unsafe.Slice((**C.char)(memory), len(values))
	for i, s := range values {
		cstr, err := alloc.cstring(s, label)
		if err != nil {
			return nil, 0, err
		}
		ptrs[i] = cstr
	}
	return &ptrs[0], count, nil
}

func makeRinexOptionsV3(options *NativeRinexSPPOptionsV3, alloc *cRtkAlloc) (*C.SidereonRinexSppOptionsV3, error) {
	if options == nil {
		return nil, nil
	}
	bytes, err := checkedNativeAllocationSize(1, unsafe.Sizeof(C.SidereonRinexSppOptionsV3{}))
	if err != nil {
		return nil, err
	}
	memory, err := alloc.malloc(bytes, "RINEX SPP V3 options")
	if err != nil {
		return nil, err
	}
	dst := (*C.SidereonRinexSppOptionsV3)(memory)
	if err := callStatus(func() uint32 { return uint32(C.sidereon_rinex_spp_options_v3_init(dst)) }); err != nil {
		return nil, err
	}
	base, err := makeRinexOptions(options.Base, alloc)
	if err != nil {
		return nil, err
	}
	dst.base.base = *base
	dst.base.models = C.SidereonSppModelOptions{
		qzss_clock:        C.uint32_t(options.Base.Models.QZSSClock),
		troposphere_model: troposphereModelToC(options.Base.Models.TroposphereModel),
	}
	dst.base.galileo_ionosphere = C.uint32_t(options.GalileoIonosphere)
	dst.replace_default_signal_policy = C.bool(options.ReplaceDefaultSignalPolicy)
	if len(options.SignalPolicy) > 0 {
		entryCount, err := checkedNativeSize(len(options.SignalPolicy))
		if err != nil {
			return nil, err
		}
		entryBytes, err := checkedNativeAllocationSize(len(options.SignalPolicy), unsafe.Sizeof(C.SidereonSignalPolicyEntry{}))
		if err != nil {
			return nil, err
		}
		entryMemory, err := alloc.malloc(entryBytes, "RINEX signal policy entries")
		if err != nil {
			return nil, err
		}
		entries := unsafe.Slice((*C.SidereonSignalPolicyEntry)(entryMemory), len(options.SignalPolicy))
		for i, entry := range options.SignalPolicy {
			codes, codeCount, err := allocCStringArray(entry.Codes, "RINEX observation code", alloc)
			if err != nil {
				return nil, err
			}
			entries[i] = C.SidereonSignalPolicyEntry{
				system:     C.uint32_t(entry.System),
				codes:      codes,
				code_count: codeCount,
			}
		}
		dst.signal_policy_entries = &entries[0]
		dst.signal_policy_entry_count = entryCount
	}
	dst.satellites_enabled = C.bool(options.SatellitesEnabled)
	if options.SatellitesEnabled && len(options.Satellites) > 0 {
		sats, satCount, err := allocCStringArray(options.Satellites, "RINEX satellite allow-list", alloc)
		if err != nil {
			return nil, err
		}
		dst.satellites = sats
		dst.satellite_count = satCount
	}
	return dst, nil
}

// SPPInputsFromRINEXObsV3 assembles RINEX observation epochs against broadcast
// ephemerides using V3 options.
func SPPInputsFromRINEXObsV3(obs *RinexObs, broadcast *BroadcastEphemeris, options *NativeRinexSPPOptionsV3) (*RinexSPPInputs, error) {
	if obs == nil || obs.resource == nil || broadcast == nil || broadcast.resource == nil {
		return nil, ErrClosed
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	cOpts, err := makeRinexOptionsV3(options, alloc)
	if err != nil {
		return nil, err
	}
	var out *C.SidereonRinexSppInputs
	err = withNativeHandles([]nativeHandleInput{{resource: obs.resource}, {resource: broadcast.resource}}, func(p []unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_spp_inputs_from_rinex_obs_v3((*C.SidereonRinexObs)(p[0]), (*C.SidereonBroadcastEphemeris)(p[1]), cOpts, &out))
		})
	})
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_rinex_spp_inputs_free(out) })
		}
		return nil, err
	}
	return newRinexSPPInputs(out)
}

// SolveSPPFromRINEXObsV3 assembles and solves RINEX observation epochs against
// broadcast ephemerides using V3 options.
func SolveSPPFromRINEXObsV3(broadcast *BroadcastEphemeris, obs *RinexObs, options *NativeRinexSPPOptionsV3, withGeodetic bool, policy *NativeSPPSolvePolicy, nequickGArithmetic uint32) (*RinexSPPSolutions, error) {
	if broadcast == nil || broadcast.resource == nil || obs == nil || obs.resource == nil {
		return nil, ErrClosed
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	cOpts, err := makeRinexOptionsV3(options, alloc)
	if err != nil {
		return nil, err
	}
	cp, err := assemblyPolicy(policy)
	if err != nil {
		return nil, err
	}
	var out *C.SidereonRinexSppSolutions
	err = withNativeHandles([]nativeHandleInput{{resource: broadcast.resource}, {resource: obs.resource}}, func(p []unsafe.Pointer) error {
		return callStatus(func() uint32 {
			if nequickGArithmetic != NequickGArithmeticExact {
				return uint32(C.sidereon_solve_spp_from_rinex_obs_v3_with_nequick_g_arithmetic((*C.SidereonBroadcastEphemeris)(p[0]), (*C.SidereonRinexObs)(p[1]), cOpts, C.bool(withGeodetic), cp, C.uint32_t(nequickGArithmetic), &out))
			}
			return uint32(C.sidereon_solve_spp_from_rinex_obs_v3((*C.SidereonBroadcastEphemeris)(p[0]), (*C.SidereonRinexObs)(p[1]), cOpts, C.bool(withGeodetic), cp, &out))
		})
	})
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_rinex_spp_solutions_free(out) })
		}
		return nil, err
	}
	return newRinexSPPSolutions(out)
}

// SPPInputsFromRINEXObsWithSourceV3 assembles RINEX observation epochs against
// any ephemeris source using V3 options.
func SPPInputsFromRINEXObsWithSourceV3(obs *RinexObs, src EphemerisSourceRef, options *NativeRinexSPPOptionsV3) (*RinexSPPInputs, error) {
	if obs == nil || obs.resource == nil {
		return nil, ErrClosed
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	cOpts, err := makeRinexOptionsV3(options, alloc)
	if err != nil {
		return nil, err
	}
	var out *C.SidereonRinexSppInputs
	obsTarget := lockTarget{key: uintptr(unsafe.Pointer(obs.resource)), lock: obs.resource.with}
	err = withEphemerisSourceRef(src, []lockTarget{obsTarget}, func(ref *C.SidereonEphemerisSourceRef, resolved map[uintptr]unsafe.Pointer) error {
		obsPtr := (*C.SidereonRinexObs)(resolved[obsTarget.key])
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_spp_inputs_from_rinex_obs_with_source_v3(obsPtr, ref, cOpts, &out)
		})
	})
	runtime.KeepAlive(obs)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_rinex_spp_inputs_free(out) })
		}
		return nil, err
	}
	return newRinexSPPInputs(out)
}

// SolveSPPFromRINEXObsWithSourceV3 assembles and solves RINEX observation
// epochs against any ephemeris source using V3 options.
func SolveSPPFromRINEXObsWithSourceV3(src EphemerisSourceRef, obs *RinexObs, options *NativeRinexSPPOptionsV3, withGeodetic bool, policy *NativeSPPSolvePolicy, nequickGArithmetic uint32) (*RinexSPPSolutions, error) {
	if obs == nil || obs.resource == nil {
		return nil, ErrClosed
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	cOpts, err := makeRinexOptionsV3(options, alloc)
	if err != nil {
		return nil, err
	}
	cp, err := assemblyPolicy(policy)
	if err != nil {
		return nil, err
	}
	var out *C.SidereonRinexSppSolutions
	obsTarget := lockTarget{key: uintptr(unsafe.Pointer(obs.resource)), lock: obs.resource.with}
	err = withEphemerisSourceRef(src, []lockTarget{obsTarget}, func(ref *C.SidereonEphemerisSourceRef, resolved map[uintptr]unsafe.Pointer) error {
		obsPtr := (*C.SidereonRinexObs)(resolved[obsTarget.key])
		return statusCall(func() C.enum_SidereonStatus {
			if nequickGArithmetic != NequickGArithmeticExact {
				return C.sidereon_solve_spp_from_rinex_obs_with_source_v3_with_nequick_g_arithmetic(ref, obsPtr, cOpts, C.bool(withGeodetic), cp, C.uint32_t(nequickGArithmetic), &out)
			}
			return C.sidereon_solve_spp_from_rinex_obs_with_source_v3(ref, obsPtr, cOpts, C.bool(withGeodetic), cp, &out)
		})
	})
	runtime.KeepAlive(obs)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_rinex_spp_solutions_free(out) })
		}
		return nil, err
	}
	return newRinexSPPSolutions(out)
}

// SPPInputsFromRTCMMSMV2 assembles mapped RTCM MSM epochs over any
// ephemeris source using V3 options.
func SPPInputsFromRTCMMSMV2(messages *RtcmMessages, src EphemerisSourceRef, options *NativeRinexSPPOptionsV3, times []RTCMSPPEpochTime) (*RinexSPPInputs, error) {
	if messages == nil || messages.resource == nil {
		return nil, ErrClosed
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	cOpts, err := makeRinexOptionsV3(options, alloc)
	if err != nil {
		return nil, err
	}
	rows := orbitMap(times, func(v RTCMSPPEpochTime) C.SidereonRtcmSppEpochTime {
		return C.SidereonRtcmSppEpochTime{system: C.uint32_t(v.System), epoch_time: C.uint32_t(v.EpochTime), t_rx_j2000_s: C.double(v.TRxJ2000S), epoch: reducedEpoch(v.Epoch)}
	})
	var out *C.SidereonRinexSppInputs
	target := lockTarget{key: uintptr(unsafe.Pointer(messages.resource)), lock: messages.resource.with}
	err = withEphemerisSourceRef(src, []lockTarget{target}, func(ref *C.SidereonEphemerisSourceRef, resolved map[uintptr]unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_spp_inputs_from_rtcm_msm_with_source((*C.SidereonRtcmMessages)(resolved[target.key]), ref, cOpts, unsafe.SliceData(rows), C.size_t(len(rows)), &out)
		})
	})
	runtime.KeepAlive(messages)
	runtime.KeepAlive(rows)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_rinex_spp_inputs_free(out) })
		}
		return nil, err
	}
	return newRinexSPPInputs(out)
}
