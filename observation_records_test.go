//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"bytes"
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

func parseObservations(t *testing.T, name string) *RINEXObservation {
	t.Helper()
	return orbitalResource[*RINEXObservation](t)(ParseRINEXObservation(readPositioningFixture(t, name)))
}

func TestEpochDetailsOfAnObservationFile(t *testing.T) {
	obs := parseObservations(t, "obs/rinex211_table_a7_example.rnx")
	details := make([]RINEXObservationEpochDetails, orbitalResult[int](t)(obs.EpochCount()))
	flags := map[uint8]int{}
	for i := range details {
		details[i] = orbitalResult[RINEXObservationEpochDetails](t)(obs.EpochDetails(i))
		flags[details[i].Flag]++
	}
	first := details[0]
	if !first.HasEpoch || first.Epoch != (CivilDateTime{Year: 2005, Month: 3, Day: 24, Hour: 13, Minute: 10, Second: 36}) || first.SatelliteCount != 4 || first.DeclaredRecordCount != 4 ||
		!first.HasReceiverClockOffset || first.ReceiverClockOffsetS != -.123456789 || first.HasPicoseconds || first.EventRecords != nil || first.CycleSlips != nil {
		t.Errorf("first epoch: %+v", first)
	}
	event := details[1]
	if event.Flag != 4 || event.DeclaredRecordCount != 4 || len(event.EventRecords) != 4 || !strings.HasPrefix(event.EventRecords[1], "  *** WAVELENGTH FACTOR CHANGED") || event.HasReceiverClockOffset {
		t.Errorf("event: %+v", event)
	}
	blank, slips := false, 0
	for i, one := range details {
		blank = blank || one.Flag == 4 && !one.HasEpoch
		if one.Flag != 6 {
			continue
		}
		slips++
		var values []float64
		for _, slip := range one.CycleSlips {
			if slip.HasValue {
				values = append(values, slip.Value)
			}
		}
		if want := []float64{0, -.5, 123456789, -9876543.5}; !reflect.DeepEqual(values, want) {
			t.Errorf("cycle slips %v, want %v", values, want)
		}
		if rows := orbitalResult[[]RINEXObservationValue](t)(obs.Values(i)); len(rows) != 0 {
			t.Errorf("cycle slips as observations: %+v", rows)
		}
	}
	if !blank || slips != 1 || flags[0] == 0 {
		t.Errorf("event without an epoch %v, epochs with cycle slips %d, flags %v", blank, slips, flags)
	}
	if _, err := obs.EpochDetails(len(details)); err == nil {
		t.Error("an epoch after the last is read")
	}
	if _, err := (*RINEXObservation)(nil).EpochDetails(0); !errors.Is(err, ErrClosed) {
		t.Errorf("no file: %v", err)
	}

	clocks := parseObservations(t, "obs/crinex_event_clocks_v3.rnx")
	last := orbitalResult[RINEXObservationEpochDetails](t)(clocks.EpochDetails(2))
	if !last.HasReceiverClockOffset || last.ReceiverClockOffsetS != 2e-6 {
		t.Errorf("RINEX 3 epoch: %+v", last)
	}
	text := strings.Replace(string(readPositioningFixture(t, "obs/crinex_event_clocks_v3.rnx")), "     3.05  ", "     4.02  ", 1)
	text = strings.Replace(text, "> 2020 01 01 00 00  0.0000000  0  1        .000001000000", "> 2020 01 01 00 00  0.0000000  0  1       0.000001000000 01234", 1)
	picoseconds := orbitalResource[*RINEXObservation](t)(ParseRINEXObservation([]byte(text)))
	if v := orbitalResult[RINEXObservationEpochDetails](t)(picoseconds.EpochDetails(0)); !v.HasPicoseconds || v.Picoseconds != 1234 {
		t.Errorf("RINEX 4 epoch: %+v", v)
	}
}

