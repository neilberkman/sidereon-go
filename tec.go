package sidereon

import (
	"encoding/json"
	"math"

	"sidereon.dev/go/v4/internal/native"
)

const (
	// TECDefaultIonosphericShellHeightM is the default single-layer shell
	// height above the spherical Earth, in metres.
	TECDefaultIonosphericShellHeightM = native.TecDefaultIonosphericShellHeightM
	// TECElectronsPerTECUM2 is the electron count per square metre of one TECU.
	TECElectronsPerTECUM2 = native.TecElectronsPerTECUM2
	// TECGroupDelayCoefficient converts slant TEC in TECU to a group delay in
	// metres when multiplied by 1/f1^2 - 1/f2^2 with frequencies in hertz.
	TECGroupDelayCoefficient = native.TecGroupDelayCoefficient
)

// TECConfig is the thin-shell geometry of the TEC model. Set fields by name;
// DefaultTECConfig returns the engine default.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type TECConfig struct {
	_ struct{}

	// ShellHeightM is the shell height above the spherical Earth, in metres.
	ShellHeightM float64
	// EarthRadiusM is the spherical Earth radius of the mapping function, in metres.
	EarthRadiusM float64
}

func (c TECConfig) native() native.TecConfig {
	return native.TecConfig{ShellHeightM: c.ShellHeightM, EarthRadiusM: c.EarthRadiusM}
}

// DefaultTECConfig returns the engine's default shell height and Earth radius.
func DefaultTECConfig() (TECConfig, error) {
	v, err := native.TecConfigDefault()
	return TECConfig{ShellHeightM: v.ShellHeightM, EarthRadiusM: v.EarthRadiusM}, publicError(err)
}

// Validate reports a TECError when the shell height or the Earth radius is
// not positive and finite.
func (c TECConfig) Validate() error { return publicError(native.TecConfigValidate(c.native())) }

// TECObservation is one dual-frequency observation with the satellite's
// topocentric direction. Set fields by name.
type TECObservation struct {
	_ struct{}

	// Observation is the raw dual-frequency observation.
	Observation PPPDualFrequencyObservation
	// ElevationRad is the satellite elevation in [0, pi/2], in radians.
	ElevationRad float64
	// AzimuthRad is the satellite azimuth clockwise from north, in radians.
	AzimuthRad float64
}

func (o TECObservation) native() native.TecObservation {
	return native.TecObservation{Observation: nativePPPDualFrequencyObservation(o.Observation), ElevationRad: o.ElevationRad, AzimuthRad: o.AzimuthRad}
}

// Equal compares two observations with the engine's value equality, under
// which a NaN field never equals itself.
func (o TECObservation) Equal(other TECObservation) (bool, error) {
	equal, err := native.TecObservationEqual(o.native(), other.native())
	return equal, publicError(err)
}

// TECEpoch is one epoch of TEC observations at a receiver. Set fields by name.
type TECEpoch struct {
	_ struct{}

	// TimeS is the comparable epoch coordinate, in seconds.
	TimeS float64
	// ReceiverLatitudeRad is the receiver geodetic latitude in [-pi/2, pi/2], in radians.
	ReceiverLatitudeRad float64
	// ReceiverLongitudeRad is the receiver geodetic longitude, in radians.
	ReceiverLongitudeRad float64
	// Observations are the satellites observed at this epoch.
	Observations []TECObservation
}

func (e TECEpoch) native() native.TecEpoch {
	out := native.TecEpoch{TimeS: e.TimeS, ReceiverLatitudeRad: e.ReceiverLatitudeRad, ReceiverLongitudeRad: e.ReceiverLongitudeRad}
	if len(e.Observations) != 0 {
		out.Observations = make([]native.TecObservation, len(e.Observations))
		for i, row := range e.Observations {
			out.Observations[i] = row.native()
		}
	}
	return out
}

// Equal compares two epochs and every nested observation with the engine's
// value equality.
func (e TECEpoch) Equal(other TECEpoch) (bool, error) {
	equal, err := native.TecEpochEqual(e.native(), other.native())
	return equal, publicError(err)
}

