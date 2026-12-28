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

func geometryWindowLocked(value GeometrySeriesWindow) (C.SidereonGeometrySeriesWindow, error) {
	var window C.SidereonGeometrySeriesWindow
	err := statusErrorLocked(uint32(C.sidereon_geometry_series_window_init(C.double(value.StartJ2000S), C.double(value.EndJ2000S), C.uint64_t(value.StepS), &window)))
	if value.MaxSamples != 0 {
		window.max_samples = C.uint64_t(value.MaxSamples)
	}
	return window, err
}

// GeometrySeriesWindowInit returns a window with the engine's largest number of samples.
func GeometrySeriesWindowInit(startJ2000S, endJ2000S float64, stepS uint64) (GeometrySeriesWindow, error) {
	var window C.SidereonGeometrySeriesWindow
	err := withCThreadError(func() (err error) {
		window, err = geometryWindowLocked(GeometrySeriesWindow{StartJ2000S: startJ2000S, EndJ2000S: endJ2000S, StepS: stepS})
		return err
	})
	if err != nil {
		return GeometrySeriesWindow{}, err
	}
	return GeometrySeriesWindow{StartJ2000S: float64(window.start_j2000_s), EndJ2000S: float64(window.end_j2000_s), StepS: uint64(window.step_seconds), MaxSamples: uint64(window.max_samples)}, nil
}

// geometryLists holds the lists of a geometry call for C.
type geometryLists struct {
	satellites     **C.char
	satelliteCount C.size_t
	systems        *C.uint32_t
	systemCount    C.size_t
	receiver       *C.double
}

func geometryRows[T any](src EphemerisSourceRef, satellites []string, receiver [3]float64, systems []uint32, label string, call func(*C.SidereonEphemerisSourceRef, geometryLists, *T, C.size_t, *C.size_t, *C.size_t) C.enum_SidereonStatus) ([]T, error) {
	var alloc cRtkAlloc
	defer alloc.close()
	var rows []T
	err := withEphemerisSourceRef(src, nil, func(ref *C.SidereonEphemerisSourceRef, _ map[uintptr]unsafe.Pointer) error {
		lists, err := geometryListsToC(&alloc, satellites, receiver, systems)
		if err != nil {
			return err
		}
		return withCThreadError(func() (err error) {
			rows, err = copyRowsLocked(label, func(out *T, count C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return call(ref, lists, out, count, written, required)
			})
			return err
		})
	})
	return rows, err
}

func geometryListsToC(alloc *cRtkAlloc, satellites []string, receiver [3]float64, systems []uint32) (lists geometryLists, err error) {
	if lists.satellites, lists.satelliteCount, err = tokensToC(alloc, satellites, "satellite token"); err != nil {
		return lists, err
	}
	if lists.systems, lists.systemCount, err = codesToC(alloc, systems); err != nil {
		return lists, err
	}
	position, err := allocRows[C.double](alloc, 3, "receiver position")
	if err != nil {
		return lists, err
	}
	copy(position, doublesToC(receiver[:]))
	lists.receiver = &position[0]
	return lists, nil
}

func codesToC(alloc *cRtkAlloc, values []uint32) (*C.uint32_t, C.size_t, error) {
	rows, err := allocRows[C.uint32_t](alloc, len(values), "GNSS systems")
	if err != nil {
		return nil, 0, err
	}
	for i, value := range values {
		rows[i] = C.uint32_t(value)
	}
	return firstRow(rows), C.size_t(len(values)), nil
}

// windowRows is geometryRows for a series.
func windowRows[T any](src EphemerisSourceRef, satellites []string, receiver [3]float64, window GeometrySeriesWindow, systems []uint32, label string, call func(*C.SidereonEphemerisSourceRef, geometryLists, *C.SidereonGeometrySeriesWindow, *T, C.size_t, *C.size_t, *C.size_t) C.enum_SidereonStatus) ([]T, error) {
	var cWindow C.SidereonGeometrySeriesWindow
	err := withCThreadError(func() (err error) {
		cWindow, err = geometryWindowLocked(window)
		return err
	})
	if err != nil {
		return nil, err
	}
	return geometryRows(src, satellites, receiver, systems, label, func(ref *C.SidereonEphemerisSourceRef, lists geometryLists, out *T, count C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return call(ref, lists, &cWindow, out, count, written, required)
	})
}

