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

// withProduct runs a call over a live SP3 product on one locked thread.
func (s *SP3) withProduct(call func(*C.SidereonSp3) error) error {
	if s == nil || s.handle == nil {
		return ErrClosed
	}
	err := s.handle.with(func(p unsafe.Pointer) error {
		return withCThreadError(func() error { return call((*C.SidereonSp3)(p)) })
	})
	runtime.KeepAlive(s)
	return err
}

// Header copies the header of the product.
func (s *SP3) Header() (header SP3Header, err error) {
	err = s.withProduct(func(sp3 *C.SidereonSp3) error {
		var value C.SidereonSp3Header
		if err := statusErrorLocked(uint32(C.sidereon_sp3_header(sp3, &value))); err != nil {
			return err
		}
		header = SP3Header{
			Version: uint32(value.version), DataType: uint32(value.data_type), EpochCount: uint64(value.num_epochs), Week: uint32(value.gnss_week), SecondsOfWeek: float64(value.seconds_of_week),
			EpochIntervalS: float64(value.epoch_interval_s), MJD: uint32(value.mjd), MJDFraction: float64(value.mjd_fraction), TimeScale: uint32(value.time_scale),
			HasPosVelBase: bool(value.has_pos_vel_base), PosVelBase: float64(value.pos_vel_base), HasClockRateBase: bool(value.has_clock_rate_base), ClockRateBase: float64(value.clock_rate_base),
		}
		for field := range header.Texts {
			var present C.bool
			text, err := copyNativeBytesLocked("SP3 header text", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_sp3_header_text(sp3, C.uint32_t(field), &present, out, n, w, r)
			})
			if err != nil {
				return err
			}
			header.Texts[field], header.HasText[field] = string(text), bool(present)
		}
		rows, err := copyRowsLocked("SP3 header satellites", func(out *C.SidereonSp3HeaderSatellite, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_sp3_header_satellites(sp3, out, n, w, r)
		})
		if err != nil {
			return err
		}
		header.Satellites = make([]SP3HeaderSatellite, len(rows))
		for i, row := range rows {
			header.Satellites[i] = SP3HeaderSatellite{Satellite: tokenFromC(row.satellite), HasAccuracyCode: bool(row.has_accuracy_code), AccuracyCode: uint16(row.accuracy_code)}
		}
		return nil
	})
	if err != nil {
		return SP3Header{}, err
	}
	return header, nil
}

