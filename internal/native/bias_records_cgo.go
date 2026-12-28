//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
*/
import "C"

import (
	"errors"
	"runtime"
	"unsafe"
)

func biasEpochToC(value BiasEpoch) C.SidereonBiasEpoch {
	return C.SidereonBiasEpoch{year: C.int32_t(value.Year), day_of_year: C.uint16_t(value.DayOfYear), second_of_day: C.uint32_t(value.SecondOfDay)}
}

// read runs fn with the set on a thread whose errors it can read.
func (s *BiasSet) read(fn func(*C.SidereonBiasSet) error) error {
	if s == nil || s.handle == nil {
		return ErrClosed
	}
	err := s.handle.with(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error { return fn((*C.SidereonBiasSet)(pointer)) })
	})
	runtime.KeepAlive(s)
	return err
}

// ClockReferences copies the observables that the satellite clocks refer to.
func (s *BiasSet) ClockReferences() ([]BiasClockReference, error) {
	var out []BiasClockReference
	err := s.read(func(set *C.SidereonBiasSet) error {
		rows, err := copyRowsLocked("bias clock references", func(rows *C.SidereonBiasClockReference, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_bias_set_clock_reference(set, rows, length, written, required)
		})
		if err != nil {
			return err
		}
		out = make([]BiasClockReference, len(rows))
		for i := range rows {
			out[i] = BiasClockReference{System: uint32(rows[i].system), Obs1: fixedCStringArray(rows[i].obs1[:]), Obs2: fixedCStringArray(rows[i].obs2[:])}
		}
		return nil
	})
	return out, err
}

// BiasIonosphereFreeCoefficients returns the factors of an ionosphere-free pair.
func BiasIonosphereFreeCoefficients(f1Hz, f2Hz float64) (alpha, beta float64, err error) {
	var a, b C.double
	err = statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_bias_ionosphere_free_coefficients(C.double(f1Hz), C.double(f2Hz), &a, &b)
	})
	return float64(a), float64(b), err
}

// CodeBiasModelM looks up the code bias of an ionosphere-free pair.
func (s *BiasSet) CodeBiasModelM(query BiasCodeModelQuery) (NativeBiasLookup, error) {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	rows, err := allocRows[C.SidereonBiasCodeModelQuery](alloc, 1, "bias query")
	if err != nil {
		return NativeBiasLookup{}, err
	}
	c := &rows[0]
	for _, text := range []struct {
		to          **C.char
		value, name string
	}{
		{&c.sat_id, query.SatelliteID, "satellite identifier"}, {&c.obs1, query.Obs1, "bias observation 1"}, {&c.obs2, query.Obs2, "bias observation 2"},
		{&c.reference_obs1, query.ReferenceObs1, "reference observation 1"}, {&c.reference_obs2, query.ReferenceObs2, "reference observation 2"},
	} {
		if *text.to, err = alloc.cstring(text.value, text.name); err != nil {
			return NativeBiasLookup{}, err
		}
	}
	c.f1_hz, c.f2_hz = C.double(query.F1Hz), C.double(query.F2Hz)
	c.has_glonass_channel, c.glonass_channel = C.bool(query.HasGLONASSChannel), C.int8_t(query.GLONASSChannel)
	c.epoch = biasEpochToC(query.Epoch)
	c.has_time_scale, c.time_scale = C.bool(query.HasTimeScale), C.uint32_t(query.TimeScale)
	return biasLookupAll(s, func(set unsafe.Pointer, lookup *C.SidereonBiasLookup, records *C.size_t, recordsLen C.size_t, overridden *C.size_t, overriddenLen C.size_t) C.enum_SidereonStatus {
		return C.sidereon_bias_set_code_bias_model_m((*C.SidereonBiasSet)(set), c, lookup, records, recordsLen, overridden, overriddenLen)
	})
}

