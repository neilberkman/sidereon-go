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

// HASMT1Message owns a native SidereonHasMt1Message handle.
type HASMT1Message struct {
	_      noCopy
	handle *surfaceHandle
}

// HASMT1Context owns a native SidereonHasMt1Context handle.
type HASMT1Context struct {
	_      noCopy
	handle *surfaceHandle
}

// HASIngestionReport owns a native SidereonHasIngestionReport handle.
type HASIngestionReport struct {
	_      noCopy
	handle *surfaceHandle
}

func newHASMT1Message(pointer *C.SidereonHasMt1Message) (*HASMT1Message, error) {
	if pointer == nil {
		return nil, errNilNativeHandle
	}
	handle, err := newSurfaceHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_has_mt1_message_free((*C.SidereonHasMt1Message)(value))
	})
	if err != nil {
		return nil, err
	}
	return &HASMT1Message{handle: handle}, nil
}

func newHASMT1Context(pointer *C.SidereonHasMt1Context) (*HASMT1Context, error) {
	if pointer == nil {
		return nil, errNilNativeHandle
	}
	handle, err := newSurfaceHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_has_mt1_context_free((*C.SidereonHasMt1Context)(value))
	})
	if err != nil {
		return nil, err
	}
	return &HASMT1Context{handle: handle}, nil
}

func newHASIngestionReport(pointer *C.SidereonHasIngestionReport) (*HASIngestionReport, error) {
	if pointer == nil {
		return nil, errNilNativeHandle
	}
	handle, err := newSurfaceHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_has_ingestion_report_free((*C.SidereonHasIngestionReport)(value))
	})
	if err != nil {
		return nil, err
	}
	return &HASIngestionReport{handle: handle}, nil
}

func physicalSignalCodeFromC(raw [4]C.uint8_t) string {
	var buf [4]byte
	n := 0
	for i := 0; i < 4; i++ {
		if raw[i] == 0 {
			break
		}
		buf[i] = byte(raw[i])
		n++
	}
	return string(buf[:n])
}

func hasHeaderToC(h HASMT1Header) C.SidereonHasMt1Header {
	return C.SidereonHasMt1Header{
		toh_s:          C.uint16_t(h.TOHS),
		mask:           C.bool(h.Mask),
		orbit:          C.bool(h.Orbit),
		clock_full_set: C.bool(h.ClockFullSet),
		clock_subset:   C.bool(h.ClockSubset),
		code_bias:      C.bool(h.CodeBias),
		phase_bias:     C.bool(h.PhaseBias),
		reserved:       C.uint8_t(h.Reserved),
		mask_id:        C.uint8_t(h.MaskID),
		iod_set_id:     C.uint8_t(h.IODSetID),
	}
}

func hasHeaderFromC(h C.SidereonHasMt1Header) HASMT1Header {
	return HASMT1Header{
		TOHS:         uint16(h.toh_s),
		Mask:         bool(h.mask),
		Orbit:        bool(h.orbit),
		ClockFullSet: bool(h.clock_full_set),
		ClockSubset:  bool(h.clock_subset),
		CodeBias:     bool(h.code_bias),
		PhaseBias:    bool(h.phase_bias),
		Reserved:     uint8(h.reserved),
		MaskID:       uint8(h.mask_id),
		IODSetID:     uint8(h.iod_set_id),
	}
}

func hasGNSSMaskMetaFromC(m C.SidereonHasGnssMaskMeta) HASGNSSMaskMeta {
	return HASGNSSMaskMeta{
		System:         uint32(m.system),
		SatelliteCount: clampSizeToInt(m.satellite_count),
		SignalCount:    clampSizeToInt(m.signal_count),
		HasCellMask:    bool(m.has_cell_mask),
		CellMaskCount:  clampSizeToInt(m.cell_mask_count),
		NavMessage:     uint8(m.nav_message),
	}
}

func hasOrbitFromC(r C.SidereonHasOrbitCorrection) HASOrbitCorrection {
	return HASOrbitCorrection{
		Satellite:  satelliteTokenFromC(r.sat),
		NavMessage: uint8(r.nav_message),
		IODE:       uint32(r.iode),
		HasRadialM: bool(r.has_radial_m),
		RadialM:    float64(r.radial_m),
		HasAlongM:  bool(r.has_along_m),
		AlongM:     float64(r.along_m),
		HasCrossM:  bool(r.has_cross_m),
		CrossM:     float64(r.cross_m),
	}
}

func hasOrbitToC(r HASOrbitCorrection) (C.SidereonHasOrbitCorrection, error) {
	sat, err := tokenToC(r.Satellite)
	if err != nil {
		return C.SidereonHasOrbitCorrection{}, err
	}
	return C.SidereonHasOrbitCorrection{
		sat:          sat,
		nav_message:  C.uint8_t(r.NavMessage),
		iode:         C.uint32_t(r.IODE),
		has_radial_m: C.bool(r.HasRadialM),
		radial_m:     C.double(r.RadialM),
		has_along_m:  C.bool(r.HasAlongM),
		along_m:      C.double(r.AlongM),
		has_cross_m:  C.bool(r.HasCrossM),
		cross_m:      C.double(r.CrossM),
	}, nil
}

func hasClockSystemFromC(s C.SidereonHasClockSystem) HASClockSystem {
	return HASClockSystem{
		System:          uint32(s.system),
		MultiplierIndex: uint8(s.multiplier_index),
	}
}

