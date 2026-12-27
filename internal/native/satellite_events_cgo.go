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

// SatelliteEventReport owns a native SidereonSatelliteEventReport handle.
type SatelliteEventReport struct {
	_      noCopy
	handle *surfaceHandle
}

// SatelliteTimeline owns a native SidereonSatelliteTimeline handle.
type SatelliteTimeline struct {
	_      noCopy
	handle *surfaceHandle
}

// SatelliteEvent owns a native SidereonSatelliteEvent handle.
type SatelliteEvent struct {
	_      noCopy
	handle *surfaceHandle
}

func newSatelliteEventReport(pointer *C.SidereonSatelliteEventReport) (*SatelliteEventReport, error) {
	if pointer == nil {
		return nil, errNilNativeHandle
	}
	handle, err := newSurfaceHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_satellite_event_report_free((*C.SidereonSatelliteEventReport)(value))
	})
	if err != nil {
		return nil, err
	}
	return &SatelliteEventReport{handle: handle}, nil
}

func newSatelliteTimeline(pointer *C.SidereonSatelliteTimeline) (*SatelliteTimeline, error) {
	if pointer == nil {
		return nil, errNilNativeHandle
	}
	handle, err := newSurfaceHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_satellite_timeline_free((*C.SidereonSatelliteTimeline)(value))
	})
	if err != nil {
		return nil, err
	}
	return &SatelliteTimeline{handle: handle}, nil
}

func newSatelliteEvent(pointer *C.SidereonSatelliteEvent) (*SatelliteEvent, error) {
	if pointer == nil {
		return nil, errNilNativeHandle
	}
	handle, err := newSurfaceHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_satellite_event_free((*C.SidereonSatelliteEvent)(value))
	})
	if err != nil {
		return nil, err
	}
	return &SatelliteEvent{handle: handle}, nil
}

func satelliteSelectionFromC(raw C.SidereonSatelliteSelection) SatelliteSelection {
	return SatelliteSelection{
		Kind:   uint32(raw.kind),
		System: uint32(raw.system),
	}
}

func satelliteSelectionToC(sel SatelliteSelection, alloc *cRtkAlloc) (C.SidereonSatelliteSelection, error) {
	out := C.SidereonSatelliteSelection{
		kind:   C.uint32_t(sel.Kind),
		system: C.uint32_t(sel.System),
	}
	if sel.Kind == SatelliteSelectionKindSatellitesValue && len(sel.Satellites) != 0 {
		count, err := checkedNativeSize(len(sel.Satellites))
		if err != nil {
			return out, err
		}
		bytes, err := checkedNativeAllocationSize(len(sel.Satellites), unsafe.Sizeof(C.SidereonSatelliteToken{}))
		if err != nil {
			return out, err
		}
		mem, err := alloc.malloc(bytes, "satellite selection tokens")
		if err != nil {
			return out, err
		}
		rows := unsafe.Slice((*C.SidereonSatelliteToken)(mem), len(sel.Satellites))
		for i, sat := range sel.Satellites {
			tok, err := tokenToC(sat)
			if err != nil {
				return out, err
			}
			rows[i] = tok
		}
		out.satellites = &rows[0]
		out.satellite_count = count
	}
	return out, nil
}

func gapFitOptionsFromC(raw C.SidereonGapFitOptions) (GapFitOptions, error) {
	minSide, err := sizeTToInt(raw.min_side_samples, "gap fit min_side_samples")
	if err != nil {
		return GapFitOptions{}, err
	}
	fit, err := orbitFitOptionsV2FromC(raw.fit)
	if err != nil {
		return GapFitOptions{}, err
	}
	return GapFitOptions{
		SideS:          float64(raw.side_s),
		MinSideSamples: minSide,
		MaxGapS:        float64(raw.max_gap_s),
		BoundM:         float64(raw.bound_m),
		UseCustomFit:   bool(raw.use_custom_fit),
		Fit:            fit,
		PermissiveUT1:  bool(raw.permissive_ut1),
	}, nil
}

func gapFitOptionsToC(opts GapFitOptions, env *C.SidereonStatePropagationEnvironment) (C.SidereonGapFitOptions, error) {
	minSide, err := checkedNativeSize(opts.MinSideSamples)
	if err != nil {
		return C.SidereonGapFitOptions{}, err
	}
	out := C.sidereon_gap_fit_options_default()
	out.side_s = C.double(opts.SideS)
	out.min_side_samples = minSide
	out.max_gap_s = C.double(opts.MaxGapS)
	out.bound_m = C.double(opts.BoundM)
	out.use_custom_fit = C.bool(opts.UseCustomFit)
	if opts.UseCustomFit {
		cFit, err := cOrbitFitOptionsV2(opts.Fit)
		if err != nil {
			return C.SidereonGapFitOptions{}, err
		}
		out.fit = cFit
		out.environment = env
	} else {
		out.environment = nil
	}
	out.permissive_ut1 = C.bool(opts.PermissiveUT1)
	return out, nil
}

