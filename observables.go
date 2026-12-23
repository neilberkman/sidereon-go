package sidereon

import (
	"encoding/json"
	"runtime"

	"sidereon.dev/go/v4/internal/native"
)

// ObservableRowError retains the typed cause attached to one mixed-result batch row.
type ObservableRowError struct {
	Index       uint64
	Status      StatusCode
	Payload     json.RawMessage
	EngineError *EngineError
	DecodeError error
}

// ObservablesOptions controls satellite-state to observable prediction.
// CarrierHz is in hertz; LightTime and Sagnac enable the corresponding
// Earth-fixed propagation corrections.
type ObservablesOptions struct {
	// CarrierHz is the carrier frequency in hertz.
	CarrierHz float64
	// LightTime reports whether light-time correction is enabled; Sagnac reports whether Sagnac correction is enabled.
	LightTime, Sagnac bool
	// HasSagnac reports that Sagnac is stated, also when it is false.
	// Otherwise the engine's default applies unless it is true.
	HasSagnac bool
	// HasLightTime reports that LightTime is stated, also when it is false.
	// Otherwise the engine's default applies unless it is true.
	HasLightTime bool
}

// NewObservablesOptions returns the native default prediction options.
func NewObservablesOptions() (ObservablesOptions, error) {
	v, e := native.ObservablesOptionsInit()
	return ObservablesOptions{CarrierHz: v.CarrierHz, HasLightTime: true, LightTime: v.LightTime, HasSagnac: true, Sagnac: v.Sagnac}, publicError(e)
}

// EmissionMediaOptions controls emission-time media calculations. Elevation
// is in radians, pressure in hPa, temperature in kelvin, humidity as a ratio,
// and carrier frequency in hertz.
type EmissionMediaOptions struct {
	// CarrierHz is the carrier frequency in hertz.
	CarrierHz float64
	// MinElevationEnabled enables the elevation cutoff in MinElevationRad.
	MinElevationEnabled bool
	// MinElevationRad is the min elevation rad in radians.
	MinElevationRad float64
	// TroposphereEnabled enables the native tropospheric delay correction.
	TroposphereEnabled bool
	// PressureHPA is atmospheric pressure in hectopascals; TemperatureK is temperature in kelvin; RelativeHumidity is the humidity fraction.
	PressureHPA, TemperatureK, RelativeHumidity float64
	// IONEX, when non-nil, applies its slant ionospheric delay; nil applies none.
	IONEX *IONEX
	// IONEXPolicyEnabled applies IONEXPolicy to the IONEX evaluation; without IONEX it is refused.
	IONEXPolicyEnabled bool
	// IONEXPolicy is the coverage, missing-node, and mapping policy used when IONEXPolicyEnabled is true.
	IONEXPolicy IONEXSlantPolicy
	// TropoMappingModel selects Niell (the zero value) or VMF1 mapping of the
	// tropospheric delay. A model other than Niell requires TroposphereEnabled.
	TropoMappingModel TropoMappingModel
	// TropoVMF1Ah and TropoVMF1Aw are the site-wise VMF1 hydrostatic and wet
	// coefficients; they are refused unless TropoMappingModel is VMF1 and the
	// troposphere is enabled.
	TropoVMF1Ah, TropoVMF1Aw float64
	// IonosphereKind selects the ionospheric model. The zero value,
	// ObservableIonosphereNone, applies IONEX when IONEX is non-nil and nothing
	// otherwise. The broadcast Klobuchar and Galileo NeQuick-G kinds refuse an
	// IONEX product; the IONEX kinds require one, and ObservableIonosphereIONEX
	// refuses IONEXPolicyEnabled.
	IonosphereKind ObservableIonosphereKind
	// KlobucharAlpha and KlobucharBeta are the GPS Klobuchar coefficients of
	// ObservableIonosphereBroadcastKlobuchar; they are refused for other kinds.
	KlobucharAlpha, KlobucharBeta [4]float64
	// GalileoNeQuickAI0, GalileoNeQuickAI1, and GalileoNeQuickAI2 are the
	// coefficients of ObservableIonosphereBroadcastGalileoNeQuickG; they are
	// refused for other kinds.
	GalileoNeQuickAI0, GalileoNeQuickAI1, GalileoNeQuickAI2 float64
}

func emissionMediaRefusal(field, reason string) error {
	return refusedArgument("EmissionMediaOptions." + field + " " + reason)
}

