package sidereon

import (
	"time"

	"sidereon.dev/go/v4/internal/native"
)

// SunAzElWithValidity is SunAzEl with a stated rule for instants outside the UT1 table.
// Without permissiveUT1 they are refused with StatusUT1OutsideCoverage; with it they take
// the long-term UT1, and the reason tells so.
func SunAzElWithValidity(station AlmanacStation, epoch time.Time, permissiveUT1 bool) (BodyAzEl, UT1DegradeReason, error) {
	value, reason, err := native.SunAzElWithValidity(nativeAlmanacStation(station), epoch, permissiveUT1)
	return publicBodyAzEl(value), UT1DegradeReason(reason), publicError(err)
}

// MoonAzElWithValidity is MoonAzEl with the rule for UT1 of SunAzElWithValidity.
func MoonAzElWithValidity(station AlmanacStation, epoch time.Time, permissiveUT1 bool) (BodyAzEl, UT1DegradeReason, error) {
	value, reason, err := native.MoonAzElWithValidity(nativeAlmanacStation(station), epoch, permissiveUT1)
	return publicBodyAzEl(value), UT1DegradeReason(reason), publicError(err)
}

// MoonIlluminationWithValidity is MoonIlluminationAt with the rule for UT1 of
// SunAzElWithValidity.
func MoonIlluminationWithValidity(station AlmanacStation, epoch time.Time, permissiveUT1 bool) (MoonIllumination, UT1DegradeReason, error) {
	value, reason, err := native.MoonIlluminationWithValidity(nativeAlmanacStation(station), epoch, permissiveUT1)
	return MoonIllumination{IlluminatedFraction: value.IlluminatedFraction, PhaseAngleDeg: value.PhaseAngleDeg}, UT1DegradeReason(reason), publicError(err)
}

// SunElevationOptions configures a search for crossings of an elevation by the Sun.
//
// A zero in a field without its flag counts as not stated: the engine's default applies.
type SunElevationOptions struct {
	// ElevationThresholdDeg is the elevation of the centre of the Sun in degrees: -0.833
	// for sunrise and sunset with refraction, 0 without, and -6, -12 and -18 for the civil,
	// nautical and astronomical twilight.
	ElevationThresholdDeg float64
	// HasElevationThresholdDeg states ElevationThresholdDeg when it is zero.
	HasElevationThresholdDeg bool
	// StepSeconds is the sampling step in seconds.
	StepSeconds float64
	// HasStepSeconds states StepSeconds when it is zero, which a search refuses.
	HasStepSeconds bool
	// TimeToleranceSeconds is the tolerance of the time of a crossing in seconds.
	TimeToleranceSeconds float64
	// HasTimeToleranceSeconds states TimeToleranceSeconds when it is zero.
	HasTimeToleranceSeconds bool
}

// DefaultSunElevationOptions returns the engine's options for sunrise and sunset.
func DefaultSunElevationOptions() (SunElevationOptions, error) {
	value, err := native.SunElevationOptionsDefaults()
	return SunElevationOptions{
		HasElevationThresholdDeg: true, ElevationThresholdDeg: value.ElevationThresholdDeg,
		HasStepSeconds: true, StepSeconds: value.StepSeconds,
		HasTimeToleranceSeconds: true, TimeToleranceSeconds: value.TimeToleranceSeconds,
	}, publicError(err)
}

// SunRiseSetKind is the direction of a crossing.
type SunRiseSetKind uint32

const (
	// SunRising is a crossing upwards: sunrise, or dawn for a threshold of twilight.
	SunRising SunRiseSetKind = SunRiseSetKind(native.SunRisingValue)
	// SunSetting is a crossing downwards: sunset, or dusk for a threshold of twilight.
	SunSetting SunRiseSetKind = SunRiseSetKind(native.SunSettingValue)
)

// SunElevationCrossing is a time when the Sun crosses the elevation of a search.
type SunElevationCrossing struct {
	// Time is the UTC time.
	Time time.Time
	// Kind is the direction.
	Kind SunRiseSetKind
	// ElevationDeg is the elevation at the time in degrees.
	ElevationDeg float64
}