func hasClockSystemToC(s HASClockSystem) C.SidereonHasClockSystem {
	return C.SidereonHasClockSystem{
		system:           C.uint32_t(s.System),
		multiplier_index: C.uint8_t(s.MultiplierIndex),
	}
}

func hasClockFromC(r C.SidereonHasClockCorrection) HASClockCorrection {
	return HASClockCorrection{
		Satellite:      satelliteTokenFromC(r.sat),
		NavMessage:     uint8(r.nav_message),
		HasCorrectionM: bool(r.has_correction_m),
		CorrectionM:    float64(r.correction_m),
		DoNotUse:       bool(r.do_not_use),
	}
}

func hasClockToC(r HASClockCorrection) (C.SidereonHasClockCorrection, error) {
	sat, err := tokenToC(r.Satellite)
	if err != nil {
		return C.SidereonHasClockCorrection{}, err
	}
	return C.SidereonHasClockCorrection{
		sat:              sat,
		nav_message:      C.uint8_t(r.NavMessage),
		has_correction_m: C.bool(r.HasCorrectionM),
		correction_m:     C.double(r.CorrectionM),
		do_not_use:       C.bool(r.DoNotUse),
	}, nil
}

func hasCodeBiasFromC(r C.SidereonHasCodeBias) HASCodeBias {
	return HASCodeBias{
		Satellite: satelliteTokenFromC(r.sat),
		SignalID:  uint8(r.signal_id),
		HasBiasM:  bool(r.has_bias_m),
		BiasM:     float64(r.bias_m),
	}
}

func hasCodeBiasToC(r HASCodeBias) (C.SidereonHasCodeBias, error) {
	sat, err := tokenToC(r.Satellite)
	if err != nil {
		return C.SidereonHasCodeBias{}, err
	}
	return C.SidereonHasCodeBias{
		sat:        sat,
		signal_id:  C.uint8_t(r.SignalID),
		has_bias_m: C.bool(r.HasBiasM),
		bias_m:     C.double(r.BiasM),
	}, nil
}

func hasPhaseBiasFromC(r C.SidereonHasPhaseBias) HASPhaseBias {
	return HASPhaseBias{
		Satellite:              satelliteTokenFromC(r.sat),
		SignalID:               uint8(r.signal_id),
		HasBiasCycles:          bool(r.has_bias_cycles),
		BiasCycles:             float64(r.bias_cycles),
		DiscontinuityIndicator: uint8(r.discontinuity_indicator),
	}
}

func hasPhaseBiasToC(r HASPhaseBias) (C.SidereonHasPhaseBias, error) {
	sat, err := tokenToC(r.Satellite)
	if err != nil {
		return C.SidereonHasPhaseBias{}, err
	}
	return C.SidereonHasPhaseBias{
		sat:                     sat,
		signal_id:               C.uint8_t(r.SignalID),
		has_bias_cycles:         C.bool(r.HasBiasCycles),
		bias_cycles:             C.double(r.BiasCycles),
		discontinuity_indicator: C.uint8_t(r.DiscontinuityIndicator),
	}, nil
}

func hasCodeIngestionFromC(r C.SidereonHasCodeBiasIngestionRecord) HASCodeBiasIngestionRecord {
	return HASCodeBiasIngestionRecord{
		Satellite:          satelliteTokenFromC(r.sat),
		RawSignalID:        uint8(r.raw_signal_id),
		HasPhysicalSignal:  bool(r.has_physical_signal),
		PhysicalSignalCode: physicalSignalCodeFromC(r.physical_signal_code),
		Source:             uint32(r.source),
		ProviderID:         uint16(r.provider_id),
		SolutionID:         uint8(r.solution_id),
		RefEpochJ2000S:     float64(r.ref_epoch_j2000_s),
		HasNativeBiasM:     bool(r.has_native_bias_m),
		NativeBiasM:        float64(r.native_bias_m),
		Reason:             uint32(r.reason),
		ResultingStatus:    uint32(r.resulting_status),
	}
}

func hasPhaseIngestionFromC(r C.SidereonHasPhaseBiasIngestionRecord) HASPhaseBiasIngestionRecord {
	return HASPhaseBiasIngestionRecord{
		Satellite:            satelliteTokenFromC(r.sat),
		RawSignalID:          uint8(r.raw_signal_id),
		HasPhysicalSignal:    bool(r.has_physical_signal),
		PhysicalSignalCode:   physicalSignalCodeFromC(r.physical_signal_code),
		Source:               uint32(r.source),
		ProviderID:           uint16(r.provider_id),
		SolutionID:           uint8(r.solution_id),
		RefEpochJ2000S:       float64(r.ref_epoch_j2000_s),
		HasNativeCycles:      bool(r.has_native_cycles),
		NativeCycles:         float64(r.native_cycles),
		PDI:                  uint8(r.pdi),
		HasContinuityToken:   bool(r.has_continuity_token),
		ContinuityGeneration: uint32(r.continuity_generation),
		Reason:               uint32(r.reason),
		ResultingStatus:      uint32(r.resulting_status),
	}
}

func HASDCMMultiplier(value uint8) float64 {
	return float64(C.sidereon_has_dcm_multiplier(C.uint8_t(value)))
}

func HASMT1ReferenceJ2000S(receptionGST NativeGnssWeekTow, tohS uint16) (float64, error) {
	cWeekTow := weekTowToC(receptionGST)
	var out C.double
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_has_mt1_reference_j2000_s(&cWeekTow, C.uint16_t(tohS), &out))
	})
	return float64(out), err
}

