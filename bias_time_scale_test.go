//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"fmt"
	"reflect"
	"testing"
)

// TestBiasLookupTimeScale checks that a stated scale is the one of the query: the
// scale of the product gives the same result as no scale, another one is refused.
func TestBiasLookupTimeScale(t *testing.T) {
	set := orbitalResource[*BiasSet](t)(ParseBiasSINEX(readPositioningFixture(t, "bias/edge.bia")))
	product := orbitalResult[TimeScale](t)(set.TimeScale())
	other := GPST
	if product == GPST {
		other = BDT
	}
	epoch := BiasEpoch{Year: 2020, DayOfYear: 1}
	for name, lookup := range map[string]struct {
		unstated func() (BiasLookup, error)
		stated   func(TimeScale) (BiasLookup, error)
	}{
		"code OSB": {
			func() (BiasLookup, error) { return set.CodeOSBLookup("G01", "C1C", epoch) },
			func(scale TimeScale) (BiasLookup, error) {
				return set.CodeOSBLookupInTimeScale("G01", "C1C", epoch, scale)
			},
		},
		"phase OSB": {
			func() (BiasLookup, error) { return set.PhaseOSBLookup("G01", "L1C", epoch, false, 0) },
			func(scale TimeScale) (BiasLookup, error) {
				return set.PhaseOSBLookupInTimeScale("G01", "L1C", epoch, scale, false, 0)
			},
		},
		"code DSB": {
			func() (BiasLookup, error) { return set.CodeDSBLookup("G01", "C1C", "C1W", epoch) },
			func(scale TimeScale) (BiasLookup, error) {
				return set.CodeDSBLookupInTimeScale("G01", "C1C", "C1W", epoch, scale)
			},
		},
	} {
		want := orbitalResult[BiasLookup](t)(lookup.unstated())
		if want.Status != BiasLookupAvailable {
			t.Fatalf("%s: status %v", name, want.Status)
		}
		if got := orbitalResult[BiasLookup](t)(lookup.stated(product)); !reflect.DeepEqual(got, want) {
			t.Errorf("%s in the scale of the product: %+v, want %+v", name, got, want)
		}
		refused := orbitalResult[BiasLookup](t)(lookup.stated(other))
		if refused.Status != BiasLookupUnsupportedScale || !refused.HasQueryTimeScale || refused.QueryTimeScale != other ||
			!refused.HasProductTimeScale || refused.ProductTimeScale != product {
			t.Errorf("%s in another scale: %+v", name, refused)
		}
		if found, err := lookup.stated(TimeScale(99)); err == nil {
			t.Errorf("%s in an unknown scale: %+v", name, found)
		}
	}
}

// TestCodeDCBTimeScale checks that a CODE file whose scale is not stated is read in
// GPST, with and without options, and that a stated scale applies, also UTC.
func TestCodeDCBTimeScale(t *testing.T) {
	content := readPositioningFixture(t, "bias/P1C1_RINEX.DCB")
	options := CodeDCBOptions{Obs1: "P1", Obs2: "C1", Year: 2026, Month: 6}
	for name, test := range map[string]struct {
		state func(*CodeDCBOptions)
		want  TimeScale
	}{
		"not stated":         {func(*CodeDCBOptions) {}, GPST},
		"GPST":               {func(o *CodeDCBOptions) { o.TimeScale = GPST }, GPST},
		"UTC":                {func(o *CodeDCBOptions) { o.TimeScale, o.HasTimeScale = UTC, true }, UTC},
		"BDT":                {func(o *CodeDCBOptions) { o.TimeScale, o.HasTimeScale = BDT, true }, BDT},
		"BDT without a flag": {func(o *CodeDCBOptions) { o.TimeScale = BDT }, BDT},
	} {
		stated := options
		test.state(&stated)
		set := orbitalResource[*BiasSet](t)(ParseCodeDCB(content, &stated))
		if got := orbitalResult[TimeScale](t)(set.TimeScale()); got != test.want {
			t.Errorf("%s: time scale %v, want %v", name, got, test.want)
		}
		epoch := BiasEpoch{Year: 2026, DayOfYear: 160}
		found := orbitalResult[BiasLookup](t)(set.CodeDSBLookupInTimeScale("G01", "C1W", "C1C", epoch, GPST))
		want := BiasLookupAvailable
		if test.want != GPST {
			want = BiasLookupUnsupportedScale
		}
		if found.Status != want {
			t.Errorf("%s: a lookup in GPST has the status %v, want %v", name, found.Status, want)
		}
	}
}

// TestKlobucharSetOfZerosIsNotTransmitted checks that eight zeros in a navigation
// header count as no set, and that a set with one other value is kept.
func TestKlobucharSetOfZerosIsNotTransmitted(t *testing.T) {
	line := func(text, label string) string { return fmt.Sprintf("%-60s%s\n", text, label) }
	set := func(name string, values [4]float64) string {
		text := name + " "
		for _, value := range values {
			text += fmt.Sprintf("%12.4E", value)
		}
		return line(text, "IONOSPHERIC CORR")
	}
	parse := func(gps, beidou [4]float64) IONOCorrections {
		header := line("     3.04           N: GNSS NAV DATA    M: MIXED", "RINEX VERSION / TYPE") +
			set("GPSA", gps) + set("GPSB", [4]float64{}) + set("BDSA", beidou) + set("BDSB", [4]float64{}) +
			line("", "END OF HEADER")
		return orbitalResult[IONOCorrections](t)(ParseRINEXIONOCorrections([]byte(header)))
	}
	stated := [4]float64{1e-8, 0, 0, 0}
	if got := parse(stated, [4]float64{}); !got.GPSPresent || got.GPSAlpha != stated || got.BeiDouPresent {
		t.Errorf("BeiDou zeros: %+v", got)
	}
	if got := parse([4]float64{}, stated); got.GPSPresent || !got.BeiDouPresent || got.BeiDouAlpha != stated {
		t.Errorf("GPS zeros: %+v", got)
	}
}
