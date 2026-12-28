//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func loadTestSP3AndNav(t *testing.T) (*SP3, *BroadcastEphemeris, *RINEXObservation) {
	t.Helper()
	sp3Bytes, err := os.ReadFile(filepath.Join("testdata", "rtk", "GBM0MGXRAP_20201770000_01D_05M_ORB_120epoch.sp3"))
	if err != nil {
		t.Fatal(err)
	}
	sp3, err := LoadSP3(sp3Bytes)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sp3.Close() })

	navBytes, err := os.ReadFile(filepath.Join("testdata", "nav", "ESBC00DNK_R_20201770000_01D_MN.rnx"))
	if err != nil {
		t.Fatal(err)
	}
	nav, err := ParseBroadcastEphemeris(navBytes)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = nav.Close() })
	selectAsRTKLIB(t, nav)

	obsBytes, err := os.ReadFile(filepath.Join("testdata", "obs", "ESBC00DNK_R_20201770000_01D_30S_MO_trim.rnx"))
	if err != nil {
		t.Fatal(err)
	}
	obs, err := ParseRINEXObservation(obsBytes)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = obs.Close() })
	return sp3, nav, obs
}

func assertBitEqualPositionOptionalClock(t *testing.T, label string, got, want EphemerisPositionOptionalClock) {
	t.Helper()
	if got.HasState != want.HasState || got.HasClock != want.HasClock || got.Degraded != want.Degraded {
		t.Fatalf("%s flags = %+v, want %+v", label, got, want)
	}
	for i := 0; i < 3; i++ {
		if math.Float64bits(got.PositionECEFM[i]) != math.Float64bits(want.PositionECEFM[i]) {
			t.Fatalf("%s pos[%d] = %.17g (%x), want %.17g (%x)", label, i, got.PositionECEFM[i], math.Float64bits(got.PositionECEFM[i]), want.PositionECEFM[i], math.Float64bits(want.PositionECEFM[i]))
		}
	}
	if math.Float64bits(got.ClockS) != math.Float64bits(want.ClockS) {
		t.Fatalf("%s clock = %.17g (%x), want %.17g (%x)", label, got.ClockS, math.Float64bits(got.ClockS), want.ClockS, math.Float64bits(want.ClockS))
	}
}

func TestEphemerisSourceOptionalClockAllSources(t *testing.T) {
	sp3, nav, _ := loadTestSP3AndNav(t)
	// 2020-06-25 01:00:00 GPST, midpoint of the 24-epoch 5-minute SP3 fixture.
	epoch := 646318800.0
	sat := "G08"

	sp3Direct, err := sp3.PositionOptionalClockSelectedAtJ2000S(sat, epoch, epoch)
	if err != nil {
		t.Fatal(err)
	}
	if !sp3Direct.HasState || !sp3Direct.HasClock {
		t.Fatalf("expected SP3 state and clock, got %+v", sp3Direct)
	}
	wantSP3Pos := [3]uint64{0xc1639ec89a1cac0a, 0x416808d5f94fdf3b, 0x4173fbf9afd70a3b}
	for i := 0; i < 3; i++ {
		if got := math.Float64bits(sp3Direct.PositionECEFM[i]); got != wantSP3Pos[i] {
			t.Fatalf("SP3 pos[%d] bits = 0x%016x, want 0x%016x", i, got, wantSP3Pos[i])
		}
	}
	if got := math.Float64bits(sp3Direct.ClockS); got != 0xbf044b4ce3e353ed {
		t.Fatalf("SP3 clock bits = 0x%016x, want 0xbf044b4ce3e353ed", got)
	}
	sp3Poly, err := EphemerisSourceFromSP3(sp3).PositionOptionalClockSelectedAtJ2000S(sat, epoch, epoch)
	if err != nil {
		t.Fatal(err)
	}
	assertBitEqualPositionOptionalClock(t, "SP3 poly vs direct", sp3Poly, sp3Direct)

	navDirect, err := nav.PositionOptionalClockSelectedAtJ2000S(sat, epoch, epoch)
	if err != nil {
		t.Fatal(err)
	}
	if !navDirect.HasState || !navDirect.HasClock {
		t.Fatalf("expected broadcast state and clock, got %+v", navDirect)
	}
	navPoly, err := EphemerisSourceFromBroadcast(nav).PositionOptionalClockSelectedAtJ2000S(sat, epoch, epoch)
	if err != nil {
		t.Fatal(err)
	}
	assertBitEqualPositionOptionalClock(t, "Broadcast poly vs direct", navPoly, navDirect)

	interp, err := BuildPreciseEphemerisInterpolantFromSP3(sp3)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = interp.Close() })
	interpDirect, err := interp.PositionOptionalClockSelectedAtJ2000S(sat, epoch, epoch)
	if err != nil {
		t.Fatal(err)
	}
	interpPoly, err := EphemerisSourceFromPreciseInterpolant(interp).PositionOptionalClockSelectedAtJ2000S(sat, epoch, epoch)
	if err != nil {
		t.Fatal(err)
	}
	assertBitEqualPositionOptionalClock(t, "Interpolant poly vs direct", interpPoly, interpDirect)
	assertBitEqualPositionOptionalClock(t, "Interpolant vs SP3", interpDirect, sp3Direct)

	artBytes, _, err := sp3.ArtifactBytes()
	if err != nil {
		t.Fatal(err)
	}
	art, _, err := OpenPreciseInterpolantArtifact(artBytes)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = art.Close() })
	artDirect, err := art.PositionOptionalClockSelectedAtJ2000S(sat, epoch, epoch)
	if err != nil {
		t.Fatal(err)
	}
	artPoly, err := EphemerisSourceFromPreciseArtifact(art).PositionOptionalClockSelectedAtJ2000S(sat, epoch, epoch)
	if err != nil {
		t.Fatal(err)
	}
	assertBitEqualPositionOptionalClock(t, "Artifact poly vs direct", artPoly, artDirect)
	assertBitEqualPositionOptionalClock(t, "Artifact vs SP3", artDirect, sp3Direct)

	sbasStore, err := NewSBASCorrectionStore()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sbasStore.Close() })
	sbasDirect, err := sbasStore.PositionOptionalClockSelectedAtJ2000S(nav, "S20", SBASMixedAugmentation, sat, epoch, epoch)
	if err != nil {
		t.Fatal(err)
	}
	sbasPoly, err := EphemerisSourceFromSBAS(nav, sbasStore, "S20", SBASMixedAugmentation).PositionOptionalClockSelectedAtJ2000S(sat, epoch, epoch)
	if err != nil {
		t.Fatal(err)
	}
	assertBitEqualPositionOptionalClock(t, "SBAS poly vs direct", sbasPoly, sbasDirect)

	ssrStore, err := NewSSRCorrectionStore(SSRReferencePointAntennaPhaseCenter)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ssrStore.Close() })
	ssrDirect, err := ssrStore.PositionOptionalClockSelectedAtJ2000S(nav, sat, epoch, epoch, 60.0, SSRFallbackToBroadcast, false, 0, SSRCorrectionSizeLenient)
	if err != nil {
		t.Fatal(err)
	}
	ssrPoly, err := EphemerisSourceFromSSR(nav, ssrStore, 60.0, SSRFallbackToBroadcast, false, 0, SSRCorrectionSizeLenient).PositionOptionalClockSelectedAtJ2000S(sat, epoch, epoch)
	if err != nil {
		t.Fatal(err)
	}
	assertBitEqualPositionOptionalClock(t, "SSR poly vs direct", ssrPoly, ssrDirect)
}

