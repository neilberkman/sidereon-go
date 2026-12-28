package sidereon

import "sidereon.dev/go/v4/internal/native"

// AtmosphereLocalSolarTime returns the local apparent solar time in hours, from 0 to below
// 24, that NRLMSISE00 takes when none is stated: second / 3600 + longitudeDeg / 15.
func AtmosphereLocalSolarTime(second, longitudeDeg float64) (float64, error) {
	value, err := native.AtmosphereLocalSolarTime(second, longitudeDeg)
	return value, publicError(err)
}

// AtmosphereOptions has the switches of the NRLMSISE-00 model.
//
// A zero in a field without a flag counts as not stated: the engine's default applies.
type AtmosphereOptions struct {
	// Switches are those of the model. The first is 1 for metres and kilograms and 0 for
	// centimetres and grams. The others turn a variation off with 0 and on with 1; 2 keeps
	// only its cross terms. In their order: F10.7, time independent, symmetrical annual,
	// symmetrical semiannual, asymmetrical annual, asymmetrical semiannual, diurnal,
	// semidiurnal, daily Ap, all UT and longitude effects, longitudinal, UT and mixed UT
	// with longitude, mixed Ap with UT and longitude, terdiurnal, departures from diffusive
	// equilibrium, and the temperatures and densities TINF, TLB, TN1, S, TN2, NLB, TN3 and
	// the turbopause. The ninth, at index 9, is -1 for an input with HasApArray.
	Switches [24]int32
	// HasSwitches reports that Switches are stated, also when all are zero.
	HasSwitches bool
	// AnomalousOxygenInTotal puts the anomalous oxygen, which counts for the drag above
	// 500 km, into the total mass density.
	AnomalousOxygenInTotal bool
	// HasAnomalousOxygenInTotal reports that AnomalousOxygenInTotal is stated, also when
	// it is false. Otherwise the engine's default applies.
	HasAnomalousOxygenInTotal bool
}

// DefaultAtmosphereOptions returns the options of NRLMSISE00: metres and kilograms, all
// variations on and the anomalous oxygen in the total.
func DefaultAtmosphereOptions() (AtmosphereOptions, error) {
	value, err := native.AtmosphereOptionsDefault()
	if err != nil {
		return AtmosphereOptions{}, publicError(err)
	}
	return AtmosphereOptions{Switches: value.Switches, HasSwitches: true, AnomalousOxygenInTotal: value.AnomalousOxygenInTotal, HasAnomalousOxygenInTotal: true}, nil
}

// AtmosphereComposition has all values of NRLMSISE-00. Densities are per cubic metre and in
// kilograms per cubic metre, or per cubic centimetre and in grams per cubic centimetre
// with the first switch 0.
type AtmosphereComposition struct {
	// Helium, Oxygen and the others are number densities; Oxygen and Nitrogen are atomic.
	Helium, Oxygen, NitrogenMolecules, OxygenMolecules, Argon, Hydrogen, Nitrogen, AnomalousOxygen float64
	// MassDensity is the total mass density.
	MassDensity float64
	// ExosphericTemperatureK and TemperatureK are the temperatures of the exosphere and at
	// the altitude in kelvin.
	ExosphericTemperatureK, TemperatureK float64
}

// NRLMSISE00Detailed is NRLMSISE00 with the density of each species, the temperature of the
// exosphere and own switches of the model. Nil options are those of NRLMSISE00 for either
// kind of Ap; stated ones have to agree with HasApArray in the ninth switch.
func NRLMSISE00Detailed(input AtmosphereInput, options *AtmosphereOptions) (AtmosphereComposition, error) {
	options = atmosphereOptionsDefaults.completePointer(options)
	var stated *native.AtmosphereOptions
	if options != nil {
		stated = &native.AtmosphereOptions{Switches: options.Switches, AnomalousOxygenInTotal: options.AnomalousOxygenInTotal}
	}
	value, err := native.AtmosphereNRLMSISE00Detailed(atmosphereInputToNative(input), stated)
	return AtmosphereComposition(value), publicError(err)
}

// GeodesicEllipsoidProperties has the shape of an ellipsoid of revolution.
type GeodesicEllipsoidProperties struct {
	// EquatorialRadiusM and PolarRadiusM are the radii in metres.
	EquatorialRadiusM, PolarRadiusM float64
	// Flattening is 1 minus the polar over the equatorial radius.
	Flattening float64
	// TotalAreaM2 is the area of the surface in square metres.
	TotalAreaM2 float64
}

