package sidereon

import (
	"errors"

	"sidereon.dev/go/v4/internal/native"
)

// EarthMuKm3PerS2 is the standard gravitational parameter used by the public
// orbital examples. Orbit conversion functions accept an explicit mu so a
// caller can select another central body or convention.
const EarthMuKm3PerS2 = 398600.4418

// CartesianState is an ECI state. Position and velocity are km and km/s.
// EpochTDBSeconds is the absolute TDB epoch in seconds, exactly as defined by
// SidereonCartesianState; it is not UTC and is not route-dependent. Epoch-free
// conversion routes return zero for this field because they do not receive an
// epoch.
type CartesianState struct {
	// EpochTDBSeconds is the absolute TDB epoch in seconds.
	EpochTDBSeconds float64
	// PositionKm is the ECI position in kilometres.
	PositionKm [3]float64
	// VelocityKmPerS is the ECI velocity in kilometres per second.
	VelocityKmPerS [3]float64
}

// OrbitType is the C geometric classification for classical elements.
type OrbitType uint32

const (
	// OrbitEllipticalInclined identifies the orbit elliptical inclined case.
	OrbitEllipticalInclined OrbitType = OrbitType(native.OrbitTypeEllipticalInclinedValue)
	// OrbitEllipticalEquatorial identifies the orbit elliptical equatorial case.
	OrbitEllipticalEquatorial OrbitType = OrbitType(native.OrbitTypeEllipticalEquatorialValue)
	// OrbitCircularInclined identifies the orbit circular inclined case.
	OrbitCircularInclined OrbitType = OrbitType(native.OrbitTypeCircularInclinedValue)
	// OrbitCircularEquatorial identifies the orbit circular equatorial case.
	OrbitCircularEquatorial OrbitType = OrbitType(native.OrbitTypeCircularEquatorialValue)
)

// ClassicalElements are Keplerian elements. p and a are km, eccentricity is
// dimensionless, and all angles are radians. For circular/equatorial cases,
// undefined auxiliary angles are NaN; use OrbitType to select the defined
// replacement angle.
type ClassicalElements struct {
	// P is the semilatus rectum in kilometres.
	P float64
	// A is the semimajor axis in kilometres.
	A float64
	// Ecc is the dimensionless eccentricity.
	Ecc float64
	// Incl is the inclination in radians.
	Incl float64
	// RAAN is the right ascension of the ascending node in radians.
	RAAN float64
	// ArgP is the argument of periapsis in radians.
	ArgP float64
	// Nu is the true anomaly in radians.
	Nu float64
	// ArgLat is the argument of latitude in radians.
	ArgLat float64
	// TrueLon is the true longitude in radians.
	TrueLon float64
	// LonPer is the longitude of periapsis in radians.
	LonPer float64
	// OrbitType is the geometric orbit classification.
	OrbitType OrbitType
}

// RetrogradeFactor selects the equinoctial singularity convention.
type RetrogradeFactor uint32

const (
	// RetrogradeFactorPrograde identifies the retrograde factor prograde case.
	RetrogradeFactorPrograde RetrogradeFactor = RetrogradeFactor(native.RetrogradeFactorProgradeValue)
	// RetrogradeFactorRetrograde identifies the retrograde factor retrograde case.
	RetrogradeFactorRetrograde RetrogradeFactor = RetrogradeFactor(native.RetrogradeFactorRetrogradeValue)
)

// EquinoctialElements are nonsingular orbital elements: a is km, h/k/p/q are
// dimensionless, lambda is radians, and Retrograde selects the pole chart.
type EquinoctialElements struct {
	// A is the semimajor axis in kilometres.
	A float64
	// H is a dimensionless equinoctial component.
	H float64
	// K is a dimensionless equinoctial component.
	K float64
	// P is a dimensionless equinoctial component.
	P float64
	// Q is a dimensionless equinoctial component.
	Q float64
	// Lambda is the mean longitude in radians.
	Lambda float64
	// Retrograde is the selected equinoctial pole chart.
	Retrograde RetrogradeFactor
}