// IonosphericPiercePoint is where a receiver-to-satellite ray crosses the
// thin shell.
type IonosphericPiercePoint struct {
	// LatitudeRad is the pierce-point latitude, in radians.
	LatitudeRad float64
	// LongitudeRad is the pierce-point longitude in [-pi, pi), in radians.
	LongitudeRad float64
	// LatitudeDeg is the pierce-point latitude, in degrees.
	LatitudeDeg float64
	// LongitudeDeg is the pierce-point longitude in [-180, 180), in degrees.
	LongitudeDeg float64
	// EarthCentralAngleRad is the Earth-central angle from the receiver to
	// the pierce point, in radians.
	EarthCentralAngleRad float64
	// ShellHeightM is the shell height, in metres.
	ShellHeightM float64
}

func publicPiercePoint(p native.TecPiercePoint) IonosphericPiercePoint {
	return IonosphericPiercePoint{LatitudeRad: p.LatitudeRad, LongitudeRad: p.LongitudeRad, LatitudeDeg: p.LatitudeDeg,
		LongitudeDeg: p.LongitudeDeg, EarthCentralAngleRad: p.EarthCentralAngleRad, ShellHeightM: p.ShellHeightM}
}

// TECCodeGeometryFreeM returns the code geometry-free combination P1 - P2, in metres.
func TECCodeGeometryFreeM(observation PPPDualFrequencyObservation) (float64, error) {
	v, err := native.TecCodeGeometryFreeM(nativePPPDualFrequencyObservation(observation))
	return v, publicError(err)
}

// TECPhaseGeometryFreeM returns the carrier-phase geometry-free combination
// L1 - L2, in metres.
func TECPhaseGeometryFreeM(observation PPPDualFrequencyObservation) (float64, error) {
	v, err := native.TecPhaseGeometryFreeM(nativePPPDualFrequencyObservation(observation))
	return v, publicError(err)
}

// SlantTECFromCodeGeometryFreeM converts a code geometry-free delay in metres
// to slant TEC in TECU for carrier frequencies in hertz.
func SlantTECFromCodeGeometryFreeM(codeGeometryFreeM, f1Hz, f2Hz float64) (float64, error) {
	v, err := native.TecSlantFromCodeGeometryFreeM(codeGeometryFreeM, f1Hz, f2Hz)
	return v, publicError(err)
}

// SlantTECFromPhaseGeometryFreeM converts a phase geometry-free delay in
// metres to slant TEC in TECU. The result keeps the carrier ambiguity bias.
func SlantTECFromPhaseGeometryFreeM(phaseGeometryFreeM, f1Hz, f2Hz float64) (float64, error) {
	v, err := native.TecSlantFromPhaseGeometryFreeM(phaseGeometryFreeM, f1Hz, f2Hz)
	return v, publicError(err)
}

// ThinShellMappingFunction returns the obliquity factor that maps vertical
// TEC to slant TEC at an elevation in radians.
func ThinShellMappingFunction(elevationRad float64, config TECConfig) (float64, error) {
	config = tecConfigDefaults.complete(config)
	v, err := native.TecThinShellMappingFunction(elevationRad, config.native())
	return v, publicError(err)
}

// VerticalTECFromSlantTEC divides slant TEC in TECU by the thin-shell mapping
// function at an elevation in radians.
func VerticalTECFromSlantTEC(slantTECU, elevationRad float64, config TECConfig) (float64, error) {
	config = tecConfigDefaults.complete(config)
	v, err := native.TecVerticalFromSlant(slantTECU, elevationRad, config.native())
	return v, publicError(err)
}

// TECIonosphericPiercePoint returns the pierce point for a receiver position
// and a satellite direction, all in radians. Azimuth is clockwise from north.
func TECIonosphericPiercePoint(receiverLatitudeRad, receiverLongitudeRad, elevationRad, azimuthRad float64, config TECConfig) (IonosphericPiercePoint, error) {
	config = tecConfigDefaults.complete(config)
	v, err := native.TecIonosphericPiercePoint(receiverLatitudeRad, receiverLongitudeRad, elevationRad, azimuthRad, config.native())
	return publicPiercePoint(v), publicError(err)
}

