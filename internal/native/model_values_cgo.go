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

const (
	AlmanacHealthyValue          uint32 = C.SIDEREON_ALMANAC_HEALTH_STATUS_HEALTHY
	AlmanacPartiallyHealthyValue uint32 = C.SIDEREON_ALMANAC_HEALTH_STATUS_PARTIALLY_HEALTHY
	AlmanacUnhealthyValue        uint32 = C.SIDEREON_ALMANAC_HEALTH_STATUS_UNHEALTHY
)

// oneNumber runs a function of C that gives one number.
func oneNumber(call func(out *C.double) C.enum_SidereonStatus) (float64, error) {
	var out C.double
	err := statusCall(func() C.enum_SidereonStatus { return call(&out) })
	return float64(out), err
}

func AtmosphereLocalSolarTime(second, longitudeDeg float64) (float64, error) {
	return oneNumber(func(out *C.double) C.enum_SidereonStatus {
		return C.sidereon_atmosphere_local_solar_time(C.double(second), C.double(longitudeDeg), out)
	})
}

func AtmosphereOptionsDefault() (options AtmosphereOptions, err error) {
	var out C.SidereonAtmosphereOptions
	err = statusCall(func() C.enum_SidereonStatus { return C.sidereon_atmosphere_options_init(&out) })
	for i, value := range out.switches {
		options.Switches[i] = int32(value)
	}
	options.AnomalousOxygenInTotal = bool(out.anomalous_oxygen_in_total)
	return options, err
}

func AtmosphereNRLMSISE00Detailed(input AtmosphereInput, options *AtmosphereOptions) (AtmosphereComposition, error) {
	inputC, err := atmosphereInputToC(input)
	if err != nil {
		return AtmosphereComposition{}, err
	}
	var optionsC *C.SidereonAtmosphereOptions
	if options != nil {
		optionsC = &C.SidereonAtmosphereOptions{anomalous_oxygen_in_total: C.bool(options.AnomalousOxygenInTotal)}
		for i, value := range options.Switches {
			optionsC.switches[i] = C.int32_t(value)
		}
	}
	var out C.SidereonAtmosphereComposition
	err = statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_atmosphere_nrlmsise00_detailed(&inputC, optionsC, &out)
	})
	return AtmosphereComposition{
		Helium: float64(out.helium), Oxygen: float64(out.oxygen), NitrogenMolecules: float64(out.nitrogen_molecules), OxygenMolecules: float64(out.oxygen_molecules),
		Argon: float64(out.argon), Hydrogen: float64(out.hydrogen), Nitrogen: float64(out.nitrogen), AnomalousOxygen: float64(out.anomalous_oxygen),
		MassDensity: float64(out.mass_density), ExosphericTemperatureK: float64(out.exospheric_temperature_k), TemperatureK: float64(out.temperature_k),
	}, err
}

// GeodesicEllipsoidPropertiesOf takes nil for WGS84.
func GeodesicEllipsoidPropertiesOf(e *GeodesicEllipsoid) (GeodesicEllipsoidProperties, error) {
	var out C.SidereonGeodesicEllipsoidProperties
	call := func(pointer unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_geodesic_ellipsoid_properties((*C.SidereonGeodesicEllipsoid)(pointer), &out)
		})
	}
	var err error
	if e == nil {
		err = call(nil)
	} else {
		err = e.handle.with(call)
	}
	runtime.KeepAlive(e)
	return GeodesicEllipsoidProperties{
		EquatorialRadiusM: float64(out.equatorial_radius_m), PolarRadiusM: float64(out.polar_radius_m),
		Flattening: float64(out.flattening), TotalAreaM2: float64(out.total_area_m2),
	}, err
}

