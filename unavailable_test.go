//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"testing"

	"sidereon.dev/go/v4/internal/native"
)

// TestUnavailableBuildReturnsUnavailable checks one call from each API family
// in a build without the native library.
func TestUnavailableBuildReturnsUnavailable(t *testing.T) {
	epoch := CivilDateTime{Year: 2020, Month: 6, Day: 25}
	calls := []struct {
		family string
		call   func() error
	}{
		{"time", func() error { _, err := CivilToJ2000Seconds(epoch); return err }},
		{"leap seconds", func() error { _, err := TryFindLeapSeconds(2459000.5); return err }},
		{"frames", func() error { _, err := PolarMotionMatrix(0, 0); return err }},
		{"geodesy", func() error { _, err := GeodesicInverse(0, 0, 1, 1); return err }},
		{"orbital elements", func() error {
			_, err := CartesianToClassical(CartesianState{PositionKm: [3]float64{7000, 0, 0}, VelocityKmPerS: [3]float64{0, 7.5, 0}}, 398600.4418)
			return err
		}},
		{"sun and moon", func() error { _, _, err := SunMoonECI(0); return err }},
		{"TLE", func() error { _, err := ParseTLE("", ""); return err }},
		{"OMM", func() error { _, err := ParseOMMKVN([]byte("CCSDS_OMM_VERS = 2.0\n")); return err }},
		{"TDM", func() error { _, err := ParseTDMKVN([]byte("CCSDS_TDM_VERS = 2.0\n")); return err }},
		{"SP3", func() error { _, err := LoadSP3([]byte("#dP")); return err }},
		{"RINEX observation", func() error { _, err := ParseRINEXObservation([]byte("     3.04")); return err }},
		{"broadcast ephemeris", func() error { _, err := ParseBroadcastEphemeris([]byte("     3.04")); return err }},
		{"RINEX clock", func() error { _, err := ParseRINEXClock([]byte("     3.04")); return err }},
		{"IONEX", func() error { _, err := ParseIONEX([]byte("     1.0")); return err }},
		{"BLQ", func() error { _, _, err := ParseBLQ([]byte("$$ BLQ\n")); return err }},
		{"RTCM", func() error { _, err := DecodeRTCM([]byte{0xd3, 0, 0}); return err }},
		{"SSR", func() error { _, err := DecodeSSRMessage([]byte{0x3e, 0xd0}); return err }},
		{"RTKLIB numbering", func() error { _, err := RTKLIBSatelliteNumber(GNSSSystemGPS, 1); return err }},
		{"RTK", func() error { _, err := DefaultRTKFloatOptions(); return err }},
		{"PPP float", func() error { _, err := DefaultPPPFloatOptions(); return err }},
		{"PPP kinematic", func() error { _, err := DefaultPPPKinematicConfig(); return err }},
		{"PPP RAIM", func() error { _, err := PPPRAIMGlobalTest(nil, 4, PPPRAIMConfig{}); return err }},
		{"PPP cycle slip", func() error { _, err := DefaultPPPCycleSlipConfig(); return err }},
		{"PPP velocity", func() error {
			_, err := PredictPPPRangeRateMS(PPPVelocityObservation{}, PPPReceiverVelocityState{})
			return err
		}},
		{"TEC", func() error { _, err := DefaultTECConfig(); return err }},
		{"TEC estimate", func() error { _, err := TECCodeGeometryFreeM(PPPDualFrequencyObservation{}); return err }},
		{"TEC grid", func() error { _, _, err := NewTECGrid(TECGridInput{}); return err }},
		{"estimation", func() error { _, err := NIS(1, 1); return err }},
		{"fusion", func() error { _, err := DefaultFusionFilterConfig(); return err }},
		{"integrity", func() error { _, err := RunARAIM(ARAIMGeometry{}, ARAIMISM{}, ARAIMAllocation{}); return err }},
	}
	for _, c := range calls {
		t.Run(c.family, func(t *testing.T) {
			if err := c.call(); !errors.Is(err, native.ErrUnavailable) {
				t.Fatalf("error = %v, want one matching native.ErrUnavailable", err)
			}
		})
	}
}
