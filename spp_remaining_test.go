//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func TestExtensiblePositioningOptions(t *testing.T) {
	requireKeyedLiterals(t, RINEXSPPOptionsV2{GalileoIonosphere: GalileoNeQuickG})
}

func requireKeyedLiterals(t *testing.T, options any) {
	t.Helper()
	typ := reflect.TypeOf(options)
	if field, exists := typ.FieldByName("_"); !exists || field.IsExported() {
		t.Errorf("%s permits positional literals", typ)
	}
}

func v2Fixture() SPPInputsV2 {
	base := usedSPPConfig()
	return SPPInputsV2{Base: base, Policy: SPPSolvePolicy{UseValidationOptions: false}}
}

func TestSPPV2BatchPreservesPerRowModelOptions(t *testing.T) {
	sp3, err := LoadSP3(readPositioningFixture(t, "trimmed.sp3"))
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, sp3)
	inputs := []SPPInputsV2{v2Fixture(), v2Fixture()}
	inputs[1].Models.TroposphereModel, inputs[1].Base.Troposphere = TroposphereSaastamoinenNiell, true
	validation, err := SolutionValidationOptionsInit()
	if err != nil {
		t.Fatal(err)
	}
	inputs[1].Policy = SPPSolvePolicy{UseValidationOptions: true, Validation: validation, CoarseSearchSeeds: 8}
	batch, err := SolveSPPBatchV2Serial(sp3, inputs)
	if err != nil {
		t.Fatalf("V2 batch: %v", err)
	}
	closeAfterTest(t, batch)
	count, err := batch.Count()
	if err != nil || count != 2 {
		t.Fatalf("batch count=%d err=%v", count, err)
	}
	for i, input := range inputs {
		want, err := SolveSPPV2(sp3, input)
		if err != nil {
			t.Fatalf("individual row %d: %v", i, err)
		}
		got, err := batch.Solution(i)
		if err != nil {
			_ = want.Close()
			t.Fatalf("batch row %d: %v", i, err)
		}
		wantValue, wantErr := want.Solution()
		gotValue, gotErr := got.Solution()
		_ = want.Close()
		_ = got.Close()
		if wantErr != nil || gotErr != nil {
			t.Fatalf("row %d solutions: want=%v got=%v", i, wantErr, gotErr)
		}
		if wantValue.PositionM != gotValue.PositionM || wantValue.ReceiverClockS != gotValue.ReceiverClockS {
			t.Fatalf("row %d batch result differs from matching individual V2 call: batch=%+v individual=%+v", i, gotValue, wantValue)
		}
	}
}

