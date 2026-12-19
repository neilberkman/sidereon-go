//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
#include <stdlib.h>
*/
import "C"

import (
	"math"
	"runtime"
	"unsafe"
)

// ReceiverGrid owns a native SidereonReceiverGrid handle.
type ReceiverGrid struct {
	_      noCopy
	handle *surfaceHandle
}

// PredictionQualityReport owns a native SidereonPredictionQualityReport handle.
type PredictionQualityReport struct {
	_      noCopy
	handle *surfaceHandle
}

// PredictionContinuityReport owns a native SidereonPredictionContinuityReport handle.
type PredictionContinuityReport struct {
	_      noCopy
	handle *surfaceHandle
}

func newReceiverGrid(pointer *C.SidereonReceiverGrid) (*ReceiverGrid, error) {
	if pointer == nil {
		return nil, errNilNativeHandle
	}
	handle, err := newSurfaceHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_receiver_grid_free((*C.SidereonReceiverGrid)(value))
	})
	if err != nil {
		return nil, err
	}
	return &ReceiverGrid{handle: handle}, nil
}

func newPredictionQualityReport(pointer *C.SidereonPredictionQualityReport) (*PredictionQualityReport, error) {
	if pointer == nil {
		return nil, errNilNativeHandle
	}
	handle, err := newSurfaceHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_prediction_quality_report_free((*C.SidereonPredictionQualityReport)(value))
	})
	if err != nil {
		return nil, err
	}
	return &PredictionQualityReport{handle: handle}, nil
}

func newPredictionContinuityReport(pointer *C.SidereonPredictionContinuityReport) (*PredictionContinuityReport, error) {
	if pointer == nil {
		return nil, errNilNativeHandle
	}
	handle, err := newSurfaceHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_prediction_continuity_report_free((*C.SidereonPredictionContinuityReport)(value))
	})
	if err != nil {
		return nil, err
	}
	return &PredictionContinuityReport{handle: handle}, nil
}

func clampSizeToInt(n C.size_t) int {
	if uint64(n) > math.MaxInt {
		return math.MaxInt
	}
	return int(n)
}

func predictionSpanToC(v PredictionSpan) C.SidereonPredictionSpan {
	return C.SidereonPredictionSpan{
		start_j2000_s: C.double(v.StartJ2000S),
		end_j2000_s:   C.double(v.EndJ2000S),
		step_s:        C.double(v.StepS),
	}
}

func predictionSpanFromC(v C.SidereonPredictionSpan) PredictionSpan {
	return PredictionSpan{
		StartJ2000S: float64(v.start_j2000_s),
		EndJ2000S:   float64(v.end_j2000_s),
		StepS:       float64(v.step_s),
	}
}

func losErrorStatsFromC(v C.SidereonLineOfSightErrorStats) LineOfSightErrorStats {
	return LineOfSightErrorStats{
		Present:              bool(v.present),
		Count:                clampSizeToInt(v.count),
		RangeMaxAbsM:         float64(v.range_max_abs_m),
		RangeRMSM:            float64(v.range_rms_m),
		RangeRateMaxAbsMS:    float64(v.range_rate_max_abs_m_s),
		RangeRateRMSMS:       float64(v.range_rate_rms_m_s),
		CodePhaseMaxAbsChips: float64(v.code_phase_max_abs_chips),
		CodePhaseRMSChips:    float64(v.code_phase_rms_chips),
		DopplerMaxAbsHz:      float64(v.doppler_max_abs_hz),
		DopplerRMSHz:         float64(v.doppler_rms_hz),
	}
}

func predictionEpochQualityFromC(v C.SidereonPredictionEpochQuality) PredictionEpochQuality {
	return PredictionEpochQuality{
		EpochIndex:       clampSizeToInt(v.epoch_index),
		TJ2000S:          float64(v.t_j2000_s),
		Components:       orbitRTNComponentsFromC(v.components),
		Orbit3DM:         float64(v.orbit_3d_m),
		HasClockM:        bool(v.has_clock_m),
		ClockM:           float64(v.clock_m),
		HasClockRateMS:   bool(v.has_clock_rate_m_s),
		ClockRateMS:      float64(v.clock_rate_m_s),
		SISREOrbitM:      float64(v.sisre_orbit_m),
		HasSISREM:        bool(v.has_sisre_m),
		SISREM:           float64(v.sisre_m),
		LineOfSightOrbit: losErrorStatsFromC(v.line_of_sight_orbit),
		LineOfSight:      losErrorStatsFromC(v.line_of_sight),
	}
}

