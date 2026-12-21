//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"bytes"
	"compress/gzip"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func readGzipSPK(t *testing.T, name string) []byte {
	t.Helper()
	compressed, err := os.ReadFile(filepath.Join("testdata", "spk", name))
	if err != nil {
		t.Fatal(err)
	}
	reader, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

type spkRow struct {
	kind, target, center, frame int32
	et                          float64
	state                       [6]uint64
}

func parseSPKRow(t *testing.T, line string) spkRow {
	t.Helper()
	fields := strings.Fields(line)
	if len(fields) != 11 {
		t.Fatalf("row %q has %d fields", line, len(fields))
	}
	var ints [4]int32
	for i := range ints {
		v, err := strconv.ParseInt(fields[i], 10, 32)
		if err != nil {
			t.Fatal(err)
		}
		ints[i] = int32(v)
	}
	row := spkRow{kind: ints[0], target: ints[1], center: ints[2], frame: ints[3]}
	bits, err := strconv.ParseUint(fields[4], 16, 64)
	if err != nil {
		t.Fatal(err)
	}
	row.et = math.Float64frombits(bits)
	for i := range row.state {
		row.state[i], err = strconv.ParseUint(fields[5+i], 16, 64)
		if err != nil {
			t.Fatal(err)
		}
	}
	return row
}

func requireSPKRow(t *testing.T, label string, spk *SPK, row spkRow) {
	t.Helper()
	state, err := spk.StateInFrame(row.target, row.center, row.et, row.frame)
	if err != nil {
		t.Fatalf("%s type %d %d wrt %d frame %d at %v: %v", label, row.kind, row.target, row.center, row.frame, row.et, err)
	}
	got := [6]float64{state.PositionKm[0], state.PositionKm[1], state.PositionKm[2], state.VelocityKmPerS[0], state.VelocityKmPerS[1], state.VelocityKmPerS[2]}
	for i, value := range got {
		if math.Float64bits(value) != row.state[i] {
			t.Fatalf("%s type %d %d wrt %d frame %d at %v component %d = %016x, want %016x", label, row.kind, row.target, row.center, row.frame, row.et, i, math.Float64bits(value), row.state[i])
		}
	}
}

// TestSPKSegmentTypesBitExact reads the engine's SPK fixtures of segment types
// 1, 5, 8, 9, 12 through 15, and 17 through 19, in both DAF byte orders, through
// SPK.StateInFrame and compares every state with the engine's own result
// (scripts/orbital-fixtures, dynamics.py --spk-segments).
func TestSPKSegmentTypesBitExact(t *testing.T) {
	golden := loadEngineFixture(t, "spk_segments.json")
	little, err := LoadSPK(readGzipSPK(t, "segment_types.bsp.gz"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = little.Close() }()
	big, err := LoadSPK(readGzipSPK(t, "segment_types_big.bsp.gz"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = big.Close() }()
	rows := jsonAt(t, golden, "rows").([]any)
	if len(rows) == 0 || jsonInt(t, jsonAt(t, golden, "rows_equal_to_oracle")) != int64(len(rows)) {
		t.Fatalf("engine rows %d, equal to the oracle %v", len(rows), jsonAt(t, golden, "rows_equal_to_oracle"))
	}
	kinds := map[int32]bool{}
	for _, line := range rows {
		row := parseSPKRow(t, line.(string))
		kinds[row.kind] = true
		requireSPKRow(t, "little-endian", little, row)
		requireSPKRow(t, "big-endian", big, row)
		if _, err := little.State(row.target, row.center, row.et); err != nil {
			t.Fatalf("State(%d, %d) at %v: %v", row.target, row.center, row.et, err)
		}
	}
	for _, kind := range []int32{1, 5, 8, 9, 12, 13, 14, 15, 17, 18, 19} {
		if !kinds[kind] {
			t.Fatalf("no row for segment type %d", kind)
		}
	}

	galileoData, err := os.ReadFile(filepath.Join("testdata", "spk", "galileo_type1.bsp"))
	if err != nil {
		t.Fatal(err)
	}
	galileo, err := LoadSPK(galileoData)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = galileo.Close() }()
	galileoRows := jsonAt(t, golden, "galileo_rows").([]any)
	if jsonInt(t, jsonAt(t, golden, "galileo_rows_equal_to_oracle")) != int64(len(galileoRows)) {
		t.Fatal("engine Galileo rows differ from the oracle")
	}
	for _, line := range galileoRows {
		requireSPKRow(t, "galileo", galileo, parseSPKRow(t, line.(string)))
	}

	// An unknown output frame is a typed SPK engine error with both frame IDs.
	unknown := jsonAt(t, golden, "unknown_frame")
	_, err = little.StateInFrame(int32(jsonInt(t, jsonAt(t, unknown, "target"))), int32(jsonInt(t, jsonAt(t, unknown, "center"))), jsonFloat(t, jsonAt(t, unknown, "et")), 100_001)
	status := requireEngineError(t, "unknown frame", err, EngineErrorFamilySpk, engineKindFromDebug(jsonAt(t, unknown, "error").(string)))
	if status.Engine.TypedFields["from"].Number != "1" || status.Engine.TypedFields["to"].Number != "100001" {
		t.Fatalf("unknown frame fields = %s", status.Engine.Fields)
	}
	_, err = big.StateInFrame(int32(jsonInt(t, jsonAt(t, unknown, "target"))), int32(jsonInt(t, jsonAt(t, unknown, "center"))), jsonFloat(t, jsonAt(t, unknown, "et")), 0)
	requireEngineError(t, "frame zero", err, EngineErrorFamilySpk, engineKindFromDebug(jsonAt(t, golden, "frame_zero", "error").(string)))
}