func TestObservationsOfStatedCodes(t *testing.T) {
	obs := parseObservations(t, "obs/ESBC00DNK_R_20201770000_01D_30S_MO_trim.rnx")
	all := orbitalResult[[]RINEXObservationValue](t)(obs.Values(0))
	if got := orbitalResult[[]RINEXObservationValue](t)(obs.ValuesWithFilter(0, nil)); !reflect.DeepEqual(got, all) {
		t.Error("nil selections leave values out")
	}
	var want []RINEXObservationValue
	for _, row := range all {
		if row.SatelliteID[0] == 'E' || row.SatelliteID[0] == 'G' && (row.Code == "C1C" || row.Code == "L5Q") {
			want = append(want, row)
		}
	}
	got := orbitalResult[[]RINEXObservationValue](t)(obs.ValuesWithFilter(0, []RINEXObservationCodeSelection{{System: GNSSSystemGPS, Codes: []string{"C1C", "L5Q"}}, {System: GNSSSystemGalileo}}))
	if len(want) == 0 || !reflect.DeepEqual(got, want) {
		t.Errorf("%d values, want %d", len(got), len(want))
	}

	second := []RINEXObservationCodeSelection{{System: GNSSSystemGPS, Codes: []string{"C5Q", "C2W"}}}
	values := map[string]float64{}
	for _, row := range all {
		if row.HasValue {
			values[row.SatelliteID+row.Code] = row.Value
		}
	}
	ranges := orbitalResult[[]RINEXPseudorange](t)(obs.PseudorangesWithPolicy(0, RINEXPseudorangePolicy{Selections: second}))
	first := 0
	for _, row := range ranges {
		value, ok := values[row.SatelliteID+"C5Q"]
		if ok {
			first++
		} else {
			value = values[row.SatelliteID+"C2W"]
		}
		if row.SatelliteID[0] != 'G' || row.PseudorangeM != value {
			t.Errorf("%s: %v, want %v", row.SatelliteID, row.PseudorangeM, value)
		}
	}
	if first == 0 || first == len(ranges) {
		t.Errorf("%d of %d satellites have the first code", first, len(ranges))
	}
	usual := orbitalResult[[]RINEXPseudorange](t)(obs.Pseudoranges(0))
	if got := orbitalResult[[]RINEXPseudorange](t)(obs.PseudorangesWithPolicy(0, RINEXPseudorangePolicy{KeepDefaults: true})); !reflect.DeepEqual(got, usual) {
		t.Error("the default codes give other pseudoranges")
	}
	mixed := orbitalResult[[]RINEXPseudorange](t)(obs.PseudorangesWithPolicy(0, RINEXPseudorangePolicy{Selections: second, KeepDefaults: true}))
	if len(mixed) <= len(ranges) {
		t.Errorf("%d pseudoranges with the other systems, %d without", len(mixed), len(ranges))
	}

	for name, err := range map[string]error{
		"no selection":       secondOf(obs.PseudorangesWithPolicy(0, RINEXPseudorangePolicy{})),
		"empty selections":   secondOf(obs.ValuesWithFilter(0, []RINEXObservationCodeSelection{})),
		"empty codes":        secondOf(obs.ValuesWithFilter(0, []RINEXObservationCodeSelection{{Codes: []string{}}})),
		"codes of a system":  secondOf(obs.PseudorangesWithPolicy(0, RINEXPseudorangePolicy{Selections: []RINEXObservationCodeSelection{{System: GNSSSystemGPS}}})),
		"a phase":            secondOf(obs.PseudorangesWithPolicy(0, RINEXPseudorangePolicy{Selections: []RINEXObservationCodeSelection{{Codes: []string{"L1C"}}}})),
		"a code twice":       secondOf(obs.PseudorangesWithPolicy(0, RINEXPseudorangePolicy{Selections: []RINEXObservationCodeSelection{{Codes: []string{"C1C", "C1C"}}}})),
		"a system without a": secondOf(obs.ValuesWithFilter(0, []RINEXObservationCodeSelection{{System: 99}})),
	} {
		requireStatusCode(t, name, err, StatusInvalidArgument)
	}
}

