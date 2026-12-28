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

func rtkReferenceChoiceToC(alloc *cRtkAlloc, choice RtkReferenceChoice) (satellite *C.char, references *C.SidereonRtkArcReferenceEntry, count C.size_t, err error) {
	if choice.Satellite != "" {
		if satellite, err = alloc.cstring(choice.Satellite, "RTK reference satellite ID"); err != nil {
			return nil, nil, 0, err
		}
	}
	references, count, err = copyRtkArcReferences(choice.PerSystem, alloc, "RTK per-system references")
	return satellite, references, count, err
}

func rtkReferenceSatellitesFromC(rows []C.SidereonRtkReferenceSatellite) []RtkArcReferenceEntry {
	out := make([]RtkArcReferenceEntry, len(rows))
	for i, row := range rows {
		out[i] = RtkArcReferenceEntry{System: uint32(row.system), SatelliteID: tokenFromC(row.sat_id)}
	}
	return out
}

func rtkResidualsFromC(rows []C.SidereonRtkResidual) ([]RtkResidual, error) {
	out := make([]RtkResidual, len(rows))
	for i, row := range rows {
		index, err := sizeTToInt(row.epoch_index, "RTK residual epoch index")
		if err != nil {
			return nil, err
		}
		out[i] = RtkResidual{
			EpochIndex: index, SatelliteID: tokenFromC(row.sat_id), ReferenceSatelliteID: tokenFromC(row.reference_sat_id), AmbiguityID: rtkIDFromC(row.ambiguity_id).Value,
			CodeM: float64(row.code_m), PhaseM: float64(row.phase_m), CodeSigmaM: float64(row.code_sigma_m), PhaseSigmaM: float64(row.phase_sigma_m),
			CodeNormalized: float64(row.code_normalized), PhaseNormalized: float64(row.phase_normalized),
		}
	}
	return out, nil
}

// RtkApplyElevationMask returns the satellites that each epoch keeps and those masked.
func RtkApplyElevationMask(baseECEFM [3]float64, epochs [][]RtkArcPositionEntry, maskDeg float64) (kept [][]string, masked []string, err error) {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	rows, err := allocRows[C.SidereonRtkPositionEpoch](alloc, len(epochs), "RTK position epochs")
	if err != nil {
		return nil, nil, err
	}
	for i, epoch := range epochs {
		if rows[i].positions, rows[i].position_count, err = copyRtkArcPositions(epoch, alloc, "RTK satellite positions"); err != nil {
			return nil, nil, err
		}
	}
	base := vector3C(baseECEFM)
	err = withCThreadError(func() error {
		var result *C.SidereonRtkElevationMaskResult
		if err := statusErrorLocked(uint32(C.sidereon_rtk_apply_elevation_mask(&base[0], firstRow(rows), C.size_t(len(rows)), C.double(maskDeg), &result))); err != nil {
			return err
		}
		defer C.sidereon_rtk_elevation_mask_result_free(result)
		var nativeCount C.size_t
		if err := statusErrorLocked(uint32(C.sidereon_rtk_elevation_mask_result_epoch_count(result, &nativeCount))); err != nil {
			return err
		}
		count, err := sizeTToInt(nativeCount, "RTK elevation mask epoch count")
		if err != nil {
			return err
		}
		kept = make([][]string, count)
		for i := range kept {
			if kept[i], err = copyNativeTokensLocked("RTK satellites above the mask", func(out *C.SidereonSatelliteToken, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_rtk_elevation_mask_result_kept_satellites(result, C.size_t(i), out, length, written, required)
			}); err != nil {
				return err
			}
		}
		masked, err = copyNativeTokensLocked("RTK satellites below the mask", func(out *C.SidereonSatelliteToken, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_rtk_elevation_mask_result_masked_satellites(result, out, length, written, required)
		})
		return err
	})
	if err != nil {
		return nil, nil, err
	}
	return kept, masked, nil
}

