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
	"time"
	"unsafe"
)

const (
	VisibilityHiddenValue  uint32 = C.SIDEREON_VISIBILITY_HIDDEN
	VisibilityVisibleValue uint32 = C.SIDEREON_VISIBILITY_VISIBLE
	VisibilityFailedValue  uint32 = C.SIDEREON_VISIBILITY_FAILED
)

// ownedHandle runs a function of C that makes a handle and gives it an owner. P is the
// pointer type of the handle.
func ownedHandle[P any](label string, release func(unsafe.Pointer), call func(*P) C.enum_SidereonStatus) (*positioningHandle, error) {
	var out P
	err := statusCall(func() C.enum_SidereonStatus { return call(&out) })
	pointer := *(*unsafe.Pointer)(unsafe.Pointer(&out))
	if err != nil {
		if pointer != nil {
			withCThread(func() { release(pointer) })
		}
		return nil, err
	}
	if pointer == nil {
		return nil, missingNativeHandle(label)
	}
	return newPositioningHandle(pointer, release), nil
}

func ommElementSetToC(value OMMElementSet) C.SidereonOmmElementSet {
	return C.SidereonOmmElementSet{
		epoch_whole: C.double(value.EpochWhole), epoch_fraction: C.double(value.EpochFraction),
		bstar:                   C.double(value.BStar),
		mean_motion_dot_present: C.bool(value.MeanMotionDotPresent), mean_motion_dot: C.double(value.MeanMotionDot),
		mean_motion_double_dot_present: C.bool(value.MeanMotionDoubleDotPresent), mean_motion_double_dot: C.double(value.MeanMotionDoubleDot),
		eccentricity: C.double(value.Eccentricity), argument_of_perigee_deg: C.double(value.ArgumentOfPerigeeDeg),
		inclination_deg: C.double(value.InclinationDeg), mean_anomaly_deg: C.double(value.MeanAnomalyDeg),
		mean_motion_rev_per_day: C.double(value.MeanMotionRevPerDay), right_ascension_deg: C.double(value.RightAscensionDeg),
		catalog_number_present: C.bool(value.CatalogNumberPresent), catalog_number: C.uint32_t(value.CatalogNumber),
		omm_epoch_days_present: C.bool(value.OMMEpochDaysPresent), omm_epoch_days: C.double(value.OMMEpochDays),
	}
}

// Sgp4SatelliteFromElements prepares a satellite from elements.
func Sgp4SatelliteFromElements(elements OMMElementSet, opsMode uint32) (*Sgp4Satellite, error) {
	raw := ommElementSetToC(elements)
	var out *C.SidereonSgp4Satellite
	err := callSGP4Status(func() uint32 {
		return uint32(C.sidereon_sgp4_satellite_from_elements(&raw, C.uint32_t(opsMode), &out))
	})
	if err != nil {
		if out != nil {
			withCThread(func() { C.sidereon_sgp4_satellite_free(out) })
		}
		return nil, err
	}
	if out == nil {
		return nil, missingNativeHandle("SGP4 satellite from elements")
	}
	return &Sgp4Satellite{handle: newPositioningHandle(unsafe.Pointer(out), releaseSgp4Satellite)}, nil
}

// Sgp4Satellite makes a satellite with the elements and the operation mode of the TLE.
func (t *TLE) Sgp4Satellite() (*Sgp4Satellite, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	var handle *positioningHandle
	err := t.handle.with(func(pointer unsafe.Pointer) (err error) {
		handle, err = ownedHandle("SGP4 satellite of a TLE", releaseSgp4Satellite, func(out **C.SidereonSgp4Satellite) C.enum_SidereonStatus {
			return C.sidereon_sgp4_satellite_from_tle((*C.SidereonTle)(pointer), out)
		})
		return err
	})
	runtime.KeepAlive(t)
	if err != nil {
		return nil, err
	}
	return &Sgp4Satellite{handle: handle}, nil
}

