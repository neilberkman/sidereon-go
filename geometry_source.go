package sidereon

import (
	"fmt"
	"runtime"

	"sidereon.dev/go/v4/internal/native"
)

// GeometrySeriesWindow holds the sampled times of a series: from StartJ2000S on in
// steps of StepS, and EndJ2000S itself. A window that ends before it starts is refused;
// equal ends are one time.
type GeometrySeriesWindow struct {
	// StartJ2000S is the first time of reception in seconds past J2000.
	StartJ2000S float64
	// EndJ2000S is the last time of reception in seconds past J2000.
	EndJ2000S float64
	// StepS is the distance of the samples in seconds, at least 1.
	StepS uint64
	// MaxSamples is the largest number of samples, the end included. A longer window is
	// refused. Zero takes the engine's number, see NewGeometrySeriesWindow.
	MaxSamples uint64
}

// NewGeometrySeriesWindow returns a window with the engine's largest number of samples.
func NewGeometrySeriesWindow(startJ2000S, endJ2000S float64, stepS uint64) (GeometrySeriesWindow, error) {
	v, err := native.GeometrySeriesWindowInit(startJ2000S, endJ2000S, stepS)
	return GeometrySeriesWindow(v), publicError(err)
}

// GeometrySelection tells which satellites a geometry call looks for. The zero value
// takes all satellites of the source.
type GeometrySelection struct {
	// Satellites lists the satellites, such as "G05". Nil takes all of the source; a
	// source with a function cannot list its satellites and needs them here. An empty
	// list and a satellite stated twice are refused.
	Satellites []string
	// Systems lists the constellations to keep. Nil keeps every one; an empty list is
	// refused.
	Systems []GNSSSystem
}

func (selection GeometrySelection) native() ([]string, []uint32, error) {
	if err := refuseEmpty("Satellites", selection.Satellites); err != nil {
		return nil, nil, err
	}
	systems, err := geometrySystems(selection.Systems)
	return selection.Satellites, systems, err
}

func vectorOfECEF(position ECEF) [3]float64 { return [3]float64{position.X, position.Y, position.Z} }

// GeometryVisibleSatellites lists the satellites above the elevation mask at one time
// over any ephemeris source.
func GeometryVisibleSatellites(source EphemerisSource, receiver ECEF, epochJ2000S, elevationMaskDeg float64, selection GeometrySelection) ([]GeometryVisible, error) {
	src, err := nativeSource(source)
	if err != nil {
		return nil, err
	}
	satellites, systems, err := selection.native()
	if err != nil {
		return nil, err
	}
	values, err := native.GeometryVisibleSatellites(src, satellites, vectorOfECEF(receiver), epochJ2000S, elevationMaskDeg, systems)
	if err != nil {
		return nil, publicError(err)
	}
	result := make([]GeometryVisible, len(values))
	for i, value := range values {
		result[i] = GeometryVisible{Satellite: value.Satellite, ElevationDeg: value.ElevationDeg, AzimuthDeg: value.AzimuthDeg}
	}
	return result, nil
}

// GeometryVisibilitySeries counts the visible satellites at each time of a window over
// any ephemeris source.
func GeometryVisibilitySeries(source EphemerisSource, receiver ECEF, window GeometrySeriesWindow, elevationMaskDeg float64, selection GeometrySelection) ([]VisibilitySeriesPoint, error) {
	src, err := nativeSource(source)
	if err != nil {
		return nil, err
	}
	satellites, systems, err := selection.native()
	if err != nil {
		return nil, err
	}
	values, err := native.GeometryVisibilitySeries(src, satellites, vectorOfECEF(receiver), native.GeometrySeriesWindow(window), elevationMaskDeg, systems)
	if err != nil {
		return nil, publicError(err)
	}
	result := make([]VisibilitySeriesPoint, len(values))
	for i, value := range values {
		result[i] = VisibilitySeriesPoint{StepIndex: value.StepIndex, Visible: value.Visible}
	}
	return result, nil
}

