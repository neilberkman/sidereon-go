//! Engine results for DGNSS position solves by pseudorange code and robust
//! loss, for single-point and FDE solves of the same observations by
//! pseudorange code with the ionosphere and troposphere corrections on, and for
//! a broadcast solve of the first ESBC observation epoch by pseudorange code.

use serde_json::{json, Value};
use sidereon_core::dgnss::{solve_position, CodeObservation};
use sidereon_core::ephemeris::{BroadcastEphemeris, Sp3};
use sidereon_core::positioning::{
    solve_broadcast, solve_with_policy, spp_inputs_from_rinex_obs, Corrections,
    KlobucharCoeffs, Observation, PseudorangeCode, QzssClock, ReceiverSolution,
    RobustConfig, SolveInputs, SolvePolicy, SurfaceMet, TroposphereModel,
};
use sidereon_core::rinex::observations::RinexObs;
use sidereon_core::quality::{fde_spp, FdeSppOptions};
use sidereon_core::GnssSatelliteId;
use std::str::FromStr;

const SATELLITES: [&str; 8] = ["G08", "G10", "G16", "G18", "G20", "G21", "G26", "G27"];
const BASE_BITS: [u64; 8] = [
    0x4176b8c6fd82e861, 0x4175aa4fa1a0c21f, 0x417387abd6052c3b, 0x4174c288f3bd1166,
    0x417443947bd00bd6, 0x4173d8405cd09f84, 0x417425d51967e798, 0x41745a4b78a81707,
];
/// Rover pseudoranges are the base pseudoranges plus these offsets, in metres.
pub const ROVER_OFFSETS_M: [f64; 8] = [3.5, -2.25, 1.0, 4.75, -1.5, 0.5, 2.0, -3.0];
pub const BASE_POSITION_M: [f64; 3] = [4484137.56180868, 550578.016017378, 4487569.615357698];
pub const KLOBUCHAR_ALPHA: [f64; 4] = [1.1176e-08, 7.4506e-09, -5.9605e-08, -5.9605e-08];
pub const KLOBUCHAR_BETA: [f64; 4] = [90112.0, 0.0, -196608.0, -65536.0];

fn b(value: f64) -> String {
    format!("{:016x}", value.to_bits())
}

/// Solve inputs over `observations`. With `atmosphere`, the ionosphere and
/// troposphere corrections are on with the Klobuchar coefficients above and a
/// non-standard surface meteorology; without it they are off. The ionosphere-free
/// combination has no ionosphere delay left, so that correction stays off.
fn inputs(
    observations: &[CodeObservation],
    atmosphere: bool,
    robust: Option<RobustConfig>,
    code: PseudorangeCode,
) -> SolveInputs {
    let mut inputs = SolveInputs::default();
    inputs.observations = observations
        .iter()
        .map(|o| Observation { satellite_id: GnssSatelliteId::from_str(&o.satellite_id).unwrap(), pseudorange_m: o.pseudorange_m })
        .collect();
    inputs.t_rx_j2000_s = 646_272_000.0;
    inputs.t_rx_second_of_day_s = 43_200.0;
    inputs.day_of_year = 176.5;
    inputs.initial_guess = [4.5e6, 0.5e6, 4.5e6, 0.0];
    inputs.corrections = Corrections { ionosphere: atmosphere && code != PseudorangeCode::IonosphereFree, troposphere: atmosphere };
    if atmosphere {
        inputs.troposphere_model = TroposphereModel::Rtklib;
        inputs.klobuchar = KlobucharCoeffs { alpha: KLOBUCHAR_ALPHA, beta: KLOBUCHAR_BETA };
        inputs.met = SurfaceMet { pressure_hpa: 950.0, temperature_k: 280.0, relative_humidity: 0.3 };
    }
    inputs.robust = robust;
    inputs.pseudorange_code = code;
    inputs
}

fn solution_json(name: &str, solution: &ReceiverSolution) -> Value {
    let p = solution.position;
    json!({
        "name": name,
        "position": ([p.x_m, p.y_m, p.z_m]).map(b),
        "clock": b(solution.rx_clock_s),
        "residuals": solution.residuals_m.iter().map(|r| b(*r)).collect::<Vec<_>>(),
    })
}

fn code_name(code: PseudorangeCode) -> &'static str {
    match code {
        PseudorangeCode::SingleFrequency => "single_frequency",
        PseudorangeCode::IonosphereFree => "ionosphere_free",
    }
}

