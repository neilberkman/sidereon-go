package sidereon

import "sidereon.dev/go/v4/internal/native"

// RTKLIBMaxSat is the largest one-based satellite number.
const RTKLIBMaxSat = 221

// RTKLIBSatelliteNumber maps a system and PRN to the RTKLIB index.
// QZSS PRNs start at 193 and SBAS PRNs at 120.
func RTKLIBSatelliteNumber(system GNSSSystem, prn uint16) (uint64, error) {
	n, err := native.RTKLIBSatelliteNumber(uint32(system), prn)
	return n, publicError(err)
}

// RTKLIBSatelliteSystem returns the system and PRN for a one-based RTKLIB index.
func RTKLIBSatelliteSystem(sat uint64) (GNSSSystem, uint16, error) {
	system, prn, err := native.RTKLIBSatelliteSystem(sat)
	return GNSSSystem(system), prn, publicError(err)
}

// RelposStatus is the RTKLIB solution code.
type RelposStatus uint8

const (
	// RelposStatusNone indicates no position solution.
	RelposStatusNone RelposStatus = 0
	// RelposStatusFixed indicates a fixed ambiguity solution.
	RelposStatusFixed RelposStatus = 1
	// RelposStatusFloat indicates a float ambiguity solution.
	RelposStatusFloat RelposStatus = 2
	// RelposStatusDifferential indicates differential positioning.
	RelposStatusDifferential RelposStatus = 4
	// RelposStatusSingle indicates a single-point solution.
	RelposStatusSingle RelposStatus = 5
)

// RTKLIBCode returns the RTKLIB solution code.
func (s RelposStatus) RTKLIBCode() uint8 { return uint8(s) }

// RelposStatusFromRTKLIBCode decodes a solution code and reports whether it is known.
func RelposStatusFromRTKLIBCode(code uint8) (RelposStatus, bool) {
	switch s := RelposStatus(code); s {
	case RelposStatusNone, RelposStatusFixed, RelposStatusFloat, RelposStatusDifferential, RelposStatusSingle:
		return s, true
	}
	return RelposStatusNone, false
}

// RelposMode identifies the rover motion model.
type RelposMode = native.RelposMode

const (
	// RelposModeKinematic permits a moving rover.
	RelposModeKinematic RelposMode = iota
	// RelposModeStatic treats the rover as stationary.
	RelposModeStatic
)

// RelposAmbiguityMode controls carrier ambiguity resolution. The zero value is
// the engine's default.
type RelposAmbiguityMode = native.RelposAmbiguityMode

const (
	// RelposAmbiguityFixAndHold constrains ambiguities after fixing.
	RelposAmbiguityFixAndHold RelposAmbiguityMode = iota
	// RelposAmbiguityOff keeps the float solution.
	RelposAmbiguityOff
	// RelposAmbiguityContinuous carries ambiguities across epochs.
	RelposAmbiguityContinuous
	// RelposAmbiguityInstantaneous initializes ambiguities at every epoch.
	RelposAmbiguityInstantaneous
)

// RelposGLONASSAmbiguityMode controls GLONASS ambiguity resolution. The zero
// value is the engine's default.
type RelposGLONASSAmbiguityMode = native.RelposGLONASSAmbiguityMode

const (
	// RelposGLONASSFixAndHold requests GLONASS fix and hold.
	RelposGLONASSFixAndHold RelposGLONASSAmbiguityMode = iota
	// RelposGLONASSOff disables GLONASS ambiguity resolution.
	RelposGLONASSOff
	// RelposGLONASSOn enables GLONASS ambiguity resolution.
	RelposGLONASSOn
	// RelposGLONASSAutocal requests automatic bias calibration.
	RelposGLONASSAutocal
)

// RelposReceiver identifies one end of the baseline.
type RelposReceiver uint32

const (
	// RelposRover identifies the rover observations.
	RelposRover RelposReceiver = 1
	// RelposBase identifies the reference observations.
	RelposBase RelposReceiver = 2
)

