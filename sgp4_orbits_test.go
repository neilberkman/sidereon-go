//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"
	"time"
)

// decayedLine1 has a drag that brings the satellite down within weeks.
const decayedLine1 = "1 25544U 98067A   18184.80969102  .00001614  00000-0  99999-1 0  9999"

var (
	orbitStation = PassStation{LatitudeDeg: 37.7749, LongitudeDeg: -122.4194, AltitudeM: 15}
	orbitStart   = time.Date(2018, 7, 4, 0, 0, 0, 0, time.UTC)
	// lateStart is after the end of the UT1 table.
	lateStart = time.Date(2050, 1, 1, 0, 0, 0, 0, time.UTC)
)

func orbitTLE(t *testing.T, line2 string) *TLE {
	t.Helper()
	return orbitalResource[*TLE](t)(ParseTLE(fixtureISSLine1, line2))
}

func orbitSatellite(t *testing.T, line2 string) *SGP4Satellite {
	t.Helper()
	return orbitalResource[*SGP4Satellite](t)(orbitTLE(t, line2).SGP4Satellite())
}

// withoutLines is the TLE handle of a satellite that has elements only, at an epoch.
func withoutLines(t *testing.T, id string, epoch time.Time) *TLE {
	t.Helper()
	elements := orbitalResult[OMMElementSet](t)(orbitSatellite(t, fixtureISSLine2).Elements())
	if !epoch.IsZero() {
		instant := orbitalResult[ClockEpoch](t)(InstantFromUTCUnixMicroseconds(UTC, epoch.UnixMicro()))
		elements.Epoch = orbitalResult[JulianDate](t)(instant.JulianDate())
	}
	satellite := orbitalResource[*SGP4Satellite](t)(NewSGP4SatelliteFromElements(elements, OpsModeImproved))
	return orbitalResource[*TLE](t)(satellite.TLE(id))
}

func TestSatelliteWithoutLinesHasThePassesOfItsElements(t *testing.T) {
	with, without := orbitTLE(t, fixtureISSLine2), withoutLines(t, "", time.Time{})
	end := orbitStart.Add(22 * time.Hour)
	passes := orbitalResult[[]SatellitePass](t)(with.FindPassesValues(orbitStation, orbitStart, end, nil))
	same := orbitalResult[[]SatellitePass](t)(without.FindPassesValues(orbitStation, orbitStart, end, nil))
	if len(passes) == 0 || len(same) != len(passes) {
		t.Fatalf("%d and %d passes", len(passes), len(same))
	}
	for i := range passes {
		if passes[i] != same[i] {
			t.Errorf("pass %d: %+v and %+v", i, passes[i], same[i])
		}
	}
	times := []time.Time{orbitStart, orbitStart.Add(time.Minute)}
	states := orbitalResult[[]TEMEState](t)(with.Propagate(times))
	if got := orbitalResult[[]TEMEState](t)(without.Propagate(times)); got[1] != states[1] {
		t.Errorf("state %+v, want %+v", got[1], states[1])
	}
	requireInvalidArgumentNaming(t, "lines of elements", second(without.Lines()), "did not come from TLE lines")

	// The id of a constellation is the catalog number, or the stated one.
	fleet := orbitalResource[*SatelliteConstellation](t)(NewSatelliteConstellation([]*TLE{without, withoutLines(t, "OWN", time.Time{})}))
	for i, want := range []string{"25544", "OWN"} {
		if got := orbitalResult[string](t)(fleet.CatalogNumber(i)); got != want {
			t.Errorf("id %d is %q, want %q", i, got, want)
		}
	}
	elements := orbitalResult[OMMElementSet](t)(orbitSatellite(t, fixtureISSLine2).Elements())
	elements.CatalogNumber = nil
	unnamed := orbitalResource[*SGP4Satellite](t)(NewSGP4SatelliteFromElements(elements, OpsModeImproved))
	requireInvalidArgumentNaming(t, "no id", second(unnamed.TLE("")), "id")
	elements.Eccentricity = 1.5
	requireStatusCode(t, "eccentricity", second(NewSGP4SatelliteFromElements(elements, OpsModeImproved)), StatusInvalidArgument)

	// Through a satellite and back the lines stay.
	again := orbitalResource[*TLE](t)(orbitSatellite(t, fixtureISSLine2).TLE(""))
	if got, want := orbitalResult[TLELines](t)(again.Lines()), orbitalResult[TLELines](t)(with.Lines()); got != want {
		t.Errorf("lines %q, want %q", got, want)
	}
}