func HASValidityIntervalS(index uint8) (float64, bool, error) {
	var hasVal C.bool
	var seconds C.double
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_has_validity_interval_s(C.uint8_t(index), &hasVal, &seconds))
	})
	return float64(seconds), bool(hasVal), err
}

func HASPhaseBiasConversionOf(record HASPhaseBias) (HASPhaseBiasConversion, error) {
	cRec, err := hasPhaseBiasToC(record)
	if err != nil {
		return HASPhaseBiasConversion{}, err
	}
	var out C.SidereonHasPhaseBiasConversion
	err = callStatus(func() uint32 {
		return uint32(C.sidereon_has_phase_bias_conversion(&cRec, &out))
	})
	if err != nil {
		return HASPhaseBiasConversion{}, err
	}
	return HASPhaseBiasConversion{
		Kind:        uint32(out.kind),
		BiasM:       float64(out.bias_m),
		FrequencyHz: float64(out.frequency_hz),
	}, nil
}

func HASPhaseBiasMOf(record HASPhaseBias) (float64, bool, error) {
	cRec, err := hasPhaseBiasToC(record)
	if err != nil {
		return 0, false, err
	}
	var hasBias C.bool
	var biasM C.double
	err = callStatus(func() uint32 {
		return uint32(C.sidereon_has_phase_bias_m(&cRec, &hasBias, &biasM))
	})
	return float64(biasM), bool(hasBias), err
}

func NewHASMT1Message(header HASMT1Header) (*HASMT1Message, error) {
	cHdr := hasHeaderToC(header)
	var out *C.SidereonHasMt1Message
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_has_mt1_message_new(&cHdr, &out))
	})
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_has_mt1_message_free(out) })
		}
		return nil, err
	}
	return newHASMT1Message(out)
}

func DecodeHASMT1Message(body []byte) (*HASMT1Message, error) {
	var ptr *C.uint8_t
	if len(body) > 0 {
		ptr = (*C.uint8_t)(&body[0])
	}
	var out *C.SidereonHasMt1Message
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_has_mt1_message_decode(ptr, C.size_t(len(body)), &out))
	})
	runtime.KeepAlive(body)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_has_mt1_message_free(out) })
		}
		return nil, err
	}
	return newHASMT1Message(out)
}

func DecodeHASMT1MessageWithContext(body []byte, context *HASMT1Context) (*HASMT1Message, *HASMT1Context, error) {
	var ptr *C.uint8_t
	if len(body) > 0 {
		ptr = (*C.uint8_t)(&body[0])
	}
	var outMsg *C.SidereonHasMt1Message
	var outCtx *C.SidereonHasMt1Context
	var err error
	if context != nil {
		if context.handle == nil {
			return nil, nil, ErrClosed
		}
		err = context.handle.read(func(pointer unsafe.Pointer) error {
			return callStatus(func() uint32 {
				return uint32(C.sidereon_has_mt1_message_decode_with_context(ptr, C.size_t(len(body)), (*C.SidereonHasMt1Context)(pointer), &outMsg, &outCtx))
			})
		})
		runtime.KeepAlive(context)
	} else {
		err = callStatus(func() uint32 {
			return uint32(C.sidereon_has_mt1_message_decode_with_context(ptr, C.size_t(len(body)), nil, &outMsg, &outCtx))
		})
	}
	runtime.KeepAlive(body)
	if err != nil {
		if outMsg != nil {
			withCThread(func() { C.sidereon_has_mt1_message_free(outMsg) })
		}
		if outCtx != nil {
			withCThread(func() { C.sidereon_has_mt1_context_free(outCtx) })
		}
		return nil, nil, err
	}
	msg, err := newHASMT1Message(outMsg)
	if err != nil {
		if outCtx != nil {
			withCThread(func() { C.sidereon_has_mt1_context_free(outCtx) })
		}
		return nil, nil, err
	}
	var yielded *HASMT1Context
	if outCtx != nil {
		yielded, err = newHASMT1Context(outCtx)
		if err != nil {
			_ = msg.Close()
			return nil, nil, err
		}
	}
	return msg, yielded, nil
}

func (m *HASMT1Message) Close() error {
	if m == nil || m.handle == nil {
		return nil
	}
	return m.handle.close()
}

func (m *HASMT1Message) Encode() ([]byte, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	var result []byte
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonHasMt1Message)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_message_encode(handle, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("HAS MT1 encode", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			buf := make([]byte, count)
			var ptr *C.uint8_t
			if count > 0 {
				ptr = (*C.uint8_t)(&buf[0])
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_message_encode(handle, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("HAS MT1 encode", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = buf[:n]
		})
		return opErr
	})
	runtime.KeepAlive(m)
	return result, err
}