// ModifiedEquinoctialElements are nonsingular orbital elements: p is km,
// f/g/h/k are dimensionless, l is radians, and Retrograde selects the pole
// chart.
type ModifiedEquinoctialElements struct {
	// P is the semilatus rectum in kilometres.
	P float64
	// F is a dimensionless modified-equinoctial component.
	F float64
	// G is a dimensionless modified-equinoctial component.
	G float64
	// H is a dimensionless modified-equinoctial component.
	H float64
	// K is a dimensionless modified-equinoctial component.
	K float64
	// L is the true longitude in radians.
	L float64
	// Retrograde is the selected modified-equinoctial pole chart.
	Retrograde RetrogradeFactor
}

// KeplerSolution contains the solved eccentric, parabolic (Barker) or
// hyperbolic anomaly and the iterations to convergence, zero for parabolic
// and circular orbits.
type KeplerSolution struct {
	// AnomalyRad is the anomaly rad in radians.
	AnomalyRad float64
	// Iterations is the native solver iteration count.
	Iterations int
}

func nativeClassical(value ClassicalElements) native.ClassicalElements {
	return native.ClassicalElements{P: value.P, A: value.A, Ecc: value.Ecc, Incl: value.Incl, RAAN: value.RAAN, ArgP: value.ArgP, Nu: value.Nu, ArgLat: value.ArgLat, TrueLon: value.TrueLon, LonPer: value.LonPer, OrbitType: uint32(value.OrbitType)}
}

func publicClassical(value native.ClassicalElements) ClassicalElements {
	return ClassicalElements{P: value.P, A: value.A, Ecc: value.Ecc, Incl: value.Incl, RAAN: value.RAAN, ArgP: value.ArgP, Nu: value.Nu, ArgLat: value.ArgLat, TrueLon: value.TrueLon, LonPer: value.LonPer, OrbitType: OrbitType(value.OrbitType)}
}

func nativeEquinoctial(value EquinoctialElements) native.EquinoctialElements {
	return native.EquinoctialElements{A: value.A, H: value.H, K: value.K, P: value.P, Q: value.Q, Lambda: value.Lambda, Retrograde: uint32(value.Retrograde)}
}

func publicEquinoctial(value native.EquinoctialElements) EquinoctialElements {
	return EquinoctialElements{A: value.A, H: value.H, K: value.K, P: value.P, Q: value.Q, Lambda: value.Lambda, Retrograde: RetrogradeFactor(value.Retrograde)}
}

func nativeModifiedEquinoctial(value ModifiedEquinoctialElements) native.ModifiedEquinoctialElements {
	return native.ModifiedEquinoctialElements{P: value.P, F: value.F, G: value.G, H: value.H, K: value.K, L: value.L, Retrograde: uint32(value.Retrograde)}
}

func publicModifiedEquinoctial(value native.ModifiedEquinoctialElements) ModifiedEquinoctialElements {
	return ModifiedEquinoctialElements{P: value.P, F: value.F, G: value.G, H: value.H, K: value.K, L: value.L, Retrograde: RetrogradeFactor(value.Retrograde)}
}

func nativeCartesian(value CartesianState) native.CartesianState {
	return native.CartesianState{EpochTDBSeconds: value.EpochTDBSeconds, PositionKm: value.PositionKm, VelocityKmPerS: value.VelocityKmPerS}
}

func publicCartesian(value native.CartesianState) CartesianState {
	return CartesianState{EpochTDBSeconds: value.EpochTDBSeconds, PositionKm: value.PositionKm, VelocityKmPerS: value.VelocityKmPerS}
}

// CartesianToClassical converts an inertial Cartesian state to classical
// orbital elements. Each element is exact for the given inputs and rounded
// once to the nearest double. mu is in km^3/s^2.
//
// Input range: the position length must be in [1e-9, 1e15] km, the velocity
// length in [1e-9, 1e9] km/s, and mu in [1e-9, 1e15] km^3/s^2. Position and
// velocity within 1e-15 rad of one line are a rectilinear trajectory and are
// refused. Refusals return StatusInvalidArgument with
// EngineErrorFamilyElements.
func CartesianToClassical(state CartesianState, mu float64) (ClassicalElements, error) {
	value, err := native.CartesianToClassical(nativeCartesian(state), mu)
	return publicClassical(value), publicError(err)
}

