//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
#include <stdint.h>

extern int32_t sidereonGoECEFToGeodetic(void *, double *, double *);

static inline SidereonEcefToGeodeticFunction go_ecef_to_geodetic(void) {
	return (SidereonEcefToGeodeticFunction)sidereonGoECEFToGeodetic;
}
*/
import "C"

import (
	"runtime"
	"unsafe"
)

// EpochDetails copies everything that an epoch of the file states.
func (obs *RinexObs) EpochDetails(epoch int) (details RINEXObsEpochDetails, err error) {
	at, err := checkedNativeSize(epoch)
	if err != nil {
		return details, err
	}
	err = obs.with(func(pointer *C.SidereonRinexObs) error {
		return withCThreadError(func() error {
			details, err = epochDetailsLocked(pointer, at)
			return err
		})
	})
	runtime.KeepAlive(obs)
	return details, err
}

func epochDetailsLocked(pointer *C.SidereonRinexObs, at C.size_t) (RINEXObsEpochDetails, error) {
	var v C.SidereonRinexObsEpochV2
	if err := statusErrorLocked(uint32(C.sidereon_rinex_obs_epoch_v2(pointer, at, &v))); err != nil {
		return RINEXObsEpochDetails{}, err
	}
	details := RINEXObsEpochDetails{
		HasEpoch: bool(v.has_epoch), Epoch: calendarEpochFromC(v.epoch), Flag: uint8(v.flag),
		HasReceiverClockOffset: bool(v.has_receiver_clock_offset_s), ReceiverClockOffsetS: float64(v.receiver_clock_offset_s),
		HasPicoseconds: bool(v.has_picoseconds), Picoseconds: uint32(v.picoseconds),
	}
	var err error
	if details.SatelliteCount, err = sizeTToInt(v.satellite_count, "RINEX satellite count"); err != nil {
		return RINEXObsEpochDetails{}, err
	}
	if details.DeclaredRecordCount, err = sizeTToInt(v.declared_record_count, "RINEX record count"); err != nil {
		return RINEXObsEpochDetails{}, err
	}
	for i := range v.event_record_count {
		record, err := copyNativeBytesLocked("RINEX event record", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_rinex_obs_epoch_event_record(pointer, at, i, out, n, w, r)
		})
		if err != nil {
			return RINEXObsEpochDetails{}, err
		}
		details.EventRecords = append(details.EventRecords, string(record))
	}
	if v.cycle_slip_satellite_count == 0 {
		return details, nil
	}
	rows, err := copyRowsLocked("RINEX cycle slips", func(out *C.SidereonRinexObsValue, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_rinex_obs_epoch_cycle_slips(pointer, at, out, n, w, r)
	})
	if err != nil {
		return RINEXObsEpochDetails{}, err
	}
	details.CycleSlips, err = observationValuesFromC(rows)
	return details, err
}

func observationValuesFromC(rows []C.SidereonRinexObsValue) ([]NativeRinexObsValue, error) {
	out := make([]NativeRinexObsValue, len(rows))
	for i, v := range rows {
		if err := validateRINEXObservationKind(uint32(v.kind)); err != nil {
			return nil, err
		}
		out[i] = NativeRinexObsValue{SatelliteID: tokenFromC(v.sat_id), Code: fixedCStringArray(v.code[:]), Kind: uint32(v.kind), HasValue: bool(v.has_value), Value: float64(v.value), LLI: int32(v.lli), SSI: int32(v.ssi)}
	}
	return out, nil
}

func codeSelectionsToC(alloc *cRtkAlloc, selections []RINEXObsCodeSelection) (*C.SidereonRinexObsCodeSelection, error) {
	rows, first, err := rowsOrEmpty[C.SidereonRinexObsCodeSelection](alloc, len(selections), selections == nil, "code selections")
	if err != nil {
		return nil, err
	}
	for i, selection := range selections {
		codes, firstCode, err := rowsOrEmpty[*C.char](alloc, len(selection.Codes), selection.Codes == nil, "observation codes")
		if err != nil {
			return nil, err
		}
		for k, code := range selection.Codes {
			if codes[k], err = alloc.cstring(code, "observation code"); err != nil {
				return nil, err
			}
		}
		rows[i] = C.SidereonRinexObsCodeSelection{system: C.uint32_t(selection.System), codes: firstCode, code_count: C.size_t(len(selection.Codes))}
	}
	return first, nil
}

