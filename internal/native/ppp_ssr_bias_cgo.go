//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
*/
import "C"

import (
	"runtime"
	"unsafe"
)

// SsrPhaseContinuityToken owns the arc that a phase bias belongs to.
type SsrPhaseContinuityToken struct {
	_      noCopy
	handle *positioningHandle
}

// Close releases the arc.
func (t *SsrPhaseContinuityToken) Close() error {
	if t == nil || t.handle == nil {
		return nil
	}
	return t.handle.close()
}

// PppSsrBiasReport owns a report on SSR biases.
type PppSsrBiasReport struct {
	_      noCopy
	handle *positioningHandle
}

// Close releases the report.
func (r *PppSsrBiasReport) Close() error {
	if r == nil || r.handle == nil {
		return nil
	}
	return r.handle.close()
}

// PppSsrBiasOptionsInit returns the engine's defaults.
func PppSsrBiasOptionsInit() (PppSsrBiasOptions, error) {
	var out C.SidereonPppSsrBiasOptions
	err := statusCall(func() C.enum_SidereonStatus { return C.sidereon_ppp_ssr_bias_options_init(&out) })
	return PppSsrBiasOptions{ApplyCodeBiases: bool(out.apply_code_biases), ApplyPhaseBiases: bool(out.apply_phase_biases)}, err
}

// PppLookupWithSsrBiases takes the biases of an SSR stream into a correction lookup.
func PppLookupWithSsrBiases(lookup *PppCorrectionLookup, src EphemerisSourceRef, epochs []PppEpoch, options PppSsrBiasOptions) (*PppCorrectionLookup, *PppSsrBiasReport, error) {
	if lookup != nil && lookup.handle == nil {
		return nil, nil, ErrClosed
	}
	tokens := make([]*positioningHandle, len(options.Continuity))
	for i, arc := range options.Continuity {
		if arc.Token == nil || arc.Token.handle == nil {
			return nil, nil, ErrClosed
		}
		tokens[i] = arc.Token.handle
	}
	var table *C.SidereonPppCorrectionLookup
	var report *C.SidereonPppSsrBiasReport
	err := withPppSource(src, lookup, func(ref *C.SidereonEphemerisSourceRef, pointers []unsafe.Pointer, tables *C.SidereonPppCorrectionLookup) error {
		arena := &pppArena{}
		defer arena.close()
		rows, count, err := cPppEpochs(epochs, arena)
		if err != nil {
			return err
		}
		alloc := new(cRtkAlloc)
		defer alloc.close()
		arcs, err := allocRows[C.SidereonPppPhaseContinuity](alloc, len(options.Continuity), "PPP phase continuity")
		if err != nil {
			return err
		}
		for i, arc := range options.Continuity {
			if arcs[i].ambiguity_id, err = alloc.cstring(arc.AmbiguityID, "PPP ambiguity ID"); err != nil {
				return err
			}
			if arcs[i].signal, err = alloc.cstring(arc.Signal, "PPP phase signal"); err != nil {
				return err
			}
			arcs[i].token = (*C.SidereonSsrPhaseContinuityToken)(pointers[i])
		}
		cOptions := C.SidereonPppSsrBiasOptions{apply_code_biases: C.bool(options.ApplyCodeBiases), apply_phase_biases: C.bool(options.ApplyPhaseBiases), continuity: firstRow(arcs), continuity_count: C.size_t(len(arcs))}
		return statusErrorLocked(uint32(C.sidereon_ppp_correction_lookup_with_ssr_biases(tables, ref, rows, count, &cOptions, &table, &report)))
	}, tokens...)
	runtime.KeepAlive(options.Continuity)
	if err != nil {
		return nil, nil, err
	}
	result, err := newPppCorrectionLookup(table)
	if err != nil {
		return nil, nil, err
	}
	if report == nil {
		return nil, nil, missingNativeHandle("PPP SSR bias report")
	}
	return result, &PppSsrBiasReport{handle: newPositioningHandle(unsafe.Pointer(report), func(pointer unsafe.Pointer) {
		withCThread(func() { C.sidereon_ppp_ssr_bias_report_free((*C.SidereonPppSsrBiasReport)(pointer)) })
	})}, nil
}

// PppLookupWithStatedBiases states the biases of observations in a correction lookup.
func PppLookupWithStatedBiases(lookup *PppCorrectionLookup, biases []PppStatedBias) (*PppCorrectionLookup, error) {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	rows, err := allocRows[C.SidereonPppStatedBias](alloc, len(biases), "PPP stated biases")
	if err != nil {
		return nil, err
	}
	for i, bias := range biases {
		if rows[i].epoch_index, err = checkedNativeSize(bias.EpochIndex); err != nil {
			return nil, err
		}
		if rows[i].sat_id, err = alloc.cstring(bias.SatelliteID, "PPP satellite ID"); err != nil {
			return nil, err
		}
		if rows[i].ambiguity_id, err = alloc.cstring(bias.AmbiguityID, "PPP ambiguity ID"); err != nil {
			return nil, err
		}
		rows[i].has_code_bias_m, rows[i].code_bias_m = C.bool(bias.HasCodeBiasM), C.double(bias.CodeBiasM)
		rows[i].has_phase_bias_m, rows[i].phase_bias_m = C.bool(bias.HasPhaseBiasM), C.double(bias.PhaseBiasM)
	}
	var out *C.SidereonPppCorrectionLookup
	if err := withPppLookup(lookup, func(_ []unsafe.Pointer, tables *C.SidereonPppCorrectionLookup) error {
		return statusErrorLocked(uint32(C.sidereon_ppp_correction_lookup_with_stated_biases(tables, firstRow(rows), C.size_t(len(rows)), &out)))
	}); err != nil {
		return nil, err
	}
	return newPppCorrectionLookup(out)
}

