//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"testing"
)

const ownForceMu = 398600.4415

func ownForceState() CartesianState {
	return CartesianState{EpochTDBSeconds: 646272000, PositionKm: [3]float64{6700, -1200, 900}, VelocityKmPerS: [3]float64{1.1, 7.2, 0.4}}
}

// orientationOfDay has an Earth orientation around the epoch of ownForceState.
func orientationOfDay(t *testing.T) *PropagationContext {
	t.Helper()
	var samples []IERS2010EopSample
	for mjd := int32(59024); mjd <= 59026; mjd++ {
		samples = append(samples, IERS2010EopSample{MJDUTC: mjd, XpArcsec: 0.1, YpArcsec: 0.2, Ut1MinusUTCS: -0.2, LodS: 0.001})
	}
	return &PropagationContext{EarthOrientation: orbitalResource[*IERS2010EarthOrientationProvider](t)(NewIERS2010EarthOrientationProvider(samples))}
}

// gravityWithDrag is two-body gravity and a drag of the first parameter times the velocity.
func gravityWithDrag(state CartesianState, parameters []float64) (out [3]float64, err error) {
	drag := 0.0
	if len(parameters) != 0 {
		drag = parameters[0]
	}
	r := norm3(state.PositionKm)
	for i := range out {
		out[i] = -ownForceMu*state.PositionKm[i]/(r*r*r) - drag*state.VelocityKmPerS[i]
	}
	return out, nil
}

func TestDifferenceQuotientsAgreeWithTheDerivatives(t *testing.T) {
	near := func(name string, got, want [9]float64, tolerance float64) {
		t.Helper()
		for i := range got {
			if !(math.Abs(got[i]-want[i]) <= tolerance) {
				t.Errorf("%s: %v, want %v", name, got, want)
				return
			}
		}
	}
	model := orbitalResource[*TwoBodyGravity](t)(NewTwoBodyGravity(ownForceMu))
	exact := orbitalResult[AccelerationPartials](t)(model.AccelerationPartials(ownForceState(), nil, nil))
	ofModel := orbitalResult[AccelerationPartials](t)(model.DifferenceQuotientPartials(ownForceState(), nil, nil))
	calls := 0
	ofFunction := orbitalResult[AccelerationPartials](t)(AccelerationDifferenceQuotientPartials(func(state CartesianState, parameters []float64) ([3]float64, error) {
		calls++
		if state.EpochTDBSeconds != ownForceState().EpochTDBSeconds || len(parameters) != 1 || parameters[0] != 0.25 {
			t.Errorf("the function gets %+v, %v", state, parameters)
		}
		return gravityWithDrag(state, parameters)
	}, ownForceState(), []float64{0.25}))
	if calls != 12 {
		t.Errorf("%d calls, want 12", calls)
	}
	// The derivatives are of the size 2.5e-6 per second squared.
	near("model by position", ofModel.WrtPosition, exact.WrtPosition, 1e-12)
	near("function by position", ofFunction.WrtPosition, exact.WrtPosition, 1e-12)
	near("model by velocity", ofModel.WrtVelocity, [9]float64{}, 0)
	near("function by velocity", ofFunction.WrtVelocity, [9]float64{0: -0.25, 4: -0.25, 8: -0.25}, 1e-8)
}

func TestOwnAccelerationsThatFail(t *testing.T) {
	own := errors.New("no force here")
	calls := 0
	_, err := AccelerationDifferenceQuotientPartials(func(state CartesianState, parameters []float64) ([3]float64, error) {
		if calls++; calls == 5 {
			return [3]float64{}, own
		}
		return gravityWithDrag(state, parameters)
	}, ownForceState(), nil)
	if err != own || calls != 5 {
		t.Errorf("after a failure: %v, %d calls", err, calls)
	}
	requireStatusCode(t, "a value that is no number", second(AccelerationDifferenceQuotientPartials(func(CartesianState, []float64) ([3]float64, error) {
		return [3]float64{math.NaN()}, nil
	}, ownForceState(), nil)), StatusSolve)
	if err := second(AccelerationDifferenceQuotientPartials(nil, ownForceState(), nil)); !errors.Is(err, errNoFunction) {
		t.Errorf("no function: %v", err)
	}
}