// ValuesWithFilter copies the observations of an epoch for stated systems and codes.
func (obs *RinexObs) ValuesWithFilter(epoch int, selections []RINEXObsCodeSelection) (values []NativeRinexObsValue, err error) {
	at, err := checkedNativeSize(epoch)
	if err != nil {
		return nil, err
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	first, err := codeSelectionsToC(alloc, selections)
	if err != nil {
		return nil, err
	}
	err = obs.with(func(pointer *C.SidereonRinexObs) error {
		return withCThreadError(func() error {
			rows, err := copyRowsLocked("RINEX observation values", func(out *C.SidereonRinexObsValue, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_rinex_obs_values_with_filter(pointer, at, first, C.size_t(len(selections)), out, n, w, r)
			})
			if err != nil {
				return err
			}
			values, err = observationValuesFromC(rows)
			return err
		})
	})
	runtime.KeepAlive(obs)
	return values, err
}

// PseudorangesWithPolicy copies the pseudoranges of an epoch for stated codes.
func (obs *RinexObs) PseudorangesWithPolicy(epoch int, selections []RINEXObsCodeSelection, keepDefaults bool) (values []NativeRinexObsPseudorange, err error) {
	at, err := checkedNativeSize(epoch)
	if err != nil {
		return nil, err
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	first, err := codeSelectionsToC(alloc, selections)
	if err != nil {
		return nil, err
	}
	err = obs.with(func(pointer *C.SidereonRinexObs) error {
		return withCThreadError(func() error {
			rows, err := copyRowsLocked("RINEX pseudoranges", func(out *C.SidereonRinexObsPseudorange, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_rinex_obs_pseudoranges_with_policy(pointer, at, first, C.size_t(len(selections)), C.bool(keepDefaults), out, n, w, r)
			})
			values = make([]NativeRinexObsPseudorange, len(rows))
			for i, row := range rows {
				values[i] = NativeRinexObsPseudorange{SatelliteID: tokenFromC(row.sat_id), PseudorangeM: float64(row.pseudorange_m)}
			}
			return err
		})
	})
	runtime.KeepAlive(obs)
	if err != nil {
		return nil, err
	}
	return values, nil
}

// EditHeader changes the header of the file, alone.
func (obs *RinexObs) EditHeader(edit RINEXObsHeaderEdit) (changes []RINEXObsHeaderChange, err error) {
	if obs == nil || obs.resource == nil {
		return nil, ErrClosed
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	rows, err := allocRows[C.SidereonRinexObsHeaderEdit](alloc, 1, "header edit")
	if err != nil {
		return nil, err
	}
	value := &rows[0]
	if err := statusCall(func() C.enum_SidereonStatus { return C.sidereon_rinex_obs_header_edit_init(value) }); err != nil {
		return nil, err
	}
	for _, text := range []struct {
		field **C.char
		value *string
		label string
	}{
		{&value.marker_name, edit.MarkerName, "marker name"}, {&value.marker_number, edit.MarkerNumber, "marker number"}, {&value.marker_type, edit.MarkerType, "marker type"},
		{&value.observer, edit.Observer, "observer"}, {&value.agency, edit.Agency, "agency"}, {&value.receiver_type, edit.ReceiverType, "receiver type"},
		{&value.receiver_number, edit.ReceiverNumber, "receiver number"}, {&value.receiver_version, edit.ReceiverVersion, "receiver version"},
		{&value.antenna_type, edit.AntennaType, "antenna type"}, {&value.antenna_number, edit.AntennaNumber, "antenna number"},
	} {
		if text.value == nil {
			continue
		}
		if *text.field, err = alloc.cstring(*text.value, text.label); err != nil {
			return nil, err
		}
	}
	value.clear_marker_number = C.bool(edit.ClearMarkerNumber)
	if edit.AntennaHeightM != nil {
		value.has_antenna_height_m, value.antenna_height_m = true, C.double(*edit.AntennaHeightM)
	}
	if offset := edit.AntennaEccentricityENM; offset != nil {
		value.has_antenna_eccentricity_en_m, value.antenna_eccentricity_en_m = true, [2]C.double{C.double(offset[0]), C.double(offset[1])}
	}
	if edit.ApproxPositionM != nil {
		value.has_approx_position_m, value.approx_position_m = true, vector3C(*edit.ApproxPositionM)
	}
	err = obs.resource.withExclusive(func(p unsafe.Pointer) error {
		return withCThreadError(func() error {
			var handle *C.SidereonRinexObsHeaderChanges
			if err := statusErrorLocked(uint32(C.sidereon_rinex_obs_edit_header((*C.SidereonRinexObs)(p), value, &handle))); err != nil {
				return err
			}
			defer C.sidereon_rinex_obs_header_changes_free(handle)
			changes, err = headerChangesLocked(handle)
			return err
		})
	})
	runtime.KeepAlive(obs)
	return changes, err
}

func headerChangesLocked(handle *C.SidereonRinexObsHeaderChanges) ([]RINEXObsHeaderChange, error) {
	var value C.size_t
	if err := statusErrorLocked(uint32(C.sidereon_rinex_obs_header_changes_count(handle, &value))); err != nil {
		return nil, err
	}
	count, err := sizeTToInt(value, "RINEX header change count")
	if err != nil {
		return nil, err
	}
	changes := make([]RINEXObsHeaderChange, count)
	for i := range changes {
		var ignored bool
		for part, text := range []struct {
			present *bool
			value   *string
		}{{&ignored, &changes[i].Field}, {&changes[i].HasOldValue, &changes[i].OldValue}, {&ignored, &changes[i].NewValue}, {&changes[i].HasWarning, &changes[i].Warning}} {
			var present C.bool
			value, err := copyNativeBytesLocked("RINEX header change", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_rinex_obs_header_changes_text(handle, C.size_t(i), C.uint32_t(part), &present, out, n, w, r)
			})
			if err != nil {
				return nil, err
			}
			*text.present, *text.value = bool(present), string(value)
		}
	}
	return changes, nil
}

// RinexBandFrequency returns the frequency of a RINEX band.
func RinexBandFrequency(system uint32, band string, hasChannel bool, channel int8) (float64, error) {
	return rinexBand(band, func(text *C.char, out *C.double) C.enum_SidereonStatus {
		return C.sidereon_rinex_band_frequency_hz(C.uint32_t(system), text, C.bool(hasChannel), C.int8_t(channel), out)
	})
}

// RinexBandWavelength returns the wavelength of a RINEX band.
func RinexBandWavelength(system uint32, band string, hasChannel bool, channel int8) (float64, error) {
	return rinexBand(band, func(text *C.char, out *C.double) C.enum_SidereonStatus {
		return C.sidereon_rinex_band_wavelength_m(C.uint32_t(system), text, C.bool(hasChannel), C.int8_t(channel), out)
	})
}

func rinexBand(band string, call func(*C.char, *C.double) C.enum_SidereonStatus) (float64, error) {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	text, err := alloc.cstring(band, "RINEX band")
	if err != nil {
		return 0, err
	}
	var out C.double
	err = statusCall(func() C.enum_SidereonStatus { return call(text, &out) })
	return float64(out), err
}

// MultipathCombination returns the multipath combination of one band.
func MultipathCombination(pseudorangeM, phaseM, otherPhaseM, frequencyHz, otherFrequencyHz float64) (float64, error) {
	var out C.double
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_multipath_combination_m(C.double(pseudorangeM), C.double(phaseM), C.double(otherPhaseM), C.double(frequencyHz), C.double(otherFrequencyHz), &out)
	})
	return float64(out), err
}

