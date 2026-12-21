//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"
)

const (
	requestOptionsSWCSV = "DATE,BSRN,ND,KP1,KP2,KP3,KP4,KP5,KP6,KP7,KP8,KP_SUM,AP1,AP2,AP3,AP4,AP5,AP6,AP7,AP8,AP_AVG,CP,C9,ISN,F10.7_OBS,F10.7_ADJ,F10.7_DATA_TYPE,F10.7_OBS_CENTER81,F10.7_OBS_LAST81,F10.7_ADJ_CENTER81,F10.7_ADJ_LAST81\n" +
		"2024-05-09,2556,1,23,27,30,33,40,50,47,37,287,9,12,15,18,27,48,39,22,24,1.2,5,120,165.1,162.0,OBS,150.1,149.8,147.0,146.6\n" +
		"2024-05-10,2556,2,40,50,60,70,67,57,47,37,428,27,48,80,132,111,67,39,22,66,1.8,7,121,190.2,187.1,OBS,151.2,150.9,148.0,147.6\n" +
		"2024-05-11,2556,3,33,30,27,23,20,17,13,10,173,18,15,12,9,7,6,5,4,10,0.8,3,119,176.3,173.0,OBS,152.3,151.1,149.0,148.2\n" +
		"2024-06-01,2557,24,,,,,,,,,,,,,,,,,,,,,118,171.0,168.0,PRM,153.0,152.0,150.0,149.0\n"

	requestOptionsTCAP1 = "1 25544U 98067A   20177.50000000  .00001264  00000-0  29621-4 0  9999"
	requestOptionsTCAP2 = "2 25544  51.6443 142.0099 0001234  90.0000 270.0000 15.49500000228004"
	requestOptionsTCAS1 = "1 43205U 18015A   20177.50000000  .00000500  00000-0  20000-4 0  9992"
	requestOptionsTCAS2 = "2 43205  51.6400 145.0000 0002000  80.0000 280.0000 15.50000000220007"
)

func requireStatusCode(t *testing.T, label string, err error, code StatusCode) *StatusError {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: got nil error, want status %v", label, code)
	}
	var st *StatusError
	if !errors.As(err, &st) {
		t.Fatalf("%s: error %T (%v) is not *StatusError", label, err, err)
	}
	if st.Code != code {
		t.Fatalf("%s: status = %v (%q), want %v", label, st.Code, st.Detail, code)
	}
	return st
}

func requireBitVec3(t *testing.T, label string, got [3]float64, want any) {
	t.Helper()
	for i := 0; i < 3; i++ {
		requireBit(t, label, got[i], jsonAt(t, want, i))
	}
}

func requireBitSlice(t *testing.T, label string, got []float64, want any) {
	t.Helper()
	arr := want.([]any)
	if len(got) != len(arr) {
		t.Fatalf("%s: len = %d, want %d", label, len(got), len(arr))
	}
	for i := range got {
		requireBit(t, label, got[i], arr[i])
	}
}

func utcNanosClockEpoch(secs int64, subNanos int64) ClockEpoch {
	total := uint64(secs)*1_000_000_000 + uint64(subNanos)
	return ClockEpoch{Scale: UTC, Representation: RINEXClockInstantNanos, NanosLow: total}
}

func TestIONEXReceiverHeightSingleQueriesBitExact(t *testing.T) {
	fx := jsonAt(t, loadEngineFixture(t, "request_options.json"), "ionex_height")
	ionex := orbitalResource[*IONEX](t)(ParseIONEX(readPositioningFixture(t, "ionex/synthetic_2map_7x7.20i")))

	lat, lon, az, el, freq := 40.0, 10.0, 0.0, 10.0, 1575.42e6
	epochIn := jsonInt(t, jsonAt(t, fx, "epoch_in_s"))
	epochHold := jsonInt(t, jsonAt(t, fx, "epoch_hold_s"))

	d0, err := ionex.SlantDelayAtHeight(lat, lon, 0.0, az, el, epochIn, freq)
	if err != nil {
		t.Fatal(err)
	}
	d3, err := ionex.SlantDelayAtHeight(lat, lon, 3000.0, az, el, epochIn, freq)
	if err != nil {
		t.Fatal(err)
	}
	d10, err := ionex.SlantDelayAtHeight(lat, lon, 10000.0, az, el, epochIn, freq)
	if err != nil {
		t.Fatal(err)
	}
	requireBit(t, "delay_h0", d0, jsonAt(t, fx, "delay_h0"))
	requireBit(t, "delay_h3000", d3, jsonAt(t, fx, "delay_h3000"))
	requireBit(t, "delay_h10000", d10, jsonAt(t, fx, "delay_h10000"))
	if math.Float64bits(d0) == math.Float64bits(d3) || math.Float64bits(d3) == math.Float64bits(d10) {
		t.Fatalf("receiver height did not change slant delay: h0=%.17g h3000=%.17g h10000=%.17g", d0, d3, d10)
	}
	dLegacy, err := ionex.SlantDelay(lat, lon, az, el, epochIn, freq)
	if err != nil {
		t.Fatal(err)
	}
	if math.Float64bits(dLegacy) != math.Float64bits(d0) {
		t.Fatalf("SlantDelay != SlantDelayAtHeight(0): %x vs %x", math.Float64bits(dLegacy), math.Float64bits(d0))
	}

	evCov, detail, err := ionex.SlantDelayWithPolicyAtHeight(lat, lon, 3000.0, az, el, epochHold, freq, IONEXCoveragePolicyHold)
	if err != nil || detail != nil {
		t.Fatalf("SlantDelayWithPolicyAtHeight: err=%v detail=%+v", err, detail)
	}
	requireBit(t, "hold_cov_delay", evCov.DelayM, jsonAt(t, fx, "hold_cov_delay"))
	if evCov.HasHeld != jsonAt(t, fx, "hold_cov_held").(bool) {
		t.Fatalf("hold_cov_held = %v", evCov.HasHeld)
	}

	fullPolicy := IONEXSlantPolicy{
		Coverage:     IONEXCoveragePolicyHold,
		MissingNodes: IONEXMissingNodesRenormalize,
		Mapping:      IONEXMappingSingleLayer,
	}
	evFull, detail, err := ionex.SlantDelayWithSlantPolicyAtHeight(lat, lon, 3000.0, az, el, epochHold, freq, fullPolicy)
	if err != nil || detail != nil {
		t.Fatalf("SlantDelayWithSlantPolicyAtHeight: err=%v detail=%+v", err, detail)
	}
	requireBit(t, "hold_full_delay", evFull.DelayM, jsonAt(t, fx, "hold_full_delay"))
	if evFull.HasHeld != jsonAt(t, fx, "hold_full_held").(bool) {
		t.Fatalf("hold_full_held = %v", evFull.HasHeld)
	}

	instIn := utcNanosClockEpoch(epochIn, 375_000_000)
	dInst, epErr, err := ionex.SlantDelayAtInstantAtHeight(lat, lon, 3000.0, az, el, instIn, freq)
	if err != nil || epErr != nil {
		t.Fatalf("SlantDelayAtInstantAtHeight: err=%v epErr=%+v", err, epErr)
	}
	requireBit(t, "inst_delay", dInst, jsonAt(t, fx, "inst_delay"))

	instHold := utcNanosClockEpoch(epochHold, 250_000_000)
	row, err := ionex.SlantDelayAtInstantWithPolicyAtHeight(lat, lon, 3000.0, az, el, instHold, freq, fullPolicy)
	if err != nil || !row.IsOK {
		t.Fatalf("SlantDelayAtInstantWithPolicyAtHeight: row=%+v err=%v", row, err)
	}
	requireBit(t, "inst_hold_delay", row.Evaluation.DelayM, jsonAt(t, fx, "inst_hold_delay"))
	if row.Evaluation.HasHeld != jsonAt(t, fx, "inst_hold_held").(bool) {
		t.Fatalf("inst_hold_held = %v", row.Evaluation.HasHeld)
	}

	// Error paths: NaN height, out-of-coverage under strict policy, and closed handle.
	_, err = ionex.SlantDelayAtHeight(lat, lon, math.NaN(), az, el, epochIn, freq)
	requireStatusCode(t, "NaN height", err, StatusInvalidArgument)
	_, detail, err = ionex.SlantDelayWithPolicyAtHeight(lat, lon, 3000.0, az, el, epochHold, freq, IONEXCoveragePolicyStrict)
	if err == nil || detail == nil {
		t.Fatalf("strict hold refusal = (%+v, %v), want error with detail", detail, err)
	}
	_, detail, err = ionex.SlantDelayWithSlantPolicyAtHeight(lat, lon, 3000.0, az, el, epochIn, freq, IONEXSlantPolicy{Coverage: IONEXCoveragePolicy(99)})
	requireStatusCode(t, "invalid slant policy", err, StatusInvalidArgument)
	_ = detail

	var nilIonex *IONEX
	if _, err := nilIonex.SlantDelayAtHeight(lat, lon, 3000.0, az, el, epochIn, freq); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil SlantDelayAtHeight err = %v, want ErrClosed", err)
	}
	if _, _, err := nilIonex.SlantDelayWithPolicyAtHeight(lat, lon, 3000.0, az, el, epochIn, freq, IONEXCoveragePolicyHold); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil SlantDelayWithPolicyAtHeight err = %v, want ErrClosed", err)
	}
	if _, _, err := nilIonex.SlantDelayWithSlantPolicyAtHeight(lat, lon, 3000.0, az, el, epochIn, freq, fullPolicy); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil SlantDelayWithSlantPolicyAtHeight err = %v, want ErrClosed", err)
	}
	if _, _, err := nilIonex.SlantDelayAtInstantAtHeight(lat, lon, 3000.0, az, el, instIn, freq); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil SlantDelayAtInstantAtHeight err = %v, want ErrClosed", err)
	}
	if _, err := nilIonex.SlantDelayAtInstantWithPolicyAtHeight(lat, lon, 3000.0, az, el, instIn, freq, fullPolicy); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil SlantDelayAtInstantWithPolicyAtHeight err = %v, want ErrClosed", err)
	}
}

