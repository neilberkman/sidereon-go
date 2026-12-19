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

// SatelliteMetadata owns a native SidereonSatelliteMetadata handle.
type SatelliteMetadata struct {
	_      noCopy
	handle *surfaceHandle
}

// SatelliteIdentityList owns a native SidereonSatelliteIdentityList handle.
type SatelliteIdentityList struct {
	_      noCopy
	handle *surfaceHandle
}

// DatedCatalog owns a native SidereonDatedCatalog handle.
type DatedCatalog struct {
	_      noCopy
	handle *surfaceHandle
}

func newSatelliteMetadata(pointer *C.SidereonSatelliteMetadata) (*SatelliteMetadata, error) {
	if pointer == nil {
		return nil, errNilNativeHandle
	}
	handle, err := newSurfaceHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_satellite_metadata_free((*C.SidereonSatelliteMetadata)(value))
	})
	if err != nil {
		return nil, err
	}
	return &SatelliteMetadata{handle: handle}, nil
}

func newSatelliteIdentityList(pointer *C.SidereonSatelliteIdentityList) (*SatelliteIdentityList, error) {
	if pointer == nil {
		return nil, errNilNativeHandle
	}
	handle, err := newSurfaceHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_satellite_identity_list_free((*C.SidereonSatelliteIdentityList)(value))
	})
	if err != nil {
		return nil, err
	}
	return &SatelliteIdentityList{handle: handle}, nil
}

func newDatedCatalog(pointer *C.SidereonDatedCatalog) (*DatedCatalog, error) {
	if pointer == nil {
		return nil, errNilNativeHandle
	}
	handle, err := newSurfaceHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_dated_catalog_free((*C.SidereonDatedCatalog)(value))
	})
	if err != nil {
		return nil, err
	}
	return &DatedCatalog{handle: handle}, nil
}

func svnToC(v Svn) C.SidereonSvn {
	return C.SidereonSvn{system: C.uint32_t(v.System), number: C.uint16_t(v.Number)}
}

func svnFromC(v C.SidereonSvn) Svn {
	return Svn{System: uint32(v.system), Number: uint16(v.number)}
}

func metadataEpochToC(v MetadataEpoch) C.SidereonMetadataEpoch {
	return C.SidereonMetadataEpoch{
		year:          C.uint16_t(v.Year),
		day_of_year:   C.uint16_t(v.DayOfYear),
		second_of_day: C.uint32_t(v.SecondOfDay),
	}
}

func metadataEpochFromC(v C.SidereonMetadataEpoch) MetadataEpoch {
	return MetadataEpoch{
		Year:        uint16(v.year),
		DayOfYear:   uint16(v.day_of_year),
		SecondOfDay: uint32(v.second_of_day),
	}
}

func metadataValidityToC(v MetadataValidity) C.SidereonMetadataValidity {
	return C.SidereonMetadataValidity{
		has_start: C.bool(v.HasStart),
		start:     metadataEpochToC(v.Start),
		has_end:   C.bool(v.HasEnd),
		end:       metadataEpochToC(v.End),
	}
}

func metadataValidityFromC(v C.SidereonMetadataValidity) MetadataValidity {
	return MetadataValidity{
		HasStart: bool(v.has_start),
		Start:    metadataEpochFromC(v.start),
		HasEnd:   bool(v.has_end),
		End:      metadataEpochFromC(v.end),
	}
}

func satelliteTokenFromC(tok C.SidereonSatelliteToken) string {
	return cCharTokenToString(tok.bytes[:])
}

func cCharTokenToString(raw []C.char) string {
	buf := make([]byte, 0, len(raw))
	for _, b := range raw {
		if b == 0 {
			break
		}
		buf = append(buf, byte(b))
	}
	return string(buf)
}

// --- SVN ---

func SvnNew(system uint32, number uint16) (Svn, error) {
	var out C.SidereonSvn
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_svn_new(C.uint32_t(system), C.uint16_t(number), &out))
	})
	return svnFromC(out), err
}

func SvnParse(text []byte) (Svn, error) {
	var out C.SidereonSvn
	err := withInputError(text, func(ptr *C.uint8_t, length C.size_t) error {
		return statusErrorLocked(uint32(C.sidereon_svn_parse(ptr, length, &out)))
	})
	return svnFromC(out), err
}

func SvnFormat(svn Svn) (string, error) {
	cSvn := svnToC(svn)
	data, err := copyNativeBytes("SVN text", func(out *C.uint8_t, capacity C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_svn_format(cSvn, out, capacity, written, required)
	})
	return string(data), err
}

// --- MetadataEpoch & MetadataValidity ---

func MetadataEpochNew(year, dayOfYear uint16, secondOfDay uint32) (MetadataEpoch, error) {
	var out C.SidereonMetadataEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_metadata_epoch_new(C.uint16_t(year), C.uint16_t(dayOfYear), C.uint32_t(secondOfDay), &out))
	})
	return metadataEpochFromC(out), err
}

func MetadataEpochFromCalendar(year uint16, month, day uint8, secondOfDay uint32) (MetadataEpoch, error) {
	var out C.SidereonMetadataEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_metadata_epoch_from_calendar(C.uint16_t(year), C.uint8_t(month), C.uint8_t(day), C.uint32_t(secondOfDay), &out))
	})
	return metadataEpochFromC(out), err
}

func MetadataEpochFromUTCUnixUS(unixUS int64) (MetadataEpoch, error) {
	var out C.SidereonMetadataEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_metadata_epoch_from_utc_unix_us(C.int64_t(unixUS), &out))
	})
	return metadataEpochFromC(out), err
}

func MetadataEpochToUTCUnixUS(epoch MetadataEpoch) (int64, error) {
	var out C.int64_t
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_metadata_epoch_to_utc_unix_us(metadataEpochToC(epoch), &out))
	})
	return int64(out), err
}

func MetadataEpochCalendarDate(epoch MetadataEpoch) (uint16, uint8, uint8, error) {
	var y C.uint16_t
	var m, d C.uint8_t
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_metadata_epoch_calendar_date(metadataEpochToC(epoch), &y, &m, &d))
	})
	return uint16(y), uint8(m), uint8(d), err
}

func MetadataEpochParse(text []byte) (MetadataEpoch, error) {
	var out C.SidereonMetadataEpoch
	err := withInputError(text, func(ptr *C.uint8_t, length C.size_t) error {
		return statusErrorLocked(uint32(C.sidereon_metadata_epoch_parse(ptr, length, &out)))
	})
	return metadataEpochFromC(out), err
}