// TECSlantValues is a detached copy of a single-observation slant estimate.
type TECSlantValues struct {
	// SatelliteID and AmbiguityID repeat the observation's identifiers.
	SatelliteID, AmbiguityID string
	// GeometryFreeM is the geometry-free combination the estimate used, in
	// metres: P1 - P2 for a code estimate and L1 - L2 for a phase estimate.
	GeometryFreeM float64
	// SlantTECU is the slant TEC, in TECU. A phase estimate keeps the carrier
	// ambiguity bias.
	SlantTECU float64
}

// TECCodeSlantEstimate owns a code-derived slant TEC estimate.
type TECCodeSlantEstimate struct {
	_      noCopy
	handle *native.TecCodeSlantEstimate
}

func (e *TECCodeSlantEstimate) native() *native.TecCodeSlantEstimate {
	if e == nil {
		return nil
	}
	return e.handle
}

// EstimateCodeSlantTEC estimates absolute slant TEC from the code
// pseudoranges of one observation. Close the result when done.
func EstimateCodeSlantTEC(observation PPPDualFrequencyObservation) (*TECCodeSlantEstimate, error) {
	h, err := native.EstimateTecCodeSlant(nativePPPDualFrequencyObservation(observation))
	if err != nil {
		return nil, publicError(err)
	}
	return &TECCodeSlantEstimate{handle: h}, nil
}

// Close releases the estimate. It is safe to call more than once.
func (e *TECCodeSlantEstimate) Close() error { return publicError(e.native().Close()) }

// Values returns the identifiers, P1 - P2 in metres and the slant TEC in TECU.
func (e *TECCodeSlantEstimate) Values() (TECSlantValues, error) {
	h := e.native()
	info, err := h.Info()
	if err != nil {
		return TECSlantValues{}, publicError(err)
	}
	satellite, err := h.SatelliteID()
	if err != nil {
		return TECSlantValues{}, publicError(err)
	}
	ambiguity, err := h.AmbiguityID()
	if err != nil {
		return TECSlantValues{}, publicError(err)
	}
	return TECSlantValues{SatelliteID: satellite, AmbiguityID: ambiguity, GeometryFreeM: info.GeometryFreeM, SlantTECU: info.SlantTECU}, nil
}

// Equal compares two estimates with the engine's value equality.
func (e *TECCodeSlantEstimate) Equal(other *TECCodeSlantEstimate) (bool, error) {
	equal, err := e.native().Equal(other.native())
	return equal, publicError(err)
}

// TECPhaseSlantEstimate owns a phase-derived slant TEC estimate, which keeps
// the carrier ambiguity bias.
type TECPhaseSlantEstimate struct {
	_      noCopy
	handle *native.TecPhaseSlantEstimate
}

func (e *TECPhaseSlantEstimate) native() *native.TecPhaseSlantEstimate {
	if e == nil {
		return nil
	}
	return e.handle
}

// EstimatePhaseSlantTEC estimates biased slant TEC from the carrier phases of
// one observation. Close the result when done.
func EstimatePhaseSlantTEC(observation PPPDualFrequencyObservation) (*TECPhaseSlantEstimate, error) {
	h, err := native.EstimateTecPhaseSlant(nativePPPDualFrequencyObservation(observation))
	if err != nil {
		return nil, publicError(err)
	}
	return &TECPhaseSlantEstimate{handle: h}, nil
}

// Close releases the estimate. It is safe to call more than once.
func (e *TECPhaseSlantEstimate) Close() error { return publicError(e.native().Close()) }

// Values returns the identifiers, L1 - L2 in metres and the biased slant TEC
// in TECU.
func (e *TECPhaseSlantEstimate) Values() (TECSlantValues, error) {
	h := e.native()
	info, err := h.Info()
	if err != nil {
		return TECSlantValues{}, publicError(err)
	}
	satellite, err := h.SatelliteID()
	if err != nil {
		return TECSlantValues{}, publicError(err)
	}
	ambiguity, err := h.AmbiguityID()
	if err != nil {
		return TECSlantValues{}, publicError(err)
	}
	return TECSlantValues{SatelliteID: satellite, AmbiguityID: ambiguity, GeometryFreeM: info.GeometryFreeM, SlantTECU: info.SlantTECU}, nil
}

