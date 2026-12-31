//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"bytes"
	"encoding/hex"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const (
	sbasEMSLog = "120 18 03 31 23 59 58 4 C611C003FC0003FF40000000000000000000000000039797BB80000017CA1640\n" +
		"120 18 03 31 23 59 59 4 A91EEE7E7EE7777EEEE777E777777EEEE77EEE700000000000000000234C75C0\n" +
		"120 18 04 01 00 00 00 4 C60AC000000003FCC003FFC000013FF8000000000003BB97BB9BBBBB805CAC40\n"
	sbasBodyHex   = "5308DFFC010005FFC00DFFC009FFDFFC001FFDFFDFFFBABBBBBB9BBB80"
	sbasRTKLIBLog = "# a comment\n\n$FRMA,312,259200.0,120,0,0," + sbasBodyHex + "*79\n$FRMA,312,259200.0,120,0,0," + sbasBodyHex + "*7A\n"
)

func TestSBASEMSLogUnderAPolicy(t *testing.T) {
	for name, options := range map[string]SBASLogOptions{"the strict policy": {}, "an unknown policy": {Policy: 2}} {
		if _, err := ReadSBASEMSLog([]byte(sbasEMSLog), options); err == nil {
			t.Errorf("%s reads a type that is not that of the message", name)
		}
	}
	blocks := orbitalResource[*SBASLogBlocks](t)(ReadSBASEMSLog([]byte(sbasEMSLog), SBASLogOptions{Policy: SBASPolicyLenient}))
	if count := orbitalResult[int](t)(blocks.Count()); count != 3 {
		t.Errorf("%d records", count)
	}
	want := []SBASDeparture{
		{Kind: SBASDepartureDeclaredMessageType, Line: 2, DeclaredMessageType: 4, CarriedMessageType: 7},
		{Kind: SBASDepartureDeclaredMessageType, Line: 3, DeclaredMessageType: 4, CarriedMessageType: 2},
	}
	if got := orbitalResult[[]SBASDeparture](t)(blocks.Departures()); !reflect.DeepEqual(got, want) {
		t.Errorf("departures = %+v", got)
	}
	skipped, refused := orbitalResult[[]SBASSkippedLine](t)(blocks.SkippedLines()), orbitalResult[[]SBASRefusedLine](t)(blocks.RefusedLines())
	if len(skipped)+len(refused) != 0 {
		t.Errorf("skipped %+v, refused %+v", skipped, refused)
	}
	if _, err := ReadSBASEMSLog([]byte{0xff}, SBASLogOptions{}); err == nil {
		t.Error("bytes that are no text are read")
	}
}

func TestSBASLogAccountsForEveryLine(t *testing.T) {
	blocks := orbitalResource[*SBASLogBlocks](t)(ReadSBASRTKLIBLog([]byte(sbasRTKLIBLog), SBASLogOptions{}))
	if got := orbitalResult[[]SBASSkippedLine](t)(blocks.SkippedLines()); !reflect.DeepEqual(got, []SBASSkippedLine{{1, SBASSkippedLineComment}, {2, SBASSkippedLineBlank}}) {
		t.Errorf("skipped lines = %+v", got)
	}
	refused := orbitalResult[[]SBASRefusedLine](t)(blocks.RefusedLines())
	if len(refused) != 2 || refused[0] != (SBASRefusedLine{Line: 3, Kind: SBASLineAmbiguousWeek, Week: 312}) || refused[1].Line != 4 {
		t.Errorf("refused lines = %+v", refused)
	}
	if count := orbitalResult[int](t)(blocks.Count()); count != 0 {
		t.Errorf("%d records without a week", count)
	}

	dated := orbitalResource[*SBASLogBlocks](t)(ReadSBASRTKLIBLog([]byte(sbasRTKLIBLog), SBASLogOptions{ReferenceWeek: 2360}))
	if items := orbitalResult[[]SBASLogBlock](t)(dated.Items()); len(items) != 1 || items[0].Epoch.Week != 2360 {
		t.Errorf("records = %+v", items)
	}
	want := SBASRefusedLine{Line: 4, Kind: SBASLineChecksumMismatch, HasWrittenChecksum: true, WrittenChecksum: 0x7a, ComputedChecksum: 0x79}
	if got := orbitalResult[[]SBASRefusedLine](t)(dated.RefusedLines()); len(got) != 1 || got[0] != want {
		t.Errorf("refused lines = %+v", got)
	}

	// The readers without options keep no lines.
	line, _, _ := strings.Cut(sbasEMSLog, "\n")
	plain := orbitalResource[*SBASLogBlocks](t)(ParseSBASEMSLines([]byte(line + "\n")))
	if _, err := plain.SkippedLines(); err == nil {
		t.Error("records without lines have skipped lines")
	}
	if err := plain.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := plain.Departures(); err != ErrClosed {
		t.Errorf("departures of closed records: %v", err)
	}
}