// ClassicalToCartesian converts classical orbital elements to an inertial
// Cartesian state. Each component is exact for the given inputs and rounded once
// to the nearest double. mu is in km^3/s^2; the returned
// EpochTDBSeconds is zero because the route is epoch-free.
//
// Input range: P in [1e-9, 1e15] km, mu in [1e-9, 1e15] km^3/s^2, eccentricity
// in [0, 1e6], and angles up to 1e9 rad. The true anomaly nu of a parabolic or
// hyperbolic orbit must lie inside the asymptote, with 1 + e cos(nu) of at least
// 5e-31. That refuses parabolas within about 1e-15 rad of the asymptote. A
// circular OrbitType needs an eccentricity below 1e-10. Anything else returns
// StatusInvalidArgument with EngineErrorFamilyElements.
func ClassicalToCartesian(elements ClassicalElements, mu float64) (CartesianState, error) {
	value, err := native.ClassicalToCartesian(nativeClassical(elements), mu)
	return publicCartesian(value), publicError(err)
}

// ClassicalToEquinoctial converts classical elements using the selected pole
// chart.
//
// Input range: P in [1e-9, 1e15] km, eccentricity in [0, 1e6], inclination in
// [0, pi], angles up to 1e9 rad, and an open-orbit true anomaly as in
// TrueToEccentricAnomaly. The inclination must fit OrbitType: an equatorial
// type needs one within 1e-10 rad of 0 or pi, and OrbitCircularInclined one
// farther from both. A circular type needs an eccentricity below 1e-10. A must
// be positive for an ellipse and negative for a hyperbola, of magnitude
// [1e-21, 1e25] km. Parabolic orbits are refused with the error kind
// "parabolic_equinoctial", and the inclination pole of the retrograde factor
// with "retrograde_pole". Refusals return StatusInvalidArgument.
func ClassicalToEquinoctial(elements ClassicalElements, factor RetrogradeFactor) (EquinoctialElements, error) {
	value, err := native.ClassicalToEquinoctial(nativeClassical(elements), uint32(factor))
	return publicEquinoctial(value), publicError(err)
}

// EquinoctialToClassical converts equinoctial elements to classical elements.
//
// Input range: semi-major axis of magnitude [1e-21, 1e25] km, eccentricity up
// to 1e6 and not parabolic, and mean longitude up to 1e9 rad for an ellipse or
// 1e60 for a hyperbola. Parabolic orbits are refused with the error kind
// "parabolic_equinoctial", and the inclination pole of the retrograde factor
// with "retrograde_pole". Refusals return StatusInvalidArgument.
func EquinoctialToClassical(elements EquinoctialElements) (ClassicalElements, error) {
	value, err := native.EquinoctialToClassical(nativeEquinoctial(elements))
	return publicClassical(value), publicError(err)
}

// ClassicalToModifiedEquinoctial converts classical to modified equinoctial
// elements using the selected pole chart.
//
// Input range: P in [1e-9, 1e15] km, eccentricity in [0, 1e6], inclination in
// [0, pi], and angles up to 1e9 rad. The true anomaly nu of a parabolic or
// hyperbolic orbit must lie inside the asymptote, 1 + e cos(nu) > 0. The
// inclination must fit OrbitType: an equatorial type needs one within 1e-10 rad
// of 0 or pi, and OrbitCircularInclined one farther from both. A circular type
// needs an eccentricity below 1e-10. A is not read. The inclination pole of the
// retrograde factor is refused with the error kind "retrograde_pole". Refusals
// return StatusInvalidArgument.
func ClassicalToModifiedEquinoctial(elements ClassicalElements, factor RetrogradeFactor) (ModifiedEquinoctialElements, error) {
	value, err := native.ClassicalToModifiedEquinoctial(nativeClassical(elements), uint32(factor))
	return publicModifiedEquinoctial(value), publicError(err)
}

// ModifiedEquinoctialToClassical converts modified equinoctial elements.
//
// Input range: P in [1e-9, 1e15] km, eccentricity up to 1e6, true longitude up
// to 1e9 rad, and for an open orbit a true longitude inside the asymptote.
// The inclination pole of the retrograde factor is refused with the error kind
// "retrograde_pole". Refusals return StatusInvalidArgument.
func ModifiedEquinoctialToClassical(elements ModifiedEquinoctialElements) (ClassicalElements, error) {
	value, err := native.ModifiedEquinoctialToClassical(nativeModifiedEquinoctial(elements))
	return publicClassical(value), publicError(err)
}

