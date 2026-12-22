//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#include <sidereon.h>
*/
import "C"

import "unsafe"

func assemblyOptions(options *NativeRinexSPPOptions, model uint32, alloc *cRtkAlloc) (C.SidereonRinexSppOptionsV2, error) {
	c := C.sidereon_rinex_spp_options_v2_default()
	if options != nil {
		base, err := makeRinexOptions(*options, alloc)
		if err != nil {
			return c, err
		}
		models, err := makeSppModels(options.Models)
		if err != nil {
			return c, err
		}
		c.base, c.models = *base, *models
	}
	c.galileo_ionosphere = C.uint32_t(model)
	return c, nil
}

func SPPInputsFromRINEXObsV2(obs *RinexObs, broadcast *BroadcastEphemeris, options *NativeRinexSPPOptions, model uint32) (*RinexSPPInputs, error) {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	c, err := assemblyOptions(options, model, alloc)
	if err != nil {
		return nil, err
	}
	var out *C.SidereonRinexSppInputs
	err = withNativeHandles([]nativeHandleInput{{resource: obs.resource}, {resource: broadcast.resource}}, func(p []unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_spp_inputs_from_rinex_obs_v2((*C.SidereonRinexObs)(p[0]), (*C.SidereonBroadcastEphemeris)(p[1]), &c, &out))
		})
	})
	if err != nil {
		return nil, err
	}
	return newRinexSPPInputs(out)
}

type RTCMSPPEpochTime struct {
	System, EpochTime uint32
	TRxJ2000S         float64
	Epoch             NativeCalendarEpoch
}

func SPPInputsFromRTCMMSM(messages *RtcmMessages, broadcast *BroadcastEphemeris, options *NativeRinexSPPOptions, model uint32, times []RTCMSPPEpochTime) (*RinexSPPInputs, error) {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	c, err := assemblyOptions(options, model, alloc)
	if err != nil {
		return nil, err
	}
	rows := orbitMap(times, func(v RTCMSPPEpochTime) C.SidereonRtcmSppEpochTime {
		return C.SidereonRtcmSppEpochTime{system: C.uint32_t(v.System), epoch_time: C.uint32_t(v.EpochTime), t_rx_j2000_s: C.double(v.TRxJ2000S), epoch: reducedEpoch(v.Epoch)}
	})
	var out *C.SidereonRinexSppInputs
	err = withNativeHandles([]nativeHandleInput{{resource: messages.resource}, {resource: broadcast.resource}}, func(p []unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_spp_inputs_from_rtcm_msm((*C.SidereonRtcmMessages)(p[0]), (*C.SidereonBroadcastEphemeris)(p[1]), &c, unsafe.SliceData(rows), C.size_t(len(rows)), &out))
		})
	})
	if err != nil {
		return nil, err
	}
	return newRinexSPPInputs(out)
}

func (inputs *RinexSPPInputs) GalileoNeQuick(index int) ([3]float64, bool, error) {
	idx, err := cSize(index, "RINEX SPP epoch index")
	if err != nil {
		return [3]float64{}, false, err
	}
	var out C.SidereonGalileoNequickCoeffs
	err = inputs.handle.read(func(p unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_rinex_spp_inputs_galileo_nequick((*C.SidereonRinexSppInputs)(p), idx, &out))
		})
	})
	return [3]float64{float64(out.ai0), float64(out.ai1), float64(out.ai2)}, bool(out.present), err
}

func assemblyPolicy(policy *NativeSPPSolvePolicy) (*C.SidereonSppSolvePolicy, error) {
	if policy == nil {
		return nil, nil
	}
	c := new(C.SidereonSppSolvePolicy)
	return c, nativePolicy(*policy, c)
}

func SolveSPPFromRINEXObsV2(broadcast *BroadcastEphemeris, obs *RinexObs, options *NativeRinexSPPOptions, model uint32, withGeodetic bool, policy *NativeSPPSolvePolicy, nequickGArithmetic uint32) (*RinexSPPSolutions, error) {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	c, err := assemblyOptions(options, model, alloc)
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
				return uint32(C.sidereon_solve_spp_from_rinex_obs_v2_with_nequick_g_arithmetic((*C.SidereonBroadcastEphemeris)(p[0]), (*C.SidereonRinexObs)(p[1]), &c, C.bool(withGeodetic), cp, C.uint32_t(nequickGArithmetic), &out))
			}
			return uint32(C.sidereon_solve_spp_from_rinex_obs_v2((*C.SidereonBroadcastEphemeris)(p[0]), (*C.SidereonRinexObs)(p[1]), &c, C.bool(withGeodetic), cp, &out))
		})
	})
	if err != nil {
		return nil, err
	}
	return newRinexSPPSolutions(out)
}

func (inputs *RinexSPPInputs) Solve(broadcast *BroadcastEphemeris, withGeodetic bool, policy *NativeSPPSolvePolicy, nequickGArithmetic uint32) (*RinexSPPSolutions, error) {
	cp, err := assemblyPolicy(policy)
	if err != nil {
		return nil, err
	}
	var out *C.SidereonRinexSppSolutions
	err = withNativeHandles([]nativeHandleInput{{positioning: (*positioningHandle)(inputs.handle)}, {resource: broadcast.resource}}, func(p []unsafe.Pointer) error {
		return callStatus(func() uint32 {
			if nequickGArithmetic != NequickGArithmeticExact {
				return uint32(C.sidereon_rinex_spp_inputs_solve_with_nequick_g_arithmetic((*C.SidereonRinexSppInputs)(p[0]), (*C.SidereonBroadcastEphemeris)(p[1]), C.bool(withGeodetic), cp, C.uint32_t(nequickGArithmetic), &out))
			}
			return uint32(C.sidereon_rinex_spp_inputs_solve((*C.SidereonRinexSppInputs)(p[0]), (*C.SidereonBroadcastEphemeris)(p[1]), C.bool(withGeodetic), cp, &out))
		})
	})
	if err != nil {
		return nil, err
	}
	return newRinexSPPSolutions(out)
}