func (m *HASMT1Message) EncodeWithContext(context *HASMT1Context) ([]byte, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	msgKey := uintptr(unsafe.Pointer(m.handle))
	targets := []lockTarget{{key: msgKey, lock: m.handle.read}}
	var ctxKey uintptr
	if context != nil {
		if context.handle == nil {
			return nil, ErrClosed
		}
		ctxKey = uintptr(unsafe.Pointer(context.handle))
		targets = append(targets, lockTarget{key: ctxKey, lock: context.handle.read})
	}
	var result []byte
	err := withDeduplicatedLocks(targets, func(resolved map[uintptr]unsafe.Pointer) error {
		msgPtr := (*C.SidereonHasMt1Message)(resolved[msgKey])
		var ctxPtr *C.SidereonHasMt1Context
		if ctxKey != 0 {
			ctxPtr = (*C.SidereonHasMt1Context)(resolved[ctxKey])
		}
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_message_encode_with_context(msgPtr, ctxPtr, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("HAS MT1 encode with context", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			buf := make([]byte, count)
			var ptr *C.uint8_t
			if count > 0 {
				ptr = (*C.uint8_t)(&buf[0])
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_message_encode_with_context(msgPtr, ctxPtr, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("HAS MT1 encode with context", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = buf[:n]
		})
		return opErr
	})
	runtime.KeepAlive(m)
	runtime.KeepAlive(context)
	return result, err
}

func (m *HASMT1Message) Header() (HASMT1Header, error) {
	if m == nil || m.handle == nil {
		return HASMT1Header{}, ErrClosed
	}
	var out C.SidereonHasMt1Header
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_has_mt1_message_header((*C.SidereonHasMt1Message)(pointer), &out))
		})
	})
	runtime.KeepAlive(m)
	if err != nil {
		return HASMT1Header{}, err
	}
	return hasHeaderFromC(out), nil
}

func (m *HASMT1Message) SetMaskReserved(reserved uint8) error {
	if m == nil || m.handle == nil {
		return ErrClosed
	}
	err := m.handle.write(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_has_mt1_message_set_mask_reserved((*C.SidereonHasMt1Message)(pointer), C.uint8_t(reserved)))
		})
	})
	runtime.KeepAlive(m)
	return err
}

func (m *HASMT1Message) AddGNSSMask(system uint32, satellites, signals []uint8, hasCellMask bool, cellMask []bool, navMessage uint8) error {
	if m == nil || m.handle == nil {
		return ErrClosed
	}
	var satPtr, sigPtr *C.uint8_t
	if len(satellites) > 0 {
		satPtr = (*C.uint8_t)(&satellites[0])
	}
	if len(signals) > 0 {
		sigPtr = (*C.uint8_t)(&signals[0])
	}
	var cCells []C.bool
	var cellPtr *C.bool
	var cellCount C.size_t
	if hasCellMask {
		if _, err := checkedNativeAllocationSize(len(cellMask), unsafe.Sizeof(C.bool(false))); err != nil {
			return err
		}
		cCells = make([]C.bool, len(cellMask))
		for i, v := range cellMask {
			cCells[i] = C.bool(v)
		}
		if len(cCells) > 0 {
			cellPtr = &cCells[0]
		}
		cellCount = C.size_t(len(cCells))
	}
	err := m.handle.write(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_has_mt1_message_add_gnss_mask(
				(*C.SidereonHasMt1Message)(pointer),
				C.uint32_t(system),
				satPtr, C.size_t(len(satellites)),
				sigPtr, C.size_t(len(signals)),
				C.bool(hasCellMask), cellPtr, cellCount,
				C.uint8_t(navMessage),
			))
		})
	})
	runtime.KeepAlive(satellites)
	runtime.KeepAlive(signals)
	runtime.KeepAlive(cCells)
	runtime.KeepAlive(m)
	return err
}

func (m *HASMT1Message) ClearMask() error {
	if m == nil || m.handle == nil {
		return ErrClosed
	}
	err := m.handle.write(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_has_mt1_message_clear_mask((*C.SidereonHasMt1Message)(pointer)))
		})
	})
	runtime.KeepAlive(m)
	return err
}

func (m *HASMT1Message) MaskSummary() (bool, uint8, int, error) {
	if m == nil || m.handle == nil {
		return false, 0, 0, ErrClosed
	}
	var hasMask C.bool
	var reserved C.uint8_t
	var count C.size_t
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_has_mt1_message_mask_summary((*C.SidereonHasMt1Message)(pointer), &hasMask, &reserved, &count))
		})
	})
	runtime.KeepAlive(m)
	if err != nil {
		return false, 0, 0, err
	}
	n, err := checkedNativeCount(uint64(count))
	return bool(hasMask), uint8(reserved), n, err
}

func (m *HASMT1Message) MaskSystemMeta(index int) (HASGNSSMaskMeta, error) {
	if m == nil || m.handle == nil {
		return HASGNSSMaskMeta{}, ErrClosed
	}
	if index < 0 {
		return HASGNSSMaskMeta{}, errNegativeIndex
	}
	var out C.SidereonHasGnssMaskMeta
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_has_mt1_message_mask_system_meta((*C.SidereonHasMt1Message)(pointer), C.size_t(index), &out))
		})
	})
	runtime.KeepAlive(m)
	if err != nil {
		return HASGNSSMaskMeta{}, err
	}
	return hasGNSSMaskMetaFromC(out), nil
}

func (m *HASMT1Message) MaskSystemSatellites(index int) ([]uint8, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	if index < 0 {
		return nil, errNegativeIndex
	}
	var result []uint8
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonHasMt1Message)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_message_mask_system_satellites(handle, C.size_t(index), nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("HAS mask satellites", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			buf := make([]uint8, count)
			var ptr *C.uint8_t
			if count > 0 {
				ptr = (*C.uint8_t)(&buf[0])
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_message_mask_system_satellites(handle, C.size_t(index), ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("HAS mask satellites", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = buf[:n]
		})
		return opErr
	})
	runtime.KeepAlive(m)
	return result, err
}

