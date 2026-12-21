package sidereon

// SlantDelayAtHeight evaluates one IONEX slant delay in metres under the
// default strict policy for a receiver at WGS84 ellipsoidal height heightM
// metres. Angles are degrees and the epoch is whole UTC seconds since J2000.
// The obliquity and the ionospheric pierce point depend on heightM;
// SlantDelay evaluates the same query at a height of zero.
func (i *IONEX) SlantDelayAtHeight(lat, lon, heightM, azimuth, elevation float64, epochJ2000S int64, frequencyHz float64) (float64, error) {
	if i == nil || i.handle == nil {
		return 0, ErrClosed
	}
	v, e := i.handle.SlantDelayAtHeight(lat, lon, heightM, azimuth, elevation, epochJ2000S, frequencyHz)
	return v, publicError(e)
}

// SlantDelayWithPolicyAtHeight evaluates one IONEX slant delay under a
// coverage policy, with the default missing-node and mapping policies, for a
// receiver at WGS84 ellipsoidal height heightM metres. A refused query returns
// its typed detail with the error.
func (i *IONEX) SlantDelayWithPolicyAtHeight(lat, lon, heightM, azimuth, elevation float64, epochJ2000S int64, frequencyHz float64, policy IONEXCoveragePolicy) (IONEXSlantDelayEvaluation, *IONEXSlantError, error) {
	if i == nil || i.handle == nil {
		return IONEXSlantDelayEvaluation{}, nil, ErrClosed
	}
	v, detail, e := i.handle.SlantDelayWithCoveragePolicyAtHeight(lat, lon, heightM, azimuth, elevation, epochJ2000S, frequencyHz, uint32(policy))
	return publicIONEXEvaluation(v), publicIONEXSlantError(detail), publicError(e)
}

// SlantDelayWithSlantPolicyAtHeight evaluates one IONEX slant delay at a
// whole-second UTC epoch under the coverage, missing-node, and mapping
// policies of policy, for a receiver at WGS84 ellipsoidal height heightM
// metres. A refused query returns its typed detail with the error.
func (i *IONEX) SlantDelayWithSlantPolicyAtHeight(lat, lon, heightM, azimuth, elevation float64, epochJ2000S int64, frequencyHz float64, policy IONEXSlantPolicy) (IONEXSlantDelayEvaluation, *IONEXSlantError, error) {
	if i == nil || i.handle == nil {
		return IONEXSlantDelayEvaluation{}, nil, ErrClosed
	}
	v, detail, e := i.handle.SlantDelayWithPolicyAtHeight(lat, lon, heightM, azimuth, elevation, epochJ2000S, frequencyHz, nativeIONEXPolicy(policy))
	return publicIONEXEvaluation(v), publicIONEXSlantError(detail), publicError(e)
}

// SlantDelayAtInstantAtHeight evaluates one IONEX slant delay at an exact
// scale-tagged epoch under the default strict policy, for a receiver at WGS84
// ellipsoidal height heightM metres.
func (i *IONEX) SlantDelayAtInstantAtHeight(lat, lon, heightM, azimuth, elevation float64, epoch ClockEpoch, frequencyHz float64) (float64, *IONEXEpochError, error) {
	if i == nil || i.handle == nil {
		return 0, nil, ErrClosed
	}
	delay, detail, err := i.handle.SlantDelayAtInstantAtHeight(lat, lon, heightM, azimuth, elevation, nativeClockEpoch(epoch), frequencyHz)
	return delay, publicIONEXEpochError(detail), publicError(err)
}

// SlantDelayAtInstantWithPolicyAtHeight evaluates one IONEX slant delay at an
// exact scale-tagged epoch under policy, for a receiver at WGS84 ellipsoidal
// height heightM metres, and returns the complete typed detail.
func (i *IONEX) SlantDelayAtInstantWithPolicyAtHeight(lat, lon, heightM, azimuth, elevation float64, epoch ClockEpoch, frequencyHz float64, policy IONEXSlantPolicy) (IONEXInstantSlantResult, error) {
	if i == nil || i.handle == nil {
		return IONEXInstantSlantResult{}, ErrClosed
	}
	row, err := i.handle.SlantDelayAtInstantWithPolicyAtHeight(lat, lon, heightM, azimuth, elevation, nativeClockEpoch(epoch), frequencyHz, nativeIONEXPolicy(policy))
	return publicIONEXInstantRow(row), publicError(err)
}
