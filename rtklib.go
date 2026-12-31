package sidereon

import "sidereon.dev/go/v4/internal/native"

// RTKLIBEpoch retains whole and fractional GPS-time seconds past J2000.
// Compare values with ==.
type RTKLIBEpoch struct {
	// WholeJ2000S is the whole-second part.
	WholeJ2000S int64
	// FractionS is the fractional part in [0, 1).
	FractionS float64
}

// NewRTKLIBEpoch constructs a normalized split GPS-time epoch.
func NewRTKLIBEpoch(wholeJ2000S int64, fractionS float64) (RTKLIBEpoch, error) {
	value, err := native.NewRTKLIBEpoch(wholeJ2000S, fractionS)
	return RTKLIBEpoch(value), publicError(err)
}

// RTKLIBEpochFromCivil constructs a split epoch from a GPS civil date and time.
func RTKLIBEpochFromCivil(year, month, day, hour, minute int32, seconds float64) (RTKLIBEpoch, error) {
	value, err := native.RTKLIBEpochFromCivil(year, month, day, hour, minute, seconds)
	return RTKLIBEpoch(value), publicError(err)
}

// Parts returns the whole and fractional seconds past J2000.
func (epoch RTKLIBEpoch) Parts() (int64, float64) { return epoch.WholeJ2000S, epoch.FractionS }

// CheckedAddSeconds adds seconds while preserving the split representation.
func (epoch RTKLIBEpoch) CheckedAddSeconds(seconds float64) (RTKLIBEpoch, error) {
	value, err := native.RTKLIBEpochCheckedAddSeconds(native.RTKLIBEpoch(epoch), seconds)
	return RTKLIBEpoch(value), publicError(err)
}

// SecondsSince returns the signed difference from the other epoch in seconds.
func (epoch RTKLIBEpoch) SecondsSince(other RTKLIBEpoch) (float64, error) {
	value, err := native.RTKLIBEpochSecondsSince(native.RTKLIBEpoch(epoch), native.RTKLIBEpoch(other))
	return value, publicError(err)
}

// PositionRTKLIB evaluates the GPS-time SP3 position and clock with RTKLIB interpolation.
func (product *SP3) PositionRTKLIB(satellite string, epoch RTKLIBEpoch) (SP3State, error) {
	state, err := native.SP3PositionRTKLIB(nativeSP3Handle(product), satellite, native.RTKLIBEpoch(epoch))
	return publicSP3State(state), publicError(err)
}

// TransmitStateRTKLIB returns the transmit epoch and SP3 state for a pseudorange in metres.
func (product *SP3) TransmitStateRTKLIB(satellite string, receiveEpoch RTKLIBEpoch, pseudorangeM float64) (RTKLIBEpoch, SP3State, error) {
	epoch, state, err := native.SP3TransmitStateRTKLIB(nativeSP3Handle(product), satellite, native.RTKLIBEpoch(receiveEpoch), pseudorangeM)
	return RTKLIBEpoch(epoch), publicSP3State(state), publicError(err)
}

// RTKLIBFaultExclusion selects when the RTKLIB SPP solver tests single-satellite exclusions.
type RTKLIBFaultExclusion uint32

const (
	// RTKLIBFaultExclusionOff disables exclusions.
	RTKLIBFaultExclusionOff RTKLIBFaultExclusion = iota
	// RTKLIBFaultExclusionOnFailure tests exclusions if the original solve fails.
	RTKLIBFaultExclusionOnFailure
	// RTKLIBFaultExclusionAlways tests exclusions even after a successful original solve.
	RTKLIBFaultExclusionAlways
)

// RTKLIBSPPOptions controls the RTKLIB single-frequency positioning solve.
type RTKLIBSPPOptions struct {
	// ElevationMaskRad is the minimum elevation in radians.
	ElevationMaskRad float64
	// HasElevationMaskRad reports that ElevationMaskRad is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero ElevationMaskRad.
	HasElevationMaskRad bool
	// FaultExclusion selects the exclusion policy.
	FaultExclusion RTKLIBFaultExclusion
}

// DefaultRTKLIBSPPOptions returns the core solver options.
func DefaultRTKLIBSPPOptions() RTKLIBSPPOptions {
	value := native.DefaultRTKLIBSPPOptions()
	return RTKLIBSPPOptions{HasElevationMaskRad: true, ElevationMaskRad: value.ElevationMaskRad, FaultExclusion: RTKLIBFaultExclusion(value.FaultExclusion)}
}

// PseudorangeCode identifies the measurement code used by a positioning solve.
type PseudorangeCode uint32

const (
	// PseudorangeCodeSingleFrequency selects the single-frequency broadcast code.
	PseudorangeCodeSingleFrequency PseudorangeCode = iota
	// PseudorangeCodeIonosphereFree identifies an ionosphere-free code combination.
	PseudorangeCodeIonosphereFree
)

// RTKLIBSPPInputs supplies single-frequency broadcast pseudoranges and the receiver position seed.
type RTKLIBSPPInputs struct {
	// Observations lists pseudoranges in measurement order.
	Observations []SPPObservation
	// InitialPositionM is the ECEF position seed in metres.
	InitialPositionM [3]float64
	// Ionosphere enables GPS Klobuchar correction.
	Ionosphere bool
	// Troposphere enables RTKLIB's standard-atmosphere troposphere correction.
	Troposphere bool
	// KlobucharAlpha contains the GPS ionosphere alpha coefficients.
	KlobucharAlpha [4]float64
	// KlobucharBeta contains the GPS ionosphere beta coefficients.
	KlobucharBeta [4]float64
	// PseudorangeCode specifies the measurement code. The solver requires single-frequency code.
	PseudorangeCode PseudorangeCode
}

