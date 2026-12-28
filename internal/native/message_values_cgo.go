//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
#include <stdlib.h>
*/
import "C"

import (
	"runtime"
	"unsafe"
)

const (
	NTRIPRecordStreamValue  uint32 = C.SIDEREON_NTRIP_RECORD_KIND_STREAM
	NTRIPRecordCasterValue  uint32 = C.SIDEREON_NTRIP_RECORD_KIND_CASTER
	NTRIPRecordNetworkValue uint32 = C.SIDEREON_NTRIP_RECORD_KIND_NETWORK
	NTRIPRecordOtherValue   uint32 = C.SIDEREON_NTRIP_RECORD_KIND_OTHER
)

// statedDouble gives the flag and the value of a number that may be nil.
func statedDouble(value *float64) (C.bool, C.double) {
	if value == nil {
		return false, 0
	}
	return true, C.double(*value)
}

func nmeaFixC(value NMEAFix) (out C.SidereonNmeaFix) {
	out.has_time, out.utc_seconds_of_day = statedDouble(value.UTCSecondsOfDay)
	if value.PositionDeg != nil {
		out.has_position, out.latitude_deg, out.longitude_deg = true, C.double(value.PositionDeg[0]), C.double(value.PositionDeg[1])
	}
	out.coordinate_decimals = C.uint8_t(value.CoordinateDecimals)
	if value.SatellitesUsed != nil {
		out.has_satellites_used, out.satellites_used = true, C.uint8_t(*value.SatellitesUsed)
	}
	out.has_hdop, out.hdop = statedDouble(value.HDOP)
	out.has_altitude_msl_m, out.altitude_msl_m = statedDouble(value.AltitudeMSLM)
	out.has_geoid_separation_m, out.geoid_separation_m = statedDouble(value.GeoidSeparationM)
	out.has_differential_age_s, out.differential_age_s = statedDouble(value.DifferentialAgeS)
	if value.DifferentialStationID != nil {
		out.has_differential_station_id, out.differential_station_id = true, C.uint16_t(*value.DifferentialStationID)
	}
	return out
}

func nmeaTalkerC(talker string) (out [C.NMEA_TALKER_C_BYTES]C.char, err error) {
	if len(talker) != len(out)-1 {
		return out, invalidArgument("talker must have two characters")
	}
	for i := range len(talker) {
		out[i] = C.char(talker[i])
	}
	return out, nil
}

func WriteNMEAGGAFields(talker string, fix NMEAFix, quality *uint32) (string, error) {
	name, err := nmeaTalkerC(talker)
	if err != nil {
		return "", err
	}
	fields := C.SidereonNmeaGgaFields{talker: name, fix: nmeaFixC(fix)}
	if quality != nil {
		fields.has_quality, fields.quality = true, C.uint32_t(*quality)
	}
	return orbitText("GGA sentence", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_nmea_write_gga_fields(&fields, out, n, w, r)
	})
}

func WriteNMEAGNS(talker string, fix NMEAFix, modeIndicator string, navigationalStatus byte) (string, error) {
	name, err := nmeaTalkerC(talker)
	if err != nil {
		return "", err
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	rows, err := allocRows[C.SidereonNmeaGnsFields](alloc, 1, "GNS fields")
	if err != nil {
		return "", err
	}
	rows[0] = C.SidereonNmeaGnsFields{talker: name, fix: nmeaFixC(fix), navigational_status: C.char(navigationalStatus)}
	if modeIndicator != "" {
		if rows[0].mode_indicator, err = alloc.cstring(modeIndicator, "mode_indicator"); err != nil {
			return "", err
		}
	}
	return orbitText("GNS sentence", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_nmea_write_gns(&rows[0], out, n, w, r)
	})
}

// nmeaOfTalker writes a sentence of a talker.
func nmeaOfTalker(label, talker string, call func(talker *C.char, out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus) (string, error) {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	name, err := alloc.cstring(talker, "talker")
	if err != nil {
		return "", err
	}
	return orbitText(label, func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return call(name, out, n, w, r)
	})
}