func TestEmissionMediaV2OptionsBitExact(t *testing.T) {
	fx := jsonAt(t, loadEngineFixture(t, "request_options.json"), "emission_media_v2")
	sp3 := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, "trimmed.sp3")))
	nav := orbitalResource[*BroadcastEphemeris](t)(ParseBroadcastEphemeris(readPositioningFixture(t, "nav/ESBC00DNK_R_20201770000_01D_MN.rnx")))
	ionex := orbitalResource[*IONEX](t)(ParseIONEX(readPositioningFixture(t, "ionex/synthetic_2map_7x7.20i")))

	rx := ECEF{
		X: jsonFloat(t, jsonAt(t, fx, "receiver_ecef", 0)),
		Y: jsonFloat(t, jsonAt(t, fx, "receiver_ecef", 1)),
		Z: jsonFloat(t, jsonAt(t, fx, "receiver_ecef", 2)),
	}
	satsSP3 := []string{"G08", "G10", "G16"}
	epochsSP3 := []float64{646_271_930.0, 646_271_929.5, 646_271_931.25}
	satsNav := []string{"G02", "G05", "E01"}
	epochsNav := []float64{646_315_200.0, 646_315_200.0, 646_315_200.0}

	baseOpts := func() EmissionMediaOptions {
		o, err := NewEmissionMediaOptions()
		if err != nil {
			t.Fatal(err)
		}
		o.CarrierHz = 1575.42e6
		o.MinElevationEnabled = true
		o.MinElevationRad = 0.05
		o.TroposphereEnabled = true
		o.PressureHPA = 795.0
		o.TemperatureK = 275.0
		o.RelativeHumidity = 0.20
		o.TropoMappingModel = TropoMappingModelVMF1
		o.TropoVMF1Ah = 0.00123
		o.TropoVMF1Aw = 0.00056
		return o
	}

	checkRows := func(label string, got []EmissionMediaRow, want any) {
		t.Helper()
		arr := want.([]any)
		if len(got) != len(arr) {
			t.Fatalf("%s: len = %d, want %d", label, len(got), len(arr))
		}
		for i, row := range got {
			w := arr[i]
			if pos := jsonAt(t, w, "position"); pos != nil {
				if !row.HasPosition {
					t.Fatalf("%s[%d]: missing position", label, i)
				}
				requireBitVec3(t, label+".pos", row.PositionECEFM, pos)
			}
			optionalBits(t, label+".clock", row.HasClock, row.ClockS, jsonAt(t, w, "clock"))
			optionalBits(t, label+".iono", row.HasIonosphereSlantDelay, row.IonosphereSlantDelayM, jsonAt(t, w, "ionosphere"))
			optionalBits(t, label+".tropo", row.HasTroposphereDelay, row.TroposphereDelayM, jsonAt(t, w, "troposphere"))
		}
	}

	klobOpts := baseOpts()
	klobOpts.IonosphereKind = ObservableIonosphereBroadcastKlobuchar
	klobOpts.KlobucharAlpha = [4]float64{1.1176e-08, 7.4506e-09, -5.9605e-08, -5.9605e-08}
	klobOpts.KlobucharBeta = [4]float64{90112.0, 0.0, -196608.0, -65536.0}

	neqOpts := baseOpts()
	neqOpts.IonosphereKind = ObservableIonosphereBroadcastGalileoNeQuickG
	neqOpts.GalileoNeQuickAI0 = 63.7
	neqOpts.GalileoNeQuickAI1 = 0.25
	neqOpts.GalileoNeQuickAI2 = 0.001

	ionexOpts := baseOpts()
	ionexOpts.IonosphereKind = ObservableIonosphereIONEXWithPolicy
	ionexOpts.IONEX = ionex
	ionexOpts.IONEXPolicyEnabled = true
	ionexOpts.IONEXPolicy = IONEXSlantPolicy{
		Coverage:     IONEXCoveragePolicyHold,
		MissingNodes: IONEXMissingNodesRenormalize,
		Mapping:      IONEXMappingSingleLayer,
	}

	rows, err := sp3.EmissionMediaBatch(satsSP3, epochsSP3, rx, &klobOpts)
	if err != nil {
		t.Fatal(err)
	}
	checkRows("sp3_vmf1_klobuchar", rows, jsonAt(t, fx, "sp3_vmf1_klobuchar"))

	rows, err = sp3.EmissionMediaBatch(satsSP3, epochsSP3, rx, &neqOpts)
	if err != nil {
		t.Fatal(err)
	}
	checkRows("sp3_vmf1_nequick", rows, jsonAt(t, fx, "sp3_vmf1_nequick"))

	rows, err = sp3.EmissionMediaBatch(satsSP3, epochsSP3, rx, &ionexOpts)
	if err != nil {
		t.Fatal(err)
	}
	checkRows("sp3_vmf1_ionex_policy", rows, jsonAt(t, fx, "sp3_vmf1_ionex_policy"))

	rows, err = nav.EmissionMediaBatch(satsNav, epochsNav, rx, &klobOpts)
	if err != nil {
		t.Fatal(err)
	}
	checkRows("nav_vmf1_klobuchar", rows, jsonAt(t, fx, "nav_vmf1_klobuchar"))

	rows, err = nav.EmissionMediaBatch(satsNav, epochsNav, rx, &neqOpts)
	if err != nil {
		t.Fatal(err)
	}
	checkRows("nav_vmf1_nequick", rows, jsonAt(t, fx, "nav_vmf1_nequick"))

	// Refusal paths: cross-mode options, unknown IonosphereKind (from C), and nil IONEX on V2 IONEX kind (from C).
	badVMF1Off := baseOpts()
	badVMF1Off.TroposphereEnabled = false
	_, err = sp3.EmissionMediaBatch(satsSP3, epochsSP3, rx, &badVMF1Off)
	requireStatusCode(t, "VMF1 with tropo disabled", err, StatusInvalidArgument)

	badKlobWithIONEX := klobOpts
	badKlobWithIONEX.IONEX = ionex
	_, err = sp3.EmissionMediaBatch(satsSP3, epochsSP3, rx, &badKlobWithIONEX)
	requireStatusCode(t, "Klobuchar with IONEX", err, StatusInvalidArgument)

	badNeqWithKlob := neqOpts
	badNeqWithKlob.KlobucharAlpha[0] = 1e-8
	_, err = sp3.EmissionMediaBatch(satsSP3, epochsSP3, rx, &badNeqWithKlob)
	requireStatusCode(t, "NeQuick with Klobuchar coeffs", err, StatusInvalidArgument)

	badIONEXNil := baseOpts()
	badIONEXNil.IonosphereKind = ObservableIonosphereIONEX
	_, err = sp3.EmissionMediaBatch(satsSP3, epochsSP3, rx, &badIONEXNil)
	requireStatusCode(t, "V2 IONEX with nil handle", err, StatusNullPointer)

	badIONEXConflict := baseOpts()
	badIONEXConflict.IonosphereKind = ObservableIonosphereIONEX
	badIONEXConflict.IONEX = ionex
	badIONEXConflict.IONEXPolicyEnabled = true
	_, err = sp3.EmissionMediaBatch(satsSP3, epochsSP3, rx, &badIONEXConflict)
	requireStatusCode(t, "ObservableIonosphereIONEX with IONEXPolicyEnabled", err, StatusInvalidArgument)

	badVMF1PolicyNoIONEX := baseOpts()
	badVMF1PolicyNoIONEX.IONEX = nil
	badVMF1PolicyNoIONEX.IONEXPolicyEnabled = true
	badVMF1PolicyNoIONEX.IONEXPolicy = ionexOpts.IONEXPolicy
	_, err = sp3.EmissionMediaBatch(satsSP3, epochsSP3, rx, &badVMF1PolicyNoIONEX)
	st := requireStatusCode(t, "SP3 VMF1 with IONEXPolicyEnabled and nil IONEX", err, StatusInvalidArgument)
	if !strings.Contains(st.Detail, "IONEXPolicyEnabled") {
		t.Fatalf("SP3 VMF1 policy-without-IONEX detail = %q, want IONEXPolicyEnabled", st.Detail)
	}
	_, err = nav.EmissionMediaBatch(satsNav, epochsNav, rx, &badVMF1PolicyNoIONEX)
	st = requireStatusCode(t, "Broadcast VMF1 with IONEXPolicyEnabled and nil IONEX", err, StatusInvalidArgument)
	if !strings.Contains(st.Detail, "IONEXPolicyEnabled") {
		t.Fatalf("Broadcast VMF1 policy-without-IONEX detail = %q, want IONEXPolicyEnabled", st.Detail)
	}

	badUnknownKind := baseOpts()
	badUnknownKind.IonosphereKind = ObservableIonosphereKind(99)
	_, err = sp3.EmissionMediaBatch(satsSP3, epochsSP3, rx, &badUnknownKind)
	requireStatusCode(t, "unknown IonosphereKind", err, StatusInvalidArgument)
}

func TestTropoZenithZWDAndMappingOptionsBitExact(t *testing.T) {
	fx := jsonAt(t, loadEngineFixture(t, "request_options.json"), "tropo")
	defProfile, err := DefaultZWDProfile()
	if err != nil {
		t.Fatal(err)
	}
	if defProfile.WetScaleHeightM <= 0 {
		t.Fatalf("unexpected default ZWDProfile: %+v", defProfile)
	}
	defZenith, err := DefaultTropoZenithOptions()
	if err != nil || defZenith.Model != TropoZenithSaastamoinen || defZenith.ZWDProfile != nil {
		t.Fatalf("DefaultTropoZenithOptions = (%+v, %v)", defZenith, err)
	}
	defSlant, err := DefaultZWDSlantOptions()
	if err != nil || defSlant.DayOfYear != 1 {
		t.Fatalf("DefaultZWDSlantOptions = (%+v, %v)", defSlant, err)
	}

	degToRad := math.Pi / 180.0
	rx := Geodetic{LatitudeRad: 47.0 * degToRad, LongitudeRad: 11.0 * degToRad, HeightM: 1250.0}
	met := Met{PressureHPa: 875.0, TemperatureK: 280.0, RelativeHumidity: 0.65}
	profile := ZWDProfile{
		AltitudeClampMinM:       -200.0,
		AltitudeClampMaxM:       8500.0,
		SeaLevelZenithWetDelayM: 0.31,
		WetScaleHeightM:         2350.0,
	}

	zSaast, err := TropoZenithDelayWithOptions(rx, met, nil)
	if err != nil {
		t.Fatal(err)
	}
	requireBit(t, "zenith_saast.dry", zSaast.DryM, jsonAt(t, fx, "zenith_saast", 0))
	requireBit(t, "zenith_saast.wet", zSaast.WetM, jsonAt(t, fx, "zenith_saast", 1))

	zZWD, err := TropoZenithDelayWithOptions(rx, met, &TropoZenithOptions{
		Model:      TropoZenithZWDAltitudeScaled,
		ZWDProfile: &profile,
	})
	if err != nil {
		t.Fatal(err)
	}
	requireBit(t, "zenith_zwd.dry", zZWD.DryM, jsonAt(t, fx, "zenith_zwd", 0))
	requireBit(t, "zenith_zwd.wet", zZWD.WetM, jsonAt(t, fx, "zenith_zwd", 1))
	if math.Float64bits(zSaast.WetM) == math.Float64bits(zZWD.WetM) {
		t.Fatalf("ZWD zenith model matched Saastamoinen wet delay")
	}

	wet1250, err := ZWDZenithWetDelay(&profile, 1250.0)
	if err != nil {
		t.Fatal(err)
	}
	requireBit(t, "zwd_wet_1250", wet1250, jsonAt(t, fx, "zwd_wet_1250"))

	rcvXYZ := [3]float64{
		jsonFloat(t, jsonAt(t, fx, "rcv_xyz", 0)),
		jsonFloat(t, jsonAt(t, fx, "rcv_xyz", 1)),
		jsonFloat(t, jsonAt(t, fx, "rcv_xyz", 2)),
	}
	satXYZ := [3]float64{
		jsonFloat(t, jsonAt(t, fx, "sat_xyz", 0)),
		jsonFloat(t, jsonAt(t, fx, "sat_xyz", 1)),
		jsonFloat(t, jsonAt(t, fx, "sat_xyz", 2)),
	}
	zwdOpts := ZWDSlantOptions{UnixNanos: 1_700_000_000_000_000_000, DayOfYear: 185, Profile: profile}
	xyzDerived, err := TropoZWDDelayXYZ(zwdOpts, satXYZ, rcvXYZ, nil)
	if err != nil {
		t.Fatal(err)
	}
	requireBit(t, "xyz_derived", xyzDerived, jsonAt(t, fx, "xyz_derived"))

	explicitLLA := [3]float64{11.0, 47.0, 1500.0}
	xyzExplicit, err := TropoZWDDelayXYZ(zwdOpts, satXYZ, rcvXYZ, &explicitLLA)
	if err != nil {
		t.Fatal(err)
	}
	requireBit(t, "xyz_explicit", xyzExplicit, jsonAt(t, fx, "xyz_explicit"))

	el := 12.0 * degToRad
	mfNiell, err := TropoMappingFactorsWithOptions(el, rx, GPST, 2459025.0, 0.25, nil)
	if err != nil {
		t.Fatal(err)
	}
	requireBit(t, "mf_niell.dry", mfNiell.Dry, jsonAt(t, fx, "mf_niell", 0))
	requireBit(t, "mf_niell.wet", mfNiell.Wet, jsonAt(t, fx, "mf_niell", 1))

	vmf1Opts := TropoMappingOptions{Model: TropoMappingModelVMF1, VMF1Ah: 0.00123, VMF1Aw: 0.00056}
	mfVMF1, err := TropoMappingFactorsWithOptions(el, rx, GPST, 2459025.0, 0.25, &vmf1Opts)
	if err != nil {
		t.Fatal(err)
	}
	requireBit(t, "mf_vmf1.dry", mfVMF1.Dry, jsonAt(t, fx, "mf_vmf1", 0))
	requireBit(t, "mf_vmf1.wet", mfVMF1.Wet, jsonAt(t, fx, "mf_vmf1", 1))

	mfChecked, detail, err := TropoMappingFactorsCheckedWithOptions(el, rx, GPST, 2459025.0, 0.25, &vmf1Opts)
	if err != nil || detail.Kind != TropoMappingErrorNone || mfChecked != mfVMF1 {
		t.Fatalf("TropoMappingFactorsCheckedWithOptions = (%+v, %+v, %v)", mfChecked, detail, err)
	}

	// Refusals: ZWDProfile on Saastamoinen, unknown zenith model, bad scale height, invalid DOY, unknown mapping model, invalid time scale, low elevation.
	_, err = TropoZenithDelayWithOptions(rx, met, &TropoZenithOptions{Model: TropoZenithSaastamoinen, ZWDProfile: &profile})
	requireStatusCode(t, "ZWDProfile on Saastamoinen", err, StatusInvalidArgument)
	_, err = TropoZenithDelayWithOptions(rx, met, &TropoZenithOptions{Model: TropoZenithModel(99)})
	requireStatusCode(t, "unknown TropoZenithModel", err, StatusInvalidArgument)
	badProfile := profile
	badProfile.WetScaleHeightM = -10.0
	_, err = ZWDZenithWetDelay(&badProfile, 1250.0)
	requireStatusCode(t, "negative scale height", err, StatusInvalidArgument)
	badSlant := zwdOpts
	badSlant.DayOfYear = 0
	_, err = TropoZWDDelayXYZ(badSlant, satXYZ, rcvXYZ, nil)
	requireStatusCode(t, "DOY 0", err, StatusInvalidArgument)
	_, err = TropoMappingFactorsWithOptions(el, rx, GPST, 2459025.0, 0.25, &TropoMappingOptions{Model: TropoMappingModel(99)})
	requireStatusCode(t, "unknown mapping model", err, StatusInvalidArgument)
	_, badScaleDetail, err := TropoMappingFactorsCheckedWithOptions(el, rx, TimeScale(99), 2459025.0, 0.25, &vmf1Opts)
	requireStatusCode(t, "invalid TimeScale", err, StatusInvalidArgument)
	if badScaleDetail.Kind != TropoMappingErrorInvalidInput {
		t.Fatalf("invalid TimeScale detail = %+v, want TropoMappingErrorInvalidInput", badScaleDetail)
	}
	_, lowDetail, err := TropoMappingFactorsCheckedWithOptions(1.0*degToRad, rx, GPST, 2459025.0, 0.25, &vmf1Opts)
	if err == nil || lowDetail.Kind != TropoMappingErrorLowElevation {
		t.Fatalf("low elevation checked = (%+v, %v), want LowElevation", lowDetail, err)
	}
}

