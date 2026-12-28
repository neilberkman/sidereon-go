package sidereon

import "sidereon.dev/go/v4/internal/native"

// SatelliteEventKind classifies a detected satellite event.
type SatelliteEventKind uint32

const (
	// SatelliteEventKindManeuver identifies a flagged maneuver or unflagged orbit discontinuity.
	SatelliteEventKindManeuver SatelliteEventKind = SatelliteEventKind(native.SatelliteEventKindManeuverValue)
	// SatelliteEventKindClockJump identifies a flagged clock event, phase jump, or reset.
	SatelliteEventKindClockJump SatelliteEventKind = SatelliteEventKind(native.SatelliteEventKindClockJumpValue)
	// SatelliteEventKindOutage identifies a broadcast unusable interval without an established orbit or clock step.
	SatelliteEventKindOutage SatelliteEventKind = SatelliteEventKind(native.SatelliteEventKindOutageValue)
)

// EventEvidenceKind identifies the type of supporting evidence attached to a satellite event.
type EventEvidenceKind uint32

const (
	// EventEvidenceKindSP3ManeuverFlag indicates SP3 records carried the maneuver flag M.
	EventEvidenceKindSP3ManeuverFlag EventEvidenceKind = EventEvidenceKind(native.EventEvidenceKindSP3ManeuverFlagValue)
	// EventEvidenceKindSP3ClockEventFlag indicates SP3 records carried the clock-event flag E.
	EventEvidenceKindSP3ClockEventFlag EventEvidenceKind = EventEvidenceKind(native.EventEvidenceKindSP3ClockEventFlagValue)
	// EventEvidenceKindProductDisagreement indicates two SP3 products disagreed at a shared epoch.
	EventEvidenceKindProductDisagreement EventEvidenceKind = EventEvidenceKind(native.EventEvidenceKindProductDisagreementValue)
	// EventEvidenceKindHoldOutResidual indicates a hold-out interpolation residual exceeded the tolerance.
	EventEvidenceKindHoldOutResidual EventEvidenceKind = EventEvidenceKind(native.EventEvidenceKindHoldOutResidualValue)
	// EventEvidenceKindArcFitResidual indicates one orbit fitted across a data gap exceeded the RMS bound.
	EventEvidenceKindArcFitResidual EventEvidenceKind = EventEvidenceKind(native.EventEvidenceKindArcFitResidualValue)
	// EventEvidenceKindBroadcastHealth indicates broadcast records marked the satellite unhealthy.
	EventEvidenceKindBroadcastHealth EventEvidenceKind = EventEvidenceKind(native.EventEvidenceKindBroadcastHealthValue)
	// EventEvidenceKindBroadcastUpload indicates the closing broadcast data set has an off-hour toe upload signature.
	EventEvidenceKindBroadcastUpload EventEvidenceKind = EventEvidenceKind(native.EventEvidenceKindBroadcastUploadValue)
	// EventEvidenceKindBroadcastOrbitStep indicates consecutive healthy broadcast data sets disagreed in orbit.
	EventEvidenceKindBroadcastOrbitStep EventEvidenceKind = EventEvidenceKind(native.EventEvidenceKindBroadcastOrbitStepValue)
	// EventEvidenceKindBroadcastClockStep indicates consecutive healthy broadcast clock polynomials disagreed.
	EventEvidenceKindBroadcastClockStep EventEvidenceKind = EventEvidenceKind(native.EventEvidenceKindBroadcastClockStepValue)
	// EventEvidenceKindClockSeriesStep indicates a clock series first difference departed from the series rate.
	EventEvidenceKindClockSeriesStep EventEvidenceKind = EventEvidenceKind(native.EventEvidenceKindClockSeriesStepValue)
)

// EventSizeKind identifies the unit and kind of an event's strongest measured magnitude.
type EventSizeKind uint32

const (
	// EventSizeKindNone indicates no quantitative size was measured.
	EventSizeKindNone EventSizeKind = EventSizeKind(native.EventSizeKindNoneValue)
	// EventSizeKindPositionM indicates a position departure in metres.
	EventSizeKindPositionM EventSizeKind = EventSizeKind(native.EventSizeKindPositionMValue)
	// EventSizeKindAlongTrackDeltaVMS indicates an along-track velocity change in metres per second.
	EventSizeKindAlongTrackDeltaVMS EventSizeKind = EventSizeKind(native.EventSizeKindAlongTrackDeltaVMSValue)
	// EventSizeKindClockS indicates a clock phase step in seconds.
	EventSizeKindClockS EventSizeKind = EventSizeKind(native.EventSizeKindClockSValue)
)

// UntestedReason explains why a span of a satellite series was not examined.
type UntestedReason uint32

const (
	// UntestedReasonTooFewSamples indicates too few samples on one side of a gap or too few first differences.
	UntestedReasonTooFewSamples UntestedReason = UntestedReason(native.UntestedReasonTooFewSamplesValue)
	// UntestedReasonGapTooLong indicates a data gap exceeded GapFitOptions.MaxGapS.
	UntestedReasonGapTooLong UntestedReason = UntestedReason(native.UntestedReasonGapTooLongValue)
	// UntestedReasonFitFailed indicates an orbit fit across the gap failed on
	// its samples. Refused fit options are an error of the call instead.
	UntestedReasonFitFailed UntestedReason = UntestedReason(native.UntestedReasonFitFailedValue)
	// UntestedReasonClockGap indicates a clock interval exceeded the series sampling spacing times GapFactor.
	UntestedReasonClockGap UntestedReason = UntestedReason(native.UntestedReasonClockGapValue)
	// UntestedReasonBroadcastExtrapolation indicates two broadcast data sets lay too far apart to compare at one epoch.
	UntestedReasonBroadcastExtrapolation UntestedReason = UntestedReason(native.UntestedReasonBroadcastExtrapolationValue)
	// UntestedReasonIsolatedDataSet indicates an isolated defective broadcast data set was skipped between agreeing neighbours.
	UntestedReasonIsolatedDataSet UntestedReason = UntestedReason(native.UntestedReasonIsolatedDataSetValue)
	// UntestedReasonRunEnd indicates a span lay at an end of a position run without centered hold-out stencils.
	UntestedReasonRunEnd UntestedReason = UntestedReason(native.UntestedReasonRunEndValue)
	// UntestedReasonToleranceAboveMaximum indicates that the interpolation error of the
	// orbit is too large at this spacing for the hold-out check: the tolerance is above
	// SP3OrbitResidualTolerance.MaximumM. A residual above the tolerance is still an event.
	UntestedReasonToleranceAboveMaximum UntestedReason = UntestedReason(native.UntestedReasonToleranceAboveMaximumValue)
	// UntestedReasonNoOrbitLimits indicates that the hold-out check has no orbit limits
	// for the satellite.
	UntestedReasonNoOrbitLimits UntestedReason = UntestedReason(native.UntestedReasonNoOrbitLimitsValue)
)

