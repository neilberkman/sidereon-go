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

// EclipseSeasons owns a native SidereonEclipseSeasons handle.
type EclipseSeasons struct {
	_      noCopy
	handle *surfaceHandle
}

// GNSSTurnSeasons owns a native SidereonGnssTurnSeasons handle.
type GNSSTurnSeasons struct {
	_      noCopy
	handle *surfaceHandle
}

// ConstellationSeasons owns a native SidereonConstellationSeasons handle.
type ConstellationSeasons struct {
	_      noCopy
	handle *surfaceHandle
}

func newEclipseSeasons(pointer *C.SidereonEclipseSeasons) (*EclipseSeasons, error) {
	if pointer == nil {
		return nil, errNilNativeHandle
	}
	handle, err := newSurfaceHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_eclipse_seasons_free((*C.SidereonEclipseSeasons)(value))
	})
	if err != nil {
		return nil, err
	}
	return &EclipseSeasons{handle: handle}, nil
}

func newGNSSTurnSeasons(pointer *C.SidereonGnssTurnSeasons) (*GNSSTurnSeasons, error) {
	if pointer == nil {
		return nil, errNilNativeHandle
	}
	handle, err := newSurfaceHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_gnss_turn_seasons_free((*C.SidereonGnssTurnSeasons)(value))
	})
	if err != nil {
		return nil, err
	}
	return &GNSSTurnSeasons{handle: handle}, nil
}

func newConstellationSeasons(pointer *C.SidereonConstellationSeasons) (*ConstellationSeasons, error) {
	if pointer == nil {
		return nil, errNilNativeHandle
	}
	handle, err := newSurfaceHandle(unsafe.Pointer(pointer), func(value unsafe.Pointer) {
		C.sidereon_constellation_seasons_free((*C.SidereonConstellationSeasons)(value))
	})
	if err != nil {
		return nil, err
	}
	return &ConstellationSeasons{handle: handle}, nil
}

func seasonOptionsFromC(value C.SidereonSeasonOptions) SeasonOptions {
	return SeasonOptions{
		LimitKind:      uint32(value.limit_kind),
		LimitBetaRad:   float64(value.limit_beta_rad),
		EarthModel:     uint32(value.earth_model),
		HasScanStepS:   bool(value.has_scan_step_s),
		ScanStepS:      float64(value.scan_step_s),
		TimeToleranceS: float64(value.time_tolerance_s),
		ShadowPasses:   bool(value.shadow_passes),
		GMM3S2:         float64(value.gm_m3_s2),
	}
}

func seasonOptionsToC(value SeasonOptions) C.SidereonSeasonOptions {
	return C.SidereonSeasonOptions{
		abi_version:      C.SIDEREON_SEASON_OPTIONS_ABI_VERSION,
		limit_kind:       C.uint32_t(value.LimitKind),
		limit_beta_rad:   C.double(value.LimitBetaRad),
		earth_model:      C.uint32_t(value.EarthModel),
		has_scan_step_s:  C.bool(value.HasScanStepS),
		scan_step_s:      C.double(value.ScanStepS),
		time_tolerance_s: C.double(value.TimeToleranceS),
		shadow_passes:    C.bool(value.ShadowPasses),
		gm_m3_s2:         C.double(value.GMM3S2),
	}
}

func seasonSpanFromC(value C.SidereonSeasonSpan) SeasonSpan {
	return SeasonSpan{
		EntryS:           float64(value.entry_s),
		ExitS:            float64(value.exit_s),
		EntryInWindow:    bool(value.entry_in_window),
		ExitInWindow:     bool(value.exit_in_window),
		EntryBetaRad:     float64(value.entry_beta_rad),
		ExitBetaRad:      float64(value.exit_beta_rad),
		MinAbsBetaRad:    float64(value.min_abs_beta_rad),
		MinAbsBetaEpochS: float64(value.min_abs_beta_epoch_s),
		DurationS:        float64(value.duration_s),
	}
}