func NewGRS80GeodesicEllipsoid() (*GeodesicEllipsoid, error) {
	handle, err := ownedHandle("GRS80 ellipsoid", func(pointer unsafe.Pointer) {
		C.sidereon_geodesic_ellipsoid_free((*C.SidereonGeodesicEllipsoid)(pointer))
	}, func(out **C.SidereonGeodesicEllipsoid) C.enum_SidereonStatus {
		return C.sidereon_geodesic_ellipsoid_grs80(out)
	})
	if err != nil {
		return nil, err
	}
	return &GeodesicEllipsoid{handle: handle}, nil
}

func (f *Geofence) with(call func(*C.SidereonGeofence) error) error {
	if f == nil {
		return ErrClosed
	}
	err := f.handle.with(func(pointer unsafe.Pointer) error { return call((*C.SidereonGeofence)(pointer)) })
	runtime.KeepAlive(f)
	return err
}

func (f *Geofence) EdgeCount() (int, error) {
	var out C.size_t
	err := f.with(func(fence *C.SidereonGeofence) error {
		return statusCall(func() C.enum_SidereonStatus { return C.sidereon_geofence_edge_count(fence, &out) })
	})
	if err != nil {
		return 0, err
	}
	return sizeTToInt(out, "number of edges")
}

func (f *Geofence) Vertices() (vertices []Geodetic, err error) {
	err = f.with(func(fence *C.SidereonGeofence) error {
		rows, err := orbitReadRows("geofence vertices", func(out *C.SidereonGeodetic, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_geofence_vertices(fence, out, n, w, r)
		})
		vertices = orbitMap(rows, geodeticFromC)
		return err
	})
	return vertices, err
}

func (f *Geofence) PlanarFastPathApplies(position Geodetic) (bool, error) {
	var out C.bool
	err := f.with(func(fence *C.SidereonGeofence) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_geofence_planar_fast_path_applies(fence, cGeodetic(position), &out)
		})
	})
	return bool(out), err
}

func (f *Geofence) DistancePlanarFast(position Geodetic) (float64, bool, uint32, error) {
	var (
		out     C.double
		present C.bool
		detail  uint32
	)
	err := f.with(func(fence *C.SidereonGeofence) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_geofence_distance_planar_fast(fence, cGeodetic(position), &detail, &present, &out)
		})
	})
	return float64(out), bool(present), detail, err
}

func (f *Geofence) Crossings(positions []Geodetic) (events []GeofenceCrossingEvent, detail uint32, err error) {
	track := orbitMap(positions, cGeodetic)
	err = f.with(func(fence *C.SidereonGeofence) error {
		rows, err := orbitReadRows("geofence crossings", func(out *C.SidereonGeofenceCrossingEvent, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_geofence_crossings(fence, firstRow(track), C.size_t(len(track)), &detail, out, n, w, r)
		})
		if err != nil {
			return err
		}
		events = make([]GeofenceCrossingEvent, len(rows))
		for i, row := range rows {
			index, err := sizeTToInt(row.sample_index, "sample of a crossing")
			if err != nil {
				return err
			}
			events[i] = GeofenceCrossingEvent{SampleIndex: index, Kind: uint32(row.kind), InsideProbability: float64(row.inside_probability)}
		}
		return nil
	})
	return events, detail, err
}

func CoarseOrthometricHeight(ellipsoidalHeightM, latitudeRad, longitudeRad float64) (float64, error) {
	return oneNumber(func(out *C.double) C.enum_SidereonStatus {
		return C.sidereon_coarse_orthometric_height_m(C.double(ellipsoidalHeightM), C.double(latitudeRad), C.double(longitudeRad), out)
	})
}

func CoarseEllipsoidalHeight(orthometricHeightM, latitudeRad, longitudeRad float64) (float64, error) {
	return oneNumber(func(out *C.double) C.enum_SidereonStatus {
		return C.sidereon_coarse_ellipsoidal_height_m(C.double(orthometricHeightM), C.double(latitudeRad), C.double(longitudeRad), out)
	})
}

func (g *GeoidGrid) with(call func(*C.SidereonGeoidGrid) error) error {
	if g == nil {
		return ErrClosed
	}
	err := g.handle.with(func(pointer unsafe.Pointer) error { return call((*C.SidereonGeoidGrid)(pointer)) })
	runtime.KeepAlive(g)
	return err
}