// emissionMediaModels checks the fields of inactive modes, which the engine
// does not read, and fills the versioned fields of out.
func emissionMediaModels(options *EmissionMediaOptions, out *native.NativeEmissionMediaOptions) error {
	if !options.TroposphereEnabled && options.TropoMappingModel != TropoMappingModelNiell {
		return emissionMediaRefusal("TropoMappingModel", "applies only when TroposphereEnabled is true")
	}
	if (options.TropoVMF1Ah != 0 || options.TropoVMF1Aw != 0) && (!options.TroposphereEnabled || options.TropoMappingModel != TropoMappingModelVMF1) {
		return emissionMediaRefusal("TropoVMF1Ah and TropoVMF1Aw", "apply only to VMF1 mapping of an enabled troposphere")
	}
	kind := options.IonosphereKind
	knownKind := kind == ObservableIonosphereNone ||
		kind == ObservableIonosphereBroadcastKlobuchar ||
		kind == ObservableIonosphereBroadcastGalileoNeQuickG ||
		kind == ObservableIonosphereIONEX ||
		kind == ObservableIonosphereIONEXWithPolicy
	if knownKind && kind != ObservableIonosphereBroadcastKlobuchar && (options.KlobucharAlpha != [4]float64{} || options.KlobucharBeta != [4]float64{}) {
		return emissionMediaRefusal("KlobucharAlpha and KlobucharBeta", "apply only to ObservableIonosphereBroadcastKlobuchar")
	}
	if knownKind && kind != ObservableIonosphereBroadcastGalileoNeQuickG && (options.GalileoNeQuickAI0 != 0 || options.GalileoNeQuickAI1 != 0 || options.GalileoNeQuickAI2 != 0) {
		return emissionMediaRefusal("GalileoNeQuickAI0, AI1 and AI2", "apply only to ObservableIonosphereBroadcastGalileoNeQuickG")
	}
	switch kind {
	case ObservableIonosphereNone:
		if options.IONEX != nil {
			kind = ObservableIonosphereIONEX
			if options.IONEXPolicyEnabled {
				kind = ObservableIonosphereIONEXWithPolicy
			}
		} else if options.IONEXPolicyEnabled {
			return emissionMediaRefusal("IONEXPolicyEnabled", "requires an IONEX product")
		}
	case ObservableIonosphereBroadcastKlobuchar, ObservableIonosphereBroadcastGalileoNeQuickG:
		if options.IONEX != nil || options.IONEXPolicyEnabled {
			return emissionMediaRefusal("IONEX", "does not apply to a broadcast ionosphere model")
		}
	case ObservableIonosphereIONEX:
		if options.IONEXPolicyEnabled {
			return emissionMediaRefusal("IONEXPolicyEnabled", "conflicts with ObservableIonosphereIONEX; select ObservableIonosphereIONEXWithPolicy")
		}
	case ObservableIonosphereIONEXWithPolicy:
		out.IONEXPolicyEnabled = true
		out.IONEXPolicy = nativeIONEXPolicy(options.IONEXPolicy)
	}
	out.V2 = options.TropoMappingModel != TropoMappingModelNiell || options.IonosphereKind != ObservableIonosphereNone
	out.TropoMappingModel = uint32(options.TropoMappingModel)
	out.TropoVMF1Ah, out.TropoVMF1Aw = options.TropoVMF1Ah, options.TropoVMF1Aw
	out.IonosphereKind = uint32(kind)
	out.KlobucharAlpha, out.KlobucharBeta = options.KlobucharAlpha, options.KlobucharBeta
	out.GalileoNeQuickAI0, out.GalileoNeQuickAI1, out.GalileoNeQuickAI2 = options.GalileoNeQuickAI0, options.GalileoNeQuickAI1, options.GalileoNeQuickAI2
	return nil
}

func nativeEmissionMediaOptions(options *EmissionMediaOptions) (*native.NativeEmissionMediaOptions, error) {
	if options == nil {
		return nil, nil
	}
	out := &native.NativeEmissionMediaOptions{CarrierHz: options.CarrierHz, MinElevationEnabled: options.MinElevationEnabled, MinElevationRad: options.MinElevationRad, TroposphereEnabled: options.TroposphereEnabled, PressureHPA: options.PressureHPA, TemperatureK: options.TemperatureK, RelativeHumidity: options.RelativeHumidity, IONEXPolicyEnabled: options.IONEXPolicyEnabled}
	if options.IONEX != nil {
		if options.IONEX.handle == nil {
			return nil, ErrClosed
		}
		out.IONEX = options.IONEX.handle
	}
	if options.IONEXPolicyEnabled {
		out.IONEXPolicy = nativeIONEXPolicy(options.IONEXPolicy)
	}
	if err := emissionMediaModels(options, out); err != nil {
		return nil, err
	}
	return out, nil
}

