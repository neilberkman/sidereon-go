//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"bytes"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

const scenarioStart = 646315200 + 3600

var scenarioSatellites = []string{"G02", "G05", "G13", "G15", "G21", "G29"}

// productScenario is a scenario of two epochs over a product of a kind and a digest.
func productScenario(kind, digest string) []byte {
	var satellites, signals []string
	for _, name := range scenarioSatellites {
		var prn int
		_, _ = fmt.Sscanf(name, "G%d", &prn)
		satellites = append(satellites, fmt.Sprintf(`{"system": "Gps", "prn": %d}`, prn))
		_, first, _ := strings.Cut(scenarioFixture, `"signals": [`)
		first, _, _ = strings.Cut(first, "],")
		signals = append(signals, strings.Replace(first, `"prn": 1`, fmt.Sprintf(`"prn": %d`, prn), 1))
	}
	_, budget, _ := strings.Cut(scenarioFixture, `"error_budget"`)
	return []byte(fmt.Sprintf(`{"schema_version": 1, "seed": 7, "epochs": {"start_j2000_s": %d, "count": 2, "cadence_s": 30},
	"constellation": {"kind": "external_products", "source": {"kind": %q, "product_id": "orbits", "content_digest": %q}, "satellites": [%s]},
	"receiver": {"kind": "static_geodetic", "position": {"lat_rad": 0.88, "lon_rad": 0.22, "height_m": 300}},
	"signals": [%s], "error_budget"%s`, scenarioStart, kind, digest, strings.Join(satellites, ","), strings.Join(signals, ","), budget))
}

func TestScenarioOverEverySource(t *testing.T) {
	sp3, nav, _ := loadTestSP3AndNav(t)
	resultOf := func(simulation *ScenarioSimulation, err error) []byte {
		t.Helper()
		return orbitalResult[[]byte](t)(ScenarioSimulationJSON(orbitalResource[*ScenarioSimulation](t)(simulation, err)))
	}
	for _, row := range []struct {
		name, kind, other string
		source            EphemerisSource
	}{
		{"SP3", "sp3", "broadcast", sp3}, {"reference", "sp3", "tle", EphemerisSourceFromSP3(sp3)},
		{"broadcast", "broadcast", "sp3", nav}, {"functions", "tle", "", statesOfSP3(sp3)},
	} {
		pending := productScenario(row.kind, "pending")
		digest := orbitalResult[string](t)(ScenarioSourceFingerprint(pending, row.source, nil, 0))
		requireStatusCode(t, row.name+" with another digest", second(ScenarioSimulateJSONWithSource(pending, row.source, nil, 0)), StatusInvalidArgument)
		stated := productScenario(row.kind, digest)
		if again := orbitalResult[string](t)(ScenarioSourceFingerprint(stated, row.source, nil, 0)); again != digest {
			t.Errorf("%s: digests %q and %q", row.name, digest, again)
		}
		result := resultOf(ScenarioSimulateJSONWithSource(stated, row.source, nil, 0))
		if row.source == EphemerisSource(sp3) {
			if want := resultOf(ScenarioSimulateJSONWithSP3(stated, sp3)); !bytes.Equal(result, want) {
				t.Error("the source and the product give two results")
			}
		}
		if err := second(ScenarioSimulateJSONWithSource(stated, row.source, nil, 1)); err == nil {
			t.Errorf("%s: two epochs pass a limit of one", row.name)
		}
		if row.other != "" {
			requireInvalidArgumentNaming(t, row.name+" of another kind", second(ScenarioSimulateJSONWithSource(productScenario(row.other, digest), row.source, nil, 0)), "kind")
		}
	}
	stated := productScenario("sp3", "pending")
	if second(ScenarioSimulateJSONWithSource(stated, nil, nil, 0)) == nil || second(ScenarioSourceFingerprint(stated, nil, nil, 0)) == nil {
		t.Error("a declared product without a source is accepted")
	}
	// A scenario with satellites of its own takes no source.
	want := resultOf(ScenarioSimulateJSON([]byte(scenarioFixture)))
	if got := resultOf(ScenarioSimulateJSONWithSource([]byte(scenarioFixture), nil, nil, 0)); !bytes.Equal(got, want) {
		t.Error("the result of own satellites differs")
	}
	own := errors.New("no orbit today")
	failing := &EphemerisFunctions{State: func(string, float64, float64) (EphemerisFunctionState, error) { return EphemerisFunctionState{}, own }}
	if err := second(ScenarioSourceFingerprint(stated, failing, nil, 0)); err != own {
		t.Errorf("the error of a function arrives as %v", err)
	}
	closed := orbitalResult[*IONEX](t)(ParseIONEX(readSpaceFixture(t, "ionex/synthetic_2map_7x7.20i")))
	_ = closed.Close()
	if err := second(ScenarioSimulateJSONWithSource(stated, sp3, closed, 0)); !errors.Is(err, ErrClosed) {
		t.Errorf("a closed map: %v", err)
	}
}

