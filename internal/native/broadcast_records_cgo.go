//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
#include <stdint.h>

extern int32_t sidereonGoRetainRecord(void *, SidereonBroadcastRecord *, bool *);

static inline SidereonBroadcastRecordFilter go_retain_record(void) {
	return (SidereonBroadcastRecordFilter)sidereonGoRetainRecord;
}
*/
import "C"

import (
	"runtime"
	"runtime/cgo"
	"unsafe"
)

func ionoCorrectionsFromC(v C.SidereonIonoCorrections) NativeIonoCorrections {
	gps, beidou, qzss, navic := klobucharSetFromC(v.gps), klobucharSetFromC(v.beidou), klobucharSetFromC(v.qzss), klobucharSetFromC(v.navic)
	out := NativeIonoCorrections{
		GPSPresent: gps.Present, GPSAlpha: gps.Alpha, GPSBeta: gps.Beta, BeiDouPresent: beidou.Present, BeiDouAlpha: beidou.Alpha, BeiDouBeta: beidou.Beta,
		GalileoPresent: bool(v.galileo.present), GalileoAI0: float64(v.galileo.ai0), GalileoAI1: float64(v.galileo.ai1), GalileoAI2: float64(v.galileo.ai2),
		HasGalileoDisturbanceFlags: bool(v.has_galileo_disturbance_flags), GalileoDisturbanceFlags: float64(v.galileo_disturbance_flags),
		QZSSPresent: qzss.Present, QZSSAlpha: qzss.Alpha, QZSSBeta: qzss.Beta, NavICPresent: navic.Present, NavICAlpha: navic.Alpha, NavICBeta: navic.Beta,
		BeiDouBDGIMPresent: bool(v.has_beidou_bdgim),
	}
	for i := range out.BeiDouBDGIM {
		out.BeiDouBDGIM[i] = float64(v.beidou_bdgim[i])
	}
	return out
}

func ionoCorrectionsToC(v NativeIonoCorrections) C.SidereonIonoCorrections {
	out := C.SidereonIonoCorrections{
		gps:                           klobucharSetC(KlobucharSet{Present: v.GPSPresent, Alpha: v.GPSAlpha, Beta: v.GPSBeta}),
		beidou:                        klobucharSetC(KlobucharSet{Present: v.BeiDouPresent, Alpha: v.BeiDouAlpha, Beta: v.BeiDouBeta}),
		galileo:                       C.SidereonGalileoNequickCoeffs{present: C.bool(v.GalileoPresent), ai0: C.double(v.GalileoAI0), ai1: C.double(v.GalileoAI1), ai2: C.double(v.GalileoAI2)},
		has_galileo_disturbance_flags: C.bool(v.HasGalileoDisturbanceFlags),
		galileo_disturbance_flags:     C.double(v.GalileoDisturbanceFlags),
		qzss:                          klobucharSetC(KlobucharSet{Present: v.QZSSPresent, Alpha: v.QZSSAlpha, Beta: v.QZSSBeta}),
		navic:                         klobucharSetC(KlobucharSet{Present: v.NavICPresent, Alpha: v.NavICAlpha, Beta: v.NavICBeta}),
		has_beidou_bdgim:              C.bool(v.BeiDouBDGIMPresent),
	}
	for i, value := range v.BeiDouBDGIM {
		out.beidou_bdgim[i] = C.double(value)
	}
	return out
}

func navEpochToC(v NativeNavEpoch) C.SidereonNavEpoch {
	return C.SidereonNavEpoch{year: C.int32_t(v.Year), month: C.uint8_t(v.Month), day: C.uint8_t(v.Day), hour: C.uint8_t(v.Hour), minute: C.uint8_t(v.Minute), second: C.double(v.Second)}
}

func navEpochFromC(v C.SidereonNavEpoch) NativeNavEpoch {
	return NativeNavEpoch{Year: int32(v.year), Month: uint8(v.month), Day: uint8(v.day), Hour: uint8(v.hour), Minute: uint8(v.minute), Second: float64(v.second)}
}

func sbasRecordFromC(v C.SidereonSbasRecord) NativeSbasRecord {
	return NativeSbasRecord{
		SatelliteID: tokenFromC(v.sat_id), Epoch: navEpochFromC(v.epoch), AF0S: float64(v.af0_s), AF1SPerS: float64(v.af1_s_s),
		HasMessageFrameTimeS: bool(v.has_message_frame_time_s), MessageFrameTimeS: float64(v.message_frame_time_s),
		PositionM: vector3FromC(v.pos_m), VelocityMPerS: vector3FromC(v.vel_m_s), AccelerationMPerS2: vector3FromC(v.acc_m_s2),
		Health: float64(v.health), HasURAM: bool(v.has_ura_m), URAM: float64(v.ura_m), HasIODN: bool(v.has_iodn), IODN: float64(v.iodn),
	}
}