// GeometryVisibleSatellites lists the satellites above the mask at one time.
func GeometryVisibleSatellites(src EphemerisSourceRef, satellites []string, receiver [3]float64, epochJ2000S, elevationMaskDeg float64, systems []uint32) ([]NativeGeometryVisible, error) {
	rows, err := geometryRows(src, satellites, receiver, systems, "visible satellites", func(ref *C.SidereonEphemerisSourceRef, l geometryLists, out *C.SidereonGeometryVisible, count C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_geometry_visible_with_source(ref, l.satellites, l.satelliteCount, l.receiver, C.double(epochJ2000S), C.double(elevationMaskDeg), l.systems, l.systemCount, out, count, written, required)
	})
	if err != nil {
		return nil, err
	}
	result := make([]NativeGeometryVisible, len(rows))
	for i, row := range rows {
		result[i] = NativeGeometryVisible{Satellite: tokenFromC(row.satellite), ElevationDeg: float64(row.elevation_deg), AzimuthDeg: float64(row.azimuth_deg)}
	}
	return result, nil
}

// GeometryVisibilitySeries counts the visible satellites at the times of a window.
func GeometryVisibilitySeries(src EphemerisSourceRef, satellites []string, receiver [3]float64, window GeometrySeriesWindow, elevationMaskDeg float64, systems []uint32) ([]NativeVisibilitySeriesPoint, error) {
	rows, err := windowRows(src, satellites, receiver, window, systems, "visibility series", func(ref *C.SidereonEphemerisSourceRef, l geometryLists, w *C.SidereonGeometrySeriesWindow, out *C.SidereonVisibilitySeriesPoint, count C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_geometry_visibility_series_with_source(ref, l.satellites, l.satelliteCount, l.receiver, w, C.double(elevationMaskDeg), l.systems, l.systemCount, out, count, written, required)
	})
	if err != nil {
		return nil, err
	}
	result := make([]NativeVisibilitySeriesPoint, len(rows))
	for i, row := range rows {
		if result[i].StepIndex, err = checkedNativeCount(uint64(row.step_index)); err != nil {
			return nil, err
		}
		if result[i].Visible, err = checkedNativeCount(uint64(row.n_visible)); err != nil {
			return nil, err
		}
	}
	return result, nil
}

// GeometryPasses finds the passes in a window from the sampled elevations.
func GeometryPasses(src EphemerisSourceRef, satellites []string, receiver [3]float64, window GeometrySeriesWindow, elevationMaskDeg float64, systems []uint32) ([]NativeVisibilityPass, error) {
	rows, err := windowRows(src, satellites, receiver, window, systems, "visibility passes", func(ref *C.SidereonEphemerisSourceRef, l geometryLists, w *C.SidereonGeometrySeriesWindow, out *C.SidereonVisibilityPass, count C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_geometry_passes_with_source(ref, l.satellites, l.satelliteCount, l.receiver, w, C.double(elevationMaskDeg), l.systems, l.systemCount, out, count, written, required)
	})
	if err != nil {
		return nil, err
	}
	result := make([]NativeVisibilityPass, len(rows))
	for i, row := range rows {
		result[i] = NativeVisibilityPass{Satellite: tokenFromC(row.satellite), PeakElevation: float64(row.peak_elevation_deg)}
		if result[i].RiseStepIndex, err = checkedNativeCount(uint64(row.rise_step_index)); err != nil {
			return nil, err
		}
		if result[i].SetStepIndex, err = checkedNativeCount(uint64(row.set_step_index)); err != nil {
			return nil, err
		}
		if result[i].PeakStepIndex, err = checkedNativeCount(uint64(row.peak_step_index)); err != nil {
			return nil, err
		}
	}
	return result, nil
}

// GeometryDopOptionsInit returns the engine's defaults.
func GeometryDopOptionsInit() (GeometryDopOptions, error) {
	var out C.SidereonGeometryDopOptions
	err := statusCall(func() C.enum_SidereonStatus { return C.sidereon_geometry_dop_options_init(&out) })
	return GeometryDopOptions{ElevationMaskDeg: float64(out.elevation_mask_deg), Weighting: uint32(out.weighting), LightTime: bool(out.light_time)}, err
}

