//! Engine bit-exact references for the two-body conversions, initial orbit
//! determination, Lambert transfers, the TLE fit, NRLMSISE-00 at its branch
//! altitudes, and orbit fits whose force model needs an Earth orientation when
//! the caller gives no provider.

use serde_json::{json, Value};
use sidereon_core::astro::anomaly::{
    eccentric_to_mean, eccentric_to_true, mean_to_eccentric, mean_to_true, propagate_kepler,
    solve_kepler, true_to_eccentric, true_to_mean,
};
use sidereon_core::astro::atmosphere::{gtd7d, local_solar_time, Flags, NrlmsiseInput};
use sidereon_core::astro::constants::MU_EARTH;
use sidereon_core::astro::elements::{coe2rv, rv2coe, ClassicalElements, OrbitType};
use sidereon_core::astro::equinoctial::{
    coe2eq, coe2mee, eq2coe, eq2rv, mee2coe, mee2rv, rv2eq, rv2mee, EquinoctialElements,
    ModifiedEquinoctialElements, RetrogradeFactor,
};
use sidereon_core::astro::forces::{
    SolidEarthPoleTideGravity, SolidEarthTideGravity, SphericalHarmonicGravityConfig,
};
use sidereon_core::astro::frames::orientation::TdbEarthOrientationProvider;
use sidereon_core::astro::iod::{gauss_angles, gibbs, hgibbs};
use sidereon_core::astro::lambert::{battin, DirectionOfEnergy, DirectionOfMotion};
use sidereon_core::astro::propagator::{
    ForceModelComponents, ForceModelKind, IntegratorKind, PropagationContext, StatePropagator,
};
use sidereon_core::astro::relative::mean_motion_from_state;
use sidereon_core::astro::sgp4::{fit_tle, FitConfig, FitSample, JulianDate};
use sidereon_core::astro::state::CartesianState;
use sidereon_core::astro::time::ValidityMode;
use sidereon_core::ephemeris::Sp3;
use sidereon_core::orbit_determination::{
    fit_sp3_ecef_orbit_parameters_with_validity, fit_sp3_precise_orbit_with_validity,
    OrbitFitOptions, OrbitParameterFitOptions,
};
use sidereon_core::satellite_events::{
    sp3_orbit_events, GapFitOptions, SatelliteSelection, Sp3OrbitEventOptions, UntestedReason,
};
use sidereon_core::GnssSatelliteId;
use std::path::Path;
use std::str::FromStr;
use std::sync::Arc;

use crate::request_options::satellite_event_report_json;

fn b(value: f64) -> String {
    format!("{:016x}", value.to_bits())
}

fn v3(value: [f64; 3]) -> Value {
    json!(value.map(b))
}

/// The result, or null when the engine refuses the input.
fn accepted<T, E>(value: Result<T, E>, encode: impl Fn(T) -> Value) -> Value {
    value.map_or(Value::Null, encode)
}

fn coe_json(coe: ClassicalElements) -> Value {
    let values = [
        coe.p, coe.a, coe.ecc, coe.incl, coe.raan, coe.argp, coe.nu, coe.arglat, coe.truelon,
        coe.lonper,
    ];
    json!({
        "values": values.map(b),
        "type": match coe.orbit_type {
            OrbitType::EllipticalInclined => "EllipticalInclined",
            OrbitType::EllipticalEquatorial => "EllipticalEquatorial",
            OrbitType::CircularInclined => "CircularInclined",
            OrbitType::CircularEquatorial => "CircularEquatorial",
        },
    })
}

fn state_json((r, v): ([f64; 3], [f64; 3])) -> Value {
    json!({ "r": v3(r), "v": v3(v) })
}

fn eq_json(eq: EquinoctialElements) -> Value {
    let values = [eq.a, eq.h, eq.k, eq.p, eq.q, eq.lambda];
    json!(values.map(b))
}

