//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#include <sidereon.h>
#include <stdlib.h>
*/
import "C"

import (
	"runtime"
	"unsafe"
)

func rtklibEpochToC(value RTKLIBEpoch) C.SidereonRtklibEpoch {
	return C.SidereonRtklibEpoch{whole_j2000_s: C.int64_t(value.WholeJ2000S), fraction_s: C.double(value.FractionS)}
}

func rtklibEpochFromC(value C.SidereonRtklibEpoch) RTKLIBEpoch {
	return RTKLIBEpoch{WholeJ2000S: int64(value.whole_j2000_s), FractionS: float64(value.fraction_s)}
}

func NewRTKLIBEpoch(wholeJ2000S int64, fractionS float64) (RTKLIBEpoch, error) {
	var value C.SidereonRtklibEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_rtklib_epoch_new(C.int64_t(wholeJ2000S), C.double(fractionS), &value))
	})
	return rtklibEpochFromC(value), err
}

func RTKLIBEpochFromCivil(year, month, day, hour, minute int32, seconds float64) (RTKLIBEpoch, error) {
	var value C.SidereonRtklibEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_rtklib_epoch_from_civil(C.int32_t(year), C.int32_t(month), C.int32_t(day), C.int32_t(hour), C.int32_t(minute), C.double(seconds), &value))
	})
	return rtklibEpochFromC(value), err
}

func RTKLIBEpochCheckedAddSeconds(epoch RTKLIBEpoch, seconds float64) (RTKLIBEpoch, error) {
	var value C.SidereonRtklibEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_rtklib_epoch_checked_add_seconds(rtklibEpochToC(epoch), C.double(seconds), &value))
	})
	return rtklibEpochFromC(value), err
}

func RTKLIBEpochSecondsSince(epoch, other RTKLIBEpoch) (float64, error) {
	var value C.double
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_rtklib_epoch_seconds_since(rtklibEpochToC(epoch), rtklibEpochToC(other), &value))
	})
	return float64(value), err
}

func SP3PositionRTKLIB(product *SP3, satellite string, epoch RTKLIBEpoch) (SP3State, error) {
	token, err := copyNativeCString(satellite, "satellite")
	if err != nil {
		return SP3State{}, err
	}
	defer C.free(token)
	var value C.SidereonSp3State
	err = orbitSP3Handle(product).with(func(pointer unsafe.Pointer) error {
		return callStatusWithSp3Diagnostics(func() uint32 {
			return uint32(C.sidereon_sp3_position_rtklib((*C.SidereonSp3)(pointer), (*C.char)(token), rtklibEpochToC(epoch), &value))
		})
	})
	return sp3StateFromC(value), err
}

func SP3TransmitStateRTKLIB(product *SP3, satellite string, receiveEpoch RTKLIBEpoch, pseudorangeM float64) (RTKLIBEpoch, SP3State, error) {
	token, err := copyNativeCString(satellite, "satellite")
	if err != nil {
		return RTKLIBEpoch{}, SP3State{}, err
	}
	defer C.free(token)
	var epoch C.SidereonRtklibEpoch
	var value C.SidereonSp3State
	err = orbitSP3Handle(product).with(func(pointer unsafe.Pointer) error {
		return callStatusWithSp3Diagnostics(func() uint32 {
			return uint32(C.sidereon_sp3_transmit_state_rtklib((*C.SidereonSp3)(pointer), (*C.char)(token),
				rtklibEpochToC(receiveEpoch), C.double(pseudorangeM), &epoch, &value))
		})
	})
	return rtklibEpochFromC(epoch), sp3StateFromC(value), err
}

func DefaultRTKLIBSPPOptions() RTKLIBSPPOptions {
	value := C.sidereon_rtklib_spp_options_default()
	return RTKLIBSPPOptions{ElevationMaskRad: float64(value.elevation_mask_rad), FaultExclusion: uint32(value.fault_exclusion)}
}

func SolveRTKLIB(source *BroadcastEphemeris, inputs RTKLIBSPPInputs, receiveEpoch RTKLIBEpoch, options *RTKLIBSPPOptions) (RTKLIBSPPSolution, error) {
	if source == nil || source.resource == nil {
		return RTKLIBSPPSolution{}, ErrClosed
	}
	var rawOptions *C.SidereonRtklibSppOptions
	if options != nil {
		rawOptions = &C.SidereonRtklibSppOptions{elevation_mask_rad: C.double(options.ElevationMaskRad), fault_exclusion: C.uint32_t(options.FaultExclusion)}
	}
	ids := orbitMap(inputs.Observations, func(observation SPPObservation) string { return observation.SatelliteID })
	var solution *C.SidereonRtklibSppSolution
	err := source.resource.with(func(pointer unsafe.Pointer) error {
		return withCStringArray(ids, func(tokens **C.char, count C.size_t) error {
			rows := make([]C.SidereonObservation, len(inputs.Observations))
			ids := unsafe.Slice(tokens, len(rows))
			for i, row := range inputs.Observations {
				rows[i] = C.SidereonObservation{sat_id: ids[i], pseudorange_m: C.double(row.PseudorangeM)}
			}
			var pins runtime.Pinner
			defer pins.Unpin()
			raw := C.SidereonRtklibSppInputs{
				observations: pinOrbitSlice(&pins, rows), observation_count: count,
				initial_position_m: orbitVectorToC(inputs.InitialPositionM).xyz,
				ionosphere:         C.bool(inputs.Ionosphere), troposphere: C.bool(inputs.Troposphere),
				pseudorange_code: C.uint32_t(inputs.PseudorangeCode),
			}
			for i := range inputs.KlobucharAlpha {
				raw.klobuchar_alpha[i] = C.double(inputs.KlobucharAlpha[i])
				raw.klobuchar_beta[i] = C.double(inputs.KlobucharBeta[i])
			}
			return callStatus(func() uint32 {
				return uint32(C.sidereon_solve_rtklib((*C.SidereonBroadcastEphemeris)(pointer), &raw, rtklibEpochToC(receiveEpoch),
					rawOptions, &solution))
			})
		})
	})
	runtime.KeepAlive(source)
	if solution != nil {
		defer withCThread(func() { C.sidereon_rtklib_spp_solution_free(solution) })
	}
	if err != nil {
		return RTKLIBSPPSolution{}, err
	}
	if solution == nil {
		return RTKLIBSPPSolution{}, missingNativeHandle("RTKLIB SPP solution")
	}
	return readRTKLIBSPPSolution(solution)
}

