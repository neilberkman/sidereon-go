package sidereon

import "sidereon.dev/go/v4/internal/native"

// LeapSecondState tells whether a file of leap seconds can be used at a date.
type LeapSecondState uint32

const (
	// LeapSecondsValid means the file has not expired.
	LeapSecondsValid LeapSecondState = LeapSecondState(native.LeapSecondsValidValue)
	// LeapSecondsExpired means the file has expired: a later leap second may be missing.
	LeapSecondsExpired LeapSecondState = LeapSecondState(native.LeapSecondsExpiredValue)
	// LeapSecondsUnspecified means the file states no date of expiry.
	LeapSecondsUnspecified LeapSecondState = LeapSecondState(native.LeapSecondsUnspecifiedValue)
)

// LeapSecondExpiration is the state of a file of leap seconds at a date.
type LeapSecondExpiration struct {
	// State tells whether the file has expired.
	State LeapSecondState
	// ExpiresMJD is the Modified Julian Date of the expiry, zero without one.
	ExpiresMJD int32
	// DaysExpired is the number of whole days since the expiry.
	DaysExpired int32
}

// LeapSecondExpiration tells whether this file of leap seconds has expired at a UTC
// Modified Julian Date.
func (f *EOPFile) LeapSecondExpiration(mjdUTC int32) (LeapSecondExpiration, error) {
	if f == nil || f.native == nil {
		return LeapSecondExpiration{}, ErrClosed
	}
	value, err := f.native.LeapSecondExpiration(mjdUTC)
	return LeapSecondExpiration{State: LeapSecondState(value.State), ExpiresMJD: value.ExpiresMJD, DaysExpired: value.DaysExpired}, publicError(err)
}

// UT1Entries returns the UT1 entries of a C04 or finals file, as NewTimeTables takes
// them. Nil options take the defaults.
func (f *EOPFile) UT1Entries(options *EOPConversionOptions) ([]UT1Entry, error) {
	file, _, conversion, err := nativeEOPInput(f, nil, options)
	if err != nil {
		return nil, err
	}
	values, err := file.UT1Entries(conversion)
	return orbitMap(values, publicUT1Entry), publicError(err)
}

// PolarMotionSample has the coordinates of the pole at an epoch.
type PolarMotionSample struct {
	// EpochTDBSeconds is the epoch in TDB seconds past J2000.
	EpochTDBSeconds float64
	// XpRad and YpRad are the coordinates in radians.
	XpRad, YpRad float64
}

func publicPolarMotionSamples(values []native.PolarMotionSample, err error) ([]PolarMotionSample, error) {
	return orbitMap(values, func(value native.PolarMotionSample) PolarMotionSample { return PolarMotionSample(value) }), publicError(err)
}

// PolarMotionSamples returns the coordinates of the pole of a C04 or finals file, as
// NewEOPPolarMotionProvider takes them. A nil leapFile takes the built-in leap seconds,
// and nil options take the defaults.
func (f *EOPFile) PolarMotionSamples(leapFile *EOPFile, options *EOPConversionOptions) ([]PolarMotionSample, error) {
	file, leap, conversion, err := nativeEOPInput(f, leapFile, options)
	if err != nil {
		return nil, err
	}
	return publicPolarMotionSamples(file.PolarMotionSamples(leap, conversion))
}

func publicIERS2010Samples(values []native.IERS2010EopSample, err error) ([]IERS2010EopSample, error) {
	return orbitMap(values, func(value native.IERS2010EopSample) IERS2010EopSample { return IERS2010EopSample(value) }), publicError(err)
}

// IERS2010Samples returns the days of a C04 or finals file, as
// NewIERS2010EarthOrientationProvider takes them. A length of day or a pole offset that
// the file leaves out is NaN if the options keep it.
func (f *EOPFile) IERS2010Samples(options *EOPConversionOptions) ([]IERS2010EopSample, error) {
	file, _, conversion, err := nativeEOPInput(f, nil, options)
	if err != nil {
		return nil, err
	}
	return publicIERS2010Samples(file.IERS2010Samples(conversion))
}

// NewEOPPolarMotionProvider makes a provider from samples, at least two in the order of
// their epochs. Nil tables are the built-in ones. The provider refuses an epoch outside
// the table of UT1; with permissiveUT1 it takes the long-term UT1.
func NewEOPPolarMotionProvider(samples []PolarMotionSample, tables *TimeTables, permissiveUT1 bool) (*EOPPolarMotionProvider, error) {
	handle, err := nativeOptionalTables(tables)
	if err != nil {
		return nil, err
	}
	provider, err := native.NewEOPPolarMotionProvider(
		orbitMap(samples, func(value PolarMotionSample) native.PolarMotionSample { return native.PolarMotionSample(value) }), handle, permissiveUT1)
	if err != nil {
		return nil, publicError(err)
	}
	return &EOPPolarMotionProvider{native: provider}, nil
}