// Elements reads the elements that the satellite was prepared from.
func (s *Sgp4Satellite) Elements() (OMMElementSet, error) {
	if s == nil || s.handle == nil {
		return OMMElementSet{}, ErrClosed
	}
	var raw C.SidereonOmmElementSet
	err := s.handle.with(func(pointer unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_sgp4_satellite_element_set((*C.SidereonSgp4Satellite)(pointer), &raw)
		})
	})
	runtime.KeepAlive(s)
	if err != nil {
		return OMMElementSet{}, err
	}
	return ommElementSetFromC(raw), nil
}

// TLE makes a TLE handle of the satellite. An empty id takes its catalog number.
func (s *Sgp4Satellite) TLE(id string) (*TLE, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	var alloc cRtkAlloc
	defer alloc.close()
	var idC *C.char
	if id != "" {
		var err error
		if idC, err = alloc.cstring(id, "satellite id"); err != nil {
			return nil, err
		}
	}
	var handle *positioningHandle
	err := s.handle.with(func(pointer unsafe.Pointer) (err error) {
		handle, err = ownedHandle("TLE of an SGP4 satellite", releaseTLE, func(out **C.SidereonTle) C.enum_SidereonStatus {
			return C.sidereon_tle_from_sgp4_satellite((*C.SidereonSgp4Satellite)(pointer), idC, out)
		})
		return err
	})
	runtime.KeepAlive(s)
	if err != nil {
		return nil, err
	}
	return &TLE{handle: handle}, nil
}

// EncodeTLECatalogNumber writes a catalog number in the five characters of a TLE.
func EncodeTLECatalogNumber(number uint32) (string, error) {
	var field [6]C.char
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_tle_encode_catalog_number(C.uint32_t(number), &field[0])
	})
	if err != nil {
		return "", err
	}
	return cChars(&field[0], len(field)), nil
}

// DecodeTLECatalogNumber reads the catalog number of a TLE field.
func DecodeTLECatalogNumber(field string) (uint32, error) {
	var alloc cRtkAlloc
	defer alloc.close()
	text, err := alloc.cstring(field, "catalog number")
	if err != nil {
		return 0, err
	}
	var number C.uint32_t
	err = statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_tle_decode_catalog_number(text, &number)
	})
	return uint32(number), err
}

// TLELineChecksum gives the checksum digit of a TLE line.
func TLELineChecksum(line string) (int, error) {
	var alloc cRtkAlloc
	defer alloc.close()
	text, err := alloc.cstring(line, "TLE line")
	if err != nil {
		return 0, err
	}
	var digit C.uint8_t
	err = statusCall(func() C.enum_SidereonStatus { return C.sidereon_tle_line_checksum(text, &digit) })
	return int(digit), err
}

func int32FromInt(value int, label string) (C.int32_t, error) {
	if int64(value) != int64(int32(value)) {
		return 0, invalidArgument(label + " does not fit its C type")
	}
	return C.int32_t(value), nil
}

