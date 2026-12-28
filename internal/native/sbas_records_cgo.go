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

// DecodeSbasBlockWithPolicy decodes a block under a policy.
func DecodeSbasBlockWithPolicy(data []byte, form, policy uint32) (*SbasBlock, error) {
	bytes, length := bytePointer(data)
	var out *C.SidereonSbasBlock
	if err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_sbas_block_decode_with_policy(bytes, length, C.uint32_t(form), C.uint32_t(policy), &out)
	}); err != nil {
		return nil, err
	}
	return newSbasBlock(out)
}

func sbasDeparturesFromC(rows []C.SidereonSbasDeparture) ([]SBASDeparture, error) {
	out := make([]SBASDeparture, len(rows))
	for i, row := range rows {
		line, err := sizeTToInt(row.line, "SBAS log line")
		if err != nil {
			return nil, err
		}
		out[i] = SBASDeparture{Kind: uint32(row.kind), Line: line, Preamble: uint8(row.preamble), DeclaredMessageType: uint8(row.declared_message_type), CarriedMessageType: uint8(row.carried_message_type)}
	}
	return out, nil
}

func (block *SbasBlock) read(fn func(*C.SidereonSbasBlock) error) error {
	if block == nil || block.resource == nil {
		return ErrClosed
	}
	err := block.resource.with(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error { return fn((*C.SidereonSbasBlock)(pointer)) })
	})
	runtime.KeepAlive(block)
	return err
}

// Departures copies the departures that the block was read through.
func (block *SbasBlock) Departures() (out []SBASDeparture, err error) {
	err = block.read(func(pointer *C.SidereonSbasBlock) error {
		rows, err := copyRowsLocked("SBAS departures", func(rows *C.SidereonSbasDeparture, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_sbas_block_departures(pointer, rows, length, written, required)
		})
		if err != nil {
			return err
		}
		out, err = sbasDeparturesFromC(rows)
		return err
	})
	return out, err
}

// EncodeWithPolicy writes the block under a policy.
func (block *SbasBlock) EncodeWithPolicy(policy uint32) (out []byte, err error) {
	err = block.read(func(pointer *C.SidereonSbasBlock) (err error) {
		out, err = copyNativeBytesLocked("SBAS block", func(bytes *C.uint8_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_sbas_block_encode_with_policy(pointer, C.uint32_t(policy), bytes, length, written, required)
		})
		return err
	})
	return out, err
}

// SbasGeoStateAt moves the state of a geostationary satellite to an instant.
func SbasGeoStateAt(state NativeSBASGeoState, tJ2000S float64) ([3]float64, float64, error) {
	c := C.SidereonSbasGeoState{
		position_ecef_m: vector3C(state.Position), velocity_ecef_m_s: vector3C(state.Velocity), acceleration_ecef_m_s2: vector3C(state.Acceleration),
		clock_offset_s: C.double(state.ClockOffsetS), clock_drift_s_s: C.double(state.ClockDriftSS), t0_j2000_s: C.double(state.T0J2000S),
	}
	var position [3]C.double
	var clock C.double
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_sbas_geo_state_at(&c, C.double(tJ2000S), &position[0], &clock)
	})
	return vector3FromC(position), float64(clock), err
}

// ReadSbasLog reads an EMS or an RTKLIB log with every line.
func ReadSbasLog(data []byte, rtklib bool, options SBASLogOptions) (*SbasLogBlocks, error) {
	bytes, length := bytePointer(data)
	c := C.SidereonSbasLogOptions{policy: C.uint32_t(options.Policy), has_reference_week: C.bool(options.HasReferenceWeek), reference_week: C.uint32_t(options.ReferenceWeek)}
	var out *C.SidereonSbasLogBlocks
	if err := statusCall(func() C.enum_SidereonStatus {
		if rtklib {
			return C.sidereon_sbas_read_rtklib_log(bytes, length, &c, &out)
		}
		return C.sidereon_sbas_read_ems_log(bytes, length, &c, &out)
	}); err != nil {
		return nil, err
	}
	return newSbasLogBlocks(out)
}