func (m *HASMT1Message) MaskSystemSignals(index int) ([]uint8, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	if index < 0 {
		return nil, errNegativeIndex
	}
	var result []uint8
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonHasMt1Message)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_message_mask_system_signals(handle, C.size_t(index), nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("HAS mask signals", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			buf := make([]uint8, count)
			var ptr *C.uint8_t
			if count > 0 {
				ptr = (*C.uint8_t)(&buf[0])
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_message_mask_system_signals(handle, C.size_t(index), ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("HAS mask signals", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = buf[:n]
		})
		return opErr
	})
	runtime.KeepAlive(m)
	return result, err
}

func (m *HASMT1Message) MaskSystemCellMask(index int) ([]bool, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	if index < 0 {
		return nil, errNegativeIndex
	}
	var result []bool
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonHasMt1Message)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_message_mask_system_cell_mask(handle, C.size_t(index), nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("HAS mask cell mask", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.bool(false))); e != nil {
				opErr = e
				return
			}
			buf := make([]C.bool, count)
			var ptr *C.bool
			if count > 0 {
				ptr = &buf[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_message_mask_system_cell_mask(handle, C.size_t(index), ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("HAS mask cell mask", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]bool, n)
			for i := 0; i < n; i++ {
				result[i] = bool(buf[i])
			}
		})
		return opErr
	})
	runtime.KeepAlive(m)
	return result, err
}

func (m *HASMT1Message) OrbitMeta() (bool, uint8, int, error) {
	if m == nil || m.handle == nil {
		return false, 0, 0, ErrClosed
	}
	var hasOrbit C.bool
	var vi C.uint8_t
	var count C.size_t
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_has_mt1_message_orbit_meta((*C.SidereonHasMt1Message)(pointer), &hasOrbit, &vi, &count))
		})
	})
	runtime.KeepAlive(m)
	if err != nil {
		return false, 0, 0, err
	}
	n, err := checkedNativeCount(uint64(count))
	return bool(hasOrbit), uint8(vi), n, err
}

func (m *HASMT1Message) OrbitRecords() ([]HASOrbitCorrection, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	var result []HASOrbitCorrection
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonHasMt1Message)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_message_orbit_records(handle, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("HAS orbit records", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonHasOrbitCorrection{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonHasOrbitCorrection, count)
			var ptr *C.SidereonHasOrbitCorrection
			if count > 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_message_orbit_records(handle, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("HAS orbit records", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]HASOrbitCorrection, n)
			for i := 0; i < n; i++ {
				result[i] = hasOrbitFromC(rows[i])
			}
		})
		return opErr
	})
	runtime.KeepAlive(m)
	return result, err
}

func (m *HASMT1Message) SetOrbit(validityInterval uint8, records []HASOrbitCorrection) error {
	if m == nil || m.handle == nil {
		return ErrClosed
	}
	if _, err := checkedNativeAllocationSize(len(records), unsafe.Sizeof(C.SidereonHasOrbitCorrection{})); err != nil {
		return err
	}
	cRecs := make([]C.SidereonHasOrbitCorrection, len(records))
	for i, r := range records {
		var err error
		cRecs[i], err = hasOrbitToC(r)
		if err != nil {
			return err
		}
	}
	var ptr *C.SidereonHasOrbitCorrection
	if len(cRecs) > 0 {
		ptr = &cRecs[0]
	}
	err := m.handle.write(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_has_mt1_message_set_orbit((*C.SidereonHasMt1Message)(pointer), C.uint8_t(validityInterval), ptr, C.size_t(len(cRecs))))
		})
	})
	runtime.KeepAlive(cRecs)
	runtime.KeepAlive(m)
	return err
}

func (m *HASMT1Message) ClockMeta(isSubset bool) (bool, uint8, int, int, error) {
	if m == nil || m.handle == nil {
		return false, 0, 0, 0, ErrClosed
	}
	var hasBlock C.bool
	var vi C.uint8_t
	var sysCount, recCount C.size_t
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_has_mt1_message_clock_meta((*C.SidereonHasMt1Message)(pointer), C.bool(isSubset), &hasBlock, &vi, &sysCount, &recCount))
		})
	})
	runtime.KeepAlive(m)
	if err != nil {
		return false, 0, 0, 0, err
	}
	sc, err := checkedNativeCount(uint64(sysCount))
	if err != nil {
		return false, 0, 0, 0, err
	}
	rc, err := checkedNativeCount(uint64(recCount))
	return bool(hasBlock), uint8(vi), sc, rc, err
}

func (m *HASMT1Message) ClockSystems(isSubset bool) ([]HASClockSystem, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	var result []HASClockSystem
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonHasMt1Message)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_message_clock_systems(handle, C.bool(isSubset), nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("HAS clock systems", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonHasClockSystem{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonHasClockSystem, count)
			var ptr *C.SidereonHasClockSystem
			if count > 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_message_clock_systems(handle, C.bool(isSubset), ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("HAS clock systems", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]HASClockSystem, n)
			for i := 0; i < n; i++ {
				result[i] = hasClockSystemFromC(rows[i])
			}
		})
		return opErr
	})
	runtime.KeepAlive(m)
	return result, err
}

func (m *HASMT1Message) ClockRecords(isSubset bool) ([]HASClockCorrection, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	var result []HASClockCorrection
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonHasMt1Message)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_message_clock_records(handle, C.bool(isSubset), nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("HAS clock records", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonHasClockCorrection{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonHasClockCorrection, count)
			var ptr *C.SidereonHasClockCorrection
			if count > 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_message_clock_records(handle, C.bool(isSubset), ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("HAS clock records", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]HASClockCorrection, n)
			for i := 0; i < n; i++ {
				result[i] = hasClockFromC(rows[i])
			}
		})
		return opErr
	})
	runtime.KeepAlive(m)
	return result, err
}

