package sidereon

import "sidereon.dev/go/v4/internal/native"

// GibbsResult contains the middle-observation velocity in km/s and angular
// diagnostics in radians.
type GibbsResult struct {
	// VelocityKmPerS is the velocity km per s in kilometres per second.
	VelocityKmPerS [3]float64
	// Theta12Rad is the theta12 rad in radians.
	Theta12Rad float64
	// Theta23Rad is the theta23 rad in radians.
	Theta23Rad float64
	// CoplanarRad is the coplanar rad in radians.
	CoplanarRad float64
}

// GaussAnglesResult contains the Gauss angles and coplanarity diagnostic.
type GaussAnglesResult struct {
	// PositionKm is the position km in kilometres.
	PositionKm [3]float64
	// VelocityKmPerS is the velocity km per s in kilometres per second.
	VelocityKmPerS [3]float64
}

func publicGibbs(value native.GibbsResult) GibbsResult {
	return GibbsResult{VelocityKmPerS: value.VelocityKmPerS, Theta12Rad: value.Theta12Rad, Theta23Rad: value.Theta23Rad, CoplanarRad: value.CoplanarRad}
}

// InitialOrbitGibbs computes the Gibbs three-position initial-orbit solution
// (Gibbs 1889), evaluated from the published equations and compared with
// Orekit and high-precision arithmetic.
//
// Input range: position lengths in [1e-9, 1e15] km with a ratio of at most
// 1e9, and positions within 5 degrees of one plane. Directions closer than
// 1e-15 rad count as the same: r2Km and r3Km are refused with the error kind
// "collinear_vectors", the other pairs with "orbit_not_possible", as are
// positions that no conic section joins. Refusals return StatusInvalidArgument
// with EngineErrorFamilyIOD.
func InitialOrbitGibbs(r1Km, r2Km, r3Km [3]float64) (GibbsResult, error) {
	value, err := native.IODGibbs(r1Km, r2Km, r3Km)
	return publicGibbs(value), publicError(err)
}

// InitialOrbitHerrickGibbs computes the Herrick-Gibbs three-position
// initial-orbit solution (Herrick 1971) for closely spaced epochs, evaluated
// from the published equations and compared with Orekit and high-precision
// arithmetic.
//
// Input range: positions as in InitialOrbitGibbs, and differences between the
// epochs of [1e-9, 1e15] s with a ratio of at most 1e9. Refusals return
// StatusInvalidArgument with EngineErrorFamilyIOD.
func InitialOrbitHerrickGibbs(r1Km, r2Km, r3Km [3]float64, jd1, jd2, jd3 float64) (GibbsResult, error) {
	value, err := native.IODHGibbs(r1Km, r2Km, r3Km, jd1, jd2, jd3)
	return publicGibbs(value), publicError(err)
}

// InitialOrbitGaussAngles computes the Gauss angles-only initial-orbit
// solution (Gauss 1809), evaluated from the published equations and compared
// with Orekit and high-precision arithmetic. It takes three
// right-ascension/declination pairs in radians, split Julian dates, and ECI
// site positions in km.
//
// Input range: angles up to 1e9 rad in magnitude, differences between the
// epochs of [1e-9, 1e15] s with a ratio of at most 1e9 (in any order), and
// site position lengths of zero or [1e-9, 1e15] km with a ratio of at most
// 1e9. Refusals return StatusInvalidArgument with EngineErrorFamilyIOD.
func InitialOrbitGaussAngles(declinationRad, rightAscensionRad, jd, jdFraction [3]float64, siteECIKm [3][3]float64) (GaussAnglesResult, error) {
	value, err := native.IODGaussAngles(declinationRad, rightAscensionRad, jd, jdFraction, siteECIKm)
	return GaussAnglesResult{PositionKm: value.PositionKm, VelocityKmPerS: value.VelocityKmPerS}, publicError(err)
}