func shadowPassFromC(value C.SidereonShadowPass) ShadowPass {
	return ShadowPass{
		PenumbraEntryS: float64(value.penumbra_entry_s),
		PenumbraExitS:  float64(value.penumbra_exit_s),
		HasUmbra:       bool(value.has_umbra),
		UmbraEntryS:    float64(value.umbra_entry_s),
		UmbraExitS:     float64(value.umbra_exit_s),
		DeepestS:       float64(value.deepest_s),
		BetaRad:        float64(value.beta_rad),
		DurationS:      float64(value.duration_s),
		UmbraDurationS: float64(value.umbra_duration_s),
	}
}

func seasonGeometryFromC(value C.SidereonSeasonGeometry) SeasonGeometry {
	return SeasonGeometry{
		BetaRad:              float64(value.beta_rad),
		PenumbraFunctionRad:  float64(value.penumbra_function_rad),
		UmbraFunctionRad:     float64(value.umbra_function_rad),
		PenumbraClearanceRad: float64(value.penumbra_clearance_rad),
		UmbraClearanceRad:    float64(value.umbra_clearance_rad),
		Eccentricity:         float64(value.eccentricity),
		PeriodS:              float64(value.period_s),
		HasNoonRateRadS:      bool(value.has_noon_rate_rad_s),
		NoonRateRadS:         float64(value.noon_rate_rad_s),
		HasMidnightRateRadS:  bool(value.has_midnight_rate_rad_s),
		MidnightRateRadS:     float64(value.midnight_rate_rad_s),
	}
}

func betaLimitFromC(value C.SidereonBetaLimit) BetaLimit {
	return BetaLimit{
		Kind:        uint32(value.kind),
		LimitRad:    float64(value.limit_rad),
		YawRateRadS: float64(value.yaw_rate_rad_s),
		EnterRad:    float64(value.enter_rad),
		ExitRad:     float64(value.exit_rad),
	}
}

func turnLimitFromC(value C.SidereonTurnLimit) TurnLimit {
	return TurnLimit{
		Present: bool(value.present),
		Mode:    AttitudeMode(value.mode),
		Limit:   betaLimitFromC(value.limit),
	}
}

func gnssTurnLimitsFromC(value C.SidereonGnssTurnLimits) GNSSTurnLimits {
	return GNSSTurnLimits{
		Noon:     turnLimitFromC(value.noon),
		Midnight: turnLimitFromC(value.midnight),
		LowBeta:  turnLimitFromC(value.low_beta),
	}
}

func yawTurnSeasonFromC(value C.SidereonYawTurnSeason) YawTurnSeason {
	return YawTurnSeason{
		Mode:  AttitudeMode(value.mode),
		Limit: betaLimitFromC(value.limit),
		Span:  seasonSpanFromC(value.span),
	}
}

func SeasonOptionsDefault() (SeasonOptions, error) {
	var out C.SidereonSeasonOptions
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_season_options_default(&out))
	})
	if err != nil {
		return SeasonOptions{}, err
	}
	return seasonOptionsFromC(out), nil
}

func EclipseSeasonYawRateBetaLimitRad(orbitalRateRadS, yawRateRadS float64) (float64, error) {
	var out C.double
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_eclipse_season_yaw_rate_beta_limit_rad(C.double(orbitalRateRadS), C.double(yawRateRadS), &out))
	})
	return float64(out), err
}

func EclipseSeasonGNSSTurnLimits(law *GNSSAttitudeLaw) (GNSSTurnLimits, error) {
	h := law.orbitHandle()
	if h == nil {
		return GNSSTurnLimits{}, ErrClosed
	}
	var out C.SidereonGnssTurnLimits
	err := h.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_eclipse_season_gnss_turn_limits((*C.SidereonGnssAttitudeLaw)(pointer), &out))
		})
	})
	runtime.KeepAlive(law)
	if err != nil {
		return GNSSTurnLimits{}, err
	}
	return gnssTurnLimitsFromC(out), nil
}