fn mee_json(mee: ModifiedEquinoctialElements) -> Value {
    let values = [mee.p, mee.f, mee.g, mee.h, mee.k, mee.l];
    json!(values.map(b))
}

fn conversions_section() -> Value {
    let circular = (MU_EARTH / 7000.0).sqrt();
    let escape = (2.0 * MU_EARTH / 7000.0).sqrt();
    let cases: [(&str, [f64; 3], [f64; 3]); 9] = [
        ("ellipse", [7000.0, 100.0, 200.0], [0.1, 7.4, 1.0]),
        (
            "eccentric",
            [-12_214.838_99, 10_249.467_31, 2.0],
            [-4.733_79, -3.0, 1.6],
        ),
        ("near circular", [7000.0, 0.0, 0.0], [1.0e-7, 6.0, 4.514]),
        ("circular", [7000.0, 0.0, 0.0], [0.0, 0.0, circular]),
        (
            "circular equatorial",
            [7000.0, 0.0, 0.0],
            [0.0, circular, 0.0],
        ),
        ("near equatorial", [7000.0, 1.0, 1.0e-5], [0.2, 7.8, 1.0e-8]),
        ("retrograde", [7000.0, 100.0, 5.0], [0.1, -7.4, 1.0e-4]),
        (
            "near parabolic",
            [7000.0, 0.0, 0.0],
            [0.0, 0.8 * escape, 0.599_999_9 * escape],
        ),
        ("hyperbola", [7000.0, 300.0, -800.0], [2.0, 9.0, 8.0]),
    ];
    let factors = [
        ("prograde", RetrogradeFactor::Prograde),
        ("retrograde", RetrogradeFactor::Retrograde),
    ];
    let mut rows = Vec::new();
    for (name, r, v) in cases {
        let coe = rv2coe(r, v, MU_EARTH).unwrap();
        let mut row = json!({
            "name": name,
            "r": v3(r),
            "v": v3(v),
            "coe": coe_json(coe),
            "state": state_json(coe2rv(&coe, MU_EARTH).unwrap()),
            "mean_motion": accepted(
                mean_motion_from_state(&CartesianState::new(0.0, r, v)),
                |n| json!(b(n)),
            ),
        });
        for (label, factor) in factors {
            let eq = rv2eq(r, v, MU_EARTH, factor);
            let mee = rv2mee(r, v, MU_EARTH, factor);
            row[label] = json!({
                "eq": accepted(eq, eq_json),
                "eq_state": accepted(eq.and_then(|eq| eq2rv(&eq, MU_EARTH)), state_json),
                "eq_coe": accepted(eq.and_then(|eq| eq2coe(&eq)), coe_json),
                "coe_eq": accepted(coe2eq(&coe, factor), eq_json),
                "mee": accepted(mee, mee_json),
                "mee_state": accepted(mee.and_then(|mee| mee2rv(&mee, MU_EARTH)), state_json),
                "mee_coe": accepted(mee.and_then(|mee| mee2coe(&mee)), coe_json),
                "coe_mee": accepted(coe2mee(&coe, factor), mee_json),
            });
        }
        let dts = [0.0, 60.0, -5400.0, 864_000.0];
        row["kepler"] = dts
            .iter()
            .map(|dt| {
                json!({
                    "dt": b(*dt),
                    "coe": coe_json(propagate_kepler(&coe, MU_EARTH, *dt).unwrap()),
                })
            })
            .collect();
        rows.push(row);
    }
    json!(rows)
}