// FitTarget selects which event kinds split event-free arcs.
type FitTarget uint32

const (
	// FitTargetOrbit splits arcs at maneuvers and outages.
	FitTargetOrbit FitTarget = FitTarget(native.FitTargetOrbitValue)
	// FitTargetClock splits arcs at clock jumps and outages.
	FitTargetClock FitTarget = FitTarget(native.FitTargetClockValue)
	// FitTargetOrbitAndClock splits arcs at every event.
	FitTargetOrbitAndClock FitTarget = FitTarget(native.FitTargetOrbitAndClockValue)
)

// SatelliteSelectionKind selects which satellites a detector examines.
type SatelliteSelectionKind uint32

const (
	// SatelliteSelectionKindAll examines every satellite present in the supplied products.
	SatelliteSelectionKindAll SatelliteSelectionKind = SatelliteSelectionKind(native.SatelliteSelectionKindAllValue)
	// SatelliteSelectionKindSystem examines every satellite of one constellation.
	SatelliteSelectionKindSystem SatelliteSelectionKind = SatelliteSelectionKind(native.SatelliteSelectionKindSystemValue)
	// SatelliteSelectionKindSatellites examines an explicit list of satellite tokens.
	SatelliteSelectionKindSatellites SatelliteSelectionKind = SatelliteSelectionKind(native.SatelliteSelectionKindSatellitesValue)
)

// SatelliteSelection selects the satellites examined by event detectors.
type SatelliteSelection struct {
	// Kind selects All, System, or explicit Satellites.
	Kind SatelliteSelectionKind
	// System identifies the constellation when Kind is SatelliteSelectionKindSystem.
	System GNSSSystem
	// Satellites holds explicit satellite IDs when Kind is
	// SatelliteSelectionKindSatellites: at least one, an empty list is refused.
	Satellites []string
}

func (s SatelliteSelection) check(name string) error {
	if s.Kind != SatelliteSelectionKindSatellites {
		return nil
	}
	return refuseEmptySelection(name+".Satellites", "set Kind to SatelliteSelectionKindAll", s.Satellites)
}

// ClockSample holds one sample of a satellite clock series.
type ClockSample struct {
	// EpochJ2000S is the sample epoch in seconds since J2000.
	EpochJ2000S float64
	// ClockS is the satellite clock offset in seconds.
	ClockS float64
}

// GapFitOptions configures the arc-fit test across SP3 position gaps.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type GapFitOptions struct {
	// SideS is the span of samples taken on each side of a gap, in seconds.
	SideS float64
	// MinSideSamples is the fewest samples required on each side of a gap.
	MinSideSamples int
	// MaxGapS is the longest gap tested, in seconds.
	MaxGapS float64
	// BoundM is the bound on the three-dimensional RMS residual of the fit, in metres.
	BoundM float64
	// UseCustomFit selects Fit and Environment, also when both are zero. A Fit or
	// Environment that is not zero applies without it. For the engine's default
	// orbit-fit options leave all three at their zero values.
	UseCustomFit bool
	// Fit holds custom orbit-fit options,
	// including GeometryThresholds; nil GeometryThresholds uses the engine's
	// default thresholds. Thresholds that are not finite and positive return
	// StatusInvalidArgument, as from FitSP3PreciseOrbitV2. The thresholds set
	// the geometry-quality tier of each gap fit; the arc-fit test compares
	// only the fit's RMS residual with BoundM, so the event report does not
	// depend on them.
	//
	// Options that no samples can be fitted with, such as a space-weather
	// table without drag or an Earth-orientation provider in Environment with
	// another UT1 policy, return StatusInvalidArgument with
	// EngineErrorFamilySatelliteEvents (kind "gap_fit_options"), also when the
	// series has no gap.
	Fit OrbitFitOptionsV2
	// Environment holds optional propagation environment settings of the fit.
	Environment PropagationEnvironment
	// PermissiveUT1 selects permissive UT1 validity when true and strict UT1
	// validity when false. The built-in Earth-orientation provider, used by
	// force models that need one when Environment gives none, has this policy.
	// A provider in Environment must have it too.
	PermissiveUT1 bool
	// HasPermissiveUT1 reports that PermissiveUT1 is stated, also when it is false.
	// Otherwise the engine's default applies unless it is true.
	HasPermissiveUT1 bool
}