func (m *HASMT1Message) SetClockBlock(isSubset bool, validityInterval uint8, systems []HASClockSystem, records []HASClockCorrection) error {
	if m == nil || m.handle == nil {
		return ErrClosed
	}
	if _, err := checkedNativeAllocationSize(len(systems), unsafe.Sizeof(C.SidereonHasClockSystem{})); err != nil {
		return err
	}
	if _, err := checkedNativeAllocationSize(len(records), unsafe.Sizeof(C.SidereonHasClockCorrection{})); err != nil {
		return err
	}
	cSys := make([]C.SidereonHasClockSystem, len(systems))
	for i, s := range systems {
		cSys[i] = hasClockSystemToC(s)
	}
	cRecs := make([]C.SidereonHasClockCorrection, len(records))
	for i, r := range records {
		var err error
		cRecs[i], err = hasClockToC(r)
		if err != nil {
			return err
		}
	}
	var sysPtr *C.SidereonHasClockSystem
	if len(cSys) > 0 {
		sysPtr = &cSys[0]
	}
	var recPtr *C.SidereonHasClockCorrection
	if len(cRecs) > 0 {
		recPtr = &cRecs[0]
	}
	err := m.handle.write(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_has_mt1_message_set_clock_block(
				(*C.SidereonHasMt1Message)(pointer),
				C.bool(isSubset), C.uint8_t(validityInterval),
				sysPtr, C.size_t(len(cSys)),
				recPtr, C.size_t(len(cRecs)),
			))
		})
	})
	runtime.KeepAlive(cSys)
	runtime.KeepAlive(cRecs)
	runtime.KeepAlive(m)
	return err
}

func (m *HASMT1Message) CodeBiasMeta() (bool, uint8, int, error) {
	if m == nil || m.handle == nil {
		return false, 0, 0, ErrClosed
	}
	var hasBlock C.bool
	var vi C.uint8_t
	var count C.size_t
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_has_mt1_message_code_bias_meta((*C.SidereonHasMt1Message)(pointer), &hasBlock, &vi, &count))
		})
	})
	runtime.KeepAlive(m)
	if err != nil {
		return false, 0, 0, err
	}
	n, err := checkedNativeCount(uint64(count))
	return bool(hasBlock), uint8(vi), n, err
}

func (m *HASMT1Message) CodeBiasRecords() ([]HASCodeBias, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	var result []HASCodeBias
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonHasMt1Message)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_message_code_bias_records(handle, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("HAS code bias records", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonHasCodeBias{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonHasCodeBias, count)
			var ptr *C.SidereonHasCodeBias
			if count > 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_message_code_bias_records(handle, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("HAS code bias records", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]HASCodeBias, n)
			for i := 0; i < n; i++ {
				result[i] = hasCodeBiasFromC(rows[i])
			}
		})
		return opErr
	})
	runtime.KeepAlive(m)
	return result, err
}

func (m *HASMT1Message) SetCodeBias(validityInterval uint8, records []HASCodeBias) error {
	if m == nil || m.handle == nil {
		return ErrClosed
	}
	if _, err := checkedNativeAllocationSize(len(records), unsafe.Sizeof(C.SidereonHasCodeBias{})); err != nil {
		return err
	}
	cRecs := make([]C.SidereonHasCodeBias, len(records))
	for i, r := range records {
		var err error
		cRecs[i], err = hasCodeBiasToC(r)
		if err != nil {
			return err
		}
	}
	var ptr *C.SidereonHasCodeBias
	if len(cRecs) > 0 {
		ptr = &cRecs[0]
	}
	err := m.handle.write(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_has_mt1_message_set_code_bias((*C.SidereonHasMt1Message)(pointer), C.uint8_t(validityInterval), ptr, C.size_t(len(cRecs))))
		})
	})
	runtime.KeepAlive(cRecs)
	runtime.KeepAlive(m)
	return err
}

func (m *HASMT1Message) PhaseBiasMeta() (bool, uint8, int, error) {
	if m == nil || m.handle == nil {
		return false, 0, 0, ErrClosed
	}
	var hasBlock C.bool
	var vi C.uint8_t
	var count C.size_t
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_has_mt1_message_phase_bias_meta((*C.SidereonHasMt1Message)(pointer), &hasBlock, &vi, &count))
		})
	})
	runtime.KeepAlive(m)
	if err != nil {
		return false, 0, 0, err
	}
	n, err := checkedNativeCount(uint64(count))
	return bool(hasBlock), uint8(vi), n, err
}

func (m *HASMT1Message) PhaseBiasRecords() ([]HASPhaseBias, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	var result []HASPhaseBias
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonHasMt1Message)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_message_phase_bias_records(handle, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("HAS phase bias records", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonHasPhaseBias{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonHasPhaseBias, count)
			var ptr *C.SidereonHasPhaseBias
			if count > 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_message_phase_bias_records(handle, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("HAS phase bias records", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]HASPhaseBias, n)
			for i := 0; i < n; i++ {
				result[i] = hasPhaseBiasFromC(rows[i])
			}
		})
		return opErr
	})
	runtime.KeepAlive(m)
	return result, err
}

