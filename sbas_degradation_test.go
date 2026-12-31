//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"encoding/hex"
	"math"
	"strings"
	"testing"
)

// The variance of UDREI 5 is 0.8315 m2, its root 0.911866218257919674 m.
const (
	sigmaWithoutDegradation = 0.9118662182579197
	sigmaWithDefault        = 8.91186621825792
)

func requireNear(t *testing.T, name string, got, want float64) {
	t.Helper()
	if !(math.Abs(got-want) < 1e-12) {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func TestSBASDegradationTermsAreAddedOrSquared(t *testing.T) {
	none := orbitalResult[DegradationParams](t)(NewSBASDegradationParamsNone())
	if none != (DegradationParams{DeltaUDRE: 1}) {
		t.Errorf("no degradation = %+v", none)
	}
	usual := orbitalResult[DegradationParams](t)(NewSBASDegradationParams())
	if usual != (DegradationParams{DeltaUDRE: 1, EpsFCM: 8}) {
		t.Errorf("default = %+v", usual)
	}
	terms := DegradationParams{DeltaUDRE: 3, EpsFCM: 0.5, EpsRRCM: 0.25, EpsLTCM: 1, EpsERM: 2}
	squared := terms
	squared.RSSUDRE = true
	for _, c := range []struct {
		name   string
		params DegradationParams
		want   float64
	}{
		{"none", none, sigmaWithoutDegradation},
		{"default", usual, sigmaWithDefault},
		{"added", terms, 6.485598654773759},
		{"root sum square", squared, 3.5771497033252606},
		{"factor", DegradationParams{DeltaUDRE: 3}, 2.735598654773759},
	} {
		requireNear(t, c.name, orbitalResult[float64](t)(SBASSigmaFLTMForUDREI(5, c.params)), c.want)
	}
	for _, squared := range []bool{false, true} {
		large := orbitalResult[float64](t)(SBASSigmaFLTMForUDREI(5, DegradationParams{DeltaUDRE: 1, EpsFCM: 1e200, RSSUDRE: squared}))
		requireNear(t, "large term", large/1e200, 1)
	}
}

func TestSBASInvalidDegradationIsToldFromAnUnmonitoredSatellite(t *testing.T) {
	store := sbasUnequalGridStore(t)
	receiver := Geodetic{LatitudeRad: 23.75 * math.Pi / 180, LongitudeRad: 3.5 * math.Pi / 180}
	airborne := orbitalResult[AirborneModel](t)(NewAirborneModelAADA())
	sinLat, cosLat := math.Sincos(receiver.LatitudeRad)
	sinLon, cosLon := math.Sincos(receiver.LongitudeRad)
	row := SBASProtectionRow{SatelliteID: "G01", LineOfSight: LineOfSight{EX: cosLat * cosLon, EY: cosLat * sinLon, EZ: sinLat}, System: GNSSSystemGPS, ElevationRad: math.Pi / 2}
	refused := func(name string, params DegradationParams) {
		t.Helper()
		_, err := SBASSigmaFLTMForUDREI(5, params)
		requireStatusCode(t, name, err, StatusInvalidArgument)
		if !strings.Contains(err.Error(), "delta_udre has to be positive, the other terms non-negative, all finite") {
			t.Errorf("%s: error = %v", name, err)
		}
		rows, outcome, err := store.ErrorModel(sbasTestGEO, []SBASProtectionRow{row}, receiver, []GNSSSystem{GNSSSystemGPS}, airborne, sbasTestJ2000S+12, params)
		requireStatusCode(t, name, err, StatusInvalidArgument)
		if outcome != SBASProtectionInvalidErrorModel || rows != nil {
			t.Errorf("%s: model = %+v, %v", name, rows, outcome)
		}
	}
	refused("zero value", DegradationParams{})
	for _, value := range []float64{0, -1, math.NaN()} {
		refused("factor", DegradationParams{DeltaUDRE: value})
		if value != 0 {
			refused("term", DegradationParams{DeltaUDRE: 1, EpsFCM: value})
		}
	}

	// The variance tells a satellite that is not monitored from invalid terms.
	usual := orbitalResult[DegradationParams](t)(NewSBASDegradationParams())
	for udrei, monitored := range map[uint8]bool{5: true, 14: false, 15: false} {
		_, present, err := SBASUDREVarianceM2(udrei)
		if err != nil || present != monitored {
			t.Errorf("UDREI %d: variance present = %v, %v", udrei, present, err)
		}
		_, err = SBASSigmaFLTMForUDREI(udrei, usual)
		if monitored {
			if err != nil {
				t.Error(err)
			}
			continue
		}
		requireStatusCode(t, "not monitored", err, StatusInvalidArgument)
		if !strings.Contains(err.Error(), "this udrei has no variance") {
			t.Errorf("UDREI %d: error = %v", udrei, err)
		}
	}
}

// sbasUnequalGridStore has G01 with UDREI 5 and four grid points in the mask. The points are
// 20 N 0 E with GIVEI 15, 20 N 5 E with 5, 25 N 0 E with 7 and 25 N 5 E with 9, and their
// delays 0.625, 1.5, 2.375 and 3.25 m.
func sbasUnequalGridStore(t *testing.T) *SBASCorrectionStore {
	t.Helper()
	store := orbitalResource[*SBASCorrectionStore](t)(NewSBASCorrectionStoreWithOptions(SBASStoreOptions{}))
	// PRN mask, fast corrections, IGP mask and delays as 226-bit messages.
	for _, message := range []string{
		"5306000000000000000000000000000000000000000000000000000040",
		"5308400000000000000000000000000000000000000155555555555540",
		"5348500000000000000000000000000000060000018000000000000000",
		"5369000be13706286a4000000000000000000000000000000000000000",
	} {
		body := orbitalResult[[]byte](t)(hex.DecodeString(message))
		block := orbitalResource[*SBASBlock](t)(DecodeSBASBlock(body, SBASWireBody226))
		if err := store.Ingest(block, sbasTestGEO, GNSSWeekTow{System: GPST, Week: sbasTestWeek, TOWSeconds: 10}); err != nil {
			t.Fatal(err)
		}
	}
	return store
}

func TestSBASErrorModelTakesTheGridPointsOfTheDelay(t *testing.T) {
	store := sbasUnequalGridStore(t)
	grid, present, err := store.IonoGrid(sbasTestGEO)
	if err != nil || !present {
		t.Fatalf("grid = %v, %v", present, err)
	}
	closeAfterTest(t, grid)
	airborne := orbitalResult[AirborneModel](t)(NewAirborneModelAADA())
	none := orbitalResult[DegradationParams](t)(NewSBASDegradationParamsNone())
	usual := orbitalResult[DegradationParams](t)(NewSBASDegradationParams())
	ionosphere := none
	ionosphere.EpsIonoM = 0.75
	at := func(latitudeDeg, longitudeDeg float64) Geodetic {
		return Geodetic{LatitudeRad: latitudeDeg * math.Pi / 180, LongitudeRad: longitudeDeg * math.Pi / 180}
	}
	// A satellite at the zenith, so that the pierce point is above the receiver.
	model := func(receiver Geodetic, degradation DegradationParams) ([]SBASSISError, SBASProtectionError, error) {
		sinLat, cosLat := math.Sincos(receiver.LatitudeRad)
		sinLon, cosLon := math.Sincos(receiver.LongitudeRad)
		row := SBASProtectionRow{SatelliteID: "G01", LineOfSight: LineOfSight{EX: cosLat * cosLon, EY: cosLat * sinLon, EZ: sinLat}, System: GNSSSystemGPS, ElevationRad: math.Pi / 2}
		return store.ErrorModel(sbasTestGEO, []SBASProtectionRow{row}, receiver, []GNSSSystem{GNSSSystemGPS}, airborne, sbasTestJ2000S+12, degradation)
	}
	// Inside the triangle of the three monitored points, and outside of it.
	inside, outside := at(23.75, 3.5), at(21.40625, 1.40625)
	for _, c := range []struct {
		name        string
		degradation DegradationParams
		flt, uire   float64
	}{
		{"none", none, sigmaWithoutDegradation, 0.780182670917523},
		{"default", usual, sigmaWithDefault, 0.780182670917523},
		{"ionospheric term", ionosphere, sigmaWithoutDegradation, 1.5232102065393907},
	} {
		rows, outcome, err := model(inside, c.degradation)
		if err != nil || len(rows) != 1 {
			t.Fatalf("%s: model = %+v, %v, %v", c.name, rows, outcome, err)
		}
		requireNear(t, c.name+": fast and long-term", rows[0].SigmaFLTM, c.flt)
		requireNear(t, c.name+": ionosphere", rows[0].SigmaUIREM, c.uire)
		if rows, outcome, err := model(outside, c.degradation); err == nil || outcome != SBASProtectionInvalidErrorModel || rows != nil {
			t.Errorf("%s: model outside the triangle = %+v, %v, %v", c.name, rows, outcome, err)
		}
	}
	delay, present, err := grid.SlantDelayM(inside, math.Pi/2, 0, 1575.42e6)
	if err != nil || !present {
		t.Fatalf("delay = %v, %v", present, err)
	}
	requireNear(t, "delay", delay, 2.55)
	variance, present, err := grid.VarianceAtIPPM2(23.75, 3.5)
	if err != nil || !present {
		t.Fatalf("variance = %v, %v", present, err)
	}
	requireNear(t, "variance", variance, 0.608685)
	if delay, present, err := grid.SlantDelayM(outside, math.Pi/2, 0, 1575.42e6); err != nil || present || delay != 0 {
		t.Errorf("delay outside the triangle = %v, %v, %v", delay, present, err)
	}
	if variance, present, err := grid.VarianceAtIPPM2(21.40625, 1.40625); err != nil || present || variance != 0 {
		t.Errorf("variance outside the triangle = %v, %v, %v", variance, present, err)
	}
}