// Equal compares two estimates with the engine's value equality.
func (e *TECPhaseSlantEstimate) Equal(other *TECPhaseSlantEstimate) (bool, error) {
	equal, err := e.native().Equal(other.native())
	return equal, publicError(err)
}

// TECLevelingSample is one code and phase slant TEC pair of a continuous arc.
// Set fields by name.
type TECLevelingSample struct {
	_ struct{}

	// CodeSlantTECU is the code-derived slant TEC, in TECU.
	CodeSlantTECU float64
	// PhaseSlantTECU is the biased phase-derived slant TEC, in TECU.
	PhaseSlantTECU float64
	// ElevationRad is the satellite elevation in [0, pi/2], in radians.
	ElevationRad float64
}

// TECLeveledSample is one leveled sample of an arc.
type TECLeveledSample struct {
	// CodeSlantTECU is the code-derived slant TEC input, in TECU.
	CodeSlantTECU float64
	// PhaseSlantTECU is the phase-derived slant TEC input, in TECU.
	PhaseSlantTECU float64
	// LeveledSlantTECU is the phase-derived slant TEC less the arc bias, in TECU.
	LeveledSlantTECU float64
	// MappingFunction is the thin-shell mapping function at the sample elevation.
	MappingFunction float64
	// VerticalTECU is the leveled slant TEC over the mapping function, in TECU.
	VerticalTECU float64
}

// TECLevelingResult owns one leveled arc.
type TECLevelingResult struct {
	_      noCopy
	handle *native.TecLevelingResult
}

func (r *TECLevelingResult) native() *native.TecLevelingResult {
	if r == nil {
		return nil
	}
	return r.handle
}

// LevelSlantTECArc levels a continuous arc. The phase bias is the arc mean of
// phase minus code slant TEC; each leveled sample is the phase slant TEC less
// that bias. Close the result when done.
//
// The engine sums the differences before dividing, so an arc of finite inputs
// near the limit of the double range can produce an infinite or NaN bias or
// leveled value. Such a result is refused with TECErrorNonFiniteTEC, including
// where the exact mean would still be representable.
func LevelSlantTECArc(samples []TECLevelingSample, config TECConfig) (*TECLevelingResult, error) {
	config = tecConfigDefaults.complete(config)
	rows := make([]native.TecLevelingSample, len(samples))
	for i, s := range samples {
		rows[i] = native.TecLevelingSample{CodeSlantTECU: s.CodeSlantTECU, PhaseSlantTECU: s.PhaseSlantTECU, ElevationRad: s.ElevationRad}
	}
	h, err := native.LevelTecSlantArc(rows, config.native())
	if err != nil {
		return nil, publicError(err)
	}
	if err := tecLevelingFinite(h); err != nil {
		_ = h.Close()
		return nil, err
	}
	return &TECLevelingResult{handle: h}, nil
}

func tecFinite(values ...float64) bool {
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return false
		}
	}
	return true
}

// tecNonFiniteResult is the refusal of a native success that carries a
// non-finite TEC value. It has the status, kind and text of the engine's own
// non-finite TEC refusal, names the native entry as the engine does, and has
// no engine record.
func tecNonFiniteResult(operation string) error {
	message, err := native.TecErrorText(uint32(TECErrorNonFiniteTEC))
	if err != nil {
		return publicError(err)
	}
	return &StatusError{Code: StatusInvalidArgument, Text: "invalid argument", Detail: operation + ": " + message,
		tec: &TECError{Kind: TECErrorNonFiniteTEC, Operation: operation, Message: message}}
}

func tecLevelingFinite(h *native.TecLevelingResult) error {
	bias, _, err := h.Info()
	if err != nil {
		return publicError(err)
	}
	rows, err := h.Samples()
	if err != nil {
		return publicError(err)
	}
	finite := tecFinite(bias)
	for _, row := range rows {
		finite = finite && tecFinite(row.LeveledSlantTECU, row.MappingFunction, row.VerticalTECU)
	}
	if !finite {
		return tecNonFiniteResult("sidereon_tec_level_slant_arc")
	}
	return nil
}