// CartesianToEquinoctial converts an ECI state to equinoctial elements.
//
// Input range: as CartesianToClassical. Parabolic orbits are refused with the
// error kind "parabolic_equinoctial", and the inclination pole of the
// retrograde factor with "retrograde_pole". Refusals return
// StatusInvalidArgument.
func CartesianToEquinoctial(state CartesianState, mu float64, factor RetrogradeFactor) (EquinoctialElements, error) {
	value, err := native.CartesianToEquinoctial(nativeCartesian(state), mu, uint32(factor))
	return publicEquinoctial(value), publicError(err)
}

// EquinoctialToCartesian converts equinoctial elements to an ECI state. The
// returned EpochTDBSeconds is zero because the C route is epoch-free.
//
// Input range: semi-major axis of magnitude [1e-21, 1e25] km, eccentricity up
// to 1e6 and not parabolic, and mean longitude up to 1e9 rad for an ellipse or
// 1e60 for a hyperbola, with mu in [1e-9, 1e15] km^3/s^2. Parabolic orbits are
// refused with the error kind "parabolic_equinoctial", and the inclination
// pole of the retrograde factor with "retrograde_pole". Refusals return
// StatusInvalidArgument.
func EquinoctialToCartesian(elements EquinoctialElements, mu float64) (CartesianState, error) {
	value, err := native.EquinoctialToCartesian(nativeEquinoctial(elements), mu)
	return publicCartesian(value), publicError(err)
}

// CartesianToModifiedEquinoctial converts an ECI state to modified
// equinoctial elements.
//
// Input range: as CartesianToClassical. The inclination pole of the retrograde
// factor is refused with the error kind "retrograde_pole". Refusals return
// StatusInvalidArgument.
func CartesianToModifiedEquinoctial(state CartesianState, mu float64, factor RetrogradeFactor) (ModifiedEquinoctialElements, error) {
	value, err := native.CartesianToModifiedEquinoctial(nativeCartesian(state), mu, uint32(factor))
	return publicModifiedEquinoctial(value), publicError(err)
}

// ModifiedEquinoctialToCartesian converts modified equinoctial elements to an
// ECI state. The returned EpochTDBSeconds is zero because the C route is
// epoch-free.
//
// Input range: P in [1e-9, 1e15] km, eccentricity up to 1e6, true longitude up
// to 1e9 rad, and mu in [1e-9, 1e15] km^3/s^2. The true longitude L of an open
// orbit must lie inside the asymptote, with 1 + F cos(L) + G sin(L) of at least
// 5e-31. That refuses parabolas within about 1e-15 rad of the asymptote. The
// inclination pole of the retrograde factor is refused with the error kind
// "retrograde_pole". Refusals return StatusInvalidArgument.
func ModifiedEquinoctialToCartesian(elements ModifiedEquinoctialElements, mu float64) (CartesianState, error) {
	value, err := native.ModifiedEquinoctialToCartesian(nativeModifiedEquinoctial(elements), mu)
	return publicCartesian(value), publicError(err)
}

// MeanToEccentricAnomaly converts mean anomaly to eccentric, parabolic
// (Barker) or hyperbolic anomaly. Angles are radians and eccentricity is
// dimensionless.
//
// Input range: eccentricity in [0, 1e6], elliptic mean anomaly up to 1e9 rad,
// and parabolic or hyperbolic mean anomaly up to 1e60 in magnitude. Anything
// else returns StatusInvalidArgument with EngineErrorFamilyAnomaly.
func MeanToEccentricAnomaly(mean, eccentricity float64) (float64, error) {
	value, err := native.MeanToEccentricAnomaly(mean, eccentricity)
	return value, publicError(err)
}