// RtkBaselineReferenceSatellites chooses the reference satellite of every constellation.
func RtkBaselineReferenceSatellites(baseECEFM [3]float64, epochs []RtkReferenceEpoch, choice RtkReferenceChoice) ([]RtkArcReferenceEntry, error) {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	rows, err := allocRows[C.SidereonRtkReferenceEpoch](alloc, len(epochs), "RTK reference epochs")
	if err != nil {
		return nil, err
	}
	for i, epoch := range epochs {
		if rows[i].satellites, rows[i].satellite_count, err = tokensToC(alloc, epoch.Satellites, "RTK common satellite"); err != nil {
			return nil, err
		}
		if rows[i].positions, rows[i].position_count, err = copyRtkArcPositions(epoch.Positions, alloc, "RTK satellite positions"); err != nil {
			return nil, err
		}
	}
	satellite, references, referenceCount, err := rtkReferenceChoiceToC(alloc, choice)
	if err != nil {
		return nil, err
	}
	base := vector3C(baseECEFM)
	var result []RtkArcReferenceEntry
	err = withCThreadError(func() error {
		found, err := copyRowsLocked("RTK reference satellites", func(out *C.SidereonRtkReferenceSatellite, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_rtk_baseline_reference_satellites(&base[0], firstRow(rows), C.size_t(len(rows)), C.uint32_t(choice.Mode), satellite, references, referenceCount, out, length, written, required)
		})
		result = rtkReferenceSatellitesFromC(found)
		return err
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func rtkObservationEpochsToC(alloc *cRtkAlloc, epochs []RtkObservationEpoch) ([]C.SidereonRtkObservationEpoch, error) {
	rows, err := allocRows[C.SidereonRtkObservationEpoch](alloc, len(epochs), "RTK observation epochs")
	if err != nil {
		return nil, err
	}
	for i, epoch := range epochs {
		if rows[i].base, rows[i].base_count, err = copyRtkArcObservations(epoch.Base, alloc); err != nil {
			return nil, err
		}
		if rows[i].rover, rows[i].rover_count, err = copyRtkArcObservations(epoch.Rover, alloc); err != nil {
			return nil, err
		}
	}
	return rows, nil
}

func rtkPreparedEpochs(epochs []RtkObservationEpoch, call func(*C.SidereonRtkObservationEpoch, C.size_t, **C.SidereonRtkPreparedEpochs) C.enum_SidereonStatus) (RtkPreparedEpochs, error) {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	rows, err := rtkObservationEpochsToC(alloc, epochs)
	if err != nil {
		return RtkPreparedEpochs{}, err
	}
	var result RtkPreparedEpochs
	err = withCThreadError(func() error {
		var prepared *C.SidereonRtkPreparedEpochs
		if err := statusErrorLocked(uint32(call(firstRow(rows), C.size_t(len(rows)), &prepared))); err != nil {
			return err
		}
		defer C.sidereon_rtk_prepared_epochs_free(prepared)
		var nativeCount C.size_t
		if err := statusErrorLocked(uint32(C.sidereon_rtk_prepared_epochs_epoch_count(prepared, &nativeCount))); err != nil {
			return err
		}
		count, err := sizeTToInt(nativeCount, "RTK prepared epoch count")
		if err != nil {
			return err
		}
		result.Base, result.Rover = make([][]RtkRinexArcObservation, count), make([][]RtkRinexArcObservation, count)
		for receiver, side := range [][][]RtkRinexArcObservation{result.Base, result.Rover} {
			for i := range side {
				if side[i], err = copyRtkRinexArcObservations("RTK prepared observations", func(out *C.SidereonRtkArcObservationOut, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
					return C.sidereon_rtk_prepared_epochs_observations(prepared, C.size_t(i), C.uint32_t(receiver), out, length, written, required)
				}); err != nil {
					return err
				}
			}
		}
		if result.DroppedSatellites, err = copyNativeTokensLocked("RTK dropped satellites", func(out *C.SidereonSatelliteToken, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_rtk_prepared_epochs_dropped_satellites(prepared, out, length, written, required)
		}); err != nil {
			return err
		}
		result.SplitArcs, err = copyRtkSplitArcs("RTK split arcs", func(out *C.SidereonRtkArcSplitArc, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_rtk_prepared_epochs_split_arcs(prepared, out, length, written, required)
		})
		return err
	})
	if err != nil {
		return RtkPreparedEpochs{}, err
	}
	return result, nil
}

// RtkSmoothBaselineCode smooths the code of base and rover with the phase.
func RtkSmoothBaselineCode(epochs []RtkObservationEpoch, hatchWindowCap int) (RtkPreparedEpochs, error) {
	window, err := checkedNativeSize(hatchWindowCap)
	if err != nil {
		return RtkPreparedEpochs{}, err
	}
	return rtkPreparedEpochs(epochs, func(rows *C.SidereonRtkObservationEpoch, count C.size_t, out **C.SidereonRtkPreparedEpochs) C.enum_SidereonStatus {
		return C.sidereon_rtk_smooth_baseline_code(rows, count, window, out)
	})
}

// RtkPrepareCycleSlips handles the cycle slips that the loss-of-lock indicators tell.
func RtkPrepareCycleSlips(epochs []RtkObservationEpoch, policy uint32) (RtkPreparedEpochs, error) {
	return rtkPreparedEpochs(epochs, func(rows *C.SidereonRtkObservationEpoch, count C.size_t, out **C.SidereonRtkPreparedEpochs) C.enum_SidereonStatus {
		return C.sidereon_rtk_prepare_cycle_slips(rows, count, C.uint32_t(policy), out)
	})
}

func rtkDualReceiverToC(alloc *cRtkAlloc, values []RtkDualReceiverObservation) (*C.SidereonRtkDualCycleSlipObservation, C.size_t, error) {
	rows, err := allocRows[C.SidereonRtkDualCycleSlipObservation](alloc, len(values), "RTK dual-frequency observations")
	if err != nil {
		return nil, 0, err
	}
	for i, value := range values {
		if rows[i].sat_id, err = alloc.cstring(value.SatelliteID, "RTK dual-frequency satellite ID"); err != nil {
			return nil, 0, err
		}
		if rows[i].observation, err = copyRtkDualObservation(value.Observation, alloc, "RTK dual-frequency"); err != nil {
			return nil, 0, err
		}
	}
	return firstRow(rows), C.size_t(len(rows)), nil
}

// RtkPrepareDualCycleSlips handles the cycle slips of dual-frequency observations.
func RtkPrepareDualCycleSlips(epochs []RtkDualObservationEpoch, policy uint32, options CycleSlipOptions) (RtkPreparedDualEpochs, error) {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	rows, err := allocRows[C.SidereonRtkDualObservationEpoch](alloc, len(epochs), "RTK dual-frequency epochs")
	if err != nil {
		return RtkPreparedDualEpochs{}, err
	}
	gaps := make([]*ExactEpoch, len(epochs))
	for i, epoch := range epochs {
		gaps[i] = epoch.GapEpoch
		if rows[i].epoch_sort_key, err = alloc.cstring(epoch.EpochSortKey, "RTK epoch sort key"); err != nil {
			return RtkPreparedDualEpochs{}, err
		}
		rows[i].has_gap_time_s, rows[i].gap_time_s = C.bool(epoch.HasGapTimeS), C.double(epoch.GapTimeS)
		if rows[i].base, rows[i].base_count, err = rtkDualReceiverToC(alloc, epoch.Base); err != nil {
			return RtkPreparedDualEpochs{}, err
		}
		if rows[i].rover, rows[i].rover_count, err = rtkDualReceiverToC(alloc, epoch.Rover); err != nil {
			return RtkPreparedDualEpochs{}, err
		}
	}
	config := C.SidereonRtkDualCycleSlipConfig{policy: C.uint32_t(policy), options: C.SidereonCycleSlipOptions{gf_threshold_m: C.double(options.GFThresholdM), mw_threshold_cycles: C.double(options.MWThresholdCycles), min_arc_gap_s: C.double(options.MinArcGapS)}}
	var result RtkPreparedDualEpochs
	err = withRtkExactEpochGroups([][]*ExactEpoch{gaps}, func(pointers [][]*C.SidereonExactEpoch) error {
		for i, pointer := range pointers[0] {
			rows[i].gap_epoch = pointer
		}
		return withCThreadError(func() error { return rtkPrepareDualLocked(rows, &config, &result) })
	})
	runtime.KeepAlive(epochs)
	if err != nil {
		return RtkPreparedDualEpochs{}, err
	}
	return result, nil
}

func rtkPrepareDualLocked(rows []C.SidereonRtkDualObservationEpoch, config *C.SidereonRtkDualCycleSlipConfig, result *RtkPreparedDualEpochs) error {
	var prepared *C.SidereonRtkPreparedDualEpochs
	if err := statusErrorLocked(uint32(C.sidereon_rtk_prepare_dual_cycle_slips(firstRow(rows), C.size_t(len(rows)), config, &prepared))); err != nil {
		return err
	}
	defer C.sidereon_rtk_prepared_dual_epochs_free(prepared)
	var nativeCount C.size_t
	if err := statusErrorLocked(uint32(C.sidereon_rtk_prepared_dual_epochs_epoch_count(prepared, &nativeCount))); err != nil {
		return err
	}
	count, err := sizeTToInt(nativeCount, "RTK prepared epoch count")
	if err != nil {
		return err
	}
	result.Base, result.Rover = make([][]RtkPreparedDualObservation, count), make([][]RtkPreparedDualObservation, count)
	for receiver, side := range [][][]RtkPreparedDualObservation{result.Base, result.Rover} {
		for i := range side {
			found, err := copyRowsLocked("RTK prepared dual-frequency observations", func(out *C.SidereonRtkDualCycleSlipObservationOut, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_rtk_prepared_dual_epochs_observations(prepared, C.size_t(i), C.uint32_t(receiver), out, length, written, required)
			})
			if err != nil {
				return err
			}
			side[i] = make([]RtkPreparedDualObservation, len(found))
			for j, row := range found {
				side[i][j] = RtkPreparedDualObservation{SatelliteID: tokenFromC(row.sat_id), Observation: dualObservationFromC(row.observation)}
			}
		}
	}
	if result.DroppedSatellites, err = copyNativeTokensLocked("RTK dropped satellites", func(out *C.SidereonSatelliteToken, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_rtk_prepared_dual_epochs_dropped_satellites(prepared, out, length, written, required)
	}); err != nil {
		return err
	}
	result.SplitArcs, err = copyRtkSplitArcs("RTK split arcs", func(out *C.SidereonRtkArcSplitArc, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_rtk_prepared_dual_epochs_split_arcs(prepared, out, length, written, required)
	})
	return err
}

// RtkDoubleDifferences forms the double differences of one epoch.
func RtkDoubleDifferences(epoch RtkObservationEpoch, choice RtkReferenceChoice, elevations []RtkSatelliteElevation) (RtkDoubleDifferenceSet, error) {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	base, baseCount, err := copyRtkArcObservations(epoch.Base, alloc)
	if err != nil {
		return RtkDoubleDifferenceSet{}, err
	}
	rover, roverCount, err := copyRtkArcObservations(epoch.Rover, alloc)
	if err != nil {
		return RtkDoubleDifferenceSet{}, err
	}
	satellite, references, referenceCount, err := rtkReferenceChoiceToC(alloc, choice)
	if err != nil {
		return RtkDoubleDifferenceSet{}, err
	}
	heights, err := allocRows[C.SidereonRtkSatelliteElevation](alloc, len(elevations), "RTK satellite elevations")
	if err != nil {
		return RtkDoubleDifferenceSet{}, err
	}
	for i, value := range elevations {
		if heights[i].sat_id, err = alloc.cstring(value.SatelliteID, "RTK elevation satellite ID"); err != nil {
			return RtkDoubleDifferenceSet{}, err
		}
		heights[i].elevation = C.double(value.Elevation)
	}
	var result RtkDoubleDifferenceSet
	err = withCThreadError(func() error {
		var set *C.SidereonRtkDoubleDifferences
		if err := statusErrorLocked(uint32(C.sidereon_rtk_double_differences(base, baseCount, rover, roverCount, C.uint32_t(choice.Mode), satellite, references, referenceCount, firstRow(heights), C.size_t(len(heights)), &set))); err != nil {
			return err
		}
		defer C.sidereon_rtk_double_differences_free(set)
		rows, err := copyRowsLocked("RTK double differences", func(out *C.SidereonRtkDoubleDifference, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_rtk_double_differences_rows(set, out, length, written, required)
		})
		if err != nil {
			return err
		}
		result.Rows = make([]RtkDoubleDifference, len(rows))
		for i, row := range rows {
			result.Rows[i] = RtkDoubleDifference{SatelliteID: tokenFromC(row.sat_id), ReferenceSatelliteID: tokenFromC(row.reference_sat_id), AmbiguityID: rtkIDFromC(row.ambiguity_id).Value, CodeM: float64(row.code_m), PhaseM: float64(row.phase_m)}
		}
		chosen, err := copyRowsLocked("RTK reference satellites", func(out *C.SidereonRtkReferenceSatellite, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_rtk_double_differences_references(set, out, length, written, required)
		})
		if err != nil {
			return err
		}
		result.References = rtkReferenceSatellitesFromC(chosen)
		result.DroppedSatellites, err = copyNativeTokensLocked("RTK dropped satellites", func(out *C.SidereonSatelliteToken, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_rtk_double_differences_dropped_satellites(set, out, length, written, required)
		})
		return err
	})
	if err != nil {
		return RtkDoubleDifferenceSet{}, err
	}
	return result, nil
}

// RtkFilter owns a baseline filter.
type RtkFilter struct {
	_      noCopy
	handle *surfaceHandle
}

func newRtkFilter(pointer *C.SidereonRtkFilter) (*RtkFilter, error) {
	if pointer == nil {
		return nil, errNilNativeHandle
	}
	handle, err := newSurfaceHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_rtk_filter_free((*C.SidereonRtkFilter)(value))
	})
	if err != nil {
		return nil, err
	}
	return &RtkFilter{handle: handle}, nil
}

func rtkFilterReferencesToC(alloc *cRtkAlloc, values []RtkFilterReference) ([]C.SidereonRtkFilterReference, error) {
	rows, err := allocRows[C.SidereonRtkFilterReference](alloc, len(values), "RTK filter references")
	if err != nil {
		return nil, err
	}
	for i, value := range values {
		rows[i].system = C.uint32_t(value.System)
		if rows[i].ambiguity_id, err = alloc.cstring(value.AmbiguityID, "RTK reference ambiguity ID"); err != nil {
			return nil, err
		}
	}
	return rows, nil
}

// NewRtkFilter creates a baseline filter before its first epoch.
func NewRtkFilter(references []RtkFilterReference, baselineM [3]float64, baselinePriorSigmaM, ambiguityPriorSigmaM float64) (*RtkFilter, error) {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	rows, err := rtkFilterReferencesToC(alloc, references)
	if err != nil {
		return nil, err
	}
	baseline := vector3C(baselineM)
	var out *C.SidereonRtkFilter
	if err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_rtk_filter_new(firstRow(rows), C.size_t(len(rows)), &baseline[0], C.double(baselinePriorSigmaM), C.double(ambiguityPriorSigmaM), &out)
	}); err != nil {
		return nil, err
	}
	return newRtkFilter(out)
}