func sbasRecordToC(v NativeSbasRecord) (C.SidereonSbasRecord, error) {
	satellite, err := tokenToC(v.SatelliteID)
	return C.SidereonSbasRecord{
		sat_id: satellite, epoch: navEpochToC(v.Epoch), af0_s: C.double(v.AF0S), af1_s_s: C.double(v.AF1SPerS),
		has_message_frame_time_s: C.bool(v.HasMessageFrameTimeS), message_frame_time_s: C.double(v.MessageFrameTimeS),
		pos_m: vector3C(v.PositionM), vel_m_s: vector3C(v.VelocityMPerS), acc_m_s2: vector3C(v.AccelerationMPerS2),
		health: C.double(v.Health), has_ura_m: C.bool(v.HasURAM), ura_m: C.double(v.URAM), has_iodn: C.bool(v.HasIODN), iodn: C.double(v.IODN),
	}, err
}

func glonassRecordToC(v NativeGlonassRecord) (C.SidereonGlonassRecord, error) {
	satellite, err := tokenToC(v.SatelliteID)
	return C.SidereonGlonassRecord{
		sat_id: satellite, toe_utc_j2000_s: C.double(v.ToeUTCJ2000S), epoch_utc_j2000_s: C.double(v.EpochUTCJ2000S),
		pos_m: vector3C(v.PositionM), vel_m_s: vector3C(v.VelocityMPerS), acc_m_s2: vector3C(v.AccelerationMPerS2),
		clk_bias: C.double(v.ClockBiasS), gamma_n: C.double(v.GammaN), sv_health: C.double(v.SVHealth),
		freq_channel: C.int32_t(v.FrequencyChannel), stated_freq_channel: C.int32_t(v.StatedFrequencyChannel),
		has_message_frame_time_s: C.bool(v.HasMessageFrameTime), message_frame_time_s: C.double(v.MessageFrameTimeS),
		has_age_days: C.bool(v.HasAgeDays), age_days: C.double(v.AgeDays), has_status_flags: C.bool(v.HasStatusFlags), status_flags: C.double(v.StatusFlags),
		has_l1_l2_group_delay_field_s: C.bool(v.HasL1L2GroupDelayFieldS), l1_l2_group_delay_field_s: C.double(v.L1L2GroupDelayFieldS),
		has_urai: C.bool(v.HasURAI), urai: C.double(v.URAI), has_health_flags: C.bool(v.HasHealthFlags), health_flags: C.double(v.HealthFlags),
	}, err
}

// withStore runs a call over a live product on one locked thread.
func (b *BroadcastEphemeris) withStore(call func(*C.SidereonBroadcastEphemeris) error) error {
	if b == nil || b.resource == nil {
		return ErrClosed
	}
	err := b.resource.with(func(p unsafe.Pointer) error {
		return withCThreadError(func() error { return call((*C.SidereonBroadcastEphemeris)(p)) })
	})
	runtime.KeepAlive(b)
	return err
}

// withSatellite is withStore with a satellite.
func (b *BroadcastEphemeris) withSatellite(satellite string, call func(*C.SidereonBroadcastEphemeris, *C.char) C.enum_SidereonStatus) error {
	return withTokenError(satellite, "satellite ID", func(sat *C.char) error {
		return b.withStore(func(store *C.SidereonBroadcastEphemeris) error {
			return statusErrorLocked(uint32(call(store, sat)))
		})
	})
}

// IonoCorrectionsAt copies the ionosphere coefficients in effect at an instant.
func (b *BroadcastEphemeris) IonoCorrectionsAt(t float64) (out NativeIonoCorrections, err error) {
	err = b.withStore(func(store *C.SidereonBroadcastEphemeris) error {
		var value C.SidereonIonoCorrections
		err := statusErrorLocked(uint32(C.sidereon_broadcast_ephemeris_iono_corrections_at(store, C.double(t), &value)))
		if err == nil {
			out = ionoCorrectionsFromC(value)
		}
		return err
	})
	return out, err
}

// SelectRecordAt copies the record that the product uses at an instant.
func (b *BroadcastEphemeris) SelectRecordAt(satellite string, t float64) (NativeBroadcastRecord, bool, error) {
	return b.selectRecord(satellite, func(store *C.SidereonBroadcastEphemeris, sat *C.char, found *C.bool, record *C.SidereonBroadcastRecord) C.enum_SidereonStatus {
		return C.sidereon_broadcast_ephemeris_select_record_at(store, sat, C.double(t), found, record)
	})
}