// FindSunElevationCrossings returns the times when the Sun crosses an elevation over a
// station: sunrise and sunset, or the ends of a twilight. Nil options take the defaults.
// The rule for UT1 is that of SunAzElWithValidity for every instant of the search.
func FindSunElevationCrossings(station AlmanacStation, start, end time.Time, options *SunElevationOptions, permissiveUT1 bool) ([]SunElevationCrossing, UT1DegradeReason, error) {
	if options == nil {
		options = &SunElevationOptions{}
	}
	search := sunElevationOptionsDefaults.complete(*options)
	values, reason, err := native.FindSunElevationCrossings(nativeAlmanacStation(station), start, end, native.SunElevationOptions{
		ElevationThresholdDeg: search.ElevationThresholdDeg, StepSeconds: search.StepSeconds, TimeToleranceSeconds: search.TimeToleranceSeconds,
	}, permissiveUT1)
	if err != nil {
		return nil, UT1NotDegraded, publicError(err)
	}
	return orbitMap(values, func(value native.SunElevationCrossing) SunElevationCrossing {
		return SunElevationCrossing{Time: value.Time, Kind: SunRiseSetKind(value.Kind), ElevationDeg: value.ElevationDeg}
	}), UT1DegradeReason(reason), nil
}

// FindMoonElevationCrossingsWithValidity is FindMoonElevationCrossings with the rule for
// UT1 of SunAzElWithValidity for every instant of the search.
func FindMoonElevationCrossingsWithValidity(station AlmanacStation, start, end time.Time, options *MoonElevationOptions, permissiveUT1 bool) ([]MoonElevationCrossing, UT1DegradeReason, error) {
	if options == nil {
		options = &MoonElevationOptions{}
	}
	search := moonElevationOptionsDefaults.complete(*options)
	values, reason, err := native.FindMoonElevationCrossingsWithValidity(nativeAlmanacStation(station), start, end, native.MoonElevationOptions{
		ElevationThresholdDeg: search.ElevationThresholdDeg, StepSeconds: search.StepSeconds, TimeToleranceSeconds: search.TimeToleranceSeconds,
	}, permissiveUT1)
	if err != nil {
		return nil, UT1NotDegraded, publicError(err)
	}
	return orbitMap(values, func(value native.MoonElevationCrossing) MoonElevationCrossing {
		return MoonElevationCrossing{Time: value.Time, Kind: MoonRiseSetKind(value.Kind), ElevationDeg: value.ElevationDeg}
	}), UT1DegradeReason(reason), nil
}

// FindMoonTransitsWithValidity is FindMoonTransits with the rule for UT1 of
// SunAzElWithValidity for every instant of the search.
func FindMoonTransitsWithValidity(station AlmanacStation, start, end time.Time, stepSeconds, toleranceSeconds float64, permissiveUT1 bool) ([]MoonTransit, UT1DegradeReason, error) {
	values, reason, err := native.FindMoonTransitsWithValidity(nativeAlmanacStation(station), start, end, stepSeconds, toleranceSeconds, permissiveUT1)
	if err != nil {
		return nil, UT1NotDegraded, publicError(err)
	}
	return orbitMap(values, func(value native.MoonTransit) MoonTransit {
		return MoonTransit{Time: value.Time, Kind: MoonTransitKind(value.Kind), ElevationDeg: value.ElevationDeg}
	}), UT1DegradeReason(reason), nil
}

// AlmanacMeridianTransitsWithValidity is AlmanacMeridianTransits with the rule for UT1 of
// SunAzElWithValidity for every instant of the search.
func AlmanacMeridianTransitsWithValidity(spk *SPK, station AlmanacStation, body TransitBodyKind, planet Planet, start, end time.Time, stepSeconds, toleranceSeconds float64, permissiveUT1 bool) ([]MeridianTransit, UT1DegradeReason, error) {
	handle, err := nativeOptionalSPK(spk)
	if err != nil {
		return nil, UT1NotDegraded, err
	}
	values, reason, err := native.AlmanacMeridianTransitsWithValidity(handle, nativeAlmanacStation(station), uint32(body), uint32(planet), start, end, stepSeconds, toleranceSeconds, permissiveUT1)
	if err != nil {
		return nil, UT1NotDegraded, publicError(err)
	}
	return orbitMap(values, func(value native.MeridianTransit) MeridianTransit {
		return MeridianTransit{Time: value.Time, Kind: CulminationKind(value.Kind), AltitudeDeg: value.AltitudeDeg}
	}), UT1DegradeReason(reason), nil
}

