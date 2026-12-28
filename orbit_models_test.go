//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

// refused reports whether the engine refused the case and requires the same
// from the call.
func refused(t *testing.T, label string, err error, want any) bool {
	t.Helper()
	if want == nil {
		requireStatusCode(t, label, err, StatusInvalidArgument)
		return true
	}
	if err != nil {
		t.Fatalf("%s: %v", label, err)
	}
	return false
}

func requireClassical(t *testing.T, label string, got ClassicalElements, want any) {
	t.Helper()
	requireBitSlice(t, label, []float64{
		got.P, got.A, got.Ecc, got.Incl, got.RAAN, got.ArgP, got.Nu, got.ArgLat, got.TrueLon, got.LonPer,
	}, jsonAt(t, want, "values"))
	types := map[string]OrbitType{
		"EllipticalInclined":   OrbitEllipticalInclined,
		"EllipticalEquatorial": OrbitEllipticalEquatorial,
		"CircularInclined":     OrbitCircularInclined,
		"CircularEquatorial":   OrbitCircularEquatorial,
	}
	if name := jsonAt(t, want, "type").(string); got.OrbitType != types[name] {
		t.Fatalf("%s: orbit type %v, want %s", label, got.OrbitType, name)
	}
}

func requireState(t *testing.T, label string, r, v [3]float64, want any) {
	t.Helper()
	requireBitVec3(t, label+" position", r, jsonAt(t, want, "r"))
	requireBitVec3(t, label+" velocity", v, jsonAt(t, want, "v"))
}

func requireCartesian(t *testing.T, label string, got CartesianState, want any) {
	t.Helper()
	requireBit(t, label+" epoch", got.EpochTDBSeconds, jsonAt(t, want, "epoch"))
	requireState(t, label, got.PositionKm, got.VelocityKmPerS, want)
}

func TestTwoBodyConversionsBitExact(t *testing.T) {
	const mu = EarthMuKm3PerS2
	for _, row := range jsonAt(t, loadEngineFixture(t, "orbit_models.json"), "conversions").([]any) {
		name := jsonAt(t, row, "name").(string)
		state := CartesianState{PositionKm: jsonVec3(t, jsonAt(t, row, "r")), VelocityKmPerS: jsonVec3(t, jsonAt(t, row, "v"))}
		coe, err := CartesianToClassical(state, mu)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		requireClassical(t, name+" classical", coe, jsonAt(t, row, "coe"))
		back, err := ClassicalToCartesian(coe, mu)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		requireState(t, name+" state", back.PositionKm, back.VelocityKmPerS, jsonAt(t, row, "state"))
		motion, err := RelativeMeanMotionFromState(state)
		if want := jsonAt(t, row, "mean_motion"); !refused(t, name+" mean motion", err, want) {
			requireBit(t, name+" mean motion", motion, want)
		}
		for label, factor := range map[string]RetrogradeFactor{
			"prograde":   RetrogradeFactorPrograde,
			"retrograde": RetrogradeFactorRetrograde,
		} {
			want := jsonAt(t, row, label)
			at := name + " " + label
			requireEq := func(call string, got EquinoctialElements, err error) bool {
				t.Helper()
				if refused(t, at+" "+call, err, jsonAt(t, want, call)) {
					return false
				}
				requireBitSlice(t, at+" "+call, []float64{got.A, got.H, got.K, got.P, got.Q, got.Lambda}, jsonAt(t, want, call))
				return true
			}
			requireMEE := func(call string, got ModifiedEquinoctialElements, err error) bool {
				t.Helper()
				if refused(t, at+" "+call, err, jsonAt(t, want, call)) {
					return false
				}
				requireBitSlice(t, at+" "+call, []float64{got.P, got.F, got.G, got.H, got.K, got.L}, jsonAt(t, want, call))
				return true
			}
			eq, err := CartesianToEquinoctial(state, mu, factor)
			if requireEq("eq", eq, err) {
				got, err := EquinoctialToCartesian(eq, mu)
				if !refused(t, at+" eq_state", err, jsonAt(t, want, "eq_state")) {
					requireState(t, at+" eq_state", got.PositionKm, got.VelocityKmPerS, jsonAt(t, want, "eq_state"))
				}
				elements, err := EquinoctialToClassical(eq)
				if !refused(t, at+" eq_coe", err, jsonAt(t, want, "eq_coe")) {
					requireClassical(t, at+" eq_coe", elements, jsonAt(t, want, "eq_coe"))
				}
			}
			eq, err = ClassicalToEquinoctial(coe, factor)
			requireEq("coe_eq", eq, err)
			mee, err := CartesianToModifiedEquinoctial(state, mu, factor)
			if requireMEE("mee", mee, err) {
				got, err := ModifiedEquinoctialToCartesian(mee, mu)
				if !refused(t, at+" mee_state", err, jsonAt(t, want, "mee_state")) {
					requireState(t, at+" mee_state", got.PositionKm, got.VelocityKmPerS, jsonAt(t, want, "mee_state"))
				}
				elements, err := ModifiedEquinoctialToClassical(mee)
				if !refused(t, at+" mee_coe", err, jsonAt(t, want, "mee_coe")) {
					requireClassical(t, at+" mee_coe", elements, jsonAt(t, want, "mee_coe"))
				}
			}
			mee, err = ClassicalToModifiedEquinoctial(coe, factor)
			requireMEE("coe_mee", mee, err)
		}
		for _, step := range jsonAt(t, row, "kepler").([]any) {
			got, err := PropagateKepler(coe, mu, jsonFloat(t, jsonAt(t, step, "dt")))
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			requireClassical(t, name+" kepler", got, jsonAt(t, step, "coe"))
		}
	}
}

func TestAnomalyConversionsBitExact(t *testing.T) {
	calls := map[string]func(float64, float64) (float64, error){
		"mean_to_eccentric": MeanToEccentricAnomaly,
		"mean_to_true":      MeanToTrueAnomaly,
		"eccentric_to_mean": EccentricToMeanAnomaly,
		"eccentric_to_true": EccentricToTrueAnomaly,
		"true_to_eccentric": TrueToEccentricAnomaly,
		"true_to_mean":      TrueToMeanAnomaly,
	}
	for _, row := range jsonAt(t, loadEngineFixture(t, "orbit_models.json"), "anomalies").([]any) {
		anomaly, ecc := jsonFloat(t, jsonAt(t, row, "anomaly")), jsonFloat(t, jsonAt(t, row, "ecc"))
		for name, call := range calls {
			got, err := call(anomaly, ecc)
			if want := jsonAt(t, row, name); !refused(t, name, err, want) {
				requireBit(t, name, got, want)
			}
		}
		solution, err := SolveKepler(anomaly, ecc)
		if want := jsonAt(t, row, "solve"); !refused(t, "solve", err, want) {
			requireBit(t, "solve", solution.AnomalyRad, jsonAt(t, want, "anomaly"))
			if int64(solution.Iterations) != jsonInt(t, jsonAt(t, want, "iterations")) {
				t.Fatalf("SolveKepler(%g, %g): %d iterations, want %v", anomaly, ecc, solution.Iterations, jsonAt(t, want, "iterations"))
			}
		}
	}
}