func satellitePredictionSummaryFromC(v C.SidereonSatellitePredictionSummary) SatellitePredictionSummary {
	return SatellitePredictionSummary{
		Satellite:        satelliteTokenFromC(v.satellite),
		HasOrbitRegime:   bool(v.has_orbit_regime),
		OrbitRegime:      OrbitRegime(v.orbit_regime),
		HasSISREWeights:  bool(v.has_sisre_weights),
		SISREWeights:     orbitSISREWeightsFromC(v.sisre_weights),
		EpochCount:       clampSizeToInt(v.epoch_count),
		Radial:           orbitErrorStatsFromC(v.radial),
		Transverse:       orbitErrorStatsFromC(v.transverse),
		Normal:           orbitErrorStatsFromC(v.normal),
		Orbit3D:          orbitErrorStatsFromC(v.orbit_3d),
		SISREOrbit:       orbitErrorStatsFromC(v.sisre_orbit),
		Clock:            orbitErrorStatsFromC(v.clock),
		SISRE:            orbitErrorStatsFromC(v.sisre),
		LineOfSightOrbit: losErrorStatsFromC(v.line_of_sight_orbit),
		LineOfSight:      losErrorStatsFromC(v.line_of_sight),
		Coverage: PredictionCoverage{
			Epochs:           clampSizeToInt(v.coverage.epochs),
			Scored:           clampSizeToInt(v.coverage.scored),
			Clocked:          clampSizeToInt(v.coverage.clocked),
			TruthMissing:     clampSizeToInt(v.coverage.truth_missing),
			PredictedMissing: clampSizeToInt(v.coverage.predicted_missing),
		},
	}
}

func predictionContinuityFromC(v C.SidereonPredictionContinuity) PredictionContinuity {
	return PredictionContinuity{
		Satellite:          satelliteTokenFromC(v.satellite),
		OverlapEpochs:      clampSizeToInt(v.overlap_epochs),
		HasOverlapStart:    bool(v.has_overlap_start),
		OverlapStartJ2000S: float64(v.overlap_start_j2000_s),
		HasOverlapEnd:      bool(v.has_overlap_end),
		OverlapEndJ2000S:   float64(v.overlap_end_j2000_s),
		HasOrbit3DMaxM:     bool(v.has_orbit_3d_max_m),
		Orbit3DMaxM:        float64(v.orbit_3d_max_m),
		HasClockMaxAbsM:    bool(v.has_clock_max_abs_m),
		ClockMaxAbsM:       float64(v.clock_max_abs_m),
		LineOfSightOrbit:   losErrorStatsFromC(v.line_of_sight_orbit),
		LineOfSight:        losErrorStatsFromC(v.line_of_sight),
	}
}

func predictionQualityOptionsFromC(v C.SidereonPredictionQualityOptions) PredictionQualityOptions {
	return PredictionQualityOptions{
		Triad:                 TriadVelocity(v.triad),
		VelocityHalfStepS:     float64(v.velocity_half_step_s),
		UseCustomSISREWeights: bool(v.use_custom_sisre_weights),
		SISREWeights:          orbitSISREWeightsFromC(v.sisre_weights),
		ClockDatum:            ClockDatum(v.clock_datum),
		ElevationMaskDeg:      float64(v.elevation_mask_deg),
		ChipRateHz:            float64(v.chip_rate_hz),
		CarrierHz:             float64(v.carrier_hz),
	}
}

func predictionQualityOptionsToC(v PredictionQualityOptions, gridPtr *C.SidereonReceiverGrid) C.SidereonPredictionQualityOptions {
	return C.SidereonPredictionQualityOptions{
		abi_version:              C.SIDEREON_PREDICTION_QUALITY_OPTIONS_ABI_VERSION,
		triad:                    C.uint32_t(v.Triad),
		velocity_half_step_s:     C.double(v.VelocityHalfStepS),
		use_custom_sisre_weights: C.bool(v.UseCustomSISREWeights),
		sisre_weights:            orbitSISREWeightsToC(v.SISREWeights),
		clock_datum:              C.uint32_t(v.ClockDatum),
		grid:                     gridPtr,
		elevation_mask_deg:       C.double(v.ElevationMaskDeg),
		chip_rate_hz:             C.double(v.ChipRateHz),
		carrier_hz:               C.double(v.CarrierHz),
	}
}