func tecEstimateFinite(h *native.TecEstimate) error {
	arcs, err := h.ArcCount()
	if err != nil {
		return publicError(err)
	}
	for arc := 0; arc < arcs; arc++ {
		bias, count, err := h.ArcInfo(arc)
		if err != nil {
			return publicError(err)
		}
		finite := tecFinite(bias)
		for i := 0; finite && i < count; i++ {
			row, err := h.Sample(arc, i)
			if err != nil {
				return publicError(err)
			}
			finite = tecFinite(row.CodeSlantTECU, row.PhaseSlantTECU, row.LeveledSlantTECU, row.MappingFunction, row.VerticalTECU)
		}
		if !finite {
			return tecNonFiniteResult("sidereon_tec_estimate")
		}
	}
	return nil
}

// Close releases the result. It is safe to call more than once.
func (r *TECLevelingResult) Close() error { return publicError(r.native().Close()) }

// PhaseBiasTECU returns the arc's phase ambiguity bias, in TECU.
func (r *TECLevelingResult) PhaseBiasTECU() (float64, error) {
	bias, _, err := r.native().Info()
	return bias, publicError(err)
}

// Len returns the number of leveled samples.
func (r *TECLevelingResult) Len() (int, error) {
	_, count, err := r.native().Info()
	return count, publicError(err)
}

// Samples returns a detached copy of the leveled samples in input order.
func (r *TECLevelingResult) Samples() ([]TECLeveledSample, error) {
	rows, err := r.native().Samples()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]TECLeveledSample, len(rows))
	for i, row := range rows {
		out[i] = TECLeveledSample{CodeSlantTECU: row.CodeSlantTECU, PhaseSlantTECU: row.PhaseSlantTECU, LeveledSlantTECU: row.LeveledSlantTECU, MappingFunction: row.MappingFunction, VerticalTECU: row.VerticalTECU}
	}
	return out, nil
}

// Equal compares two leveling results with the engine's value equality.
func (r *TECLevelingResult) Equal(other *TECLevelingResult) (bool, error) {
	equal, err := r.native().Equal(other.native())
	return equal, publicError(err)
}

// TECEstimateSample is one sample of an estimated satellite arc.
type TECEstimateSample struct {
	// TimeS is the epoch coordinate, in seconds.
	TimeS float64
	// ElevationRad and AzimuthRad are the satellite direction, in radians.
	ElevationRad, AzimuthRad float64
	// CodeGeometryFreeM is P1 - P2, in metres.
	CodeGeometryFreeM float64
	// PhaseGeometryFreeM is L1 - L2, in metres.
	PhaseGeometryFreeM float64
	// CodeSlantTECU is the code-derived slant TEC, in TECU.
	CodeSlantTECU float64
	// PhaseSlantTECU is the biased phase-derived slant TEC, in TECU.
	PhaseSlantTECU float64
	// LeveledSlantTECU is the leveled slant TEC, in TECU.
	LeveledSlantTECU float64
	// MappingFunction is the thin-shell mapping function at the sample elevation.
	MappingFunction float64
	// VerticalTECU is the vertical TEC, in TECU.
	VerticalTECU float64
	// PiercePoint is the ionospheric pierce point of the sample.
	PiercePoint IonosphericPiercePoint
}

// TECSatelliteArc is a detached copy of one continuous arc of a TEC estimate.
type TECSatelliteArc struct {
	// SatelliteID and AmbiguityID identify the arc.
	SatelliteID, AmbiguityID string
	// PhaseBiasTECU is the arc's phase ambiguity bias, in TECU.
	PhaseBiasTECU float64
	// Samples are the arc's samples in epoch order.
	Samples []TECEstimateSample
}

// TECEstimate owns the arcs estimated from an epoch stream.
type TECEstimate struct {
	_      noCopy
	handle *native.TecEstimate
}

func (e *TECEstimate) native() *native.TecEstimate {
	if e == nil {
		return nil
	}
	return e.handle
}

