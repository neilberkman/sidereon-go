//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"encoding/json"
	"errors"
	"math"
	"sync"
	"testing"
)

func sourceFixture() ([]SourceSensor, []float64) {
	sensors := []SourceSensor{
		{Dimension: 3, PositionM: [3]float64{0, 0, 0}},
		{Dimension: 3, PositionM: [3]float64{1000, 0, 0}},
		{Dimension: 3, PositionM: [3]float64{0, 1000, 0}},
		{Dimension: 3, PositionM: [3]float64{0, 0, 1000}},
	}
	position := [3]float64{200, 300, 400}
	arrivals := make([]float64, len(sensors))
	for i, sensor := range sensors {
		dx := sensor.PositionM[0] - position[0]
		dy := sensor.PositionM[1] - position[1]
		dz := sensor.PositionM[2] - position[2]
		arrivals[i] = math.Sqrt(dx*dx+dy*dy+dz*dz) / 299792458
	}
	return sensors, arrivals
}

func TestSourceQualityFixture(t *testing.T) {
	sensors, arrivals := sourceFixture()
	guess, err := ClosedFormInitialGuess(sensors, arrivals, 299792458, SourceSolveTOA, 0)
	if err != nil {
		t.Fatal(err)
	}
	if guess.Dimension != 3 || math.Abs(guess.PositionM[0]-200) > 1e-9 || math.Abs(guess.PositionM[1]-300) > 1e-9 || math.Abs(guess.PositionM[2]-400) > 1e-9 || !guess.HasOriginTime || math.Abs(guess.ResidualRMSS) > 1e-15 {
		t.Fatalf("unexpected closed-form guess: %+v", guess)
	}
	guess2, err := ChanHOInitialGuess(sensors, arrivals, 299792458, SourceSolveTOA, 0)
	if err != nil {
		t.Fatal(err)
	}
	if guess2 != guess {
		t.Fatalf("Chan-Ho and closed-form seeds differ: %+v vs %+v", guess2, guess)
	}
	// Timing and position use different units. The full-rank design falls
	// below the 4.3 pivot threshold even with four independent observations.
	var normal [4][4]float64
	for _, sensor := range sensors {
		delta := [3]float64{200 - sensor.PositionM[0], 300 - sensor.PositionM[1], 400 - sensor.PositionM[2]}
		distance := math.Sqrt(delta[0]*delta[0] + delta[1]*delta[1] + delta[2]*delta[2])
		row := [4]float64{delta[0] / distance / 299792458, delta[1] / distance / 299792458, delta[2] / distance / 299792458, 1}
		for i := 0; i < 4; i++ {
			for j := 0; j < 4; j++ {
				normal[i][j] += row[i] * row[j]
			}
		}
	}
	// Normalize the normal matrix by its largest diagonal (four clock rows),
	// then use partial-pivot Gaussian elimination and the documented cutoff.
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			normal[i][j] /= 4
		}
	}
	deficient := false
	for column := 0; column < 4; column++ {
		pivotRow := column
		for row := column + 1; row < 4; row++ {
			if math.Abs(normal[row][column]) > math.Abs(normal[pivotRow][column]) {
				pivotRow = row
			}
		}
		pivot := math.Abs(normal[pivotRow][column])
		if pivot <= 64*(math.Nextafter(1, 2)-1) {
			deficient = true
			break
		}
		normal[column], normal[pivotRow] = normal[pivotRow], normal[column]
		for row := column + 1; row < 4; row++ {
			factor := normal[row][column] / normal[column][column]
			for next := column + 1; next < 4; next++ {
				normal[row][next] -= factor * normal[column][next]
			}
		}
	}
	if !deficient {
		t.Fatal("timing geometry no longer exercises the 4.3 pivot threshold")
	}
	fx := readReferenceFile(t, "products.json")
	position := []float64{200, 300, 400}
	dop := orbitalResult[DOP](t)(SourceDOP(sensors, position, 299792458))
	bound := orbitalResult[SourceCRLBResult](t)(SourceCRLB(sensors, position, 299792458, 1e-9))
	want := referenceField[[]referenceFloat](t, fx, "source_dop")
	checkReferenceDOP(t, "source DOP", dop, want)
	checkReferenceDOP(t, "source CRLB DOP", bound.DOP, want)
	cov := bound.Covariance
	orbitalEqual(t, true)(cov.HasOriginTimeS2, nil)
	checkReferenceFloats(t, "state", cov.State[:], referenceField[[]referenceFloat](t, fx, "source_state"))
	checkReferenceFloats(t, "position", cov.PositionM2[:], referenceField[[]referenceFloat](t, fx, "source_position"))
	checkReferenceFloats(t, "time", []float64{cov.OriginTimeS2}, referenceField[[]referenceFloat](t, fx, "source_time"))
	singular := append([]SourceSensor(nil), sensors...)
	singular[3] = singular[0]
	for _, call := range []func() error{
		func() error { _, err := SourceDOP(singular, []float64{200, 300, 400}, 299792458); return err },
		func() error { _, err := SourceCRLB(singular, []float64{200, 300, 400}, 299792458, 1e-9); return err },
	} {
		err := call()
		var engine *EngineError
		if !errors.As(err, &engine) || engine.Kind != "geometry" {
			t.Fatalf("rank deficient error = %v", err)
		}
		cause := engine.TypedFields["cause"]
		if cause.Object["kind"].String != "singular" {
			t.Fatalf("rank deficient cause = %+v", cause)
		}
	}
	opts, err := SourceLocateOptionsInit()
	if err != nil {
		t.Fatal(err)
	}
	if opts.Mode != SourceSolveTOA || opts.Loss != SourceLossLinear || opts.TimingSigmaS != 1 || opts.FScaleS != 1 {
		t.Fatalf("unexpected source defaults: %+v", opts)
	}
	sol, err := LocateSourceWith(sensors, arrivals, 299792458, &opts, true)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sol.Close() }()
	summary, err := sol.Summary()
	if err != nil {
		t.Fatal(err)
	}
	if summary.Dimension != 3 || summary.ResidualCount != 4 || summary.InfluenceCount != 4 || math.Abs(summary.PositionM[0]-200) > 1e-9 || math.Abs(summary.PositionM[1]-300) > 1e-9 || math.Abs(summary.PositionM[2]-400) > 1e-9 || !summary.HasCovariance {
		t.Fatalf("unexpected summary: %+v", summary)
	}
	residuals, err := sol.Residuals()
	if err != nil {
		t.Fatal(err)
	}
	if len(residuals) != 4 || math.Abs(residuals[0].ResidualS) > 1e-15 {
		t.Fatalf("unexpected residuals: %+v", residuals)
	}
	residuals[0].ResidualS = 123
	again, err := sol.Residuals()
	if err != nil || math.Abs(again[0].ResidualS) > 1e-15 {
		t.Fatalf("residual output was not detached: %+v, %v", again, err)
	}
	influences, err := sol.Influences()
	if err != nil {
		t.Fatal(err)
	}
	if len(influences) != 4 || influences[0].SensorIndex != 0 || influences[0].LossWeight != 1 {
		t.Fatalf("unexpected influences: %+v", influences)
	}
	cov, present, err := sol.Covariance()
	if err != nil {
		t.Fatal(err)
	}
	if !present || cov.Dimension != 3 || cov.StateDimension != 4 {
		t.Fatalf("unexpected covariance: present=%v cov=%+v", present, cov)
	}
	var cn BroadcastCNAV
	cn.Present = true
	cn.URAEDIndex = 0
	cn.URANED0Index = 0
	cn.URANED1Index = 0
	cn.URANED2Index = 0
	cn.Top = GNSSWeekTow{Week: 2000, TOWSeconds: 0}
	ura, uraPresent, err := CNAVURANEDM(cn, 2000, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !uraPresent || ura != 2 {
		t.Fatalf("unexpected NED URA: %v present=%v", ura, uraPresent)
	}
	for system, accepted := range map[TimeScale]bool{GPST: true, QZSST: true, GST: false, BDT: false, GLONASST: false, TAI: false} {
		cn.Top.System = system
		value, _, err := CNAVUraNedM(cn, 2000, 0)
		if accepted {
			orbitalEqual(t, ura)(value, err)
			continue
		}
		requireInvalidArgumentNaming(t, "scale of the CNAV epoch", err, "BroadcastCNAV.Top.System")
	}
	nominal, nominalPresent, err := CNAVURANominalM(0)
	if err != nil {
		t.Fatal(err)
	}
	if !nominalPresent || nominal != 2 {
		t.Fatalf("unexpected nominal URA: %v present=%v", nominal, nominalPresent)
	}
	po, err := PseudorangeVarianceOptionsInit()
	if err != nil {
		t.Fatal(err)
	}
	variance, err := PseudorangeVariance(90, po)
	if err != nil {
		t.Fatal(err)
	}
	if po.AM != 0.3 || po.BM != 0.3 || po.Model != PseudorangeVarianceElevation || math.Abs(variance-0.18) > 1e-15 {
		t.Fatalf("unexpected pseudorange fixture: options=%+v variance=%v", po, variance)
	}
	vo, err := SolutionValidationOptionsInit()
	if err != nil {
		t.Fatal(err)
	}
	if vo.HasMaxPDOP || vo.MinPlausibleRadiusM != 6.344752e6 || vo.MaxPlausibleRadiusM != 8.378137e6 || vo.MaxConvergedResidualRMSM != 10000 {
		t.Fatalf("unexpected validation defaults: %+v", vo)
	}
}

