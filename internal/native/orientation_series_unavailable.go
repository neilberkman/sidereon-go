//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func (*EOPFile) LeapSecondExpiration(int32) (LeapSecondExpiration, error) {
	return LeapSecondExpiration{}, unavailable()
}

func (*EOPFile) UT1Entries(*EOPConversionOptions) ([]UT1Entry, error) {
	return nil, unavailable()
}

func (*EOPFile) PolarMotionSamples(*EOPFile, *EOPConversionOptions) ([]PolarMotionSample, error) {
	return nil, unavailable()
}

func (*EOPFile) IERS2010Samples(*EOPConversionOptions) ([]IERS2010EopSample, error) {
	return nil, unavailable()
}

func NewEOPPolarMotionProvider([]PolarMotionSample, *TimeTables, bool) (*EOPPolarMotionProvider, error) {
	return nil, unavailable()
}

func (*EOPPolarMotionProvider) PolarMotionAtTDBSeconds(float64) (PolarMotionSample, error) {
	return PolarMotionSample{}, unavailable()
}

func NewIERS2010EarthOrientationProviderWithTables([]IERS2010EopSample, *TimeTables) (*IERS2010EarthOrientationProvider, error) {
	return nil, unavailable()
}

func EarthOrientationFromTimeScales(TimeScales, float64, float64, bool) (EarthOrientation, uint32, error) {
	return EarthOrientation{}, 0, unavailable()
}

func ITRFToGCRFStateKm([3]float64, [3]float64, TimeScales, float64, float64) ([3]float64, [3]float64, error) {
	return [3]float64{}, [3]float64{}, unavailable()
}

func GCRFToITRFStateKm([3]float64, [3]float64, TimeScales, float64, float64) ([3]float64, [3]float64, error) {
	return [3]float64{}, [3]float64{}, unavailable()
}

func IERS2010StateKmAtTDBSeconds(*IERS2010EarthOrientationProvider, bool, [3]float64, [3]float64, float64) ([3]float64, [3]float64, error) {
	return [3]float64{}, [3]float64{}, unavailable()
}

func (*IGSERP) Evaluate(NativeClockEpoch, *IGSERPEvalOptions) (IGSERPValue, error) {
	return IGSERPValue{}, unavailable()
}

func (*IGSERP) HasZonalTidesRemoved() (bool, error) {
	return false, unavailable()
}

func (*IGSERP) RestoreZonalTides() (*IGSERP, error) {
	return nil, unavailable()
}

func (*IGSERP) PolarMotionSamples() ([]PolarMotionSample, error) {
	return nil, unavailable()
}

func (*IGSERP) IERS2010Samples(bool, uint32) ([]IERS2010EopSample, error) {
	return nil, unavailable()
}

func ZonalTideUT1RCorrection(float64) (ZonalTideCorrection, error) {
	return ZonalTideCorrection{}, unavailable()
}

func ZonalTideUT1SCorrection(float64) (ZonalTideCorrection, error) {
	return ZonalTideCorrection{}, unavailable()
}

func LunisolarFundamentalArguments(float64) ([5]float64, error) {
	return [5]float64{}, unavailable()
}

const (
	LeapSecondsValidValue       uint32 = 0
	LeapSecondsExpiredValue     uint32 = 1
	LeapSecondsUnspecifiedValue uint32 = 2
)