func EclipseSeasonGeometry(sample AttitudeSample, options *SeasonOptions) (SeasonGeometry, error) {
	cSample := orbitAttitudeSampleToC(sample)
	var cOpts C.SidereonSeasonOptions
	var cOptsPtr *C.SidereonSeasonOptions
	if options != nil {
		cOpts = seasonOptionsToC(*options)
		cOptsPtr = &cOpts
	}
	var out C.SidereonSeasonGeometry
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_eclipse_season_geometry(&cSample, cOptsPtr, &out))
	})
	if err != nil {
		return SeasonGeometry{}, err
	}
	return seasonGeometryFromC(out), nil
}

func FindEclipseSeasons(trajectory *OrbitAttitudeTrajectory, startS, endS float64, options *SeasonOptions) (*EclipseSeasons, error) {
	h := trajectory.orbitHandle()
	if h == nil {
		return nil, ErrClosed
	}
	var cOpts C.SidereonSeasonOptions
	var cOptsPtr *C.SidereonSeasonOptions
	if options != nil {
		cOpts = seasonOptionsToC(*options)
		cOptsPtr = &cOpts
	}
	var out *C.SidereonEclipseSeasons
	err := h.with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_eclipse_seasons((*C.SidereonOrbitAttitudeTrajectory)(pointer), C.double(startS), C.double(endS), cOptsPtr, &out))
		})
	})
	runtime.KeepAlive(trajectory)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_eclipse_seasons_free(out) })
		}
		return nil, err
	}
	return newEclipseSeasons(out)
}

func (s *EclipseSeasons) Close() error {
	if s == nil || s.handle == nil {
		return nil
	}
	return s.handle.close()
}

func (s *EclipseSeasons) Count() (int, error) {
	if s == nil || s.handle == nil {
		return 0, ErrClosed
	}
	var count C.size_t
	err := s.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_eclipse_seasons_count((*C.SidereonEclipseSeasons)(pointer), &count))
		})
	})
	runtime.KeepAlive(s)
	if err != nil {
		return 0, err
	}
	return checkedNativeCount(uint64(count))
}

func (s *EclipseSeasons) Span(index int) (SeasonSpan, error) {
	if s == nil || s.handle == nil {
		return SeasonSpan{}, ErrClosed
	}
	if index < 0 {
		return SeasonSpan{}, errNegativeIndex
	}
	var out C.SidereonSeasonSpan
	err := s.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_eclipse_seasons_span((*C.SidereonEclipseSeasons)(pointer), C.size_t(index), &out))
		})
	})
	runtime.KeepAlive(s)
	if err != nil {
		return SeasonSpan{}, err
	}
	return seasonSpanFromC(out), nil
}

func (s *EclipseSeasons) Passes(index int) ([]ShadowPass, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	if index < 0 {
		return nil, errNegativeIndex
	}
	var result []ShadowPass
	err := s.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonEclipseSeasons)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_eclipse_seasons_passes(handle, C.size_t(index), nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery("eclipse season passes", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonShadowPass{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonShadowPass, count)
			var ptr *C.SidereonShadowPass
			if count != 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_eclipse_seasons_passes(handle, C.size_t(index), ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("eclipse season passes", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]ShadowPass, n)
			for i := 0; i < n; i++ {
				result[i] = shadowPassFromC(rows[i])
			}
		})
		return opErr
	})
	runtime.KeepAlive(s)
	return result, err
}

func (s *EclipseSeasons) LongestPass(index int) (ShadowPass, bool, error) {
	if s == nil || s.handle == nil {
		return ShadowPass{}, false, ErrClosed
	}
	if index < 0 {
		return ShadowPass{}, false, errNegativeIndex
	}
	var present C.bool
	var out C.SidereonShadowPass
	err := s.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_eclipse_seasons_longest_pass((*C.SidereonEclipseSeasons)(pointer), C.size_t(index), &present, &out))
		})
	})
	runtime.KeepAlive(s)
	if err != nil {
		return ShadowPass{}, false, err
	}
	return shadowPassFromC(out), bool(present), nil
}

