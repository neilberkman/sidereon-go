//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// TestEmissionMediaBatchAppliesIONEX pins that EmissionMediaOptions.IONEX and
// its slant policy reach the emission-media batch: the strict product refuses
// epochs after its last map and the Hold/Renormalize policy evaluates them, as
// sidereon-core's emission_media_batch_at_j2000_s does
// (scripts/orbital-fixtures, dynamics.py --emission-media).
func TestEmissionMediaBatchAppliesIONEX(t *testing.T) {
	golden := loadEngineFixture(t, "emission_media.json")
	sp3, err := LoadSP3(readPositioningFixture(t, "trimmed.sp3"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sp3.Close() })
	data, err := os.ReadFile(filepath.Join("testdata", "ionex", "synthetic_2map_7x7.20i"))
	if err != nil {
		t.Fatal(err)
	}
	ionex, err := ParseIONEX(data)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ionex.Close() })
	var satellites []string
	var epochs []float64
	for i, s := range jsonAt(t, golden, "satellites").([]any) {
		satellites = append(satellites, s.(string))
		epochs = append(epochs, jsonFloat(t, jsonAt(t, golden, "epochs", i)))
	}
	r := jsonVec3(t, jsonAt(t, golden, "receiver"))
	receiver := ECEF{X: r[0], Y: r[1], Z: r[2]}
	base := EmissionMediaOptions{CarrierHz: 1_227_600_000.0, MinElevationEnabled: true, MinElevationRad: 0.05, TroposphereEnabled: true, PressureHPA: 990.0, TemperatureK: 290.0, RelativeHumidity: 0.4, IONEX: ionex}
	withPolicy := base
	withPolicy.IONEXPolicyEnabled = true
	withPolicy.IONEXPolicy = IONEXSlantPolicy{Coverage: IONEXCoveragePolicyHold, MissingNodes: IONEXMissingNodesRenormalize, Mapping: IONEXMappingSingleLayer}
	for i, options := range []EmissionMediaOptions{base, withPolicy} {
		want := jsonAt(t, golden, "cases", i)
		rows, err := sp3.EmissionMediaBatch(satellites, epochs, receiver, &options)
		if err != nil {
			t.Fatal(err)
		}
		for j, row := range rows {
			w := jsonAt(t, want, "rows", j)
			label := jsonAt(t, want, "name").(string) + "/" + satellites[j]
			if jsonAt(t, w, "status") == "Valid" {
				if row.Status != EmissionMediaValid {
					t.Fatalf("%s status = %d, want valid", label, row.Status)
				}
				requireBits(t, label+".position", row.PositionECEFM[:], jsonAt(t, w, "position"))
				optionalBits(t, label+".clock", row.HasClock, row.ClockS, jsonAt(t, w, "clock"))
				optionalBits(t, label+".ionosphere", row.HasIonosphereSlantDelay, row.IonosphereSlantDelayM, jsonAt(t, w, "ionosphere"))
				optionalBits(t, label+".troposphere", row.HasTroposphereDelay, row.TroposphereDelayM, jsonAt(t, w, "troposphere"))
			} else if row.Status != EmissionMediaError || row.HasIonosphereSlantDelay {
				t.Fatalf("%s = %+v, want the engine's %v", label, row, jsonAt(t, w, "error"))
			}
		}
	}
	// A policy without a product belongs to no active mode and is refused.
	orphan := withPolicy
	orphan.IONEX = nil
	if _, err := sp3.EmissionMediaBatch(satellites, epochs, receiver, &orphan); err == nil {
		t.Fatal("EmissionMediaBatch accepted an IONEX policy without an IONEX product")
	}
	closed, err := ParseIONEX(data)
	if err != nil {
		t.Fatal(err)
	}
	_ = closed.Close()
	closedOptions := base
	closedOptions.IONEX = closed
	if _, err := sp3.EmissionMediaBatch(satellites, epochs, receiver, &closedOptions); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed IONEX error = %v", err)
	}
}