// NewRtkFilterFromState creates a baseline filter that goes on from a state.
func NewRtkFilterFromState(state RtkFilterState) (*RtkFilter, error) {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	references, err := rtkFilterReferencesToC(alloc, state.References)
	if err != nil {
		return nil, err
	}
	entries := make([]RtkFloatMapEntry, len(state.Ambiguities))
	for i, value := range state.Ambiguities {
		entries[i] = RtkFloatMapEntry{ID: value.ID, Value: value.ValueM}
	}
	ambiguities, ambiguityCount, err := copyRtkFloatMapEntries(entries, alloc, "RTK filter ambiguities")
	if err != nil {
		return nil, err
	}
	information, err := allocRows[C.double](alloc, len(state.Information), "RTK filter information")
	if err != nil {
		return nil, err
	}
	for i, value := range state.Information {
		information[i] = C.double(value)
	}
	held, err := allocRows[C.SidereonRtkHeldAmbiguity](alloc, len(state.Held), "RTK held ambiguities")
	if err != nil {
		return nil, err
	}
	for i, value := range state.Held {
		held[i].cycles, held[i].has_value_m, held[i].value_m = C.int64_t(value.Cycles), C.bool(value.HasValueM), C.double(value.ValueM)
		if held[i].id, err = alloc.cstring(value.ID, "RTK held ambiguity ID"); err != nil {
			return nil, err
		}
	}
	epochs, err := checkedNativeSize(state.EpochCount)
	if err != nil {
		return nil, err
	}
	rows, err := allocRows[C.SidereonRtkFilterState](alloc, 1, "RTK filter state")
	if err != nil {
		return nil, err
	}
	rows[0] = C.SidereonRtkFilterState{
		version:    C.uint16_t(state.Version),
		references: firstRow(references), reference_count: C.size_t(len(references)), baseline_m: vector3C(state.BaselineM),
		ambiguities: ambiguities, ambiguity_count: ambiguityCount, information: firstRow(information), information_count: C.size_t(len(information)),
		ambiguity_prior_sigma_m: C.double(state.AmbiguityPriorSigmaM), epoch_count: epochs, fixed: firstRow(held), fixed_count: C.size_t(len(held)),
	}
	var out *C.SidereonRtkFilter
	if err := statusCall(func() C.enum_SidereonStatus { return C.sidereon_rtk_filter_from_state(&rows[0], &out) }); err != nil {
		return nil, err
	}
	return newRtkFilter(out)
}

