//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strings"
	"sync"
	"testing"
)

// navRow writes values as a navigation record has them: 12 digits after the
// point in 19 columns.
func navFields(values ...float64) string {
	var out strings.Builder
	for _, value := range values {
		fmt.Fprintf(&out, "%19s", fmt.Sprintf("%.12e", value))
	}
	return out.String()
}

func navRow(values ...float64) string { return "    " + navFields(values...) + "\n" }

func navHeaderLine(content, label string) string { return fmt.Sprintf("%-60s%s\n", content, label) }

// mixedNavigation is a RINEX 4 file with one record or frame of each kind, a frame with
// one line too many and a block that does not read.
func mixedNavigation(t *testing.T) string {
	t.Helper()
	var text strings.Builder
	add := func(parts ...string) {
		for _, part := range parts {
			text.WriteString(part)
		}
	}
	add(
		navHeaderLine("     4.02           NAVIGATION DATA     M", "RINEX VERSION / TYPE"),
		navHeaderLine("maker               agency              20260630 025403 UTC", "PGM / RUN BY / DATE"),
		navHeaderLine("first comment", "COMMENT"),
		navHeaderLine("https://doi.org/10.1/one", "DOI"),
		navHeaderLine("GPSA   7.4506e-09 -1.4901e-08 -5.9605e-08  1.1921e-07 A G05", "IONOSPHERIC CORR"),
		navHeaderLine("GPSB   9.0112e+04 -6.5536e+04 -1.3107e+05  4.5875e+05 A G05", "IONOSPHERIC CORR"),
		navHeaderLine("GAL    6.6250e+01 -1.6406e-01 -2.4719e-03", "IONOSPHERIC CORR"),
		navHeaderLine("GPUT -3.7252902985e-09-1.065814104e-14  61440 2139 G10   1", "TIME SYSTEM CORR"),
		navHeaderLine("    18    18  1929     7", "LEAP SECONDS"),
		navHeaderLine("", "END OF HEADER"),
	)
	frames := strings.Split(string(readPositioningFixture(t, "nav/BRD400DLR_S_20261800000_01H_MN_trim.rnx")), "> EPH ")
	add("> EPH ", frames[1], "> EPH ", frames[2])
	add("> EPH R05 FDMA\nR05 2026 06 29 00 15 00", navFields(1.5e-5, 9.0e-13, 86430), "\n",
		navRow(1.1e4, 2.1, 1.0e-9, 0), navRow(-1.2e4, -1.1, 0, 1), navRow(1.9e4, 0.4, -2.0e-9, 1), navRow(179, 1.0e-9, 2, 1))
	add("> EPH S20 SBAS\nS20 2026 06 29 00 02 24", navFields(2.0e-8, 1.0e-12, 86450), "\n",
		navRow(-2.4e4, 1.0e-4, 1.0e-8, 0), navRow(3.3e4, -2.0e-4, 0, 4), navRow(12, 3.0e-4, -1.0e-8, 77))
	modern := string(readPositioningFixture(t, "rinex_nav_modern/navic.rnx"))
	add(modern[strings.Index(modern, "> EPH"):])
	add("> STO G01 LNAV\n", fmt.Sprintf("    2026 06 29 01 00 00 %-18s %-18s %-18s\n", "GPUT", "", "UTC(USNO)"), navRow(86418, 9.3e-10, 1.7e-15, 0))
	add("> EOP G01 CNVX\n    2026 06 29 02 00 00", navFields(0.1, 2.0e-3, 0), "\n", strings.Repeat(" ", 23), navFields(0.4, -1.0e-3), "\n", navRow(86418, 0.05, -4.0e-4, 0))
	add("> ION G01 LNAV\n    2026 06 29 03 00 00", navFields(1.0e-8, 1.4e-8, -5.9e-8), "\n", navRow(-1.1e-7, 8.8e4, 1.6e4, -1.9e5), navRow(-6.5e4))
	add("> ION E11 IFNV\n    2026 06 29 03 00 00", navFields(40, 0.1, 0.02), "\n", navRow(0))
	add("> ION C20 CNVX\n    2026 06 29 03 00 00", navFields(10, 1, 2), "\n", navRow(3, 4, 5, 6), navRow(7, 8), navRow(1))
	add("> EPH G09 LNAV\nG09 2026 06 29 02 00 00 not a number\n")
	return text.String()
}

func parseNavFile(t *testing.T, text string) *RINEXNavFile {
	t.Helper()
	return orbitalResource[*RINEXNavFile](t)(ParseRINEXNavFile([]byte(text)))
}

func navText(t *testing.T, file *RINEXNavFile) string {
	t.Helper()
	return string(orbitalResult[[]byte](t)(file.Encode()))
}

func navValues(t *testing.T, file *RINEXNavFile) []RINEXNavValue {
	t.Helper()
	var values []RINEXNavValue
	for _, entry := range orbitalResult[[]RINEXNavEntry](t)(file.Entries()) {
		if entry.Value != nil {
			values = append(values, entry.Value)
		}
	}
	return values
}

