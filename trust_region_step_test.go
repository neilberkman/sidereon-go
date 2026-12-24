//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"fmt"
	"math"
	"testing"
)

// stepSolves runs every fit and solve that takes the trust-region step and
// returns the bits of its result.
func stepSolves(t *testing.T, step TrustRegionSubproblem) (map[string]string, map[string]error) {
	t.Helper()
	bits := func(values ...float64) string {
		text := ""
		for _, value := range values {
			text += fmt.Sprintf("%016x ", math.Float64bits(value))
		}
		return text
	}
	results, failures := map[string]string{}, map[string]error{}
	sp3, nav := statedOptionsSources(t)
	selectAsRTKLIB(t, nav)

	static := func(name string, solve func(*StaticPositionOptions) (*StaticPositionSolution, StaticPositionErrorKind, error)) {
		options := orbitalResult[StaticPositionOptions](t)(DefaultStaticPositionOptions())
		options.RobustEnabled = true
		options.InitialPositionM = [3]float64{3582105, 532589, 5232754}
		if name != "static broadcast" {
			options.InitialPositionM = [3]float64{4484100, 550600, 4487500}
		}
		options.Subproblem = step
		solution, _, err := solve(&options)
		if err != nil {
			failures[name] = err
			return
		}
		closeAfterTest(t, solution)
		position := orbitalResult[[3]float64](t)(solution.Position())
		results[name] = bits(position[:]...)
	}
	used := usedSPPConfig()
	used.Observations[2].PseudorangeM += 40
	static("static SP3", func(options *StaticPositionOptions) (*StaticPositionSolution, StaticPositionErrorKind, error) {
		return SolveStaticPositionSP3(sp3, []StaticPositionEpoch{{Inputs: SPPInputsV2{Base: used}}}, options)
	})
	static("static SP3 V3", func(options *StaticPositionOptions) (*StaticPositionSolution, StaticPositionErrorKind, error) {
		return SolveStaticPositionSP3V3(sp3, []StaticPositionEpochV3{{Inputs: SPPInputsV3{Base: SPPInputsV2{Base: used}}}}, options)
	})
	broadcast := broadcastEpoch(t, nav)
	broadcast.Troposphere, broadcast.Ionosphere = false, false
	broadcast.KlobucharAlpha, broadcast.KlobucharBeta = [4]float64{}, [4]float64{}
	static("static broadcast", func(options *StaticPositionOptions) (*StaticPositionSolution, StaticPositionErrorKind, error) {
		return SolveStaticPositionBroadcast(nav, []StaticPositionEpoch{{Inputs: SPPInputsV2{Base: broadcast}}}, options)
	})

	// A nearly geostationary orbit, positions rounded to a metre.
	var samples []SGP4FitSample
	for _, row := range []struct {
		day       float64
		positionM [3]float64
	}{
		{0.0, [3]float64{32243.630, 27158.420, 28.440}},
		{0.125, [3]float64{3505.901, 42015.807, 43.999}},
		{0.25, [3]float64{-27303.921, 32135.055, 33.652}},
		{0.375, [3]float64{-42041.462, 3326.180, 3.483}},
		{0.5, [3]float64{-32020.801, -27444.624, -28.740}},
		{0.625, [3]float64{-3145.134, -42050.608, -44.035}},
		{0.75, [3]float64{27574.713, -31894.137, -33.399}},
		{0.875, [3]float64{42052.839, -2963.631, -3.104}},
		{1.0, [3]float64{31772.104, 27708.657, 29.016}},
	} {
		samples = append(samples, SGP4FitSample{JDWhole: 2459000 + math.Floor(row.day), JDFraction: row.day - math.Floor(row.day), PositionTEMEKm: row.positionM})
	}
	tle := orbitalResult[SGP4FitConfig](t)(SGP4FitConfigDefaults())
	tle.Subproblem = step
	if fit, err := FitSGP4TLE(samples, tle); err != nil {
		failures["TLE"] = err
	} else {
		closeAfterTest(t, fit)
		statistics := orbitalResult[SGP4FitStatistics](t)(fit.Statistics())
		results["TLE"] = bits(statistics.Cost, statistics.Optimality, statistics.RMSPositionKm, float64(statistics.NFEV))
	}

	precise := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, "rtk/GBM0MGXRAP_20201770000_01D_05M_ORB_120epoch.sp3")))
	record := orbitalResult[BroadcastFitOptions](t)(DefaultBroadcastFitOptions())
	record.FitIntervalS, record.SampleStepS = 5400, 300
	record.Subproblem = step
	toe := GNSSWeekTow{System: GPST, Week: 2111, TOWSeconds: 349200}
	if fit, err := FitBroadcastEphemeris(EphemerisSourceFromSP3(precise), "G08", toe, &record); err != nil {
		failures["broadcast"] = err
	} else {
		elements := fit.FloatSolution.Record.Elements
		results["broadcast"] = bits(fit.Cost, fit.Optimality, elements.SqrtA, elements.E, elements.M0, float64(fit.NFEV))
	}

	sensors, arrivals := sourceFixture()
	sensors = append(sensors, SourceSensor{Dimension: 3, PositionM: [3]float64{900, 800, 700}})
	arrivals = append(arrivals, 3.1e-6)
	source := orbitalResult[SourceLocateOptions](t)(SourceLocateOptionsInit())
	source.Loss, source.TimingSigmaS, source.FScaleS = SourceLossCauchy, 1e-8, 1
	source.Subproblem = step
	if solution, err := LocateSource(sensors, arrivals, 299792458, &source); err != nil {
		failures["source"] = err
	} else {
		closeAfterTest(t, solution)
		summary := orbitalResult[SourceSolutionSummary](t)(solution.Summary())
		results["source"] = bits(append(summary.PositionM[:], summary.OriginTimeS)...)
	}

	series := GeodeticPositionSeries{Frame: GeodeticTimeSeriesFrameENU}
	for _, row := range []struct {
		year      float64
		positionM [3]float64
	}{
		{2020.00, [3]float64{0.0021, -0.0010, -0.0012}},
		{2020.23, [3]float64{0.0037, -0.0021, 0.0034}},
		{2020.46, [3]float64{0.0108, -0.0059, 0.0034}},
		{2020.69, [3]float64{0.0652, -0.0334, 0.0017}},
		{2020.92, [3]float64{0.0183, -0.0101, 0.0044}},
		{2021.15, [3]float64{0.0254, -0.0139, 0.0046}},
		{2021.38, [3]float64{0.0311, -0.0170, -0.0257}},
		{2021.61, [3]float64{0.0325, -0.0180, 0.0069}},
		{2021.84, [3]float64{0.0416, -0.0228, 0.0035}},
		{2022.07, [3]float64{0.0148, -0.0096, 0.0078}},
		{2022.30, [3]float64{0.0509, -0.0279, 0.0079}},
		{2022.53, [3]float64{0.0564, -0.0309, 0.0066}},
		{2022.76, [3]float64{0.0594, -0.0327, 0.0592}},
		{2022.99, [3]float64{0.0669, -0.0367, 0.0106}},
		{2023.22, [3]float64{0.0727, -0.0398, 0.0092}},
		{2023.45, [3]float64{0.0738, -0.0406, 0.0133}},
	} {
		series.Samples = append(series.Samples, GeodeticPositionSample{EpochYear: row.year, PositionM: row.positionM})
	}
	trajectory := orbitalResult[GeodeticTrajectoryFitOptions](t)(DefaultGeodeticTrajectoryFitOptions())
	trajectory.Loss, trajectory.FScaleM = GeodeticTrajectoryLossCauchy, 0.002
	trajectory.Subproblem = step
	if fit, err := FitGeodeticTrajectory(series, GeodeticTrajectoryModel{IncludeAnnual: true, IncludeSemiannual: true}, &trajectory); err != nil {
		failures["trajectory"] = err
	} else {
		closeAfterTest(t, fit)
		east := orbitalResult[[3]GeodeticTrajectoryComponent](t)(fit.Components())[0]
		results["trajectory"] = bits(east.PositionM, east.VelocityMPerYr, east.AnnualSinM, east.AnnualCosM)
	}
	return results, failures
}