func TestInitialOrbitsAndLambertBitExact(t *testing.T) {
	fx := loadEngineFixture(t, "orbit_models.json")
	requireGibbs := func(label string, got GibbsResult, err error, want any) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", label, err)
		}
		requireBitVec3(t, label+" velocity", got.VelocityKmPerS, jsonAt(t, want, "v"))
		requireBit(t, label+" theta12", got.Theta12Rad, jsonAt(t, want, "theta12"))
		requireBit(t, label+" theta23", got.Theta23Rad, jsonAt(t, want, "theta23"))
		requireBit(t, label+" coplanar", got.CoplanarRad, jsonAt(t, want, "coplanar"))
	}
	for _, row := range jsonAt(t, fx, "initial_orbits", "positions").([]any) {
		name := jsonAt(t, row, "name").(string)
		var r [3][3]float64
		for i := range r {
			r[i] = jsonVec3(t, jsonAt(t, row, "r", i))
		}
		jd := jsonVec3(t, jsonAt(t, row, "jd"))
		got, err := InitialOrbitGibbs(r[0], r[1], r[2])
		requireGibbs(name+" Gibbs", got, err, jsonAt(t, row, "gibbs"))
		got, err = InitialOrbitHerrickGibbs(r[0], r[1], r[2], jd[0], jd[1], jd[2])
		requireGibbs(name+" Herrick-Gibbs", got, err, jsonAt(t, row, "hgibbs"))
	}
	for _, row := range jsonAt(t, fx, "initial_orbits", "sights").([]any) {
		name := jsonAt(t, row, "name").(string)
		var sites [3][3]float64
		for i := range sites {
			sites[i] = jsonVec3(t, jsonAt(t, row, "sites", i))
		}
		got, err := InitialOrbitGaussAngles(jsonVec3(t, jsonAt(t, row, "decl")), jsonVec3(t, jsonAt(t, row, "rtasc")),
			jsonVec3(t, jsonAt(t, row, "jd")), jsonVec3(t, jsonAt(t, row, "jdf")), sites)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		requireState(t, name, got.PositionKm, got.VelocityKmPerS, row)
	}
	for _, row := range jsonAt(t, fx, "lambert").([]any) {
		revolutions := int(jsonInt(t, jsonAt(t, row, "revolutions")))
		solve := func(energy LambertEnergy) ([3]float64, [3]float64, error) {
			return LambertBattin(jsonVec3(t, jsonAt(t, row, "r1")), jsonVec3(t, jsonAt(t, row, "r2")), jsonVec3(t, jsonAt(t, row, "v1")),
				LambertDirection(jsonInt(t, jsonAt(t, row, "direction"))), energy, revolutions, jsonFloat(t, jsonAt(t, row, "dt")))
		}
		energy := LambertEnergy(jsonInt(t, jsonAt(t, row, "energy")))
		if revolutions == 0 && energy == LambertHighEnergy {
			// Without a revolution there is one transfer.
			_, _, err := solve(energy)
			requireInvalidArgumentNaming(t, "energy without revolutions", err, "at least one revolution")
			energy = LambertLowEnergy
		}
		v1, v2, err := solve(energy)
		if want := jsonAt(t, row, "transfer"); !refused(t, "Lambert", err, want) {
			requireState(t, "Lambert", v1, v2, want)
		}
	}
}

func TestTLEFitBitExact(t *testing.T) {
	fx := jsonAt(t, loadEngineFixture(t, "orbit_models.json"), "tle_fit")
	var samples []SGP4FitSample
	for _, row := range jsonAt(t, fx, "samples").([]any) {
		samples = append(samples, SGP4FitSample{
			JDWhole: jsonFloat(t, jsonAt(t, fx, "jd")), JDFraction: jsonFloat(t, jsonAt(t, row, "jdf")),
			PositionTEMEKm: jsonVec3(t, jsonAt(t, row, "r")), HasVelocityTEMEKmPS: true, VelocityTEMEKmPS: jsonVec3(t, jsonAt(t, row, "v")),
		})
	}
	config := orbitalResult[SGP4FitConfig](t)(SGP4FitConfigDefaults())
	fit := orbitalResource[*SGP4TLEFit](t)(FitSGP4TLE(samples, config))
	lines, err := fit.Lines()
	if err != nil || lines.Line1 != jsonAt(t, fx, "line1") || lines.Line2 != jsonAt(t, fx, "line2") {
		t.Fatalf("lines = %+v, %v; want %v and %v", lines, err, jsonAt(t, fx, "line1"), jsonAt(t, fx, "line2"))
	}
	stats := orbitalResult[SGP4FitStatistics](t)(fit.Statistics())
	requireBit(t, "rms", stats.RMSPositionKm, jsonAt(t, fx, "rms_position_km"))
	requireBit(t, "cost", stats.Cost, jsonAt(t, fx, "cost"))
	requireBit(t, "optimality", stats.Optimality, jsonAt(t, fx, "optimality"))
	if int64(stats.NFEV) != jsonInt(t, jsonAt(t, fx, "nfev")) {
		t.Fatalf("evaluations = %d, want %v", stats.NFEV, jsonAt(t, fx, "nfev"))
	}
}

func TestTLEFitEpochIsTheSameForEverySplit(t *testing.T) {
	fx := jsonAt(t, loadEngineFixture(t, "orbit_models.json"), "tle_fit")
	config := orbitalResult[SGP4FitConfig](t)(SGP4FitConfigDefaults())
	want := jsonAt(t, fx, "line1").(string)[18:32]
	for _, shift := range []float64{0, 0.25, 0.5, -0.25, 0.75, 1} {
		var samples []SGP4FitSample
		for _, row := range jsonAt(t, fx, "samples").([]any) {
			samples = append(samples, SGP4FitSample{
				JDWhole: jsonFloat(t, jsonAt(t, fx, "jd")) + shift, JDFraction: jsonFloat(t, jsonAt(t, row, "jdf")) - shift,
				PositionTEMEKm: jsonVec3(t, jsonAt(t, row, "r")), HasVelocityTEMEKmPS: true, VelocityTEMEKmPS: jsonVec3(t, jsonAt(t, row, "v")),
			})
		}
		fit := orbitalResource[*SGP4TLEFit](t)(FitSGP4TLE(samples, config))
		lines, err := fit.Lines()
		if err != nil {
			t.Fatal(err)
		}
		if got := lines.Line1[18:32]; got != want {
			t.Errorf("shift %v: epoch %q, want %q", shift, got, want)
		}
	}
}

