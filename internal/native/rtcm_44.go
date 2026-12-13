//go:build cgo && sidereon_use_system_lib && sidereon_4_4 && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64)) || (windows && amd64))

package native

/*
#include <sidereon_4_4.h>
*/
import "C"

func RTCMGLONASSBroadcastRecord(value NativeRTCMGLONASSEphemeris, receptionGPSTJ2000S float64) (NativeGlonassRecord, error) {
	return rtcmGLONASSBroadcastRecord(cRTCMGLONASSEphemeris(value), receptionGPSTJ2000S)
}

func (m *RtcmMessages) GLONASSBroadcastRecord(index int, receptionGPSTJ2000S float64) (NativeGlonassRecord, error) {
	eph, err := m.readGLONASSEphemeris(index)
	if err != nil {
		return NativeGlonassRecord{}, err
	}
	return rtcmGLONASSBroadcastRecord(eph, receptionGPSTJ2000S)
}

func rtcmGLONASSBroadcastRecord(eph C.SidereonRtcmGlonassEphemeris, receptionGPSTJ2000S float64) (NativeGlonassRecord, error) {
	var record C.SidereonGlonassRecord
	err := rtcmCallStatus(func() uint32 {
		return uint32(C.sidereon_rtcm_glonass_ephemeris_to_broadcast_record(&eph, C.double(receptionGPSTJ2000S), &record))
	})
	return glonassRecordFromC(record), err
}