func TestSPPV3SolvesAndDefaultsBitExact(t *testing.T) {
	fx := jsonAt(t, loadEngineFixture(t, "request_options.json"), "spp_v3")
	sp3 := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, "trimmed.sp3")))
	nav := orbitalResource[*BroadcastEphemeris](t)(ParseBroadcastEphemeris(readPositioningFixture(t, "nav/ESBC00DNK_R_20201770000_01D_MN.rnx")))
	obs := orbitalResource[*RINEXObservation](t)(ParseRINEXObservation(readPositioningFixture(t, "obs/ESBC00DNK_R_20201770000_01D_30S_MO_trim.rnx")))

	// Verify C 357de29d SPPInputsV2Init / SPPInputsV3Init defaults match sidereon-core SolveInputs::default().
	v2Def, err := SPPInputsV2Init()
	if err != nil {
		t.Fatal(err)
	}
	v3Def, err := SPPInputsV3Init()
	if err != nil {
		t.Fatal(err)
	}
	for name, cfg := range map[string]SPPConfig{"V2": v2Def.Base, "V3": v3Def.Base.Base} {
		if cfg.DayOfYear != 1.0 || cfg.PressureHPA != 1013.25 || cfg.TemperatureK != 288.15 || cfg.RelativeHumidity != 0.5 {
			t.Fatalf("%s default config = (doy=%g p=%g t=%g rh=%g), want (1, 1013.25, 288.15, 0.5)",
				name, cfg.DayOfYear, cfg.PressureHPA, cfg.TemperatureK, cfg.RelativeHumidity)
		}
	}

	basePos := [3]float64{
		jsonFloat(t, jsonAt(t, fx, "base_pos", 0)),
		jsonFloat(t, jsonAt(t, fx, "base_pos", 1)),
		jsonFloat(t, jsonAt(t, fx, "base_pos", 2)),
	}
	roverPos := [3]float64{
		jsonFloat(t, jsonAt(t, fx, "rover_pos", 0)),
		jsonFloat(t, jsonAt(t, fx, "rover_pos", 1)),
		jsonFloat(t, jsonAt(t, fx, "rover_pos", 2)),
	}
	tRx := 646_272_000.0
	tRx2 := 646_272_030.0

	var igps []SBASIGPV2
	for _, lat := range []float64{30, 35, 40, 45, 50, 55, 60} {
		for _, lon := range []float64{-15, -10, -5, 0, 5, 10, 15, 20, 25} {
			igps = append(igps, SBASIGPV2{
				Base: SBASIGP{
					LatitudeDeg:     lat,
					LongitudeDeg:    lon,
					VerticalDelayM:  2.5,
					HasGIVEVariance: true,
					GIVEVarianceM2:  0.09,
				},
				T0J2000S: tRx,
			})
		}
	}
	sbasGrid := orbitalResource[*SBASIonoGrid](t)(NewSBASIonoGrid(1, igps))

	parseObs := func(key string) []SPPObservation {
		arr := jsonAt(t, fx, key).([]any)
		out := make([]SPPObservation, len(arr))
		for i, item := range arr {
			out[i] = SPPObservation{
				SatelliteID:  jsonAt(t, item, "sat").(string),
				PseudorangeM: jsonFloat(t, jsonAt(t, item, "pr")),
			}
		}
		return out
	}
	parseDop := func(key string) []SPPDopplerObservation {
		arr := jsonAt(t, fx, key).([]any)
		out := make([]SPPDopplerObservation, len(arr))
		for i, item := range arr {
			out[i] = SPPDopplerObservation{
				SatelliteID: jsonAt(t, item, "sat").(string),
				DopplerHz:   jsonFloat(t, jsonAt(t, item, "doppler")),
				CarrierHz:   1575.42e6,
			}
		}
		return out
	}
	parseDgnss := func(key string) []DGNSSObservation {
		arr := jsonAt(t, fx, key).([]any)
		out := make([]DGNSSObservation, len(arr))
		for i, item := range arr {
			out[i] = DGNSSObservation{
				SatelliteID:  jsonAt(t, item, "sat").(string),
				PseudorangeM: jsonFloat(t, jsonAt(t, item, "pr")),
			}
		}
		return out
	}

	makeV3 := func(rows []SPPObservation, epoch float64, withSBAS bool) SPPInputsV3 {
		in := v3Def
		in.Base.Base.Observations = rows
		in.Base.Base.TRxJ2000S = epoch
		in.Base.Base.TRxSecondOfDayS = 43_200.0 + (epoch - tRx)
		in.Base.Base.DayOfYear = 176.5
		in.Base.Base.InitialGuess = [4]float64{roverPos[0] + 10.0, roverPos[1] - 10.0, roverPos[2] + 5.0, 0.0}
		in.Base.Base.Ionosphere = true
		in.Base.Base.Troposphere = true
		in.Base.Base.KlobucharAlpha = [4]float64{1.1176e-08, 7.4506e-09, -5.9605e-08, -5.9605e-08}
		in.Base.Base.KlobucharBeta = [4]float64{90112.0, 0.0, -196608.0, -65536.0}
		in.Base.Base.PressureHPA = 950.0
		in.Base.Base.TemperatureK = 280.0
		in.Base.Base.RelativeHumidity = 0.3
		in.Base.Base.WithGeodetic = true
		in.Base.Models = SPPModelOptions{
			QZSSClock:        QZSSClockSeparate,
			TroposphereModel: TroposphereSaastamoinenNiell,
		}
		in.GalileoNeQuickEnabled = true
		in.GalileoNeQuick = GalileoNeQuickCoeffs{AI0: 63.7, AI1: 0.25, AI2: 0.001}
		if withSBAS {
			in.SBASIono = sbasGrid
		}
		return in
	}

	obs1 := parseObs("obs1")
	obs2 := parseObs("obs2")
	in1 := makeV3(obs1, tRx, true)
	in2 := makeV3(obs2, tRx2, true)
	defPolicy := v2Def.Policy

	checkSol := func(label string, sol SPPSolution, want any) {
		t.Helper()
		requireBitVec3(t, label+".pos", sol.PositionM, jsonAt(t, want, "position"))
		requireBit(t, label+".clk", sol.ReceiverClockS, jsonAt(t, want, "clock"))
		requireBitSlice(t, label+".res", sol.ResidualsM, jsonAt(t, want, "residuals"))
	}

	// Batch serial & parallel V3.
	for _, parallel := range []bool{false, true} {
		var batch *SPPBatch
		var err error
		if parallel {
			batch, err = SolveSPPBatchParallelV3(sp3, []SPPInputsV3{in1, in2}, true, defPolicy)
		} else {
			batch, err = SolveSPPBatchSerialV3(sp3, []SPPInputsV3{in1, in2}, true, defPolicy)
		}
		if err != nil {
			t.Fatalf("SolveSPPBatchV3(parallel=%v): %v", parallel, err)
		}
		defer batch.Close()
		for idx := 0; idx < 2; idx++ {
			sh := orbitalResource[*SPPSolutionHandle](t)(batch.Solution(idx))
			sol := orbitalResult[SPPSolution](t)(sh.Solution())
			checkSol("batch", sol, jsonAt(t, fx, "batch", idx))
		}
	}

	// Exact epoch V3.
	exactEpoch := orbitalResource[*ExactEpoch](t)(NewExactEpoch(646_272_000, 250_000_000_000_000_000))
	exactTime := 646_272_000.25
	var obsExact []SPPObservation
	for _, sat := range []string{"G08", "G10", "G16", "G18", "G20", "G21", "G26", "G27"} {
		pred, err := sp3.PredictObservables(sat, ECEF{X: roverPos[0], Y: roverPos[1], Z: roverPos[2]}, exactTime, nil)
		if err != nil {
			t.Fatal(err)
		}
		satClkM := 0.0
		if pred.HasSatelliteClock {
			satClkM = pred.SatelliteClockS * 299792458.0
		}
		obsExact = append(obsExact, SPPObservation{
			SatelliteID:  sat,
			PseudorangeM: pred.GeometricRangeM - satClkM + 15.0,
		})
	}
	inExact := makeV3(obsExact, exactTime, true)
	exactHandle := orbitalResource[*SPPSolutionHandle](t)(SolveSPPV3AtExactEpoch(EphemerisSourceFromSP3(sp3), inExact, exactEpoch))
	checkSol("exact", orbitalResult[SPPSolution](t)(exactHandle.Solution()), jsonAt(t, fx, "exact"))

	// Doppler velocity V3 (SP3 + broadcast).
	dopOpts := DopplerVelocityOptions{EarthRotation: DopplerEarthRotationRangeDerivative}
	dopSP3, err := SolveSPPWithDopplerVelocityV3(sp3, in1, parseDop("dop1"), &dopOpts)
	if err != nil || !dopSP3.HasVelocity {
		t.Fatalf("SolveSPPWithDopplerVelocityV3 = (%+v, %v)", dopSP3, err)
	}
	requireBitVec3(t, "dop_sp3.pos", dopSP3.Receiver.PositionM, jsonAt(t, fx, "dop_sp3", "position"))
	requireBitVec3(t, "dop_sp3.vel", dopSP3.Velocity.VelocityMPerS, jsonAt(t, fx, "dop_sp3", "velocity"))
	requireBit(t, "dop_sp3.drift", dopSP3.Velocity.ClockDriftSPerS, jsonAt(t, fx, "dop_sp3", "clock_drift"))

	rOptsDef := orbitalResult[RINEXSPPOptions](t)(RINEXSPPOptionsInit())
	rOptsGal := rOptsDef.WithGalileoIonosphere(GalileoNeQuickG)
	esbcInputs := orbitalResource[*RINEXSPPInputs](t)(SPPInputsFromRINEXObsV2(obs, nav, &rOptsGal))
	navBaseV2 := orbitalResult[SPPInputsV2](t)(esbcInputs.EpochInputs(0))
	navGal, hasGal, err := esbcInputs.GalileoNeQuick(0)
	if err != nil || !hasGal {
		t.Fatalf("GalileoNeQuick(0) = (%+v, %v, %v)", navGal, hasGal, err)
	}
	navIn := v3Def
	navIn.Base = navBaseV2
	navIn.Base.Base.WithGeodetic = true
	navIn.Base.Models = SPPModelOptions{QZSSClock: QZSSClockSeparate, TroposphereModel: TroposphereSaastamoinenNiell}
	navIn.GalileoNeQuickEnabled = true
	navIn.GalileoNeQuick = navGal
	dopNav, err := SolveBroadcastWithDopplerVelocityV3(nav, navIn, parseDop("nav_dop"), &dopOpts)
	if err != nil || !dopNav.HasVelocity {
		t.Fatalf("SolveBroadcastWithDopplerVelocityV3 = (%+v, %v)", dopNav, err)
	}
	requireBitVec3(t, "dop_nav.pos", dopNav.Receiver.PositionM, jsonAt(t, fx, "dop_nav", "position"))
	requireBitVec3(t, "dop_nav.vel", dopNav.Velocity.VelocityMPerS, jsonAt(t, fx, "dop_nav", "velocity"))
	requireBit(t, "dop_nav.drift", dopNav.Velocity.ClockDriftSPerS, jsonAt(t, fx, "dop_nav", "clock_drift"))

	// DGNSS V3.
	dgnssIn := v3Def
	dgnssIn.Base.Base.TRxJ2000S = tRx
	dgnssIn.Base.Base.TRxSecondOfDayS = 43_200.0
	dgnssIn.Base.Base.DayOfYear = 176.5
	dgnssIn.Base.Base.InitialGuess = [4]float64{roverPos[0] + 10.0, roverPos[1] - 10.0, roverPos[2] + 5.0, 0.0}
	dgnssIn.Base.Base.WithGeodetic = true
	dgnssIn.Base.Base.Ionosphere = false
	dgnssIn.Base.Base.Troposphere = false
	dgnssIn.Base.Models = SPPModelOptions{QZSSClock: QZSSClockSeparate, TroposphereModel: TroposphereRTKLIB}
	dgnssIn.Base.RobustEnabled = true
	dgnssIn.Base.Robust = v2Def.Robust
	dgnssIn.PseudorangeCode = PseudorangeCodeIonosphereFree
	dgnssSol := orbitalResource[*DGNSSSolution](t)(SolveDGNSSPositionV3(sp3, basePos, parseDgnss("base_dgnss"), parseDgnss("rover_dgnss"), dgnssIn))
	dgnssFix := orbitalResult[SPPSolution](t)(dgnssSol.Solution())
	requireBitVec3(t, "dgnss_v3.pos", dgnssFix.PositionM, jsonAt(t, fx, "dgnss_v3", "position"))
	requireBit(t, "dgnss_v3.clk", dgnssFix.ReceiverClockS, jsonAt(t, fx, "dgnss_v3", "clock"))
	_, baselineM, err := dgnssSol.Baseline()
	if err != nil {
		t.Fatal(err)
	}
	requireBit(t, "dgnss_v3.baseline", baselineM, jsonAt(t, fx, "dgnss_v3", "baseline"))

	// Static V3 (SP3 + broadcast).
	epInit, err := StaticPositionEpochV3Init()
	if err != nil {
		t.Fatal(err)
	}
	if epInit.Inputs.Base.Base.DayOfYear != 1.0 {
		t.Fatalf("StaticPositionEpochV3Init DayOfYear = %g, want 1", epInit.Inputs.Base.Base.DayOfYear)
	}
	staticOpts := orbitalResult[StaticPositionOptions](t)(DefaultStaticPositionOptions())
	staticOpts.InitialPositionM = [3]float64{roverPos[0] + 10.0, roverPos[1] - 10.0, roverPos[2] + 5.0}
	staticOpts.WithGeodetic = true
	staticOpts.Models = SPPModelOptions{QZSSClock: QZSSClockSeparate, TroposphereModel: TroposphereSaastamoinenNiell}
	staticSP3, kind, err := SolveStaticPositionSP3V3(sp3, []StaticPositionEpochV3{{Inputs: in1}, {Inputs: in2}}, &staticOpts)
	if err != nil || kind != StaticPositionErrorNone {
		t.Fatalf("SolveStaticPositionSP3V3 = (%v, %v)", kind, err)
	}
	defer staticSP3.Close()
	requireBitVec3(t, "static_sp3", orbitalResult[[3]float64](t)(staticSP3.Position()), jsonAt(t, fx, "static_sp3"))

	navStaticOpts := staticOpts
	navStaticOpts.InitialPositionM = [3]float64{3_582_105.291, 532_589.7313, 5_232_754.8054}
	staticNav, kind, err := SolveStaticPositionBroadcastV3(nav, []StaticPositionEpochV3{{Inputs: navIn}}, &navStaticOpts)
	if err != nil || kind != StaticPositionErrorNone {
		t.Fatalf("SolveStaticPositionBroadcastV3 = (%v, %v)", kind, err)
	}
	defer staticNav.Close()
	requireBitVec3(t, "static_nav", orbitalResult[[3]float64](t)(staticNav.Position()), jsonAt(t, fx, "static_nav"))

	// Policy & cross-mode refusals straight from C.
	badPolicyIn := in1
	badPolicyIn.Base.Policy.Validation.MaxPlausibleRadiusM = 1.0
	_, err = SolveSPPBatchSerialV3(sp3, []SPPInputsV3{badPolicyIn}, true, defPolicy)
	requireStatusCode(t, "batch V3 per-epoch policy", err, StatusInvalidArgument)
	_, err = SolveSPPWithDopplerVelocityV3(sp3, badPolicyIn, parseDop("dop1"), &dopOpts)
	requireStatusCode(t, "doppler SP3 V3 policy", err, StatusInvalidArgument)
	_, err = SolveBroadcastWithDopplerVelocityV3(nav, badPolicyIn, parseDop("nav_dop"), &dopOpts)
	requireStatusCode(t, "doppler broadcast V3 policy", err, StatusInvalidArgument)
	badDgnssPolicy := dgnssIn
	badDgnssPolicy.Base.Policy.Validation.MaxPlausibleRadiusM = 1.0
	_, err = SolveDGNSSPositionV3(sp3, basePos, parseDgnss("base_dgnss"), parseDgnss("rover_dgnss"), badDgnssPolicy)
	requireStatusCode(t, "DGNSS V3 policy", err, StatusInvalidArgument)
	badDgnssAtmo := dgnssIn
	badDgnssAtmo.GalileoNeQuickEnabled = true
	_, err = SolveDGNSSPositionV3(sp3, basePos, parseDgnss("base_dgnss"), parseDgnss("rover_dgnss"), badDgnssAtmo)
	requireStatusCode(t, "DGNSS V3 Galileo NeQuick", err, StatusInvalidArgument)
	badDgnssSBAS := dgnssIn
	badDgnssSBAS.SBASIono = sbasGrid
	_, err = SolveDGNSSPositionV3(sp3, basePos, parseDgnss("base_dgnss"), parseDgnss("rover_dgnss"), badDgnssSBAS)
	requireStatusCode(t, "DGNSS V3 SBAS", err, StatusInvalidArgument)
	badDgnssTropo := dgnssIn
	badDgnssTropo.Base.Models.TroposphereModel = TroposphereSaastamoinenNiell
	_, err = SolveDGNSSPositionV3(sp3, basePos, parseDgnss("base_dgnss"), parseDgnss("rover_dgnss"), badDgnssTropo)
	requireStatusCode(t, "DGNSS V3 troposphere model", err, StatusInvalidArgument)

	_, kind, err = SolveStaticPositionSP3V3(sp3, []StaticPositionEpochV3{{Inputs: in1, Weights: []float64{1.0}}}, &staticOpts)
	requireStatusCode(t, "static V3 mismatched weights", err, StatusInvalidArgument)
	if kind != StaticPositionErrorInvalidInput {
		t.Fatalf("static V3 mismatched weights kind = %v, want InvalidInput", kind)
	}
	badStaticRobust := in1
	badStaticRobust.Base.RobustEnabled = true
	_, kind, err = SolveStaticPositionSP3V3(sp3, []StaticPositionEpochV3{{Inputs: badStaticRobust}}, &staticOpts)
	requireStatusCode(t, "static V3 per-epoch robust", err, StatusInvalidArgument)
	if kind != StaticPositionErrorInvalidInput {
		t.Fatalf("static V3 per-epoch robust kind = %v, want InvalidInput", kind)
	}
	_, kind, err = SolveStaticPositionSP3V3(sp3, []StaticPositionEpochV3{{Inputs: badPolicyIn}}, &staticOpts)
	requireStatusCode(t, "static V3 per-epoch policy", err, StatusInvalidArgument)
	_ = kind

	// C 357de29d: placement pseudorange duplicate satellite refusal.
	dupPlacement := SPPPlacementOptions{
		Pseudoranges: []SPPPlacementPseudorange{
			{Satellite: "G08", PseudorangeM: obs1[0].PseudorangeM},
			{Satellite: "G8", PseudorangeM: obs1[0].PseudorangeM},
			{Satellite: "G10", PseudorangeM: obs1[1].PseudorangeM},
			{Satellite: "G16", PseudorangeM: obs1[2].PseudorangeM},
			{Satellite: "G18", PseudorangeM: obs1[3].PseudorangeM},
		},
	}
	_, err = SolveSPPWithPlacementPseudoranges(EphemerisSourceFromSP3(sp3), in1, dupPlacement)
	requireStatusCode(t, "placement duplicate satellite", err, StatusInvalidArgument)
}