func TestRINEXClockBiasBesideALeapSecondIsTheSameForEverySplit(t *testing.T) {
	utc := func(whole, fraction float64) ClockEpoch {
		return ClockEpoch{Scale: UTC, Representation: RINEXClockInstantJulianDate, JulianWhole: whole, JulianFraction: fraction}
	}
	// Noon before and after the second inserted at the end of 2016.
	clock, err := NewRINEXClockFromPoints(UTC, []RINEXClockSatellitePoint{
		{Satellite: "G01", Point: RINEXClockPoint{Epoch: utc(2457753.5, 0.5)}},
		{Satellite: "G01", Point: RINEXClockPoint{Epoch: utc(2457754.5, 0.5), BiasS: 86401}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = clock.Close() }()
	for _, split := range [][2]float64{{2457753.5, 0.75}, {2457754.25, 0}, {2457754.5, -0.25}} {
		bias, available, err := clock.BiasAtEpoch("G01", utc(split[0], split[1]))
		if err != nil || !available || bias != 21600 {
			t.Errorf("%v: bias %v, available %v, %v", split, bias, available, err)
		}
	}
}

func TestTwoBodyCallsRefuseInputsOutsideTheirRange(t *testing.T) {
	const mu = EarthMuKm3PerS2
	r, v := [3]float64{7000, 100, 200}, [3]float64{0.1, 7.4, 1}
	scaled := func(x [3]float64, factor float64) [3]float64 {
		return [3]float64{x[0] * factor, x[1] * factor, x[2] * factor}
	}
	state := CartesianState{PositionKm: r, VelocityKmPerS: v}
	valid, err := CartesianToClassical(state, mu)
	if err != nil {
		t.Fatal(err)
	}
	refuse := func(label string, err error, family EngineErrorFamily) string {
		t.Helper()
		st := requireStatusCode(t, label, err, StatusInvalidArgument)
		if st.Engine == nil || st.Engine.Family != family {
			t.Fatalf("%s: engine error %+v, want family %s", label, st.Engine, family.Name())
		}
		return st.Engine.Kind
	}

	for label, in := range map[string]struct {
		r, v [3]float64
		mu   float64
	}{
		"position length":         {scaled(r, 1e12), v, mu},
		"speed":                   {r, scaled(v, 1e9), mu},
		"gravitational parameter": {r, v, 1e16},
		"rectilinear":             {r, scaled(r, 1e-3), mu},
	} {
		in, bad := in, CartesianState{PositionKm: in.r, VelocityKmPerS: in.v}
		_, err := CartesianToClassical(bad, in.mu)
		refuse(label, err, EngineErrorFamilyElements)
		_, err = CartesianToEquinoctial(bad, in.mu, RetrogradeFactorPrograde)
		refuse(label+" equinoctial", err, EngineErrorFamilyEquinoctial)
		_, err = CartesianToModifiedEquinoctial(bad, in.mu, RetrogradeFactorPrograde)
		refuse(label+" modified equinoctial", err, EngineErrorFamilyEquinoctial)
	}
	_, err = RelativeMeanMotionFromState(CartesianState{PositionKm: scaled(r, 1e12), VelocityKmPerS: v})
	refuse("mean motion", err, EngineErrorFamilyRtnFrame)

	hyperbola, wide, circular := valid, valid, valid
	hyperbola.Ecc, hyperbola.A, hyperbola.Nu = 1.5, valid.P/(1-1.5*1.5), 3
	wide.Nu = 1e10
	circular.OrbitType, circular.Ecc, circular.ArgLat = OrbitCircularInclined, 1e-10, 0.5
	for label, coe := range map[string]ClassicalElements{"asymptote": hyperbola, "angle": wide, "circular type": circular} {
		_, err := ClassicalToCartesian(coe, mu)
		refuse(label, err, EngineErrorFamilyElements)
		_, err = ClassicalToEquinoctial(coe, RetrogradeFactorPrograde)
		refuse(label+" equinoctial", err, EngineErrorFamilyEquinoctial)
		_, err = ClassicalToModifiedEquinoctial(coe, RetrogradeFactorPrograde)
		refuse(label+" modified equinoctial", err, EngineErrorFamilyEquinoctial)
	}

	inclined, negative, hyperbolicA := valid, valid, valid
	inclined.OrbitType, inclined.LonPer = OrbitEllipticalEquatorial, 0.5
	negative.Ecc = -0.1
	hyperbolicA.A = -valid.A
	low, high := valid, valid
	low.Incl, high.Incl = -0.5, 4
	for label, coe := range map[string]ClassicalElements{
		"inclination of an equatorial type": inclined, "negative eccentricity": negative,
		"negative inclination": low, "inclination above pi": high,
	} {
		_, err := ClassicalToEquinoctial(coe, RetrogradeFactorPrograde)
		refuse(label+" equinoctial", err, EngineErrorFamilyEquinoctial)
		_, err = ClassicalToModifiedEquinoctial(coe, RetrogradeFactorPrograde)
		refuse(label+" modified equinoctial", err, EngineErrorFamilyEquinoctial)
	}
	_, err = ClassicalToCartesian(negative, mu)
	refuse("negative eccentricity", err, EngineErrorFamilyElements)
	_, err = ClassicalToEquinoctial(hyperbolicA, RetrogradeFactorPrograde)
	refuse("semi-major axis of a hyperbola", err, EngineErrorFamilyEquinoctial)
	if _, err = ClassicalToModifiedEquinoctial(hyperbolicA, RetrogradeFactorPrograde); err != nil {
		t.Fatalf("modified equinoctial elements read the semi-major axis: %v", err)
	}
	beyond := ModifiedEquinoctialElements{P: 7000, F: 1.5, H: 0.1, L: 3, Retrograde: RetrogradeFactorPrograde}
	_, err = ModifiedEquinoctialToClassical(beyond)
	refuse("asymptote, modified equinoctial to classical", err, EngineErrorFamilyEquinoctial)
	_, err = ModifiedEquinoctialToCartesian(beyond, mu)
	refuse("asymptote, modified equinoctial to state", err, EngineErrorFamilyEquinoctial)

	parabola := valid
	parabola.Ecc, parabola.Nu = 1, 0.5
	parabola.A = math.NaN()
	if parabola, err = PropagateKepler(parabola, mu, 60); err != nil || !math.IsNaN(parabola.A) {
		t.Fatalf("semi-major axis of a propagated parabola: %v (%v)", parabola.A, err)
	}

	for _, tc := range []struct {
		label        string
		call         func(float64, float64) (float64, error)
		anomaly, ecc float64
	}{
		{"mean, ellipse", MeanToEccentricAnomaly, 1e10, 0.1},
		{"mean, hyperbola", MeanToEccentricAnomaly, 1e61, 2},
		{"eccentricity", MeanToTrueAnomaly, 1, 1e7},
		{"eccentric", EccentricToMeanAnomaly, 1e10, 0.1},
		{"hyperbolic", EccentricToMeanAnomaly, 141, 2},
		{"Barker", EccentricToTrueAnomaly, 1e21, 1},
		{"true, asymptote", TrueToEccentricAnomaly, 3, 2},
		{"true, ellipse", TrueToMeanAnomaly, 1e10, 0.1},
		{"true to mean, asymptote", TrueToMeanAnomaly, 3, 2},
	} {
		_, err := tc.call(tc.anomaly, tc.ecc)
		kind := refuse(tc.label, err, EngineErrorFamilyAnomaly)
		if (tc.anomaly == 3) != (kind == "beyond_asymptote") {
			t.Fatalf("%s: kind %q", tc.label, kind)
		}
	}
	// A true anomaly inside the asymptote can include full turns.
	turned, err := TrueToEccentricAnomaly(8, 1.5)
	if err != nil {
		t.Fatal(err)
	}
	reduced, err := TrueToEccentricAnomaly(8-2*math.Pi, 1.5)
	if err != nil || math.Abs(turned-reduced) > 1e-14 {
		t.Fatalf("hyperbolic anomaly at 8 rad: %v, want %v (%v)", turned, reduced, err)
	}
	_, err = SolveKepler(1e10, 0.1)
	refuse("SolveKepler", err, EngineErrorFamilyAnomaly)
	_, err = PropagateKepler(valid, mu, 1e16)
	refuse("time difference", err, EngineErrorFamilyAnomaly)

	// The pole of the prograde factor is an inclination of pi.
	requirePole := func(label string, err error) {
		t.Helper()
		if kind := refuse(label, err, EngineErrorFamilyEquinoctial); kind != "retrograde_pole" {
			t.Fatalf("%s: kind %q", label, kind)
		}
	}
	mee := ModifiedEquinoctialElements{P: 7000, F: 0.01, H: 1e20, L: 0.5, Retrograde: RetrogradeFactorPrograde}
	_, err = ModifiedEquinoctialToClassical(mee)
	requirePole("modified equinoctial to classical", err)
	_, err = ModifiedEquinoctialToCartesian(mee, mu)
	requirePole("modified equinoctial to state", err)
	eq := EquinoctialElements{A: 7000, K: 0.01, P: 1e20, Lambda: 0.5, Retrograde: RetrogradeFactorPrograde}
	_, err = EquinoctialToClassical(eq)
	requirePole("equinoctial to classical", err)
	_, err = EquinoctialToCartesian(eq, mu)
	requirePole("equinoctial to state", err)

	r2, r3 := [3]float64{6900, 1200, 400}, [3]float64{6600, 2300, 600}
	for label, in := range map[string][3][3]float64{
		"length":            {scaled(r, 1e12), r2, r3},
		"collinear":         {r, scaled(r2, 1), scaled(r2, 1.1)},
		"collinear first":   {r, scaled(r, 1.1), r3},
		"no common section": {r, scaled(r2, 1e-3), r3},
	} {
		_, err := InitialOrbitGibbs(in[0], in[1], in[2])
		kind := refuse("Gibbs "+label, err, EngineErrorFamilyIOD)
		if want := map[string]string{"collinear": "collinear_vectors", "collinear first": "orbit_not_possible", "no common section": "orbit_not_possible"}[label]; want != "" && kind != want {
			t.Fatalf("Gibbs %s: kind %q, want %q", label, kind, want)
		}
	}
	_, err = InitialOrbitHerrickGibbs(r, r2, r3, 0, 1e12, 2e12)
	refuse("Herrick-Gibbs epochs", err, EngineErrorFamilyIOD)
	_, err = InitialOrbitGaussAngles([3]float64{1e10, 0.1, 0.2}, [3]float64{0.1, 0.2, 0.3}, [3]float64{2459000.5, 2459000.5, 2459000.5},
		[3]float64{0, 0.001, 0.002}, [3][3]float64{{6378, 0, 0}, {6377, 10, 0}, {6376, 20, 0}})
	refuse("Gauss angles", err, EngineErrorFamilyIOD)

	for label, in := range map[string]struct {
		end         [3]float64
		revolutions int
		dt          float64
	}{
		"length":      {scaled(r, 1e12), 0, 3000},
		"parallel":    {scaled(r, 2), 0, 3000},
		"time":        {[3]float64{0, 8000, 500}, 0, 1e16},
		"revolutions": {[3]float64{0, 8000, 500}, -1, 3000},
	} {
		_, _, err := LambertBattin(r, in.end, v, LambertShortWay, LambertLowEnergy, in.revolutions, in.dt)
		requireStatusCode(t, "Lambert "+label, err, StatusInvalidArgument)
	}
}

func TestNRLMSISE00BranchesBitExact(t *testing.T) {
	for _, row := range jsonAt(t, loadEngineFixture(t, "orbit_models.json"), "atmosphere").([]any) {
		name := jsonAt(t, row, "name").(string)
		input := DefaultAtmosphereInput()
		input.F107, input.F107A = 150, 150
		input.Year, input.DayOfYear, input.LatitudeDeg = 2020, 175, 55
		input.AltitudeKm = jsonFloat(t, jsonAt(t, row, "altitude_km"))
		input.Second = jsonFloat(t, jsonAt(t, row, "second"))
		input.LongitudeDeg = jsonFloat(t, jsonAt(t, row, "longitude_deg"))
		input.Ap = jsonFloat(t, jsonAt(t, row, "ap"))
		out, err := NRLMSISE00(input)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		requireBit(t, name+" density", out.DensityKgM3, jsonAt(t, row, "density_kg_m3"))
		requireBit(t, name+" temperature", out.TemperatureK, jsonAt(t, row, "temperature_k"))
	}
}

// orientedForces returns the force models that need an Earth orientation.
func orientedForces(t *testing.T, model string) (PropagationForceModel, ForceModelComponents) {
	t.Helper()
	switch model {
	case "earth_phase_a":
		return PropagationForceModelEarthPhaseA, ForceModelComponents{}
	case "earth_phase_b":
		return PropagationForceModelEarthPhaseB, ForceModelComponents{SphericalHarmonicMaxDegree: 4, SphericalHarmonicMaxOrder: 4}
	case "solid_earth_tide":
		return PropagationForceModelComposite, ForceModelComponents{HasTwoBody: true, HasSolidEarthTide: true}
	case "pole_tide":
		return PropagationForceModelComposite, ForceModelComponents{HasTwoBody: true, HasSolidEarthPoleTide: true}
	case "spherical_harmonic":
		return PropagationForceModelComposite, ForceModelComponents{
			HasTwoBody: true, HasSphericalHarmonic: true, SphericalHarmonicMaxDegree: 2, SphericalHarmonicMaxOrder: 2,
		}
	}
	t.Fatalf("unknown model %q", model)
	return 0, ForceModelComponents{}
}

// gapFitOptions returns the gap-fit request of the gap_fits references.
func gapFitOptions(t *testing.T, model string) SP3OrbitEventOptions {
	t.Helper()
	options := orbitalResult[SP3OrbitEventOptions](t)(DefaultSP3OrbitEventOptions())
	options.Satellites = SatelliteSelection{Kind: SatelliteSelectionKindSatellites, Satellites: []string{"G03"}}
	options.GapFit.SideS, options.GapFit.MinSideSamples = 5400, 6
	options.GapFit.UseCustomFit = true
	options.GapFit.Fit = orbitalResult[OrbitFitOptionsV2](t)(OrbitFitOptionsV3Defaults())
	base := &options.GapFit.Fit.Base
	base.ForceModel, base.ForceComponents = orientedForces(t, model)
	base.Integrator, base.InitialStepS = PropagationIntegratorRK4, 600
	return options
}

// TestGapFitsUseTheBuiltInOrientationBitExact runs gap fits whose force model
// needs an Earth orientation without giving a provider.
func TestGapFitsUseTheBuiltInOrientationBitExact(t *testing.T) {
	sp3s, _, _ := loadG03ManeuverFixtures(t)
	for _, row := range jsonAt(t, loadEngineFixture(t, "orbit_models.json"), "gap_fits").([]any) {
		model, policy := jsonAt(t, row, "model").(string), jsonAt(t, row, "policy").(string)
		options := gapFitOptions(t, model)
		if !options.GapFit.PermissiveUT1 {
			t.Fatal("gap fits are permissive by default")
		}
		options.GapFit.PermissiveUT1 = policy == "permissive"
		thresholds := options.GapFit.Fit.GeometryThresholds
		for _, options.GapFit.Fit.GeometryThresholds = range []*GeometryQualityThresholds{thresholds, nil} {
			report := orbitalResource[*SatelliteEventReport](t)(SP3OrbitEvents(sp3s, &options))
			requireSatelliteEventReport(t, model+" "+policy, report, jsonAt(t, row, "report"))
		}
	}
}

func TestSP3OrbitEventsReturnRefusedGapFitOptions(t *testing.T) {
	sp3s, _, _ := loadG03ManeuverFixtures(t)
	table := orbitalResource[*SpaceWeatherTable](t)(ParseSpaceWeatherCSV([]byte(requestOptionsSWCSV)))
	samples := []IERS2010EopSample{
		{MJDUTC: 60312, XpArcsec: 0.1, YpArcsec: 0.2, Ut1MinusUTCS: -0.05, LodS: 0.001},
		{MJDUTC: 60316, XpArcsec: 0.1, YpArcsec: 0.2, Ut1MinusUTCS: -0.05, LodS: 0.001},
	}
	provider := orbitalResource[*IERS2010EarthOrientationProvider](t)(NewIERS2010EarthOrientationProvider(samples))
	policies := map[bool]string{true: "permissive", false: "strict"}

	refuse := func(label string, products []*SP3, kind string, change func(*GapFitOptions)) map[string]EngineJSONValue {
		t.Helper()
		options := orbitalResult[SP3OrbitEventOptions](t)(DefaultSP3OrbitEventOptions())
		options.GapFit.UseCustomFit = true
		options.GapFit.Fit = orbitalResult[OrbitFitOptionsV2](t)(OrbitFitOptionsV3Defaults())
		change(&options.GapFit)
		var fields map[string]EngineJSONValue
		thresholds := options.GapFit.Fit.GeometryThresholds
		for _, options.GapFit.Fit.GeometryThresholds = range []*GeometryQualityThresholds{thresholds, nil} {
			report, err := SP3OrbitEvents(products, &options)
			if report != nil {
				t.Fatalf("%s: a refused call returned a report", label)
			}
			st := requireStatusEngineError(t, label, err, StatusInvalidArgument, EngineErrorFamilySatelliteEvents, "gap_fit_options")
			cause := st.Engine.TypedFields["cause"].Object
			if cause["kind"].String != kind {
				t.Fatalf("%s: cause %q, want %q (%s)", label, cause["kind"].String, kind, st.Engine.Fields)
			}
			fields = cause["fields"].Object
			if _, ok := fields["satellite"]; ok {
				t.Fatalf("%s: the refusal names a satellite: %s", label, st.Engine.Fields)
			}
		}
		return fields
	}

	// The whole series has gaps; its first day alone has none.
	for _, products := range [][]*SP3{sp3s, sp3s[:1]} {
		refuse("weather without drag", products, "propagation", func(gap *GapFitOptions) {
			gap.Environment.SpaceWeather = table
		})
		refuse("tolerance", products, "propagation", func(gap *GapFitOptions) { gap.Fit.Base.AbsTol = -1 })
		for _, permissive := range []bool{true, false} {
			other := orbitalResource[*IERS2010EarthOrientationProvider](t)(provider.WithValidity(!permissive))
			fields := refuse("provider policy", products, "ut1_validity_mismatch", func(gap *GapFitOptions) {
				gap.PermissiveUT1 = permissive
				gap.Fit.Base.ForceModel = PropagationForceModelEarthPhaseB
				gap.Environment.Context = &PropagationContext{EarthOrientation: other}
			})
			if fields["fit"].String != policies[permissive] || fields["provider_mode"].String != policies[!permissive] {
				t.Fatalf("policy fields = %+v", fields)
			}
		}
	}

	// A disabled gap fit does not read its options.
	options := orbitalResult[SP3OrbitEventOptions](t)(DefaultSP3OrbitEventOptions())
	options.GapFit.UseCustomFit, options.EnableGapFit = true, false
	options.GapFit.Environment.SpaceWeather = table
	orbitalResource[*SatelliteEventReport](t)(SP3OrbitEvents(sp3s, &options))
}

func TestOrbitFitsUseTheBuiltInOrientationBitExact(t *testing.T) {
	fx := loadEngineFixture(t, "orbit_models.json")
	product := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, "trimmed.sp3")))
	for _, row := range jsonAt(t, fx, "orbit_fits").([]any) {
		model, policy := jsonAt(t, row, "model").(string), jsonAt(t, row, "policy").(string)
		options := orbitalResult[OrbitFitOptionsV2](t)(OrbitFitOptionsV3Defaults())
		options.Base.ForceModel, options.Base.ForceComponents = orientedForces(t, model)
		check := func(label string, report *OrbitFitReport, degraded bool, err error) {
			t.Helper()
			report = orbitalResource[*OrbitFitReport](t)(report, err)
			fits := orbitalResult[[]OrbitFitSolution](t)(report.Fits())
			label = model + " " + policy + " " + label
			if degraded != jsonAt(t, row, "degraded") {
				t.Fatalf("%s: degraded = %v", label, degraded)
			}
			requireCartesian(t, label, fits[0].InitialState, jsonAt(t, row, "state"))
			requireBit(t, label+" rms", fits[0].FitRMS3DM, jsonAt(t, row, "fit_rms_3d_m"))
			if int64(fits[0].Iterations) != jsonInt(t, jsonAt(t, row, "iterations")) {
				t.Fatalf("%s: %d iterations", label, fits[0].Iterations)
			}
		}
		permissive := policy == "permissive"
		report, degraded, err := FitSP3PreciseOrbitWithValidity(product, "G08", &options, PropagationEnvironment{}, permissive)
		check("one satellite", report, degraded, err)
		report, degraded, err = FitSP3PreciseOrbitsWithValidity(product, []string{"G08"}, &options, PropagationEnvironment{}, permissive)
		check("list", report, degraded, err)
		if !permissive {
			// Without a policy the call is strict.
			report, err = FitSP3PreciseOrbitV2(product, "G08", &options, PropagationEnvironment{})
			check("no policy", report, false, err)
		}
		if model == "earth_phase_b" {
			options.Base.MuKm3PerS2Enabled, options.Base.MuKm3PerS2 = true, 4e5
			report, _, err = FitSP3PreciseOrbitWithValidity(product, "G08", &options, PropagationEnvironment{}, permissive)
			if report != nil {
				t.Fatal("a refused fit returned a report")
			}
			requireRefusedMu(t, "orbit fit", err)
		}
	}
}

