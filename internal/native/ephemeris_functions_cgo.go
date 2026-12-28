//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
#include <stdint.h>
#include <stdlib.h>

extern int32_t sidereonGoEphemerisState(void *, char *, double, double, SidereonEphemerisFunctionState *);

// What a source with functions or stated coefficients keeps in place during a call.
typedef struct GoSourceMemory {
	SidereonEphemerisSourceRefV2 ref;
	SidereonEphemerisSourceFunctions functions;
	SidereonBroadcastIonosphere ionosphere;
	SidereonSsrSourceOptions ssr_options;
	uint32_t ut1_departure;
	uintptr_t call;
} GoSourceMemory;

static inline void go_source_functions(GoSourceMemory *memory) {
	memory->functions.state = (SidereonEphemerisStateFunction)sidereonGoEphemerisState;
	memory->functions.user_data = &memory->call;
}
*/
import "C"

import (
	"errors"
	"runtime/cgo"
	"unsafe"
)

// sourceCall keeps what the functions of a source report during one call.
type sourceCall struct {
	functions *EphemerisFunctions
	err       error
	panicked  bool
	value     any
}

// finish replaces the error of the call by that of the function, and raises a
// panic of the function again.
func (call *sourceCall) finish(err error) error {
	if call.panicked {
		panic(call.value)
	}
	if call.err != nil {
		return call.err
	}
	return err
}

// state asks the function of the source. It must not panic through C.
func (call *sourceCall) state(satellite string, t, remainder float64) (state EphemerisFunctionState, ok bool) {
	if call.err != nil || call.panicked {
		return state, false
	}
	call.panicked = true
	defer func() {
		if call.panicked {
			call.value = recover()
			ok = false
		}
	}()
	state, call.err = call.functions.State(satellite, t, remainder)
	call.panicked = false
	return state, call.err == nil
}

//export sidereonGoEphemerisState
func sidereonGoEphemerisState(data unsafe.Pointer, satellite *C.char, t, remainder C.double, out *C.SidereonEphemerisFunctionState) C.int32_t {
	call := cgo.Handle(*(*C.uintptr_t)(data)).Value().(*sourceCall)
	state, ok := call.state(C.GoString(satellite), float64(t), float64(remainder))
	if !ok {
		return 1
	}
	*out = C.SidereonEphemerisFunctionState{
		has_state: C.bool(state.HasState), position_ecef_m: vector3C(state.PositionECEFM),
		has_clock: C.bool(state.HasClock), clock_s: C.double(state.ClockS),
		has_velocity: C.bool(state.HasVelocity), velocity_ecef_m_s: vector3C(state.VelocityECEFMS),
		has_group_delay: C.bool(state.HasGroupDelay), group_delay_s: C.double(state.GroupDelayS),
		has_clock_relativity: C.bool(state.HasClockRelativity), clock_relativity_s: C.double(state.ClockRelativityS),
		variance_m2: C.double(state.VarianceM2),
	}
	return 0
}

func vector3C(value [3]float64) [3]C.double {
	return [3]C.double{C.double(value[0]), C.double(value[1]), C.double(value[2])}
}

func klobucharSetC(value KlobucharSet) C.SidereonKlobucharAlphaBeta {
	out := C.SidereonKlobucharAlphaBeta{present: C.bool(value.Present)}
	for i := range value.Alpha {
		out.alpha[i], out.beta[i] = C.double(value.Alpha[i]), C.double(value.Beta[i])
	}
	return out
}

func klobucharSetFromC(value C.SidereonKlobucharAlphaBeta) KlobucharSet {
	out := KlobucharSet{Present: bool(value.present)}
	for i := range out.Alpha {
		out.Alpha[i], out.Beta[i] = float64(value.alpha[i]), float64(value.beta[i])
	}
	return out
}

func klobucharAreaC(value KlobucharArea) C.SidereonKlobucharArea {
	return C.SidereonKlobucharArea{
		longitude_deg: [2]C.double{C.double(value.LongitudeDeg[0]), C.double(value.LongitudeDeg[1])},
		latitude_deg:  [2]C.double{C.double(value.LatitudeDeg[0]), C.double(value.LatitudeDeg[1])},
	}
}

func klobucharAreaFromC(value C.SidereonKlobucharArea) KlobucharArea {
	return KlobucharArea{
		LongitudeDeg: [2]float64{float64(value.longitude_deg[0]), float64(value.longitude_deg[1])},
		LatitudeDeg:  [2]float64{float64(value.latitude_deg[0]), float64(value.latitude_deg[1])},
	}
}

// KlobucharAreaContains reports whether a receiver is in the area.
func KlobucharAreaContains(area KlobucharArea, receiver Geodetic) (bool, error) {
	value := klobucharAreaC(area)
	position := C.SidereonGeodetic{lat_rad: C.double(receiver.LatitudeRad), lon_rad: C.double(receiver.LongitudeRad), height_m: C.double(receiver.HeightM)}
	var out C.bool
	err := callStatus(func() uint32 { return uint32(C.sidereon_klobuchar_area_contains(&value, &position, &out)) })
	return bool(out), err
}