func geometryDop(src EphemerisSourceRef, receiver [3]float64, options GeometryDopOptions, call func(*C.SidereonEphemerisSourceRef, *C.double, *C.SidereonGeometryDopOptions, **C.SidereonGeometryDopResult) C.enum_SidereonStatus) ([]GeometryDopPoint, error) {
	var alloc cRtkAlloc
	defer alloc.close()
	var points []GeometryDopPoint
	err := withEphemerisSourceRef(src, nil, func(ref *C.SidereonEphemerisSourceRef, _ map[uintptr]unsafe.Pointer) error {
		lists, err := geometryListsToC(&alloc, options.ScanSatellites, receiver, options.Systems)
		if err != nil {
			return err
		}
		memory, err := allocRows[C.SidereonGeometryDopOptions](&alloc, 1, "DOP options")
		if err != nil {
			return err
		}
		memory[0] = C.SidereonGeometryDopOptions{
			elevation_mask_deg: C.double(options.ElevationMaskDeg), weighting: C.uint32_t(options.Weighting), light_time: C.bool(options.LightTime),
			systems: lists.systems, systems_len: lists.systemCount,
			scan_satellites: lists.satellites, scan_satellite_count: lists.satelliteCount,
		}
		if memory[0].explicit_satellites, memory[0].explicit_satellite_count, err = tokensToC(&alloc, options.Satellites, "satellite token"); err != nil {
			return err
		}
		return withCThreadError(func() error {
			var result *C.SidereonGeometryDopResult
			if err := statusErrorLocked(uint32(call(ref, lists.receiver, &memory[0], &result))); err != nil {
				return err
			}
			if result == nil {
				return errNilNativeHandle
			}
			defer C.sidereon_geometry_dop_result_free(result)
			points, err = dopPointsLocked(result)
			return err
		})
	})
	return points, err
}

func dopPointsLocked(result *C.SidereonGeometryDopResult) ([]GeometryDopPoint, error) {
	rows, err := copyRowsLocked("DOP points", func(out *C.SidereonGeometryDopPoint, count C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_geometry_dop_result_points(result, out, count, written, required)
	})
	if err != nil {
		return nil, err
	}
	points := make([]GeometryDopPoint, len(rows))
	for i, row := range rows {
		index := C.size_t(i)
		if points[i].StepIndex, err = checkedNativeCount(uint64(row.step_index)); err != nil {
			return nil, err
		}
		points[i].DOP = rtklibDOPFromC(row.dop)
		tokens, err := copyRowsLocked("DOP satellites", func(out *C.SidereonSatelliteToken, count C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_geometry_dop_result_satellites(result, index, out, count, written, required)
		})
		if err != nil {
			return nil, err
		}
		points[i].Satellites = tokensFromC(tokens)
		clocks, err := copyRowsLocked("DOP system clocks", func(out *C.SidereonSppSystemTdop, count C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_geometry_dop_result_system_tdops(result, index, out, count, written, required)
		})
		if err != nil {
			return nil, err
		}
		for _, clock := range clocks {
			points[i].SystemTDOPs = append(points[i].SystemTDOPs, NativeSPPSystemTDOP{System: uint32(clock.system), TDOP: float64(clock.tdop)})
		}
	}
	return points, nil
}

// GeometryDopAt forms the DOP at one time.
func GeometryDopAt(src EphemerisSourceRef, receiver [3]float64, epochJ2000S float64, options GeometryDopOptions) ([]GeometryDopPoint, error) {
	return geometryDop(src, receiver, options, func(ref *C.SidereonEphemerisSourceRef, position *C.double, o *C.SidereonGeometryDopOptions, out **C.SidereonGeometryDopResult) C.enum_SidereonStatus {
		return C.sidereon_geometry_dop_at_epoch(ref, position, C.double(epochJ2000S), o, out)
	})
}