func TestRINEXAndRTCMSPPV3OptionsBitExact(t *testing.T) {
	fx := jsonAt(t, loadEngineFixture(t, "request_options.json"), "rinex_spp_v3")
	nav := orbitalResource[*BroadcastEphemeris](t)(ParseBroadcastEphemeris(readPositioningFixture(t, "nav/ESBC00DNK_R_20201770000_01D_MN.rnx")))
	obs := orbitalResource[*RINEXObservation](t)(ParseRINEXObservation(readPositioningFixture(t, "obs/ESBC00DNK_R_20201770000_01D_30S_MO_trim.rnx")))

	v3Opts, err := RINEXSPPOptionsV3Init()
	if err != nil {
		t.Fatal(err)
	}
	allowRaw := jsonAt(t, fx, "allow_satellites").([]any)
	allow := make([]string, len(allowRaw))
	for i, s := range allowRaw {
		allow[i] = s.(string)
	}
	v3Opts.SignalPolicy = []SignalPolicyEntry{{System: GNSSSystemGPS, Codes: []string{"C1W", "C1C"}}}
	v3Opts.SatellitesEnabled = true
	v3Opts.Satellites = allow

	inBroadcast := orbitalResource[*RINEXSPPInputs](t)(SPPInputsFromRINEXObsV3(obs, nav, &v3Opts))
	inSource := orbitalResource[*RINEXSPPInputs](t)(SPPInputsFromRINEXObsWithSourceV3(obs, EphemerisSourceFromBroadcast(nav), &v3Opts))
	for label, inp := range map[string]*RINEXSPPInputs{"broadcast": inBroadcast, "source": inSource} {
		ep := orbitalResult[SPPInputsV2](t)(inp.EpochInputs(0))
		wantSats := jsonAt(t, fx, "custom_obs_sats").([]any)
		if len(ep.Base.Observations) != len(wantSats) {
			t.Fatalf("%s obs len = %d, want %d", label, len(ep.Base.Observations), len(wantSats))
		}
		for i, o := range ep.Base.Observations {
			if o.SatelliteID != wantSats[i].(string) {
				t.Fatalf("%s obs[%d].sat = %q, want %q", label, i, o.SatelliteID, wantSats[i])
			}
			requireBit(t, label+".pr", o.PseudorangeM, jsonAt(t, fx, "custom_obs_prs", i))
		}
	}

	solBroadcast := orbitalResource[*RINEXSPPSolutions](t)(SolveSPPFromRINEXObsV3(nav, obs, &v3Opts, false, nil))
	solSource := orbitalResource[*RINEXSPPSolutions](t)(SolveSPPFromRINEXObsWithSourceV3(EphemerisSourceFromBroadcast(nav), obs, &v3Opts, false, nil))
	for label, sols := range map[string]*RINEXSPPSolutions{"broadcast": solBroadcast, "source": solSource} {
		sh := orbitalResource[*SPPSolutionHandle](t)(sols.Solution(0))
		fix := orbitalResult[SPPSolution](t)(sh.Solution())
		requireBitVec3(t, label+".pos", fix.PositionM, jsonAt(t, fx, "custom_sol", "position"))
		requireBit(t, label+".clk", fix.ReceiverClockS, jsonAt(t, fx, "custom_sol", "clock"))
		requireBitSlice(t, label+".res", fix.ResidualsM, jsonAt(t, fx, "custom_sol", "residuals"))
	}

	// RTCM MSM V2 with satellite filtering.
	messages := orbitalResource[*RTCMMessages](t)(BuildRTCMMSM(
		RTCMMSMInfo{MessageNumber: 1094, System: GNSSSystemGalileo, Kind: RTCMMSM4, Header: RTCMMSMHeader{ReferenceStationID: 17, EpochTime: 345600000}},
		[]RTCMMSMSatellite{
			{ID: 1, RoughRangeMS: 70, RoughRangeMod1: 512},
			{ID: 2, RoughRangeMS: 72, RoughRangeMod1: 256},
		},
		[]RTCMMSMSignal{
			{SatelliteID: 1, SignalID: 2, FinePseudorange: 10, FinePhaseRange: 20, LockTimeIndicator: 3, CNR: 40},
			{SatelliteID: 2, SignalID: 2, FinePseudorange: 15, FinePhaseRange: 25, LockTimeIndicator: 3, CNR: 42},
		},
	))
	rtcmOpts, err := RINEXSPPOptionsV3Init()
	if err != nil {
		t.Fatal(err)
	}
	rtcmOpts.SatellitesEnabled = true
	rtcmOpts.Satellites = []string{"E02"}
	times := []RTCMSPPEpochTime{{System: GNSSSystemGalileo, EpochTime: 345600000, TRxJ2000S: 646315200, Epoch: CalendarEpoch{Year: 2020, Month: 6, Day: 25}}}
	rtcmInputs := orbitalResource[*RINEXSPPInputs](t)(SPPInputsFromRTCMMSMV2(messages, nav, &rtcmOpts, times))
	rtcmEp := orbitalResult[SPPInputsV2](t)(rtcmInputs.EpochInputs(0))
	wantRTCMSats := jsonAt(t, fx, "rtcm_sats").([]any)
	if len(rtcmEp.Base.Observations) != len(wantRTCMSats) {
		t.Fatalf("rtcm obs len = %d, want %d", len(rtcmEp.Base.Observations), len(wantRTCMSats))
	}
	for i, o := range rtcmEp.Base.Observations {
		if o.SatelliteID != wantRTCMSats[i].(string) {
			t.Fatalf("rtcm obs[%d].sat = %q, want %q", i, o.SatelliteID, wantRTCMSats[i])
		}
		requireBit(t, "rtcm.pr", o.PseudorangeM, jsonAt(t, fx, "rtcm_prs", i))
	}

	// Refusals: Satellites without SatellitesEnabled, duplicate system, invalid code, duplicate code, duplicate/invalid satellite.
	badDisabled := v3Opts
	badDisabled.SatellitesEnabled = false
	_, err = SPPInputsFromRINEXObsV3(obs, nav, &badDisabled)
	requireStatusCode(t, "Satellites without SatellitesEnabled", err, StatusInvalidArgument)

	badDupSys := v3Opts
	badDupSys.SignalPolicy = []SignalPolicyEntry{
		{System: GNSSSystemGPS, Codes: []string{"C1C"}},
		{System: GNSSSystemGPS, Codes: []string{"C1W"}},
	}
	_, err = SPPInputsFromRINEXObsV3(obs, nav, &badDupSys)
	requireStatusCode(t, "duplicate SignalPolicy system", err, StatusInvalidArgument)

	badCode := v3Opts
	badCode.SignalPolicy = []SignalPolicyEntry{{System: GNSSSystemGPS, Codes: []string{"c1c"}}}
	_, err = SPPInputsFromRINEXObsV3(obs, nav, &badCode)
	requireStatusCode(t, "invalid signal code", err, StatusInvalidArgument)

	badDupCode := v3Opts
	badDupCode.SignalPolicy = []SignalPolicyEntry{{System: GNSSSystemGPS, Codes: []string{"C1C", "C1C"}}}
	_, err = SPPInputsFromRINEXObsV3(obs, nav, &badDupCode)
	requireStatusCode(t, "duplicate signal code", err, StatusInvalidArgument)

	badDupSat := v3Opts
	badDupSat.Satellites = []string{"G08", "G8"}
	_, err = SPPInputsFromRINEXObsV3(obs, nav, &badDupSat)
	requireStatusCode(t, "duplicate satellite allow-list", err, StatusInvalidArgument)

	badSatToken := v3Opts
	badSatToken.Satellites = []string{"NOT_A_SAT"}
	_, err = SPPInputsFromRINEXObsV3(obs, nav, &badSatToken)
	requireStatusCode(t, "invalid satellite token", err, StatusInvalidToken)
}