func PredictionSpanNew(startJ2000S, endJ2000S, stepS float64) (PredictionSpan, error) {
	var out C.SidereonPredictionSpan
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_prediction_span_new(C.double(startJ2000S), C.double(endJ2000S), C.double(stepS), &out))
	})
	if err != nil {
		return PredictionSpan{}, err
	}
	return predictionSpanFromC(out), nil
}

func PredictionSpanInstant(tJ2000S float64) (PredictionSpan, error) {
	var out C.SidereonPredictionSpan
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_prediction_span_instant(C.double(tJ2000S), &out))
	})
	if err != nil {
		return PredictionSpan{}, err
	}
	return predictionSpanFromC(out), nil
}

func PredictionSpanEpochs(span PredictionSpan) ([]float64, error) {
	cSpan := predictionSpanToC(span)
	var result []float64
	var opErr error
	withCThread(func() {
		var written, required C.size_t
		if opErr = statusErrorLocked(uint32(C.sidereon_prediction_span_epochs(cSpan, nil, 0, &written, &required))); opErr != nil {
			return
		}
		count, e := validateNativeQuery("prediction span epochs", uint64(written), uint64(required))
		if e != nil {
			opErr = e
			return
		}
		if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.double(0))); e != nil {
			opErr = e
			return
		}
		buf := make([]C.double, count)
		var ptr *C.double
		if count != 0 {
			ptr = &buf[0]
		}
		written, required = 0, 0
		if opErr = statusErrorLocked(uint32(C.sidereon_prediction_span_epochs(cSpan, ptr, C.size_t(count), &written, &required))); opErr != nil {
			return
		}
		n, e := validateTwoPassCounts("prediction span epochs", count, count, uint64(written), uint64(required))
		if e != nil {
			opErr = e
			return
		}
		result = make([]float64, n)
		for i := 0; i < n; i++ {
			result[i] = float64(buf[i])
		}
	})
	return result, opErr
}

func ReceiverGridDefault() (*ReceiverGrid, error) {
	var out *C.SidereonReceiverGrid
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_receiver_grid_default(&out))
	})
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_receiver_grid_free(out) })
		}
		return nil, err
	}
	return newReceiverGrid(out)
}

func ReceiverGridEqualArea(latitudeBands, longitudes int) (*ReceiverGrid, error) {
	if latitudeBands < 0 || longitudes < 0 {
		return nil, invalidArgument("receiver grid dimensions must be non-negative")
	}
	var out *C.SidereonReceiverGrid
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_receiver_grid_equal_area(C.size_t(latitudeBands), C.size_t(longitudes), &out))
	})
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_receiver_grid_free(out) })
		}
		return nil, err
	}
	return newReceiverGrid(out)
}

func ReceiverGridFromECEFM(positions [][3]float64) (*ReceiverGrid, error) {
	n := len(positions)
	total, err := checkedNativeProduct(n, 3, "receiver grid coordinates")
	if err != nil {
		return nil, err
	}
	if _, err := checkedNativeAllocationSize(total, unsafe.Sizeof(C.double(0))); err != nil {
		return nil, err
	}
	flat := make([]C.double, total)
	for i, pos := range positions {
		flat[i*3] = C.double(pos[0])
		flat[i*3+1] = C.double(pos[1])
		flat[i*3+2] = C.double(pos[2])
	}
	var ptr *C.double
	if total > 0 {
		ptr = &flat[0]
	}
	var out *C.SidereonReceiverGrid
	err = callStatus(func() uint32 {
		return uint32(C.sidereon_receiver_grid_from_ecef_m(ptr, C.size_t(n), &out))
	})
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_receiver_grid_free(out) })
		}
		return nil, err
	}
	return newReceiverGrid(out)
}

func (g *ReceiverGrid) Close() error {
	if g == nil || g.handle == nil {
		return nil
	}
	return g.handle.close()
}

func (g *ReceiverGrid) ReceiverCount() (int, error) {
	if g == nil || g.handle == nil {
		return 0, ErrClosed
	}
	var count C.size_t
	err := g.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_receiver_grid_receiver_count((*C.SidereonReceiverGrid)(pointer), &count))
		})
	})
	runtime.KeepAlive(g)
	if err != nil {
		return 0, err
	}
	return checkedNativeCount(uint64(count))
}