// SP3OrbitEventOptions configures SP3 orbit event detection.
type SP3OrbitEventOptions struct {
	// Satellites selects which satellites are examined.
	Satellites SatelliteSelection
	// EnableProductDisagreement enables the comparison of the products with each other.
	EnableProductDisagreement bool
	// HasEnableProductDisagreement reports that EnableProductDisagreement is stated,
	// also when it is false. Otherwise the engine's default applies: the test runs.
	HasEnableProductDisagreement bool
	// HasProductDisagreementBoundM states ProductDisagreementBoundM when it is zero.
	HasProductDisagreementBoundM bool
	// ProductDisagreementBoundM is the bound on two-product separation at a shared epoch, in metres.
	ProductDisagreementBoundM float64
	// EnableHoldOut enables the check of the hold-out interpolation residual. Without a
	// stated HoldOutToleranceM the tolerance follows the orbit of the satellite.
	EnableHoldOut bool
	// HasEnableHoldOut reports that EnableHoldOut is stated, also when it is false.
	// Otherwise the engine's default applies: the check runs.
	HasEnableHoldOut bool
	// HoldOutToleranceM is one tolerance in metres for every sample, in place of the one
	// that follows the orbit. It does not know the interpolation error, which grows with
	// the spacing and the eccentricity. At 900 s that is up to 20 m for Galileo E14 and
	// E18: a tolerance below it reports events they did not have.
	HoldOutToleranceM float64
	// HasHoldOutToleranceM states HoldOutToleranceM when it is zero.
	HasHoldOutToleranceM bool
	// OrbitTolerance holds the constants and orbit limits of the tolerance that follows
	// the orbit; nil has the engine's defaults. It is refused beside HoldOutToleranceM
	// and without the check.
	OrbitTolerance *SP3OrbitResidualTolerance
	// EnableGapFit enables the arc-fit test across SP3 position gaps.
	EnableGapFit bool
	// HasEnableGapFit reports that EnableGapFit is stated, also when it is false.
	// Otherwise the engine's default applies unless it is true.
	HasEnableGapFit bool
	// GapFit holds the gap-fit parameters. They have no effect with EnableGapFit
	// stated as false.
	GapFit GapFitOptions
}

// ClockJumpOptions configures clock jump detection for SP3 clock series and standalone clock series.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type ClockJumpOptions struct {
	// Satellites selects which satellites SP3ClockEvents examines.
	Satellites SatelliteSelection
	// ThresholdSigmas is the robust-sigma departure threshold for rate outliers.
	ThresholdSigmas float64
	// MinStepS is the smallest phase step reported, in seconds.
	MinStepS float64
	// HasMinStepS reports that MinStepS is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero MinStepS.
	HasMinStepS bool
	// MinDifferences is the fewest first differences required for the jump test to run.
	MinDifferences int
	// GapFactor is the maximum spacing multiple of the series smallest step before leaving a clock gap.
	GapFactor float64
}

// BroadcastEventOptions configures broadcast navigation event detection and post-event seeding.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type BroadcastEventOptions struct {
	// Satellites selects which satellites BroadcastEvents examines.
	Satellites SatelliteSelection
	// OrbitStepBoundM is the bound on separation between consecutive healthy broadcast data sets, in metres.
	OrbitStepBoundM float64
	// ClockStepBoundS is the bound on clock difference between consecutive healthy broadcast data sets, in seconds.
	ClockStepBoundS float64
	// MaxExtrapolationS is the maximum extrapolation beyond the system age limit, in seconds.
	MaxExtrapolationS float64
	// HasMaxExtrapolationS reports that MaxExtrapolationS is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero MaxExtrapolationS.
	HasMaxExtrapolationS bool
}

// EventSize holds the strongest measured magnitude of a satellite event.
type EventSize struct {
	// Kind identifies the unit and meaning of Value, or EventSizeKindNone when unmeasured.
	Kind EventSizeKind
	// Value holds the measured magnitude in the unit implied by Kind, or 0 when Kind is EventSizeKindNone.
	Value float64
}

// EventEvidence holds one piece of evidence supporting a satellite event.
// Fields unused by the active Kind are zeroed.
type EventEvidence struct {
	// Kind identifies which evidence variant is populated.
	Kind EventEvidenceKind
	// Records is the consecutive record count for SP3 flag and broadcast health evidence.
	Records int
	// Samples is the fitted sample count for arc-fit residual evidence.
	Samples int
	// Health is the raw broadcast health word for broadcast health evidence.
	Health uint32
	// SeparationM is the position separation in metres for product-disagreement and broadcast-orbit-step evidence.
	SeparationM float64
	// BoundM is the position bound in metres for product-disagreement, arc-fit, and broadcast-orbit-step evidence.
	BoundM float64
	// ResidualM is the hold-out interpolation residual in metres.
	ResidualM float64
	// ToleranceM is the hold-out interpolation tolerance in metres.
	ToleranceM float64
	// RMS3DM is the three-dimensional RMS residual of the gap arc fit in metres.
	RMS3DM float64
	// ToeOffsetS is the offset of toe from the nearest hour in seconds for broadcast upload evidence.
	ToeOffsetS float64
	// SemiMajorAxisStepM is the semi-major axis step in metres for broadcast-orbit-step evidence.
	SemiMajorAxisStepM float64
	// AlongTrackDeltaVMS is the implied circular-orbit along-track delta-v in metres per second.
	AlongTrackDeltaVMS float64
	// StepS is the clock phase step in seconds for broadcast-clock-step and clock-series-step evidence.
	StepS float64
	// BoundS is the clock step bound in seconds for broadcast-clock-step evidence.
	BoundS float64
	// NoiseS is the robust noise of one difference at the interval in seconds for clock-series-step evidence.
	NoiseS float64
	// ThresholdSigmas is the sigma threshold multiple for clock-series-step evidence.
	ThresholdSigmas float64
}

// SatelliteEventSummary holds summary metadata of one satellite event.
// HasEndJ2000S distinguishes an event that has ended from an open-ended event.
type SatelliteEventSummary struct {
	// Satellite is the satellite identifier token.
	Satellite string
	// Kind classifies the event as maneuver, clock jump, or outage.
	Kind SatelliteEventKind
	// StartJ2000S is the last epoch known to precede the event, in seconds since J2000.
	StartJ2000S float64
	// HasEndJ2000S is true when the event has ended and false when data ends before the event does.
	HasEndJ2000S bool
	// EndJ2000S is the first epoch known to follow the event in seconds since J2000 when HasEndJ2000S is true.
	EndJ2000S float64
	// Size is the strongest measured size of the event.
	Size EventSize
	// EvidenceCount is the number of EventEvidence entries attached to this event.
	EvidenceCount int
}