func TestSimulatedObservationsAsInput(t *testing.T) {
	sp3, _, _ := loadTestSP3AndNav(t)
	digest := orbitalResult[string](t)(ScenarioSourceFingerprint(productScenario("sp3", "pending"), sp3, nil, 0))
	simulation := orbitalResource[*ScenarioSimulation](t)(ScenarioSimulateJSONWithSource(productScenario("sp3", digest), sp3, nil, 0))
	for epoch := range 2 {
		rows := orbitalResult[[]SPPObservation](t)(simulation.SPPObservations(epoch))
		names := make([]string, len(rows))
		for i, row := range rows {
			names[i] = row.SatelliteID
			if !(row.PseudorangeM > 1.9e7 && row.PseudorangeM < 4e7) {
				t.Errorf("pseudorange of %s: %v", row.SatelliteID, row.PseudorangeM)
			}
		}
		if !reflect.DeepEqual(names, scenarioSatellites) {
			t.Errorf("satellites %v", names)
		}
	}
	requireStatusCode(t, "an epoch after the last", second(simulation.SPPObservations(2)), StatusInvalidArgument)
	if err := second(simulation.SPPObservations(-1)); err == nil {
		t.Error("a negative epoch is accepted")
	}
	file := string(orbitalResult[[]byte](t)(orbitalResource[*RINEXObservation](t)(simulation.RINEXObservation()).RINEXText()))
	if strings.Count(file, "\n>") != 2 || !strings.Contains(file, "\nG13") {
		t.Errorf("file:\n%s", file)
	}
	_ = simulation.Close()
	if !errors.Is(second(simulation.SPPObservations(0)), ErrClosed) || !errors.Is(second(simulation.RINEXObservation()), ErrClosed) {
		t.Error("a closed simulation still answers")
	}
}

func TestScenarioIsReadWithoutAProduct(t *testing.T) {
	text := productScenario("tle", "pending")
	if err := ScenarioValidateJSON(text); err != nil {
		t.Error(err)
	}
	requireStatusCode(t, "cadence", ScenarioValidateJSON(bytes.Replace(text, []byte(`"cadence_s": 30`), []byte(`"cadence_s": -1`), 1)), StatusInvalidArgument)
	requireStatusCode(t, "no JSON", ScenarioValidateJSON([]byte("{")), StatusInvalidArgument)
	for _, limit := range []uint64{0, 2} {
		if got := orbitalResult[[]float64](t)(ScenarioEpochsFromJSON(text, limit)); !reflect.DeepEqual(got, []float64{scenarioStart, scenarioStart + 30}) {
			t.Errorf("epochs %v", got)
		}
	}
	if err := second(ScenarioEpochsFromJSON(text, 1)); err == nil {
		t.Error("two epochs pass a limit of one")
	}
	if got := orbitalResult[[]string](t)(ScenarioSatellitesFromJSON(text)); !reflect.DeepEqual(got, scenarioSatellites) {
		t.Errorf("satellites %v", got)
	}
	ionex := orbitalResource[*IONEX](t)(ParseIONEX(readSpaceFixture(t, "ionex/synthetic_2map_7x7.20i")))
	if digest := orbitalResult[string](t)(ionex.ContentFingerprint()); digest == "" || digest != orbitalResult[string](t)(ionex.ContentFingerprint()) {
		t.Errorf("digest of a map: %q", digest)
	}
}