fn anomalies_section() -> Value {
    let mut rows = Vec::new();
    for ecc in [0.0, 1.0e-3, 0.3, 0.9, 0.999_999, 1.0, 1.000_001, 1.5, 12.0] {
        for anomaly in [0.0, 1.0e-6, 0.7, -1.4, 3.0, 40.0, 1.0e5] {
            let solution = solve_kepler(anomaly, ecc);
            let value = |r: Result<f64, _>| {
                accepted::<f64, sidereon_core::astro::anomaly::AnomalyError>(r, |x| json!(b(x)))
            };
            rows.push(json!({
                "ecc": b(ecc),
                "anomaly": b(anomaly),
                "solve": accepted(
                    solution,
                    |s| json!({ "anomaly": b(s.anomaly), "iterations": s.iterations }),
                ),
                "mean_to_eccentric": value(mean_to_eccentric(anomaly, ecc)),
                "mean_to_true": value(mean_to_true(anomaly, ecc)),
                "eccentric_to_mean": value(eccentric_to_mean(anomaly, ecc)),
                "eccentric_to_true": value(eccentric_to_true(anomaly, ecc)),
                "true_to_eccentric": value(true_to_eccentric(anomaly, ecc)),
                "true_to_mean": value(true_to_mean(anomaly, ecc)),
            }));
        }
    }
    json!(rows)
}

/// Positions of one two-body orbit at `times_s`, the input of the initial orbit
/// determinations.
fn arc(r: [f64; 3], v: [f64; 3], times_s: [f64; 3]) -> [[f64; 3]; 3] {
    let coe = rv2coe(r, v, MU_EARTH).unwrap();
    times_s.map(|t| {
        coe2rv(&propagate_kepler(&coe, MU_EARTH, t).unwrap(), MU_EARTH)
            .unwrap()
            .0
    })
}

fn iod_section() -> Value {
    let angles = |(v, t12, t23, copa): ([f64; 3], f64, f64, f64)| {
        json!({ "v": v3(v), "theta12": b(t12), "theta23": b(t23), "coplanar": b(copa) })
    };
    let jd = 2_459_000.5;
    let mut positions = Vec::new();
    for (name, r, v, step_s) in [
        ("low orbit", [7000.0, 100.0, 200.0], [0.1, 7.4, 1.0], 76.0),
        ("long arc", [7000.0, 100.0, 200.0], [0.1, 7.4, 1.0], 1500.0),
        ("navigation orbit", [26_560.0, 0.0, 10.0], [0.0, 2.2, 3.2], 900.0),
    ] {
        let [r1, r2, r3] = arc(r, v, [0.0, step_s, 2.1 * step_s]);
        let days = [0.0, step_s / 86_400.0, 2.1 * step_s / 86_400.0].map(|d| jd + d);
        positions.push(json!({
            "name": name,
            "r": [v3(r1), v3(r2), v3(r3)],
            "jd": days.map(b),
            "gibbs": angles(gibbs(&r1, &r2, &r3).unwrap()),
            "hgibbs": angles(hgibbs(&r1, &r2, &r3, days[0], days[1], days[2]).unwrap()),
        }));
    }

    let sites = [
        [4054.881, 2748.195, 4074.237],
        [3956.224, 2888.232, 4074.364],
        [3905.073, 2956.935, 4074.430],
    ];
    let mut sights = Vec::new();
    for (name, r, v, times_s) in [
        ("low orbit", [6900.0, 3500.0, 4200.0], [-3.0, 6.0, 1.5], [0.0, 60.0, 140.0]),
        (
            "beyond geostationary",
            [60_000.0, 30_000.0, 20_000.0],
            [-1.0, 1.9, 0.4],
            [0.0, 3600.0, 7200.0],
        ),
        (
            "epochs out of order",
            [6900.0, 3500.0, 4200.0],
            [-3.0, 6.0, 1.5],
            [140.0, 60.0, 0.0],
        ),
    ] {
        let points = arc(r, v, times_s);
        let mut decl = [0.0; 3];
        let mut rtasc = [0.0; 3];
        for i in 0..3 {
            let [x, y, z] = [0, 1, 2].map(|k| points[i][k] - sites[i][k]);
            decl[i] = z.atan2((x * x + y * y).sqrt());
            rtasc[i] = y.atan2(x);
        }
        let fraction = times_s.map(|t| 0.25 + t / 86_400.0);
        let (position, velocity) =
            gauss_angles(&decl, &rtasc, &[jd; 3], &fraction, &sites).unwrap();
        sights.push(json!({
            "name": name,
            "decl": v3(decl),
            "rtasc": v3(rtasc),
            "jd": v3([jd; 3]),
            "jdf": v3(fraction),
            "sites": sites.map(v3),
            "r": v3(position),
            "v": v3(velocity),
        }));
    }
    json!({ "positions": positions, "sights": sights })
}