func TestSPPV2AndBatchFixture(t *testing.T) {
	sp3, err := LoadSP3(readPositioningFixture(t, "trimmed.sp3"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sp3.Close() })

	solution, err := SolveSPPV2(sp3, v2Fixture())
	if err != nil {
		t.Fatal(err)
	}
	if solution == nil {
		t.Fatal("SolveSPPV2 returned nil solution")
	}
	t.Cleanup(func() { _ = solution.Close() })
	detached, err := solution.Solution()
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := SolveSPP(sp3, usedSPPConfig())
	if err != nil {
		t.Fatal(err)
	}
	if detached.PositionM != legacy.PositionM || detached.UsedSatelliteIDs[0] != legacy.UsedSatelliteIDs[0] {
		t.Fatalf("V2 solution differs from legacy fixture: %+v / %+v", detached, legacy)
	}
	if _, err := solution.PositionCovarianceECEFM2(); err != nil {
		t.Fatal(err)
	}
	if _, err := solution.PositionCovarianceENUM2(); err != nil {
		t.Fatal(err)
	}
	drift, present, err := solution.ReceiverClockDriftSS()
	if err != nil {
		t.Fatal(err)
	}
	if present || drift != 0 {
		t.Fatalf("V2 clock drift = %.17g present=%v", drift, present)
	}
	if _, err := solution.RejectedSatellites(); err != nil {
		t.Fatal(err)
	}
	if _, err := solution.SystemClocks(); err != nil {
		t.Fatal(err)
	}
	if _, err := solution.SystemTDOPs(); err != nil {
		t.Fatal(err)
	}
	covECEF, _ := solution.PositionCovarianceECEFM2()
	covENU, _ := solution.PositionCovarianceENUM2()
	rejected, _ := solution.RejectedSatellites()
	clocks, _ := solution.SystemClocks()
	tdops, _ := solution.SystemTDOPs()
	assertSPPIndependentPreciseReference(t, detached.PositionM, detached.ReceiverClockS, detached.ResidualsM)
	// Independently invert the weighted design normal matrix from the pinned
	// RTKLIB transmit states and the documented core variance terms.
	wantECEF := [9]float64{84.03257604763711, -10.2864010948703, 44.412336686725666, -10.286401094870294, 18.6772054268789, 1.371551524068428, 44.41233668672565, 1.3715515240684253, 73.82770776139542}
	for i, want := range wantECEF {
		if math.Abs(covECEF[i]-want) > 1e-3 {
			t.Fatalf("V2 ECEF covariance[%d] = %.17g, independent reference %.17g", i, covECEF[i], want)
		}
	}
	wantENU := [9]float64{22.13633990625892, 9.782899692327842, -15.512058399959887, 9.782899692327844, 32.95212642239692, -3.372867135641211, -15.512058399959889, -3.3728671356411897, 121.44902290725558}
	for i, want := range wantENU {
		if math.Abs(covENU[i]-want) > 1e-3 {
			t.Fatalf("V2 ENU covariance[%d] = %.17g, independent reference %.17g", i, covENU[i], want)
		}
	}
	if len(rejected) != 0 || len(clocks) != 1 || clocks[0].System != 0 || math.Abs(clocks[0].ReceiverClockS-detached.ReceiverClockS) > 1e-15 || len(tdops) != 1 || tdops[0].System != 0 || detached.DOP == nil || math.Abs(tdops[0].TDOP-detached.DOP.TDOP) > 1e-12 {
		t.Fatalf("unexpected V2 per-system outputs: rejected=%#v clocks=%#v tdops=%#v", rejected, clocks, tdops)
	}

	serial, err := SolveSPPBatchSerial(sp3, []SPPInputsV2{v2Fixture()}, false, SPPSolvePolicy{})
	if err != nil {
		t.Fatal(err)
	}
	parallel, err := SolveSPPBatchParallel(sp3, []SPPInputsV2{v2Fixture()}, false, SPPSolvePolicy{})
	if err != nil {
		t.Fatal(err)
	}
	wantIDs := []string{"G08", "G10", "G16", "G18", "G20", "G21", "G26", "G27"}
	for name, batch := range map[string]*SPPBatch{"serial": serial, "parallel": parallel} {
		if batch == nil {
			t.Fatalf("%s batch is nil", name)
		}
		count, err := batch.Count()
		if err != nil || count != 1 {
			t.Fatalf("%s count = %d, %v", name, count, err)
		}
		ok, err := batch.EpochOK(0)
		if err != nil || !ok {
			t.Fatalf("%s epoch ok = %v, %v", name, ok, err)
		}
		message, err := batch.Error(0)
		if err != nil || message != "" {
			t.Fatalf("%s epoch error = %q, %v", name, message, err)
		}
		item, err := batch.Solution(0)
		if err != nil {
			t.Fatalf("%s solution: %v", name, err)
		}
		batchDetached, err := item.Solution()
		if err != nil {
			t.Fatalf("%s detached solution: %v", name, err)
		}
		if batchDetached.PositionM != detached.PositionM || !reflect.DeepEqual(batchDetached.UsedSatelliteIDs, wantIDs) {
			t.Fatalf("%s batch differs from V2 solution: %+v", name, batchDetached)
		}
		assertSPPIndependentPreciseReference(t, batchDetached.PositionM, batchDetached.ReceiverClockS, batchDetached.ResidualsM)
		_ = item.Close()
		_ = batch.Close()
	}
	combined, err := SolveSPPWithDopplerVelocity(sp3, v2Fixture(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if combined.HasVelocity {
		t.Fatalf("empty Doppler result has velocity = %v", combined.HasVelocity)
	}
	if combined.VelocityErrorKind != SPPDopplerVelocityNoError || combined.Velocity != nil {
		t.Fatalf("empty Doppler result = %#v", combined)
	}
	zeroRows := make([]SPPDopplerObservation, 0, len(detached.UsedSatelliteIDs))
	rows := make([]SPPDopplerObservation, 0, len(detached.UsedSatelliteIDs))
	for _, id := range detached.UsedSatelliteIDs {
		zeroRows = append(zeroRows, SPPDopplerObservation{SatelliteID: id, CarrierHz: 1575420000})
		rows = append(rows, SPPDopplerObservation{SatelliteID: id, DopplerHz: 1000, CarrierHz: 1575420000})
	}
	zeroSkipped, err := SolveSPPWithDopplerVelocity(sp3, v2Fixture(), zeroRows)
	if err != nil {
		t.Fatal(err)
	}
	if zeroSkipped.HasVelocity || zeroSkipped.VelocityErrorKind != SPPDopplerVelocityTooFewSatellites {
		t.Fatalf("zero-Doppler result = %#v", zeroSkipped)
	}
	tooFew, err := SolveSPPWithDopplerVelocity(sp3, v2Fixture(), rows[:1])
	if err != nil {
		t.Fatal(err)
	}
	if tooFew.HasVelocity || tooFew.VelocityErrorKind != SPPDopplerVelocityTooFewSatellites {
		t.Fatalf("one-row Doppler result = %#v", tooFew)
	}
	velocityError := tooFew.VelocityError
	if velocityError == nil || velocityError.Family != EngineErrorFamilyFacade || velocityError.Kind != "velocity" || velocityError.CaptureError != nil {
		t.Fatalf("one-row Doppler retained error = %#v", velocityError)
	}
	var velocityPayload map[string]any
	if err := json.Unmarshal(velocityError.Payload, &velocityPayload); err != nil {
		t.Fatalf("one-row Doppler payload is invalid JSON: %v", err)
	}
	outerError, _ := velocityPayload["error"].(map[string]any)
	outerFields, _ := outerError["fields"].(map[string]any)
	cause, _ := outerFields["cause"].(map[string]any)
	if cause["kind"] != "too_few_satellites" || len(velocityError.Payload) == 0 {
		t.Fatalf("one-row Doppler nested cause not retained: payload=%s", velocityError.Payload)
	}
	resdop := &DopplerVelocityOptions{EarthRotation: DopplerEarthRotationRTKLIBResdop} // of the reference values
	withVelocity, err := SolveSPPWithDopplerVelocityV2(sp3, v2Fixture(), rows, resdop)
	if err != nil {
		t.Fatal(err)
	}
	if !withVelocity.HasVelocity {
		t.Fatalf("fixture Doppler has velocity = %v", withVelocity.HasVelocity)
	}
	if withVelocity.VelocityErrorKind != SPPDopplerVelocityNoError {
		t.Fatalf("fixture Doppler error kind = %d", withVelocity.VelocityErrorKind)
	}
	if withVelocity.Receiver.PositionM == [3]float64{} {
		t.Fatalf("fixture Doppler receiver is empty: %#v", withVelocity.Receiver)
	}
	if withVelocity.Velocity == nil || withVelocity.Velocity.UsedSatelliteCount == 0 {
		t.Fatalf("fixture Doppler velocity is empty: %#v", withVelocity.Velocity)
	}
	if withVelocity.Receiver.PositionM != detached.PositionM || math.Abs(withVelocity.Receiver.ReceiverClockS-detached.ReceiverClockS) > 1e-15 || !reflect.DeepEqual(withVelocity.Receiver.UsedSatelliteIDs, wantIDs) {
		t.Fatalf("precise Doppler receiver = %#v", withVelocity.Receiver)
	}
	velocity := withVelocity.Velocity
	dopplerRef := referenceField[referenceFields](t, readReferenceFields(t, "api_45"), "spp_doppler_sp3")
	checkReferenceVector(t, dopplerRef, "velocity_m_s", velocity.VelocityMPerS)
	checkReferenceFloats(t, "clock_drift_s_s", []float64{velocity.ClockDriftSPerS}, []referenceFloat{referenceField[referenceFloat](t, dopplerRef, "clock_drift_s_s")})
	checkReferenceFloats(t, "speed_m_s", []float64{velocity.SpeedMPerS}, []referenceFloat{referenceField[referenceFloat](t, dopplerRef, "speed_m_s")})
	if velocity.UsedSatelliteCount != 8 || !reflect.DeepEqual(velocity.UsedSatelliteIDs, wantIDs) || len(velocity.ResidualsMPerS) != 8 {
		t.Fatalf("precise Doppler velocity metadata = %#v", velocity)
	}
	checkReferenceFloats(t, "state_covariance", velocity.StateCovariance[:], referenceField[[]referenceFloat](t, dopplerRef, "state_covariance"))
	checkReferenceFloats(t, "residuals_m_s", velocity.ResidualsMPerS, referenceField[[]referenceFloat](t, dopplerRef, "residuals_m_s"))
}

func TestSPPDopplerErrorPayloadRemainsOwned(t *testing.T) {
	sp3, err := LoadSP3(readPositioningFixture(t, "trimmed.sp3"))
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, sp3)

	position, err := SolveSPPV2(sp3, v2Fixture())
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, position)
	detached, err := position.Solution()
	if err != nil || len(detached.UsedSatelliteIDs) < 4 {
		t.Fatalf("position solution satellites = %v, %v", detached.UsedSatelliteIDs, err)
	}
	result, err := SolveSPPWithDopplerVelocity(sp3, v2Fixture(), []SPPDopplerObservation{{SatelliteID: detached.UsedSatelliteIDs[0], DopplerHz: 1000, CarrierHz: 1575420000}})
	if err != nil {
		t.Fatal(err)
	}
	if result.HasVelocity || result.VelocityErrorKind != SPPDopplerVelocityTooFewSatellites {
		t.Fatalf("one-row Doppler status = kind %d, has_velocity %v", result.VelocityErrorKind, result.HasVelocity)
	}
	engineError := result.VelocityError
	if engineError == nil || engineError.Family != EngineErrorFamilyFacade || engineError.Kind != "velocity" || engineError.CaptureError != nil {
		t.Fatalf("Doppler engine error = %#v", engineError)
	}
	payload := append([]byte(nil), engineError.Payload...)
	var decoded map[string]any
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("Doppler payload JSON: %v", err)
	}
	if decoded["schema_version"] != float64(1) {
		t.Fatalf("Doppler payload schema = %v, want 1", decoded["schema_version"])
	}
	outerError, _ := decoded["error"].(map[string]any)
	outerFields, _ := outerError["fields"].(map[string]any)
	cause, _ := outerFields["cause"].(map[string]any)
	causeFields, _ := cause["fields"].(map[string]any)
	if cause["kind"] != "too_few_satellites" || causeFields["used"] != float64(1) || causeFields["required"] != float64(4) {
		t.Fatalf("Doppler nested refusal = %v, want too_few_satellites {used:1, required:4}", cause)
	}
	if _, err := DayOfYear(2024, 2, 29, 12, 0, 0); err != nil {
		t.Fatalf("successful native call after Doppler error: %v", err)
	}
	if err := sp3.Close(); err != nil {
		t.Fatalf("close source after capture: %v", err)
	}
	if !bytes.Equal(engineError.Payload, payload) {
		t.Fatal("owned Doppler error payload changed after later native call and source close")
	}
}