// GeometryPasses finds the passes in a window from the elevations at its times over any
// ephemeris source.
func GeometryPasses(source EphemerisSource, receiver ECEF, window GeometrySeriesWindow, elevationMaskDeg float64, selection GeometrySelection) ([]VisibilityPass, error) {
	src, err := nativeSource(source)
	if err != nil {
		return nil, err
	}
	satellites, systems, err := selection.native()
	if err != nil {
		return nil, err
	}
	values, err := native.GeometryPasses(src, satellites, vectorOfECEF(receiver), native.GeometrySeriesWindow(window), elevationMaskDeg, systems)
	if err != nil {
		return nil, publicError(err)
	}
	result := make([]VisibilityPass, len(values))
	for i, value := range values {
		result[i] = VisibilityPass{Satellite: value.Satellite, RiseStepIndex: value.RiseStepIndex, SetStepIndex: value.SetStepIndex, PeakElevation: value.PeakElevation, PeakStepIndex: value.PeakStepIndex}
	}
	return result, nil
}

// DOPWeighting tells how the rows of a DOP are weighted.
type DOPWeighting uint32

const (
	// DOPWeightingUnit weights all satellites alike.
	DOPWeightingUnit DOPWeighting = DOPWeighting(native.DopWeightingUnitValue)
	// DOPWeightingElevation weights by the squared sine of the elevation.
	DOPWeightingElevation DOPWeighting = DOPWeighting(native.DopWeightingElevationValue)
)

// GeometryDOPOptions tells which satellites a DOP is formed of, and how.
type GeometryDOPOptions struct {
	// ElevationMaskDeg is the smallest elevation in degrees. Zero has the engine's
	// default unless HasElevationMaskDeg states it.
	ElevationMaskDeg float64
	// HasElevationMaskDeg states ElevationMaskDeg when it is zero.
	HasElevationMaskDeg bool
	// Weighting weights the rows.
	Weighting DOPWeighting
	// LightTime corrects the line of sight for light time and Earth rotation.
	LightTime bool
	// Selection holds the satellites to look for. It is refused beside Satellites.
	Selection GeometrySelection
	// Satellites lists the satellites to form the DOP of, each as far as it is above
	// the horizon and the mask. Nil takes the visible ones of Selection.
	Satellites []string
}

// DefaultGeometryDOPOptions returns the engine's defaults.
func DefaultGeometryDOPOptions() (GeometryDOPOptions, error) {
	v, err := native.GeometryDopOptionsInit()
	return GeometryDOPOptions{ElevationMaskDeg: v.ElevationMaskDeg, HasElevationMaskDeg: true, Weighting: DOPWeighting(v.Weighting), LightTime: v.LightTime}, publicError(err)
}

func nativeGeometryDOPOptions(options *GeometryDOPOptions) (native.GeometryDopOptions, error) {
	if options == nil {
		options = &GeometryDOPOptions{}
	}
	if err := checkModes(anyUse, options); err != nil {
		return native.GeometryDopOptions{}, err
	}
	options = geometryDOPOptionsDefaults.completePointer(options)
	if options.Weighting > DOPWeightingElevation {
		return native.GeometryDopOptions{}, invalidArgument("invalid DOP weighting")
	}
	if err := refuseEmpty("GeometryDOPOptions.Satellites", options.Satellites); err != nil {
		return native.GeometryDopOptions{}, err
	}
	satellites, systems, err := options.Selection.native()
	return native.GeometryDopOptions{
		ElevationMaskDeg: options.ElevationMaskDeg, Weighting: uint32(options.Weighting), LightTime: options.LightTime,
		ScanSatellites: satellites, Systems: systems, Satellites: options.Satellites,
	}, err
}