// SelectByIODEAt copies the LNAV record with an issue that holds at an instant.
func (b *BroadcastEphemeris) SelectByIODEAt(satellite string, iode uint8, t float64) (NativeBroadcastRecord, bool, error) {
	return b.selectRecord(satellite, func(store *C.SidereonBroadcastEphemeris, sat *C.char, found *C.bool, record *C.SidereonBroadcastRecord) C.enum_SidereonStatus {
		return C.sidereon_broadcast_ephemeris_select_by_iode_at(store, sat, C.uint8_t(iode), C.double(t), found, record)
	})
}

func (b *BroadcastEphemeris) selectRecord(satellite string, call func(*C.SidereonBroadcastEphemeris, *C.char, *C.bool, *C.SidereonBroadcastRecord) C.enum_SidereonStatus) (NativeBroadcastRecord, bool, error) {
	var found C.bool
	var record C.SidereonBroadcastRecord
	err := b.withSatellite(satellite, func(store *C.SidereonBroadcastEphemeris, sat *C.char) C.enum_SidereonStatus {
		return call(store, sat, &found, &record)
	})
	if err != nil || !bool(found) {
		return NativeBroadcastRecord{}, false, err
	}
	return broadcastRecordFromC(record), true, nil
}

// StateByIODEAt gives the state from the LNAV record with an issue.
func (b *BroadcastEphemeris) StateByIODEAt(satellite string, iode uint8, t float64) (position [3]float64, clock float64, found bool, err error) {
	var present C.bool
	var place [3]C.double
	var bias C.double
	err = b.withSatellite(satellite, func(store *C.SidereonBroadcastEphemeris, sat *C.char) C.enum_SidereonStatus {
		return C.sidereon_broadcast_ephemeris_state_by_iode_at(store, sat, C.uint8_t(iode), C.double(t), &present, &place[0], &bias)
	})
	if err != nil {
		return position, 0, false, err
	}
	return vector3FromC(place), float64(bias), bool(present), nil
}

// SingleFrequencyGroupDelayS gives the group delay that a single-frequency
// solve applies.
func (b *BroadcastEphemeris) SingleFrequencyGroupDelayS(satellite string, t float64) (float64, bool, error) {
	var present C.bool
	var value C.double
	err := b.withSatellite(satellite, func(store *C.SidereonBroadcastEphemeris, sat *C.char) C.enum_SidereonStatus {
		return C.sidereon_broadcast_ephemeris_single_frequency_group_delay_s(store, sat, C.double(t), &present, &value)
	})
	if err != nil {
		return 0, false, err
	}
	return float64(value), bool(present), nil
}

// SBASRecords copies the SBAS records of the product.
func (b *BroadcastEphemeris) SBASRecords() (records []NativeSbasRecord, err error) {
	err = b.withStore(func(store *C.SidereonBroadcastEphemeris) error {
		rows, err := copyRowsLocked("SBAS records", func(out *C.SidereonSbasRecord, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_broadcast_ephemeris_sbas_records(store, out, n, w, r)
		})
		if err != nil {
			return err
		}
		records = make([]NativeSbasRecord, len(rows))
		for i, row := range rows {
			records[i] = sbasRecordFromC(row)
		}
		return nil
	})
	return records, err
}

// Report copies what the reader of the product left out and read through.
func (b *BroadcastEphemeris) Report() (skipped, departures []NavDeparture, err error) {
	err = b.withStore(func(store *C.SidereonBroadcastEphemeris) error {
		var skippedCount, departureCount C.size_t
		if err := statusErrorLocked(uint32(C.sidereon_broadcast_ephemeris_report_counts(store, &skippedCount, &departureCount))); err != nil {
			return err
		}
		if skipped, err = navDeparturesLocked(skippedCount, func(index C.size_t, out *C.SidereonNavDeparture) C.enum_SidereonStatus {
			var block C.SidereonSkippedNavRecord
			status := C.sidereon_broadcast_ephemeris_skipped(store, index, &block)
			out.line, out.satellite = block.line, block.satellite
			return status
		}, func(index C.size_t, out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_broadcast_ephemeris_skipped_message(store, index, out, n, w, r)
		}); err != nil {
			return err
		}
		departures, err = navDeparturesLocked(departureCount, func(index C.size_t, out *C.SidereonNavDeparture) C.enum_SidereonStatus {
			return C.sidereon_broadcast_ephemeris_departure(store, index, out)
		}, func(index C.size_t, out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_broadcast_ephemeris_departure_message(store, index, out, n, w, r)
		})
		return err
	})
	if err != nil {
		return nil, nil, err
	}
	return skipped, departures, nil
}