func TestSPPRINEXAssemblyFixture(t *testing.T) {
	nav := readPositioningFixture(t, "nav/ESBC00DNK_R_20201770000_01D_MN.rnx")
	obsData := readPositioningFixture(t, "obs/ESBC00DNK_R_20201770000_01D_30S_MO_trim.rnx")
	broadcast, err := ParseBroadcastEphemeris(nav)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = broadcast.Close() }()
	obs, err := ParseRINEXObservation(obsData)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = obs.Close() }()
	inputs, err := SPPInputsFromRINEXObs(obs, broadcast, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = inputs.Close() }()
	count, err := inputs.Count()
	if err != nil || count != 2 {
		t.Fatalf("RINEX SPP input count = %d, want 2 (%v)", count, err)
	}
	inputEpoch, err := inputs.Epoch(0)
	if err != nil {
		t.Fatal(err)
	}
	if inputEpoch.Index != 0 || inputEpoch.ObservationCount != 39 || inputEpoch.Epoch != (CivilDateTime{Year: 2020, Month: 6, Day: 25}) {
		t.Fatalf("RINEX input epoch = %+v", inputEpoch)
	}
	inputValues, err := inputs.EpochInputs(0)
	if err != nil {
		t.Fatal(err)
	}
	if len(inputValues.Base.Observations) != 39 || inputValues.Base.TRxJ2000S == 0 || inputValues.Base.Observations[0].SatelliteID != "G02" || inputValues.Base.Observations[38].SatelliteID != "C37" {
		t.Fatalf("RINEX input values = %+v", inputValues)
	}
	if inputValues.Base.TRxJ2000S != 646315200 || inputValues.Base.TRxSecondOfDayS != 0 || inputValues.Base.DayOfYear != 177 || inputValues.Base.InitialGuess != [4]float64{3582105.291, 532589.7313, 5232754.8054, 0} || !inputValues.Base.Ionosphere || !inputValues.Base.Troposphere || !inputValues.Base.WithGeodetic || inputValues.Base.PressureHPA != 0 || inputValues.Base.TemperatureK != 0 || inputValues.Base.RelativeHumidity != 0 || math.Float64bits(inputValues.Base.Observations[0].PseudorangeM) != 0x4178a663dbeb851f {
		t.Fatalf("RINEX frozen input values = %+v", inputValues.Base)
	}
	inputEpoch1, err := inputs.Epoch(1)
	if err != nil {
		t.Fatal(err)
	}
	if inputEpoch1 != (RINEXSPPEpoch{Index: 1, ObservationCount: 39, Epoch: CivilDateTime{Year: 2020, Month: 6, Day: 25, Second: 30}}) {
		t.Fatalf("RINEX input epoch1 = %+v", inputEpoch1)
	}
	results, err := SolveSPPFromRINEXObs(broadcast, obs, nil, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = results.Close() }()
	resultCount, err := results.Count()
	if err != nil || resultCount != count {
		t.Fatalf("RINEX SPP result count = %d, want %d (%v)", resultCount, count, err)
	}
	resultEpoch, err := results.Epoch(0)
	if err != nil {
		t.Fatal(err)
	}
	if resultEpoch != inputEpoch {
		t.Fatalf("RINEX result epoch = %+v, want %+v", resultEpoch, inputEpoch)
	}
	resultEpoch1, err := results.Epoch(1)
	if err != nil {
		t.Fatal(err)
	}
	if resultEpoch1 != (RINEXSPPEpoch{Index: 1, ObservationCount: 39, Epoch: CivilDateTime{Year: 2020, Month: 6, Day: 25, Second: 30}}) {
		t.Fatalf("RINEX result epoch1 = %+v", resultEpoch1)
	}
	firstSolved := -1
	for i := 0; i < resultCount; i++ {
		ok, err := results.SolutionOK(i)
		if err != nil {
			t.Fatal(err)
		}
		if ok {
			firstSolved = i
			break
		}
	}
	if firstSolved >= 0 {
		item, err := results.Solution(firstSolved)
		if err != nil {
			t.Fatal(err)
		}
		_ = item.Close()
	}
	ok, err := results.SolutionOK(0)
	if err != nil {
		t.Fatal(err)
	}
	message, err := results.SolutionError(0)
	if err != nil {
		t.Fatal(err)
	}
	if !ok || message != "" {
		t.Fatalf("RINEX frozen result = ok %v error %q", ok, message)
	}
	engineError, err := results.EngineError(0)
	if err != nil || engineError != nil {
		t.Fatalf("valid RINEX epoch EngineError = %v, %v", engineError, err)
	}
	item, err := results.Solution(0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = item.Close() }()
	itemValue, err := item.Solution()
	if err != nil {
		t.Fatal(err)
	}
	if itemValue.PositionM == [3]float64{} || len(itemValue.UsedSatelliteIDs) == 0 {
		t.Fatalf("RINEX solution = %+v", itemValue)
	}
	// Pinned RTKLIB demo5 on the same 24 selected satellites reports this
	// epoch at [3582103.8919, 532589.8092, 5232755.1223] m. The sub-metre
	// allowance covers the documented core model and solver differences.
	independentRTKLIBPosition := [3]float64{3582103.8919, 532589.8092, 5232755.1223}
	for axis, reference := range independentRTKLIBPosition {
		if delta := math.Abs(itemValue.PositionM[axis] - reference); math.IsNaN(delta) || math.IsInf(delta, 0) || delta > 1 {
			t.Fatalf("RINEX position[%d] = %.12f, pinned RTKLIB reference %.12f (delta %.6g m)", axis, itemValue.PositionM[axis], reference, delta)
		}
	}
	if math.IsNaN(itemValue.ReceiverClockS) || math.IsInf(itemValue.ReceiverClockS, 0) || math.Abs(itemValue.ReceiverClockS) >= 0.001 || !itemValue.Metadata.Converged || itemValue.Metadata.UsedCount != 24 || itemValue.Metadata.SystemCount != 3 {
		t.Fatalf("RINEX solution clock/metadata = %.17g %+v", itemValue.ReceiverClockS, itemValue.Metadata)
	}
	if !reflect.DeepEqual(itemValue.UsedSatelliteIDs, []string{"G05", "G07", "G09", "G13", "G15", "G18", "G27", "G28", "G30", "E01", "E03", "E05", "E09", "E15", "E24", "E31", "C05", "C07", "C10", "C19", "C20", "C23", "C32", "C37"}) || len(itemValue.ResidualsM) != 24 {
		t.Fatalf("RINEX solution IDs = %#v", itemValue.UsedSatelliteIDs)
	}
	for i, residual := range itemValue.ResidualsM {
		if math.IsNaN(residual) || math.IsInf(residual, 0) || math.Abs(residual) > 50 || i >= len(itemValue.PseudorangeVariancesM2) || itemValue.PseudorangeVariancesM2[i] <= 0 {
			t.Fatalf("RINEX residual/variance[%d] = %g / %#v", i, residual, itemValue.PseudorangeVariancesM2)
		}
	}
}