func TestParameterFitsUseTheBuiltInOrientationBitExact(t *testing.T) {
	fx := loadEngineFixture(t, "orbit_models.json")
	product := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, "sp3/IGS0OPSFIN_20261200945_02H30M_15M_ORB.SP3")))
	for _, row := range jsonAt(t, fx, "parameter_fits").([]any) {
		model, policy := jsonAt(t, row, "model").(string), jsonAt(t, row, "policy").(string)
		options := DefaultOrbitParameterFitOptions()
		options.ForceModel, options.ForceComponents = orientedForces(t, model)
		check := func(label string, fit *OrbitParameterFit, err error) {
			t.Helper()
			fit = orbitalResource[*OrbitParameterFit](t)(fit, err)
			summary := orbitalResult[OrbitParameterFitSummary](t)(fit.Summary())
			label = model + " " + policy + " " + label
			requireCartesian(t, label, summary.InitialState, jsonAt(t, row, "state"))
			requireBit(t, label+" seed rms", summary.SeedRMS3dM, jsonAt(t, row, "seed_rms_3d_m"))
			requireBit(t, label+" rms", summary.ResidualStats.RMS3DM, jsonAt(t, row, "rms_3d_m"))
			requireBit(t, label+" condition", summary.ConditionNumber, jsonAt(t, row, "condition_number"))
			if int64(summary.Iterations) != jsonInt(t, jsonAt(t, row, "iterations")) {
				t.Fatalf("%s: %d iterations", label, summary.Iterations)
			}
		}
		permissive := policy == "permissive"
		fit, err := FitSP3ECEFOrbitParametersWithValidity(product, nil, "G01", nil, options, permissive)
		check("validity", fit, err)
		if !permissive {
			fit, err = FitSP3ECEFOrbitParameters(product, nil, "G01", nil, options)
			check("no policy", fit, err)
		}
		if model == "earth_phase_b" {
			mu := 4e5
			options.MuKm3S2 = &mu
			fit, err = FitSP3ECEFOrbitParametersWithValidity(product, nil, "G01", nil, options, permissive)
			if fit != nil {
				t.Fatal("a refused fit returned a result")
			}
			requireRefusedMu(t, "parameter fit", err)
		}
	}
}

