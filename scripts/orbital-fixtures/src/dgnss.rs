//! Engine results for DGNSS position solves whose inputs carry Klobuchar
//! coefficients, surface meteorology, and a robust loss.

use serde_json::{json, Value};
use sidereon_core::dgnss::{solve_position, CodeObservation};
use sidereon_core::ephemeris::Sp3;
use sidereon_core::positioning::{
    Corrections, KlobucharCoeffs, Observation, RobustConfig, SolveInputs, SurfaceMet,
};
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

fn inputs(rover: &[CodeObservation], robust: Option<RobustConfig>) -> SolveInputs {
    let mut inputs = SolveInputs::default();
    inputs.observations = rover
        .iter()
        .map(|o| Observation { satellite_id: GnssSatelliteId::from_str(&o.satellite_id).unwrap(), pseudorange_m: o.pseudorange_m })
        .collect();
    inputs.t_rx_j2000_s = 646_272_000.0;
    inputs.t_rx_second_of_day_s = 43_200.0;
    inputs.day_of_year = 176.5;
    inputs.initial_guess = [4.5e6, 0.5e6, 4.5e6, 0.0];
    inputs.corrections = Corrections { ionosphere: true, troposphere: true };
    inputs.klobuchar = KlobucharCoeffs { alpha: KLOBUCHAR_ALPHA, beta: KLOBUCHAR_BETA };
    inputs.met = SurfaceMet { pressure_hpa: 950.0, temperature_k: 280.0, relative_humidity: 0.3 };
    inputs.robust = robust;
    inputs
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
    let mut cases = Vec::new();
    for (name, robust) in [("klobuchar_met", None), ("klobuchar_met_robust", Some(robust))] {
        let solution = solve_position(&sp3, BASE_POSITION_M, &base, &rover, inputs(&rover, robust), true).unwrap();
        let p = solution.solution.position;
        cases.push(json!({
            "name": name,
            "position": ([p.x_m, p.y_m, p.z_m]).map(b),
            "clock": b(solution.solution.rx_clock_s),
            "residuals": solution.solution.residuals_m.iter().map(|r| b(*r)).collect::<Vec<_>>(),
            "baseline_vector": solution.baseline_vector_m.map(b),
            "baseline": b(solution.baseline_m),
        }));
    }
    json!({
        "satellites": SATELLITES,
        "base_bits": BASE_BITS.map(|v| format!("{v:016x}")),
        "rover_offsets": ROVER_OFFSETS_M.map(b),
        "base_position": BASE_POSITION_M.map(b),
        "klobuchar_alpha": KLOBUCHAR_ALPHA.map(b),
        "klobuchar_beta": KLOBUCHAR_BETA.map(b),
        "cases": cases,
    })
}