// EccentricToMeanAnomaly converts eccentric, parabolic (Barker) or hyperbolic
// anomaly to mean anomaly. Angles are radians and eccentricity is
// dimensionless.
//
// Input range: eccentricity in [0, 1e6] and, in magnitude, eccentric anomaly
// up to 1e9 rad, parabolic (Barker) anomaly up to 1e20, and hyperbolic anomaly
// up to 140. Anything else returns StatusInvalidArgument with
// EngineErrorFamilyAnomaly.
func EccentricToMeanAnomaly(eccentric, eccentricity float64) (float64, error) {
	value, err := native.EccentricToMeanAnomaly(eccentric, eccentricity)
	return value, publicError(err)
}

// EccentricToTrueAnomaly converts eccentric, parabolic (Barker) or hyperbolic
// anomaly to true anomaly in [0, 2*pi). Angles are radians and eccentricity is
// dimensionless.
//
// Input range: eccentricity in [0, 1e6] and, in magnitude, eccentric anomaly
// up to 1e9 rad, parabolic (Barker) anomaly up to 1e20, and hyperbolic anomaly
// up to 140. Anything else returns StatusInvalidArgument with
// EngineErrorFamilyAnomaly.
func EccentricToTrueAnomaly(eccentric, eccentricity float64) (float64, error) {
	value, err := native.EccentricToTrueAnomaly(eccentric, eccentricity)
	return value, publicError(err)
}

// TrueToEccentricAnomaly converts true anomaly to eccentric, parabolic
// (Barker) or hyperbolic anomaly. Angles are radians and eccentricity is
// dimensionless.
//
// Input range: eccentricity in [0, 1e6] and true anomaly up to 1e9 rad in
// magnitude. At or beyond the asymptote of a parabolic or hyperbolic orbit the
// call returns StatusInvalidArgument with the error kind "beyond_asymptote", and
// otherwise outside the range with "inconsistent_elements". The double nearest
// to pi counts as the asymptote of a parabola.
func TrueToEccentricAnomaly(trueAnomaly, eccentricity float64) (float64, error) {
	value, err := native.TrueToEccentricAnomaly(trueAnomaly, eccentricity)
	return value, publicError(err)
}

// MeanToTrueAnomaly converts mean anomaly to true anomaly in [0, 2*pi). Angles
// are radians and eccentricity is dimensionless.
//
// Input range: eccentricity in [0, 1e6], elliptic mean anomaly up to 1e9 rad,
// and parabolic or hyperbolic mean anomaly up to 1e60 in magnitude. Anything
// else returns StatusInvalidArgument with EngineErrorFamilyAnomaly.
func MeanToTrueAnomaly(mean, eccentricity float64) (float64, error) {
	value, err := native.MeanToTrueAnomaly(mean, eccentricity)
	return value, publicError(err)
}

// TrueToMeanAnomaly converts true anomaly to mean anomaly. Angles are radians
// and eccentricity is dimensionless.
//
// Input range: eccentricity in [0, 1e6] and true anomaly up to 1e9 rad in
// magnitude. At or beyond the asymptote of a parabolic or hyperbolic orbit the
// call returns StatusInvalidArgument with the error kind "beyond_asymptote", and
// otherwise outside the range with "inconsistent_elements". The double nearest
// to pi counts as the asymptote of a parabola.
func TrueToMeanAnomaly(trueAnomaly, eccentricity float64) (float64, error) {
	value, err := native.TrueToMeanAnomaly(trueAnomaly, eccentricity)
	return value, publicError(err)
}

// SolveKepler solves Kepler's equation and returns the C solver diagnostics.
// The anomaly is the double nearest to the exact solution.
//
// Input range: eccentricity in [0, 1e6], elliptic mean anomaly up to 1e9 rad,
// and parabolic or hyperbolic mean anomaly up to 1e60 in magnitude. Anything
// else returns StatusInvalidArgument with EngineErrorFamilyAnomaly.
func SolveKepler(mean, eccentricity float64) (KeplerSolution, error) {
	value, err := native.SolveKepler(mean, eccentricity)
	return KeplerSolution{AnomalyRad: value.AnomalyRad, Iterations: value.Iterations}, publicError(err)
}