func (g *ReceiverGrid) PositionsECEFM() ([][3]float64, error) {
	if g == nil || g.handle == nil {
		return nil, ErrClosed
	}
	var result [][3]float64
	err := g.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonReceiverGrid)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_receiver_grid_positions_ecef_m(handle, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("receiver grid positions", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if count%3 != 0 {
				opErr = invalidArgument("receiver grid positions length is not a multiple of 3")
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.double(0))); e != nil {
				opErr = e
				return
			}
			buf := make([]C.double, count)
			var ptr *C.double
			if count != 0 {
				ptr = &buf[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_receiver_grid_positions_ecef_m(handle, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("receiver grid positions", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if n%3 != 0 {
				opErr = invalidArgument("receiver grid positions written count is not a multiple of 3")
				return
			}
			result = make([][3]float64, n/3)
			for i := range result {
				result[i] = [3]float64{float64(buf[i*3]), float64(buf[i*3+1]), float64(buf[i*3+2])}
			}
		})
		return opErr
	})
	runtime.KeepAlive(g)
	return result, err
}

func PredictionQualityOptionsDefault() (PredictionQualityOptions, error) {
	var out C.SidereonPredictionQualityOptions
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_prediction_quality_options_default(&out))
	})
	if err != nil {
		return PredictionQualityOptions{}, err
	}
	return predictionQualityOptionsFromC(out), nil
}

func PredictionQualityAssess(predicted, truth EphemerisSourceRef, satellites []string, span PredictionSpan, options *PredictionQualityOptions) (*PredictionQualityReport, error) {
	var extra []lockTarget
	var gridKey uintptr
	if options != nil && options.Grid != nil {
		if options.Grid.handle == nil {
			return nil, ErrClosed
		}
		gridKey = uintptr(unsafe.Pointer(options.Grid.handle))
		extra = append(extra, lockTarget{key: gridKey, lock: options.Grid.handle.read})
	}
	cSpan := predictionSpanToC(span)
	var out *C.SidereonPredictionQualityReport
	err := withEphemerisSourceRefPair(predicted, truth, extra, func(predRef, truthRef *C.SidereonEphemerisSourceRef, resolved map[uintptr]unsafe.Pointer) error {
		var cOpts C.SidereonPredictionQualityOptions
		var cOptsPtr *C.SidereonPredictionQualityOptions
		if options != nil {
			var gridPtr *C.SidereonReceiverGrid
			if gridKey != 0 {
				gridPtr = (*C.SidereonReceiverGrid)(resolved[gridKey])
			}
			cOpts = predictionQualityOptionsToC(*options, gridPtr)
			cOptsPtr = &cOpts
		}
		return withCStringArray(satellites, func(satPtrs **C.char, count C.size_t) error {
			return callStatus(func() uint32 {
				return uint32(C.sidereon_prediction_quality_assess(predRef, truthRef, satPtrs, count, cSpan, cOptsPtr, &out))
			})
		})
	})
	if options != nil {
		runtime.KeepAlive(options.Grid)
	}
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_prediction_quality_report_free(out) })
		}
		return nil, err
	}
	return newPredictionQualityReport(out)
}

func PredictionQualityContinuity(earlier, later EphemerisSourceRef, satellites []string, span PredictionSpan, options *PredictionQualityOptions) (*PredictionContinuityReport, error) {
	var extra []lockTarget
	var gridKey uintptr
	if options != nil && options.Grid != nil {
		if options.Grid.handle == nil {
			return nil, ErrClosed
		}
		gridKey = uintptr(unsafe.Pointer(options.Grid.handle))
		extra = append(extra, lockTarget{key: gridKey, lock: options.Grid.handle.read})
	}
	cSpan := predictionSpanToC(span)
	var out *C.SidereonPredictionContinuityReport
	err := withEphemerisSourceRefPair(earlier, later, extra, func(earlierRef, laterRef *C.SidereonEphemerisSourceRef, resolved map[uintptr]unsafe.Pointer) error {
		var cOpts C.SidereonPredictionQualityOptions
		var cOptsPtr *C.SidereonPredictionQualityOptions
		if options != nil {
			var gridPtr *C.SidereonReceiverGrid
			if gridKey != 0 {
				gridPtr = (*C.SidereonReceiverGrid)(resolved[gridKey])
			}
			cOpts = predictionQualityOptionsToC(*options, gridPtr)
			cOptsPtr = &cOpts
		}
		return withCStringArray(satellites, func(satPtrs **C.char, count C.size_t) error {
			return callStatus(func() uint32 {
				return uint32(C.sidereon_prediction_quality_continuity(earlierRef, laterRef, satPtrs, count, cSpan, cOptsPtr, &out))
			})
		})
	})
	if options != nil {
		runtime.KeepAlive(options.Grid)
	}
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_prediction_continuity_report_free(out) })
		}
		return nil, err
	}
	return newPredictionContinuityReport(out)
}