// requireRefusedMu checks that a call refused a gravitational parameter that
// its force model does not use.
func requireRefusedMu(t *testing.T, label string, err error) {
	t.Helper()
	var status *StatusError
	if !errors.As(err, &status) || status.Code != StatusInvalidArgument || !strings.Contains(status.Detail, "mu") {
		t.Fatalf("%s: %T %v, want the gravitational parameter refused", label, err, err)
	}
}

// TestEarthForceModelsRefuseAGravitationalParameter checks that a caller's
// gravitational parameter is refused with the Earth force models, and that it
// has an effect with the others.
func TestEarthForceModelsRefuseAGravitationalParameter(t *testing.T) {
	fx := jsonAt(t, loadEngineFixture(t, "orbit_models.json"), "propagation")
	config := orbitalResult[PropagationConfig](t)(DefaultPropagationConfig())
	config.EpochTDBSeconds = jsonFloat(t, jsonAt(t, fx, "initial", "epoch"))
	config.PositionKm, config.VelocityKmPerS = jsonVec3(t, jsonAt(t, fx, "initial", "r")), jsonVec3(t, jsonAt(t, fx, "initial", "v"))
	config.Integrator, config.InitialStepS = PropagationIntegratorRK4, 60
	propagate := func(mu float64) CartesianState {
		t.Helper()
		config.MuEnabled, config.MuKm3S2 = mu != 0, mu
		ephemeris := orbitalResource[*Ephemeris](t)(PropagateState(config, []float64{config.EpochTDBSeconds + 3600}))
		return orbitalResult[[]CartesianState](t)(ephemeris.States())[0]
	}
	for _, row := range jsonAt(t, fx, "models").([]any) {
		model := jsonAt(t, row, "model").(string)
		config.ForceModel, config.ForceComponents = orientedForces(t, model)
		requireCartesian(t, model, propagate(0), jsonAt(t, row, "state"))
		config.MuEnabled, config.MuKm3S2 = true, 4e5
		ephemeris, err := PropagateState(config, []float64{config.EpochTDBSeconds + 3600})
		if ephemeris != nil {
			t.Fatalf("%s: a refused propagation returned states", model)
		}
		requireRefusedMu(t, model, err)
	}
	config.ForceModel, config.ForceComponents = PropagationForceModelComposite, ForceModelComponents{HasTwoBody: true, HasZonal: true, ZonalMaxDegree: 2}
	if propagate(4e5) == propagate(0) {
		t.Fatal("the gravitational parameter of a composite has no effect")
	}

	options := orbitalResult[TCAPropagatedCovariancePCOptions](t)(DefaultTCAPropagatedCovariancePCOptionsV2())
	for i := range options.PrimaryCovariance0 {
		options.PrimaryCovariance0[i][i], options.SecondaryCovariance0[i][i] = 1e-2, 1e-2
	}
	options.HardBodyRadiusKm, options.Method = 0.02, PCMethodFosterEqualArea
	options.ForceOptions = &TCAForceOptions{}
	options.Integrator, options.AbsTol, options.RelTol = PropagationIntegratorDP54, 1e-9, 1e-9
	options.InitialStepSeconds, options.MinStepSeconds, options.MaxStepSeconds, options.MaxSteps = 1, 1e-3, 60, 100_000
	start, end := JulianDate{Whole: 2459025}, JulianDate{Whole: 2459025, Fraction: 0.25}
	encounter := func(mu float64) ([]TCAConjunction, error) {
		options.MuKm3PerS2Enabled, options.MuKm3PerS2 = mu != 0, mu
		return FindTCAConjunctionsWithPropagatedCovarianceFromTLEs(
			requestOptionsTCAP1, requestOptionsTCAP2, requestOptionsTCAS1, requestOptionsTCAS2, start, end, nil, options)
	}
	for model, refused := range map[PropagationForceModel]bool{
		PropagationForceModelTwoBody:     false,
		PropagationForceModelEarthPhaseA: true,
	} {
		options.ForceModel = model
		without := orbitalResult[[]TCAConjunction](t)(encounter(0))
		if len(without) == 0 {
			t.Fatalf("no encounter: %+v", without)
		}
		with, err := encounter(4e5)
		if refused {
			requireRefusedMu(t, "encounter", err)
			continue
		}
		if err != nil || reflect.DeepEqual(without, with) {
			t.Fatalf("force model %v: the gravitational parameter has no effect (%v)", model, err)
		}
	}
}

