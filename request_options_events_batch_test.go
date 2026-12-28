//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"testing"
)

// requireSatelliteEventReport compares every timeline of report with the
// engine report in want: span, events with their evidence, and untested
// spans, by bits.
func requireSatelliteEventReport(t *testing.T, label string, report *SatelliteEventReport, want any) {
	t.Helper()
	kinds := map[string]SatelliteEventKind{
		"Maneuver":  SatelliteEventKindManeuver,
		"ClockJump": SatelliteEventKindClockJump,
		"Outage":    SatelliteEventKindOutage,
	}
	reasons := map[string]UntestedReason{
		"TooFewSamples":          UntestedReasonTooFewSamples,
		"GapTooLong":             UntestedReasonGapTooLong,
		"FitFailed":              UntestedReasonFitFailed,
		"ClockGap":               UntestedReasonClockGap,
		"BroadcastExtrapolation": UntestedReasonBroadcastExtrapolation,
		"IsolatedDataSet":        UntestedReasonIsolatedDataSet,
		"RunEnd":                 UntestedReasonRunEnd,
		"ToleranceAboveMaximum":  UntestedReasonToleranceAboveMaximum,
		"NoOrbitLimits":          UntestedReasonNoOrbitLimits,
	}
	wantSats := jsonAt(t, want, "satellites").([]any)
	gotSats, err := report.Satellites()
	if err != nil || len(gotSats) != len(wantSats) {
		t.Fatalf("%s: Satellites = %v, %v; want %d", label, gotSats, err, len(wantSats))
	}
	for i, entry := range wantSats {
		name := jsonAt(t, entry, "satellite").(string)
		if gotSats[i] != name {
			t.Fatalf("%s: satellite %d = %s, want %s", label, i, gotSats[i], name)
		}
		timeline, ok, err := report.Timeline(name)
		if err != nil || !ok {
			t.Fatalf("%s: Timeline(%s) = %v, %v", label, name, ok, err)
		}
		t.Cleanup(func() { _ = timeline.Close() })
		at := label + " " + name
		summary, err := timeline.Summary()
		if err != nil {
			t.Fatal(err)
		}
		requireBit(t, at+" first", summary.FirstJ2000S, jsonAt(t, entry, "first"))
		requireBit(t, at+" last", summary.LastJ2000S, jsonAt(t, entry, "last"))
		events, err := timeline.Events()
		wantEvents := jsonAt(t, entry, "events").([]any)
		if err != nil || len(events) != len(wantEvents) {
			t.Fatalf("%s: %d events, %v; want %d", at, len(events), err, len(wantEvents))
		}
		for j, wantEvent := range wantEvents {
			kind, known := kinds[jsonAt(t, wantEvent, "kind").(string)]
			if !known || events[j].Kind != kind {
				t.Fatalf("%s event %d: kind %v, want %v", at, j, events[j].Kind, jsonAt(t, wantEvent, "kind"))
			}
			requireBit(t, at+" event start", events[j].StartJ2000S, jsonAt(t, wantEvent, "start"))
			if end := jsonAt(t, wantEvent, "end"); end == nil {
				if events[j].HasEndJ2000S {
					t.Fatalf("%s event %d: has an end, want none", at, j)
				}
			} else {
				if !events[j].HasEndJ2000S {
					t.Fatalf("%s event %d: no end", at, j)
				}
				requireBit(t, at+" event end", events[j].EndJ2000S, end)
			}
			evidence, err := timeline.EventEvidence(j)
			wantEvidence := jsonAt(t, wantEvent, "evidence").([]any)
			if err != nil || len(evidence) != len(wantEvidence) {
				t.Fatalf("%s event %d: %d evidence, %v; want %d", at, j, len(evidence), err, len(wantEvidence))
			}
			for k, item := range wantEvidence {
				if jsonAt(t, item, "kind").(string) != "ArcFitResidual" || evidence[k].Kind != EventEvidenceKindArcFitResidual {
					t.Fatalf("%s event %d evidence %d: kind %v, want %v", at, j, k, evidence[k].Kind, jsonAt(t, item, "kind"))
				}
				requireBit(t, at+" rms_3d_m", evidence[k].RMS3DM, jsonAt(t, item, "rms_3d_m"))
				requireBit(t, at+" bound_m", evidence[k].BoundM, jsonAt(t, item, "bound_m"))
				if int64(evidence[k].Samples) != jsonInt(t, jsonAt(t, item, "samples")) {
					t.Fatalf("%s evidence samples = %d, want %v", at, evidence[k].Samples, jsonAt(t, item, "samples"))
				}
			}
		}
		untested, err := timeline.Untested()
		wantUntested := jsonAt(t, entry, "untested").([]any)
		if err != nil || len(untested) != len(wantUntested) {
			t.Fatalf("%s: %d untested, %v; want %d", at, len(untested), err, len(wantUntested))
		}
		for k, span := range wantUntested {
			reason, known := reasons[jsonAt(t, span, "reason").(string)]
			if !known || untested[k].Reason != reason {
				t.Fatalf("%s untested %d: reason %v, want %v", at, k, untested[k].Reason, jsonAt(t, span, "reason"))
			}
			requireBit(t, at+" untested start", untested[k].StartJ2000S, jsonAt(t, span, "start"))
			requireBit(t, at+" untested end", untested[k].EndJ2000S, jsonAt(t, span, "end"))
		}
	}
}