func TestSBASIonoGridSPPV3FDEV2AndRAIMForSolution(t *testing.T) {
	sp3, nav, obs := loadTestSP3AndNav(t)

	rinexOpts, err := RINEXSPPOptionsInit()
	if err != nil {
		t.Fatal(err)
	}
	rinexOpts.Ionosphere = true
	rinexOpts.Troposphere = true
	inputs, err := SPPInputsFromRINEXObs(obs, nav, &rinexOpts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = inputs.Close() })
	v2, err := inputs.EpochInputs(0)
	if err != nil {
		t.Fatal(err)
	}

	// Build a covering SBAS ionospheric grid with a real non-zero reference
	// epoch t0_j2000_s and verify epoch preservation + bit-exact SPP/FDE
	// match against the engine (and difference from t0_j2000_s == 0).
	igpEpochS := v2.Base.TRxJ2000S - 60.0
	var igpsNonZero []SBASIGPV2
	var igpsZero []SBASIGPV2
	for _, lat := range []float64{40.0, 45.0, 50.0, 55.0, 60.0, 65.0, 75.0} {
		for _, lon := range []float64{-20.0, -10.0, -5.0, 0.0, 5.0, 10.0, 15.0, 20.0, 30.0, 40.0} {
			baseIGP := SBASIGP{LatitudeDeg: lat, LongitudeDeg: lon, VerticalDelayM: 2.5, HasGIVEVariance: true, GIVEVarianceM2: 0.25}
			igpsNonZero = append(igpsNonZero, SBASIGPV2{Base: baseIGP, T0J2000S: igpEpochS})
			igpsZero = append(igpsZero, SBASIGPV2{Base: baseIGP, T0J2000S: 0.0})
		}
	}
	grid, err := NewSBASIonoGrid(3, igpsNonZero)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = grid.Close() })
	gridZero, err := NewSBASIonoGrid(3, igpsZero)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = gridZero.Close() })

	iodi, err := grid.IODI()
	if err != nil || iodi != 3 {
		t.Fatalf("IODI = %d, %v", iodi, err)
	}
	gotIGPs, err := grid.IGPs()
	if err != nil || len(gotIGPs) != len(igpsNonZero) {
		t.Fatalf("IGPs len = %d, want %d (err=%v)", len(gotIGPs), len(igpsNonZero), err)
	}
	for i, row := range gotIGPs {
		if math.Float64bits(row.T0J2000S) != math.Float64bits(igpEpochS) {
			t.Fatalf("IGPs[%d].T0J2000S bits = 0x%016x, want 0x%016x", i, math.Float64bits(row.T0J2000S), math.Float64bits(igpEpochS))
		}
	}
	delayM, ok, err := grid.SlantDelayM(Geodetic{LatitudeRad: 55.47 * math.Pi / 180.0, LongitudeRad: 8.45 * math.Pi / 180.0, HeightM: 50.0}, 75.0*math.Pi/180.0, 0.0, 1575.42e6)
	if err != nil || !ok || delayM <= 0 {
		t.Fatalf("SlantDelayM = (%v, %v, %v)", delayM, ok, err)
	}

	sbasStore, err := NewSBASCorrectionStore()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sbasStore.Close() })
	if storeGrid, present, err := sbasStore.IonoGrid("S20"); err != nil || present || storeGrid != nil {
		t.Fatalf("empty SBAS store IonoGrid = (%v, %v, %v)", storeGrid, present, err)
	}

	assertPosBits := func(label string, pos [3]float64, want [3]uint64) {
		t.Helper()
		for i := 0; i < 3; i++ {
			if got := math.Float64bits(pos[i]); got != want[i] {
				t.Fatalf("%s pos[%d] bits = 0x%016x, want 0x%016x", label, i, got, want[i])
			}
		}
	}

	// Pin bit-exact SBAS non-zero t0_j2000_s SPP + FDE vs zero t0_j2000_s.
	v3SBAS, err := SPPInputsV3Init()
	if err != nil {
		t.Fatal(err)
	}
	v3SBAS.Base = v2
	v3SBAS.Base.Models.TroposphereModel = TroposphereRTKLIB
	for _, each := range []*SBASIonoGrid{grid, gridZero} {
		if err := each.SetVarianceModel(SBASIonoVarianceRTKLIBAgeScaled); err != nil {
			t.Fatal(err)
		}
	}
	v3SBAS.Base.Base.KlobucharAlpha, v3SBAS.Base.Base.KlobucharBeta = [4]float64{}, [4]float64{}
	v3SBAS.SBASIono = grid
	sbasSPPH, err := SolveSPPV3(EphemerisSourceFromBroadcast(nav), v3SBAS)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sbasSPPH.Close() })
	sbasSPP, err := sbasSPPH.Solution()
	if err != nil {
		t.Fatal(err)
	}
	wantSBASNonZero := [3]uint64{0x414b544b628458d3, 0x412040db0f6c7dde, 0x4153f61c7937b532}
	wantSBASZero := [3]uint64{0x414b544b6de65b61, 0x412040db1c1d2f68, 0x4153f61c5c7ea019}
	assertPosBits("SolveSPPV3(SBAS t0!=0)", sbasSPP.PositionM, wantSBASNonZero)

	v3SBASZero := v3SBAS
	v3SBASZero.SBASIono = gridZero
	sbasZeroH, err := SolveSPPV3(EphemerisSourceFromBroadcast(nav), v3SBASZero)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sbasZeroH.Close() })
	sbasZeroSol, err := sbasZeroH.Solution()
	if err != nil {
		t.Fatal(err)
	}
	assertPosBits("SolveSPPV3(SBAS t0==0)", sbasZeroSol.PositionM, wantSBASZero)
	if math.Float64bits(sbasSPP.PositionM[0]) == math.Float64bits(sbasZeroSol.PositionM[0]) {
		t.Fatal("non-zero t0_j2000_s must change SBAS SPP position relative to t0=0")
	}

	fdeOpts, err := DefaultFDEOptions()
	if err != nil {
		t.Fatal(err)
	}
	sbasFDEH, err := SolveFDEBroadcastV2(nav, v3SBAS, fdeOpts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sbasFDEH.Close() })
	sbasFDESol, err := sbasFDEH.Solution()
	if err != nil {
		t.Fatal(err)
	}
	assertPosBits("SolveFDEBroadcastV2(SBAS t0!=0)", sbasFDESol.PositionM, wantSBASNonZero)

	// Pin PseudorangeCodeIonosphereFree vs PseudorangeCodeSingleFrequency bit-for-bit,
	// and verify unknown PseudorangeCode is rejected with StatusInvalidArgument.
	v3SF, err := SPPInputsV3Init()
	if err != nil {
		t.Fatal(err)
	}
	v3SF.Base = v2
	v3SF.Base.Models.TroposphereModel = TroposphereRTKLIB
	if v3SF.PseudorangeCode != PseudorangeCodeSingleFrequency {
		t.Fatalf("default PseudorangeCode = %v, want SingleFrequency", v3SF.PseudorangeCode)
	}
	sfSPPH, err := SolveSPPV3(EphemerisSourceFromBroadcast(nav), v3SF)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sfSPPH.Close() })
	sfSol, err := sfSPPH.Solution()
	if err != nil {
		t.Fatal(err)
	}
	wantPRSF := [3]uint64{0x414b544c13d2fb64, 0x412040dbd3833268, 0x4153f61cd54b3c76}
	wantPRIF := [3]uint64{0x414b544b5fa4c1b4, 0x412040db12831afe, 0x4153f61f7edfe642}
	assertPosBits("SolveSPPV3(SingleFrequency)", sfSol.PositionM, wantPRSF)

	// The combination has no ionosphere delay left.
	v3IF := v3SF
	v3IF.PseudorangeCode = PseudorangeCodeIonosphereFree
	_, err = SolveSPPV3(EphemerisSourceFromBroadcast(nav), v3IF)
	requireStatusCode(t, "ionosphere-free code with the ionosphere", err, StatusInvalidArgument)
	v3IF.Base = withoutIonosphere(v3IF.Base)
	ifSPPH, err := SolveSPPV3(EphemerisSourceFromBroadcast(nav), v3IF)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ifSPPH.Close() })
	ifSol, err := ifSPPH.Solution()
	if err != nil {
		t.Fatal(err)
	}
	assertPosBits("SolveSPPV3(IonosphereFree)", ifSol.PositionM, wantPRIF)
	if math.Float64bits(ifSol.PositionM[0]) == math.Float64bits(sfSol.PositionM[0]) {
		t.Fatal("PseudorangeCodeIonosphereFree must change broadcast SPP position")
	}

	ifFDEH, err := SolveFDEBroadcastV2(nav, v3IF, fdeOpts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ifFDEH.Close() })
	ifFDESol, err := ifFDEH.Solution()
	if err != nil {
		t.Fatal(err)
	}
	assertPosBits("SolveFDEBroadcastV2(IonosphereFree)", ifFDESol.PositionM, wantPRIF)

	ifPolyFDEH, err := SolveFDEWithSource(EphemerisSourceFromBroadcast(nav), v3IF, fdeOpts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ifPolyFDEH.Close() })
	ifPolyFDESol, err := ifPolyFDEH.Solution()
	if err != nil {
		t.Fatal(err)
	}
	assertPosBits("SolveFDEWithSource(IonosphereFree)", ifPolyFDESol.PositionM, wantPRIF)

	// Base.Base.PseudorangeCode applies when PseudorangeCode is single-frequency;
	// two different non-zero codes are refused.
	v3InnerIF := v3SF
	v3InnerIF.Base = withoutIonosphere(v3InnerIF.Base)
	v3InnerIF.Base.Base.PseudorangeCode = PseudorangeCodeIonosphereFree
	innerIFH, err := SolveSPPV3(EphemerisSourceFromBroadcast(nav), v3InnerIF)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = innerIFH.Close() })
	innerIFSol, err := innerIFH.Solution()
	if err != nil {
		t.Fatal(err)
	}
	assertPosBits("SolveSPPV3(Base.Base IonosphereFree)", innerIFSol.PositionM, wantPRIF)
	v3BothIF := v3InnerIF
	v3BothIF.PseudorangeCode = PseudorangeCodeIonosphereFree
	bothIFH, err := SolveSPPV3(EphemerisSourceFromBroadcast(nav), v3BothIF)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = bothIFH.Close() })
	bothIFSol, err := bothIFH.Solution()
	if err != nil {
		t.Fatal(err)
	}
	assertPosBits("SolveSPPV3(both IonosphereFree)", bothIFSol.PositionM, wantPRIF)
	v3Conflict := v3InnerIF
	v3Conflict.PseudorangeCode = PseudorangeCode(99)
	if _, err := SolveSPPV3(EphemerisSourceFromBroadcast(nav), v3Conflict); err == nil {
		t.Fatal("expected a refusal of conflicting pseudorange codes")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument || !strings.Contains(statusErr.Detail, "conflicting pseudorange codes") {
			t.Fatalf("conflicting PseudorangeCode err = %v, want StatusInvalidArgument", err)
		}
	}

	v3BadCode := v3SF
	v3BadCode.PseudorangeCode = PseudorangeCode(99)
	if _, err := SolveSPPV3(EphemerisSourceFromBroadcast(nav), v3BadCode); err == nil {
		t.Fatal("expected error for unknown PseudorangeCode(99)")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument {
			t.Fatalf("unknown PseudorangeCode err = %v, want StatusInvalidArgument", err)
		}
	}

	// The engine values of the same solve, with the default troposphere model.
	var withFile [3]uint64
	for i := range withFile {
		text := jsonAt(t, loadEngineFixture(t, "request_options.json"), "rinex_epoch_inputs_v3", "full", "position", i).(string)
		withFile[i] = orbitalResult[uint64](t)(strconv.ParseUint(text, 16, 64))
	}

	// Pin SPPInputsV3.Models overriding non-zero Base.Models back to zero-value defaults.
	v3Models := v3SF
	v3Models.Base.Models = SPPModelOptions{QZSSClock: QZSSClockSeparate, TroposphereModel: TroposphereSaastamoinenNiell}
	v3Models.Models = nil
	v3Models.Base.Base.PressureHPA, v3Models.Base.Base.TemperatureK, v3Models.Base.Base.RelativeHumidity = 1013.25, 288.15, 0.5
	snSPPH, err := SolveSPPV3(EphemerisSourceFromBroadcast(nav), v3Models)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = snSPPH.Close() })
	snSol, err := snSPPH.Solution()
	if err != nil {
		t.Fatal(err)
	}
	wantModelSN := withFile
	assertPosBits("SolveSPPV3(Base.Models=SaastamoinenNiell, Models=nil)", snSol.PositionM, wantModelSN)

	defaultModels := SPPModelOptions{QZSSClock: QZSSClockGPS, TroposphereModel: TroposphereRTKLIB}
	v3Models.Models = &defaultModels
	v3Models.Base.Base.PressureHPA, v3Models.Base.Base.TemperatureK, v3Models.Base.Base.RelativeHumidity = 0, 0, 0 // not read by the RTKLIB model
	overrideSPPH, err := SolveSPPV3(EphemerisSourceFromBroadcast(nav), v3Models)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = overrideSPPH.Close() })
	overrideSol, err := overrideSPPH.Solution()
	if err != nil {
		t.Fatal(err)
	}
	assertPosBits("SolveSPPV3(Models=&defaultModels overriding Base.Models)", overrideSol.PositionM, wantPRSF)

	v3, err := SPPInputsV3Init()
	if err != nil {
		t.Fatal(err)
	}
	v3.Base = v2
	v3.SBASIono = grid
	// The grid corrects every satellite: other coefficients beside it are refused.
	_, err = SolveSPPV3(EphemerisSourceFromBroadcast(nav), v3)
	requireInvalidArgumentNaming(t, "Klobuchar beside a grid", err, "klobuchar_alpha")
	v3.Base.Base.KlobucharAlpha, v3.Base.Base.KlobucharBeta = [4]float64{}, [4]float64{}
	for name, change := range map[string]func(*SPPInputsV3){
		"beidou_klobuchar": func(v *SPPInputsV3) { v.Base.BeidouKlobucharAlpha = [4]float64{1.1e-8, 2.2e-8, -5.9e-8, 0.0} },
		"galileo_nequick":  func(v *SPPInputsV3) { v.GalileoNeQuick = GalileoNeQuickCoeffs{AI0: 42.5, AI1: 0.12, AI2: -0.002} },
	} {
		beside := v3
		change(&beside)
		_, err = SolveSPPV3(EphemerisSourceFromBroadcast(nav), beside)
		requireInvalidArgumentNaming(t, name+" beside a grid", err, name)
	}

	solHandle, err := SolveSPPV3(EphemerisSourceFromBroadcast(nav), v3)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = solHandle.Close() })
	sol, err := solHandle.Solution()
	if err != nil {
		t.Fatal(err)
	}
	if !sol.Metadata.Converged || sol.UsedSatelliteCount < 4 {
		t.Fatalf("SolveSPPV3 unexpected solution: %+v", sol.Metadata)
	}

	raimDirect, err := solHandle.RAIM(fdeOpts)
	if err != nil {
		t.Fatal(err)
	}
	raimFunc, err := RAIMForSolution(solHandle, fdeOpts)
	if err != nil {
		t.Fatal(err)
	}
	if raimDirect != raimFunc || !raimDirect.Testable {
		t.Fatalf("RAIMForSolution mismatch: %+v vs %+v", raimDirect, raimFunc)
	}

	// Inject an outlier so FDE V2 and WithSource perform identical exclusion bit for bit.
	v3Fault := v3
	v3Fault.Base.Base.Observations = append([]SPPObservation(nil), v3.Base.Base.Observations...)
	v3Fault.Base.Base.Observations[0].PseudorangeM += 250.0
	fdeBcast, err := SolveFDEBroadcastV2(nav, v3Fault, fdeOpts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = fdeBcast.Close() })
	fdePoly, err := SolveFDEWithSource(EphemerisSourceFromBroadcast(nav), v3Fault, fdeOpts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = fdePoly.Close() })
	bSol, err := fdeBcast.Solution()
	if err != nil {
		t.Fatal(err)
	}
	pSol, err := fdePoly.Solution()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if math.Float64bits(bSol.PositionM[i]) != math.Float64bits(pSol.PositionM[i]) {
			t.Fatalf("FDE V2 vs WithSource pos[%d] mismatch", i)
		}
	}

	// Exercise SP3 FDE V2 and robust FDE V2 / WithSource paths on clean SP3 observations.
	trimmedBytes, err := os.ReadFile(filepath.Join("testdata", "trimmed.sp3"))
	if err != nil {
		t.Fatal(err)
	}
	trimmedSP3, err := LoadSP3(trimmedBytes)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = trimmedSP3.Close() })
	v3SP3, err := SPPInputsV3Init()
	if err != nil {
		t.Fatal(err)
	}
	v3SP3.Base.Base = SPPConfig{
		Observations: []SPPObservation{
			{SatelliteID: "G08", PseudorangeM: 23825519.8},
			{SatelliteID: "G10", PseudorangeM: 22717690.1},
			{SatelliteID: "G16", PseudorangeM: 20478653.4},
			{SatelliteID: "G18", PseudorangeM: 21768335.2},
			{SatelliteID: "G20", PseudorangeM: 21248327.7},
			{SatelliteID: "G21", PseudorangeM: 20808709.8},
		},
		TRxJ2000S:       646272000.0,
		TRxSecondOfDayS: 43200.0,
		DayOfYear:       176.5,
		InitialGuess:    [4]float64{4.5e6, 0.5e6, 4.5e6, 0},
		WithGeodetic:    true,
	}
	fdeSP3, err := SolveFDEV2(trimmedSP3, v3SP3, fdeOpts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = fdeSP3.Close() })

	robust := SPPRobustConfig{HuberK: 1.5, ScaleFloorM: 1.0, MaxOuter: 5, OuterToleranceM: 1e-3}
	v3NoSBAS := v3
	v3NoSBAS.SBASIono = nil
	rfdeBcast, err := SolveRobustFDEBroadcastV2(nav, v3NoSBAS, robust, fdeOpts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = rfdeBcast.Close() })
	rfdePoly, err := SolveRobustFDEWithSource(EphemerisSourceFromBroadcast(nav), v3NoSBAS, robust, fdeOpts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = rfdePoly.Close() })
	rfdeSP3, err := SolveRobustFDEV2(trimmedSP3, v3SP3, robust, fdeOpts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = rfdeSP3.Close() })
	rfdeSP3Poly, err := SolveRobustFDEWithSource(EphemerisSourceFromSP3(trimmedSP3), v3SP3, robust, fdeOpts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = rfdeSP3Poly.Close() })
	rbSol, err := rfdeBcast.Solution()
	if err != nil {
		t.Fatal(err)
	}
	rpSol, err := rfdePoly.Solution()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if math.Float64bits(rbSol.PositionM[i]) != math.Float64bits(rpSol.PositionM[i]) {
			t.Fatalf("Robust FDE V2 vs WithSource pos[%d] mismatch", i)
		}
	}
	rsSol, err := rfdeSP3.Solution()
	if err != nil {
		t.Fatal(err)
	}
	rspSol, err := rfdeSP3Poly.Solution()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if math.Float64bits(rsSol.PositionM[i]) != math.Float64bits(rspSol.PositionM[i]) {
			t.Fatalf("Robust SP3 FDE V2 vs WithSource pos[%d] mismatch", i)
		}
	}

	// All six FDE V2/source entry points apply the limits of Base.Policy and
	// refuse its coarse search.
	v3MaxGDOP := v3NoSBAS
	v3MaxGDOP.Base.Policy.UseValidationOptions = true
	v3MaxGDOP.Base.Policy.Validation.HasMaxGDOP = true
	v3MaxGDOP.Base.Policy.Validation.MaxGDOP = 0.01

	v3SP3MaxGDOP := v3SP3
	v3SP3MaxGDOP.Base.Policy.UseValidationOptions = true
	v3SP3MaxGDOP.Base.Policy.Validation.HasMaxGDOP = true
	v3SP3MaxGDOP.Base.Policy.Validation.MaxGDOP = 0.01
	limits := orbitalResult[SolutionValidationOptions](t)(SolutionValidationOptionsInit())
	limits.HasMaxGDOP, limits.MaxGDOP = true, 0.01
	v3MaxGDOP.Base.Policy.Validation, v3SP3MaxGDOP.Base.Policy.Validation = limits, limits

	maxGDOPCases := []struct {
		name string
		call func() error
	}{
		{"SolveFDEV2", func() error { _, err := SolveFDEV2(trimmedSP3, v3SP3MaxGDOP, fdeOpts); return err }},
		{"SolveFDEBroadcastV2", func() error { _, err := SolveFDEBroadcastV2(nav, v3MaxGDOP, fdeOpts); return err }},
		{"SolveFDEWithSource", func() error {
			_, err := SolveFDEWithSource(EphemerisSourceFromBroadcast(nav), v3MaxGDOP, fdeOpts)
			return err
		}},
		{"SolveRobustFDEV2", func() error { _, err := SolveRobustFDEV2(trimmedSP3, v3SP3MaxGDOP, robust, fdeOpts); return err }},
		{"SolveRobustFDEBroadcastV2", func() error { _, err := SolveRobustFDEBroadcastV2(nav, v3MaxGDOP, robust, fdeOpts); return err }},
		{"SolveRobustFDEWithSource", func() error {
			_, err := SolveRobustFDEWithSource(EphemerisSourceFromBroadcast(nav), v3MaxGDOP, robust, fdeOpts)
			return err
		}},
	}
	for _, tc := range maxGDOPCases {
		err := tc.call()
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusSolve {
			t.Fatalf("%s(max_gdop) = %v, want StatusSolve", tc.name, err)
		}
		assertFDEGDOPRefusal(t, err)
	}
	v3MaxGDOP.Base.Policy = SPPSolvePolicy{CoarseSearchEnabled: true, CoarseSearchSeeds: 4}
	v3SP3MaxGDOP.Base.Policy = v3MaxGDOP.Base.Policy
	for _, tc := range maxGDOPCases {
		if err := tc.call(); err != nil {
			t.Errorf("%s coarse search: %v", tc.name, err)
		}
	}
	_ = sp3
}

