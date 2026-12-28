package sidereon

import "sidereon.dev/go/v4/internal/native"

// SSRBiasReason says why a bias has its status.
type SSRBiasReason uint32

const (
	// SSRBiasReasonAvailable means that it is valid.
	SSRBiasReasonAvailable SSRBiasReason = 0
	// SSRBiasReasonNoRecord means that there is no record.
	SSRBiasReasonNoRecord SSRBiasReason = 1
	// SSRBiasReasonTransmittedUnavailable means that it was sent as unavailable.
	SSRBiasReasonTransmittedUnavailable SSRBiasReason = 2
	// SSRBiasReasonConversionUnavailable means that the phase is there in cycles, but its
	// carrier frequency is not known.
	SSRBiasReasonConversionUnavailable SSRBiasReason = 3
	// SSRBiasReasonEpochBeforeReference means that the time is before
	// ReasonRefEpochJ2000S.
	SSRBiasReasonEpochBeforeReference SSRBiasReason = 4
	// SSRBiasReasonEpochExpired means that the time is after ReasonExpiryEpochJ2000S.
	SSRBiasReasonEpochExpired SSRBiasReason = 5
	// SSRBiasReasonExcludedByDoNotUse means that the satellite is excluded from
	// ReasonRefEpochJ2000S for ReasonValidityIntervalS.
	SSRBiasReasonExcludedByDoNotUse SSRBiasReason = 6
	// SSRBiasReasonPhaseDiscontinuity means that the phase does not continue;
	// Discontinuity says how.
	SSRBiasReasonPhaseDiscontinuity SSRBiasReason = 7
	// SSRBiasReasonUnknownSignal means that the signal index names no physical signal.
	SSRBiasReasonUnknownSignal SSRBiasReason = 8
	// SSRBiasReasonUnknown is a reason that a later engine adds.
	SSRBiasReasonUnknown SSRBiasReason = 999
)

// SSRDiscontinuity says how a phase bias relates to the arc before it.
type SSRDiscontinuity uint32

const (
	// SSRDiscontinuityInitial is a new arc without one before it.
	SSRDiscontinuityInitial SSRDiscontinuity = 0
	// SSRDiscontinuityContinuous means that the arc goes on.
	SSRDiscontinuityContinuous SSRDiscontinuity = 1
	// SSRDiscontinuityHASIndicatorChanged means that the discontinuity indicator of
	// Galileo HAS changed.
	SSRDiscontinuityHASIndicatorChanged SSRDiscontinuity = 2
	// SSRDiscontinuityRTCMCounterChanged means that the discontinuity counter of the RTCM
	// or IGS message changed.
	SSRDiscontinuityRTCMCounterChanged SSRDiscontinuity = 3
	// SSRDiscontinuitySolutionChanged means that the provider or the solution changed.
	SSRDiscontinuitySolutionChanged SSRDiscontinuity = 4
	// SSRDiscontinuityStaleArc means that the stated arc is an earlier one.
	SSRDiscontinuityStaleArc SSRDiscontinuity = 5
	// SSRDiscontinuityFutureArc means that the stated arc is from a later time.
	SSRDiscontinuityFutureArc SSRDiscontinuity = 6
	// SSRDiscontinuityMismatchedArc means that the stated arc is for another satellite,
	// signal or provider.
	SSRDiscontinuityMismatchedArc SSRDiscontinuity = 7
	// SSRDiscontinuityUnknown is a relation that a later engine adds.
	SSRDiscontinuityUnknown SSRDiscontinuity = 999
)

// SSRBiasQueryResult is a code or phase bias at one time. A value whose switch is off, or
// that Reason or Discontinuity does not name, is zero.
type SSRBiasQueryResult struct {
	// Status says whether to use the bias.
	Status SSRBiasStatus
	// HasBiasM says that BiasM, the bias in metres, is stated. It can be stated for a
	// bias that Status says not to use.
	HasBiasM bool
	BiasM    float64
	// HasBiasCycles says that BiasCycles is stated, for a phase bias that is sent in
	// cycles.
	HasBiasCycles bool
	BiasCycles    float64
	// Signal is the signal of the query: the physical signal where its index names one.
	Signal PPPSSRSignalKey
	// HasSourceSignal says that SourceSignal, the source and the index of the record
	// found, is stated.
	HasSourceSignal bool
	SourceSignal    PPPSSRSignalKey
	// HasSolution says that Solution, the provider and the solution, is stated.
	HasSolution bool
	Solution    PPPSSRSolutionID
	// HasIODSSR says that IODSSR, the SSR issue of data, is stated.
	HasIODSSR bool
	IODSSR    uint8
	// HasRefEpoch says that RefEpochJ2000S, the reference epoch in seconds past J2000 of
	// GPS time, is stated. The age of the bias is the time of the query less this epoch.
	HasRefEpoch    bool
	RefEpochJ2000S float64
	// HasLifetime says that LifetimeS, the validity or the update interval in seconds, is
	// stated.
	HasLifetime bool
	LifetimeS   float64
	// LifetimeIsValidity says that LifetimeS limits the use, as the validity interval of
	// Galileo HAS does. The update interval of RTCM and IGS SSR does not.
	LifetimeIsValidity bool
	// Reason says why the bias has its status.
	Reason                                                                 SSRBiasReason
	ReasonRefEpochJ2000S, ReasonExpiryEpochJ2000S, ReasonValidityIntervalS float64
	// HasDiscontinuityIndicator says that DiscontinuityIndicator is stated, for a phase
	// bias.
	HasDiscontinuityIndicator bool
	DiscontinuityIndicator    uint8
	// DiscontinuityIndicatorIsHAS says that the indicator is that of Galileo HAS, 0 to 3,
	// and not the counter of RTCM and IGS SSR, 0 to 15.
	DiscontinuityIndicatorIsHAS bool
	// HasDiscontinuity says that Discontinuity is stated, for a phase bias.
	HasDiscontinuity bool
	Discontinuity    SSRDiscontinuity
	// PreviousIndicator and CurrentIndicator are the indicator or counter before and after
	// a change of it.
	PreviousIndicator, CurrentIndicator uint8
	// PreviousSolution and CurrentSolution are the solution before and after a change of
	// it.
	PreviousSolution, CurrentSolution PPPSSRSolutionID
}