// UntestedInterval holds one span of a series that no test could examine.
type UntestedInterval struct {
	// StartJ2000S is the start of the untested span in seconds since J2000.
	StartJ2000S float64
	// EndJ2000S is the end of the untested span in seconds since J2000.
	EndJ2000S float64
	// Reason explains why the span was not tested.
	Reason UntestedReason
}

// EventFreeArc holds one maximal event-free span for a satellite.
type EventFreeArc struct {
	// Satellite is the satellite identifier token.
	Satellite string
	// StartJ2000S is the first usable epoch of the arc in seconds since J2000.
	StartJ2000S float64
	// EndJ2000S is the last usable epoch of the arc in seconds since J2000.
	EndJ2000S float64
	// DurationS is the arc duration in seconds.
	DurationS float64
}

// SatelliteTimelineSummary holds summary metadata of one satellite's timeline.
type SatelliteTimelineSummary struct {
	// Satellite is the satellite identifier token.
	Satellite string
	// FirstJ2000S is the first epoch of the data examined in seconds since J2000.
	FirstJ2000S float64
	// LastJ2000S is the last epoch of the data examined in seconds since J2000.
	LastJ2000S float64
	// EventCount is the number of events in the timeline.
	EventCount int
	// UntestedCount is the number of untested spans in the timeline.
	UntestedCount int
}

// PostEventSeed holds a post-event satellite state seeded from the first clean
// healthy broadcast data set transmitted after an event.
type PostEventSeed struct {
	// Satellite is the satellite identifier token.
	Satellite string
	// EpochJ2000S is the state epoch in seconds since J2000 (GPS time).
	EpochJ2000S float64
	// PositionECEFM is the antenna phase center ECEF position in metres.
	PositionECEFM [3]float64
	// VelocityECEFMS is the ECEF velocity in metres per second.
	VelocityECEFMS [3]float64
	// ClockS is the satellite clock offset in seconds (with relativistic term, without group delay).
	ClockS float64
	// ClockDriftSS is the satellite clock drift in seconds per second.
	ClockDriftSS float64
	// ToeJ2000S is the broadcast data set reference epoch toe in seconds since J2000 (GPS time).
	ToeJ2000S float64
	// TransmittedJ2000S is the data set transmission epoch in seconds since J2000 (GPS time).
	TransmittedJ2000S float64
	// PostEventJ2000S is the post-event epoch placed by the broadcast product in seconds since J2000 (GPS time).
	PostEventJ2000S float64
	// HasIssueOfData reports whether IssueOfDataIssue and IssueOfDataMessage are present.
	HasIssueOfData bool
	// IssueOfDataIssue is the native issue-of-data value;
	// HasIssueOfData states it when it is zero.
	IssueOfDataIssue uint32
	// IssueOfDataMessage is the native navigation-message code carrying the issue value;
	// HasIssueOfData states it when it is zero.
	IssueOfDataMessage uint32
	// HasSVAccuracyM reports whether SVAccuracyM is present.
	HasSVAccuracyM bool
	// SVAccuracyM is the signal-in-space accuracy stated by the data set in metres;
	// HasSVAccuracyM states it when it is zero.
	SVAccuracyM float64
	// BroadcastHistoryS is the broadcast history after the event in seconds.
	BroadcastHistoryS float64
}

// SatelliteEventReport owns a native multi-satellite event report and must not
// be copied after first use.
type SatelliteEventReport struct {
	_      noCopy
	handle *native.SatelliteEventReport
}

// SatelliteTimeline owns a native single-satellite event timeline and must not
// be copied after first use.
type SatelliteTimeline struct {
	_      noCopy
	handle *native.SatelliteTimeline
}

// SatelliteEvent owns a native satellite event handle and must not be copied
// after first use.
type SatelliteEvent struct {
	_      noCopy
	handle *native.SatelliteEvent
}

func publicSatelliteSelection(v native.SatelliteSelection) SatelliteSelection {
	return SatelliteSelection{
		Kind:       SatelliteSelectionKind(v.Kind),
		System:     GNSSSystem(v.System),
		Satellites: append([]string(nil), v.Satellites...),
	}
}

func nativeSatelliteSelection(v SatelliteSelection) native.SatelliteSelection {
	return native.SatelliteSelection{
		Kind:       uint32(v.Kind),
		System:     uint32(v.System),
		Satellites: append([]string(nil), v.Satellites...),
	}
}

func publicGapFitOptions(v native.GapFitOptions) GapFitOptions {
	return GapFitOptions{
		SideS:            v.SideS,
		MinSideSamples:   v.MinSideSamples,
		MaxGapS:          v.MaxGapS,
		BoundM:           v.BoundM,
		UseCustomFit:     v.UseCustomFit,
		Fit:              publicOrbitFitOptionsV2(v.Fit),
		HasPermissiveUT1: true, PermissiveUT1: v.PermissiveUT1,
	}
}

func nativeGapFitOptions(v GapFitOptions) native.GapFitOptions {
	v = gapFitOptionsDefaults.complete(v)
	var fit native.OrbitFitOptionsV2
	var env native.PropagationEnvironment
	if v.UseCustomFit {
		fit = nativeOrbitFitOptionsV2(v.Fit)
		env = nativePropagationEnvironment(v.Fit.Base.ForceComponents, v.Environment)
	}
	return native.GapFitOptions{
		SideS:          v.SideS,
		MinSideSamples: v.MinSideSamples,
		MaxGapS:        v.MaxGapS,
		BoundM:         v.BoundM,
		UseCustomFit:   v.UseCustomFit,
		Fit:            fit,
		Environment:    env,
		PermissiveUT1:  v.PermissiveUT1,
	}
}

func publicEventSize(v native.EventSize) EventSize {
	return EventSize{Kind: EventSizeKind(v.Kind), Value: v.Value}
}