// gapFitOptionsV2ToC builds gap-fit options whose custom orbit fit carries
// Fit.GeometryThresholds. It is used only when UseCustomFit is true and
// Fit.GeometryThresholds is non-nil; C refuses thresholds that are not finite
// and positive.
func gapFitOptionsV2ToC(opts GapFitOptions, env *C.SidereonStatePropagationEnvironment) (C.SidereonGapFitOptionsV2, error) {
	minSide, err := checkedNativeSize(opts.MinSideSamples)
	if err != nil {
		return C.SidereonGapFitOptionsV2{}, err
	}
	out := C.sidereon_gap_fit_options_v2_default()
	out.side_s = C.double(opts.SideS)
	out.min_side_samples = minSide
	out.max_gap_s = C.double(opts.MaxGapS)
	out.bound_m = C.double(opts.BoundM)
	out.use_custom_fit = C.bool(opts.UseCustomFit)
	if opts.UseCustomFit {
		cFit, err := cOrbitFitOptionsV3(opts.Fit)
		if err != nil {
			return C.SidereonGapFitOptionsV2{}, err
		}
		out.fit = cFit
		out.environment = env
	} else {
		out.environment = nil
	}
	out.permissive_ut1 = C.bool(opts.PermissiveUT1)
	return out, nil
}

// sp3OrbitEventsUseGeometryThresholds reports whether the options set
// geometry thresholds on an active custom gap fit. Only then is the call
// routed to the entry point that takes them; every other configuration keeps
// the call and the result it had before.
func sp3OrbitEventsUseGeometryThresholds(options *SP3OrbitEventOptions) bool {
	return options != nil && options.EnableGapFit && options.GapFit.UseCustomFit && options.GapFit.Fit.GeometryThresholds != nil
}

func clockJumpOptionsToC(opts ClockJumpOptions, alloc *cRtkAlloc) (C.SidereonClockJumpOptions, error) {
	minDiff, err := checkedNativeSize(opts.MinDifferences)
	if err != nil {
		return C.SidereonClockJumpOptions{}, err
	}
	sel, err := satelliteSelectionToC(opts.Satellites, alloc)
	if err != nil {
		return C.SidereonClockJumpOptions{}, err
	}
	out := C.sidereon_clock_jump_options_default()
	out.satellites = sel
	out.threshold_sigmas = C.double(opts.ThresholdSigmas)
	out.min_step_s = C.double(opts.MinStepS)
	out.min_differences = minDiff
	out.gap_factor = C.double(opts.GapFactor)
	return out, nil
}

func broadcastEventOptionsToC(opts BroadcastEventOptions, alloc *cRtkAlloc) (C.SidereonBroadcastEventOptions, error) {
	sel, err := satelliteSelectionToC(opts.Satellites, alloc)
	if err != nil {
		return C.SidereonBroadcastEventOptions{}, err
	}
	out := C.sidereon_broadcast_event_options_default()
	out.satellites = sel
	out.orbit_step_bound_m = C.double(opts.OrbitStepBoundM)
	out.clock_step_bound_s = C.double(opts.ClockStepBoundS)
	out.max_extrapolation_s = C.double(opts.MaxExtrapolationS)
	return out, nil
}

func eventSizeFromC(raw C.SidereonEventSize) EventSize {
	return EventSize{
		Kind:  uint32(raw.kind),
		Value: float64(raw.value),
	}
}

func eventEvidenceFromC(raw C.SidereonEventEvidence) (EventEvidence, error) {
	records, err := sizeTToInt(raw.records, "event evidence records")
	if err != nil {
		return EventEvidence{}, err
	}
	samples, err := sizeTToInt(raw.samples, "event evidence samples")
	if err != nil {
		return EventEvidence{}, err
	}
	return EventEvidence{
		Kind:               uint32(raw.kind),
		Records:            records,
		Samples:            samples,
		Health:             uint32(raw.health),
		SeparationM:        float64(raw.separation_m),
		BoundM:             float64(raw.bound_m),
		ResidualM:          float64(raw.residual_m),
		ToleranceM:         float64(raw.tolerance_m),
		RMS3DM:             float64(raw.rms_3d_m),
		ToeOffsetS:         float64(raw.toe_offset_s),
		SemiMajorAxisStepM: float64(raw.semi_major_axis_step_m),
		AlongTrackDeltaVMS: float64(raw.along_track_delta_v_m_s),
		StepS:              float64(raw.step_s),
		BoundS:             float64(raw.bound_s),
		NoiseS:             float64(raw.noise_s),
		ThresholdSigmas:    float64(raw.threshold_sigmas),
	}, nil
}

func eventSummaryFromC(raw C.SidereonSatelliteEventSummary) (SatelliteEventSummary, error) {
	evCount, err := sizeTToInt(raw.evidence_count, "satellite event evidence_count")
	if err != nil {
		return SatelliteEventSummary{}, err
	}
	return SatelliteEventSummary{
		Satellite:     satelliteTokenFromC(raw.satellite),
		Kind:          uint32(raw.kind),
		StartJ2000S:   float64(raw.start_j2000_s),
		HasEndJ2000S:  bool(raw.has_end_j2000_s),
		EndJ2000S:     float64(raw.end_j2000_s),
		Size:          eventSizeFromC(raw.size),
		EvidenceCount: evCount,
	}, nil
}

func timelineSummaryFromC(raw C.SidereonSatelliteTimelineSummary) (SatelliteTimelineSummary, error) {
	evCount, err := sizeTToInt(raw.event_count, "satellite timeline event_count")
	if err != nil {
		return SatelliteTimelineSummary{}, err
	}
	untestedCount, err := sizeTToInt(raw.untested_count, "satellite timeline untested_count")
	if err != nil {
		return SatelliteTimelineSummary{}, err
	}
	return SatelliteTimelineSummary{
		Satellite:     satelliteTokenFromC(raw.satellite),
		FirstJ2000S:   float64(raw.first_j2000_s),
		LastJ2000S:    float64(raw.last_j2000_s),
		EventCount:    evCount,
		UntestedCount: untestedCount,
	}, nil
}