// ReceiverCodeBiasSeconds looks up the absolute code bias of a receiver, or the
// differential one where obs2 is stated.
func (s *BiasSet) ReceiverCodeBiasSeconds(query ReceiverBiasQuery, obs1 string, obs2 *string) (NativeBiasLookup, error) {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	rows, err := allocRows[C.SidereonReceiverBiasQuery](alloc, 1, "bias query")
	if err != nil {
		return NativeBiasLookup{}, err
	}
	c := &rows[0]
	if c.station, err = alloc.cstring(query.Station, "station"); err != nil {
		return NativeBiasLookup{}, err
	}
	if query.SatelliteID != "" {
		if c.sat_id, err = alloc.cstring(query.SatelliteID, "satellite identifier"); err != nil {
			return NativeBiasLookup{}, err
		}
	}
	c.system, c.epoch = C.uint32_t(query.System), biasEpochToC(query.Epoch)
	c.has_time_scale, c.time_scale = C.bool(query.HasTimeScale), C.uint32_t(query.TimeScale)
	first, err := alloc.cstring(obs1, "bias observation 1")
	if err != nil {
		return NativeBiasLookup{}, err
	}
	var second *C.char
	if obs2 != nil {
		if second, err = alloc.cstring(*obs2, "bias observation 2"); err != nil {
			return NativeBiasLookup{}, err
		}
	}
	return biasLookupAll(s, func(set unsafe.Pointer, lookup *C.SidereonBiasLookup, records *C.size_t, recordsLen C.size_t, overridden *C.size_t, overriddenLen C.size_t) C.enum_SidereonStatus {
		if second != nil {
			return C.sidereon_bias_set_receiver_code_dsb_seconds((*C.SidereonBiasSet)(set), c, first, second, lookup, records, recordsLen, overridden, overriddenLen)
		}
		return C.sidereon_bias_set_receiver_code_osb_seconds((*C.SidereonBiasSet)(set), c, first, lookup, records, recordsLen, overridden, overriddenLen)
	})
}

// RecordSlopeReference returns the epoch that the value of a record refers to.
func (s *BiasSet) RecordSlopeReference(index int) (BiasSlopeReference, error) {
	if index < 0 {
		return BiasSlopeReference{}, errNegativeIndex
	}
	var out C.SidereonBiasSlopeReference
	err := s.read(func(set *C.SidereonBiasSet) error {
		return biasErrorLocked(uint32(C.sidereon_bias_set_record_slope_reference(set, C.size_t(index), &out)))
	})
	if err != nil {
		return BiasSlopeReference{}, err
	}
	return BiasSlopeReference{Kind: uint32(out.kind), Start: biasEpochFromC(out.start), End: biasEpochFromC(out.end)}, nil
}

func biasHeaderRowsLocked(set *C.SidereonBiasSet, block C.uint32_t, count C.size_t) ([]BiasHeaderRow, error) {
	n, err := sizeTToInt(count, "bias header row count")
	if err != nil {
		return nil, err
	}
	out := make([]BiasHeaderRow, n)
	for i := range out {
		index := C.size_t(i)
		var row C.SidereonBiasHeaderRow
		if err := biasErrorLocked(uint32(C.sidereon_bias_set_header_row(set, block, index, &row))); err != nil {
			return nil, err
		}
		if out[i].Line, err = sizeTToInt(row.line, "bias header line"); err != nil {
			return nil, err
		}
		for _, part := range []struct {
			to    *string
			value C.bool
		}{{&out[i].Keyword, false}, {&out[i].Value, true}} {
			text, err := copyNativeBytesLocked("bias header row", func(out *C.uint8_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_bias_set_header_row_text(set, block, index, part.value, out, length, written, required)
			})
			if err != nil {
				return nil, err
			}
			*part.to = string(text)
		}
	}
	return out, nil
}

