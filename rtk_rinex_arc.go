package sidereon

import "sidereon.dev/go/v4/internal/native"

// RTKRINEXReceiver identifies the receiver file containing an unresolved measurement.
type RTKRINEXReceiver uint32

const (
	// RTKRINEXReceiverBase identifies the base receiver's observation file.
	RTKRINEXReceiverBase RTKRINEXReceiver = 0
	// RTKRINEXReceiverRover identifies the rover receiver's observation file.
	RTKRINEXReceiverRover RTKRINEXReceiver = 1
)

// RTKRINEXUnresolvedCarrier identifies a phase measurement omitted because its frequency was unavailable.
type RTKRINEXUnresolvedCarrier struct {
	// Receiver identifies the input observation file holding the measurement.
	Receiver RTKRINEXReceiver
	// EpochIndex is the zero-based epoch index in that receiver's file.
	EpochIndex int
	// SatelliteID identifies the satellite whose measurement was omitted.
	SatelliteID string
	// ObservableCode is the configured phase observable without a carrier frequency.
	ObservableCode string
}

func publicRtkUnresolvedCarriers(values []native.RtkRinexUnresolvedCarrier) []RTKRINEXUnresolvedCarrier {
	result := make([]RTKRINEXUnresolvedCarrier, len(values))
	for index, value := range values {
		result[index] = RTKRINEXUnresolvedCarrier{Receiver: RTKRINEXReceiver(value.Receiver), EpochIndex: value.EpochIndex, SatelliteID: value.SatelliteID, ObservableCode: value.ObservableCode}
	}
	return result
}

// RTKRINEXSignalPair selects one RINEX code and carrier observable for a GNSS
// system in a single-frequency RTK arc.
type RTKRINEXSignalPair struct {
	// System is the GNSS system identifier.
	System GNSSSystem
	// CodeObservable and PhaseObservable are the RINEX code and carrier-phase labels selected for the system.
	CodeObservable, PhaseObservable string
}

// RTKRINEXDualSignalPair selects two RINEX code/carrier pairs for a GNSS
// system in a dual-frequency RTK arc.
type RTKRINEXDualSignalPair struct {
	// System is the GNSS system identifier.
	System GNSSSystem
	// Code1Observable/Phase1Observable and Code2Observable/Phase2Observable are the two RINEX code/carrier label pairs.
	Code1Observable, Phase1Observable, Code2Observable, Phase2Observable string
}

// RTKRINEXArcOptions controls construction of a single-frequency RTK arc.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type RTKRINEXArcOptions struct {
	// SignalPairs contains a detached copy; nil selects the native defaults,
	// while an explicitly empty slice is invalid.
	SignalPairs []RTKRINEXSignalPair
	// HasMaxEpochs reports whether MaxEpochs bounds the number of epochs.
	HasMaxEpochs bool
	// MaxEpochs caps the number of epochs;
	// HasMaxEpochs states it when it is zero.
	MaxEpochs int
	// MinCommonSatellites is the minimum number of common satellites required in an epoch.
	MinCommonSatellites int
	// IncludePredictionTime requests the epoch time used for prediction in each output metadata row.
	IncludePredictionTime bool
	// HasIncludePredictionTime reports that IncludePredictionTime is stated, also when it is false.
	// Otherwise the engine's default applies unless it is true.
	HasIncludePredictionTime bool
}

// RTKRINEXDualArcOptions controls construction of a dual-frequency RTK arc.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type RTKRINEXDualArcOptions struct {
	// SignalPairs contains a detached copy; nil selects the native defaults,
	// while an explicitly empty slice is invalid.
	SignalPairs []RTKRINEXDualSignalPair
	// HasMaxEpochs reports whether MaxEpochs bounds the number of epochs.
	HasMaxEpochs bool
	// MaxEpochs caps the number of epochs;
	// HasMaxEpochs states it when it is zero.
	MaxEpochs int
	// MinCommonSatellites is the minimum number of common satellites required in an epoch.
	MinCommonSatellites int
	// IncludePredictionTime requests the epoch time used for prediction in each output metadata row.
	IncludePredictionTime bool
	// HasIncludePredictionTime reports that IncludePredictionTime is stated, also when it is false.
	// Otherwise the engine's default applies unless it is true.
	HasIncludePredictionTime bool
}