// Close releases the filter.
func (f *RtkFilter) Close() error {
	if f == nil || f.handle == nil {
		return nil
	}
	return f.handle.close()
}

// State copies the state of the filter in full.
func (f *RtkFilter) State() (RtkFilterState, error) {
	if f == nil || f.handle == nil {
		return RtkFilterState{}, ErrClosed
	}
	var state RtkFilterState
	err := f.handle.read(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error { return rtkFilterStateLocked((*C.SidereonRtkFilter)(pointer), &state) })
	})
	if err != nil {
		return RtkFilterState{}, err
	}
	return state, nil
}

func rtkFilterStateLocked(filter *C.SidereonRtkFilter, state *RtkFilterState) error {
	var info C.SidereonRtkFilterStateInfo
	if err := statusErrorLocked(uint32(C.sidereon_rtk_filter_state(filter, &info))); err != nil {
		return err
	}
	epochs, err := sizeTToInt(info.epoch_count, "RTK filter epoch count")
	if err != nil {
		return err
	}
	state.Version = uint16(info.version)
	state.BaselineM, state.AmbiguityPriorSigmaM, state.EpochCount = vector3FromC(info.baseline_m), float64(info.ambiguity_prior_sigma_m), epochs
	references, err := copyRowsLocked("RTK filter references", func(out *C.SidereonRtkFilterReferenceOut, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_rtk_filter_references(filter, out, length, written, required)
	})
	if err != nil {
		return err
	}
	state.References = make([]RtkFilterReference, len(references))
	for i, row := range references {
		state.References[i] = RtkFilterReference{System: uint32(row.system), AmbiguityID: rtkIDFromC(row.ambiguity_id).Value}
	}
	if state.Ambiguities, err = copyRtkArcAmbiguities("RTK filter ambiguities", func(out *C.SidereonRtkAmbiguity, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_rtk_filter_ambiguities(filter, out, length, written, required)
	}); err != nil {
		return err
	}
	if state.Information, err = copyRtkFloatValues("RTK filter information", func(out *C.double, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_rtk_filter_information(filter, out, length, written, required)
	}); err != nil {
		return err
	}
	held, err := copyRowsLocked("RTK held ambiguities", func(out *C.SidereonRtkHeldAmbiguityOut, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_rtk_filter_held_ambiguities(filter, out, length, written, required)
	})
	if err != nil {
		return err
	}
	state.Held = make([]RtkHeldAmbiguity, len(held))
	for i, row := range held {
		state.Held[i] = RtkHeldAmbiguity{ID: rtkIDFromC(row.id).Value, Cycles: int64(row.cycles), HasValueM: bool(row.has_value_m), ValueM: float64(row.value_m)}
	}
	return nil
}