func MetadataEpochFormat(epoch MetadataEpoch) (string, error) {
	cEpoch := metadataEpochToC(epoch)
	data, err := copyNativeBytes("metadata epoch text", func(out *C.uint8_t, capacity C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_metadata_epoch_format(cEpoch, out, capacity, written, required)
	})
	return string(data), err
}

func MetadataValidityContains(validity MetadataValidity, epoch MetadataEpoch) (bool, error) {
	var out C.bool
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_metadata_validity_contains(metadataValidityToC(validity), metadataEpochToC(epoch), &out))
	})
	return bool(out), err
}

// --- SatelliteMetadata ---

func ParseSatelliteMetadata(data []byte) (*SatelliteMetadata, error) {
	var out *C.SidereonSatelliteMetadata
	err := withInputError(data, func(ptr *C.uint8_t, length C.size_t) error {
		status := C.sidereon_satellite_metadata_parse(ptr, length, &out)
		opErr := statusErrorLocked(uint32(status))
		if opErr != nil && out != nil {
			C.sidereon_satellite_metadata_free(out)
			out = nil
		}
		return opErr
	})
	if err != nil {
		return nil, err
	}
	return newSatelliteMetadata(out)
}

func (m *SatelliteMetadata) Close() error {
	if m == nil || m.handle == nil {
		return nil
	}
	return m.handle.close()
}

func (m *SatelliteMetadata) Header() (SinexHeader, error) {
	if m == nil || m.handle == nil {
		return SinexHeader{}, ErrClosed
	}
	var out SinexHeader
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		md := (*C.SidereonSatelliteMetadata)(pointer)
		var opErr error
		withCThread(func() {
			var meta C.SidereonSinexHeaderMeta
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_metadata_header_meta(md, &meta))); opErr != nil {
				return
			}
			readField := func(field C.uint32_t, label string) (string, error) {
				b, e := copyNativeBytesLocked(label, func(buf *C.uint8_t, cap C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
					return C.sidereon_satellite_metadata_header_text(md, field, buf, cap, w, r)
				})
				return string(b), e
			}
			version, e := readField(0, "SINEX header version")
			if e != nil {
				opErr = e
				return
			}
			fileAgency, e := readField(1, "SINEX header file agency")
			if e != nil {
				opErr = e
				return
			}
			dataAgency, e := readField(2, "SINEX header data agency")
			if e != nil {
				opErr = e
				return
			}
			line, e := readField(3, "SINEX header line")
			if e != nil {
				opErr = e
				return
			}
			out = SinexHeader{
				Version:      version,
				FileAgency:   fileAgency,
				DataAgency:   dataAgency,
				Line:         line,
				HasCreated:   bool(meta.has_created),
				Created:      metadataEpochFromC(meta.created),
				HasDataStart: bool(meta.has_data_start),
				DataStart:    metadataEpochFromC(meta.data_start),
				HasDataEnd:   bool(meta.has_data_end),
				DataEnd:      metadataEpochFromC(meta.data_end),
			}
		})
		return opErr
	})
	runtime.KeepAlive(m)
	return out, err
}

func (m *SatelliteMetadata) IdentifierCount() (int, error) {
	if m == nil || m.handle == nil {
		return 0, ErrClosed
	}
	var count C.size_t
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_metadata_identifier_count((*C.SidereonSatelliteMetadata)(pointer), &count))
		})
	})
	runtime.KeepAlive(m)
	if err != nil {
		return 0, err
	}
	return sizeTToInt(count, "satellite metadata identifier count")
}

func (m *SatelliteMetadata) IdentifierAt(index int) (SatelliteIdentifier, error) {
	if m == nil || m.handle == nil {
		return SatelliteIdentifier{}, ErrClosed
	}
	idx, err := checkedNativeSize(index)
	if err != nil {
		return SatelliteIdentifier{}, err
	}
	var out SatelliteIdentifier
	err = m.handle.read(func(pointer unsafe.Pointer) error {
		md := (*C.SidereonSatelliteMetadata)(pointer)
		var opErr error
		withCThread(func() {
			var meta C.SidereonSatelliteIdentifierMeta
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_metadata_identifier_at(md, idx, &meta))); opErr != nil {
				return
			}
			lineNo, e := sizeTToInt(meta.line, "identifier line")
			if e != nil {
				opErr = e
				return
			}
			readField := func(field C.uint32_t, label string) (string, error) {
				b, fe := copyNativeBytesLocked(label, func(buf *C.uint8_t, cap C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
					return C.sidereon_satellite_metadata_identifier_text(md, idx, field, buf, cap, w, r)
				})
				return string(b), fe
			}
			cospar, e := readField(0, "identifier COSPAR ID")
			if e != nil {
				opErr = e
				return
			}
			block, e := readField(1, "identifier block")
			if e != nil {
				opErr = e
				return
			}
			comment, e := readField(2, "identifier comment")
			if e != nil {
				opErr = e
				return
			}
			out = SatelliteIdentifier{
				SVN:         svnFromC(meta.svn),
				HasCOSPARID: bool(meta.has_cospar_id),
				COSPARID:    cospar,
				HasNORADID:  bool(meta.has_norad_id),
				NORADID:     uint32(meta.norad_id),
				HasBlock:    bool(meta.has_block),
				Block:       block,
				Comment:     comment,
				Line:        lineNo,
			}
		})
		return opErr
	})
	runtime.KeepAlive(m)
	return out, err
}

func (m *SatelliteMetadata) IdentifierIndex(svn Svn) (int, bool, error) {
	if m == nil || m.handle == nil {
		return 0, false, ErrClosed
	}
	var present C.bool
	var idx C.size_t
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_metadata_identifier_index((*C.SidereonSatelliteMetadata)(pointer), svnToC(svn), &present, &idx))
		})
	})
	runtime.KeepAlive(m)
	if err != nil || !bool(present) {
		return 0, false, err
	}
	i, err := sizeTToInt(idx, "satellite metadata identifier index")
	return i, true, err
}

