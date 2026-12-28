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

func satelliteInputs(satellites ...*Sgp4Satellite) ([]nativeHandleInput, error) {
	inputs := make([]nativeHandleInput, len(satellites))
	for i, satellite := range satellites {
		if satellite == nil {
			return nil, ErrClosed
		}
		inputs[i].positioning = satellite.handle
	}
	return inputs, nil
}

func withSatellites(satellites []*Sgp4Satellite, call func([]unsafe.Pointer) error) error {
	inputs, err := satelliteInputs(satellites...)
	if err != nil {
		return err
	}
	err = withNativeHandles(inputs, call)
	runtime.KeepAlive(satellites)
	return err
}

// withTCAForceOptions gives call the force options, or nil without them.
func withTCAForceOptions(input *TCAForceOptions, call func(*C.SidereonTcaForceOptions) error) error {
	if input == nil {
		return call(nil)
	}
	_, err := withPropagationEnvironment(nil, input.Environment, func(_ []unsafe.Pointer, environment *C.SidereonStatePropagationEnvironment) (struct{}, error) {
		options := C.SidereonTcaForceOptions{
			force_components:         cForceModelComponents(input.ForceComponents),
			gravity_tide_system:      environment.gravity_tide_system,
			solar_shadow:             environment.solar_shadow,
			earth_radiation_pressure: environment.earth_radiation_pressure,
		}
		return struct{}{}, call(&options)
	})
	return err
}

func cTCAPropagatedCovarianceOptionsV2(value TCAPropagatedCovariancePCOptions) (C.SidereonTcaPropagatedCovariancePcOptionsV2, error) {
	base, err := cTCAPropagatedCovariancePCOptions(value)
	if err != nil {
		return C.SidereonTcaPropagatedCovariancePcOptionsV2{}, err
	}
	out := C.SidereonTcaPropagatedCovariancePcOptionsV2{abi_version: C.SIDEREON_TCA_PROPAGATED_COVARIANCE_PC_OPTIONS_V2_ABI, base: base}
	out.process_noise.kind = C.SIDEREON_PROCESS_NOISE_KIND_NONE
	if noise := value.ProcessNoise; noise != nil {
		out.process_noise = C.SidereonProcessNoise{
			kind: C.uint32_t(noise.Kind), q_radial_km2_s3: C.double(noise.RadialKm2S3),
			q_transverse_km2_s3: C.double(noise.TransverseKm2S3), q_normal_km2_s3: C.double(noise.NormalKm2S3),
		}
	}
	return out, nil
}

// FindSatelliteTCACandidates finds the closest approaches of two satellites.
func FindSatelliteTCACandidates(primary, secondary *Sgp4Satellite, window TCAWindow, options *TCAFinderOptions) ([]TCACandidate, error) {
	finder, err := cTCAFinderOptionsOrDefault(options)
	if err != nil {
		return nil, err
	}
	var out []TCACandidate
	err = withSatellites([]*Sgp4Satellite{primary, secondary}, func(pointers []unsafe.Pointer) error {
		rows, err := orbitReadRows("closest approaches", func(out *C.SidereonTcaCandidate, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_find_tca_candidates((*C.SidereonSgp4Satellite)(pointers[0]), (*C.SidereonSgp4Satellite)(pointers[1]),
				C.double(window.StartWhole), C.double(window.StartFraction), C.double(window.EndWhole), C.double(window.EndFraction), &finder, out, length, written, required)
		})
		out = orbitMap(rows, tcaCandidateFromC)
		return err
	})
	return out, err
}