fn lambert_section() -> Value {
    let r1 = [15_945.34, 0.0, 0.0];
    let r2 = [12_214.838_99, 10_249.467_31, 0.0];
    let v1 = [0.0, 4.999_792, 0.5];
    let mut rows = Vec::new();
    for (r2, dt) in [
        (r2, 4560.0),
        (r2, 1000.0),
        (r2, 92_854.234),
        ([-15_000.0, 200.0, 900.0], 14_000.0),
        ([-20_000.0, 0.0, 0.0], 20_000.0),
    ] {
        for (dm, motion) in [(0, DirectionOfMotion::Short), (1, DirectionOfMotion::Long)] {
            for (de, energy) in [(0, DirectionOfEnergy::Low), (1, DirectionOfEnergy::High)] {
                for nrev in [0, 1] {
                    rows.push(json!({
                        "r1": v3(r1),
                        "r2": v3(r2),
                        "v1": v3(v1),
                        "dt": b(dt),
                        "direction": dm,
                        "energy": de,
                        "revolutions": nrev,
                        "transfer": accepted(
                            battin(&r1, &r2, &v1, motion, energy, nrev, dt),
                            state_json,
                        ),
                    }));
                }
            }
        }
    }
    assert!(rows.iter().filter(|row| !row["transfer"].is_null()).count() > 20);
    json!(rows)
}

fn tle_fit_section() -> Value {
    let coe = rv2coe([6800.0, 50.0, 100.0], [0.05, 5.4, 5.4], MU_EARTH).unwrap();
    let epoch = 2_459_000.5;
    let mut samples = Vec::new();
    let mut inputs = Vec::new();
    for i in 0..31 {
        let t = 180.0 * f64::from(i);
        let (r, v) = coe2rv(&propagate_kepler(&coe, MU_EARTH, t).unwrap(), MU_EARTH).unwrap();
        let fraction = t / 86_400.0;
        inputs.push(json!({ "jdf": b(fraction), "r": v3(r), "v": v3(v) }));
        samples.push(FitSample {
            epoch: JulianDate(epoch, fraction),
            position_teme_km: r,
            velocity_teme_km_s: Some(v),
        });
    }
    let fit = fit_tle(&samples, &FitConfig::default()).unwrap();
    json!({
        "jd": b(epoch),
        "samples": inputs,
        "line1": fit.line1,
        "line2": fit.line2,
        "rms_position_km": b(fit.stats.rms_position_km),
        "cost": b(fit.stats.cost),
        "optimality": b(fit.stats.optimality),
        "nfev": fit.stats.nfev,
    })
}

fn atmosphere_section() -> Value {
    let mut rows = Vec::new();
    for (name, alt, sec, lon, ap) in [
        ("200 km", 200.0, 43_200.0, 12.0, 4.0),
        ("local midnight", 300.0, 0.0, 0.0, 4.0),
        ("before local midnight", 300.0, 86_399.999, 0.0, 4.0),
        ("high ap at 60 km", 60.0, 43_200.0, 12.0, 700.0),
        ("high ap at 30 km", 30.0, 43_200.0, 12.0, 2000.0),
    ] {
        let input = NrlmsiseInput {
            year: 2020,
            doy: 175,
            sec,
            alt,
            g_lat: 55.0,
            g_long: lon,
            lst: local_solar_time(sec, lon),
            f107a: 150.0,
            f107: 150.0,
            ap,
            ap_array: None,
        };
        let out = gtd7d(&input, &Flags::metric()).unwrap();
        rows.push(json!({
            "name": name,
            "altitude_km": b(alt),
            "second": b(sec),
            "longitude_deg": b(lon),
            "ap": b(ap),
            "density_kg_m3": b(out.density()),
            "temperature_k": b(out.temperature_alt()),
        }));
    }
    json!(rows)
}

