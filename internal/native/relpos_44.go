//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#include <sidereon.h>
*/
import "C"

import (
	"runtime"
	"unsafe"
)

type RelposMode uint32
type RelposAmbiguityMode uint32
type RelposGLONASSAmbiguityMode uint32
type RelposStatus uint8

type RelposOptions struct {
	Mode                                                                                          RelposMode
	Dynamics                                                                                      bool
	Frequencies                                                                                   uint64
	Systems                                                                                       uint32
	ElevationMaskRad                                                                              float64
	AmbiguityMode                                                                                 RelposAmbiguityMode
	GLONASSAmbiguityMode                                                                          RelposGLONASSAmbiguityMode
	BeiDouAmbiguities, AmbiguityFilter                                                            bool
	MaxOutage                                                                                     uint32
	MinLock, MinFixSatellites, MinHoldSatellites, MinDropSatellites, MinFix                       int32
	CodePhaseRatio                                                                                [3]float64
	PhaseErrorM, PhaseErrorElevationM, PhaseErrorBaselineM                                        float64
	SatelliteClockStability, InitialBiasStdCycles, BiasProcessNoise                               float64
	RatioThreshold, MaxPositionVarianceM2, MinRatioThreshold, MaxRatioThreshold                   float64
	AmbiguityElevationMaskRad, HoldElevationMaskRad, SlipThresholdM, HoldVarianceCycles2, MaxAgeS float64
	MaxInnovationM                                                                                [2]float64
	Iterations                                                                                    uint64
	BaseECEFM                                                                                     [3]float64
	SolidEarthTide                                                                                bool
	AntennaOffsetENUM                                                                             [2][3][3]float64
	AntennaDeltaENUM                                                                              [2][3]float64
}

func DefaultRelposOptions() RelposOptions {
	c := C.sidereon_relpos_options_default()
	v := RelposOptions{
		Mode: RelposMode(c.mode), Dynamics: bool(c.dynamics), Frequencies: uint64(c.frequencies), Systems: uint32(c.systems),
		ElevationMaskRad: float64(c.elevation_mask_rad), AmbiguityMode: RelposAmbiguityMode(c.ambiguity_mode),
		GLONASSAmbiguityMode: RelposGLONASSAmbiguityMode(c.glonass_ambiguity_mode), BeiDouAmbiguities: bool(c.beidou_ambiguities),
		AmbiguityFilter: bool(c.ambiguity_filter), MaxOutage: uint32(c.max_outage), MinLock: int32(c.min_lock),
		MinFixSatellites: int32(c.min_fix_satellites), MinHoldSatellites: int32(c.min_hold_satellites), MinDropSatellites: int32(c.min_drop_satellites), MinFix: int32(c.min_fix),
		PhaseErrorM: float64(c.phase_error_m), PhaseErrorElevationM: float64(c.phase_error_elevation_m), PhaseErrorBaselineM: float64(c.phase_error_baseline_m),
		SatelliteClockStability: float64(c.satellite_clock_stability), InitialBiasStdCycles: float64(c.initial_bias_std_cycles), BiasProcessNoise: float64(c.bias_process_noise),
		RatioThreshold: float64(c.ratio_threshold), MaxPositionVarianceM2: float64(c.max_position_variance_m2), MinRatioThreshold: float64(c.min_ratio_threshold), MaxRatioThreshold: float64(c.max_ratio_threshold),
		AmbiguityElevationMaskRad: float64(c.ambiguity_elevation_mask_rad), HoldElevationMaskRad: float64(c.hold_elevation_mask_rad), SlipThresholdM: float64(c.slip_threshold_m), HoldVarianceCycles2: float64(c.hold_variance_cycles2), MaxAgeS: float64(c.max_age_s),
		Iterations: uint64(c.iterations), SolidEarthTide: bool(c.solid_earth_tide),
	}
	for i := range 3 {
		v.CodePhaseRatio[i] = float64(c.code_phase_ratio[i])
		v.BaseECEFM[i] = float64(c.base_ecef_m[i])
	}
	for r := range 2 {
		v.MaxInnovationM[r] = float64(c.max_innovation_m[r])
		for i := range 3 {
			v.AntennaDeltaENUM[r][i] = float64(c.antenna_delta_enu_m[r][i])
			for j := range 3 {
				v.AntennaOffsetENUM[r][i][j] = float64(c.antenna_offset_enu_m[r][i][j])
			}
		}
	}
	return v
}