// NewEmissionMediaOptions returns the native default media options: Niell
// mapping, no ionosphere, and the IONEX policy defaults.
func NewEmissionMediaOptions() (EmissionMediaOptions, error) {
	v, e := native.EmissionMediaOptionsInit()
	if e != nil {
		return EmissionMediaOptions{}, publicError(e)
	}
	models, e := native.EmissionMediaOptionsV2Init()
	if e != nil {
		return EmissionMediaOptions{}, publicError(e)
	}
	return EmissionMediaOptions{CarrierHz: v.CarrierHz, MinElevationEnabled: v.MinElevationEnabled, MinElevationRad: v.MinElevationRad, TroposphereEnabled: v.TroposphereEnabled, PressureHPA: v.PressureHPA, TemperatureK: v.TemperatureK, RelativeHumidity: v.RelativeHumidity, IONEXPolicy: publicIONEXPolicy(models.IONEXPolicy), TropoMappingModel: TropoMappingModel(models.TropoMappingModel), TropoVMF1Ah: models.TropoVMF1Ah, TropoVMF1Aw: models.TropoVMF1Aw, IonosphereKind: ObservableIonosphereKind(models.IonosphereKind), KlobucharAlpha: models.KlobucharAlpha, KlobucharBeta: models.KlobucharBeta, GalileoNeQuickAI0: models.GalileoNeQuickAI0, GalileoNeQuickAI1: models.GalileoNeQuickAI1, GalileoNeQuickAI2: models.GalileoNeQuickAI2}, nil
}

// EmissionMediaStatus identifies the native emission-media result state.
type EmissionMediaStatus uint32

const (
	// EmissionMediaValid identifies the emission media valid case.
	EmissionMediaValid EmissionMediaStatus = EmissionMediaStatus(native.EmissionMediaValidValue)
	// EmissionMediaGap identifies the emission media gap case.
	EmissionMediaGap EmissionMediaStatus = EmissionMediaStatus(native.EmissionMediaGapValue)
	// EmissionMediaBelowElevationCutoff identifies the emission media below elevation cutoff case.
	EmissionMediaBelowElevationCutoff EmissionMediaStatus = EmissionMediaStatus(native.EmissionMediaBelowElevationValue)
	// EmissionMediaError identifies the emission media error case.
	EmissionMediaError EmissionMediaStatus = EmissionMediaStatus(native.EmissionMediaErrorValue)
)

// EmissionMediaRow contains one satellite/epoch result. Positions are ECEF
// metres and times are J2000 seconds; Has fields distinguish absent values
// from present zero values.
type EmissionMediaRow struct {
	// PositionECEFM is the ECEF position in metres.
	PositionECEFM [3]float64
	// HasPosition reports whether PositionECEFM is valid.
	HasPosition bool
	// ClockS is the clock s in seconds.
	ClockS float64
	// HasClock reports whether ClockS is valid.
	HasClock bool
	// IonosphereSlantDelayM is the ionosphere slant delay m in metres.
	IonosphereSlantDelayM float64
	// HasIonosphereSlantDelay reports whether IonosphereSlantDelayM is valid.
	HasIonosphereSlantDelay bool
	// TroposphereDelayM is the troposphere delay m in metres.
	TroposphereDelayM float64
	// HasTroposphereDelay reports whether TroposphereDelayM is valid.
	HasTroposphereDelay bool
	// Status is the native status code.
	Status EmissionMediaStatus
	// ResultStatus is the native result status.
	ResultStatus StatusCode
	// Error contains complete retained detail for a failed result row.
	Error *ObservableRowError
}

// MissingObservablePositionECEF returns the native missing-position sentinel.
func MissingObservablePositionECEF() ([3]float64, error) {
	v, e := native.MissingObservablePosition()
	return v, publicError(e)
}

