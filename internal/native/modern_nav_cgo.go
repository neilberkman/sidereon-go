//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
#include <stdlib.h>
*/
import "C"

import (
	"errors"
	"runtime"
	"unsafe"
)

// ModernNavConstantsMatchHeader reports whether the Go modern navigation
// constants equal the values declared by the vendored C header.
func ModernNavConstantsMatchHeader() bool {
	return ModernNavMessageBeiDouCNAV1Value == uint32(C.SIDEREON_MODERN_NAV_MESSAGE_BEIDOU_CNAV1) &&
		ModernNavMessageBeiDouCNAV2Value == uint32(C.SIDEREON_MODERN_NAV_MESSAGE_BEIDOU_CNAV2) &&
		ModernNavMessageBeiDouCNAV3Value == uint32(C.SIDEREON_MODERN_NAV_MESSAGE_BEIDOU_CNAV3) &&
		ModernNavMessageNavICL1Value == uint32(C.SIDEREON_MODERN_NAV_MESSAGE_NAVIC_L1) &&
		BeiDouSatelliteTypeGEOValue == uint8(C.SIDEREON_BEIDOU_SATELLITE_TYPE_GEO) &&
		BeiDouSatelliteTypeIGSOValue == uint8(C.SIDEREON_BEIDOU_SATELLITE_TYPE_IGSO) &&
		BeiDouSatelliteTypeMEOValue == uint8(C.SIDEREON_BEIDOU_SATELLITE_TYPE_MEO) &&
		ModernNavParametersBeiDouValue == uint32(C.SIDEREON_MODERN_NAV_PARAMETERS_KIND_BEIDOU) &&
		ModernNavParametersNavICValue == uint32(C.SIDEREON_MODERN_NAV_PARAMETERS_KIND_NAVIC) &&
		BeiDouSPPSignalB1CDataValue == uint32(C.SIDEREON_BEIDOU_SPP_SIGNAL_B1C_DATA) &&
		BeiDouSPPSignalB1CPilotValue == uint32(C.SIDEREON_BEIDOU_SPP_SIGNAL_B1C_PILOT) &&
		BeiDouSPPSignalB2ADataValue == uint32(C.SIDEREON_BEIDOU_SPP_SIGNAL_B2A_DATA) &&
		BeiDouSPPSignalB2APilotValue == uint32(C.SIDEREON_BEIDOU_SPP_SIGNAL_B2A_PILOT) &&
		BeiDouSPPSignalB2BIValue == uint32(C.SIDEREON_BEIDOU_SPP_SIGNAL_B2B_I) &&
		NavMessagePreferLegacyValue == uint32(C.SIDEREON_NAV_MESSAGE_PREFERENCE_PREFER_LEGACY) &&
		NavMessagePreferModernValue == uint32(C.SIDEREON_NAV_MESSAGE_PREFERENCE_PREFER_MODERN)
}

func modernFlag(value bool) C.uint8_t {
	if value {
		return 1
	}
	return 0
}

func beidouCNAVFieldsToC(v NativeBeiDouCNAVFields) C.SidereonBeidouCnavFields {
	out := C.SidereonBeidouCnavFields{
		has_satellite_type: modernFlag(v.HasSatelliteType), satellite_type: C.uint8_t(v.SatelliteType),
		has_top_sow: modernFlag(v.HasTopSOW), top_sow: C.double(v.TopSOW),
		has_sismai: modernFlag(v.HasSISMAI), sismai: C.int8_t(v.SISMAI),
		has_integrity: modernFlag(v.HasIntegrity), integrity: C.uint8_t(v.Integrity),
		has_isc_b1cd_s: modernFlag(v.HasISCB1CDS), isc_b1cd_s: C.double(v.ISCB1CDS),
		has_isc_b2ad_s: modernFlag(v.HasISCB2ADS), isc_b2ad_s: C.double(v.ISCB2ADS),
		has_tgd_b1cp_s: modernFlag(v.HasTGDB1CPS), tgd_b1cp_s: C.double(v.TGDB1CPS),
		has_tgd_b2ap_s: modernFlag(v.HasTGDB2APS), tgd_b2ap_s: C.double(v.TGDB2APS),
		has_tgd_b2bi_s: modernFlag(v.HasTGDB2BIS), tgd_b2bi_s: C.double(v.TGDB2BIS),
		has_iode: modernFlag(v.HasIODE), iode: C.uint8_t(v.IODE),
		has_iodc: modernFlag(v.HasIODC), iodc: C.uint16_t(v.IODC),
	}
	for i := 0; i < 4; i++ {
		out.has_sisai[i] = modernFlag(v.HasSISAI[i])
		out.sisai[i] = C.int8_t(v.SISAI[i])
	}
	return out
}

