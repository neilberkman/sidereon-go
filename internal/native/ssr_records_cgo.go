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

func ssrSignalToC(value PppSsrSignalKey) (C.SidereonSsrSignalKey, error) {
	out := C.SidereonSsrSignalKey{is_physical: C.bool(value.IsPhysical), system: C.uint32_t(value.System), source: C.uint32_t(value.Source), index: C.uint8_t(value.Index)}
	if err := textToC(out.code[:], value.Code, "SSR signal code"); err != nil {
		return C.SidereonSsrSignalKey{}, err
	}
	return out, nil
}

func ssrBiasQueryResultFromC(v C.SidereonSsrBiasQueryResult) SSRBiasQueryResult {
	return SSRBiasQueryResult{
		Status: uint32(v.status), HasBiasM: bool(v.has_bias_m), BiasM: float64(v.bias_m), HasBiasCycles: bool(v.has_bias_cycles), BiasCycles: float64(v.bias_cycles),
		Signal: pppSsrSignalFromC(v.signal), HasSourceSignal: bool(v.has_source_signal), SourceSignal: pppSsrSignalFromC(v.source_signal),
		HasSolution: bool(v.has_solution), Solution: pppSsrSolutionFromC(v.solution), HasIODSSR: bool(v.has_iod_ssr), IODSSR: uint8(v.iod_ssr),
		HasRefEpoch: bool(v.has_ref_epoch), RefEpochJ2000S: float64(v.ref_epoch_j2000_s),
		HasLifetime: bool(v.has_lifetime), LifetimeIsValidity: bool(v.lifetime_is_validity), LifetimeS: float64(v.lifetime_s),
		Reason: uint32(v.reason), ReasonRefEpochJ2000S: float64(v.reason_ref_epoch_j2000_s), ReasonExpiryEpochJ2000S: float64(v.reason_expiry_epoch_j2000_s), ReasonValidityIntervalS: float64(v.reason_validity_interval_s),
		HasDiscontinuityIndicator: bool(v.has_discontinuity_indicator), IndicatorIsHAS: bool(v.discontinuity_indicator_is_has), DiscontinuityIndicator: uint8(v.discontinuity_indicator),
		HasDiscontinuity: bool(v.has_discontinuity), Discontinuity: uint32(v.discontinuity), PreviousIndicator: uint8(v.previous_indicator), CurrentIndicator: uint8(v.current_indicator),
		PreviousSolution: pppSsrSolutionFromC(v.previous_solution), CurrentSolution: pppSsrSolutionFromC(v.current_solution),
	}
}

// QueryCodeBias looks up a code bias with the reason when it cannot be used.
func (s *SSRCorrectionStore) QueryCodeBias(satellite string, signal PppSsrSignalKey, tJ2000S float64) (SSRBiasQueryResult, error) {
	if s == nil || s.resource == nil {
		return SSRBiasQueryResult{}, ErrClosed
	}
	key, err := ssrSignalToC(signal)
	if err != nil {
		return SSRBiasQueryResult{}, err
	}
	var out C.SidereonSsrBiasQueryResult
	err = s.resource.with(func(pointer unsafe.Pointer) error {
		return withToken(satellite, "satellite token", func(sat *C.char) uint32 {
			return uint32(C.sidereon_ssr_store_query_code_bias((*C.SidereonSsrCorrectionStore)(pointer), sat, &key, C.double(tJ2000S), &out))
		})
	})
	runtime.KeepAlive(s)
	if err != nil {
		return SSRBiasQueryResult{}, err
	}
	return ssrBiasQueryResultFromC(out), nil
}

// QueryPhaseBias looks up a phase bias and its arc, nil where there is no record.
func (s *SSRCorrectionStore) QueryPhaseBias(satellite string, signal PppSsrSignalKey, tJ2000S float64, acknowledged *SsrPhaseContinuityToken) (SSRBiasQueryResult, *SsrPhaseContinuityToken, error) {
	if s == nil || s.resource == nil || acknowledged != nil && acknowledged.handle == nil {
		return SSRBiasQueryResult{}, nil, ErrClosed
	}
	key, err := ssrSignalToC(signal)
	if err != nil {
		return SSRBiasQueryResult{}, nil, err
	}
	inputs := []nativeHandleInput{{resource: s.resource}}
	if acknowledged != nil {
		inputs = append(inputs, nativeHandleInput{positioning: acknowledged.handle})
	}
	var out C.SidereonSsrBiasQueryResult
	var next *C.SidereonSsrPhaseContinuityToken
	err = withNativeHandles(inputs, func(pointers []unsafe.Pointer) error {
		var token *C.SidereonSsrPhaseContinuityToken
		if acknowledged != nil {
			token = (*C.SidereonSsrPhaseContinuityToken)(pointers[1])
		}
		return withToken(satellite, "satellite token", func(sat *C.char) uint32 {
			return uint32(C.sidereon_ssr_store_query_phase_bias((*C.SidereonSsrCorrectionStore)(pointers[0]), sat, &key, C.double(tJ2000S), token, &out, &next))
		})
	})
	runtime.KeepAlive(s)
	runtime.KeepAlive(acknowledged)
	if err != nil {
		return SSRBiasQueryResult{}, nil, err
	}
	result := ssrBiasQueryResultFromC(out)
	if next == nil {
		return result, nil, nil
	}
	return result, newSsrPhaseContinuityToken(next), nil
}

// Info copies what the arc states.
func (t *SsrPhaseContinuityToken) Info() (SSRPhaseContinuityInfo, error) {
	if t == nil || t.handle == nil {
		return SSRPhaseContinuityInfo{}, ErrClosed
	}
	var out C.SidereonSsrPhaseContinuityTokenInfo
	err := t.handle.with(func(pointer unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_ssr_phase_continuity_token_info((*C.SidereonSsrPhaseContinuityToken)(pointer), &out)
		})
	})
	runtime.KeepAlive(t)
	if err != nil {
		return SSRPhaseContinuityInfo{}, err
	}
	return SSRPhaseContinuityInfo{
		SatelliteID: tokenFromC(out.satellite), Signal: pppSsrSignalFromC(out.signal), Solution: pppSsrSolutionFromC(out.solution),
		ArcStartJ2000S: float64(out.arc_start_j2000_s), RawIndicator: uint8(out.raw_indicator), Generation: uint32(out.generation),
	}, nil
}

// SSRSignalPhysical returns the signal behind an index of a bias message.
func SSRSignalPhysical(source, system uint32, index uint8) (PppSsrSignalKey, error) {
	var out C.SidereonSsrSignalKey
	if err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_ssr_signal_physical(C.uint32_t(source), C.uint32_t(system), C.uint8_t(index), &out)
	}); err != nil {
		return PppSsrSignalKey{}, err
	}
	return pppSsrSignalFromC(out), nil
}

// EphemerisSourceGroupDelayS returns the group delay that a single-frequency
// pseudorange takes from a source.
func EphemerisSourceGroupDelayS(src EphemerisSourceRef, satellite string, tJ2000S float64) (float64, bool, error) {
	var present C.bool
	var out C.double
	err := withEphemerisSourceRef(src, nil, func(ref *C.SidereonEphemerisSourceRef, _ map[uintptr]unsafe.Pointer) error {
		return withToken(satellite, "satellite token", func(sat *C.char) uint32 {
			return uint32(C.sidereon_ephemeris_source_single_frequency_group_delay_s(ref, sat, C.double(tJ2000S), &present, &out))
		})
	})
	return float64(out), bool(present), err
}
