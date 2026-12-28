//! Engine bit-exact references for the exact and the fast NeQuick-G arithmetic
//! of the direct calls and of every kind of solve that takes the choice.

use serde_json::{json, Map, Value};
use sidereon_core::astro::math::least_squares::TrustRegionSubproblem;
use sidereon_core::astro::time::ExactEpoch;
use sidereon_core::atmosphere::{
    nequick_g_delay_m, nequick_g_delay_m_with_arithmetic, nequick_g_stec_tecu,
    nequick_g_stec_tecu_with_arithmetic, GalileoNequickCoeffs, NequickGArithmetic, NequickGRayEval,
};
use sidereon_core::ephemeris::{BroadcastEphemeris, Sp3};
use sidereon_core::observables::ObservableEphemerisSource;
use sidereon_core::positioning::{
    solve_spp_batch_parallel, solve_spp_batch_serial, solve_spp_from_rinex_obs, solve_static,
    solve_with_doppler_velocity_with_options, solve_with_exact_epoch_and_policy,
    solve_with_placement_pseudoranges, solve_with_policy, spp_inputs_from_rinex_obs,
    DopplerVelocityOptions, EphemerisSource, ExactSolveInputs, GalileoIonosphereModel,
    NequickGArithmeticSource, ReceiverSolution, RobustConfig, SolveInputs,
    SolvePolicy, SppPlacementOptions, StaticEpoch, StaticSolveOptions,
};
use sidereon_core::quality::{fde_spp, spp_robust_fde_driver, FdeSppOptions};
use sidereon_core::rinex::observations::RinexObs;
use sidereon_core::GnssSystem;
use std::collections::BTreeMap;
use std::path::Path;

use crate::request_options::sol_json;

// The two arithmetics differ by about 1e-12 m, which the metre-sized terms of a
// solve mostly round away. With these coefficients they do not.
const BROADCAST_AI0: f64 = 62.875092;
const SP3_AI0: f64 = 60.031251;
const NAV_AI0: &str = "2.0002e+01";
/// The start of the static solves. From the start of the epoch both arithmetics
/// give the same position.
const STATIC_START_M: [f64; 3] = [100.0, 0.0, 0.0];

fn b(value: f64) -> String {
    format!("{:016x}", value.to_bits())
}

/// The result with each arithmetic. They differ, and `default` is the exact one.
fn both(name: &str, default: Value, run: impl Fn(NequickGArithmetic) -> Value) -> Value {
    let exact = run(NequickGArithmetic::Exact);
    let fast = run(NequickGArithmetic::Fast);
    assert_eq!(default, exact, "{name}");
    assert_ne!(exact, fast, "{name}");
    json!({ "exact": exact, "fast": fast })
}

fn direct() -> Value {
    let coefficients = GalileoNequickCoeffs { ai0: 80.0, ai1: 0.1, ai2: 0.05 };
    let ray = NequickGRayEval {
        month: 6,
        utc_hours: 12.5,
        station_lon_deg: 9.0,
        station_lat_deg: 45.0,
        station_height_m: 100.0,
        satellite_lon_deg: 40.0,
        satellite_lat_deg: 20.0,
        satellite_height_m: 2.3222e7,
    };
    let frequency_hz = 1_575_420_000.0;
    json!({
        "stec_tecu": both(
            "slant TEC",
            json!(b(nequick_g_stec_tecu(&coefficients, &ray).unwrap())),
            |a| json!(b(nequick_g_stec_tecu_with_arithmetic(&coefficients, &ray, a).unwrap())),
        ),
        "delay_m": both(
            "delay",
            json!(b(nequick_g_delay_m(&coefficients, &ray, frequency_hz).unwrap())),
            |a| {
                let delay = nequick_g_delay_m_with_arithmetic(&coefficients, &ray, frequency_hz, a);
                json!(b(delay.unwrap()))
            },
        ),
    })
}

/// Six GPS and two Galileo satellites of the first assembled epoch, with `ai0`.
fn epoch(nav: &BroadcastEphemeris, obs: &RinexObs, ai0: f64) -> SolveInputs {
    let options = crate::rtklib_options(obs)
        .with_galileo_ionosphere(GalileoIonosphereModel::NequickG);
    let mut inputs = spp_inputs_from_rinex_obs(obs, nav, &options).unwrap()[0].inputs.clone();
    inputs.galileo_nequick.as_mut().unwrap().ai0 = ai0;
    let mut kept = [(GnssSystem::Gps, 6), (GnssSystem::Galileo, 2)];
    inputs.observations.retain(|observation| {
        kept.iter_mut().any(|(system, count)| {
            let keep = observation.satellite_id.system == *system && *count > 0;
            *count -= i32::from(keep);
            keep
        })
    });
    assert_eq!(inputs.observations.len(), 8);
    inputs
}

fn batch_json(rows: Vec<Result<ReceiverSolution, impl std::fmt::Debug>>) -> Value {
    let [row] = <[_; 1]>::try_from(rows).unwrap();
    sol_json(&row.unwrap())
}

