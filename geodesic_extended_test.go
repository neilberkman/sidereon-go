//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"testing"
)

func TestGeodesicExtendedFixture(t *testing.T) {
	defOpts := DefaultGeodesicPolygonOptions()
	if defOpts.Reverse || !defOpts.SignedArea {
		t.Fatalf("unexpected DefaultGeodesicPolygonOptions: %+v", defOpts)
	}

	grs80, err := NewGeodesicEllipsoid(6_378_137.0, 1.0/298.257222101)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = grs80.Close() })

	d, err := grs80.Direct(40.0, -75.0, 45.0, 1_000_000.0)
	if err != nil {
		t.Fatal(err)
	}
	for _, check := range []struct {
		name string
		got  float64
		want uint64
	}{
		{"lat2", d.LatitudeDeg, 0x40470323bc29046b},
		{"lon2", d.LongitudeDeg, 0xc0507772700b7f6d},
		{"azi2", d.FinalAzimuthDeg, 0x40499f85fce36574},
		{"s12", d.DistanceM, 0x412e848000000000},
		{"a12", d.AuxiliaryArcDeg, 0x4021ffa2cce33f58},
		{"m12", d.ReducedLengthM, 0x412e6484672b62f3},
		{"scale12", d.Scale12, 0x3fef9b730ed2d7c5},
		{"scale21", d.Scale21, 0x3fef9b7f22bdb37d},
	} {
		if bits := math.Float64bits(check.got); bits != check.want {
			t.Fatalf("grs80 Direct %s = 0x%016x, want 0x%016x", check.name, bits, check.want)
		}
	}

	inv, err := grs80.Inverse(40.0, -75.0, 51.5, -0.1)
	if err != nil {
		t.Fatal(err)
	}
	for _, check := range []struct {
		name string
		got  float64
		want uint64
	}{
		{"s12", inv.DistanceM, 0x4155c11cd0eb6c49},
		{"azi1", inv.InitialAzimuthDeg, 0x404945130364b1d2},
		{"azi2", inv.FinalAzimuthDeg, 0x405b130972b938c7},
		{"a12", inv.AuxiliaryArcDeg, 0x4049a66d9b35ab78},
		{"m12", inv.ReducedLengthM, 0x4152f91dc583ba67},
		{"scale12", inv.Scale12, 0x3fe40bc649e59422},
		{"scale21", inv.Scale21, 0x3fe40ea06250e8c7},
	} {
		if bits := math.Float64bits(check.got); bits != check.want {
			t.Fatalf("grs80 Inverse %s = 0x%016x, want 0x%016x", check.name, bits, check.want)
		}
	}

	prolate, err := NewGeodesicEllipsoid(6_378_137.0, -0.01)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = prolate.Close() })
	pInv, err := prolate.Inverse(40.0, -75.0, 51.5, -0.1)
	if err != nil {
		t.Fatal(err)
	}
	if math.Float64bits(pInv.DistanceM) != 0x41559f361eb4452f ||
		math.Float64bits(pInv.InitialAzimuthDeg) != 0x404935dac4a038a1 ||
		math.Float64bits(pInv.FinalAzimuthDeg) != 0x405b08900f09552f {
		t.Fatalf("prolate Inverse mismatch: %+v", pInv)
	}

	// Polygon accumulation, Compute, Reverse/Unsigned options, TestPoint, TestEdge.
	poly, err := grs80.NewPolygon(false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = poly.Close() })
	// AddEdge / TestEdge on empty polygon must return an error.
	if err := poly.AddEdge(90.0, 1000.0); err == nil {
		t.Fatal("expected AddEdge error on empty polygon")
	}
	if _, err := poly.TestEdge(90.0, 1000.0, nil); err == nil {
		t.Fatal("expected TestEdge error on empty polygon")
	}
	for _, pt := range [][2]float64{{0, 0}, {0, 1}, {1, 1}, {1, 0}} {
		if err := poly.AddPoint(pt[0], pt[1]); err != nil {
			t.Fatal(err)
		}
	}
	pc, err := poly.Compute(&defOpts)
	if err != nil {
		t.Fatal(err)
	}
	if pc.Vertices != 4 || !pc.HasArea || math.Float64bits(pc.PerimeterM) != 0x411b15ebab413a32 || math.Float64bits(pc.AreaM2) != 0x4206ed486bc88240 {
		t.Fatalf("grs80 Compute(default) = %+v", pc)
	}

	revOpts := &GeodesicPolygonOptions{Reverse: true, HasSignedArea: true}
	pr, err := poly.Compute(revOpts)
	if err != nil {
		t.Fatal(err)
	}
	if math.Float64bits(pr.PerimeterM) != 0x411b15ebab413a32 || math.Float64bits(pr.AreaM2) != 0x42fcfe40a88c8623 {
		t.Fatalf("grs80 Compute(rev/unsigned) = %+v", pr)
	}

	ptRes, err := poly.TestPoint(0.5, -0.5, nil)
	if err != nil {
		t.Fatal(err)
	}
	if ptRes.Vertices != 5 || !ptRes.HasArea || math.Float64bits(ptRes.PerimeterM) != 0x411de9c063914530 || math.Float64bits(ptRes.AreaM2) != 0x420ca89a6eb38207 {
		t.Fatalf("grs80 TestPoint = %+v", ptRes)
	}

	peRes, err := poly.TestEdge(90.0, 10000.0, nil)
	if err != nil {
		t.Fatal(err)
	}
	if peRes.Vertices != 5 || !peRes.HasArea || math.Float64bits(peRes.PerimeterM) != 0x411bb9388a85329c || math.Float64bits(peRes.AreaM2) != 0x4205e5a5745a2a24 {
		t.Fatalf("grs80 TestEdge = %+v", peRes)
	}

	// Open polyline with AddPoint + AddEdge + TestPoint + TestEdge on WGS84 (nil ellipsoid) pinned bit-for-bit.
	line, err := NewGeodesicPolygon(nil, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = line.Close() })
	if err := line.AddPoint(0.0, 0.0); err != nil {
		t.Fatal(err)
	}
	if err := line.AddEdge(90.0, 50_000.0); err != nil {
		t.Fatal(err)
	}
	lineRes, err := line.Compute(nil)
	if err != nil {
		t.Fatal(err)
	}
	if lineRes.HasArea || lineRes.Vertices != 2 || math.Float64bits(lineRes.PerimeterM) != 0x40e86a0000000000 {
		t.Fatalf("polyline Compute = %+v, want perim 0x40e86a0000000000", lineRes)
	}
	lineTP, err := line.TestPoint(0.5, 1.0, nil)
	if err != nil || lineTP.HasArea || lineTP.Vertices != 3 || math.Float64bits(lineTP.PerimeterM) != 0x41002e984253d1d8 {
		t.Fatalf("polyline TestPoint = (%+v, %v), want perim 0x41002e984253d1d8", lineTP, err)
	}
	lineTE, err := line.TestEdge(0.0, 25_000.0, nil)
	if err != nil || lineTE.HasArea || lineTE.Vertices != 3 || math.Float64bits(lineTE.PerimeterM) != 0x40f24f8000000000 {
		t.Fatalf("polyline TestEdge = (%+v, %v), want perim 0x40f24f8000000000", lineTE, err)
	}

	// Polygon with holes on GRS80 and nil (WGS84), pinned bit-for-bit.
	outer := [][2]float64{{0, 0}, {0, 4}, {4, 4}, {4, 0}}
	hole := [][2]float64{{1, 1}, {1, 2}, {2, 2}, {2, 1}}
	ph, err := grs80.PolygonWithHolesAreaPerimeter(outer, [][][2]float64{hole}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if ph.HoleCount != 1 ||
		math.Float64bits(ph.ExteriorAreaM2) != 0x4246eb2bd7ac2b06 ||
		math.Float64bits(ph.HolesAreaM2) != 0x4206eb8ae97519ec ||
		math.Float64bits(ph.AreaM2) != 0x42457c732914d967 ||
		math.Float64bits(ph.PerimeterM) != 0x4140eb9fca3e47db {
		t.Fatalf("grs80 PolygonWithHoles = %+v", ph)
	}
	wgsNoHoles, err := GeodesicPolygonWithHolesAreaPerimeter(nil, outer, nil, nil)
	if err != nil || wgsNoHoles.HoleCount != 0 ||
		math.Float64bits(wgsNoHoles.AreaM2) != 0x4246eb2bd7af6715 ||
		math.Float64bits(wgsNoHoles.PerimeterM) != 0x413b1206abd9e772 {
		t.Fatalf("WGS84 PolygonWithHoles(no holes) = (%+v, %v)", wgsNoHoles, err)
	}
	wgsWithHole, err := GeodesicPolygonWithHolesAreaPerimeter(nil, outer, [][][2]float64{hole}, nil)
	if err != nil || wgsWithHole.HoleCount != 1 ||
		math.Float64bits(wgsWithHole.ExteriorAreaM2) != 0x4246eb2bd7af6715 ||
		math.Float64bits(wgsWithHole.HolesAreaM2) != 0x4206eb8ae97857dc ||
		math.Float64bits(wgsWithHole.AreaM2) != 0x42457c732917e197 ||
		math.Float64bits(wgsWithHole.PerimeterM) != 0x4140eb9fca3f78cc {
		t.Fatalf("WGS84 PolygonWithHoles(with hole) = (%+v, %v)", wgsWithHole, err)
	}

	// Invalid coordinates and invalid ellipsoid parameters return errors.
	if err := poly.AddPoint(95.0, 0.0); err == nil {
		t.Fatal("expected error for out-of-range latitude 95.0")
	}
	if err := poly.AddPoint(math.NaN(), 0.0); err == nil {
		t.Fatal("expected error for NaN latitude")
	}
	if _, err := grs80.Direct(95.0, 0.0, 0.0, 100.0); err == nil {
		t.Fatal("expected error for Direct with latitude 95.0")
	}
	if _, err := grs80.Inverse(0.0, 0.0, math.NaN(), 0.0); err == nil {
		t.Fatal("expected error for Inverse with NaN latitude")
	}
	if _, err := NewGeodesicEllipsoid(0, 0); err == nil {
		t.Fatal("expected error for zero equatorial radius")
	}
	if _, err := NewGeodesicEllipsoid(6_378_137.0, 1.0); err == nil {
		t.Fatal("expected error for flattening >= 1")
	}

	// Closed handle behavior.
	if err := poly.Close(); err != nil {
		t.Fatal(err)
	}
	if err := poly.Close(); err != nil {
		t.Fatal(err)
	}
	if err := poly.AddPoint(0, 0); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed AddPoint err = %v, want ErrClosed", err)
	}
	if _, err := poly.Compute(nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed Compute err = %v, want ErrClosed", err)
	}
	if err := grs80.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := grs80.Direct(0, 0, 0, 100); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed Direct err = %v, want ErrClosed", err)
	}
}
