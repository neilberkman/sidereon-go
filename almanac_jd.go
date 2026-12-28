package sidereon

import "sidereon.dev/go/v4/internal/native"

// AlmanacTimeScale selects TT or TDB for split-Julian-date almanac calculations.
type AlmanacTimeScale uint32

const (
	// AlmanacTimeScaleTT selects Terrestrial Time (TT).
	AlmanacTimeScaleTT AlmanacTimeScale = AlmanacTimeScale(native.AlmanacTimeScaleTTValue)
	// AlmanacTimeScaleTDB selects Barycentric Dynamical Time (TDB).
	AlmanacTimeScaleTDB AlmanacTimeScale = AlmanacTimeScale(native.AlmanacTimeScaleTDBValue)
)

// AlmanacJDWindow configures a split-Julian-date event search in TT or TDB.
type AlmanacJDWindow struct {
	// Start is the inclusive start split Julian date in Scale.
	Start JulianDate
	// End is the inclusive end split Julian date in Scale.
	End JulianDate
	// Scale selects TT or TDB for both inputs and returned event timestamps.
	Scale AlmanacTimeScale
	// StepSeconds is the coarse bracketing step size in seconds. A zero without
	// HasStepSeconds has the default of DefaultAlmanacSearch.
	StepSeconds float64
	// HasStepSeconds states StepSeconds when it is zero, which a search refuses.
	HasStepSeconds bool
	// TimeToleranceSeconds is the root-refinement tolerance in seconds. A zero
	// without HasTimeToleranceSeconds has the default of DefaultAlmanacSearch.
	TimeToleranceSeconds float64
	// HasTimeToleranceSeconds states TimeToleranceSeconds when it is zero.
	HasTimeToleranceSeconds bool
}

// SeasonEventJD records an equinox or solstice at a split TT or TDB Julian date.
type SeasonEventJD struct {
	// Time is the event split Julian date in the requested AlmanacTimeScale.
	Time JulianDate
	// Kind identifies the equinox or solstice.
	Kind SeasonKind
}

// MoonPhaseEventJD records a principal lunar phase at a split TT or TDB Julian date.
type MoonPhaseEventJD struct {
	// Time is the phase split Julian date in the requested AlmanacTimeScale.
	Time JulianDate
	// Kind identifies the lunar phase.
	Kind MoonPhaseKind
}

// EclipseEventJD records a lunar or solar eclipse at a split TT or TDB Julian date.
type EclipseEventJD struct {
	// TimeMaximum is the split Julian date of maximum eclipse in the requested AlmanacTimeScale.
	TimeMaximum JulianDate
	// Kind identifies the lunar or solar eclipse classification.
	Kind AlmanacEclipseKind
	// Magnitude is the dimensionless eclipse magnitude.
	Magnitude float64
	// MoonLatitudeDeg is the geocentric ecliptic latitude of the Moon in degrees.
	MoonLatitudeDeg float64
	// Gamma is the shadow-axis distance from the geocentre in Earth radii.
	Gamma float64
	// Uncertain reports whether the eclipse boundary classification is uncertain.
	Uncertain bool
}

func nativeAlmanacJDWindow(window AlmanacJDWindow) native.AlmanacJDWindow {
	if defaults, ok := almanacSearchDefaults(); ok {
		if window.StepSeconds == 0 && !window.HasStepSeconds {
			window.StepSeconds = defaults.StepSeconds
		}
		if window.TimeToleranceSeconds == 0 && !window.HasTimeToleranceSeconds {
			window.TimeToleranceSeconds = defaults.TimeToleranceSeconds
		}
	}
	return native.AlmanacJDWindow{
		Start:                native.JulianDate{Whole: window.Start.Whole, Fraction: window.Start.Fraction},
		End:                  native.JulianDate{Whole: window.End.Whole, Fraction: window.End.Fraction},
		Scale:                uint32(window.Scale),
		StepSeconds:          window.StepSeconds,
		TimeToleranceSeconds: window.TimeToleranceSeconds,
	}
}