// GeometryDOPPoint is the DOP at one time.
type GeometryDOPPoint struct {
	// StepIndex is the zero-based index of the time from the start of the window.
	StepIndex int
	// DOP holds the DOP values.
	DOP DOP
	// Satellites lists the satellites that contributed.
	Satellites []string
	// SystemTDOPs holds the time DOP of each constellation. It is empty where the DOP was
	// formed with one receiver clock for all.
	SystemTDOPs []SPPSystemTDOP
}

func publicDOPPoint(value native.GeometryDopPoint) GeometryDOPPoint {
	out := GeometryDOPPoint{StepIndex: value.StepIndex, DOP: DOP(value.DOP), Satellites: value.Satellites}
	for _, clock := range value.SystemTDOPs {
		out.SystemTDOPs = append(out.SystemTDOPs, SPPSystemTDOP{System: GNSSSystem(clock.System), TDOP: clock.TDOP})
	}
	return out
}

// GeometryDOPAt forms the DOP of a receiver at one time over any ephemeris source. Nil
// options take the engine's defaults. Fewer than four usable satellites, or a geometry
// without a DOP, return StatusSolve.
func GeometryDOPAt(source EphemerisSource, receiver ECEF, epochJ2000S float64, options *GeometryDOPOptions) (GeometryDOPPoint, error) {
	src, err := nativeSource(source)
	if err != nil {
		return GeometryDOPPoint{}, err
	}
	opt, err := nativeGeometryDOPOptions(options)
	if err != nil {
		return GeometryDOPPoint{}, err
	}
	points, err := native.GeometryDopAt(src, vectorOfECEF(receiver), epochJ2000S, opt)
	if err != nil {
		return GeometryDOPPoint{}, publicError(err)
	}
	if len(points) != 1 {
		return GeometryDOPPoint{}, fmt.Errorf("sidereon: %d DOP results for one time", len(points))
	}
	return publicDOPPoint(points[0]), nil
}

// GeometryDOPSeries forms the DOP at each time of a window over any ephemeris source. A
// time without a DOP has no entry; StepIndex tells the time of an entry.
func GeometryDOPSeries(source EphemerisSource, receiver ECEF, window GeometrySeriesWindow, options *GeometryDOPOptions) ([]GeometryDOPPoint, error) {
	src, err := nativeSource(source)
	if err != nil {
		return nil, err
	}
	opt, err := nativeGeometryDOPOptions(options)
	if err != nil {
		return nil, err
	}
	points, err := native.GeometryDopSeries(src, vectorOfECEF(receiver), native.GeometrySeriesWindow(window), opt)
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]GeometryDOPPoint, len(points))
	for i, point := range points {
		out[i] = publicDOPPoint(point)
	}
	return out, nil
}

// SagnacRangeM returns the distance of a satellite and a receiver with the first-order
// Earth rotation term, in metres. rotationRateRadPerS and speedOfLightMPerS are nil for
// the WGS 84 rotation rate and the speed of light.
func SagnacRangeM(satellite, receiver ECEF, rotationRateRadPerS, speedOfLightMPerS *float64) (float64, error) {
	v, err := native.SagnacRange(vectorOfECEF(satellite), vectorOfECEF(receiver), rotationRateRadPerS, speedOfLightMPerS)
	return v, publicError(err)
}

// SagnacRotateECEFM turns a satellite position from the Earth-fixed frame of the
// transmission into the one of the reception, by the angle that Earth rotates in
// signalFlightTimeS. rotationRateRadPerS is nil for the WGS 84 rotation rate.
func SagnacRotateECEFM(position ECEF, signalFlightTimeS float64, rotationRateRadPerS *float64) (ECEF, error) {
	v, err := native.SagnacRotate(vectorOfECEF(position), signalFlightTimeS, rotationRateRadPerS)
	return ECEF{X: v[0], Y: v[1], Z: v[2]}, publicError(err)
}

// ObservableStates evaluates each satellite at its own time over any ephemeris source.
// satellites and epochsJ2000S have the same length. A row that fails has its status and
// error; the other rows are valid.
func ObservableStates(source EphemerisSource, satellites []string, epochsJ2000S []float64) ([]ObservableStateRow, error) {
	return observableStates(source, satellites, epochsJ2000S, false)
}

