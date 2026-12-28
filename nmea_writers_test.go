//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"fmt"
	"math"
	"strings"
	"testing"
)

func pointer[T any](value T) *T { return &value }

func noonFix() NMEAFixFields {
	return NMEAFixFields{
		UTCSecondsOfDay: pointer(45319.0), Position: &NMEAPosition{LatitudeDeg: 48.1173, LongitudeDeg: -11.5166666667}, CoordinateDecimals: pointer(uint8(4)),
		SatellitesUsed: pointer(uint8(8)), HDOP: pointer(0.9), AltitudeMSLM: pointer(545.4), GeoidSeparationM: pointer(46.9),
	}
}

func TestWriteGGAFields(t *testing.T) {
	write := func(fix NMEAFixFields) (string, error) {
		return WriteNMEAGGAFields(NMEAGGAFields{Talker: "GP", Fix: fix, Quality: pointer(uint32(1))})
	}
	const want = "$GPGGA,123519.00,4807.0380,N,01131.0000,W,1,08,0.90,545.4,M,46.9,M,,*4B\r\n"
	if got := orbitalResult[string](t)(write(noonFix())); got != want {
		t.Errorf("wrote %q, want %q", got, want)
	}
	if got := orbitalResult[string](t)(WriteNMEAGGAFields(NMEAGGAFields{Talker: "GN"})); !strings.HasPrefix(got, "$GNGGA,,,,,,") {
		t.Errorf("without values: %q", got)
	}
	// The digits that are not stated are those of the other writer.
	fix := noonFix()
	fix.CoordinateDecimals = nil
	defaults := DefaultNMEAGGAOptions()
	line := orbitalResult[string](t)(write(fix))
	if minutes := strings.Split(line, ",")[2]; len(minutes) != len("4807.")+int(defaults.CoordinateDecimals) {
		t.Errorf("%q has not %d digits", line, defaults.CoordinateDecimals)
	}
	fix.CoordinateDecimals = pointer(uint8(0))
	if line := orbitalResult[string](t)(write(fix)); !strings.HasPrefix(strings.Split(line, ",")[2], "4807") || strings.Contains(strings.Split(line, ",")[2], "0380") {
		t.Errorf("no digits stated: %q", line)
	}
	for _, row := range []struct {
		name   string
		change func(*NMEAFixFields)
	}{
		{"latitude_deg", func(f *NMEAFixFields) { f.Position.LatitudeDeg = 91 }},
		{"longitude_deg", func(f *NMEAFixFields) { f.Position.LongitudeDeg = -180.5 }},
		{"latitude_deg", func(f *NMEAFixFields) { f.Position.LatitudeDeg = math.NaN() }},
		{"satellites_used", func(f *NMEAFixFields) { f.SatellitesUsed = pointer(uint8(100)) }},
		{"hdop", func(f *NMEAFixFields) { f.HDOP = pointer(-0.1) }},
		{"altitude_msl_m", func(f *NMEAFixFields) { f.AltitudeMSLM = pointer(math.Inf(1)) }},
		{"geoid_separation_m", func(f *NMEAFixFields) { f.GeoidSeparationM = pointer(math.NaN()) }},
		{"differential_age_s", func(f *NMEAFixFields) { f.DifferentialAgeS = pointer(-1.0) }},
		{"differential_station_id", func(f *NMEAFixFields) { f.DifferentialStationID = pointer(uint16(10000)) }},
		{"", func(f *NMEAFixFields) { f.UTCSecondsOfDay = pointer(90000.0) }},
	} {
		fix := noonFix()
		row.change(&fix)
		requireInvalidArgumentNaming(t, row.name, second(write(fix)), row.name)
	}
	for _, talker := range []string{"", "GPS", "G\x00"} {
		if err := second(WriteNMEAGGAFields(NMEAGGAFields{Talker: talker})); err == nil {
			t.Errorf("talker %q is accepted", talker)
		}
	}
}