func nativeOptionalSPK(spk *SPK) (*native.SPK, error) {
	if spk == nil {
		return nil, nil
	}
	if spk.handle == nil {
		return nil, ErrClosed
	}
	return spk.handle, nil
}

// AlmanacSeasonsJD finds equinoxes and solstices over a split TT or TDB Julian date interval.
// Passing a nil SPK selects the built-in analytic ephemeris. It covers TT Julian dates
// 2378495.0 to 2524595.0; other dates return StatusInvalidArgument.
func AlmanacSeasonsJD(spk *SPK, window AlmanacJDWindow) ([]SeasonEventJD, error) {
	nSPK, err := nativeOptionalSPK(spk)
	if err != nil {
		return nil, err
	}
	values, err := native.AlmanacSeasonsJD(nSPK, nativeAlmanacJDWindow(window))
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]SeasonEventJD, len(values))
	for i, v := range values {
		out[i] = SeasonEventJD{
			Time: JulianDate{Whole: v.Time.Whole, Fraction: v.Time.Fraction},
			Kind: SeasonKind(v.Kind),
		}
	}
	return out, nil
}

// AlmanacMoonPhasesJD finds principal lunar phases over a split TT or TDB Julian date interval.
// Passing a nil SPK selects the built-in analytic ephemeris. It covers TT Julian dates
// 2378495.0 to 2524595.0; other dates return StatusInvalidArgument.
func AlmanacMoonPhasesJD(spk *SPK, window AlmanacJDWindow) ([]MoonPhaseEventJD, error) {
	nSPK, err := nativeOptionalSPK(spk)
	if err != nil {
		return nil, err
	}
	values, err := native.AlmanacMoonPhasesJD(nSPK, nativeAlmanacJDWindow(window))
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]MoonPhaseEventJD, len(values))
	for i, v := range values {
		out[i] = MoonPhaseEventJD{
			Time: JulianDate{Whole: v.Time.Whole, Fraction: v.Time.Fraction},
			Kind: MoonPhaseKind(v.Kind),
		}
	}
	return out, nil
}

// AlmanacLunarSolarEclipsesJD finds lunar and solar eclipses over a split TT or TDB Julian date interval.
// Passing a nil SPK selects the built-in analytic ephemeris. It covers TT Julian dates
// 2378495.0 to 2524595.0; other dates return StatusInvalidArgument.
func AlmanacLunarSolarEclipsesJD(spk *SPK, window AlmanacJDWindow) ([]EclipseEventJD, error) {
	nSPK, err := nativeOptionalSPK(spk)
	if err != nil {
		return nil, err
	}
	values, err := native.AlmanacLunarSolarEclipsesJD(nSPK, nativeAlmanacJDWindow(window))
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]EclipseEventJD, len(values))
	for i, v := range values {
		out[i] = EclipseEventJD{
			TimeMaximum:     JulianDate{Whole: v.TimeMaximum.Whole, Fraction: v.TimeMaximum.Fraction},
			Kind:            AlmanacEclipseKind(v.Kind),
			Magnitude:       v.Magnitude,
			MoonLatitudeDeg: v.MoonLatitudeDeg,
			Gamma:           v.Gamma,
			Uncertain:       v.Uncertain,
		}
	}
	return out, nil
}

// AlmanacMoonPhaseDegJD evaluates the lunar phase angle in degrees at a split TT or TDB Julian date.
// Passing a nil SPK selects the built-in analytic ephemeris. It covers TT Julian dates
// 2378495.0 to 2524595.0; other dates return StatusInvalidArgument.
func AlmanacMoonPhaseDegJD(spk *SPK, at JulianDate, scale AlmanacTimeScale) (float64, error) {
	nSPK, err := nativeOptionalSPK(spk)
	if err != nil {
		return 0, err
	}
	v, err := native.AlmanacMoonPhaseDegJD(nSPK, native.JulianDate{Whole: at.Whole, Fraction: at.Fraction}, uint32(scale))
	return v, publicError(err)
}