// RTKRINEXArcObservation is one detached single-frequency epoch observation.
type RTKRINEXArcObservation struct {
	// SatelliteID identifies the observed GNSS satellite; AmbiguityID identifies its carrier-phase ambiguity.
	SatelliteID, AmbiguityID string
	// CodeM is the code m in metres; PhaseM is the phase m in metres.
	CodeM, PhaseM float64
	// HasLLI reports whether LLI contains a loss-of-lock indicator.
	HasLLI bool
	// LLI is the loss-of-lock indicator.
	LLI int64
}

// RTKRINEXArcPosition is one detached satellite ECEF position.
type RTKRINEXArcPosition struct {
	// SatelliteID is the GNSS satellite whose ECEF position was sampled.
	SatelliteID string
	// PositionM is the position m in metres.
	PositionM [3]float64
}

// RTKRINEXArcEpochMetadata contains detached single-frequency epoch shape and
// optional prediction fields.
type RTKRINEXArcEpochMetadata struct {
	// BaseCount, RoverCount, and SatellitePositionCount are the base-observation, rover-observation, and satellite-position row counts.
	BaseCount, RoverCount, SatellitePositionCount int
	// BaseSatellitePositionCount and RoverSatellitePositionCount are the receiver-specific satellite-position row counts.
	BaseSatellitePositionCount, RoverSatellitePositionCount int
	// HasVelocityMPS reports whether VelocityMPS contains a velocity estimate.
	HasVelocityMPS bool
	// VelocityMPS is the receiver velocity in metres per second.
	VelocityMPS [3]float64
	// HasPredictionTime reports whether PredictionTimeS contains an epoch coordinate.
	HasPredictionTime bool
	// PredictionTimeS is the epoch time coordinate in seconds when HasPredictionTime is true.
	PredictionTimeS float64
}

// RTKRINEXMapValue is one detached ambiguity-keyed wavelength or offset. It is
// the same shape as the existing RTKFloatMapEntry input type.
type RTKRINEXMapValue = RTKFloatMapEntry

// RTKRINEXDualFrequencyObservation contains one receiver's two-frequency
// observation values.
type RTKRINEXDualFrequencyObservation struct {
	// AmbiguityID identifies the carrier-phase ambiguity for this receiver observation.
	AmbiguityID string
	// P1M and P2M are code measurements in metres; Phi1Cycles and Phi2Cycles are carrier phases in cycles; F1Hz and F2Hz are carrier frequencies in hertz.
	P1M, P2M, Phi1Cycles, Phi2Cycles, F1Hz, F2Hz float64
	// HasLLI1 and HasLLI2 report whether the corresponding loss-of-lock indicators are valid.
	HasLLI1, HasLLI2 bool
	// LLI1 and LLI2 are the loss-of-lock indicators for the first and second carrier bands.
	LLI1, LLI2 int64
}

// RTKRINEXDualFrequencySatelliteObservation contains both receivers' values
// for one satellite.
type RTKRINEXDualFrequencySatelliteObservation struct {
	// SatelliteID identifies the GNSS satellite observed by both receivers.
	SatelliteID string
	// Base and Rover contain the two-frequency observations from the base and rover receivers.
	Base, Rover RTKRINEXDualFrequencyObservation
}

// RTKRINEXDualFrequencyArcEpochMetadata contains detached dual-frequency epoch
// time, shape, and optional fields.
type RTKRINEXDualFrequencyArcEpochMetadata struct {
	// JDWhole and JDFraction are the split Julian date in days; GapTimeS is the inter-epoch gap in seconds; PredictionTimeS is the epoch time coordinate in seconds when present.
	JDWhole, JDFraction, GapTimeS, PredictionTimeS float64
	// HasGapTimeS, HasVelocityMPS, and HasPredictionTime report validity of the corresponding optional arc metadata.
	HasGapTimeS, HasVelocityMPS, HasPredictionTime bool
	// ObservationCount and SatellitePositionCount are the dual-frequency observation and satellite-position row counts.
	ObservationCount, SatellitePositionCount int
	// BaseSatellitePositionCount is the number of base satellite-position rows.
	BaseSatellitePositionCount int
	// RoverSatellitePositionCount is the number of rover satellite-position rows.
	RoverSatellitePositionCount int
	// VelocityMPS is the receiver velocity in metres per second.
	VelocityMPS [3]float64
}