func pppSsrBiasRecordsFromC(rows [2]C.SidereonPppSsrBiasRecord) []PppSsrBiasRecord {
	var out []PppSsrBiasRecord
	for _, row := range rows {
		if bool(row.present) {
			out = append(out, PppSsrBiasRecord{Signal: pppSsrSignalFromC(row.signal), Solution: pppSsrSolutionFromC(row.solution), IODSSR: uint8(row.iod_ssr), RefEpochJ2000S: float64(row.ref_epoch_j2000_s)})
		}
	}
	return out
}

// SSRBiases copies the code and phase biases of the lookup.
func (lookup *PppCorrectionLookup) SSRBiases() ([]PppSsrBias, error) {
	if lookup == nil || lookup.handle == nil {
		return nil, ErrClosed
	}
	var result []PppSsrBias
	err := withPppLookup(lookup, func(_ []unsafe.Pointer, tables *C.SidereonPppCorrectionLookup) error {
		rows, err := copyRowsLocked("PPP SSR biases", func(out *C.SidereonPppSsrBias, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_ppp_correction_lookup_ssr_biases(tables, out, length, written, required)
		})
		if err != nil {
			return err
		}
		result = make([]PppSsrBias, len(rows))
		for i, row := range rows {
			index, err := sizeTToInt(row.epoch_index, "PPP SSR bias epoch index")
			if err != nil {
				return err
			}
			result[i] = PppSsrBias{
				PppStatedBias: PppStatedBias{
					EpochIndex: index, SatelliteID: tokenFromC(row.sat_id), AmbiguityID: C.GoString(&row.ambiguity_id.bytes[0]),
					HasCodeBiasM: bool(row.has_code_bias_m), CodeBiasM: float64(row.code_bias_m), HasPhaseBiasM: bool(row.has_phase_bias_m), PhaseBiasM: float64(row.phase_bias_m),
				},
				CodeRecords: pppSsrBiasRecordsFromC(row.code_records), PhaseRecords: pppSsrBiasRecordsFromC(row.phase_records),
			}
		}
		return nil
	})
	return result, err
}

// Summary copies the counts of the report.
func (r *PppSsrBiasReport) Summary() (PppSsrBiasSummary, error) {
	if r == nil || r.handle == nil {
		return PppSsrBiasSummary{}, ErrClosed
	}
	var out C.SidereonPppSsrBiasSummary
	if err := r.handle.with(func(pointer unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_ppp_ssr_bias_report_summary((*C.SidereonPppSsrBiasReport)(pointer), &out)
		})
	}); err != nil {
		return PppSsrBiasSummary{}, err
	}
	result := PppSsrBiasSummary{Status: uint32(out.status)}
	for _, count := range []struct {
		to   *int
		from C.size_t
	}{
		{&result.CodeAppliedCount, out.code_applied_count}, {&result.CodeFailedCount, out.code_failed_count},
		{&result.PhaseAppliedCount, out.phase_applied_count}, {&result.PhaseFailedCount, out.phase_failed_count},
		{&result.PhaseDiscontinuityCount, out.phase_discontinuity_count}, {&result.ObservationCount, out.observation_count},
	} {
		value, err := sizeTToInt(count.from, "PPP SSR bias count")
		if err != nil {
			return PppSsrBiasSummary{}, err
		}
		*count.to = value
	}
	return result, nil
}

// Observations copies what the report says about every observation.
func (r *PppSsrBiasReport) Observations() ([]PppSsrBiasObservation, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	var result []PppSsrBiasObservation
	err := r.handle.with(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error {
			rows, err := copyRowsLocked("PPP SSR bias observations", func(out *C.SidereonPppSsrBiasObservation, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_ppp_ssr_bias_report_observations((*C.SidereonPppSsrBiasReport)(pointer), out, length, written, required)
			})
			if err != nil {
				return err
			}
			result = make([]PppSsrBiasObservation, len(rows))
			for i, row := range rows {
				index, err := sizeTToInt(row.epoch_index, "PPP SSR bias epoch index")
				if err != nil {
					return err
				}
				result[i] = PppSsrBiasObservation{EpochIndex: index, SatelliteID: C.GoString(&row.satellite_id.bytes[0]), AmbiguityID: C.GoString(&row.ambiguity_id.bytes[0]), Application: pppSsrApplicationFromC(row.application)}
			}
			return nil
		})
	})
	return result, err
}

// PhaseContinuity copies the arc of a phase bias, nil where the record names none.
func (r *PppSsrBiasReport) PhaseContinuity(observation int, signal uint32) (*SsrPhaseContinuityToken, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	index, err := checkedNativeSize(observation)
	if err != nil {
		return nil, err
	}
	var out *C.SidereonSsrPhaseContinuityToken
	if err := r.handle.with(func(pointer unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_ppp_ssr_bias_report_phase_continuity((*C.SidereonPppSsrBiasReport)(pointer), index, C.uint32_t(signal), &out)
		})
	}); err != nil || out == nil {
		return nil, err
	}
	return newSsrPhaseContinuityToken(out), nil
}

func newSsrPhaseContinuityToken(pointer *C.SidereonSsrPhaseContinuityToken) *SsrPhaseContinuityToken {
	return &SsrPhaseContinuityToken{handle: newPositioningHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		withCThread(func() { C.sidereon_ssr_phase_continuity_token_free((*C.SidereonSsrPhaseContinuityToken)(value)) })
	})}
}