func secondOf[T any](_ T, err error) error { return err }

func TestEditObservationHeader(t *testing.T) {
	obs := parseObservations(t, "obs/ESBC00DNK_R_20201770000_01D_30S_MO_trim.rnx")
	before := orbitalResult[[]byte](t)(obs.RINEXText())
	marker, observer, receiver, number, height, position := "NEWMARK", "SOMEONE", "RX TYPE", "42", 1.5, [3]float64{3582105, 532589, 5232754}
	changes := orbitalResult[[]RINEXObservationHeaderChange](t)(obs.EditHeader(RINEXObservationHeaderEdit{
		MarkerName: &marker, ClearMarkerNumber: true, Observer: &observer, ReceiverType: &receiver, AntennaHeightM: &height, ApproxPositionM: &position,
	}))
	olds := map[string]bool{}
	for _, change := range changes {
		if change.Field == "" || !change.HasOldValue {
			t.Errorf("change %+v", change)
		}
		olds[change.OldValue] = true
	}
	if !olds["ESBC00DNK"] || !olds["10118M001"] {
		t.Errorf("changes: %+v", changes)
	}
	header := orbitalResult[RINEXObservationHeader](t)(obs.Header())
	if header.MarkerName != marker || header.ApproxPositionM != position || header.AntennaDeltaHENM != [3]float64{height, 0, 0} {
		t.Errorf("header: %+v", header)
	}
	after := orbitalResult[[]byte](t)(obs.RINEXText())
	if bytes.Contains(after, []byte("MARKER NUMBER")) || !bytes.Contains(after, []byte("RX TYPE")) || bytes.Contains(after, []byte("POLARX5")) {
		t.Errorf("text after the change: %.900s", after)
	}
	if _, rest, _ := bytes.Cut(before, []byte("END OF HEADER")); !bytes.HasSuffix(after, rest) {
		t.Error("the change of the header changes an observation")
	}
	if again := orbitalResult[[]RINEXObservationHeaderChange](t)(obs.EditHeader(RINEXObservationHeaderEdit{MarkerName: &marker})); len(again) != 0 {
		t.Errorf("the same name again: %+v", again)
	}
	long, nan := strings.Repeat("x", 61), [2]float64{math.NaN(), 0}
	for name, edit := range map[string]RINEXObservationHeaderEdit{
		"no change": {}, "long name": {Observer: &observer, MarkerName: &long}, "number and its removal": {MarkerNumber: &number, ClearMarkerNumber: true},
		"receiver number alone": {ReceiverNumber: &number}, "antenna number alone": {AntennaNumber: &number}, "an offset that is no number": {AntennaEccentricityENM: &nan},
	} {
		requireStatusCode(t, name, secondOf(obs.EditHeader(edit)), StatusInvalidArgument)
	}
	if !bytes.Equal(orbitalResult[[]byte](t)(obs.RINEXText()), after) {
		t.Error("a refused change has an effect")
	}
}

func TestBandFrequencies(t *testing.T) {
	channel := int8(-4)
	for _, c := range []struct {
		system  GNSSSystem
		band    string
		channel *int8
		want    float64
	}{
		{GNSSSystemGPS, "1", nil, 1575.42e6}, {GNSSSystemGPS, "5", nil, 1176.45e6}, {GNSSSystemGalileo, "8", nil, 1191.795e6}, {GNSSSystemGLONASS, "1", &channel, 1602e6 - 4*562.5e3},
	} {
		if got, err := RINEXBandFrequency(c.system, c.band, c.channel); err != nil || got != c.want {
			t.Errorf("band %s: %v, %v, want %v", c.band, got, err, c.want)
		}
		if got, err := RINEXBandWavelength(c.system, c.band, c.channel); err != nil || got != 299792458/c.want {
			t.Errorf("wavelength of band %s: %v, %v", c.band, got, err)
		}
	}
	for _, err := range []error{secondOf(RINEXBandFrequency(GNSSSystemGLONASS, "1", nil)), secondOf(RINEXBandFrequency(GNSSSystemGPS, "9", nil)), secondOf(RINEXBandWavelength(GNSSSystemGPS, "12", nil))} {
		if err == nil {
			t.Error("a band without a frequency has one")
		}
	}
}