func TestSourceQualityBoundariesAndCloseRace(t *testing.T) {
	sensors, arrivals := sourceFixture()
	if _, err := ClosedFormInitialGuess(sensors[:3], arrivals[:3], 299792458, SourceSolveTOA, 0); err == nil {
		t.Fatal("expected insufficient-geometry error")
	}
	bad := append([]SourceSensor(nil), sensors...)
	bad[0].Dimension = 4
	if _, err := SourceDOP(bad, []float64{0, 0, 0}, 299792458); err == nil {
		t.Fatal("expected invalid sensor dimension error")
	}
	if _, err := SourceDOP(sensors, []float64{0}, 299792458); err == nil {
		t.Fatal("expected invalid source dimension error")
	}
	if _, err := PseudorangeVariance(90, PseudorangeVarianceOptions{Model: PseudorangeVarianceModel(99)}); err == nil {
		t.Fatal("expected invalid pseudorange model error")
	}
	invalid := SourceLocateOptions{Mode: SourceSolveMode(99), Loss: SourceLossLinear}
	if _, err := LocateSourceWith(sensors, arrivals, 299792458, &invalid, false); err == nil {
		t.Fatal("expected invalid source mode error")
	}
	solution, err := LocateSource(sensors, arrivals, 299792458, nil)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 25; j++ {
				_, _ = solution.Summary()
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 10; i++ {
			_ = solution.Close()
		}
	}()
	wg.Wait()
	if _, err := solution.Summary(); !errors.Is(err, ErrClosed) {
		t.Fatalf("summary after close: %v", err)
	}
}