// TestSP3OrbitEventsGeometryThresholdsBitExact pins GapFitOptions.Fit.
// GeometryThresholds in SP3OrbitEvents against the engine. No valid threshold
// changes the report: the arc-fit test keeps only each fit's RMS residual,
// and the rank test that can fail a fit does not read the thresholds (the
// generator asserts the equality). The thresholds are shown to reach the
// engine by the refusal of invalid values, which comes from the C entry point
// that takes them, with the status of FitSP3PreciseOrbitV2.
func TestSP3OrbitEventsGeometryThresholdsBitExact(t *testing.T) {
	fx := jsonAt(t, loadEngineFixture(t, "request_options.json"), "sp3_orbit_events_v2")
	sp3s, _, _ := loadG03ManeuverFixtures(t)
	fitDefaults, err := OrbitFitOptionsV3Defaults()
	if err != nil {
		t.Fatal(err)
	}
	thresholds := GeometryQualityThresholds{
		CondCutoff: jsonFloat(t, jsonAt(t, fx, "cond_cutoff")),
		GDOPCutoff: jsonFloat(t, jsonAt(t, fx, "gdop_cutoff")),
	}
	if fitDefaults.GeometryThresholds == nil || *fitDefaults.GeometryThresholds == thresholds {
		t.Fatalf("default thresholds %+v must differ from the case %+v", fitDefaults.GeometryThresholds, thresholds)
	}
	base, err := DefaultSP3OrbitEventOptions()
	if err != nil {
		t.Fatal(err)
	}
	if !base.EnableGapFit {
		t.Fatal("the default options must run the gap fit")
	}
	base.GapFit.UseCustomFit = true
	base.GapFit.Fit = fitDefaults

	run := func(label string, options *SP3OrbitEventOptions) {
		t.Helper()
		report, err := SP3OrbitEvents(sp3s, options)
		if err != nil {
			t.Fatalf("%s: %v", label, err)
		}
		t.Cleanup(func() { _ = report.Close() })
		requireSatelliteEventReport(t, label, report, jsonAt(t, fx, "report"))
	}

	withThresholds := base
	th := thresholds
	withThresholds.GapFit.Fit.GeometryThresholds = &th
	run("custom fit with thresholds", &withThresholds)

	// Callers that do not set the thresholds keep their results.
	noThresholds := base
	noThresholds.GapFit.Fit.GeometryThresholds = nil
	run("custom fit without thresholds", &noThresholds)
	defaults, err := DefaultSP3OrbitEventOptions()
	if err != nil {
		t.Fatal(err)
	}
	run("default options", &defaults)
	run("nil options", nil)

	// Invalid thresholds: refused by the C entry point that takes them,
	// with the status of the orbit-fit calls.
	trimmed := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, "trimmed.sp3")))
	for _, tc := range []struct {
		name string
		th   GeometryQualityThresholds
	}{
		{"negative_cond", GeometryQualityThresholds{CondCutoff: -1.0, GDOPCutoff: 10.0}},
		{"infinite_cond", GeometryQualityThresholds{CondCutoff: math.Inf(1), GDOPCutoff: 10.0}},
		{"nan_gdop", GeometryQualityThresholds{CondCutoff: 10.0, GDOPCutoff: math.NaN()}},
		{"infinite_gdop", GeometryQualityThresholds{CondCutoff: 10.0, GDOPCutoff: math.Inf(1)}},
	} {
		bad := base
		badTh := tc.th
		bad.GapFit.Fit.GeometryThresholds = &badTh
		_, err := SP3OrbitEvents(sp3s, &bad)
		st := requireStatusCode(t, tc.name, err, StatusInvalidArgument)
		if !strings.Contains(st.Detail, "sidereon_sp3_orbit_events_v2") || !strings.Contains(st.Detail, "geometry_thresholds") {
			t.Fatalf("%s: detail = %q", tc.name, st.Detail)
		}
		fitOpts := fitDefaults
		fitOpts.GeometryThresholds = &badTh
		_, fitErr := FitSP3PreciseOrbitV2(trimmed, "G08", &fitOpts, PropagationEnvironment{})
		fitSt := requireStatusCode(t, tc.name+" orbit fit", fitErr, StatusInvalidArgument)
		if fitSt.Code != st.Code {
			t.Fatalf("%s: status %v, orbit fit %v", tc.name, st.Code, fitSt.Code)
		}
	}

	// A stated fit applies without UseCustomFit. Without gap fits it is not read.
	invalid := GeometryQualityThresholds{CondCutoff: -1.0, GDOPCutoff: math.NaN()}
	inactiveFit := base
	inactiveFit.GapFit.UseCustomFit = false
	inactiveFit.GapFit.Fit.GeometryThresholds = &invalid
	_, err = SP3OrbitEvents(sp3s, &inactiveFit)
	requireInvalidArgumentNaming(t, "Fit without UseCustomFit", err, "geometry_thresholds")
	inactiveGap := base
	inactiveGap.EnableGapFit = false
	inactiveGap.GapFit.Fit.GeometryThresholds = &invalid
	if report, err := SP3OrbitEvents(sp3s, &inactiveGap); err != nil {
		t.Fatalf("EnableGapFit=false: %v", err)
	} else {
		_ = report.Close()
	}

	// A closed product returns ErrClosed on the route that takes thresholds.
	closed := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, "sp3/IGS0OPSFIN_20240050000_01D_15M_ORB_G03_G04_G05.SP3")))
	if err := closed.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := SP3OrbitEvents([]*SP3{sp3s[0], closed}, &withThresholds); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed product: %v, want ErrClosed", err)
	}
	// A closed space-weather table in the custom fit's environment.
	table := orbitalResource[*SpaceWeatherTable](t)(ParseSpaceWeatherCSV([]byte(requestOptionsSWCSV)))
	if err := table.Close(); err != nil {
		t.Fatal(err)
	}
	closedEnv := withThresholds
	closedEnv.GapFit.Environment = PropagationEnvironment{SpaceWeather: table}
	if _, err := SP3OrbitEvents(sp3s, &closedEnv); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed space-weather table: %v, want ErrClosed", err)
	}
}