func WriteNMEAHDT(talker string, headingTrueDeg *float64) (string, error) {
	has, heading := statedDouble(headingTrueDeg)
	return nmeaOfTalker("HDT sentence", talker, func(name *C.char, out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_nmea_write_hdt(name, has, heading, out, n, w, r)
	})
}

func WriteNMEATHS(talker string, headingTrueDeg *float64, mode byte) (string, error) {
	has, heading := statedDouble(headingTrueDeg)
	return nmeaOfTalker("THS sentence", talker, func(name *C.char, out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_nmea_write_ths(name, has, heading, C.char(mode), out, n, w, r)
	})
}

func WriteNMEAROT(talker string, rateOfTurnDegMin *float64, status byte) (string, error) {
	has, rate := statedDouble(rateOfTurnDegMin)
	return nmeaOfTalker("ROT sentence", talker, func(name *C.char, out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_nmea_write_rot(name, has, rate, C.char(status), out, n, w, r)
	})
}

func WriteNMEAProprietary(address string, fields []string, withChecksum bool) (string, error) {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	name, err := alloc.cstring(address, "address")
	if err != nil {
		return "", err
	}
	texts, err := allocRows[*C.char](alloc, len(fields), "fields")
	if err != nil {
		return "", err
	}
	for i, field := range fields {
		if texts[i], err = alloc.cstring(field, "field"); err != nil {
			return "", err
		}
	}
	return orbitText("proprietary sentence", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_nmea_write_proprietary(name, firstRow(texts), C.size_t(len(texts)), C.bool(withChecksum), out, n, w, r)
	})
}

func NMEAAccumulatorOptionsDefault() (NMEAAccumulatorOptions, error) {
	var out C.SidereonNmeaAccumulatorOptions
	if err := statusCall(func() C.enum_SidereonStatus { return C.sidereon_nmea_accumulator_options_init(&out) }); err != nil {
		return NMEAAccumulatorOptions{}, err
	}
	limit, err := sizeTToInt(out.max_sentences_per_epoch, "sentences of an epoch")
	return NMEAAccumulatorOptions{HasDate: bool(out.has_date), Year: uint16(out.year), Month: uint8(out.month), Day: uint8(out.day), MaxSentencesPerEpoch: limit}, err
}

func NewNMEAAccumulatorWithOptions(options NMEAAccumulatorOptions) (*NMEAAccumulator, error) {
	limit, err := cSize(options.MaxSentencesPerEpoch, "max_sentences_per_epoch")
	if err != nil {
		return nil, err
	}
	input := C.SidereonNmeaAccumulatorOptions{
		has_date: C.bool(options.HasDate), year: C.uint16_t(options.Year), month: C.uint8_t(options.Month), day: C.uint8_t(options.Day),
		max_sentences_per_epoch: limit,
	}
	handle, err := ownedHandle("NMEA accumulator", func(pointer unsafe.Pointer) {
		C.sidereon_nmea_accumulator_free((*C.SidereonNmeaAccumulator)(pointer))
	}, func(out **C.SidereonNmeaAccumulator) C.enum_SidereonStatus {
		return C.sidereon_nmea_accumulator_new_with_options(&input, out)
	})
	if err != nil {
		return nil, err
	}
	return &NMEAAccumulator{handle: handle}, nil
}

func FormatNTRIPGGA(position NTRIPGGAPosition, utcSecondsOfDay float64) ([]byte, error) {
	input := C.SidereonNtripGgaPosition{
		lat_deg: C.double(position.LatitudeDeg), lon_deg: C.double(position.LongitudeDeg), height_m: C.double(position.HeightM),
		fix_quality: C.uint8_t(position.FixQuality), num_satellites: C.uint8_t(position.Satellites), hdop: C.double(position.HDOP),
	}
	return copyNativeBytes("position message", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_ntrip_format_gga(&input, C.double(utcSecondsOfDay), out, n, w, r)
	})
}

func (t *NTRIPSourcetable) read(call func(*C.SidereonNtripSourcetable) error) error {
	if t == nil || t.handle == nil {
		return ErrClosed
	}
	err := t.handle.read(func(pointer unsafe.Pointer) error { return call((*C.SidereonNtripSourcetable)(pointer)) })
	runtime.KeepAlive(t)
	return err
}