// GeodesicEllipsoidPropertiesOf returns the shape of an ellipsoid; nil is WGS84.
func GeodesicEllipsoidPropertiesOf(ellipsoid *GeodesicEllipsoid) (GeodesicEllipsoidProperties, error) {
	var handle *native.GeodesicEllipsoid
	if ellipsoid != nil {
		if handle = ellipsoid.native; handle == nil {
			return GeodesicEllipsoidProperties{}, ErrClosed
		}
	}
	value, err := native.GeodesicEllipsoidPropertiesOf(handle)
	return GeodesicEllipsoidProperties(value), publicError(err)
}

// NewGRS80GeodesicEllipsoid returns the GRS80 ellipsoid.
func NewGRS80GeodesicEllipsoid() (*GeodesicEllipsoid, error) {
	handle, err := native.NewGRS80GeodesicEllipsoid()
	if err != nil {
		return nil, publicError(err)
	}
	return &GeodesicEllipsoid{native: handle}, nil
}

// EdgeCount returns the number of edges of the fence, which is that of its vertices.
func (f *Geofence) EdgeCount() (int, error) {
	if f == nil || f.native == nil {
		return 0, ErrClosed
	}
	value, err := f.native.EdgeCount()
	return value, publicError(err)
}

// Vertices returns the vertices of the fence.
func (f *Geofence) Vertices() ([]Geodetic, error) {
	if f == nil || f.native == nil {
		return nil, ErrClosed
	}
	values, err := f.native.Vertices()
	return orbitMap(values, func(value native.Geodetic) Geodetic { return Geodetic(value) }), publicError(err)
}

// PlanarFastPathApplies tells whether DistancePlanarFast has a value at a position: the
// fence and the position have to lie in a small region.
func (f *Geofence) PlanarFastPathApplies(position Geodetic) (bool, error) {
	if f == nil || f.native == nil {
		return false, ErrClosed
	}
	value, err := f.native.PlanarFastPathApplies(nativeGeodetic(position))
	return value, publicError(err)
}

// DistancePlanarFast returns the signed distance to the boundary in metres from a plane at
// the fence, with straight lines between the vertices, positive inside. The second result
// is false where the plane does not apply. DistanceToBoundary follows the geodesic edges.
func (f *Geofence) DistancePlanarFast(position Geodetic) (float64, bool, GeofenceErrorKind, error) {
	if f == nil || f.native == nil {
		return 0, false, 0, ErrClosed
	}
	value, present, detail, err := f.native.DistancePlanarFast(nativeGeodetic(position))
	return value, present, GeofenceErrorKind(detail), publicError(err)
}

// Crossings returns the samples at which a track without position uncertainty enters or
// leaves the fence. The first sample is no crossing. InsideProbability is 1 after an entry
// and 0 after an exit.
func (f *Geofence) Crossings(positions []Geodetic) ([]GeofenceCrossingEvent, GeofenceErrorKind, error) {
	if f == nil || f.native == nil {
		return nil, 0, ErrClosed
	}
	values, detail, err := f.native.Crossings(orbitMap(positions, nativeGeodetic))
	return geofenceEvents(values), GeofenceErrorKind(detail), publicError(err)
}

// CoarseOrthometricHeight returns the height above mean sea level in metres from a height
// above the ellipsoid with the coarse built-in grid. OrthometricHeight takes the finer one.
func CoarseOrthometricHeight(ellipsoidalHeightM, latitudeRad, longitudeRad float64) (float64, error) {
	value, err := native.CoarseOrthometricHeight(ellipsoidalHeightM, latitudeRad, longitudeRad)
	return value, publicError(err)
}

// CoarseEllipsoidalHeight returns the height above the ellipsoid in metres from a height
// above mean sea level with the coarse built-in grid. EllipsoidalHeight takes the finer one.
func CoarseEllipsoidalHeight(orthometricHeightM, latitudeRad, longitudeRad float64) (float64, error) {
	value, err := native.CoarseEllipsoidalHeight(orthometricHeightM, latitudeRad, longitudeRad)
	return value, publicError(err)
}

// GeoidGridInfo has the extent and the spacing of a geoid grid in degrees.
type GeoidGridInfo struct {
	// NLat and NLon are the numbers of rows, from south to north, and of columns, from
	// west to east.
	NLat, NLon int
	// DLatDeg and DLonDeg are the distances between two rows and two columns.
	DLatDeg, DLonDeg float64
	// LatMinDeg and LonMinDeg are the stated origin: the first row and column, or the
	// southern and western edges of their cells.
	LatMinDeg, LonMinDeg float64
	// NodeLatMinDeg and NodeLonMinDeg are the place of the first sample.
	NodeLatMinDeg, NodeLonMinDeg float64
	// NodeLatMaxDeg and NodeLonMaxDeg are the place of the last sample.
	NodeLatMaxDeg, NodeLonMaxDeg float64
	// Registration tells whether the origin is that of nodes or of cells.
	Registration GeoidGridRegistration
	// NoDataCount is the number of samples without a value.
	NoDataCount int
}