// RtkFilterUpdateConfigInit returns the engine's defaults for an update.
func RtkFilterUpdateConfigInit() (RtkFilterUpdateConfig, error) {
	var out C.SidereonRtkFilterUpdateConfig
	if err := statusCall(func() C.enum_SidereonStatus { return C.sidereon_rtk_filter_update_config_init(&out) }); err != nil {
		return RtkFilterUpdateConfig{}, err
	}
	options, err := rtkArcUpdateOptionsFromC(out.options)
	return RtkFilterUpdateConfig{
		BaseECEFM: vector3FromC(out.base_ecef_m), Options: options,
		Model: RtkMeasurementModel{CodeSigmaM: float64(out.model.code_sigma_m), PhaseSigmaM: float64(out.model.phase_sigma_m), Sagnac: bool(out.model.sagnac), Stochastic: uint32(out.model.stochastic), ElevationWeighting: bool(out.model.elevation_weighting)},
	}, err
}

// Update takes one epoch into the filter. After an error the filter has its former state.
func (f *RtkFilter) Update(epoch RtkEpoch, config RtkFilterUpdateConfig) (RtkFilterUpdate, error) {
	if f == nil || f.handle == nil {
		return RtkFilterUpdate{}, ErrClosed
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	cEpoch, err := copyRtkEpochs([]RtkEpoch{epoch}, alloc)
	if err != nil {
		return RtkFilterUpdate{}, err
	}
	rows, err := allocRows[C.SidereonRtkFilterUpdateConfig](alloc, 1, "RTK filter update configuration")
	if err != nil {
		return RtkFilterUpdate{}, err
	}
	cConfig := &rows[0]
	cConfig.base_ecef_m, cConfig.model = vector3C(config.BaseECEFM), rtkMeasurementModelToC(config.Model)
	if cConfig.wavelengths_m, cConfig.wavelength_count, err = copyRtkFloatMapEntries(config.Wavelengths, alloc, "RTK filter wavelengths"); err != nil {
		return RtkFilterUpdate{}, err
	}
	if cConfig.offsets_m, cConfig.offset_count, err = copyRtkFloatMapEntries(config.Offsets, alloc, "RTK filter offsets"); err != nil {
		return RtkFilterUpdate{}, err
	}
	if cConfig.options, err = copyRtkArcUpdateOptions(config.Options, alloc); err != nil {
		return RtkFilterUpdate{}, err
	}
	var result RtkFilterUpdate
	err = f.handle.write(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error {
			var update *C.SidereonRtkFilterUpdate
			if err := statusErrorLocked(uint32(C.sidereon_rtk_filter_update((*C.SidereonRtkFilter)(pointer), cEpoch, cConfig, &update))); err != nil {
				return err
			}
			defer C.sidereon_rtk_filter_update_free(update)
			return rtkFilterUpdateLocked(update, &result)
		})
	})
	if err != nil {
		return RtkFilterUpdate{}, err
	}
	return result, nil
}