func untestedIntervalFromC(raw C.SidereonUntestedInterval) UntestedInterval {
	return UntestedInterval{
		StartJ2000S: float64(raw.start_j2000_s),
		EndJ2000S:   float64(raw.end_j2000_s),
		Reason:      uint32(raw.reason),
	}
}

func eventFreeArcFromC(raw C.SidereonEventFreeArc) EventFreeArc {
	return EventFreeArc{
		Satellite:   satelliteTokenFromC(raw.satellite),
		StartJ2000S: float64(raw.start_j2000_s),
		EndJ2000S:   float64(raw.end_j2000_s),
		DurationS:   float64(raw.duration_s),
	}
}

func postEventSeedFromC(raw C.SidereonPostEventSeed) PostEventSeed {
	return PostEventSeed{
		Satellite:          satelliteTokenFromC(raw.satellite),
		EpochJ2000S:        float64(raw.epoch_j2000_s),
		PositionECEFM:      [3]float64{float64(raw.position_ecef_m[0]), float64(raw.position_ecef_m[1]), float64(raw.position_ecef_m[2])},
		VelocityECEFMS:     [3]float64{float64(raw.velocity_ecef_m_s[0]), float64(raw.velocity_ecef_m_s[1]), float64(raw.velocity_ecef_m_s[2])},
		ClockS:             float64(raw.clock_s),
		ClockDriftSS:       float64(raw.clock_drift_s_s),
		ToeJ2000S:          float64(raw.toe_j2000_s),
		TransmittedJ2000S:  float64(raw.transmitted_j2000_s),
		PostEventJ2000S:    float64(raw.post_event_j2000_s),
		HasIssueOfData:     bool(raw.has_issue_of_data),
		IssueOfDataIssue:   uint32(raw.issue_of_data_issue),
		IssueOfDataMessage: uint32(raw.issue_of_data_message),
		HasSVAccuracyM:     bool(raw.has_sv_accuracy_m),
		SVAccuracyM:        float64(raw.sv_accuracy_m),
		BroadcastHistoryS:  float64(raw.broadcast_history_s),
	}
}

func postEventSeedToC(seed PostEventSeed) (C.SidereonPostEventSeed, error) {
	sat, err := tokenToC(seed.Satellite)
	if err != nil {
		return C.SidereonPostEventSeed{}, err
	}
	return C.SidereonPostEventSeed{
		satellite:             sat,
		epoch_j2000_s:         C.double(seed.EpochJ2000S),
		position_ecef_m:       [3]C.double{C.double(seed.PositionECEFM[0]), C.double(seed.PositionECEFM[1]), C.double(seed.PositionECEFM[2])},
		velocity_ecef_m_s:     [3]C.double{C.double(seed.VelocityECEFMS[0]), C.double(seed.VelocityECEFMS[1]), C.double(seed.VelocityECEFMS[2])},
		clock_s:               C.double(seed.ClockS),
		clock_drift_s_s:       C.double(seed.ClockDriftSS),
		toe_j2000_s:           C.double(seed.ToeJ2000S),
		transmitted_j2000_s:   C.double(seed.TransmittedJ2000S),
		post_event_j2000_s:    C.double(seed.PostEventJ2000S),
		has_issue_of_data:     C.bool(seed.HasIssueOfData),
		issue_of_data_issue:   C.uint32_t(seed.IssueOfDataIssue),
		issue_of_data_message: C.uint32_t(seed.IssueOfDataMessage),
		has_sv_accuracy_m:     C.bool(seed.HasSVAccuracyM),
		sv_accuracy_m:         C.double(seed.SVAccuracyM),
		broadcast_history_s:   C.double(seed.BroadcastHistoryS),
	}, nil
}

// --- Option defaults ---

func DefaultSatelliteSelection() (SatelliteSelection, error) {
	return satelliteSelectionFromC(C.sidereon_satellite_selection_default()), nil
}

func DefaultGapFitOptions() (GapFitOptions, error) {
	return gapFitOptionsFromC(C.sidereon_gap_fit_options_default())
}

func DefaultSP3OrbitEventOptions() (SP3OrbitEventOptions, error) {
	raw := C.sidereon_sp3_orbit_event_options_default()
	gapFit, err := gapFitOptionsFromC(raw.gap_fit)
	if err != nil {
		return SP3OrbitEventOptions{}, err
	}
	return SP3OrbitEventOptions{
		Satellites:                   satelliteSelectionFromC(raw.satellites),
		HasProductDisagreementBoundM: bool(raw.has_product_disagreement_bound_m),
		ProductDisagreementBoundM:    float64(raw.product_disagreement_bound_m),
		HoldOutKind:                  uint8(raw.has_hold_out_tolerance_m),
		HoldOutToleranceM:            float64(raw.hold_out_tolerance_m),
		EnableGapFit:                 bool(raw.enable_gap_fit),
		GapFit:                       gapFit,
	}, nil
}

func DefaultClockJumpOptions() (ClockJumpOptions, error) {
	raw := C.sidereon_clock_jump_options_default()
	minDiff, err := sizeTToInt(raw.min_differences, "clock jump min_differences")
	if err != nil {
		return ClockJumpOptions{}, err
	}
	return ClockJumpOptions{
		Satellites:      satelliteSelectionFromC(raw.satellites),
		ThresholdSigmas: float64(raw.threshold_sigmas),
		MinStepS:        float64(raw.min_step_s),
		MinDifferences:  minDiff,
		GapFactor:       float64(raw.gap_factor),
	}, nil
}