func TestTrustRegionStepReachesEveryFit(t *testing.T) {
	// The results of 4.7.0, whose only step was the one of SciPy.
	old := map[string]string{
		"static SP3":       "41511b085f03498b 4120cd66a7d537d6 41511e622ec93ed5 ",
		"static SP3 V3":    "41511b085f03498b 4120cd66a7d537d6 41511e622ec93ed5 ",
		"static broadcast": "414b544fa8604d6c 412040dd435e5fb8 4153f61f89232f8c ",
		"TLE":              "405db44df32ed2d8 40580ce3585a6b61 40148dca1661f4d7 4042000000000000 ",
		"broadcast":        "3f3e47b60e054788 3eb73954d0972080 40b421b0adb865c4 3f75e334d72b8bff 3ff552cc2af78e6f 4010000000000000 ",
		"source":           "4068301485fa1b35 40726f288b284d44 4078bf22aa786b11 3e456484968b342a ",
		"trajectory":       "3fa361f0ee1785cd 3f96a15338358df9 3f4693179109440f bf4e0ba09d3fcc1d ",
	}
	scipy, failures := stepSolves(t, TrustRegionSubproblemSciPy)
	for name, want := range old {
		if err := failures[name]; err != nil {
			t.Errorf("%s: %v", name, err)
		} else if scipy[name] != want {
			t.Errorf("%s with the step of SciPy: %s, want %s", name, scipy[name], want)
		}
	}

	usual, failures := stepSolves(t, TrustRegionSubproblemMinpackLMPar)
	for name := range old {
		if err := failures[name]; err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	// The broadcast fit and the source take the same path with both steps here.
	for _, name := range []string{"static SP3", "static SP3 V3", "static broadcast", "TLE", "trajectory"} {
		if usual[name] == scipy[name] {
			t.Errorf("%s: the step has no effect", name)
		}
	}

	_, failures = stepSolves(t, TrustRegionSubproblem(97))
	for name := range old {
		requireInvalidArgumentNaming(t, name+" with an unknown step", failures[name], "subproblem")
	}
}