// PolarMotionAtTDBSeconds returns the coordinates of the pole at TDB seconds past J2000,
// interpolated linearly between the samples.
func (p *EOPPolarMotionProvider) PolarMotionAtTDBSeconds(epochTDBSeconds float64) (PolarMotionSample, error) {
	if p == nil || p.native == nil {
		return PolarMotionSample{}, ErrClosed
	}
	value, err := p.native.PolarMotionAtTDBSeconds(epochTDBSeconds)
	return PolarMotionSample(value), publicError(err)
}

// NewIERS2010EarthOrientationProviderWithTables is NewIERS2010EarthOrientationProvider
// with time tables of the caller. Nil tables are the built-in ones. A provider without
// samples refuses every epoch until WithValidity makes it permissive.
func NewIERS2010EarthOrientationProviderWithTables(samples []IERS2010EopSample, tables *TimeTables) (*IERS2010EarthOrientationProvider, error) {
	handle, err := nativeOptionalTables(tables)
	if err != nil {
		return nil, err
	}
	value, err := native.NewIERS2010EarthOrientationProviderWithTables(orbitMap(samples, nativeIERS2010EopSample), handle)
	if err != nil {
		return nil, publicError(err)
	}
	return publicIERS2010EarthOrientationProvider(value), nil
}

// EarthOrientationFromTimeScales returns the orientation of the Earth at time scales with
// the coordinates of the pole in arcseconds. Scales whose UT1Degraded is set are refused
// with StatusUT1OutsideCoverage; with permissiveUT1 their UT1 is taken, and the reason
// tells so.
func EarthOrientationFromTimeScales(scales TimeScales, xpArcsec, ypArcsec float64, permissiveUT1 bool) (EarthOrientation, UT1DegradeReason, error) {
	value, reason, err := native.EarthOrientationFromTimeScales(nativeTimeScales(scales), xpArcsec, ypArcsec, permissiveUT1)
	if err != nil {
		return EarthOrientation{}, UT1NotDegraded, publicError(err)
	}
	return publicEarthOrientation(value), UT1DegradeReason(reason), nil
}

// ITRFToGCRFStateKm rotates a position in kilometres and a velocity in kilometres per
// second from the ITRF to the GCRF with TT, UT1 and polar motion in arcseconds. The
// velocity includes the part of the rotation of the Earth.
func ITRFToGCRFStateKm(positionKm, velocityKmPerS [3]float64, scales TimeScales, xpArcsec, ypArcsec float64) (outPositionKm, outVelocityKmPerS [3]float64, err error) {
	outPositionKm, outVelocityKmPerS, err = native.ITRFToGCRFStateKm(positionKm, velocityKmPerS, nativeTimeScales(scales), xpArcsec, ypArcsec)
	return outPositionKm, outVelocityKmPerS, publicError(err)
}

// GCRFToITRFStateKm is the inverse of ITRFToGCRFStateKm.
func GCRFToITRFStateKm(positionKm, velocityKmPerS [3]float64, scales TimeScales, xpArcsec, ypArcsec float64) (outPositionKm, outVelocityKmPerS [3]float64, err error) {
	outPositionKm, outVelocityKmPerS, err = native.GCRFToITRFStateKm(positionKm, velocityKmPerS, nativeTimeScales(scales), xpArcsec, ypArcsec)
	return outPositionKm, outVelocityKmPerS, publicError(err)
}

// ITRFToGCRFStateKmAtTDBSeconds rotates a position in kilometres and a velocity in
// kilometres per second with the provider's IERS 2010 rotation at the TDB epoch.
func (provider *IERS2010EarthOrientationProvider) ITRFToGCRFStateKmAtTDBSeconds(positionKm, velocityKmPerS [3]float64, epochTDBSeconds float64) (outPositionKm, outVelocityKmPerS [3]float64, err error) {
	outPositionKm, outVelocityKmPerS, err = native.IERS2010StateKmAtTDBSeconds(nativeIERS2010EarthOrientationProviderHandle(provider), false, positionKm, velocityKmPerS, epochTDBSeconds)
	return outPositionKm, outVelocityKmPerS, publicError(err)
}