// ObservableStatesShared is ObservableStates with one time for all satellites.
func ObservableStatesShared(source EphemerisSource, satellites []string, epochJ2000S float64) ([]ObservableStateRow, error) {
	return observableStates(source, satellites, []float64{epochJ2000S}, true)
}

func observableStates(source EphemerisSource, satellites []string, epochs []float64, shared bool) ([]ObservableStateRow, error) {
	src, err := nativeSource(source)
	if err != nil {
		return nil, err
	}
	values, err := native.SourceObservableStates(src, satellites, epochs, shared)
	if err != nil {
		return nil, publicError(err)
	}
	return publicObservableStates(values), nil
}

// EmissionMediaBatch evaluates satellites at their times of transmission, in seconds
// past J2000, with their clocks and the delays of the atmosphere, over any ephemeris
// source. satellites and epochsJ2000S have the same length. Nil options apply no delays.
func EmissionMediaBatch(source EphemerisSource, satellites []string, epochsJ2000S []float64, receiver ECEF, options *EmissionMediaOptions) ([]EmissionMediaRow, error) {
	src, err := nativeSource(source)
	if err != nil {
		return nil, err
	}
	opt, err := nativeEmissionMediaOptions(options)
	if err != nil {
		return nil, err
	}
	values, err := native.SourceEmissionMediaBatch(src, satellites, epochsJ2000S, vectorOfECEF(receiver), opt)
	if options != nil {
		runtime.KeepAlive(options.IONEX)
	}
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]EmissionMediaRow, len(values))
	for i, value := range values {
		out[i] = fromNativeEmissionMedia(value)
	}
	return out, nil
}

// ObservableMediaCorrections evaluates the delays of the atmosphere for a direction at a
// time of reception, in seconds past J2000. Both are zero with nil options.
// MinElevationEnabled belongs to batches and is refused.
func ObservableMediaCorrections(receiver Geodetic, elevationRad, azimuthRad, tRxJ2000S float64, options *EmissionMediaOptions) (AppliedMediaCorrections, error) {
	opt, err := nativeEmissionMediaOptions(options)
	if err != nil {
		return AppliedMediaCorrections{}, err
	}
	v, err := native.ObservableMediaCorrections(native.Geodetic(receiver), elevationRad, azimuthRad, tRxJ2000S, opt)
	if options != nil {
		runtime.KeepAlive(options.IONEX)
	}
	return AppliedMediaCorrections(v), publicError(err)
}

// PredictRanges predicts the geometric ranges of many requests over any ephemeris source.
// Nil options take the engine's defaults; a stated CarrierHz is refused, because a range
// has no Doppler shift. extrapolate also predicts from an interpolated product where
// reception and transmission both lie outside the records of the satellite, which is
// refused otherwise.
func PredictRanges(source EphemerisSource, requests []PredictRequest, options *ObservablesOptions, extrapolate bool) ([]RangePrediction, error) {
	if err := checkModes(rangePrediction, options); err != nil {
		return nil, err
	}
	options = observablesOptionsDefaults.completePointer(options)
	src, err := nativeSource(source)
	if err != nil {
		return nil, err
	}
	var opt *native.NativeObservablesOptions
	if options != nil {
		opt = &native.NativeObservablesOptions{CarrierHz: options.CarrierHz, LightTime: options.LightTime, Sagnac: options.Sagnac}
	}
	values, err := native.SourcePredictRanges(src, nativePredictRequests(requests), opt, extrapolate)
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]RangePrediction, len(values))
	for i, value := range values {
		out[i] = RangePrediction(value)
	}
	return out, nil
}

// MediaRangePrediction is a predicted range with the delays of the atmosphere.
type MediaRangePrediction struct {
	// Prediction is the prediction from the geometry alone.
	Prediction RangePrediction
	// RangeM is the geometric range with the delays in metres.
	RangeM float64
	// Media holds the delays.
	Media AppliedMediaCorrections
}