func TestFieldFromCoefficientsIsTheFieldTheyComeFrom(t *testing.T) {
	egm96 := orbitalResource[*SphericalHarmonicGravity](t)(SphericalHarmonicGravityEGM96(4, 3))
	info := orbitalResult[SphericalHarmonicGravityInfo](t)(egm96.Info())
	if info.MaxDegree != 4 || info.MaxOrder != 3 || info.TideSystem != GravityTideSystemTideFree {
		t.Fatalf("info: %+v", info)
	}
	var rows []SphericalHarmonicCoefficient
	for degree := uint16(2); degree <= 4; degree++ {
		for order := uint16(0); order <= min(degree, 3); order++ {
			row := orbitalResult[OptionalHarmonicCoefficient](t)(egm96.CoefficientAt(degree, order, 0))
			rows = append(rows, SphericalHarmonicCoefficient{Degree: degree, Order: order, C: row.Coefficient.C, S: row.Coefficient.S})
		}
	}
	// One above the degree is left out.
	own := orbitalResource[*SphericalHarmonicGravity](t)(SphericalHarmonicGravityFromCoefficients(info, append(rows, SphericalHarmonicCoefficient{Degree: 5, C: 1e-7})))
	if !orbitalResult[bool](t)(egm96.Equal(own)) {
		t.Error("the field differs from the one its coefficients come from")
	}
	requireStatusCode(t, "one twice", second(SphericalHarmonicGravityFromCoefficients(info, []SphericalHarmonicCoefficient{rows[0], rows[0]})), StatusInvalidArgument)
	unknown := info
	unknown.TideSystem = 99
	requireStatusCode(t, "tide system", second(SphericalHarmonicGravityFromCoefficients(unknown, rows)), StatusInvalidArgument)

	tide := orbitalResult[SolidEarthTideOptions](t)(own.SolidEarthTideOptions())
	if tide.MuEarthKm3S2 != info.MuKm3S2 || tide.ReferenceRadiusKm != info.ReferenceRadiusKm || tide.TideSystem != info.TideSystem {
		t.Errorf("tide options %+v for %+v", tide, info)
	}
	_ = own.Close()
	if err := second(own.Info()); !errors.Is(err, ErrClosed) {
		t.Errorf("info of a closed field: %v", err)
	}
	if err := second(own.SolidEarthTideOptions()); !errors.Is(err, ErrClosed) {
		t.Errorf("tide options of a closed field: %v", err)
	}
}

func TestSolidEarthTideCorrections(t *testing.T) {
	type rows = [SolidEarthTideCoefficientCount]SphericalHarmonicCoefficient
	context, epoch := orientationOfDay(t), ownForceState().EpochTDBSeconds
	defaults := orbitalResult[SolidEarthTideOptions](t)(DefaultSolidEarthTideOptions())
	plain := orbitalResult[rows](t)(SolidEarthTideCoefficientCorrections(nil, epoch, context))
	if plain[0].Degree != 2 || plain[0].Order != 0 || plain[0].C == 0 {
		t.Errorf("first correction: %+v", plain[0])
	}
	if got := orbitalResult[rows](t)(SolidEarthTideCoefficientCorrections(&defaults, epoch, context)); got != plain {
		t.Errorf("the defaults give %v, want %v", got, plain)
	}
	// A zero without a flag is the default, a stated switch is taken.
	if got := orbitalResult[rows](t)(SolidEarthTideCoefficientCorrections(&SolidEarthTideOptions{TideSystem: defaults.TideSystem}, epoch, context)); got != plain {
		t.Errorf("empty options give %v, want %v", got, plain)
	}
	if got := orbitalResult[rows](t)(SolidEarthTideCoefficientCorrections(&SolidEarthTideOptions{TideSystem: defaults.TideSystem, HasFrequencyDependent: true}, epoch, context)); got == plain {
		t.Error("the corrections by frequency stay on")
	}
	requireStatusCode(t, "no orientation", second(SolidEarthTideCoefficientCorrections(nil, epoch, nil)), StatusInvalidArgument)

	sun, moon := [3]float64{1.2e8, -8e7, 3e7}, [3]float64{-3.1e5, 2e5, 9e4}
	bodies := orbitalResult[rows](t)(SolidEarthTideCoefficientCorrectionsForBodies(nil, sun, moon))
	if bodies[0].Degree != 2 || bodies[0].C == 0 || bodies == plain {
		t.Errorf("corrections of two bodies: %v", bodies)
	}
	requireStatusCode(t, "the Moon at the centre", second(SolidEarthTideCoefficientCorrectionsForBodies(nil, sun, [3]float64{})), StatusSolve)
}

