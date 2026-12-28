//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
*/
import "C"

import (
	"fmt"
	"runtime"
	"unsafe"
)

// RINEXNavFile owns a navigation file of C.
type RINEXNavFile struct {
	_        noCopy
	resource *resource
	cleanup  runtime.Cleanup
}

func newRINEXNavFile(call func(**C.SidereonRinexNavFile) C.enum_SidereonStatus) (*RINEXNavFile, error) {
	var pointer *C.SidereonRinexNavFile
	if err := statusCall(func() C.enum_SidereonStatus { return call(&pointer) }); err != nil {
		return nil, err
	}
	if pointer == nil {
		return nil, missingNativeHandle("navigation file")
	}
	file := &RINEXNavFile{resource: &resource{ptr: unsafe.Pointer(pointer), release: func(p unsafe.Pointer) {
		C.sidereon_rinex_nav_file_free((*C.SidereonRinexNavFile)(p))
	}}}
	file.cleanup = runtime.AddCleanup(file, cleanupResource, file.resource)
	return file, nil
}

// ParseRINEXNavFile reads a whole navigation file.
func ParseRINEXNavFile(data []byte) (*RINEXNavFile, error) {
	pointer, count := bytePointer(data)
	return newRINEXNavFile(func(out **C.SidereonRinexNavFile) C.enum_SidereonStatus {
		return C.sidereon_rinex_nav_file_parse(pointer, count, out)
	})
}

// NewRINEXNavFile makes a navigation file without entries.
func NewRINEXNavFile(major, minor uint8) (*RINEXNavFile, error) {
	return newRINEXNavFile(func(out **C.SidereonRinexNavFile) C.enum_SidereonStatus {
		return C.sidereon_rinex_nav_file_new(C.uint8_t(major), C.uint8_t(minor), out)
	})
}

// Close releases the file.
func (f *RINEXNavFile) Close() error {
	if f == nil {
		return nil
	}
	return closeProtocolResource(f, f.resource, &f.cleanup)
}

// read runs a call over the file, which no other goroutine changes meanwhile.
func (f *RINEXNavFile) read(call func(*C.SidereonRinexNavFile) error) error {
	if f == nil || f.resource == nil {
		return ErrClosed
	}
	err := f.resource.with(func(p unsafe.Pointer) error {
		return withCThreadError(func() error { return call((*C.SidereonRinexNavFile)(p)) })
	})
	runtime.KeepAlive(f)
	return err
}

// change runs a call that changes the file, alone.
func (f *RINEXNavFile) change(call func(*C.SidereonRinexNavFile) C.enum_SidereonStatus) error {
	if f == nil || f.resource == nil {
		return ErrClosed
	}
	err := f.resource.withExclusive(func(p unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus { return call((*C.SidereonRinexNavFile)(p)) })
	})
	runtime.KeepAlive(f)
	return err
}

// textToC writes a text with its terminator into a field of C.
func textToC(field []C.char, value, label string) error {
	if err := rejectEmbeddedNUL(value, label); err != nil {
		return err
	}
	if len(value) >= len(field) {
		return invalidArgument(fmt.Sprintf("%s has more than %d bytes", label, len(field)-1))
	}
	for i := range field {
		field[i] = 0
	}
	for i := range len(value) {
		field[i] = C.char(value[i])
	}
	return nil
}

// Header copies the values of the header.
func (f *RINEXNavFile) Header() (header RINEXNavHeader, err error) {
	err = f.read(func(file *C.SidereonRinexNavFile) error {
		var v C.SidereonRinexNavHeader
		if err := statusErrorLocked(uint32(C.sidereon_rinex_nav_file_header(file, &v))); err != nil {
			return err
		}
		leap := v.leap_seconds
		header = RINEXNavHeader{
			VersionMajor: uint8(v.version_major), VersionMinor: uint8(v.version_minor), FileType: uint32(v.file_type), SatelliteSystem: uint32(v.satellite_system),
			HasLeapSeconds: bool(leap.present), LeapSeconds: RINEXNavLeapSeconds{
				Current: int64(leap.current), HasDeltaFuture: bool(leap.has_delta_future), DeltaFuture: int64(leap.delta_future),
				HasWeek: bool(leap.has_week), Week: int64(leap.week), HasDay: bool(leap.has_day), Day: int64(leap.day), TimeSystem: fixedCStringArray(leap.time_system[:]),
			},
			Ionosphere: ionoCorrectionsFromC(v.iono), CRLF: bool(v.crlf), FinalNewline: bool(v.final_newline),
		}
		return nil
	})
	return header, err
}