// RTKLIBSPPSolution contains the detached estimate and last-iteration diagnostics.
type RTKLIBSPPSolution struct {
	// PositionM is the receiver position in ECEF metres.
	PositionM [3]float64
	// GPSClockS is the GPS receiver clock offset in seconds.
	GPSClockS float64
	// InterSystemClockS holds offsets for GLONASS, Galileo, BeiDou, NavIC and QZSS, in that order, in seconds.
	InterSystemClockS [5]float64
	// UsedSatellites lists the retained satellites in measurement order.
	UsedSatellites []string
	// ResidualsM holds unweighted pre-update residuals in metres in retained measurement order.
	ResidualsM []float64
	// VariancesM2 holds pre-update variances in square metres in retained measurement order.
	VariancesM2 []float64
	// ChiSquare is the pre-update sum of squared whitened residuals.
	ChiSquare float64
	// DOP is the single-clock dilution of precision at the last pre-update iterate.
	DOP DOP
	// Iterations is the number of least-squares updates.
	Iterations uint64
	// Excluded identifies the dropped satellite when HasExcluded is true.
	Excluded string
	// HasExcluded reports whether an exclusion was selected.
	HasExcluded bool
}

// SolveRTKLIB estimates a receiver state from single-frequency broadcast pseudoranges at the split GPS receive epoch.
// Pass nil options to use DefaultRTKLIBSPPOptions. The solve takes no SBAS grid: for the
// observations of an epoch over an SBAS-corrected source it takes the GPS set of the
// navigation product.
func SolveRTKLIB(source *BroadcastEphemeris, inputs RTKLIBSPPInputs, receiveEpoch RTKLIBEpoch, options *RTKLIBSPPOptions) (RTKLIBSPPSolution, error) {
	if err := checkModes(anyUse, inputs); err != nil {
		return RTKLIBSPPSolution{}, err
	}
	options = rtklibsppOptionsDefaults.completePointer(options)
	config := native.RTKLIBSPPInputs{
		Observations:     orbitMap(inputs.Observations, func(value SPPObservation) native.SPPObservation { return native.SPPObservation(value) }),
		InitialPositionM: inputs.InitialPositionM,
		Ionosphere:       inputs.Ionosphere, Troposphere: inputs.Troposphere,
		KlobucharAlpha: inputs.KlobucharAlpha, KlobucharBeta: inputs.KlobucharBeta,
		PseudorangeCode: uint32(inputs.PseudorangeCode),
	}
	raw := orbitOptional(options, func(value RTKLIBSPPOptions) native.RTKLIBSPPOptions {
		return native.RTKLIBSPPOptions{ElevationMaskRad: value.ElevationMaskRad, FaultExclusion: uint32(value.FaultExclusion)}
	})
	value, err := native.SolveRTKLIB(nativeBroadcastEphemerisHandle(source), config, native.RTKLIBEpoch(receiveEpoch), raw)
	return RTKLIBSPPSolution{
		PositionM: value.PositionM, GPSClockS: value.GPSClockS, InterSystemClockS: value.InterSystemClockS,
		UsedSatellites: value.UsedSatellites, ResidualsM: value.ResidualsM, VariancesM2: value.VariancesM2,
		ChiSquare: value.ChiSquare, DOP: DOP(value.DOP), Iterations: value.Iterations, Excluded: value.Excluded,
		HasExcluded: value.HasExcluded,
	}, publicError(err)
}

// AzimuthElevationRad contains azimuth clockwise from north and elevation above the horizon in radians.
type AzimuthElevationRad struct {
	// AzimuthRad is the azimuth in radians.
	AzimuthRad float64
	// ElevationRad is the elevation in radians.
	ElevationRad float64
}

// AzimuthElevationRTKLIB computes RTKLIB azimuth and elevation from receiver and satellite ECEF positions in metres.
// Undefined angles are returned as NaNs.
func AzimuthElevationRTKLIB(receiverM, satelliteM [3]float64) (AzimuthElevationRad, error) {
	value, err := native.AzimuthElevationRTKLIB(receiverM, satelliteM)
	return AzimuthElevationRad(value), publicError(err)
}

// TryAzimuthElevationRTKLIB computes RTKLIB azimuth and elevation in radians
// from ECEF positions in metres. Coincident or non-finite positions and
// undefined angles return an EngineError with family EngineErrorFamilyDOP.
func TryAzimuthElevationRTKLIB(receiverM, satelliteM [3]float64) (AzimuthElevationRad, error) {
	value, err := native.TryAzimuthElevationRTKLIB(receiverM, satelliteM)
	return AzimuthElevationRad(value), publicError(err)
}

// DOPRTKLIB computes single-clock DOP from RTKLIB azimuth and elevation pairs in measurement order.
// Every DOP is zero when fewer than four satellites pass the elevation mask, when the normal
// matrix is singular, when a DOP is beyond the range of float64, and for a NaN mask.
func DOPRTKLIB(angles []AzimuthElevationRad, elevationMaskRad float64) (DOP, error) {
	value, err := native.DOPRTKLIB(orbitMap(angles, func(angle AzimuthElevationRad) native.AzimuthElevationRad {
		return native.AzimuthElevationRad(angle)
	}), elevationMaskRad)
	return DOP(value), publicError(err)
}