func (g *GeoidGrid) Info() (GeoidGridInfo, error) {
	var out C.SidereonGeoidGridInfo
	err := g.with(func(grid *C.SidereonGeoidGrid) error {
		return statusCall(func() C.enum_SidereonStatus { return C.sidereon_geoid_grid_info(grid, &out) })
	})
	if err != nil {
		return GeoidGridInfo{}, err
	}
	info := GeoidGridInfo{
		DLatDeg: float64(out.dlat_deg), DLonDeg: float64(out.dlon_deg), LatMinDeg: float64(out.lat_min_deg), LonMinDeg: float64(out.lon_min_deg),
		NodeLatMinDeg: float64(out.node_lat_min_deg), NodeLonMinDeg: float64(out.node_lon_min_deg),
		NodeLatMaxDeg: float64(out.node_lat_max_deg), NodeLonMaxDeg: float64(out.node_lon_max_deg), Registration: uint32(out.registration),
	}
	for _, count := range []struct {
		target *int
		value  C.size_t
	}{{&info.NLat, out.n_lat}, {&info.NLon, out.n_lon}, {&info.NoDataCount, out.nodata_count}} {
		if *count.target, err = sizeTToInt(count.value, "size of a geoid grid"); err != nil {
			return GeoidGridInfo{}, err
		}
	}
	return info, nil
}

func (g *GeoidGrid) Sample(row, column int) (float64, bool, error) {
	rowC, err := cSize(row, "row")
	if err != nil {
		return 0, false, err
	}
	columnC, err := cSize(column, "column")
	if err != nil {
		return 0, false, err
	}
	var (
		out     C.double
		present C.bool
	)
	err = g.with(func(grid *C.SidereonGeoidGrid) error {
		return statusCall(func() C.enum_SidereonStatus { return C.sidereon_geoid_grid_sample(grid, rowC, columnC, &present, &out) })
	})
	return float64(out), bool(present), err
}

func (v GNSSAlmanacRecord) DecodedHealth() (AlmanacHealth, error) {
	record := gnssAlmanacRecordToC(v)
	var out C.SidereonAlmanacHealth
	err := statusCall(func() C.enum_SidereonStatus { return C.sidereon_gnss_almanac_record_health(&record, &out) })
	return AlmanacHealth{
		Status: uint32(out.status), AllSignalsHealthy: bool(out.all_signals_healthy), HasGPS: bool(out.has_gps),
		GPSNavDataHealth: uint8(out.gps_nav_data_health), GPSSignalHealth: uint8(out.gps_signal_health), GPSSatelliteAbsent: bool(out.gps_satellite_absent),
		HasQZSS: bool(out.has_qzss), QZSSL1CA: bool(out.qzss_l1ca_healthy), QZSSL2C: bool(out.qzss_l2c_healthy), QZSSL5: bool(out.qzss_l5_healthy),
		QZSSL1C: bool(out.qzss_l1c_healthy), QZSSL1CB: bool(out.qzss_l1cb_healthy),
	}, err
}

func (v GNSSAlmanacRecord) TOAInstant() (NativeClockEpoch, error) {
	record := gnssAlmanacRecordToC(v)
	var out C.SidereonClockEpoch
	err := statusCall(func() C.enum_SidereonStatus { return C.sidereon_gnss_almanac_record_toa(&record, &out) })
	return clockEpochFromC(out), err
}

func BroadcastIonosphereDelayM(receiver Geodetic, elevationRad, azimuthRad float64, epoch NativeClockEpoch, frequencyHz float64, model BroadcastIonosphereModel) (float64, error) {
	position, instant := cGeodetic(receiver), clockEpochToC(epoch)
	sets := C.SidereonBroadcastIonosphereModel{
		klobuchar:       klobucharSetC(model.Klobuchar),
		galileo_nequick: C.SidereonGalileoNequickCoeffs{present: C.bool(model.GalileoPresent), ai0: C.double(model.Galileo[0]), ai1: C.double(model.Galileo[1]), ai2: C.double(model.Galileo[2])},
	}
	return oneNumber(func(out *C.double) C.enum_SidereonStatus {
		return C.sidereon_broadcast_ionosphere_delay_m(&position, C.double(elevationRad), C.double(azimuthRad), &instant, C.double(frequencyHz), &sets, out)
	})
}