// RelposOptions configures one baseline. Systems is a mask with bit
// 1 << system for each GNSSSystem. Antenna arrays put the rover first,
// the base second and ENU metres on the last axis.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type RelposOptions struct {
	_ struct{}

	// Mode sets the motion model.
	Mode RelposMode
	// Dynamics enables receiver dynamics. Set it to false for this filter.
	Dynamics bool
	// HasDynamics reports that Dynamics is stated, also when it is false.
	// Otherwise the engine's default applies unless it is true.
	HasDynamics bool
	// Frequencies is the number of carriers, from one through three.
	Frequencies uint64
	// Systems selects the enabled constellations.
	Systems uint32
	// ElevationMaskRad is the minimum satellite elevation.
	ElevationMaskRad float64
	// HasElevationMaskRad reports that ElevationMaskRad is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero ElevationMaskRad.
	HasElevationMaskRad bool
	// AmbiguityMode selects the carrier ambiguity strategy.
	AmbiguityMode RelposAmbiguityMode
	// GLONASSAmbiguityMode controls GLONASS bias handling.
	GLONASSAmbiguityMode RelposGLONASSAmbiguityMode
	// BeiDouAmbiguities and AmbiguityFilter enable optional ambiguity processing.
	BeiDouAmbiguities, AmbiguityFilter bool
	// HasAmbiguityFilter reports that AmbiguityFilter is stated, also when it is false.
	// Otherwise the engine's default applies unless it is true.
	HasAmbiguityFilter bool
	// MaxOutage is the outage limit in epochs.
	MaxOutage uint32
	// HasMaxOutage reports that MaxOutage is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero MaxOutage.
	HasMaxOutage bool
	// MinLock is the minimum lock count for fixing.
	MinLock int32
	// MinFixSatellites, MinHoldSatellites and MinDropSatellites set satellite count limits.
	MinFixSatellites, MinHoldSatellites, MinDropSatellites int32
	// HasMinDropSatellites reports that MinDropSatellites is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero MinDropSatellites.
	HasMinDropSatellites bool
	// HasMinHoldSatellites reports that MinHoldSatellites is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero MinHoldSatellites.
	HasMinHoldSatellites bool
	// HasMinFixSatellites reports that MinFixSatellites is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero MinFixSatellites.
	HasMinFixSatellites bool
	// MinFix is the required consecutive fix count before holding ambiguities.
	MinFix int32
	// HasMinFix reports that MinFix is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero MinFix.
	HasMinFix bool
	// CodePhaseRatio is the code to phase error ratio by carrier.
	CodePhaseRatio [3]float64
	// HasCodePhaseRatio reports that CodePhaseRatio is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero CodePhaseRatio.
	HasCodePhaseRatio bool
	// PhaseErrorM, PhaseErrorElevationM and PhaseErrorBaselineM specify the phase error model.
	PhaseErrorM, PhaseErrorElevationM, PhaseErrorBaselineM float64
	// HasPhaseErrorElevationM reports that PhaseErrorElevationM is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero PhaseErrorElevationM.
	HasPhaseErrorElevationM bool
	// HasPhaseErrorM reports that PhaseErrorM is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero PhaseErrorM.
	HasPhaseErrorM bool
	// SatelliteClockStability is the fractional clock stability.
	SatelliteClockStability float64
	// HasSatelliteClockStability reports that SatelliteClockStability is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero SatelliteClockStability.
	HasSatelliteClockStability bool
	// InitialBiasStdCycles and BiasProcessNoise control the carrier bias uncertainty.
	InitialBiasStdCycles, BiasProcessNoise float64
	// HasBiasProcessNoise reports that BiasProcessNoise is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero BiasProcessNoise.
	HasBiasProcessNoise bool
	// HasInitialBiasStdCycles reports that InitialBiasStdCycles is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero InitialBiasStdCycles.
	HasInitialBiasStdCycles bool
	// RatioThreshold is the ambiguity acceptance threshold.
	RatioThreshold float64
	// HasRatioThreshold reports that RatioThreshold is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero RatioThreshold.
	HasRatioThreshold bool
	// MaxPositionVarianceM2 sets the position variance limit for fixing.
	MaxPositionVarianceM2 float64
	// HasMaxPositionVarianceM2 reports that MaxPositionVarianceM2 is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero MaxPositionVarianceM2.
	HasMaxPositionVarianceM2 bool
	// MinRatioThreshold and MaxRatioThreshold bound the ratio threshold.
	MinRatioThreshold, MaxRatioThreshold float64
	// HasMaxRatioThreshold reports that MaxRatioThreshold is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero MaxRatioThreshold.
	HasMaxRatioThreshold bool
	// HasMinRatioThreshold reports that MinRatioThreshold is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero MinRatioThreshold.
	HasMinRatioThreshold bool
	// AmbiguityElevationMaskRad and HoldElevationMaskRad set the fixing and holding masks.
	AmbiguityElevationMaskRad, HoldElevationMaskRad float64
	// SlipThresholdM sets the cycle slip detection threshold.
	SlipThresholdM float64
	// HasSlipThresholdM reports that SlipThresholdM is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero SlipThresholdM.
	HasSlipThresholdM bool
	// HoldVarianceCycles2 is the variance of the ambiguity hold constraint.
	HoldVarianceCycles2 float64
	// HasHoldVarianceCycles2 reports that HoldVarianceCycles2 is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero HoldVarianceCycles2.
	HasHoldVarianceCycles2 bool
	// MaxAgeS limits the time difference between base and rover observations.
	MaxAgeS float64
	// HasMaxAgeS reports that MaxAgeS is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero MaxAgeS.
	HasMaxAgeS bool
	// MaxInnovationM sets the phase and code innovation limits.
	MaxInnovationM [2]float64
	// HasMaxInnovationM reports that MaxInnovationM is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero MaxInnovationM.
	HasMaxInnovationM bool
	// Iterations is the number of filter iterations.
	Iterations uint64
	// BaseECEFM is the base station position in metres.
	BaseECEFM [3]float64
	// SolidEarthTide enables solid Earth tide corrections.
	SolidEarthTide bool
	// AntennaOffsetENUM gives offsets by receiver and carrier.
	AntennaOffsetENUM [2][3][3]float64
	// AntennaDeltaENUM gives antenna deltas by receiver.
	AntennaDeltaENUM [2][3]float64
}