func (m *HASMT1Message) SetPhaseBias(validityInterval uint8, records []HASPhaseBias) error {
	if m == nil || m.handle == nil {
		return ErrClosed
	}
	if _, err := checkedNativeAllocationSize(len(records), unsafe.Sizeof(C.SidereonHasPhaseBias{})); err != nil {
		return err
	}
	cRecs := make([]C.SidereonHasPhaseBias, len(records))
	for i, r := range records {
		var err error
		cRecs[i], err = hasPhaseBiasToC(r)
		if err != nil {
			return err
		}
	}
	var ptr *C.SidereonHasPhaseBias
	if len(cRecs) > 0 {
		ptr = &cRecs[0]
	}
	err := m.handle.write(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_has_mt1_message_set_phase_bias((*C.SidereonHasMt1Message)(pointer), C.uint8_t(validityInterval), ptr, C.size_t(len(cRecs))))
		})
	})
	runtime.KeepAlive(cRecs)
	runtime.KeepAlive(m)
	return err
}

func (m *HASMT1Message) PaddingBits() ([]bool, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	var result []bool
	err := m.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonHasMt1Message)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_message_padding_bits(handle, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("HAS padding bits", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.bool(false))); e != nil {
				opErr = e
				return
			}
			buf := make([]C.bool, count)
			var ptr *C.bool
			if count > 0 {
				ptr = &buf[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_message_padding_bits(handle, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("HAS padding bits", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]bool, n)
			for i := 0; i < n; i++ {
				result[i] = bool(buf[i])
			}
		})
		return opErr
	})
	runtime.KeepAlive(m)
	return result, err
}

func (m *HASMT1Message) SetPaddingBits(bits []bool) error {
	if m == nil || m.handle == nil {
		return ErrClosed
	}
	if _, err := checkedNativeAllocationSize(len(bits), unsafe.Sizeof(C.bool(false))); err != nil {
		return err
	}
	cBits := make([]C.bool, len(bits))
	for i, b := range bits {
		cBits[i] = C.bool(b)
	}
	var ptr *C.bool
	if len(cBits) > 0 {
		ptr = &cBits[0]
	}
	err := m.handle.write(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_has_mt1_message_set_padding_bits((*C.SidereonHasMt1Message)(pointer), ptr, C.size_t(len(cBits))))
		})
	})
	runtime.KeepAlive(cBits)
	runtime.KeepAlive(m)
	return err
}

func (c *HASMT1Context) Close() error {
	if c == nil || c.handle == nil {
		return nil
	}
	return c.handle.close()
}

func (c *HASMT1Context) IDs() (uint8, uint8, error) {
	if c == nil || c.handle == nil {
		return 0, 0, ErrClosed
	}
	var maskID, iodSetID C.uint8_t
	err := c.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_has_mt1_context_ids((*C.SidereonHasMt1Context)(pointer), &maskID, &iodSetID))
		})
	})
	runtime.KeepAlive(c)
	return uint8(maskID), uint8(iodSetID), err
}

func (c *HASMT1Context) MaskSummary() (uint8, int, error) {
	if c == nil || c.handle == nil {
		return 0, 0, ErrClosed
	}
	var reserved C.uint8_t
	var count C.size_t
	err := c.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_has_mt1_context_mask_summary((*C.SidereonHasMt1Context)(pointer), &reserved, &count))
		})
	})
	runtime.KeepAlive(c)
	if err != nil {
		return 0, 0, err
	}
	n, err := checkedNativeCount(uint64(count))
	return uint8(reserved), n, err
}

func (c *HASMT1Context) MaskSystemMeta(index int) (HASGNSSMaskMeta, error) {
	if c == nil || c.handle == nil {
		return HASGNSSMaskMeta{}, ErrClosed
	}
	if index < 0 {
		return HASGNSSMaskMeta{}, errNegativeIndex
	}
	var out C.SidereonHasGnssMaskMeta
	err := c.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_has_mt1_context_mask_system_meta((*C.SidereonHasMt1Context)(pointer), C.size_t(index), &out))
		})
	})
	runtime.KeepAlive(c)
	if err != nil {
		return HASGNSSMaskMeta{}, err
	}
	return hasGNSSMaskMetaFromC(out), nil
}

func (c *HASMT1Context) MaskSystemSatellites(index int) ([]uint8, error) {
	if c == nil || c.handle == nil {
		return nil, ErrClosed
	}
	if index < 0 {
		return nil, errNegativeIndex
	}
	var result []uint8
	err := c.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonHasMt1Context)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_context_mask_system_satellites(handle, C.size_t(index), nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("HAS context mask satellites", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			buf := make([]uint8, count)
			var ptr *C.uint8_t
			if count > 0 {
				ptr = (*C.uint8_t)(&buf[0])
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_context_mask_system_satellites(handle, C.size_t(index), ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("HAS context mask satellites", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = buf[:n]
		})
		return opErr
	})
	runtime.KeepAlive(c)
	return result, err
}

func (c *HASMT1Context) MaskSystemSignals(index int) ([]uint8, error) {
	if c == nil || c.handle == nil {
		return nil, ErrClosed
	}
	if index < 0 {
		return nil, errNegativeIndex
	}
	var result []uint8
	err := c.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonHasMt1Context)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_context_mask_system_signals(handle, C.size_t(index), nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("HAS context mask signals", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			buf := make([]uint8, count)
			var ptr *C.uint8_t
			if count > 0 {
				ptr = (*C.uint8_t)(&buf[0])
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_context_mask_system_signals(handle, C.size_t(index), ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("HAS context mask signals", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = buf[:n]
		})
		return opErr
	})
	runtime.KeepAlive(c)
	return result, err
}