func DefaultBroadcastEventOptions() (BroadcastEventOptions, error) {
	raw := C.sidereon_broadcast_event_options_default()
	return BroadcastEventOptions{
		Satellites:        satelliteSelectionFromC(raw.satellites),
		OrbitStepBoundM:   float64(raw.orbit_step_bound_m),
		ClockStepBoundS:   float64(raw.clock_step_bound_s),
		MaxExtrapolationS: float64(raw.max_extrapolation_s),
	}, nil
}

// --- Detectors ---

func sp3ProductHandles(products []*SP3) ([]*positioningHandle, error) {
	handles := make([]*positioningHandle, len(products))
	for i, sp3 := range products {
		if sp3 == nil || sp3.handle == nil {
			return nil, ErrClosed
		}
		handles[i] = sp3.handle
	}
	return handles, nil
}

func SP3OrbitEvents(products []*SP3, options *SP3OrbitEventOptions) (*SatelliteEventReport, error) {
	handles, err := sp3ProductHandles(products)
	if err != nil {
		return nil, err
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	var orbitTolerance *C.SidereonSp3OrbitResidualTolerance
	if options != nil {
		if orbitTolerance, err = sp3OrbitTolerance(options.OrbitTolerance, alloc); err != nil {
			return nil, err
		}
	}
	withThresholds := orbitTolerance != nil || sp3OrbitEventsUseGeometryThresholds(options)
	invoke := func(pointers []unsafe.Pointer, rawEnv *C.SidereonStatePropagationEnvironment) (*SatelliteEventReport, error) {
		var pins runtime.Pinner
		defer pins.Unpin()
		var cOptsPtr *C.SidereonSp3OrbitEventOptions
		var cOpts C.SidereonSp3OrbitEventOptions
		var cOptsV2Ptr *C.SidereonSp3OrbitEventOptionsV2
		var cOptsV2 C.SidereonSp3OrbitEventOptionsV2
		if options != nil {
			sel, selErr := satelliteSelectionToC(options.Satellites, alloc)
			if selErr != nil {
				return nil, selErr
			}
			var gapEnv *C.SidereonStatePropagationEnvironment
			if options.EnableGapFit && options.GapFit.UseCustomFit && rawEnv != nil {
				pins.Pin(rawEnv)
				gapEnv = rawEnv
			}
			if withThresholds {
				cOptsV2 = C.sidereon_sp3_orbit_event_options_v2_default()
				cOptsV2.satellites = sel
				cOptsV2.has_product_disagreement_bound_m = C.bool(options.HasProductDisagreementBoundM)
				cOptsV2.product_disagreement_bound_m = C.double(options.ProductDisagreementBoundM)
				cOptsV2.has_hold_out_tolerance_m = C.uint8_t(options.HoldOutKind)
				cOptsV2.hold_out_tolerance_m = C.double(options.HoldOutToleranceM)
				cOptsV2.enable_gap_fit = C.bool(options.EnableGapFit)
				gapFit, gapErr := gapFitOptionsV2ToC(options.GapFit, gapEnv)
				if gapErr != nil {
					return nil, gapErr
				}
				cOptsV2.gap_fit = gapFit
				cOptsV2Ptr = &cOptsV2
			} else {
				cOpts = C.sidereon_sp3_orbit_event_options_default()
				cOpts.satellites = sel
				cOpts.has_product_disagreement_bound_m = C.bool(options.HasProductDisagreementBoundM)
				cOpts.product_disagreement_bound_m = C.double(options.ProductDisagreementBoundM)
				cOpts.has_hold_out_tolerance_m = C.uint8_t(options.HoldOutKind)
				cOpts.hold_out_tolerance_m = C.double(options.HoldOutToleranceM)
				cOpts.enable_gap_fit = C.bool(options.EnableGapFit)
				if options.EnableGapFit {
					gapFit, gapErr := gapFitOptionsToC(options.GapFit, gapEnv)
					if gapErr != nil {
						return nil, gapErr
					}
					cOpts.gap_fit = gapFit
				}
				cOptsPtr = &cOpts
			}
		}
		var rawPtrs []*C.SidereonSp3
		var ptrBase **C.SidereonSp3
		if len(handles) != 0 {
			rawPtrs = make([]*C.SidereonSp3, len(handles))
			for i := range handles {
				rawPtrs[i] = (*C.SidereonSp3)(pointers[i])
			}
			ptrBase = &rawPtrs[0]
		}
		var out *C.SidereonSatelliteEventReport
		callErr := callStatus(func() uint32 {
			if orbitTolerance != nil {
				return uint32(C.sidereon_sp3_orbit_events_v3(ptrBase, C.size_t(len(rawPtrs)), cOptsV2Ptr, orbitTolerance, &out))
			}
			if cOptsV2Ptr != nil {
				return uint32(C.sidereon_sp3_orbit_events_v2(ptrBase, C.size_t(len(rawPtrs)), cOptsV2Ptr, &out))
			}
			return uint32(C.sidereon_sp3_orbit_events(ptrBase, C.size_t(len(rawPtrs)), cOptsPtr, &out))
		})
		runtime.KeepAlive(rawPtrs)
		runtime.KeepAlive(cOpts)
		runtime.KeepAlive(cOptsV2)
		if callErr != nil {
			if out != nil {
				withCThread(func() { C.sidereon_satellite_event_report_free(out) })
			}
			return nil, callErr
		}
		return newSatelliteEventReport(out)
	}
	if options != nil && options.EnableGapFit && options.GapFit.UseCustomFit {
		report, callErr := withPropagationEnvironment(handles, options.GapFit.Environment, invoke)
		runtime.KeepAlive(products)
		return report, callErr
	}
	report, callErr := withOrbitHandles(handles, func(pointers []unsafe.Pointer) (*SatelliteEventReport, error) {
		return invoke(pointers, nil)
	})
	runtime.KeepAlive(products)
	return report, callErr
}

func SP3ClockEvents(products []*SP3, options *ClockJumpOptions) (*SatelliteEventReport, error) {
	handles, err := sp3ProductHandles(products)
	if err != nil {
		return nil, err
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	var cOptsPtr *C.SidereonClockJumpOptions
	var cOpts C.SidereonClockJumpOptions
	if options != nil {
		cOpts, err = clockJumpOptionsToC(*options, alloc)
		if err != nil {
			return nil, err
		}
		cOptsPtr = &cOpts
	}
	report, err := withOrbitHandles(handles, func(pointers []unsafe.Pointer) (*SatelliteEventReport, error) {
		var rawPtrs []*C.SidereonSp3
		var ptrBase **C.SidereonSp3
		if len(handles) != 0 {
			rawPtrs = make([]*C.SidereonSp3, len(handles))
			for i := range handles {
				rawPtrs[i] = (*C.SidereonSp3)(pointers[i])
			}
			ptrBase = &rawPtrs[0]
		}
		var out *C.SidereonSatelliteEventReport
		callErr := callStatus(func() uint32 {
			return uint32(C.sidereon_sp3_clock_events(ptrBase, C.size_t(len(rawPtrs)), cOptsPtr, &out))
		})
		runtime.KeepAlive(rawPtrs)
		runtime.KeepAlive(cOpts)
		if callErr != nil {
			if out != nil {
				withCThread(func() { C.sidereon_satellite_event_report_free(out) })
			}
			return nil, callErr
		}
		return newSatelliteEventReport(out)
	})
	runtime.KeepAlive(products)
	return report, err
}

func ClockSeriesJumps(satellite string, samples []ClockSample, options *ClockJumpOptions) (*SatelliteTimeline, error) {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	var cOptsPtr *C.SidereonClockJumpOptions
	var cOpts C.SidereonClockJumpOptions
	var err error
	if options != nil {
		cOpts, err = clockJumpOptionsToC(*options, alloc)
		if err != nil {
			return nil, err
		}
		cOptsPtr = &cOpts
	}
	var cSamples []C.SidereonClockSample
	var samplesPtr *C.SidereonClockSample
	if len(samples) != 0 {
		if _, err = checkedNativeAllocationSize(len(samples), unsafe.Sizeof(C.SidereonClockSample{})); err != nil {
			return nil, err
		}
		cSamples = make([]C.SidereonClockSample, len(samples))
		for i, s := range samples {
			cSamples[i] = C.SidereonClockSample{
				epoch_j2000_s: C.double(s.EpochJ2000S),
				clock_s:       C.double(s.ClockS),
			}
		}
		samplesPtr = &cSamples[0]
	}
	var out *C.SidereonSatelliteTimeline
	err = withToken(satellite, "satellite token", func(satC *C.char) uint32 {
		return uint32(C.sidereon_clock_series_jumps(satC, samplesPtr, C.size_t(len(cSamples)), cOptsPtr, &out))
	})
	runtime.KeepAlive(cSamples)
	runtime.KeepAlive(cOpts)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_satellite_timeline_free(out) })
		}
		return nil, err
	}
	return newSatelliteTimeline(out)
}