func TestGeometryQualityClassifier(t *testing.T) {
	thresh := DefaultGeometryQualityThresholds()
	if thresh.CondCutoff <= 0 || thresh.GDOPCutoff <= 0 {
		t.Fatalf("unexpected default thresholds: %+v", thresh)
	}
	qNom, err := ClassifyGeometryQuality(4, 4, 3, 5.0, 2.0, false, &thresh)
	if err != nil {
		t.Fatal(err)
	}
	if qNom.Tier != ObservabilityNominal || !qNom.RAIMCheckable || !qNom.CovarianceValidated {
		t.Fatalf("unexpected nominal quality: %+v", qNom)
	}
	qDefault, err := ClassifyGeometryQuality(4, 4, 3, 5.0, 2.0, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if qDefault != qNom {
		t.Fatalf("nil thresholds differed from defaults: %+v vs %+v", qDefault, qNom)
	}
	qRankDef, err := ClassifyGeometryQuality(3, 4, 2, 5.0, 2.0, true, &thresh)
	if err != nil {
		t.Fatal(err)
	}
	if qRankDef.Tier != ObservabilityRankDeficient {
		t.Fatalf("expected rank-deficient tier, got %+v", qRankDef)
	}
}

func TestRINEXObsSPPWithSourceAndPPPAutoInitWithSource(t *testing.T) {
	sp3, nav, obs := loadTestSP3AndNav(t)
	sp3Ctx := EphemerisSourceFromSP3(sp3).WithRINEXBroadcastContext(nav)

	inputs, err := SPPInputsFromRINEXObsWithSource(obs, sp3Ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = inputs.Close() })
	count, err := inputs.Count()
	if err != nil || count == 0 {
		t.Fatalf("RINEX inputs count = %d, %v", count, err)
	}

	opts, err := RINEXSPPOptionsInit()
	if err != nil {
		t.Fatal(err)
	}
	opts.Models = SPPModelOptions{QZSSClock: QZSSClockSeparate, TroposphereModel: TroposphereSaastamoinenNiell}
	inputsModels, err := SPPInputsFromRINEXObsWithSource(obs, sp3Ctx, &opts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = inputsModels.Close() })

	sols, err := SolveSPPFromRINEXObsWithSource(sp3Ctx, obs, nil, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sols.Close() })
	solCount, err := sols.Count()
	if err != nil || solCount != count {
		t.Fatalf("RINEX solutions count = %d, want %d (err=%v)", solCount, count, err)
	}

	solsModels, err := SolveSPPFromRINEXObsWithSource(sp3Ctx, obs, &opts, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = solsModels.Close() })

	// Polymorphic RINEX OBS SPP V2 with GalileoNeQuickG vs GalileoGPSKlobuchar bit-for-bit.
	baseV2Opts, err := RINEXSPPOptionsInit()
	if err != nil {
		t.Fatal(err)
	}
	baseV2Opts.Models.TroposphereModel = TroposphereRTKLIB
	neqOpts := baseV2Opts.WithGalileoIonosphere(GalileoNeQuickG)
	klobOpts := baseV2Opts.WithGalileoIonosphere(GalileoGPSKlobuchar)

	neqInputs, err := SPPInputsFromRINEXObsWithSourceV2(obs, sp3Ctx, &neqOpts)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = neqInputs.Close() })
	if nCount, err := neqInputs.Count(); err != nil || nCount != count {
		t.Fatalf("SPPInputsFromRINEXObsWithSourceV2 count = %d, want %d (err=%v)", nCount, count, err)
	}
	if _, present, err := neqInputs.GalileoNeQuick(0); err != nil || !present {
		t.Fatalf("SPPInputsFromRINEXObsWithSourceV2 GalileoNeQuick(0) present=%v err=%v", present, err)
	}

	neqSols, err := SolveSPPFromRINEXObsWithSourceV2(sp3Ctx, obs, &neqOpts, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = neqSols.Close() })
	klobSols, err := SolveSPPFromRINEXObsWithSourceV2(sp3Ctx, obs, &klobOpts, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = klobSols.Close() })
	neqSolH, err := neqSols.Solution(0)
	if err != nil {
		t.Fatalf("neqSols.Solution(0): %v", err)
	}
	t.Cleanup(func() { _ = neqSolH.Close() })
	neqEp0, err := neqSolH.Solution()
	if err != nil {
		t.Fatalf("neqSolH.Solution(): %v", err)
	}
	klobSolH, err := klobSols.Solution(0)
	if err != nil {
		t.Fatalf("klobSols.Solution(0): %v", err)
	}
	t.Cleanup(func() { _ = klobSolH.Close() })
	klobEp0, err := klobSolH.Solution()
	if err != nil {
		t.Fatalf("klobSolH.Solution(): %v", err)
	}
	wantNeq := [3]uint64{0x414b544a3eddb488, 0x412040dd17baf81f, 0x4153f61e94f08bf6}
	wantKlob := [3]uint64{0x414b5449cb1fd0a2, 0x412040dccf802ffb, 0x4153f61ea74d13cb}
	for i := 0; i < 3; i++ {
		if got := math.Float64bits(neqEp0.PositionM[i]); got != wantNeq[i] {
			t.Fatalf("RINEX V2 NeQuick pos[%d] bits = 0x%016x, want 0x%016x", i, got, wantNeq[i])
		}
		if got := math.Float64bits(klobEp0.PositionM[i]); got != wantKlob[i] {
			t.Fatalf("RINEX V2 Klobuchar pos[%d] bits = 0x%016x, want 0x%016x", i, got, wantKlob[i])
		}
	}
	if math.Float64bits(neqEp0.PositionM[0]) == math.Float64bits(klobEp0.PositionM[0]) {
		t.Fatal("GalileoNeQuickG must differ from GalileoGPSKlobuchar on Galileo-bearing fixture")
	}
	badGalileo := baseV2Opts.WithGalileoIonosphere(GalileoIonosphereModel(99))
	if _, err := SPPInputsFromRINEXObsWithSourceV2(obs, sp3Ctx, &badGalileo); err == nil {
		t.Fatal("expected error for invalid GalileoIonosphereModel(99)")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument {
			t.Fatalf("invalid GalileoIonosphereModel err = %v, want StatusInvalidArgument", err)
		}
	}

	// PPP auto-init with polymorphic sources (SP3 vs PreciseEphemerisInterpolant) bit-for-bit.
	pppSP3, floatCfg, fixedCfg, auto := pppFixture(t)
	floatCfg.InitialState = PPPFloatState{}
	interp, err := BuildPreciseEphemerisInterpolantFromSP3(pppSP3)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = interp.Close() })

	directFloat, err := SolvePPPAutoInitFloat(pppSP3, floatCfg, auto)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = directFloat.Close() })
	polyFloat, err := SolvePPPAutoInitFloatWithSource(EphemerisSourceFromPreciseInterpolant(interp), floatCfg, auto)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = polyFloat.Close() })
	directPos, err := directFloat.Position()
	if err != nil {
		t.Fatal(err)
	}
	polyPos, err := polyFloat.Position()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if math.Float64bits(directPos[i]) != math.Float64bits(polyPos[i]) {
			t.Fatalf("PPP auto-init float pos[%d] mismatch: %.17g vs %.17g", i, directPos[i], polyPos[i])
		}
	}

	stratFloat, err := SolvePPPAutoInitFloatWithSourceAndStrategy(EphemerisSourceFromSP3(pppSP3), floatCfg, auto, PPPAutoInitCanonical)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = stratFloat.Close() })

	directFixed, err := SolvePPPAutoInitFixed(pppSP3, floatCfg, fixedCfg, auto)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = directFixed.Close() })
	polyFixed, err := SolvePPPAutoInitFixedWithSource(EphemerisSourceFromPreciseInterpolant(interp), floatCfg, fixedCfg, auto)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = polyFixed.Close() })
	dfPos, err := directFixed.Position()
	if err != nil {
		t.Fatal(err)
	}
	pfPos, err := polyFixed.Position()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if math.Float64bits(dfPos[i]) != math.Float64bits(pfPos[i]) {
			t.Fatalf("PPP auto-init fixed pos[%d] mismatch: %.17g vs %.17g", i, dfPos[i], pfPos[i])
		}
	}

	stratFixed, err := SolvePPPAutoInitFixedWithSourceAndStrategy(EphemerisSourceFromSP3(pppSP3), floatCfg, fixedCfg, auto, PPPAutoInitCanonical)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = stratFixed.Close() })
}