func TestRINEXSPPOwnedRowEngineError(t *testing.T) {
	nav := readPositioningFixture(t, "nav/ESBC00DNK_R_20201770000_01D_MN.rnx")
	obsData := readPositioningFixture(t, "obs/ESBC00DNK_R_20201770000_01D_30S_MO_trim.rnx")
	broadcast, err := ParseBroadcastEphemeris(nav)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = broadcast.Close() })
	obs, err := ParseRINEXObservation(obsData)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = obs.Close() })
	validation, err := SolutionValidationOptionsInit()
	if err != nil {
		t.Fatalf("SolutionValidationOptionsInit: %v", err)
	}
	validation.HasMaxPDOP = true
	validation.MaxPDOP = 0.01
	policy := &SPPSolvePolicy{UseValidationOptions: true, Validation: validation}
	results, err := SolveSPPFromRINEXObs(broadcast, obs, nil, false, policy)
	if err != nil {
		t.Fatalf("SolveSPPFromRINEXObs with strict validation: %v", err)
	}
	t.Cleanup(func() { _ = results.Close() })
	ok, err := results.SolutionOK(0)
	if err != nil || ok {
		t.Fatalf("strict-validation RINEX epoch success = %v, %v; want failed row", ok, err)
	}
	legacy, err := results.SolutionError(0)
	if err != nil || legacy == "" {
		t.Fatalf("strict-validation RINEX legacy error = %q, %v", legacy, err)
	}
	engineError, err := results.EngineError(0)
	if err != nil {
		t.Fatalf("strict-validation RINEX EngineError: %v", err)
	}
	if engineError == nil || engineError.Family != EngineErrorFamilySppPolicy || engineError.Kind != "validation" || engineError.Operation != "sidereon_rinex_spp_solution_error_payload" || engineError.CaptureError != nil {
		t.Fatalf("strict-validation RINEX EngineError = %+v", engineError)
	}
	cause := engineError.TypedFields["cause"]
	if cause.Kind != EngineJSONObject || cause.Object["kind"].String != "degenerate_geometry_pdop" {
		t.Fatalf("strict-validation RINEX EngineError cause = %+v", cause)
	}
}

func TestSPPFallbackFixtureCall(t *testing.T) {
	nav := readPositioningFixture(t, "nav/ESBC00DNK_R_20201770000_01D_MN.rnx")
	broadcast, err := ParseBroadcastEphemeris(nav)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = broadcast.Close() }()
	sp3, err := LoadSP3(readPositioningFixture(t, "trimmed.sp3"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sp3.Close() }()
	result, err := SolveWithFallback([]*SP3{sp3}, broadcast, usedSPPConfig(), StalenessPolicyDefault())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = result.Close() }()
	detached, err := result.Solution()
	if err != nil {
		t.Fatal(err)
	}
	assertSPPIndependentPreciseReference(t, detached.PositionM, detached.ReceiverClockS, detached.ResidualsM)
	if !reflect.DeepEqual(detached.UsedSatelliteIDs, []string{"G08", "G10", "G16", "G18", "G20", "G21", "G26", "G27"}) || len(detached.ResidualsM) != 8 {
		t.Fatalf("fallback IDs/residuals = %#v %#v", detached.UsedSatelliteIDs, detached.ResidualsM)
	}
	_, err = SolveWithFallback(nil, broadcast, SPPConfig{}, StalenessPolicyDefault())
	if err == nil {
		t.Fatal("invalid fallback solve unexpectedly succeeded")
	}
	var fallbackErr *FallbackError
	if !errors.As(err, &fallbackErr) {
		t.Fatalf("fallback error = %T %v, want *FallbackError", err, err)
	}
	if fallbackErr.Status != FallbackBroadcastSolve || fallbackErr.Detail == "" || !strings.Contains(fallbackErr.Error(), "broadcast solve") || !strings.Contains(fallbackErr.Error(), "status 6") || !strings.Contains(fallbackErr.Error(), fallbackErr.Detail) {
		t.Fatalf("fallback typed error = %#v (%v)", fallbackErr, fallbackErr)
	}
}

func TestSPPRemainingOwnershipAndBoundaries(t *testing.T) {
	var zero SPPSolutionHandle
	var batch SPPBatch
	var inputs RINEXSPPInputs
	var solutions RINEXSPPSolutions
	if err := zero.Close(); err != nil {
		t.Fatal(err)
	}
	if err := batch.Close(); err != nil {
		t.Fatal(err)
	}
	if err := inputs.Close(); err != nil {
		t.Fatal(err)
	}
	if err := solutions.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := (&SPPBatch{}).EpochOK(-1); err == nil {
		t.Fatal("negative batch index accepted")
	}
	if _, err := (&SPPSolutionHandle{}).PositionCovarianceECEFM2(); !errors.Is(err, ErrClosed) {
		t.Fatalf("zero solution covariance error = %v", err)
	}
	if _, err := RINEXSPPOptionsInit(); err != nil {
		t.Fatal(err)
	}
	if _, err := SPPInputsV2Init(); err != nil {
		t.Fatal(err)
	}
}

func TestSPPV2CloseReadRace(t *testing.T) {
	sp3, err := LoadSP3(readPositioningFixture(t, "trimmed.sp3"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = sp3.Close() }()
	solution, err := SolveSPPV2(sp3, v2Fixture())
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, _ = solution.PositionCovarianceECEFM2() }()
	}
	wg.Add(1)
	go func() { defer wg.Done(); _ = solution.Close(); _ = solution.Close() }()
	wg.Wait()
	_, err = solution.SystemClocks()
	if !errors.Is(err, ErrClosed) {
		t.Fatalf("post-close read error = %v", err)
	}
}