func (v RelposOptions) cOptions() C.SidereonRelposOptions {
	c := C.SidereonRelposOptions{
		mode: C.uint32_t(v.Mode), dynamics: C.bool(v.Dynamics), frequencies: C.size_t(v.Frequencies), systems: C.uint32_t(v.Systems),
		elevation_mask_rad: C.double(v.ElevationMaskRad), ambiguity_mode: C.uint32_t(v.AmbiguityMode),
		glonass_ambiguity_mode: C.uint32_t(v.GLONASSAmbiguityMode), beidou_ambiguities: C.bool(v.BeiDouAmbiguities),
		ambiguity_filter: C.bool(v.AmbiguityFilter), max_outage: C.uint32_t(v.MaxOutage), min_lock: C.int32_t(v.MinLock),
		min_fix_satellites: C.int32_t(v.MinFixSatellites), min_hold_satellites: C.int32_t(v.MinHoldSatellites), min_drop_satellites: C.int32_t(v.MinDropSatellites), min_fix: C.int32_t(v.MinFix),
		phase_error_m: C.double(v.PhaseErrorM), phase_error_elevation_m: C.double(v.PhaseErrorElevationM), phase_error_baseline_m: C.double(v.PhaseErrorBaselineM),
		satellite_clock_stability: C.double(v.SatelliteClockStability), initial_bias_std_cycles: C.double(v.InitialBiasStdCycles), bias_process_noise: C.double(v.BiasProcessNoise),
		ratio_threshold: C.double(v.RatioThreshold), max_position_variance_m2: C.double(v.MaxPositionVarianceM2), min_ratio_threshold: C.double(v.MinRatioThreshold), max_ratio_threshold: C.double(v.MaxRatioThreshold),
		ambiguity_elevation_mask_rad: C.double(v.AmbiguityElevationMaskRad), hold_elevation_mask_rad: C.double(v.HoldElevationMaskRad), slip_threshold_m: C.double(v.SlipThresholdM), hold_variance_cycles2: C.double(v.HoldVarianceCycles2), max_age_s: C.double(v.MaxAgeS),
		iterations: C.size_t(v.Iterations), solid_earth_tide: C.bool(v.SolidEarthTide),
	}
	for i := range 3 {
		c.code_phase_ratio[i] = C.double(v.CodePhaseRatio[i])
		c.base_ecef_m[i] = C.double(v.BaseECEFM[i])
	}
	for r := range 2 {
		c.max_innovation_m[r] = C.double(v.MaxInnovationM[r])
		for i := range 3 {
			c.antenna_delta_enu_m[r][i] = C.double(v.AntennaDeltaENUM[r][i])
			for j := range 3 {
				c.antenna_offset_enu_m[r][i][j] = C.double(v.AntennaOffsetENUM[r][i][j])
			}
		}
	}
	return c
}

type RelposObservation struct {
	System                                                            uint32
	PRN                                                               uint16
	Receiver                                                          uint32
	Time                                                              RTKLIBEpoch
	Codes, LLI                                                        [3]uint8
	FrequencyHz, CarrierPhaseCycles, PseudorangeM, SatellitePositionM [3]float64
	SatelliteClockS, EphemerisVarianceM2                              float64
	SatelliteHealth                                                   int32
}

type RelposRoverFix struct {
	Solved     bool
	Time       RTKLIBEpoch
	ECEFM      [3]float64
	Status     RelposStatus
	Satellites uint8
	Ratio      float32
	Angles     []AzimuthElevationRad
}

type RelposSolution struct {
	Status                               RelposStatus
	Satellites                           uint8
	Ratio                                float32
	FixCount                             int32
	RelativeEpochs                       uint64
	PositionECEFM, BaseECEFM, FixedState [3]float64
	FixedCovariance                      [9]float64
}

func RTKLIBSatelliteNumber(system uint32, prn uint16) (uint64, error) {
	var sat C.size_t
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_rtklib_satellite_number(C.uint32_t(system), C.uint16_t(prn), &sat))
	})
	return uint64(sat), err
}

func RTKLIBSatelliteSystem(sat uint64) (uint32, uint16, error) {
	var system C.uint32_t
	var prn C.uint16_t
	err := callStatus(func() uint32 { return uint32(C.sidereon_rtklib_satellite_system(C.size_t(sat), &system, &prn)) })
	return uint32(system), uint16(prn), err
}

type RTKLIBRelpos struct{ handle *surfaceHandle }

func NewRTKLIBRelpos(options RelposOptions) (*RTKLIBRelpos, error) {
	c := options.cOptions()
	var out *C.SidereonRtklibRelpos
	err := callStatus(func() uint32 { return uint32(C.sidereon_rtklib_relpos_new(&c, &out)) })
	if err != nil {
		return nil, err
	}
	handle, err := newSurfaceHandle(unsafe.Pointer(out), func(p unsafe.Pointer) { C.sidereon_rtklib_relpos_free((*C.SidereonRtklibRelpos)(p)) })
	if err != nil {
		return nil, err
	}
	return &RTKLIBRelpos{handle}, nil
}