// RTKArcObservation is the shared shape of a detached single-frequency RTK
// observation.
type RTKArcObservation = RTKRINEXArcObservation

// RTKArcPosition is the shared shape of a detached RTK satellite position.
type RTKArcPosition = RTKRINEXArcPosition

// RTKDualFrequencyObservation is the shared shape of one receiver's detached
// dual-frequency observation.
type RTKDualFrequencyObservation = RTKRINEXDualFrequencyObservation

// RTKDualFrequencySatelliteObservation is the shared shape of detached dual
// frequency observations for both receivers.
type RTKDualFrequencySatelliteObservation = RTKRINEXDualFrequencySatelliteObservation

// RTKRINEXArc owns a native single-frequency RINEX RTK arc. It must not be
// copied after first use.
type RTKRINEXArc struct {
	_      noCopy
	handle *native.RtkRinexArc
}

// RTKRINEXDualFrequencyArc owns a native dual-frequency RINEX RTK arc. It
// must not be copied after first use.
type RTKRINEXDualFrequencyArc struct {
	_      noCopy
	handle *native.RtkRinexDualFrequencyArc
}

// RINEXRTKArc is an alternate spelling of RTKRINEXArc.
type RINEXRTKArc = RTKRINEXArc

// RINEXRTKDualFrequencyArc is an alternate spelling of
// RTKRINEXDualFrequencyArc.
type RINEXRTKDualFrequencyArc = RTKRINEXDualFrequencyArc

func validateRTKRINEXArcOptions(value RTKRINEXArcOptions) error {
	value = rtkrinexArcOptionsDefaults.complete(value)
	if value.SignalPairs != nil && len(value.SignalPairs) == 0 {
		return invalidArgument("RINEX RTK signal pairs must not be empty")
	}
	return nil
}

func validateRTKRINEXDualArcOptions(value RTKRINEXDualArcOptions) error {
	value = rtkrinexDualArcOptionsDefaults.complete(value)
	if value.SignalPairs != nil && len(value.SignalPairs) == 0 {
		return invalidArgument("dual-frequency RINEX RTK signal pairs must not be empty")
	}
	return nil
}

func nativeRTKRINEXArcOptions(value RTKRINEXArcOptions) native.RtkRinexArcOptions {
	value = rtkrinexArcOptionsDefaults.complete(value)
	result := native.RtkRinexArcOptions{HasMaxEpochs: value.HasMaxEpochs, MaxEpochs: value.MaxEpochs, MinCommonSatellites: value.MinCommonSatellites, IncludePredictionTime: value.IncludePredictionTime}
	result.SignalPairs = make([]native.RtkRinexSignalPair, len(value.SignalPairs))
	for index, pair := range value.SignalPairs {
		result.SignalPairs[index] = native.RtkRinexSignalPair{System: uint32(pair.System), CodeObservable: pair.CodeObservable, PhaseObservable: pair.PhaseObservable}
	}
	return result
}

func nativeRTKRINEXDualArcOptions(value RTKRINEXDualArcOptions) native.RtkRinexDualArcOptions {
	value = rtkrinexDualArcOptionsDefaults.complete(value)
	result := native.RtkRinexDualArcOptions{HasMaxEpochs: value.HasMaxEpochs, MaxEpochs: value.MaxEpochs, MinCommonSatellites: value.MinCommonSatellites, IncludePredictionTime: value.IncludePredictionTime}
	result.SignalPairs = make([]native.RtkRinexDualSignalPair, len(value.SignalPairs))
	for index, pair := range value.SignalPairs {
		result.SignalPairs[index] = native.RtkRinexDualSignalPair{System: uint32(pair.System), Code1Observable: pair.Code1Observable, Phase1Observable: pair.Phase1Observable, Code2Observable: pair.Code2Observable, Phase2Observable: pair.Phase2Observable}
	}
	return result
}