// Header copies the header of the product.
func (s *BiasSet) Header() (BiasHeader, error) {
	var out BiasHeader
	err := s.read(func(set *C.SidereonBiasSet) error {
		var info C.SidereonBiasHeaderInfo
		if err := biasErrorLocked(uint32(C.sidereon_bias_set_header(set, &info))); err != nil {
			return err
		}
		out = BiasHeader{
			HasSINEXHeader: bool(info.has_sinex_header), HasCreationEpoch: bool(info.has_creation_epoch), CreationEpoch: biasEpochFromC(info.creation_epoch),
			HasEstimateCount: bool(info.has_estimate_count), EstimateCount: uint64(info.estimate_count), HasDCBMeta: bool(info.has_dcb_meta),
		}
		for part := range out.Texts {
			text, err := copyNativeBytesLocked("bias header text", func(bytes *C.uint8_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_bias_set_header_text(set, C.uint32_t(part), bytes, length, written, required)
			})
			if err != nil {
				return err
			}
			out.Texts[part] = string(text)
		}
		var err error
		if out.FileReference, err = biasHeaderRowsLocked(set, C.SIDEREON_BIAS_HEADER_BLOCK_FILE_REFERENCE, info.file_reference_count); err != nil {
			return err
		}
		out.Description, err = biasHeaderRowsLocked(set, C.SIDEREON_BIAS_HEADER_BLOCK_DESCRIPTION, info.description_count)
		return err
	})
	if err != nil {
		return BiasHeader{}, err
	}
	return out, nil
}

// DCBMeta copies the metadata of a CODE DCB product.
func (s *BiasSet) DCBMeta() (BiasDCBMeta, error) {
	var out C.SidereonBiasDcbMeta
	err := s.read(func(set *C.SidereonBiasSet) error {
		return biasErrorLocked(uint32(C.sidereon_bias_set_dcb_meta(set, &out)))
	})
	if err != nil {
		return BiasDCBMeta{}, err
	}
	return BiasDCBMeta{
		Obs1: fixedCStringArray(out.obs1[:]), Obs2: fixedCStringArray(out.obs2[:]), Year: int32(out.year), Month: uint8(out.month), TimeScale: uint32(out.time_scale),
		HasReceiverSystem: bool(out.has_receiver_system), ReceiverSystem: uint32(out.receiver_system),
	}, nil
}

func (s *BiasSet) change(fn func(*C.SidereonBiasSet) error) error {
	if s == nil || s.handle == nil {
		return ErrClosed
	}
	err := s.handle.withExclusive(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error { return fn((*C.SidereonBiasSet)(pointer)) })
	})
	runtime.KeepAlive(s)
	return err
}

// SetSINEXHeader gives the set a header line.
func (s *BiasSet) SetSINEXHeader(header BiasSINEXHeader) error {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	rows, err := allocRows[C.SidereonBiasSinexHeader](alloc, 1, "bias header")
	if err != nil {
		return err
	}
	c := &rows[0]
	if c.file_agency, err = alloc.cstring(header.FileAgency, "file agency"); err != nil {
		return err
	}
	if c.data_agency, err = alloc.cstring(header.DataAgency, "data agency"); err != nil {
		return err
	}
	c.creation_epoch = biasEpochToC(header.CreationEpoch)
	c.has_start, c.start = C.bool(header.HasStart), biasEpochToC(header.Start)
	c.has_end, c.end = C.bool(header.HasEnd), biasEpochToC(header.End)
	return s.change(func(set *C.SidereonBiasSet) error {
		return biasErrorLocked(uint32(C.sidereon_bias_set_set_sinex_header(set, c)))
	})
}

// SetDCBMeta gives the set the metadata of a CODE DCB product.
func (s *BiasSet) SetDCBMeta(options CodeDCBOptions) error {
	c, release, err := codeDCBOptions(&options)
	if err != nil {
		return err
	}
	defer release()
	return s.change(func(set *C.SidereonBiasSet) error {
		return biasErrorLocked(uint32(C.sidereon_bias_set_set_dcb_meta(set, c)))
	})
}

