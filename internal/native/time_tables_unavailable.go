//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type TimeTables struct{}

func (*TimeTables) Close() error {
	return nil
}

func NewTimeTables([]LeapSecondEntry, []UT1Entry) (*TimeTables, error) {
	return nil, unavailable()
}

func (*EOPFile) TimeTables(*EOPFile, *EOPConversionOptions) (*TimeTables, error) {
	return nil, unavailable()
}

func (*TimeTables) LeapSecondInfo() (NativeLeapSecondTableInfo, error) {
	return NativeLeapSecondTableInfo{}, unavailable()
}

func (*TimeTables) UT1Coverage() (NativeUT1CoverageInfo, error) {
	return NativeUT1CoverageInfo{}, unavailable()
}

func (*TimeTables) LeapSeconds() ([]LeapSecondEntry, error) {
	return nil, unavailable()
}

func (*TimeTables) UT1Entries() ([]UT1Entry, error) {
	return nil, unavailable()
}

func TimeScalesFromScaleWithTables(uint32, CivilDateTime, *TimeTables, bool) (TimeScales, uint32, error) {
	return TimeScales{}, 0, unavailable()
}

func TimeScalesFromInstantWithTables(NativeClockEpoch, *TimeTables, bool) (TimeScales, uint32, error) {
	return TimeScales{}, 0, unavailable()
}

func TimeScalesFromUTCUnixTimeWithTables(int64, uint32, *TimeTables, bool) (TimeScales, uint32, error) {
	return TimeScales{}, 0, unavailable()
}

func TimeScalesCoordinateTimes(TimeScales) (CoordinateTimes, error) {
	return CoordinateTimes{}, unavailable()
}

func TCGFromTTJulianDate(float64) (float64, error) {
	return 0, unavailable()
}

func TTFromTCGJulianDate(float64) (float64, error) {
	return 0, unavailable()
}

func TCBFromTDBJulianDate(float64) (float64, error) {
	return 0, unavailable()
}

func TDBFromTCBJulianDate(float64) (float64, error) {
	return 0, unavailable()
}

func WithUT1Validity(TimeScales, bool, func(TimeScales) error) (uint32, error) {
	return 0, unavailable()
}

func LabelStatesTime(float64, float64, bool, uint32) (bool, error) {
	return false, unavailable()
}