// EstimateTEC estimates leveled slant and vertical TEC over time-ordered
// epochs. Observations group into arcs by satellite and ambiguity identifier,
// ordered by that pair; every arc needs at least two samples. Close the
// result when done.
//
// Arcs are leveled as LevelSlantTECArc levels them, with the same limit: an
// estimate holding an infinite or NaN bias, slant or vertical TEC is refused
// with TECErrorNonFiniteTEC.
func EstimateTEC(epochs []TECEpoch, config TECConfig) (*TECEstimate, error) {
	config = tecConfigDefaults.complete(config)
	rows := make([]native.TecEpoch, len(epochs))
	for i, epoch := range epochs {
		rows[i] = epoch.native()
	}
	h, err := native.EstimateTec(rows, config.native())
	if err != nil {
		return nil, publicError(err)
	}
	if err := tecEstimateFinite(h); err != nil {
		_ = h.Close()
		return nil, err
	}
	return &TECEstimate{handle: h}, nil
}

// Close releases the estimate. It is safe to call more than once.
func (e *TECEstimate) Close() error { return publicError(e.native().Close()) }

// ArcCount returns the number of continuous arcs.
func (e *TECEstimate) ArcCount() (int, error) {
	count, err := e.native().ArcCount()
	return count, publicError(err)
}

// Arc returns a detached copy of the arc at a zero-based index.
func (e *TECEstimate) Arc(index int) (TECSatelliteArc, error) {
	h := e.native()
	bias, count, err := h.ArcInfo(index)
	if err != nil {
		return TECSatelliteArc{}, publicError(err)
	}
	satellite, err := h.ArcSatelliteID(index)
	if err != nil {
		return TECSatelliteArc{}, publicError(err)
	}
	ambiguity, err := h.ArcAmbiguityID(index)
	if err != nil {
		return TECSatelliteArc{}, publicError(err)
	}
	arc := TECSatelliteArc{SatelliteID: satellite, AmbiguityID: ambiguity, PhaseBiasTECU: bias, Samples: make([]TECEstimateSample, count)}
	for i := range arc.Samples {
		row, err := h.Sample(index, i)
		if err != nil {
			return TECSatelliteArc{}, publicError(err)
		}
		arc.Samples[i] = TECEstimateSample{TimeS: row.TimeS, ElevationRad: row.ElevationRad, AzimuthRad: row.AzimuthRad,
			CodeGeometryFreeM: row.CodeGeometryFreeM, PhaseGeometryFreeM: row.PhaseGeometryFreeM,
			CodeSlantTECU: row.CodeSlantTECU, PhaseSlantTECU: row.PhaseSlantTECU, LeveledSlantTECU: row.LeveledSlantTECU,
			MappingFunction: row.MappingFunction, VerticalTECU: row.VerticalTECU, PiercePoint: publicPiercePoint(row.PiercePoint)}
	}
	return arc, nil
}

// Arcs returns a detached copy of every arc.
func (e *TECEstimate) Arcs() ([]TECSatelliteArc, error) {
	count, err := e.ArcCount()
	if err != nil {
		return nil, err
	}
	arcs := make([]TECSatelliteArc, count)
	for i := range arcs {
		if arcs[i], err = e.Arc(i); err != nil {
			return nil, err
		}
	}
	return arcs, nil
}

// Equal compares two estimates with the engine's value equality.
func (e *TECEstimate) Equal(other *TECEstimate) (bool, error) {
	equal, err := e.native().Equal(other.native())
	return equal, publicError(err)
}

// TECErrorKind identifies why the engine refused a TEC operation.
type TECErrorKind uint32