func GalileoEffectiveIonisationLevel(ai0, ai1, ai2, modifiedDipLatitudeDeg float64) (float64, error) {
	return oneNumber(func(out *C.double) C.enum_SidereonStatus {
		return C.sidereon_galileo_effective_ionisation_level(C.double(ai0), C.double(ai1), C.double(ai2), C.double(modifiedDipLatitudeDeg), out)
	})
}

func SiderealPeriodicityStrengthWithSampleInterval(series, candidates []float64, sampleIntervalS float64) ([]SiderealPeriodicityStrengthValue, error) {
	values, periods := doublesToC(series), doublesToC(candidates)
	rows, err := orbitReadRows("sidereal periodicity strength", func(out *C.SidereonSiderealPeriodicityStrength, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_sidereal_periodicity_strength_with_sample_interval(firstRow(values), C.size_t(len(values)), firstRow(periods), C.size_t(len(periods)), C.double(sampleIntervalS), out, n, w, r)
	})
	return orbitMap(rows, func(row C.SidereonSiderealPeriodicityStrength) SiderealPeriodicityStrengthValue {
		return SiderealPeriodicityStrengthValue{PeriodS: float64(row.period_s), Strength: float64(row.strength)}
	}), err
}

func signalComponentsC(components []NativeSignalComponent) []C.SidereonSignalWeightedComponent {
	return orbitMap(components, func(value NativeSignalComponent) C.SidereonSignalWeightedComponent {
		return C.SidereonSignalWeightedComponent{weight: C.double(value.Weight), modulation: cModulation(value.Modulation)}
	})
}

func SignalWeightedPSDHz(components []NativeSignalComponent, offsetHz float64) (float64, error) {
	parts := signalComponentsC(components)
	return oneNumber(func(out *C.double) C.enum_SidereonStatus {
		return C.sidereon_signal_weighted_psd_hz(firstRow(parts), C.size_t(len(parts)), C.double(offsetHz), out)
	})
}

func SignalWeightedCodeRateHz(components []NativeSignalComponent) (float64, error) {
	parts := signalComponentsC(components)
	return oneNumber(func(out *C.double) C.enum_SidereonStatus {
		return C.sidereon_signal_weighted_code_rate_hz(firstRow(parts), C.size_t(len(parts)), out)
	})
}

func SignalWeightedAutocorrelation(components []NativeSignalComponent, delayS, receiverBandwidthHz float64) (float64, error) {
	parts := signalComponentsC(components)
	return oneNumber(func(out *C.double) C.enum_SidereonStatus {
		return C.sidereon_signal_weighted_autocorrelation(firstRow(parts), C.size_t(len(parts)), C.double(delayS), C.double(receiverBandwidthHz), out)
	})
}

func SignalReplicaWithLimit(prn int64, options NativeReplicaOptions, maxSamples uint64) ([]int8, error) {
	samples, err := cSize(options.NumSamples, "num_samples")
	if err != nil {
		return nil, err
	}
	input := C.SidereonReplicaOptions{
		sample_rate_hz: C.double(options.SampleRateHz), num_samples: samples,
		code_phase_chips: C.double(options.CodePhaseChips), code_doppler_hz: C.double(options.CodeDopplerHz),
	}
	rows, err := orbitReadRows("signal replica", func(out *C.int8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_signal_replica_with_limit(C.int64_t(prn), &input, C.uint64_t(maxSamples), out, n, w, r)
	})
	return orbitMap(rows, func(value C.int8_t) int8 { return int8(value) }), err
}