// engineGDOPRefusal returns the GDOP of the degenerate_geometry_gdop cause
// of a batch epoch's engine error.
func engineGDOPRefusal(t *testing.T, engine *EngineError) float64 {
	t.Helper()
	node := EngineJSONValue{Kind: EngineJSONObject, Object: map[string]EngineJSONValue{
		"kind":   {Kind: EngineJSONString, String: engine.Kind},
		"fields": {Kind: EngineJSONObject, Object: engine.TypedFields},
	}}
	for node.Object["kind"].String != "degenerate_geometry_gdop" {
		next, ok := node.Object["fields"].Object["cause"]
		if !ok {
			t.Fatalf("no degenerate_geometry_gdop cause in %+v", engine)
		}
		node = next
	}
	field := node.Object["fields"].Object["gdop"]
	value, err := (EngineFloat{BitsHex: field.Object["bits_hex"].String, Decimal: field.Object["decimal"].String}).Float64()
	if err != nil {
		t.Fatal(err)
	}
	return value
}

// TestSolveSPPBatchV3SerialBitExact pins SolveSPPBatchV3Serial against the
// engine. Epoch 0 carries NeQuick-G coefficients, a separate QZSS clock, the
// Saastamoinen-Niell troposphere, and geodetic output; epoch 1 an SBAS grid
// without geodetic output; epoch 2 a maximum GDOP that no geometry meets.
// Each field is shown to change the result by a contrast batch that changes
// it alone in one epoch: NeQuick-G off, QZSS on the GPS clock, the RTKLIB
// troposphere (epoch 0), no SBAS grid (epoch 1), the default policy
// (epoch 2), and geodetic output on epoch 0 but not on epoch 1.
func TestSolveSPPBatchV3SerialBitExact(t *testing.T) {
	fx := jsonAt(t, loadEngineFixture(t, "request_options.json"), "spp_batch_v3_serial")
	sp3 := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, "rtk/GBM0MGXRAP_20201770000_01D_05M_ORB_120epoch.sp3")))
	t0 := jsonFloat(t, jsonAt(t, fx, "t0"))
	rx := jsonVec3(t, jsonAt(t, fx, "rx"))

	var igps []SBASIGPV2
	for _, lat := range []float64{20, 25, 30, 35, 40, 45, 50} {
		for _, lon := range []float64{120, 125, 130, 135, 140, 145, 150, 155, 160} {
			igps = append(igps, SBASIGPV2{
				Base: SBASIGP{
					LatitudeDeg:     lat,
					LongitudeDeg:    lon,
					VerticalDelayM:  3.25,
					HasGIVEVariance: true,
					GIVEVarianceM2:  0.16,
				},
				T0J2000S: t0,
			})
		}
	}
	grid := orbitalResource[*SBASIonoGrid](t)(NewSBASIonoGrid(2, igps))
	// The reference values have the variances of RTKLIB.
	if err := grid.SetVarianceModel(SBASIonoVarianceRTKLIBAgeScaled); err != nil {
		t.Fatal(err)
	}

	defaults, err := SPPInputsV3Init()
	if err != nil {
		t.Fatal(err)
	}
	makeEpoch := func(index int) SPPInputsV3 {
		rows := jsonAt(t, fx, "obs", index).([]any)
		observations := make([]SPPObservation, len(rows))
		for i, row := range rows {
			observations[i] = SPPObservation{SatelliteID: jsonAt(t, row, "sat").(string), PseudorangeM: jsonFloat(t, jsonAt(t, row, "pr"))}
		}
		epoch := t0 + 30.0*float64(index)
		in := defaults
		in.Base.Base.Observations = observations
		in.Base.Base.TRxJ2000S = epoch
		in.Base.Base.TRxSecondOfDayS = 3_600.0 + (epoch - t0)
		in.Base.Base.DayOfYear = 177.0 + (3_600.0+(epoch-t0))/86_400.0
		in.Base.Base.InitialGuess = [4]float64{rx[0] + 40.0, rx[1] - 25.0, rx[2] + 30.0, 0.0}
		in.Base.Base.Ionosphere = true
		in.Base.Base.Troposphere = true
		in.Base.Base.KlobucharAlpha = [4]float64{4.6566e-09, 1.4901e-08, -5.9605e-08, -1.1921e-07}
		in.Base.Base.KlobucharBeta = [4]float64{81920.0, 98304.0, -65536.0, -524290.0}
		in.Base.Models.TroposphereModel = TroposphereRTKLIB
		return in
	}
	nequick := GalileoNeQuickCoeffs{AI0: 28.25, AI1: 0.0078125, AI2: 0.010071}
	e0 := makeEpoch(0)
	e0.GalileoNeQuickEnabled = true
	e0.GalileoNeQuick = nequick
	e0.Base.Models = SPPModelOptions{QZSSClock: QZSSClockSeparate, TroposphereModel: TroposphereSaastamoinenNiell}
	e0.Base.Base.PressureHPA, e0.Base.Base.TemperatureK, e0.Base.Base.RelativeHumidity = 1005, 296, 0.7
	e1 := makeEpoch(1)
	// The grid corrects every satellite, so the epoch has no other coefficients.
	e1.Base.Base.KlobucharAlpha, e1.Base.Base.KlobucharBeta = [4]float64{}, [4]float64{}
	e1.SBASIono = grid
	e2Default := makeEpoch(2)
	validation, err := SolutionValidationOptionsInit()
	if err != nil {
		t.Fatal(err)
	}
	validation.HasMaxGDOP, validation.MaxGDOP = true, 0.5
	e2 := e2Default
	e2.Base.Policy = SPPSolvePolicy{UseValidationOptions: true, Validation: validation}

	solution := func(label string, batch *SPPBatch, index int) SPPSolution {
		t.Helper()
		ok, err := batch.EpochOK(index)
		if err != nil || !ok {
			text, _ := batch.Error(index)
			t.Fatalf("%s: epoch %d ok=%v err=%v (%s)", label, index, ok, err, text)
		}
		handle := orbitalResource[*SPPSolutionHandle](t)(batch.Solution(index))
		return orbitalResult[SPPSolution](t)(handle.Solution())
	}
	checkSol := func(label string, sol SPPSolution, key string) {
		t.Helper()
		want := jsonAt(t, fx, key)
		requireBitVec3(t, label+".pos", sol.PositionM, jsonAt(t, want, "position"))
		requireBit(t, label+".clk", sol.ReceiverClockS, jsonAt(t, want, "clock"))
		requireBitSlice(t, label+".res", sol.ResidualsM, jsonAt(t, want, "residuals"))
	}
	differs := func(label string, a, b SPPSolution) {
		t.Helper()
		if a.PositionM == b.PositionM {
			t.Fatalf("%s: the field did not change the position", label)
		}
	}

	batch := orbitalResource[*SPPBatch](t)(SolveSPPBatchV3Serial(sp3, []SPPInputsV3{e0, e1, e2}))
	if n, err := batch.Count(); err != nil || n != 3 {
		t.Fatalf("Count = %d, %v", n, err)
	}
	s0 := solution("batch", batch, 0)
	s1 := solution("batch", batch, 1)
	checkSol("e0", s0, "e0")
	checkSol("e1", s1, "e1")
	if s0.Geodetic == nil || s1.Geodetic == nil {
		t.Fatalf("geodetic output: epoch 0 %v, epoch 1 %v; want both", s0.Geodetic, s1.Geodetic)
	}
	requireBitVec3(t, "e0.geodetic", [3]float64{s0.Geodetic.LatitudeRad, s0.Geodetic.LongitudeRad, s0.Geodetic.HeightM}, jsonAt(t, fx, "e0_geodetic"))
	if ok, err := batch.EpochOK(2); err != nil || ok {
		t.Fatalf("epoch 2 with max GDOP 0.5: ok=%v err=%v", ok, err)
	}
	engineErr, err := batch.EngineError(2)
	if err != nil || engineErr == nil {
		t.Fatalf("EngineError(2) = %+v, %v", engineErr, err)
	}
	// The engine reports Validation(DegenerateGeometryGdop(g)); its Debug
	// text prints g in the shortest form that parses back to the same bits.
	debug := jsonAt(t, fx, "e2_strict_error").(string)
	const prefix = "Validation(DegenerateGeometryGdop("
	if !strings.HasPrefix(debug, prefix) {
		t.Fatalf("engine error %q", debug)
	}
	wantGDOP, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimPrefix(debug, prefix), "))"), 64)
	if err != nil {
		t.Fatal(err)
	}
	if got := engineGDOPRefusal(t, engineErr); math.Float64bits(got) != math.Float64bits(wantGDOP) {
		t.Fatalf("refused GDOP = %v, want %v", got, wantGDOP)
	}

	// One field changed in one epoch per row.
	noNeQuick := e0
	noNeQuick.GalileoNeQuickEnabled, noNeQuick.GalileoNeQuick = false, GalileoNeQuickCoeffs{}
	qzssGPS := e0
	qzssGPS.Base.Models.QZSSClock = QZSSClockGPS
	rtklibTropo := e0
	rtklibTropo.Base.Models.TroposphereModel = TroposphereRTKLIB // reads no weather
	rtklibTropo.Base.Base.PressureHPA, rtklibTropo.Base.Base.TemperatureK, rtklibTropo.Base.Base.RelativeHumidity = 0, 0, 0
	noSBAS := makeEpoch(1)
	noSBAS.GalileoNeQuick = nequick
	contrast := orbitalResource[*SPPBatch](t)(SolveSPPBatchV3Serial(sp3, []SPPInputsV3{noNeQuick, qzssGPS, rtklibTropo, noSBAS, e2Default}))
	for i, tc := range []struct {
		key  string
		base SPPSolution
	}{
		{"e0_no_nequick", s0},
		{"e0_qzss_gps", s0},
		{"e0_rtklib_tropo", s0},
		{"e1_no_sbas", s1},
		{"e2", SPPSolution{}},
	} {
		sol := solution(tc.key, contrast, i)
		checkSol(tc.key, sol, tc.key)
		differs(tc.key, sol, tc.base)
	}

	// The existing serial V3 batch keeps its result for an epoch that uses
	// the default policy and the batch's geodetic flag.
	existing := orbitalResource[*SPPBatch](t)(SolveSPPBatchSerialV3(sp3, []SPPInputsV3{e0}, true, defaults.Base.Policy))
	checkSol("SolveSPPBatchSerialV3", solution("existing", existing, 0), "e0")

	// Invalid rows fail the whole call before any epoch is solved. A model
	// selector outside its enumeration is refused before the native call; a
	// coarse-search seed count that cannot be allocated is refused by the
	// native solver, naming the epoch.
	badModel := e1
	badModel.Base.Models.QZSSClock = QZSSClock(99)
	_, err = SolveSPPBatchV3Serial(sp3, []SPPInputsV3{e0, badModel})
	requireStatusCode(t, "invalid QZSS clock", err, StatusInvalidArgument)
	badSeeds := e1
	badSeeds.Base.Policy.CoarseSearchEnabled = true
	badSeeds.Base.Policy.CoarseSearchSeeds = math.MaxInt64
	_, err = SolveSPPBatchV3Serial(sp3, []SPPInputsV3{e0, badSeeds})
	st := requireStatusCode(t, "coarse-search seed count", err, StatusInvalidArgument)
	if !strings.Contains(st.Detail, "sidereon_solve_spp_batch_v3_serial epoch 1") || !strings.Contains(st.Detail, "coarse_search_seeds") {
		t.Fatalf("coarse-search seed count detail = %q", st.Detail)
	}
	conflict := e0
	conflict.PseudorangeCode = PseudorangeCodeIonosphereFree
	conflict.Base.Base.PseudorangeCode = PseudorangeCode(7)
	_, err = SolveSPPBatchV3Serial(sp3, []SPPInputsV3{conflict})
	requireStatusCode(t, "conflicting pseudorange codes", err, StatusInvalidArgument)
	// A non-finite NeQuick-G coefficient is refused by the engine for its
	// epoch alone.
	nanNeQuick := e0
	nanNeQuick.GalileoNeQuick.AI0 = math.NaN()
	partial := orbitalResource[*SPPBatch](t)(SolveSPPBatchV3Serial(sp3, []SPPInputsV3{nanNeQuick, e1}))
	if ok, err := partial.EpochOK(0); err != nil || ok {
		t.Fatalf("NaN NeQuick-G epoch: ok=%v err=%v", ok, err)
	}
	if text, err := partial.Error(0); err != nil || !strings.Contains(text, "galileo_nequick") {
		t.Fatalf("NaN NeQuick-G error = %q, %v", text, err)
	}
	checkSol("partial e1", solution("partial", partial, 1), "e1")

	// Empty input, closed handles.
	empty := orbitalResource[*SPPBatch](t)(SolveSPPBatchV3Serial(sp3, nil))
	if n, err := empty.Count(); err != nil || n != 0 {
		t.Fatalf("empty Count = %d, %v", n, err)
	}
	closedGrid := orbitalResource[*SBASIonoGrid](t)(NewSBASIonoGrid(2, igps))
	if err := closedGrid.Close(); err != nil {
		t.Fatal(err)
	}
	withClosedGrid := e1
	withClosedGrid.SBASIono = closedGrid
	if _, err := SolveSPPBatchV3Serial(sp3, []SPPInputsV3{withClosedGrid}); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed SBAS grid: %v, want ErrClosed", err)
	}
	closedSP3 := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, "trimmed.sp3")))
	if err := closedSP3.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := SolveSPPBatchV3Serial(closedSP3, []SPPInputsV3{e0}); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed SP3: %v, want ErrClosed", err)
	}
	if _, err := SolveSPPBatchV3Serial(nil, []SPPInputsV3{e0}); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil SP3: %v, want ErrClosed", err)
	}
}