func TestTCAV2OptionsAndProcessNoiseBitExact(t *testing.T) {
	fx := jsonAt(t, loadEngineFixture(t, "request_options.json"), "tca_v2")
	start := JulianDate{Whole: 2459025.0, Fraction: 0.0}
	end := JulianDate{Whole: 2459025.0, Fraction: 0.25}
	candidates, err := FindTCACandidates(requestOptionsTCAP1, requestOptionsTCAP2, requestOptionsTCAS1, requestOptionsTCAS2, start, end, nil)
	if err != nil || len(candidates) == 0 {
		t.Fatalf("FindTCACandidatesFromTLEs = (%d, %v)", len(candidates), err)
	}

	defV2, err := DefaultTCAPCOptionsV2()
	if err != nil || !defV2.UseDefaultPrimaryCovariance || !defV2.UseDefaultSecondaryCovariance {
		t.Fatalf("DefaultTCAPCOptionsV2 = (%+v, %v)", defV2, err)
	}
	smallCov := [3][3]float64{{0.01, 0, 0}, {0, 0.01, 0}, {0, 0, 0.01}}
	bigCov := [3][3]float64{{100, 0, 0}, {0, 100, 0}, {0, 0, 100}}

	primaryCustom := defV2
	primaryCustom.HardBodyRadiusKm = 0.02
	primaryCustom.UseDefaultPrimaryCovariance = false
	primaryCustom.PrimaryCovarianceKm2 = smallCov

	secondaryCustom := defV2
	secondaryCustom.HardBodyRadiusKm = 0.02
	secondaryCustom.UseDefaultSecondaryCovariance = false
	secondaryCustom.SecondaryCovarianceKm2 = bigCov

	conjP, err := TCACollisionProbabilityV2(candidates[0], primaryCustom)
	if err != nil {
		t.Fatal(err)
	}
	conjS, err := TCACollisionProbabilityV2(candidates[0], secondaryCustom)
	if err != nil {
		t.Fatal(err)
	}
	requireBit(t, "pc_primary_custom", conjP.CollisionProbability.PC, jsonAt(t, fx, "pc_primary_custom"))
	requireBit(t, "pc_secondary_custom", conjS.CollisionProbability.PC, jsonAt(t, fx, "pc_secondary_custom"))

	findV2, err := FindTCAConjunctionsV2(requestOptionsTCAP1, requestOptionsTCAP2, requestOptionsTCAS1, requestOptionsTCAS2, start, end, nil, primaryCustom)
	if err != nil {
		t.Fatal(err)
	}
	wantFind := jsonAt(t, fx, "find_v2_pcs").([]any)
	if len(findV2) != len(wantFind) {
		t.Fatalf("FindTCAConjunctionsV2 len = %d, want %d", len(findV2), len(wantFind))
	}
	for i := range findV2 {
		requireBit(t, "find_v2_pc", findV2[i].CollisionProbability.PC, wantFind[i])
	}

	screenV2, err := ScreenTCAConjunctionsFromTLECatalogV2(
		requestOptionsTCAP1, requestOptionsTCAP2,
		[]TCATLEPair{{Line1: requestOptionsTCAS1, Line2: requestOptionsTCAS2}},
		start, end, 1.0e9, nil, secondaryCustom,
	)
	if err != nil {
		t.Fatal(err)
	}
	wantScreen := jsonAt(t, fx, "screen_v2_pcs").([]any)
	if len(screenV2) != len(wantScreen) {
		t.Fatalf("ScreenTCAConjunctionsFromTLECatalogV2 len = %d, want %d", len(screenV2), len(wantScreen))
	}
	for i := range screenV2 {
		requireBit(t, "screen_v2_pc", screenV2[i].Conjunction.CollisionProbability.PC, wantScreen[i])
	}

	// Propagated covariance V2 with RTN process noise.
	propOpts, err := DefaultTCAPropagatedCovariancePCOptionsV2()
	if err != nil || propOpts.ProcessNoise == nil || propOpts.ProcessNoise.Kind != ProcessNoiseNone {
		t.Fatalf("DefaultTCAPropagatedCovariancePCOptionsV2 = (%+v, %v)", propOpts, err)
	}
	var c6 [6][6]float64
	for i := 0; i < 6; i++ {
		c6[i][i] = 1.0e-2
	}
	propOpts.HardBodyRadiusKm = 0.02
	propOpts.Method = PCMethodFosterEqualArea
	propOpts.PrimaryCovariance0 = c6
	propOpts.SecondaryCovariance0 = c6
	propOpts.ForceModel = PropagationForceModelTwoBodyJ2
	propOpts.Integrator = PropagationIntegratorDP54
	propOpts.AbsTol = 1e-9
	propOpts.RelTol = 1e-9
	propOpts.InitialStepSeconds = 1.0
	propOpts.MinStepSeconds = 1e-3
	propOpts.MaxStepSeconds = 60.0
	propOpts.MaxSteps = 100_000

	resNone, err := FindTCAConjunctionsWithPropagatedCovarianceFromTLEs(requestOptionsTCAP1, requestOptionsTCAP2, requestOptionsTCAS1, requestOptionsTCAS2, start, end, nil, propOpts)
	if err != nil {
		t.Fatal(err)
	}
	wantNone := jsonAt(t, fx, "prop_none_pcs").([]any)
	for i := range resNone {
		requireBit(t, "prop_none_pc", resNone[i].CollisionProbability.PC, wantNone[i])
	}

	propNoisy := propOpts
	propNoisy.ProcessNoise = &ProcessNoise{
		Kind:            ProcessNoiseRTNAccelerationPSD,
		RadialKm2S3:     1.0e-11,
		TransverseKm2S3: 2.0e-11,
		NormalKm2S3:     3.0e-11,
	}
	resNoisy, err := FindTCAConjunctionsWithPropagatedCovarianceFromTLEs(requestOptionsTCAP1, requestOptionsTCAP2, requestOptionsTCAS1, requestOptionsTCAS2, start, end, nil, propNoisy)
	if err != nil {
		t.Fatal(err)
	}
	wantNoisy := jsonAt(t, fx, "prop_noisy_pcs").([]any)
	for i := range resNoisy {
		requireBit(t, "prop_noisy_pc", resNoisy[i].CollisionProbability.PC, wantNoisy[i])
	}
	if math.Float64bits(resNone[0].CollisionProbability.PC) == math.Float64bits(resNoisy[0].CollisionProbability.PC) {
		t.Fatal("RTN process noise did not change propagated-covariance Pc")
	}

	// Refusal paths: unknown PC method, unknown process noise kind, non-zero PSD with ProcessNoiseNone.
	badMethod := primaryCustom
	badMethod.Method = PCMethod(99)
	_, err = TCACollisionProbabilityV2(candidates[0], badMethod)
	requireStatusCode(t, "unknown PCMethod", err, StatusInvalidArgument)

	badNoiseKind := propOpts
	badNoiseKind.ProcessNoise = &ProcessNoise{Kind: ProcessNoiseKind(99)}
	_, err = FindTCAConjunctionsWithPropagatedCovarianceFromTLEs(requestOptionsTCAP1, requestOptionsTCAP2, requestOptionsTCAS1, requestOptionsTCAS2, start, end, nil, badNoiseKind)
	requireStatusCode(t, "unknown ProcessNoiseKind", err, StatusInvalidArgument)

	badNoiseNone := propOpts
	badNoiseNone.ProcessNoise = &ProcessNoise{Kind: ProcessNoiseNone, RadialKm2S3: 1e-12}
	_, err = FindTCAConjunctionsWithPropagatedCovarianceFromTLEs(requestOptionsTCAP1, requestOptionsTCAP2, requestOptionsTCAS1, requestOptionsTCAS2, start, end, nil, badNoiseNone)
	requireStatusCode(t, "non-zero PSD with ProcessNoiseNone", err, StatusInvalidArgument)
}