func nativeSSRSignal(value PPPSSRSignalKey) native.PppSsrSignalKey {
	return native.PppSsrSignalKey{IsPhysical: value.IsPhysical, System: uint32(value.System), Code: value.Code, Source: uint32(value.Source), Index: value.Index}
}

func publicSSRBiasQueryResult(v native.SSRBiasQueryResult) SSRBiasQueryResult {
	return SSRBiasQueryResult{
		Status: SSRBiasStatus(v.Status), HasBiasM: v.HasBiasM, BiasM: v.BiasM, HasBiasCycles: v.HasBiasCycles, BiasCycles: v.BiasCycles,
		Signal: publicPPPSSRSignalKey(v.Signal), HasSourceSignal: v.HasSourceSignal, SourceSignal: publicPPPSSRSignalKey(v.SourceSignal),
		HasSolution: v.HasSolution, Solution: publicPPPSSRSolutionID(v.Solution), HasIODSSR: v.HasIODSSR, IODSSR: v.IODSSR,
		HasRefEpoch: v.HasRefEpoch, RefEpochJ2000S: v.RefEpochJ2000S, HasLifetime: v.HasLifetime, LifetimeIsValidity: v.LifetimeIsValidity, LifetimeS: v.LifetimeS,
		Reason: SSRBiasReason(v.Reason), ReasonRefEpochJ2000S: v.ReasonRefEpochJ2000S, ReasonExpiryEpochJ2000S: v.ReasonExpiryEpochJ2000S, ReasonValidityIntervalS: v.ReasonValidityIntervalS,
		HasDiscontinuityIndicator: v.HasDiscontinuityIndicator, DiscontinuityIndicatorIsHAS: v.IndicatorIsHAS, DiscontinuityIndicator: v.DiscontinuityIndicator,
		HasDiscontinuity: v.HasDiscontinuity, Discontinuity: SSRDiscontinuity(v.Discontinuity), PreviousIndicator: v.PreviousIndicator, CurrentIndicator: v.CurrentIndicator,
		PreviousSolution: publicPPPSSRSolutionID(v.PreviousSolution), CurrentSolution: publicPPPSSRSolutionID(v.CurrentSolution),
	}
}

// QueryCodeBias returns the code bias of a satellite and signal at an instant, seconds
// past J2000 of GPS time, with the reason when it cannot be used. A bias that cannot be
// used does not fail the call; Status tells. A signal that two sources index differently
// is one signal: the answer is the record that the store holds for it, whichever source
// sent it.
func (s *SSRCorrectionStore) QueryCodeBias(satellite string, signal PPPSSRSignalKey, tJ2000S float64) (SSRBiasQueryResult, error) {
	if s == nil {
		return SSRBiasQueryResult{}, ErrClosed
	}
	value, err := s.handle.QueryCodeBias(satellite, nativeSSRSignal(signal), tJ2000S)
	if err != nil {
		return SSRBiasQueryResult{}, publicError(err)
	}
	return publicSSRBiasQueryResult(value), nil
}