// GeometryDopSeries forms the DOP at the times of a window.
func GeometryDopSeries(src EphemerisSourceRef, receiver [3]float64, window GeometrySeriesWindow, options GeometryDopOptions) ([]GeometryDopPoint, error) {
	var cWindow C.SidereonGeometrySeriesWindow
	err := withCThreadError(func() (err error) {
		cWindow, err = geometryWindowLocked(window)
		return err
	})
	if err != nil {
		return nil, err
	}
	return geometryDop(src, receiver, options, func(ref *C.SidereonEphemerisSourceRef, position *C.double, o *C.SidereonGeometryDopOptions, out **C.SidereonGeometryDopResult) C.enum_SidereonStatus {
		return C.sidereon_geometry_dop_series(ref, position, &cWindow, o, out)
	})
}

func optionalDouble(value *float64) *C.double {
	if value == nil {
		return nil
	}
	out := C.double(*value)
	return &out
}

func vector3FromC(value [3]C.double) [3]float64 {
	return [3]float64{float64(value[0]), float64(value[1]), float64(value[2])}
}

func matrix9FromC(value [9]C.double) (out [9]float64) {
	for i := range out {
		out[i] = float64(value[i])
	}
	return out
}

// SagnacRange returns a distance with the first-order Earth rotation term.
func SagnacRange(satellite, receiver [3]float64, rotationRate, speedOfLight *float64) (float64, error) {
	from, to := vector3C(satellite), vector3C(receiver)
	var out C.double
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_sagnac_range_m(&from[0], &to[0], optionalDouble(rotationRate), optionalDouble(speedOfLight), &out)
	})
	return float64(out), err
}

// SagnacRotate turns a position into the Earth-fixed frame of the reception.
func SagnacRotate(position [3]float64, flightTimeS float64, rotationRate *float64) ([3]float64, error) {
	from := vector3C(position)
	var out [3]C.double
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_sagnac_rotate_ecef_m(&from[0], C.double(flightTimeS), optionalDouble(rotationRate), &out[0])
	})
	return vector3FromC(out), err
}