// nativeObserveInput checks the options of an observation, and the kernel.
func nativeObserveInput(target ObserveTargetKind, spk *SPK, options *ObserveOptions) (*native.SPK, *native.ObserveOptions, error) {
	use := anyUse
	if target == ObserveSun || target == ObserveMoon {
		use = analyticBody
	}
	if err := checkModes(use, options); err != nil {
		return nil, nil, err
	}
	handle, err := nativeOptionalSPK(spk)
	if err != nil {
		return nil, nil, err
	}
	options = observeOptionsDefaults.completePointer(options)
	if options == nil {
		return handle, nil, nil
	}
	return handle, &native.ObserveOptions{
		HasPolarMotion: options.HasPolarMotion, XPRad: options.XPRad, YPRad: options.YPRad,
		HasRefraction: options.HasRefraction, Refraction: native.Refraction{PressureMbar: options.Refraction.PressureMbar, TemperatureC: options.Refraction.TemperatureC},
		Deflection: options.Deflection, Aberration: options.Aberration,
	}, nil
}

// ObserveBodyWithValidity is ObserveBody with the rule for UT1 of SunAzElWithValidity.
func ObserveBodyWithValidity(station AlmanacStation, epoch time.Time, target ObserveTargetKind, spk *SPK, naifID int32, positionKm, velocityKmPerS *[3]float64, options *ObserveOptions, permissiveUT1 bool) (BodyObservation, UT1DegradeReason, error) {
	handle, observe, err := nativeObserveInput(target, spk, options)
	if err != nil {
		return BodyObservation{}, UT1NotDegraded, err
	}
	value, reason, err := native.ObserveWithValidity(nativeAlmanacStation(station), epoch, uint32(target), handle, naifID, positionKm, velocityKmPerS, observe, permissiveUT1)
	return publicObservation(value), UT1DegradeReason(reason), publicError(err)
}

// ObserveBodyAtTimeScales is ObserveBody at time scales of the caller, such as those of
// TimeScalesFromScaleWithTables. Scales whose UT1Degraded is set are refused;
// WithUT1Validity accepts them.
func ObserveBodyAtTimeScales(station AlmanacStation, scales TimeScales, target ObserveTargetKind, spk *SPK, naifID int32, positionKm, velocityKmPerS *[3]float64, options *ObserveOptions) (BodyObservation, error) {
	handle, observe, err := nativeObserveInput(target, spk, options)
	if err != nil {
		return BodyObservation{}, err
	}
	value, err := native.ObserveAtTimeScales(nativeAlmanacStation(station), nativeTimeScales(scales), uint32(target), handle, naifID, positionKm, velocityKmPerS, observe)
	return publicObservation(value), publicError(err)
}

// ObserveSPKBodyWithValidity is ObserveSPKBody with the rule for UT1 of
// SunAzElWithValidity.
func ObserveSPKBodyWithValidity(station AlmanacStation, epoch time.Time, spk *SPK, naifID int32, permissiveUT1 bool) (BodyObservation, UT1DegradeReason, error) {
	if spk == nil || spk.handle == nil {
		return BodyObservation{}, UT1NotDegraded, ErrClosed
	}
	value, reason, err := native.ObserveSPKBodyWithValidity(nativeAlmanacStation(station), epoch, spk.handle, naifID, permissiveUT1)
	return publicObservation(value), UT1DegradeReason(reason), publicError(err)
}

// SunMoonECEFWithPolarMotion returns the positions of the Sun and the Moon in metres in
// the Earth-fixed frame, with the coordinates of the pole in radians and at time scales of
// the caller. Without polar motion they are those of SunMoonECEF.
func SunMoonECEFWithPolarMotion(scales TimeScales, xpRad, ypRad float64) (sunM, moonM [3]float64, err error) {
	sunM, moonM, err = native.SunMoonECEFWithPolarMotion(nativeTimeScales(scales), xpRad, ypRad)
	return sunM, moonM, publicError(err)
}