func publicEventEvidence(v native.EventEvidence) EventEvidence {
	return EventEvidence{
		Kind:               EventEvidenceKind(v.Kind),
		Records:            v.Records,
		Samples:            v.Samples,
		Health:             v.Health,
		SeparationM:        v.SeparationM,
		BoundM:             v.BoundM,
		ResidualM:          v.ResidualM,
		ToleranceM:         v.ToleranceM,
		RMS3DM:             v.RMS3DM,
		ToeOffsetS:         v.ToeOffsetS,
		SemiMajorAxisStepM: v.SemiMajorAxisStepM,
		AlongTrackDeltaVMS: v.AlongTrackDeltaVMS,
		StepS:              v.StepS,
		BoundS:             v.BoundS,
		NoiseS:             v.NoiseS,
		ThresholdSigmas:    v.ThresholdSigmas,
	}
}

func publicEventSummary(v native.SatelliteEventSummary) SatelliteEventSummary {
	return SatelliteEventSummary{
		Satellite:     v.Satellite,
		Kind:          SatelliteEventKind(v.Kind),
		StartJ2000S:   v.StartJ2000S,
		HasEndJ2000S:  v.HasEndJ2000S,
		EndJ2000S:     v.EndJ2000S,
		Size:          publicEventSize(v.Size),
		EvidenceCount: v.EvidenceCount,
	}
}

func publicTimelineSummary(v native.SatelliteTimelineSummary) SatelliteTimelineSummary {
	return SatelliteTimelineSummary{
		Satellite:     v.Satellite,
		FirstJ2000S:   v.FirstJ2000S,
		LastJ2000S:    v.LastJ2000S,
		EventCount:    v.EventCount,
		UntestedCount: v.UntestedCount,
	}
}

func publicUntestedInterval(v native.UntestedInterval) UntestedInterval {
	return UntestedInterval{
		StartJ2000S: v.StartJ2000S,
		EndJ2000S:   v.EndJ2000S,
		Reason:      UntestedReason(v.Reason),
	}
}

func publicEventFreeArc(v native.EventFreeArc) EventFreeArc {
	return EventFreeArc{
		Satellite:   v.Satellite,
		StartJ2000S: v.StartJ2000S,
		EndJ2000S:   v.EndJ2000S,
		DurationS:   v.DurationS,
	}
}

func publicPostEventSeed(v native.PostEventSeed) PostEventSeed {
	return PostEventSeed{
		Satellite:          v.Satellite,
		EpochJ2000S:        v.EpochJ2000S,
		PositionECEFM:      v.PositionECEFM,
		VelocityECEFMS:     v.VelocityECEFMS,
		ClockS:             v.ClockS,
		ClockDriftSS:       v.ClockDriftSS,
		ToeJ2000S:          v.ToeJ2000S,
		TransmittedJ2000S:  v.TransmittedJ2000S,
		PostEventJ2000S:    v.PostEventJ2000S,
		HasIssueOfData:     v.HasIssueOfData,
		IssueOfDataIssue:   v.IssueOfDataIssue,
		IssueOfDataMessage: v.IssueOfDataMessage,
		HasSVAccuracyM:     v.HasSVAccuracyM,
		SVAccuracyM:        v.SVAccuracyM,
		BroadcastHistoryS:  v.BroadcastHistoryS,
	}
}

func nativePostEventSeed(v PostEventSeed) native.PostEventSeed {
	v = stated(v)
	return native.PostEventSeed{
		Satellite:          v.Satellite,
		EpochJ2000S:        v.EpochJ2000S,
		PositionECEFM:      v.PositionECEFM,
		VelocityECEFMS:     v.VelocityECEFMS,
		ClockS:             v.ClockS,
		ClockDriftSS:       v.ClockDriftSS,
		ToeJ2000S:          v.ToeJ2000S,
		TransmittedJ2000S:  v.TransmittedJ2000S,
		PostEventJ2000S:    v.PostEventJ2000S,
		HasIssueOfData:     v.HasIssueOfData,
		IssueOfDataIssue:   v.IssueOfDataIssue,
		IssueOfDataMessage: v.IssueOfDataMessage,
		HasSVAccuracyM:     v.HasSVAccuracyM,
		SVAccuracyM:        v.SVAccuracyM,
		BroadcastHistoryS:  v.BroadcastHistoryS,
	}
}

// DefaultSatelliteSelection returns the native default SatelliteSelection (All).
func DefaultSatelliteSelection() (SatelliteSelection, error) {
	v, err := native.DefaultSatelliteSelection()
	return publicSatelliteSelection(v), publicError(err)
}

// DefaultGapFitOptions returns native default gap-fit options.
func DefaultGapFitOptions() (GapFitOptions, error) {
	v, err := native.DefaultGapFitOptions()
	return publicGapFitOptions(v), publicError(err)
}

// DefaultSP3OrbitEventOptions returns native default options for SP3OrbitEvents.
func DefaultSP3OrbitEventOptions() (SP3OrbitEventOptions, error) {
	v, err := native.DefaultSP3OrbitEventOptions()
	if err != nil {
		return SP3OrbitEventOptions{}, publicError(err)
	}
	return SP3OrbitEventOptions{
		Satellites:                   publicSatelliteSelection(v.Satellites),
		HasEnableProductDisagreement: true, EnableProductDisagreement: v.HasProductDisagreementBoundM,
		HasProductDisagreementBoundM: v.HasProductDisagreementBoundM,
		ProductDisagreementBoundM:    v.ProductDisagreementBoundM,
		HasEnableHoldOut:             true, EnableHoldOut: v.HoldOutKind != residualToleranceOff,
		HasHoldOutToleranceM: v.HoldOutKind == residualToleranceFixed,
		HoldOutToleranceM:    v.HoldOutToleranceM,
		HasEnableGapFit:      true, EnableGapFit: v.EnableGapFit,
		GapFit: publicGapFitOptions(v.GapFit),
	}, nil
}