// SourceObservableStates evaluates one state per satellite. epochs has one time for each
// or, with shared, one for all.
func SourceObservableStates(src EphemerisSourceRef, satellites []string, epochs []float64, shared bool) ([]NativeObservableStateRow, error) {
	if !shared && len(satellites) != len(epochs) {
		return nil, errors.New("sidereon: satellite and epoch lengths differ")
	}
	var alloc cRtkAlloc
	defer alloc.close()
	n := len(satellites)
	positionCount, err := checkedNativeProduct(n, 3, "observable-state position")
	if err != nil {
		return nil, err
	}
	result := make([]NativeObservableStateRow, n)
	err = withEphemerisSourceRef(src, nil, func(ref *C.SidereonEphemerisSourceRef, _ map[uintptr]unsafe.Pointer) error {
		tokens, count, err := tokensToC(&alloc, satellites, "satellite token")
		if err != nil {
			return err
		}
		times := doublesToC(epochs)
		positions, clocks, hasClocks := make([]C.double, positionCount), make([]C.double, n), make([]C.bool, n)
		elements, statuses := make([]C.enum_SidereonObservableStateElementStatus, n), make([]C.enum_SidereonStatus, n)
		rowErrors, err := callObservableRows(func() uint32 {
			if shared {
				return uint32(C.sidereon_observable_states_at_shared_j2000_s_with_source(ref, tokens, count, times[0], firstRow(positions), firstRow(clocks), firstRow(hasClocks), firstRow(elements), firstRow(statuses)))
			}
			return uint32(C.sidereon_observable_states_at_j2000_s_with_source(ref, tokens, firstRow(times), count, firstRow(positions), firstRow(clocks), firstRow(hasClocks), firstRow(elements), firstRow(statuses)))
		}, n)
		if err != nil {
			return err
		}
		for i := range result {
			if err := validateObservableStateElementStatusValue(uint32(elements[i])); err != nil {
				return err
			}
			if err := validateObservableStateResultStatusValue(uint32(statuses[i])); err != nil {
				return err
			}
			result[i] = NativeObservableStateRow{
				Position: vector3FromC([3]C.double(positions[3*i : 3*i+3])),
				ClockS:   float64(clocks[i]), HasClock: bool(hasClocks[i]),
				ElementStatus: uint32(elements[i]), ResultStatus: uint32(statuses[i]),
			}
		}
		return attachObservableRowErrors(result, rowErrors)
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func ionexLockTarget(ionex *Ionex) ([]lockTarget, uintptr, error) {
	if ionex == nil {
		return nil, 0, nil
	}
	if ionex.handle == nil {
		return nil, 0, ErrClosed
	}
	key := uintptr(unsafe.Pointer(ionex.handle))
	return []lockTarget{{key: key, lock: ionex.handle.with}}, key, nil
}

func emissionOptionsToC(alloc *cRtkAlloc, options *NativeEmissionMediaOptions, ionex unsafe.Pointer) (*C.SidereonEmissionMediaOptionsV2, error) {
	if options == nil {
		return nil, nil
	}
	if options.IONEXPolicyEnabled && options.IONEX == nil {
		return nil, invalidArgument("emission-media IONEX policy requires an IONEX product")
	}
	memory, err := allocRows[C.SidereonEmissionMediaOptionsV2](alloc, 1, "emission-media options")
	if err != nil {
		return nil, err
	}
	memory[0] = cEmissionV2(*options, (*C.SidereonIonex)(ionex))
	return &memory[0], nil
}

// SourceEmissionMediaBatch evaluates satellites at their times of transmission with the
// delays of the atmosphere.
func SourceEmissionMediaBatch(src EphemerisSourceRef, satellites []string, epochs []float64, receiver [3]float64, options *NativeEmissionMediaOptions) ([]NativeEmissionMediaRow, error) {
	if len(satellites) != len(epochs) {
		return nil, errors.New("sidereon: satellites and epochs have different lengths")
	}
	var ionex *Ionex
	if options != nil {
		ionex = options.IONEX
	}
	targets, ionexKey, err := ionexLockTarget(ionex)
	if err != nil {
		return nil, err
	}
	var alloc cRtkAlloc
	defer alloc.close()
	n := len(satellites)
	positionCount, err := checkedNativeProduct(n, 3, "emission-media position")
	if err != nil {
		return nil, err
	}
	result := make([]NativeEmissionMediaRow, n)
	err = withEphemerisSourceRef(src, targets, func(ref *C.SidereonEphemerisSourceRef, resolved map[uintptr]unsafe.Pointer) error {
		opt, err := emissionOptionsToC(&alloc, options, resolved[ionexKey])
		if err != nil {
			return err
		}
		tokens, count, err := tokensToC(&alloc, satellites, "satellite token")
		if err != nil {
			return err
		}
		times, position := doublesToC(epochs), vector3C(receiver)
		positions, clocks, iono, tropo := make([]C.double, positionCount), make([]C.double, n), make([]C.double, n), make([]C.double, n)
		hasPosition, hasClock, hasIono, hasTropo := make([]C.bool, n), make([]C.bool, n), make([]C.bool, n), make([]C.bool, n)
		statuses, results := make([]C.enum_SidereonEmissionMediaStatus, n), make([]C.enum_SidereonStatus, n)
		rowErrors, err := callObservableRows(func() uint32 {
			return uint32(C.sidereon_emission_media_batch_with_source(ref, tokens, firstRow(times), count, &position[0], opt, firstRow(positions), firstRow(hasPosition), firstRow(clocks), firstRow(hasClock), firstRow(iono), firstRow(hasIono), firstRow(tropo), firstRow(hasTropo), firstRow(statuses), firstRow(results)))
		}, n)
		if err != nil {
			return err
		}
		for i := range result {
			if err := validateEmissionMediaStatusValue(uint32(statuses[i])); err != nil {
				return err
			}
			result[i] = NativeEmissionMediaRow{
				Position: vector3FromC([3]C.double(positions[3*i : 3*i+3])), HasPosition: bool(hasPosition[i]),
				ClockS: float64(clocks[i]), HasClock: bool(hasClock[i]),
				IonosphereSlantDelayM: float64(iono[i]), HasIonosphereSlantDelay: bool(hasIono[i]),
				TroposphereDelayM: float64(tropo[i]), HasTroposphereDelay: bool(hasTropo[i]),
				Status: uint32(statuses[i]), ResultStatus: uint32(results[i]),
			}
		}
		for i := range rowErrors {
			result[rowErrors[i].Index].Error = &rowErrors[i]
		}
		return nil
	})
	runtime.KeepAlive(ionex)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func mediaCorrectionsFromC(value C.SidereonAppliedMediaCorrections) NativeAppliedMediaCorrections {
	return NativeAppliedMediaCorrections{TroposphereM: float64(value.troposphere_m), IonosphereM: float64(value.ionosphere_m), TotalM: float64(value.total_m)}
}

// ObservableMediaCorrections evaluates the delays of the atmosphere for a direction.
func ObservableMediaCorrections(receiver Geodetic, elevationRad, azimuthRad, receiveJ2000S float64, options *NativeEmissionMediaOptions) (NativeAppliedMediaCorrections, error) {
	var ionex *Ionex
	if options != nil {
		ionex = options.IONEX
	}
	targets, ionexKey, err := ionexLockTarget(ionex)
	if err != nil {
		return NativeAppliedMediaCorrections{}, err
	}
	var alloc cRtkAlloc
	defer alloc.close()
	var out C.SidereonAppliedMediaCorrections
	err = withDeduplicatedLocks(targets, func(resolved map[uintptr]unsafe.Pointer) error {
		opt, err := emissionOptionsToC(&alloc, options, resolved[ionexKey])
		if err != nil {
			return err
		}
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_observable_media_corrections(cGeodetic(receiver), C.double(elevationRad), C.double(azimuthRad), C.double(receiveJ2000S), opt, &out)
		})
	})
	runtime.KeepAlive(ionex)
	return mediaCorrectionsFromC(out), err
}

func rangeRequestsToC(alloc *cRtkAlloc, requests []NativePredictRequest) (*C.SidereonRangePredictionRequest, C.size_t, error) {
	rows, err := allocRows[C.SidereonRangePredictionRequest](alloc, len(requests), "range requests")
	if err != nil {
		return nil, 0, err
	}
	for i, request := range requests {
		token, err := alloc.cstring(request.SatelliteID, "satellite token")
		if err != nil {
			return nil, 0, err
		}
		rows[i] = C.SidereonRangePredictionRequest{sat_id: token, receiver_ecef_m: vector3C(request.ReceiverECEF), t_rx_j2000_s: C.double(request.TRxJ2000S)}
	}
	return firstRow(rows), C.size_t(len(requests)), nil
}

func rangePredictionFromC(value C.SidereonRangePrediction) NativeRangePrediction {
	return NativeRangePrediction{
		GeometricRangeM: float64(value.geometric_range_m), HasSatelliteClock: bool(value.has_sat_clock_s), SatelliteClockS: float64(value.sat_clock_s),
		TransmitTimeJ2000S: float64(value.transmit_time_j2000_s), SatellitePositionECEF: vector3FromC(value.sat_pos_ecef_m),
	}
}

// SourcePredictRanges predicts the ranges of many requests.
func SourcePredictRanges(src EphemerisSourceRef, requests []NativePredictRequest, options *NativeObservablesOptions, extrapolate bool) ([]NativeRangePrediction, error) {
	var alloc cRtkAlloc
	defer alloc.close()
	values := make([]C.SidereonRangePrediction, len(requests))
	err := withEphemerisSourceRef(src, nil, func(ref *C.SidereonEphemerisSourceRef, _ map[uintptr]unsafe.Pointer) error {
		rows, count, err := rangeRequestsToC(&alloc, requests)
		if err != nil {
			return err
		}
		var opt *C.SidereonObservablesOptions
		if options != nil {
			value := cObservablesOptions(*options)
			opt = &value
		}
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_predict_ranges_with_source(ref, rows, count, opt, C.bool(extrapolate), firstRow(values))
		})
	})
	if err != nil {
		return nil, err
	}
	result := make([]NativeRangePrediction, len(values))
	for i, value := range values {
		result[i] = rangePredictionFromC(value)
	}
	return result, nil
}