func FindGNSSTurnSeasons(law *GNSSAttitudeLaw, trajectory *OrbitAttitudeTrajectory, startS, endS float64, options *SeasonOptions) (*GNSSTurnSeasons, error) {
	lawH := law.orbitHandle()
	trajH := trajectory.orbitHandle()
	if lawH == nil || trajH == nil {
		return nil, ErrClosed
	}
	var cOpts C.SidereonSeasonOptions
	var cOptsPtr *C.SidereonSeasonOptions
	if options != nil {
		cOpts = seasonOptionsToC(*options)
		cOptsPtr = &cOpts
	}
	targets := []lockTarget{
		{key: uintptr(unsafe.Pointer(lawH)), lock: lawH.with},
		{key: uintptr(unsafe.Pointer(trajH)), lock: trajH.with},
	}
	var out *C.SidereonGnssTurnSeasons
	err := withDeduplicatedLocks(targets, func(resolved map[uintptr]unsafe.Pointer) error {
		lawPtr := (*C.SidereonGnssAttitudeLaw)(resolved[uintptr(unsafe.Pointer(lawH))])
		trajPtr := (*C.SidereonOrbitAttitudeTrajectory)(resolved[uintptr(unsafe.Pointer(trajH))])
		return callStatus(func() uint32 {
			return uint32(C.sidereon_eclipse_season_gnss_turn_seasons(lawPtr, trajPtr, C.double(startS), C.double(endS), cOptsPtr, &out))
		})
	})
	runtime.KeepAlive(law)
	runtime.KeepAlive(trajectory)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_gnss_turn_seasons_free(out) })
		}
		return nil, err
	}
	return newGNSSTurnSeasons(out)
}

func (t *GNSSTurnSeasons) Close() error {
	if t == nil || t.handle == nil {
		return nil
	}
	return t.handle.close()
}

func (t *GNSSTurnSeasons) readTurnList(label string, call func(*C.SidereonGnssTurnSeasons, *C.SidereonYawTurnSeason, C.size_t, *C.size_t, *C.size_t) C.enum_SidereonStatus) ([]YawTurnSeason, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	var result []YawTurnSeason
	err := t.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonGnssTurnSeasons)(pointer)
		var opErr error
		withCThread(func() {
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(call(handle, nil, 0, &written, &required))); opErr != nil {
				return
			}
			count, e := validateNativeQuery(label, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if _, e = checkedNativeAllocationSize(count, unsafe.Sizeof(C.SidereonYawTurnSeason{})); e != nil {
				opErr = e
				return
			}
			rows := make([]C.SidereonYawTurnSeason, count)
			var ptr *C.SidereonYawTurnSeason
			if count != 0 {
				ptr = &rows[0]
			}
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(call(handle, ptr, C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts(label, count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			result = make([]YawTurnSeason, n)
			for i := 0; i < n; i++ {
				result[i] = yawTurnSeasonFromC(rows[i])
			}
		})
		return opErr
	})
	runtime.KeepAlive(t)
	return result, err
}

func (t *GNSSTurnSeasons) Noon() ([]YawTurnSeason, error) {
	return t.readTurnList("GNSS turn seasons noon", func(h *C.SidereonGnssTurnSeasons, out *C.SidereonYawTurnSeason, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_gnss_turn_seasons_noon(h, out, n, w, r)
	})
}

func (t *GNSSTurnSeasons) Midnight() ([]YawTurnSeason, error) {
	return t.readTurnList("GNSS turn seasons midnight", func(h *C.SidereonGnssTurnSeasons, out *C.SidereonYawTurnSeason, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_gnss_turn_seasons_midnight(h, out, n, w, r)
	})
}

func (t *GNSSTurnSeasons) LowBeta() ([]YawTurnSeason, error) {
	return t.readTurnList("GNSS turn seasons low_beta", func(h *C.SidereonGnssTurnSeasons, out *C.SidereonYawTurnSeason, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_gnss_turn_seasons_low_beta(h, out, n, w, r)
	})
}

