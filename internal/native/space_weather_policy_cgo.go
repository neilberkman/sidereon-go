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

func cSpaceWeatherPolicyPtr(policy *SpaceWeatherPolicy) (C.SidereonSpaceWeatherPolicy, *C.SidereonSpaceWeatherPolicy) {
	if policy == nil {
		return C.SidereonSpaceWeatherPolicy{}, nil
	}
	raw := C.SidereonSpaceWeatherPolicy{
		allow_not_observed:      C.bool(policy.AllowNotObserved),
		allow_interpolated:      C.bool(policy.AllowInterpolated),
		allow_daily_predicted:   C.bool(policy.AllowDailyPredicted),
		allow_monthly_predicted: C.bool(policy.AllowMonthlyPredicted),
		require_geomagnetic:     C.bool(policy.RequireGeomagnetic),
	}
	return raw, &raw
}

// WithPolicy creates a new owned SpaceWeatherTable sharing the parsed data
// with an explicit policy (nil selects SpaceWeatherPolicy::default()).
func (t *SpaceWeatherTable) WithPolicy(policy *SpaceWeatherPolicy) (*SpaceWeatherTable, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	cPolicy, policyPtr := cSpaceWeatherPolicyPtr(policy)
	var out *C.SidereonSpaceWeatherTable
	err := t.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_space_weather_table_with_policy((*C.SidereonSpaceWeatherTable)(pointer), policyPtr, &out))
		})
	})
	runtime.KeepAlive(t)
	runtime.KeepAlive(cPolicy)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_space_weather_table_free(out) })
		}
		return nil, err
	}
	return spaceWeatherTableFromPointer(out)
}

// Policy reads the effective SpaceWeatherPolicy attached to the table.
func (t *SpaceWeatherTable) Policy() (SpaceWeatherPolicy, error) {
	if t == nil || t.handle == nil {
		return SpaceWeatherPolicy{}, ErrClosed
	}
	var out C.SidereonSpaceWeatherPolicy
	err := t.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_space_weather_table_policy((*C.SidereonSpaceWeatherTable)(pointer), &out))
		})
	})
	runtime.KeepAlive(t)
	return spaceWeatherPolicyFromC(out), err
}

// SourcedDragForceNewWithPolicy constructs a sourced drag force with an
// explicit SpaceWeatherPolicy (nil selects SpaceWeatherPolicy::default()).
func SourcedDragForceNewWithPolicy(bcFactorM2Kg float64, cutoffAltitudeKm float64, table *SpaceWeatherTable, policy *SpaceWeatherPolicy) (*ForceModel, error) {
	cPolicy, policyPtr := cSpaceWeatherPolicyPtr(policy)
	model, err := withOrbitHandles([]*positioningHandle{orbitSpaceWeatherTableHandle(table)}, func(pointers []unsafe.Pointer) (*ForceModel, error) {
		var value *C.SidereonForceModel
		err := callStatus(func() uint32 {
			return uint32(C.sidereon_sourced_drag_force_new_with_policy(C.double(bcFactorM2Kg), C.double(cutoffAltitudeKm), (*C.SidereonSpaceWeatherTable)(pointers[0]), policyPtr, &value))
		})
		return newOrbitForceModel(value, err)
	})
	runtime.KeepAlive(cPolicy)
	return model, err
}

// EstimateDecayWithSpaceWeatherTableAndPolicy estimates decay using a parsed
// space-weather table under an explicit policy (nil selects default).
func EstimateDecayWithSpaceWeatherTableAndPolicy(initial CartesianState, config DecayConfig, table *SpaceWeatherTable, policy *SpaceWeatherPolicy) (DecayEstimate, error) {
	if table == nil || table.handle == nil {
		return DecayEstimate{}, ErrClosed
	}
	cConfig, err := cDecayConfig(config)
	if err != nil {
		return DecayEstimate{}, err
	}
	cInitial := cCartesianState(initial)
	cPolicy, policyPtr := cSpaceWeatherPolicyPtr(policy)
	var out C.SidereonDecayEstimate
	err = table.handle.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_estimate_decay_with_space_weather_table_and_policy(&cInitial, &cConfig, (*C.SidereonSpaceWeatherTable)(pointer), policyPtr, &out))
		})
	})
	runtime.KeepAlive(table)
	runtime.KeepAlive(cPolicy)
	return DecayEstimate{TimeToDecayS: float64(out.time_to_decay_s), ReentryState: cartesianStateFromC(out.reentry_state), ReentryAltitudeKm: float64(out.reentry_altitude_km)}, err
}

// EstimateDecayWithSourcePolicyAndContext estimates decay with a parsed
// space-weather table, an explicit policy (nil selects default), and an
// optional PropagationContext.
func EstimateDecayWithSourcePolicyAndContext(initial CartesianState, config DecayConfig, table *SpaceWeatherTable, policy *SpaceWeatherPolicy, context *PropagationContext) (DecayEstimate, error) {
	if table == nil || table.handle == nil {
		return DecayEstimate{}, ErrClosed
	}
	raw, err := cDecayConfig(config)
	if err != nil {
		return DecayEstimate{}, err
	}
	state := cCartesianState(initial)
	cPolicy, policyPtr := cSpaceWeatherPolicyPtr(policy)
	est, err := withOrbitContext([]*positioningHandle{orbitSpaceWeatherTableHandle(table)}, context, func(pointers []unsafe.Pointer, ctx *C.SidereonPropagationContext) (DecayEstimate, error) {
		var value C.SidereonDecayEstimate
		err := callStatus(func() uint32 {
			return uint32(C.sidereon_estimate_decay_with_source_policy_and_context(&state, &raw, (*C.SidereonSpaceWeatherTable)(pointers[0]), policyPtr, ctx, &value))
		})
		return DecayEstimate{
			TimeToDecayS:      float64(value.time_to_decay_s),
			ReentryState:      cartesianStateFromC(value.reentry_state),
			ReentryAltitudeKm: float64(value.reentry_altitude_km),
		}, err
	})
	runtime.KeepAlive(cPolicy)
	return est, err
}