func beidouCNAVFieldsFromC(v C.SidereonBeidouCnavFields) NativeBeiDouCNAVFields {
	out := NativeBeiDouCNAVFields{
		HasSatelliteType: v.has_satellite_type != 0, SatelliteType: uint8(v.satellite_type),
		HasTopSOW: v.has_top_sow != 0, TopSOW: float64(v.top_sow),
		HasSISMAI: v.has_sismai != 0, SISMAI: int8(v.sismai),
		HasIntegrity: v.has_integrity != 0, Integrity: uint8(v.integrity),
		HasISCB1CDS: v.has_isc_b1cd_s != 0, ISCB1CDS: float64(v.isc_b1cd_s),
		HasISCB2ADS: v.has_isc_b2ad_s != 0, ISCB2ADS: float64(v.isc_b2ad_s),
		HasTGDB1CPS: v.has_tgd_b1cp_s != 0, TGDB1CPS: float64(v.tgd_b1cp_s),
		HasTGDB2APS: v.has_tgd_b2ap_s != 0, TGDB2APS: float64(v.tgd_b2ap_s),
		HasTGDB2BIS: v.has_tgd_b2bi_s != 0, TGDB2BIS: float64(v.tgd_b2bi_s),
		HasIODE: v.has_iode != 0, IODE: uint8(v.iode),
		HasIODC: v.has_iodc != 0, IODC: uint16(v.iodc),
	}
	for i := 0; i < 4; i++ {
		out.HasSISAI[i] = v.has_sisai[i] != 0
		out.SISAI[i] = int8(v.sisai[i])
	}
	return out
}

func navicL1FieldsToC(v NativeNavICL1Fields) C.SidereonNavicL1Fields {
	return C.SidereonNavicL1Fields{
		has_iodec: modernFlag(v.HasIODEC), iodec: C.uint8_t(v.IODEC),
		has_urai: modernFlag(v.HasURAI), urai: C.int8_t(v.URAI),
		has_rsf: modernFlag(v.HasRSF), rsf: C.uint8_t(v.RSF),
		has_tgd_l1p_l5_s: modernFlag(v.HasTGDL1PL5S), tgd_l1p_l5_s: C.double(v.TGDL1PL5S),
		has_tgd_s_l5_s: modernFlag(v.HasTGDSL5S), tgd_s_l5_s: C.double(v.TGDSL5S),
		has_isc_s_l1p_s: modernFlag(v.HasISCSL1PS), isc_s_l1p_s: C.double(v.ISCSL1PS),
		has_isc_l1d_l1p_s: modernFlag(v.HasISCL1DL1PS), isc_l1d_l1p_s: C.double(v.ISCL1DL1PS),
		has_isc_l1p_s_s: modernFlag(v.HasISCL1PSS), isc_l1p_s_s: C.double(v.ISCL1PSS),
		has_isc_l1d_s_s: modernFlag(v.HasISCL1DSS), isc_l1d_s_s: C.double(v.ISCL1DSS),
	}
}

func navicL1FieldsFromC(v C.SidereonNavicL1Fields) NativeNavICL1Fields {
	return NativeNavICL1Fields{
		HasIODEC: v.has_iodec != 0, IODEC: uint8(v.iodec),
		HasURAI: v.has_urai != 0, URAI: int8(v.urai),
		HasRSF: v.has_rsf != 0, RSF: uint8(v.rsf),
		HasTGDL1PL5S: v.has_tgd_l1p_l5_s != 0, TGDL1PL5S: float64(v.tgd_l1p_l5_s),
		HasTGDSL5S: v.has_tgd_s_l5_s != 0, TGDSL5S: float64(v.tgd_s_l5_s),
		HasISCSL1PS: v.has_isc_s_l1p_s != 0, ISCSL1PS: float64(v.isc_s_l1p_s),
		HasISCL1DL1PS: v.has_isc_l1d_l1p_s != 0, ISCL1DL1PS: float64(v.isc_l1d_l1p_s),
		HasISCL1PSS: v.has_isc_l1p_s_s != 0, ISCL1PSS: float64(v.isc_l1p_s_s),
		HasISCL1DSS: v.has_isc_l1d_s_s != 0, ISCL1DSS: float64(v.isc_l1d_s_s),
	}
}

