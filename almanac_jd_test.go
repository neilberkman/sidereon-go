//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"testing"
)

func TestAlmanacJDFixture(t *testing.T) {
	at := JulianDate{Whole: 2460409.0, Fraction: 0.254667}
	phaseTT, err := AlmanacMoonPhaseDegJD(nil, at, AlmanacTimeScaleTT)
	if err != nil {
		t.Fatal(err)
	}
	if bits := math.Float64bits(phaseTT); bits != 0x3fa767d05870f400 {
		t.Fatalf("AlmanacMoonPhaseDegJD(TT) = 0x%016x, want 0x3fa767d05870f400", bits)
	}
	phaseTDB, err := AlmanacMoonPhaseDegJD(nil, at, AlmanacTimeScaleTDB)
	if err != nil {
		t.Fatal(err)
	}
	if bits := math.Float64bits(phaseTDB); bits != 0x3fa767c761cffc00 {
		t.Fatalf("AlmanacMoonPhaseDegJD(TDB) = 0x%016x, want 0x3fa767c761cffc00", bits)
	}

	seasons, err := AlmanacSeasonsJD(nil, AlmanacJDWindow{
		Start:                JulianDate{Whole: 2460310.0, Fraction: 0.0},
		End:                  JulianDate{Whole: 2460676.0, Fraction: 0.0},
		Scale:                AlmanacTimeScaleTT,
		StepSeconds:          86400.0,
		TimeToleranceSeconds: 1e-3,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(seasons) != 4 ||
		seasons[0].Kind != MarchEquinox ||
		math.Float64bits(seasons[0].Time.Whole) != 0x4142c57280000000 ||
		math.Float64bits(seasons[0].Time.Fraction) != 0x3fe411b762000000 {
		t.Fatalf("AlmanacSeasonsJD mismatch: len=%d s0=%+v", len(seasons), seasons[0])
	}

	phases, err := AlmanacMoonPhasesJD(nil, AlmanacJDWindow{
		Start:                JulianDate{Whole: 2460310.0, Fraction: 0.0},
		End:                  JulianDate{Whole: 2460350.0, Fraction: 0.0},
		Scale:                AlmanacTimeScaleTDB,
		StepSeconds:          21600.0,
		TimeToleranceSeconds: 1e-3,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(phases) != 5 ||
		phases[0].Kind != LastQuarterMoon ||
		math.Float64bits(phases[0].Time.Whole) != 0x4142c54c80000000 ||
		math.Float64bits(phases[0].Time.Fraction) != 0x3fe4e49deea768b0 {
		t.Fatalf("AlmanacMoonPhasesJD mismatch: len=%d m0=%+v", len(phases), phases[0])
	}

	eclipses, err := AlmanacLunarSolarEclipsesJD(nil, AlmanacJDWindow{
		Start:                JulianDate{Whole: 2460310.0, Fraction: 0.0},
		End:                  JulianDate{Whole: 2460676.0, Fraction: 0.0},
		Scale:                AlmanacTimeScaleTT,
		StepSeconds:          3600.0,
		TimeToleranceSeconds: 1e-3,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(eclipses) != 4 ||
		math.Float64bits(eclipses[0].TimeMaximum.Whole) != 0x4142c57500000000 ||
		math.Float64bits(eclipses[0].TimeMaximum.Fraction) != 0x3fe9bece4c9c2ba1 ||
		math.Float64bits(eclipses[0].Magnitude) != 0x3fee4872b65e8e58 ||
		math.Float64bits(eclipses[0].Gamma) != 0x0000000000000000 {
		t.Fatalf("AlmanacLunarSolarEclipsesJD mismatch: len=%d e0=%+v", len(eclipses), eclipses[0])
	}

	// Invalid scale and closed SPK handle errors.
	if _, err := AlmanacMoonPhaseDegJD(nil, at, AlmanacTimeScale(99)); err == nil {
		t.Fatal("expected invalid time scale error")
	}
	closedSPK := &SPK{}
	if _, err := AlmanacMoonPhaseDegJD(closedSPK, at, AlmanacTimeScaleTT); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed SPK err = %v, want ErrClosed", err)
	}
}