// SourcePredictRangesWithMedia predicts ranges with the delays of the atmosphere.
func SourcePredictRangesWithMedia(src EphemerisSourceRef, requests []NativePredictRequest, options *NativeMediaPredictOptions, extrapolate bool) ([]MediaRangePrediction, error) {
	var ionex *Ionex
	if mediaOptionsNeedIONEX(options) {
		ionex = options.IONEX
	}
	targets, ionexKey, err := ionexLockTarget(ionex)
	if err != nil {
		return nil, err
	}
	var alloc cRtkAlloc
	defer alloc.close()
	values := make([]C.SidereonMediaRangePrediction, len(requests))
	err = withEphemerisSourceRef(src, targets, func(ref *C.SidereonEphemerisSourceRef, resolved map[uintptr]unsafe.Pointer) error {
		rows, count, err := rangeRequestsToC(&alloc, requests)
		if err != nil {
			return err
		}
		return withNativeMediaPredictOptionsC(options, (*C.SidereonIonex)(resolved[ionexKey]), func(opt *C.SidereonMediaPredictOptionsV1) error {
			return statusCall(func() C.enum_SidereonStatus {
				return C.sidereon_predict_ranges_with_media(ref, rows, count, opt, C.bool(extrapolate), firstRow(values))
			})
		})
	})
	runtime.KeepAlive(ionex)
	if err != nil {
		return nil, err
	}
	result := make([]MediaRangePrediction, len(values))
	for i, value := range values {
		result[i] = MediaRangePrediction{Prediction: rangePredictionFromC(value.prediction), RangeM: float64(value.range_m), Media: mediaCorrectionsFromC(value.media)}
	}
	return result, nil
}