/// The force models that need an Earth orientation.
fn oriented_models() -> [(&'static str, ForceModelKind); 4] {
    let two_body = ForceModelComponents::earth_two_body();
    [
        (
            "earth_phase_b",
            ForceModelKind::earth_phase_b(4, 4, None).unwrap(),
        ),
        (
            "solid_earth_tide",
            ForceModelKind::composite(
                two_body.with_solid_earth_tide(SolidEarthTideGravity::default()),
            ),
        ),
        (
            "pole_tide",
            ForceModelKind::composite(
                two_body.with_solid_earth_pole_tide(SolidEarthPoleTideGravity::default()),
            ),
        ),
        (
            "spherical_harmonic",
            ForceModelKind::composite(
                two_body.with_spherical_harmonic(
                    SphericalHarmonicGravityConfig::earth(2, 2).unwrap(),
                ),
            ),
        ),
    ]
}

fn modes() -> [(&'static str, ValidityMode); 2] {
    [
        ("permissive", ValidityMode::Permissive),
        ("strict", ValidityMode::Strict),
    ]
}

/// The built-in Earth orientation with the UT1 policy of the request.
fn built_in(mode: ValidityMode) -> PropagationContext {
    PropagationContext::new().with_body_fixed_frame_provider(Arc::new(
        TdbEarthOrientationProvider::new().with_validity(mode),
    ))
}

fn gap_fit_section(fixtures: &Path) -> Value {
    let products: Vec<Sp3> = ["20240040000", "20240050000", "20240060000"]
        .iter()
        .map(|day| {
            let name = format!("sp3/IGS0OPSFIN_{day}_01D_15M_ORB_G03_G04_G05.SP3");
            Sp3::parse(&std::fs::read(fixtures.join(name)).unwrap()).unwrap()
        })
        .collect();
    let refs: Vec<&Sp3> = products.iter().collect();
    let mut rows = Vec::new();
    for (model, force_model) in oriented_models() {
        for (policy, mode) in modes() {
            let mut gap = GapFitOptions::default();
            gap.side_s = 5400.0;
            gap.min_side_samples = 6;
            gap.validity = mode;
            gap.fit.force_model = force_model;
            gap.fit.integrator = IntegratorKind::Rk4;
            gap.fit.integrator_options.initial_step = 600.0;
            gap.fit.integrator_options.max_step = 600.0;
            gap.fit.propagation_context = built_in(mode);
            let mut options = Sp3OrbitEventOptions::default();
            options.satellites =
                SatelliteSelection::Satellites(vec![GnssSatelliteId::from_str("G03").unwrap()]);
            options.gap_fit = Some(gap);
            let report = sp3_orbit_events(&refs, &options).unwrap();
            assert!(report
                .satellites
                .values()
                .flat_map(|timeline| &timeline.untested)
                .all(|span| !matches!(
                    span.reason,
                    UntestedReason::FitFailed
                        | UntestedReason::GapTooLong
                        | UntestedReason::TooFewSamples
                )));
            rows.push(json!({
                "model": model,
                "policy": policy,
                "report": satellite_event_report_json(&report),
            }));
        }
    }
    json!(rows)
}

fn cartesian_json(state: &CartesianState) -> Value {
    json!({
        "epoch": b(state.epoch_tdb_seconds),
        "r": v3(state.position_array()),
        "v": v3(state.velocity_array()),
    })
}

fn orbit_fit_section(fixtures: &Path) -> Value {
    let product = Sp3::parse(&std::fs::read(fixtures.join("trimmed.sp3")).unwrap()).unwrap();
    let satellite = GnssSatelliteId::from_str("G08").unwrap();
    let mut rows = Vec::new();
    for (model, force_model) in oriented_models() {
        for (policy, mode) in modes() {
            let mut options = OrbitFitOptions::default();
            options.force_model = force_model;
            options.propagation_context = built_in(mode);
            let fit =
                fit_sp3_precise_orbit_with_validity(&product, satellite, &options, mode).unwrap();
            let solution = &fit.value.fits[&satellite];
            rows.push(json!({
                "model": model,
                "policy": policy,
                "degraded": fit.degraded.is_some(),
                "state": cartesian_json(&solution.initial_state),
                "fit_rms_3d_m": b(solution.fit_rms_3d_m),
                "iterations": solution.iterations,
            }));
        }
    }
    json!(rows)
}

fn parameter_fit_section(fixtures: &Path) -> Value {
    let product = Sp3::parse(
        &std::fs::read(fixtures.join("sp3/IGS0OPSFIN_20261200945_02H30M_15M_ORB.SP3")).unwrap(),
    )
    .unwrap();
    let satellite = GnssSatelliteId::from_str("G01").unwrap();
    let mut rows = Vec::new();
    for (model, force_model) in oriented_models() {
        for (policy, mode) in modes() {
            let mut options = OrbitParameterFitOptions::default();
            options.force_model = force_model;
            options.propagation_context = built_in(mode);
            let fit = fit_sp3_ecef_orbit_parameters_with_validity(
                &product,
                satellite,
                &TdbEarthOrientationProvider::new().with_validity(mode),
                None,
                &options,
                mode,
            )
            .unwrap();
            rows.push(json!({
                "model": model,
                "policy": policy,
                "degraded": fit.degraded.is_some(),
                "state": cartesian_json(&fit.value.initial_state),
                "seed_rms_3d_m": b(fit.value.seed_rms_3d_m),
                "rms_3d_m": b(fit.value.residual_stats.rms_3d_m),
                "condition_number": b(fit.value.condition_number),
                "iterations": fit.value.iterations,
            }));
        }
    }
    json!(rows)
}

/// The Earth force models keep their own gravitational parameter, so the
/// references of a request that also gives one are those without it.
fn propagation_section() -> Value {
    let initial = CartesianState::new(646_315_800.0, [7000.0, 100.0, 200.0], [0.1, 7.4, 1.0]);
    let models = [
        ("earth_phase_a", ForceModelKind::earth_phase_a(None)),
        (
            "earth_phase_b",
            ForceModelKind::earth_phase_b(4, 4, None).unwrap(),
        ),
    ];
    let rows: Vec<Value> = models
        .into_iter()
        .map(|(model, force_model)| {
            let mut propagator = StatePropagator::new(
                initial.epoch_tdb_seconds,
                initial.position_array(),
                initial.velocity_array(),
                force_model,
                IntegratorKind::Rk4,
            );
            propagator.options.initial_step = 60.0;
            let states = propagator
                .ephemeris_with_context(
                    &[initial.epoch_tdb_seconds + 3600.0],
                    &built_in(ValidityMode::Strict),
                )
                .unwrap();
            json!({ "model": model, "state": cartesian_json(&states[0]) })
        })
        .collect();
    json!({ "initial": cartesian_json(&initial), "models": rows })
}

pub fn section(fixtures: &Path) -> Value {
    json!({
        "conversions": conversions_section(),
        "anomalies": anomalies_section(),
        "initial_orbits": iod_section(),
        "lambert": lambert_section(),
        "tle_fit": tle_fit_section(),
        "atmosphere": atmosphere_section(),
        "propagation": propagation_section(),
        "gap_fits": gap_fit_section(fixtures),
        "orbit_fits": orbit_fit_section(fixtures),
        "parameter_fits": parameter_fit_section(fixtures),
    })
}