// EncodeTLE writes the two lines of an element set.
func EncodeTLE(value TLEMetadata) (TLELines, error) {
	raw := C.SidereonTleMetadata{
		epoch_day_of_year: C.double(value.EpochDayOfYear), inclination_deg: C.double(value.InclinationDeg),
		raan_deg: C.double(value.RAANDeg), eccentricity: C.double(value.Eccentricity),
		arg_perigee_deg: C.double(value.ArgumentOfPerigeeDeg), mean_anomaly_deg: C.double(value.MeanAnomalyDeg),
		mean_motion_rev_per_day: C.double(value.MeanMotionRevPerDay), mean_motion_dot: C.double(value.MeanMotionDot),
		mean_motion_double_dot: C.double(value.MeanMotionDoubleDot), bstar: C.double(value.BStar),
		has_ephemeris_type: C.bool(value.HasEphemerisType), has_elset_number: C.bool(value.HasElementSetNumber),
		has_rev_number: C.bool(value.HasRevolutionNumber),
	}
	for _, number := range []struct {
		out   *C.int32_t
		value int
		label string
	}{
		{&raw.epoch_year, value.EpochYear, "TLE epoch year"}, {&raw.ephemeris_type, value.EphemerisType, "TLE ephemeris type"},
		{&raw.elset_number, value.ElementSetNumber, "TLE element set number"}, {&raw.rev_number, value.RevolutionNumber, "TLE revolution number"},
	} {
		var err error
		if *number.out, err = int32FromInt(number.value, number.label); err != nil {
			return TLELines{}, err
		}
	}
	for _, text := range []struct {
		out   []C.char
		value string
		label string
	}{
		{raw.catalog_number[:], value.CatalogNumber, "TLE catalog number"},
		{raw.classification[:], value.Classification, "TLE classification"},
		{raw.international_designator[:], value.InternationalDesignator, "TLE international designator"},
	} {
		if err := rejectEmbeddedNUL(text.value, text.label); err != nil {
			return TLELines{}, err
		}
		if len(text.value) >= len(text.out) {
			return TLELines{}, invalidArgument(text.label + " is too long")
		}
		for i := range len(text.value) {
			text.out[i] = C.char(text.value[i])
		}
	}
	var lines C.SidereonTleLines
	err := statusCall(func() C.enum_SidereonStatus { return C.sidereon_tle_encode(&raw, &lines) })
	if err != nil {
		return TLELines{}, err
	}
	return TLELines{Line1: cTLEString(&lines.line1.bytes[0]), Line2: cTLEString(&lines.line2.bytes[0])}, nil
}

func lookAngleOptionsPointer(options *LookAngleOptions) *C.SidereonLookAngleOptionsV1 {
	if options == nil {
		return nil
	}
	raw := cLookAngleOptions(*options)
	return &raw
}

func exactPassOptionsPointer(options *ExactPassOptions) *C.SidereonExactPassOptionsV1 {
	if options == nil {
		return nil
	}
	raw := cExactPassOptions(*options)
	return &raw
}

// FindPassesWithValidity finds passes with a stated treatment of instants outside the UT1 table.
func (t *TLE) FindPassesWithValidity(station GroundStation, startUnixUS, endUnixUS int64, options *ExactPassOptions) (*PassList, uint32, error) {
	if t == nil || t.handle == nil {
		return nil, 0, ErrClosed
	}
	stationC, optionsC := cGroundStation(station), exactPassOptionsPointer(options)
	var degraded C.uint32_t
	var handle *positioningHandle
	err := t.handle.with(func(pointer unsafe.Pointer) (err error) {
		handle, err = ownedHandle("pass search", releasePassList, func(out **C.SidereonPassList) C.enum_SidereonStatus {
			return C.sidereon_tle_find_passes_with_validity((*C.SidereonTle)(pointer), &stationC, C.int64_t(startUnixUS), C.int64_t(endUnixUS), optionsC, &degraded, out)
		})
		return err
	})
	runtime.KeepAlive(t)
	if err != nil {
		return nil, 0, err
	}
	return &PassList{handle: handle}, uint32(degraded), nil
}

// GroundTrackWithValidity computes a ground track with a stated treatment of instants outside the UT1 table.
func (t *TLE) GroundTrackWithValidity(epochs []time.Time, options *LookAngleOptions) (*GroundTrack, uint32, error) {
	if t == nil || t.handle == nil {
		return nil, 0, ErrClosed
	}
	instants, err := unixEpochs(epochs)
	if err != nil {
		return nil, 0, err
	}
	optionsC := lookAngleOptionsPointer(options)
	var degraded C.uint32_t
	var handle *positioningHandle
	err = t.handle.with(func(pointer unsafe.Pointer) (err error) {
		handle, err = ownedHandle("ground track", releaseGroundTrack, func(out **C.SidereonGroundTrack) C.enum_SidereonStatus {
			return C.sidereon_tle_ground_track_with_validity((*C.SidereonTle)(pointer), firstRow(instants), C.size_t(len(instants)), optionsC, &degraded, out)
		})
		return err
	})
	runtime.KeepAlive(t)
	if err != nil {
		return nil, 0, err
	}
	return &GroundTrack{handle: handle}, uint32(degraded), nil
}