// States with an eccentricity next to 1. The semi-major axes are the doubles
// nearest to mu / (2 mu / |r| - |v|^2), from rational arithmetic.
func TestSemiMajorAxisNextToAParabola(t *testing.T) {
	const mu = EarthMuKm3PerS2
	for _, tc := range []struct {
		v [3]float64
		a uint64
	}{
		{[3]float64{0, 5e-05, 0}, 0x40ab5800000293fa},
		{[3]float64{3, 4e-05, 1e-05}, 0x40adb0a72e49e69d},
		{[3]float64{10.67, 4e-05, 0}, 0x416494b7a790172c},
		{[3]float64{10.68, 4e-05, 0}, 0xc141395f45db4d7e},
		{[3]float64{0, 10.671730905249529, 0}, 0x4318de49377a47fe},
		{[3]float64{0, 10.671730905270874, 0}, 0xc318dde6219fa85a},
	} {
		state := CartesianState{PositionKm: [3]float64{7000, 0, 0}, VelocityKmPerS: tc.v}
		coe, err := CartesianToClassical(state, mu)
		if err != nil || math.Float64bits(coe.A) != tc.a {
			t.Fatalf("semi-major axis for %v: %v (%v), want %v", tc.v, coe.A, err, math.Float64frombits(tc.a))
		}
		motion, err := RelativeMeanMotionFromState(state)
		if coe.A < 0 {
			requireStatusCode(t, "mean motion of a hyperbola", err, StatusInvalidArgument)
		} else if want := math.Sqrt(mu / (coe.A * coe.A * coe.A)); err != nil || math.Abs(motion/want-1) > 1e-15 {
			t.Fatalf("mean motion for %v: %v (%v), want %v", tc.v, motion, err, want)
		}
	}

	// 2 mu / |r| = |v|^2 = 4 exactly.
	for _, tc := range []struct{ v, sign float64 }{{2, 0}, {math.Nextafter(2, 0), 1}, {math.Nextafter(2, 3), -1}} {
		state := CartesianState{PositionKm: [3]float64{4, 0, 0}, VelocityKmPerS: [3]float64{0, tc.v, 0}}
		coe, err := CartesianToClassical(state, 8)
		if err != nil {
			t.Fatal(err)
		}
		if tc.sign == 0 && !(math.IsInf(coe.A, 1) && coe.Ecc == 1) {
			t.Fatalf("parabola: A %v, Ecc %v", coe.A, coe.Ecc)
		}
		if tc.sign != 0 && (math.IsInf(coe.A, 0) || coe.A*tc.sign < 1e15) {
			t.Fatalf("speed %v: A %v", tc.v, coe.A)
		}
		later, err := PropagateKepler(coe, 8, 3)
		if err != nil || later.A != coe.A {
			t.Fatalf("speed %v: propagated A %v (%v), want %v", tc.v, later.A, err, coe.A)
		}
	}
}