// DefaultRTKRINEXArcOptions returns C's single-frequency arc defaults.
func DefaultRTKRINEXArcOptions() (RTKRINEXArcOptions, error) {
	value, err := native.RtkRinexArcOptionsInit()
	return RTKRINEXArcOptions{HasMaxEpochs: value.HasMaxEpochs, MaxEpochs: value.MaxEpochs, MinCommonSatellites: value.MinCommonSatellites, HasIncludePredictionTime: true, IncludePredictionTime: value.IncludePredictionTime}, publicError(err)
}

// DefaultRTKRINEXDualArcOptions returns C's dual-frequency arc defaults.
func DefaultRTKRINEXDualArcOptions() (RTKRINEXDualArcOptions, error) {
	value, err := native.RtkRinexDualArcOptionsInit()
	return RTKRINEXDualArcOptions{HasMaxEpochs: value.HasMaxEpochs, MaxEpochs: value.MaxEpochs, MinCommonSatellites: value.MinCommonSatellites, HasIncludePredictionTime: true, IncludePredictionTime: value.IncludePredictionTime}, publicError(err)
}

// BuildRINEXRTKArc builds a single-frequency RTK arc from parsed paired RINEX
// observations and an ephemeris source.
func BuildRINEXRTKArc(source EphemerisSource, base, rover *RINEXObservation, options *RTKRINEXArcOptions) (*RTKRINEXArc, error) {
	var nativeOptions *native.RtkRinexArcOptions
	if options != nil {
		if err := validateRTKRINEXArcOptions(*options); err != nil {
			return nil, err
		}
		value := nativeRTKRINEXArcOptions(*options)
		nativeOptions = &value
	}
	src, err := nativeSource(source)
	if err != nil {
		return nil, err
	}
	handle, err := native.BuildRtkRinexArc(src, nativeRinexObs(base), nativeRinexObs(rover), nativeOptions)
	if err != nil {
		return nil, publicError(err)
	}
	return &RTKRINEXArc{handle: handle}, nil
}

// BuildRTKRINEXArc is an alias for BuildRINEXRTKArc.
func BuildRTKRINEXArc(source EphemerisSource, base, rover *RINEXObservation, options *RTKRINEXArcOptions) (*RTKRINEXArc, error) {
	return BuildRINEXRTKArc(source, base, rover, options)
}

// BuildDualFrequencyRINEXRTKArc builds a dual-frequency RTK arc from parsed
// paired RINEX observations and an ephemeris source.
func BuildDualFrequencyRINEXRTKArc(source EphemerisSource, base, rover *RINEXObservation, options *RTKRINEXDualArcOptions) (*RTKRINEXDualFrequencyArc, error) {
	var nativeOptions *native.RtkRinexDualArcOptions
	if options != nil {
		if err := validateRTKRINEXDualArcOptions(*options); err != nil {
			return nil, err
		}
		value := nativeRTKRINEXDualArcOptions(*options)
		nativeOptions = &value
	}
	src, err := nativeSource(source)
	if err != nil {
		return nil, err
	}
	handle, err := native.BuildRtkRinexDualFrequencyArc(src, nativeRinexObs(base), nativeRinexObs(rover), nativeOptions)
	if err != nil {
		return nil, publicError(err)
	}
	return &RTKRINEXDualFrequencyArc{handle: handle}, nil
}

// BuildRINEXRTKDualFrequencyArc is an alias for
// BuildDualFrequencyRINEXRTKArc.
func BuildRINEXRTKDualFrequencyArc(source EphemerisSource, base, rover *RINEXObservation, options *RTKRINEXDualArcOptions) (*RTKRINEXDualFrequencyArc, error) {
	return BuildDualFrequencyRINEXRTKArc(source, base, rover, options)
}

// BuildDualFrequencyRTKRINEXArc is an alias for
// BuildDualFrequencyRINEXRTKArc.
func BuildDualFrequencyRTKRINEXArc(source EphemerisSource, base, rover *RINEXObservation, options *RTKRINEXDualArcOptions) (*RTKRINEXDualFrequencyArc, error) {
	return BuildDualFrequencyRINEXRTKArc(source, base, rover, options)
}

func nativeRinexObs(value *RINEXObservation) *native.RinexObs {
	if value == nil {
		return nil
	}
	return value.handle
}

// Close releases the single-frequency arc. It is idempotent and safe to call
// concurrently with accessors.
func (a *RTKRINEXArc) Close() error {
	if a == nil || a.handle == nil {
		return nil
	}
	return publicError(a.handle.Close())
}

