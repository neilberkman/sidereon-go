//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"testing"
)

// TestDGNSSInputsReachTheEngine pins that the Klobuchar coefficients, surface
// meteorology, and robust loss of a DGNSS solve reach the engine: each case
// matches sidereon-core's dgnss::solve_position by bits
// (scripts/orbital-fixtures, dynamics.py --dgnss).
func TestDGNSSInputsReachTheEngine(t *testing.T) {
	golden := loadEngineFixture(t, "dgnss.json")
	sp3, err := LoadSP3(readPositioningFixture(t, "trimmed.sp3"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sp3.Close() })
	satellites := jsonAt(t, golden, "satellites").([]any)
	var base, rover []DGNSSObservation
	for i := range satellites {
		pseudorange := jsonFloat(t, jsonAt(t, golden, "base_bits", i))
		base = append(base, DGNSSObservation{SatelliteID: satellites[i].(string), PseudorangeM: pseudorange})
		rover = append(rover, DGNSSObservation{SatelliteID: satellites[i].(string), PseudorangeM: pseudorange + jsonFloat(t, jsonAt(t, golden, "rover_offsets", i))})
	}
	basePosition := jsonVec3(t, jsonAt(t, golden, "base_position"))
	config := SPPConfig{
		TRxJ2000S: 646272000.0, TRxSecondOfDayS: 43200.0, DayOfYear: 176.5,
		InitialGuess: [4]float64{4.5e6, 0.5e6, 4.5e6, 0}, Ionosphere: true, Troposphere: true, WithGeodetic: true,
		PressureHPA: 950.0, TemperatureK: 280.0, RelativeHumidity: 0.3,
	}
	for i := 0; i < 4; i++ {
		config.KlobucharAlpha[i] = jsonFloat(t, jsonAt(t, golden, "klobuchar_alpha", i))
		config.KlobucharBeta[i] = jsonFloat(t, jsonAt(t, golden, "klobuchar_beta", i))
	}
	for _, o := range rover {
		config.Observations = append(config.Observations, SPPObservation(o))
	}
	check := func(label string, solution *DGNSSSolution, want any) {
		t.Helper()
		defer solution.Close()
		s, err := solution.Solution()
		if err != nil {
			t.Fatal(err)
		}
		requireBits(t, label+".position", s.PositionM[:], jsonAt(t, want, "position"))
		requireBit(t, label+".clock", s.ReceiverClockS, jsonAt(t, want, "clock"))
		requireBits(t, label+".residuals", s.ResidualsM, jsonAt(t, want, "residuals"))
		vector, length, err := solution.Baseline()
		if err != nil {
			t.Fatal(err)
		}
		requireBits(t, label+".baseline_vector", vector[:], jsonAt(t, want, "baseline_vector"))
		requireBit(t, label+".baseline", length, jsonAt(t, want, "baseline"))
	}
	solution, err := SolveDGNSSPosition(sp3, basePosition, base, rover, config)
	if err != nil {
		t.Fatal(err)
	}
	check("klobuchar_met", solution, jsonAt(t, golden, "cases", 0))
	v2, err := SolveDGNSSPositionV2(sp3, basePosition, base, rover, SPPInputsV2{Base: config})
	if err != nil {
		t.Fatal(err)
	}
	check("klobuchar_met v2", v2, jsonAt(t, golden, "cases", 0))
	robust, err := SolveDGNSSPositionV2(sp3, basePosition, base, rover, SPPInputsV2{
		Base: config, RobustEnabled: true,
		Robust: SPPRobustConfig{HuberK: 1.0, ScaleFloorM: 2.0, MaxOuter: 50, OuterToleranceM: 1e-3},
	})
	if err != nil {
		t.Fatal(err)
	}
	check("klobuchar_met_robust", robust, jsonAt(t, golden, "cases", 1))

	// The DGNSS solve has no model options: non-default models are refused.
	withModels := config
	withModels.Models = SPPModelOptions{TroposphereModel: TroposphereSaastamoinenNiell}
	if _, err := SolveDGNSSPosition(sp3, basePosition, base, rover, withModels); err == nil {
		t.Fatal("SolveDGNSSPosition accepted SPP model options")
	} else if status, ok := err.(*StatusError); !ok || status.Code != StatusInvalidArgument {
		t.Fatalf("model options error = %T %v", err, err)
	}
	if _, err := SolveDGNSSPositionV2(sp3, basePosition, base, rover, SPPInputsV2{Base: config, Models: SPPModelOptions{QZSSClock: QZSSClockSeparate}}); err == nil {
		t.Fatal("SolveDGNSSPositionV2 accepted SPP model options")
	}
	if _, err := SolveDGNSSPositionV2(nil, basePosition, base, rover, SPPInputsV2{Base: config}); err != ErrClosed {
		t.Fatalf("nil SP3 error = %v", err)
	}
}