func (blocks *SbasLogBlocks) read(fn func(*C.SidereonSbasLogBlocks) error) error {
	if blocks == nil || blocks.resource == nil {
		return ErrClosed
	}
	err := blocks.resource.with(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error { return fn((*C.SidereonSbasLogBlocks)(pointer)) })
	})
	runtime.KeepAlive(blocks)
	return err
}

// SkippedLines copies the lines that hold no record.
func (blocks *SbasLogBlocks) SkippedLines() (out []SBASSkippedLine, err error) {
	err = blocks.read(func(pointer *C.SidereonSbasLogBlocks) error {
		rows, err := copyRowsLocked("skipped SBAS lines", func(rows *C.SidereonSbasSkippedLine, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_sbas_log_blocks_skipped_lines(pointer, rows, length, written, required)
		})
		if err != nil {
			return err
		}
		out = make([]SBASSkippedLine, len(rows))
		for i, row := range rows {
			line, err := sizeTToInt(row.line, "SBAS log line")
			if err != nil {
				return err
			}
			out[i] = SBASSkippedLine{Line: line, Kind: uint32(row.kind)}
		}
		return nil
	})
	return out, err
}

// RefusedLines copies the record lines that were not read.
func (blocks *SbasLogBlocks) RefusedLines() (out []SBASRefusedLine, err error) {
	err = blocks.read(func(pointer *C.SidereonSbasLogBlocks) error {
		rows, err := copyRowsLocked("refused SBAS lines", func(rows *C.SidereonSbasRefusedLine, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_sbas_log_blocks_refused_lines(pointer, rows, length, written, required)
		})
		if err != nil {
			return err
		}
		out = make([]SBASRefusedLine, len(rows))
		for i, row := range rows {
			line, err := sizeTToInt(row.line, "SBAS log line")
			if err != nil {
				return err
			}
			out[i] = SBASRefusedLine{Line: line, Kind: uint32(row.kind), Week: uint32(row.week), HasWrittenChecksum: bool(row.has_written_checksum), WrittenChecksum: uint32(row.written_checksum), ComputedChecksum: uint32(row.computed_checksum)}
		}
		return nil
	})
	return out, err
}

// Departures copies what the lenient policy read through.
func (blocks *SbasLogBlocks) Departures() (out []SBASDeparture, err error) {
	err = blocks.read(func(pointer *C.SidereonSbasLogBlocks) error {
		rows, err := copyRowsLocked("SBAS departures", func(rows *C.SidereonSbasDeparture, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_sbas_log_blocks_departures(pointer, rows, length, written, required)
		})
		if err != nil {
			return err
		}
		out, err = sbasDeparturesFromC(rows)
		return err
	})
	return out, err
}

// NewSBASStoreWithOptions makes an empty correction store with options.
func NewSBASStoreWithOptions(options SBASStoreOptions) (*SBASCorrectionStore, error) {
	c := C.SidereonSbasStoreOptions{allow_partial: C.bool(options.AllowPartial), has_max_staleness: C.bool(options.HasMaxStaleness), max_staleness_s: C.double(options.MaxStalenessS)}
	var out *C.SidereonSbasCorrectionStore
	if err := statusCall(func() C.enum_SidereonStatus { return C.sidereon_sbas_store_new_with_options(&c, &out) }); err != nil {
		return nil, err
	}
	return newSBASStore(out)
}

// SbasUDREVarianceM2 returns the variance behind a UDRE indicator.
func SbasUDREVarianceM2(udrei uint8) (float64, bool, error) {
	var present C.bool
	var out C.double
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_sbas_udre_variance_m2(C.uint8_t(udrei), &present, &out)
	})
	return float64(out), bool(present), err
}

