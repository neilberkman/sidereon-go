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

// AraimGeometryFromSppSolution forms the ARAIM geometry of a position solution and
// tells on which side of the UT1 table a satellite position was formed.
func AraimGeometryFromSppSolution(solution *SppSolutionHandle, src EphemerisSourceRef, tRxJ2000S float64) (NativeARAIMGeometry, uint32, error) {
	if solution == nil || solution.handle == nil {
		return NativeARAIMGeometry{}, 0, ErrClosed
	}
	var result NativeARAIMGeometry
	var degradation uint32
	target := lockTarget{key: uintptr(unsafe.Pointer(solution.handle)), lock: solution.handle.read}
	err := withEphemerisSourceRef(src, []lockTarget{target}, func(ref *C.SidereonEphemerisSourceRef, resolved map[uintptr]unsafe.Pointer) error {
		return withCThreadError(func() error {
			var geometry *C.SidereonAraimSolutionGeometry
			if err := statusErrorLocked(uint32(C.sidereon_araim_geometry_from_spp_solution((*C.SidereonSppSolution)(resolved[target.key]), ref, C.double(tRxJ2000S), &geometry))); err != nil {
				return err
			}
			defer C.sidereon_araim_solution_geometry_free(geometry)
			var side C.enum_SidereonUt1Degradation
			if err := statusErrorLocked(uint32(C.sidereon_araim_solution_geometry_ut1_degradation(geometry, &side))); err != nil {
				return err
			}
			degradation = uint32(side)
			var view C.SidereonAraimGeometry
			if err := statusErrorLocked(uint32(C.sidereon_araim_solution_geometry_view(geometry, &view))); err != nil {
				return err
			}
			result.Receiver = Geodetic{LatitudeRad: float64(view.receiver.lat_rad), LongitudeRad: float64(view.receiver.lon_rad), HeightM: float64(view.receiver.height_m)}
			for _, row := range unsafe.Slice(view.rows, int(view.row_count)) {
				result.Rows = append(result.Rows, NativeARAIMRow{
					SatelliteID: C.GoString(row.sat_id), System: uint32(row.system), ElevationRad: float64(row.elevation_rad),
					LineOfSight: LineOfSight{EX: float64(row.line_of_sight.e_x), EY: float64(row.line_of_sight.e_y), EZ: float64(row.line_of_sight.e_z)},
				})
			}
			for _, system := range unsafe.Slice(view.clock_systems, int(view.clock_system_count)) {
				result.ClockSystems = append(result.ClockSystems, uint32(system))
			}
			return nil
		})
	})
	runtime.KeepAlive(solution)
	if err != nil {
		return NativeARAIMGeometry{}, 0, err
	}
	return result, degradation, nil
}

// EnumerateAraimFaultModes lists the fault modes that ARAIM monitors.
func EnumerateAraimFaultModes(geometry NativeARAIMGeometry, ism NativeARAIMISM, allocation NativeARAIMAllocation) ([]AraimFaultHypothesis, error) {
	return withARAIMInputs(geometry, ism, allocation, func(geometry *C.SidereonAraimGeometry, ism *C.SidereonAraimIsm, allocation *C.SidereonAraimIntegrityAllocation) ([]AraimFaultHypothesis, error) {
		var result []AraimFaultHypothesis
		err := withCThreadError(func() error {
			var modes *C.SidereonAraimFaultHypotheses
			if err := statusErrorLocked(uint32(C.sidereon_araim_enumerate_fault_modes(geometry, ism, allocation, &modes))); err != nil {
				return err
			}
			defer C.sidereon_araim_fault_hypotheses_free(modes)
			rows, err := copyRowsLocked("ARAIM fault modes", func(out *C.SidereonAraimFaultHypothesis, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_araim_fault_hypotheses_rows(modes, out, length, written, required)
			})
			if err != nil {
				return err
			}
			result = make([]AraimFaultHypothesis, len(rows))
			for i, row := range rows {
				result[i] = AraimFaultHypothesis{HasExcludedConstellation: bool(row.has_excluded_constellation), ExcludedConstellation: uint32(row.excluded_constellation), Prior: float64(row.prior)}
				if result[i].ExcludedSatellites, err = copyNativeTokensLocked("ARAIM excluded satellites", func(out *C.SidereonSatelliteToken, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
					return C.sidereon_araim_fault_hypotheses_excluded_satellites(modes, C.size_t(i), out, length, written, required)
				}); err != nil {
					return err
				}
			}
			return nil
		})
		return result, err
	})
}
