package sidereon

import (
	"math"
	"reflect"

	"sidereon.dev/go/v4/internal/native"
)

// SP3OrbitClass selects a standard earth-fixed satellite-speed bound.
type SP3OrbitClass uint32

const (
	// SP3OrbitClassMEOGNSS covers GNSS medium-earth-orbit satellites.
	SP3OrbitClassMEOGNSS SP3OrbitClass = iota
	// SP3OrbitClassGeosynchronous covers geostationary and inclined-geosynchronous satellites.
	SP3OrbitClassGeosynchronous
	// SP3OrbitClassLEO covers low-earth-orbit satellites.
	SP3OrbitClassLEO
)

// SP3SpeedBoundKind selects the adjacent-pair speed check. The zero value is
// the engine's default.
type SP3SpeedBoundKind uint32

const (
	// SP3SpeedBoundOrbitClass uses the selected orbit class's physical bound.
	SP3SpeedBoundOrbitClass SP3SpeedBoundKind = iota
	// SP3SpeedBoundNone disables the adjacent-pair speed check.
	SP3SpeedBoundNone
	// SP3SpeedBoundExplicit uses ExplicitMaxSpeedMPS.
	SP3SpeedBoundExplicit
)

// SP3ContinuityPolicy contains all native continuity-check options.
type SP3ContinuityPolicy struct {
	// SpeedBoundKind selects whether and how adjacent-pair speed is checked.
	SpeedBoundKind SP3SpeedBoundKind
	// OrbitClass selects the class bound when SpeedBoundKind is SP3SpeedBoundOrbitClass.
	OrbitClass SP3OrbitClass
	// ExplicitMaxSpeedMPS is the maximum speed when SpeedBoundKind is SP3SpeedBoundExplicit.
	ExplicitMaxSpeedMPS float64
	// ResidualToleranceEnabled controls whether hold-out residuals are checked.
	// Without a stated ResidualToleranceM the tolerance follows the
	// interpolation error of each sample, from limits of the satellite's orbit.
	// A sample that cannot be judged so is listed as untested and refuses the
	// verdict of a window it can influence.
	ResidualToleranceEnabled bool
	// HasResidualToleranceEnabled reports that ResidualToleranceEnabled is
	// stated, also when it is false. Otherwise the engine's default applies: the
	// check runs.
	HasResidualToleranceEnabled bool
	// ResidualToleranceM is one tolerance in metres for the residual of every
	// sample, in place of the one that follows the orbit.
	ResidualToleranceM float64
	// HasResidualToleranceM states ResidualToleranceM when it is zero.
	HasResidualToleranceM bool
	// OrbitTolerance holds the constants and orbit limits of the tolerance that
	// follows the orbit; nil has the engine's defaults. It is refused beside
	// ResidualToleranceM and without the check.
	OrbitTolerance *SP3OrbitResidualTolerance
	// GapThresholdFactor controls when a node gap splits interpolation coverage.
	GapThresholdFactor float64
}

// SP3OrbitLimits bounds the orbit of a satellite or of all satellites of a
// system.
type SP3OrbitLimits struct {
	// ID is a satellite such as "E14", or the letter of a system such as "E". The
	// limits of a satellite go before those of its system.
	ID string
	// MinSemiMajorAxisM is the smallest semi-major axis in metres.
	MinSemiMajorAxisM float64
	// MaxEccentricity is the largest eccentricity, below one.
	MaxEccentricity float64
}

// SP3OrbitResidualTolerance holds the constants of the hold-out tolerance that
// follows the orbit of each satellite. A zero in a field without a flag counts
// as not stated: the engine's default applies.
type SP3OrbitResidualTolerance struct {
	// BaseM is the tolerance in metres on top of the interpolation error.
	//
	// In a product that alternates between a source with a coarser and one with a
	// finer spacing, BaseM also has to cover the difference between the two. As a rule
	// of thumb for a 900 s and a 300 s source take 1.3 times the largest difference.
	// SP3MergeReport.AgreementSummary gives it only among the cells whose sources
	// agree within the position tolerance of the merge, 0.5 m by default; sources can
	// differ by more in the cells listed as position outliers. The factor is no
	// guarantee: the first and last nine samples of a run can show up to about twice
	// the difference, and one that changes quickly can leave more. BaseM has to stay
	// at or below MaximumM, 1 m by default, so for differences above about 0.77 m
	// state both, or change the order. The price: the smallest lasting step the check
	// finds in the middle of a run rises, from about 0.38 m with 0.2 to about 0.78 m
	// with 0.41, for sources that differ by up to 0.32 m. Such a product can stay
	// unattested, because the check does not judge the stretches that only the coarser
	// source covers; windows that do not rest on them can still be accepted.
	BaseM float64
	// HasBaseM states BaseM when it is zero.
	HasBaseM bool
	// BoundFactor multiplies the bound of the interpolation error.
	BoundFactor float64
	// HasBoundFactor states BoundFactor when it is zero.
	HasBoundFactor bool
	// MaximumM is the largest tolerance in metres a sample passes with, at least BaseM.
	MaximumM float64
	// Limits are used before the built-in orbit limits.
	Limits []SP3OrbitLimits
	// BuiltInLimits uses the built-in limits for a satellite without an entry in
	// Limits. Those of a Galileo satellite go by the orbit its samples show and,
	// for the eccentric orbits of E14 and E18, by the date. The samples of a
	// satellite without any limits are not judged.
	BuiltInLimits bool
	// HasBuiltInLimits states BuiltInLimits when it is false. Otherwise the
	// engine's default applies: the built-in limits are used.
	HasBuiltInLimits bool
}