// Close releases the dual-frequency arc. It is idempotent and safe to call
// concurrently with accessors.
func (a *RTKRINEXDualFrequencyArc) Close() error {
	if a == nil || a.handle == nil {
		return nil
	}
	return publicError(a.handle.Close())
}

// EpochCount returns the number of epoch entries.
func (a *RTKRINEXArc) EpochCount() (int, error) {
	if a == nil || a.handle == nil {
		return 0, ErrClosed
	}
	value, err := a.handle.EpochCount()
	return value, publicError(err)
}

// SkippedEpochCount returns the number of skipped epoch entries.
func (a *RTKRINEXArc) SkippedEpochCount() (int, error) {
	if a == nil || a.handle == nil {
		return 0, ErrClosed
	}
	value, err := a.handle.SkippedEpochCount()
	return value, publicError(err)
}

// UnresolvedCarriers returns measurements omitted because their carrier frequency was unavailable.
func (a *RTKRINEXArc) UnresolvedCarriers() ([]RTKRINEXUnresolvedCarrier, error) {
	if a == nil || a.handle == nil {
		return nil, ErrClosed
	}
	values, err := a.handle.UnresolvedCarriers()
	if err != nil {
		return nil, publicError(err)
	}
	return publicRtkUnresolvedCarriers(values), nil
}

// EpochBaseObservations returns detached base-station observations for one epoch.
func (a *RTKRINEXArc) EpochBaseObservations(index int) ([]RTKRINEXArcObservation, error) {
	if a == nil || a.handle == nil {
		return nil, ErrClosed
	}
	value, err := a.handle.EpochBaseObservations(index)
	if err != nil {
		return nil, publicError(err)
	}
	return publicRTKRINEXArcObservations(value), nil
}

// EpochRoverObservations returns detached rover observations for one epoch.
func (a *RTKRINEXArc) EpochRoverObservations(index int) ([]RTKRINEXArcObservation, error) {
	if a == nil || a.handle == nil {
		return nil, ErrClosed
	}
	value, err := a.handle.EpochRoverObservations(index)
	if err != nil {
		return nil, publicError(err)
	}
	return publicRTKRINEXArcObservations(value), nil
}

func publicRTKRINEXArcObservations(value []native.RtkRinexArcObservation) []RTKRINEXArcObservation {
	result := make([]RTKRINEXArcObservation, len(value))
	for index, row := range value {
		result[index] = RTKRINEXArcObservation{SatelliteID: row.SatelliteID, AmbiguityID: row.AmbiguityID, CodeM: row.CodeM, PhaseM: row.PhaseM, HasLLI: row.HasLLI, LLI: row.LLI}
	}
	return result
}

func publicRTKRINEXArcPositions(value []native.RtkRinexArcPosition) []RTKRINEXArcPosition {
	result := make([]RTKRINEXArcPosition, len(value))
	for index, row := range value {
		result[index] = RTKRINEXArcPosition{SatelliteID: row.SatelliteID, PositionM: row.PositionM}
	}
	return result
}

// EpochSatellitePositions returns detached satellite ECEF positions for one epoch.
func (a *RTKRINEXArc) EpochSatellitePositions(index int) ([]RTKRINEXArcPosition, error) {
	if a == nil || a.handle == nil {
		return nil, ErrClosed
	}
	value, err := a.handle.EpochSatellitePositions(index)
	if err != nil {
		return nil, publicError(err)
	}
	return publicRTKRINEXArcPositions(value), nil
}

// EpochBaseSatellitePositions returns detached base-station satellite positions for one epoch.
func (a *RTKRINEXArc) EpochBaseSatellitePositions(index int) ([]RTKRINEXArcPosition, error) {
	if a == nil || a.handle == nil {
		return nil, ErrClosed
	}
	value, err := a.handle.EpochBaseSatellitePositions(index)
	if err != nil {
		return nil, publicError(err)
	}
	return publicRTKRINEXArcPositions(value), nil
}