// DefaultClockJumpOptions returns native default options for SP3ClockEvents and ClockSeriesJumps.
func DefaultClockJumpOptions() (ClockJumpOptions, error) {
	v, err := native.DefaultClockJumpOptions()
	if err != nil {
		return ClockJumpOptions{}, publicError(err)
	}
	return ClockJumpOptions{
		Satellites:      publicSatelliteSelection(v.Satellites),
		ThresholdSigmas: v.ThresholdSigmas,
		HasMinStepS:     true, MinStepS: v.MinStepS,
		MinDifferences: v.MinDifferences,
		GapFactor:      v.GapFactor,
	}, nil
}

// DefaultBroadcastEventOptions returns native default options for BroadcastEvents and PostEventBroadcastSeed.
func DefaultBroadcastEventOptions() (BroadcastEventOptions, error) {
	v, err := native.DefaultBroadcastEventOptions()
	if err != nil {
		return BroadcastEventOptions{}, publicError(err)
	}
	return BroadcastEventOptions{
		Satellites:           publicSatelliteSelection(v.Satellites),
		OrbitStepBoundM:      v.OrbitStepBoundM,
		ClockStepBoundS:      v.ClockStepBoundS,
		HasMaxExtrapolationS: true, MaxExtrapolationS: v.MaxExtrapolationS,
	}, nil
}

// SP3OrbitEvents detects orbit maneuvers and discontinuities across a series of
// SP3 products. Passing nil for options uses native defaults.
//
// Gap-fit options that no samples can be fitted with return
// StatusInvalidArgument with EngineErrorFamilySatelliteEvents (kind
// "gap_fit_options", whose "cause" is the refusal of the orbit fit), with or
// without a gap in the series. Fixed space weather that is negative or not
// finite is refused the same way when the fit of a gap reads it. A fit that
// fails on the samples of one gap leaves that gap untested
// (UntestedReasonFitFailed).
func SP3OrbitEvents(products []*SP3, options *SP3OrbitEventOptions) (*SatelliteEventReport, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	options = sp3OrbitEventOptionsDefaults.completePointer(options)
	if options != nil {
		if err := options.Satellites.check("SP3OrbitEventOptions.Satellites"); err != nil {
			return nil, err
		}
	}
	if err := refuseClosed("products", products); err != nil {
		return nil, err
	}
	nativeProducts := make([]*native.SP3, len(products))
	for i, sp3 := range products {
		nativeProducts[i] = sp3.handle
	}
	var nativeOpts *native.SP3OrbitEventOptions
	if options != nil {
		holdOut := uint8(residualToleranceOrbit)
		switch {
		case !options.EnableHoldOut:
			holdOut = residualToleranceOff
		case options.HasHoldOutToleranceM:
			holdOut = residualToleranceFixed
		}
		o := native.SP3OrbitEventOptions{
			Satellites:                   nativeSatelliteSelection(options.Satellites),
			HasProductDisagreementBoundM: options.EnableProductDisagreement,
			ProductDisagreementBoundM:    options.ProductDisagreementBoundM,
			HoldOutKind:                  holdOut,
			HoldOutToleranceM:            options.HoldOutToleranceM,
			OrbitTolerance:               nativeSP3OrbitTolerance(options.OrbitTolerance),
			EnableGapFit:                 options.EnableGapFit,
		}
		if options.EnableGapFit {
			o.GapFit = nativeGapFitOptions(options.GapFit)
		}
		nativeOpts = &o
	}
	h, err := native.SP3OrbitEvents(nativeProducts, nativeOpts)
	if err != nil {
		return nil, publicError(err)
	}
	return &SatelliteEventReport{handle: h}, nil
}

// SP3ClockEvents detects clock events and phase jumps across a series of SP3
// products. Passing nil for options uses native defaults.
func SP3ClockEvents(products []*SP3, options *ClockJumpOptions) (*SatelliteEventReport, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	options = clockJumpOptionsDefaults.completePointer(options)
	if options != nil {
		if err := options.Satellites.check("ClockJumpOptions.Satellites"); err != nil {
			return nil, err
		}
	}
	if err := refuseClosed("products", products); err != nil {
		return nil, err
	}
	nativeProducts := make([]*native.SP3, len(products))
	for i, sp3 := range products {
		nativeProducts[i] = sp3.handle
	}
	var nativeOpts *native.ClockJumpOptions
	if options != nil {
		o := native.ClockJumpOptions{
			Satellites:      nativeSatelliteSelection(options.Satellites),
			ThresholdSigmas: options.ThresholdSigmas,
			MinStepS:        options.MinStepS,
			MinDifferences:  options.MinDifferences,
			GapFactor:       options.GapFactor,
		}
		nativeOpts = &o
	}
	h, err := native.SP3ClockEvents(nativeProducts, nativeOpts)
	if err != nil {
		return nil, publicError(err)
	}
	return &SatelliteEventReport{handle: h}, nil
}

// ClockSeriesJumps detects phase jumps in one satellite's clock sample series.
// Passing nil for options uses native defaults; stated Satellites are refused.
func ClockSeriesJumps(satellite string, samples []ClockSample, options *ClockJumpOptions) (*SatelliteTimeline, error) {
	if err := checkModes(clockSeries, options); err != nil {
		return nil, err
	}
	options = clockJumpOptionsDefaults.completePointer(options)
	nativeSamples := make([]native.ClockSample, len(samples))
	for i, s := range samples {
		nativeSamples[i] = native.ClockSample{EpochJ2000S: s.EpochJ2000S, ClockS: s.ClockS}
	}
	var nativeOpts *native.ClockJumpOptions
	if options != nil {
		o := native.ClockJumpOptions{
			Satellites:      nativeSatelliteSelection(options.Satellites),
			ThresholdSigmas: options.ThresholdSigmas,
			MinStepS:        options.MinStepS,
			MinDifferences:  options.MinDifferences,
			GapFactor:       options.GapFactor,
		}
		nativeOpts = &o
	}
	h, err := native.ClockSeriesJumps(satellite, nativeSamples, nativeOpts)
	if err != nil {
		return nil, publicError(err)
	}
	return &SatelliteTimeline{handle: h}, nil
}

