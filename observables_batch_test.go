//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"bytes"
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestPredictObservablesBatchAndMediaBitExact(t *testing.T) {
	defOpts, err := DefaultMediaPredictOptions()
	if err != nil {
		t.Fatal(err)
	}
	if defOpts.TroposphereEnabled || defOpts.IonosphereKind != ObservableIonosphereNone {
		t.Fatalf("DefaultMediaPredictOptions = %+v, want media disabled", defOpts)
	}
	if !defOpts.Prediction.LightTime || !defOpts.Prediction.Sagnac {
		t.Fatalf("DefaultMediaPredictOptions prediction = %+v, want light-time and Sagnac enabled", defOpts.Prediction)
	}

	sp3, err := LoadSP3(readPositioningFixture(t, "trimmed.sp3"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sp3.Close() })

	ionexData, err := os.ReadFile(filepath.Join("testdata", "ionex", "synthetic_2map_7x7.20i"))
	if err != nil {
		t.Fatal(err)
	}
	ionex, err := ParseIONEX(ionexData)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ionex.Close() })

	rxSP3 := ECEF{X: 4_484_137.5, Y: 550_578.0, Z: 4_487_569.6}
	tSP3 := 646_272_000.0
	reqsSP3 := []PredictRequest{
		{SatelliteID: "G08", ReceiverECEF: rxSP3, TRxJ2000S: tSP3},
		{SatelliteID: "G10", ReceiverECEF: rxSP3, TRxJ2000S: tSP3},
		{SatelliteID: "G99", ReceiverECEF: rxSP3, TRxJ2000S: tSP3},
	}

	// Polymorphic EphemerisSourceRef plain batch matches engine bits and captures per-row error.
	sp3Src := EphemerisSourceFromSP3(sp3)
	plainRows, err := sp3Src.PredictObservablesBatch(reqsSP3, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(plainRows) != 3 || !plainRows[0].OK || !plainRows[1].OK || plainRows[2].OK {
		t.Fatalf("plainRows OK flags = (%v, %v, %v)", plainRows[0].OK, plainRows[1].OK, plainRows[2].OK)
	}
	assertBitsEqual(t, "plain[0].GeometricRangeM", plainRows[0].Observables.GeometricRangeM, 0x4176ae9f56bae6d2)
	assertBitsEqual(t, "plain[0].RangeRateMPerS", plainRows[0].Observables.RangeRateMPerS, 0xc0817eced2f55be2)
	assertBitsEqual(t, "plain[0].DopplerHz", plainRows[0].Observables.DopplerHz, 0x40a6fc12d789d076)
	if !plainRows[0].Observables.HasSatelliteClock {
		t.Fatal("plain[0] missing satellite clock")
	}
	assertBitsEqual(t, "plain[0].SatelliteClockS", plainRows[0].Observables.SatelliteClockS, 0xbf04431cdf497bb1)
	assertBitsEqual(t, "plain[0].ElevationDeg", plainRows[0].Observables.ElevationDeg, 0x403221d70a61a18a)
	assertBitsEqual(t, "plain[0].AzimuthDeg", plainRows[0].Observables.AzimuthDeg, 0x4071fda0f78f420c)
	if plainRows[0].Observables.TransmitOffsetUS != 79335 {
		t.Fatalf("plain[0].TransmitOffsetUS = %d, want 79335", plainRows[0].Observables.TransmitOffsetUS)
	}
	assertBitsEqual(t, "plain[0].TransmitTimeJ2000S", plainRows[0].Observables.TransmitTimeJ2000S, 0x41c342a9fff5d85d)

	assertBitsEqual(t, "plain[1].GeometricRangeM", plainRows[1].Observables.GeometricRangeM, 0x4175872199307567)
	assertBitsEqual(t, "plain[1].SatelliteClockS", plainRows[1].Observables.SatelliteClockS, 0xbf38f0dc8cf19c22)
	assertBitsEqual(t, "plain[1].ElevationDeg", plainRows[1].Observables.ElevationDeg, 0x40412390b62e17d5)
	if plainRows[2].Error == nil || plainRows[2].Error.Index != 2 ||
		plainRows[2].Error.EngineError == nil || plainRows[2].Error.EngineError.Family != EngineErrorFamilyObservables {
		t.Fatalf("plain[2].Error = %+v, want EngineErrorFamilyObservables at index 2", plainRows[2].Error)
	}

	// Media disabled (nil options) equals plain geometric range with zero media delays.
	nilMedia, err := sp3.PredictObservablesBatchWithMedia(reqsSP3, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(nilMedia) != 3 || !nilMedia[0].OK || nilMedia[0].Observables.Prediction != plainRows[0].Observables ||
		nilMedia[0].Observables.RangeM != plainRows[0].Observables.GeometricRangeM ||
		nilMedia[0].Observables.Media != (AppliedMediaCorrections{}) {
		t.Fatalf("nil-options media batch mismatch: %+v", nilMedia[0])
	}

	// Niell troposphere + broadcast GPS Klobuchar bit-exact via SP3 and EphemerisSourceRef.
	met := Met{PressureHPa: 1013.25, TemperatureK: 291.15, RelativeHumidity: 0.5}
	optNK := defOpts
	optNK.TroposphereEnabled = true
	optNK.Met = met
	optNK.TropoMappingModel = TropoMappingModelNiell
	optNK.IonosphereKind = ObservableIonosphereBroadcastKlobuchar
	optNK.KlobucharAlpha = [4]float64{1.0e-8, 2.0e-8, -5.0e-8, 0.0}
	optNK.KlobucharBeta = [4]float64{9.0e4, 0.0, -1.0e5, 0.0}
	// VMF1 coefficients apply only with the VMF1 mapping.
	withVMF1 := optNK
	withVMF1.TropoVMF1Aw = 6e-4
	_, err = sp3.PredictObservablesBatchWithMedia(reqsSP3, &withVMF1)
	requireInvalidArgumentNaming(t, "Niell with a VMF1 coefficient", err, "MediaPredictOptions.TropoVMF1Aw")

	sp3NK, err := sp3.PredictObservablesBatchWithMedia(reqsSP3, &optNK)
	if err != nil {
		t.Fatal(err)
	}
	if len(sp3NK) != 3 || !sp3NK[0].OK || !sp3NK[1].OK || sp3NK[2].OK {
		t.Fatalf("sp3NK OK flags = (%v, %v, %v)", sp3NK[0].OK, sp3NK[1].OK, sp3NK[2].OK)
	}
	assertBitsEqual(t, "sp3NK[0].RangeM", sp3NK[0].Observables.RangeM, 0x4176aea06db468a4)
	assertBitsEqual(t, "sp3NK[0].TroposphereM", sp3NK[0].Observables.Media.TroposphereM, 0x401ea31b30e1d89f)
	assertBitsEqual(t, "sp3NK[0].IonosphereM", sp3NK[0].Observables.Media.IonosphereM, 0x40238da2a1dd0f01)
	assertBitsEqual(t, "sp3NK[0].TotalM", sp3NK[0].Observables.Media.TotalM, 0x40316f981d26fda8)
	assertBitsEqual(t, "sp3NK[1].RangeM", sp3NK[1].Observables.RangeM, 0x417587225b4fdc3a)
	assertBitsEqual(t, "sp3NK[1].TroposphereM", sp3NK[1].Observables.Media.TroposphereM, 0x401112c88620b72b)
	assertBitsEqual(t, "sp3NK[1].IonosphereM", sp3NK[1].Observables.Media.IonosphereM, 0x401f75112ea35256)
	assertBitsEqual(t, "sp3NK[1].TotalM", sp3NK[1].Observables.Media.TotalM, 0x402843ecda6204c0)
	if sp3NK[2].Error == nil || sp3NK[2].Error.EngineError == nil || sp3NK[2].Error.EngineError.Family != EngineErrorFamilyObservables {
		t.Fatalf("sp3NK[2].Error = %+v", sp3NK[2].Error)
	}

	// EphemerisSourceRef media batch agrees bit-for-bit with SP3 media batch.
	srcNK, err := sp3Src.PredictObservablesBatchWithMedia(reqsSP3, &optNK)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if srcNK[i].Observables != sp3NK[i].Observables || srcNK[i].OK != sp3NK[i].OK {
			t.Fatalf("srcNK[%d] != sp3NK[%d]", i, i)
		}
	}

	// VMF1 troposphere + Galileo NeQuick-G bit-exact via PreciseEphemerisInterpolant EphemerisSourceRef.
	interp, err := BuildPreciseEphemerisInterpolantFromSP3(sp3)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = interp.Close() })
	optVN := defOpts
	optVN.TroposphereEnabled = true
	optVN.Met = met
	optVN.TropoMappingModel = TropoMappingModelVMF1
	optVN.TropoVMF1Ah = 0.00123
	optVN.TropoVMF1Aw = 0.00055
	optVN.IonosphereKind = ObservableIonosphereBroadcastGalileoNeQuickG
	optVN.GalileoNeQuickAI0 = 65.0
	optVN.GalileoNeQuickAI1 = 0.25
	optVN.GalileoNeQuickAI2 = 0.005

	sp3VN, err := sp3.PredictObservablesBatchWithMedia(reqsSP3, &optVN)
	if err != nil {
		t.Fatal(err)
	}
	pins := jsonAt(t, loadEngineFixture(t, "request_options.json"), "reworked_pins", "observables_batch_vmf1")
	for i, want := range pins.([]any) {
		requireBit(t, "sp3VN RangeM", sp3VN[i].Observables.RangeM, jsonAt(t, want, "range_m"))
		requireBit(t, "sp3VN TroposphereM", sp3VN[i].Observables.Media.TroposphereM, jsonAt(t, want, "troposphere_m"))
		requireBit(t, "sp3VN IonosphereM", sp3VN[i].Observables.Media.IonosphereM, jsonAt(t, want, "ionosphere_m"))
		requireBit(t, "sp3VN TotalM", sp3VN[i].Observables.Media.TotalM, jsonAt(t, want, "total_m"))
	}

	interpVN, err := EphemerisSourceFromPreciseInterpolant(interp).PredictObservablesBatchWithMedia(reqsSP3, &optVN)
	if err != nil {
		t.Fatal(err)
	}
	if !interpVN[0].OK || !interpVN[1].OK || interpVN[2].OK {
		t.Fatalf("interpVN OK flags = (%v, %v, %v)", interpVN[0].OK, interpVN[1].OK, interpVN[2].OK)
	}

	// IONEXWithPolicy (Hold + Renormalize + SingleLayer).
	optIX := defOpts
	optIX.IonosphereKind = ObservableIonosphereIONEXWithPolicy
	optIX.IONEX = ionex
	optIX.IONEXPolicy = NewIONEXSlantPolicy(IONEXCoveragePolicyHold, IONEXMissingNodesRenormalize, IONEXMappingSingleLayer)

	for field, state := range map[string]func(*MediaPredictOptions){
		"Met":               func(v *MediaPredictOptions) { v.Met.PressureHPa = 900 },
		"TropoMappingModel": func(v *MediaPredictOptions) { v.TropoMappingModel = TropoMappingModelVMF1 },
		"KlobucharAlpha":    func(v *MediaPredictOptions) { v.KlobucharAlpha[0] = 1e-8 },
		"GalileoNeQuickAI0": func(v *MediaPredictOptions) { v.GalileoNeQuickAI0 = 80 },
	} {
		stated := optIX
		state(&stated)
		_, err := sp3.PredictObservablesBatchWithMedia(reqsSP3, &stated)
		requireInvalidArgumentNaming(t, "IONEX without a troposphere", err, "MediaPredictOptions."+field)
	}

	sp3IX, err := sp3.PredictObservablesBatchWithMedia(reqsSP3, &optIX)
	if err != nil {
		t.Fatal(err)
	}
	// The product alone selects the same model.
	byProduct := optIX
	byProduct.IonosphereKind = ObservableIonosphereNone
	selected, err := sp3.PredictObservablesBatchWithMedia(reqsSP3, &byProduct)
	if err != nil || !reflect.DeepEqual(selected[:2], sp3IX[:2]) {
		t.Fatalf("IONEX selected by its product = %+v, %v", selected, err)
	}
	assertBitsEqual(t, "sp3IX[0].RangeM", sp3IX[0].Observables.RangeM, 0x4176ae9fccd82078)
	assertBitsEqual(t, "sp3IX[0].TroposphereM", sp3IX[0].Observables.Media.TroposphereM, 0x0000000000000000)
	assertBitsEqual(t, "sp3IX[0].IonosphereM", sp3IX[0].Observables.Media.IonosphereM, 0x401d874e699deb32)
	assertBitsEqual(t, "sp3IX[0].TotalM", sp3IX[0].Observables.Media.TotalM, 0x401d874e699deb32)
	assertBitsEqual(t, "sp3IX[1].RangeM", sp3IX[1].Observables.RangeM, 0x41758721f037f50b)
	assertBitsEqual(t, "sp3IX[1].IonosphereM", sp3IX[1].Observables.Media.IonosphereM, 0x4015c1dfe8ef6aa1)

	// Strict IONEX mode (out-of-coverage epoch for synthetic_2map_7x7.20i) produces per-row failures.
	optIXStrict := optIX
	optIXStrict.IonosphereKind, optIXStrict.IONEXPolicy = ObservableIonosphereIONEX, defOpts.IONEXPolicy
	strictRows, err := sp3.PredictObservablesBatchWithMedia(reqsSP3[:1], &optIXStrict)
	if err != nil {
		t.Fatal(err)
	}
	if strictRows[0].OK || strictRows[0].Error == nil || strictRows[0].Error.EngineError == nil {
		t.Fatalf("strict out-of-coverage IONEX row = %+v, want row error", strictRows[0])
	}

	// Empty request slice succeeds cleanly.
	if empty, err := sp3.PredictObservablesBatchWithMedia(nil, &optNK); err != nil || len(empty) != 0 {
		t.Fatalf("empty SP3 media batch = (len %d, %v), want (0, nil)", len(empty), err)
	}
	if empty, err := sp3Src.PredictObservablesBatch(nil, nil); err != nil || len(empty) != 0 {
		t.Fatalf("empty source plain batch = (len %d, %v), want (0, nil)", len(empty), err)
	}

	// Broadcast ephemeris batch with media (OK rows + below-horizon + missing satellite errors).
	navBytes, err := os.ReadFile(filepath.Join("testdata", "nav", "ESBC00DNK_R_20201770000_01D_MN.rnx"))
	if err != nil {
		t.Fatal(err)
	}
	nav, err := ParseBroadcastEphemeris(navBytes)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = nav.Close() })

	rxBC := ECEF{X: 3_582_105.0, Y: 532_590.0, Z: 5_232_754.0}
	tBC := 646_358_400.0
	reqsBC := []PredictRequest{
		{SatelliteID: "G07", ReceiverECEF: rxBC, TRxJ2000S: tBC},
		{SatelliteID: "G08", ReceiverECEF: rxBC, TRxJ2000S: tBC},
		{SatelliteID: "G01", ReceiverECEF: rxBC, TRxJ2000S: tBC},
		{SatelliteID: "G99", ReceiverECEF: rxBC, TRxJ2000S: tBC},
	}
	bcPlain, err := EphemerisSourceFromBroadcast(nav).PredictObservablesBatch(reqsBC[:2], nil)
	if err != nil || !bcPlain[0].OK || !bcPlain[1].OK {
		t.Fatalf("broadcast EphemerisSourceRef plain batch: %v", err)
	}
	assertBitsEqual(t, "bcPlain[0].GeometricRangeM", bcPlain[0].Observables.GeometricRangeM, 0x417744e74e8c8b7e)
	assertBitsEqual(t, "bcPlain[1].GeometricRangeM", bcPlain[1].Observables.GeometricRangeM, 0x41765a783458231d)

	bcNK, err := nav.PredictObservablesBatchWithMedia(reqsBC, &optNK)
	if err != nil {
		t.Fatal(err)
	}
	if len(bcNK) != 4 || !bcNK[0].OK || !bcNK[1].OK || bcNK[2].OK || bcNK[3].OK {
		t.Fatalf("bcNK OK flags = (%v, %v, %v, %v)", bcNK[0].OK, bcNK[1].OK, bcNK[2].OK, bcNK[3].OK)
	}
	assertBitsEqual(t, "bcNK[0].RangeM", bcNK[0].Observables.RangeM, 0x417744e8794ca3f0)
	assertBitsEqual(t, "bcNK[0].TroposphereM", bcNK[0].Observables.Media.TroposphereM, 0x4021e98b83cbb850)
	assertBitsEqual(t, "bcNK[0].IonosphereM", bcNK[0].Observables.Media.IonosphereM, 0x40236e778a6fb5e0)
	assertBitsEqual(t, "bcNK[0].TotalM", bcNK[0].Observables.Media.TotalM, 0x4032ac01871db718)
	assertBitsEqual(t, "bcNK[1].RangeM", bcNK[1].Observables.RangeM, 0x41765a79259d4729)
	assertBitsEqual(t, "bcNK[1].TroposphereM", bcNK[1].Observables.Media.TroposphereM, 0x4019c414b60a4710)
	assertBitsEqual(t, "bcNK[1].IonosphereM", bcNK[1].Observables.Media.IonosphereM, 0x4021469a26791892)
	assertBitsEqual(t, "bcNK[1].TotalM", bcNK[1].Observables.Media.TotalM, 0x402e28a4817e3c1a)
	if bcNK[2].Error == nil || bcNK[2].Error.Index != 2 || bcNK[2].Error.EngineError == nil {
		t.Fatalf("bcNK[2].Error = %+v, want below-horizon row error", bcNK[2].Error)
	}
	if bcNK[3].Error == nil || bcNK[3].Error.Index != 3 || bcNK[3].Error.EngineError == nil {
		t.Fatalf("bcNK[3].Error = %+v, want missing-ephemeris row error", bcNK[3].Error)
	}

	// Error paths: unknown IonosphereKind -> StatusInvalidArgument; nil IONEX -> StatusNullPointer; closed handles -> ErrClosed.
	badIono := defOpts
	badIono.IonosphereKind = ObservableIonosphereKind(42)
	if _, err := sp3.PredictObservablesBatchWithMedia(reqsSP3[:1], &badIono); err == nil {
		t.Fatal("unknown IonosphereKind was accepted")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusInvalidArgument {
			t.Fatalf("unknown IonosphereKind err = %v, want StatusInvalidArgument", err)
		}
	}

	nilIonexOpts := optIX
	nilIonexOpts.IONEX = nil
	if _, err := sp3.PredictObservablesBatchWithMedia(reqsSP3[:1], &nilIonexOpts); err == nil {
		t.Fatal("nil IONEX with IonexWithPolicy was accepted")
	} else {
		var statusErr *StatusError
		if !errors.As(err, &statusErr) || statusErr.Code != StatusNullPointer {
			t.Fatalf("nil IONEX err = %v, want StatusNullPointer", err)
		}
	}

	var zeroSP3 SP3
	var zeroNav BroadcastEphemeris
	var zeroIonex IONEX
	if _, err := zeroSP3.PredictObservablesBatchWithMedia(reqsSP3, nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed SP3 media batch err = %v, want ErrClosed", err)
	}
	if _, err := zeroNav.PredictObservablesBatchWithMedia(reqsBC, nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed Broadcast media batch err = %v, want ErrClosed", err)
	}
	closedIonexOpts := optIX
	closedIonexOpts.IONEX = &zeroIonex
	if _, err := sp3.PredictObservablesBatchWithMedia(reqsSP3[:1], &closedIonexOpts); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed IONEX media batch err = %v, want ErrClosed", err)
	}
}