func TestMultipathOfOwnObservations(t *testing.T) {
	const f1, f2 = 1575.42e6, 1227.6e6
	const p, l1, l2 = 22000003.5, 22000001.25, 22000000.75
	ratio := f1 * f1 / (f2 * f2)
	want := p - (1+2/(ratio-1))*l1 + 2/(ratio-1)*l2
	if got, err := MultipathCombinationM(p, l1, l2, f1, f2); err != nil || math.Abs(got-want) > 2e-8 {
		t.Errorf("combination %v, %v, want %v", got, err, want)
	}
	if got, err := MultipathArcRMSM([]float64{4, 6, 4, 6}); err != nil || got != 1 {
		t.Errorf("RMS of an arc %v, %v", got, err)
	}
	for name, err := range map[string]error{"equal frequencies": secondOf(MultipathCombinationM(p, l1, l2, f1, f1)), "no number": secondOf(MultipathCombinationM(math.NaN(), l1, l2, f1, f2)), "no values": secondOf(MultipathArcRMSM(nil))} {
		requireStatusCode(t, name, err, StatusInvalidArgument)
	}
}

func TestCRINEXStream(t *testing.T) {
	for _, name := range []string{"obs/algo0010_2015001_v1_trim", "obs/ESBC00DNK_R_20201770000_01D_30S_MO_trim", "obs/crinex_event_clocks_v3"} {
		text := readPositioningFixture(t, name+".rnx")
		compact, err := EncodeCRINEX(text)
		if err != nil {
			t.Fatal(err)
		}
		stream := orbitalResource[*CRINEXStream](t)(ParseCRINEXStream(compact))
		epochs, lines := orbitalResult[[]CRINEXEpoch](t)(stream.Epochs()), orbitalResult[[]string](t)(stream.HeaderLines())
		version := orbitalResult[CRINEXVersion](t)(stream.Version())
		if len(epochs) == 0 || len(epochs) != orbitalResult[int](t)(stream.EpochCount()) || !strings.Contains(lines[len(lines)-1], "END OF HEADER") {
			t.Fatalf("%s: %d epochs, header %q", name, len(epochs), lines)
		}
		if one := orbitalResult[CRINEXEpoch](t)(stream.Epoch(len(epochs) - 1)); !reflect.DeepEqual(one, epochs[len(epochs)-1]) {
			t.Errorf("%s: last epoch %+v", name, one)
		}
		built := orbitalResource[*CRINEXStream](t)(NewCRINEXStream(version, []byte(strings.Join(lines, "\n")+"\n")))
		for i, epoch := range epochs {
			if err := built.Append(epoch); err != nil {
				t.Fatalf("%s: epoch %d: %v", name, i, err)
			}
		}
		if !reflect.DeepEqual(orbitalResult[[]CRINEXEpoch](t)(built.Epochs()), epochs) {
			t.Errorf("%s: the epochs differ", name)
		}
		decoded := orbitalResult[[]byte](t)(DecodeCRINEX(orbitalResult[[]byte](t)(built.Encode())))
		if want := orbitalResult[[]byte](t)(DecodeCRINEX(compact)); !bytes.Equal(decoded, want) {
			t.Errorf("%s: the observations differ", name)
		}
	}
}