// Comments copies the comments of the product.
func (s *SP3) Comments() (comments []string, err error) {
	err = s.withProduct(func(sp3 *C.SidereonSp3) error {
		var value C.size_t
		if err := statusErrorLocked(uint32(C.sidereon_sp3_comment_count(sp3, &value))); err != nil {
			return err
		}
		count, err := sizeTToInt(value, "SP3 comment count")
		if err != nil {
			return err
		}
		comments = make([]string, count)
		for i := range comments {
			text, err := copyNativeBytesLocked("SP3 comment", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_sp3_comment(sp3, C.size_t(i), out, n, w, r)
			})
			if err != nil {
				return err
			}
			comments[i] = string(text)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return comments, nil
}

// SkippedRecords returns how many records were left out of the product.
func (s *SP3) SkippedRecords() (count int, err error) {
	err = s.withProduct(func(sp3 *C.SidereonSp3) error {
		var value C.size_t
		if err := statusErrorLocked(uint32(C.sidereon_sp3_skipped_records(sp3, &value))); err != nil {
			return err
		}
		count, err = sizeTToInt(value, "SP3 skipped record count")
		return err
	})
	return count, err
}

func sp3ClockRecordFromC(row C.SidereonSp3ClockRecord) SP3ClockRecord {
	return SP3ClockRecord{
		Satellite: tokenFromC(row.satellite), ClockS: float64(row.clock_s), ClockUS: float64(row.clock_us), HasVelocity: bool(row.has_velocity_m_s), VelocityMPerS: vector3FromC(row.velocity_m_s),
		HasClockRate: bool(row.has_clock_rate_s_s), ClockRateSPerS: float64(row.clock_rate_s_s), HasClockRateRaw: bool(row.has_clock_rate_raw), ClockRateRaw: float64(row.clock_rate_raw),
		ClockEvent: bool(row.clock_event), ClockPredicted: bool(row.clock_predicted), Maneuver: bool(row.maneuver), OrbitPredicted: bool(row.orbit_predicted),
	}
}

// ClockRecord copies the clock of a satellite without a position at an epoch.
func (s *SP3) ClockRecord(satellite string, epochIndex int) (record SP3ClockRecord, err error) {
	index, err := checkedNativeSize(epochIndex)
	if err != nil {
		return SP3ClockRecord{}, err
	}
	err = withTokenError(satellite, "satellite ID", func(sat *C.char) error {
		return s.withProduct(func(sp3 *C.SidereonSp3) error {
			var row C.SidereonSp3ClockRecord
			if err := statusErrorLocked(uint32(C.sidereon_sp3_clock_record(sp3, sat, index, &row))); err != nil {
				return err
			}
			record = sp3ClockRecordFromC(row)
			return nil
		})
	})
	return record, err
}

// ClockRecordsAt copies the clocks of all satellites without a position at an
// epoch.
func (s *SP3) ClockRecordsAt(epochIndex int) (records []SP3ClockRecord, err error) {
	index, err := checkedNativeSize(epochIndex)
	if err != nil {
		return nil, err
	}
	err = s.withProduct(func(sp3 *C.SidereonSp3) error {
		rows, err := copyRowsLocked("SP3 clock records", func(out *C.SidereonSp3ClockRecord, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_sp3_clock_records_at(sp3, index, out, n, w, r)
		})
		if err != nil {
			return err
		}
		records = make([]SP3ClockRecord, len(rows))
		for i, row := range rows {
			records[i] = sp3ClockRecordFromC(row)
		}
		return nil
	})
	return records, err
}

// StateSamples copies the positions and velocities of the product.
func (s *SP3) StateSamples() (samples []PreciseEphemerisStateSample, err error) {
	err = s.withProduct(func(sp3 *C.SidereonSp3) error {
		rows, err := copyRowsLocked("SP3 state samples", func(out *C.SidereonPreciseEphemerisStateSample, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_sp3_state_samples(sp3, out, n, w, r)
		})
		if err != nil {
			return err
		}
		samples = make([]PreciseEphemerisStateSample, len(rows))
		for i, row := range rows {
			samples[i] = PreciseEphemerisStateSample{
				Satellite: tokenFromC(row.sat), TimeScale: uint32(row.time_scale), EpochJ2000S: float64(row.epoch_j2000_s),
				PositionECEFM: vector3FromC(row.position_ecef_m), VelocityECEFMS: vector3FromC(row.velocity_ecef_m_s),
				HasClock: bool(row.has_clock_s), ClockS: float64(row.clock_s), HasClockRate: bool(row.has_clock_rate_s_s), ClockRateSS: float64(row.clock_rate_s_s), ClockEvent: bool(row.clock_event),
			}
		}
		return nil
	})
	return samples, err
}

// PositioningAccuracySamples copies the variances that a position solve takes.
func (s *SP3) PositioningAccuracySamples() (samples []PreciseEphemerisAccuracySampleV2, err error) {
	err = s.withProduct(func(sp3 *C.SidereonSp3) error {
		rows, err := copyRowsLocked("SP3 positioning accuracies", func(out *C.SidereonPreciseEphemerisAccuracySampleV2, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_sp3_positioning_accuracy_samples(sp3, out, n, w, r)
		})
		if err != nil {
			return err
		}
		samples = make([]PreciseEphemerisAccuracySampleV2, len(rows))
		for i, row := range rows {
			samples[i] = preciseAccuracySampleV2FromC(row)
		}
		return nil
	})
	return samples, err
}

// SP3StateToECI converts an Earth-fixed state to the inertial frame.
func SP3StateToECI(value OrientedPreciseEphemerisStateSample) (CartesianState, error) {
	sample, err := cOrientedStateSample(value)
	if err != nil {
		return CartesianState{}, err
	}
	var out C.SidereonCartesianState
	if err := statusCall(func() C.enum_SidereonStatus { return C.sidereon_sp3_ecef_state_to_eci(&sample, &out) }); err != nil {
		return CartesianState{}, err
	}
	return cartesianStateFromC(out), nil
}

// influencing copies one of the lists of a merge report for a window.
func (r *Sp3MergeReport) influencing(label string, read func(*C.SidereonSp3MergeReport, *C.uint8_t, C.size_t, *C.size_t, *C.size_t) C.enum_SidereonStatus) (out []byte, err error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	err = r.handle.with(func(p unsafe.Pointer) error {
		return withCThreadError(func() error {
			out, err = copyNativeBytesLocked(label, func(data *C.uint8_t, n C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return read((*C.SidereonSp3MergeReport)(p), data, n, written, required)
			})
			return err
		})
	})
	runtime.KeepAlive(r)
	return out, err
}

// SplicesInfluencingJSON copies the changes of source that a window rests on.
func (r *Sp3MergeReport) SplicesInfluencingJSON(from, through float64) ([]byte, error) {
	return r.influencing("SP3 merge splices", func(report *C.SidereonSp3MergeReport, out *C.uint8_t, n C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_sp3_merge_report_splices_influencing_json(report, C.double(from), C.double(through), out, n, written, required)
	})
}

// ViolationsInfluencingJSON copies the violations of continuity that a window
// rests on.
func (r *Sp3MergeReport) ViolationsInfluencingJSON(from, through float64) ([]byte, error) {
	return r.influencing("SP3 merge violations", func(report *C.SidereonSp3MergeReport, out *C.uint8_t, n C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_sp3_merge_report_violations_influencing_json(report, C.double(from), C.double(through), out, n, written, required)
	})
}

func preciseSampleRowsV2(alloc *cRtkAlloc, samples []PreciseEphemerisSampleV2) ([]C.SidereonPreciseEphemerisSampleV2, error) {
	rows, err := allocRows[C.SidereonPreciseEphemerisSampleV2](alloc, len(samples), "precise samples")
	if err != nil {
		return nil, err
	}
	for i, sample := range samples {
		if rows[i], err = cPreciseSampleV2(sample); err != nil {
			return nil, err
		}
	}
	return rows, nil
}

// CheckSampleContinuityJSON checks samples that are not in a product.
func CheckSampleContinuityJSON(samples []PreciseEphemerisSampleV2, options Sp3ContinuityOptions) (out []byte, err error) {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	rows, err := preciseSampleRowsV2(alloc, samples)
	if err != nil {
		return nil, err
	}
	limits := sp3ContinuityOptionsToC(options)
	tolerance, err := sp3OrbitTolerance(options.OrbitTolerance, alloc)
	if err != nil {
		return nil, err
	}
	err = withCThreadError(func() error {
		out, err = copyNativeBytesLockedWithStatus("sample continuity report", func(data *C.uint8_t, n C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_check_sample_continuity_json(firstRow(rows), C.size_t(len(rows)), &limits, tolerance, data, n, written, required)
		}, statusSp3ErrorLocked)
		return err
	})
	return out, err
}

// PreciseEphemerisSamplesFromCubicClockSamples builds a source whose clocks are
// cubic splines. Nil accuracies give a source without them.
func PreciseEphemerisSamplesFromCubicClockSamples(samples []PreciseEphemerisSampleV2, accuracies []PreciseEphemerisAccuracySampleV2, gap float64) (*PreciseEphemerisSamples, PreciseSamplesError, error) {
	if accuracies != nil && len(samples) != len(accuracies) {
		return nil, PreciseSamplesError{Kind: PreciseSamplesErrorAccuracySamplesMismatch}, invalidArgument("precise sample and accuracy counts differ")
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	rows, err := preciseSampleRowsV2(alloc, samples)
	if err != nil {
		return nil, PreciseSamplesError{}, err
	}
	variances, err := allocRows[C.SidereonPreciseEphemerisAccuracySampleV2](alloc, len(accuracies), "precise accuracies")
	if err != nil {
		return nil, PreciseSamplesError{}, err
	}
	for i, accuracy := range accuracies {
		if variances[i], err = cPreciseAccuracySampleV2(accuracy); err != nil {
			return nil, PreciseSamplesError{}, err
		}
	}
	var handle *C.SidereonPreciseEphemerisSamples
	var refused C.SidereonPreciseSamplesError
	err = statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_precise_ephemeris_samples_from_cubic_clock_samples(firstRow(rows), firstRow(variances), C.size_t(len(rows)), C.double(gap), &handle, &refused)
	})
	if err != nil {
		if handle != nil {
			releasePreciseSamples(unsafe.Pointer(handle))
		}
		return nil, preciseSamplesErrorFromC(refused), err
	}
	out, err := newPreciseSamples(handle)
	return out, PreciseSamplesError{}, err
}

// ComparePositionSeries compares a source with a reference series.
func ComparePositionSeries(source EphemerisSourceRef, satellite string, reference []ReferenceState) (summary InterpolationComparison, divergences []InterpolationDivergence, err error) {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	states, err := allocRows[C.SidereonReferenceState](alloc, len(reference), "reference states")
	if err != nil {
		return summary, nil, err
	}
	for i, state := range reference {
		states[i] = C.SidereonReferenceState{query_j2000_s: C.double(state.EpochJ2000S), position_ecef_m: vector3C(state.PositionECEFM), has_clock_s: C.bool(state.HasClock), clock_s: C.double(state.ClockS)}
	}
	err = withTokenError(satellite, "satellite ID", func(sat *C.char) error {
		return withEphemerisSourceRef(source, nil, func(ref *C.SidereonEphemerisSourceRef, _ map[uintptr]unsafe.Pointer) error {
			return withCThreadError(func() error {
				// The number of rows is that of the reference, so that one call does.
				rows := make([]C.SidereonInterpolationDivergence, len(states))
				var total C.SidereonInterpolationComparison
				var written, required C.size_t
				if err := statusErrorLocked(uint32(C.sidereon_compare_position_series_with_source(ref, sat, firstRow(states), C.size_t(len(states)), &total, firstRow(rows), C.size_t(len(rows)), &written, &required))); err != nil {
					return err
				}
				count, err := validateTwoPassCounts("position series comparison", len(rows), len(rows), uint64(written), uint64(required))
				if err != nil {
					return err
				}
				summary = InterpolationComparison{
					MaxPositionDifferenceM: float64(total.max_position_norm_m), RMSPositionDifferenceM: float64(total.rms_position_norm_m),
					HasMaxClockDifference: bool(total.has_max_abs_clock_diff_s), MaxClockDifferenceS: float64(total.max_abs_clock_diff_s),
				}
				divergences = make([]InterpolationDivergence, count)
				for i, row := range rows[:count] {
					divergences[i] = InterpolationDivergence{
						EpochJ2000S: float64(row.query_j2000_s), InterpolatedPositionM: vector3FromC(row.interpolated_position_m), ReferencePositionM: vector3FromC(row.reference_position_m),
						PositionDifferenceM: vector3FromC(row.position_diff_m), PositionDistanceM: float64(row.position_norm_m),
						HasInterpolatedClock: bool(row.has_interpolated_clock_s), InterpolatedClockS: float64(row.interpolated_clock_s),
						HasReferenceClock: bool(row.has_reference_clock_s), ReferenceClockS: float64(row.reference_clock_s),
						HasClockDifference: bool(row.has_clock_diff_s), ClockDifferenceS: float64(row.clock_diff_s),
					}
				}
				return nil
			})
		})
	})
	return summary, divergences, err
}

// SampleEphemeris samples a source on a regular time grid.
func SampleEphemeris(source EphemerisSourceRef, satellites []string, start, stop, step float64, maxRows uint64) (out []NativeEphemerisSampleRow, err error) {
	alloc := new(cRtkAlloc)
	defer alloc.close()
	names, count, err := tokensToC(alloc, satellites, "satellites")
	if err != nil {
		return nil, err
	}
	err = withEphemerisSourceRef(source, nil, func(ref *C.SidereonEphemerisSourceRef, _ map[uintptr]unsafe.Pointer) error {
		return withCThreadError(func() error {
			rows, err := copyRowsLocked("ephemeris samples", func(rows *C.SidereonEphemerisSampleRow, n C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_ephemeris_sample_with_source(ref, names, count, C.double(start), C.double(stop), C.double(step), C.uint64_t(maxRows), rows, n, written, required)
			})
			if err != nil {
				return err
			}
			out = make([]NativeEphemerisSampleRow, len(rows))
			for i, row := range rows {
				if err := validateEphemerisSampleStatusValue(uint32(row.status)); err != nil {
					return err
				}
				out[i] = NativeEphemerisSampleRow{
					SatelliteID: tokenFromC(row.sat_id), EpochJ2000S: float64(row.epoch_j2000_s), Status: uint32(row.status), Position: vector3FromC(row.position_ecef_m),
					HasPosition: bool(row.has_position_ecef_m), HasClock: bool(row.has_clock_s), ClockS: float64(row.clock_s),
				}
			}
			return nil
		})
	})
	return out, err
}

// withArtifact runs a call over an open store on one locked thread.
func (a *PreciseInterpolantArtifact) withArtifact(call func(*C.SidereonPreciseInterpolantArtifact) error) error {
	if a == nil || a.handle == nil {
		return ErrClosed
	}
	err := a.handle.with(func(p unsafe.Pointer) error {
		return withCThreadError(func() error { return call((*C.SidereonPreciseInterpolantArtifact)(p)) })
	})
	runtime.KeepAlive(a)
	return err
}

// ProductEpochs copies the epochs of the product that the store holds.
func (a *PreciseInterpolantArtifact) ProductEpochs() (epochs []NativeClockEpoch, err error) {
	err = a.withArtifact(func(artifact *C.SidereonPreciseInterpolantArtifact) error {
		rows, err := copyRowsLocked("stored product epochs", func(out *C.SidereonClockEpoch, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_precise_interpolant_artifact_product_epochs(artifact, out, n, w, r)
		})
		if err != nil {
			return err
		}
		epochs = make([]NativeClockEpoch, len(rows))
		for i, row := range rows {
			epochs[i] = clockEpochFromC(row)
		}
		return nil
	})
	return epochs, err
}

// ProductRecords copies what the store holds of one satellite.
func (a *PreciseInterpolantArtifact) ProductRecords(satellite string) (records []PreciseStoreRecord, err error) {
	err = withTokenError(satellite, "satellite ID", func(sat *C.char) error {
		return a.withArtifact(func(artifact *C.SidereonPreciseInterpolantArtifact) error {
			rows, err := copyRowsLocked("stored product records", func(out *C.SidereonPreciseStoreRecord, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
				return C.sidereon_precise_interpolant_artifact_product_records(artifact, sat, out, n, w, r)
			})
			if err != nil {
				return err
			}
			records = make([]PreciseStoreRecord, len(rows))
			for i, row := range rows {
				index, err := sizeTToInt(row.epoch_index, "stored epoch index")
				if err != nil {
					return err
				}
				records[i] = PreciseStoreRecord{EpochIndex: index, HasPosition: bool(row.has_position_ecef_m), PositionECEFM: vector3FromC(row.position_ecef_m), HasClock: bool(row.has_clock_s), ClockS: float64(row.clock_s), ClockEvent: bool(row.clock_event)}
			}
			return nil
		})
	})
	return records, err
}

// IsMemoryMapped reports whether the store is mapped from its file.
func (a *PreciseInterpolantArtifact) IsMemoryMapped() (bool, error) {
	var mapped C.bool
	err := a.withArtifact(func(artifact *C.SidereonPreciseInterpolantArtifact) error {
		return statusErrorLocked(uint32(C.sidereon_precise_interpolant_artifact_is_memory_mapped(artifact, &mapped)))
	})
	return bool(mapped), err
}