func TestMMapTerrainFromDTEDTileListAndTreeBitExact(t *testing.T) {
	entries := []DTEDTileListEntry{
		{TileID: TerrainTileID{LatIndex: 36, LonIndex: -106}, Path: "testdata/dted/tiles/n36_w106_1arc_v3.dt2"},
		{TileID: TerrainTileID{LatIndex: 36, LonIndex: -107}, Path: "testdata/dted/tiles/n36_w107_1arc_v3.dt2"},
	}
	wantBytes, err := DTEDTileListToMMapStore(entries)
	if err != nil {
		t.Fatal(err)
	}
	wantChecksum, err := TerrainStoreChecksum64(wantBytes)
	if err != nil {
		t.Fatal(err)
	}

	fromList, err := MMapTerrainFromDTEDTileList(entries)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = fromList.Close() })

	fromTree, err := MMapTerrainFromDTEDTree("testdata/dted/tiles")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = fromTree.Close() })

	for _, tc := range []struct {
		name  string
		store *MMapTerrain
	}{
		{"tile_list", fromList},
		{"tree", fromTree},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if prov, err := tc.store.DigestProvenance(); err != nil || prov != DigestVerified {
				t.Fatalf("DigestProvenance = (%v, %v), want DigestVerified", prov, err)
			}
			if sum, err := tc.store.Checksum64(); err != nil || sum != wantChecksum {
				t.Fatalf("Checksum64 = (%#x, %v), want %#x", sum, err, wantChecksum)
			}
			raw, err := tc.store.ToBytes()
			if err != nil || !bytes.Equal(raw, wantBytes) {
				t.Fatalf("ToBytes mismatch against DTEDTileListToMMapStore: err=%v len=%d/%d", err, len(raw), len(wantBytes))
			}
			// Pinned point from testdata/dted/dted_points.json (n36_w107 bilinear_cases[0]).
			lon := math.Float64frombits(0xc05ab80000000000)
			lat := math.Float64frombits(0x4042100000000000)
			h, err := tc.store.HeightM(lon, lat)
			if err != nil {
				t.Fatal(err)
			}
			assertBitsEqual(t, "HeightM", h, 0xc032c00000000000)
		})
	}

	// Empty tile list succeeds cleanly with zero tiles and DigestVerified provenance.
	emptyStore, err := MMapTerrainFromDTEDTileList(nil)
	if err != nil {
		t.Fatalf("MMapTerrainFromDTEDTileList(nil): %v", err)
	}
	t.Cleanup(func() { _ = emptyStore.Close() })
	if prov, err := emptyStore.DigestProvenance(); err != nil || prov != DigestVerified {
		t.Fatalf("empty store DigestProvenance = (%v, %v), want DigestVerified", prov, err)
	}
	if tiles, err := emptyStore.TileIndex(); err != nil || len(tiles) != 0 {
		t.Fatalf("empty store TileIndex = (len %d, %v), want 0", len(tiles), err)
	}

	// Error paths: missing tile file and missing tree root return TerrainStoreError.
	if _, err := MMapTerrainFromDTEDTileList([]DTEDTileListEntry{
		{TileID: TerrainTileID{LatIndex: 36, LonIndex: -106}, Path: "testdata/dted/tiles/does_not_exist.dt2"},
	}); err == nil {
		t.Fatal("MMapTerrainFromDTEDTileList accepted missing file")
	} else {
		var storeErr *TerrainStoreError
		if !errors.As(err, &storeErr) || storeErr.Kind == TerrainStoreErrorNone {
			t.Fatalf("missing tile error = %T (%v), want *TerrainStoreError", err, err)
		}
	}
	if _, err := MMapTerrainFromDTEDTree("testdata/dted/does_not_exist_dir"); err == nil {
		t.Fatal("MMapTerrainFromDTEDTree accepted missing directory")
	} else {
		var storeErr *TerrainStoreError
		if !errors.As(err, &storeErr) || storeErr.Kind == TerrainStoreErrorNone {
			t.Fatalf("missing tree error = %T (%v), want *TerrainStoreError", err, err)
		}
	}
}
