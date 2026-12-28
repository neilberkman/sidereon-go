//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"math"
	"path/filepath"
	"slices"
	"testing"
)

const marsET = 755_000_000.5

func TestSegmentGivesTheStateOfItsKernel(t *testing.T) {
	types := map[int32]bool{}
	for name, data := range map[string][]byte{
		"planets": readBodyFrameKernel(t, "moon_mars_de440s_excerpt.bsp"),
		"Eros":    readSpaceFixture(t, "spk/horizons_eros_type21.bsp"),
		"little":  readGzipSPK(t, "segment_types.bsp.gz"),
		"big":     readGzipSPK(t, "segment_types_big.bsp.gz"),
	} {
		kernel := orbitalResource[*SPK](t)(LoadSPK(data))
		record := orbitalResult[DAFFileRecord](t)(kernel.FileRecord())
		if record.IDWord != "DAF/SPK" {
			t.Errorf("%s: %+v", name, record)
		}
		rows := orbitalResult[[]SPKSegment](t)(kernel.Segments())
		compared := 0
		for i, row := range rows {
			et := 0.5 * (row.StartET + row.StopET)
			state := orbitalResult[SPKState](t)(SPKSegmentState(data, record.ByteOrder, row, et))
			if state.Target != row.Target || state.Center != row.Center || state.Frame != row.Frame {
				t.Errorf("%s: %+v of %+v", name, state, row)
			}
			types[row.DataType] = true
			// A later segment for the same body takes precedence in the kernel.
			if slices.ContainsFunc(rows[i+1:], func(other SPKSegment) bool {
				return other.Target == row.Target && other.StartET <= et && et <= other.StopET
			}) {
				continue
			}
			compared++
			if whole := orbitalResult[SPKState](t)(kernel.State(row.Target, row.Center, et)); whole != state {
				t.Errorf("%s: %+v, want %+v", name, state, whole)
			}
		}
		if compared == 0 {
			t.Fatalf("%s: no segment compared", name)
		}
		unknown := rows[0]
		unknown.DataType = 4
		requireStatusCode(t, name+": data type", second(SPKSegmentState(data, record.ByteOrder, unknown, unknown.StartET)), StatusInvalidArgument)
		requireStatusCode(t, name+": byte order", second(SPKSegmentState(data, 9, rows[0], rows[0].StartET)), StatusInvalidArgument)
		if err := second(SPKSegmentState(data, record.ByteOrder, rows[0], rows[0].StopET+1e9)); err == nil {
			t.Errorf("%s: a time after the segment accepted", name)
		}
	}
	for _, want := range []int32{1, 2, 5, 8, 9, 12, 13, 14, 15, 17, 18, 19, 21} {
		if !types[want] {
			t.Errorf("no segment of type %d", want)
		}
	}
}

func TestInertialFramesOfKernels(t *testing.T) {
	if name := orbitalResult[string](t)(SPKInertialFrameName(1)); name != "J2000" {
		t.Errorf("name %q", name)
	}
	requireStatusCode(t, "name", second(SPKInertialFrameName(22)), StatusInvalidArgument)
	// From the equator to the ecliptic of J2000, by 84381.448 arcseconds.
	matrix := orbitalResult[Matrix3](t)(SPKInertialFrameRotation(1, 17))
	sin, cos := math.Sincos(84381.448 / 3600 * math.Pi / 180)
	if math.Abs(matrix[1][1]-cos) > 1e-15 || math.Abs(matrix[1][2]-sin) > 1e-15 {
		t.Errorf("%v", matrix)
	}
	if err := second(SPKInertialFrameRotation(1, 22)); err == nil {
		t.Error("unknown frame accepted")
	}
}

func TestKernelsTogether(t *testing.T) {
	planets := planetKernel(t)
	eros := orbitalResource[*SPK](t)(LoadSPK(readSpaceFixture(t, "spk/horizons_eros_type21.bsp")))
	kernels := orbitalResource[*SPKKernels](t)(NewSPKKernels(eros))
	if err := second(kernels.State(4, 0, marsET)); err == nil {
		t.Error("Mars without its kernel")
	}
	if err := kernels.PushBytes(readBodyFrameKernel(t, "moon_mars_de440s_excerpt.bsp")); err != nil {
		t.Fatal(err)
	}
	requireStatusCode(t, "bytes", kernels.PushBytes([]byte("no kernel")), StatusInvalidArgument)
	if err := kernels.Load(filepath.Join(t.TempDir(), "missing.bsp")); err == nil {
		t.Error("missing file accepted")
	}
	if count := orbitalResult[int](t)(kernels.Len()); count != 2 {
		t.Errorf("%d kernels", count)
	}
	compare := func(kernels *SPKKernels) {
		t.Helper()
		for _, row := range []struct {
			single         *SPK
			target, center int32
			et             float64
		}{{planets, 4, 0, marsET}, {eros, 20_000_433, 10, 757_339_200}} {
			want := orbitalResult[SPKState](t)(row.single.State(row.target, row.center, row.et))
			if got := orbitalResult[SPKState](t)(kernels.State(row.target, row.center, row.et)); got != want {
				t.Errorf("%+v, want %+v", got, want)
			}
			want = orbitalResult[SPKState](t)(row.single.StateInFrame(row.target, row.center, row.et, 17))
			if got := orbitalResult[SPKState](t)(kernels.StateInFrame(row.target, row.center, row.et, 17)); got != want || got.Frame != 17 {
				t.Errorf("%+v, want %+v", got, want)
			}
		}
	}
	compare(kernels)

	loaded := orbitalResource[*SPKKernels](t)(NewSPKKernels())
	for _, path := range []string{"testdata/body_frames/moon_mars_de440s_excerpt.bsp", "testdata/spk/horizons_eros_type21.bsp"} {
		if err := loaded.Load(path); err != nil {
			t.Fatal(err)
		}
	}
	compare(loaded)

	for _, kernel := range []*SPK{planets, eros} {
		if err := kernel.Close(); err != nil {
			t.Fatal(err)
		}
	}
	if err := second(kernels.State(4, 0, marsET)); err != nil {
		t.Errorf("after the kernels are closed: %v", err)
	}
	if _, err := NewSPKKernels(planets); err == nil {
		t.Error("closed kernel accepted")
	}
}