// DefaultRelposOptions returns RTKLIB receiver defaults. Set BaseECEFM,
// disable Dynamics and choose RelposGLONASSOff or RelposGLONASSOn for
// the default systems before constructing the filter.
func DefaultRelposOptions() RelposOptions {
	return relposOptionsFromNative(native.DefaultRelposOptions())
}

func relposOptionsFromNative(v native.RelposOptions) RelposOptions {
	return RelposOptions{
		Mode: v.Mode, HasDynamics: true, Dynamics: v.Dynamics, Frequencies: v.Frequencies, Systems: v.Systems,
		HasElevationMaskRad: true, ElevationMaskRad: v.ElevationMaskRad, AmbiguityMode: RelposAmbiguityMode(relposAmbiguityModeNumbers.public(uint32(v.AmbiguityMode))), GLONASSAmbiguityMode: RelposGLONASSAmbiguityMode(relposAmbiguityModeNumbers.public(uint32(v.GLONASSAmbiguityMode))),
		BeiDouAmbiguities: v.BeiDouAmbiguities, HasAmbiguityFilter: true, AmbiguityFilter: v.AmbiguityFilter,
		HasMaxOutage: true, MaxOutage: v.MaxOutage, MinLock: v.MinLock, HasMinFix: true, MinFix: v.MinFix,
		HasMinFixSatellites: true, MinFixSatellites: v.MinFixSatellites, HasMinHoldSatellites: true, MinHoldSatellites: v.MinHoldSatellites, HasMinDropSatellites: true, MinDropSatellites: v.MinDropSatellites,
		HasCodePhaseRatio: true, CodePhaseRatio: v.CodePhaseRatio, HasPhaseErrorM: true, PhaseErrorM: v.PhaseErrorM,
		HasPhaseErrorElevationM: true, PhaseErrorElevationM: v.PhaseErrorElevationM, PhaseErrorBaselineM: v.PhaseErrorBaselineM,
		HasSatelliteClockStability: true, SatelliteClockStability: v.SatelliteClockStability, HasInitialBiasStdCycles: true, InitialBiasStdCycles: v.InitialBiasStdCycles, HasBiasProcessNoise: true, BiasProcessNoise: v.BiasProcessNoise,
		HasRatioThreshold: true, RatioThreshold: v.RatioThreshold, HasMaxPositionVarianceM2: true, MaxPositionVarianceM2: v.MaxPositionVarianceM2,
		HasMinRatioThreshold: true, MinRatioThreshold: v.MinRatioThreshold, HasMaxRatioThreshold: true, MaxRatioThreshold: v.MaxRatioThreshold,
		AmbiguityElevationMaskRad: v.AmbiguityElevationMaskRad, HoldElevationMaskRad: v.HoldElevationMaskRad,
		HasSlipThresholdM: true, SlipThresholdM: v.SlipThresholdM, HasHoldVarianceCycles2: true, HoldVarianceCycles2: v.HoldVarianceCycles2, HasMaxAgeS: true, MaxAgeS: v.MaxAgeS,
		HasMaxInnovationM: true, MaxInnovationM: v.MaxInnovationM, Iterations: v.Iterations, BaseECEFM: v.BaseECEFM,
		SolidEarthTide: v.SolidEarthTide, AntennaOffsetENUM: v.AntennaOffsetENUM, AntennaDeltaENUM: v.AntennaDeltaENUM,
	}
}