func (f *RTKLIBRelpos) Close() error {
	if f == nil {
		return nil
	}
	return f.handle.close()
}

func (f *RTKLIBRelpos) Update(obs []RelposObservation, fix RelposRoverFix) (bool, error) {
	rows := make([]C.SidereonRelposObservation, len(obs))
	for i, v := range obs {
		r := &rows[i]
		r.system, r.prn, r.receiver = C.uint32_t(v.System), C.uint16_t(v.PRN), C.uint32_t(v.Receiver)
		r.time = rtklibEpochToC(v.Time)
		r.satellite_clock_s, r.ephemeris_variance_m2, r.satellite_health = C.double(v.SatelliteClockS), C.double(v.EphemerisVarianceM2), C.int32_t(v.SatelliteHealth)
		for j := range 3 {
			r.codes[j], r.lli[j] = C.uint8_t(v.Codes[j]), C.uint8_t(v.LLI[j])
			r.frequency_hz[j], r.carrier_phase_cycles[j] = C.double(v.FrequencyHz[j]), C.double(v.CarrierPhaseCycles[j])
			r.pseudorange_m[j], r.satellite_position_m[j] = C.double(v.PseudorangeM[j]), C.double(v.SatellitePositionM[j])
		}
	}
	angles := relposAngles(fix.Angles)
	var pins runtime.Pinner
	defer pins.Unpin()
	if len(rows) > 0 {
		pins.Pin(&rows[0])
	}
	if len(angles) > 0 {
		pins.Pin(&angles[0])
	}
	epoch := C.SidereonRelposEpoch{observations: unsafe.SliceData(rows), observation_count: C.size_t(len(rows)),
		rover_fix: C.SidereonRelposRoverFix{
			solved: C.bool(fix.Solved), time: rtklibEpochToC(fix.Time), status: C.uint8_t(fix.Status), satellites: C.uint8_t(fix.Satellites),
			ratio: C.float(fix.Ratio), azimuth_elevation_rad: unsafe.SliceData(angles), angle_count: C.size_t(len(angles)),
		}}
	for i, v := range fix.ECEFM {
		epoch.rover_fix.ecef_m[i] = C.double(v)
	}
	var solved C.bool
	err := f.handle.write(func(p unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_rtklib_relpos_update((*C.SidereonRtklibRelpos)(p), &epoch, &solved))
		})
	})
	return bool(solved), err
}

func (f *RTKLIBRelpos) Solution() (RelposSolution, error) {
	var c C.SidereonRelposSolution
	err := f.handle.read(func(p unsafe.Pointer) error {
		return callStatus(func() uint32 { return uint32(C.sidereon_rtklib_relpos_solution((*C.SidereonRtklibRelpos)(p), &c)) })
	})
	if err != nil {
		return RelposSolution{}, err
	}
	v := RelposSolution{Status: RelposStatus(c.status), Satellites: uint8(c.satellites), Ratio: float32(c.ratio), FixCount: int32(c.fix_count), RelativeEpochs: uint64(c.relative_epochs)}
	for i := range 3 {
		v.PositionECEFM[i], v.BaseECEFM[i], v.FixedState[i] = float64(c.position_ecef_m[i]), float64(c.base_ecef_m[i]), float64(c.fixed_state[i])
	}
	for i := range 9 {
		v.FixedCovariance[i] = float64(c.fixed_covariance[i])
	}
	return v, nil
}

func (f *RTKLIBRelpos) ValidSatellite(sat, frequency uint64) (bool, error) {
	var v C.bool
	err := f.handle.read(func(p unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_rtklib_relpos_valid_satellite((*C.SidereonRtklibRelpos)(p), C.size_t(sat), C.size_t(frequency), &v))
		})
	})
	return bool(v), err
}

func (f *RTKLIBRelpos) Values(covariance bool) ([]float64, error) {
	var values []float64
	err := f.handle.read(func(p unsafe.Pointer) error {
		h := (*C.SidereonRtklibRelpos)(p)
		var written, required C.size_t
		read := func() uint32 {
			data := (*C.double)(unsafe.Pointer(unsafe.SliceData(values)))
			if covariance {
				return uint32(C.sidereon_rtklib_relpos_covariance(h, data, C.size_t(len(values)), &written, &required))
			}
			return uint32(C.sidereon_rtklib_relpos_state(h, data, C.size_t(len(values)), &written, &required))
		}
		if err := callStatus(read); err != nil {
			return err
		}
		count, err := sizeTToInt(required, "relative filter buffer")
		if err != nil {
			return err
		}
		values = make([]float64, count)
		if err := callStatus(read); err != nil {
			return err
		}
		if written != C.size_t(count) {
			return invalidArgument("relative filter buffer length changed")
		}
		return nil
	})
	return values, err
}