// DefaultSP3OrbitResidualTolerance returns the engine's constants: 0.2 m on top
// of the interpolation error, at most 1 m, with the built-in orbit limits.
func DefaultSP3OrbitResidualTolerance() (SP3OrbitResidualTolerance, error) {
	value, err := native.Sp3OrbitResidualToleranceInit()
	if err != nil {
		return SP3OrbitResidualTolerance{}, publicError(err)
	}
	return SP3OrbitResidualTolerance{HasBaseM: true, BaseM: value.BaseM, HasBoundFactor: true, BoundFactor: value.BoundFactor, MaximumM: value.MaximumM, HasBuiltInLimits: true, BuiltInLimits: value.BuiltInLimits}, nil
}

func nativeSP3OrbitTolerance(value *SP3OrbitResidualTolerance) *native.Sp3OrbitResidualTolerance {
	value = sp3OrbitResidualToleranceDefaults.completePointer(value)
	if value == nil {
		return nil
	}
	limits := make([]native.Sp3OrbitLimits, len(value.Limits))
	for i, each := range value.Limits {
		limits[i] = native.Sp3OrbitLimits{ID: each.ID, MinSemiMajorAxisM: each.MinSemiMajorAxisM, MaxEccentricity: each.MaxEccentricity}
	}
	return &native.Sp3OrbitResidualTolerance{BaseM: value.BaseM, BoundFactor: value.BoundFactor, MaximumM: value.MaximumM, Limits: limits, BuiltInLimits: value.BuiltInLimits}
}

// The native numbers of the hold-out residual check.
const (
	residualToleranceOff = iota
	residualToleranceFixed
	residualToleranceOrbit
)

func completeSP3ContinuityPolicy(value SP3ContinuityPolicy) SP3ContinuityPolicy {
	defaults, ok := engineDefaults(func() (SP3ContinuityPolicy, error) { return DefaultSP3ContinuityPolicy(value.OrbitClass) })()
	if ok {
		stateSwitches(reflect.ValueOf(&value).Elem(), reflect.ValueOf(&defaults).Elem(), true)
		completeOptions(reflect.ValueOf(&value).Elem(), reflect.ValueOf(&defaults).Elem())
	}
	return value
}

func nativeSP3ContinuityPolicy(value SP3ContinuityPolicy) native.Sp3ContinuityOptions {
	value = completeSP3ContinuityPolicy(value)
	kind, tolerance := uint8(residualToleranceOrbit), math.NaN()
	switch {
	case !value.ResidualToleranceEnabled:
		kind = residualToleranceOff
	case value.HasResidualToleranceM:
		kind, tolerance = residualToleranceFixed, value.ResidualToleranceM
	}
	return native.Sp3ContinuityOptions{SpeedBoundKind: nativeSP3SpeedBoundKind(value.SpeedBoundKind), OrbitClass: uint32(value.OrbitClass), ExplicitMaxSpeedMPS: value.ExplicitMaxSpeedMPS, ResidualToleranceKind: kind, ResidualToleranceM: tolerance, OrbitTolerance: nativeSP3OrbitTolerance(value.OrbitTolerance), GapThresholdFactor: value.GapThresholdFactor}
}

func publicSP3ContinuityPolicy(value native.Sp3ContinuityOptions) SP3ContinuityPolicy {
	policy := SP3ContinuityPolicy{SpeedBoundKind: publicSP3SpeedBoundKind(value.SpeedBoundKind), OrbitClass: SP3OrbitClass(value.OrbitClass), ExplicitMaxSpeedMPS: value.ExplicitMaxSpeedMPS, HasResidualToleranceEnabled: true, ResidualToleranceEnabled: value.ResidualToleranceKind != residualToleranceOff, GapThresholdFactor: value.GapThresholdFactor}
	if value.ResidualToleranceKind == residualToleranceFixed {
		policy.HasResidualToleranceM, policy.ResidualToleranceM = true, value.ResidualToleranceM
	}
	return policy
}

// DefaultSP3ContinuityPolicy returns native defaults for an orbit class.
func DefaultSP3ContinuityPolicy(orbitClass SP3OrbitClass) (SP3ContinuityPolicy, error) {
	value, err := native.DefaultSp3ContinuityOptions(uint32(orbitClass))
	if err != nil {
		return SP3ContinuityPolicy{}, publicError(err)
	}
	return publicSP3ContinuityPolicy(value), nil
}

// ContinuityReportJSON checks the product with the complete policy and returns
// its full report. The array untested names each sample whose residual could not
// be judged, with the reason. The reason no_orbit_limits means that the satellite
// has no limits, or that the samples of Galileo E14 or E18 show one orbit, but
// none that has published limits.
func (s *SP3) ContinuityReportJSON(policy SP3ContinuityPolicy) ([]byte, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	if err := checkModes(anyUse, policy); err != nil {
		return nil, err
	}
	value, err := s.handle.ContinuityReportJSON(nativeSP3ContinuityPolicy(policy))
	return append([]byte(nil), value...), publicError(err)
}

// ContinuityVerdictJSONWithPolicy returns the window verdict under the complete
// policy. The array influencing_untested names the samples that could not be
// judged and can influence the window; with such a sample the window is refused.
// The field report holds the whole report of the same check, as
// ContinuityReportJSON returns it for the policy, so that a caller who wants both
// does not run the check twice.
func (s *SP3) ContinuityVerdictJSONWithPolicy(policy SP3ContinuityPolicy, fromJ2000S, throughJ2000S float64) ([]byte, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	if err := checkModes(anyUse, policy); err != nil {
		return nil, err
	}
	value, err := s.handle.ContinuityVerdictJSONWithPolicy(nativeSP3ContinuityPolicy(policy), fromJ2000S, throughJ2000S)
	return append([]byte(nil), value...), publicError(err)
}