// RelposObservation holds measurements on up to three carriers and the
// satellite state at transmission. Zero denotes an absent measurement.
type RelposObservation struct {
	// System and PRN identify the satellite.
	System GNSSSystem
	PRN    uint16
	// Receiver identifies the end of the baseline.
	Receiver RelposReceiver
	// Time is the observation epoch in GPST.
	Time RTKLIBEpoch
	// Codes and LLI hold signal codes and loss-of-lock indicators by carrier.
	Codes, LLI [3]uint8
	// FrequencyHz, CarrierPhaseCycles and PseudorangeM use the same carrier order.
	FrequencyHz, CarrierPhaseCycles, PseudorangeM [3]float64
	// SatellitePositionM is ECEF in metres.
	SatellitePositionM [3]float64
	// SatelliteClockS and EphemerisVarianceM2 specify clock bias and orbit variance.
	SatelliteClockS, EphemerisVarianceM2 float64
	// SatelliteHealth is -1 for a missing ephemeris.
	SatelliteHealth int32
}

// NewRelposObservation initializes an observation without an ephemeris.
func NewRelposObservation(system GNSSSystem, prn uint16, receiver RelposReceiver, time RTKLIBEpoch) RelposObservation {
	return RelposObservation{System: system, PRN: prn, Receiver: receiver, Time: time, SatelliteHealth: -1}
}

// RelposRoverFix supplies the rover single-point solution.
type RelposRoverFix struct {
	// Solved reports whether the single-point solve succeeded.
	Solved bool
	// Time and ECEFM give the GPST epoch and position in metres.
	Time  RTKLIBEpoch
	ECEFM [3]float64
	// Status, Satellites and Ratio describe the rover solution.
	Status     RelposStatus
	Satellites uint8
	Ratio      float32
	// AzimuthElevationRad holds one angle pair per rover observation.
	AzimuthElevationRad []AzimuthElevationRad
}

// NewRelposRoverFix initializes a single-point fix or an unsolved epoch.
// Supply one azimuth and elevation per rover observation before updating.
func NewRelposRoverFix(solved bool, time RTKLIBEpoch, ecefM [3]float64) RelposRoverFix {
	status := RelposStatusNone
	if solved {
		status = RelposStatusSingle
	}
	return RelposRoverFix{Solved: solved, Time: time, ECEFM: ecefM, Status: status}
}