func TestNavigationFileComesBackByteForByte(t *testing.T) {
	for _, name := range []string{
		"nav/BRD400DLR_S_20261800000_01H_MN_trim.rnx", "nav/BRDC00GOP_R_20210010000_01D_MN.rnx", "nav/BRDC00IGS_R_20240050000_01D_MN_G03_G04_G05.rnx",
		"nav/ESBC00DNK_R_20201770000_01D_MN.rnx", "rinex_nav_modern/beidou.rnx", "rinex_nav_modern/navic.rnx", "rinex_nav_modern/station.rnx",
	} {
		text := string(readPositioningFixture(t, name))
		file := parseNavFile(t, text)
		if navText(t, file) != text {
			t.Errorf("%s: the text differs", name)
		}
		if err := file.SetHeader(orbitalResult[RINEXNavHeader](t)(file.Header())); err != nil || navText(t, file) != text {
			t.Errorf("%s: the same header changes the text, %v", name, err)
		}
	}
	text := strings.TrimSuffix(strings.ReplaceAll(mixedNavigation(t), "\n", "\r\n"), "\r\n")
	file := parseNavFile(t, text)
	if header := orbitalResult[RINEXNavHeader](t)(file.Header()); !header.CRLF || header.FinalNewline || navText(t, file) != text {
		t.Errorf("line ends: %+v", header)
	}
}

func TestNavigationFileIsReadWhole(t *testing.T) {
	text := mixedNavigation(t)
	file := parseNavFile(t, text)
	entries := orbitalResult[[]RINEXNavEntry](t)(file.Entries())
	want := []RINEXNavItem{
		RINEXNavItemBroadcastRecord, RINEXNavItemBroadcastRecord, RINEXNavItemGLONASSRecord, RINEXNavItemSBASRecord, RINEXNavItemModernRecord, RINEXNavItemSystemTimeOffset,
		RINEXNavItemEarthOrientation, RINEXNavItemIonosphereFrame, RINEXNavItemIonosphereFrame, RINEXNavItemIonosphereFrame, RINEXNavItemMalformed,
	}
	if len(entries) != len(want) || orbitalResult[int](t)(file.EntryCount()) != len(want) {
		t.Fatalf("%d entries", len(entries))
	}
	lines, body := strings.SplitAfter(text, "\n"), ""
	for i, entry := range entries {
		if entry.Item != want[i] || !entry.HasSystem || (entry.Value == nil) != (i == 10) {
			t.Errorf("entry %d: %+v", i, entry)
		}
		if !strings.HasPrefix(entry.Lines, lines[entry.Line-1]) {
			t.Errorf("entry %d starts at line %d with %q", i, entry.Line, entry.Lines)
		}
		if one := orbitalResult[RINEXNavEntry](t)(file.Entry(i)); !reflect.DeepEqual(one, entry) {
			t.Errorf("entry %d alone: %+v", i, one)
		}
		body += entry.Lines
	}
	if !strings.HasSuffix(text, body) {
		t.Error("the lines of the entries are not those of the file")
	}

	glonass := entries[2].Value.(GLONASSRecord)
	if glonass.SatelliteID != "R05" || glonass.PositionM != [3]float64{1.1e7, -1.2e7, 1.9e7} || glonass.FrequencyChannel != 1 {
		t.Errorf("GLONASS: %+v", glonass)
	}
	sbas := entries[3].Value.(SBASRecord)
	if entries[3].System != GNSSSystemSBAS || sbas.SatelliteID != "S20" || sbas.Epoch != (NavEpoch{Year: 2026, Month: 6, Day: 29, Minute: 2, Second: 24}) ||
		sbas.PositionM != [3]float64{-2.4e7, 3.3e7, 1.2e4} || !sbas.HasURAM || sbas.URAM != 4 || !sbas.HasIODN || sbas.IODN != 77 {
		t.Errorf("SBAS: %+v", sbas)
	}
	if modern := entries[4].Value.(ModernBroadcastRecord); modern.Message != ModernNavMessageNavICL1 || entries[4].MessageToken != "L1NV" {
		t.Errorf("NavIC L1: %+v", modern)
	}
	offset := entries[5].Value.(RINEXNavSystemTimeOffset)
	if offset.OffsetCode != "GPUT" || offset.UTCID != "UTC(USNO)" || offset.SBASID != "" || offset.MessageToken != "LNAV" || offset.A0S != 9.3e-10 ||
		!offset.HasA1SPerS || offset.A1SPerS != 1.7e-15 || offset.TransmissionTimeSOW != 86418 {
		t.Errorf("time offset: %+v", offset)
	}
	orientation := entries[6].Value.(RINEXNavEarthOrientation)
	if orientation.HasYP != [3]bool{true, true, false} || orientation.YPArcsec != [3]float64{0.4, -1.0e-3, 0} || orientation.XPArcsec[0] != 0.1 || orientation.DUT1S[0] != 0.05 {
		t.Errorf("Earth orientation: %+v", orientation)
	}
	klobuchar := entries[7].Value.(RINEXNavIonosphereFrame)
	if klobuchar.Model != RINEXNavIonosphereKlobuchar || !klobuchar.HasValue[7] || klobuchar.HasValue[8] || klobuchar.Values[7] != -6.5e4 {
		t.Errorf("Klobuchar: %+v", klobuchar)
	}
	if model := entries[8].Value.(RINEXNavIonosphereFrame).Model; model != RINEXNavIonosphereNeQuickG {
		t.Errorf("Galileo frame has model %v", model)
	}
	if model := entries[9].Value.(RINEXNavIonosphereFrame).Model; model != RINEXNavIonosphereBDGIM {
		t.Errorf("BeiDou frame has model %v", model)
	}
	if bad := entries[10]; bad.ErrorKind != NavParseErrorTruncatedRecord || !strings.Contains(bad.Error, "G09") || bad.SatelliteID != "G09" || bad.Kind != RINEXNavEntryKindEphemeris {
		t.Errorf("malformed: %+v", bad)
	}

	departures := orbitalResult[[]NavDeparture](t)(file.Departures())
	if len(departures) != 1 || departures[0].Kind != NavParseErrorExtraRecordLines || departures[0].SatelliteID != "C20" || departures[0].Message == "" ||
		entries[9].DepartureCount != 1 || departures[0].Line != entries[9].Line {
		t.Errorf("departures: %+v", departures)
	}
	for _, index := range []int{-1, 11} {
		if _, err := file.Entry(index); err == nil {
			t.Errorf("entry %d is given", index)
		}
	}
}