func TestOrbitFitV3GeometryThresholdsBitExact(t *testing.T) {
	fx := jsonAt(t, loadEngineFixture(t, "request_options.json"), "orbit_fit_v3")
	sp3 := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, "trimmed.sp3")))

	defOpts, err := OrbitFitOptionsV3Defaults()
	if err != nil || defOpts.GeometryThresholds == nil {
		t.Fatalf("OrbitFitOptionsV3Defaults = (%+v, %v)", defOpts, err)
	}
	trOpts, err := OrbitFitOptionsV3TrustRegion(TrustRegionSolveNalgebraLU)
	if err != nil || trOpts.GeometryThresholds == nil {
		t.Fatalf("OrbitFitOptionsV3TrustRegion = (%+v, %v)", trOpts, err)
	}
	if !defOpts.Equal(defOpts) || defOpts.Equal(trOpts) {
		t.Fatal("OrbitFitOptionsV2.Equal mismatch on V3 options")
	}

	repDef := orbitalResource[*OrbitFitReport](t)(FitSP3PreciseOrbitV2(sp3, "G08", &defOpts, PropagationEnvironment{}))
	fitsDef := orbitalResult[[]OrbitFitSolution](t)(repDef.Fits())

	tightOpts := defOpts
	tightOpts.GeometryThresholds = &GeometryQualityThresholds{CondCutoff: 1.0, GDOPCutoff: 0.1}
	if defOpts.Equal(tightOpts) {
		t.Fatal("OrbitFitOptionsV2.Equal ignored GeometryThresholds")
	}
	repTight := orbitalResource[*OrbitFitReport](t)(FitSP3PreciseOrbitV2(sp3, "G08", &tightOpts, PropagationEnvironment{}))
	fitsTight := orbitalResult[[]OrbitFitSolution](t)(repTight.Fits())

	tierNames := map[ObservabilityTier]string{
		ObservabilityRankDeficient:  "RankDeficient",
		ObservabilityZeroRedundancy: "ZeroRedundancy",
		ObservabilityWeak:           "Weak",
		ObservabilityNominal:        "Nominal",
	}
	if got, want := tierNames[fitsDef[0].GeometryQuality.Tier], jsonAt(t, fx, "default_tier").(string); got != want {
		t.Fatalf("default_tier = %q, want %q", got, want)
	}
	if got, want := tierNames[fitsTight[0].GeometryQuality.Tier], jsonAt(t, fx, "tight_tier").(string); got != want {
		t.Fatalf("tight_tier = %q, want %q", got, want)
	}
	requireBitVec3(t, "tight_pos", fitsTight[0].InitialState.PositionKm, jsonAt(t, fx, "tight_pos"))
	requireBitVec3(t, "tight_vel", fitsTight[0].InitialState.VelocityKmPerS, jsonAt(t, fx, "tight_vel"))
	requireBit(t, "tight_cond", fitsTight[0].GeometryQuality.ConditionNumber, jsonAt(t, fx, "tight_cond"))
	requireBit(t, "tight_gdop", fitsTight[0].GeometryQuality.GDOP, jsonAt(t, fx, "tight_gdop"))

	// Multi-satellite V3 route and validity V3 route.
	multiRep := orbitalResource[*OrbitFitReport](t)(FitSP3PreciseOrbits(sp3, []string{"G08"}, &tightOpts, PropagationEnvironment{}))
	multiFits := orbitalResult[[]OrbitFitSolution](t)(multiRep.Fits())
	if multiFits[0].GeometryQuality.Tier != fitsTight[0].GeometryQuality.Tier {
		t.Fatalf("FitSP3PreciseOrbits tier = %v, want %v", multiFits[0].GeometryQuality.Tier, fitsTight[0].GeometryQuality.Tier)
	}
	valRep, _, err := FitSP3PreciseOrbitWithValidity(sp3, "G08", &tightOpts, PropagationEnvironment{}, true)
	if err != nil {
		t.Fatal(err)
	}
	defer valRep.Close()
	valFits := orbitalResult[[]OrbitFitSolution](t)(valRep.Fits())
	if valFits[0].GeometryQuality.Tier != fitsTight[0].GeometryQuality.Tier {
		t.Fatalf("FitSP3PreciseOrbitWithValidity tier = %v, want %v", valFits[0].GeometryQuality.Tier, fitsTight[0].GeometryQuality.Tier)
	}

	// Refusal paths from C: non-positive and NaN geometry thresholds.
	for _, tc := range []struct {
		name string
		th   GeometryQualityThresholds
	}{
		{"negative_cond", GeometryQualityThresholds{CondCutoff: -1.0, GDOPCutoff: 10.0}},
		{"nan_gdop", GeometryQualityThresholds{CondCutoff: 10.0, GDOPCutoff: math.NaN()}},
	} {
		bad := defOpts
		th := tc.th
		bad.GeometryThresholds = &th
		_, err := FitSP3PreciseOrbitV2(sp3, "G08", &bad, PropagationEnvironment{})
		requireStatusCode(t, tc.name, err, StatusInvalidArgument)
	}

	// SP3OrbitEvents refuses GapFitOptions.Fit.GeometryThresholds when UseCustomFit is enabled,
	// and leaves inactive GapFit / Fit modes unchecked.
	gapOpts, err := DefaultSP3OrbitEventOptions()
	if err != nil {
		t.Fatal(err)
	}
	gapOpts.EnableGapFit = true
	gapOpts.GapFit.UseCustomFit = true
	for _, tc := range []struct {
		name string
		th   GeometryQualityThresholds
	}{
		{"sp3_events_invalid_thresholds", GeometryQualityThresholds{CondCutoff: -1.0, GDOPCutoff: math.NaN()}},
		{"sp3_events_valid_thresholds", GeometryQualityThresholds{CondCutoff: 1e6, GDOPCutoff: 100.0}},
	} {
		opts := gapOpts
		th := tc.th
		opts.GapFit.Fit = defOpts
		opts.GapFit.Fit.GeometryThresholds = &th
		_, err := SP3OrbitEvents([]*SP3{sp3}, &opts)
		st := requireStatusCode(t, tc.name, err, StatusInvalidArgument)
		if !strings.Contains(st.Detail, "GeometryThresholds") {
			t.Fatalf("%s: detail = %q, want GeometryThresholds", tc.name, st.Detail)
		}
	}
	inactiveCustom := gapOpts
	inactiveCustom.GapFit.UseCustomFit = false
	inactiveCustom.GapFit.Fit.GeometryThresholds = &GeometryQualityThresholds{CondCutoff: -1.0, GDOPCutoff: math.NaN()}
	if rep, err := SP3OrbitEvents([]*SP3{sp3}, &inactiveCustom); err != nil {
		t.Fatalf("SP3OrbitEvents with UseCustomFit=false refused inactive GeometryThresholds: %v", err)
	} else {
		_ = rep.Close()
	}
	inactiveGap := gapOpts
	inactiveGap.EnableGapFit = false
	inactiveGap.GapFit.Fit.GeometryThresholds = &GeometryQualityThresholds{CondCutoff: -1.0, GDOPCutoff: math.NaN()}
	if rep, err := SP3OrbitEvents([]*SP3{sp3}, &inactiveGap); err != nil {
		t.Fatalf("SP3OrbitEvents with EnableGapFit=false refused inactive GeometryThresholds: %v", err)
	} else {
		_ = rep.Close()
	}
}