func (r *PredictionQualityReport) Close() error {
	if r == nil || r.handle == nil {
		return nil
	}
	return r.handle.close()
}

func (r *PredictionQualityReport) Epochs() ([]float64, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	var result []float64
	err := r.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonPredictionQualityReport)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_prediction_quality_report_epochs(handle, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("prediction quality report epochs", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.double(0))); e != nil {
				opErr = e
				return
			}
			buf := make([]C.double, count)
			var ptr *C.double
			if count != 0 {
				ptr = &buf[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_prediction_quality_report_epochs(handle, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("prediction quality report epochs", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]float64, n)
			for i := 0; i < n; i++ {
				result[i] = float64(buf[i])
			}
		})
		return opErr
	})
	runtime.KeepAlive(r)
	return result, err
}

func (r *PredictionQualityReport) SatelliteCount() (int, error) {
	if r == nil || r.handle == nil {
		return 0, ErrClosed
	}
	var count C.size_t
	err := r.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_prediction_quality_report_satellite_count((*C.SidereonPredictionQualityReport)(pointer), &count))
		})
	})
	runtime.KeepAlive(r)
	if err != nil {
		return 0, err
	}
	return checkedNativeCount(uint64(count))
}

func (r *PredictionQualityReport) SatelliteSummary(index int) (SatellitePredictionSummary, error) {
	if r == nil || r.handle == nil {
		return SatellitePredictionSummary{}, ErrClosed
	}
	if index < 0 {
		return SatellitePredictionSummary{}, errNegativeIndex
	}
	var out C.SidereonSatellitePredictionSummary
	err := r.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_prediction_quality_report_satellite_summary((*C.SidereonPredictionQualityReport)(pointer), C.size_t(index), &out))
		})
	})
	runtime.KeepAlive(r)
	if err != nil {
		return SatellitePredictionSummary{}, err
	}
	return satellitePredictionSummaryFromC(out), nil
}

func (r *PredictionQualityReport) SatelliteEpochs(index int) ([]PredictionEpochQuality, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	if index < 0 {
		return nil, errNegativeIndex
	}
	var result []PredictionEpochQuality
	err := r.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonPredictionQualityReport)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_prediction_quality_report_satellite_epochs(handle, C.size_t(index), nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("prediction quality satellite epochs", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonPredictionEpochQuality{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonPredictionEpochQuality, count)
			var ptr *C.SidereonPredictionEpochQuality
			if count != 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_prediction_quality_report_satellite_epochs(handle, C.size_t(index), ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("prediction quality satellite epochs", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]PredictionEpochQuality, n)
			for i := 0; i < n; i++ {
				result[i] = predictionEpochQualityFromC(rows[i])
			}
		})
		return opErr
	})
	runtime.KeepAlive(r)
	return result, err
}

func (r *PredictionContinuityReport) Close() error {
	if r == nil || r.handle == nil {
		return nil
	}
	return r.handle.close()
}

func (r *PredictionContinuityReport) Epochs() ([]float64, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	var result []float64
	err := r.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonPredictionContinuityReport)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_prediction_continuity_report_epochs(handle, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("prediction continuity report epochs", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.double(0))); e != nil {
				opErr = e
				return
			}
			buf := make([]C.double, count)
			var ptr *C.double
			if count != 0 {
				ptr = &buf[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_prediction_continuity_report_epochs(handle, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("prediction continuity report epochs", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]float64, n)
			for i := 0; i < n; i++ {
				result[i] = float64(buf[i])
			}
		})
		return opErr
	})
	runtime.KeepAlive(r)
	return result, err
}

func (r *PredictionContinuityReport) Satellites() ([]PredictionContinuity, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	var result []PredictionContinuity
	err := r.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonPredictionContinuityReport)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_prediction_continuity_report_satellites(handle, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("prediction continuity report satellites", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonPredictionContinuity{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonPredictionContinuity, count)
			var ptr *C.SidereonPredictionContinuity
			if count != 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_prediction_continuity_report_satellites(handle, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("prediction continuity report satellites", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]PredictionContinuity, n)
			for i := 0; i < n; i++ {
				result[i] = predictionContinuityFromC(rows[i])
			}
		})
		return opErr
	})
	runtime.KeepAlive(r)
	return result, err
}