// TestRINEXSPPEpochInputsV3BitExact pins RINEXSPPInputs.EpochInputsV3
// against the engine's assembled inputs and their solve. The epoch holds
// Galileo but no QZSS observations: switching off NeQuick-G or selecting the
// RTKLIB troposphere each changes the solution, and the QZSS clock does not.
// EpochInputs, the V2 view, lacks the NeQuick-G coefficients.
func TestRINEXSPPEpochInputsV3BitExact(t *testing.T) {
	fx := jsonAt(t, loadEngineFixture(t, "request_options.json"), "rinex_epoch_inputs_v3")
	nav := selectAsRTKLIB(t, orbitalResource[*BroadcastEphemeris](t)(ParseBroadcastEphemeris(readPositioningFixture(t, "nav/ESBC00DNK_R_20201770000_01D_MN.rnx"))))
	obs := orbitalResource[*RINEXObservation](t)(ParseRINEXObservation(readPositioningFixture(t, "obs/ESBC00DNK_R_20201770000_01D_30S_MO_trim.rnx")))
	options, err := RINEXSPPOptionsV3Init()
	if err != nil {
		t.Fatal(err)
	}
	options.Base.GalileoIonosphere = GalileoNeQuickG
	options.Base.Models = SPPModelOptions{QZSSClock: QZSSClockSeparate, TroposphereModel: TroposphereSaastamoinenNiell}
	options.Base.PressureHPA, options.Base.TemperatureK, options.Base.RelativeHumidity = 1013.25, 288.15, 0.5
	inputs := orbitalResource[*RINEXSPPInputs](t)(SPPInputsFromRINEXObsV3(obs, nav, &options))
	count, err := inputs.Count()
	if err != nil || int64(count) != jsonInt(t, jsonAt(t, fx, "epoch_count")) {
		t.Fatalf("Count = %d, %v", count, err)
	}

	v3, err := inputs.EpochInputsV3(0)
	if err != nil {
		t.Fatal(err)
	}
	if !v3.GalileoNeQuickEnabled {
		t.Fatal("EpochInputsV3 lost the NeQuick-G coefficients")
	}
	requireBits(t, "galileo_nequick", []float64{v3.GalileoNeQuick.AI0, v3.GalileoNeQuick.AI1, v3.GalileoNeQuick.AI2}, jsonAt(t, fx, "galileo_nequick"))
	if v3.Base.Models != (SPPModelOptions{QZSSClock: QZSSClockSeparate, TroposphereModel: TroposphereSaastamoinenNiell}) || v3.Models != nil || v3.SBASIono != nil {
		t.Fatalf("models = %+v / %v, SBASIono = %v", v3.Base.Models, v3.Models, v3.SBASIono)
	}
	requireBit(t, "t_rx", v3.Base.Base.TRxJ2000S, jsonAt(t, fx, "t_rx"))
	wantSats := jsonAt(t, fx, "obs_sats").([]any)
	if len(v3.Base.Base.Observations) != len(wantSats) {
		t.Fatalf("%d observations, want %d", len(v3.Base.Base.Observations), len(wantSats))
	}
	prs := make([]float64, len(wantSats))
	for i, row := range v3.Base.Base.Observations {
		if row.SatelliteID != wantSats[i].(string) {
			t.Fatalf("observation %d = %s, want %v", i, row.SatelliteID, wantSats[i])
		}
		prs[i] = row.PseudorangeM
	}
	requireBits(t, "obs_prs", prs, jsonAt(t, fx, "obs_prs"))

	// The V2 view of the same epoch is the same without the NeQuick-G coefficients.
	v2, err := inputs.EpochInputs(0)
	if err != nil {
		t.Fatal(err)
	}
	if v2.Models != v3.Base.Models {
		t.Fatalf("EpochInputs models = %+v, want %+v", v2.Models, v3.Base.Models)
	}
	if len(v2.Base.Observations) != len(v3.Base.Base.Observations) || v2.Base.TRxJ2000S != v3.Base.Base.TRxJ2000S || v2.Base.KlobucharAlpha != v3.Base.Base.KlobucharAlpha {
		t.Fatal("EpochInputs and EpochInputsV3 disagree on the V2 fields")
	}

	source := EphemerisSourceFromBroadcast(nav)
	solve := func(label string, in SPPInputsV3) SPPSolution {
		t.Helper()
		handle := orbitalResource[*SPPSolutionHandle](t)(SolveSPPV3(source, in))
		return orbitalResult[SPPSolution](t)(handle.Solution())
	}
	checkSol := func(label string, sol SPPSolution, key string) {
		t.Helper()
		want := jsonAt(t, fx, key)
		requireBitVec3(t, label+".pos", sol.PositionM, jsonAt(t, want, "position"))
		requireBit(t, label+".clk", sol.ReceiverClockS, jsonAt(t, want, "clock"))
		requireBitSlice(t, label+".res", sol.ResidualsM, jsonAt(t, want, "residuals"))
	}
	full := solve("full", v3)
	checkSol("full", full, "full")
	noNeQuick := v3
	noNeQuick.GalileoNeQuickEnabled, noNeQuick.GalileoNeQuick = false, GalileoNeQuickCoeffs{}
	checkSol("the coefficients of the file", solve("the coefficients of the file", noNeQuick), "full")
	noNeQuick.GalileoNeQuickEnabled, noNeQuick.GalileoNeQuick = true, orbitalResult[GalileoNeQuickCoeffs](t)(GalileoUsesGPSKlobuchar())
	checkSol("no NeQuick-G", solve("no NeQuick-G", noNeQuick), "no_nequick")
	rtklib := v3
	rtklib.Base.Models.TroposphereModel = TroposphereRTKLIB
	rtklib.Base.Base.PressureHPA, rtklib.Base.Base.TemperatureK, rtklib.Base.Base.RelativeHumidity = 0, 0, 0
	checkSol("RTKLIB troposphere", solve("RTKLIB troposphere", rtklib), "rtklib_tropo")
	// Without stated weather the standard atmosphere at the receiver applies.
	usual := v3
	usual.Base.Base.PressureHPA, usual.Base.Base.TemperatureK, usual.Base.Base.RelativeHumidity = 0, 0, 0
	receiver := orbitalResult[Geodetic](t)(ECEFToGeodetic(ECEF{full.PositionM[0], full.PositionM[1], full.PositionM[2]}))
	kelvin := 288.15 - 0.0065*receiver.HeightM
	atHeight := v3
	atHeight.Base.Base.TemperatureK, atHeight.Base.Base.RelativeHumidity = kelvin, 0.5
	atHeight.Base.Base.PressureHPA = 1013.25 * math.Pow(kelvin/288.15, 5.2559)
	unstated, stated := solve("no weather", usual), solve("weather at the receiver", atHeight)
	for axis := range unstated.PositionM {
		if math.Abs(unstated.PositionM[axis]-stated.PositionM[axis]) > 1e-3 {
			t.Errorf("no weather gives %v, the standard atmosphere %v", unstated.PositionM, stated.PositionM)
			break
		}
	}
	if math.Abs(unstated.PositionM[2]-full.PositionM[2]) < 0.01 {
		t.Error("sea-level weather is read as no weather")
	}
	qzssGPS := v3
	qzssGPS.Base.Models.QZSSClock = QZSSClockGPS
	checkSol("QZSS on the GPS clock", solve("QZSS on the GPS clock", qzssGPS), "full")
	viewV2 := solve("V2 view", SPPInputsV3{Base: v2})
	// V2 has no Galileo set; the solve takes that of the file.
	checkSol("V2 view", viewV2, "full")
	rtklib = v3
	rtklib.GalileoNeQuickEnabled, rtklib.GalileoNeQuick = false, GalileoNeQuickCoeffs{}
	rtklib.Base.Models.TroposphereModel = TroposphereRTKLIB
	rtklib.Base.Base.PressureHPA, rtklib.Base.Base.TemperatureK, rtklib.Base.Base.RelativeHumidity = 0, 0, 0
	checkSol("RTKLIB models", solve("RTKLIB models", rtklib), "v2_view")
	if _, err := inputs.EpochInputsV3(count - 1); err != nil {
		t.Fatalf("last epoch: %v", err)
	}
	_, err = inputs.EpochInputsV3(count)
	requireStatusCode(t, "index past the end", err, StatusInvalidArgument)
	if _, err := inputs.EpochInputsV3(-1); err == nil {
		t.Fatal("a negative index was accepted")
	}
	if err := inputs.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := inputs.EpochInputsV3(0); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed inputs: %v, want ErrClosed", err)
	}
	var nilInputs *RINEXSPPInputs
	if _, err := nilInputs.EpochInputsV3(0); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil inputs: %v, want ErrClosed", err)
	}
}