// BroadcastEvents detects outages, maneuvers, and clock steps in a broadcast
// navigation product. Passing nil for options uses native defaults.
func BroadcastEvents(broadcast *BroadcastEphemeris, options *BroadcastEventOptions) (*SatelliteEventReport, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	options = broadcastEventOptionsDefaults.completePointer(options)
	if options != nil {
		if err := options.Satellites.check("BroadcastEventOptions.Satellites"); err != nil {
			return nil, err
		}
	}
	if broadcast == nil || broadcast.handle == nil {
		return nil, ErrClosed
	}
	var nativeOpts *native.BroadcastEventOptions
	if options != nil {
		o := native.BroadcastEventOptions{
			Satellites:        nativeSatelliteSelection(options.Satellites),
			OrbitStepBoundM:   options.OrbitStepBoundM,
			ClockStepBoundS:   options.ClockStepBoundS,
			MaxExtrapolationS: options.MaxExtrapolationS,
		}
		nativeOpts = &o
	}
	h, err := native.BroadcastEvents(broadcast.handle, nativeOpts)
	if err != nil {
		return nil, publicError(err)
	}
	return &SatelliteEventReport{handle: h}, nil
}

// Close releases the native satellite event report handle; repeated calls are safe.
func (r *SatelliteEventReport) Close() error {
	if r == nil || r.handle == nil {
		return nil
	}
	return publicError(r.handle.Close())
}

// TimeScale returns the report's time scale.
func (r *SatelliteEventReport) TimeScale() (TimeScale, error) {
	if r == nil || r.handle == nil {
		return 0, ErrClosed
	}
	v, err := r.handle.TimeScale()
	return TimeScale(v), publicError(err)
}

// SatelliteCount returns the number of satellites with timelines in the report.
func (r *SatelliteEventReport) SatelliteCount() (int, error) {
	if r == nil || r.handle == nil {
		return 0, ErrClosed
	}
	v, err := r.handle.SatelliteCount()
	return v, publicError(err)
}

// Satellites returns the sorted satellite tokens present in the report.
func (r *SatelliteEventReport) Satellites() ([]string, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	v, err := r.handle.Satellites()
	return v, publicError(err)
}

// TimelineSummary returns summary metadata for satellite's timeline if present.
func (r *SatelliteEventReport) TimelineSummary(satellite string) (SatelliteTimelineSummary, bool, error) {
	if r == nil || r.handle == nil {
		return SatelliteTimelineSummary{}, false, ErrClosed
	}
	v, ok, err := r.handle.TimelineSummary(satellite)
	return publicTimelineSummary(v), ok, publicError(err)
}

// Timeline clones satellite's timeline out of the report as an owned handle if present.
func (r *SatelliteEventReport) Timeline(satellite string) (*SatelliteTimeline, bool, error) {
	if r == nil || r.handle == nil {
		return nil, false, ErrClosed
	}
	h, ok, err := r.handle.Timeline(satellite)
	if err != nil {
		return nil, false, publicError(err)
	}
	if !ok {
		return nil, false, nil
	}
	return &SatelliteTimeline{handle: h}, true, nil
}

// EventCount returns the total number of events across all satellites in the report.
func (r *SatelliteEventReport) EventCount() (int, error) {
	if r == nil || r.handle == nil {
		return 0, ErrClosed
	}
	v, err := r.handle.EventCount()
	return v, publicError(err)
}

// Events returns summaries of every event across all satellites in report order.
func (r *SatelliteEventReport) Events() ([]SatelliteEventSummary, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	rows, err := r.handle.Events()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]SatelliteEventSummary, len(rows))
	for i, row := range rows {
		out[i] = publicEventSummary(row)
	}
	return out, nil
}

// Event clones the flatIndex-th event across the report as an owned handle.
func (r *SatelliteEventReport) Event(flatIndex int) (*SatelliteEvent, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	h, err := r.handle.Event(flatIndex)
	if err != nil {
		return nil, publicError(err)
	}
	return &SatelliteEvent{handle: h}, nil
}

// EventEvidence returns the evidence rows for the flatIndex-th event across the report.
func (r *SatelliteEventReport) EventEvidence(flatIndex int) ([]EventEvidence, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	rows, err := r.handle.EventEvidence(flatIndex)
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]EventEvidence, len(rows))
	for i, row := range rows {
		out[i] = publicEventEvidence(row)
	}
	return out, nil
}

// EventFreeArcs returns the maximal event-free arcs of every satellite in the report for target.
func (r *SatelliteEventReport) EventFreeArcs(target FitTarget) ([]EventFreeArc, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	rows, err := r.handle.EventFreeArcs(uint32(target))
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]EventFreeArc, len(rows))
	for i, row := range rows {
		out[i] = publicEventFreeArc(row)
	}
	return out, nil
}

// Combine joins this report with other (in the same time scale) into a newly
// owned report; both input reports remain valid and caller-owned.
func (r *SatelliteEventReport) Combine(other *SatelliteEventReport) (*SatelliteEventReport, error) {
	if r == nil || r.handle == nil || other == nil || other.handle == nil {
		return nil, ErrClosed
	}
	h, err := r.handle.Combine(other.handle)
	if err != nil {
		return nil, publicError(err)
	}
	return &SatelliteEventReport{handle: h}, nil
}

// Close releases the native satellite timeline handle; repeated calls are safe.
func (t *SatelliteTimeline) Close() error {
	if t == nil || t.handle == nil {
		return nil
	}
	return publicError(t.handle.Close())
}

// Summary returns summary metadata of this satellite timeline.
func (t *SatelliteTimeline) Summary() (SatelliteTimelineSummary, error) {
	if t == nil || t.handle == nil {
		return SatelliteTimelineSummary{}, ErrClosed
	}
	v, err := t.handle.Summary()
	return publicTimelineSummary(v), publicError(err)
}