func elementsFromC(v C.SidereonKeplerianElements) NativeKeplerianElements {
	return NativeKeplerianElements{SqrtA: float64(v.sqrt_a), E: float64(v.e), M0: float64(v.m0), DeltaN: float64(v.delta_n), Omega0: float64(v.omega0), I0: float64(v.i0), Omega: float64(v.omega), OmegaDot: float64(v.omega_dot), IDot: float64(v.idot), CUC: float64(v.cuc), CUS: float64(v.cus), CRC: float64(v.crc), CRS: float64(v.crs), CIC: float64(v.cic), CIS: float64(v.cis), ToeSOW: float64(v.toe_sow)}
}

func modernRecordToC(v NativeModernBroadcastRecord) (C.SidereonModernBroadcastRecord, error) {
	token, err := tokenToC(v.SatelliteID)
	if err != nil {
		return C.SidereonModernBroadcastRecord{}, err
	}
	return C.SidereonModernBroadcastRecord{
		satellite_id: token,
		message:      C.uint32_t(v.Message),
		clock_epoch: C.SidereonNavEpoch{
			year: C.int32_t(v.ClockEpoch.Year), month: C.uint8_t(v.ClockEpoch.Month), day: C.uint8_t(v.ClockEpoch.Day),
			hour: C.uint8_t(v.ClockEpoch.Hour), minute: C.uint8_t(v.ClockEpoch.Minute), second: C.double(v.ClockEpoch.Second),
		},
		toc:                              weekTowToC(v.Toc),
		toe:                              weekTowToC(v.Toe),
		elements:                         cElements(v.Elements),
		clock:                            cClock(v.Clock),
		has_adot_m_s:                     modernFlag(v.HasADotMPerS),
		adot_m_s:                         C.double(v.ADotMPerS),
		has_delta_n_dot_rad_s2:           modernFlag(v.HasDeltaNDotRadPerS2),
		delta_n_dot_rad_s2:               C.double(v.DeltaNDotRadPerS2),
		has_health:                       modernFlag(v.HasHealth),
		health:                           C.uint8_t(v.Health),
		has_stated_transmission_time_sow: modernFlag(v.HasStatedTransmissionTimeSOW),
		stated_transmission_time_sow:     C.double(v.StatedTransmissionTimeSOW),
		parameters_kind:                  C.uint32_t(v.ParametersKind),
		beidou:                           beidouCNAVFieldsToC(v.BeiDou),
		navic:                            navicL1FieldsToC(v.NavIC),
	}, nil
}

func modernRecordFromC(v C.SidereonModernBroadcastRecord) NativeModernBroadcastRecord {
	return NativeModernBroadcastRecord{
		SatelliteID: tokenFromC(v.satellite_id),
		Message:     uint32(v.message),
		ClockEpoch: NativeNavEpoch{
			Year: int32(v.clock_epoch.year), Month: uint8(v.clock_epoch.month), Day: uint8(v.clock_epoch.day),
			Hour: uint8(v.clock_epoch.hour), Minute: uint8(v.clock_epoch.minute), Second: float64(v.clock_epoch.second),
		},
		Toc:                          weekTowFromC(v.toc),
		Toe:                          weekTowFromC(v.toe),
		Elements:                     elementsFromC(v.elements),
		Clock:                        NativeClockPolynomial{AF0: float64(v.clock.af0), AF1: float64(v.clock.af1), AF2: float64(v.clock.af2), TocSOW: float64(v.clock.toc_sow)},
		HasADotMPerS:                 v.has_adot_m_s != 0,
		ADotMPerS:                    float64(v.adot_m_s),
		HasDeltaNDotRadPerS2:         v.has_delta_n_dot_rad_s2 != 0,
		DeltaNDotRadPerS2:            float64(v.delta_n_dot_rad_s2),
		HasHealth:                    v.has_health != 0,
		Health:                       uint8(v.health),
		HasStatedTransmissionTimeSOW: v.has_stated_transmission_time_sow != 0,
		StatedTransmissionTimeSOW:    float64(v.stated_transmission_time_sow),
		ParametersKind:               uint32(v.parameters_kind),
		BeiDou:                       beidouCNAVFieldsFromC(v.beidou),
		NavIC:                        navicL1FieldsFromC(v.navic),
	}
}