func TestNavigationFileIsBuiltFromValues(t *testing.T) {
	file := parseNavFile(t, mixedNavigation(t))
	values := navValues(t, file)
	built := orbitalResource[*RINEXNavFile](t)(NewRINEXNavFile(4, 2))
	for i, value := range values {
		if err := built.Append(value); err != nil {
			t.Fatalf("value %d: %v", i, err)
		}
	}
	if len(values) != 10 || !reflect.DeepEqual(navValues(t, built), values) {
		t.Fatalf("%d values, or others than those stated", len(values))
	}
	back := parseNavFile(t, navText(t, built))
	if !reflect.DeepEqual(navValues(t, back), values) || len(orbitalResult[[]NavDeparture](t)(back.Departures())) != 0 {
		t.Error("the text of the file states other values")
	}
	if entry := orbitalResult[RINEXNavEntry](t)(built.Entry(0)); entry.Line != 0 || entry.Lines != "" {
		t.Errorf("an entry made in code has lines: %+v", entry)
	}

	// A block that is kept as text is copied with it, and an entry is taken out again.
	if err := errors.Join(built.AppendCopy(file, 10), built.AppendCopy(built, 0), built.RemoveEntry(0)); err != nil {
		t.Fatal(err)
	}
	entries := orbitalResult[[]RINEXNavEntry](t)(built.Entries())
	if len(entries) != 11 || entries[9].Lines != orbitalResult[RINEXNavEntry](t)(file.Entry(10)).Lines || !reflect.DeepEqual(entries[0].Value, values[1]) || !reflect.DeepEqual(entries[10].Value, values[0]) {
		t.Errorf("after the copies: %d entries", len(entries))
	}
	requireStatusCode(t, "entry that is not there", built.RemoveEntry(11), StatusInvalidArgument)

	third := orbitalResource[*RINEXNavFile](t)(NewRINEXNavFile(3, 4))
	for _, index := range []int{1, 5, 7} {
		requireStatusCode(t, "RINEX 4 entry in RINEX 3", third.AppendCopy(file, index), StatusInvalidArgument)
	}
	source := parseNavFile(t, string(readPositioningFixture(t, "nav/BRDC00GOP_R_20210010000_01D_MN.rnx")))
	for _, value := range navValues(t, source) {
		if err := third.Append(value); err != nil {
			t.Fatal(err)
		}
	}
	if back := parseNavFile(t, navText(t, third)); !reflect.DeepEqual(navValues(t, back), navValues(t, source)) {
		t.Error("the RINEX 3 file states other values")
	}
}