// MultipathArcRMS returns the RMS of the multipath of an arc without its mean.
func MultipathArcRMS(multipathM []float64) (float64, error) {
	values := doublesToC(multipathM)
	var out C.double
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_multipath_arc_rms_m(firstRow(values), C.size_t(len(values)), &out)
	})
	return float64(out), err
}

// CRINEXStream owns a compressed observation file of C.
type CRINEXStream struct {
	_        noCopy
	resource *resource
	cleanup  runtime.Cleanup
}

func newCRINEXStream(call func(**C.SidereonCrinexStream) C.enum_SidereonStatus) (*CRINEXStream, error) {
	var pointer *C.SidereonCrinexStream
	if err := statusCall(func() C.enum_SidereonStatus { return call(&pointer) }); err != nil {
		return nil, err
	}
	if pointer == nil {
		return nil, missingNativeHandle("compressed observation file")
	}
	stream := &CRINEXStream{resource: &resource{ptr: unsafe.Pointer(pointer), release: func(p unsafe.Pointer) {
		C.sidereon_crinex_stream_free((*C.SidereonCrinexStream)(p))
	}}}
	stream.cleanup = runtime.AddCleanup(stream, cleanupResource, stream.resource)
	return stream, nil
}

// ParseCRINEXStream reads a compressed observation file as records.
func ParseCRINEXStream(data []byte) (*CRINEXStream, error) {
	pointer, count := bytePointer(data)
	return newCRINEXStream(func(out **C.SidereonCrinexStream) C.enum_SidereonStatus {
		return C.sidereon_crinex_stream_parse(pointer, count, out)
	})
}