// SourcePseudorangeTransmitState places the transmission of a measured pseudorange.
func SourcePseudorangeTransmitState(src EphemerisSourceRef, satellite string, receiver [3]float64, receiveJ2000S, pseudorangeM float64, sagnac bool) (PseudorangeTransmitState, error) {
	var out C.SidereonPseudorangeTransmitState
	position := vector3C(receiver)
	err := withEphemerisSourceRef(src, nil, func(ref *C.SidereonEphemerisSourceRef, _ map[uintptr]unsafe.Pointer) error {
		return withToken(satellite, "satellite token", func(token *C.char) uint32 {
			return uint32(C.sidereon_pseudorange_transmit_state(ref, token, &position[0], C.double(receiveJ2000S), C.double(pseudorangeM), C.bool(sagnac), &out))
		})
	})
	if err != nil {
		return PseudorangeTransmitState{}, err
	}
	return PseudorangeTransmitState{
		ClockEpochJ2000S: float64(out.clock_epoch_j2000_s), TransmitTimeJ2000S: float64(out.transmit_time_j2000_s), SignalFlightTimeS: float64(out.signal_flight_time_s),
		TransmitOffsetUS: int64(out.transmit_offset_us), HasClock: bool(out.has_clock_s), ClockS: float64(out.clock_s),
		PositionECEFM: vector3FromC(out.position_ecef_m), VelocityMS: vector3FromC(out.velocity_m_s), GeometricRangeM: float64(out.geometric_range_m),
		LOSUnit: vector3FromC(out.los_unit), ElevationDeg: float64(out.elevation_deg), AzimuthDeg: float64(out.azimuth_deg),
	}, nil
}

func linesOfSightToC(los []LineOfSight) []C.SidereonLineOfSight {
	out := make([]C.SidereonLineOfSight, len(los))
	for i, value := range los {
		out[i] = C.SidereonLineOfSight{e_x: C.double(value.EX), e_y: C.double(value.EY), e_z: C.double(value.EZ)}
	}
	return out
}

func matrix9C(value [9]float64) (out [9]C.double) {
	for i := range out {
		out[i] = C.double(value[i])
	}
	return out
}

// DopFromDesignRows forms the DOP values of stated design rows.
func DopFromDesignRows(rows, weights []float64, dimension int, rotation [9]float64) (Dop, error) {
	cRows, cWeights, turn := doublesToC(rows), doublesToC(weights), matrix9C(rotation)
	var out C.SidereonDop
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_dop_from_design_rows(firstRow(cRows), firstRow(cWeights), C.size_t(len(weights)), C.size_t(dimension), &turn[0], &out)
	})
	return rtklibDOPFromC(out), err
}