func (m *SatelliteMetadata) PRNAssignments() ([]PrnAssignment, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	var result []PrnAssignment
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		md := (*C.SidereonSatelliteMetadata)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_metadata_prn_assignments(md, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("PRN assignments", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonPrnAssignmentMeta{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonPrnAssignmentMeta, count)
			var ptr *C.SidereonPrnAssignmentMeta
			if count != 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_metadata_prn_assignments(md, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("PRN assignments", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]PrnAssignment, n)
			for i := 0; i < n; i++ {
				lineNo, le := sizeTToInt(rows[i].line, "PRN assignment line")
				if le != nil {
					opErr = le
					return
				}
				commentBytes, ce := copyNativeBytesLocked("PRN assignment comment", func(buf *C.uint8_t, cap C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
					return C.sidereon_satellite_metadata_prn_assignment_comment(md, C.size_t(i), buf, cap, w, r)
				})
				if ce != nil {
					opErr = ce
					return
				}
				result[i] = PrnAssignment{
					SVN:      svnFromC(rows[i].svn),
					Validity: metadataValidityFromC(rows[i].validity),
					PRN:      satelliteTokenFromC(rows[i].prn),
					Comment:  string(commentBytes),
					Line:     lineNo,
				}
			}
		})
		return opErr
	})
	runtime.KeepAlive(m)
	return result, err
}

func (m *SatelliteMetadata) OrbitalSlots() ([]OrbitalSlot, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	var result []OrbitalSlot
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		md := (*C.SidereonSatelliteMetadata)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_metadata_orbital_slots(md, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("orbital slots", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonOrbitalSlotMeta{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonOrbitalSlotMeta, count)
			var ptr *C.SidereonOrbitalSlotMeta
			if count != 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_metadata_orbital_slots(md, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("orbital slots", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]OrbitalSlot, n)
			for i := 0; i < n; i++ {
				lineNo, le := sizeTToInt(rows[i].line, "orbital slot line")
				if le != nil {
					opErr = le
					return
				}
				slotBytes, se := copyNativeBytesLocked("orbital slot text", func(buf *C.uint8_t, cap C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
					return C.sidereon_satellite_metadata_orbital_slot_text(md, C.size_t(i), 0, buf, cap, w, r)
				})
				if se != nil {
					opErr = se
					return
				}
				commentBytes, ce := copyNativeBytesLocked("orbital slot comment", func(buf *C.uint8_t, cap C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
					return C.sidereon_satellite_metadata_orbital_slot_text(md, C.size_t(i), 1, buf, cap, w, r)
				})
				if ce != nil {
					opErr = ce
					return
				}
				result[i] = OrbitalSlot{
					SVN:      svnFromC(rows[i].svn),
					Validity: metadataValidityFromC(rows[i].validity),
					Plane:    byte(rows[i].plane),
					Slot:     string(slotBytes),
					Comment:  string(commentBytes),
					Line:     lineNo,
				}
			}
		})
		return opErr
	})
	runtime.KeepAlive(m)
	return result, err
}

func (m *SatelliteMetadata) OrbitalSlotAt(svn Svn, epoch MetadataEpoch) (int, bool, error) {
	if m == nil || m.handle == nil {
		return 0, false, ErrClosed
	}
	var present C.bool
	var idx C.size_t
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_metadata_orbital_slot_at((*C.SidereonSatelliteMetadata)(pointer), svnToC(svn), metadataEpochToC(epoch), &present, &idx))
		})
	})
	runtime.KeepAlive(m)
	if err != nil || !bool(present) {
		return 0, false, err
	}
	i, err := sizeTToInt(idx, "orbital slot index")
	return i, true, err
}

func (m *SatelliteMetadata) FrequencyChannels() ([]SatMetadataFrequencyChannel, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	var result []SatMetadataFrequencyChannel
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		md := (*C.SidereonSatelliteMetadata)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_metadata_frequency_channels(md, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("frequency channels", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonSatMetadataFrequencyChannelMeta{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonSatMetadataFrequencyChannelMeta, count)
			var ptr *C.SidereonSatMetadataFrequencyChannelMeta
			if count != 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_metadata_frequency_channels(md, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("frequency channels", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]SatMetadataFrequencyChannel, n)
			for i := 0; i < n; i++ {
				lineNo, le := sizeTToInt(rows[i].line, "frequency channel line")
				if le != nil {
					opErr = le
					return
				}
				result[i] = SatMetadataFrequencyChannel{
					SVN:      svnFromC(rows[i].svn),
					Validity: metadataValidityFromC(rows[i].validity),
					Channel:  int8(rows[i].channel),
					Line:     lineNo,
				}
			}
		})
		return opErr
	})
	runtime.KeepAlive(m)
	return result, err
}

func (m *SatelliteMetadata) FrequencyChannelAt(svn Svn, epoch MetadataEpoch) (int8, bool, error) {
	if m == nil || m.handle == nil {
		return 0, false, ErrClosed
	}
	var present C.bool
	var channel C.int8_t
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_metadata_frequency_channel_at((*C.SidereonSatelliteMetadata)(pointer), svnToC(svn), metadataEpochToC(epoch), &present, &channel))
		})
	})
	runtime.KeepAlive(m)
	return int8(channel), bool(present), err
}

func (m *SatelliteMetadata) Masses() ([]SatelliteMass, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	var result []SatelliteMass
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		md := (*C.SidereonSatelliteMetadata)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_metadata_masses(md, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("satellite masses", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonSatelliteMassMeta{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonSatelliteMassMeta, count)
			var ptr *C.SidereonSatelliteMassMeta
			if count != 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_metadata_masses(md, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("satellite masses", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]SatelliteMass, n)
			for i := 0; i < n; i++ {
				lineNo, le := sizeTToInt(rows[i].line, "mass line")
				if le != nil {
					opErr = le
					return
				}
				result[i] = SatelliteMass{
					SVN:      svnFromC(rows[i].svn),
					Validity: metadataValidityFromC(rows[i].validity),
					MassKg:   float64(rows[i].mass_kg),
					Line:     lineNo,
				}
			}
		})
		return opErr
	})
	runtime.KeepAlive(m)
	return result, err
}

func (m *SatelliteMetadata) MassKgAt(svn Svn, epoch MetadataEpoch) (float64, bool, error) {
	if m == nil || m.handle == nil {
		return 0, false, ErrClosed
	}
	var present C.bool
	var mass C.double
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_metadata_mass_kg_at((*C.SidereonSatelliteMetadata)(pointer), svnToC(svn), metadataEpochToC(epoch), &present, &mass))
		})
	})
	runtime.KeepAlive(m)
	return float64(mass), bool(present), err
}