// EmissionMediaBatch evaluates aligned satellite IDs and J2000 epochs using
// broadcast ephemerides and an ECEF receiver position in metres.
func (b *BroadcastEphemeris) EmissionMediaBatch(satellites []string, epochs []float64, receiver ECEF, options *EmissionMediaOptions) ([]EmissionMediaRow, error) {
	if b == nil || b.handle == nil {
		return nil, ErrClosed
	}
	o, err := nativeEmissionMediaOptions(options)
	if err != nil {
		return nil, err
	}
	v, e := b.handle.EmissionBatch(satellites, epochs, [3]float64{receiver.X, receiver.Y, receiver.Z}, o)
	if options != nil {
		runtime.KeepAlive(options.IONEX)
	}
	if e != nil {
		return nil, publicError(e)
	}
	out := make([]EmissionMediaRow, len(v))
	for i, x := range v {
		out[i] = fromNativeEmissionMedia(x)
	}
	return out, nil
}

func fromNativeEmissionMedia(x native.NativeEmissionMediaRow) EmissionMediaRow {
	return EmissionMediaRow{PositionECEFM: x.Position, HasPosition: x.HasPosition, ClockS: x.ClockS, HasClock: x.HasClock, IonosphereSlantDelayM: x.IonosphereSlantDelayM, HasIonosphereSlantDelay: x.HasIonosphereSlantDelay, TroposphereDelayM: x.TroposphereDelayM, HasTroposphereDelay: x.HasTroposphereDelay, Status: EmissionMediaStatus(x.Status), ResultStatus: StatusCode(x.ResultStatus), Error: publicObservableRowError(x.Error)}
}

func publicObservableRowError(value *native.NativeObservableRowError) *ObservableRowError {
	if value == nil {
		return nil
	}
	return &ObservableRowError{Index: value.Index, Status: StatusCode(value.Status), Payload: append(json.RawMessage(nil), value.Payload...), EngineError: publicEngineError(value.Engine), DecodeError: value.DecodeError}
}

// EmissionMediaBatch evaluates one index-aligned satellite/epoch batch from a
// loaded SP3 product through the native engine. Epochs are J2000 seconds and
// the receiver position is ECEF metres.
func (s *SP3) EmissionMediaBatch(satellites []string, epochs []float64, receiver ECEF, options *EmissionMediaOptions) ([]EmissionMediaRow, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	o, err := nativeEmissionMediaOptions(options)
	if err != nil {
		return nil, err
	}
	v, err := s.handle.EmissionBatch(satellites, epochs, [3]float64{receiver.X, receiver.Y, receiver.Z}, o)
	if options != nil {
		runtime.KeepAlive(options.IONEX)
	}
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]EmissionMediaRow, len(v))
	for i, x := range v {
		out[i] = fromNativeEmissionMedia(x)
	}
	return out, nil
}

// EphemerisSampleStatus identifies whether a sampled ephemeris row is valid
// or represents a gap.
type EphemerisSampleStatus uint32

const (
	// EphemerisSampleValid identifies the ephemeris sample valid case.
	EphemerisSampleValid EphemerisSampleStatus = EphemerisSampleStatus(native.EphemerisSampleValidValue)
	// EphemerisSampleGap identifies the ephemeris sample gap case.
	EphemerisSampleGap EphemerisSampleStatus = EphemerisSampleStatus(native.EphemerisSampleGapValue)
)

// EphemerisSampleRow contains a sampled satellite state at a J2000 epoch.
// Position is ECEF metres; ClockS is seconds and is optional via HasClock.
type EphemerisSampleRow struct {
	// SatelliteID is the GNSS satellite identifier for the sampled row.
	SatelliteID string
	// EpochJ2000S is the epoch in seconds from J2000.
	EpochJ2000S float64
	// Status is the native status code.
	Status EphemerisSampleStatus
	// PositionECEFM is the ECEF position in metres.
	PositionECEFM [3]float64
	// HasPosition reports whether PositionECEFM is valid.
	HasPosition bool
	// ClockS is the clock s in seconds.
	ClockS float64
	// HasClock reports whether ClockS is valid.
	HasClock bool
}

// ObservableStateElementStatus identifies one native observable-state result.
type ObservableStateElementStatus uint32

const (
	// ObservableStateValid identifies the observable state valid case.
	ObservableStateValid ObservableStateElementStatus = ObservableStateElementStatus(native.ObservableStateValidValue)
	// ObservableStateGap identifies the observable state gap case.
	ObservableStateGap ObservableStateElementStatus = ObservableStateElementStatus(native.ObservableStateGapValue)
	// ObservableStateError identifies the observable state error case.
	ObservableStateError ObservableStateElementStatus = ObservableStateElementStatus(native.ObservableStateErrorValue)
)