// DopCofactorFromDesignRows forms the cofactor matrices of stated design rows.
func DopCofactorFromDesignRows(rows, weights []float64, dimension int, rotation [9]float64) (DopDesignCofactor, error) {
	cRows, cWeights, turn := doublesToC(rows), doublesToC(weights), matrix9C(rotation)
	var out C.SidereonDopDesignCofactor
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_dop_geometry_cofactor_from_design_rows(firstRow(cRows), firstRow(cWeights), C.size_t(len(weights)), C.size_t(dimension), &turn[0], &out)
	})
	if err != nil {
		return DopDesignCofactor{}, err
	}
	if out.state_dimension > 4 {
		return DopDesignCofactor{}, errors.New("sidereon: cofactor of more than four states")
	}
	size := int(out.state_dimension)
	result := DopDesignCofactor{State: make([]float64, size*size), Position: matrix9FromC(out.position), PositionRotated: matrix9FromC(out.position_rotated)}
	for i := range result.State {
		result.State[i] = float64(out.state[i])
	}
	return result, nil
}

// DopCofactor forms the cofactor matrices of a satellite geometry.
func DopCofactor(los []LineOfSight, weights []float64, receiver Geodetic, convention uint32) (DopGeometryCofactor, error) {
	lines, cWeights := linesOfSightToC(los), doublesToC(weights)
	var out C.SidereonDopGeometryCofactor
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_dop_geometry_cofactor(firstRow(lines), firstRow(cWeights), C.size_t(len(lines)), cGeodetic(receiver), C.uint32_t(convention), &out)
	})
	result := DopGeometryCofactor{PositionECEF: matrix9FromC(out.position_ecef), PositionENU: matrix9FromC(out.position_enu)}
	for i := range result.State {
		result.State[i] = float64(out.state[i])
	}
	return result, err
}

// DopPositionCovariance forms the position covariance of a satellite geometry, Earth-fixed
// and in east, north and up.
func DopPositionCovariance(los []LineOfSight, weights []float64, receiver Geodetic, varianceM2 float64) (ecef, enu [9]float64, err error) {
	lines, cWeights := linesOfSightToC(los), doublesToC(weights)
	var out C.SidereonDopPositionCovariance
	err = statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_dop_position_covariance(firstRow(lines), firstRow(cWeights), C.size_t(len(lines)), cGeodetic(receiver), C.double(varianceM2), &out)
	})
	return matrix9FromC(out.ecef_m2), matrix9FromC(out.enu_m2), err
}

// DopRotation returns the matrix from Earth-fixed axes to east, north and up.
func DopRotation(receiver Geodetic) ([9]float64, error) {
	var out [9]C.double
	err := statusCall(func() C.enum_SidereonStatus { return C.sidereon_dop_ecef_to_enu_rotation(cGeodetic(receiver), &out[0]) })
	return matrix9FromC(out), err
}

// DopRotateCovariance turns a position covariance into east, north and up.
func DopRotateCovariance(covariance [9]float64, receiver Geodetic) ([9]float64, error) {
	from := matrix9C(covariance)
	var out [9]C.double
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_dop_rotate_covariance_ecef_to_enu(&from[0], cGeodetic(receiver), &out[0])
	})
	return matrix9FromC(out), err
}

func errorEllipse2FromC(value C.SidereonErrorEllipse2) ErrorEllipse2 {
	return ErrorEllipse2{
		Confidence: float64(value.confidence), ChiSquareScale: float64(value.chi_square_scale),
		SemiMajor: float64(value.semi_major), SemiMinor: float64(value.semi_minor), OrientationRad: float64(value.orientation_rad),
	}
}

// DopHorizontalErrorEllipse forms the horizontal ellipse of a position covariance.
func DopHorizontalErrorEllipse(covarianceENU [9]float64, confidence float64) (ErrorEllipse2, error) {
	from := matrix9C(covarianceENU)
	var out C.SidereonErrorEllipse2
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_dop_horizontal_error_ellipse(&from[0], C.double(confidence), &out)
	})
	return errorEllipse2FromC(out), err
}

// DopErrorEllipse forms the horizontal ellipse of a satellite geometry.
func DopErrorEllipse(los []LineOfSight, weights []float64, receiver Geodetic, varianceM2, confidence float64) (ErrorEllipse2, error) {
	lines, cWeights := linesOfSightToC(los), doublesToC(weights)
	var out C.SidereonErrorEllipse2
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_dop_error_ellipse_from_geometry(firstRow(lines), firstRow(cWeights), C.size_t(len(lines)), cGeodetic(receiver), C.double(varianceM2), C.double(confidence), &out)
	})
	return errorEllipse2FromC(out), err
}