func BroadcastEvents(broadcast *BroadcastEphemeris, options *BroadcastEventOptions) (*SatelliteEventReport, error) {
	if broadcast == nil || broadcast.resource == nil {
		return nil, ErrClosed
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	var cOptsPtr *C.SidereonBroadcastEventOptions
	var cOpts C.SidereonBroadcastEventOptions
	var err error
	if options != nil {
		cOpts, err = broadcastEventOptionsToC(*options, alloc)
		if err != nil {
			return nil, err
		}
		cOptsPtr = &cOpts
	}
	var out *C.SidereonSatelliteEventReport
	err = broadcast.resource.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_broadcast_events((*C.SidereonBroadcastEphemeris)(pointer), cOptsPtr, &out))
		})
	})
	runtime.KeepAlive(broadcast)
	runtime.KeepAlive(cOpts)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_satellite_event_report_free(out) })
		}
		return nil, err
	}
	return newSatelliteEventReport(out)
}

// --- Report accessors and combination ---

func (r *SatelliteEventReport) Close() error {
	if r == nil || r.handle == nil {
		return nil
	}
	return r.handle.close()
}

func (r *SatelliteEventReport) TimeScale() (uint32, error) {
	if r == nil || r.handle == nil {
		return 0, ErrClosed
	}
	var ts C.uint32_t
	err := r.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_event_report_time_scale((*C.SidereonSatelliteEventReport)(pointer), &ts))
		})
	})
	runtime.KeepAlive(r)
	return uint32(ts), err
}

func (r *SatelliteEventReport) SatelliteCount() (int, error) {
	if r == nil || r.handle == nil {
		return 0, ErrClosed
	}
	var count C.size_t
	err := r.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_event_report_satellite_count((*C.SidereonSatelliteEventReport)(pointer), &count))
		})
	})
	runtime.KeepAlive(r)
	if err != nil {
		return 0, err
	}
	return checkedNativeCount(uint64(count))
}

func (r *SatelliteEventReport) Satellites() ([]string, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	var result []string
	err := r.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonSatelliteEventReport)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_event_report_satellites(handle, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("satellite event report satellites", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonSatelliteToken{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonSatelliteToken, count)
			var ptr *C.SidereonSatelliteToken
			if count > 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_event_report_satellites(handle, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("satellite event report satellites", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]string, n)
			for i := 0; i < n; i++ {
				result[i] = satelliteTokenFromC(rows[i])
			}
		})
		return opErr
	})
	runtime.KeepAlive(r)
	return result, err
}