// navDeparturesLocked copies a list of departures with their texts.
func navDeparturesLocked(count C.size_t, item func(C.size_t, *C.SidereonNavDeparture) C.enum_SidereonStatus, message func(C.size_t, *C.uint8_t, C.size_t, *C.size_t, *C.size_t) C.enum_SidereonStatus) ([]NavDeparture, error) {
	total, err := sizeTToInt(count, "navigation departure count")
	if err != nil {
		return nil, err
	}
	rows := make([]NavDeparture, total)
	for i := range rows {
		var row C.SidereonNavDeparture
		if err := statusErrorLocked(uint32(item(C.size_t(i), &row))); err != nil {
			return nil, err
		}
		line, err := sizeTToInt(row.line, "navigation file line")
		if err != nil {
			return nil, err
		}
		text, err := copyNativeBytesLocked("navigation departure", func(out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return message(C.size_t(i), out, n, w, r)
		})
		if err != nil {
			return nil, err
		}
		rows[i] = NavDeparture{Line: line, Satellite: tokenFromC(row.satellite), Kind: uint32(row.kind), Message: string(text)}
	}
	return rows, nil
}

// retainCall keeps what the function of the caller reports during one call.
type retainCall struct {
	keep     func(NativeBroadcastRecord) (bool, error)
	err      error
	panicked bool
	value    any
}

// decide asks the function of the caller. It must not panic through C.
func (call *retainCall) decide(record NativeBroadcastRecord) (keep, ok bool) {
	call.panicked = true
	defer func() {
		if call.panicked {
			call.value = recover()
			ok = false
		}
	}()
	keep, call.err = call.keep(record)
	call.panicked = false
	return keep, call.err == nil
}

//export sidereonGoRetainRecord
func sidereonGoRetainRecord(data unsafe.Pointer, record *C.SidereonBroadcastRecord, out *C.bool) C.int32_t {
	call := cgo.Handle(*(*C.uintptr_t)(data)).Value().(*retainCall)
	keep, ok := call.decide(broadcastRecordFromC(*record))
	if !ok {
		return 1
	}
	*out = C.bool(keep)
	return 0
}

// Retain keeps the records that a function of the caller accepts.
func (b *BroadcastEphemeris) Retain(keep func(NativeBroadcastRecord) (bool, error)) error {
	if b == nil || b.resource == nil {
		return ErrClosed
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	memory, err := allocRows[C.uintptr_t](alloc, 1, "record filter")
	if err != nil {
		return err
	}
	call := &retainCall{keep: keep}
	handle := cgo.NewHandle(call)
	defer handle.Delete()
	memory[0] = C.uintptr_t(handle)
	err = withFunctionOfCaller(func() error {
		return b.resource.withExclusive(func(p unsafe.Pointer) error {
			return statusCall(func() C.enum_SidereonStatus {
				return C.sidereon_broadcast_ephemeris_retain((*C.SidereonBroadcastEphemeris)(p), C.go_retain_record(), unsafe.Pointer(&memory[0]))
			})
		})
	})
	runtime.KeepAlive(b)
	if call.panicked {
		panic(call.value)
	}
	if call.err != nil {
		return call.err
	}
	return err
}

// SBASRecordPositionClock evaluates an SBAS record at an instant.
func SBASRecordPositionClock(record NativeSbasRecord, t float64) (position [3]float64, clock float64, err error) {
	value, err := sbasRecordToC(record)
	if err != nil {
		return position, 0, err
	}
	var place [3]C.double
	var bias C.double
	err = statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_broadcast_sbas_record_position_clock(&value, C.double(t), &place[0], &bias)
	})
	if err != nil {
		return position, 0, err
	}
	return vector3FromC(place), float64(bias), nil
}

