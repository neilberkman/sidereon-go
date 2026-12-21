//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
*/
import "C"

import "unsafe"

func cTCAPCOptionsV2(value TCAPCOptionsV2) C.SidereonTcaPcOptionsV2 {
	out := C.SidereonTcaPcOptionsV2{
		abi_version:                      C.SIDEREON_TCA_PC_OPTIONS_V2_ABI,
		hard_body_radius_km:              C.double(value.HardBodyRadiusKm),
		method:                           C.uint32_t(value.Method),
		use_default_primary_covariance:   C.bool(value.UseDefaultPrimaryCovariance),
		use_default_secondary_covariance: C.bool(value.UseDefaultSecondaryCovariance),
	}
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			out.primary_covariance_km2[i][j] = C.double(value.PrimaryCovarianceKm2[i][j])
			out.secondary_covariance_km2[i][j] = C.double(value.SecondaryCovarianceKm2[i][j])
		}
	}
	return out
}

// DefaultTCAPCOptionsV2 reads native defaults from sidereon_tca_pc_options_v2_init.
func DefaultTCAPCOptionsV2() (TCAPCOptionsV2, error) {
	var raw C.SidereonTcaPcOptionsV2
	if err := callStatus(func() uint32 { return uint32(C.sidereon_tca_pc_options_v2_init(&raw)) }); err != nil {
		return TCAPCOptionsV2{}, err
	}
	out := TCAPCOptionsV2{
		HardBodyRadiusKm:              float64(raw.hard_body_radius_km),
		Method:                        uint32(raw.method),
		UseDefaultPrimaryCovariance:   bool(raw.use_default_primary_covariance),
		UseDefaultSecondaryCovariance: bool(raw.use_default_secondary_covariance),
	}
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			out.PrimaryCovarianceKm2[i][j] = float64(raw.primary_covariance_km2[i][j])
			out.SecondaryCovarianceKm2[i][j] = float64(raw.secondary_covariance_km2[i][j])
		}
	}
	return out, nil
}

// DefaultTCAPropagatedCovariancePCOptionsV2 reads native defaults from
// sidereon_tca_propagated_covariance_pc_options_v2_init.
func DefaultTCAPropagatedCovariancePCOptionsV2() (TCAPropagatedCovariancePCOptions, error) {
	var raw C.SidereonTcaPropagatedCovariancePcOptionsV2
	if err := callStatus(func() uint32 { return uint32(C.sidereon_tca_propagated_covariance_pc_options_v2_init(&raw)) }); err != nil {
		return TCAPropagatedCovariancePCOptions{}, err
	}
	noise := NativeProcessNoise{
		Kind:            uint32(raw.process_noise.kind),
		RadialKm2S3:     float64(raw.process_noise.q_radial_km2_s3),
		TransverseKm2S3: float64(raw.process_noise.q_transverse_km2_s3),
		NormalKm2S3:     float64(raw.process_noise.q_normal_km2_s3),
	}
	out := TCAPropagatedCovariancePCOptions{
		HardBodyRadiusKm:   float64(raw.base.hard_body_radius_km),
		Method:             uint32(raw.base.method),
		ForceModel:         uint32(raw.base.force_model),
		Integrator:         uint32(raw.base.integrator),
		AbsTol:             float64(raw.base.abs_tol),
		RelTol:             float64(raw.base.rel_tol),
		InitialStepSeconds: float64(raw.base.initial_step_s),
		MinStepSeconds:     float64(raw.base.min_step_s),
		MaxStepSeconds:     float64(raw.base.max_step_s),
		MaxSteps:           uint32(raw.base.max_steps),
		MuKm3PerS2Enabled:  bool(raw.base.mu_km3_s2_enabled),
		MuKm3PerS2:         float64(raw.base.mu_km3_s2),
		ProcessNoise:       &noise,
	}
	for i := 0; i < 6; i++ {
		for j := 0; j < 6; j++ {
			out.PrimaryCovariance0[i][j] = float64(raw.base.primary_covariance0[i][j])
			out.SecondaryCovariance0[i][j] = float64(raw.base.secondary_covariance0[i][j])
		}
	}
	return out, nil
}

// TCACollisionProbabilityV2 evaluates Pc in GCRS with independent per-side
// default-covariance flags.
func TCACollisionProbabilityV2(candidate TCACandidate, options TCAPCOptionsV2) (TCAConjunction, error) {
	c := C.SidereonTcaCandidate{
		tca_time_jd_whole:              C.double(candidate.TCATimeJDWhole),
		tca_time_jd_fraction:           C.double(candidate.TCATimeJDFraction),
		tca_seconds_since_window_start: C.double(candidate.TCASecondsSinceWindowStart),
		miss_distance_km:               C.double(candidate.MissDistanceKm),
	}
	for i := 0; i < 3; i++ {
		c.relative_position_km[i] = C.double(candidate.RelativePositionKm[i])
		c.relative_velocity_km_s[i] = C.double(candidate.RelativeVelocityKmPerS[i])
	}
	pc := cTCAPCOptionsV2(options)
	var out C.SidereonTcaConjunction
	err := callStatus(func() uint32 { return uint32(C.sidereon_tca_collision_probability_v2(&c, &pc, &out)) })
	return tcaConjunctionFromC(out), err
}