func TestSPPBatchOwnedRowEngineErrors(t *testing.T) {
	sp3, err := LoadSP3(readPositioningFixture(t, "trimmed.sp3"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sp3.Close() })

	goodEpoch := v2Fixture()
	badEpoch := v2Fixture()
	badEpoch.Base.Observations = badEpoch.Base.Observations[:2] // Triggers TooFewSatellites { used: 2, required: 4 }

	// Mixed successful and real failed epoch sequence in row order
	epochs := []SPPInputsV2{goodEpoch, badEpoch, goodEpoch}

	serialBatch, err := SolveSPPBatchSerial(sp3, epochs, false, SPPSolvePolicy{})
	if err != nil {
		t.Fatalf("SolveSPPBatchSerial: %v", err)
	}
	t.Cleanup(func() { _ = serialBatch.Close() })

	parallelBatch, err := SolveSPPBatchParallel(sp3, epochs, false, SPPSolvePolicy{})
	if err != nil {
		t.Fatalf("SolveSPPBatchParallel: %v", err)
	}
	t.Cleanup(func() { _ = parallelBatch.Close() })

	for mode, batch := range map[string]*SPPBatch{"serial": serialBatch, "parallel": parallelBatch} {
		count, err := batch.Count()
		if err != nil || count != 3 {
			t.Fatalf("%s: batch count = %d, %v (want 3)", mode, count, err)
		}

		// 1. Successnil detail on successful epoch (index 0)
		ok0, err := batch.EpochOK(0)
		if err != nil || !ok0 {
			t.Fatalf("%s: epoch 0 ok = %v, %v", mode, ok0, err)
		}
		engErr0, err := batch.EngineError(0)
		if err != nil || engErr0 != nil {
			t.Fatalf("%s: epoch 0 EngineError = %v, %v (want nil, nil)", mode, engErr0, err)
		}
		errText0, err := batch.Error(0)
		if err != nil || errText0 != "" {
			t.Fatalf("%s: epoch 0 Error = %q, %v (want empty, nil)", mode, errText0, err)
		}
		sol0, err := batch.Solution(0)
		if err != nil || sol0 == nil {
			t.Fatalf("%s: epoch 0 Solution = %v, %v", mode, sol0, err)
		}
		_ = sol0.Close()

		// Successnil detail on successful epoch (index 2)
		ok2, err := batch.EpochOK(2)
		if err != nil || !ok2 {
			t.Fatalf("%s: epoch 2 ok = %v, %v", mode, ok2, err)
		}
		engErr2, err := batch.EngineError(2)
		if err != nil || engErr2 != nil {
			t.Fatalf("%s: epoch 2 EngineError = %v, %v (want nil, nil)", mode, engErr2, err)
		}

		// 2. Real failed epoch (index 1)
		ok1, err := batch.EpochOK(1)
		if err != nil || ok1 {
			t.Fatalf("%s: epoch 1 ok = %v, %v (want false, nil)", mode, ok1, err)
		}
		originalText, err := batch.Error(1)
		if err != nil {
			t.Fatalf("%s: epoch 1 Error getter failed: %v", mode, err)
		}
		wantOriginalText := "SPP solve failed: only 2 usable satellites; need at least 4 (3 position + 1 clock per GNSS)"
		if originalText != wantOriginalText {
			t.Fatalf("%s: epoch 1 Error text = %q, want %q", mode, originalText, wantOriginalText)
		}
		repeatedErrorText, err := batch.Error(1)
		if err != nil || repeatedErrorText != originalText {
			t.Fatalf("%s: repeated Error getter = %q, want %q (%v)", mode, repeatedErrorText, originalText, err)
		}

		engErr1, err := batch.EngineError(1)
		if err != nil || engErr1 == nil {
			t.Fatalf("%s: epoch 1 EngineError = %v, %v", mode, engErr1, err)
		}

		// Verify failure cause actual fields
		if engErr1.Family != EngineErrorFamilySpp {
			t.Errorf("%s: family = %d (%s), want %d (EngineErrorFamilySpp)", mode, engErr1.Family, engErr1.Family.Name(), EngineErrorFamilySpp)
		}
		if engErr1.FamilyName != "spp" {
			t.Errorf("%s: family name = %q, want \"spp\"", mode, engErr1.FamilyName)
		}
		if engErr1.Schema != 1 {
			t.Errorf("%s: schema = %d, want 1", mode, engErr1.Schema)
		}
		if engErr1.Kind != "too_few_satellites" {
			t.Errorf("%s: kind = %q, want \"too_few_satellites\"", mode, engErr1.Kind)
		}
		if !strings.Contains(engErr1.Operation, "epoch 1") {
			t.Errorf("%s: operation = %q, want operation containing \"epoch 1\"", mode, engErr1.Operation)
		}
		if engErr1.CaptureError != nil {
			t.Errorf("%s: unexpected CaptureError: %v", mode, engErr1.CaptureError)
		}

		var fields struct {
			Used     int `json:"used"`
			Required int `json:"required"`
		}
		if err := engErr1.UnmarshalFields(&fields); err != nil {
			t.Fatalf("%s: UnmarshalFields failed: %v", mode, err)
		}
		if fields.Used != 2 || fields.Required != 4 {
			t.Fatalf("%s: unexpected fields: used=%d required=%d (want 2, 4)", mode, fields.Used, fields.Required)
		}

		// 3. Failed Solution(1) returns existing StatusError with owned row Engine detail attached
		sol1, solErr := batch.Solution(1)
		if solErr == nil {
			t.Fatalf("%s: expected Solution(1) to fail", mode)
		}
		if sol1 != nil {
			_ = sol1.Close()
			t.Fatalf("%s: expected nil solution on failure", mode)
		}

		// Bounded acyclic walk before errors.Is / As
		assertAcyclicGraph(t, solErr, 50)

		var statusErr *StatusError
		if !errors.As(solErr, &statusErr) {
			t.Fatalf("%s: expected *StatusError via errors.As, got %T: %v", mode, solErr, solErr)
		}
		if statusErr.Code != StatusSolve {
			t.Errorf("%s: status code = %d, want %d (StatusSolve)", mode, statusErr.Code, StatusSolve)
		}
		wantPrefix := "sidereon_spp_batch_solution: epoch 1 did not solve: "
		if !strings.HasPrefix(statusErr.Detail, wantPrefix) {
			t.Fatalf("%s: StatusError.Detail %q missing required prefix %q", mode, statusErr.Detail, wantPrefix)
		}
		if statusErr.Detail != wantPrefix+originalText {
			t.Fatalf("%s: StatusError.Detail = %q, want %q", mode, statusErr.Detail, wantPrefix+originalText)
		}

		var fromSolEngErr *EngineError
		if !errors.As(solErr, &fromSolEngErr) {
			t.Fatalf("%s: expected *EngineError via errors.As from failed Solution", mode)
		}
		if fromSolEngErr.Family != EngineErrorFamilySpp || fromSolEngErr.Kind != "too_few_satellites" {
			t.Errorf("%s: attached engine error mismatch: %+v", mode, fromSolEngErr)
		}
		if statusErr.EngineError() != fromSolEngErr {
			t.Errorf("%s: statusErr.EngineError() = %v, want %v", mode, statusErr.EngineError(), fromSolEngErr)
		}

		// Verify missing target terminates safely
		if errors.Is(solErr, ErrClosed) {
			t.Errorf("%s: unexpected errors.Is(solErr, ErrClosed)", mode)
		}
		var absent *absentTestError
		if errors.As(solErr, &absent) {
			t.Errorf("%s: unexpected errors.As for absentTestError", mode)
		}

		// 4. Repeated accessor owned raw byte mutation doesn't change stored record
		savedPayload := append([]byte(nil), engErr1.Payload...)
		savedFields := append([]byte(nil), engErr1.Fields...)

		if len(engErr1.Payload) > 0 {
			engErr1.Payload[0] ^= 0xFF
		}
		if len(engErr1.Fields) > 0 {
			engErr1.Fields[0] ^= 0xFF
		}

		repeatedEngErr, err := batch.EngineError(1)
		if err != nil || repeatedEngErr == nil {
			t.Fatalf("%s: repeated EngineError call failed: %v", mode, err)
		}
		if !bytes.Equal(repeatedEngErr.Payload, savedPayload) {
			t.Fatalf("%s: repeated accessor returned mutated payload bytes", mode)
		}
		if !bytes.Equal(repeatedEngErr.Fields, savedFields) {
			t.Fatalf("%s: repeated accessor returned mutated fields bytes", mode)
		}
		if !bytes.Equal(fromSolEngErr.Payload, savedPayload) {
			t.Fatalf("%s: fromSolEngErr payload bytes mutated", mode)
		}
		if !bytes.Equal(fromSolEngErr.Fields, savedFields) {
			t.Fatalf("%s: fromSolEngErr fields bytes mutated", mode)
		}

		// 5. Unrelated new producer / TLS reset then close batch; verify copied full bytes persist after EACH step
		ClearEngineError()
		if !bytes.Equal(repeatedEngErr.Payload, savedPayload) || !bytes.Equal(repeatedEngErr.Fields, savedFields) {
			t.Fatalf("%s: repeatedEngErr corrupted after ClearEngineError", mode)
		}
		if !bytes.Equal(fromSolEngErr.Payload, savedPayload) || !bytes.Equal(fromSolEngErr.Fields, savedFields) {
			t.Fatalf("%s: fromSolEngErr corrupted after ClearEngineError", mode)
		}

		floatCycles := []float64{1.0, 2.0}
		singularCov := []float64{0.0, 0.0, 0.0, 0.0}
		ilsRes, ilsErr := LambdaILS(floatCycles, singularCov, 3.0)
		if ilsErr == nil {
			t.Fatalf("%s: expected LambdaILS with singular covariance to fail, got result: %+v", mode, ilsRes)
		}
		if !bytes.Equal(repeatedEngErr.Payload, savedPayload) || !bytes.Equal(repeatedEngErr.Fields, savedFields) {
			t.Fatalf("%s: repeatedEngErr corrupted after unrelated LambdaILS failure", mode)
		}
		if !bytes.Equal(fromSolEngErr.Payload, savedPayload) || !bytes.Equal(fromSolEngErr.Fields, savedFields) {
			t.Fatalf("%s: fromSolEngErr corrupted after unrelated LambdaILS failure", mode)
		}

		if err := batch.Close(); err != nil {
			t.Fatalf("%s: batch Close failed: %v", mode, err)
		}

		if !bytes.Equal(repeatedEngErr.Payload, savedPayload) || !bytes.Equal(repeatedEngErr.Fields, savedFields) {
			t.Fatalf("%s: repeatedEngErr corrupted after batch close", mode)
		}
		if !bytes.Equal(fromSolEngErr.Payload, savedPayload) || !bytes.Equal(fromSolEngErr.Fields, savedFields) {
			t.Fatalf("%s: fromSolEngErr corrupted after batch close", mode)
		}
		if repeatedEngErr.Family != EngineErrorFamilySpp || repeatedEngErr.Kind != "too_few_satellites" || repeatedEngErr.Schema != 1 || repeatedEngErr.Operation != engErr1.Operation {
			t.Fatalf("%s: copied record corrupted after batch close: %+v", mode, repeatedEngErr)
		}
		if fromSolEngErr.Family != EngineErrorFamilySpp || fromSolEngErr.Kind != "too_few_satellites" || fromSolEngErr.Schema != 1 || fromSolEngErr.Operation != engErr1.Operation {
			t.Fatalf("%s: attached sol record corrupted after batch close: %+v", mode, fromSolEngErr)
		}

		// Verify closed batch methods return ErrClosed
		if _, err := batch.EngineError(1); !errors.Is(err, ErrClosed) {
			t.Errorf("%s: post-close EngineError error = %v, want ErrClosed", mode, err)
		}
		if _, err := batch.Solution(0); !errors.Is(err, ErrClosed) {
			t.Errorf("%s: post-close Solution error = %v, want ErrClosed", mode, err)
		}
		if _, err := batch.EpochOK(0); !errors.Is(err, ErrClosed) {
			t.Errorf("%s: post-close EpochOK error = %v, want ErrClosed", mode, err)
		}
		if _, err := batch.Error(0); !errors.Is(err, ErrClosed) {
			t.Errorf("%s: post-close Error error = %v, want ErrClosed", mode, err)
		}
		if _, err := batch.Count(); !errors.Is(err, ErrClosed) {
			t.Errorf("%s: post-close Count error = %v, want ErrClosed", mode, err)
		}
	}

	// 6. Test invalid index semantics on a live batch
	liveBatch, err := SolveSPPBatchSerial(sp3, []SPPInputsV2{goodEpoch}, false, SPPSolvePolicy{})
	if err != nil {
		t.Fatalf("SolveSPPBatchSerial: %v", err)
	}
	t.Cleanup(func() { _ = liveBatch.Close() })

	if _, err := liveBatch.EngineError(-1); err == nil {
		t.Errorf("expected error on negative index -1")
	}
	if _, err := liveBatch.EngineError(999); err == nil {
		t.Errorf("expected error on out-of-range index 999")
	}
	var invStatusErr *StatusError
	if _, err := liveBatch.EngineError(999); !errors.As(err, &invStatusErr) || invStatusErr.Code != StatusInvalidArgument {
		t.Errorf("expected StatusInvalidArgument on out-of-range index 999, got %v", err)
	}
}