// RelposEpoch lists rover observations followed by base observations,
// each group in increasing satellite number order.
type RelposEpoch struct {
	// Observations contains the measurements and transmission states.
	Observations []RelposObservation
	// RoverFix supplies the single-point seed for the epoch.
	RoverFix RelposRoverFix
}

// NewRelposEpoch pairs the measurements with their rover fix. The epoch
// shares the observation and angle slices with the caller.
func NewRelposEpoch(observations []RelposObservation, roverFix RelposRoverFix) RelposEpoch {
	return RelposEpoch{Observations: observations, RoverFix: roverFix}
}

// RelposSolution holds a detached solution with ECEF positions in metres,
// the fixed XYZ state and its column-major covariance in square metres.
type RelposSolution struct {
	// Status classifies the position solution.
	Status RelposStatus
	// Satellites is the number of contributing satellites.
	Satellites uint8
	// Ratio is the ambiguity validation ratio.
	Ratio float32
	// FixCount counts consecutive fixed solutions.
	FixCount int32
	// RelativeEpochs is the number of relative positioning epochs.
	RelativeEpochs uint64
	// PositionECEFM and BaseECEFM give the rover and base positions.
	PositionECEFM, BaseECEFM [3]float64
	// FixedState gives the fixed rover position.
	FixedState [3]float64
	// FixedCovariance gives the covariance of FixedState.
	FixedCovariance [9]float64
}

// RTKLIBRelpos carries a relative positioning filter across epochs. Updates
// have exclusive access. Close the filter after the last epoch.
type RTKLIBRelpos struct {
	_      noCopy
	handle *native.RTKLIBRelpos
}

// NewRTKLIBRelpos creates a filter for the configured baseline.
func NewRTKLIBRelpos(v RelposOptions) (*RTKLIBRelpos, error) {
	if err := checkModes(anyUse, v); err != nil {
		return nil, err
	}
	h, err := native.NewRTKLIBRelpos(relposOptionsToNative(v))
	if err != nil {
		return nil, publicError(err)
	}
	return &RTKLIBRelpos{handle: h}, nil
}

func relposOptionsToNative(v RelposOptions) native.RelposOptions {
	v = relposOptionsDefaults.complete(v)
	return native.RelposOptions{
		Mode: v.Mode, Dynamics: v.Dynamics, Frequencies: v.Frequencies, Systems: v.Systems,
		ElevationMaskRad: v.ElevationMaskRad, AmbiguityMode: RelposAmbiguityMode(relposAmbiguityModeNumbers.native(uint32(v.AmbiguityMode))), GLONASSAmbiguityMode: RelposGLONASSAmbiguityMode(relposAmbiguityModeNumbers.native(uint32(v.GLONASSAmbiguityMode))),
		BeiDouAmbiguities: v.BeiDouAmbiguities, AmbiguityFilter: v.AmbiguityFilter,
		MaxOutage: v.MaxOutage, MinLock: v.MinLock, MinFix: v.MinFix,
		MinFixSatellites: v.MinFixSatellites, MinHoldSatellites: v.MinHoldSatellites, MinDropSatellites: v.MinDropSatellites,
		CodePhaseRatio: v.CodePhaseRatio, PhaseErrorM: v.PhaseErrorM,
		PhaseErrorElevationM: v.PhaseErrorElevationM, PhaseErrorBaselineM: v.PhaseErrorBaselineM,
		SatelliteClockStability: v.SatelliteClockStability, InitialBiasStdCycles: v.InitialBiasStdCycles, BiasProcessNoise: v.BiasProcessNoise,
		RatioThreshold: v.RatioThreshold, MaxPositionVarianceM2: v.MaxPositionVarianceM2,
		MinRatioThreshold: v.MinRatioThreshold, MaxRatioThreshold: v.MaxRatioThreshold,
		AmbiguityElevationMaskRad: v.AmbiguityElevationMaskRad, HoldElevationMaskRad: v.HoldElevationMaskRad,
		SlipThresholdM: v.SlipThresholdM, HoldVarianceCycles2: v.HoldVarianceCycles2, MaxAgeS: v.MaxAgeS,
		MaxInnovationM: v.MaxInnovationM, Iterations: v.Iterations, BaseECEFM: v.BaseECEFM,
		SolidEarthTide: v.SolidEarthTide, AntennaOffsetENUM: v.AntennaOffsetENUM, AntennaDeltaENUM: v.AntennaDeltaENUM,
	}
}