// GlonassRecordValuesOf gives the values that follow from a GLONASS record.
func GlonassRecordValuesOf(record NativeGlonassRecord) (GlonassRecordValues, error) {
	value, err := glonassRecordToC(record)
	if err != nil {
		return GlonassRecordValues{}, err
	}
	var out C.SidereonGlonassRecordValues
	err = statusCall(func() C.enum_SidereonStatus { return C.sidereon_broadcast_glonass_record_values(&value, &out) })
	if err != nil {
		return GlonassRecordValues{}, err
	}
	return GlonassRecordValues{
		IsHealthy: bool(out.is_healthy), ToeGPSTJ2000S: float64(out.toe_gpst_j2000_s),
		HasSingleFrequencyGroupDelayS: bool(out.has_single_frequency_group_delay_s), SingleFrequencyGroupDelayS: float64(out.single_frequency_group_delay_s),
		HasL1L2GroupDelayS: bool(out.has_l1_l2_group_delay_s), L1L2GroupDelayS: float64(out.l1_l2_group_delay_s),
		HasMessageFrameTimeS: bool(out.has_message_frame_time_s), MessageFrameTimeS: float64(out.message_frame_time_s),
		HasStatusFlags: bool(out.has_status_flags), StatusFlags: uint32(out.status_flags), HasHealthFlags: bool(out.has_health_flags), HealthFlags: uint32(out.health_flags),
	}, nil
}

// GlonassRecordClockBiasS gives the clock bias of a GLONASS record at a time.
func GlonassRecordClockBiasS(record NativeGlonassRecord, t float64) (float64, error) {
	value, err := glonassRecordToC(record)
	if err != nil {
		return 0, err
	}
	var out C.double
	err = statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_broadcast_glonass_record_clock_bias_s(&value, C.double(t), &out)
	})
	return float64(out), err
}

// GroupDelayForMessage gives the delay that belongs to a message.
func GroupDelayForMessage(delays NativeBroadcastGroupDelays, system, message uint32) (float64, bool, error) {
	value := cBroadcastGroupDelays(delays)
	var present C.bool
	var out C.double
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_broadcast_group_delay_for_message(&value, C.uint32_t(system), C.uint32_t(message), &present, &out)
	})
	return float64(out), bool(present), err
}

// IsBeiDouGEO says whether a satellite is a geostationary one of BeiDou.
func IsBeiDouGEO(satellite string) (bool, error) {
	var out C.bool
	err := withTokenError(satellite, "satellite ID", func(sat *C.char) error {
		return statusCall(func() C.enum_SidereonStatus { return C.sidereon_broadcast_is_beidou_geo(sat, &out) })
	})
	return bool(out), err
}

// BroadcastSatelliteStateCNAV evaluates the orbit and clock of a CNAV message.
func BroadcastSatelliteStateCNAV(elements NativeKeplerianElements, aDot, deltaN0Dot float64, clock NativeClockPolynomial, constants NativeConstellationConstants, tSOW, tGD float64) (NativeSatelliteState, error) {
	orbitElements, polynomial, consts := cElements(elements), cClock(clock), cConstellation(constants)
	var result C.SidereonSatelliteState
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_broadcast_satellite_state_cnav(&orbitElements, C.double(aDot), C.double(deltaN0Dot), &polynomial, &consts, C.double(tSOW), C.double(tGD), &result)
	})
	if err != nil {
		return NativeSatelliteState{}, err
	}
	orbit, err := orbitStateFromC(result.orbit)
	if err != nil {
		return NativeSatelliteState{}, err
	}
	return NativeSatelliteState{Orbit: orbit, Clock: clockOffsetFromC(result.clock)}, nil
}

// CompareWindowDefaultMaxEpochs gives the most epochs of a comparison window
// for which no other limit is stated.
func CompareWindowDefaultMaxEpochs() (count uint64, err error) {
	withCThread(func() { count = uint64(C.sidereon_broadcast_comparison_default_max_epochs()) })
	return count, nil
}

// CompareWindowEpochs copies the epochs of a comparison window.
func CompareWindowEpochs(window NativeCompareWindow, maxEpochs uint64) (epochs []NativeCompareEpoch, err error) {
	value := cCompareWindow(window)
	err = withCThreadError(func() error {
		rows, err := copyRowsLocked("comparison epochs", func(out *C.SidereonCompareEpoch, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_broadcast_comparison_window_epochs(&value, C.uint64_t(maxEpochs), out, n, w, r)
		})
		if err != nil {
			return err
		}
		epochs = make([]NativeCompareEpoch, len(rows))
		for i, row := range rows {
			epochs[i] = NativeCompareEpoch{
				BroadcastTJ2000S: float64(row.broadcast_t_j2000_s), PreciseJDWhole: float64(row.precise_jd_whole), PreciseJDFraction: float64(row.precise_jd_fraction),
				PrecisePlusJDWhole: float64(row.precise_plus_jd_whole), PrecisePlusJDFraction: float64(row.precise_plus_jd_fraction),
				PreciseMinusJDWhole: float64(row.precise_minus_jd_whole), PreciseMinusJDFraction: float64(row.precise_minus_jd_fraction),
			}
		}
		return nil
	})
	return epochs, err
}