func (c *HASMT1Context) MaskSystemCellMask(index int) ([]bool, error) {
	if c == nil || c.handle == nil {
		return nil, ErrClosed
	}
	if index < 0 {
		return nil, errNegativeIndex
	}
	var result []bool
	err := c.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonHasMt1Context)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_context_mask_system_cell_mask(handle, C.size_t(index), nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("HAS context mask cell mask", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.bool(false))); e != nil {
				opErr = e
				return
			}
			buf := make([]C.bool, count)
			var ptr *C.bool
			if count > 0 {
				ptr = &buf[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_has_mt1_context_mask_system_cell_mask(handle, C.size_t(index), ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("HAS context mask cell mask", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]bool, n)
			for i := 0; i < n; i++ {
				result[i] = bool(buf[i])
			}
		})
		return opErr
	})
	runtime.KeepAlive(c)
	return result, err
}

func (s *SSRCorrectionStore) IngestHASMT1(message *HASMT1Message, receptionGST NativeGnssWeekTow) error {
	if s == nil || s.resource == nil || message == nil || message.handle == nil {
		return ErrClosed
	}
	cWeekTow := weekTowToC(receptionGST)
	storeKey := uintptr(unsafe.Pointer(s.resource))
	msgKey := uintptr(unsafe.Pointer(message.handle))
	targets := []lockTarget{
		{key: storeKey, lock: s.resource.withExclusive},
		{key: msgKey, lock: message.handle.read},
	}
	err := withDeduplicatedLocks(targets, func(resolved map[uintptr]unsafe.Pointer) error {
		storePtr := (*C.SidereonSsrCorrectionStore)(resolved[storeKey])
		msgPtr := (*C.SidereonHasMt1Message)(resolved[msgKey])
		return callStatus(func() uint32 {
			return uint32(C.sidereon_ssr_store_ingest_has_mt1(storePtr, msgPtr, &cWeekTow))
		})
	})
	runtime.KeepAlive(s)
	runtime.KeepAlive(message)
	return err
}

func (s *SSRCorrectionStore) IngestHASMT1WithReport(message *HASMT1Message, receptionGST NativeGnssWeekTow) (*HASIngestionReport, error) {
	if s == nil || s.resource == nil || message == nil || message.handle == nil {
		return nil, ErrClosed
	}
	cWeekTow := weekTowToC(receptionGST)
	storeKey := uintptr(unsafe.Pointer(s.resource))
	msgKey := uintptr(unsafe.Pointer(message.handle))
	targets := []lockTarget{
		{key: storeKey, lock: s.resource.withExclusive},
		{key: msgKey, lock: message.handle.read},
	}
	var out *C.SidereonHasIngestionReport
	err := withDeduplicatedLocks(targets, func(resolved map[uintptr]unsafe.Pointer) error {
		storePtr := (*C.SidereonSsrCorrectionStore)(resolved[storeKey])
		msgPtr := (*C.SidereonHasMt1Message)(resolved[msgKey])
		return callStatus(func() uint32 {
			return uint32(C.sidereon_ssr_store_ingest_has_mt1_with_report(storePtr, msgPtr, &cWeekTow, &out))
		})
	})
	runtime.KeepAlive(s)
	runtime.KeepAlive(message)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_has_ingestion_report_free(out) })
		}
		return nil, err
	}
	return newHASIngestionReport(out)
}

func (r *HASIngestionReport) Close() error {
	if r == nil || r.handle == nil {
		return nil
	}
	return r.handle.close()
}

func (r *HASIngestionReport) HasRefusals() (bool, error) {
	if r == nil || r.handle == nil {
		return false, ErrClosed
	}
	var hasRefusals C.bool
	err := r.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_has_ingestion_report_has_refusals((*C.SidereonHasIngestionReport)(pointer), &hasRefusals))
		})
	})
	runtime.KeepAlive(r)
	return bool(hasRefusals), err
}

func (r *HASIngestionReport) CodeRecords() ([]HASCodeBiasIngestionRecord, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	var result []HASCodeBiasIngestionRecord
	err := r.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonHasIngestionReport)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_has_ingestion_report_code_records(handle, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("HAS ingestion code records", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonHasCodeBiasIngestionRecord{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonHasCodeBiasIngestionRecord, count)
			var ptr *C.SidereonHasCodeBiasIngestionRecord
			if count > 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_has_ingestion_report_code_records(handle, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("HAS ingestion code records", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]HASCodeBiasIngestionRecord, n)
			for i := 0; i < n; i++ {
				result[i] = hasCodeIngestionFromC(rows[i])
			}
		})
		return opErr
	})
	runtime.KeepAlive(r)
	return result, err
}

func (r *HASIngestionReport) PhaseRecords() ([]HASPhaseBiasIngestionRecord, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	var result []HASPhaseBiasIngestionRecord
	err := r.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonHasIngestionReport)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_has_ingestion_report_phase_records(handle, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("HAS ingestion phase records", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonHasPhaseBiasIngestionRecord{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonHasPhaseBiasIngestionRecord, count)
			var ptr *C.SidereonHasPhaseBiasIngestionRecord
			if count > 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_has_ingestion_report_phase_records(handle, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("HAS ingestion phase records", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]HASPhaseBiasIngestionRecord, n)
			for i := 0; i < n; i++ {
				result[i] = hasPhaseIngestionFromC(rows[i])
			}
		})
		return opErr
	})
	runtime.KeepAlive(r)
	return result, err
}