// PropagateKepler advances the mean anomaly in classical elements by dt
// seconds. The new true anomaly is the double nearest to the exact one. mu is
// in km^3/s^2.
//
// Input range: P in [1e-9, 1e15] km, the semi-major axis of magnitude
// [1e-21, 1e25] km, mu in [1e-9, 1e15] km^3/s^2, dt zero or of magnitude
// [1e-9, 1e15] s, eccentricity in [0, 1e6], and angles up to 1e9 rad. The
// inclination must lie in [0, pi] or less than 1e-10 rad outside it, and is
// returned as given. The true anomaly of a parabolic or hyperbolic orbit must lie
// inside the asymptote, as in TrueToEccentricAnomaly. The semi-major axis of a
// parabolic orbit is not read and is returned as given. The mean anomaly swept by
// an ellipse must not exceed 1e9 rad. Anything else returns
// StatusInvalidArgument.
func PropagateKepler(elements ClassicalElements, mu, dt float64) (ClassicalElements, error) {
	value, err := native.PropagateKepler(nativeClassical(elements), mu, dt)
	return publicClassical(value), publicError(err)
}

// LambertDirection selects the short-way or long-way transfer arc.
type LambertDirection uint32

const (
	// LambertShortWay identifies the lambert short way case.
	LambertShortWay LambertDirection = 0
	// LambertLongWay identifies the lambert long way case.
	LambertLongWay LambertDirection = 1
)

// LambertEnergy selects the low-energy or high-energy Lambert branch.
type LambertEnergy uint32

const (
	// LambertLowEnergy identifies the lambert low energy case.
	LambertLowEnergy LambertEnergy = 0
	// LambertHighEnergy identifies the lambert high energy case.
	LambertHighEnergy LambertEnergy = 1
)

// LambertBattin solves the Lambert boundary-value problem (Battin 1987). Each
// velocity component is the exact solution for the given inputs, rounded once
// to the nearest double, and whether a transfer exists for a revolution count is
// decided on exact values. The gravitational parameter is 398600.4415 km^3/s^2.
// Positions are km, the supplied initial velocity and returned transfer
// velocities are km/s, and dt is seconds. revolutions must fit the native signed
// 32-bit parameter.
//
// Input range: r1 and r2 lengths in [1e-9, 1e15] km with a ratio of at most
// 1e9, dt in [1e-9, 1e15] s, v1 zero or of length [1e-9, 1e9] km/s, and
// revolutions zero or more. Directions closer than 1e-15 rad count as the
// same: parallel endpoints are refused, and antipodal endpoints take the
// transfer plane from v1, which is read only then. Anything else returns
// StatusInvalidArgument.
func LambertBattin(r1, r2, v1 [3]float64, direction LambertDirection, energy LambertEnergy, revolutions int, dt float64) ([3]float64, [3]float64, error) {
	if direction != LambertShortWay && direction != LambertLongWay {
		return [3]float64{}, [3]float64{}, errors.New("sidereon: Lambert direction must be 0 or 1")
	}
	if energy != LambertLowEnergy && energy != LambertHighEnergy {
		return [3]float64{}, [3]float64{}, errors.New("sidereon: Lambert energy must be 0 or 1")
	}
	if int64(revolutions) < -int64(1<<31) || int64(revolutions) > int64(1<<31-1) {
		return [3]float64{}, [3]float64{}, errors.New("sidereon: Lambert revolutions exceed native int32 range")
	}
	departure, arrival, err := native.LambertBattin(r1, r2, v1, uint32(direction), uint32(energy), int32(revolutions), dt)
	return departure, arrival, publicError(err)
}

// BetaAngleDeg returns the Sun-to-orbital-plane beta angle in degrees. The
// orbit normal and Sun vectors are dimensionless directions.
func BetaAngleDeg(orbitNormal, sun [3]float64) (float64, error) {
	value, err := native.BetaAngleDeg(orbitNormal, sun)
	return value, publicError(err)
}

// BetaAngleFromStateDeg returns the beta angle in degrees from an ECI state
// and Sun position. Position is km and velocity is km/s.
func BetaAngleFromStateDeg(positionKm, velocityKmPerS, sunKm [3]float64) (float64, error) {
	value, err := native.BetaAngleFromStateDeg(positionKm, velocityKmPerS, sunKm)
	return value, publicError(err)
}