func biasLineCountsLocked(set *C.SidereonBiasSet) (out BiasLineCounts, err error) {
	var counts C.SidereonBiasLineCounts
	if err := biasErrorLocked(uint32(C.sidereon_bias_set_line_counts(set, &counts))); err != nil {
		return out, err
	}
	for _, count := range []struct {
		to   *int
		from C.size_t
	}{
		{&out.Lines, counts.lines}, {&out.HeaderFooter, counts.header_footer}, {&out.Comments, counts.comments}, {&out.Blank, counts.blank},
		{&out.BlockDelimiters, counts.block_delimiters}, {&out.InfoRows, counts.info_rows}, {&out.Records, counts.records},
		{&out.Skipped, counts.skipped}, {&out.BlockBody, counts.block_body}, {&out.Other, counts.other},
	} {
		if *count.to, err = sizeTToInt(count.from, "bias line count"); err != nil {
			return BiasLineCounts{}, err
		}
	}
	return out, nil
}

// LineCounts counts the lines of the input.
func (s *BiasSet) LineCounts() (out BiasLineCounts, err error) {
	err = s.read(func(set *C.SidereonBiasSet) error {
		out, err = biasLineCountsLocked(set)
		return err
	})
	return out, err
}

// SourceLines copies the lines of the input.
func (s *BiasSet) SourceLines() ([]BiasSourceLine, error) {
	var out []BiasSourceLine
	err := s.read(func(set *C.SidereonBiasSet) error {
		counts, err := biasLineCountsLocked(set)
		if err != nil {
			return err
		}
		out = make([]BiasSourceLine, counts.Lines)
		for i := range out {
			var line C.SidereonBiasSourceLine
			if err := biasErrorLocked(uint32(C.sidereon_bias_set_source_line(set, C.size_t(i), &line))); err != nil {
				return err
			}
			out[i] = BiasSourceLine{Role: uint32(line.role), HasIndex: bool(line.has_index), Terminator: uint32(line.terminator), IsUTF8: bool(line.is_utf8)}
			if out[i].Number, err = sizeTToInt(line.number, "bias line number"); err != nil {
				return err
			}
			if out[i].Index, err = sizeTToInt(line.index, "bias line index"); err != nil {
				return err
			}
			size, err := sizeTToInt(line.byte_len, "bias line length")
			if err != nil {
				return err
			}
			out[i].Bytes = make([]byte, size)
			bytes, length := bytePointer(out[i].Bytes)
			var written, required C.size_t
			if err := biasErrorLocked(uint32(C.sidereon_bias_set_source_line_bytes(set, C.size_t(i), bytes, length, &written, &required))); err != nil {
				return err
			}
			if written != length || required != length {
				return errors.New("sidereon: the length of a bias source line changed")
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// SkippedLines copies the data lines that were not read as records.
func (s *BiasSet) SkippedLines() ([]BiasSkippedLine, error) {
	var out []BiasSkippedLine
	err := s.read(func(set *C.SidereonBiasSet) error {
		counts, err := biasLineCountsLocked(set)
		if err != nil {
			return err
		}
		out = make([]BiasSkippedLine, counts.Skipped)
		for i := range out {
			index := C.size_t(i)
			var line C.SidereonBiasSkippedLine
			if err := biasErrorLocked(uint32(C.sidereon_bias_set_skipped_line(set, index, &line))); err != nil {
				return err
			}
			out[i].Reason = uint32(line.reason)
			if out[i].SourceLine, err = sizeTToInt(line.source_line, "bias source line"); err != nil {
				return err
			}
			if out[i].Number, err = sizeTToInt(line.number, "bias line number"); err != nil {
				return err
			}
			detail, err := copyNativeBytesLocked("bias skipped line", func(bytes *C.uint8_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_bias_set_skipped_line_detail(set, index, bytes, length, written, required)
			})
			if err != nil {
				return err
			}
			out[i].Detail = string(detail)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