// GroundTracksWithValidity computes the ground tracks of several satellites, with the UT1 degradation of each.
func GroundTracksWithValidity(tles []*TLE, epochs []time.Time, options *LookAngleOptions, parallel bool) (*TLEBatchGroundTracks, []uint32, error) {
	instants, err := unixEpochs(epochs)
	if err != nil {
		return nil, nil, err
	}
	optionsC := lookAngleOptionsPointer(options)
	degraded := make([]C.uint32_t, len(tles))
	var handle *positioningHandle
	err = withTLEPointers(tles, func(pointers **C.SidereonTle) (err error) {
		handle, err = ownedHandle("ground tracks", releaseTLEBatchGroundTracks, func(out **C.SidereonTleBatchGroundTracks) C.enum_SidereonStatus {
			return C.sidereon_tle_batch_ground_tracks_with_validity(pointers, C.size_t(len(tles)), firstRow(instants), C.size_t(len(instants)), optionsC, C.bool(parallel), firstRow(degraded), out)
		})
		return err
	})
	runtime.KeepAlive(tles)
	if err != nil {
		return nil, nil, err
	}
	reasons := make([]uint32, len(degraded))
	for i, reason := range degraded {
		reasons[i] = uint32(reason)
	}
	return &TLEBatchGroundTracks{handle: handle}, reasons, nil
}

func visibleSatelliteFromC(raw C.SidereonVisibleSatellite) VisibleSatellite {
	return VisibleSatellite{
		CatalogNumber: C.GoString(&raw.catalog_number[0]),
		AzimuthDeg:    float64(raw.azimuth_deg), ElevationDeg: float64(raw.elevation_deg), RangeKm: float64(raw.range_km),
		PositionKm: vector3FromC(raw.position_km),
	}
}

// VisibilityOutcomes gives the visibility of each satellite from a station. Nil ids take those of the satellites.
func VisibilityOutcomes(tles []*TLE, ids []string, station GroundStation, epochUnixUS int64, minElevationDeg float64, options *LookAngleOptions) ([]VisibilityOutcome, uint32, error) {
	if ids != nil && len(ids) != len(tles) {
		return nil, 0, invalidArgument("satellite and id counts differ")
	}
	var alloc cRtkAlloc
	defer alloc.close()
	names, err := allocRows[*C.char](&alloc, len(ids), "satellite ids")
	if err != nil {
		return nil, 0, err
	}
	for i, id := range ids {
		if names[i], err = alloc.cstring(id, "satellite id"); err != nil {
			return nil, 0, err
		}
	}
	stationC, optionsC := cGroundStation(station), lookAngleOptionsPointer(options)
	var degraded C.uint32_t
	var result []VisibilityOutcome
	err = withTLEPointers(tles, func(pointers **C.SidereonTle) error {
		return withCThreadError(func() error {
			var outcomes *C.SidereonVisibilityOutcomes
			defer func() { C.sidereon_visibility_outcomes_free(outcomes) }()
			err := statusErrorLocked(uint32(C.sidereon_visibility_outcomes_from_satellites(pointers, firstRow(names), C.size_t(len(tles)), &stationC, C.int64_t(epochUnixUS), C.double(minElevationDeg), optionsC, &degraded, &outcomes)))
			if err != nil {
				return err
			}
			codes, err := copyRowsLocked("visibility", func(out *C.uint32_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_visibility_outcomes_codes(outcomes, out, length, written, required)
			})
			if err != nil {
				return err
			}
			result = make([]VisibilityOutcome, len(codes))
			for i, code := range codes {
				result[i].Code = uint32(code)
				switch code {
				case C.SIDEREON_VISIBILITY_VISIBLE:
					var row C.SidereonVisibleSatellite
					if err := statusErrorLocked(uint32(C.sidereon_visibility_outcomes_satellite(outcomes, C.size_t(i), &row))); err != nil {
						return err
					}
					result[i].Satellite = visibleSatelliteFromC(row)
				case C.SIDEREON_VISIBILITY_FAILED:
					result[i].Error, err = copyNativeBytesLocked("visibility error", func(out *C.uint8_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
						return C.sidereon_visibility_outcomes_error_payload(outcomes, C.size_t(i), out, length, written, required)
					})
					if err != nil {
						return err
					}
				}
			}
			return nil
		})
	})
	runtime.KeepAlive(tles)
	if err != nil {
		return nil, 0, err
	}
	return result, uint32(degraded), nil
}