func (t *NTRIPSourcetable) Casters() (casters []NTRIPCasterInfo, err error) {
	err = t.read(func(table *C.SidereonNtripSourcetable) error {
		rows, err := orbitReadRows("NTRIP casters", func(out *C.SidereonNtripCasterInfo, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_ntrip_sourcetable_casters(table, out, n, w, r)
		})
		if err != nil {
			return err
		}
		casters = make([]NTRIPCasterInfo, len(rows))
		for i, row := range rows {
			index, err := sizeTToInt(row.record_index, "index of a record")
			if err != nil {
				return err
			}
			casters[i] = NTRIPCasterInfo{
				RecordIndex: index, Host: cCharsToString(row.host[:]), HasPort: bool(row.has_port), Port: uint16(row.port),
				Identifier: cCharsToString(row.identifier[:]), Operator: cCharsToString(row.operator_name[:]),
				HasNMEARequired: bool(row.has_nmea_required), NMEARequired: bool(row.nmea_required), Country: cCharsToString(row.country[:]),
				HasLatitudeDeg: bool(row.has_lat_deg), LatitudeDeg: float64(row.lat_deg), HasLongitudeDeg: bool(row.has_lon_deg), LongitudeDeg: float64(row.lon_deg),
				FallbackHost: cCharsToString(row.fallback_host[:]), HasFallbackPort: bool(row.has_fallback_port), FallbackPort: uint16(row.fallback_port),
				Misc: cCharsToString(row.misc[:]),
			}
		}
		return nil
	})
	return casters, err
}

func (t *NTRIPSourcetable) Networks() (networks []NTRIPNetworkInfo, err error) {
	err = t.read(func(table *C.SidereonNtripSourcetable) error {
		rows, err := orbitReadRows("NTRIP networks", func(out *C.SidereonNtripNetworkInfo, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_ntrip_sourcetable_networks(table, out, n, w, r)
		})
		if err != nil {
			return err
		}
		networks = make([]NTRIPNetworkInfo, len(rows))
		for i, row := range rows {
			index, err := sizeTToInt(row.record_index, "index of a record")
			if err != nil {
				return err
			}
			networks[i] = NTRIPNetworkInfo{
				RecordIndex: index, Identifier: cCharsToString(row.identifier[:]), Operator: cCharsToString(row.operator_name[:]),
				Authentication: uint32(row.authentication), HasFee: bool(row.has_fee), Fee: bool(row.fee),
				WebNetwork: cCharsToString(row.web_net[:]), WebStreams: cCharsToString(row.web_str[:]), WebRegistration: cCharsToString(row.web_reg[:]),
				Misc: cCharsToString(row.misc[:]),
			}
		}
		return nil
	})
	return networks, err
}

func (t *NTRIPSourcetable) Records() (records []NTRIPRecord, err error) {
	err = t.read(func(table *C.SidereonNtripSourcetable) error {
		kinds, err := orbitReadRows("NTRIP records", func(out *C.enum_SidereonNtripRecordKind, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_ntrip_sourcetable_record_kinds(table, out, n, w, r)
		})
		if err != nil {
			return err
		}
		records = make([]NTRIPRecord, len(kinds))
		for i, kind := range kinds {
			var count C.size_t
			if err := statusCall(func() C.enum_SidereonStatus {
				return C.sidereon_ntrip_sourcetable_record_field_count(table, C.size_t(i), &count)
			}); err != nil {
				return err
			}
			fields, err := sizeTToInt(count, "number of fields")
			if err != nil {
				return err
			}
			records[i] = NTRIPRecord{Kind: uint32(kind), Fields: make([]string, fields)}
			for j := range records[i].Fields {
				if records[i].Fields[j], err = orbitText("NTRIP field", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
					return C.sidereon_ntrip_sourcetable_record_field(table, C.size_t(i), C.size_t(j), out, n, w, r)
				}); err != nil {
					return err
				}
			}
		}
		return nil
	})
	return records, err
}