func (m *SatelliteMetadata) CentersOfMass() ([]CenterOfMass, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	var result []CenterOfMass
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		md := (*C.SidereonSatelliteMetadata)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_metadata_centers_of_mass(md, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("centers of mass", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonCenterOfMassMeta{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonCenterOfMassMeta, count)
			var ptr *C.SidereonCenterOfMassMeta
			if count != 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_metadata_centers_of_mass(md, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("centers of mass", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]CenterOfMass, n)
			for i := 0; i < n; i++ {
				lineNo, le := sizeTToInt(rows[i].line, "center of mass line")
				if le != nil {
					opErr = le
					return
				}
				result[i] = CenterOfMass{
					SVN:       svnFromC(rows[i].svn),
					Validity:  metadataValidityFromC(rows[i].validity),
					PositionM: [3]float64{float64(rows[i].position_m[0]), float64(rows[i].position_m[1]), float64(rows[i].position_m[2])},
					Line:      lineNo,
				}
			}
		})
		return opErr
	})
	runtime.KeepAlive(m)
	return result, err
}

func (m *SatelliteMetadata) CenterOfMassAt(svn Svn, epoch MetadataEpoch) ([3]float64, bool, error) {
	if m == nil || m.handle == nil {
		return [3]float64{}, false, ErrClosed
	}
	var present C.bool
	var pos [3]C.double
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_metadata_center_of_mass_at((*C.SidereonSatelliteMetadata)(pointer), svnToC(svn), metadataEpochToC(epoch), &present, &pos[0]))
		})
	})
	runtime.KeepAlive(m)
	return [3]float64{float64(pos[0]), float64(pos[1]), float64(pos[2])}, bool(present), err
}

func (m *SatelliteMetadata) Eccentricities() ([]SatMetadataEccentricity, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	var result []SatMetadataEccentricity
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		md := (*C.SidereonSatelliteMetadata)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_metadata_eccentricities(md, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("eccentricities", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonSatMetadataEccentricityMeta{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonSatMetadataEccentricityMeta, count)
			var ptr *C.SidereonSatMetadataEccentricityMeta
			if count != 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_metadata_eccentricities(md, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("eccentricities", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]SatMetadataEccentricity, n)
			for i := 0; i < n; i++ {
				lineNo, le := sizeTToInt(rows[i].line, "eccentricity line")
				if le != nil {
					opErr = le
					return
				}
				equipBytes, ee := copyNativeBytesLocked("eccentricity equipment", func(buf *C.uint8_t, cap C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
					return C.sidereon_satellite_metadata_eccentricity_text(md, C.size_t(i), 0, buf, cap, w, r)
				})
				if ee != nil {
					opErr = ee
					return
				}
				commentBytes, ce := copyNativeBytesLocked("eccentricity comment", func(buf *C.uint8_t, cap C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
					return C.sidereon_satellite_metadata_eccentricity_text(md, C.size_t(i), 1, buf, cap, w, r)
				})
				if ce != nil {
					opErr = ce
					return
				}
				result[i] = SatMetadataEccentricity{
					SVN:       svnFromC(rows[i].svn),
					Technique: uint32(rows[i].technique),
					PositionM: [3]float64{float64(rows[i].position_m[0]), float64(rows[i].position_m[1]), float64(rows[i].position_m[2])},
					Equipment: string(equipBytes),
					Comment:   string(commentBytes),
					Line:      lineNo,
				}
			}
		})
		return opErr
	})
	runtime.KeepAlive(m)
	return result, err
}

func (m *SatelliteMetadata) EccentricitiesOf(svn Svn) ([]int, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	var result []int
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		md := (*C.SidereonSatelliteMetadata)(pointer)
		cSvn := svnToC(svn)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_metadata_eccentricities_of(md, cSvn, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("eccentricity indices", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.size_t(0))); e != nil {
				opErr = e
				return
			}
			rows := make([]C.size_t, count)
			var ptr *C.size_t
			if count != 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_metadata_eccentricities_of(md, cSvn, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("eccentricity indices", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]int, n)
			for i := 0; i < n; i++ {
				v, ie := sizeTToInt(rows[i], "eccentricity index")
				if ie != nil {
					opErr = ie
					return
				}
				result[i] = v
			}
		})
		return opErr
	})
	runtime.KeepAlive(m)
	return result, err
}

func (m *SatelliteMetadata) TransmitPowers() ([]TransmitPower, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	var result []TransmitPower
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		md := (*C.SidereonSatelliteMetadata)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_metadata_transmit_powers(md, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("transmit powers", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonTransmitPowerMeta{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonTransmitPowerMeta, count)
			var ptr *C.SidereonTransmitPowerMeta
			if count != 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_metadata_transmit_powers(md, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("transmit powers", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]TransmitPower, n)
			for i := 0; i < n; i++ {
				lineNo, le := sizeTToInt(rows[i].line, "transmit power line")
				if le != nil {
					opErr = le
					return
				}
				result[i] = TransmitPower{
					SVN:      svnFromC(rows[i].svn),
					Validity: metadataValidityFromC(rows[i].validity),
					PowerW:   uint16(rows[i].power_w),
					Line:     lineNo,
				}
			}
		})
		return opErr
	})
	runtime.KeepAlive(m)
	return result, err
}

func (m *SatelliteMetadata) TxPowerWAt(svn Svn, epoch MetadataEpoch) (uint16, bool, error) {
	if m == nil || m.handle == nil {
		return 0, false, ErrClosed
	}
	var present C.bool
	var power C.uint16_t
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_metadata_tx_power_w_at((*C.SidereonSatelliteMetadata)(pointer), svnToC(svn), metadataEpochToC(epoch), &present, &power))
		})
	})
	runtime.KeepAlive(m)
	return uint16(power), bool(present), err
}

func (m *SatelliteMetadata) OtherBlockCount() (int, error) {
	if m == nil || m.handle == nil {
		return 0, ErrClosed
	}
	var count C.size_t
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_metadata_other_block_count((*C.SidereonSatelliteMetadata)(pointer), &count))
		})
	})
	runtime.KeepAlive(m)
	if err != nil {
		return 0, err
	}
	return sizeTToInt(count, "other block count")
}