// FindTCAConjunctionsV2 finds TCA conjunctions and evaluates Pc using V2 options.
func FindTCAConjunctionsV2(lines [4]string, startWhole, startFraction, endWhole, endFraction float64, tcaOptions *TCAFinderOptions, pcOptions TCAPCOptionsV2) ([]TCAConjunction, error) {
	cLines, release, err := cTLEStrings(lines)
	if err != nil {
		return nil, err
	}
	defer release()
	cTcaOptions, err := cTCAFinderOptionsOrDefault(tcaOptions)
	if err != nil {
		return nil, err
	}
	cPcOptions := cTCAPCOptionsV2(pcOptions)
	rows, err := orbitReadRows("TCA conjunctions", func(out *C.SidereonTcaConjunction, capacity C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_find_tca_conjunctions_from_tles_v2(
			cLines[0], cLines[1], cLines[2], cLines[3],
			C.double(startWhole), C.double(startFraction),
			C.double(endWhole), C.double(endFraction),
			&cTcaOptions, &cPcOptions, out, capacity, written, required,
		)
	})
	if err != nil {
		return nil, err
	}
	return orbitMap(rows, tcaConjunctionFromC), nil
}

// ScreenTCAConjunctionsFromTLECatalogV2 screens a TLE catalog and evaluates Pc
// using V2 options.
func ScreenTCAConjunctionsFromTLECatalogV2(primaryLine1, primaryLine2 string, secondaries []TCATLEPair, startWhole, startFraction, endWhole, endFraction, missDistanceThresholdKm float64, tcaOptions *TCAFinderOptions, pcOptions TCAPCOptionsV2) ([]TCAScreeningConjunctionHit, error) {
	primary1, primary2, catalog, release, err := cTLECatalog(primaryLine1, primaryLine2, secondaries)
	if err != nil {
		return nil, err
	}
	defer release()
	cTcaOptions, err := cTCAFinderOptionsOrDefault(tcaOptions)
	if err != nil {
		return nil, err
	}
	cPcOptions := cTCAPCOptionsV2(pcOptions)
	rows, err := orbitReadRows("TCA catalog conjunction screening", func(out *C.SidereonTcaScreeningConjunctionHit, capacity C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_screen_tca_conjunctions_from_tle_catalog_v2(
			primary1, primary2, catalog, C.size_t(len(secondaries)),
			C.double(startWhole), C.double(startFraction),
			C.double(endWhole), C.double(endFraction),
			C.double(missDistanceThresholdKm),
			&cTcaOptions, &cPcOptions, out, capacity, written, required,
		)
	})
	if err != nil {
		return nil, err
	}
	result := make([]TCAScreeningConjunctionHit, len(rows))
	for i, row := range rows {
		result[i], err = screeningConjunctionHitFromC(row)
		if err != nil {
			return nil, err
		}
	}
	return result, nil
}

func findTCAConjunctionsWithPropagatedCovarianceV2(lines [4]*C.char, epochs [4]float64, tcaOptions *C.SidereonTcaFinderOptions, base *C.SidereonTcaPropagatedCovariancePcOptions, noise NativeProcessNoise, forceInput *TCAForceOptions) ([]TCAConjunction, error) {
	pcV2 := C.SidereonTcaPropagatedCovariancePcOptionsV2{
		abi_version: C.SIDEREON_TCA_PROPAGATED_COVARIANCE_PC_OPTIONS_V2_ABI,
		base:        *base,
		process_noise: C.SidereonProcessNoise{
			kind:                C.uint32_t(noise.Kind),
			q_radial_km2_s3:     C.double(noise.RadialKm2S3),
			q_transverse_km2_s3: C.double(noise.TransverseKm2S3),
			q_normal_km2_s3:     C.double(noise.NormalKm2S3),
		},
	}
	callWithForce := func(forcePtr *C.SidereonTcaForceOptions) ([]TCAConjunction, error) {
		rows, err := orbitReadRows("propagated-covariance TCA conjunctions", func(out *C.SidereonTcaConjunction, capacity C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_find_tca_conjunctions_with_propagated_covariance_from_tles_v2(
				lines[0], lines[1], lines[2], lines[3],
				C.double(epochs[0]), C.double(epochs[1]),
				C.double(epochs[2]), C.double(epochs[3]),
				tcaOptions, &pcV2, forcePtr, out, capacity, written, required,
			)
		})
		if err != nil {
			return nil, err
		}
		return orbitMap(rows, tcaConjunctionFromC), nil
	}
	if forceInput == nil {
		return callWithForce(nil)
	}
	return withPropagationEnvironment(nil, forceInput.Environment, func(_ []unsafe.Pointer, environment *C.SidereonStatePropagationEnvironment) ([]TCAConjunction, error) {
		forceOpts := C.SidereonTcaForceOptions{
			force_components:         cForceModelComponents(forceInput.ForceComponents),
			gravity_tide_system:      environment.gravity_tide_system,
			solar_shadow:             environment.solar_shadow,
			earth_radiation_pressure: environment.earth_radiation_pressure,
		}
		return callWithForce(&forceOpts)
	})
}