// SbasGIVEVarianceM2 returns the variance behind a GIVE indicator.
func SbasGIVEVarianceM2(givei uint8) (float64, bool, error) {
	var present C.bool
	var out C.double
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_sbas_give_variance_m2(C.uint8_t(givei), &present, &out)
	})
	return float64(out), bool(present), err
}

// SbasSigmaAirMultipathM returns the multipath error of an airborne receiver.
func SbasSigmaAirMultipathM(elevationRad float64) (float64, error) {
	var out C.double
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_sbas_sigma_air_multipath_m(C.double(elevationRad), &out)
	})
	return float64(out), err
}

// SbasObliquityFactor returns the factor from the vertical to the slant delay.
func SbasObliquityFactor(elevationRad float64) (float64, error) {
	var out C.double
	err := statusCall(func() C.enum_SidereonStatus { return C.sidereon_sbas_obliquity_factor(C.double(elevationRad), &out) })
	return float64(out), err
}

// SbasSISErrorVarianceM2 returns the range variance of one row of an error model.
func SbasSISErrorVarianceM2(value NativeSbasSISError) (float64, error) {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	rows, err := allocRows[C.SidereonSbasSisError](alloc, 1, "SBAS error row")
	if err != nil {
		return 0, err
	}
	if rows[0].sat_id, err = alloc.cstring(value.SatelliteID, "satellite token"); err != nil {
		return 0, err
	}
	rows[0].sigma_flt_m, rows[0].sigma_uire_m = C.double(value.SigmaFLTM), C.double(value.SigmaUIREM)
	rows[0].sigma_air_m, rows[0].sigma_tropo_m = C.double(value.SigmaAirM), C.double(value.SigmaTropoM)
	var out C.double
	err = statusCall(func() C.enum_SidereonStatus { return C.sidereon_sbas_sis_error_variance_m2(&rows[0], &out) })
	return float64(out), err
}

// UnavailableIGPs copies the grid points that cannot be used.
func (g *SBASIonoGrid) UnavailableIGPs() ([]SBASUnavailableIGP, error) {
	if g == nil || g.handle == nil {
		return nil, ErrClosed
	}
	var out []SBASUnavailableIGP
	err := g.handle.read(func(pointer unsafe.Pointer) error {
		return withCThreadError(func() error {
			rows, err := copyRowsLocked("unavailable SBAS grid points", func(rows *C.SidereonSbasUnavailableIgp, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_sbas_iono_grid_unavailable_igps((*C.SidereonSbasIonoGrid)(pointer), rows, length, written, required)
			})
			if err != nil {
				return err
			}
			out = make([]SBASUnavailableIGP, len(rows))
			for i, row := range rows {
				out[i] = SBASUnavailableIGP{LatDeg: float64(row.lat_deg), LonDeg: float64(row.lon_deg), VerticalDelay: uint16(row.vertical_delay), GIVEI: uint8(row.givei), Reason: uint32(row.reason)}
			}
			return nil
		})
	})
	runtime.KeepAlive(g)
	return out, err
}

// VarianceAtIPPM2 returns the GIVE variance at a pierce point.
func (g *SBASIonoGrid) VarianceAtIPPM2(latDeg, lonDeg float64) (float64, bool, error) {
	if g == nil || g.handle == nil {
		return 0, false, ErrClosed
	}
	var present C.bool
	var out C.double
	err := g.handle.read(func(pointer unsafe.Pointer) error {
		return statusCall(func() C.enum_SidereonStatus {
			return C.sidereon_sbas_iono_grid_variance_at_ipp_m2((*C.SidereonSbasIonoGrid)(pointer), C.double(latDeg), C.double(lonDeg), &present, &out)
		})
	})
	runtime.KeepAlive(g)
	return float64(out), bool(present), err
}