func TestSolveWideLaneFixedRTKArcStaticAndSequential(t *testing.T) {
	epochs := syntheticRTKDualArcEpochs(t)
	base := [3]float64{4_000_000, 1_000_000, 4_500_000}

	cfg, err := DefaultRTKWideLaneFixedArcConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.WideLane.BaseM = base
	cfg.WideLane.Options = RTKWideLaneOptions{MinEpochs: 1, ToleranceCycles: 0.5}
	cfg.IonosphereFree.BaseM = base
	cfg.IonosphereFree.InitialBaselineM = [3]float64{1, -1, 2}
	cfg.StaticConfig.Arc.BaseM = base
	cfg.StaticConfig.Arc.InitialBaselineM = [3]float64{1, -1, 2}
	cfg.SequentialConfig.BaseM = base
	cfg.SequentialConfig.InitialBaselineM = [3]float64{1, -1, 2}

	// Each branch takes only its own configuration.
	sequential := cfg.SequentialConfig

	// Static branch (V1 epochs).
	cfg.SolveBranch, cfg.SequentialConfig = RTKWideLaneFixedArcBranchStatic, RTKArcConfig{}
	staticSol, err := SolveWideLaneFixedRTKArc(epochs, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = staticSol.Close() })
	branch, err := staticSol.Branch()
	if err != nil || branch != RTKWideLaneFixedArcBranchStatic {
		t.Fatalf("static branch = %v, %v", branch, err)
	}
	md, err := staticSol.Metadata()
	if err != nil || !md.WideLaneFixed || md.IntegerMethod != RTKWideLaneFixedArcMethodWideLaneNarrowLaneLambda {
		t.Fatalf("static metadata = %+v, %v", md, err)
	}
	wl, err := staticSol.WideLane()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = wl.Close() })
	ifSol, err := staticSol.IonosphereFree()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ifSol.Close() })
	stHandle, stOK, err := staticSol.Static()
	if err != nil || !stOK || stHandle == nil {
		t.Fatalf("Static() = (%v, %v, %v)", stHandle, stOK, err)
	}
	t.Cleanup(func() { _ = stHandle.Close() })
	if seqHandle, seqOK, err := staticSol.Sequential(); err != nil || seqOK || seqHandle != nil {
		t.Fatalf("Sequential() on static branch = (%v, %v, %v)", seqHandle, seqOK, err)
	}
	if _, err := staticSol.WideLaneCycles(); err != nil {
		t.Fatal(err)
	}
	if _, err := staticSol.DroppedCycleSlipSats(); err != nil {
		t.Fatal(err)
	}
	if _, err := staticSol.SplitCycleSlipArcs(); err != nil {
		t.Fatal(err)
	}

	// Sequential branch with V2 exact epochs.
	epochsV2 := append([]RTKDualFrequencyArcEpoch(nil), epochs...)
	exactEp, err := ExactEpochFromJ2000Seconds(646336800.0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = exactEp.Close() })
	epochsV2[0].PredictionEpoch = exactEp
	cfg.SolveBranch, cfg.StaticConfig, cfg.SequentialConfig = RTKWideLaneFixedArcBranchSequential, RTKStaticArcConfig{}, sequential
	seqSol, err := SolveWideLaneFixedRTKArc(epochsV2, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = seqSol.Close() })
	branch, err = seqSol.Branch()
	if err != nil || branch != RTKWideLaneFixedArcBranchSequential {
		t.Fatalf("sequential branch = %v, %v", branch, err)
	}
	md, err = seqSol.Metadata()
	if err != nil || md.IntegerMethod != RTKWideLaneFixedArcMethodWideLaneNarrowLaneSequential {
		t.Fatalf("sequential metadata = %+v, %v", md, err)
	}
	seqHandle, seqOK, err := seqSol.Sequential()
	if err != nil || !seqOK || seqHandle == nil {
		t.Fatalf("Sequential() = (%v, %v, %v)", seqHandle, seqOK, err)
	}
	t.Cleanup(func() { _ = seqHandle.Close() })
	if stHandle, stOK, err := seqSol.Static(); err != nil || stOK || stHandle != nil {
		t.Fatalf("Static() on sequential branch = (%v, %v, %v)", stHandle, stOK, err)
	}

	// Closed / zero handle checks.
	var closed RTKWideLaneFixedArcSolution
	if err := closed.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := closed.Branch(); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed Branch() = %v", err)
	}
}

