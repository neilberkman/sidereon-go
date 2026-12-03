//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func IERS2010EarthOrientationProviderEqual(_ *IERS2010EarthOrientationProvider, _ *IERS2010EarthOrientationProvider) (bool, error) {
	return false, ErrUnavailable
}

func IERS2010EarthOrientationProviderNew(_ []IERS2010EopSample) (*IERS2010EarthOrientationProvider, error) {
	return nil, ErrUnavailable
}

func IERS2010EarthOrientationProviderOrientationAtTDBSeconds(_ *IERS2010EarthOrientationProvider, _ float64) (EarthOrientation, error) {
	return EarthOrientation{}, ErrUnavailable
}

func IERS2010EarthOrientationProviderOrientationAtUTCMJD(_ *IERS2010EarthOrientationProvider, _ int32, _ float64) (EarthOrientation, error) {
	return EarthOrientation{}, ErrUnavailable
}

func IERS2010EarthOrientationProviderWithValidity(_ *IERS2010EarthOrientationProvider, _ bool) (*IERS2010EarthOrientationProvider, error) {
	return nil, ErrUnavailable
}

func ITRFToGCRFPositionM(_ [3]float64, _ TimeScales, _, _ float64) ([3]float64, error) {
	return [3]float64{}, ErrUnavailable
}

func IERS2010ITRFToGCRFPositionMAtTDBSeconds(_ *IERS2010EarthOrientationProvider, _ [3]float64, _ float64) ([3]float64, error) {
	return [3]float64{}, ErrUnavailable
}

func IERS2010ITRFToGCRFPositionMAtUTCMJD(_ *IERS2010EarthOrientationProvider, _ [3]float64, _ int32, _ float64) ([3]float64, error) {
	return [3]float64{}, ErrUnavailable
}

type IAU2006Rotation struct{}

func (*IAU2006Rotation) Close() error { return nil }

func NewIAU2006Rotation(_, _, _ [2]float64) (*IAU2006Rotation, error) { return nil, ErrUnavailable }

func IAU2006RotationFromUTC(_ [2]float64, _, _ IERS2010EopSample) (*IAU2006Rotation, error) {
	return nil, ErrUnavailable
}

func (*IAU2006Rotation) GCRSToCIRSMatrix() ([3][3]float64, error) {
	return [3][3]float64{}, ErrUnavailable
}
func (*IAU2006Rotation) CIRSToITRSMatrix() ([3][3]float64, error) {
	return [3][3]float64{}, ErrUnavailable
}
func (*IAU2006Rotation) ToITRS(_ [3]float64) ([3]float64, error) { return [3]float64{}, ErrUnavailable }
func (*IAU2006Rotation) ToGCRS(_ [3]float64) ([3]float64, error) { return [3]float64{}, ErrUnavailable }
