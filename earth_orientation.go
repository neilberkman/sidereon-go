package sidereon

import (
	"sidereon.dev/go/v4/internal/native"
)

// Equal compares the underlying values.
func (left *IERS2010EarthOrientationProvider) Equal(right *IERS2010EarthOrientationProvider) (bool, error) {
	value, err := native.IERS2010EarthOrientationProviderEqual(nativeIERS2010EarthOrientationProviderHandle(left), nativeIERS2010EarthOrientationProviderHandle(right))
	return value, publicError(err)
}

// NewIERS2010EarthOrientationProvider constructs a IERS2010EarthOrientationProvider from the supplied inputs.
func NewIERS2010EarthOrientationProvider(samples []IERS2010EopSample) (*IERS2010EarthOrientationProvider, error) {
	value, err := native.IERS2010EarthOrientationProviderNew(orbitMap(samples, func(item IERS2010EopSample) native.IERS2010EopSample { return nativeIERS2010EopSample(item) }))
	if err != nil {
		return nil, publicError(err)
	}
	return publicIERS2010EarthOrientationProvider(value), nil
}

// OrientationAtTDBSeconds returns the orientation at TDB seconds.
func (provider *IERS2010EarthOrientationProvider) OrientationAtTDBSeconds(epochTDBSeconds float64) (EarthOrientation, error) {
	value, err := native.IERS2010EarthOrientationProviderOrientationAtTDBSeconds(nativeIERS2010EarthOrientationProviderHandle(provider), epochTDBSeconds)
	return publicEarthOrientation(value), publicError(err)
}

// OrientationAtUTCMJD returns the orientation at UTC MJD.
func (provider *IERS2010EarthOrientationProvider) OrientationAtUTCMJD(mjdUTC int32, secondsInDay float64) (EarthOrientation, error) {
	value, err := native.IERS2010EarthOrientationProviderOrientationAtUTCMJD(nativeIERS2010EarthOrientationProviderHandle(provider), mjdUTC, secondsInDay)
	return publicEarthOrientation(value), publicError(err)
}

// WithValidity returns a copy with the requested change.
func (provider *IERS2010EarthOrientationProvider) WithValidity(permissive bool) (*IERS2010EarthOrientationProvider, error) {
	value, err := native.IERS2010EarthOrientationProviderWithValidity(nativeIERS2010EarthOrientationProviderHandle(provider), permissive)
	if err != nil {
		return nil, publicError(err)
	}
	return publicIERS2010EarthOrientationProvider(value), nil
}

// ITRFToGCRFPositionM rotates a position in metres using TT, UT1 and polar motion in arcseconds.
func ITRFToGCRFPositionM(positionM [3]float64, scales TimeScales, xpArcsec, ypArcsec float64) ([3]float64, error) {
	value, err := native.ITRFToGCRFPositionM(positionM, nativeTimeScales(scales), xpArcsec, ypArcsec)
	return value, publicError(err)
}

// ITRFToGCRFPositionMAtTDBSeconds rotates a position in metres with the provider's IERS 2010 quaternion at the TDB epoch.
func (provider *IERS2010EarthOrientationProvider) ITRFToGCRFPositionMAtTDBSeconds(positionM [3]float64, epochTDBSeconds float64) ([3]float64, error) {
	value, err := native.IERS2010ITRFToGCRFPositionMAtTDBSeconds(nativeIERS2010EarthOrientationProviderHandle(provider), positionM, epochTDBSeconds)
	return value, publicError(err)
}

// ITRFToGCRFPositionMAtUTCMJD rotates a position in metres with the provider's IERS 2010 quaternion at the UTC epoch.
func (provider *IERS2010EarthOrientationProvider) ITRFToGCRFPositionMAtUTCMJD(positionM [3]float64, mjdUTC int32, secondsInDay float64) ([3]float64, error) {
	value, err := native.IERS2010ITRFToGCRFPositionMAtUTCMJD(nativeIERS2010EarthOrientationProviderHandle(provider), positionM, mjdUTC, secondsInDay)
	return value, publicError(err)
}

// IAU2006Rotation owns a celestial and terrestrial intermediate rotation.
// It must not be copied after first use.
type IAU2006Rotation struct {
	_      noCopy
	handle *native.IAU2006Rotation
}

func (rotation *IAU2006Rotation) nativeHandle() *native.IAU2006Rotation {
	if rotation == nil {
		return nil
	}
	return rotation.handle
}

// NewIAU2006Rotation constructs a rotation from two-part TT and UT1 Julian dates and polar motion in radians.
func NewIAU2006Rotation(tt, ut1, polarMotionRad [2]float64) (*IAU2006Rotation, error) {
	value, err := native.NewIAU2006Rotation(tt, ut1, polarMotionRad)
	if err != nil {
		return nil, publicError(err)
	}
	return &IAU2006Rotation{handle: value}, nil
}

// IAU2006RotationFromUTC constructs a rotation from a two-part UTC quasi-Julian date and bracketing daily IERS records.
func IAU2006RotationFromUTC(utc [2]float64, before, after IERS2010EopSample) (*IAU2006Rotation, error) {
	value, err := native.IAU2006RotationFromUTC(utc, nativeIERS2010EopSample(before), nativeIERS2010EopSample(after))
	if err != nil {
		return nil, publicError(err)
	}
	return &IAU2006Rotation{handle: value}, nil
}

// Close releases the rotation. It is safe to call more than once.
func (rotation *IAU2006Rotation) Close() error {
	return publicError(rotation.nativeHandle().Close())
}

// GCRSToCIRSMatrix returns the celestial intermediate rotation matrix.
func (rotation *IAU2006Rotation) GCRSToCIRSMatrix() (Matrix3, error) {
	value, err := rotation.nativeHandle().GCRSToCIRSMatrix()
	return Matrix3(value), publicError(err)
}

// CIRSToITRSMatrix returns the terrestrial intermediate rotation matrix.
func (rotation *IAU2006Rotation) CIRSToITRSMatrix() (Matrix3, error) {
	value, err := rotation.nativeHandle().CIRSToITRSMatrix()
	return Matrix3(value), publicError(err)
}

// ToITRS rotates a GCRS vector to ITRS.
func (rotation *IAU2006Rotation) ToITRS(vector [3]float64) ([3]float64, error) {
	value, err := rotation.nativeHandle().ToITRS(vector)
	return value, publicError(err)
}

// ToGCRS rotates an ITRS vector to GCRS.
func (rotation *IAU2006Rotation) ToGCRS(vector [3]float64) ([3]float64, error) {
	value, err := rotation.nativeHandle().ToGCRS(vector)
	return value, publicError(err)
}
