//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"math"
	"testing"
)

func TestEcksteinHechlerTermsFixture(t *testing.T) {
	mean := CircularElements{
		AKm:                     7200.0,
		Ex:                      0.001,
		Ey:                      0.003,
		IRad:                    0.9,
		RaanRad:                 0.8,
		MeanLatitudeArgumentRad: 0.3,
	}
	gravity := ZonalHarmonicsEarth()
	convOpts := MeanConversionOptions{Tolerance: 1e-13, MaxIterations: 100}

	cases := []struct {
		terms  EcksteinHechlerTerms
		oscEy  uint64
		oscU   uint64
		mconvA uint64
		p3600  [3]uint64
	}{
		{
			terms:  EcksteinHechlerTermsOrekit,
			oscEy:  0x3f6b426606b3442e,
			oscU:   0x3fd336508a350d2b,
			mconvA: 0x40bc2000000002d3,
			p3600:  [3]uint64{0xc086713ac7e1bce1, 0xc0b645d977a05201, 0xc0b11317021ca591},
		},
		{
			terms:  EcksteinHechlerTermsPublished,
			oscEy:  0x3f6b426606b3442e,
			oscU:   0x3fd33667809cf98f,
			mconvA: 0x40bc1ffffffffffc,
			p3600:  [3]uint64{0xc0867166aa3e4625, 0xc0b645db4ec50666, 0xc0b11313aea7e869},
		},
	}

	for _, tc := range cases {
		osc, err := EcksteinHechlerOsculatingElementsWithTerms(mean, gravity, tc.terms)
		if err != nil {
			t.Fatal(err)
		}
		if math.Float64bits(osc.Ey) != tc.oscEy || math.Float64bits(osc.MeanLatitudeArgumentRad) != tc.oscU {
			t.Fatalf("terms=%d osc mismatch: ey=0x%016x u=0x%016x", tc.terms, math.Float64bits(osc.Ey), math.Float64bits(osc.MeanLatitudeArgumentRad))
		}

		cart, err := osc.ToCartesian(gravity.MuKm3S2)
		if err != nil {
			t.Fatal(err)
		}
		mconv, err := EcksteinHechlerMeanElementsWithTerms(cart, gravity, convOpts, tc.terms)
		if err != nil {
			t.Fatal(err)
		}
		if math.Float64bits(mconv.Elements.AKm) != tc.mconvA {
			t.Fatalf("terms=%d mconv.AKm = 0x%016x, want 0x%016x", tc.terms, math.Float64bits(mconv.Elements.AKm), tc.mconvA)
		}

		propMean, err := EcksteinHechlerPropagatorFromMeanElementsWithTerms(0.0, mean, gravity, tc.terms)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = propMean.Close() })
		gotTerms, err := propMean.Terms()
		if err != nil || gotTerms != tc.terms {
			t.Fatalf("propMean.Terms() = (%v, %v), want %v", gotTerms, err, tc.terms)
		}
		p3600, err := propMean.Propagate(3600.0)
		if err != nil {
			t.Fatal(err)
		}
		for i := 0; i < 3; i++ {
			if bits := math.Float64bits(p3600.PositionKm[i]); bits != tc.p3600[i] {
				t.Fatalf("terms=%d p3600[%d] = 0x%016x, want 0x%016x", tc.terms, i, bits, tc.p3600[i])
			}
		}

		propOsc, err := NewEcksteinHechlerPropagatorWithTerms(CartesianState{
			EpochTDBSeconds: 0.0,
			PositionKm:      cart.PositionKm,
			VelocityKmPerS:  cart.VelocityKmS,
		}, gravity, convOpts, tc.terms)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = propOsc.Close() })
		gotOscTerms, err := propOsc.Terms()
		if err != nil || gotOscTerms != tc.terms {
			t.Fatalf("propOsc.Terms() = (%v, %v), want %v", gotOscTerms, err, tc.terms)
		}
	}

	if _, err := EcksteinHechlerOsculatingElementsWithTerms(mean, gravity, EcksteinHechlerTerms(99)); err == nil {
		t.Fatal("expected invalid EcksteinHechlerTerms error")
	}
}