// ObservableStateRow contains an ECEF position in metres and an optional
// satellite clock in seconds for one input state.
type ObservableStateRow struct {
	// PositionECEFM is the ECEF position in metres.
	PositionECEFM [3]float64
	// ClockS is the clock s in seconds.
	ClockS float64
	// HasClock reports whether ClockS is valid.
	HasClock bool
	// ElementStatus reports whether the requested satellite state is valid, a gap, or an error.
	ElementStatus ObservableStateElementStatus
	// ResultStatus is the native result status.
	ResultStatus StatusCode
	// Error contains complete retained detail for a failed result row.
	Error *ObservableRowError
}

// PredictedObservables contains geometric and signal observables. Distances
// are metres, rates metres per second, Doppler hertz, angles degrees, and
// epochs J2000 seconds; satellite clock presence is reported by HasSatelliteClock.
type PredictedObservables struct {
	// GeometricRangeM is the geometric range m in metres.
	GeometricRangeM float64
	// RangeRateMPerS is the range rate m per s in metres per second.
	RangeRateMPerS float64
	// DopplerHz is the Doppler observable in hertz.
	DopplerHz float64
	// HasSatelliteClock reports whether SatelliteClockS is valid.
	HasSatelliteClock bool
	// SatelliteClockS is the satellite clock s in seconds.
	SatelliteClockS float64
	// ElevationDeg is the elevation deg in degrees.
	ElevationDeg float64
	// AzimuthDeg is the azimuth deg in degrees.
	AzimuthDeg float64
	// TransmitOffsetUS is the transmit-time offset from the receive epoch in microseconds.
	TransmitOffsetUS int64
	// TransmitTimeJ2000S is the transmit epoch in seconds from J2000.
	TransmitTimeJ2000S float64
	// LOSUnit is the receiver-to-satellite line-of-sight unit vector in ECEF axes.
	LOSUnit [3]float64
	// SatellitePositionECEFM is the satellite ECEF position in metres.
	SatellitePositionECEFM [3]float64
	// SatelliteVelocityMPerS is the satellite velocity m per s in metres per second.
	SatelliteVelocityMPerS [3]float64
}

// PredictRequest describes one satellite prediction at a receiver ECEF
// position in metres and a receive epoch in J2000 seconds.
type PredictRequest struct {
	// SatelliteID is the GNSS satellite identifier for the prediction request.
	SatelliteID string
	// ReceiverECEF is the receiver position in ECEF metres.
	ReceiverECEF ECEF
	// TRxJ2000S is the receive epoch in seconds from J2000.
	TRxJ2000S float64
}

func fromNativeSample(value native.NativeEphemerisSampleRow) EphemerisSampleRow {
	return EphemerisSampleRow{SatelliteID: value.SatelliteID, EpochJ2000S: value.EpochJ2000S, Status: EphemerisSampleStatus(value.Status), PositionECEFM: value.Position, HasPosition: value.HasPosition, ClockS: value.ClockS, HasClock: value.HasClock}
}
func fromNativeState(value native.NativeObservableStateRow) ObservableStateRow {
	return ObservableStateRow{PositionECEFM: value.Position, ClockS: value.ClockS, HasClock: value.HasClock, ElementStatus: ObservableStateElementStatus(value.ElementStatus), ResultStatus: StatusCode(value.ResultStatus), Error: publicObservableRowError(value.Error)}
}
func fromNativePredicted(value native.NativePredictedObservables) PredictedObservables {
	return PredictedObservables{GeometricRangeM: value.GeometricRangeM, RangeRateMPerS: value.RangeRateMPerS, DopplerHz: value.DopplerHz, HasSatelliteClock: value.HasSatelliteClock, SatelliteClockS: value.SatelliteClockS, ElevationDeg: value.ElevationDeg, AzimuthDeg: value.AzimuthDeg, TransmitOffsetUS: value.TransmitOffsetUS, TransmitTimeJ2000S: value.TransmitTimeJ2000S, LOSUnit: value.LOSUnit, SatellitePositionECEFM: value.SatellitePosition, SatelliteVelocityMPerS: value.SatelliteVelocity}
}

