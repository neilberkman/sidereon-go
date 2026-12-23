package sidereon

import "sidereon.dev/go/v4/internal/native"

// Chi2InvAccurate returns the inverse chi-square CDF with compensated extreme-tail arithmetic.
func Chi2InvAccurate(probability float64, dof uint64) (float64, error) {
	value, err := native.Chi2InvAccurate(probability, dof)
	return value, publicError(err)
}

// Chi2IsfAccurate returns the inverse chi-square survival function with compensated extreme-tail arithmetic.
func Chi2IsfAccurate(probability float64, dof uint64) (float64, error) {
	value, err := native.Chi2IsfAccurate(probability, dof)
	return value, publicError(err)
}

// Chi2InvCephes returns the Cephes inverse chi-square CDF.
func Chi2InvCephes(probability float64, dof uint64) (float64, error) {
	value, err := native.Chi2InvCephes(probability, dof)
	return value, publicError(err)
}

// Chi2IsfCephes returns the Cephes inverse chi-square survival function.
func Chi2IsfCephes(probability float64, dof uint64) (float64, error) {
	value, err := native.Chi2IsfCephes(probability, dof)
	return value, publicError(err)
}

// OrekitEarthLightingRatioM returns the fraction of sunlight visible past Earth. Positions are in metres.
func OrekitEarthLightingRatioM(satellitePositionM, sunPositionM [3]float64, model EarthShadowModel) (float64, error) {
	value, err := native.OrekitEarthLightingRatioM(satellitePositionM, sunPositionM, nativeEarthShadowModel(model))
	return value, publicError(err)
}

// OrekitMoonLightingRatioM returns the fraction of sunlight visible past the Moon. Positions are in metres.
func OrekitMoonLightingRatioM(satellitePositionM, sunPositionM, moonPositionM [3]float64) (float64, error) {
	value, err := native.OrekitMoonLightingRatioM(satellitePositionM, sunPositionM, moonPositionM)
	return value, publicError(err)
}

// OrekitEarthMoonLightingRatioM returns the illuminated fraction accounting for Earth, the Moon and their overlap. Positions are in metres.
func OrekitEarthMoonLightingRatioM(satellitePositionM, sunPositionM, moonPositionM [3]float64, model EarthShadowModel) (float64, error) {
	value, err := native.OrekitEarthMoonLightingRatioM(satellitePositionM, sunPositionM, moonPositionM, nativeEarthShadowModel(model))
	return value, publicError(err)
}

// OrekitEarthMoonShadowFractionM returns the shadowed fraction accounting for Earth, the Moon and their overlap. Positions are in metres.
func OrekitEarthMoonShadowFractionM(satellitePositionM, sunPositionM, moonPositionM [3]float64, model EarthShadowModel) (float64, error) {
	value, err := native.OrekitEarthMoonShadowFractionM(satellitePositionM, sunPositionM, moonPositionM, nativeEarthShadowModel(model))
	return value, publicError(err)
}

// GCRSToMeanOfDateVector rotates a GCRS vector to the mean equator and equinox of date at TT.
func GCRSToMeanOfDateVector(vector [3]float64, scales TimeScales) ([3]float64, error) {
	value, err := native.GCRSToMeanOfDateVector(vector, nativeTimeScales(scales))
	return value, publicError(err)
}

// MeanOfDateToGCRSVector rotates a mean-of-date vector to GCRS at TT.
func MeanOfDateToGCRSVector(vector [3]float64, scales TimeScales) ([3]float64, error) {
	value, err := native.MeanOfDateToGCRSVector(vector, nativeTimeScales(scales))
	return value, publicError(err)
}

// ITRSToTopocentricSkyfield returns geometrical azimuth, elevation and slant range for an ITRS position.
func ITRSToTopocentricSkyfield(positionKm [3]float64, station GroundStation) (Topocentric, error) {
	value, err := native.ITRSToTopocentricSkyfield(positionKm, station.LatitudeDeg, station.LongitudeDeg, station.AltitudeKm)
	return Topocentric{AzimuthDeg: value[0], ElevationDeg: value[1], RangeKm: value[2]}, publicError(err)
}

// TNWComponents resolves the difference in the tangent, normal and cross-track directions.
func TNWComponents(differenceM, positionM, velocityMS [3]float64) ([3]float64, error) {
	value, err := native.TNWComponents(differenceM, positionM, velocityMS)
	return value, publicError(err)
}

// NewSolarRadiationPressureForceWithPressureAndSpacecraft constructs a cannonball model with SI spacecraft and pressure inputs.
func NewSolarRadiationPressureForceWithPressureAndSpacecraft(cr, areaM2, massKg, pressureNM2, referenceDistanceM float64, shadow RadiationShadowOptions) (*SolarRadiationPressureForce, error) {
	value, err := native.SolarRadiationPressureWithPressureAndSpacecraft(cr, areaM2, massKg, pressureNM2, referenceDistanceM, nativeRadiationShadowOptions(shadow))
	if err != nil {
		return nil, publicError(err)
	}
	return publicSolarRadiationPressureForce(value), nil
}

// AccelerationWithOrekitEclipseM returns cannonball acceleration in m/s² from positions in metres with Orekit lighting.
func (model *SolarRadiationPressureForce) AccelerationWithOrekitEclipseM(positionM, sunPositionM, moonPositionM [3]float64) ([3]float64, error) {
	value, err := native.SolarRadiationPressureAccelerationWithOrekitEclipseM(nativeSolarRadiationPressureForceHandle(model), positionM, sunPositionM, moonPositionM)
	return value, publicError(err)
}

// BodyFixedPerturbationAtSI returns the degree-two and higher potential and acceleration in SI units at the TT epoch.
func (gravity *SphericalHarmonicGravity) BodyFixedPerturbationAtSI(positionM [3]float64, epochTTSeconds float64) (float64, [3]float64, error) {
	potential, acceleration, err := native.SphericalHarmonicGravityBodyFixedPerturbationAtSI(nativeSphericalHarmonicGravityHandle(gravity), positionM, epochTTSeconds)
	return potential, acceleration, publicError(err)
}

// OceanTideLoadingRTKLIB returns the HARDISP station displacement in ECEF metres.
func OceanTideLoadingRTKLIB(stationECEFM [3]float64, year, month, day int32, fractionalHour float64, loading OceanLoadingBLQ) ([3]float64, error) {
	value, typed, err := native.OceanTideLoadingRTKLIB(stationECEFM, year, month, day, fractionalHour, native.OceanLoadingBLQ(loading))
	return value, stationTideError(typed, publicError(err))
}