func TestSBASBlockWithAnUnknownPreamble(t *testing.T) {
	body := orbitalResult[[]byte](t)(hex.DecodeString(sbasBodyHex))
	body[0] = 0x12
	for _, policy := range []SBASPolicy{SBASPolicyStrict, 7} {
		if _, err := DecodeSBASBlockWithPolicy(body, SBASWireBody226, policy); err == nil {
			t.Errorf("policy %d reads the block", policy)
		}
	}
	block := orbitalResource[*SBASBlock](t)(DecodeSBASBlockWithPolicy(body, SBASWireBody226, SBASPolicyLenient))
	if got := orbitalResult[[]SBASDeparture](t)(block.Departures()); !reflect.DeepEqual(got, []SBASDeparture{{Kind: SBASDepartureUnrecognizedPreamble, Preamble: 0x12}}) {
		t.Errorf("departures = %+v", got)
	}
	if got := orbitalResult[[]byte](t)(block.EncodeWithPolicy(SBASPolicyLenient)); !bytes.Equal(got, body) {
		t.Errorf("written back = %x", got)
	}
	if _, err := block.EncodeWithPolicy(SBASPolicyStrict); err == nil {
		t.Error("the strict policy writes the block")
	}
}

const (
	sbasTestGEO    = "S20"
	sbasTestWeek   = 2400
	sbasTestJ2000S = sbasTestWeek*604800 - 630763200
)

func ingestSBAS(t *testing.T, store *SBASCorrectionStore, week uint32, tow float64, messageType uint8, fields ...sbasTestBitField) {
	t.Helper()
	block := orbitalResource[*SBASBlock](t)(DecodeSBASBlock(encodeSBAS226ForTest(messageType, fields...), SBASWireBody226))
	if err := store.Ingest(block, sbasTestGEO, GNSSWeekTow{System: GPST, Week: week, TOWSeconds: tow}); err != nil {
		t.Fatal(err)
	}
}

func sbasPRNMask(satellites func(prn int) bool) []sbasTestBitField {
	fields := make([]sbasTestBitField, 0, 211)
	for prn := 1; prn <= 210; prn++ {
		bit := sbasTestBitField{width: 1}
		if satellites(prn) {
			bit.value = 1
		}
		fields = append(fields, bit)
	}
	return append(fields, sbasTestBitField{2, 1})
}

func sbasFast(prc uint64) []sbasTestBitField {
	fields := []sbasTestBitField{{2, 0}, {2, 1}}
	for range 13 {
		fields = append(fields, sbasTestBitField{12, prc})
	}
	for range 13 {
		fields = append(fields, sbasTestBitField{4, 1})
	}
	return fields
}

// sbasGridStore has fast corrections of G01 to G04 and band 4 of the grid, received at
// second 10 of its week. The first two grid points are not usable.
func sbasGridStore(t *testing.T) *SBASCorrectionStore {
	t.Helper()
	store := orbitalResource[*SBASCorrectionStore](t)(NewSBASCorrectionStoreWithOptions(SBASStoreOptions{}))
	ingestSBAS(t, store, sbasTestWeek, 10, 1, sbasPRNMask(func(prn int) bool { return prn <= 4 })...)
	ingestSBASGrid(t, store, sbasTestWeek, 10, 4)
	ingestSBAS(t, store, sbasTestWeek, 10, 2, sbasFast(0)...)
	return store
}