func DefaultBeiDouCNAVFields() (NativeBeiDouCNAVFields, error) {
	var out C.SidereonBeidouCnavFields
	withCThread(func() { out = C.sidereon_beidou_cnav_fields_default() })
	return beidouCNAVFieldsFromC(out), nil
}

func DefaultNavICL1Fields() (NativeNavICL1Fields, error) {
	var out C.SidereonNavicL1Fields
	withCThread(func() { out = C.sidereon_navic_l1_fields_default() })
	return navicL1FieldsFromC(out), nil
}

func ModernNavMessageFromRINEX(system uint32, token string) (uint32, bool, error) {
	if err := rejectEmbeddedNUL(token, "modern navigation message token"); err != nil {
		return 0, false, err
	}
	cToken := C.CString(token)
	defer C.free(unsafe.Pointer(cToken))
	var found C.bool
	var message C.uint32_t
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_modern_nav_message_from_rinex(C.uint32_t(system), cToken, &found, &message))
	})
	return uint32(message), bool(found), err
}

func ModernNavMessageRINEXToken(message uint32) (string, error) {
	out, err := copyNativeBytes("modern navigation message token", func(buffer *C.uint8_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_modern_nav_message_rinex_token(C.uint32_t(message), buffer, length, written, required)
	})
	return string(out), err
}

func BeiDouSatelliteTypeFromCode(code uint8) (uint8, bool, error) {
	var found C.bool
	var value C.uint8_t
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_beidou_satellite_type_from_code(C.uint8_t(code), &found, &value))
	})
	return uint8(value), bool(found), err
}

func BeiDouSatelliteTypeReferenceAxisM(satelliteType uint8) (float64, error) {
	var out C.double
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_beidou_satellite_type_reference_axis_m(C.uint8_t(satelliteType), &out))
	})
	return float64(out), err
}

func withModernRecord(record NativeModernBroadcastRecord, fn func(*C.SidereonModernBroadcastRecord) uint32) error {
	value, err := modernRecordToC(record)
	if err != nil {
		return err
	}
	return callStatus(func() uint32 { return fn(&value) })
}

func ModernBroadcastRecordValidate(record NativeModernBroadcastRecord) error {
	return withModernRecord(record, func(p *C.SidereonModernBroadcastRecord) uint32 {
		return uint32(C.sidereon_modern_broadcast_record_validate(p))
	})
}

func ModernBroadcastRecordFromRINEX(frame []byte) (NativeModernBroadcastRecord, error) {
	var out C.SidereonModernBroadcastRecord
	err := withInput(frame, func(data *C.uint8_t, length C.size_t) uint32 {
		return uint32(C.sidereon_modern_broadcast_record_from_rinex(data, length, &out))
	})
	if err != nil {
		return NativeModernBroadcastRecord{}, err
	}
	return modernRecordFromC(out), nil
}

func ModernBroadcastRecordToRINEX(record NativeModernBroadcastRecord) ([]byte, error) {
	value, err := modernRecordToC(record)
	if err != nil {
		return nil, err
	}
	return copyNativeBytes("modern broadcast record RINEX frame", func(buffer *C.uint8_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_modern_broadcast_record_to_rinex(&value, buffer, length, written, required)
	})
}