func TestFusionFilterExtendedConfigBitExact(t *testing.T) {
	fx := jsonAt(t, loadEngineFixture(t, "request_options.json"), "fusion")
	pos0 := [3]float64{4_000_000.0, 3_000_000.0, 4_000_000.0}
	vel0 := [3]float64{10.0, -5.0, 2.0}
	att0 := [9]float64{1, 0, 0, 0, 1, 0, 0, 0, 1}
	nav0 := FusionNavState{PositionECEFM: pos0, VelocityECEFMPerS: vel0, AttitudeBodyToECEF: att0}
	diag15 := []float64{
		10, 10, 10, 1, 1, 1, 0.01, 0.01, 0.01, 1e-4, 1e-4, 1e-4, 1e-6, 1e-6, 1e-6,
	}
	imuSpec := orbitalResult[FusionIMUSpec](t)(FusionIMUPreset(FusionIMUMEMS))

	cfg, err := DefaultFusionFilterConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.IMUSpec = imuSpec
	cfg.IMUModel = &FusionIMUModel{
		BiasAccelMPerS2: [3]float64{0.05, -0.02, 0.01},
		BiasGyroRadPerS: [3]float64{0.001, -0.002, 0.0005},
		AccelScaleMisalignment: [9]float64{
			0.002, 0.0001, -0.0001,
			-0.0001, -0.001, 0.0002,
			0.0002, -0.0002, 0.0015,
		},
		GyroScaleMisalignment: [9]float64{
			0.001, 0, 0,
			0, -0.001, 0,
			0, 0, 0.002,
		},
	}
	dcm := [9]float64{0, -1, 0, 1, 0, 0, 0, 0, 1}
	cfg.IMUToBodyDCM = &dcm
	cfg.Mechanization = &FusionMechanizationConfig{ConingCorrection: FusionConingCorrectionOff}
	cfg.LooseLeverArmBodyM = [3]float64{0.5, -0.25, 0.3}
	cfg.LooseFixStatusWeighting = &FusionFixStatusWeighting{
		SingleSigmaMultiplier: 2.0,
		FloatSigmaMultiplier:  1.5,
		FixedSigmaMultiplier:  0.75,
	}
	cfg.LoosePredictionAdaptation = &FusionYangPredictionAdaptiveFactor{
		Threshold:              0.2,
		OutlierGateProbability: 0.99,
	}
	cfg.LooseStationaryUpdates = &FusionStationaryUpdateConfig{
		Detector: FusionStationaryDetectorConfig{
			WindowLen:                       3,
			MaxSpecificForceNormErrorMPerS2: 0.25,
			MaxBodyRateWrtECEFNormRadPerS:   0.05,
		},
		ZeroVelocitySigmaMPerS:      0.02,
		ZeroAngularRateSigmaRadPerS: 0.002,
	}
	cfg.LooseNonHolonomic = &FusionNonHolonomicConstraintConfig{
		LateralVelocitySigmaMPerS:     0.1,
		VerticalVelocitySigmaMPerS:    0.1,
		MinSpeedMPerS:                 1.0,
		MaxBodyRateWrtECEFNormRadPerS: 0.5,
	}
	cfg.TightLeverArmBodyM = [3]float64{0.4, 0.1, -0.2}

	sample := FusionIMUSample{
		EpochJ2000S:         0.1,
		Kind:                FusionIMURate,
		SpecificForceMPerS2: [3]float64{0.1, -0.2, 9.8},
		AngularRateRadPerS:  [3]float64{0.01, -0.02, 0.03},
	}
	fix := FusionLooseMeasurement{
		EpochJ2000S:    0.1,
		PositionECEFM:  [3]float64{pos0[0] + 5.0, pos0[1] - 3.5, pos0[2] + 2.5},
		Covariance:     []float64{4, 0, 0, 0, 4, 0, 0, 0, 9},
		FixStatus:      FusionFixFloat,
		SatellitesUsed: 8,
		SolutionValid:  true,
	}

	ekf := orbitalResource[*FusionFilter](t)(NewFusionFilter(nav0, diag15, cfg))
	if err := ekf.Propagate(sample); err != nil {
		t.Fatal(err)
	}
	ekfUpd, err := ekf.UpdateLoose(fix)
	if err != nil {
		t.Fatal(err)
	}
	ekfState := orbitalResult[FusionState](t)(ekf.State())
	requireBitVec3(t, "ekf_pos", ekfState.PositionECEFM, jsonAt(t, fx, "ekf_pos"))
	requireBitVec3(t, "ekf_vel", ekfState.VelocityECEFMPerS, jsonAt(t, fx, "ekf_vel"))
	requireBit(t, "ekf_nis", ekfUpd.NIS, jsonAt(t, fx, "ekf_nis"))

	// Confirm LoosePredictionAdaptation alters UpdateLoose bits vs nil.
	noAdaptCfg := cfg
	noAdaptCfg.LoosePredictionAdaptation = nil
	ekfNoAdapt := orbitalResource[*FusionFilter](t)(NewFusionFilter(nav0, diag15, noAdaptCfg))
	if err := ekfNoAdapt.Propagate(sample); err != nil {
		t.Fatal(err)
	}
	noAdaptUpd, err := ekfNoAdapt.UpdateLoose(fix)
	if err != nil {
		t.Fatal(err)
	}
	noAdaptState := orbitalResult[FusionState](t)(ekfNoAdapt.State())
	if noAdaptState.PositionECEFM == ekfState.PositionECEFM && math.Float64bits(noAdaptUpd.NIS) == math.Float64bits(ekfUpd.NIS) {
		t.Fatal("LoosePredictionAdaptation did not change UpdateLoose output bits")
	}

	// Non-holonomic constraint update on the moving EKF state.
	nhcUpd, nhcPresent, err := ekf.UpdateNonHolonomic()
	if err != nil {
		t.Fatal(err)
	}
	if !nhcPresent || !nhcUpd.Applied {
		t.Fatalf("UpdateNonHolonomic = (present=%v, applied=%v), want true/true", nhcPresent, nhcUpd.Applied)
	}
	nhcState := orbitalResult[FusionState](t)(ekf.State())
	requireBitVec3(t, "nhc_pos", nhcState.PositionECEFM, jsonAt(t, fx, "nhc_pos"))
	requireBitVec3(t, "nhc_vel", nhcState.VelocityECEFMPerS, jsonAt(t, fx, "nhc_vel"))
	requireBit(t, "nhc_nis", nhcUpd.NIS, jsonAt(t, fx, "nhc_nis"))

	noNHCCfg := cfg
	noNHCCfg.LooseNonHolonomic = nil
	ekfNoNHC := orbitalResource[*FusionFilter](t)(NewFusionFilter(nav0, diag15, noNHCCfg))
	if err := ekfNoNHC.Propagate(sample); err != nil {
		t.Fatal(err)
	}
	if _, err := ekfNoNHC.UpdateLoose(fix); err != nil {
		t.Fatal(err)
	}
	if _, present, err := ekfNoNHC.UpdateNonHolonomic(); err != nil || present {
		t.Fatalf("UpdateNonHolonomic with nil config = (present=%v, err=%v), want false/nil", present, err)
	}

	// Stationary update over WindowLen = 3 stationary IMU samples.
	statNav0 := FusionNavState{
		PositionECEFM:      [3]float64{6_378_137.0, 0.0, 0.0},
		VelocityECEFMPerS:  [3]float64{0.05, -0.04, 0.03},
		AttitudeBodyToECEF: att0,
	}
	statCfg, err := DefaultFusionFilterConfig()
	if err != nil {
		t.Fatal(err)
	}
	statCfg.IMUSpec = imuSpec
	statCfg.LooseStationaryUpdates = cfg.LooseStationaryUpdates
	statSamples := []FusionIMUSample{
		{EpochJ2000S: 0.1, Kind: FusionIMURate, SpecificForceMPerS2: [3]float64{9.78, 0, 0}, AngularRateRadPerS: [3]float64{0.001, -0.0005, 0.0002}},
		{EpochJ2000S: 0.2, Kind: FusionIMURate, SpecificForceMPerS2: [3]float64{9.78, 0, 0}, AngularRateRadPerS: [3]float64{0.001, -0.0005, 0.0002}},
		{EpochJ2000S: 0.3, Kind: FusionIMURate, SpecificForceMPerS2: [3]float64{9.78, 0, 0}, AngularRateRadPerS: [3]float64{0.001, -0.0005, 0.0002}},
	}
	statFilter := orbitalResource[*FusionFilter](t)(NewFusionFilter(statNav0, diag15, statCfg))
	if err := statFilter.Propagate(statSamples[0]); err != nil {
		t.Fatal(err)
	}
	if err := statFilter.Propagate(statSamples[1]); err != nil {
		t.Fatal(err)
	}
	if _, present, err := statFilter.UpdateStationary(); err != nil || present {
		t.Fatalf("UpdateStationary before WindowLen = (present=%v, err=%v), want false/nil", present, err)
	}
	if err := statFilter.Propagate(statSamples[2]); err != nil {
		t.Fatal(err)
	}
	statUpd, statPresent, err := statFilter.UpdateStationary()
	if err != nil {
		t.Fatal(err)
	}
	if !statPresent || !statUpd.Applied {
		t.Fatalf("UpdateStationary = (present=%v, applied=%v), want true/true", statPresent, statUpd.Applied)
	}
	statState := orbitalResult[FusionState](t)(statFilter.State())
	requireBitVec3(t, "stationary_pos", statState.PositionECEFM, jsonAt(t, fx, "stationary_pos"))
	requireBitVec3(t, "stationary_vel", statState.VelocityECEFMPerS, jsonAt(t, fx, "stationary_vel"))
	requireBitVec3(t, "stationary_gyro_bias", statState.GyroBiasRadPerS, jsonAt(t, fx, "stationary_gyro_bias"))
	requireBit(t, "stationary_nis", statUpd.NIS, jsonAt(t, fx, "stationary_nis"))

	noStatCfg := statCfg
	noStatCfg.LooseStationaryUpdates = nil
	noStatFilter := orbitalResource[*FusionFilter](t)(NewFusionFilter(statNav0, diag15, noStatCfg))
	for _, s := range statSamples {
		if err := noStatFilter.Propagate(s); err != nil {
			t.Fatal(err)
		}
	}
	if _, present, err := noStatFilter.UpdateStationary(); err != nil || present {
		t.Fatalf("UpdateStationary with nil config = (present=%v, err=%v), want false/nil", present, err)
	}

	// Tight-coupled SP3 update exercising TightLeverArmBodyM.
	sp3 := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, "trimmed.sp3")))
	tightEpochS := jsonFloat(t, jsonAt(t, fx, "tight_epoch"))
	tightNav0 := FusionNavState{
		EpochJ2000S:        tightEpochS,
		PositionECEFM:      [3]float64{4_484_537.56180868, 550_328.016017378, 4_487_719.615357698},
		VelocityECEFMPerS:  vel0,
		AttitudeBodyToECEF: att0,
	}
	rawTightObs := jsonAt(t, fx, "tight_obs").([]any)
	tightObs := make([]FusionTightObservation, len(rawTightObs))
	for i, row := range rawTightObs {
		tightObs[i] = FusionTightObservation{
			SatelliteID:  jsonAt(t, row, "sat").(string),
			PseudorangeM: jsonFloat(t, jsonAt(t, row, "pseudorange_m")),
			SigmaM:       jsonFloat(t, jsonAt(t, row, "sigma_m")),
		}
	}
	tightEpoch := FusionTightEpoch{EpochJ2000S: tightEpochS, Observations: tightObs}

	tightCfg, err := DefaultFusionFilterConfig()
	if err != nil {
		t.Fatal(err)
	}
	tightCfg.IMUSpec = imuSpec
	tightCfg.TightLeverArmBodyM = [3]float64{0.4, 0.1, -0.2}
	tightFilter := orbitalResource[*FusionFilter](t)(NewFusionFilter(tightNav0, diag15, tightCfg))
	tightUpd, _, err := tightFilter.UpdateTightSP3(tightEpoch, sp3, nil, FusionTightDirect)
	if err != nil {
		t.Fatal(err)
	}
	if !tightUpd.Applied {
		t.Fatal("UpdateTightSP3 did not apply")
	}
	tightState := orbitalResult[FusionState](t)(tightFilter.State())
	requireBitVec3(t, "tight_pos", tightState.PositionECEFM, jsonAt(t, fx, "tight_pos"))
	requireBitVec3(t, "tight_vel", tightState.VelocityECEFMPerS, jsonAt(t, fx, "tight_vel"))
	requireBit(t, "tight_clock_bias_m", tightState.TightClockBiasM, jsonAt(t, fx, "tight_clock_bias_m"))
	requireBit(t, "tight_nis", tightUpd.NIS, jsonAt(t, fx, "tight_nis"))

	tightZeroCfg := tightCfg
	tightZeroCfg.TightLeverArmBodyM = [3]float64{}
	tightZeroFilter := orbitalResource[*FusionFilter](t)(NewFusionFilter(tightNav0, diag15, tightZeroCfg))
	tightZeroUpd, _, err := tightZeroFilter.UpdateTightSP3(tightEpoch, sp3, nil, FusionTightDirect)
	if err != nil {
		t.Fatal(err)
	}
	tightZeroState := orbitalResult[FusionState](t)(tightZeroFilter.State())
	if tightZeroState.PositionECEFM == tightState.PositionECEFM && math.Float64bits(tightZeroUpd.NIS) == math.Float64bits(tightUpd.NIS) {
		t.Fatal("TightLeverArmBodyM did not change UpdateTightSP3 output bits")
	}

	ukfCfg, err := DefaultFusionFilterConfig()
	if err != nil {
		t.Fatal(err)
	}
	ukfCfg.IMUSpec = imuSpec
	ukfCfg.FilterKind = FusionUKF
	ukfCfg.LooseLeverArmBodyM = [3]float64{0.5, -0.25, 0.3}
	ukfCfg.UKFTransform = &FusionUKFTransform{Alpha: 0.1, Beta: 2.5, Kappa: 1.0}
	ukf := orbitalResource[*FusionFilter](t)(NewFusionFilter(nav0, diag15, ukfCfg))
	if err := ukf.Propagate(sample); err != nil {
		t.Fatal(err)
	}
	ukfUpd, err := ukf.UpdateLoose(fix)
	if err != nil {
		t.Fatal(err)
	}
	ukfState := orbitalResult[FusionState](t)(ukf.State())
	requireBitVec3(t, "ukf_pos", ukfState.PositionECEFM, jsonAt(t, fx, "ukf_pos"))
	requireBitVec3(t, "ukf_vel", ukfState.VelocityECEFMPerS, jsonAt(t, fx, "ukf_vel"))
	requireBit(t, "ukf_nis", ukfUpd.NIS, jsonAt(t, fx, "ukf_nis"))

	// Refusal paths from C/core + negative WindowLen guard.
	badDCM := [9]float64{2, 0, 0, 0, 1, 0, 0, 0, 1}
	badCfg := cfg
	badCfg.IMUToBodyDCM = &badDCM
	_, err = NewFusionFilter(nav0, diag15, badCfg)
	requireStatusCode(t, "non-orthonormal IMUToBodyDCM", err, StatusInvalidArgument)

	badEKFWithUKF := cfg
	badEKFWithUKF.UKFTransform = &FusionUKFTransform{Alpha: 0.1, Beta: 2.0, Kappa: 0.0}
	_, err = NewFusionFilter(nav0, diag15, badEKFWithUKF)
	requireStatusCode(t, "UKFTransform on EKF", err, StatusInvalidArgument)

	badUKFWithAdapt := ukfCfg
	badUKFWithAdapt.LoosePredictionAdaptation = cfg.LoosePredictionAdaptation
	_, err = NewFusionFilter(nav0, diag15, badUKFWithAdapt)
	requireStatusCode(t, "LoosePredictionAdaptation on UKF", err, StatusInvalidArgument)

	badConing := cfg
	badConing.Mechanization = &FusionMechanizationConfig{ConingCorrection: FusionConingCorrection(99)}
	_, err = NewFusionFilter(nav0, diag15, badConing)
	requireStatusCode(t, "invalid ConingCorrection", err, StatusInvalidArgument)

	badWindow := cfg
	statCopy := *cfg.LooseStationaryUpdates
	statCopy.Detector.WindowLen = -1
	badWindow.LooseStationaryUpdates = &statCopy
	_, err = NewFusionFilter(nav0, diag15, badWindow)
	requireStatusCode(t, "negative WindowLen", err, StatusInvalidArgument)

	badNHC := cfg
	nhcCopy := *cfg.LooseNonHolonomic
	nhcCopy.LateralVelocitySigmaMPerS = -0.1
	badNHC.LooseNonHolonomic = &nhcCopy
	_, err = NewFusionFilter(nav0, diag15, badNHC)
	requireStatusCode(t, "negative LooseNonHolonomic lateral sigma", err, StatusInvalidArgument)

	badTightLever := cfg
	badTightLever.TightLeverArmBodyM = [3]float64{math.NaN(), 0, 0}
	_, err = NewFusionFilter(nav0, diag15, badTightLever)
	requireStatusCode(t, "NaN TightLeverArmBodyM", err, StatusInvalidArgument)
}

func TestSP3MergeVerifyContinuityBitExact(t *testing.T) {
	fx := jsonAt(t, loadEngineFixture(t, "request_options.json"), "sp3_merge_continuity")
	sp3 := orbitalResource[*SP3](t)(LoadSP3(readPositioningFixture(t, "trimmed.sp3")))

	opts, err := NewSP3MergeOptions()
	if err != nil {
		t.Fatal(err)
	}
	opts.MinAgree = 1
	opts.VerifyContinuity = &SP3ContinuityPolicy{
		SpeedBoundKind:      SP3SpeedBoundExplicit,
		ExplicitMaxSpeedMPS: 1500.0,
	}
	combined, report, err := MergeSP3([]*SP3{sp3}, &opts)
	if err != nil {
		t.Fatal(err)
	}
	defer combined.Close()
	defer report.Close()

	raw, err := report.ContinuityJSON()
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Attested         bool  `json:"attested"`
		PairsChecked     int64 `json:"pairs_checked"`
		ResidualsChecked int64 `json:"residuals_checked"`
		ResidualsSkipped int64 `json:"residuals_skipped"`
		Defects          []struct {
			Kind           string  `json:"kind"`
			Satellite      string  `json:"satellite"`
			FromJ2000S     float64 `json:"from_j2000_s"`
			ToJ2000S       float64 `json:"to_j2000_s"`
			IntervalS      float64 `json:"interval_s"`
			DisplacementM  float64 `json:"displacement_m"`
			ImpliedSpeedMS float64 `json:"implied_speed_m_s"`
			BoundMS        float64 `json:"bound_m_s"`
		} `json:"defects"`
		Violations []json.RawMessage `json:"violations"`
	}
	if err := json.Unmarshal([]byte(raw), &got); err != nil {
		t.Fatalf("unmarshal ContinuityJSON: %v (%s)", err, raw)
	}
	if got.Attested != jsonAt(t, fx, "attested").(bool) {
		t.Fatalf("attested = %v, want %v", got.Attested, jsonAt(t, fx, "attested"))
	}
	if got.PairsChecked != jsonInt(t, jsonAt(t, fx, "pairs_checked")) {
		t.Fatalf("pairs_checked = %d, want %d", got.PairsChecked, jsonInt(t, jsonAt(t, fx, "pairs_checked")))
	}
	if got.ResidualsChecked != jsonInt(t, jsonAt(t, fx, "residuals_checked")) {
		t.Fatalf("residuals_checked = %d", got.ResidualsChecked)
	}
	if got.ResidualsSkipped != jsonInt(t, jsonAt(t, fx, "residuals_skipped")) {
		t.Fatalf("residuals_skipped = %d", got.ResidualsSkipped)
	}
	if int64(len(got.Defects)) != jsonInt(t, jsonAt(t, fx, "defects_count")) {
		t.Fatalf("defects_count = %d", len(got.Defects))
	}
	if int64(len(got.Violations)) != jsonInt(t, jsonAt(t, fx, "violations_count")) {
		t.Fatalf("violations_count = %d", len(got.Violations))
	}
	first := jsonAt(t, fx, "first_speed_defect")
	found := false
	for _, d := range got.Defects {
		if d.Kind == "speed_bound" {
			if d.Satellite != jsonAt(t, first, "sat").(string) {
				t.Fatalf("first speed defect sat = %q, want %q", d.Satellite, jsonAt(t, first, "sat"))
			}
			requireBit(t, "speed.from", d.FromJ2000S, jsonAt(t, first, "from_j2000_s"))
			requireBit(t, "speed.to", d.ToJ2000S, jsonAt(t, first, "to_j2000_s"))
			requireBit(t, "speed.interval", d.IntervalS, jsonAt(t, first, "interval_s"))
			requireBit(t, "speed.displacement", d.DisplacementM, jsonAt(t, first, "displacement_m"))
			requireBit(t, "speed.implied", d.ImpliedSpeedMS, jsonAt(t, first, "implied_speed_m_s"))
			requireBit(t, "speed.bound", d.BoundMS, jsonAt(t, first, "bound_m_s"))
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected at least one speed_bound continuity defect")
	}

	// Refusal: non-positive explicit speed bound.
	badOpts := opts
	badOpts.VerifyContinuity = &SP3ContinuityPolicy{
		SpeedBoundKind:      SP3SpeedBoundExplicit,
		ExplicitMaxSpeedMPS: -5.0,
	}
	_, _, err = MergeSP3([]*SP3{sp3}, &badOpts)
	requireStatusCode(t, "negative explicit max speed", err, StatusInvalidArgument)
}