// Events returns summaries of every event in the timeline in start order.
func (t *SatelliteTimeline) Events() ([]SatelliteEventSummary, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	rows, err := t.handle.Events()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]SatelliteEventSummary, len(rows))
	for i, row := range rows {
		out[i] = publicEventSummary(row)
	}
	return out, nil
}

// EventsOf returns summaries of events matching kind in start order.
func (t *SatelliteTimeline) EventsOf(kind SatelliteEventKind) ([]SatelliteEventSummary, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	rows, err := t.handle.EventsOf(uint32(kind))
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]SatelliteEventSummary, len(rows))
	for i, row := range rows {
		out[i] = publicEventSummary(row)
	}
	return out, nil
}

// Event clones the index-th event of this timeline as an owned handle.
func (t *SatelliteTimeline) Event(index int) (*SatelliteEvent, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	h, err := t.handle.Event(index)
	if err != nil {
		return nil, publicError(err)
	}
	return &SatelliteEvent{handle: h}, nil
}

// EventEvidence returns the evidence entries attached to the index-th event of this timeline.
func (t *SatelliteTimeline) EventEvidence(index int) ([]EventEvidence, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	rows, err := t.handle.EventEvidence(index)
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]EventEvidence, len(rows))
	for i, row := range rows {
		out[i] = publicEventEvidence(row)
	}
	return out, nil
}

// Untested returns spans of the timeline that no test could examine.
func (t *SatelliteTimeline) Untested() ([]UntestedInterval, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	rows, err := t.handle.Untested()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]UntestedInterval, len(rows))
	for i, row := range rows {
		out[i] = publicUntestedInterval(row)
	}
	return out, nil
}

// CleanHistoryAfterS returns the length in seconds of event-free data after
// eventIndex, or (0, false, nil) when eventIndex is out of range, the event has
// no end, or bounds are invalid.
func (t *SatelliteTimeline) CleanHistoryAfterS(eventIndex int) (float64, bool, error) {
	if t == nil || t.handle == nil {
		return 0, false, ErrClosed
	}
	v, ok, err := t.handle.CleanHistoryAfterS(eventIndex)
	return v, ok, publicError(err)
}

// EventFreeArcs returns the maximal event-free arcs of this timeline for target.
func (t *SatelliteTimeline) EventFreeArcs(target FitTarget) ([]EventFreeArc, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	rows, err := t.handle.EventFreeArcs(uint32(target))
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]EventFreeArc, len(rows))
	for i, row := range rows {
		out[i] = publicEventFreeArc(row)
	}
	return out, nil
}

// Close releases the native satellite event handle; repeated calls are safe.
func (e *SatelliteEvent) Close() error {
	if e == nil || e.handle == nil {
		return nil
	}
	return publicError(e.handle.Close())
}

// Summary returns summary fields of this satellite event.
func (e *SatelliteEvent) Summary() (SatelliteEventSummary, error) {
	if e == nil || e.handle == nil {
		return SatelliteEventSummary{}, ErrClosed
	}
	v, err := e.handle.Summary()
	return publicEventSummary(v), publicError(err)
}

// Size returns the strongest measured size of this satellite event.
func (e *SatelliteEvent) Size() (EventSize, error) {
	if e == nil || e.handle == nil {
		return EventSize{}, ErrClosed
	}
	v, err := e.handle.Size()
	return publicEventSize(v), publicError(err)
}

// Evidence returns the supporting evidence list of this satellite event.
func (e *SatelliteEvent) Evidence() ([]EventEvidence, error) {
	if e == nil || e.handle == nil {
		return nil, ErrClosed
	}
	rows, err := e.handle.Evidence()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]EventEvidence, len(rows))
	for i, row := range rows {
		out[i] = publicEventEvidence(row)
	}
	return out, nil
}

// SetBounds updates startJ2000S and optional endJ2000S on this owned event;
// hasEndJ2000S == false marks the event as open-ended.
func (e *SatelliteEvent) SetBounds(startJ2000S float64, hasEndJ2000S bool, endJ2000S float64) error {
	if e == nil || e.handle == nil {
		return ErrClosed
	}
	return publicError(e.handle.SetBounds(startJ2000S, hasEndJ2000S, endJ2000S))
}

// PostEventBroadcastSeed seeds the post-event orbit and clock state of the
// event's satellite from the first clean healthy broadcast data set transmitted
// after event. Passing nil for epochJ2000S evaluates at the selected data set's
// reference epoch toe; passing nil for options uses native defaults, and stated
// Satellites are refused.
func PostEventBroadcastSeed(broadcast *BroadcastEphemeris, event *SatelliteEvent, epochJ2000S *float64, options *BroadcastEventOptions) (PostEventSeed, error) {
	if err := checkModes(seedAfterEvent, options); err != nil {
		return PostEventSeed{}, err
	}
	options = broadcastEventOptionsDefaults.completePointer(options)
	if broadcast == nil || broadcast.handle == nil || event == nil || event.handle == nil {
		return PostEventSeed{}, ErrClosed
	}
	var nativeOpts *native.BroadcastEventOptions
	if options != nil {
		o := native.BroadcastEventOptions{
			Satellites:        nativeSatelliteSelection(options.Satellites),
			OrbitStepBoundM:   options.OrbitStepBoundM,
			ClockStepBoundS:   options.ClockStepBoundS,
			MaxExtrapolationS: options.MaxExtrapolationS,
		}
		nativeOpts = &o
	}
	v, err := native.PostEventBroadcastSeed(broadcast.handle, event.handle, epochJ2000S, nativeOpts)
	return publicPostEventSeed(v), publicError(err)
}

// HistorySAt returns the post-event history in seconds that a fit has at epochJ2000S.
func (s PostEventSeed) HistorySAt(epochJ2000S float64) (float64, error) {
	v, err := native.PostEventSeedHistorySAt(nativePostEventSeed(s), epochJ2000S)
	return v, publicError(err)
}