// TestEpochOptionsCountInEachSolve states one option at a time and compares the
// single solve, the batches and the static solve of one epoch. An option that
// moves the single position moves the others too, or they refuse it. The GLONASS
// channels count without the ionosphere: they give the carrier for its variance.
func TestEpochOptionsCountInEachSolve(t *testing.T) {
	names := strings.NewReplacer("G20", "R20", "G21", "R21", "G26", "C26", "G27", "C27", "G16", "E16", "G18", "E18")
	sp3 := orbitalResource[*SP3](t)(LoadSP3([]byte(names.Replace(string(readPositioningFixture(t, "trimmed.sp3"))))))
	epoch := func(change func(*SPPInputsV3)) SPPInputsV3 {
		input := orbitalResult[SPPInputsV3](t)(SPPInputsV3Init())
		base := usedSPPConfig()
		for i := range base.Observations {
			base.Observations[i].SatelliteID = names.Replace(base.Observations[i].SatelliteID)
			base.Observations[i].PseudorangeM += float64(i%3) * 20
		}
		input.Base.Base = base
		change(&input)
		return input
	}
	alpha, beta := [4]float64{1e-8, 1e-8, -6e-8, -6e-8}, [4]float64{9e4, 1e5, -7e4, -5e5}
	ionosphere := func(input *SPPInputsV3) {
		input.Base.Base.Ionosphere = true
		input.Base.Base.KlobucharAlpha, input.Base.Base.KlobucharBeta = alpha, beta
		input.Base.GLONASSChannels = []GLONASSChannel{{Slot: 20, Channel: 2}, {Slot: 21, Channel: 4}}
	}
	troposphere := func(input *SPPInputsV3) {
		input.Base.Base.Troposphere = true
	}
	plain := func(*SPPInputsV3) {}
	cases := []struct {
		name          string
		start, change func(*SPPInputsV3)
	}{
		{"channels without the ionosphere", plain, func(v *SPPInputsV3) {
			v.Base.GLONASSChannels = []GLONASSChannel{{Slot: 20, Channel: -7}, {Slot: 21, Channel: 6}}
		}},
		{"channels with the ionosphere", ionosphere, func(v *SPPInputsV3) { v.Base.GLONASSChannels[0].Channel = -7 }},
		{"Klobuchar", ionosphere, func(v *SPPInputsV3) { v.Base.Base.KlobucharAlpha[0] = 4e-8 }},
		{"BeiDou Klobuchar", ionosphere, func(v *SPPInputsV3) {
			v.Base.BeidouKlobucharAlpha, v.Base.BeidouKlobucharBeta = [4]float64{5e-8}, beta
		}},
		{"NeQuick-G", ionosphere, func(v *SPPInputsV3) { v.GalileoNeQuick = GalileoNeQuickCoeffs{AI0: 120} }},
		{"meteorology", troposphere, func(v *SPPInputsV3) {
			v.Base.Base.PressureHPA, v.Base.Base.TemperatureK, v.Base.Base.RelativeHumidity = 850, 270, 0.9
		}},
		{"troposphere model", troposphere, func(v *SPPInputsV3) { v.Base.Models.TroposphereModel = TroposphereRTKLIB }},
		{"robust weights", plain, func(v *SPPInputsV3) { v.Base.RobustEnabled = true }},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			before := epoch(test.start)
			after := epoch(func(v *SPPInputsV3) { test.start(v); test.change(v) })
			inputs := []SPPInputsV3{before, after}
			position := func(handle *SPPSolutionHandle, err error) [3]float64 {
				t.Helper()
				return orbitalResult[SPPSolution](t)(orbitalResource[*SPPSolutionHandle](t)(handle, err).Solution()).PositionM
			}
			var want [2][3]float64
			for i := range inputs {
				want[i] = position(SolveSPPV3(EphemerisSourceRef{Kind: EphemerisSourceSP3, SP3: sp3}, inputs[i]))
			}
			if want[0] == want[1] {
				t.Fatal("the option does not move the single position")
			}
			v2 := []SPPInputsV2{before.Base, after.Base}
			batches := map[string]func() (*SPPBatch, error){
				"serial V3":   func() (*SPPBatch, error) { return SolveSPPBatchV3Serial(sp3, inputs) },
				"parallel V3": func() (*SPPBatch, error) { return SolveSPPBatchParallelV3(sp3, inputs, false, SPPSolvePolicy{}) },
			}
			if after.GalileoNeQuick == before.GalileoNeQuick {
				batches["serial"] = func() (*SPPBatch, error) { return SolveSPPBatchSerial(sp3, v2, false, SPPSolvePolicy{}) }
				batches["serial V2"] = func() (*SPPBatch, error) { return SolveSPPBatchV2Serial(sp3, v2) }
				batches["parallel"] = func() (*SPPBatch, error) { return SolveSPPBatchParallel(sp3, v2, false, SPPSolvePolicy{}) }
			}
			for name, solve := range batches {
				batch := orbitalResource[*SPPBatch](t)(solve())
				for i := range inputs {
					if got := position(batch.Solution(i)); got != want[i] {
						t.Errorf("%s epoch %d: %v, single %v", name, i, got, want[i])
					}
				}
			}
			var static [2][3]float64
			var err error
			for i := range inputs {
				var solution *StaticPositionSolution
				options := StaticPositionOptions{Models: inputs[i].Base.Models}
				if solution, _, err = SolveStaticPositionSP3V3(sp3, []StaticPositionEpochV3{{Inputs: inputs[i]}}, &options); err != nil {
					break
				}
				closeAfterTest(t, solution)
				static[i] = orbitalResult[[3]float64](t)(solution.Position())
			}
			if err != nil {
				requireStatusCode(t, "static", err, StatusInvalidArgument)
			} else if static[0] == static[1] {
				t.Error("the option does not move the static position")
			}
			t.Logf("moved by %.3g m, static %v %v", math.Hypot(want[0][0]-want[1][0], want[0][2]-want[1][2]), static[0] != static[1], err)
		})
	}
}