func withModernRecordArray(records []NativeModernBroadcastRecord, fn func(*C.SidereonModernBroadcastRecord, C.size_t) error) error {
	count, err := checkedNativeSize(len(records))
	if err != nil {
		return err
	}
	if len(records) == 0 {
		return fn(nil, count)
	}
	size, err := checkedNativeAllocationSize(len(records), unsafe.Sizeof(C.SidereonModernBroadcastRecord{}))
	if err != nil {
		return err
	}
	memory := C.calloc(1, C.size_t(size))
	if memory == nil {
		return errors.New("sidereon: unable to allocate native modern broadcast records")
	}
	defer C.free(memory)
	rows := unsafe.Slice((*C.SidereonModernBroadcastRecord)(memory), len(records))
	for i, record := range records {
		row, err := modernRecordToC(record)
		if err != nil {
			return err
		}
		rows[i] = row
	}
	return fn(&rows[0], count)
}

func EncodeRINEXNavV4Modern(records []NativeModernBroadcastRecord) ([]byte, error) {
	var out []byte
	err := withModernRecordArray(records, func(rows *C.SidereonModernBroadcastRecord, count C.size_t) error {
		var copyErr error
		out, copyErr = copyNativeBytes("RINEX 4 modern navigation file", func(buffer *C.uint8_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_encode_rinex_nav_v4_modern(rows, count, buffer, length, written, required)
		})
		return copyErr
	})
	return out, err
}

func ParseRINEXNavModernRecords(data []byte) ([]NativeModernBroadcastRecord, error) {
	var handle *C.SidereonRinexNavModernRecords
	err := withInput(data, func(input *C.uint8_t, length C.size_t) uint32 {
		return uint32(C.sidereon_parse_rinex_nav_modern_records(input, length, &handle))
	})
	if err != nil {
		if handle != nil {
			withCThread(func() { C.sidereon_rinex_nav_modern_records_free(handle) })
		}
		return nil, err
	}
	if handle == nil {
		return nil, missingNativeHandle("RINEX modern navigation records")
	}
	defer withCThread(func() { C.sidereon_rinex_nav_modern_records_free(handle) })
	var count C.size_t
	if err := callStatus(func() uint32 { return uint32(C.sidereon_rinex_nav_modern_records_count(handle, &count)) }); err != nil {
		return nil, err
	}
	n, err := sizeTToInt(count, "RINEX modern navigation record count")
	if err != nil {
		return nil, err
	}
	out := make([]NativeModernBroadcastRecord, n)
	for i := 0; i < n; i++ {
		var row C.SidereonModernBroadcastRecord
		if err := callStatus(func() uint32 {
			return uint32(C.sidereon_rinex_nav_modern_records_item(handle, C.size_t(i), &row))
		}); err != nil {
			return nil, err
		}
		out[i] = modernRecordFromC(row)
	}
	return out, nil
}

func ModernBroadcastRecordBeiDouCodeDelayS(record NativeModernBroadcastRecord, signal uint32) (float64, error) {
	var out C.double
	err := withModernRecord(record, func(p *C.SidereonModernBroadcastRecord) uint32 {
		return uint32(C.sidereon_modern_broadcast_record_beidou_code_delay_s(p, C.uint32_t(signal), &out))
	})
	return float64(out), err
}

func ModernBroadcastRecordBeiDouIonosphereFreeDelayS(record NativeModernBroadcastRecord, first, second uint32) (float64, error) {
	var out C.double
	err := withModernRecord(record, func(p *C.SidereonModernBroadcastRecord) uint32 {
		return uint32(C.sidereon_modern_broadcast_record_beidou_ionosphere_free_delay_s(p, C.uint32_t(first), C.uint32_t(second), &out))
	})
	return float64(out), err
}

func ModernBroadcastRecordNavICL1CodeDelayS(record NativeModernBroadcastRecord, data bool) (float64, error) {
	var out C.double
	err := withModernRecord(record, func(p *C.SidereonModernBroadcastRecord) uint32 {
		return uint32(C.sidereon_modern_broadcast_record_navic_l1_code_delay_s(p, C.bool(data), &out))
	})
	return float64(out), err
}

func ModernBroadcastRecordNavICL5CodeDelayS(record NativeModernBroadcastRecord) (float64, error) {
	var out C.double
	err := withModernRecord(record, func(p *C.SidereonModernBroadcastRecord) uint32 {
		return uint32(C.sidereon_modern_broadcast_record_navic_l5_code_delay_s(p, &out))
	})
	return float64(out), err
}