// PredictRangesWithMedia is PredictRanges with the delays of the atmosphere. The first
// request that fails fails the call.
func PredictRangesWithMedia(source EphemerisSource, requests []PredictRequest, options *MediaPredictOptions, extrapolate bool) ([]MediaRangePrediction, error) {
	src, err := nativeSource(source)
	if err != nil {
		return nil, err
	}
	opt, err := nativeMediaPredictOptions(options)
	if err != nil {
		return nil, err
	}
	values, err := native.SourcePredictRangesWithMedia(src, nativePredictRequests(requests), opt, extrapolate)
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]MediaRangePrediction, len(values))
	for i, value := range values {
		out[i] = MediaRangePrediction{Prediction: RangePrediction(value.Prediction), RangeM: value.RangeM, Media: AppliedMediaCorrections(value.Media)}
	}
	return out, nil
}

// PseudorangeTransmit is the transmission of a measured pseudorange as the position
// solves place it: the satellite clock is read at ClockEpochJ2000S, and the transmission
// is that time less the clock.
type PseudorangeTransmit struct {
	// ClockEpochJ2000S is the reception less the pseudorange over the speed of light, in
	// seconds past J2000.
	ClockEpochJ2000S float64
	// TransmitTimeJ2000S is the transmission in seconds past J2000.
	TransmitTimeJ2000S float64
	// SignalFlightTimeS is the reception less the transmission in seconds. It holds the
	// offsets of both clocks.
	SignalFlightTimeS float64
	// TransmitOffsetUS is SignalFlightTimeS in whole microseconds, for display.
	TransmitOffsetUS int64
	// HasClock reports whether ClockS is present.
	HasClock bool
	// ClockS is the satellite clock offset at the transmission in seconds.
	ClockS float64
	// PositionECEFM is the satellite position in the Earth-fixed frame of the
	// transmission, not rotated, in metres.
	PositionECEFM [3]float64
	// VelocityECEFMPerS is the satellite velocity in the same frame in metres per second.
	VelocityECEFMPerS [3]float64
	// GeometricRangeM is the distance to the receiver in metres, with the first-order
	// Earth rotation term where it was asked for.
	GeometricRangeM float64
	// LOSUnit is the unit vector from the receiver to the satellite.
	LOSUnit [3]float64
	// ElevationDeg is the elevation in degrees.
	ElevationDeg float64
	// AzimuthDeg is the azimuth in degrees.
	AzimuthDeg float64
}

// PseudorangeTransmitState places the transmission of a measured pseudorange and
// evaluates the satellite there, over any ephemeris source. A pseudorange that is not a
// positive number is refused; a satellite without a clock or a state returns StatusSolve.
func PseudorangeTransmitState(source EphemerisSource, satellite string, receiver ECEF, tRxJ2000S, pseudorangeM float64, sagnac bool) (PseudorangeTransmit, error) {
	src, err := nativeSource(source)
	if err != nil {
		return PseudorangeTransmit{}, err
	}
	v, err := native.SourcePseudorangeTransmitState(src, satellite, vectorOfECEF(receiver), tRxJ2000S, pseudorangeM, sagnac)
	if err != nil {
		return PseudorangeTransmit{}, publicError(err)
	}
	return PseudorangeTransmit{
		ClockEpochJ2000S: v.ClockEpochJ2000S, TransmitTimeJ2000S: v.TransmitTimeJ2000S, SignalFlightTimeS: v.SignalFlightTimeS,
		TransmitOffsetUS: v.TransmitOffsetUS, HasClock: v.HasClock, ClockS: v.ClockS,
		PositionECEFM: v.PositionECEFM, VelocityECEFMPerS: v.VelocityMS, GeometricRangeM: v.GeometricRangeM,
		LOSUnit: v.LOSUnit, ElevationDeg: v.ElevationDeg, AzimuthDeg: v.AzimuthDeg,
	}, nil
}