func TestReceiverValidationUsesCFixture(t *testing.T) {
	sp3, err := LoadSP3(readPositioningFixture(t, "trimmed.sp3"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sp3.Close() })
	options, err := SolutionValidationOptionsInit()
	if err != nil {
		t.Fatal(err)
	}
	config := usedSPPConfig()
	config.Validation = &options
	solution, err := SolveSPP(sp3, config)
	if err != nil {
		t.Fatal(err)
	}
	if solution.PositionM == [3]float64{} || solution.UsedSatelliteCount == 0 {
		t.Fatalf("unexpected validated fixture solution: %+v", solution)
	}
	options.MinPlausibleRadiusM = 1e9
	config.Validation = &options
	if _, err := SolveSPP(sp3, config); err == nil {
		t.Fatal("receiver validation unexpectedly accepted impossible radius")
	}
}

func TestBroadcastReasonDetailDecodesBothTypedVariantsLosslessly(t *testing.T) {
	selectionPayload := []byte(`{"family":"BroadcastReason","kind":"precise_unavailable","message":"selection refused","selection_error":{"family":"SelectionError","kind":"invalid_range","message":"bad range","start_epoch_j2000_s":{"decimal":"1","bits_hex":"3ff0000000000000"},"end_epoch_j2000_s":{"decimal":"2","bits_hex":"4000000000000000"}}}`)
	selection, err := decodeBroadcastReasonDetail(selectionPayload)
	if err != nil {
		t.Fatal(err)
	}
	if selection.SelectionError == nil || selection.SelectionError.Kind != "invalid_range" || selection.SelectionError.StartEpochJ2000S == nil || selection.SelectionError.EndEpochJ2000S == nil {
		t.Fatalf("typed selection detail = %+v", selection)
	}
	startBits, err := selection.SelectionError.StartEpochJ2000S.Bits()
	if err != nil || startBits != 0x3ff0000000000000 || string(selection.SelectionError.Raw) == "" || string(selection.Raw) != string(selectionPayload) {
		t.Fatalf("selection exact/raw payload = %+v bits=%x err=%v", selection.SelectionError, startBits, err)
	}

	degradedPayload := []byte(`{"family":"BroadcastReason","kind":"precise_degraded_unusable","message":"stale source","staleness":{"kind":"nearest_prior","requested_epoch_j2000_s":{"decimal":"42","bits_hex":"4045000000000000"},"source_epoch_j2000_s":{"decimal":"41","bits_hex":"4044800000000000"},"staleness_s":{"decimal":"1","bits_hex":"3ff0000000000000"},"staleness_days":{"decimal":"0.5","bits_hex":"3fe0000000000000"}},"error":{"kind":"too_few_satellites","fields":{"used":2,"required":4}}}`)
	degraded, err := decodeBroadcastReasonDetail(degradedPayload)
	if err != nil {
		t.Fatal(err)
	}
	if degraded.Staleness == nil || degraded.Staleness.Kind != "nearest_prior" || degraded.Error == nil || degraded.Error.Kind != "too_few_satellites" || degraded.Error.Fields.Used == nil || *degraded.Error.Fields.Used != 2 || degraded.Error.Fields.Required == nil || *degraded.Error.Fields.Required != 4 {
		t.Fatalf("typed degraded detail = %+v", degraded)
	}
	if degraded.Error.Fields.TypedFields["used"].Number.String() != "2" || string(degraded.Error.Fields.Raw) == "" {
		t.Fatalf("SPP error fields raw/typed retention = %+v", degraded.Error.Fields)
	}
	requested, err := degraded.Staleness.RequestedEpochJ2000S.Float64()
	if err != nil || requested != 42 || string(degraded.Error.Raw) == "" || !json.Valid(degraded.Raw) {
		t.Fatalf("degraded exact/raw payload requested=%v err=%v detail=%+v", requested, err, degraded)
	}

	nestedPayload := []byte(`{"family":"BroadcastReason","kind":"precise_unavailable","message":"epoch rejected","selection_error":{"family":"SelectionError","kind":"ionex_epoch","message":"bad epoch","cause":{"kind":"ionex_epoch","fields":{"cause":{"kind":"year_out_of_field","fields":{"utc_j2000_s":1e1000,"future":"retained"}}}}}}`)
	nested, err := decodeBroadcastReasonDetail(nestedPayload)
	if err != nil {
		t.Fatal(err)
	}
	cause := nested.SelectionError.Cause
	if cause == nil || cause.Kind != "ionex_epoch" || string(cause.Raw) == "" || string(cause.Fields.Raw) == "" || cause.Fields.TypedFields["cause"].Kind != EngineJSONObject {
		t.Fatalf("typed selection cause retention = %+v", nested)
	}
	inner := cause.Fields.Cause
	if inner == nil || inner.Kind != "year_out_of_field" || inner.Fields.TypedFields["utc_j2000_s"].Number.String() != "1e1000" || inner.Fields.TypedFields["future"].String != "retained" || string(inner.Raw) == "" {
		t.Fatalf("nested core cause fields = %+v", cause)
	}
}