// TestModelsOfACorrectionThatIsOff covers what the field table does not: the
// arithmetic is an argument, and the models of a static solve are its options.
func TestModelsOfACorrectionThatIsOff(t *testing.T) {
	sp3 := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, "trimmed.sp3")))
	source := EphemerisSourceRef{Kind: EphemerisSourceSP3, SP3: sp3}
	input := orbitalResult[SPPInputsV3](t)(SPPInputsV3Init())
	input.Base.Base = usedSPPConfig()
	const fast, arithmetic, model = NequickGArithmeticFast, "NequickGArithmeticFast applies only with Ionosphere", "Models.TroposphereModel applies only with Troposphere"
	epochs := []StaticPositionEpochV3{{Inputs: input}}
	rtklib := StaticPositionOptions{Models: SPPModelOptions{TroposphereModel: TroposphereRTKLIB}}
	calls := map[string]func() error{
		"single": func() error { _, err := SolveSPPV3WithNequickGArithmetic(source, input, fast); return err },
		"batch": func() error {
			_, err := SolveSPPBatchV3SerialWithNequickGArithmetic(sp3, []SPPInputsV3{input}, fast)
			return err
		},
		"static": func() error {
			_, _, err := SolveStaticPositionSP3V3WithNequickGArithmetic(sp3, epochs, nil, fast)
			return err
		},
	}
	for name, call := range calls {
		requireInvalidArgumentNaming(t, name, call(), arithmetic)
	}
	_, _, err := SolveStaticPositionSP3V3(sp3, epochs, &rtklib)
	requireInvalidArgumentNaming(t, "static V3 models", err, model)
	_, _, err = SolveStaticPositionSP3(sp3, []StaticPositionEpoch{{Inputs: input.Base}}, &rtklib)
	requireInvalidArgumentNaming(t, "static models", err, model)

	corrected := input
	corrected.Base.Base.Ionosphere = true
	corrected.GalileoNeQuick = GalileoNeQuickCoeffs{AI0: 120}
	orbitalResource[*SPPBatch](t)(SolveSPPBatchV3SerialWithNequickGArithmetic(sp3, []SPPInputsV3{input, corrected}, fast))
}

