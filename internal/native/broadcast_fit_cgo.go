//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
*/
import "C"

import (
	"math"
	"unsafe"
)

func broadcastFitOptionsFromC(value C.SidereonBroadcastFitOptions) BroadcastFitOptions {
	return BroadcastFitOptions{
		Message:      uint32(value.message),
		FitIntervalS: float64(value.fit_interval_s),
		SampleStepS:  float64(value.sample_step_s),
		FTol:         float64(value.ftol),
		XTol:         float64(value.xtol),
		GTol:         float64(value.gtol),
		MaxNFEV:      int(value.max_nfev),
	}
}

func broadcastFitOptionsToC(value BroadcastFitOptions) (C.SidereonBroadcastFitOptions, error) {
	if value.MaxNFEV < 0 {
		return C.SidereonBroadcastFitOptions{}, invalidArgument("broadcast fit max_nfev must be non-negative")
	}
	return C.SidereonBroadcastFitOptions{
		abi_version:    C.SIDEREON_BROADCAST_FIT_OPTIONS_ABI_VERSION,
		message:        C.uint32_t(value.Message),
		fit_interval_s: C.double(value.FitIntervalS),
		sample_step_s:  C.double(value.SampleStepS),
		ftol:           C.double(value.FTol),
		xtol:           C.double(value.XTol),
		gtol:           C.double(value.GTol),
		max_nfev:       C.size_t(value.MaxNFEV),
	}, nil
}

func broadcastFitAccuracyFromC(value C.SidereonBroadcastFitAccuracy) BroadcastFitAccuracy {
	return BroadcastFitAccuracy{
		PositionMaxM: float64(value.position_max_m),
		PositionRMSM: float64(value.position_rms_m),
		OrbitUREMaxM: float64(value.orbit_ure_max_m),
		OrbitURERMSM: float64(value.orbit_ure_rms_m),
		ClockMaxM:    float64(value.clock_max_m),
		ClockRMSM:    float64(value.clock_rms_m),
		UREMaxM:      float64(value.ure_max_m),
		URERMSM:      float64(value.ure_rms_m),
	}
}

func broadcastFitSolutionFromC(value C.SidereonBroadcastFitSolution) BroadcastFitSolution {
	return BroadcastFitSolution{
		Record:   broadcastRecordFromC(value.record),
		Accuracy: broadcastFitAccuracyFromC(value.accuracy),
	}
}

func broadcastFitFromC(value C.SidereonBroadcastFit) BroadcastFit {
	clampInt := func(n C.size_t) int {
		if uint64(n) > math.MaxInt {
			return math.MaxInt
		}
		return int(n)
	}
	return BroadcastFit{
		FloatSolution: broadcastFitSolutionFromC(value.float_solution),
		Quantized:     broadcastFitSolutionFromC(value.quantized),
		SampleCount:   clampInt(value.sample_count),
		Status:        int32(value.status),
		NFEV:          clampInt(value.nfev),
		NJEV:          clampInt(value.njev),
		Cost:          float64(value.cost),
		Optimality:    float64(value.optimality),
	}
}

func BroadcastFitMessageNominalFitIntervalS(message uint32) (float64, error) {
	var out C.double
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_broadcast_fit_message_nominal_fit_interval_s(C.uint32_t(message), &out))
	})
	return float64(out), err
}

func BroadcastFitMessageReferenceTimeStepS(message uint32) (float64, error) {
	var out C.double
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_broadcast_fit_message_reference_time_step_s(C.uint32_t(message), &out))
	})
	return float64(out), err
}

func BroadcastFitMessageNavMessage(message uint32) (uint32, error) {
	var out C.uint32_t
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_broadcast_fit_message_nav_message(C.uint32_t(message), &out))
	})
	return uint32(out), err
}

func BroadcastFitOptionsDefault() (BroadcastFitOptions, error) {
	var out C.SidereonBroadcastFitOptions
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_broadcast_fit_options_default(&out))
	})
	if err != nil {
		return BroadcastFitOptions{}, err
	}
	return broadcastFitOptionsFromC(out), nil
}

func BroadcastFitOptionsForMessage(message uint32) (BroadcastFitOptions, error) {
	var out C.SidereonBroadcastFitOptions
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_broadcast_fit_options_for_message(C.uint32_t(message), &out))
	})
	if err != nil {
		return BroadcastFitOptions{}, err
	}
	return broadcastFitOptionsFromC(out), nil
}

func FitBroadcastEphemeris(source EphemerisSourceRef, satelliteID string, toe NativeGnssWeekTow, options *BroadcastFitOptions) (BroadcastFit, error) {
	var cOpts C.SidereonBroadcastFitOptions
	var cOptsPtr *C.SidereonBroadcastFitOptions
	if options != nil {
		var err error
		cOpts, err = broadcastFitOptionsToC(*options)
		if err != nil {
			return BroadcastFit{}, err
		}
		cOptsPtr = &cOpts
	}
	cToe := weekTowToC(toe)
	var out C.SidereonBroadcastFit
	var called bool
	err := withEphemerisSourceRef(source, nil, func(ref *C.SidereonEphemerisSourceRef, _ map[uintptr]unsafe.Pointer) error {
		return withToken(satelliteID, "satellite ID", func(cSat *C.char) uint32 {
			called = true
			subproblem := C.uint32_t(C.sidereon_trust_region_subproblem_default())
			if options != nil {
				subproblem = C.uint32_t(options.Subproblem)
			}
			return uint32(C.sidereon_fit_broadcast_ephemeris_with_subproblem(ref, cSat, cToe, cOptsPtr, subproblem, &out))
		})
	})
	if !called {
		return BroadcastFit{}, err
	}
	return broadcastFitFromC(out), err
}

func BroadcastRecordFitAccuracy(source EphemerisSourceRef, record NativeBroadcastRecord, options *BroadcastFitOptions) (BroadcastFitAccuracy, error) {
	cRec, err := broadcastRecordToC(record)
	if err != nil {
		return BroadcastFitAccuracy{}, err
	}
	var cOpts C.SidereonBroadcastFitOptions
	var cOptsPtr *C.SidereonBroadcastFitOptions
	if options != nil {
		cOpts, err = broadcastFitOptionsToC(*options)
		if err != nil {
			return BroadcastFitAccuracy{}, err
		}
		cOptsPtr = &cOpts
	}
	var out C.SidereonBroadcastFitAccuracy
	err = withEphemerisSourceRef(source, nil, func(ref *C.SidereonEphemerisSourceRef, _ map[uintptr]unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_broadcast_record_fit_accuracy(ref, &cRec, cOptsPtr, &out))
		})
	})
	if err != nil {
		return BroadcastFitAccuracy{}, err
	}
	return broadcastFitAccuracyFromC(out), nil
}

func QuantizeBroadcastRecord(record NativeBroadcastRecord) (NativeBroadcastRecord, error) {
	cRec, err := broadcastRecordToC(record)
	if err != nil {
		return NativeBroadcastRecord{}, err
	}
	var out C.SidereonBroadcastRecord
	err = callStatus(func() uint32 {
		return uint32(C.sidereon_quantize_broadcast_record(&cRec, &out))
	})
	if err != nil {
		return NativeBroadcastRecord{}, err
	}
	return broadcastRecordFromC(out), nil
}