func rtkFilterUpdateLocked(update *C.SidereonRtkFilterUpdate, result *RtkFilterUpdate) error {
	var info C.SidereonRtkFilterUpdateInfo
	if err := statusErrorLocked(uint32(C.sidereon_rtk_filter_update_info(update, &info))); err != nil {
		return err
	}
	geometry, err := geometryFromC(info.geometry_quality)
	if err != nil {
		return err
	}
	result.ReportedBaselineM, result.HasReportedAmbiguities = vector3FromC(info.reported_baseline_m), bool(info.has_reported_ambiguities)
	result.IntegerRatio, result.IntegerFixed, result.GeometryQuality = float64(info.integer_ratio), bool(info.integer_fixed), geometry
	if result.Ambiguities, err = copyRtkArcAmbiguities("RTK filter update ambiguities", func(out *C.SidereonRtkAmbiguity, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_rtk_filter_update_ambiguities(update, out, length, written, required)
	}); err != nil {
		return err
	}
	if result.NewlyFixedIDs, err = copyRtkIDs("RTK newly fixed ambiguities", func(out *C.SidereonRtkId, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_rtk_filter_update_newly_fixed(update, out, length, written, required)
	}); err != nil {
		return err
	}
	if result.FixedIDs, err = copyRtkIDs("RTK fixed ambiguities", func(out *C.SidereonRtkId, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_rtk_filter_update_fixed(update, out, length, written, required)
	}); err != nil {
		return err
	}
	rows, err := copyRowsLocked("RTK filter update residuals", func(out *C.SidereonRtkResidual, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_rtk_filter_update_residuals(update, out, length, written, required)
	})
	if err != nil {
		return err
	}
	if result.Residuals, err = rtkResidualsFromC(rows); err != nil || !bool(info.has_search) {
		return err
	}
	result.Search, err = rtkIntegerSearchLocked(update)
	return err
}