func TestRecordsOfACRINEXStream(t *testing.T) {
	compact := orbitalResult[[]byte](t)(EncodeCRINEX(readPositioningFixture(t, "obs/crinex_event_clocks_v3.rnx")))
	stream := orbitalResource[*CRINEXStream](t)(ParseCRINEXStream(compact))
	epochs := orbitalResult[[]CRINEXEpoch](t)(stream.Epochs())
	last := epochs[len(epochs)-1]
	want := []CRINEXSatellite{{Satellite: "G01", Values: []CRINEXValue{{true, 20000001000}}, Flags: "  "}}
	if !last.HasClock || last.Clock != 2000000 || !reflect.DeepEqual(last.Satellites, want) || !epochs[1].Event {
		t.Errorf("epochs: %+v", epochs)
	}
	encoded := orbitalResult[[]byte](t)(stream.Encode())
	satellites := last
	satellites.Satellites = append(satellites.Satellites, want[0])
	event := epochs[1]
	event.HasClock = true
	lines := last
	lines.EventLines = []string{"a line"}
	digits := last
	digits.HasPicoseconds, digits.Picoseconds = true, "12"
	for name, epoch := range map[string]CRINEXEpoch{"more satellites than the line": satellites, "event with a clock": event, "event lines of an epoch": lines, "two digits": digits, "no line": {}} {
		requireStatusCode(t, name, stream.Append(epoch), StatusInvalidArgument)
	}
	if !bytes.Equal(orbitalResult[[]byte](t)(stream.Encode()), encoded) {
		t.Error("a refused record changes the file")
	}
	for name, err := range map[string]error{
		"no file": secondOf(ParseCRINEXStream([]byte("no file"))), "empty file": secondOf(ParseCRINEXStream(nil)),
		"version 2": secondOf(NewCRINEXStream(2, []byte("END OF HEADER\n"))), "after the last": secondOf(stream.Epoch(len(epochs))),
	} {
		if err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if err := stream.Close(); err != nil {
		t.Fatal(err)
	}
	for _, err := range []error{stream.Append(last), secondOf(stream.Epochs()), secondOf((*CRINEXStream)(nil).Version())} {
		if !errors.Is(err, ErrClosed) {
			t.Errorf("closed file: %v", err)
		}
	}
}

func slantGrid(t *testing.T, missing bool) *TECGrid {
	t.Helper()
	input := TECGridInput{EpochsUnixNanos: []float64{0, 3600e9}, LatitudesDeg: []float64{-10, 0, 10}, LongitudesDeg: []float64{-20, 0, 20}}
	for i := range 18 {
		input.ValuesTECU = append(input.ValuesTECU, 20)
		input.Presence = append(input.Presence, !missing || i%9 != 8)
	}
	grid, refused, err := NewTECGrid(input)
	if refused != nil || err != nil {
		t.Fatal(refused, err)
	}
	closeAfterTest(t, grid)
	return grid
}

func TestSlantTECOfAGrid(t *testing.T) {
	grid := slantGrid(t, false)
	options := orbitalResult[TECGridSlantOptions](t)(DefaultTECGridSlantOptions())
	receiver, up := [3]float64{6378137, 0, 0}, [3]float64{26378137, 0, 0}
	elevation := math.Pi / 6
	low := [3]float64{receiver[0] + 2e7*math.Sin(elevation), 2e7 * math.Cos(elevation), 0}
	sine := options.EarthRadiusM * math.Cos(elevation) / (options.EarthRadiusM + options.ShellHeightM)
	for _, c := range []struct {
		satellite [3]float64
		factor    float64
	}{{up, 1}, {low, 1 / math.Sqrt(1-sine*sine)}} {
		tec, refused, err := grid.SlantTEC(1800e9, c.satellite, receiver, nil)
		if refused != nil || err != nil {
			t.Fatal(refused, err)
		}
		if math.Abs(tec.VTECTECU-20) > 1e-12 || math.Abs(tec.STECTECU-20*c.factor) > 1e-9 || tec.Degraded.HasGap {
			t.Errorf("%+v, want a factor of %v", tec, c.factor)
		}
		delay, refused, err := grid.SlantDelay(1800e9, 1575.42e6, c.satellite, receiver, &options)
		if want := 40.308193e16 * tec.STECTECU / 1575.42e6 / 1575.42e6; refused != nil || err != nil || math.Abs(delay.DelayM-want) > 1e-12 {
			t.Errorf("delay %+v, %v, %v, want %v", delay, refused, err, want)
		}
	}
	for name, change := range map[string]func(*TECGridSlantOptions){
		"radius": func(v *TECGridSlantOptions) { v.EarthRadiusM = math.NaN() }, "policy": func(v *TECGridSlantOptions) { v.MissingNodes = 9 },
	} {
		bad := options
		change(&bad)
		if _, refused, err := grid.SlantTEC(0, up, receiver, &bad); refused == nil && err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if _, refused, err := grid.SlantTEC(7200e9, up, receiver, nil); err != nil || refused == nil || refused.Kind != TECGridErrorOutOfBounds || refused.Axis != TECGridAxisEpoch {
		t.Errorf("an epoch after the grid: %+v, %v", refused, err)
	}
	if _, _, err := (*TECGrid)(nil).SlantDelay(0, 1e9, up, receiver, nil); !errors.Is(err, ErrClosed) {
		t.Errorf("no grid: %v", err)
	}
}

func TestSlantTECWithAFunctionOfTheCaller(t *testing.T) {
	grid := slantGrid(t, true)
	options := orbitalResult[TECGridSlantOptions](t)(DefaultTECGridSlantOptions())
	receiver, satellite := [3]float64{6378137, 0, 0}, [3]float64{26378137, 0, 0}
	var asked [][3]float64
	place := [3]float64{10, 5, 0}
	options.ToGeodetic = func(position [3]float64) ([3]float64, error) {
		asked = append(asked, position)
		return place, nil
	}
	slant := func() (TECGridSlantTEC, *TECGridError, error) { return grid.SlantTEC(0, satellite, receiver, &options) }
	if _, refused, err := slant(); err != nil || refused == nil || refused.Kind != TECGridErrorNodesNotAvailable || !refused.HasGap {
		t.Errorf("a missing node: %+v, %v", refused, err)
	}
	options.MissingNodes = IONEXMissingNodesRenormalize
	if tec, refused, err := slant(); refused != nil || err != nil || math.Abs(tec.VTECTECU-20) > 1e-12 || !tec.Degraded.HasGap {
		t.Errorf("renormalized: %+v, %v, %v", tec, refused, err)
	}
	if len(asked) != 2 || asked[0] == receiver {
		t.Errorf("the function was called for %v", asked)
	}
	asked = nil
	options.ToGeodetic = func(position [3]float64) ([3]float64, error) {
		asked = append(asked, position)
		if len(asked) == 1 {
			return [3]float64{math.NaN(), 0, 0}, nil
		}
		return [3]float64{-5, 0, 0}, nil
	}
	if tec, refused, err := slant(); refused != nil || err != nil || tec.VTECTECU != 20 || len(asked) != 2 || asked[1] != receiver {
		t.Errorf("a point without coordinates: %+v, %v, %v, called for %v", tec, refused, err, asked)
	}
	own := errors.New("no coordinates")
	options.ToGeodetic = func([3]float64) ([3]float64, error) { return [3]float64{}, own }
	if _, refused, err := slant(); refused != nil || err != own {
		t.Errorf("error of the function: %v, %v", refused, err)
	}
	options.ToGeodetic = func([3]float64) ([3]float64, error) { panic(own) }
	func() {
		defer func() {
			if got := recover(); got != own {
				t.Errorf("panic %v", got)
			}
		}()
		_, _, _ = slant()
	}()
	if _, refused, err := grid.SlantTEC(0, satellite, receiver, nil); refused != nil || err != nil {
		t.Errorf("after a panic: %v, %v", refused, err)
	}
}