// EphemerisSample samples broadcast states from startJ2000S through
// stopJ2000S at stepS, with all times expressed in J2000 seconds.
func (b *BroadcastEphemeris) EphemerisSample(satellites []string, startJ2000S, stopJ2000S, stepS float64) ([]EphemerisSampleRow, error) {
	if b == nil || b.handle == nil {
		return nil, ErrClosed
	}
	values, err := b.handle.EphemerisSample(satellites, startJ2000S, stopJ2000S, stepS)
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]EphemerisSampleRow, len(values))
	for i, value := range values {
		out[i] = fromNativeSample(value)
	}
	return out, nil
}

// ObservableState returns one broadcast ECEF position in metres, clock in
// seconds, and a presence flag at a J2000 epoch.
func (b *BroadcastEphemeris) ObservableState(satelliteID string, epochJ2000S float64) ([3]float64, float64, bool, error) {
	if b == nil || b.handle == nil {
		return [3]float64{}, 0, false, ErrClosed
	}
	position, clock, present, err := b.handle.ObservableState(satelliteID, epochJ2000S)
	return position, clock, present, publicError(err)
}

// ObservableStates evaluates the index-aligned satellite and J2000 epoch
// vectors through the broadcast state route.
func (b *BroadcastEphemeris) ObservableStates(satellites []string, epochsJ2000S []float64) ([]ObservableStateRow, error) {
	if b == nil || b.handle == nil {
		return nil, ErrClosed
	}
	values, err := b.handle.ObservableStates(satellites, epochsJ2000S)
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]ObservableStateRow, len(values))
	for i, value := range values {
		out[i] = fromNativeState(value)
	}
	return out, nil
}

// ObservableStatesShared evaluates one shared J2000 epoch for all satellites.
func (b *BroadcastEphemeris) ObservableStatesShared(satellites []string, epochJ2000S float64) ([]ObservableStateRow, error) {
	if b == nil || b.handle == nil {
		return nil, ErrClosed
	}
	values, err := b.handle.ObservableStatesShared(satellites, epochJ2000S)
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]ObservableStateRow, len(values))
	for i, value := range values {
		out[i] = fromNativeState(value)
	}
	return out, nil
}

// PredictObservables computes one satellite's geometric observables from an
// ECEF receiver position in metres at a J2000 receive epoch.
func (b *BroadcastEphemeris) PredictObservables(satelliteID string, receiver ECEF, epochJ2000S float64, options *ObservablesOptions) (PredictedObservables, error) {
	options = observablesOptionsDefaults.completePointer(options)
	if b == nil || b.handle == nil {
		return PredictedObservables{}, ErrClosed
	}
	var nativeOptions *native.NativeObservablesOptions
	if options != nil {
		nativeOptions = &native.NativeObservablesOptions{CarrierHz: options.CarrierHz, LightTime: options.LightTime, Sagnac: options.Sagnac}
	}
	value, err := b.handle.PredictObservables(satelliteID, [3]float64{receiver.X, receiver.Y, receiver.Z}, epochJ2000S, nativeOptions)
	return fromNativePredicted(value), publicError(err)
}

// PredictObservablesBatch computes detached results for multiple prediction
// requests. The boolean slice reports per-request presence.
func (b *BroadcastEphemeris) PredictObservablesBatch(requests []PredictRequest, options *ObservablesOptions) ([]PredictedObservables, []bool, error) {
	options = observablesOptionsDefaults.completePointer(options)
	if b == nil || b.handle == nil {
		return nil, nil, ErrClosed
	}
	nativeRequests := make([]native.NativePredictRequest, len(requests))
	for i, request := range requests {
		nativeRequests[i] = native.NativePredictRequest{SatelliteID: request.SatelliteID, ReceiverECEF: [3]float64{request.ReceiverECEF.X, request.ReceiverECEF.Y, request.ReceiverECEF.Z}, TRxJ2000S: request.TRxJ2000S}
	}
	var nativeOptions *native.NativeObservablesOptions
	if options != nil {
		nativeOptions = &native.NativeObservablesOptions{CarrierHz: options.CarrierHz, LightTime: options.LightTime, Sagnac: options.Sagnac}
	}
	values, ok, err := b.handle.PredictObservablesBatch(nativeRequests, nativeOptions)
	if err != nil {
		return nil, nil, publicError(err)
	}
	out := make([]PredictedObservables, len(values))
	for i, value := range values {
		out[i] = fromNativePredicted(value)
	}
	return out, append([]bool(nil), ok...), nil
}