// ingestSBASGrid gives the store a band of the grid. The first point has no delay and the
// second is not monitored.
func ingestSBASGrid(t *testing.T, store *SBASCorrectionStore, week uint32, tow float64, band uint64) {
	t.Helper()
	points, blocks := 201, uint64(14)
	if band >= 9 {
		points, blocks = 192, 13
	}
	mask := []sbasTestBitField{{4, 0}, {4, band}, {2, 0}}
	for point := range 201 {
		var given uint64
		if point < points {
			given = 1
		}
		mask = append(mask, sbasTestBitField{1, given})
	}
	ingestSBAS(t, store, week, tow, 18, mask...)
	for block := range blocks {
		delays := []sbasTestBitField{{4, band}, {4, block}}
		for index := range 15 {
			delay, givei := uint64(16), uint64(3)
			switch {
			case block == 0 && index == 0:
				delay = 511
			case block == 0 && index == 1:
				givei = 15
			}
			delays = append(delays, sbasTestBitField{9, delay}, sbasTestBitField{4, givei})
		}
		ingestSBAS(t, store, week, tow, 26, append(delays, sbasTestBitField{2, 0})...)
	}
}

func TestSBASStoreOptions(t *testing.T) {
	nav := ssrNavigation(t, false)
	const start = biasWeek*604800 + 345000.0 - 630763200
	corrected := func(options SBASStoreOptions, ageS float64) bool {
		t.Helper()
		store := orbitalResource[*SBASCorrectionStore](t)(NewSBASCorrectionStoreWithOptions(options))
		ingestSBAS(t, store, biasWeek, 345000, 1, sbasPRNMask(func(prn int) bool { return prn == 30 })...)
		// Only a fast correction, 80 steps of 0.125 m.
		ingestSBAS(t, store, biasWeek, 345000, 2, sbasFast(80)...)
		at := start + ageS
		plain := orbitalResult[EphemerisPositionOptionalClock](t)(EphemerisSourceFromBroadcast(nav).PositionOptionalClockSelectedAtJ2000S("G30", at, at))
		got := orbitalResult[EphemerisPositionOptionalClock](t)(EphemerisSourceFromSBAS(nav, store, sbasTestGEO, SBASMixedAugmentation).PositionOptionalClockSelectedAtJ2000S("G30", at, at))
		return got.HasClock && got.ClockS != plain.ClockS
	}
	partial, longer := SBASStoreOptions{AllowPartial: true}, SBASStoreOptions{AllowPartial: true, MaxStalenessS: 100}
	for _, c := range []struct {
		name    string
		options SBASStoreOptions
		ageS    float64
		want    bool
	}{
		{"no options", SBASStoreOptions{}, 1, false}, {"partial", partial, 1, true}, {"partial, old", partial, 90, false},
		{"longer", longer, 90, true}, {"longer, old", longer, 101, false}, {"an age of zero", SBASStoreOptions{AllowPartial: true, HasMaxStaleness: true}, 1, false},
	} {
		if got := corrected(c.options, c.ageS); got != c.want {
			t.Errorf("%s: corrected %v after %g s", c.name, got, c.ageS)
		}
	}
	for _, limit := range []float64{-1, math.NaN()} {
		if _, err := NewSBASCorrectionStoreWithOptions(SBASStoreOptions{HasMaxStaleness: true, MaxStalenessS: limit}); err == nil {
			t.Errorf("an age of %g is accepted", limit)
		}
	}
}