func (m *SatelliteMetadata) OtherBlock(index int) (SatMetadataOtherBlock, error) {
	if m == nil || m.handle == nil {
		return SatMetadataOtherBlock{}, ErrClosed
	}
	idx, err := checkedNativeSize(index)
	if err != nil {
		return SatMetadataOtherBlock{}, err
	}
	var out SatMetadataOtherBlock
	err = m.handle.read(func(pointer unsafe.Pointer) error {
		md := (*C.SidereonSatelliteMetadata)(pointer)
		var opErr error
		withCThread(func() {
			var lineC, lineCountC C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_metadata_other_block_info(md, idx, &lineC, &lineCountC))); opErr != nil {
				return
			}
			lineNo, e := sizeTToInt(lineC, "other block line")
			if e != nil {
				opErr = e
				return
			}
			lineCount, e := sizeTToInt(lineCountC, "other block line count")
			if e != nil {
				opErr = e
				return
			}
			nameBytes, e := copyNativeBytesLocked("other block name", func(buf *C.uint8_t, cap C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_satellite_metadata_other_block_text(md, idx, 0, buf, cap, w, r)
			})
			if e != nil {
				opErr = e
				return
			}
			titleBytes, e := copyNativeBytesLocked("other block title", func(buf *C.uint8_t, cap C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_satellite_metadata_other_block_text(md, idx, 1, buf, cap, w, r)
			})
			if e != nil {
				opErr = e
				return
			}
			lines := make([]string, lineCount)
			for i := 0; i < lineCount; i++ {
				lb, le := copyNativeBytesLocked("other block line", func(buf *C.uint8_t, cap C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
					return C.sidereon_satellite_metadata_other_block_line(md, idx, C.size_t(i), buf, cap, w, r)
				})
				if le != nil {
					opErr = le
					return
				}
				lines[i] = string(lb)
			}
			out = SatMetadataOtherBlock{
				Name:  string(nameBytes),
				Title: string(titleBytes),
				Line:  lineNo,
				Lines: lines,
			}
		})
		return opErr
	})
	runtime.KeepAlive(m)
	return out, err
}

func (m *SatelliteMetadata) PRNAt(svn Svn, epoch MetadataEpoch) (string, bool, error) {
	if m == nil || m.handle == nil {
		return "", false, ErrClosed
	}
	var present C.bool
	var prn C.SidereonSatelliteToken
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_metadata_prn_at((*C.SidereonSatelliteMetadata)(pointer), svnToC(svn), metadataEpochToC(epoch), &present, &prn))
		})
	})
	runtime.KeepAlive(m)
	if err != nil || !bool(present) {
		return "", false, err
	}
	return satelliteTokenFromC(prn), true, nil
}

func (m *SatelliteMetadata) SVNAt(prn string, epoch MetadataEpoch) (Svn, bool, error) {
	if m == nil || m.handle == nil {
		return Svn{}, false, ErrClosed
	}
	var present C.bool
	var svn C.SidereonSvn
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		return withToken(prn, "PRN satellite token", func(prnC *C.char) uint32 {
			return uint32(C.sidereon_satellite_metadata_svn_at((*C.SidereonSatelliteMetadata)(pointer), prnC, metadataEpochToC(epoch), &present, &svn))
		})
	})
	runtime.KeepAlive(m)
	return svnFromC(svn), bool(present), err
}

func (m *SatelliteMetadata) PRNHistory(prn string) ([]PrnAssignment, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	var result []PrnAssignment
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		md := (*C.SidereonSatelliteMetadata)(pointer)
		return withTokenError(prn, "PRN satellite token", func(prnC *C.char) error {
			var written, required C.size_t
			if e := statusErrorLocked(uint32(C.sidereon_satellite_metadata_prn_history(md, prnC, nil, 0, &written, &required))); e != nil {
				return e
			}
			count, e := validateNativeQuery("PRN history", uint64(written), uint64(required))
			if e != nil {
				return e
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonPrnAssignmentMeta{})); e != nil {
				return e
			}
			rows := make([]C.SidereonPrnAssignmentMeta, count)
			var ptr *C.SidereonPrnAssignmentMeta
			if count != 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if e := statusErrorLocked(uint32(C.sidereon_satellite_metadata_prn_history(md, prnC, ptr, C.size_t(count), &written, &required))); e != nil {
				return e
			}
			n, e := validateTwoPassCounts("PRN history", count, count, uint64(written), uint64(required))
			if e != nil {
				return e
			}
			var lineToIndex map[C.size_t]C.size_t
			if n > 0 {
				var allWritten, allRequired C.size_t
				if e := statusErrorLocked(uint32(C.sidereon_satellite_metadata_prn_assignments(md, nil, 0, &allWritten, &allRequired))); e != nil {
					return e
				}
				allCount, e := validateNativeQuery("PRN assignments", uint64(allWritten), uint64(allRequired))
				if e != nil {
					return e
				}
				if _, e = checkedNativeAllocationSize(allCount, unsafe.Sizeof(C.SidereonPrnAssignmentMeta{})); e != nil {
					return e
				}
				allRows := make([]C.SidereonPrnAssignmentMeta, allCount)
				var allPtr *C.SidereonPrnAssignmentMeta
				if allCount != 0 {
					allPtr = &allRows[0]
				}
				allWritten, allRequired = 0, 0
				if e := statusErrorLocked(uint32(C.sidereon_satellite_metadata_prn_assignments(md, allPtr, C.size_t(allCount), &allWritten, &allRequired))); e != nil {
					return e
				}
				allN, e := validateTwoPassCounts("PRN assignments", allCount, allCount, uint64(allWritten), uint64(allRequired))
				if e != nil {
					return e
				}
				lineToIndex = make(map[C.size_t]C.size_t, allN)
				for j := 0; j < allN; j++ {
					lineToIndex[allRows[j].line] = C.size_t(j)
				}
			}
			result = make([]PrnAssignment, n)
			for i := 0; i < n; i++ {
				lineNo, le := sizeTToInt(rows[i].line, "PRN history line")
				if le != nil {
					return le
				}
				var comment string
				if idx, ok := lineToIndex[rows[i].line]; ok {
					commentBytes, ce := copyNativeBytesLocked("PRN history comment", func(buf *C.uint8_t, cap C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
						return C.sidereon_satellite_metadata_prn_assignment_comment(md, idx, buf, cap, w, r)
					})
					if ce != nil {
						return ce
					}
					comment = string(commentBytes)
				}
				result[i] = PrnAssignment{
					SVN:      svnFromC(rows[i].svn),
					Validity: metadataValidityFromC(rows[i].validity),
					PRN:      satelliteTokenFromC(rows[i].prn),
					Comment:  comment,
					Line:     lineNo,
				}
			}
			return nil
		})
	})
	runtime.KeepAlive(m)
	return result, err
}