func runConstellationSeasons(parallel bool, laws []*GNSSAttitudeLaw, trajectories []*OrbitAttitudeTrajectory, startS, endS float64, options *SeasonOptions) (*ConstellationSeasons, error) {
	n := len(trajectories)
	if laws != nil && len(laws) != n {
		return nil, invalidArgument("constellation seasons laws and trajectories lengths differ")
	}
	targets := make([]lockTarget, 0, n*2)
	for _, traj := range trajectories {
		h := traj.orbitHandle()
		if h == nil {
			return nil, ErrClosed
		}
		targets = append(targets, lockTarget{key: uintptr(unsafe.Pointer(h)), lock: h.with})
	}
	for _, law := range laws {
		if law == nil {
			continue
		}
		h := law.orbitHandle()
		if h == nil {
			return nil, ErrClosed
		}
		targets = append(targets, lockTarget{key: uintptr(unsafe.Pointer(h)), lock: h.with})
	}

	var cOpts C.SidereonSeasonOptions
	var cOptsPtr *C.SidereonSeasonOptions
	if options != nil {
		cOpts = seasonOptionsToC(*options)
		cOptsPtr = &cOpts
	}

	var out *C.SidereonConstellationSeasons
	err := withDeduplicatedLocks(targets, func(resolved map[uintptr]unsafe.Pointer) error {
		var trajMem, lawMem unsafe.Pointer
		var err error
		if n > 0 {
			trajMem, err = checkedNativeMalloc(n, unsafe.Sizeof((*C.SidereonOrbitAttitudeTrajectory)(nil)))
			if err != nil {
				return err
			}
			defer C.free(trajMem)
			trajSlice := unsafe.Slice((**C.SidereonOrbitAttitudeTrajectory)(trajMem), n)
			for i, traj := range trajectories {
				h := traj.orbitHandle()
				trajSlice[i] = (*C.SidereonOrbitAttitudeTrajectory)(resolved[uintptr(unsafe.Pointer(h))])
			}
			if laws != nil {
				lawMem, err = checkedNativeMalloc(n, unsafe.Sizeof((*C.SidereonGnssAttitudeLaw)(nil)))
				if err != nil {
					return err
				}
				defer C.free(lawMem)
				lawSlice := unsafe.Slice((**C.SidereonGnssAttitudeLaw)(lawMem), n)
				for i, law := range laws {
					if law == nil {
						lawSlice[i] = nil
					} else {
						h := law.orbitHandle()
						lawSlice[i] = (*C.SidereonGnssAttitudeLaw)(resolved[uintptr(unsafe.Pointer(h))])
					}
				}
			}
		}
		lawsPtr := (**C.SidereonGnssAttitudeLaw)(lawMem)
		trajsPtr := (**C.SidereonOrbitAttitudeTrajectory)(trajMem)
		return callStatus(func() uint32 {
			if parallel {
				return uint32(C.sidereon_eclipse_season_constellation_parallel(lawsPtr, trajsPtr, C.size_t(n), C.double(startS), C.double(endS), cOptsPtr, &out))
			}
			return uint32(C.sidereon_eclipse_season_constellation_serial(lawsPtr, trajsPtr, C.size_t(n), C.double(startS), C.double(endS), cOptsPtr, &out))
		})
	})
	runtime.KeepAlive(laws)
	runtime.KeepAlive(trajectories)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_constellation_seasons_free(out) })
		}
		return nil, err
	}
	return newConstellationSeasons(out)
}

func ConstellationSeasonsSerial(laws []*GNSSAttitudeLaw, trajectories []*OrbitAttitudeTrajectory, startS, endS float64, options *SeasonOptions) (*ConstellationSeasons, error) {
	return runConstellationSeasons(false, laws, trajectories, startS, endS, options)
}

