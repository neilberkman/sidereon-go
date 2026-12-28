//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const (
	biasF1Hz = 1575420000.0
	biasF2Hz = 1227600000.0
)

// biasProduct is a Bias-SINEX file with made-up numbers for day 152 of 2026.
func biasProduct() string {
	row := func(prn, station, obs, valueNS, end string) string {
		return fmt.Sprintf(" OSB  %-4s %-3s %-9s %-4s %-4s 2026:152:00000 %s ns   %21s %11s\n", "", prn, station, obs, "", end, valueNS, "0.0100")
	}
	const day = "2026:153:00000"
	rows := row("G01", "", "C1C", "1.7861", day) + row("G01", "", "C1W", "-14.7516", day) +
		row("G01", "", "C2L", "-1.2893", day) + row("G01", "", "C2W", "12.1730", day) +
		row("G", "ABMF00GLP", "C1C", "1.0", day) + row("G", "ABMF00FRA", "C1C", "2.0", day) +
		row("G", "WTZZ", "C1C", "5.5", day) + row("G", "WTZZ", "C2W", "3.5", day) + row("G01", "ALGO00CAN", "C1C", "4.0", day) +
		// The first has no end, the second a value that does not read.
		row("G02", "", "C1C", "7.0", "0000:000:00000") + row("G03", "", "C1C", "1.x", day)
	return "%=BIA 1.00 TST 2026:182:31588 TST 2026:152:00000 2026:182:00000 A 00000011\n* A comment\n" +
		"+FILE/REFERENCE\n DESCRIPTION        Made-up numbers\n-FILE/REFERENCE\n+BIAS/DESCRIPTION\n" +
		" BIAS_MODE                               ABSOLUTE\n TIME_SYSTEM                             G\n" +
		" SATELLITE_CLOCK_REFERENCE_OBSERVABLES   R  C1P  C2P\n SATELLITE_CLOCK_REFERENCE_OBSERVABLES   G  C1W  C2W\n" +
		"-BIAS/DESCRIPTION\n+BIAS/SOLUTION\n" + rows + "-BIAS/SOLUTION\n%=ENDBIA\n"
}

