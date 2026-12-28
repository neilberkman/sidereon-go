package sidereon

import "sidereon.dev/go/v4/internal/native"

func nativeSpaceWeatherPolicyPtr(policy *SpaceWeatherPolicy) *native.SpaceWeatherPolicy {
	policy = spaceWeatherPolicyDefaults.completePointer(policy)
	if policy == nil {
		return nil
	}
	v := native.SpaceWeatherPolicy{
		AllowNotObserved:      policy.AllowNotObserved,
		AllowInterpolated:     policy.AllowInterpolated,
		AllowDailyPredicted:   policy.AllowDailyPredicted,
		AllowMonthlyPredicted: policy.AllowMonthlyPredicted,
		RequireGeomagnetic:    policy.RequireGeomagnetic,
	}
	return &v
}

func publicSpaceWeatherPolicy(value native.SpaceWeatherPolicy) SpaceWeatherPolicy {
	return SpaceWeatherPolicy{
		AllowNotObserved:     value.AllowNotObserved,
		HasAllowInterpolated: true, AllowInterpolated: value.AllowInterpolated,
		HasAllowDailyPredicted: true, AllowDailyPredicted: value.AllowDailyPredicted,
		HasAllowMonthlyPredicted: true, AllowMonthlyPredicted: value.AllowMonthlyPredicted,
		HasRequireGeomagnetic: true, RequireGeomagnetic: value.RequireGeomagnetic,
	}
}

// WithPolicy returns a new owned SpaceWeatherTable handle sharing the parsed
// table data with an explicit SpaceWeatherPolicy (nil selects the engine
// default strict policy). Passing the returned handle to drag forces, decay
// estimation, propagation environments, orbit fitting, or orbit parameter
// fitting supplies SpaceWeatherSource::TableWithPolicy; direct sampling
// methods also honor the attached policy. Close the returned handle
// independently.
func (t *SpaceWeatherTable) WithPolicy(policy *SpaceWeatherPolicy) (*SpaceWeatherTable, error) {
	if t == nil || t.native == nil {
		return nil, ErrClosed
	}
	return spaceWeatherTable(t.native.WithPolicy(nativeSpaceWeatherPolicyPtr(policy)))
}

// Policy returns the effective SpaceWeatherPolicy attached to the table (the
// engine default policy when none was attached via WithPolicy).
func (t *SpaceWeatherTable) Policy() (SpaceWeatherPolicy, error) {
	if t == nil || t.native == nil {
		return SpaceWeatherPolicy{}, ErrClosed
	}
	v, err := t.native.Policy()
	return publicSpaceWeatherPolicy(v), publicError(err)
}

// NewSourcedDragForceWithPolicy constructs a SourcedDragForce from a space-
// weather table under an explicit SpaceWeatherPolicy (nil selects the engine
// default policy).
func NewSourcedDragForceWithPolicy(bcFactorM2Kg float64, cutoffAltitudeKm float64, table *SpaceWeatherTable, policy *SpaceWeatherPolicy) (*SourcedDragForce, error) {
	value, err := native.SourcedDragForceNewWithPolicy(bcFactorM2Kg, cutoffAltitudeKm, nativeSpaceWeatherTableHandle(table), nativeSpaceWeatherPolicyPtr(policy))
	if err != nil {
		return nil, publicError(err)
	}
	return publicSourcedDragForce(value), nil
}

// EstimateDecayWithSpaceWeatherTableAndPolicy estimates the first reentry
// crossing using a parsed space-weather table under an explicit
// SpaceWeatherPolicy (nil selects the engine default policy).
func EstimateDecayWithSpaceWeatherTableAndPolicy(initial CartesianState, config DecayConfig, table *SpaceWeatherTable, policy *SpaceWeatherPolicy) (DecayEstimate, error) {
	if table == nil || table.native == nil {
		return DecayEstimate{}, ErrClosed
	}
	value, err := native.EstimateDecayWithSpaceWeatherTableAndPolicy(nativeCartesian(initial), nativeDecayConfig(config.besideTable(table)), table.native, nativeSpaceWeatherPolicyPtr(policy))
	return DecayEstimate{TimeToDecayS: value.TimeToDecayS, ReentryState: publicCartesian(value.ReentryState), ReentryAltitudeKm: value.ReentryAltitudeKm}, publicError(err)
}

// EstimateDecayWithSourcePolicyAndContext estimates the first reentry crossing
// using a parsed space-weather table under an explicit SpaceWeatherPolicy (nil
// selects the engine default policy) and an optional PropagationContext.
func EstimateDecayWithSourcePolicyAndContext(initial CartesianState, config DecayConfig, table *SpaceWeatherTable, policy *SpaceWeatherPolicy, context *PropagationContext) (DecayEstimate, error) {
	if table == nil || table.native == nil {
		return DecayEstimate{}, ErrClosed
	}
	value, err := native.EstimateDecayWithSourcePolicyAndContext(nativeCartesian(initial), nativeDecayConfig(config.besideTable(table)), table.native, nativeSpaceWeatherPolicyPtr(policy), nativePropagationContext(context))
	return DecayEstimate{TimeToDecayS: value.TimeToDecayS, ReentryState: publicCartesian(value.ReentryState), ReentryAltitudeKm: value.ReentryAltitudeKm}, publicError(err)
}