func readRTKLIBSPPSolution(solution *C.SidereonRtklibSppSolution) (RTKLIBSPPSolution, error) {
	var summary C.SidereonRtklibSppSummary
	err := callStatus(func() uint32 { return uint32(C.sidereon_rtklib_spp_solution_summary(solution, &summary)) })
	if err != nil {
		return RTKLIBSPPSolution{}, err
	}
	used, err := orbitReadRows("RTKLIB SPP used satellites", func(out *C.SidereonSatelliteToken, capacity C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_rtklib_spp_solution_used_satellites(solution, out, capacity, written, required)
	})
	if err != nil {
		return RTKLIBSPPSolution{}, err
	}
	residuals, err := orbitReadRows("RTKLIB SPP residuals", func(out *C.double, capacity C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_rtklib_spp_solution_residuals_m(solution, out, capacity, written, required)
	})
	if err != nil {
		return RTKLIBSPPSolution{}, err
	}
	variances, err := orbitReadRows("RTKLIB SPP variances", func(out *C.double, capacity C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_rtklib_spp_solution_variances_m2(solution, out, capacity, written, required)
	})
	if err != nil {
		return RTKLIBSPPSolution{}, err
	}
	value := RTKLIBSPPSolution{
		PositionM: orbitVectorFromC(C.SidereonVector3{xyz: summary.position_m}), GPSClockS: float64(summary.gps_clock_s),
		UsedSatellites: orbitMap(used, tokenFromC), ResidualsM: orbitMap(residuals, func(value C.double) float64 { return float64(value) }),
		VariancesM2: orbitMap(variances, func(value C.double) float64 { return float64(value) }),
		ChiSquare:   float64(summary.chi_square), DOP: rtklibDOPFromC(summary.dop), Iterations: uint64(summary.iterations),
		HasExcluded: bool(summary.has_excluded),
	}
	for i, clock := range summary.inter_system_clock_s {
		value.InterSystemClockS[i] = float64(clock)
	}
	if value.HasExcluded {
		value.Excluded = tokenFromC(summary.excluded)
	}
	return value, nil
}

func rtklibDOPFromC(value C.SidereonDop) Dop {
	return Dop{GDOP: float64(value.gdop), PDOP: float64(value.pdop), HDOP: float64(value.hdop), VDOP: float64(value.vdop), TDOP: float64(value.tdop)}
}

func AzimuthElevationRTKLIB(receiverM, satelliteM [3]float64) (AzimuthElevationRad, error) {
	var value C.SidereonAzimuthElevationRad
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_azimuth_elevation_rtklib((*C.double)(unsafe.Pointer(&receiverM)),
			(*C.double)(unsafe.Pointer(&satelliteM)), &value))
	})
	return AzimuthElevationRad{AzimuthRad: float64(value.azimuth_rad), ElevationRad: float64(value.elevation_rad)}, err
}

func TryAzimuthElevationRTKLIB(receiverM, satelliteM [3]float64) (AzimuthElevationRad, error) {
	var value C.SidereonAzimuthElevationRad
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_try_azimuth_elevation_rtklib((*C.double)(unsafe.Pointer(&receiverM)),
			(*C.double)(unsafe.Pointer(&satelliteM)), &value))
	})
	return AzimuthElevationRad{AzimuthRad: float64(value.azimuth_rad), ElevationRad: float64(value.elevation_rad)}, err
}

func DOPRTKLIB(angles []AzimuthElevationRad, elevationMaskRad float64) (Dop, error) {
	rows := orbitMap(angles, func(value AzimuthElevationRad) C.SidereonAzimuthElevationRad {
		return C.SidereonAzimuthElevationRad{azimuth_rad: C.double(value.AzimuthRad), elevation_rad: C.double(value.ElevationRad)}
	})
	var value C.SidereonDop
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_dop_rtklib(unsafe.SliceData(rows), C.size_t(len(rows)), C.double(elevationMaskRad), &value))
	})
	return rtklibDOPFromC(value), err
}
