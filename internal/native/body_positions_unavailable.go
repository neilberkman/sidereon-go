//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

import "time"

func SunAzElWithValidity(AlmanacStation, time.Time, bool) (BodyAzEl, uint32, error) {
	return BodyAzEl{}, 0, unavailable()
}

func MoonAzElWithValidity(AlmanacStation, time.Time, bool) (BodyAzEl, uint32, error) {
	return BodyAzEl{}, 0, unavailable()
}

func MoonIlluminationWithValidity(AlmanacStation, time.Time, bool) (MoonIlluminationValue, uint32, error) {
	return MoonIlluminationValue{}, 0, unavailable()
}

func SunElevationOptionsDefaults() (SunElevationOptions, error) {
	return SunElevationOptions{}, unavailable()
}

func FindSunElevationCrossings(AlmanacStation, time.Time, time.Time, SunElevationOptions, bool) ([]SunElevationCrossing, uint32, error) {
	return nil, 0, unavailable()
}

func FindMoonElevationCrossingsWithValidity(AlmanacStation, time.Time, time.Time, MoonElevationOptions, bool) ([]MoonElevationCrossing, uint32, error) {
	return nil, 0, unavailable()
}

func FindMoonTransitsWithValidity(AlmanacStation, time.Time, time.Time, float64, float64, bool) ([]MoonTransit, uint32, error) {
	return nil, 0, unavailable()
}

func AlmanacMeridianTransitsWithValidity(*SPK, AlmanacStation, uint32, uint32, time.Time, time.Time, float64, float64, bool) ([]MeridianTransit, uint32, error) {
	return nil, 0, unavailable()
}

func ObserveWithValidity(AlmanacStation, time.Time, uint32, *SPK, int32, *[3]float64, *[3]float64, *ObserveOptions, bool) (BodyObservation, uint32, error) {
	return BodyObservation{}, 0, unavailable()
}

func ObserveAtTimeScales(AlmanacStation, TimeScales, uint32, *SPK, int32, *[3]float64, *[3]float64, *ObserveOptions) (BodyObservation, error) {
	return BodyObservation{}, unavailable()
}

func ObserveSPKBodyWithValidity(AlmanacStation, time.Time, *SPK, int32, bool) (BodyObservation, uint32, error) {
	return BodyObservation{}, 0, unavailable()
}

func SunMoonECEFWithPolarMotion(TimeScales, float64, float64) ([3]float64, [3]float64, error) {
	return [3]float64{}, [3]float64{}, unavailable()
}

func AlmanacMoonPhaseDeg(*SPK, time.Time) (float64, error) {
	return 0, unavailable()
}

func ApparentGeocentric(*SPK, int32, TimeScales) ([3]float64, error) {
	return [3]float64{}, unavailable()
}

func ApparentTopocentric(*SPK, int32, AlmanacStation, TimeScales) (TopocentricApparent, error) {
	return TopocentricApparent{}, unavailable()
}

func AlmanacGeocentricEcliptic([3]float64, TimeScales) (float64, float64, error) {
	return 0, 0, unavailable()
}

func FrameGCRSToTEME([3]float64, [3]float64, TimeScales, bool) ([3]float64, [3]float64, error) {
	return [3]float64{}, [3]float64{}, unavailable()
}

func GCRSToTrueOfDateMatrix(TimeScales) ([3][3]float64, error) {
	return [3][3]float64{}, unavailable()
}

func FrameCatalogParametersAt(TerrestrialFrame, TerrestrialFrame, float64) (HelmertParameters, error) {
	return HelmertParameters{}, unavailable()
}

const (
	SunRisingValue  uint32 = 0
	SunSettingValue uint32 = 1
)