// Info returns the extent and the spacing of the grid.
func (g *GeoidGrid) Info() (GeoidGridInfo, error) {
	if g == nil || g.native == nil {
		return GeoidGridInfo{}, ErrClosed
	}
	value, err := g.native.Info()
	return GeoidGridInfo{
		NLat: value.NLat, NLon: value.NLon, DLatDeg: value.DLatDeg, DLonDeg: value.DLonDeg, LatMinDeg: value.LatMinDeg, LonMinDeg: value.LonMinDeg,
		NodeLatMinDeg: value.NodeLatMinDeg, NodeLonMinDeg: value.NodeLonMinDeg, NodeLatMaxDeg: value.NodeLatMaxDeg, NodeLonMaxDeg: value.NodeLonMaxDeg,
		Registration: GeoidGridRegistration(value.Registration), NoDataCount: value.NoDataCount,
	}, publicError(err)
}

// Sample returns one sample of the grid in metres. The second result is false for a sample
// without a value; a row or a column outside the grid is refused.
func (g *GeoidGrid) Sample(row, column int) (float64, bool, error) {
	if g == nil || g.native == nil {
		return 0, false, ErrClosed
	}
	value, present, err := g.native.Sample(row, column)
	return value, present, publicError(err)
}

// AlmanacHealthStatus is the health of an almanac record as a whole.
type AlmanacHealthStatus uint32

const (
	// AlmanacHealthy has good navigation data and signals.
	AlmanacHealthy AlmanacHealthStatus = AlmanacHealthStatus(native.AlmanacHealthyValue)
	// AlmanacPartiallyHealthy has healthy signals and others.
	AlmanacPartiallyHealthy AlmanacHealthStatus = AlmanacHealthStatus(native.AlmanacPartiallyHealthyValue)
	// AlmanacUnhealthy is unhealthy, out of service or absent.
	AlmanacUnhealthy AlmanacHealthStatus = AlmanacHealthStatus(native.AlmanacUnhealthyValue)
)

// GPSAlmanacHealth has the two parts of the health of a GPS record.
type GPSAlmanacHealth struct {
	// NavData is the state of the navigation data and Signals that of the signals, 0 for
	// good.
	NavData, Signals uint8
	// SatelliteAbsent marks a satellite that does not exist.
	SatelliteAbsent bool
}

// QZSSAlmanacHealth tells which signals of a QZSS record are healthy.
type QZSSAlmanacHealth struct {
	// L1CA, L2C, L5, L1C and L1CB are true for a healthy signal.
	L1CA, L2C, L5, L1C, L1CB bool
}

// AlmanacHealth is the health of an almanac record, decoded for its system.
type AlmanacHealth struct {
	// Status is the health as a whole.
	Status AlmanacHealthStatus
	// AllSignalsHealthy is true for a health of zero.
	AllSignalsHealthy bool
	// GPS is nil for a record of another system.
	GPS *GPSAlmanacHealth
	// QZSS is nil for a record of another system.
	QZSS *QZSSAlmanacHealth
}

// DecodedHealth decodes Health. That of GPS has a part for the navigation data and one for
// the signals; that of QZSS has one bit for each signal. For the other systems only zero
// is healthy.
func (record GNSSAlmanacRecord) DecodedHealth() (AlmanacHealth, error) {
	value, err := nativeGNSSAlmanacRecord(record).DecodedHealth()
	if err != nil {
		return AlmanacHealth{}, publicError(err)
	}
	health := AlmanacHealth{Status: AlmanacHealthStatus(value.Status), AllSignalsHealthy: value.AllSignalsHealthy}
	if value.HasGPS {
		health.GPS = &GPSAlmanacHealth{NavData: value.GPSNavDataHealth, Signals: value.GPSSignalHealth, SatelliteAbsent: value.GPSSatelliteAbsent}
	}
	if value.HasQZSS {
		health.QZSS = &QZSSAlmanacHealth{L1CA: value.QZSSL1CA, L2C: value.QZSSL2C, L5: value.QZSSL5, L1C: value.QZSSL1C, L1CB: value.QZSSL1CB}
	}
	return health, nil
}

// TOAInstant returns the time of applicability: BeiDou time for BeiDou and GPS time for the
// other systems.
func (record GNSSAlmanacRecord) TOAInstant() (ClockEpoch, error) {
	value, err := nativeGNSSAlmanacRecord(record).TOAInstant()
	return publicClockEpoch(value), publicError(err)
}