func TestPartsOfTheSBASErrorBudget(t *testing.T) {
	for name, c := range map[string]struct {
		read  func(uint8) (float64, bool, error)
		last  uint8
		first float64
	}{"UDRE": {SBASUDREVarianceM2, 13, 0.0520}, "GIVE": {SBASGIVEVarianceM2, 14, 0.0084}} {
		before := 0.0
		for indicator := range uint8(17) {
			variance, present, err := c.read(indicator)
			if (err == nil) != (indicator <= 15) || present != (indicator <= c.last) {
				t.Errorf("%s %d = %v, %v, %v", name, indicator, variance, present, err)
			}
			if present && variance <= before || !present && variance != 0 {
				t.Errorf("%s %d = %v after %v", name, indicator, variance, before)
			}
			if indicator == 0 && variance != c.first {
				t.Errorf("%s 0 = %v, want %v", name, variance, c.first)
			}
			before = variance
		}
	}
	// At the zenith the slant delay is the vertical one.
	if got := orbitalResult[float64](t)(SBASObliquityFactor(math.Pi / 2)); math.Abs(got-1) > 1e-12 {
		t.Errorf("obliquity at the zenith = %v", got)
	}
	ratio := 6378.1363 / (6378.1363 + 350) * math.Cos(0.7)
	if got := orbitalResult[float64](t)(SBASObliquityFactor(0.7)); math.Abs(got-1/math.Sqrt(1-ratio*ratio)) > 1e-12 {
		t.Errorf("obliquity at 0.7 = %v", got)
	}
	if got, want := orbitalResult[float64](t)(SBASSigmaAirMultipathM(0.7)), 0.13+0.53*math.Exp(-0.7*180/math.Pi/10); math.Abs(got-want) > 1e-12 {
		t.Errorf("multipath at 0.7 = %v, want %v", got, want)
	}
	for name, read := range map[string]func(float64) (float64, error){"obliquity": SBASObliquityFactor, "multipath": SBASSigmaAirMultipathM} {
		if _, err := read(math.NaN()); err == nil {
			t.Errorf("%s of an elevation that is no number", name)
		}
	}
	row := SBASSISError{SatelliteID: "G01", SigmaFLTM: 1, SigmaUIREM: 2, SigmaAirM: 3, SigmaTropoM: 4}
	if got := orbitalResult[float64](t)(SBASSISErrorVarianceM2(row)); got != 30 {
		t.Errorf("variance = %v", got)
	}
	row.SigmaAirM = -3
	if _, err := SBASSISErrorVarianceM2(row); err == nil {
		t.Error("a negative part is accepted")
	}
}

func TestSBASGeoStateAt(t *testing.T) {
	state := SBASGeoState{PositionECEFM: [3]float64{42164000, 100, -50}, VelocityECEFMPerS: [3]float64{0.5, -1, 2}, AccelerationECEFMPerS2: [3]float64{0.01, 0, -0.02}, ClockOffsetS: 1e-7, ClockDriftSS: 1e-11, T0J2000S: 1000}
	position, clock, err := state.At(1010)
	if err != nil || position != [3]float64{42164005.5, 90, -31} || math.Abs(clock-1.001e-7) > 1e-20 {
		t.Errorf("state = %v, %v, %v", position, clock, err)
	}
	if _, _, err := state.At(math.NaN()); err == nil {
		t.Error("a time that is no number is accepted")
	}
}

func TestSBASGridStatesItsUnusablePoints(t *testing.T) {
	grid, present, err := sbasGridStore(t).IonoGrid(sbasTestGEO)
	if err != nil || !present {
		t.Fatalf("grid = %v, %v", present, err)
	}
	closeAfterTest(t, grid)
	points := orbitalResult[[]SBASUnavailableIGP](t)(grid.UnavailableIGPs())
	slices.SortFunc(points, func(a, b SBASUnavailableIGP) int { return int(a.Reason) - int(b.Reason) })
	if len(points) != 2 || points[0].Reason != SBASIGPDoNotUse || points[0].VerticalDelay != 511 || points[0].GIVEI != 3 || points[1].Reason != SBASIGPNotMonitored || points[1].VerticalDelay != 16 || points[1].GIVEI != 15 {
		t.Errorf("unusable points = %+v", points)
	}
	// Every usable point has the same indicator, so the variance between them is its own.
	want, _, err := SBASGIVEVarianceM2(3)
	if err != nil {
		t.Fatal(err)
	}
	if got, present, err := grid.VarianceAtIPPM2(42.5, 2.5); err != nil || !present || math.Abs(got-want) > 1e-12 {
		t.Errorf("variance = %v, %v, %v, want %v", got, present, err, want)
	}
	if got, present, err := grid.VarianceAtIPPM2(-80, -170); err != nil || present || got != 0 {
		t.Errorf("variance outside the grid = %v, %v, %v", got, present, err)
	}
	if _, _, err := grid.VarianceAtIPPM2(91, 0); err == nil {
		t.Error("a latitude of 91 degrees is accepted")
	}
}