func (m *SatelliteMetadata) PRNReassignments(start, end MetadataEpoch) ([]PrnReassignment, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	cStart := metadataEpochToC(start)
	cEnd := metadataEpochToC(end)
	var result []PrnReassignment
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		md := (*C.SidereonSatelliteMetadata)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_metadata_prn_reassignments(md, cStart, cEnd, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("PRN reassignments", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonPrnReassignment{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonPrnReassignment, count)
			var ptr *C.SidereonPrnReassignment
			if count != 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_metadata_prn_reassignments(md, cStart, cEnd, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("PRN reassignments", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]PrnReassignment, n)
			for i := 0; i < n; i++ {
				result[i] = PrnReassignment{
					PRN:     satelliteTokenFromC(rows[i].prn),
					Epoch:   metadataEpochFromC(rows[i].epoch),
					FromSVN: svnFromC(rows[i].from_svn),
					FromEnd: metadataEpochFromC(rows[i].from_end),
					ToSVN:   svnFromC(rows[i].to_svn),
				}
			}
		})
		return opErr
	})
	runtime.KeepAlive(m)
	return result, err
}

func copyOptionalMetadataTextLocked(label string, call func(*C.bool, *C.uint8_t, C.size_t, *C.size_t, *C.size_t) C.enum_SidereonStatus) (string, bool, error) {
	var present C.bool
	var written, required C.size_t
	if err := statusErrorLocked(uint32(call(&present, nil, 0, &written, &required))); err != nil {
		return "", false, err
	}
	if !bool(present) {
		return "", false, nil
	}
	reqInt, err := sizeTToInt(required, label+" required byte count")
	if err != nil {
		return "", false, err
	}
	if _, err := writtenToInt(written, 0, label+" first-call written byte count"); err != nil {
		return "", false, err
	}
	if _, err := checkedNativeAllocationSize(reqInt, 1); err != nil {
		return "", false, err
	}
	buf := make([]byte, reqInt)
	var outPtr *C.uint8_t
	if len(buf) != 0 {
		outPtr = (*C.uint8_t)(unsafe.Pointer(&buf[0]))
	}
	written, required = 0, 0
	if err := statusErrorLocked(uint32(call(&present, outPtr, C.size_t(len(buf)), &written, &required))); err != nil {
		return "", false, err
	}
	writtenInt, err := validateTwoPassCounts(label, len(buf), reqInt, uint64(written), uint64(required))
	if err != nil {
		return "", false, err
	}
	return string(buf[:writtenInt]), bool(present), nil
}

func (m *SatelliteMetadata) COSPARID(svn Svn) (string, bool, error) {
	if m == nil || m.handle == nil {
		return "", false, ErrClosed
	}
	cSvn := svnToC(svn)
	var text string
	var present bool
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		md := (*C.SidereonSatelliteMetadata)(pointer)
		var opErr error
		withCThread(func() {
			text, present, opErr = copyOptionalMetadataTextLocked("COSPAR ID", func(p *C.bool, out *C.uint8_t, cap C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_satellite_metadata_cospar_id(md, cSvn, p, out, cap, w, r)
			})
		})
		return opErr
	})
	runtime.KeepAlive(m)
	return text, present, err
}

func (m *SatelliteMetadata) NORADID(svn Svn) (uint32, bool, error) {
	if m == nil || m.handle == nil {
		return 0, false, ErrClosed
	}
	var present C.bool
	var id C.uint32_t
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_metadata_norad_id((*C.SidereonSatelliteMetadata)(pointer), svnToC(svn), &present, &id))
		})
	})
	runtime.KeepAlive(m)
	return uint32(id), bool(present), err
}

func (m *SatelliteMetadata) Block(svn Svn) (string, bool, error) {
	if m == nil || m.handle == nil {
		return "", false, ErrClosed
	}
	cSvn := svnToC(svn)
	var text string
	var present bool
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		md := (*C.SidereonSatelliteMetadata)(pointer)
		var opErr error
		withCThread(func() {
			text, present, opErr = copyOptionalMetadataTextLocked("satellite block", func(p *C.bool, out *C.uint8_t, cap C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_satellite_metadata_block(md, cSvn, p, out, cap, w, r)
			})
		})
		return opErr
	})
	runtime.KeepAlive(m)
	return text, present, err
}

func (m *SatelliteMetadata) LaunchDate(svn Svn) (MetadataEpoch, bool, error) {
	if m == nil || m.handle == nil {
		return MetadataEpoch{}, false, ErrClosed
	}
	var present C.bool
	var ep C.SidereonMetadataEpoch
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_metadata_launch_date((*C.SidereonSatelliteMetadata)(pointer), svnToC(svn), &present, &ep))
		})
	})
	runtime.KeepAlive(m)
	return metadataEpochFromC(ep), bool(present), err
}

func (m *SatelliteMetadata) DecommissionEpoch(svn Svn) (MetadataEpoch, bool, error) {
	if m == nil || m.handle == nil {
		return MetadataEpoch{}, false, ErrClosed
	}
	var present C.bool
	var ep C.SidereonMetadataEpoch
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_metadata_decommission_epoch((*C.SidereonSatelliteMetadata)(pointer), svnToC(svn), &present, &ep))
		})
	})
	runtime.KeepAlive(m)
	return metadataEpochFromC(ep), bool(present), err
}

func (m *SatelliteMetadata) SVNForCOSPARID(cosparID []byte) (Svn, bool, error) {
	if m == nil || m.handle == nil {
		return Svn{}, false, ErrClosed
	}
	var present C.bool
	var svn C.SidereonSvn
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		md := (*C.SidereonSatelliteMetadata)(pointer)
		return withInputError(cosparID, func(ptr *C.uint8_t, length C.size_t) error {
			return statusErrorLocked(uint32(C.sidereon_satellite_metadata_svn_for_cospar_id(md, ptr, length, &present, &svn)))
		})
	})
	runtime.KeepAlive(m)
	return svnFromC(svn), bool(present), err
}

func (m *SatelliteMetadata) SVNForNORADID(noradID uint32) (Svn, bool, error) {
	if m == nil || m.handle == nil {
		return Svn{}, false, ErrClosed
	}
	var present C.bool
	var svn C.SidereonSvn
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_metadata_svn_for_norad_id((*C.SidereonSatelliteMetadata)(pointer), C.uint32_t(noradID), &present, &svn))
		})
	})
	runtime.KeepAlive(m)
	return svnFromC(svn), bool(present), err
}