// VisibleWithValidity finds the visible satellites with a stated treatment of an instant outside the UT1 table.
func (s *SatelliteConstellation) VisibleWithValidity(station GroundStation, epochUnixUS int64, minElevationDeg float64, options *LookAngleOptions) (*VisibleList, uint32, error) {
	if s == nil || s.handle == nil {
		return nil, 0, ErrClosed
	}
	stationC, optionsC := cGroundStation(station), lookAngleOptionsPointer(options)
	var degraded C.uint32_t
	var handle *positioningHandle
	err := s.handle.with(func(pointer unsafe.Pointer) (err error) {
		handle, err = ownedHandle("visible satellites", releaseVisibleList, func(out **C.SidereonVisibleList) C.enum_SidereonStatus {
			return C.sidereon_satellite_constellation_visible_with_validity((*C.SidereonSatelliteConstellation)(pointer), &stationC, C.int64_t(epochUnixUS), C.double(minElevationDeg), optionsC, &degraded, out)
		})
		return err
	})
	runtime.KeepAlive(s)
	if err != nil {
		return nil, 0, err
	}
	return &VisibleList{handle: handle}, uint32(degraded), nil
}

// GroundTracksWithValidity computes the ground tracks with a stated treatment of instants outside the UT1 table.
func (s *SatelliteConstellation) GroundTracksWithValidity(epochs []time.Time, options *LookAngleOptions) (*ConstellationGroundTracks, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	instants, err := unixEpochs(epochs)
	if err != nil {
		return nil, err
	}
	optionsC := lookAngleOptionsPointer(options)
	var handle *positioningHandle
	err = s.handle.with(func(pointer unsafe.Pointer) (err error) {
		handle, err = ownedHandle("constellation ground tracks", releaseTracks, func(out **C.SidereonSatelliteConstellationGroundTracks) C.enum_SidereonStatus {
			return C.sidereon_satellite_constellation_ground_tracks_with_validity((*C.SidereonSatelliteConstellation)(pointer), firstRow(instants), C.size_t(len(instants)), optionsC, out)
		})
		return err
	})
	runtime.KeepAlive(s)
	if err != nil {
		return nil, err
	}
	return &ConstellationGroundTracks{handle: handle}, nil
}

// UT1Degraded reads the UT1 degradation of the ground track of a satellite.
func (g *ConstellationGroundTracks) UT1Degraded(satellite int) (uint32, error) {
	if g == nil || g.handle == nil {
		return 0, ErrClosed
	}
	index, err := cSize(satellite, "satellite index")
	if err != nil {
		return 0, err
	}
	var degraded C.uint32_t
	err = g.handle.with(func(pointer unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_satellite_constellation_ground_tracks_ut1_degraded((*C.SidereonSatelliteConstellationGroundTracks)(pointer), index, &degraded)
		})
	})
	runtime.KeepAlive(g)
	return uint32(degraded), err
}

// PassesWithValidity finds the passes with a stated treatment of instants outside the UT1 table.
func (s *SatelliteConstellation) PassesWithValidity(station GroundStation, startUnixUS, endUnixUS int64, options *ExactPassOptions) (*ConstellationPasses, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	stationC, optionsC := cGroundStation(station), exactPassOptionsPointer(options)
	var handle *positioningHandle
	err := s.handle.with(func(pointer unsafe.Pointer) (err error) {
		handle, err = ownedHandle("constellation passes", releaseFleetPasses, func(out **C.SidereonSatelliteConstellationPasses) C.enum_SidereonStatus {
			return C.sidereon_satellite_constellation_passes_with_validity((*C.SidereonSatelliteConstellation)(pointer), &stationC, C.int64_t(startUnixUS), C.int64_t(endUnixUS), optionsC, out)
		})
		return err
	})
	runtime.KeepAlive(s)
	if err != nil {
		return nil, err
	}
	return &ConstellationPasses{handle: handle}, nil
}

