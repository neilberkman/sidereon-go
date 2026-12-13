//go:build cgo && sidereon_use_system_lib && sidereon_4_4 && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64)) || (windows && amd64))

package sidereon

import (
	"errors"
	"strings"
	"testing"
)

func TestRTCMGLONASSBroadcastRecordFixture(t *testing.T) {
	fx := readReferenceFields(t, "rtcm_glonass")
	frame := referenceField[[]byte](t, fx, "frame")
	messages := orbitalResource[*RTCMMessages](t)(DecodeRTCM(frame))
	eph := orbitalResult[RTCMGLONASSEphemeris](t)(messages.GLONASSEphemeris(0))
	check := func(record GLONASSRecord, want referenceFields) {
		t.Helper()
		orbitalEqual(t, referenceField[string](t, want, "satellite_id"))(record.SatelliteID, nil)
		orbitalEqual(t, referenceField[int32](t, want, "channel"))(record.FrequencyChannel, nil)
		orbitalEqual(t, referenceField[int32](t, want, "stated_channel"))(record.StatedFrequencyChannel, nil)
		checkReferenceVector(t, want, "position_m", record.PositionM)
		checkReferenceVector(t, want, "velocity_m_s", record.VelocityMPerS)
		checkReferenceVector(t, want, "acceleration_m_s2", record.AccelerationMPerS2)
		if !record.HasMessageFrameTime || !record.HasAgeDays || !record.HasStatusFlags ||
			!record.HasL1L2GroupDelayFieldS || !record.HasURAI || !record.HasHealthFlags {
			t.Fatalf("missing broadcast metadata: %+v", record)
		}
		checkReferenceFloats(t, "epochs and clock", []float64{record.ToeUTCJ2000S, record.EpochUTCJ2000S,
			record.MessageFrameTimeS, record.ClockBiasS, record.GammaN}, referenceField[[]referenceFloat](t, want, "epochs_and_clock"))
		checkReferenceFloats(t, "status", []float64{record.SVHealth, record.AgeDays, record.StatusFlags,
			record.L1L2GroupDelayFieldS, record.URAI, record.HealthFlags}, referenceField[[]referenceFloat](t, want, "status"))
	}
	cases := referenceField[[]referenceFields](t, fx, "cases")
	for _, tc := range cases {
		reception := float64(referenceField[referenceFloat](t, tc, "reception_gpst_j2000_s"))
		check(orbitalResult[GLONASSRecord](t)(messages.GLONASSBroadcastRecord(0, reception)), referenceField[referenceFields](t, tc, "frame_record"))
		check(orbitalResult[GLONASSRecord](t)(eph.ToBroadcastRecord(reception)), referenceField[referenceFields](t, tc, "detached_record"))
	}
	eph.FrequencyChannel = 32
	_, err := eph.ToBroadcastRecord(646315218)
	var typed *RTCMError
	if !errors.As(err, &typed) || typed.Class != RTCMErrorClassConversion ||
		!strings.Contains(string(typed.Payload), `"variant":"GlonassFrequencyChannelOutOfRange"`) {
		t.Fatalf("GLONASS channel error = %v, RTCM payload = %+v", err, typed)
	}
}