// QueryPhaseBias returns the phase bias of a satellite and signal at an instant, with its
// continuity. See QueryCodeBias for the signal and the instant. acknowledged is the arc
// that the caller is in, or nil to start one. A bias that does not continue that arc has
// the status SSRBiasPhaseDiscontinuityNeedsReset. The arc returned is the one at this
// instant, nil when there is no record. It is the caller's to close, and acknowledged
// stays the caller's.
func (s *SSRCorrectionStore) QueryPhaseBias(satellite string, signal PPPSSRSignalKey, tJ2000S float64, acknowledged *SSRPhaseContinuity) (SSRBiasQueryResult, *SSRPhaseContinuity, error) {
	if s == nil {
		return SSRBiasQueryResult{}, nil, ErrClosed
	}
	var arc *native.SsrPhaseContinuityToken
	if acknowledged != nil {
		if arc = acknowledged.handle; arc == nil {
			return SSRBiasQueryResult{}, nil, ErrClosed
		}
	}
	value, next, err := s.handle.QueryPhaseBias(satellite, nativeSSRSignal(signal), tJ2000S, arc)
	if err != nil {
		return SSRBiasQueryResult{}, nil, publicError(err)
	}
	result := publicSSRBiasQueryResult(value)
	if next == nil {
		return result, nil, nil
	}
	return result, &SSRPhaseContinuity{handle: next}, nil
}

// SSRPhaseContinuityInfo is what the arc of a phase bias states.
type SSRPhaseContinuityInfo struct {
	SatelliteID string
	Signal      PPPSSRSignalKey
	Solution    PPPSSRSolutionID
	// ArcStartJ2000S is the start of the arc in seconds past J2000 of GPS time.
	ArcStartJ2000S float64
	// RawIndicator is the discontinuity indicator or counter as sent.
	RawIndicator uint8
	// Generation tells arcs with the same start apart.
	Generation uint32
}

// Info returns what the arc states.
func (c *SSRPhaseContinuity) Info() (SSRPhaseContinuityInfo, error) {
	if c == nil {
		return SSRPhaseContinuityInfo{}, ErrClosed
	}
	value, err := c.handle.Info()
	return SSRPhaseContinuityInfo{
		SatelliteID: value.SatelliteID, Signal: publicPPPSSRSignalKey(value.Signal), Solution: publicPPPSSRSolutionID(value.Solution),
		ArcStartJ2000S: value.ArcStartJ2000S, RawIndicator: value.RawIndicator, Generation: value.Generation,
	}, publicError(err)
}

// SSRSignalOfIndex returns the signal behind an index of a bias message. Each source has
// a table of its own for every system. IsPhysical is false, and the result has the index
// itself, where the table leaves it reserved.
func SSRSignalOfIndex(source SSRSource, system GNSSSystem, index uint8) (PPPSSRSignalKey, error) {
	value, err := native.SSRSignalPhysical(uint32(source), uint32(system), index)
	if err != nil {
		return PPPSSRSignalKey{}, publicError(err)
	}
	return publicPPPSSRSignalKey(value), nil
}

// SingleFrequencyGroupDelayS returns the group delay in seconds that a single-frequency
// pseudorange takes with the clock of a source at an instant, seconds past J2000 of GPS
// time: that of the broadcast record behind the state, also for a state corrected by SBAS
// or SSR. There is none where the source has no state, or none with a group delay, as for
// a precise product.
func SingleFrequencyGroupDelayS(source EphemerisSource, satellite string, tJ2000S float64) (delayS float64, present bool, err error) {
	src, err := nativeSource(source)
	if err != nil {
		return 0, false, err
	}
	delayS, present, err = native.EphemerisSourceGroupDelayS(src, satellite, tJ2000S)
	return delayS, present, publicError(err)
}

// SSRSatelliteAttitude is the attitude of the satellites for corrections that refer to
// the centre of mass.
type SSRSatelliteAttitude uint32

const (
	// SSRSatelliteAttitudeUnavailable states none. A satellite whose orbit correction
	// refers to the centre of mass then has no state.
	SSRSatelliteAttitudeUnavailable SSRSatelliteAttitude = 0
	// SSRSatelliteAttitudeNominalSunFixed is the nominal attitude: one axis to the Earth,
	// the solar panels turned to the Sun. It does not cover turns at noon, midnight or in
	// the shadow.
	SSRSatelliteAttitudeNominalSunFixed SSRSatelliteAttitude = 1
)

// nativeSSRSourceOptions returns nil where the source states none of the options.
func nativeSSRSourceOptions(src EphemerisSourceRef) (*native.SSRSourceOptions, error) {
	if src.SSRRegionalProviders == nil && src.SSRSatelliteAntennas == nil && src.SSRSatelliteAttitude == 0 && !src.SSRPermissiveUT1 && src.SSRUT1Departure == nil {
		return nil, nil
	}
	out := &native.SSRSourceOptions{
		RegionalProviders: src.SSRRegionalProviders, SatelliteAttitude: uint32(src.SSRSatelliteAttitude),
		PermissiveUT1: src.SSRPermissiveUT1, UT1Departure: (*uint32)(src.SSRUT1Departure),
	}
	if src.SSRSatelliteAntennas != nil {
		if src.SSRSatelliteAntennas.native == nil {
			return nil, ErrClosed
		}
		out.SatelliteAntennas = src.SSRSatelliteAntennas.native
	}
	return out, nil
}