// FindSatelliteTCAConjunctions finds the closest approaches of two satellites with their collision probabilities.
func FindSatelliteTCAConjunctions(primary, secondary *Sgp4Satellite, window TCAWindow, options *TCAFinderOptions, pcOptions TCAPCOptionsV2) ([]TCAConjunction, error) {
	finder, err := cTCAFinderOptionsOrDefault(options)
	if err != nil {
		return nil, err
	}
	pc := cTCAPCOptionsV2(pcOptions)
	var out []TCAConjunction
	err = withSatellites([]*Sgp4Satellite{primary, secondary}, func(pointers []unsafe.Pointer) error {
		rows, err := orbitReadRows("conjunctions", func(out *C.SidereonTcaConjunction, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_find_tca_conjunctions((*C.SidereonSgp4Satellite)(pointers[0]), (*C.SidereonSgp4Satellite)(pointers[1]),
				C.double(window.StartWhole), C.double(window.StartFraction), C.double(window.EndWhole), C.double(window.EndFraction), &finder, &pc, out, length, written, required)
		})
		out = orbitMap(rows, tcaConjunctionFromC)
		return err
	})
	return out, err
}

// FindSatelliteTCAConjunctionsWithPropagatedCovariance is FindSatelliteTCAConjunctions with propagated covariances.
func FindSatelliteTCAConjunctionsWithPropagatedCovariance(primary, secondary *Sgp4Satellite, window TCAWindow, options *TCAFinderOptions, pcOptions TCAPropagatedCovariancePCOptions) ([]TCAConjunction, error) {
	finder, err := cTCAFinderOptionsOrDefault(options)
	if err != nil {
		return nil, err
	}
	pc, err := cTCAPropagatedCovarianceOptionsV2(pcOptions)
	if err != nil {
		return nil, err
	}
	var out []TCAConjunction
	err = withSatellites([]*Sgp4Satellite{primary, secondary}, func(pointers []unsafe.Pointer) error {
		return withTCAForceOptions(pcOptions.ForceOptions, func(force *C.SidereonTcaForceOptions) error {
			rows, err := orbitReadRows("conjunctions", func(out *C.SidereonTcaConjunction, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_find_tca_conjunctions_with_propagated_covariance((*C.SidereonSgp4Satellite)(pointers[0]), (*C.SidereonSgp4Satellite)(pointers[1]),
					C.double(window.StartWhole), C.double(window.StartFraction), C.double(window.EndWhole), C.double(window.EndFraction), &finder, &pc, force, out, length, written, required)
			})
			out = orbitMap(rows, tcaConjunctionFromC)
			return err
		})
	})
	return out, err
}

// TCACollisionProbabilityWithPropagatedCovariance gives the collision probability of a known closest approach.
func TCACollisionProbabilityWithPropagatedCovariance(primary, secondary *Sgp4Satellite, candidate TCACandidate, pcOptions TCAPropagatedCovariancePCOptions) (TCAConjunction, error) {
	pc, err := cTCAPropagatedCovarianceOptionsV2(pcOptions)
	if err != nil {
		return TCAConjunction{}, err
	}
	raw := C.SidereonTcaCandidate{
		tca_time_jd_whole: C.double(candidate.TCATimeJDWhole), tca_time_jd_fraction: C.double(candidate.TCATimeJDFraction),
		tca_seconds_since_window_start: C.double(candidate.TCASecondsSinceWindowStart), miss_distance_km: C.double(candidate.MissDistanceKm),
		relative_position_km: vector3C(candidate.RelativePositionKm), relative_velocity_km_s: vector3C(candidate.RelativeVelocityKmPerS),
	}
	var out C.SidereonTcaConjunction
	err = withSatellites([]*Sgp4Satellite{primary, secondary}, func(pointers []unsafe.Pointer) error {
		return withTCAForceOptions(pcOptions.ForceOptions, func(force *C.SidereonTcaForceOptions) error {
			return statusCall(func() C.enum_SidereonStatus {
				return C.sidereon_tca_collision_probability_with_propagated_covariance((*C.SidereonSgp4Satellite)(pointers[0]), (*C.SidereonSgp4Satellite)(pointers[1]), &raw, &pc, force, &out)
			})
		})
	})
	if err != nil {
		return TCAConjunction{}, err
	}
	return tcaConjunctionFromC(out), nil
}