/// Every solve with inputs of one epoch, for one source.
fn solves<S>(source: &S, inputs: &SolveInputs) -> Value
where
    S: EphemerisSource + ObservableEphemerisSource + Sync,
{
    let run = |name: &str, arithmetic: Option<NequickGArithmetic>| -> Value {
        match arithmetic {
            None => one(name, source, inputs),
            Some(a) => one(name, &NequickGArithmeticSource::new(source, a), inputs),
        }
    };
    let mut out = Map::new();
    for name in [
        "spp", "exact_epoch", "placement", "batch_serial", "batch_parallel", "doppler", "fde",
        "robust_fde", "static",
    ] {
        out.insert(name.into(), both(name, run(name, None), |a| run(name, Some(a))));
    }
    Value::Object(out)
}

fn one<S>(name: &str, source: &S, inputs: &SolveInputs) -> Value
where
    S: EphemerisSource + ObservableEphemerisSource + Sync,
{
    let policy = SolvePolicy::default();
    let fde = FdeSppOptions::default();
    let rows = std::slice::from_ref(inputs);
    match name {
        "spp" => sol_json(&solve_with_policy(source, inputs, false, policy).unwrap()),
        "exact_epoch" => {
            let receive_epoch = ExactEpoch::from_j2000_seconds(inputs.t_rx_j2000_s).unwrap();
            let exact = ExactSolveInputs { inputs: inputs.clone(), receive_epoch };
            sol_json(&solve_with_exact_epoch_and_policy(source, &exact, false, policy).unwrap())
        }
        "placement" => {
            let placed: BTreeMap<_, _> = inputs
                .observations
                .iter()
                .map(|row| (row.satellite_id, row.pseudorange_m))
                .collect();
            let options = SppPlacementOptions::new(&placed);
            sol_json(&solve_with_placement_pseudoranges(source, inputs, options, false).unwrap())
        }
        "batch_serial" => batch_json(solve_spp_batch_serial(source, rows, false, policy)),
        "batch_parallel" => batch_json(solve_spp_batch_parallel(source, rows, false, policy)),
        "doppler" => {
            let options = DopplerVelocityOptions::default();
            let solution =
                solve_with_doppler_velocity_with_options(source, inputs, &[], false, options);
            sol_json(&solution.unwrap().receiver)
        }
        "fde" => sol_json(&fde_spp(source, inputs, false, &fde).unwrap().solution),
        "robust_fde" => {
            let robust = RobustConfig::default();
            let result = spp_robust_fde_driver(source, inputs, false, robust, &fde);
            sol_json(&result.unwrap().solution)
        }
        "static" => {
            let epochs = [StaticEpoch::from_solve_inputs(inputs.clone())];
            let options = StaticSolveOptions::default()
                .with_initial_position_m(STATIC_START_M)
                .with_troposphere_model(inputs.troposphere_model)
                .with_subproblem(TrustRegionSubproblem::SciPy);
            let solution = solve_static(source, &epochs, options).unwrap();
            let p = solution.position;
            json!([b(p.x_m), b(p.y_m), b(p.z_m)])
        }
        _ => unreachable!("{name}"),
    }
}

/// The solve of a RINEX file, whose engine choice is a model of the options.
fn rinex(nav_text: &str, obs: &RinexObs) -> Value {
    assert_eq!(nav_text.matches("2.8250e+01").count(), 1);
    let nav = crate::rtklib_selection(BroadcastEphemeris::from_nav(&nav_text.replace("2.8250e+01", NAV_AI0)).unwrap());
    let solve = |model| {
        let options = crate::rtklib_options(obs).with_galileo_ionosphere(model);
        let epochs =
            solve_spp_from_rinex_obs(&nav, obs, &options, false, SolvePolicy::default()).unwrap();
        epochs.iter().map(|epoch| sol_json(epoch.solution.as_ref().unwrap())).collect::<Value>()
    };
    json!({
        "nav_ai0": NAV_AI0,
        "nequick": both("RINEX", solve(GalileoIonosphereModel::NequickG), |a| match a {
            NequickGArithmetic::Fast => solve(GalileoIonosphereModel::NequickGFast),
            _ => solve(GalileoIonosphereModel::NequickG),
        }),
        "klobuchar": solve(GalileoIonosphereModel::GpsKlobuchar),
    })
}

pub fn section(root: &Path) -> Value {
    let read = |path: &str| std::fs::read_to_string(root.join(path)).unwrap();
    let nav_text = read("nav/ESBC00DNK_R_20201770000_01D_MN.rnx");
    let nav = crate::rtklib_selection(BroadcastEphemeris::from_nav(&nav_text).unwrap());
    let obs = RinexObs::parse(&read("obs/ESBC00DNK_R_20201770000_01D_30S_MO_trim.rnx")).unwrap();
    let sp3 =
        Sp3::parse(read("rtk/GBM0MGXRAP_20201770000_01D_05M_ORB_120epoch.sp3").as_bytes()).unwrap();
    json!({
        "direct": direct(),
        "broadcast": {
            "ai0": b(BROADCAST_AI0),
            "solves": solves(&nav, &epoch(&nav, &obs, BROADCAST_AI0)),
        },
        "sp3": {
            "ai0": b(SP3_AI0),
            "solves": solves(&sp3, &epoch(&nav, &obs, SP3_AI0)),
        },
        "rinex": rinex(&nav_text, &obs),
    })
}