func (r *SatelliteEventReport) TimelineSummary(satellite string) (SatelliteTimelineSummary, bool, error) {
	if r == nil || r.handle == nil {
		return SatelliteTimelineSummary{}, false, ErrClosed
	}
	var present C.bool
	var raw C.SidereonSatelliteTimelineSummary
	err := r.handle.read(func(pointer unsafe.Pointer) error {
		return withToken(satellite, "satellite token", func(satC *C.char) uint32 {
			return uint32(C.sidereon_satellite_event_report_timeline_summary((*C.SidereonSatelliteEventReport)(pointer), satC, &present, &raw))
		})
	})
	runtime.KeepAlive(r)
	if err != nil || !bool(present) {
		return SatelliteTimelineSummary{}, false, err
	}
	summary, err := timelineSummaryFromC(raw)
	return summary, true, err
}

func (r *SatelliteEventReport) Timeline(satellite string) (*SatelliteTimeline, bool, error) {
	if r == nil || r.handle == nil {
		return nil, false, ErrClosed
	}
	var present C.bool
	var out *C.SidereonSatelliteTimeline
	err := r.handle.read(func(pointer unsafe.Pointer) error {
		return withToken(satellite, "satellite token", func(satC *C.char) uint32 {
			return uint32(C.sidereon_satellite_event_report_timeline((*C.SidereonSatelliteEventReport)(pointer), satC, &present, &out))
		})
	})
	runtime.KeepAlive(r)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_satellite_timeline_free(out) })
		}
		return nil, false, err
	}
	if !bool(present) {
		if out != nil {
			withCThread(func() { C.sidereon_satellite_timeline_free(out) })
		}
		return nil, false, nil
	}
	tl, err := newSatelliteTimeline(out)
	return tl, true, err
}

func (r *SatelliteEventReport) EventCount() (int, error) {
	if r == nil || r.handle == nil {
		return 0, ErrClosed
	}
	var count C.size_t
	err := r.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_event_report_event_count((*C.SidereonSatelliteEventReport)(pointer), &count))
		})
	})
	runtime.KeepAlive(r)
	if err != nil {
		return 0, err
	}
	return checkedNativeCount(uint64(count))
}

func (r *SatelliteEventReport) Events() ([]SatelliteEventSummary, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	var result []SatelliteEventSummary
	err := r.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonSatelliteEventReport)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_event_report_events(handle, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("satellite event report events", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonSatelliteEventSummary{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonSatelliteEventSummary, count)
			var ptr *C.SidereonSatelliteEventSummary
			if count > 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_event_report_events(handle, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("satellite event report events", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]SatelliteEventSummary, n)
			for i := 0; i < n; i++ {
				row, convErr := eventSummaryFromC(rows[i])
				if convErr != nil {
					opErr = convErr
					return
				}
				result[i] = row
			}
		})
		return opErr
	})
	runtime.KeepAlive(r)
	return result, err
}

func (r *SatelliteEventReport) Event(flatIndex int) (*SatelliteEvent, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	if flatIndex < 0 {
		return nil, errNegativeIndex
	}
	var out *C.SidereonSatelliteEvent
	err := r.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_event_report_event((*C.SidereonSatelliteEventReport)(pointer), C.size_t(flatIndex), &out))
		})
	})
	runtime.KeepAlive(r)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_satellite_event_free(out) })
		}
		return nil, err
	}
	return newSatelliteEvent(out)
}

func (r *SatelliteEventReport) EventEvidence(flatIndex int) ([]EventEvidence, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	if flatIndex < 0 {
		return nil, errNegativeIndex
	}
	var result []EventEvidence
	err := r.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonSatelliteEventReport)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_event_report_event_evidence(handle, C.size_t(flatIndex), nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("satellite event report evidence", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonEventEvidence{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonEventEvidence, count)
			var ptr *C.SidereonEventEvidence
			if count > 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_event_report_event_evidence(handle, C.size_t(flatIndex), ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("satellite event report evidence", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]EventEvidence, n)
			for i := 0; i < n; i++ {
				row, convErr := eventEvidenceFromC(rows[i])
				if convErr != nil {
					opErr = convErr
					return
				}
				result[i] = row
			}
		})
		return opErr
	})
	runtime.KeepAlive(r)
	return result, err
}

func (r *SatelliteEventReport) EventFreeArcs(target uint32) ([]EventFreeArc, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	var result []EventFreeArc
	err := r.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonSatelliteEventReport)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_event_report_event_free_arcs(handle, C.uint32_t(target), nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("satellite event report free arcs", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonEventFreeArc{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonEventFreeArc, count)
			var ptr *C.SidereonEventFreeArc
			if count > 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_event_report_event_free_arcs(handle, C.uint32_t(target), ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("satellite event report free arcs", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]EventFreeArc, n)
			for i := 0; i < n; i++ {
				result[i] = eventFreeArcFromC(rows[i])
			}
		})
		return opErr
	})
	runtime.KeepAlive(r)
	return result, err
}