func biasSetOf(t *testing.T, text string) *BiasSet {
	t.Helper()
	parsed, err := ParseBiasSINEXLossy([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	closeAfterTest(t, parsed.Value)
	return parsed.Value
}

func TestBiasHeaderAndClockReferences(t *testing.T) {
	set := biasSetOf(t, biasProduct())
	want := BiasHeader{
		HasSINEXHeader: true, Version: "1.00", FileAgency: "TST", DataAgency: "TST", CreationTime: "2026:182:31588", Start: "2026:152:00000", End: "2026:182:00000",
		Mode: "A", EstimateCountText: "00000011", TimeSystem: "G", HasCreationEpoch: true, CreationEpoch: BiasEpoch{Year: 2026, DayOfYear: 182, SecondOfDay: 31588},
		HasEstimateCount: true, EstimateCount: 11,
	}
	got := orbitalResult[BiasHeader](t)(set.Header())
	files, rows := got.FileReference, got.Description
	got.FileReference, got.Description = nil, nil
	if !reflect.DeepEqual(got, want) {
		t.Errorf("header = %+v", got)
	}
	if len(files) != 1 || files[0] != (BiasHeaderRow{Keyword: "DESCRIPTION", Value: "Made-up numbers", Line: 4}) {
		t.Errorf("file reference = %+v", files)
	}
	if len(rows) != 4 || rows[0] != (BiasHeaderRow{Keyword: "BIAS_MODE", Value: "ABSOLUTE", Line: 7}) || rows[3].Line != 10 {
		t.Errorf("description = %+v", rows)
	}
	references := orbitalResult[[]BiasClockReference](t)(set.ClockReferences())
	slices.SortFunc(references, func(a, b BiasClockReference) int { return int(a.System) - int(b.System) })
	if !reflect.DeepEqual(references, []BiasClockReference{{GNSSSystemGPS, "C1W", "C2W"}, {GNSSSystemGLONASS, "C1P", "C2P"}}) {
		t.Errorf("clock references = %+v", references)
	}
	if _, err := (*BiasSet)(nil).Header(); err != ErrClosed {
		t.Errorf("header of no set: %v", err)
	}
}

func TestBiasProductAccountsForEveryLine(t *testing.T) {
	text := biasProduct()
	set := biasSetOf(t, text)
	want := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	counts := orbitalResult[BiasLineCounts](t)(set.LineCounts())
	if counts != (BiasLineCounts{Lines: len(want), HeaderFooter: 2, Comments: 1, BlockDelimiters: 6, InfoRows: 5, Records: 10, Skipped: 1}) {
		t.Errorf("counts = %+v of %d lines", counts, len(want))
	}
	lines := orbitalResult[[]BiasSourceLine](t)(set.SourceLines())
	if len(lines) != len(want) {
		t.Fatalf("%d lines, want %d", len(lines), len(want))
	}
	records, skipped := 0, -1
	for i, line := range lines {
		if line.Number != i+1 || string(line.Bytes) != want[i] || !line.IsUTF8 || line.Terminator != BiasLineTerminatorLF {
			t.Errorf("line %d = %+v", i+1, line)
		}
		switch line.Role {
		case BiasLineRecord:
			if !line.HasIndex || line.Index != records {
				t.Errorf("record line = %+v, want the index %d", line, records)
			}
			records++
		case BiasLineSkipped:
			skipped = i
		}
	}
	if records != 10 {
		t.Errorf("%d record lines", records)
	}
	rows := orbitalResult[[]BiasSkippedLine](t)(set.SkippedLines())
	if len(rows) != 1 || rows[0].SourceLine != skipped || rows[0].Number != skipped+1 || rows[0].Reason != BiasSkipMalformedField || rows[0].Detail == "" {
		t.Errorf("skipped lines = %+v, want line %d", rows, skipped+1)
	}

	day := func(day uint16) BiasEpoch { return BiasEpoch{Year: 2026, DayOfYear: day} }
	if got := orbitalResult[BiasSlopeReference](t)(set.RecordSlopeReference(0)); got != (BiasSlopeReference{BiasSlopeReferenceMidpoint, day(152), day(153)}) {
		t.Errorf("slope reference = %+v", got)
	}
	if got := orbitalResult[BiasSlopeReference](t)(set.RecordSlopeReference(9)); got != (BiasSlopeReference{Kind: BiasSlopeReferenceStart, Start: day(152)}) {
		t.Errorf("slope reference without an end = %+v", got)
	}
	for _, index := range []int{-1, 10} {
		if _, err := set.RecordSlopeReference(index); err == nil {
			t.Errorf("record %d has a slope reference", index)
		}
	}
}

func TestReceiverBiases(t *testing.T) {
	set := biasSetOf(t, biasProduct())
	at := BiasEpoch{Year: 2026, DayOfYear: 152, SecondOfDay: 3600}
	osb := func(station, satellite string) BiasLookup {
		t.Helper()
		return orbitalResult[BiasLookup](t)(set.ReceiverCodeOSBLookup(ReceiverBiasQuery{Station: station, System: GNSSSystemGPS, SatelliteID: satellite, Epoch: at}, "C1C"))
	}
	for _, c := range []struct {
		station, satellite string
		ns                 float64
	}{{"ABMF00GLP", "", 1}, {"abmf00fra", "", 2}, {"WTZZ", "", 5.5}, {"WTZZ00DEU", "", 5.5}, {"ALGO", "G01", 4}} {
		if got := osb(c.station, c.satellite); got.Status != BiasLookupAvailable || got.Value != c.ns*1e-9 {
			t.Errorf("%s %s = %+v, want %g ns", c.station, c.satellite, got, c.ns)
		}
	}
	// Two stations answer for the short name.
	if got := osb("ABMF", ""); got.Status != BiasLookupAmbiguous || !slices.Equal(got.RecordIndices, []uint64{4, 5}) {
		t.Errorf("ABMF = %+v", got)
	}
	if got := osb("ALGO", ""); got.Status != BiasLookupAbsent {
		t.Errorf("ALGO without a satellite = %+v", got)
	}
	// A differential bias has a row of its own; two absolute ones are not subtracted.
	pair := ReceiverBiasQuery{Station: "WTZZ", System: GNSSSystemGPS, Epoch: at, TimeScale: GPST}
	if got := orbitalResult[BiasLookup](t)(set.ReceiverCodeDSBLookup(pair, "C1C", "C2W")); got.Status != BiasLookupAbsent {
		t.Errorf("differential bias without a row = %+v", got)
	}
	monthly := orbitalResource[*BiasSet](t)(ParseCodeDCB(readPositioningFixture(t, "bias/P1C1_RINEX.DCB"), nil))
	pair.Station = "ABMF"
	for system, ns := range map[GNSSSystem]float64{GNSSSystemGPS: -1.360, GNSSSystemGLONASS: 0.529} {
		pair.System = system
		precise := map[GNSSSystem]string{GNSSSystemGPS: "C1W", GNSSSystemGLONASS: "C1P"}[system]
		if got := orbitalResult[BiasLookup](t)(monthly.ReceiverCodeDSBLookup(pair, precise, "C1C")); got.Status != BiasLookupAvailable || math.Abs(got.Value-ns*1e-9) > 1e-20 {
			t.Errorf("differential bias of system %d = %+v, want %g ns", system, got, ns)
		}
	}
	if got, err := set.ReceiverCodeOSBLookup(ReceiverBiasQuery{Station: "WTZZ", System: GNSSSystemGPS, Epoch: at, HasTimeScale: true}, "C1C"); err != nil || got.Status != BiasLookupUnsupportedScale {
		t.Errorf("a query in UTC = %+v, %v", got, err)
	}
	for name, query := range map[string]ReceiverBiasQuery{
		"a satellite of another system": {Station: "ALGO", System: GNSSSystemGPS, SatelliteID: "E01", Epoch: at},
		"no station":                    {System: GNSSSystemGPS, Epoch: at},
	} {
		if _, err := set.ReceiverCodeOSBLookup(query, "C1C"); err == nil {
			t.Errorf("%s is accepted", name)
		}
	}
}

func TestCodeBiasOfAnIonosphereFreePair(t *testing.T) {
	set := biasSetOf(t, biasProduct())
	alpha, beta, err := BiasIonosphereFreeCoefficients(biasF1Hz, biasF2Hz)
	f1, f2 := biasF1Hz*biasF1Hz, biasF2Hz*biasF2Hz
	if err != nil || math.Abs(alpha-f1/(f1-f2)) > 1e-14 || math.Abs(alpha+beta-1) > 1e-15 {
		t.Fatalf("coefficients = %v, %v, %v", alpha, beta, err)
	}
	for _, pair := range [][2]float64{{biasF1Hz, biasF1Hz}, {0, biasF2Hz}, {biasF1Hz, math.NaN()}} {
		if _, _, err := BiasIonosphereFreeCoefficients(pair[0], pair[1]); err == nil {
			t.Errorf("the frequencies %v are accepted", pair)
		}
	}
	query := BiasCodeModelQuery{
		SatelliteID: "G01", Obs1: "C1C", Obs2: "C2L", F1Hz: biasF1Hz, F2Hz: biasF2Hz, ReferenceObs1: "C1W", ReferenceObs2: "C2W",
		Epoch: BiasEpoch{Year: 2026, DayOfYear: 152, SecondOfDay: 3600}, TimeScale: GPST,
	}
	// The reference pair less the pair used, or the reverse: the sign is that of the
	// engine, and the size follows from the four rows.
	size := math.Abs(299792458 * 1e-9 * (alpha*(1.7861+14.7516) + beta*(-1.2893-12.1730)))
	if got := orbitalResult[BiasLookup](t)(set.CodeBiasModelM(query)); got.Status != BiasLookupAvailable || math.Abs(math.Abs(got.Value)-size) > 1e-9 {
		t.Errorf("code bias = %+v, want %g m either way", got, size)
	}
	reference := query
	reference.Obs1, reference.Obs2 = "C1W", "C2W"
	if got := orbitalResult[BiasLookup](t)(set.CodeBiasModelM(reference)); got.Status != BiasLookupAvailable || got.Value != 0 {
		t.Errorf("bias of the reference pair = %+v", got)
	}
	absent := query
	absent.Obs2 = "C2X"
	if got := orbitalResult[BiasLookup](t)(set.CodeBiasModelM(absent)); got.Status != BiasLookupAbsent {
		t.Errorf("bias of a pair without a row = %+v", got)
	}
	channel, equal := query, query
	channel.GLONASSChannel, equal.F2Hz = 1, biasF1Hz
	for name, query := range map[string]BiasCodeModelQuery{"a GLONASS channel of a GPS satellite": channel, "one frequency twice": equal} {
		if _, err := set.CodeBiasModelM(query); err == nil {
			t.Errorf("%s is accepted", name)
		}
	}
}

func TestBiasSetTakesAHeaderAndMetadata(t *testing.T) {
	const text = "CODE'S MONTHLY GNSS P1-C1 DCB SOLUTION, YEAR 2026, MONTH 06      01-JUL-26 00:00\n" +
		"--------------------------------------------------------------------------------\n\n" +
		"DIFFERENTIAL (P1-C1) CODE BIASES FOR SATELLITES AND RECEIVERS:\n\n" +
		"PRN / STATION NAME        VALUE (NS)  RMS (NS)\n***   ****************    *****.***   *****.***\n" +
		"G01                           2.375       0.035\nG02                           1.278       0.012\n"
	set := orbitalResource[*BiasSet](t)(ParseCodeDCB([]byte(text), nil))
	want := BiasDCBMeta{Obs1: "P1", Obs2: "C1", Year: 2026, Month: 6, TimeScale: GPST}
	if meta := orbitalResult[BiasDCBMeta](t)(set.DCBMeta()); meta != want {
		t.Errorf("metadata = %+v", meta)
	}
	if _, err := set.BiasSINEXText(); err == nil {
		t.Error("a set without a header line is written as Bias-SINEX")
	}
	header := BiasSINEXHeader{FileAgency: "TST", DataAgency: "TST", CreationEpoch: BiasEpoch{Year: 2026, DayOfYear: 182}, Start: BiasEpoch{Year: 2026, DayOfYear: 152}}
	wrong := header
	wrong.FileAgency = "LONG"
	if err := set.SetSINEXHeader(wrong); err == nil {
		t.Error("an agency of four characters is accepted")
	}
	if orbitalResult[BiasHeader](t)(set.Header()).HasSINEXHeader {
		t.Error("a refused header stays")
	}
	if err := set.SetSINEXHeader(header); err != nil {
		t.Fatal(err)
	}
	back := orbitalResource[*BiasSet](t)(ParseBiasSINEX([]byte(orbitalResult[string](t)(set.BiasSINEXText()))))
	if got := orbitalResult[BiasHeader](t)(back.Header()); got.FileAgency != "TST" || got.Start != "2026:152:00000" || got.End != "0000:000:00000" || got.HasDCBMeta {
		t.Errorf("header read back = %+v", got)
	}
	if count := orbitalResult[int](t)(back.RecordCount()); count != 2 {
		t.Errorf("%d records read back", count)
	}
	if err := back.SetSINEXHeader(header); err == nil {
		t.Error("the line of a Bias-SINEX file is replaced")
	}
	if _, err := back.DCBMeta(); err == nil {
		t.Error("a Bias-SINEX file has the metadata of a CODE DCB file")
	}
	options := CodeDCBOptions{Obs1: "P1", Obs2: "C1", Year: 2026, Month: 7}
	if err := back.SetDCBMeta(options); err == nil {
		t.Error("another month is accepted")
	}
	options.Month = 6
	if err := back.SetDCBMeta(options); err != nil {
		t.Fatal(err)
	}
	if meta := orbitalResult[BiasDCBMeta](t)(back.DCBMeta()); meta != want {
		t.Errorf("metadata given = %+v", meta)
	}
}