func TestOpenOrbitsJustInsideTheAsymptote(t *testing.T) {
	const mu = EarthMuKm3PerS2
	// With an eccentricity of 2 the asymptote is at 2 pi / 3, and at an angle d
	// before it 1 + e cos(nu) is sqrt(3) sin(d) + 1 - cos(d).
	const asymptote = 0x1.0c152382d7365p+1 // the double nearest to 2 pi / 3
	const gapOfDouble = 2*math.Pi/3 - asymptote
	coe := ClassicalElements{P: 7000, A: -7000.0 / 3, Ecc: 2, Incl: 0.5, RAAN: 1, ArgP: 2, OrbitType: OrbitEllipticalInclined}
	for _, before := range []float64{1e-3, 1e-9, 1e-11, 1e-13, 0} {
		coe.Nu = asymptote - before
		d := asymptote - coe.Nu + gapOfDouble
		want := coe.P / (math.Sqrt(3)*math.Sin(d) + 2*math.Sin(d/2)*math.Sin(d/2))
		state, err := ClassicalToCartesian(coe, mu)
		if err != nil {
			t.Fatalf("%g rad before the asymptote: %v", before, err)
		}
		r := state.PositionKm
		if got := math.Sqrt(r[0]*r[0] + r[1]*r[1] + r[2]*r[2]); math.Abs(got/want-1) > 1e-14 {
			t.Fatalf("%g rad before the asymptote: radius %v, want %v", before, got, want)
		}
		mee, err := ClassicalToModifiedEquinoctial(coe, RetrogradeFactorPrograde)
		if err != nil {
			t.Fatalf("%g rad before the asymptote, modified equinoctial: %v", before, err)
		}
		mee = ModifiedEquinoctialElements{P: mee.P, F: 2, H: mee.H, K: mee.K, L: coe.Nu, Retrograde: RetrogradeFactorPrograde}
		back, err := ModifiedEquinoctialToClassical(mee)
		if err != nil || back.Ecc != 2 {
			t.Fatalf("%g rad before the asymptote: classical elements %+v (%v)", before, back, err)
		}
		state, err = ModifiedEquinoctialToCartesian(mee, mu)
		if err != nil {
			t.Fatalf("%g rad before the asymptote, state: %v", before, err)
		}
		r = state.PositionKm
		if got := math.Sqrt(r[0]*r[0] + r[1]*r[1] + r[2]*r[2]); math.Abs(got/want-1) > 1e-14 {
			t.Fatalf("%g rad before the asymptote: modified equinoctial radius %v, want %v", before, got, want)
		}

		// tanh(H / 2) = tan(nu / 2) / sqrt(3), and tan(nu / 2) is
		// sqrt(3) - 4 tan(d / 2) / (1 + sqrt(3) tan(d / 2)).
		near := func(label string, got float64, err error, want, tolerance float64) {
			t.Helper()
			if err != nil || math.Abs(got-want) > tolerance {
				t.Fatalf("%g rad before the asymptote, %s: %v (%v), want %v", before, label, got, err, want)
			}
		}
		u := math.Tan(d/2) / (1 + math.Sqrt(3)*math.Tan(d/2))
		hyperbolic := math.Log(2-4/math.Sqrt(3)*u) - math.Log(4/math.Sqrt(3)*u)
		mean := 2*math.Sinh(hyperbolic) - hyperbolic
		h, err := TrueToEccentricAnomaly(coe.Nu, 2)
		near("hyperbolic anomaly", h, err, hyperbolic, 1e-13)
		m, err := TrueToMeanAnomaly(coe.Nu, 2)
		near("mean anomaly", m, err, mean, 1e-12*mean)
		trueAnomaly, err := EccentricToTrueAnomaly(h, 2)
		near("true anomaly", trueAnomaly, err, coe.Nu, 1e-15)
		trueAnomaly, err = MeanToTrueAnomaly(m, 2)
		near("true anomaly from the mean", trueAnomaly, err, coe.Nu, 1e-15)
		later, err := PropagateKepler(coe, mu, 60)
		if err != nil || later.Nu < coe.Nu {
			t.Fatalf("%g rad before the asymptote, propagated: %v (%v)", before, later.Nu, err)
		}
		eq, err := ClassicalToEquinoctial(coe, RetrogradeFactorPrograde)
		near("mean longitude", eq.Lambda, err, mean, 1e-12*mean+math.Pi)
	}
	coe.Nu = math.Nextafter(asymptote, 3)
	_, eccErr := TrueToEccentricAnomaly(coe.Nu, 2)
	_, meanErr := TrueToMeanAnomaly(coe.Nu, 2)
	_, keplerErr := PropagateKepler(coe, mu, 60)
	for _, err := range []error{eccErr, meanErr, keplerErr} {
		st := requireStatusCode(t, "anomaly beyond the asymptote", err, StatusInvalidArgument)
		if st.Engine == nil || st.Engine.Kind != "beyond_asymptote" {
			t.Fatalf("anomaly beyond the asymptote: engine error %+v", st.Engine)
		}
	}
	_, err := ClassicalToCartesian(coe, mu)
	requireStatusCode(t, "beyond the asymptote", err, StatusInvalidArgument)
	_, err = ClassicalToModifiedEquinoctial(coe, RetrogradeFactorPrograde)
	requireStatusCode(t, "beyond the asymptote, modified equinoctial", err, StatusInvalidArgument)
}