func TestNavigationFileTakesValuesWithoutTheirMarks(t *testing.T) {
	source := parseNavFile(t, mixedNavigation(t))
	values := navValues(t, source)
	file := orbitalResource[*RINEXNavFile](t)(NewRINEXNavFile(4, 2))
	orientation, frame := values[6].(RINEXNavEarthOrientation), values[7].(RINEXNavIonosphereFrame)
	orientation.HasXP, orientation.HasYP, orientation.HasDUT1 = [3]bool{2: true}, [3]bool{}, [3]bool{2: true}
	frame.HasValue = [15]bool{}
	for _, value := range []RINEXNavValue{orientation, frame} {
		if err := file.Append(value); err != nil {
			t.Fatal(err)
		}
	}
	if got := navValues(t, file); !reflect.DeepEqual(got, values[6:8]) {
		t.Errorf("values: %+v, want %+v", got, values[6:8])
	}
	rows := orbitalResult[[]RINEXNavIonosphereRow](t)(source.IonosphereRows())
	bare := append([]RINEXNavIonosphereRow(nil), rows...)
	for i := range bare {
		bare[i].HasValue = [4]bool{}
	}
	if err := source.SetIonosphereRows(bare); err != nil {
		t.Fatal(err)
	}
	if got := orbitalResult[[]RINEXNavIonosphereRow](t)(source.IonosphereRows()); !reflect.DeepEqual(got, rows) {
		t.Errorf("rows: %+v, want %+v", got, rows)
	}
}