func ConstellationSeasonsParallel(laws []*GNSSAttitudeLaw, trajectories []*OrbitAttitudeTrajectory, startS, endS float64, options *SeasonOptions) (*ConstellationSeasons, error) {
	return runConstellationSeasons(true, laws, trajectories, startS, endS, options)
}

func (c *ConstellationSeasons) Close() error {
	if c == nil || c.handle == nil {
		return nil
	}
	return c.handle.close()
}

func (c *ConstellationSeasons) Count() (int, error) {
	if c == nil || c.handle == nil {
		return 0, ErrClosed
	}
	var count C.size_t
	err := c.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_constellation_seasons_count((*C.SidereonConstellationSeasons)(pointer), &count))
		})
	})
	runtime.KeepAlive(c)
	if err != nil {
		return 0, err
	}
	return checkedNativeCount(uint64(count))
}

func (c *ConstellationSeasons) ItemStatus(index int) (bool, string, error) {
	if c == nil || c.handle == nil {
		return false, "", ErrClosed
	}
	if index < 0 {
		return false, "", errNegativeIndex
	}
	var itemOK bool
	var message string
	err := c.handle.read(func(pointer unsafe.Pointer) error {
		handle := (*C.SidereonConstellationSeasons)(pointer)
		var opErr error
		withCThread(func() {
			var ok C.bool
			var written, required C.size_t
			if opErr = statusErrorLocked(uint32(C.sidereon_constellation_seasons_item_status(handle, C.size_t(index), &ok, nil, 0, &written, &required))); opErr != nil {
				return
			}
			itemOK = bool(ok)
			if itemOK {
				return
			}
			count, e := validateNativeQuery("constellation seasons item error", uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			if count == 0 {
				return
			}
			buf := make([]byte, count)
			written, required = 0, 0
			if opErr = statusErrorLocked(uint32(C.sidereon_constellation_seasons_item_status(handle, C.size_t(index), &ok, (*C.uint8_t)(&buf[0]), C.size_t(count), &written, &required))); opErr != nil {
				return
			}
			n, e := validateTwoPassCounts("constellation seasons item error", count, count, uint64(written), uint64(required))
			if e != nil {
				opErr = e
				return
			}
			itemOK = bool(ok)
			message = string(buf[:n])
		})
		return opErr
	})
	runtime.KeepAlive(c)
	return itemOK, message, err
}

func (c *ConstellationSeasons) ItemEclipse(index int) (*EclipseSeasons, bool, error) {
	if c == nil || c.handle == nil {
		return nil, false, ErrClosed
	}
	if index < 0 {
		return nil, false, errNegativeIndex
	}
	var present C.bool
	var out *C.SidereonEclipseSeasons
	err := c.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_constellation_seasons_item_eclipse((*C.SidereonConstellationSeasons)(pointer), C.size_t(index), &present, &out))
		})
	})
	runtime.KeepAlive(c)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_eclipse_seasons_free(out) })
		}
		return nil, false, err
	}
	if !bool(present) {
		return nil, false, nil
	}
	seasons, err := newEclipseSeasons(out)
	if err != nil {
		return nil, false, err
	}
	return seasons, true, nil
}

func (c *ConstellationSeasons) ItemTurns(index int) (*GNSSTurnSeasons, bool, error) {
	if c == nil || c.handle == nil {
		return nil, false, ErrClosed
	}
	if index < 0 {
		return nil, false, errNegativeIndex
	}
	var present C.bool
	var out *C.SidereonGnssTurnSeasons
	err := c.handle.read(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_constellation_seasons_item_turns((*C.SidereonConstellationSeasons)(pointer), C.size_t(index), &present, &out))
		})
	})
	runtime.KeepAlive(c)
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_gnss_turn_seasons_free(out) })
		}
		return nil, false, err
	}
	if !bool(present) {
		return nil, false, nil
	}
	turns, err := newGNSSTurnSeasons(out)
	if err != nil {
		return nil, false, err
	}
	return turns, true, nil
}