// GCRFToITRFStateKmAtTDBSeconds is the inverse of ITRFToGCRFStateKmAtTDBSeconds.
func (provider *IERS2010EarthOrientationProvider) GCRFToITRFStateKmAtTDBSeconds(positionKm, velocityKmPerS [3]float64, epochTDBSeconds float64) (outPositionKm, outVelocityKmPerS [3]float64, err error) {
	outPositionKm, outVelocityKmPerS, err = native.IERS2010StateKmAtTDBSeconds(nativeIERS2010EarthOrientationProviderHandle(provider), true, positionKm, velocityKmPerS, epochTDBSeconds)
	return outPositionKm, outVelocityKmPerS, publicError(err)
}

func nativeIGSERPEvalOptions(options *IGSERPEvalOptions) *native.IGSERPEvalOptions {
	if options == nil {
		return nil
	}
	return &native.IGSERPEvalOptions{RestoreZonalTides: options.RestoreZonalTides, Extrapolate: options.Extrapolate}
}

// Evaluate is EvaluateAtUTCMJD at an instant of any time scale.
func (e *IGSERP) Evaluate(instant ClockEpoch, options *IGSERPEvalOptions) (IGSERPValue, error) {
	if e == nil || e.native == nil {
		return IGSERPValue{}, ErrClosed
	}
	value, err := e.native.Evaluate(nativeClockEpoch(instant), nativeIGSERPEvalOptions(options))
	return IGSERPValue(value), publicError(err)
}

// HasZonalTidesRemoved reports whether UT1 or the length of day of the file has the zonal
// tides removed.
func (e *IGSERP) HasZonalTidesRemoved() (bool, error) {
	if e == nil || e.native == nil {
		return false, ErrClosed
	}
	value, err := e.native.HasZonalTidesRemoved()
	return value, publicError(err)
}

// RestoreZonalTides returns a copy with the zonal tides of the IERS Conventions 2010 back
// in UT1 and in the length of day. A file without removed tides is copied as it is. The
// caller closes the copy.
func (e *IGSERP) RestoreZonalTides() (*IGSERP, error) {
	if e == nil || e.native == nil {
		return nil, ErrClosed
	}
	value, err := e.native.RestoreZonalTides()
	if err != nil {
		return nil, publicError(err)
	}
	return &IGSERP{native: value}, nil
}

// PolarMotionSamples returns the coordinates of the pole of the file, as
// NewEOPPolarMotionProvider takes them.
func (e *IGSERP) PolarMotionSamples() ([]PolarMotionSample, error) {
	if e == nil || e.native == nil {
		return nil, ErrClosed
	}
	return publicPolarMotionSamples(e.native.PolarMotionSamples())
}

// IERS2010Samples returns the samples that ToIERS2010ProviderWithPolicy makes its
// provider from.
func (e *IGSERP) IERS2010Samples(restoreZonalTides bool, missingCelestialPole EOPMissingFieldPolicy) ([]IERS2010EopSample, error) {
	if e == nil || e.native == nil {
		return nil, ErrClosed
	}
	return publicIERS2010Samples(e.native.IERS2010Samples(restoreZonalTides, uint32(missingCelestialPole)))
}

// ZonalTideCorrection is the part of the zonal tides in the rotation of the Earth.
type ZonalTideCorrection struct {
	// UT1S is the part of UT1 in seconds.
	UT1S float64
	// LODSPerDay is the part of the length of day in seconds per day.
	LODSPerDay float64
	// RotationRateRadPerS is the part of the rotation rate in radians per second.
	RotationRateRadPerS float64
}

// ZonalTideUT1RCorrection returns UT1 minus UT1R, the zonal tides with periods up to 35
// days, at TT Julian centuries since J2000.
func ZonalTideUT1RCorrection(centuriesTT float64) (ZonalTideCorrection, error) {
	value, err := native.ZonalTideUT1RCorrection(centuriesTT)
	return ZonalTideCorrection(value), publicError(err)
}

// ZonalTideUT1SCorrection returns UT1 minus UT1S, the zonal tides of all periods, at TT
// Julian centuries since J2000.
func ZonalTideUT1SCorrection(centuriesTT float64) (ZonalTideCorrection, error) {
	value, err := native.ZonalTideUT1SCorrection(centuriesTT)
	return ZonalTideCorrection(value), publicError(err)
}

// LunisolarFundamentalArguments returns the arguments l, l', F, D and Omega of the Sun
// and the Moon in radians at TT Julian centuries since J2000.
func LunisolarFundamentalArguments(centuriesTT float64) ([5]float64, error) {
	value, err := native.LunisolarFundamentalArguments(centuriesTT)
	return value, publicError(err)
}