// TestSolveWideLaneFixedRTKArcRefusesTheOtherBranch pins that each branch takes
// its own configuration and refuses values stated for the other one by name.
func TestSolveWideLaneFixedRTKArcRefusesTheOtherBranch(t *testing.T) {
	epochs := syntheticRTKDualArcEpochs(t)
	base := [3]float64{4_000_000, 1_000_000, 4_500_000}
	valid := orbitalResult[RTKWideLaneFixedArcConfig](t)(DefaultRTKWideLaneFixedArcConfig())
	valid.WideLane.BaseM = base
	valid.WideLane.Options = RTKWideLaneOptions{MinEpochs: 1, ToleranceCycles: 0.5}
	valid.IonosphereFree.BaseM = base
	valid.IonosphereFree.InitialBaselineM = [3]float64{1, -1, 2}
	valid.StaticConfig.Arc.BaseM = base
	valid.StaticConfig.Arc.InitialBaselineM = [3]float64{1, -1, 2}
	valid.SequentialConfig.BaseM = base
	valid.SequentialConfig.InitialBaselineM = [3]float64{1, -1, 2}

	// Each change is invalid for the branch it belongs to.
	changes := []struct {
		name   string
		branch RTKWideLaneFixedArcSolveBranch
		apply  func(*RTKWideLaneFixedArcConfig)
	}{
		{"static iterations", RTKWideLaneFixedArcBranchStatic, func(c *RTKWideLaneFixedArcConfig) { c.StaticConfig.FloatOptions.MaxIterations = -1 }},
		{"static reference mode", RTKWideLaneFixedArcBranchStatic, func(c *RTKWideLaneFixedArcConfig) { c.StaticConfig.Arc.ReferenceMode = RTKArcReferenceMode(99) }},
		{"sequential iterations", RTKWideLaneFixedArcBranchSequential, func(c *RTKWideLaneFixedArcConfig) { c.SequentialConfig.UpdateOptions.MaxIterations = -1 }},
		{"sequential reference mode", RTKWideLaneFixedArcBranchSequential, func(c *RTKWideLaneFixedArcConfig) { c.SequentialConfig.ReferenceMode = RTKArcReferenceMode(99) }},
	}
	solve := func(config RTKWideLaneFixedArcConfig) error {
		solution, err := SolveWideLaneFixedRTKArc(epochs, config)
		if err == nil {
			cleanupTestResource(t, solution.Close)
		}
		return err
	}
	for _, branch := range []struct {
		value RTKWideLaneFixedArcSolveBranch
		other string
		clear func(*RTKWideLaneFixedArcConfig)
	}{
		{RTKWideLaneFixedArcBranchStatic, "SequentialConfig", func(c *RTKWideLaneFixedArcConfig) { c.SequentialConfig = RTKArcConfig{} }},
		{RTKWideLaneFixedArcBranchSequential, "StaticConfig", func(c *RTKWideLaneFixedArcConfig) { c.StaticConfig = RTKStaticArcConfig{} }},
	} {
		config := valid
		config.SolveBranch = branch.value
		requireInvalidArgumentNaming(t, "both branches stated", solve(config), "RTKWideLaneFixedArcConfig."+branch.other)
		branch.clear(&config)
		if err := solve(config); err != nil {
			t.Fatalf("branch %d: %v", branch.value, err)
		}
		for _, change := range changes {
			changed := config
			change.apply(&changed)
			err := solve(changed)
			if change.branch != branch.value {
				requireInvalidArgumentNaming(t, change.name, err, "RTKWideLaneFixedArcConfig."+branch.other)
			} else if err == nil {
				t.Errorf("branch %d accepted an invalid %s", branch.value, change.name)
			}
		}
	}
}