pub fn section() -> Value {
    let sp3 = Sp3::parse(include_bytes!("../../../testdata/trimmed.sp3")).unwrap();
    let base: Vec<CodeObservation> = SATELLITES
        .iter()
        .zip(BASE_BITS)
        .map(|(s, bits)| CodeObservation { satellite_id: s.to_string(), pseudorange_m: f64::from_bits(bits) })
        .collect();
    let rover: Vec<CodeObservation> = base
        .iter()
        .zip(ROVER_OFFSETS_M)
        .map(|(o, d)| CodeObservation { satellite_id: o.satellite_id.clone(), pseudorange_m: o.pseudorange_m + d })
        .collect();
    let mut robust = RobustConfig::default();
    robust.huber_k = 1.0;
    robust.scale_floor_m = 2.0;
    robust.max_outer = 50;
    robust.outer_tol_m = 1e-3;
    let single = PseudorangeCode::SingleFrequency;
    let free = PseudorangeCode::IonosphereFree;

    // The DGNSS driver replaces the atmospheric corrections of its inputs, so
    // each case is solved with and without them and must agree bit for bit.
    let mut cases = Vec::new();
    for (name, robust, code) in [
        ("single_frequency", None, single),
        ("single_frequency_robust", Some(robust), single),
        ("ionosphere_free", None, free),
    ] {
        let solve = |atmosphere| {
            solve_position(&sp3, BASE_POSITION_M, &base, &rover, inputs(&rover, atmosphere, robust, code), true).unwrap()
        };
        let solution = solve(true);
        let plain = solve(false);
        assert_eq!(format!("{solution:?}"), format!("{plain:?}"), "{name}: atmospheric inputs changed the DGNSS solve");
        let mut value = solution_json(name, &solution.solution);
        value["baseline_vector"] = json!(solution.baseline_vector_m.map(b));
        value["baseline"] = json!(b(solution.baseline_m));
        cases.push(value);
    }

    let mut spp = Vec::new();
    let mut fde = Vec::new();
    for code in [single, free] {
        let solve_inputs = inputs(&rover, true, None, code);
        let solution = solve_with_policy(&sp3, &solve_inputs, true, SolvePolicy::default()).unwrap();
        spp.push(solution_json(code_name(code), &solution));
        let result = fde_spp(&sp3, &solve_inputs, true, &FdeSppOptions::default()).unwrap();
        let mut value = solution_json(code_name(code), &result.solution);
        value["excluded"] = json!(result.excluded);
        fde.push(value);
    }

    // The first ESBC epoch as RINEX assembly with its defaults gives it, solved
    // with the fields the legacy broadcast entry point passes: no augmentation
    // grid or GLONASS channels, the BeiDou and Galileo sets of the file, the GPS
    // QZSS clock and the RTKLIB troposphere.
    let nav = crate::rtklib_selection(BroadcastEphemeris::from_nav(include_str!("../../../testdata/nav/ESBC00DNK_R_20201770000_01D_MN.rnx")).unwrap());
    let obs = RinexObs::parse(include_str!("../../../testdata/obs/ESBC00DNK_R_20201770000_01D_30S_MO_trim.rnx")).unwrap();
    let assembled = spp_inputs_from_rinex_obs(&obs, &nav, &crate::rtklib_options(&obs)).unwrap();
    let mut broadcast = Vec::new();
    for code in [single, free] {
        let mut solve_inputs = assembled[0].inputs.clone();
        solve_inputs.beidou_klobuchar = None;
        solve_inputs.galileo_nequick = None;
        solve_inputs.corrections.ionosphere = code != PseudorangeCode::IonosphereFree;
        solve_inputs.sbas_iono = None;
        solve_inputs.glonass_channels.clear();
        solve_inputs.qzss_clock = QzssClock::Gps;
        solve_inputs.troposphere_model = TroposphereModel::Rtklib;
        solve_inputs.robust = None;
        solve_inputs.pseudorange_code = code;
        let solution = solve_broadcast(&nav, &solve_inputs, false).unwrap();
        broadcast.push(solution_json(code_name(code), &solution));
    }

    json!({
        "satellites": SATELLITES,
        "base_bits": BASE_BITS.map(|v| format!("{v:016x}")),
        "rover_offsets": ROVER_OFFSETS_M.map(b),
        "base_position": BASE_POSITION_M.map(b),
        "klobuchar_alpha": KLOBUCHAR_ALPHA.map(b),
        "klobuchar_beta": KLOBUCHAR_BETA.map(b),
        "cases": cases,
        "spp": spp,
        "fde": fde,
        "broadcast": broadcast,
    })
}