func TestSBASErrorModelOfAStore(t *testing.T) {
	store := sbasGridStore(t)
	receiver := Geodetic{LatitudeRad: 0.8, LongitudeRad: 0.1, HeightM: 100}
	rows := make([]SBASProtectionRow, 4)
	for i, at := range [][2]float64{{90, 60}, {270, 60}, {0, 50}, {180, 50}} {
		line := orbitalResult[LineOfSight](t)(LineOfSightFromAzEl(at[0], at[1], receiver))
		rows[i] = SBASProtectionRow{SatelliteID: []string{"G01", "G02", "G03", "G04"}[i], LineOfSight: line, System: GNSSSystemGPS, ElevationRad: at[1] * math.Pi / 180}
	}
	airborne := orbitalResult[AirborneModel](t)(NewAirborneModelAADA())
	degradation := orbitalResult[DegradationParams](t)(NewSBASDegradationParams())
	systems := []GNSSSystem{GNSSSystemGPS}
	model, outcome, err := store.ErrorModel(sbasTestGEO, rows, receiver, systems, airborne, sbasTestJ2000S+12, degradation)
	if err != nil || len(model) != 4 {
		t.Fatalf("model = %+v, %v, %v", model, outcome, err)
	}
	fast := orbitalResult[float64](t)(SBASSigmaFLTMForUDREI(1, degradation))
	give, _, err := SBASGIVEVarianceM2(3)
	if err != nil {
		t.Fatal(err)
	}
	for i, row := range model {
		air := orbitalResult[float64](t)(AirborneSigma(airborne, rows[i].ElevationRad))
		// The shell of 350 km from the height of the receiver, 100 m.
		ratio := (6378136.3 + receiver.HeightM) / (6378136.3 + 350e3) * math.Cos(rows[i].ElevationRad)
		ionosphere := math.Sqrt(give) / math.Sqrt(1-ratio*ratio)
		if row.SatelliteID != rows[i].SatelliteID || row.SigmaFLTM != fast || row.SigmaAirM != air || math.Abs(row.SigmaUIREM-ionosphere) > 1e-12 || row.SigmaTropoM <= 0 {
			t.Errorf("row %d = %+v, want %g, %g and %g m", i, row, fast, ionosphere, air)
		}
	}
	multipliers := orbitalResult[SBASKMultipliers](t)(NewSBASKMultipliersPrecisionApproach())
	if levels, outcome, err := SBASProtectionLevels(rows, receiver, systems, model, multipliers); err != nil || levels.HPLM <= 0 || levels.VPLM <= 0 {
		t.Errorf("protection levels = %+v, %v, %v", levels, outcome, err)
	}
	// Past the 360 s of a fast correction.
	if model, outcome, err := store.ErrorModel(sbasTestGEO, rows, receiver, systems, airborne, sbasTestJ2000S+400, degradation); err == nil || outcome != SBASProtectionInvalidErrorModel || model != nil {
		t.Errorf("model with old corrections = %+v, %v, %v", model, outcome, err)
	}
	if _, _, err := (*SBASCorrectionStore)(nil).ErrorModel(sbasTestGEO, rows, receiver, systems, airborne, 0, degradation); err != ErrClosed {
		t.Errorf("model of no store: %v", err)
	}
}