// Close releases the filter. Repeated calls are safe.
func (f *RTKLIBRelpos) Close() error {
	if f == nil {
		return nil
	}
	return publicError(f.handle.Close())
}

// Update applies one epoch and reports whether the rover fix succeeded.
// Inspect Solution for the relative status. An error leaves the filter unchanged.
func (f *RTKLIBRelpos) Update(epoch RelposEpoch) (bool, error) {
	if f == nil || f.handle == nil {
		return false, ErrClosed
	}
	obs := orbitMap(epoch.Observations, func(o RelposObservation) native.RelposObservation {
		return native.RelposObservation{
			System: uint32(o.System), PRN: o.PRN, Receiver: uint32(o.Receiver), Time: native.RTKLIBEpoch(o.Time),
			Codes: o.Codes, LLI: o.LLI, FrequencyHz: o.FrequencyHz, CarrierPhaseCycles: o.CarrierPhaseCycles,
			PseudorangeM: o.PseudorangeM, SatellitePositionM: o.SatellitePositionM, SatelliteClockS: o.SatelliteClockS,
			EphemerisVarianceM2: o.EphemerisVarianceM2, SatelliteHealth: o.SatelliteHealth,
		}
	})
	fix := epoch.RoverFix
	ok, err := f.handle.Update(obs, native.RelposRoverFix{
		Solved: fix.Solved, Time: native.RTKLIBEpoch(fix.Time), ECEFM: fix.ECEFM,
		Status: native.RelposStatus(fix.Status), Satellites: fix.Satellites, Ratio: fix.Ratio,
		Angles: orbitMap(fix.AzimuthElevationRad, func(v AzimuthElevationRad) native.AzimuthElevationRad { return native.AzimuthElevationRad(v) })})
	return ok, publicError(err)
}

// Solution returns the current positions, status, ambiguity statistics and fixed estimates.
func (f *RTKLIBRelpos) Solution() (RelposSolution, error) {
	if f == nil || f.handle == nil {
		return RelposSolution{}, ErrClosed
	}
	v, err := f.handle.Solution()
	return RelposSolution{
		Status: RelposStatus(v.Status), Satellites: v.Satellites, Ratio: v.Ratio,
		FixCount: v.FixCount, RelativeEpochs: v.RelativeEpochs,
		PositionECEFM: v.PositionECEFM, BaseECEFM: v.BaseECEFM,
		FixedState: v.FixedState, FixedCovariance: v.FixedCovariance,
	}, publicError(err)
}

// State copies the float XYZ position in metres and carrier biases in cycles.
// A bias is at 3 + RTKLIBMaxSat*frequency + sat - 1.
func (f *RTKLIBRelpos) State() ([]float64, error) {
	if f == nil || f.handle == nil {
		return nil, ErrClosed
	}
	v, err := f.handle.Values(false)
	return v, publicError(err)
}

// Covariance copies the column-major float covariance, square in the state length.
func (f *RTKLIBRelpos) Covariance() ([]float64, error) {
	if f == nil || f.handle == nil {
		return nil, ErrClosed
	}
	v, err := f.handle.Values(true)
	return v, publicError(err)
}

// ValidSatellite reports phase validity for a one-based satellite number
// and zero-based carrier index.
func (f *RTKLIBRelpos) ValidSatellite(sat, frequency uint64) (bool, error) {
	if f == nil || f.handle == nil {
		return false, ErrClosed
	}
	v, err := f.handle.ValidSatellite(sat, frequency)
	return v, publicError(err)
}