func ModernBroadcastRecordIssue(record NativeModernBroadcastRecord) (uint8, bool, error) {
	var present C.bool
	var issue C.uint8_t
	err := withModernRecord(record, func(p *C.SidereonModernBroadcastRecord) uint32 {
		return uint32(C.sidereon_modern_broadcast_record_issue(p, &present, &issue))
	})
	return uint8(issue), bool(present), err
}

func modernOptionalFloat(record NativeModernBroadcastRecord, call func(*C.SidereonModernBroadcastRecord, *C.bool, *C.double) C.enum_SidereonStatus) (float64, bool, error) {
	var present C.bool
	var value C.double
	err := withModernRecord(record, func(p *C.SidereonModernBroadcastRecord) uint32 {
		return uint32(call(p, &present, &value))
	})
	return float64(value), bool(present), err
}

func ModernBroadcastRecordValidityLimitS(record NativeModernBroadcastRecord) (float64, bool, error) {
	return modernOptionalFloat(record, func(p *C.SidereonModernBroadcastRecord, present *C.bool, value *C.double) C.enum_SidereonStatus {
		return C.sidereon_modern_broadcast_record_validity_limit_s(p, present, value)
	})
}

func ModernBroadcastRecordDeltaAM(record NativeModernBroadcastRecord) (float64, bool, error) {
	return modernOptionalFloat(record, func(p *C.SidereonModernBroadcastRecord, present *C.bool, value *C.double) C.enum_SidereonStatus {
		return C.sidereon_modern_broadcast_record_delta_a_m(p, present, value)
	})
}

func ModernBroadcastRecordTransmissionTimeSOW(record NativeModernBroadcastRecord) (float64, bool, error) {
	return modernOptionalFloat(record, func(p *C.SidereonModernBroadcastRecord, present *C.bool, value *C.double) C.enum_SidereonStatus {
		return C.sidereon_modern_broadcast_record_transmission_time_sow(p, present, value)
	})
}

func ModernBroadcastRecordIsUsable(record NativeModernBroadcastRecord) (bool, error) {
	var out C.bool
	err := withModernRecord(record, func(p *C.SidereonModernBroadcastRecord) uint32 {
		return uint32(C.sidereon_modern_broadcast_record_is_usable(p, &out))
	})
	return bool(out), err
}

func ModernBroadcastRecordEvaluate(record NativeModernBroadcastRecord, toeOffsetS, tocOffsetS float64) (NativeModernBroadcastEvaluation, error) {
	var out C.SidereonModernBroadcastEvaluation
	if err := withModernRecord(record, func(p *C.SidereonModernBroadcastRecord) uint32 {
		return uint32(C.sidereon_modern_broadcast_record_evaluate(p, C.double(toeOffsetS), C.double(tocOffsetS), &out))
	}); err != nil {
		return NativeModernBroadcastEvaluation{}, err
	}
	orbit, err := orbitStateFromC(out.state.orbit)
	if err != nil {
		return NativeModernBroadcastEvaluation{}, err
	}
	return NativeModernBroadcastEvaluation{
		State:         NativeSatelliteState{Orbit: orbit, Clock: clockOffsetFromC(out.state.clock)},
		VelocityMPerS: vec3FromC(out.velocity_m_s),
	}, nil
}

func BroadcastGroupDelaysTryBeiDouCodeDelayM(delays NativeBroadcastGroupDelays, signal uint32) (float64, error) {
	cDelays := cBroadcastGroupDelays(delays)
	var out C.double
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_broadcast_group_delays_try_beidou_code_delay_m(&cDelays, C.uint32_t(signal), &out))
	})
	return float64(out), err
}

func BroadcastEphemerisFromModernRecords(records []NativeModernBroadcastRecord) (*BroadcastEphemeris, error) {
	var handle *C.SidereonBroadcastEphemeris
	err := withModernRecordArray(records, func(rows *C.SidereonModernBroadcastRecord, count C.size_t) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_broadcast_ephemeris_from_modern_records(rows, count, &handle))
		})
	})
	if err != nil {
		if handle != nil {
			withCThread(func() { C.sidereon_broadcast_ephemeris_free(handle) })
		}
		return nil, err
	}
	return newBroadcastEphemeris(handle)
}