// NewCRINEXStream starts a compressed observation file without epochs.
func NewCRINEXStream(version uint32, header []byte) (*CRINEXStream, error) {
	pointer, count := bytePointer(header)
	return newCRINEXStream(func(out **C.SidereonCrinexStream) C.enum_SidereonStatus {
		return C.sidereon_crinex_stream_new(C.uint32_t(version), pointer, count, out)
	})
}

// Close releases the file.
func (s *CRINEXStream) Close() error {
	if s == nil {
		return nil
	}
	return closeProtocolResource(s, s.resource, &s.cleanup)
}

func (s *CRINEXStream) read(call func(*C.SidereonCrinexStream) error) error {
	if s == nil || s.resource == nil {
		return ErrClosed
	}
	err := s.resource.with(func(p unsafe.Pointer) error {
		return withCThreadError(func() error { return call((*C.SidereonCrinexStream)(p)) })
	})
	runtime.KeepAlive(s)
	return err
}

func (s *CRINEXStream) change(call func(*C.SidereonCrinexStream) C.enum_SidereonStatus) error {
	if s == nil || s.resource == nil {
		return ErrClosed
	}
	err := s.resource.withExclusive(func(p unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus { return call((*C.SidereonCrinexStream)(p)) })
	})
	runtime.KeepAlive(s)
	return err
}

func crinexInfoLocked(stream *C.SidereonCrinexStream) (C.SidereonCrinexStreamInfo, error) {
	var info C.SidereonCrinexStreamInfo
	err := statusErrorLocked(uint32(C.sidereon_crinex_stream_info(stream, &info)))
	return info, err
}

// Version returns the version of the file.
func (s *CRINEXStream) Version() (version uint32, err error) {
	err = s.read(func(stream *C.SidereonCrinexStream) error {
		info, err := crinexInfoLocked(stream)
		version = uint32(info.version)
		return err
	})
	return version, err
}

// EpochCount returns the number of epochs, events included.
func (s *CRINEXStream) EpochCount() (count int, err error) {
	err = s.read(func(stream *C.SidereonCrinexStream) error {
		info, err := crinexInfoLocked(stream)
		if err != nil {
			return err
		}
		count, err = sizeTToInt(info.epoch_count, "CRINEX epoch count")
		return err
	})
	return count, err
}