func TestNavigationFileRefusesValues(t *testing.T) {
	file := parseNavFile(t, mixedNavigation(t))
	text := navText(t, file)
	values := navValues(t, file)
	requireInvalidArgumentNaming(t, "no value", file.Append(nil), "record or a frame")
	frame := values[7].(RINEXNavIonosphereFrame)
	frame.MessageToken = "IFNV"
	requireStatusCode(t, "model of another message", file.Append(frame), StatusInvalidArgument)
	frame.MessageToken = strings.Repeat("L", 20)
	requireInvalidArgumentNaming(t, "long message", file.Append(frame), "message token")
	offset := values[5].(RINEXNavSystemTimeOffset)
	offset.OffsetCode = "GP\x00UT"
	if err := file.Append(offset); err == nil {
		t.Error("a code with a NUL is taken")
	}
	sbas := values[3].(SBASRecord)
	sbas.Epoch.Day = 31
	requireStatusCode(t, "no date", file.Append(sbas), StatusInvalidArgument)

	header := orbitalResult[RINEXNavHeader](t)(file.Header())
	if header.FileType != 'N' || header.SatelliteSystem != 'M' || header.LeapSeconds.Week != 1929 || !header.Ionosphere.GalileoPresent || header.Ionosphere.BeiDouPresent {
		t.Errorf("header: %+v", header)
	}
	for detail, change := range map[string]func(*RINEXNavHeader){
		"no navigation file":              func(h *RINEXNavHeader) { h.VersionMajor = 5 },
		"file_type is required":           func(h *RINEXNavHeader) { h.FileType = 0 },
		"letters":                         func(h *RINEXNavHeader) { h.FileType = -1 },
		"no printable ASCII character":    func(h *RINEXNavHeader) { h.SatelliteSystem = 'Ж' },
		"leap_seconds does not read back": func(h *RINEXNavHeader) { h.LeapSeconds.Current = 12345678 },
		"beidou_bdgim is stated":          func(h *RINEXNavHeader) { h.Ionosphere.BeiDouBDGIM[0] = 1 },
	} {
		bad := header
		change(&bad)
		requireInvalidArgumentNaming(t, detail, file.SetHeader(bad), detail)
	}
	rows := orbitalResult[[]RINEXNavIonosphereRow](t)(file.IonosphereRows())
	rows[0].Label = "GPSAX"
	corrections := orbitalResult[[]RINEXNavTimeSystemCorrection](t)(file.TimeSystemCorrections())
	corrections[0].ReferenceTimeS = 0.123456789
	long := strings.Repeat("x", 21)
	for label, err := range map[string]error{
		"long comment": file.SetComments([]string{strings.Repeat("x", 61)}), "comment of two lines": file.SetComments([]string{"two\nlines"}), "no comments": file.SetComments([]string{}),
		"record with a field of its own": file.SetOtherHeaderRecords([]string{fmt.Sprintf("%-60sLEAP SECONDS", "    18")}), "no other records": file.SetOtherHeaderRecords([]string{}),
		"long program": file.SetProgram(&RINEXNavProgram{long, long, long}), "ionosphere label": file.SetIonosphereRows(rows), "no ionosphere records": file.SetIonosphereRows([]RINEXNavIonosphereRow{}),
		"reference time": file.SetTimeSystemCorrections(corrections), "no corrections": file.SetTimeSystemCorrections([]RINEXNavTimeSystemCorrection{}),
		"version": second(NewRINEXNavFile(5, 0)), "no file": second(ParseRINEXNavFile([]byte("no navigation file"))), "empty file": second(ParseRINEXNavFile(nil)),
	} {
		requireStatusCode(t, label, err, StatusInvalidArgument)
	}
	if navText(t, file) != text {
		t.Error("a refused value changed the file")
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	for _, err := range []error{second(file.Entries()), file.Append(sbas), file.AppendCopy(file, 0), file.Close(), second((*RINEXNavFile)(nil).Header())} {
		if err != nil && !errors.Is(err, ErrClosed) {
			t.Errorf("closed file: %v", err)
		}
	}
}

// navText402 is a RINEX 4.02 file with the blocks.
func navText402(blocks ...string) string {
	return navHeaderLine("     4.02           NAVIGATION DATA     M", "RINEX VERSION / TYPE") + navHeaderLine("", "END OF HEADER") + strings.Join(blocks, "")
}

func TestNavigationFramesOfASystemAndOfAnArea(t *testing.T) {
	frame := func(marker string, first []float64, rows ...[]float64) string {
		text := "> ION " + marker + "\n    2025 09 01 08 00 00" + navFields(first...) + "\n"
		for _, row := range rows {
			text += navRow(row...)
		}
		return text
	}
	l1nv := func(marker string, a0 float64) string {
		return frame(marker, []float64{2}, []float64{a0, 1.0e-8, -6.0e-8, -1.0e-7}, []float64{9.0e4, 1.0e5, -7.0e4, -5.0e5}, []float64{60, 100, 0, 40})
	}
	nequick := func(marker string) string {
		return frame(marker, []float64{3}, []float64{12, 0.5, 0.01, 1}, []float64{30, 90, -80, 0}, []float64{13, 0.6, 0.02, 0}, []float64{30, 90, 0, 40}, []float64{14, 0.7, 0.03, 1}, []float64{90, 130, -80, 40})
	}
	klobuchar := [][]float64{{0, 9.0e4, 0, 0}, {0}}
	stated := frame("J02 CNVX", []float64{1.0e-8, 0, 0}, []float64{0, 9.0e4, 0, 0}, []float64{0, 1})
	text := navText402(
		l1nv("I   L1NV KLOB", 2.0e-8), l1nv("I10 L1NV KLOB", 3.0e-8), nequick("I   L1NV NEQN"), nequick("I10 L1NV NEQN"),
		frame("G   LNAV", []float64{1.0e-8, 0, 0}, klobuchar...), frame("J02 CNVX WIDE", []float64{1.0e-8, 0, 0}, klobuchar...), frame("J02 CNVX JAPN", []float64{1.0e-8, 0, 0}, klobuchar...),
		stated,
		fmt.Sprintf("> STO R   FDMA\n    2025 09 01 00 00 00 %-18s %-18s %-18s\n", "GLUT", "", "UTC(SU)")+navRow(173500, -8.0e-8, 0, 0),
	)
	file := parseNavFile(t, text)
	if navText(t, file) != text {
		t.Error("the text differs")
	}
	entries := orbitalResult[[]RINEXNavEntry](t)(file.Entries())
	if len(entries) != 9 {
		t.Fatalf("%d entries", len(entries))
	}
	var satellites []string
	for _, entry := range entries {
		satellites = append(satellites, entry.SatelliteID)
		if entry.Value == nil {
			t.Errorf("an entry without a value: %+v", entry)
		}
	}
	if want := []string{"I", "I10", "I", "I10", "G", "J02", "J02", "J02", "R"}; !reflect.DeepEqual(satellites, want) {
		t.Errorf("satellites %v, want %v", satellites, want)
	}
	system := entries[0].Value.(RINEXNavIonosphereFrame)
	if system.SatelliteID != "" || system.System != GNSSSystemNavIC || system.Values[3] != 2.0e-8 {
		t.Errorf("frame of a system: %+v", system)
	}
	if offset := entries[8].Value.(RINEXNavSystemTimeOffset); offset.SatelliteID != "" || offset.System != GNSSSystemGLONASS {
		t.Errorf("time offset of a system: %+v", offset)
	}
	for i, want := range []float64{0, 1, 1} {
		if frame := entries[5+i].Value.(RINEXNavIonosphereFrame); !frame.HasRegionCode || frame.RegionCode != want {
			t.Errorf("QZSS frame %d: %+v", i, frame)
		}
	}
	area := KlobucharArea{LongitudeDeg: [2]float64{60, 100}, LatitudeDeg: [2]float64{0, 40}}
	if got := orbitalResult[RINEXNavIonosphereArea](t)(file.IonosphereArea(1)); got != (RINEXNavIonosphereArea{HasIssueOfData: true, IssueOfData: 2, HasArea: true, Area: area}) {
		t.Errorf("area: %+v", got)
	}
	if got := orbitalResult[RINEXNavIonosphereArea](t)(file.IonosphereArea(4)); got != (RINEXNavIonosphereArea{}) {
		t.Errorf("area of a GPS frame: %+v", got)
	}
	requireStatusCode(t, "area of another entry", second(file.IonosphereArea(2)), StatusInvalidArgument)
	regions := entries[3].Value.(RINEXNavNavICNeQuick)
	if regions.SatelliteID != "I10" || regions.IssueOfData != 3 || regions.Regions[1] != (RINEXNavNeQuickRegion{Coefficients: [3]float64{13, 0.6, 0.02}, HasDisturbanceFlag: true, LongitudeDeg: [2]float64{30, 90}, ModipDeg: [2]float64{0, 40}}) {
		t.Errorf("NeQuick-N: %+v", regions)
	}

	built := orbitalResource[*RINEXNavFile](t)(NewRINEXNavFile(4, 2))
	for i, entry := range entries {
		if err := built.Append(entry.Value); err != nil {
			t.Fatalf("entry %d: %v", i, err)
		}
	}
	// RINEX 4.02 states the area in the marker.
	want402 := strings.Replace(text, stated, frame("J02 CNVX JAPN", []float64{1.0e-8, 0, 0}, klobuchar...), 1)
	if got, want := navText(t, built), want402; got[strings.Index(got, "> ION"):] != want[strings.Index(want, "> ION"):] {
		t.Error("the file built from the values has another text")
	}
	// The satellite states the system.
	bare := entries[1].Value.(RINEXNavIonosphereFrame)
	bare.System = 0
	if err := built.Append(bare); err != nil {
		t.Error(err)
	}
	bare.System = GNSSSystemQZSS
	requireInvalidArgumentNaming(t, "another system", built.Append(bare), "I10")
	regions.SatelliteID = "G01"
	requireStatusCode(t, "NeQuick-N of GPS", built.Append(regions), StatusInvalidArgument)
	third := orbitalResource[*RINEXNavFile](t)(NewRINEXNavFile(3, 5))
	requireStatusCode(t, "a frame in RINEX 3", third.Append(entries[3].Value), StatusInvalidArgument)
}

func TestKlobucharArea(t *testing.T) {
	area := KlobucharArea{LongitudeDeg: [2]float64{60, 100}, LatitudeDeg: [2]float64{0, 40}}
	for _, c := range []struct {
		latitude, longitude float64
		want                bool
	}{{20, 80, true}, {40, 100, true}, {41, 80, false}, {20, 59, false}, {-1, 80, false}} {
		if got := orbitalResult[bool](t)(area.Contains(Geodetic{LatitudeRad: c.latitude * math.Pi / 180, LongitudeRad: c.longitude * math.Pi / 180})); got != c.want {
			t.Errorf("%+v: %v", c, got)
		}
	}
	area.LongitudeDeg = [2]float64{100, 60}
	requireStatusCode(t, "limits the wrong way round", second(area.Contains(Geodetic{})), StatusInvalidArgument)
	area.LongitudeDeg = [2]float64{math.NaN(), 60}
	requireStatusCode(t, "NaN limit", second(area.Contains(Geodetic{})), StatusInvalidArgument)
}

func TestNavigationFileRefusesWhatItsVersionCannotHold(t *testing.T) {
	source := parseNavFile(t, mixedNavigation(t))
	values := navValues(t, source)
	glonass := values[2].(GLONASSRecord)
	glonass.HasStatusFlags, glonass.StatusFlags = true, 1
	broadcast := orbitalResource[*RINEXNavFile](t)(ParseRINEXNavFile(readPositioningFixture(t, "nav/ESBC00DNK_R_20201770000_01D_MN.rnx")))
	var gps BroadcastRecord
	for _, value := range navValues(t, broadcast) {
		if record, ok := value.(BroadcastRecord); ok && record.SatelliteID[0] == 'G' {
			gps = record
			break
		}
	}
	fraction := gps
	fraction.Toc.TOWSeconds += 0.5
	for name, c := range map[string]struct {
		major, minor uint8
		value        RINEXNavValue
		field        string
	}{
		"GLONASS status flags in 3.04": {3, 4, glonass, "status_flags"},
		"clock epoch with a fraction":  {3, 4, fraction, "toc"},
	} {
		file := orbitalResource[*RINEXNavFile](t)(NewRINEXNavFile(c.major, c.minor))
		requireInvalidArgumentNaming(t, name, file.Append(c.value), c.field)
		if count := orbitalResult[int](t)(file.EntryCount()); count != 0 {
			t.Errorf("%s: %d entries", name, count)
		}
	}
	if err := orbitalResource[*RINEXNavFile](t)(NewRINEXNavFile(3, 5)).Append(glonass); err != nil {
		t.Errorf("status flags in 3.05: %v", err)
	}

	file := orbitalResource[*RINEXNavFile](t)(NewRINEXNavFile(4, 2))
	offset, orientation, frame := values[5].(RINEXNavSystemTimeOffset), values[6].(RINEXNavEarthOrientation), values[7].(RINEXNavIonosphereFrame)
	offset.A0S, orientation.XPArcsec[1], frame.Values[2] = math.NaN(), math.Inf(1), math.NaN()
	gps.Clock.AF1 = math.NaN()
	for i, value := range []RINEXNavValue{offset, orientation, frame, gps} {
		requireStatusCode(t, fmt.Sprintf("value %d that is no number", i), file.Append(value), StatusInvalidArgument)
	}
}

func TestNavigationHeaderIsBuiltFromItsParts(t *testing.T) {
	for _, text := range []string{
		mixedNavigation(t), string(readPositioningFixture(t, "nav/BRDC00GOP_R_20210010000_01D_MN.rnx")), string(readPositioningFixture(t, "nav/ESBC00DNK_R_20201770000_01D_MN.rnx")),
	} {
		file := parseNavFile(t, text)
		header := orbitalResult[RINEXNavHeader](t)(file.Header())
		built := orbitalResource[*RINEXNavFile](t)(NewRINEXNavFile(header.VersionMajor, header.VersionMinor))
		if err := built.SetHeader(header); err != nil {
			t.Fatal(err)
		}
		if got := orbitalResult[RINEXNavHeader](t)(parseNavFile(t, navText(t, built)).Header()); got != header {
			t.Errorf("header from its values: %+v, want %+v", got, header)
		}
		rows := orbitalResult[[]RINEXNavIonosphereRow](t)(file.IonosphereRows())
		corrections := orbitalResult[[]RINEXNavTimeSystemCorrection](t)(file.TimeSystemCorrections())
		program := orbitalResult[*RINEXNavProgram](t)(file.Program())
		comments, others := orbitalResult[[]string](t)(file.Comments()), orbitalResult[[]string](t)(file.OtherHeaderRecords())
		if len(comments) > 0 {
			if err := built.SetComments(comments); err != nil {
				t.Error(err)
			}
		}
		if len(others) > 0 {
			if err := built.SetOtherHeaderRecords(others); err != nil {
				t.Error(err)
			}
		}
		if err := errors.Join(built.SetIonosphereRows(rows), built.SetTimeSystemCorrections(corrections), built.SetProgram(program)); err != nil {
			t.Fatal(err)
		}
		back := parseNavFile(t, navText(t, built))
		for label, pair := range map[string][2]any{
			"ionosphere": {orbitalResult[[]RINEXNavIonosphereRow](t)(back.IonosphereRows()), rows}, "corrections": {orbitalResult[[]RINEXNavTimeSystemCorrection](t)(back.TimeSystemCorrections()), corrections},
			"program": {orbitalResult[*RINEXNavProgram](t)(back.Program()), program}, "comments": {orbitalResult[[]string](t)(back.Comments()), comments}, "other records": {orbitalResult[[]string](t)(back.OtherHeaderRecords()), others},
		} {
			if !reflect.DeepEqual(pair[0], pair[1]) {
				t.Errorf("%s: %+v, want %+v", label, pair[0], pair[1])
			}
		}
		if lines := orbitalResult[[]string](t)(file.HeaderLines()); !strings.HasPrefix(text, strings.Join(lines, "\n")) || len(lines) < 3 {
			t.Errorf("header lines: %q", lines)
		}
		if lines := orbitalResult[[]string](t)(built.HeaderLines()); len(lines) != 0 {
			t.Errorf("a header made in code has lines: %q", lines)
		}
	}
	file := parseNavFile(t, mixedNavigation(t))
	if err := errors.Join(file.SetProgram(nil), file.SetComments(nil), file.SetOtherHeaderRecords(nil), file.SetIonosphereRows(nil), file.SetTimeSystemCorrections(nil)); err != nil {
		t.Fatal(err)
	}
	if program := orbitalResult[*RINEXNavProgram](t)(file.Program()); program != nil {
		t.Errorf("program: %+v", program)
	}
	for _, label := range []string{"PGM / RUN BY", "COMMENT", "DOI", "IONOSPHERIC CORR", "TIME SYSTEM CORR"} {
		if strings.Contains(navText(t, file), label) {
			t.Errorf("%s is still there", label)
		}
	}
	if header := orbitalResult[RINEXNavHeader](t)(file.Header()); header.Ionosphere != (IONOCorrections{}) {
		t.Errorf("ionosphere without records: %+v", header.Ionosphere)
	}
}

func TestNavigationFilesAreSharedByGoroutines(t *testing.T) {
	text := mixedNavigation(t)
	first, other := parseNavFile(t, text), parseNavFile(t, text)
	var group sync.WaitGroup
	for range 4 {
		group.Add(1)
		go func() {
			defer group.Done()
			for i := range 20 {
				if err := errors.Join(first.AppendCopy(other, i%11), other.AppendCopy(first, i%11), second(first.Entries()), second(other.Encode()), first.RemoveEntry(0)); err != nil {
					t.Error(err)
				}
			}
		}()
	}
	group.Wait()
	if a, b := orbitalResult[int](t)(first.EntryCount()), orbitalResult[int](t)(other.EntryCount()); a != 11 || b != 11+80 {
		t.Errorf("%d and %d entries", a, b)
	}
	if bytes.Count(orbitalResult[[]byte](t)(other.Encode()), []byte("\n> ")) < 80 {
		t.Error("copies are missing in the text")
	}
}

func TestNavigationFileConvertsToItsVersion(t *testing.T) {
	// 24 June 2020 is a Wednesday, and the frame was sent at 11:30 UTC.
	record := navValues(t, parseNavFile(t, mixedNavigation(t)))[2].(GLONASSRecord)
	record.EpochUTCJ2000S, record.ToeUTCJ2000S, record.HasMessageFrameTime, record.MessageFrameTimeS = 646271100, 646271100, true, 300600
	// RINEX 2.11 and 3.04 have no place for the values of the fourth orbit line.
	record.HasStatusFlags, record.StatusFlags = false, 0
	record.HasL1L2GroupDelayFieldS, record.L1L2GroupDelayFieldS = false, 0
	record.HasURAI, record.URAI = false, 0
	record.HasHealthFlags, record.HealthFlags = false, 0
	frameTime := func(major, minor uint8, change func(*RINEXNavHeader)) float64 {
		t.Helper()
		file := orbitalResource[*RINEXNavFile](t)(NewRINEXNavFile(major, minor))
		header := orbitalResult[RINEXNavHeader](t)(file.Header())
		change(&header)
		if err := errors.Join(file.SetHeader(header), file.Append(record)); err != nil {
			t.Fatal(err)
		}
		if held := navValues(t, file)[0].(GLONASSRecord).MessageFrameTimeS; held != 300600 {
			t.Errorf("the file holds the time %v", held)
		}
		return navValues(t, parseNavFile(t, navText(t, file)))[0].(GLONASSRecord).MessageFrameTimeS
	}
	if got := frameTime(2, 11, func(h *RINEXNavHeader) { h.FileType, h.SatelliteSystem = 'G', 0 }); got != 41400 {
		t.Errorf("time in RINEX 2.11: %v", got)
	}
	if got := frameTime(3, 4, func(*RINEXNavHeader) {}); got != 300600 {
		t.Errorf("time in RINEX 3.04: %v", got)
	}

	// The message L1NV came with 4.02.
	offset := RINEXNavSystemTimeOffset{SatelliteID: "I10", System: GNSSSystemNavIC, MessageToken: "L1NV", OffsetCode: "IRUT", UTCID: "UTC(NPLI)", ReferenceEpoch: NavEpoch{Year: 2025, Month: 9, Day: 1}, TransmissionTimeSOW: 86400}
	requireInvalidArgumentNaming(t, "L1NV in 4.00", orbitalResource[*RINEXNavFile](t)(NewRINEXNavFile(4, 0)).Append(offset), "L1NV")
	if err := orbitalResource[*RINEXNavFile](t)(NewRINEXNavFile(4, 2)).Append(offset); err != nil {
		t.Errorf("L1NV in 4.02: %v", err)
	}
	early := strings.Replace(navText402(
		fmt.Sprintf("> STO I10 L1NV\n    2025 09 01 00 00 00 %-18s %-18s %-18s\n", "IRUT", "", "UTC(NPLI)")+navRow(86400, 1.0e-9, 0, 0)), "4.02", "4.00", 1)
	file := parseNavFile(t, early)
	if departures := orbitalResult[[]NavDeparture](t)(file.Departures()); navText(t, file) != early || len(departures) != 1 {
		t.Errorf("a file of 4.00 with L1NV: %+v\n%s", departures, navText(t, file))
	}

	// A QZSS frame without a code has none, and an LNAV frame of 4.02 has no place for one.
	frame := navText402("> ION J02 LNAV\n    2025 09 01 08 00 00" + navFields(1.0e-8, 0, 0) + "\n" + navRow(0, 9.0e4, 0, 0) + navRow(0))
	for _, version := range []string{"4.01", "4.02"} {
		value := navValues(t, parseNavFile(t, strings.Replace(frame, "4.02", version, 1)))[0].(RINEXNavIonosphereFrame)
		if value.HasRegionCode {
			t.Errorf("an area in %s: %+v", version, value)
		}
		value.HasRegionCode = true
		requireInvalidArgumentNaming(t, "an area of an LNAV frame", orbitalResource[*RINEXNavFile](t)(NewRINEXNavFile(4, 2)).Append(value), "region_code")
	}
	gps := RINEXNavIonosphereFrame{SatelliteID: "G01", System: GNSSSystemGPS, MessageToken: "LNAV", Model: RINEXNavIonosphereKlobuchar, TransmissionEpoch: NavEpoch{Year: 2025, Month: 9, Day: 1}, Values: [15]float64{1e-8, 0, 0, 0, 9e4}}
	for i := range 8 {
		gps.HasValue[i] = true
	}
	gps.HasRegionCode, gps.RegionCode = true, 1
	requireInvalidArgumentNaming(t, "an area of a GPS set", orbitalResource[*RINEXNavFile](t)(NewRINEXNavFile(4, 0)).Append(gps), "region_code")
}