func (b *BroadcastEphemeris) ExtendModernRecords(records []NativeModernBroadcastRecord) error {
	if b == nil || b.resource == nil {
		return ErrClosed
	}
	err := withModernRecordArray(records, func(rows *C.SidereonModernBroadcastRecord, count C.size_t) error {
		return b.resource.withExclusive(func(pointer unsafe.Pointer) error {
			return callStatus(func() uint32 {
				return uint32(C.sidereon_broadcast_ephemeris_extend_modern_records((*C.SidereonBroadcastEphemeris)(pointer), rows, count))
			})
		})
	})
	runtime.KeepAlive(b)
	return err
}

func (b *BroadcastEphemeris) ModernRecords() ([]NativeModernBroadcastRecord, error) {
	if b == nil || b.resource == nil {
		return nil, ErrClosed
	}
	var rows []C.SidereonModernBroadcastRecord
	err := b.resource.with(func(pointer unsafe.Pointer) error {
		var readErr error
		rows, readErr = orbitReadRows("modern broadcast records", func(out *C.SidereonModernBroadcastRecord, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_broadcast_ephemeris_modern_records((*C.SidereonBroadcastEphemeris)(pointer), out, length, written, required)
		})
		return readErr
	})
	runtime.KeepAlive(b)
	if err != nil {
		return nil, err
	}
	return orbitMap(rows, modernRecordFromC), nil
}

func (b *BroadcastEphemeris) ModernRecordCount() (int, error) {
	if b == nil || b.resource == nil {
		return 0, ErrClosed
	}
	var out C.size_t
	err := b.resource.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_broadcast_ephemeris_modern_record_count((*C.SidereonBroadcastEphemeris)(pointer), &out))
		})
	})
	runtime.KeepAlive(b)
	if err != nil {
		return 0, err
	}
	return sizeTToInt(out, "modern broadcast record count")
}

func (b *BroadcastEphemeris) selectModern(satellite string, call func(unsafe.Pointer, *C.char, *C.SidereonModernBroadcastRecord, *C.bool) C.enum_SidereonStatus) (NativeModernBroadcastRecord, bool, error) {
	if b == nil || b.resource == nil {
		return NativeModernBroadcastRecord{}, false, ErrClosed
	}
	if err := rejectEmbeddedNUL(satellite, "satellite token"); err != nil {
		return NativeModernBroadcastRecord{}, false, err
	}
	cSatellite := C.CString(satellite)
	defer C.free(unsafe.Pointer(cSatellite))
	var out C.SidereonModernBroadcastRecord
	var present C.bool
	err := b.resource.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 { return uint32(call(pointer, cSatellite, &out, &present)) })
	})
	runtime.KeepAlive(b)
	if err != nil || !bool(present) {
		return NativeModernBroadcastRecord{}, false, err
	}
	return modernRecordFromC(out), true, nil
}

func (b *BroadcastEphemeris) SelectModernRecordAt(satellite string, epochJ2000S float64) (NativeModernBroadcastRecord, bool, error) {
	return b.selectModern(satellite, func(pointer unsafe.Pointer, sat *C.char, out *C.SidereonModernBroadcastRecord, present *C.bool) C.enum_SidereonStatus {
		return C.sidereon_broadcast_ephemeris_select_modern_record_at((*C.SidereonBroadcastEphemeris)(pointer), sat, C.double(epochJ2000S), out, present)
	})
}

func (b *BroadcastEphemeris) SelectModernByIssueAt(satellite string, message uint32, issue uint8, epochJ2000S float64) (NativeModernBroadcastRecord, bool, error) {
	return b.selectModern(satellite, func(pointer unsafe.Pointer, sat *C.char, out *C.SidereonModernBroadcastRecord, present *C.bool) C.enum_SidereonStatus {
		return C.sidereon_broadcast_ephemeris_select_modern_by_issue_at((*C.SidereonBroadcastEphemeris)(pointer), sat, C.uint32_t(message), C.uint8_t(issue), C.double(epochJ2000S), out, present)
	})
}