// HeaderLines copies the lines of the RINEX header.
func (s *CRINEXStream) HeaderLines() (lines []string, err error) {
	err = s.read(func(stream *C.SidereonCrinexStream) error {
		info, err := crinexInfoLocked(stream)
		if err != nil {
			return err
		}
		for i := range info.header_line_count {
			line, err := copyNativeBytesLocked("CRINEX header line", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_crinex_stream_header_line(stream, i, out, n, w, r)
			})
			if err != nil {
				return err
			}
			lines = append(lines, string(line))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return lines, nil
}

// Epoch copies one epoch or event.
func (s *CRINEXStream) Epoch(index int) (epoch CRINEXEpoch, err error) {
	at, err := checkedNativeSize(index)
	if err != nil {
		return epoch, err
	}
	err = s.read(func(stream *C.SidereonCrinexStream) error {
		epoch, err = crinexEpochLocked(stream, at)
		return err
	})
	return epoch, err
}

// Epochs copies every epoch and event.
func (s *CRINEXStream) Epochs() (epochs []CRINEXEpoch, err error) {
	err = s.read(func(stream *C.SidereonCrinexStream) error {
		info, err := crinexInfoLocked(stream)
		if err != nil {
			return err
		}
		for i := range info.epoch_count {
			epoch, err := crinexEpochLocked(stream, i)
			if err != nil {
				return err
			}
			epochs = append(epochs, epoch)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return epochs, nil
}

func crinexEpochLocked(stream *C.SidereonCrinexStream, at C.size_t) (CRINEXEpoch, error) {
	var v C.SidereonCrinexEpoch
	if err := statusErrorLocked(uint32(C.sidereon_crinex_stream_epoch(stream, at, &v))); err != nil {
		return CRINEXEpoch{}, err
	}
	epoch := CRINEXEpoch{Event: bool(v.is_event), HasClock: bool(v.has_clock), Clock: int64(v.clock), HasPicoseconds: bool(v.has_picoseconds), Picoseconds: fixedCStringArray(v.picoseconds[:])}
	line := func(index C.size_t) (string, error) {
		text, err := copyNativeBytesLocked("CRINEX epoch line", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_crinex_stream_epoch_line(stream, at, index, out, n, w, r)
		})
		return string(text), err
	}
	var err error
	if epoch.EpochLine, err = line(0); err != nil {
		return CRINEXEpoch{}, err
	}
	for i := range v.event_line_count {
		text, err := line(i + 1)
		if err != nil {
			return CRINEXEpoch{}, err
		}
		epoch.EventLines = append(epoch.EventLines, text)
	}
	for i := range v.satellite_count {
		var info C.SidereonCrinexSatellite
		if err := statusErrorLocked(uint32(C.sidereon_crinex_stream_satellite(stream, at, i, &info))); err != nil {
			return CRINEXEpoch{}, err
		}
		satellite := CRINEXSatellite{Satellite: fixedCStringArray(info.satellite[:])}
		values, err := copyRowsLocked("CRINEX values", func(out *C.SidereonCrinexValue, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_crinex_stream_values(stream, at, i, out, n, w, r)
		})
		if err != nil {
			return CRINEXEpoch{}, err
		}
		for _, value := range values {
			satellite.Values = append(satellite.Values, CRINEXValue{HasValue: bool(value.has_value), Milli: int64(value.milli)})
		}
		flags, err := copyNativeBytesLocked("CRINEX flags", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_crinex_stream_flags(stream, at, i, out, n, w, r)
		})
		if err != nil {
			return CRINEXEpoch{}, err
		}
		satellite.Flags = string(flags)
		epoch.Satellites = append(epoch.Satellites, satellite)
	}
	return epoch, nil
}

// Append adds an epoch or an event at the end of the file.
func (s *CRINEXStream) Append(epoch CRINEXEpoch) error {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	line, err := alloc.cstring(epoch.EpochLine, "epoch line")
	if err != nil {
		return err
	}
	if epoch.Event {
		lines, err := allocRows[*C.char](alloc, len(epoch.EventLines), "event lines")
		if err != nil {
			return err
		}
		for i, text := range epoch.EventLines {
			if lines[i], err = alloc.cstring(text, "event line"); err != nil {
				return err
			}
		}
		return s.change(func(stream *C.SidereonCrinexStream) C.enum_SidereonStatus {
			return C.sidereon_crinex_stream_push_event(stream, line, firstRow(lines), C.size_t(len(lines)))
		})
	}
	var clock *C.int64_t
	if epoch.HasClock {
		value := C.int64_t(epoch.Clock)
		clock = &value
	}
	var picoseconds *C.char
	if epoch.HasPicoseconds {
		if picoseconds, err = alloc.cstring(epoch.Picoseconds, "picoseconds"); err != nil {
			return err
		}
	}
	satellites, err := allocRows[C.SidereonCrinexSatelliteRecord](alloc, len(epoch.Satellites), "satellites")
	if err != nil {
		return err
	}
	for i, satellite := range epoch.Satellites {
		row := &satellites[i]
		if row.satellite, err = alloc.cstring(satellite.Satellite, "satellite"); err != nil {
			return err
		}
		if row.flags, err = alloc.cstring(satellite.Flags, "flags"); err != nil {
			return err
		}
		values, err := allocRows[C.SidereonCrinexValue](alloc, len(satellite.Values), "values")
		if err != nil {
			return err
		}
		for k, value := range satellite.Values {
			values[k] = C.SidereonCrinexValue{has_value: C.bool(value.HasValue), milli: C.int64_t(value.Milli)}
		}
		row.values, row.value_count = firstRow(values), C.size_t(len(values))
	}
	return s.change(func(stream *C.SidereonCrinexStream) C.enum_SidereonStatus {
		return C.sidereon_crinex_stream_push_epoch(stream, line, clock, picoseconds, firstRow(satellites), C.size_t(len(satellites)))
	})
}

// Encode writes the records as a compressed file.
func (s *CRINEXStream) Encode() (text []byte, err error) {
	err = s.read(func(stream *C.SidereonCrinexStream) error {
		text, err = copyNativeBytesLocked("compressed observation file", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_crinex_stream_to_text(stream, out, n, w, r)
		})
		return err
	})
	return text, err
}

//export sidereonGoECEFToGeodetic
func sidereonGoECEFToGeodetic(data unsafe.Pointer, position, out *C.double) C.int32_t {
	call := callerFunctionOf(data)
	return call.run(func() error {
		value, err := call.function.(func([3]float64) ([3]float64, error))(vector3FromC(*(*[3]C.double)(unsafe.Pointer(position))))
		if err == nil {
			*(*[3]C.double)(unsafe.Pointer(out)) = vector3C(value)
		}
		return err
	})
}

func slantOptionsFromC(v C.SidereonTecGridSlantOptions) TecGridSlantOptions {
	return TecGridSlantOptions{
		MinElevationRad: float64(v.min_elevation_rad), EarthRadiusM: float64(v.earth_radius_m), ShellHeightM: float64(v.shell_height_m),
		NaNPiercePointHeightM: float64(v.nan_pierce_point_height_m), MissingNodePolicy: uint32(v.missing_node_policy),
	}
}

// TecGridSlantOptionsInit returns the default options of the slant functions.
func TecGridSlantOptionsInit() (TecGridSlantOptions, error) {
	var v C.SidereonTecGridSlantOptions
	err := statusCall(func() C.enum_SidereonStatus { return C.sidereon_tec_grid_slant_options_init(&v) })
	return slantOptionsFromC(v), err
}

func nodeGapFromC(v C.SidereonIonexNodeGap) IonexNodeGap {
	gap := IonexNodeGap{HasGap: bool(v.has_gap)}
	for i := range gap.Earlier {
		gap.Earlier[i], gap.Later[i] = bool(v.earlier.missing[i]), bool(v.later.missing[i])
	}
	return gap
}

// slant runs a slant function of the grid.
func (g *TecGrid) slant(options *TecGridSlantOptions, call func(*C.SidereonTecGrid, *C.SidereonTecGridSlantOptions, *C.SidereonTecGridError) C.enum_SidereonStatus) error {
	if g == nil || g.resource == nil {
		return ErrClosed
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	var value *C.SidereonTecGridSlantOptions
	if options != nil {
		rows, err := allocRows[C.SidereonTecGridSlantOptions](alloc, 1, "slant options")
		if err != nil {
			return err
		}
		value = &rows[0]
		*value = C.SidereonTecGridSlantOptions{
			min_elevation_rad: C.double(options.MinElevationRad), earth_radius_m: C.double(options.EarthRadiusM), shell_height_m: C.double(options.ShellHeightM),
			nan_pierce_point_height_m: C.double(options.NaNPiercePointHeightM), missing_node_policy: C.uint32_t(options.MissingNodePolicy),
		}
	}
	run := func() error {
		return g.resource.with(func(owner unsafe.Pointer) error {
			return withCThreadError(func() error {
				var failure C.SidereonTecGridError
				status := uint32(call((*C.SidereonTecGrid)(owner), value, &failure))
				err := statusErrorLocked(status)
				if err == nil || failure.kind == C.SIDEREON_TEC_GRID_ERROR_KIND_NONE {
					return err
				}
				detail := &NativeTecGridError{
					Kind: uint32(failure.kind), Status: status, Axis: uint32(failure.axis), HasGap: bool(failure.has_gap), Gap: nodeGapFromC(failure.gap), HasAxisValue: bool(failure.has_axis_value), AxisValue: float64(failure.axis_value),
					HasValueIndex: bool(failure.has_value_index), ValueIndex: uint64(failure.value_index), Message: err.Error(),
				}
				return detail
			})
		})
	}
	var err error
	if options != nil && options.ToGeodetic != nil {
		err = withCallerFunction(options.ToGeodetic, func(userData unsafe.Pointer) error {
			value.to_geodetic, value.user_data = C.go_ecef_to_geodetic(), userData
			return run()
		})
	} else {
		err = run()
	}
	runtime.KeepAlive(g)
	return err
}

// SlantTEC returns the electron content between a satellite and a receiver.
func (g *TecGrid) SlantTEC(unixNanos int64, satellite, receiver [3]float64, options *TecGridSlantOptions) (TecGridSlantTEC, error) {
	from, to := vector3C(satellite), vector3C(receiver)
	var out C.SidereonTecGridSlantTec
	err := g.slant(options, func(grid *C.SidereonTecGrid, options *C.SidereonTecGridSlantOptions, failure *C.SidereonTecGridError) C.enum_SidereonStatus {
		return C.sidereon_tec_grid_slant_tec(grid, C.int64_t(unixNanos), &from[0], &to[0], options, &out, failure)
	})
	return TecGridSlantTEC{VTECTECU: float64(out.vtec_tecu), STECTECU: float64(out.stec_tecu), Degraded: nodeGapFromC(out.degraded)}, err
}

// SlantDelay returns the delay of a code between a satellite and a receiver.
func (g *TecGrid) SlantDelay(unixNanos int64, frequencyHz float64, satellite, receiver [3]float64, options *TecGridSlantOptions) (TecGridSlantDelay, error) {
	from, to := vector3C(satellite), vector3C(receiver)
	var out C.SidereonTecGridSlantDelay
	err := g.slant(options, func(grid *C.SidereonTecGrid, options *C.SidereonTecGridSlantOptions, failure *C.SidereonTecGridError) C.enum_SidereonStatus {
		return C.sidereon_tec_grid_slant_delay(grid, C.int64_t(unixNanos), C.double(frequencyHz), &from[0], &to[0], options, &out, failure)
	})
	return TecGridSlantDelay{DelayM: float64(out.delay_m), Degraded: nodeGapFromC(out.degraded)}, err
}