// UT1Degraded reads the UT1 degradation of the pass search of a satellite.
func (p *ConstellationPasses) UT1Degraded(satellite int) (uint32, error) {
	if p == nil || p.handle == nil {
		return 0, ErrClosed
	}
	index, err := cSize(satellite, "satellite index")
	if err != nil {
		return 0, err
	}
	var degraded C.uint32_t
	err = p.handle.with(func(pointer unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_satellite_constellation_passes_ut1_degraded((*C.SidereonSatelliteConstellationPasses)(pointer), index, &degraded)
		})
	})
	runtime.KeepAlive(p)
	return uint32(degraded), err
}

// CoverageLookAnglesWithValidity builds a coverage grid with a stated treatment of an instant outside the UT1 table.
func CoverageLookAnglesWithValidity(tles []*TLE, stations []GroundStation, epochUnixUS int64, options *LookAngleOptions) (*CoverageGrid, uint32, error) {
	var alloc cRtkAlloc
	defer alloc.close()
	places, err := allocRows[C.SidereonGroundStation](&alloc, len(stations), "coverage stations")
	if err != nil {
		return nil, 0, err
	}
	for i, station := range stations {
		places[i] = cGroundStation(station)
	}
	optionsC := lookAngleOptionsPointer(options)
	var degraded C.uint32_t
	var handle *positioningHandle
	err = withTLEPointers(tles, func(pointers **C.SidereonTle) (err error) {
		handle, err = ownedHandle("coverage grid", releaseCoverageGrid, func(out **C.SidereonCoverageGrid) C.enum_SidereonStatus {
			return C.sidereon_coverage_look_angles_with_validity(pointers, C.size_t(len(tles)), firstRow(places), C.size_t(len(places)), C.int64_t(epochUnixUS), optionsC, &degraded, out)
		})
		return err
	})
	runtime.KeepAlive(tles)
	if err != nil {
		return nil, 0, err
	}
	return &CoverageGrid{handle: handle}, uint32(degraded), nil
}

// VisibleOutcomes gives the visibility of each satellite and station, by rows of stations.
func (g *CoverageGrid) VisibleOutcomes(minElevationDeg float64) ([]uint32, error) {
	if g == nil || g.handle == nil {
		return nil, ErrClosed
	}
	var codes []uint32
	err := g.handle.with(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error {
			rows, err := copyRowsLocked("coverage visibility", func(out *C.uint32_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_coverage_grid_visible_outcomes((*C.SidereonCoverageGrid)(pointer), C.double(minElevationDeg), out, length, written, required)
			})
			if err != nil {
				return err
			}
			codes = make([]uint32, len(rows))
			for i, code := range rows {
				codes[i] = uint32(code)
			}
			return nil
		})
	})
	runtime.KeepAlive(g)
	return codes, err
}

// StationCoverage gives the coverage of each station.
func (g *CoverageGrid) StationCoverage(minElevationDeg float64) ([]StationCoverage, error) {
	if g == nil || g.handle == nil {
		return nil, ErrClosed
	}
	var values []StationCoverage
	err := g.handle.with(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error {
			rows, err := copyRowsLocked("station coverage", func(out *C.SidereonStationCoverage, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_coverage_grid_station_coverage((*C.SidereonCoverageGrid)(pointer), C.double(minElevationDeg), out, length, written, required)
			})
			if err != nil {
				return err
			}
			values = make([]StationCoverage, len(rows))
			for i, row := range rows {
				values[i] = StationCoverage{HasMaxElevationDeg: bool(row.has_max_elevation_deg), MaxElevationDeg: float64(row.max_elevation_deg)}
				if values[i].Visible, err = sizeTToInt(row.visible, "visible satellites"); err != nil {
					return err
				}
				if values[i].Failed, err = sizeTToInt(row.failed, "failed satellites"); err != nil {
					return err
				}
			}
			return nil
		})
	})
	runtime.KeepAlive(g)
	return values, err
}