// ErrorModel makes the error model of a geometry from the corrections of the store.
func (s *SBASCorrectionStore) ErrorModel(geo string, rows []NativeSbasProtectionRow, receiver [3]float64, clockSystems []uint32, airborne NativeAirborneModel, epochJ2000S float64, degradation NativeDegradationParams) ([]NativeSbasSISError, uint32, error) {
	if s == nil || s.resource == nil {
		return nil, 0, ErrClosed
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	geometry, err := allocRows[C.SidereonSbasProtectionGeometry](alloc, 1, "SBAS geometry")
	if err != nil {
		return nil, 0, err
	}
	cRows, err := allocRows[C.SidereonSbasProtectionRow](alloc, len(rows), "SBAS geometry rows")
	if err != nil {
		return nil, 0, err
	}
	for i, row := range rows {
		if cRows[i].sat_id, err = alloc.cstring(row.SatelliteID, "satellite token"); err != nil {
			return nil, 0, err
		}
		cRows[i].line_of_sight = C.SidereonLineOfSight{e_x: C.double(row.LineOfSight[0]), e_y: C.double(row.LineOfSight[1]), e_z: C.double(row.LineOfSight[2])}
		cRows[i].system, cRows[i].elevation_rad = C.uint32_t(row.System), C.double(row.ElevationRad)
	}
	systems, err := allocRows[C.uint32_t](alloc, len(clockSystems), "SBAS clock systems")
	if err != nil {
		return nil, 0, err
	}
	for i, system := range clockSystems {
		systems[i] = C.uint32_t(system)
	}
	geometry[0] = C.SidereonSbasProtectionGeometry{
		rows: firstRow(cRows), row_count: C.size_t(len(cRows)), clock_systems: firstRow(systems), clock_system_count: C.size_t(len(systems)),
		receiver: C.SidereonGeodetic{lat_rad: C.double(receiver[0]), lon_rad: C.double(receiver[1]), height_m: C.double(receiver[2])},
	}
	air := C.SidereonAirborneModel{sigma_noise_divergence_m: C.double(airborne.SigmaNoiseDivergenceM)}
	terms := C.SidereonDegradationParams{
		delta_udre: C.double(degradation.DeltaUDRE), eps_fc_m: C.double(degradation.EpsFCM), eps_rrc_m: C.double(degradation.EpsRRCM), eps_ltc_m: C.double(degradation.EpsLTCM),
		eps_er_m: C.double(degradation.EpsERM), eps_iono_m: C.double(degradation.EpsIonoM), rss_udre: C.bool(degradation.RSSUDRE),
	}
	var outcome C.enum_SidereonSbasPlError
	var out []NativeSbasSISError
	err = s.resource.with(func(pointer unsafe.Pointer) error {
		return withTokenError(geo, "GEO satellite token", func(geoC *C.char) error {
			model, err := allocRows[C.SidereonSbasSisError](alloc, len(rows), "SBAS error model")
			if err != nil {
				return err
			}
			var written, required C.size_t
			if err := statusErrorLocked(uint32(C.sidereon_sbas_error_model_from_store((*C.SidereonSbasCorrectionStore)(pointer), geoC, &geometry[0], &air, C.double(epochJ2000S), &terms, firstRow(model), C.size_t(len(model)), &written, &required, &outcome))); err != nil {
				return err
			}
			if _, err := validateTwoPassCounts("SBAS error model", len(rows), len(rows), uint64(written), uint64(required)); err != nil {
				return err
			}
			out = make([]NativeSbasSISError, len(model))
			for i, row := range model {
				out[i] = NativeSbasSISError{SatelliteID: rows[i].SatelliteID, SigmaFLTM: float64(row.sigma_flt_m), SigmaUIREM: float64(row.sigma_uire_m), SigmaAirM: float64(row.sigma_air_m), SigmaTropoM: float64(row.sigma_tropo_m)}
			}
			return nil
		})
	})
	runtime.KeepAlive(s)
	return out, uint32(outcome), err
}
