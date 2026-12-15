//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"encoding/binary"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestPreciseInterpolantArtifactRoundTripAndCloseRace(t *testing.T) {
	data, err := os.ReadFile("testdata/trimmed.sp3")
	if err != nil {
		t.Fatal(err)
	}
	sp3, err := LoadSP3(data)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := sp3.Close(); err != nil {
			t.Errorf("close SP3: %v", err)
		}
	})
	interpolant, err := BuildPreciseEphemerisInterpolantFromSP3(sp3)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := interpolant.Close(); err != nil {
			t.Errorf("close precise interpolant: %v", err)
		}
	})
	satellites, err := sp3.Satellites()
	if err != nil || len(satellites) == 0 {
		t.Fatalf("satellites=%v err=%v", satellites, err)
	}
	epochs, err := sp3.Epochs()
	if err != nil || len(epochs) == 0 {
		t.Fatalf("epochs=%v err=%v", epochs, err)
	}
	states, err := interpolant.ObservableStatesShared([]string{satellites[0]}, epochs[0])
	if err != nil || len(states) != 1 {
		t.Fatalf("states=%v err=%v", states, err)
	}
	sampleValues, err := sp3.PreciseSamples()
	if err != nil || len(sampleValues) == 0 {
		t.Fatalf("precise samples=%d err=%v", len(sampleValues), err)
	}
	samples, err := BuildPreciseEphemerisSamples(sampleValues)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := samples.Close(); err != nil {
			t.Errorf("close precise samples: %v", err)
		}
	})
	predictions, err := samples.PredictRanges([]PredictRequest{{SatelliteID: satellites[0], ReceiverECEF: ECEF{}, TRxJ2000S: epochs[0]}}, nil)
	if err != nil || len(predictions) != 1 {
		t.Fatalf("range predictions=%v err=%v", predictions, err)
	}
	artifactBytes, artifactError, err := sp3.ArtifactBytes()
	if err != nil {
		t.Fatalf("artifact error kind=%d: %v", artifactError, err)
	}
	artifact, _, err := OpenPreciseInterpolantArtifact(artifactBytes)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := artifact.Close(); err != nil {
			t.Errorf("close precise artifact: %v", err)
		}
	})
	if _, err := artifact.Satellites(); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, _ = artifact.State(satellites[0], epochs[0]) }()
	}
	if err := artifact.Close(); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
}

// TestSP3ArtifactStoreVersion locks the store format that ArtifactBytes
// writes. Sidereon core 4.4.0 starts each store with the magic PEMAP001 and
// a little-endian u16 version at byte 8. Parsed products get version 3
// (STORE_VERSION_PRODUCT), or version 6 (STORE_VERSION_CIVIL_GRID) when the
// time scale uses civil leap labels, as UTC and GLONASS time do
// (sp3/interpolant_store.rs and sp3/rtklib.rs). Readers before 4.4.0 open
// only versions 1 and 2, so a new version needs a changelog entry.
func TestSP3ArtifactStoreVersion(t *testing.T) {
	data, err := os.ReadFile("testdata/trimmed.sp3")
	if err != nil {
		t.Fatal(err)
	}
	const gpsHeader = "cc GPS ccc"
	if n := strings.Count(string(data), gpsHeader); n != 1 {
		t.Fatalf("fixture has %d %q time system fields, want 1", n, gpsHeader)
	}
	for _, test := range []struct {
		timeSystem string
		version    uint16
	}{{"GPS", 3}, {"UTC", 6}, {"GLO", 6}} {
		t.Run(test.timeSystem, func(t *testing.T) {
			product := strings.Replace(string(data), gpsHeader, "cc "+test.timeSystem+" ccc", 1)
			sp3 := orbitalResource[*SP3](t)(LoadSP3([]byte(product)))
			store, kind, err := sp3.ArtifactBytes()
			if err != nil {
				t.Fatalf("artifact error kind=%d: %v", kind, err)
			}
			if len(store) < 10 || string(store[:8]) != "PEMAP001" {
				t.Fatalf("store header = %q", store[:min(len(store), 10)])
			}
			if got := binary.LittleEndian.Uint16(store[8:10]); got != test.version {
				t.Fatalf("store version = %d, want %d", got, test.version)
			}
			artifact, kind, err := OpenPreciseInterpolantArtifact(store)
			if err != nil {
				t.Fatalf("reopen error kind=%d: %v", kind, err)
			}
			closeAfterTest(t, artifact)
		})
	}
}

func TestPreciseSamplesRejectInvalidShapes(t *testing.T) {
	if _, err := BuildPreciseEphemerisSamples(nil); err == nil {
		t.Fatal("empty precise samples accepted")
	}
	if _, err := BuildPreciseEphemerisInterpolant([]PreciseEphemerisSample{{Satellite: "G01", TimeScale: TimeScale(999)}}); err == nil {
		t.Fatal("invalid time scale accepted")
	}
}

func TestSP3PairOperationsInverseOrderDoNotDeadlock(t *testing.T) {
	data, err := os.ReadFile("testdata/trimmed.sp3")
	if err != nil {
		t.Fatal(err)
	}
	first, err := LoadSP3(data)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := first.Close(); err != nil {
			t.Errorf("close first SP3: %v", err)
		}
	})
	second, err := LoadSP3(data)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := second.Close(); err != nil {
			t.Errorf("close second SP3: %v", err)
		}
	})

	done := make(chan struct{}, 2)
	go func() {
		_, _ = first.ClockReferenceOffsets(second, 1)
		done <- struct{}{}
	}()
	go func() {
		_, _ = second.ClockReferenceOffsets(first, 1)
		done <- struct{}{}
	}()
	deadline := time.NewTimer(5 * time.Second)
	defer deadline.Stop()
	for i := 0; i < 2; i++ {
		select {
		case <-done:
		case <-deadline.C:
			t.Fatal("inverse-order SP3 pair operation did not complete")
		}
	}
}