func satelliteIdentityFromMeta(meta C.SidereonSatelliteIdentityMeta, cospar, block string) SatelliteIdentity {
	return SatelliteIdentity{
		SVN:                  svnFromC(meta.svn),
		HasPRN:               bool(meta.has_prn),
		PRN:                  satelliteTokenFromC(meta.prn),
		HasCOSPARID:          bool(meta.has_cospar_id),
		COSPARID:             cospar,
		HasNORADID:           bool(meta.has_norad_id),
		NORADID:              uint32(meta.norad_id),
		HasBlock:             bool(meta.has_block),
		Block:                block,
		HasLaunchDate:        bool(meta.has_launch_date),
		LaunchDate:           metadataEpochFromC(meta.launch_date),
		HasDecommissionEpoch: bool(meta.has_decommission_epoch),
		DecommissionEpoch:    metadataEpochFromC(meta.decommission_epoch),
		HasMassKg:            bool(meta.has_mass_kg),
		MassKg:               float64(meta.mass_kg),
		HasTxPowerW:          bool(meta.has_tx_power_w),
		TxPowerW:             uint16(meta.tx_power_w),
		HasFrequencyChannel:  bool(meta.has_frequency_channel),
		FrequencyChannel:     int8(meta.frequency_channel),
	}
}

func (m *SatelliteMetadata) IdentityAt(svn Svn, epoch MetadataEpoch) (SatelliteIdentity, bool, error) {
	if m == nil || m.handle == nil {
		return SatelliteIdentity{}, false, ErrClosed
	}
	var out SatelliteIdentity
	var present C.bool
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		md := (*C.SidereonSatelliteMetadata)(pointer)
		cSvn := svnToC(svn)
		var opErr error
		withCThread(func() {
			var meta C.SidereonSatelliteIdentityMeta
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_metadata_identity_at(md, cSvn, metadataEpochToC(epoch), &present, &meta))); opErr != nil || !bool(present) {
				return
			}
			var cospar, block string
			if bool(meta.has_cospar_id) {
				cospar, _, opErr = copyOptionalMetadataTextLocked("identity COSPAR ID", func(p *C.bool, buf *C.uint8_t, cap C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
					return C.sidereon_satellite_metadata_cospar_id(md, meta.svn, p, buf, cap, w, r)
				})
				if opErr != nil {
					return
				}
			}
			if bool(meta.has_block) {
				block, _, opErr = copyOptionalMetadataTextLocked("identity block", func(p *C.bool, buf *C.uint8_t, cap C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
					return C.sidereon_satellite_metadata_block(md, meta.svn, p, buf, cap, w, r)
				})
				if opErr != nil {
					return
				}
			}
			out = satelliteIdentityFromMeta(meta, cospar, block)
		})
		return opErr
	})
	runtime.KeepAlive(m)
	return out, bool(present), err
}

func (m *SatelliteMetadata) IdentityForPRNAt(prn string, epoch MetadataEpoch) (SatelliteIdentity, bool, error) {
	if m == nil || m.handle == nil {
		return SatelliteIdentity{}, false, ErrClosed
	}
	var out SatelliteIdentity
	var present C.bool
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		md := (*C.SidereonSatelliteMetadata)(pointer)
		return withTokenError(prn, "PRN satellite token", func(prnC *C.char) error {
			var meta C.SidereonSatelliteIdentityMeta
			if e := statusErrorLocked(uint32(C.sidereon_satellite_metadata_identity_for_prn_at(md, prnC, metadataEpochToC(epoch), &present, &meta))); e != nil || !bool(present) {
				return e
			}
			var cospar, block string
			if bool(meta.has_cospar_id) {
				var e error
				cospar, _, e = copyOptionalMetadataTextLocked("identity COSPAR ID", func(p *C.bool, buf *C.uint8_t, cap C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
					return C.sidereon_satellite_metadata_cospar_id(md, meta.svn, p, buf, cap, w, r)
				})
				if e != nil {
					return e
				}
			}
			if bool(meta.has_block) {
				var e error
				block, _, e = copyOptionalMetadataTextLocked("identity block", func(p *C.bool, buf *C.uint8_t, cap C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
					return C.sidereon_satellite_metadata_block(md, meta.svn, p, buf, cap, w, r)
				})
				if e != nil {
					return e
				}
			}
			out = satelliteIdentityFromMeta(meta, cospar, block)
			return nil
		})
	})
	runtime.KeepAlive(m)
	return out, bool(present), err
}

func (m *SatelliteMetadata) SatellitesAt(epoch MetadataEpoch) (*SatelliteIdentityList, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	var out *C.SidereonSatelliteIdentityList
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_metadata_satellites_at((*C.SidereonSatelliteMetadata)(pointer), metadataEpochToC(epoch), &out))
		})
	})
	runtime.KeepAlive(m)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_satellite_identity_list_free(out) })
		}
		return nil, err
	}
	return newSatelliteIdentityList(out)
}

// --- SatelliteIdentityList ---

func (l *SatelliteIdentityList) Close() error {
	if l == nil || l.handle == nil {
		return nil
	}
	return l.handle.close()
}

func (l *SatelliteIdentityList) Count() (int, error) {
	if l == nil || l.handle == nil {
		return 0, ErrClosed
	}
	var count C.size_t
	err := l.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_identity_list_count((*C.SidereonSatelliteIdentityList)(pointer), &count))
		})
	})
	runtime.KeepAlive(l)
	if err != nil {
		return 0, err
	}
	return sizeTToInt(count, "satellite identity list count")
}

func (l *SatelliteIdentityList) At(index int) (SatelliteIdentity, error) {
	if l == nil || l.handle == nil {
		return SatelliteIdentity{}, ErrClosed
	}
	idx, err := checkedNativeSize(index)
	if err != nil {
		return SatelliteIdentity{}, err
	}
	var out SatelliteIdentity
	err = l.handle.read(func(pointer unsafe.Pointer) error {
		list := (*C.SidereonSatelliteIdentityList)(pointer)
		var opErr error
		withCThread(func() {
			var meta C.SidereonSatelliteIdentityMeta
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_identity_list_at(list, idx, &meta))); opErr != nil {
				return
			}
			cosparBytes, e := copyNativeBytesLocked("satellite identity COSPAR ID", func(buf *C.uint8_t, cap C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_satellite_identity_list_text(list, idx, 0, buf, cap, w, r)
			})
			if e != nil {
				opErr = e
				return
			}
			blockBytes, e := copyNativeBytesLocked("satellite identity block", func(buf *C.uint8_t, cap C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_satellite_identity_list_text(list, idx, 1, buf, cap, w, r)
			})
			if e != nil {
				opErr = e
				return
			}
			out = satelliteIdentityFromMeta(meta, string(cosparBytes), string(blockBytes))
		})
		return opErr
	})
	runtime.KeepAlive(l)
	return out, err
}

// --- DatedCatalog & Constellation SatMetadata ---

