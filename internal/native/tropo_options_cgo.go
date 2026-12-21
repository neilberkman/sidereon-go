//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
*/
import "C"

func zwdProfileFromC(v C.SidereonZwdProfile) ZwdProfile {
	return ZwdProfile{AltitudeClampMinM: float64(v.altitude_clamp.min_m), AltitudeClampMaxM: float64(v.altitude_clamp.max_m), SeaLevelZenithWetDelayM: float64(v.sea_level_zenith_wet_delay_m), WetScaleHeightM: float64(v.wet_scale_height_m)}
}

func cZwdProfile(v ZwdProfile) C.SidereonZwdProfile {
	return C.SidereonZwdProfile{altitude_clamp: C.SidereonZwdAltitudeClamp{min_m: C.double(v.AltitudeClampMinM), max_m: C.double(v.AltitudeClampMaxM)}, sea_level_zenith_wet_delay_m: C.double(v.SeaLevelZenithWetDelayM), wet_scale_height_m: C.double(v.WetScaleHeightM)}
}

func DefaultZwdProfile() (ZwdProfile, error) {
	var out C.SidereonZwdProfile
	err := callStatus(func() uint32 { return uint32(C.sidereon_zwd_profile_init(&out)) })
	return zwdProfileFromC(out), err
}

func DefaultTropoZenithOptions() (TropoZenithOptions, error) {
	var out C.SidereonTropoZenithOptionsV1
	err := callStatus(func() uint32 { return uint32(C.sidereon_tropo_zenith_options_v1_init(&out)) })
	return TropoZenithOptions{Model: uint32(out.model), Profile: zwdProfileFromC(out.zwd_profile)}, err
}

func DefaultZwdSlantOptions() (ZwdSlantOptions, error) {
	var out C.SidereonZwdSlantOptionsV1
	err := callStatus(func() uint32 { return uint32(C.sidereon_zwd_slant_options_v1_init(&out)) })
	return ZwdSlantOptions{UnixNanos: int64(out.epoch.unix_nanos), DayOfYear: uint16(out.epoch.day_of_year), Profile: zwdProfileFromC(out.profile)}, err
}

// TropoZenithDelayWithOptions evaluates zenith delays under the selected
// zenith model; nil options select Saastamoinen.
func TropoZenithDelayWithOptions(receiver Geodetic, met Met, options *TropoZenithOptions) (ZenithDelay, error) {
	cMetValue := cMet(met)
	var opt C.SidereonTropoZenithOptionsV1
	var optPtr *C.SidereonTropoZenithOptionsV1
	if options != nil {
		opt = C.SidereonTropoZenithOptionsV1{abi_version: C.SIDEREON_TROPO_ZENITH_OPTIONS_V1_ABI, model: C.uint32_t(options.Model), zwd_profile: cZwdProfile(options.Profile)}
		optPtr = &opt
	}
	var output C.SidereonZenithDelay
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_tropo_zenith_delay_with_options(cGeodetic(receiver), &cMetValue, optPtr, &output))
	})
	return ZenithDelay{DryM: float64(output.dry_m), WetM: float64(output.wet_m)}, err
}

// TropoZwdZenithWetDelay evaluates the profile's zenith wet delay at
// heightM; a nil profile selects the engine default.
func TropoZwdZenithWetDelay(profile *ZwdProfile, heightM float64) (float64, error) {
	var p C.SidereonZwdProfile
	var pPtr *C.SidereonZwdProfile
	if profile != nil {
		p = cZwdProfile(*profile)
		pPtr = &p
	}
	var out C.double
	err := callStatus(func() uint32 { return uint32(C.sidereon_tropo_zwd_zenith_wet_delay(pPtr, C.double(heightM), &out)) })
	return float64(out), err
}

// TropoZwdDelayXYZ evaluates the altitude-scaled wet slant delay from ECEF
// positions; receiverLonLatAlt, when non-nil, supplies the receiver's
// longitude and latitude in degrees and height in metres.
func TropoZwdDelayXYZ(options ZwdSlantOptions, satelliteECEFM, receiverECEFM [3]float64, receiverLonLatAlt *[3]float64) (float64, error) {
	opt := C.SidereonZwdSlantOptionsV1{abi_version: C.SIDEREON_ZWD_SLANT_OPTIONS_V1_ABI, epoch: C.SidereonZwdEpoch{unix_nanos: C.int64_t(options.UnixNanos), day_of_year: C.uint16_t(options.DayOfYear)}, profile: cZwdProfile(options.Profile)}
	var sat, rcv, lla [3]C.double
	for i := 0; i < 3; i++ {
		sat[i] = C.double(satelliteECEFM[i])
		rcv[i] = C.double(receiverECEFM[i])
	}
	var llaPtr *C.double
	if receiverLonLatAlt != nil {
		for i := 0; i < 3; i++ {
			lla[i] = C.double(receiverLonLatAlt[i])
		}
		llaPtr = &lla[0]
	}
	var out C.double
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_tropo_zwd_delay_xyz(&opt, &sat[0], &rcv[0], llaPtr, &out))
	})
	return float64(out), err
}

// TropoMappingFactorsWithOptions evaluates Niell or VMF1 mapping factors at
// a split Julian date; nil options select Niell.
func TropoMappingFactorsWithOptions(elevationRad float64, receiver Geodetic, scale uint32, jdWhole, jdFraction float64, options *TropoMappingOptions) (MappingFactors, error) {
	var opt C.SidereonTropoMappingOptionsV1
	var optPtr *C.SidereonTropoMappingOptionsV1
	if options != nil {
		opt = cTropoMappingOptions(*options)
		optPtr = &opt
	}
	var output C.SidereonMappingFactors
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_tropo_mapping_factors_with_options(C.double(elevationRad), cGeodetic(receiver), C.uint32_t(scale), C.double(jdWhole), C.double(jdFraction), optPtr, &output))
	})
	return MappingFactors{Dry: float64(output.dry), Wet: float64(output.wet)}, err
}

// TropoMappingFactorsCheckedWithOptions is TropoMappingFactorsWithOptions
// with the typed low-elevation detail.
func TropoMappingFactorsCheckedWithOptions(elevationRad float64, receiver Geodetic, scale uint32, jdWhole, jdFraction float64, options *TropoMappingOptions) (MappingFactors, TropoMappingError, error) {
	var opt C.SidereonTropoMappingOptionsV1
	var optPtr *C.SidereonTropoMappingOptionsV1
	if options != nil {
		opt = cTropoMappingOptions(*options)
		optPtr = &opt
	}
	var output C.SidereonMappingFactors
	var detail C.SidereonTropoMappingError
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_tropo_mapping_factors_checked_with_options(C.double(elevationRad), cGeodetic(receiver), C.uint32_t(scale), C.double(jdWhole), C.double(jdFraction), optPtr, &output, &detail))
	})
	return MappingFactors{Dry: float64(output.dry), Wet: float64(output.wet)}, TropoMappingError{Kind: uint32(detail.kind), ElevationRad: float64(detail.elevation_rad), MinElevationRad: float64(detail.min_elevation_rad)}, err
}
