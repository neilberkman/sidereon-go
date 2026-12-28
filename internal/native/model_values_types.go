package native

// AtmosphereOptions has the switches of NRLMSISE-00.
type AtmosphereOptions struct {
	Switches               [24]int32
	AnomalousOxygenInTotal bool
}

// AtmosphereComposition has all values of NRLMSISE-00.
type AtmosphereComposition struct {
	Helium, Oxygen, NitrogenMolecules, OxygenMolecules, Argon, Hydrogen, Nitrogen, AnomalousOxygen float64
	MassDensity, ExosphericTemperatureK, TemperatureK                                              float64
}

// GeodesicEllipsoidProperties has the shape of an ellipsoid.
type GeodesicEllipsoidProperties struct {
	EquatorialRadiusM, PolarRadiusM, Flattening, TotalAreaM2 float64
}

// GeoidGridInfo has the extent and the spacing of a geoid grid.
type GeoidGridInfo struct {
	NLat, NLon                   int
	DLatDeg, DLonDeg             float64
	LatMinDeg, LonMinDeg         float64
	NodeLatMinDeg, NodeLonMinDeg float64
	NodeLatMaxDeg, NodeLonMaxDeg float64
	Registration                 uint32
	NoDataCount                  int
}

// AlmanacHealth is the decoded health of an almanac record.
type AlmanacHealth struct {
	Status                                       uint32
	AllSignalsHealthy                            bool
	HasGPS                                       bool
	GPSNavDataHealth, GPSSignalHealth            uint8
	GPSSatelliteAbsent                           bool
	HasQZSS                                      bool
	QZSSL1CA, QZSSL2C, QZSSL5, QZSSL1C, QZSSL1CB bool
}

// BroadcastIonosphereModel is one of two broadcast models.
type BroadcastIonosphereModel struct {
	Klobuchar      KlobucharSet
	GalileoPresent bool
	Galileo        [3]float64
}

// NativeSignalComponent is a part of a signal with its share of the power.
type NativeSignalComponent struct {
	Weight     float64
	Modulation NativeSignalModulation
}