// EpochRoverSatellitePositions returns detached rover satellite positions for one epoch.
func (a *RTKRINEXArc) EpochRoverSatellitePositions(index int) ([]RTKRINEXArcPosition, error) {
	if a == nil || a.handle == nil {
		return nil, ErrClosed
	}
	value, err := a.handle.EpochRoverSatellitePositions(index)
	if err != nil {
		return nil, publicError(err)
	}
	return publicRTKRINEXArcPositions(value), nil
}

// EpochMetadata returns timing, gap, and row-count metadata for one epoch.
func (a *RTKRINEXArc) EpochMetadata(index int) (RTKRINEXArcEpochMetadata, error) {
	if a == nil || a.handle == nil {
		return RTKRINEXArcEpochMetadata{}, ErrClosed
	}
	value, err := a.handle.EpochMetadata(index)
	if err != nil {
		return RTKRINEXArcEpochMetadata{}, publicError(err)
	}
	return RTKRINEXArcEpochMetadata{BaseCount: value.BaseCount, RoverCount: value.RoverCount, SatellitePositionCount: value.SatellitePositionCount, BaseSatellitePositionCount: value.BaseSatellitePositionCount, RoverSatellitePositionCount: value.RoverSatellitePositionCount, HasVelocityMPS: value.HasVelocityMPS, VelocityMPS: value.VelocityMPS, HasPredictionTime: value.HasPredictionTime, PredictionTimeS: value.PredictionTimeS}, nil
}

func publicRTKRINEXMapValues(value []native.RtkRinexMapValue) []RTKRINEXMapValue {
	result := make([]RTKRINEXMapValue, len(value))
	for index, row := range value {
		result[index] = RTKRINEXMapValue{ID: row.ID, Value: row.Value}
	}
	return result
}

// OffsetsM returns detached ambiguity offsets in metres.
func (a *RTKRINEXArc) OffsetsM() ([]RTKRINEXMapValue, error) {
	if a == nil || a.handle == nil {
		return nil, ErrClosed
	}
	value, err := a.handle.OffsetsM()
	if err != nil {
		return nil, publicError(err)
	}
	return publicRTKRINEXMapValues(value), nil
}

// WavelengthsM returns detached ambiguity wavelengths in metres.
func (a *RTKRINEXArc) WavelengthsM() ([]RTKRINEXMapValue, error) {
	if a == nil || a.handle == nil {
		return nil, ErrClosed
	}
	value, err := a.handle.WavelengthsM()
	if err != nil {
		return nil, publicError(err)
	}
	return publicRTKRINEXMapValues(value), nil
}

// EpochCount returns the number of epoch entries.
func (a *RTKRINEXDualFrequencyArc) EpochCount() (int, error) {
	if a == nil || a.handle == nil {
		return 0, ErrClosed
	}
	value, err := a.handle.EpochCount()
	return value, publicError(err)
}

// SkippedEpochCount returns the number of skipped epoch entries.
func (a *RTKRINEXDualFrequencyArc) SkippedEpochCount() (int, error) {
	if a == nil || a.handle == nil {
		return 0, ErrClosed
	}
	value, err := a.handle.SkippedEpochCount()
	return value, publicError(err)
}

// UnresolvedCarriers returns measurements omitted because either carrier frequency was unavailable.
func (a *RTKRINEXDualFrequencyArc) UnresolvedCarriers() ([]RTKRINEXUnresolvedCarrier, error) {
	if a == nil || a.handle == nil {
		return nil, ErrClosed
	}
	values, err := a.handle.UnresolvedCarriers()
	if err != nil {
		return nil, publicError(err)
	}
	return publicRtkUnresolvedCarriers(values), nil
}

// EpochMetadata returns timing, gap, and row-count metadata for one dual-frequency epoch.
func (a *RTKRINEXDualFrequencyArc) EpochMetadata(index int) (RTKRINEXDualFrequencyArcEpochMetadata, error) {
	if a == nil || a.handle == nil {
		return RTKRINEXDualFrequencyArcEpochMetadata{}, ErrClosed
	}
	value, err := a.handle.EpochMetadata(index)
	if err != nil {
		return RTKRINEXDualFrequencyArcEpochMetadata{}, publicError(err)
	}
	return RTKRINEXDualFrequencyArcEpochMetadata{JDWhole: value.JDWhole, JDFraction: value.JDFraction, HasGapTimeS: value.HasGapTimeS, GapTimeS: value.GapTimeS, ObservationCount: value.ObservationCount, SatellitePositionCount: value.SatellitePositionCount, BaseSatellitePositionCount: value.BaseSatellitePositionCount, RoverSatellitePositionCount: value.RoverSatellitePositionCount, HasVelocityMPS: value.HasVelocityMPS, VelocityMPS: value.VelocityMPS, HasPredictionTime: value.HasPredictionTime, PredictionTimeS: value.PredictionTimeS}, nil
}

