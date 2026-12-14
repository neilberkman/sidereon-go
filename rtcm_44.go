//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import "sidereon.dev/go/v4/internal/native"

// ToBroadcastRecord converts an RTCM 1020 ephemeris to a GLONASS state vector
// in SI units. The GPST reception time in seconds since J2000 resolves the UTC
// reference and frame times to within half a day of reception. Fields outside
// their encoded widths return an RTCMError. Use
// RTCMMessages.GLONASSBroadcastRecord to retain signed zeros from a frame.
func (e RTCMGLONASSEphemeris) ToBroadcastRecord(receptionGPSTJ2000S float64) (GLONASSRecord, error) {
	record, err := native.RTCMGLONASSBroadcastRecord(native.NativeRTCMGLONASSEphemeris(e), receptionGPSTJ2000S)
	return glonassRecordFromNative(record), publicError(err)
}

// GLONASSBroadcastRecord converts a zero-based RTCM 1020 message to a GLONASS
// state vector, preserving signed zeros in the transmitted fields. Reception
// is GPST seconds since J2000.
func (m *RTCMMessages) GLONASSBroadcastRecord(index int, receptionGPSTJ2000S float64) (GLONASSRecord, error) {
	if m == nil || m.handle == nil {
		return GLONASSRecord{}, ErrClosed
	}
	record, err := m.handle.GLONASSBroadcastRecord(index, receptionGPSTJ2000S)
	return glonassRecordFromNative(record), publicError(err)
}