func rtkIntegerSearchLocked(update *C.SidereonRtkFilterUpdate) (*RtkIntegerSearch, error) {
	var value C.SidereonRtkIntegerSearch
	if err := statusErrorLocked(uint32(C.sidereon_rtk_filter_update_search(update, &value))); err != nil {
		return nil, err
	}
	candidates, err := sizeTToInt(value.integer_candidates, "RTK integer candidates")
	if err != nil {
		return nil, err
	}
	subsets, err := sizeTToInt(value.subsets_evaluated, "RTK integer subsets")
	if err != nil {
		return nil, err
	}
	search := &RtkIntegerSearch{
		Status: uint32(value.integer_status), HasRatio: bool(value.has_integer_ratio), Ratio: float64(value.integer_ratio),
		HasBestScore: bool(value.has_integer_best_score), BestScore: float64(value.integer_best_score),
		HasSecondBestScore: bool(value.has_integer_second_best_score), SecondBestScore: float64(value.integer_second_best_score),
		Candidates: candidates, PartialEnabled: bool(value.partial_enabled), PartialFixed: bool(value.partial_fixed),
		HasSubsetsEvaluated: bool(value.has_subsets_evaluated), SubsetsEvaluated: subsets,
	}
	for _, list := range []struct {
		free bool
		ids  *[]string
	}{{false, &search.FixedIDs}, {true, &search.FreeIDs}} {
		if *list.ids, err = copyRtkIDs("RTK integer search ambiguities", func(out *C.SidereonRtkId, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_rtk_filter_update_search_ids(update, C.bool(list.free), out, length, written, required)
		}); err != nil {
			return nil, err
		}
	}
	return search, nil
}

func rtkSolutionResiduals(handle *surfaceHandle, call func(unsafe.Pointer, *C.SidereonRtkResidual, C.size_t, *C.size_t, *C.size_t) C.enum_SidereonStatus) ([]RtkResidual, error) {
	var result []RtkResidual
	err := handle.read(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error {
			rows, err := copyRowsLocked("RTK residuals", func(out *C.SidereonRtkResidual, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return call(pointer, out, length, written, required)
			})
			if err != nil {
				return err
			}
			result, err = rtkResidualsFromC(rows)
			return err
		})
	})
	return result, err
}

func rtkSolutionMatrix(handle *surfaceHandle, call func(unsafe.Pointer, *C.double, C.size_t, *C.size_t, *C.size_t) C.enum_SidereonStatus) ([]float64, error) {
	var result []float64
	err := handle.read(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error {
			var err error
			result, err = copyRtkFloatValues("RTK covariance", func(out *C.double, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return call(pointer, out, length, written, required)
			})
			return err
		})
	})
	return result, err
}

// Residuals copies the residual rows of a float solution.
func (s *RtkFloatSolution) Residuals() ([]RtkResidual, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	return rtkSolutionResiduals(s.handle, func(pointer unsafe.Pointer, out *C.SidereonRtkResidual, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_rtk_float_solution_residuals((*C.SidereonRtkFloatSolution)(pointer), out, length, written, required)
	})
}

// BaselineCovariance copies the covariance of the baseline, row by row.
func (s *RtkFloatSolution) BaselineCovariance() ([]float64, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	return rtkSolutionMatrix(s.handle, func(pointer unsafe.Pointer, out *C.double, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_rtk_float_solution_baseline_covariance((*C.SidereonRtkFloatSolution)(pointer), out, length, written, required)
	})
}

