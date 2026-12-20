//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"math"
	"testing"
)

func TestPlateMotionFixture(t *testing.T) {
	poles2014, err := PlateMotionPoles(PlateMotionModelITRF2014PMM)
	if err != nil {
		t.Fatal(err)
	}
	if len(poles2014) != 11 {
		t.Fatalf("ITRF2014 PMM pole count = %d, want 11", len(poles2014))
	}
	for _, pole := range poles2014 {
		if pole.HasOriginRateBias {
			t.Fatalf("ITRF2014 PMM pole %s unexpectedly has origin-rate bias", pole.PlateCode)
		}
	}

	poles2020, err := PlateMotionPoles(PlateMotionModelITRF2020PMM)
	if err != nil {
		t.Fatal(err)
	}
	if len(poles2020) != 13 {
		t.Fatalf("ITRF2020 PMM pole count = %d, want 13", len(poles2020))
	}
	for _, pole := range poles2020 {
		if !pole.HasOriginRateBias {
			t.Fatalf("ITRF2020 PMM pole %s missing origin-rate bias", pole.PlateCode)
		}
	}

	polesRot, err := PlateMotionPoles(PlateMotionModelITRF2020PMMRotationOnly)
	if err != nil {
		t.Fatal(err)
	}
	if len(polesRot) != 13 || polesRot[0].HasOriginRateBias {
		t.Fatalf("ITRF2020 PMM RotationOnly unexpected: len=%d hasBias=%v", len(polesRot), polesRot[0].HasOriginRateBias)
	}

	alice := TerrestrialPosition{PositionM: [3]float64{-4_052_052.735, 4_212_835.980, -2_545_104.589}}
	cases := []struct {
		model PlateMotionModel
		vel   [3]uint64
		enu   [3]uint64
		disp  [3]uint64
		prop  [3]uint64
		trPos [3]uint64
		trVel [3]uint64
	}{
		{
			model: PlateMotionModelITRF2014PMM,
			vel:   [3]uint64{0xbfa42c48fadd9c4e, 0xbf757305f0983c28, 0x3fabade6893bd7b1},
			enu:   [3]uint64{0x3fa065d8c8f887b3, 0x3fae306e961212e0, 0xbf230ace7f5a9a80},
			disp:  [3]uint64{0xbfd9375b39950362, 0xbfaacfc76cbe4b34, 0x3fe14cb015c566cf},
			prop:  [3]uint64{0xc14eea2a90833155, 0x41501218fb5e58ff, 0xc1436ae8063199c6},
			trPos: [3]uint64{0xc14eea2a908d158a, 0x41501218fb9a7789, 0xc1436ae806c409fd},
			trVel: [3]uint64{0xbfa42c48dd9ac764, 0xbf750a2c1460abeb, 0x3fab93afb66ac117},
		},
		{
			model: PlateMotionModelITRF2020PMM,
			vel:   [3]uint64{0xbfa405e2462abc28, 0xbf75d265ea7953cc, 0x3fabbf4c069e7e1b},
			enu:   [3]uint64{0x3fa0526f3dc221e4, 0x3fae323a5d437d0b, 0xbf3d236fc4e22fc0},
			disp:  [3]uint64{0xbfd9075ad7b56b32, 0xbfab46ff6517a8b8, 0x3fe1578f84230ed1},
			prop:  [3]uint64{0xc14eea2a90233091, 0x41501218fb4f71ff, 0xc1436ae806061c0c},
			trPos: [3]uint64{0xc14eea2a902d14c6, 0x41501218fb7b2e3c, 0xc1436ae80657030d},
			trVel: [3]uint64{0xbfa405e229310786, 0xbf75d2679533a2d4, 0x3fabbf4c16a2ee47},
		},
		{
			model: PlateMotionModelITRF2020PMMRotationOnly,
			vel:   [3]uint64{0xbfa4366169f74a0b, 0xbf7741665354df78, 0x3fab5e4dbf056256},
			enu:   [3]uint64{0x3fa095305dfa6b26, 0x3fadd99e14b056d8, 0xbf22d40c1bc13600},
			disp:  [3]uint64{0xbfd943f9c4751c8d, 0xbfad11bfe82a1750, 0x3fe11af097635d76},
			prop:  [3]uint64{0xc14eea2a909c6e6a, 0x41501218fb1619ef, 0xc1436ae806f897bf},
			trPos: [3]uint64{0xc14eea2a90a6529f, 0x41501218fb41d62c, 0xc1436ae807497ec0},
			trVel: [3]uint64{0xbfa436614d2ca5b9, 0xbf774167fbe69e20, 0x3fab5e4dcf00af88},
		},
	}

	assertVec3Bits := func(label string, got [3]float64, want [3]uint64) {
		t.Helper()
		for i := 0; i < 3; i++ {
			if bits := math.Float64bits(got[i]); bits != want[i] {
				t.Fatalf("%s[%d] bits = 0x%016x, want 0x%016x", label, i, bits, want[i])
			}
		}
	}

	for _, tc := range cases {
		vel, err := PlateVelocity(alice, "AUST", tc.model)
		if err != nil {
			t.Fatal(err)
		}
		assertVec3Bits("PlateVelocity", vel.VelocityMPerYear, tc.vel)

		enu, err := PlateVelocityENU(alice, "Australia", tc.model)
		if err != nil {
			t.Fatal(err)
		}
		assertVec3Bits("PlateVelocityENU", enu.VelocityMPerYear, tc.enu)

		disp, err := PlateDisplacement(alice, "AUST", tc.model, 2015.0, 2025.0)
		if err != nil {
			t.Fatal(err)
		}
		assertVec3Bits("PlateDisplacement", disp.PositionM, tc.disp)

		prop, err := PropagatePositionOnPlate(alice, "AUST", tc.model, 2015.0, 2025.0)
		if err != nil {
			t.Fatal(err)
		}
		assertVec3Bits("PropagatePositionOnPlate", prop.PositionM, tc.prop)

		tr, err := TransformTerrestrialBetweenEpochs(alice, TerrestrialFrameITRF2014, 2015.0, TerrestrialFrameITRF2020, 2025.0, "AUST", tc.model)
		if err != nil {
			t.Fatal(err)
		}
		if !tr.HasVelocity {
			t.Fatalf("TransformTerrestrialBetweenEpochs model=%d missing velocity", tc.model)
		}
		assertVec3Bits("TransformBetweenEpochs.Position", tr.Position.PositionM, tc.trPos)
		assertVec3Bits("TransformBetweenEpochs.Velocity", tr.Velocity.VelocityMPerYear, tc.trVel)
	}

	// Unknown plate and invalid model are refused cleanly.
	if _, err := PlateVelocity(alice, "UNKNOWN_PLATE", PlateMotionModelITRF2020PMM); err == nil {
		t.Fatal("expected error for unknown plate")
	}
	if _, err := PlateMotionPoles(PlateMotionModel(99)); err == nil {
		t.Fatal("expected error for invalid plate motion model")
	}
}