// RTNToECICovariance rotates a row-major RTN covariance in km^2 into ECI
// coordinates using the supplied position in km and velocity in km/s.
func RTNToECICovariance(covarianceRTN [3][3]float64, positionKm, velocityKmPerS [3]float64) ([3][3]float64, error) {
	value, err := native.RTNToECICovariance(covarianceRTN, positionKm, velocityKmPerS)
	return value, publicError(err)
}

// CWStateTransitionMatrix returns the 6x6 row-major Hill (1878) /
// Clohessy-Wiltshire (1960) state-transition matrix for circular chief mean
// motion (rad/s) and elapsed time dt (s). Outputs outside the finite binary64
// range return StatusInvalidArgument with EngineErrorFamilyRtnFrame
// (kind "invalid_input").
func CWStateTransitionMatrix(meanMotion, dt float64) ([6][6]float64, error) {
	value, err := native.CWSTM(meanMotion, dt)
	return value, publicError(err)
}

// CWPropagate propagates a rotating-frame relative Cartesian state using the
// closed-form Hill (1878) / Clohessy-Wiltshire (1960) equations. Each component
// is the double nearest to the exact value of that solution. Position and
// velocity are km and km/s; mean motion is rad/s and dt is seconds. At zero
// elapsed time it returns the exact input state; extreme-scale states whose
// propagated coordinates overflow binary64 return StatusInvalidArgument with
// EngineErrorFamilyRtnFrame (kind "invalid_input").
func CWPropagate(state CartesianState, meanMotion, dt float64) (CartesianState, error) {
	value, err := native.CWPropagate(nativeCartesian(state), meanMotion, dt)
	return publicCartesian(value), publicError(err)
}

// RelativeMeanMotionCircular returns rad/s for a circular orbit of radius km.
func RelativeMeanMotionCircular(radiusKm float64) (float64, error) {
	value, err := native.RelativeMeanMotionCircular(radiusKm)
	return value, publicError(err)
}

// RelativeMeanMotionFromState derives rad/s from a chief ECI state.
//
// Input range: as CartesianToClassical, with an elliptic orbit about the
// Earth. Refusals return StatusInvalidArgument with EngineErrorFamilyRtnFrame.
func RelativeMeanMotionFromState(chief CartesianState) (float64, error) {
	value, err := native.RelativeMeanMotionFromState(nativeCartesian(chief))
	return value, publicError(err)
}

// RelativeFrame selects the local frame used by RelativeRotation.
type RelativeFrame uint32

const (
	// RelativeFrameRSW identifies the relative frame rsw case.
	RelativeFrameRSW RelativeFrame = RelativeFrame(native.RelativeFrameRSWValue)
	// RelativeFrameRTN identifies the relative frame rtn case.
	RelativeFrameRTN RelativeFrame = RelativeFrame(native.RelativeFrameRTNValue)
	// RelativeFrameRIC identifies the relative frame ric case.
	RelativeFrameRIC RelativeFrame = RelativeFrame(native.RelativeFrameRICValue)
	// RelativeFrameLVLH identifies the relative frame lvlh case.
	RelativeFrameLVLH RelativeFrame = RelativeFrame(native.RelativeFrameLVLHValue)
)

// RelativeRotation returns a row-major 3x3 local-to-inertial rotation for a
// chief state.
func RelativeRotation(frame RelativeFrame, chief CartesianState) ([3][3]float64, error) {
	value, err := native.RelativeRotation(uint32(frame), nativeCartesian(chief))
	return value, publicError(err)
}

// RelativeState returns deputy minus chief in the C relative-frame state
// convention. The returned EpochTDBSeconds is zero because the C route is
// epoch-free.
func RelativeState(chief, deputy CartesianState) (CartesianState, error) {
	value, err := native.RelativeState(nativeCartesian(chief), nativeCartesian(deputy))
	return publicCartesian(value), publicError(err)
}

// AbsoluteFromRelative reconstructs a deputy state from a chief and relative
// state.
func AbsoluteFromRelative(chief, relative CartesianState) (CartesianState, error) {
	value, err := native.AbsoluteFromRelative(nativeCartesian(chief), nativeCartesian(relative))
	return publicCartesian(value), publicError(err)
}