// BroadcastIonosphereModel is a broadcast model of the ionosphere: exactly one of its
// fields is set.
type BroadcastIonosphereModel struct {
	// Klobuchar takes the model of GPS. Eight zeros stand for the coefficients of
	// 2004-01-01, as in KlobucharNative.
	Klobuchar *KlobucharCoeffs
	// Galileo takes the compact model of Galileo.
	Galileo *GalileoNeQuickCoeffs
}

// BroadcastIonosphereDelayM returns the ionosphere delay of a signal in metres. The epoch is
// converted to the time that the model takes, so that one instant has one delay in every
// time scale: state it in the scale it is in.
func BroadcastIonosphereDelayM(receiver Geodetic, elevationRad, azimuthRad float64, epoch ClockEpoch, frequencyHz float64, model BroadcastIonosphereModel) (float64, error) {
	var sets native.BroadcastIonosphereModel
	if model.Klobuchar != nil {
		sets.Klobuchar = native.KlobucharSet{Present: true, Alpha: model.Klobuchar.Alpha, Beta: model.Klobuchar.Beta}
	}
	if model.Galileo != nil {
		sets.GalileoPresent, sets.Galileo = true, [3]float64{model.Galileo.AI0, model.Galileo.AI1, model.Galileo.AI2}
	}
	value, err := native.BroadcastIonosphereDelayM(nativeGeodetic(receiver), elevationRad, azimuthRad, nativeClockEpoch(epoch), frequencyHz, sets)
	return value, publicError(err)
}

// GalileoEffectiveIonisationLevel returns the effective ionisation level that the Galileo
// coefficients give at a modified dip latitude in degrees, kept from 0 to 400. Three zeros
// give 63.7.
func GalileoEffectiveIonisationLevel(coefficients GalileoNeQuickCoeffs, modifiedDipLatitudeDeg float64) (float64, error) {
	value, err := native.GalileoEffectiveIonisationLevel(coefficients.AI0, coefficients.AI1, coefficients.AI2, modifiedDipLatitudeDeg)
	return value, publicError(err)
}

// SiderealPeriodicityStrengthWithSampleInterval is SiderealPeriodicityStrength for samples
// of a stated interval in seconds.
func SiderealPeriodicityStrengthWithSampleInterval(series, candidatePeriodsS []float64, sampleIntervalS float64) ([]SiderealPeriodicityScore, error) {
	values, err := native.SiderealPeriodicityStrengthWithSampleInterval(series, candidatePeriodsS, sampleIntervalS)
	return orbitMap(values, func(value native.SiderealPeriodicityStrengthValue) SiderealPeriodicityScore {
		return SiderealPeriodicityScore(value)
	}), publicError(err)
}

// SignalComponent is one part of a signal: a modulation and its share of the power.
type SignalComponent struct {
	// Weight is the share of the power, above 0. The shares of a signal add up to 1.
	Weight float64
	// Modulation is the modulation of the part.
	Modulation SignalModulation
}

func nativeSignalComponents(components []SignalComponent) []native.NativeSignalComponent {
	return orbitMap(components, func(value SignalComponent) native.NativeSignalComponent {
		return native.NativeSignalComponent{Weight: value.Weight, Modulation: nativeModulation(value.Modulation)}
	})
}

// WeightedPSDHz returns the power spectral density in 1/Hz of a signal of several parts at
// an offset in hertz, for a power of 1.
func WeightedPSDHz(components []SignalComponent, offsetHz float64) (float64, error) {
	value, err := native.SignalWeightedPSDHz(nativeSignalComponents(components), offsetHz)
	return value, publicError(err)
}

// WeightedCodeRateHz returns the code rate in hertz of a signal of several parts. Parts of
// different rates are refused.
func WeightedCodeRateHz(components []SignalComponent) (float64, error) {
	value, err := native.SignalWeightedCodeRateHz(nativeSignalComponents(components))
	return value, publicError(err)
}

// WeightedAutocorrelation returns the autocorrelation of a signal of several parts at a
// delay in seconds, behind a receiver filter of a two-sided bandwidth in hertz. It is 1 at
// no delay. A signal of one kind of modulation is one part of weight 1.
func WeightedAutocorrelation(components []SignalComponent, delayS, receiverBandwidthHz float64) (float64, error) {
	value, err := native.SignalWeightedAutocorrelation(nativeSignalComponents(components), delayS, receiverBandwidthHz)
	return value, publicError(err)
}

// SignalReplicaWithLimit is SignalReplica of at most maxSamples samples; more in
// options.NumSamples are refused.
func SignalReplicaWithLimit(prn int64, options ReplicaOptions, maxSamples uint64) ([]int8, error) {
	options = replicaOptionsDefaults.complete(options)
	value, err := native.SignalReplicaWithLimit(prn, native.NativeReplicaOptions(options), maxSamples)
	return value, publicError(err)
}