func TestSolidEarthTideOptionsChangeTheForce(t *testing.T) {
	context := orientationOfDay(t)
	acceleration := func(force *SolidEarthTideGravity, err error) [3]float64 {
		t.Helper()
		return orbitalResult[[3]float64](t)(orbitalResource[*SolidEarthTideGravity](t)(force, err).Acceleration(ownForceState(), context))
	}
	options := orbitalResult[SolidEarthTideOptions](t)(DefaultSolidEarthTideOptions())
	plain := acceleration(NewSolidEarthTideGravity(options.TideSystem))
	if got := acceleration(NewSolidEarthTideGravityWithOptions(nil)); got != plain {
		t.Errorf("no options: %v, want %v", got, plain)
	}
	if got := acceleration(NewSolidEarthTideGravityWithOptions(&options)); got != plain {
		t.Errorf("default options: %v, want %v", got, plain)
	}
	heavy := options
	heavy.GMMoonKm3S2 *= 2
	if acceleration(NewSolidEarthTideGravityWithOptions(&heavy)) == plain {
		t.Error("the parameter of the Moon has no effect")
	}
	for name, change := range map[string]func(*SolidEarthTideOptions){
		"Sun": func(o *SolidEarthTideOptions) { o.GMSunKm3S2 = -1 }, "Earth": func(o *SolidEarthTideOptions) { o.MuEarthKm3S2 = math.NaN() },
		"radius": func(o *SolidEarthTideOptions) { o.ReferenceRadiusKm = -1 }, "tide system": func(o *SolidEarthTideOptions) { o.TideSystem = 77 },
	} {
		changed := options
		change(&changed)
		requireStatusCode(t, name, second(NewSolidEarthTideGravityWithOptions(&changed)), StatusInvalidArgument)
	}
}

func TestSolidEarthPoleTideOfAField(t *testing.T) {
	context := orientationOfDay(t)
	acceleration := func(force *SolidEarthPoleTideGravity, err error) [3]float64 {
		t.Helper()
		return orbitalResult[[3]float64](t)(orbitalResource[*SolidEarthPoleTideGravity](t)(force, err).Acceleration(ownForceState(), context))
	}
	field := orbitalResult[SphericalHarmonicGravityInfo](t)(orbitalResource[*SphericalHarmonicGravity](t)(SphericalHarmonicGravityEGM96(4, 4)).Info())
	plain := acceleration(NewSolidEarthPoleTideGravity())
	if got := acceleration(NewSolidEarthPoleTideGravityWithConstants(field.MuKm3S2, field.ReferenceRadiusKm)); got != plain || plain == [3]float64{} {
		t.Errorf("the constants of EGM96: %v, want %v", got, plain)
	}
	if acceleration(NewSolidEarthPoleTideGravityWithConstants(field.MuKm3S2, 2*field.ReferenceRadiusKm)) == plain {
		t.Error("the reference radius has no effect")
	}
	for name, constants := range map[string][2]float64{"Earth": {math.NaN(), 6378}, "radius": {ownForceMu, -1}} {
		requireStatusCode(t, name, second(NewSolidEarthPoleTideGravityWithConstants(constants[0], constants[1])), StatusInvalidArgument)
	}

	// Section 6.4 of the IERS Conventions 2010, with the conventional mean pole of 7.1.4.
	scales := orbitalResult[TimeScales](t)(TimeScalesFromUTC(CivilDateTime{Year: 2020, Month: 6, Day: 25}))
	const xp, yp = 0.1, 0.2
	years := (scales.JDTT - 2451545.0) / 365.25
	m1, m2 := xp-(0.023513+0.0076141*years), -(yp - (0.358891 - 0.0006287*years))
	got := orbitalResult[SphericalHarmonicCoefficient](t)(SolidEarthPoleTideCoefficientCorrection(scales, xp, yp))
	if c, s := -1.333e-9*(m1+0.0115*m2), -1.333e-9*(m2-0.0115*m1); got.Degree != 2 || got.Order != 1 || math.Abs(got.C-c) > 1e-13 || math.Abs(got.S-s) > 1e-13 {
		t.Errorf("%+v, want %v and %v", got, c, s)
	}
	requireStatusCode(t, "polar motion", second(SolidEarthPoleTideCoefficientCorrection(scales, math.NaN(), yp)), StatusInvalidArgument)
}