// withSatelliteList gives call the primary satellite and a list of the others in memory of C.
func withSatelliteList(primary *Sgp4Satellite, secondaries []*Sgp4Satellite, call func(*C.SidereonSgp4Satellite, **C.SidereonSgp4Satellite) error) error {
	return withSatellites(append([]*Sgp4Satellite{primary}, secondaries...), func(pointers []unsafe.Pointer) error {
		var alloc cRtkAlloc
		defer alloc.close()
		list, err := allocRows[*C.SidereonSgp4Satellite](&alloc, len(secondaries), "secondary satellites")
		if err != nil {
			return err
		}
		for i, pointer := range pointers[1:] {
			list[i] = (*C.SidereonSgp4Satellite)(pointer)
		}
		return call((*C.SidereonSgp4Satellite)(pointers[0]), firstRow(list))
	})
}

func screeningHits(rows []C.SidereonTcaScreeningHit) ([]TCAScreeningHit, error) {
	out := make([]TCAScreeningHit, len(rows))
	for i, row := range rows {
		var err error
		if out[i], err = screeningHitFromC(row); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func screeningConjunctionHits(rows []C.SidereonTcaScreeningConjunctionHit) ([]TCAScreeningConjunctionHit, error) {
	out := make([]TCAScreeningConjunctionHit, len(rows))
	for i, row := range rows {
		var err error
		if out[i], err = screeningConjunctionHitFromC(row); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// ScreenSatelliteTCACandidates screens a satellite against a list.
func ScreenSatelliteTCACandidates(primary *Sgp4Satellite, secondaries []*Sgp4Satellite, window TCAWindow, thresholdKm float64, options *TCAFinderOptions, parallel bool) ([]TCAScreeningHit, error) {
	finder, err := cTCAFinderOptionsOrDefault(options)
	if err != nil {
		return nil, err
	}
	var hits []TCAScreeningHit
	err = withSatelliteList(primary, secondaries, func(first *C.SidereonSgp4Satellite, list **C.SidereonSgp4Satellite) error {
		rows, err := orbitReadRows("screening hits", func(out *C.SidereonTcaScreeningHit, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_screen_tca_candidates(first, list, C.size_t(len(secondaries)),
				C.double(window.StartWhole), C.double(window.StartFraction), C.double(window.EndWhole), C.double(window.EndFraction),
				C.double(thresholdKm), &finder, C.bool(parallel), out, length, written, required)
		})
		if err != nil {
			return err
		}
		hits, err = screeningHits(rows)
		return err
	})
	return hits, err
}

// ScreenSatelliteTCAConjunctions screens a satellite against a list, with collision probabilities.
func ScreenSatelliteTCAConjunctions(primary *Sgp4Satellite, secondaries []*Sgp4Satellite, window TCAWindow, thresholdKm float64, options *TCAFinderOptions, pcOptions TCAPCOptionsV2, parallel bool) ([]TCAScreeningConjunctionHit, error) {
	finder, err := cTCAFinderOptionsOrDefault(options)
	if err != nil {
		return nil, err
	}
	pc := cTCAPCOptionsV2(pcOptions)
	var hits []TCAScreeningConjunctionHit
	err = withSatelliteList(primary, secondaries, func(first *C.SidereonSgp4Satellite, list **C.SidereonSgp4Satellite) error {
		rows, err := orbitReadRows("screening conjunctions", func(out *C.SidereonTcaScreeningConjunctionHit, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_screen_tca_conjunctions(first, list, C.size_t(len(secondaries)),
				C.double(window.StartWhole), C.double(window.StartFraction), C.double(window.EndWhole), C.double(window.EndFraction),
				C.double(thresholdKm), &finder, &pc, C.bool(parallel), out, length, written, required)
		})
		if err != nil {
			return err
		}
		hits, err = screeningConjunctionHits(rows)
		return err
	})
	return hits, err
}

func satelliteCovarianceToC(pointer unsafe.Pointer, covariance [6][6]float64) C.SidereonTcaSatelliteWithCovariance {
	out := C.SidereonTcaSatelliteWithCovariance{satellite: (*C.SidereonSgp4Satellite)(pointer)}
	for i, row := range covariance {
		for j, value := range row {
			out.covariance0[i][j] = C.double(value)
		}
	}
	return out
}

// ScreenSatelliteTCAConjunctionsWithPropagatedCovariance screens the first satellite against the others.
// covariances has one covariance per satellite.
func ScreenSatelliteTCAConjunctionsWithPropagatedCovariance(satellites []*Sgp4Satellite, covariances [][6][6]float64, window TCAWindow, thresholdKm float64, options *TCAFinderOptions, pcOptions TCAPropagatedCovariancePCOptions, parallel bool) ([]TCAScreeningConjunctionHit, error) {
	if len(satellites) == 0 || len(covariances) != len(satellites) {
		return nil, invalidArgument("satellite and covariance counts differ")
	}
	finder, err := cTCAFinderOptionsOrDefault(options)
	if err != nil {
		return nil, err
	}
	pc, err := cTCAPropagatedCovarianceOptionsV2(pcOptions)
	if err != nil {
		return nil, err
	}
	var hits []TCAScreeningConjunctionHit
	err = withSatellites(satellites, func(pointers []unsafe.Pointer) error {
		var alloc cRtkAlloc
		defer alloc.close()
		list, err := allocRows[C.SidereonTcaSatelliteWithCovariance](&alloc, len(satellites), "satellites with covariances")
		if err != nil {
			return err
		}
		for i, pointer := range pointers {
			list[i] = satelliteCovarianceToC(pointer, covariances[i])
		}
		return withTCAForceOptions(pcOptions.ForceOptions, func(force *C.SidereonTcaForceOptions) error {
			rows, err := orbitReadRows("screening conjunctions", func(out *C.SidereonTcaScreeningConjunctionHit, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_screen_tca_conjunctions_with_propagated_covariance(&list[0], firstRow(list[1:]), C.size_t(len(list)-1),
					C.double(window.StartWhole), C.double(window.StartFraction), C.double(window.EndWhole), C.double(window.EndFraction),
					C.double(thresholdKm), &finder, &pc, force, C.bool(parallel), out, length, written, required)
			})
			if err != nil {
				return err
			}
			hits, err = screeningConjunctionHits(rows)
			return err
		})
	})
	return hits, err
}

func releaseTCACatalogReport(pointer unsafe.Pointer) {
	C.sidereon_tca_catalog_report_free((*C.SidereonTcaCatalogScreeningReport)(pointer))
}

// ScreenTCASatelliteCatalog screens every pair of a list of satellites.
func ScreenTCASatelliteCatalog(catalog []TCACatalogSatellite, window TCAWindow, thresholdKm float64, options *TCACatalogScreeningOptions) (*TCACatalogScreeningReport, error) {
	satellites := make([]*Sgp4Satellite, len(catalog))
	for i, entry := range catalog {
		satellites[i] = entry.Satellite
	}
	var optionsC *C.SidereonTcaCatalogScreeningOptionsV1
	if options != nil {
		optionsC = &C.SidereonTcaCatalogScreeningOptionsV1{finder: cTCAFinderOptions(options.Finder), max_grid_memory_bytes: C.uint64_t(options.MaxGridMemoryBytes)}
		if options.Parallel {
			optionsC.parallel = 1
		}
	}
	var handle *positioningHandle
	err := withSatellites(satellites, func(pointers []unsafe.Pointer) error {
		var alloc cRtkAlloc
		defer alloc.close()
		list, err := allocRows[C.SidereonTcaCatalogSatellite](&alloc, len(catalog), "catalog satellites")
		if err != nil {
			return err
		}
		for i, pointer := range pointers {
			name, err := alloc.cstring(catalog[i].Name, "catalog satellite name")
			if err != nil {
				return err
			}
			list[i] = C.SidereonTcaCatalogSatellite{name: name, satellite: (*C.SidereonSgp4Satellite)(pointer)}
		}
		handle, err = ownedHandle("catalog screening", releaseTCACatalogReport, func(out **C.SidereonTcaCatalogScreeningReport) C.enum_SidereonStatus {
			return C.sidereon_screen_tca_satellite_catalog(firstRow(list), C.size_t(len(list)),
				C.double(window.StartWhole), C.double(window.StartFraction), C.double(window.EndWhole), C.double(window.EndFraction), C.double(thresholdKm), optionsC, out)
		})
		return err
	})
	if err != nil {
		return nil, err
	}
	return &TCACatalogScreeningReport{handle: handle}, nil
}

// DefaultCatalogScreeningOptions gives the defaults of ScreenStateVectorCatalog.
func DefaultCatalogScreeningOptions() (CatalogScreeningOptions, error) {
	var raw C.SidereonCatalogScreeningOptions
	err := statusCall(func() C.enum_SidereonStatus { return C.sidereon_catalog_screening_options_init(&raw) })
	return CatalogScreeningOptions{MissThresholdKm: float64(raw.miss_threshold_km), PCThreshold: float64(raw.pc_threshold), Method: uint32(raw.method)}, err
}

func catalogPairFromC(raw C.SidereonCatalogPair) (CatalogPair, error) {
	first, err := sizeTToInt(raw.first_index, "first index")
	if err != nil {
		return CatalogPair{}, err
	}
	second, err := sizeTToInt(raw.second_index, "second index")
	return CatalogPair{FirstIndex: first, SecondIndex: second, MissKm: float64(raw.miss_km)}, err
}

// ScreenCatalogPairs lists the pairs of positions within a distance.
func ScreenCatalogPairs(positionsKm [][3]float64, thresholdKm float64) ([]CatalogPair, error) {
	positions := make([]C.SidereonVector3, len(positionsKm))
	for i, position := range positionsKm {
		positions[i].xyz = vector3C(position)
	}
	rows, err := orbitReadRows("catalog pairs", func(out *C.SidereonCatalogPair, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_screen_catalog_pairs(firstRow(positions), C.size_t(len(positions)), C.double(thresholdKm), out, length, written, required)
	})
	if err != nil {
		return nil, err
	}
	pairs := make([]CatalogPair, len(rows))
	for i, row := range rows {
		if pairs[i], err = catalogPairFromC(row); err != nil {
			return nil, err
		}
	}
	return pairs, nil
}

// ScreenStateVectorCatalog screens the pairs of a catalog of state vectors.
func ScreenStateVectorCatalog(objects []CatalogStateVector, options *CatalogScreeningOptions) ([]CatalogScreeningRow, error) {
	list := make([]C.SidereonCatalogStateVector, len(objects))
	for i, object := range objects {
		list[i] = C.SidereonCatalogStateVector{position_km: vector3C(object.PositionKm), velocity_km_s: vector3C(object.VelocityKmPerS), hard_body_radius_km: C.double(object.HardBodyRadiusKm)}
		for j, row := range object.CovarianceKm2 {
			list[i].covariance_km2[j] = vector3C(row)
		}
	}
	var optionsC *C.SidereonCatalogScreeningOptions
	if options != nil {
		optionsC = &C.SidereonCatalogScreeningOptions{miss_threshold_km: C.double(options.MissThresholdKm), pc_threshold: C.double(options.PCThreshold), method: C.uint32_t(options.Method)}
	}
	var result []CatalogScreeningRow
	err := withCThreadError(func() error {
		var screening *C.SidereonCatalogScreening
		defer func() { C.sidereon_catalog_screening_free(screening) }()
		if err := statusErrorLocked(uint32(C.sidereon_screen_state_vector_catalog(firstRow(list), C.size_t(len(list)), optionsC, &screening))); err != nil {
			return err
		}
		rows, err := copyRowsLocked("catalog screening", func(out *C.SidereonCatalogScreeningRow, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_catalog_screening_rows(screening, out, length, written, required)
		})
		if err != nil {
			return err
		}
		result = make([]CatalogScreeningRow, len(rows))
		for i, row := range rows {
			result[i] = CatalogScreeningRow{HasProbability: bool(row.has_probability), Probability: collisionPCFromC(row.probability)}
			if result[i].Pair, err = catalogPairFromC(row.pair); err != nil {
				return err
			}
			if row.has_probability {
				continue
			}
			result[i].Error, err = copyNativeBytesLocked("catalog screening error", func(out *C.uint8_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_catalog_screening_error_payload(screening, C.size_t(i), out, length, written, required)
			})
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
