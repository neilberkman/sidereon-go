//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type EOPFile struct{}
type EOPPolarMotionProvider struct{}

func DefaultEOPConversionOptions() (EOPConversionOptions, error) {
	return EOPConversionOptions{}, unavailable()
}
func ParseEOPFile([]byte, uint32) (*EOPFile, error)              { return nil, unavailable() }
func (*EOPFile) Close() error                                    { return nil }
func (*EOPFile) InfoJSON() ([]byte, error)                       { return nil, unavailable() }
func (*EOPFile) RowJSON(int) ([]byte, error)                     { return nil, unavailable() }
func (*EOPFile) TAIMinusUTCAtMJD(float64) (float64, bool, error) { return 0, false, unavailable() }
func (*EOPFile) ToIERS2010Provider(*EOPFile, *EOPConversionOptions) (*IERS2010EarthOrientationProvider, error) {
	return nil, unavailable()
}
func (*EOPFile) ToPolarMotionProvider(*EOPFile, *EOPConversionOptions) (*EOPPolarMotionProvider, error) {
	return nil, unavailable()
}
func (*EOPPolarMotionProvider) Close() error { return nil }
func (*EOPPolarMotionProvider) OrientationAtTDBSeconds(float64) (EarthOrientation, error) {
	return EarthOrientation{}, unavailable()
}
func TimeScalesFromScaleWithEOP(uint32, CivilDateTime, *EOPFile, *EOPFile, *EOPConversionOptions) (TimeScales, error) {
	return TimeScales{}, unavailable()
}
func DataEarthOrientationProductJSON(string) ([]byte, error) { return nil, unavailable() }