// withRef calls fn with a reference to the source, which holds during the call.
func (call *sourceCall) withRef(src EphemerisSourceRef, resolved map[uintptr]unsafe.Pointer, fn func(*C.SidereonEphemerisSourceRef) error) error {
	var ref C.SidereonEphemerisSourceRef
	if src.Kind != EphemerisSourceKindFunctionsValue {
		var err error
		if ref, err = buildSourceRefFromResolved(src, resolved); err != nil {
			return err
		}
		if src.Ionosphere == nil && src.SSROptions == nil {
			return fn(&ref)
		}
	}
	memory := (*C.GoSourceMemory)(C.calloc(1, C.size_t(unsafe.Sizeof(C.GoSourceMemory{}))))
	if memory == nil {
		return errors.New("sidereon: unable to allocate the ephemeris source")
	}
	defer C.free(unsafe.Pointer(memory))
	err := callStatus(func() uint32 {
		if src.Kind != EphemerisSourceKindFunctionsValue {
			return uint32(C.sidereon_ephemeris_source_ref_v2_init(&ref, &memory.ref))
		}
		call.functions = src.Functions
		handle := cgo.NewHandle(call)
		memory.call = C.uintptr_t(handle)
		C.go_source_functions(memory)
		memory.functions.clock_includes_relativity = C.bool(src.Functions.ClockIncludesRelativity)
		memory.functions.has_time_scale = C.bool(src.Functions.HasTimeScale)
		memory.functions.time_scale = C.uint32_t(src.Functions.TimeScale)
		return uint32(C.sidereon_ephemeris_source_ref_v2_functions(&memory.functions, &memory.ref))
	})
	if memory.call != 0 {
		defer cgo.Handle(memory.call).Delete()
	}
	if err != nil {
		return err
	}
	if src.RINEXBroadcastContext != nil {
		memory.ref.base.rinex_broadcast_context = (*C.SidereonBroadcastEphemeris)(resolved[uintptr(unsafe.Pointer(src.RINEXBroadcastContext.resource))])
	}
	if sets := src.Ionosphere; sets != nil {
		memory.ionosphere = C.SidereonBroadcastIonosphere{
			gps: klobucharSetC(sets.GPS), beidou: klobucharSetC(sets.BeiDou),
			galileo:         C.SidereonGalileoNequickCoeffs{present: C.bool(sets.GalileoPresent), ai0: C.double(sets.Galileo[0]), ai1: C.double(sets.Galileo[1]), ai2: C.double(sets.Galileo[2])},
			qzss_wide_area:  klobucharSetC(sets.QZSSWideArea),
			qzss_japan_area: klobucharSetC(sets.QZSSJapanArea),
			navic:           klobucharSetC(sets.NavIC),
			navic_l1:        C.SidereonNavicL1Klobuchar{coefficients: klobucharSetC(sets.NavICL1), area: klobucharAreaC(sets.NavICL1Area)},
		}
		memory.ref.ionosphere = &memory.ionosphere
	}
	options := src.SSROptions
	if options == nil {
		return fn(&memory.ref.base)
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	providers, first, err := rowsOrEmpty[C.uint16_t](alloc, len(options.RegionalProviders), options.RegionalProviders == nil, "SSR regional providers")
	if err != nil {
		return err
	}
	for i, provider := range options.RegionalProviders {
		providers[i] = C.uint16_t(provider)
	}
	memory.ssr_options = C.SidereonSsrSourceOptions{
		regional_providers: first, regional_provider_count: C.size_t(len(options.RegionalProviders)),
		satellite_attitude: C.uint32_t(options.SatelliteAttitude), ut1_permissive: C.bool(options.PermissiveUT1), ut1_departure: &memory.ut1_departure,
	}
	if options.SatelliteAntennas != nil {
		memory.ssr_options.satellite_antennas = (*C.SidereonAntex)(resolved[uintptr(unsafe.Pointer(options.SatelliteAntennas.handle))])
	}
	memory.ref.ssr_options = &memory.ssr_options
	err = fn(&memory.ref.base)
	if options.UT1Departure != nil && memory.ut1_departure != C.SIDEREON_DEGRADE_REASON_NONE {
		*options.UT1Departure = uint32(memory.ut1_departure)
	}
	return err
}

// EphemerisSourceIonosphereAt returns the coefficients that a solve over the source
// takes at an instant of GPS time.
func EphemerisSourceIonosphereAt(src EphemerisSourceRef, gpsJ2000S float64) (BroadcastIonosphere, error) {
	var out C.SidereonBroadcastIonosphere
	err := withEphemerisSourceRef(src, nil, func(ref *C.SidereonEphemerisSourceRef, _ map[uintptr]unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_ephemeris_source_ionosphere_at(ref, C.double(gpsJ2000S), &out))
		})
	})
	if err != nil {
		return BroadcastIonosphere{}, err
	}
	return BroadcastIonosphere{
		GPS: klobucharSetFromC(out.gps), BeiDou: klobucharSetFromC(out.beidou),
		GalileoPresent: bool(out.galileo.present),
		Galileo:        [3]float64{float64(out.galileo.ai0), float64(out.galileo.ai1), float64(out.galileo.ai2)},
		QZSSWideArea:   klobucharSetFromC(out.qzss_wide_area), QZSSJapanArea: klobucharSetFromC(out.qzss_japan_area),
		NavIC: klobucharSetFromC(out.navic), NavICL1: klobucharSetFromC(out.navic_l1.coefficients), NavICL1Area: klobucharAreaFromC(out.navic_l1.area),
	}, nil
}