func TestSolveWideLaneFixedRTKArcSplitPreservesRoverReceiver(t *testing.T) {
	base := [3]float64{4_000_000, 1_000_000, 4_500_000}
	rover := [3]float64{4_000_001, 999_999, 4_500_002}
	satellites := [][3]float64{
		{15_600_000, 0, 20_180_000},
		{18_700_000, 2_300_000, 19_400_000},
		{21_100_000, -8_000_000, 15_300_000},
		{23_000_000, 11_000_000, 12_700_000},
		{12_000_000, 18_000_000, 21_000_000},
	}
	ids := []string{"G01", "G02", "G03", "G05", "G06"}
	epochs := make([]RTKDualFrequencyArcEpoch, 6)
	for ep := range epochs {
		epochs[ep] = RTKDualFrequencyArcEpoch{
			JDWhole:           2459000,
			JDFraction:        float64(ep*30) / 86400.0,
			HasEpochSortKey:   true,
			EpochSortKey:      "slip-rover",
			HasPredictionTime: true,
			PredictionTimeS:   float64(ep * 30),
		}
		for i, sat := range satellites {
			pos := [3]float64{sat[0] + float64(ep)*1000, sat[1] + float64(ep)*700, sat[2] - float64(ep)*500}
			baseR := math.Sqrt((pos[0]-base[0])*(pos[0]-base[0]) + (pos[1]-base[1])*(pos[1]-base[1]) + (pos[2]-base[2])*(pos[2]-base[2]))
			roverR := math.Sqrt((pos[0]-rover[0])*(pos[0]-rover[0]) + (pos[1]-rover[1])*(pos[1]-rover[1]) + (pos[2]-rover[2])*(pos[2]-rover[2]))
			roverPhi1 := roverR / 0.190293672798365
			// Inject a rover-only 10-cycle L1 slip on G06 starting at epoch 3.
			if ids[i] == "G06" && ep >= 3 {
				roverPhi1 += 10.0
			}
			bObs := RTKDualFrequencyObservation{AmbiguityID: ids[i], P1M: baseR, P2M: baseR, Phi1Cycles: baseR / 0.190293672798365, Phi2Cycles: baseR / 0.244210213424568, F1Hz: 1575420000, F2Hz: 1227600000}
			rObs := RTKDualFrequencyObservation{AmbiguityID: ids[i], P1M: roverR, P2M: roverR, Phi1Cycles: roverPhi1, Phi2Cycles: roverR / 0.244210213424568, F1Hz: 1575420000, F2Hz: 1227600000}
			epochs[ep].Observations = append(epochs[ep].Observations, RTKDualFrequencySatelliteObservation{SatelliteID: ids[i], Base: bObs, Rover: rObs})
			epochs[ep].SatellitePositions = append(epochs[ep].SatellitePositions, RTKArcPositionEntry{SatelliteID: ids[i], PositionM: pos})
		}
	}

	cfg, err := DefaultRTKWideLaneFixedArcConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.WideLane.BaseM = base
	cfg.WideLane.Options = RTKWideLaneOptions{MinEpochs: 1, ToleranceCycles: 0.5}
	cfg.WideLane.HasCycleSlip = true
	cfg.WideLane.CycleSlipPolicy = RTKCycleSlipSplitArc
	cfg.WideLane.CycleSlipOptions = CycleSlipOptions{GFThresholdM: 0.05, MWThresholdCycles: 1.0, MinArcGapS: 300.0}
	cfg.IonosphereFree.BaseM = base
	cfg.IonosphereFree.InitialBaselineM = [3]float64{1, -1, 2}
	cfg.StaticConfig.Arc.BaseM = base
	cfg.StaticConfig.Arc.InitialBaselineM = [3]float64{1, -1, 2}
	cfg.SolveBranch = RTKWideLaneFixedArcBranchStatic

	sol, err := SolveWideLaneFixedRTKArc(epochs, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sol.Close() })

	splits, err := sol.SplitCycleSlipArcs()
	if err != nil {
		t.Fatal(err)
	}
	if len(splits) == 0 {
		t.Fatal("expected rover-side cycle slip to produce split arcs")
	}
	sawRover := false
	for _, row := range splits {
		if row.SatelliteID == "G06" && row.Receiver == RTKCycleSlipRover {
			sawRover = true
		}
	}
	if !sawRover {
		t.Fatalf("expected rover-side split arc on G06 with Receiver=RTKCycleSlipRover, got %+v", splits)
	}
}