func TestWriteOtherSentences(t *testing.T) {
	gns := func(modes string, status byte) (string, error) {
		return WriteNMEAGNS(NMEAGNSFields{Talker: "GN", Fix: noonFix(), ModeIndicator: modes, NavigationalStatus: status})
	}
	line := orbitalResult[string](t)(gns("AAN", 'S'))
	if !strings.HasPrefix(line, "$GNGNS,123519.00,4807.0380,N,01131.0000,W,AAN,08,") || !strings.Contains(line, ",,,S*") {
		t.Errorf("GNS: %q", line)
	}
	if line := orbitalResult[string](t)(gns("AAN", 0)); strings.Contains(line, ",S*") {
		t.Errorf("GNS without a status: %q", line)
	}
	requireStatusCode(t, "small letters", second(gns("aan", 0)), StatusInvalidArgument)

	for _, row := range []struct {
		want string
		got  func() (string, error)
	}{
		{"$GPHDT,274.07,T*03\r\n", func() (string, error) { return WriteNMEAHDT("GP", pointer(274.07)) }},
		{"$GNTHS,244.28,A*11\r\n", func() (string, error) { return WriteNMEATHS("GN", pointer(244.28), 'A') }},
		{"$APROT,0.013,A*35\r\n", func() (string, error) { return WriteNMEAROT("AP", pointer(0.013), 'A') }},
	} {
		if got := orbitalResult[string](t)(row.got()); got != row.want {
			t.Errorf("wrote %q, want %q", got, row.want)
		}
	}
	if line := orbitalResult[string](t)(WriteNMEAHDT("GP", nil)); !strings.HasPrefix(line, "$GPHDT,,T*") {
		t.Errorf("HDT without a heading: %q", line)
	}
	for name, err := range map[string]error{
		"heading above 360": second(WriteNMEAHDT("GP", pointer(361.0))), "heading": second(WriteNMEAHDT("GP", pointer(math.NaN()))),
		"long talker": second(WriteNMEAHDT("GPS", pointer(1.0))), "no talker": second(WriteNMEAHDT("", pointer(1.0))),
		"mode": second(WriteNMEATHS("GN", pointer(1.0), ',')), "rate": second(WriteNMEAROT("AP", pointer(math.NaN()), 'A')),
		"address": second(WriteNMEAProprietary("GPGGA", nil, true)), "separator": second(WriteNMEAProprietary("PUBX", []string{"1,2"}, true)),
	} {
		if err == nil {
			t.Errorf("%s: accepted", name)
		}
	}

	fields := []string{"00", "", "12.5"}
	if got := orbitalResult[string](t)(WriteNMEAProprietary("PUBX", fields, false)); got != "$PUBX,00,,12.5\r\n" {
		t.Errorf("without a checksum: %q", got)
	}
	sum := byte(0)
	for _, value := range []byte("PUBX,00,,12.5") {
		sum ^= value
	}
	if got := orbitalResult[string](t)(WriteNMEAProprietary("PUBX", fields, true)); got != fmt.Sprintf("$PUBX,00,,12.5*%02X\r\n", sum) {
		t.Errorf("with a checksum: %q", got)
	}
}

func TestNMEAAccumulatorTakesADateAndALimit(t *testing.T) {
	line := orbitalResult[string](t)(WriteNMEAGGAFields(NMEAGGAFields{Talker: "GP", Fix: noonFix(), Quality: pointer(uint32(1))}))
	epochs := func(options *NMEAAccumulatorOptions) NMEAChunkSummary {
		t.Helper()
		return orbitalResult[NMEAChunkSummary](t)(orbitalResource[*NMEAAccumulator](t)(NewNMEAAccumulatorWithOptions(options)).Push([]byte(strings.Repeat(line, 20))))
	}
	if got := epochs(&NMEAAccumulatorOptions{MaxSentencesPerEpoch: 16}); got.SentenceCount != 20 || got.CompletedEpochCount != 1 {
		t.Errorf("with a limit of 16: %+v", got)
	}
	for _, options := range []*NMEAAccumulatorOptions{nil, {}} {
		if got := epochs(options); got.SentenceCount != 20 || got.CompletedEpochCount != 0 {
			t.Errorf("with the limit of the engine: %+v", got)
		}
	}
	dated := orbitalResource[*NMEAAccumulator](t)(NewNMEAAccumulatorWithOptions(&NMEAAccumulatorOptions{Date: &NMEADate{Year: 2020, Month: 2, Day: 29}}))
	_ = orbitalResult[NMEAChunkSummary](t)(dated.Push([]byte(line)))
	_ = orbitalResult[NMEAChunkSummary](t)(dated.Finish())
	rows := orbitalResult[[]NMEAEpochRecord](t)(dated.EpochRecords())
	if len(rows) != 1 || rows[0].Date == nil || *rows[0].Date != (NMEADate{Year: 2020, Month: 2, Day: 29}) {
		t.Errorf("the epoch has not the stated date: %+v", rows)
	}
	for name, options := range map[string]NMEAAccumulatorOptions{
		"date": {Date: &NMEADate{Year: 2021, Month: 2, Day: 29}}, "limit": {MaxSentencesPerEpoch: 15}, "negative limit": {MaxSentencesPerEpoch: -1},
	} {
		if err := second(NewNMEAAccumulatorWithOptions(&options)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