// SetHeader sets the values of the header.
func (f *RINEXNavFile) SetHeader(header RINEXNavHeader) error {
	leap := header.LeapSeconds
	v := C.SidereonRinexNavHeader{
		version_major: C.uint8_t(header.VersionMajor), version_minor: C.uint8_t(header.VersionMinor), file_type: C.uint32_t(header.FileType), satellite_system: C.uint32_t(header.SatelliteSystem),
		leap_seconds: C.SidereonRinexNavLeapSeconds{
			present: C.bool(header.HasLeapSeconds), current: C.int64_t(leap.Current), has_delta_future: C.bool(leap.HasDeltaFuture), delta_future: C.int64_t(leap.DeltaFuture),
			has_week: C.bool(leap.HasWeek), week: C.int64_t(leap.Week), has_day: C.bool(leap.HasDay), day: C.int64_t(leap.Day),
		},
		iono: ionoCorrectionsToC(header.Ionosphere), crlf: C.bool(header.CRLF), final_newline: C.bool(header.FinalNewline),
	}
	if err := textToC(v.leap_seconds.time_system[:], leap.TimeSystem, "leap second time system"); err != nil {
		return err
	}
	return f.change(func(file *C.SidereonRinexNavFile) C.enum_SidereonStatus {
		return C.sidereon_rinex_nav_file_set_header(file, &v)
	})
}

func navHeaderTextsLocked(file *C.SidereonRinexNavFile, kind uint32) ([]string, error) {
	var value C.size_t
	if err := statusErrorLocked(uint32(C.sidereon_rinex_nav_file_header_text_count(file, C.uint32_t(kind), &value))); err != nil {
		return nil, err
	}
	count, err := sizeTToInt(value, "navigation header text count")
	if err != nil {
		return nil, err
	}
	texts := make([]string, count)
	for i := range texts {
		text, err := copyNativeBytesLocked("navigation header text", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_rinex_nav_file_header_text(file, C.uint32_t(kind), C.size_t(i), out, n, w, r)
		})
		if err != nil {
			return nil, err
		}
		texts[i] = string(text)
	}
	return texts, nil
}

// HeaderTexts copies a list of texts of the header.
func (f *RINEXNavFile) HeaderTexts(kind uint32) (texts []string, err error) {
	err = f.read(func(file *C.SidereonRinexNavFile) error {
		texts, err = navHeaderTextsLocked(file, kind)
		return err
	})
	return texts, err
}

// SetHeaderTexts sets the comments or the other records. Nil takes them out.
func (f *RINEXNavFile) SetHeaderTexts(kind uint32, texts []string) error {
	return withListOfTexts(texts, func(rows **C.char, count C.size_t) error {
		return f.change(func(file *C.SidereonRinexNavFile) C.enum_SidereonStatus {
			return C.sidereon_rinex_nav_file_set_header_texts(file, C.uint32_t(kind), rows, count)
		})
	})
}