func (r *SatelliteEventReport) Combine(other *SatelliteEventReport) (*SatelliteEventReport, error) {
	if r == nil || r.handle == nil || other == nil || other.handle == nil {
		return nil, ErrClosed
	}
	firstKey := uintptr(unsafe.Pointer(r.handle))
	otherKey := uintptr(unsafe.Pointer(other.handle))
	targets := []lockTarget{
		{key: firstKey, lock: r.handle.read},
		{key: otherKey, lock: other.handle.read},
	}
	var out *C.SidereonSatelliteEventReport
	err := withDeduplicatedLocks(targets, func(resolved map[uintptr]unsafe.Pointer) error {
		firstPtr := (*C.SidereonSatelliteEventReport)(resolved[firstKey])
		otherPtr := (*C.SidereonSatelliteEventReport)(resolved[otherKey])
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_event_report_combine(firstPtr, otherPtr, &out))
		})
	})
	runtime.KeepAlive(r)
	runtime.KeepAlive(other)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_satellite_event_report_free(out) })
		}
		return nil, err
	}
	return newSatelliteEventReport(out)
}

// --- Timeline accessors ---

func (t *SatelliteTimeline) Close() error {
	if t == nil || t.handle == nil {
		return nil
	}
	return t.handle.close()
}

func (t *SatelliteTimeline) Summary() (SatelliteTimelineSummary, error) {
	if t == nil || t.handle == nil {
		return SatelliteTimelineSummary{}, ErrClosed
	}
	var raw C.SidereonSatelliteTimelineSummary
	err := t.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_timeline_summary((*C.SidereonSatelliteTimeline)(pointer), &raw))
		})
	})
	runtime.KeepAlive(t)
	if err != nil {
		return SatelliteTimelineSummary{}, err
	}
	return timelineSummaryFromC(raw)
}

func (t *SatelliteTimeline) Events() ([]SatelliteEventSummary, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	var result []SatelliteEventSummary
	err := t.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonSatelliteTimeline)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_timeline_events(handle, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("satellite timeline events", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonSatelliteEventSummary{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonSatelliteEventSummary, count)
			var ptr *C.SidereonSatelliteEventSummary
			if count > 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_timeline_events(handle, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("satellite timeline events", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]SatelliteEventSummary, n)
			for i := 0; i < n; i++ {
				row, convErr := eventSummaryFromC(rows[i])
				if convErr != nil {
					opErr = convErr
					return
				}
				result[i] = row
			}
		})
		return opErr
	})
	runtime.KeepAlive(t)
	return result, err
}

func (t *SatelliteTimeline) EventsOf(kind uint32) ([]SatelliteEventSummary, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	var result []SatelliteEventSummary
	err := t.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonSatelliteTimeline)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_timeline_events_of(handle, C.uint32_t(kind), nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("satellite timeline events_of", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonSatelliteEventSummary{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonSatelliteEventSummary, count)
			var ptr *C.SidereonSatelliteEventSummary
			if count > 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_timeline_events_of(handle, C.uint32_t(kind), ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("satellite timeline events_of", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]SatelliteEventSummary, n)
			for i := 0; i < n; i++ {
				row, convErr := eventSummaryFromC(rows[i])
				if convErr != nil {
					opErr = convErr
					return
				}
				result[i] = row
			}
		})
		return opErr
	})
	runtime.KeepAlive(t)
	return result, err
}

func (t *SatelliteTimeline) Event(index int) (*SatelliteEvent, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	if index < 0 {
		return nil, errNegativeIndex
	}
	var out *C.SidereonSatelliteEvent
	err := t.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_timeline_event((*C.SidereonSatelliteTimeline)(pointer), C.size_t(index), &out))
		})
	})
	runtime.KeepAlive(t)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_satellite_event_free(out) })
		}
		return nil, err
	}
	return newSatelliteEvent(out)
}

func (t *SatelliteTimeline) EventEvidence(index int) ([]EventEvidence, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	if index < 0 {
		return nil, errNegativeIndex
	}
	var result []EventEvidence
	err := t.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonSatelliteTimeline)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_timeline_event_evidence(handle, C.size_t(index), nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("satellite timeline event evidence", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonEventEvidence{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonEventEvidence, count)
			var ptr *C.SidereonEventEvidence
			if count > 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_timeline_event_evidence(handle, C.size_t(index), ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("satellite timeline event evidence", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]EventEvidence, n)
			for i := 0; i < n; i++ {
				row, convErr := eventEvidenceFromC(rows[i])
				if convErr != nil {
					opErr = convErr
					return
				}
				result[i] = row
			}
		})
		return opErr
	})
	runtime.KeepAlive(t)
	return result, err
}

func (t *SatelliteTimeline) Untested() ([]UntestedInterval, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	var result []UntestedInterval
	err := t.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonSatelliteTimeline)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_timeline_untested(handle, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("satellite timeline untested", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonUntestedInterval{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonUntestedInterval, count)
			var ptr *C.SidereonUntestedInterval
			if count > 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_timeline_untested(handle, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("satellite timeline untested", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]UntestedInterval, n)
			for i := 0; i < n; i++ {
				result[i] = untestedIntervalFromC(rows[i])
			}
		})
		return opErr
	})
	runtime.KeepAlive(t)
	return result, err
}

func (t *SatelliteTimeline) CleanHistoryAfterS(eventIndex int) (float64, bool, error) {
	if t == nil || t.handle == nil {
		return 0, false, ErrClosed
	}
	var present C.bool
	var history C.double
	err := t.handle.read(func(pointer unsafe.Pointer) error {
		if eventIndex < 0 {
			return nil
		}
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_timeline_clean_history_after_s((*C.SidereonSatelliteTimeline)(pointer), C.size_t(eventIndex), &present, &history))
		})
	})
	runtime.KeepAlive(t)
	return float64(history), bool(present), err
}