const (
	// TECErrorNonFiniteObservation means an observation scalar was not finite.
	TECErrorNonFiniteObservation TECErrorKind = iota
	// TECErrorInvalidShellHeight means the shell height was not positive and
	// finite, or the shell geometry was degenerate.
	TECErrorInvalidShellHeight
	// TECErrorInvalidEarthRadius means the Earth radius was not positive and finite.
	TECErrorInvalidEarthRadius
	// TECErrorInvalidFrequency means a carrier frequency was not positive and finite.
	TECErrorInvalidFrequency
	// TECErrorEqualFrequencies means the two carrier frequencies were not distinct.
	TECErrorEqualFrequencies
	// TECErrorInvalidReceiverLatitude means the receiver latitude was not
	// finite or lay outside [-pi/2, pi/2].
	TECErrorInvalidReceiverLatitude
	// TECErrorInvalidReceiverLongitude means the receiver longitude was not finite.
	TECErrorInvalidReceiverLongitude
	// TECErrorInvalidElevation means an elevation was not finite or lay
	// outside [0, pi/2].
	TECErrorInvalidElevation
	// TECErrorInvalidAzimuth means an azimuth was not finite.
	TECErrorInvalidAzimuth
	// TECErrorNonFiniteTEC means a TEC value was not finite.
	TECErrorNonFiniteTEC
	// TECErrorEmptyArc means a leveling arc had no samples.
	TECErrorEmptyArc
	// TECErrorNoEpochs means the epoch stream was empty.
	TECErrorNoEpochs
	// TECErrorNoObservations means the epoch stream held no observations.
	TECErrorNoObservations
	// TECErrorNonFiniteEpochTime means an epoch time was not finite.
	TECErrorNonFiniteEpochTime
	// TECErrorEpochsNotOrdered means the epochs were not in time order.
	TECErrorEpochsNotOrdered
	// TECErrorInsufficientArcSamples means an arc had fewer than two samples.
	TECErrorInsufficientArcSamples
	// TECErrorUnknown stands for a refusal kind this module does not name.
	TECErrorUnknown TECErrorKind = 999
)

var tecErrorKindNames = [...]string{
	TECErrorNonFiniteObservation:     "non_finite_observation",
	TECErrorInvalidShellHeight:       "invalid_shell_height",
	TECErrorInvalidEarthRadius:       "invalid_earth_radius",
	TECErrorInvalidFrequency:         "invalid_frequency",
	TECErrorEqualFrequencies:         "equal_frequencies",
	TECErrorInvalidReceiverLatitude:  "invalid_receiver_latitude",
	TECErrorInvalidReceiverLongitude: "invalid_receiver_longitude",
	TECErrorInvalidElevation:         "invalid_elevation",
	TECErrorInvalidAzimuth:           "invalid_azimuth",
	TECErrorNonFiniteTEC:             "non_finite_tec",
	TECErrorEmptyArc:                 "empty_arc",
	TECErrorNoEpochs:                 "no_epochs",
	TECErrorNoObservations:           "no_observations",
	TECErrorNonFiniteEpochTime:       "non_finite_epoch_time",
	TECErrorEpochsNotOrdered:         "epochs_not_ordered",
	TECErrorInsufficientArcSamples:   "insufficient_arc_samples",
}

// String returns the engine's stable name for the kind, or "unknown".
func (k TECErrorKind) String() string {
	if int(k) < len(tecErrorKindNames) {
		return tecErrorKindNames[k]
	}
	return "unknown"
}

// Text returns the engine's message for a named kind. TECErrorUnknown and
// any other value outside the named kinds are refused with an invalid
// argument error.
func (k TECErrorKind) Text() (string, error) {
	text, err := native.TecErrorText(uint32(k))
	return text, publicError(err)
}

// TECError is the typed refusal of a TEC operation. Functions in this family
// return a *StatusError that unwraps to it, so errors.As finds it.
// Engine is nil when LevelSlantTECArc or EstimateTEC refuses a non-finite
// result that the engine returned as a success.
type TECError struct {
	// Kind identifies the refusal.
	Kind TECErrorKind
	// Operation names the native operation that refused.
	Operation string
	// Message is the engine's text for the refusal.
	Message string
	// Engine is the complete engine error record.
	Engine *EngineError
}

// Error returns the engine's message, or a stable fallback when it is empty.
func (e *TECError) Error() string {
	if e == nil || e.Message == "" {
		return "sidereon: TEC operation failed"
	}
	return e.Message
}

func tecEngineError(engine *EngineError) *TECError {
	if engine == nil || engine.Family != EngineErrorFamilyTEC || engine.CaptureError != nil {
		return nil
	}
	out := &TECError{Kind: TECErrorUnknown, Operation: engine.Operation, Engine: engine}
	for kind, name := range tecErrorKindNames {
		if name == engine.Kind {
			out.Kind = TECErrorKind(kind)
			break
		}
	}
	var envelope struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(engine.Payload, &envelope) == nil {
		out.Message = envelope.Error.Message
	}
	return out
}