// AlmanacMoonPhaseDeg returns the phase angle of the Moon at a UTC time in degrees from 0
// to 360: the ecliptic longitude of the Moon less that of the Sun, 0 at new moon and 180
// at full moon. A nil spk takes the analytic Sun and Moon.
func AlmanacMoonPhaseDeg(spk *SPK, epoch time.Time) (float64, error) {
	handle, err := nativeOptionalSPK(spk)
	if err != nil {
		return 0, err
	}
	value, err := native.AlmanacMoonPhaseDeg(handle, epoch)
	return value, publicError(err)
}

// ApparentGeocentric returns the apparent position of a body from the centre of the Earth
// in metres, in the true equator and equinox of date. A nil spk takes the analytic Sun
// (NAIF 10) and Moon (NAIF 301); every other body has to be in a kernel.
func ApparentGeocentric(spk *SPK, naifID int32, scales TimeScales) ([3]float64, error) {
	handle, err := nativeOptionalSPK(spk)
	if err != nil {
		return [3]float64{}, err
	}
	value, err := native.ApparentGeocentric(handle, naifID, nativeTimeScales(scales))
	return value, publicError(err)
}

// TopocentricApparent is the apparent direction of a body at a station.
type TopocentricApparent struct {
	// RightAscensionDeg is the right ascension of date in degrees from 0 to 360.
	RightAscensionDeg float64
	// DeclinationDeg is the declination of date in degrees.
	DeclinationDeg float64
	// DistanceKm is the distance from the station in kilometres.
	DistanceKm float64
	// HourAngleDeg is the hour angle in degrees from -180 to 180, positive to the west.
	HourAngleDeg float64
	// AltitudeDeg is the altitude without refraction in degrees.
	AltitudeDeg float64
}

// ApparentTopocentric returns the apparent direction of a body at a station. The kernel is
// that of ApparentGeocentric. Scales whose UT1Degraded is set are refused;
// WithUT1Validity accepts them.
func ApparentTopocentric(spk *SPK, naifID int32, station AlmanacStation, scales TimeScales) (TopocentricApparent, error) {
	handle, err := nativeOptionalSPK(spk)
	if err != nil {
		return TopocentricApparent{}, err
	}
	value, err := native.ApparentTopocentric(handle, naifID, nativeAlmanacStation(station), nativeTimeScales(scales))
	return TopocentricApparent(value), publicError(err)
}

// AlmanacGeocentricEcliptic converts a position of ApparentGeocentric to the true ecliptic
// longitude, from 0 to 360, and latitude of date in degrees.
func AlmanacGeocentricEcliptic(positionM [3]float64, scales TimeScales) (longitudeDeg, latitudeDeg float64, err error) {
	longitudeDeg, latitudeDeg, err = native.AlmanacGeocentricEcliptic(positionM, nativeTimeScales(scales))
	return longitudeDeg, latitudeDeg, publicError(err)
}

// FrameGCRSToTEME transforms a GCRS position in kilometres and velocity in kilometres per
// second to TEME. It is the inverse of FrameTEMEToGCRS with the same skyfieldCompatible.
func FrameGCRSToTEME(positionKm, velocityKmPerS [3]float64, scales TimeScales, skyfieldCompatible bool) (outPositionKm, outVelocityKmPerS [3]float64, err error) {
	outPositionKm, outVelocityKmPerS, err = native.FrameGCRSToTEME(positionKm, velocityKmPerS, nativeTimeScales(scales), skyfieldCompatible)
	return outPositionKm, outVelocityKmPerS, publicError(err)
}

// GCRSToTrueOfDateMatrix returns the rotation from the GCRS to the true equator and
// equinox of date: the frame bias, the precession and the nutation.
func GCRSToTrueOfDateMatrix(scales TimeScales) (Matrix3, error) {
	value, err := native.GCRSToTrueOfDateMatrix(nativeTimeScales(scales))
	return Matrix3(value), publicError(err)
}

// FrameCatalogParametersAt returns the parameters of a published transformation at a
// decimal year: those of FrameCatalogEntry with their rates applied.
func FrameCatalogParametersAt(from, to TerrestrialFrame, epochYear float64) (HelmertParameters, error) {
	value, err := native.FrameCatalogParametersAt(native.TerrestrialFrame(from), native.TerrestrialFrame(to), epochYear)
	return HelmertParameters(value), publicError(err)
}