func publicRTKRINEXDualObservations(value []native.RtkRinexDualFrequencySatelliteObservation) []RTKRINEXDualFrequencySatelliteObservation {
	result := make([]RTKRINEXDualFrequencySatelliteObservation, len(value))
	for index, row := range value {
		result[index] = RTKRINEXDualFrequencySatelliteObservation{SatelliteID: row.SatelliteID, Base: RTKRINEXDualFrequencyObservation{AmbiguityID: row.Base.AmbiguityID, P1M: row.Base.P1M, P2M: row.Base.P2M, Phi1Cycles: row.Base.Phi1Cycles, Phi2Cycles: row.Base.Phi2Cycles, F1Hz: row.Base.F1Hz, F2Hz: row.Base.F2Hz, HasLLI1: row.Base.HasLLI1, LLI1: row.Base.LLI1, HasLLI2: row.Base.HasLLI2, LLI2: row.Base.LLI2}, Rover: RTKRINEXDualFrequencyObservation{AmbiguityID: row.Rover.AmbiguityID, P1M: row.Rover.P1M, P2M: row.Rover.P2M, Phi1Cycles: row.Rover.Phi1Cycles, Phi2Cycles: row.Rover.Phi2Cycles, F1Hz: row.Rover.F1Hz, F2Hz: row.Rover.F2Hz, HasLLI1: row.Rover.HasLLI1, LLI1: row.Rover.LLI1, HasLLI2: row.Rover.HasLLI2, LLI2: row.Rover.LLI2}}
	}
	return result
}

// EpochObservations returns detached base/rover observations for one dual-frequency epoch.
func (a *RTKRINEXDualFrequencyArc) EpochObservations(index int) ([]RTKRINEXDualFrequencySatelliteObservation, error) {
	if a == nil || a.handle == nil {
		return nil, ErrClosed
	}
	value, err := a.handle.EpochObservations(index)
	if err != nil {
		return nil, publicError(err)
	}
	return publicRTKRINEXDualObservations(value), nil
}

// EpochSatellitePositions returns detached satellite positions for one dual-frequency epoch.
func (a *RTKRINEXDualFrequencyArc) EpochSatellitePositions(index int) ([]RTKRINEXArcPosition, error) {
	if a == nil || a.handle == nil {
		return nil, ErrClosed
	}
	value, err := a.handle.EpochSatellitePositions(index)
	if err != nil {
		return nil, publicError(err)
	}
	return publicRTKRINEXArcPositions(value), nil
}

// EpochBaseSatellitePositions returns detached base-station satellite positions for one dual-frequency epoch.
func (a *RTKRINEXDualFrequencyArc) EpochBaseSatellitePositions(index int) ([]RTKRINEXArcPosition, error) {
	if a == nil || a.handle == nil {
		return nil, ErrClosed
	}
	value, err := a.handle.EpochBaseSatellitePositions(index)
	if err != nil {
		return nil, publicError(err)
	}
	return publicRTKRINEXArcPositions(value), nil
}

// EpochRoverSatellitePositions returns detached rover satellite positions for one dual-frequency epoch.
func (a *RTKRINEXDualFrequencyArc) EpochRoverSatellitePositions(index int) ([]RTKRINEXArcPosition, error) {
	if a == nil || a.handle == nil {
		return nil, ErrClosed
	}
	value, err := a.handle.EpochRoverSatellitePositions(index)
	if err != nil {
		return nil, publicError(err)
	}
	return publicRTKRINEXArcPositions(value), nil
}

// EpochSortKey returns the canonical sort key for one epoch.
func (a *RTKRINEXDualFrequencyArc) EpochSortKey(index int) (string, error) {
	if a == nil || a.handle == nil {
		return "", ErrClosed
	}
	value, err := a.handle.EpochSortKey(index)
	return value, publicError(err)
}