// withListOfTexts hands on a list of texts: a null pointer for nil, and an
// address with a count of 0 for a list without entries.
func withListOfTexts(texts []string, call func(**C.char, C.size_t) error) error {
	if texts == nil {
		return call(nil, 0)
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	rows, err := allocRows[*C.char](alloc, max(len(texts), 1), "texts")
	if err != nil {
		return err
	}
	for i, text := range texts {
		if rows[i], err = alloc.cstring(text, "header text"); err != nil {
			return err
		}
	}
	return call(&rows[0], C.size_t(len(texts)))
}

// Program copies the record of the program that wrote the file.
func (f *RINEXNavFile) Program() (program RINEXNavProgram, present bool, err error) {
	err = f.read(func(file *C.SidereonRinexNavFile) error {
		for kind, field := range []*string{&program.Program, &program.RunBy, &program.Date} {
			texts, err := navHeaderTextsLocked(file, uint32(kind))
			if err != nil {
				return err
			}
			if len(texts) > 0 {
				*field, present = texts[0], true
			}
		}
		return nil
	})
	return program, present, err
}

// SetProgram sets the record of the program. Nil takes it out.
func (f *RINEXNavFile) SetProgram(program *RINEXNavProgram) error {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	var texts [3]*C.char
	if program != nil {
		for i, value := range []string{program.Program, program.RunBy, program.Date} {
			var err error
			if texts[i], err = alloc.cstring(value, "program record"); err != nil {
				return err
			}
		}
	}
	return f.change(func(file *C.SidereonRinexNavFile) C.enum_SidereonStatus {
		return C.sidereon_rinex_nav_file_set_program(file, texts[0], texts[1], texts[2])
	})
}

// IonosphereRows copies the ionosphere records of the header.
func (f *RINEXNavFile) IonosphereRows() (rows []RINEXNavIonosphereRow, err error) {
	err = f.read(func(file *C.SidereonRinexNavFile) error {
		values, err := copyRowsLocked("navigation header ionosphere records", func(out *C.SidereonRinexNavIonoRow, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_rinex_nav_file_iono_rows(file, out, n, w, r)
		})
		if err != nil {
			return err
		}
		rows = make([]RINEXNavIonosphereRow, len(values))
		for i, value := range values {
			rows[i] = RINEXNavIonosphereRow{Label: fixedCStringArray(value.label[:]), TimeMark: uint32(value.time_mark), Satellite: fixedCStringArray(value.satellite[:])}
			for k := range rows[i].Values {
				rows[i].HasValue[k], rows[i].Values[k] = bool(value.has_value[k]), float64(value.values[k])
			}
		}
		return nil
	})
	return rows, err
}

// rowsOrEmpty returns the address of rows, null for a list that is nil and an
// address with a count of 0 for a list without entries.
func rowsOrEmpty[T any](alloc *cRtkAlloc, count int, absent bool, label string) ([]T, *T, error) {
	if absent {
		return nil, nil, nil
	}
	rows, err := allocRows[T](alloc, max(count, 1), label)
	if err != nil {
		return nil, nil, err
	}
	return rows, &rows[0], nil
}

// SetIonosphereRows sets the ionosphere records of the header. Nil takes them
// out.
func (f *RINEXNavFile) SetIonosphereRows(rows []RINEXNavIonosphereRow) error {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	values, first, err := rowsOrEmpty[C.SidereonRinexNavIonoRow](alloc, len(rows), rows == nil, "ionosphere records")
	if err != nil {
		return err
	}
	for i, row := range rows {
		value := &values[i]
		if err := textToC(value.label[:], row.Label, "ionosphere record label"); err != nil {
			return err
		}
		if err := textToC(value.satellite[:], row.Satellite, "ionosphere record satellite"); err != nil {
			return err
		}
		value.time_mark = C.uint32_t(row.TimeMark)
		for k := range row.Values {
			value.has_value[k], value.values[k] = C.bool(row.HasValue[k]), C.double(row.Values[k])
		}
	}
	return f.change(func(file *C.SidereonRinexNavFile) C.enum_SidereonStatus {
		return C.sidereon_rinex_nav_file_set_iono_rows(file, first, C.size_t(len(rows)))
	})
}

// TimeSystemCorrections copies the time system corrections of the header.
func (f *RINEXNavFile) TimeSystemCorrections() (rows []RINEXNavTimeSystemCorrection, err error) {
	err = f.read(func(file *C.SidereonRinexNavFile) error {
		values, err := copyRowsLocked("navigation header time system corrections", func(out *C.SidereonRinexNavTimeSystemCorrection, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_rinex_nav_file_time_system_corrections(file, out, n, w, r)
		})
		if err != nil {
			return err
		}
		rows = make([]RINEXNavTimeSystemCorrection, len(values))
		for i, v := range values {
			rows[i] = RINEXNavTimeSystemCorrection{
				Code: fixedCStringArray(v.code[:]), A0S: float64(v.a0_s), HasA1SPerS: bool(v.has_a1_s_s), A1SPerS: float64(v.a1_s_s),
				HasReferenceTimeS: bool(v.has_reference_time_s), ReferenceTimeS: float64(v.reference_time_s), HasReferenceWeek: bool(v.has_reference_week), ReferenceWeek: float64(v.reference_week),
				Source: fixedCStringArray(v.source[:]), UTCID: fixedCStringArray(v.utc_id[:]),
			}
		}
		return nil
	})
	return rows, err
}

// SetTimeSystemCorrections sets the time system corrections of the header. Nil
// takes them out.
func (f *RINEXNavFile) SetTimeSystemCorrections(rows []RINEXNavTimeSystemCorrection) error {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	values, first, err := rowsOrEmpty[C.SidereonRinexNavTimeSystemCorrection](alloc, len(rows), rows == nil, "time system corrections")
	if err != nil {
		return err
	}
	for i, row := range rows {
		value := &values[i]
		*value = C.SidereonRinexNavTimeSystemCorrection{
			a0_s: C.double(row.A0S), has_a1_s_s: C.bool(row.HasA1SPerS), a1_s_s: C.double(row.A1SPerS), has_reference_time_s: C.bool(row.HasReferenceTimeS), reference_time_s: C.double(row.ReferenceTimeS),
			has_reference_week: C.bool(row.HasReferenceWeek), reference_week: C.double(row.ReferenceWeek),
		}
		for _, text := range []struct {
			field        []C.char
			value, label string
		}{{value.code[:], row.Code, "time system correction code"}, {value.source[:], row.Source, "time system correction source"}, {value.utc_id[:], row.UTCID, "time system correction UTC identifier"}} {
			if err := textToC(text.field, text.value, text.label); err != nil {
				return err
			}
		}
	}
	return f.change(func(file *C.SidereonRinexNavFile) C.enum_SidereonStatus {
		return C.sidereon_rinex_nav_file_set_time_system_corrections(file, first, C.size_t(len(rows)))
	})
}

// EntryCount returns the number of entries of the file.
func (f *RINEXNavFile) EntryCount() (count int, err error) {
	err = f.read(func(file *C.SidereonRinexNavFile) error {
		count, err = navEntryCountLocked(file)
		return err
	})
	return count, err
}

func navEntryCountLocked(file *C.SidereonRinexNavFile) (int, error) {
	var value C.size_t
	if err := statusErrorLocked(uint32(C.sidereon_rinex_nav_file_entry_count(file, &value))); err != nil {
		return 0, err
	}
	return sizeTToInt(value, "navigation file entry count")
}

// Entry copies one entry of the file.
func (f *RINEXNavFile) Entry(index int) (entry RINEXNavEntry, err error) {
	at, err := checkedNativeSize(index)
	if err != nil {
		return RINEXNavEntry{}, err
	}
	err = f.read(func(file *C.SidereonRinexNavFile) error {
		entry, err = navEntryLocked(file, at)
		return err
	})
	return entry, err
}

// Entries copies every entry of the file.
func (f *RINEXNavFile) Entries() (entries []RINEXNavEntry, err error) {
	err = f.read(func(file *C.SidereonRinexNavFile) error {
		count, err := navEntryCountLocked(file)
		if err != nil {
			return err
		}
		entries = make([]RINEXNavEntry, count)
		for i := range entries {
			if entries[i], err = navEntryLocked(file, C.size_t(i)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return entries, nil
}

func navEntryLocked(file *C.SidereonRinexNavFile, index C.size_t) (RINEXNavEntry, error) {
	var v C.SidereonRinexNavEntry
	if err := statusErrorLocked(uint32(C.sidereon_rinex_nav_file_entry(file, index, &v))); err != nil {
		return RINEXNavEntry{}, err
	}
	entry := RINEXNavEntry{Kind: uint32(v.kind), Item: uint32(v.item), HasSystem: bool(v.has_system), System: uint32(v.system), ErrorKind: uint32(v.error_kind)}
	var err error
	if entry.Line, err = sizeTToInt(v.line, "navigation file line"); err != nil {
		return RINEXNavEntry{}, err
	}
	if entry.DepartureCount, err = sizeTToInt(v.departure_count, "navigation departure count"); err != nil {
		return RINEXNavEntry{}, err
	}
	var hasSatellite bool
	for _, text := range []struct {
		kind    uint32
		present *bool
		value   *string
	}{
		{C.SIDEREON_RINEX_NAV_ENTRY_TEXT_LINES, &entry.HasLines, &entry.Lines}, {C.SIDEREON_RINEX_NAV_ENTRY_TEXT_SATELLITE, &hasSatellite, &entry.Satellite},
		{C.SIDEREON_RINEX_NAV_ENTRY_TEXT_MESSAGE_TOKEN, &entry.HasMessageToken, &entry.MessageToken}, {C.SIDEREON_RINEX_NAV_ENTRY_TEXT_ERROR, &entry.HasError, &entry.Error},
	} {
		var present C.bool
		value, err := copyNativeBytesLocked("navigation entry text", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_rinex_nav_file_entry_text(file, index, C.uint32_t(text.kind), &present, out, n, w, r)
		})
		if err != nil {
			return RINEXNavEntry{}, err
		}
		*text.present, *text.value = bool(present), string(value)
	}
	var status C.enum_SidereonStatus
	switch entry.Item {
	case RINEXNavItemBroadcastRecordValue:
		var record C.SidereonBroadcastRecord
		status = C.sidereon_rinex_nav_file_broadcast_record(file, index, &record)
		entry.Broadcast = broadcastRecordFromC(record)
	case RINEXNavItemGlonassRecordValue:
		var record C.SidereonGlonassRecord
		status = C.sidereon_rinex_nav_file_glonass_record(file, index, &record)
		entry.Glonass = glonassRecordFromC(record)
	case RINEXNavItemSBASRecordValue:
		var record C.SidereonSbasRecord
		status = C.sidereon_rinex_nav_file_sbas_record(file, index, &record)
		entry.SBAS = sbasRecordFromC(record)
	case RINEXNavItemModernRecordValue:
		var record C.SidereonModernBroadcastRecord
		status = C.sidereon_rinex_nav_file_modern_record(file, index, &record)
		entry.Modern = modernRecordFromC(record)
	case RINEXNavItemSystemTimeOffsetValue:
		var v C.SidereonRinexNavSystemTimeOffset
		status = C.sidereon_rinex_nav_file_system_time_offset(file, index, &v)
		entry.SystemTimeOffset = RINEXNavSystemTimeOffset{
			Satellite: tokenFromC(v.satellite), System: uint32(v.system), MessageToken: fixedCStringArray(v.message_token[:]), ReferenceEpoch: navEpochFromC(v.reference_epoch),
			OffsetCode: fixedCStringArray(v.offset_code[:]), SBASID: fixedCStringArray(v.sbas_id[:]), UTCID: fixedCStringArray(v.utc_id[:]),
			TransmissionTimeSOW: float64(v.transmission_time_sow), A0S: float64(v.a0_s), HasA1SPerS: bool(v.has_a1_s_s), A1SPerS: float64(v.a1_s_s), HasA2SPerS2: bool(v.has_a2_s_s2), A2SPerS2: float64(v.a2_s_s2),
		}
	case RINEXNavItemEarthOrientationValue:
		var v C.SidereonRinexNavEarthOrientation
		status = C.sidereon_rinex_nav_file_earth_orientation(file, index, &v)
		frame := RINEXNavEarthOrientation{
			Satellite: tokenFromC(v.satellite), System: uint32(v.system), MessageToken: fixedCStringArray(v.message_token[:]), ReferenceEpoch: navEpochFromC(v.reference_epoch),
			XPArcsec: vector3FromC(v.xp_arcsec), YPArcsec: vector3FromC(v.yp_arcsec), DUT1S: vector3FromC(v.dut1_s), TransmissionTimeSOW: float64(v.transmission_time_sow),
		}
		for i := range frame.HasXP {
			frame.HasXP[i], frame.HasYP[i], frame.HasDUT1[i] = bool(v.has_xp[i]), bool(v.has_yp[i]), bool(v.has_dut1[i])
		}
		entry.EarthOrientation = frame
	case RINEXNavItemIonosphereFrameValue:
		var v C.SidereonRinexNavIonosphereFrame
		status = C.sidereon_rinex_nav_file_ionosphere_frame(file, index, &v)
		frame := RINEXNavIonosphereFrame{Satellite: tokenFromC(v.satellite), System: uint32(v.system), MessageToken: fixedCStringArray(v.message_token[:]), TransmissionEpoch: navEpochFromC(v.transmission_epoch), Model: uint32(v.model)}
		for i := range frame.Values {
			frame.HasValue[i], frame.Values[i] = bool(v.has_value[i]), float64(v.values[i])
		}
		frame.HasRegionCode, frame.RegionCode = bool(v.has_region_code), float64(v.region_code)
		entry.Ionosphere = frame
	case RINEXNavItemNavICNeQuickValue:
		var v C.SidereonRinexNavNavicNequick
		status = C.sidereon_rinex_nav_file_navic_nequick(file, index, &v)
		frame := RINEXNavNavICNeQuick{Satellite: tokenFromC(v.satellite), TransmissionEpoch: navEpochFromC(v.transmission_epoch), HasIssueOfData: bool(v.has_issue_of_data), IssueOfData: float64(v.issue_of_data)}
		for i, region := range v.regions {
			frame.Regions[i] = RINEXNavNeQuickRegion{
				Coefficients: vector3FromC(region.coefficients), HasDisturbanceFlag: bool(region.has_disturbance_flag), DisturbanceFlag: float64(region.disturbance_flag),
				LongitudeDeg: [2]float64{float64(region.longitude_deg[0]), float64(region.longitude_deg[1])}, ModipDeg: [2]float64{float64(region.modip_deg[0]), float64(region.modip_deg[1])},
			}
		}
		entry.NavICNeQuick = frame
	}
	if err := statusErrorLocked(uint32(status)); err != nil {
		return RINEXNavEntry{}, err
	}
	return entry, nil
}

// AppendBroadcastRecord appends a GPS, QZSS, Galileo, BeiDou or NavIC record.
func (f *RINEXNavFile) AppendBroadcastRecord(record NativeBroadcastRecord) error {
	value, err := broadcastRecordToC(record)
	if err != nil {
		return err
	}
	return f.change(func(file *C.SidereonRinexNavFile) C.enum_SidereonStatus {
		return C.sidereon_rinex_nav_file_push_broadcast_record(file, &value)
	})
}

// AppendGlonassRecord appends a GLONASS record.
func (f *RINEXNavFile) AppendGlonassRecord(record NativeGlonassRecord) error {
	value, err := glonassRecordToC(record)
	if err != nil {
		return err
	}
	return f.change(func(file *C.SidereonRinexNavFile) C.enum_SidereonStatus {
		return C.sidereon_rinex_nav_file_push_glonass_record(file, &value)
	})
}

// AppendSBASRecord appends an SBAS record.
func (f *RINEXNavFile) AppendSBASRecord(record NativeSbasRecord) error {
	value, err := sbasRecordToC(record)
	if err != nil {
		return err
	}
	return f.change(func(file *C.SidereonRinexNavFile) C.enum_SidereonStatus {
		return C.sidereon_rinex_nav_file_push_sbas_record(file, &value)
	})
}

// AppendModernRecord appends a BeiDou CNAV or NavIC L1 record.
func (f *RINEXNavFile) AppendModernRecord(record NativeModernBroadcastRecord) error {
	value, err := modernRecordToC(record)
	if err != nil {
		return err
	}
	return f.change(func(file *C.SidereonRinexNavFile) C.enum_SidereonStatus {
		return C.sidereon_rinex_nav_file_push_modern_record(file, &value)
	})
}

// AppendSystemTimeOffset appends a system time offset frame.
func (f *RINEXNavFile) AppendSystemTimeOffset(frame RINEXNavSystemTimeOffset) error {
	satellite, err := optionalTokenToC(frame.Satellite)
	if err != nil {
		return err
	}
	value := C.SidereonRinexNavSystemTimeOffset{
		satellite: satellite, system: C.uint32_t(frame.System), reference_epoch: navEpochToC(frame.ReferenceEpoch), transmission_time_sow: C.double(frame.TransmissionTimeSOW), a0_s: C.double(frame.A0S),
		has_a1_s_s: C.bool(frame.HasA1SPerS), a1_s_s: C.double(frame.A1SPerS), has_a2_s_s2: C.bool(frame.HasA2SPerS2), a2_s_s2: C.double(frame.A2SPerS2),
	}
	for _, text := range []struct {
		field        []C.char
		value, label string
	}{{value.message_token[:], frame.MessageToken, "message token"}, {value.offset_code[:], frame.OffsetCode, "time offset code"}, {value.sbas_id[:], frame.SBASID, "SBAS identifier"}, {value.utc_id[:], frame.UTCID, "UTC identifier"}} {
		if err := textToC(text.field, text.value, text.label); err != nil {
			return err
		}
	}
	return f.change(func(file *C.SidereonRinexNavFile) C.enum_SidereonStatus {
		return C.sidereon_rinex_nav_file_push_system_time_offset(file, &value)
	})
}

// AppendEarthOrientation appends an Earth orientation frame.
func (f *RINEXNavFile) AppendEarthOrientation(frame RINEXNavEarthOrientation) error {
	satellite, err := optionalTokenToC(frame.Satellite)
	if err != nil {
		return err
	}
	value := C.SidereonRinexNavEarthOrientation{
		satellite: satellite, system: C.uint32_t(frame.System), reference_epoch: navEpochToC(frame.ReferenceEpoch), xp_arcsec: vector3C(frame.XPArcsec), yp_arcsec: vector3C(frame.YPArcsec), dut1_s: vector3C(frame.DUT1S),
		transmission_time_sow: C.double(frame.TransmissionTimeSOW),
	}
	for i := range frame.HasXP {
		value.has_xp[i], value.has_yp[i], value.has_dut1[i] = C.bool(frame.HasXP[i]), C.bool(frame.HasYP[i]), C.bool(frame.HasDUT1[i])
	}
	if err := textToC(value.message_token[:], frame.MessageToken, "message token"); err != nil {
		return err
	}
	return f.change(func(file *C.SidereonRinexNavFile) C.enum_SidereonStatus {
		return C.sidereon_rinex_nav_file_push_earth_orientation(file, &value)
	})
}

// AppendIonosphereFrame appends an ionosphere frame.
func (f *RINEXNavFile) AppendIonosphereFrame(frame RINEXNavIonosphereFrame) error {
	satellite, err := optionalTokenToC(frame.Satellite)
	if err != nil {
		return err
	}
	value := C.SidereonRinexNavIonosphereFrame{satellite: satellite, system: C.uint32_t(frame.System), transmission_epoch: navEpochToC(frame.TransmissionEpoch), model: C.uint32_t(frame.Model)}
	for i := range frame.Values {
		value.has_value[i], value.values[i] = C.bool(frame.HasValue[i]), C.double(frame.Values[i])
	}
	value.has_region_code, value.region_code = C.bool(frame.HasRegionCode), C.double(frame.RegionCode)
	if err := textToC(value.message_token[:], frame.MessageToken, "message token"); err != nil {
		return err
	}
	return f.change(func(file *C.SidereonRinexNavFile) C.enum_SidereonStatus {
		return C.sidereon_rinex_nav_file_push_ionosphere_frame(file, &value)
	})
}

// AppendNavICNeQuick appends a NavIC NeQuick-N ionosphere frame.
func (f *RINEXNavFile) AppendNavICNeQuick(frame RINEXNavNavICNeQuick) error {
	satellite, err := optionalTokenToC(frame.Satellite)
	if err != nil {
		return err
	}
	value := C.SidereonRinexNavNavicNequick{satellite: satellite, transmission_epoch: navEpochToC(frame.TransmissionEpoch), has_issue_of_data: C.bool(frame.HasIssueOfData), issue_of_data: C.double(frame.IssueOfData)}
	for i, region := range frame.Regions {
		value.regions[i] = C.SidereonRinexNavNequickRegion{
			coefficients: vector3C(region.Coefficients), has_disturbance_flag: C.bool(region.HasDisturbanceFlag), disturbance_flag: C.double(region.DisturbanceFlag),
			longitude_deg: [2]C.double{C.double(region.LongitudeDeg[0]), C.double(region.LongitudeDeg[1])}, modip_deg: [2]C.double{C.double(region.ModipDeg[0]), C.double(region.ModipDeg[1])},
		}
	}
	return f.change(func(file *C.SidereonRinexNavFile) C.enum_SidereonStatus {
		return C.sidereon_rinex_nav_file_push_navic_nequick(file, &value)
	})
}

// IonosphereArea copies the issue of data and the area of an ionosphere frame.
func (f *RINEXNavFile) IonosphereArea(index int) (area RINEXNavIonosphereArea, err error) {
	at, err := checkedNativeSize(index)
	if err != nil {
		return area, err
	}
	err = f.read(func(file *C.SidereonRinexNavFile) error {
		var v C.SidereonRinexNavIonosphereArea
		if err := statusErrorLocked(uint32(C.sidereon_rinex_nav_file_ionosphere_area(file, at, &v))); err != nil {
			return err
		}
		area = RINEXNavIonosphereArea{HasIssueOfData: bool(v.has_issue_of_data), IssueOfData: float64(v.issue_of_data), HasArea: bool(v.has_area), Area: klobucharAreaFromC(v.area)}
		return nil
	})
	return area, err
}

// optionalTokenToC copies a satellite name; an empty one gives an empty token.
func optionalTokenToC(satellite string) (C.SidereonSatelliteToken, error) {
	if satellite == "" {
		return C.SidereonSatelliteToken{}, nil
	}
	return tokenToC(satellite)
}

// AppendCopy appends a copy of an entry of a file, which can be the file
// itself.
func (f *RINEXNavFile) AppendCopy(source *RINEXNavFile, index int) error {
	if f == nil || f.resource == nil || source == nil || source.resource == nil {
		return ErrClosed
	}
	at, err := checkedNativeSize(index)
	if err != nil {
		return err
	}
	err = withNativeHandles([]nativeHandleInput{{resource: f.resource, exclusive: true}, {resource: source.resource}}, func(files []unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_rinex_nav_file_push_copy((*C.SidereonRinexNavFile)(files[0]), (*C.SidereonRinexNavFile)(files[1]), at)
		})
	})
	runtime.KeepAlive(f)
	runtime.KeepAlive(source)
	return err
}

// RemoveEntry takes one entry out of the file.
func (f *RINEXNavFile) RemoveEntry(index int) error {
	at, err := checkedNativeSize(index)
	if err != nil {
		return err
	}
	return f.change(func(file *C.SidereonRinexNavFile) C.enum_SidereonStatus {
		return C.sidereon_rinex_nav_file_remove_entry(file, at)
	})
}

// Departures copies the departures from the format that the reader read
// through, those of the header first.
func (f *RINEXNavFile) Departures() (departures []NavDeparture, err error) {
	err = f.read(func(file *C.SidereonRinexNavFile) error {
		var header, count C.size_t
		if err := statusErrorLocked(uint32(C.sidereon_rinex_nav_file_departure_count(file, &header, &count))); err != nil {
			return err
		}
		departures, err = navDeparturesLocked(count, func(index C.size_t, out *C.SidereonNavDeparture) C.enum_SidereonStatus {
			return C.sidereon_rinex_nav_file_departure(file, index, out)
		}, func(index C.size_t, out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_rinex_nav_file_departure_message(file, index, out, n, w, r)
		})
		return err
	})
	return departures, err
}

// Encode writes the file as text.
func (f *RINEXNavFile) Encode() (text []byte, err error) {
	err = f.read(func(file *C.SidereonRinexNavFile) error {
		text, err = copyNativeBytesLocked("navigation file", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_rinex_nav_file_encode(file, out, n, w, r)
		})
		return err
	})
	return text, err
}