func (t *SatelliteTimeline) EventFreeArcs(target uint32) ([]EventFreeArc, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	var result []EventFreeArc
	err := t.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonSatelliteTimeline)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_timeline_event_free_arcs(handle, C.uint32_t(target), nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("satellite timeline free arcs", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonEventFreeArc{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonEventFreeArc, count)
			var ptr *C.SidereonEventFreeArc
			if count > 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_timeline_event_free_arcs(handle, C.uint32_t(target), ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("satellite timeline free arcs", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]EventFreeArc, n)
			for i := 0; i < n; i++ {
				result[i] = eventFreeArcFromC(rows[i])
			}
		})
		return opErr
	})
	runtime.KeepAlive(t)
	return result, err
}

// --- Event handle accessors ---

func (e *SatelliteEvent) Close() error {
	if e == nil || e.handle == nil {
		return nil
	}
	return e.handle.close()
}

func (e *SatelliteEvent) Summary() (SatelliteEventSummary, error) {
	if e == nil || e.handle == nil {
		return SatelliteEventSummary{}, ErrClosed
	}
	var raw C.SidereonSatelliteEventSummary
	err := e.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_event_summary((*C.SidereonSatelliteEvent)(pointer), &raw))
		})
	})
	runtime.KeepAlive(e)
	if err != nil {
		return SatelliteEventSummary{}, err
	}
	return eventSummaryFromC(raw)
}

func (e *SatelliteEvent) Size() (EventSize, error) {
	if e == nil || e.handle == nil {
		return EventSize{}, ErrClosed
	}
	var raw C.SidereonEventSize
	err := e.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_event_size((*C.SidereonSatelliteEvent)(pointer), &raw))
		})
	})
	runtime.KeepAlive(e)
	return eventSizeFromC(raw), err
}

func (e *SatelliteEvent) Evidence() ([]EventEvidence, error) {
	if e == nil || e.handle == nil {
		return nil, ErrClosed
	}
	var result []EventEvidence
	err := e.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonSatelliteEvent)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_event_evidence(handle, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, ce := validateNativeQuery("satellite event evidence", uint64(written), uint64(required))
			if ce != nil {
				opErr = ce
				return
			}
			if _, ce = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonEventEvidence{})); ce != nil {
				opErr = ce
				return
			}
			rows := make([]C.SidereonEventEvidence, count)
			var ptr *C.SidereonEventEvidence
			if count > 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_satellite_event_evidence(handle, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, ce := validateTwoPassCounts("satellite event evidence", count, count, uint64(written), uint64(required))
			if ce != nil {
				opErr = ce
				return
			}
			result = make([]EventEvidence, n)
			for i := 0; i < n; i++ {
				row, convErr := eventEvidenceFromC(rows[i])
				if convErr != nil {
					opErr = convErr
					return
				}
				result[i] = row
			}
		})
		return opErr
	})
	runtime.KeepAlive(e)
	return result, err
}

func (e *SatelliteEvent) SetBounds(startJ2000S float64, hasEndJ2000S bool, endJ2000S float64) error {
	if e == nil || e.handle == nil {
		return ErrClosed
	}
	err := e.handle.write(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_satellite_event_set_bounds((*C.SidereonSatelliteEvent)(pointer), C.double(startJ2000S), C.bool(hasEndJ2000S), C.double(endJ2000S)))
		})
	})
	runtime.KeepAlive(e)
	return err
}

// --- Post-event recovery seed ---

func PostEventBroadcastSeed(broadcast *BroadcastEphemeris, event *SatelliteEvent, epochJ2000S *float64, options *BroadcastEventOptions) (PostEventSeed, error) {
	if broadcast == nil || broadcast.resource == nil || event == nil || event.handle == nil {
		return PostEventSeed{}, ErrClosed
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	var cOptsPtr *C.SidereonBroadcastEventOptions
	var cOpts C.SidereonBroadcastEventOptions
	var err error
	if options != nil {
		cOpts, err = broadcastEventOptionsToC(*options, alloc)
		if err != nil {
			return PostEventSeed{}, err
		}
		cOptsPtr = &cOpts
	}
	var hasEpoch C.bool
	var epochVal C.double
	if epochJ2000S != nil {
		hasEpoch = true
		epochVal = C.double(*epochJ2000S)
	}
	bcastKey := uintptr(unsafe.Pointer(broadcast.resource))
	eventKey := uintptr(unsafe.Pointer(event.handle))
	targets := []lockTarget{
		{key: bcastKey, lock: broadcast.resource.with},
		{key: eventKey, lock: event.handle.read},
	}
	var raw C.SidereonPostEventSeed
	err = withDeduplicatedLocks(targets, func(resolved map[uintptr]unsafe.Pointer) error {
		bcastPtr := (*C.SidereonBroadcastEphemeris)(resolved[bcastKey])
		eventPtr := (*C.SidereonSatelliteEvent)(resolved[eventKey])
		return callStatus(func() uint32 {
			return uint32(C.sidereon_post_event_broadcast_seed(bcastPtr, eventPtr, hasEpoch, epochVal, cOptsPtr, &raw))
		})
	})
	runtime.KeepAlive(broadcast)
	runtime.KeepAlive(event)
	runtime.KeepAlive(cOpts)
	if err != nil {
		return PostEventSeed{}, err
	}
	return postEventSeedFromC(raw), nil
}

func PostEventSeedHistorySAt(seed PostEventSeed, epochJ2000S float64) (float64, error) {
	cSeed, err := postEventSeedToC(seed)
	if err != nil {
		return 0, err
	}
	var out C.double
	err = callStatus(func() uint32 {
		return uint32(C.sidereon_post_event_seed_history_s_at(&cSeed, C.double(epochJ2000S), &out))
	})
	runtime.KeepAlive(cSeed)
	return float64(out), err
}