func TestSpaceWeatherPolicyTableDragDecayAndOrbitParameterFitBitExact(t *testing.T) {
	fx := jsonAt(t, loadEngineFixture(t, "request_options.json"), "space_weather_policy")
	strictTable := orbitalResource[*SpaceWeatherTable](t)(ParseSpaceWeatherCSV([]byte(requestOptionsSWCSV)))
	epochS := jsonFloat(t, jsonAt(t, fx, "epoch_s"))

	defPol, err := strictTable.Policy()
	if err != nil {
		t.Fatal(err)
	}
	wantDef, err := DefaultSpaceWeatherPolicy()
	if err != nil || defPol != wantDef {
		t.Fatalf("default table Policy = (%+v, %v), want %+v", defPol, err, wantDef)
	}

	lenient, err := LenientSpaceWeatherPolicy()
	if err != nil {
		t.Fatal(err)
	}
	lenientTable := orbitalResource[*SpaceWeatherTable](t)(strictTable.WithPolicy(&lenient))
	gotPol, err := lenientTable.Policy()
	if err != nil || gotPol != lenient {
		t.Fatalf("lenient table Policy = (%+v, %v), want %+v", gotPol, err, lenient)
	}

	// Strict table rejects monthly-predicted epoch; lenient table succeeds with exact engine bits.
	if _, err := strictTable.SampleAt(epochS); err == nil {
		t.Fatal("strict table accepted monthly-predicted epoch")
	}
	sample, err := lenientTable.SampleAt(epochS)
	if err != nil {
		t.Fatal(err)
	}
	requireBit(t, "sample_f107", sample.Weather.F107, jsonAt(t, fx, "sample_f107"))
	requireBit(t, "sample_f107a", sample.Weather.F107A, jsonAt(t, fx, "sample_f107a"))
	requireBit(t, "sample_ap", sample.Weather.Ap, jsonAt(t, fx, "sample_ap"))

	sw, err := lenientTable.SpaceWeatherAt(epochS)
	if err != nil {
		t.Fatal(err)
	}
	requireBit(t, "sw_f107", sw.F107, jsonAt(t, fx, "sample_f107"))
	if _, err := lenientTable.APArrayAt(epochS); err != nil {
		t.Fatalf("lenientTable.APArrayAt: %v", err)
	}

	// SourcedDragForce via WithPolicy handle and explicit NewSourcedDragForceWithPolicy.
	dragState := CartesianState{
		EpochTDBSeconds: epochS,
		PositionKm:      [3]float64{6778.137, 0, 0},
		VelocityKmPerS:  [3]float64{0, 7.6686, 0},
	}
	dragWithPol := orbitalResource[*SourcedDragForce](t)(NewSourcedDragForceWithPolicy(0.02, 100.0, strictTable, &lenient))
	dragAttached := orbitalResource[*SourcedDragForce](t)(NewSourcedDragForce(0.02, 100.0, lenientTable))
	accel1, err := dragWithPol.Acceleration(dragState, nil)
	if err != nil {
		t.Fatal(err)
	}
	accel2, err := dragAttached.Acceleration(dragState, nil)
	if err != nil {
		t.Fatal(err)
	}
	requireBitVec3(t, "drag_accel_explicit", accel1, jsonAt(t, fx, "drag_accel"))
	requireBitVec3(t, "drag_accel_attached", accel2, jsonAt(t, fx, "drag_accel"))

	// Decay estimation via both explicit policy functions and attached-policy table.
	decayState := CartesianState{
		EpochTDBSeconds: epochS,
		PositionKm:      [3]float64{6528.137, 0, 0},
		VelocityKmPerS:  [3]float64{0, 7.814, 0},
	}
	decayCfg, err := DefaultDecayConfig()
	if err != nil {
		t.Fatal(err)
	}
	decayCfg.ForceModel = PropagationForceModelTwoBody
	decayCfg.Drag = DragParameters{BCFactorM2PerKg: 0.02, CutoffAltitudeKm: 100.0, Weather: SpaceWeather{F107: 150, F107A: 150, Ap: 15}}
	decayCfg.ScanStepS = 30.0
	decayCfg.MaxDurationS = 86_400.0

	est1, err := EstimateDecayWithSpaceWeatherTableAndPolicy(decayState, decayCfg, strictTable, &lenient)
	if err != nil {
		t.Fatal(err)
	}
	est2, err := EstimateDecayWithSourcePolicyAndContext(decayState, decayCfg, strictTable, &lenient, nil)
	if err != nil {
		t.Fatal(err)
	}
	est3, err := EstimateDecayWithSpaceWeatherTable(decayState, decayCfg, lenientTable)
	if err != nil {
		t.Fatal(err)
	}
	for label, est := range map[string]DecayEstimate{"explicit": est1, "explicit_ctx": est2, "attached": est3} {
		requireBit(t, label+".time", est.TimeToDecayS, jsonAt(t, fx, "decay_time_s"))
		requireBit(t, label+".alt", est.ReentryAltitudeKm, jsonAt(t, fx, "decay_alt_km"))
		requireBitVec3(t, label+".pos", est.ReentryState.PositionKm, jsonAt(t, fx, "decay_pos_km"))
	}
	if _, err := EstimateDecayWithSpaceWeatherTable(decayState, decayCfg, strictTable); err == nil {
		t.Fatal("strict table decay unexpectedly succeeded on monthly-predicted epoch")
	}

	// OrbitParameterFitOptions using policy-attached SpaceWeatherTable.
	rawObs := jsonAt(t, fx, "fit_obs").([]any)
	samples := make([]InertialPositionSample, len(rawObs))
	for i, item := range rawObs {
		ts := int64(jsonFloat(t, jsonAt(t, item, "t_s")))
		samples[i] = InertialPositionSample{
			Epoch: ClockEpoch{Scale: TDB, Representation: RINEXClockInstantNanos, NanosLow: uint64(ts) * 1_000_000_000},
			PositionGCRFM: [3]float64{
				jsonFloat(t, jsonAt(t, item, "pos_m", 0)),
				jsonFloat(t, jsonAt(t, item, "pos_m", 1)),
				jsonFloat(t, jsonAt(t, item, "pos_m", 2)),
			},
		}
	}
	fitDrag := DragParameters{BCFactorM2PerKg: 0.025, CutoffAltitudeKm: 100.0, Weather: SpaceWeather{F107: 150, F107A: 150, Ap: 15}}
	fitOpts := DefaultOrbitParameterFitOptions()
	fitOpts.ForceModel = PropagationForceModelTwoBody
	fitOpts.Drag = &fitDrag
	fitOpts.SpaceWeather = lenientTable
	fitOpts.IntegratorOptions.MaxSteps = 50_000
	seed := CartesianState{
		EpochTDBSeconds: epochS,
		PositionKm:      [3]float64{6678.137 + 0.01, -0.005, 0.003},
		VelocityKmPerS:  [3]float64{0.0001, 7.7258 - 0.00005, -0.0001},
	}
	fit := orbitalResource[*OrbitParameterFit](t)(FitInertialOrbitParameters(samples, "G01", &seed, fitOpts))
	summary := orbitalResult[OrbitParameterFitSummary](t)(fit.Summary())
	requireBitVec3(t, "fit_pos_km", summary.InitialState.PositionKm, jsonAt(t, fx, "fit_pos_km"))
	requireBitVec3(t, "fit_vel_km_s", summary.InitialState.VelocityKmPerS, jsonAt(t, fx, "fit_vel_km_s"))

	strictFitOpts := fitOpts
	strictFitOpts.SpaceWeather = strictTable
	if _, err := FitInertialOrbitParameters(samples, "G01", &seed, strictFitOpts); err == nil {
		t.Fatal("FitInertialOrbitParameters unexpectedly succeeded with strict table on monthly-predicted epoch")
	}

	// Closed handle checks.
	var nilTable *SpaceWeatherTable
	if _, err := nilTable.WithPolicy(&lenient); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil WithPolicy = %v, want ErrClosed", err)
	}
	if _, err := nilTable.Policy(); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil Policy = %v, want ErrClosed", err)
	}
	if _, err := EstimateDecayWithSpaceWeatherTableAndPolicy(decayState, decayCfg, nilTable, &lenient); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil EstimateDecayWithSpaceWeatherTableAndPolicy = %v, want ErrClosed", err)
	}
	if _, err := EstimateDecayWithSourcePolicyAndContext(decayState, decayCfg, nilTable, &lenient, nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("nil EstimateDecayWithSourcePolicyAndContext = %v, want ErrClosed", err)
	}
}

func TestModernNavAccessorsAndWriterOnInvalidOrbitElements(t *testing.T) {
	records, err := ParseRINEXNavModernRecords(readModernNav(t, "beidou.rnx"))
	if err != nil || len(records) == 0 {
		t.Fatalf("ParseRINEXNavModernRecords = (%d, %v)", len(records), err)
	}
	badOrbit := records[0]
	badOrbit.Elements.SqrtA = -1.0
	badOrbit.Elements.E = 1.5

	// Accessors and RINEX writers accept non-positive SqrtA / out-of-range eccentricity
	// instead of rejecting via Validate.
	if _, err := badOrbit.IsUsable(); err != nil {
		t.Fatalf("IsUsable failed on bad orbit: %v", err)
	}
	if _, _, err := badOrbit.DeltaAM(); err != nil {
		t.Fatalf("DeltaAM failed on bad orbit: %v", err)
	}
	if _, _, err := badOrbit.Issue(); err != nil {
		t.Fatalf("Issue failed on bad orbit: %v", err)
	}
	if _, _, err := badOrbit.ValidityLimitS(); err != nil {
		t.Fatalf("ValidityLimitS failed on bad orbit: %v", err)
	}
	if _, _, err := badOrbit.TransmissionTimeSOW(); err != nil {
		t.Fatalf("TransmissionTimeSOW failed on bad orbit: %v", err)
	}
	if _, err := badOrbit.BeiDouCodeDelayS(BeiDouSPPSignalB1CData); err != nil {
		t.Fatalf("BeiDouCodeDelayS failed on bad orbit: %v", err)
	}
	if _, err := badOrbit.ToRINEX(); err != nil {
		t.Fatalf("ToRINEX failed on bad orbit: %v", err)
	}
	if _, err := EncodeRINEXNavV4Modern([]ModernBroadcastRecord{badOrbit}); err != nil {
		t.Fatalf("EncodeRINEXNavV4Modern failed on bad orbit: %v", err)
	}

	// Validate, Evaluate, and BroadcastEphemerisFromModernRecords still refuse the invalid orbit.
	if err := badOrbit.Validate(); err == nil {
		t.Fatal("Validate accepted negative SqrtA")
	}
	if _, err := badOrbit.Evaluate(0, 0); err == nil {
		t.Fatal("Evaluate accepted negative SqrtA")
	}
	if _, err := BroadcastEphemerisFromModernRecords([]ModernBroadcastRecord{badOrbit}); err == nil {
		t.Fatal("BroadcastEphemerisFromModernRecords accepted negative SqrtA")
	}

	// Out-of-range D19.12 exponent reports not_representable.
	unrep := records[0]
	unrep.Clock.AF0 = 1e120
	_, err = unrep.ToRINEX()
	st := requireStatusCode(t, "ToRINEX not_representable", err, StatusInvalidArgument)
	if st.Engine == nil || st.Engine.Family != EngineErrorFamilyRINEXNav || !strings.Contains(st.Engine.Kind, "not_representable") {
		t.Fatalf("ToRINEX out-of-range engine error = %+v, want rinex_nav/not_representable", st.Engine)
	}
}
