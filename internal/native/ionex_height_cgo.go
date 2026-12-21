//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
*/
import "C"

import "unsafe"

// SlantDelayAtHeight evaluates one slant delay at a whole-second UTC epoch
// under the engine default policy, at the WGS84 receiver height heightM.
func (i *Ionex) SlantDelayAtHeight(lat, lon, heightM, azimuth, elevation float64, epochJ2000S int64, frequencyHz float64) (float64, error) {
	if i == nil || i.handle == nil {
		return 0, ErrClosed
	}
	var x C.double
	e := i.handle.with(func(p unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_ionex_slant_delay_v2((*C.SidereonIonex)(p), C.double(lat), C.double(lon), C.double(heightM), C.double(azimuth), C.double(elevation), C.int64_t(epochJ2000S), C.double(frequencyHz), &x))
		})
	})
	return float64(x), e
}

// SlantDelayWithCoveragePolicyAtHeight evaluates one slant delay under a
// coverage-policy tag with the default missing-node and mapping policies.
func (i *Ionex) SlantDelayWithCoveragePolicyAtHeight(lat, lon, heightM, azimuth, elevation float64, epochJ2000S int64, frequencyHz float64, coverage uint32) (IonexSlantDelayEvaluation, IonexSlantError, error) {
	if i == nil || i.handle == nil {
		return IonexSlantDelayEvaluation{}, IonexSlantError{}, ErrClosed
	}
	var x C.SidereonIonexSlantDelayEvaluation
	var detail C.SidereonIonexSlantError
	e := i.handle.with(func(p unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_ionex_slant_delay_with_coverage_policy_v2((*C.SidereonIonex)(p), C.double(lat), C.double(lon), C.double(heightM), C.double(azimuth), C.double(elevation), C.int64_t(epochJ2000S), C.double(frequencyHz), C.uint32_t(coverage), &x, &detail))
		})
	})
	if e != nil {
		return IonexSlantDelayEvaluation{}, slantErrorFromC(detail), e
	}
	return ionexEvaluationFromC(x), IonexSlantError{}, nil
}

// SlantDelayWithPolicyAtHeight evaluates one slant delay at a whole-second
// UTC epoch under an explicit composite policy.
func (i *Ionex) SlantDelayWithPolicyAtHeight(lat, lon, heightM, azimuth, elevation float64, epochJ2000S int64, frequencyHz float64, policy IonexSlantPolicy) (IonexSlantDelayEvaluation, IonexSlantError, error) {
	if i == nil || i.handle == nil {
		return IonexSlantDelayEvaluation{}, IonexSlantError{}, ErrClosed
	}
	var x C.SidereonIonexSlantDelayEvaluation
	var detail C.SidereonIonexSlantError
	e := i.handle.with(func(p unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_ionex_slant_delay_with_policy_v2((*C.SidereonIonex)(p), C.double(lat), C.double(lon), C.double(heightM), C.double(azimuth), C.double(elevation), C.int64_t(epochJ2000S), C.double(frequencyHz), ionexPolicyToC(policy), &x, &detail))
		})
	})
	if e != nil {
		return IonexSlantDelayEvaluation{}, slantErrorFromC(detail), e
	}
	return ionexEvaluationFromC(x), IonexSlantError{}, nil
}

// SlantDelayAtInstantAtHeight evaluates one slant delay at an exact
// scale-tagged instant under the engine default policy.
func (i *Ionex) SlantDelayAtInstantAtHeight(lat, lon, heightM, azimuth, elevation float64, epoch NativeClockEpoch, frequencyHz float64) (float64, IonexEpochError, error) {
	if i == nil || i.handle == nil {
		return 0, IonexEpochError{}, ErrClosed
	}
	var delay C.double
	var epochError C.SidereonIonexEpochError
	err := i.handle.with(func(p unsafe.Pointer) error {
		ce := clockEpochToC(epoch)
		return callStatus(func() uint32 {
			return uint32(C.sidereon_ionex_slant_delay_at_instant_v2((*C.SidereonIonex)(p), C.double(lat), C.double(lon), C.double(heightM), C.double(azimuth), C.double(elevation), &ce, C.double(frequencyHz), &delay, &epochError))
		})
	})
	if err != nil {
		return 0, epochErrorFromC(epochError), err
	}
	return float64(delay), IonexEpochError{}, nil
}

// SlantDelayAtInstantWithPolicyAtHeight evaluates one slant delay at an exact
// scale-tagged instant under an explicit composite policy.
func (i *Ionex) SlantDelayAtInstantWithPolicyAtHeight(lat, lon, heightM, azimuth, elevation float64, epoch NativeClockEpoch, frequencyHz float64, policy IonexSlantPolicy) (IonexInstantSlantRow, error) {
	if i == nil || i.handle == nil {
		return IonexInstantSlantRow{}, ErrClosed
	}
	var row IonexInstantSlantRow
	err := i.handle.with(func(p unsafe.Pointer) error {
		return withCThreadError(func() error {
			ce := clockEpochToC(epoch)
			var out C.SidereonIonexSlantDelayEvaluation
			var detail C.SidereonIonexSlantError
			var epochDetail C.SidereonIonexEpochError
			status := C.sidereon_ionex_slant_delay_at_instant_with_policy_v2((*C.SidereonIonex)(p), C.double(lat), C.double(lon), C.double(heightM), C.double(azimuth), C.double(elevation), &ce, C.double(frequencyHz), ionexPolicyToC(policy), &out, &detail, &epochDetail)
			row = IonexInstantSlantRow{IsOK: status == C.SIDEREON_STATUS_OK, Status: uint32(status), Evaluation: ionexEvaluationFromC(out), Error: slantErrorFromC(detail), EpochError: epochErrorFromC(epochDetail)}
			return statusErrorLocked(uint32(status))
		})
	})
	return row, err
}