func TestSemiMajorAxisRange(t *testing.T) {
	eq := EquinoctialElements{H: 0.01, K: 0.02, P: 0.1, Q: 0.2, Lambda: 0.5, Retrograde: RetrogradeFactorPrograde}
	// A hyperbola with an eccentricity of 1e6 and the shortest P has the shortest A.
	open := ClassicalElements{P: 1e-9, A: -1e-9 / (1e12 - 1), Ecc: 1e6, Incl: 0.5, OrbitType: OrbitEllipticalInclined}
	if _, err := ClassicalToEquinoctial(open, RetrogradeFactorPrograde); err != nil {
		t.Fatalf("A of %g km: %v", open.A, err)
	}
	if _, err := PropagateKepler(open, 1e-9, 1e-9); err != nil {
		t.Fatalf("A of %g km, propagated: %v", open.A, err)
	}
	// Next to a parabola the longest P has a much longer A.
	flat := ClassicalElements{P: 1e15, Ecc: 1 - 1e-9, Incl: 0.5, OrbitType: OrbitEllipticalInclined}
	flat.A = flat.P / ((1 - flat.Ecc) * (1 + flat.Ecc))
	wide, err := ClassicalToEquinoctial(flat, RetrogradeFactorPrograde)
	if err != nil || wide.A != flat.A {
		t.Fatalf("A of %g km: %v (%v)", flat.A, wide.A, err)
	}
	if _, err := PropagateKepler(flat, EarthMuKm3PerS2, 1e6); err != nil {
		t.Fatalf("A of %g km, propagated: %v", flat.A, err)
	}
	for _, a := range []float64{0.99e-21, 1.01e25} {
		eq.A = a
		_, err := EquinoctialToClassical(eq)
		requireStatusCode(t, "equinoctial to classical", err, StatusInvalidArgument)
		_, err = EquinoctialToCartesian(eq, EarthMuKm3PerS2)
		requireStatusCode(t, "equinoctial to state", err, StatusInvalidArgument)
	}
}

func TestOpenAnomalyLimits(t *testing.T) {
	for _, tc := range []struct {
		name  string
		call  func(anomaly, eccentricity float64) (float64, error)
		ecc   float64
		limit float64
	}{
		{"hyperbolic from mean", MeanToEccentricAnomaly, 1.5, 1e60},
		{"parabolic from mean", MeanToEccentricAnomaly, 1, 1e60},
		{"true from mean, hyperbola", MeanToTrueAnomaly, 1.5, 1e60},
		{"true from mean, parabola", MeanToTrueAnomaly, 1, 1e60},
		{"mean from hyperbolic", EccentricToMeanAnomaly, 1.5, 140},
		{"true from hyperbolic", EccentricToTrueAnomaly, 1.5, 140},
		{"mean from parabolic", EccentricToMeanAnomaly, 1, 1e20},
		{"true from parabolic", EccentricToTrueAnomaly, 1, 1e20},
	} {
		for _, sign := range []float64{1, -1} {
			if value, err := tc.call(sign*tc.limit, tc.ecc); err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
				t.Fatalf("%s at %g: %v (%v)", tc.name, sign*tc.limit, value, err)
			}
			_, err := tc.call(sign*tc.limit*1.001, tc.ecc)
			requireStatusCode(t, tc.name, err, StatusInvalidArgument)
		}
	}
	if solution, err := SolveKepler(1e60, 1.5); err != nil || math.Abs(solution.AnomalyRad-math.Log(2e60/1.5)) > 1e-13 {
		t.Fatalf("Kepler's equation at 1e60: %+v (%v)", solution, err)
	}
	// A mean anomaly of 1e30 is reached on the shortest hyperbola.
	open := ClassicalElements{P: 1.25e-9, A: -1e-9, Ecc: 1.5, Incl: 0.5, OrbitType: OrbitEllipticalInclined}
	later, err := PropagateKepler(open, 1e9, 1e12)
	if err != nil || math.Abs(later.Nu-math.Acos(-1/1.5)) > 1e-14 {
		t.Fatalf("hyperbola after 1e12 s: %v (%v)", later.Nu, err)
	}
}

func TestParabolasNextToTheAsymptote(t *testing.T) {
	const mu = EarthMuKm3PerS2
	parabola := ClassicalElements{P: 7000, A: math.Inf(1), Ecc: 1, Incl: 0.5, RAAN: 1, ArgP: 2, Nu: math.Pi, OrbitType: OrbitEllipticalInclined}

	// The double nearest to pi lies 1.2e-16 rad short of it. It counts as the
	// asymptote where an anomaly is computed, and not between element sets.
	_, eccErr := TrueToEccentricAnomaly(parabola.Nu, 1)
	_, meanErr := TrueToMeanAnomaly(parabola.Nu, 1)
	_, keplerErr := PropagateKepler(parabola, mu, 60)
	for _, err := range []error{eccErr, meanErr, keplerErr} {
		st := requireStatusCode(t, "anomaly at pi", err, StatusInvalidArgument)
		if st.Engine == nil || st.Engine.Kind != "beyond_asymptote" {
			t.Fatalf("anomaly at pi: engine error %+v", st.Engine)
		}
	}
	for _, nu := range []float64{math.Pi, math.Nextafter(math.Pi, 0)} {
		parabola.Nu = nu
		mee, err := ClassicalToModifiedEquinoctial(parabola, RetrogradeFactorPrograde)
		if err != nil {
			t.Fatalf("modified equinoctial elements at %v: %v", nu, err)
		}
		mee = ModifiedEquinoctialElements{P: 7000, F: 1, H: mee.H, K: mee.K, L: nu, Retrograde: RetrogradeFactorPrograde}
		if back, err := ModifiedEquinoctialToClassical(mee); err != nil || back.Ecc != 1 {
			t.Fatalf("classical elements at %v: %+v (%v)", nu, back, err)
		}
		_, err = ClassicalToCartesian(parabola, mu)
		requireStatusCode(t, "state from classical elements", err, StatusInvalidArgument)
		_, err = ModifiedEquinoctialToCartesian(mee, mu)
		requireStatusCode(t, "state from modified equinoctial elements", err, StatusInvalidArgument)
	}
	parabola.Nu = math.Nextafter(math.Pi, 0)
	if _, err := TrueToMeanAnomaly(parabola.Nu, 1); err != nil {
		t.Fatalf("mean anomaly next to pi: %v", err)
	}
	parabola.Nu = math.Pi - 1e-14
	if _, err := ClassicalToCartesian(parabola, mu); err != nil {
		t.Fatalf("state 1e-14 rad before the asymptote: %v", err)
	}
}

func TestPropagateKeplerOrbitTypeAndInclination(t *testing.T) {
	const mu = EarthMuKm3PerS2
	for _, tc := range []struct {
		label     string
		ecc, incl float64
		orbitType OrbitType
		ok        bool
	}{
		{"circular", 0, 0.5, OrbitEllipticalInclined, true},
		{"nearly circular", 1e-12, 0.5, OrbitEllipticalInclined, true},
		{"equatorial", 0.1, 0, OrbitEllipticalInclined, true},
		{"circular and equatorial", 0, 0, OrbitEllipticalInclined, true},
		{"circular, equatorial type", 0, 0, OrbitEllipticalEquatorial, true},
		{"just below 0", 0.1, -0.9e-10, OrbitEllipticalInclined, true},
		{"just above pi", 0.1, math.Pi + 0.9e-10, OrbitEllipticalInclined, true},
		{"below 0", 0.1, -1.1e-10, OrbitEllipticalInclined, false},
		{"above pi", 0.1, math.Pi + 1.1e-10, OrbitEllipticalInclined, false},
	} {
		elements := ClassicalElements{P: 7000, A: 7000 / (1 - tc.ecc*tc.ecc), Ecc: tc.ecc, Incl: tc.incl, Nu: 0.3, OrbitType: tc.orbitType}
		later, err := PropagateKepler(elements, mu, 60)
		if !tc.ok {
			requireStatusCode(t, tc.label, err, StatusInvalidArgument)
		} else if err != nil || later.Incl != tc.incl || later.Nu <= 0.3 {
			t.Fatalf("%s: %+v (%v)", tc.label, later, err)
		}
	}
}
