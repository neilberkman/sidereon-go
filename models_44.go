//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import "sidereon.dev/go/v4/internal/native"

// PropagationIntegratorAutomatic selects the default adaptive integrator
// for a propagation configuration. Continuous output uses DP54.
const PropagationIntegratorAutomatic PropagationIntegrator = PropagationIntegrator(native.PropagationIntegratorAutomaticValue)

// GeodesicDirectDetailedResult gives the WGS84 endpoint and the differential
// quantities along the geodesic. Both scales are dimensionless.
type GeodesicDirectDetailedResult struct {
	GeodesicDirectResult
	// DistanceM is the signed length from the starting point.
	DistanceM float64
	// AuxiliaryArcDeg is the arc on the auxiliary sphere in degrees.
	AuxiliaryArcDeg float64
	// ReducedLengthM is the transverse displacement per radian of initial azimuth.
	ReducedLengthM float64
	// Scale12 and Scale21 are the forward and reverse geodesic scales.
	Scale12, Scale21 float64
}

// GeodesicInverseDetailedResult gives the shortest WGS84 path, both forward
// azimuths and the differential quantities along the geodesic.
type GeodesicInverseDetailedResult struct {
	GeodesicInverseResult
	// AuxiliaryArcDeg is the arc on the auxiliary sphere in degrees.
	AuxiliaryArcDeg float64
	// ReducedLengthM is the transverse displacement per radian of initial azimuth.
	ReducedLengthM float64
	// Scale12 and Scale21 are the forward and reverse geodesic scales.
	Scale12, Scale21 float64
}

// GeodesicDirectDetailed follows a WGS84 geodesic for a signed distance in metres.
func GeodesicDirectDetailed(latitudeDeg, longitudeDeg, initialAzimuthDeg, distanceM float64) (GeodesicDirectDetailedResult, error) {
	d, err := native.GeodesicDirectDetailed(latitudeDeg, longitudeDeg, initialAzimuthDeg, distanceM)
	if err != nil {
		return GeodesicDirectDetailedResult{}, publicError(err)
	}
	return GeodesicDirectDetailedResult{
		GeodesicDirectResult: GeodesicDirectResult{LatitudeDeg: d[0], LongitudeDeg: d[1], FinalAzimuthDeg: d[2]},
		DistanceM:            d[3],
		AuxiliaryArcDeg:      d[4],
		ReducedLengthM:       d[5],
		Scale12:              d[6],
		Scale21:              d[7],
	}, nil
}

// GeodesicInverseDetailed solves the WGS84 inverse problem between two points in degrees.
func GeodesicInverseDetailed(latitude1Deg, longitude1Deg, latitude2Deg, longitude2Deg float64) (GeodesicInverseDetailedResult, error) {
	d, err := native.GeodesicInverseDetailed(latitude1Deg, longitude1Deg, latitude2Deg, longitude2Deg)
	if err != nil {
		return GeodesicInverseDetailedResult{}, publicError(err)
	}
	return GeodesicInverseDetailedResult{
		GeodesicInverseResult: GeodesicInverseResult{DistanceM: d[0], InitialAzimuthDeg: d[1], FinalAzimuthDeg: d[2]},
		AuxiliaryArcDeg:       d[3],
		ReducedLengthM:        d[4],
		Scale12:               d[5],
		Scale21:               d[6],
	}, nil
}

// TryFindLeapSeconds returns TAI minus UTC in seconds for a UTC Julian date
// from 1960 onward, including the fractional offsets before 1972.
func TryFindLeapSeconds(jdUTC float64) (float64, error) {
	offset, err := native.TryFindLeapSeconds(jdUTC)
	return offset, publicError(err)
}

// UTCToTAIJD converts a two-part UTC quasi-Julian date to TAI.
// The order of the two parts is preserved.
func UTCToTAIJD(utc JulianDate) (JulianDate, error) {
	v, err := native.UTCToTAIJD(native.JulianDate(utc))
	return JulianDate(v), publicError(err)
}

// TAIToUTCJD converts a two-part TAI Julian date to UTC.
// The result is a quasi-Julian date in the same part order.
func TAIToUTCJD(tai JulianDate) (JulianDate, error) {
	v, err := native.TAIToUTCJD(native.JulianDate(tai))
	return JulianDate(v), publicError(err)
}

// TryDOPRTKLIB computes single-clock DOP in measurement order and reports
// invalid input, insufficient satellites or singular geometry as a DOP error.
func TryDOPRTKLIB(angles []AzimuthElevationRad, elevationMaskRad float64) (DOP, error) {
	v, err := native.TryDOPRTKLIB(orbitMap(angles, func(a AzimuthElevationRad) native.AzimuthElevationRad { return native.AzimuthElevationRad(a) }), elevationMaskRad)
	return DOP(v), publicError(err)
}

// OceanTideLoadingARG2 evaluates the eleven IERS ocean loading constituents
// for a UTC date and hour. Station and displacement are ECEF metres.
func OceanTideLoadingARG2(stationECEFM [3]float64, year, month, day int32, fractionalHour float64, loading OceanLoadingBLQ) ([3]float64, error) {
	v, typed, err := native.OceanTideLoadingARG2(stationECEFM, year, month, day, fractionalHour, native.OceanLoadingBLQ(loading))
	return v, stationTideError(typed, publicError(err))
}

// PPPFilterUpdate updates the n-element state and its n by n covariance
// in place. For m innovations (observed minus modeled), the design is n by m
// and the noise covariance is m by m. Matrices are column-major. State and
// covariance must be disjoint. An error leaves both unchanged.
func PPPFilterUpdate(state, covariance, design, innovation, noise []float64) error {
	return publicError(native.PPPFilterUpdate(state, covariance, design, innovation, noise))
}