// AmbiguityCovariance copies the covariance of the ambiguities or its inverse, row by row.
func (s *RtkFloatSolution) AmbiguityCovariance(inverse bool) ([]float64, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	return rtkSolutionMatrix(s.handle, func(pointer unsafe.Pointer, out *C.double, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_rtk_float_solution_ambiguity_covariance((*C.SidereonRtkFloatSolution)(pointer), C.bool(inverse), out, length, written, required)
	})
}

// FloatSolution copies the float solution that a fixed one started from.
func (s *RtkFixedSolution) FloatSolution() (*RtkFloatSolution, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	var out *C.SidereonRtkFloatSolution
	if err := s.handle.read(func(pointer unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_rtk_fixed_solution_float_solution((*C.SidereonRtkFixedSolution)(pointer), &out)
		})
	}); err != nil {
		return nil, err
	}
	return newRtkFloatSolution(out)
}

// Residuals copies the residual rows of a fixed solution.
func (s *RtkFixedSolution) Residuals() ([]RtkResidual, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	return rtkSolutionResiduals(s.handle, func(pointer unsafe.Pointer, out *C.SidereonRtkResidual, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_rtk_fixed_solution_residuals((*C.SidereonRtkFixedSolution)(pointer), out, length, written, required)
	})
}

// BaselineCovariance copies the covariance of the fixed baseline, row by row.
func (s *RtkFixedSolution) BaselineCovariance() ([]float64, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	return rtkSolutionMatrix(s.handle, func(pointer unsafe.Pointer, out *C.double, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_rtk_fixed_solution_baseline_covariance((*C.SidereonRtkFixedSolution)(pointer), out, length, written, required)
	})
}

// Validation tells what the check of the residuals did.
func (s *RtkFixedSolution) Validation() (RtkResidualValidation, error) {
	if s == nil || s.handle == nil {
		return RtkResidualValidation{}, ErrClosed
	}
	var result RtkResidualValidation
	err := s.handle.read(func(pointer unsafe.Pointer) error {
		solution := (*C.SidereonRtkFixedSolution)(pointer)
		return withCThreadError(func() error {
			var value C.SidereonRtkResidualValidation
			if err := statusErrorLocked(uint32(C.sidereon_rtk_fixed_solution_validation(solution, &value))); err != nil {
				return err
			}
			maximum, err := sizeTToInt(value.max_exclusions, "RTK residual exclusions")
			if err != nil {
				return err
			}
			result = RtkResidualValidation{Checked: bool(value.checked), ThresholdSigma: float64(value.threshold_sigma), MaxExclusions: maximum}
			rows, err := copyRowsLocked("RTK residual outliers", func(out *C.SidereonRtkResidualOutlier, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_rtk_fixed_solution_validation_exclusions(solution, out, length, written, required)
			})
			if err != nil {
				return err
			}
			result.Exclusions = make([]RtkResidualOutlier, len(rows))
			for i, row := range rows {
				index, err := sizeTToInt(row.epoch_index, "RTK outlier epoch index")
				if err != nil {
					return err
				}
				result.Exclusions[i] = RtkResidualOutlier{
					EpochIndex: index, SatelliteID: tokenFromC(row.sat_id), ReferenceSatelliteID: tokenFromC(row.reference_sat_id), AmbiguityID: rtkIDFromC(row.ambiguity_id).Value,
					IsPhase: bool(row.is_phase), ResidualM: float64(row.residual_m), SigmaM: float64(row.sigma_m), NormalizedResidual: float64(row.normalized_residual), ThresholdSigma: float64(row.threshold_sigma),
				}
			}
			result.ExcludedSatellites, err = copyNativeTokensLocked("RTK excluded satellites", func(out *C.SidereonSatelliteToken, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_rtk_fixed_solution_validation_excluded_satellites(solution, out, length, written, required)
			})
			return err
		})
	})
	if err != nil {
		return RtkResidualValidation{}, err
	}
	return result, nil
}

// AmbiguitySatellites copies the satellite of every ambiguity.
func (s *RtkFixedSolution) AmbiguitySatellites() ([]RtkAmbiguitySatellite, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	var result []RtkAmbiguitySatellite
	err := s.handle.read(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error {
			rows, err := copyRowsLocked("RTK ambiguity satellites", func(out *C.SidereonRtkAmbiguitySatelliteOut, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_rtk_fixed_solution_ambiguity_satellites((*C.SidereonRtkFixedSolution)(pointer), out, length, written, required)
			})
			result = make([]RtkAmbiguitySatellite, len(rows))
			for i, row := range rows {
				result[i] = RtkAmbiguitySatellite{ID: rtkIDFromC(row.id).Value, SatelliteID: tokenFromC(row.sat_id)}
			}
			return err
		})
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
