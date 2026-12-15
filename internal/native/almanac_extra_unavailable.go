//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

import "time"

type AlmanacStation struct {
	LatitudeDeg, LongitudeDeg, AltitudeKm float64
}

type BodyAzEl struct {
	AzimuthDeg, ElevationDeg, RangeKm float64
}

type MoonIlluminationValue struct {
	IlluminatedFraction, PhaseAngleDeg float64
}

type MoonElevationOptions struct {
	ElevationThresholdDeg, StepSeconds, TimeToleranceSeconds float64
}

type MoonElevationCrossing struct {
	Time         time.Time
	Kind         uint32
	ElevationDeg float64
}

type MoonTransit struct {
	Time         time.Time
	Kind         uint32
	ElevationDeg float64
}

type EclipseEvent struct {
	Time                              time.Time
	Kind                              uint32
	Magnitude, MoonLatitudeDeg, Gamma float64
	Uncertain                         bool
}

type MeridianTransit struct {
	Time        time.Time
	Kind        uint32
	AltitudeDeg float64
}

type MoonPhaseEvent struct {
	Time time.Time
	Kind uint32
}

type PlanetaryEvent struct {
	Time          time.Time
	Planet, Kind  uint32
	ElongationDeg float64
}

type SeasonEvent struct {
	Time time.Time
	Kind uint32
}

type Refraction struct {
	PressureMbar, TemperatureC float64
}

type ObserveOptions struct {
	HasPolarMotion         bool
	XPRad, YPRad           float64
	HasRefraction          bool
	Refraction             Refraction
	Deflection, Aberration bool
}

type Equatorial struct {
	RightAscensionDeg, RightAscensionHours, DeclinationDeg, DistanceKm float64
}

type Horizontal struct {
	AzimuthDeg, ElevationDeg, RangeKm float64
}

type Ecliptic struct {
	LongitudeDeg, LatitudeDeg, DistanceKm float64
}

type BodyObservation struct {
	Astrometric, ApparentICRS, Apparent Equatorial
	Horizontal                          Horizontal
	HourAngleDeg, HourAngleHours        float64
	Ecliptic                            Ecliptic
	Reduced                             bool
}

type SurfacePoint struct {
	LatitudeDeg, LongitudeDeg float64
}

const (
	AlmanacEclipseLunarPenumbral uint32 = 0
	AlmanacEclipseLunarPartial   uint32 = 1
	AlmanacEclipseLunarTotal     uint32 = 2
	AlmanacEclipseSolarPartial   uint32 = 3
	AlmanacEclipseSolarAnnular   uint32 = 4
	AlmanacEclipseSolarTotal     uint32 = 5
	AlmanacEclipseSolarHybrid    uint32 = 6
)

func SunMoonECI(float64) ([3]float64, [3]float64, error) {
	return [3]float64{}, [3]float64{}, unavailable()
}
func SunMoonECEF(time.Time) ([3]float64, [3]float64, error) {
	return [3]float64{}, [3]float64{}, unavailable()
}
func SunMoonECIBatch([]time.Time) ([][3]float64, [][3]float64, error) {
	return nil, nil, unavailable()
}
func SunMoonECEFBatch([]time.Time) ([][3]float64, [][3]float64, error) {
	return nil, nil, unavailable()
}
func SunAngle([3]float64, [3]float64) (float64, error) {
	return 0, unavailable()
}
func MoonAngle([3]float64, [3]float64) (float64, error) {
	return 0, unavailable()
}
func SunElevation([3]float64, [3]float64) (float64, error) {
	return 0, unavailable()
}
func NutationIAU2000A(float64) (float64, float64, error) {
	return 0, 0, unavailable()
}
func NutationMeanObliquity(float64) (float64, error) {
	return 0, unavailable()
}
func NutationFundamentalArguments(float64) ([5]float64, error) {
	return [5]float64{}, unavailable()
}
func NutationEquationOfEquinoxesTerms(float64) (float64, error) {
	return 0, unavailable()
}
func NutationMatrix(float64, float64, float64) ([3][3]float64, error) {
	return [3][3]float64{}, unavailable()
}
func PrecessionMatrix(float64) ([3][3]float64, error) {
	return [3][3]float64{}, unavailable()
}
func PrecessionICRSToJ2000Matrix() ([3][3]float64, error) {
	return [3][3]float64{}, unavailable()
}
func SunAzEl(AlmanacStation, time.Time) (BodyAzEl, error) {
	return BodyAzEl{}, unavailable()
}
func MoonAzEl(AlmanacStation, time.Time) (BodyAzEl, error) {
	return BodyAzEl{}, unavailable()
}
func MoonElevation(AlmanacStation, time.Time) (float64, error) {
	return 0, unavailable()
}
func MoonIllumination(AlmanacStation, time.Time) (MoonIlluminationValue, error) {
	return MoonIlluminationValue{}, unavailable()
}
func MoonElevationOptionsDefaults() (MoonElevationOptions, error) {
	return MoonElevationOptions{}, unavailable()
}
func FindMoonCrossings(AlmanacStation, time.Time, time.Time, *MoonElevationOptions) ([]MoonElevationCrossing, error) {
	return nil, unavailable()
}
func FindMoonTransits(AlmanacStation, time.Time, time.Time, float64, float64) ([]MoonTransit, error) {
	return nil, unavailable()
}
func ObserveOptionsDefaults() (ObserveOptions, error) {
	return ObserveOptions{}, unavailable()
}
func Observe(AlmanacStation, time.Time, uint32, *SPK, int32, *[3]float64, *[3]float64, *ObserveOptions) (BodyObservation, error) {
	return BodyObservation{}, unavailable()
}
func ObserveSPKBody(AlmanacStation, time.Time, *SPK, int32) (BodyObservation, error) {
	return BodyObservation{}, unavailable()
}
func SolidEarthTide([3]float64, [3]float64, [3]float64, int, int, int, float64) ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func SolidEarthPoleTide([3]float64, int, int, int, float64, float64, float64) ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func OceanTideLoading([3]float64, int, int, int, float64, OceanLoadingBLQ) ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func SubSolarPoint([3]float64) (SurfacePoint, error) {
	return SurfacePoint{}, unavailable()
}
func SubObserverPoint([3]float64, float64, float64, float64) (SurfacePoint, error) {
	return SurfacePoint{}, unavailable()
}
func TerminatorLatitude(float64, float64, float64) (float64, error) {
	return 0, unavailable()
}
func ParallacticAngle(float64, float64, float64) (float64, error) {
	return 0, unavailable()
}
func PhaseAngle([3]float64, [3]float64, [3]float64) (float64, error) {
	return 0, unavailable()
}
func PositionAngle(float64, float64, float64, float64) (float64, error) {
	return 0, unavailable()
}
func AlmanacSeasons(*SPK, time.Time, time.Time, float64, float64) ([]SeasonEvent, error) {
	return nil, unavailable()
}
func AlmanacMoonPhases(*SPK, time.Time, time.Time, float64, float64) ([]MoonPhaseEvent, error) {
	return nil, unavailable()
}
func AlmanacPlanetaryEvents(*SPK, uint32, uint32, time.Time, time.Time, float64, float64) ([]PlanetaryEvent, error) {
	return nil, unavailable()
}
func AlmanacEclipses(*SPK, time.Time, time.Time, float64, float64) ([]EclipseEvent, error) {
	return nil, unavailable()
}
func AlmanacMeridianTransits(*SPK, AlmanacStation, uint32, uint32, time.Time, time.Time, float64, float64) ([]MeridianTransit, error) {
	return nil, unavailable()
}