func TestSatelliteOfATLEPropagates(t *testing.T) {
	satellite := orbitSatellite(t, fixtureISSLine2)
	epoch := orbitalResult[JulianDate](t)(satellite.Epoch())
	state := orbitalResult[TEMEState](t)(satellite.PropagateMinutesSinceEpoch(0))
	if got := orbitalResult[TEMEState](t)(satellite.PropagateJulianDate(epoch)); got != state {
		t.Errorf("state %+v, want %+v", got, state)
	}
	latch := orbitalResource[*SGP4DecayLatch](t)(NewSGP4DecayLatch())
	latched := orbitalResult[TEMEState](t)(orbitTLE(t, fixtureISSLine2).PropagateWithDecayLatch(0, latch))
	if latched.PositionKm != state.PositionKm {
		t.Errorf("position %v, want %v", latched.PositionKm, state.PositionKm)
	}
	for name, call := range map[string]func() error{
		"no TLE":       func() error { return second((*TLE)(nil).SGP4Satellite()) },
		"no satellite": func() error { return second((*SGP4Satellite)(nil).Elements()) },
		"no handle":    func() error { return second((&SGP4Satellite{}).TLE("")) },
	} {
		if err := call(); err != ErrClosed {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestCatalogNumberAndChecksumMatchTheLines(t *testing.T) {
	for number, text := range map[uint32]string{5: "00005", 99999: "99999", 100000: "A0000", 339999: "Z9999"} {
		if got := orbitalResult[string](t)(EncodeTLECatalogNumber(number)); got != text {
			t.Errorf("%d is %q, want %q", number, got, text)
		}
		if got := orbitalResult[uint32](t)(DecodeTLECatalogNumber(" " + text)); got != number {
			t.Errorf("%q is %d, want %d", text, got, number)
		}
	}
	requireStatusCode(t, "340000", second(EncodeTLECatalogNumber(340000)), StatusInvalidArgument)
	requireStatusCode(t, "I0000", second(DecodeTLECatalogNumber("I0000")), StatusInvalidArgument)
	if got := orbitalResult[int](t)(TLELineChecksum(fixtureISSLine1)); got != 3 {
		t.Errorf("checksum %d, want 3", got)
	}
}

func TestOwnElementsAreWrittenAsLines(t *testing.T) {
	tle := orbitTLE(t, fixtureISSLine2)
	elements := orbitalResult[TLEMetadata](t)(tle.Metadata())
	lines := orbitalResult[TLELines](t)(EncodeTLE(elements))
	if lines.Line2 != fixtureISSLine2 {
		t.Errorf("line 2 %q", lines.Line2)
	}
	again := orbitalResource[*TLE](t)(ParseTLE(lines.Line1, lines.Line2))
	if got := orbitalResult[TLEMetadata](t)(again.Metadata()); got != elements {
		t.Errorf("elements %+v, want %+v", got, elements)
	}
	blank := elements
	blank.HasElementSetNumber, blank.ElementSetNumber = false, 0
	if text := orbitalResult[TLELines](t)(EncodeTLE(blank)).Line1[64:68]; text != "    " {
		t.Errorf("element set number %q without one", text)
	}
	wide := elements
	wide.MeanMotionDot = 1
	requireStatusCode(t, "mean motion", second(EncodeTLE(wide)), StatusInvalidArgument)
	long := elements
	long.Classification = strings.Repeat("U", 40)
	requireInvalidArgumentNaming(t, "classification", second(EncodeTLE(long)), "classification")
}

// ut1Modes runs a call in the strict mode, which refuses, and in the permissive one,
// which tells the use of the long-term UT1. code is the status of the refusal.
func ut1Modes(t *testing.T, label string, code StatusCode, call func(permissive bool) (UT1DegradeReason, error)) {
	t.Helper()
	reason, err := call(false)
	requireStatusCode(t, label, err, code)
	if reason != UT1NotDegraded {
		t.Errorf("%s: reason %v of a refused call", label, reason)
	}
	if reason, err = call(true); err != nil || reason != UT1DegradedAfterCoverage {
		t.Errorf("%s: reason %v, %v", label, reason, err)
	}
}

func TestInstantAfterTheUT1TableIsRefusedOrReported(t *testing.T) {
	tle := withoutLines(t, "", lateStart)
	epochs := []time.Time{lateStart, lateStart.Add(time.Minute)}
	search := func(permissive bool) *ExactPassOptions { return &ExactPassOptions{PermissiveUT1: permissive} }
	look := func(permissive bool) *LookAngleOptions { return &LookAngleOptions{PermissiveUT1: permissive} }
	end := lateStart.Add(22 * time.Hour)
	fleet := orbitalResource[*SatelliteConstellation](t)(NewSatelliteConstellation([]*TLE{tle}))

	ut1Modes(t, "passes", StatusUT1OutsideCoverage, func(permissive bool) (UT1DegradeReason, error) {
		passes, reason, err := tle.FindPassesWithValidity(orbitStation, lateStart, end, search(permissive))
		if err != nil {
			return reason, err
		}
		defer func() { _ = passes.Close() }()
		if count := orbitalResult[int](t)(passes.Count()); count == 0 {
			t.Error("no passes")
		}
		return reason, nil
	})
	ut1Modes(t, "ground track", StatusUT1OutsideCoverage, func(permissive bool) (UT1DegradeReason, error) {
		track, reason, err := tle.GroundTrackWithValidity(epochs, look(permissive))
		if err != nil {
			return reason, err
		}
		return reason, track.Close()
	})
	ut1Modes(t, "ground tracks", StatusUT1OutsideCoverage, func(permissive bool) (UT1DegradeReason, error) {
		tracks, reasons, err := GroundTracksWithValidity([]*TLE{tle}, epochs, look(permissive), true)
		if err != nil {
			return UT1NotDegraded, err
		}
		return reasons[0], tracks.Close()
	})
	ut1Modes(t, "visible", StatusUT1OutsideCoverage, func(permissive bool) (UT1DegradeReason, error) {
		visible, reason, err := fleet.VisibleWithValidity(orbitStation, lateStart, -90, look(permissive))
		if err != nil {
			return reason, err
		}
		defer func() { _ = visible.Close() }()
		if rows := orbitalResult[[]VisibleSatellite](t)(visible.Values()); len(rows) != 1 {
			t.Errorf("%d visible satellites", len(rows))
		}
		return reason, nil
	})

	// A constellation keeps the error of each satellite.
	for _, permissive := range []bool{false, true} {
		want := UT1NotDegraded
		if permissive {
			want = UT1DegradedAfterCoverage
		}
		tracks := orbitalResource[*ConstellationGroundTracks](t)(fleet.GroundTracksWithValidity(epochs, look(permissive)))
		if got := orbitalResult[UT1DegradeReason](t)(tracks.UT1Degraded(0)); got != want {
			t.Errorf("tracks: reason %v, want %v", got, want)
		}
		if points := orbitalResult[[]Geodetic](t)(tracks.Values()); (len(points) == 2) != permissive {
			t.Errorf("%d points, permissive %v", len(points), permissive)
		}
		requireStatusCode(t, "track of no satellite", second(tracks.UT1Degraded(1)), StatusInvalidArgument)
		passes := orbitalResource[*ConstellationPasses](t)(fleet.PassesWithValidity(orbitStation, lateStart, end, search(permissive)))
		if got := orbitalResult[UT1DegradeReason](t)(passes.UT1Degraded(0)); got != want {
			t.Errorf("passes: reason %v, want %v", got, want)
		}
		if count := orbitalResult[int](t)(passes.Count()); (count > 0) != permissive {
			t.Errorf("%d passes, permissive %v", count, permissive)
		}
		grid, reason, err := CoverageLookAnglesWithValidity([]*TLE{tle}, []PassStation{orbitStation}, lateStart, look(permissive))
		if err != nil {
			t.Fatal(err)
		}
		closeAfterTest(t, grid)
		if reason != want {
			t.Errorf("coverage: reason %v, want %v", reason, want)
		}
		cells := orbitalResult[[]Visibility](t)(grid.VisibleOutcomes(-90))
		if wantCell := map[bool]Visibility{false: VisibilityFailed, true: VisibilityVisible}[permissive]; len(cells) != 1 || cells[0] != wantCell {
			t.Errorf("cells %v, want %v", cells, wantCell)
		}
	}
}

func TestVisibilityKeepsTheOutcomeOfEachSatellite(t *testing.T) {
	// The drag of the second satellite brings it down before the instant.
	down := orbitalResource[*TLE](t)(ParseTLEWithPolicy(decayedLine1, fixtureISSLine2, TLEFilePolicyLenient))
	good := orbitTLE(t, fixtureISSLine2)
	at := time.Date(2018, 9, 1, 0, 0, 0, 0, time.UTC)
	values, reason, err := VisibilityOutcomes([]*TLE{good, down}, []string{"A", "B"}, orbitStation, at, -90, nil)
	if err != nil || reason != UT1NotDegraded || len(values) != 2 {
		t.Fatalf("%v, %v, %v", values, reason, err)
	}
	if values[0].Visibility != VisibilityVisible || values[0].Satellite.CatalogNumber != "A" || values[0].Satellite.RangeKm == 0 || len(values[0].Error) != 0 {
		t.Errorf("visible satellite %+v", values[0])
	}
	if values[1].Visibility != VisibilityFailed || values[1].Satellite != (VisibleSatellite{}) || !json.Valid(values[1].Error) {
		t.Errorf("failed satellite %+v", values[1])
	}
	hidden, _, err := VisibilityOutcomes([]*TLE{good}, nil, orbitStation, at, 90, nil)
	if err != nil || hidden[0].Visibility != VisibilityHidden {
		t.Errorf("%+v, %v", hidden, err)
	}
	grid := orbitalResource[*CoverageGrid](t)(CoverageLookAngles([]*TLE{good, down}, []PassStation{orbitStation}, at))
	for threshold, visible := range map[float64]int{-90: 1, 90: 0} {
		rows := orbitalResult[[]StationCoverage](t)(grid.StationCoverage(threshold))
		if len(rows) != 1 || rows[0].Visible != visible || rows[0].Failed != 1 || !rows[0].HasMaxElevationDeg || rows[0].MaxElevationDeg != values[0].Satellite.ElevationDeg {
			t.Errorf("coverage above %v: %+v", threshold, rows)
		}
	}
	requireStatusCode(t, "threshold", second(grid.StationCoverage(math.NaN())), StatusInvalidArgument)
	if err := second((*CoverageGrid)(nil).StationCoverage(0)); err != ErrClosed {
		t.Errorf("no grid: %v", err)
	}
	_, _, err = VisibilityOutcomes([]*TLE{good, down}, []string{"A"}, orbitStation, at, 0, nil)
	requireStatusCode(t, "ids", err, StatusInvalidArgument)
	_, _, err = VisibilityOutcomes([]*TLE{nil}, nil, orbitStation, at, 0, nil)
	if !errors.Is(err, ErrClosed) {
		t.Errorf("no satellite: %v", err)
	}
}