func ConstellationFromSatMetadataAt(system uint32, metadata *SatelliteMetadata, epoch MetadataEpoch) (*DatedCatalog, error) {
	if metadata == nil || metadata.handle == nil {
		return nil, ErrClosed
	}
	var out *C.SidereonDatedCatalog
	err := metadata.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_constellation_from_sat_metadata_at(C.uint32_t(system), (*C.SidereonSatelliteMetadata)(pointer), metadataEpochToC(epoch), &out))
		})
	})
	runtime.KeepAlive(metadata)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_dated_catalog_free(out) })
		}
		return nil, err
	}
	return newDatedCatalog(out)
}

func (c *Constellation) MergeSatMetadataAt(metadata *SatelliteMetadata, epoch MetadataEpoch) (*DatedCatalog, error) {
	if c == nil || c.handle == nil || metadata == nil || metadata.handle == nil {
		return nil, ErrClosed
	}
	var out *C.SidereonDatedCatalog
	err := c.handle.with(func(catPtr unsafe.Pointer) error {
		return metadata.handle.read(func(mdPtr unsafe.Pointer) error {
			return callStatus(func() uint32 {
				return uint32(C.sidereon_constellation_merge_sat_metadata_at((*C.SidereonConstellation)(catPtr), (*C.SidereonSatelliteMetadata)(mdPtr), metadataEpochToC(epoch), &out))
			})
		})
	})
	runtime.KeepAlive(c)
	runtime.KeepAlive(metadata)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_dated_catalog_free(out) })
		}
		return nil, err
	}
	return newDatedCatalog(out)
}

func (d *DatedCatalog) Close() error {
	if d == nil || d.handle == nil {
		return nil
	}
	return d.handle.close()
}

func (d *DatedCatalog) Epoch() (MetadataEpoch, bool, error) {
	if d == nil || d.handle == nil {
		return MetadataEpoch{}, false, ErrClosed
	}
	var hasEpoch C.bool
	var epoch C.SidereonMetadataEpoch
	err := d.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_dated_catalog_epoch((*C.SidereonDatedCatalog)(pointer), &hasEpoch, &epoch))
		})
	})
	runtime.KeepAlive(d)
	return metadataEpochFromC(epoch), bool(hasEpoch), err
}

func (d *DatedCatalog) RecordCount() (int, error) {
	if d == nil || d.handle == nil {
		return 0, ErrClosed
	}
	var count C.size_t
	err := d.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_dated_catalog_record_count((*C.SidereonDatedCatalog)(pointer), &count))
		})
	})
	runtime.KeepAlive(d)
	if err != nil {
		return 0, err
	}
	return sizeTToInt(count, "dated catalog record count")
}

func (d *DatedCatalog) RecordAt(index int) (DatedConstellationRecord, error) {
	if d == nil || d.handle == nil {
		return DatedConstellationRecord{}, ErrClosed
	}
	idx, err := checkedNativeSize(index)
	if err != nil {
		return DatedConstellationRecord{}, err
	}
	var out DatedConstellationRecord
	err = d.handle.read(func(pointer unsafe.Pointer) error {
		cat := (*C.SidereonDatedCatalog)(pointer)
		var opErr error
		withCThread(func() {
			var rawRec C.SidereonConstellationRecord
			if opErr = statusErrorLocked(uint32(C.sidereon_dated_catalog_record_at(cat, idx, &rawRec))); opErr != nil {
				return
			}
			rec, e := constellationFromC(rawRec)
			if e != nil {
				opErr = e
				return
			}
			readSource := func(conflict bool) (*SatMetadataSource, error) {
				var present C.bool
				var meta C.SidereonSatMetadataSourceMeta
				if se := statusErrorLocked(uint32(C.sidereon_dated_catalog_record_source_meta(cat, idx, C.bool(conflict), &present, &meta))); se != nil {
					return nil, se
				}
				if !bool(present) {
					return nil, nil
				}
				cosparBytes, ce := copyNativeBytesLocked("dated source COSPAR ID", func(buf *C.uint8_t, cap C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
					return C.sidereon_dated_catalog_record_source_text(cat, idx, C.bool(conflict), 0, buf, cap, w, r)
				})
				if ce != nil {
					return nil, ce
				}
				blockBytes, be := copyNativeBytesLocked("dated source block", func(buf *C.uint8_t, cap C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
					return C.sidereon_dated_catalog_record_source_text(cat, idx, C.bool(conflict), 1, buf, cap, w, r)
				})
				if be != nil {
					return nil, be
				}
				return &SatMetadataSource{
					SVN:                 svnFromC(meta.svn),
					HasNORADID:          bool(meta.has_norad_id),
					NORADID:             uint32(meta.norad_id),
					HasCOSPARID:         bool(meta.has_cospar_id),
					COSPARID:            string(cosparBytes),
					HasBlock:            bool(meta.has_block),
					Block:               string(blockBytes),
					HasFrequencyChannel: bool(meta.has_frequency_channel),
					FrequencyChannel:    int8(meta.frequency_channel),
				}, nil
			}
			metaSrc, e := readSource(false)
			if e != nil {
				opErr = e
				return
			}
			conflictSrc, e := readSource(true)
			if e != nil {
				opErr = e
				return
			}
			out = DatedConstellationRecord{Record: rec, Metadata: metaSrc, Conflict: conflictSrc}
		})
		return opErr
	})
	runtime.KeepAlive(d)
	return out, err
}

func (d *DatedCatalog) WithoutNORADID() ([]Svn, error) {
	if d == nil || d.handle == nil {
		return nil, ErrClosed
	}
	var result []Svn
	err := d.handle.read(func(pointer unsafe.Pointer) error {
		cat := (*C.SidereonDatedCatalog)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_dated_catalog_without_norad_id(cat, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("dated catalog without NORAD ID", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonSvn{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonSvn, count)
			var ptr *C.SidereonSvn
			if count != 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_dated_catalog_without_norad_id(cat, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("dated catalog without NORAD ID", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]Svn, n)
			for i := 0; i < n; i++ {
				result[i] = svnFromC(rows[i])
			}
		})
		return opErr
	})
	runtime.KeepAlive(d)
	return result, err
}

func (d *DatedCatalog) ToConstellation() (*Constellation, error) {
	if d == nil || d.handle == nil {
		return nil, ErrClosed
	}
	var out *C.SidereonConstellation
	err := d.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_dated_catalog_to_constellation((*C.SidereonDatedCatalog)(pointer), &out))
		})
	})
	runtime.KeepAlive(d)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_constellation_free(out) })
		}
		return nil, err
	}
	if out == nil {
		return nil, errNilNativeHandle
	}
	return &Constellation{handle: newPositioningHandle(unsafe.Pointer(out), releaseConstellation)}, nil
}