// TestAssembledEpochsAreAcceptedUnchanged sends the epochs of each assembly
// through the solves as they are, with each combination of the two corrections.
func TestAssembledEpochsAreAcceptedUnchanged(t *testing.T) {
	broadcast := orbitalResource[*BroadcastEphemeris](t)(ParseBroadcastEphemeris(readPositioningFixture(t, "nav/ESBC00DNK_R_20201770000_01D_MN.rnx")))
	obs := orbitalResource[*RINEXObservation](t)(ParseRINEXObservation(readPositioningFixture(t, "obs/ESBC00DNK_R_20201770000_01D_30S_MO_trim.rnx")))
	sp3 := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, "trimmed.sp3")))
	source := EphemerisSourceFromBroadcast(broadcast)
	const tag = 345600000
	messages := orbitalResource[*RTCMMessages](t)(BuildRTCMMSM(
		RTCMMSMInfo{MessageNumber: 1094, System: GNSSSystemGalileo, Kind: RTCMMSM4, Header: RTCMMSMHeader{ReferenceStationID: 17, EpochTime: tag}},
		[]RTCMMSMSatellite{{ID: 1, RoughRangeMS: 70, RoughRangeMod1: 512}},
		[]RTCMMSMSignal{{SatelliteID: 1, SignalID: 2, FinePseudorange: 10, FinePhaseRange: 20, LockTimeIndicator: 3, CNR: 40}},
	))
	times := []RTCMSPPEpochTime{{System: GNSSSystemGalileo, EpochTime: tag, TRxJ2000S: 646315200, Epoch: CalendarEpoch{Year: 2020, Month: 6, Day: 25}}}
	assemblies := map[string]func(RINEXSPPOptionsV3) (*RINEXSPPInputs, error){
		"RINEX": func(o RINEXSPPOptionsV3) (*RINEXSPPInputs, error) {
			return SPPInputsFromRINEXObs(obs, broadcast, &o.Base.RINEXSPPOptions)
		},
		"RINEX V2": func(o RINEXSPPOptionsV3) (*RINEXSPPInputs, error) {
			return SPPInputsFromRINEXObsV2(obs, broadcast, &o.Base)
		},
		"RINEX V3": func(o RINEXSPPOptionsV3) (*RINEXSPPInputs, error) {
			return SPPInputsFromRINEXObsV3(obs, broadcast, &o)
		},
		"source": func(o RINEXSPPOptionsV3) (*RINEXSPPInputs, error) {
			return SPPInputsFromRINEXObsWithSource(obs, source, &o.Base.RINEXSPPOptions)
		},
		"source V2": func(o RINEXSPPOptionsV3) (*RINEXSPPInputs, error) {
			return SPPInputsFromRINEXObsWithSourceV2(obs, source, &o.Base)
		},
		"source V3": func(o RINEXSPPOptionsV3) (*RINEXSPPInputs, error) {
			return SPPInputsFromRINEXObsWithSourceV3(obs, source, &o)
		},
		"RTCM": func(o RINEXSPPOptionsV3) (*RINEXSPPInputs, error) {
			return SPPInputsFromRTCMMSM(messages, broadcast, &o.Base, times)
		},
		"RTCM V2": func(o RINEXSPPOptionsV3) (*RINEXSPPInputs, error) {
			return SPPInputsFromRTCMMSMV2(messages, broadcast, &o, times)
		},
	}
	for name, assemble := range assemblies {
		for _, on := range [][2]bool{{false, false}, {true, false}, {false, true}, {true, true}} {
			t.Run(fmt.Sprintf("%s/ionosphere %t, troposphere %t", name, on[0], on[1]), func(t *testing.T) {
				options := orbitalResult[RINEXSPPOptionsV3](t)(RINEXSPPOptionsV3Init())
				options.Base.Ionosphere, options.Base.Troposphere = on[0], on[1]
				options.Base.GalileoIonosphere = GalileoNeQuickG
				options.Base.PressureHPA, options.Base.TemperatureK, options.Base.RelativeHumidity = 990, 280, 0.3
				options.Base.Models = SPPModelOptions{TroposphereModel: TroposphereSaastamoinenNiell}
				assembled := orbitalResource[*RINEXSPPInputs](t)(assemble(options))
				v2 := orbitalResult[SPPInputsV2](t)(assembled.EpochInputs(0))
				v3 := orbitalResult[SPPInputsV3](t)(assembled.EpochInputsV3(0))
				if has := v3.Base.Base.KlobucharAlpha != [4]float64{}; has != on[0] {
					t.Errorf("Klobuchar coefficients are there: %t", has)
				}
				if has := v3.Base.Base.PressureHPA == 990; has != on[1] {
					t.Errorf("weather is there: %t", has)
				}
				// The parts, put together by the caller.
				parts := SPPInputsV3{Base: v2}
				coefficients, uses, err := assembled.GalileoNeQuick(0)
				if err != nil || uses != v3.GalileoNeQuickEnabled {
					t.Fatalf("GalileoNeQuick = %t, %v; epoch %t", uses, err, v3.GalileoNeQuickEnabled)
				}
				parts.GalileoNeQuickEnabled, parts.GalileoNeQuick = uses, coefficients
				inputs := []SPPInputsV3{v3, parts}

				accepted := func(call string, err error) {
					t.Helper()
					var status *StatusError
					if errors.As(err, &status) && status.Code == StatusInvalidArgument {
						t.Errorf("%s: %v", call, err)
					}
				}
				for _, input := range inputs {
					_, err := nativeSppV3(input)
					accepted("V3 conversion", err)
				}
				_, err = nativeSppV2(v2)
				accepted("V2 conversion", err)
				if !on[0] && !on[1] {
					accepted("DGNSS", checkModes(differentialSolve, v3))
				}
				if strings.HasPrefix(name, "RTCM") { // one satellite
					return
				}
				want := orbitalResult[SPPSolution](t)(orbitalResource[*SPPSolutionHandle](t)(
					orbitalResource[*RINEXSPPSolutions](t)(assembled.Solve(broadcast, false, nil)).Solution(0)).Solution())
				got := orbitalResult[SPPSolution](t)(orbitalResource[*SPPSolutionHandle](t)(SolveSPPV3(source, v3)).Solution())
				if got.PositionM != want.PositionM || got.ReceiverClockS != want.ReceiverClockS {
					t.Errorf("SolveSPPV3 = %v, the assembly solves to %v", got.PositionM, want.PositionM)
				}
				orbitalResource[*SPPSolutionHandle](t)(SolveBroadcastV2AtExactEpoch(broadcast, v2, orbitalResource[*ExactEpoch](t)(ExactEpochFromJ2000Seconds(v2.Base.TRxJ2000S))))
				_, err = SolveBroadcast(broadcast, v2.Base)
				accepted("SolveBroadcast", err)
				// The models of a static solve hold for all its epochs.
				static, _, err := SolveStaticPositionBroadcastV3(broadcast, []StaticPositionEpochV3{{Inputs: v3}}, &StaticPositionOptions{Models: v3.Base.Models})
				accepted("SolveStaticPositionBroadcastV3", err)
				if static != nil {
					closeAfterTest(t, static)
				}
				if name == "RINEX V3" { // the other calls take the same conversion
					batch, err := SolveSPPBatchSerial(sp3, []SPPInputsV2{v2}, false, SPPSolvePolicy{})
					accepted("SolveSPPBatchSerial", err)
					if batch != nil {
						closeAfterTest(t, batch)
					}
					orbitalResource[*FDEResult](t)(SolveFDEBroadcastV2(broadcast, v3, FDEOptions{}))
				}
			})
		}
	}
}
