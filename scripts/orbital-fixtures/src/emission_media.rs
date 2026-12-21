//! Engine results for emission-time media batches that apply IONEX with and
//! without a slant policy.

use serde_json::{json, Value};
use sidereon_core::atmosphere::ionosphere::{
    Ionex, IonexCoveragePolicy, IonexMappingPolicy, IonexMissingNodePolicy, IonexSlantPolicy,
};
use sidereon_core::atmosphere::troposphere::{MappingModel, Met};
use sidereon_core::ephemeris::Sp3;
use sidereon_core::observables::{
    emission_media_batch_at_j2000_s, EmissionMediaBatchOptions, ObservableIonosphereCorrection,
    ObservableMediaOptions, ObservableTroposphereCorrection,
};
use sidereon_core::GnssSatelliteId;
use std::str::FromStr;

pub const SATELLITES: [&str; 3] = ["G08", "G10", "G16"];
pub const EPOCHS_J2000_S: [f64; 3] = [646_271_930.0, 646_271_929.5, 646_271_931.25];
pub const RECEIVER_ECEF_M: [f64; 3] = [4484137.56180868, 550578.016017378, 4487569.615357698];

fn b(value: f64) -> String {
    format!("{:016x}", value.to_bits())
}

fn opt(value: Option<f64>) -> Value {
    value.map_or(Value::Null, |v| json!(b(v)))
}

pub fn section() -> Value {
    let sp3 = Sp3::parse(include_bytes!("../../../testdata/trimmed.sp3")).unwrap();
    let ionex = Ionex::parse(include_bytes!("../../../testdata/ionex/synthetic_2map_7x7.20i")).unwrap();
    let satellites: Vec<GnssSatelliteId> = SATELLITES.iter().map(|s| GnssSatelliteId::from_str(s).unwrap()).collect();
    let policy = IonexSlantPolicy::default()
        .with_coverage(IonexCoveragePolicy::Hold)
        .with_missing_nodes(IonexMissingNodePolicy::Renormalize)
        .with_mapping(IonexMappingPolicy::SingleLayer);
    let mut cases = Vec::new();
    for (name, ionosphere) in [
        ("ionex_strict", ObservableIonosphereCorrection::Ionex(&ionex)),
        ("ionex_hold_renormalize_single_layer", ObservableIonosphereCorrection::IonexWithPolicy(&ionex, policy)),
    ] {
        let mut media = ObservableMediaOptions::default();
        media.troposphere = Some(ObservableTroposphereCorrection {
            met: Met { pressure_hpa: 990.0, temperature_k: 290.0, relative_humidity: 0.4 },
            mapping: MappingModel::Niell,
        });
        media.ionosphere = Some(ionosphere);
        let mut options = EmissionMediaBatchOptions::default();
        options.carrier_hz = 1_227_600_000.0;
        options.media = media;
        options.min_elevation_rad = Some(0.05);
        let batch = emission_media_batch_at_j2000_s(&sp3, &satellites, &EPOCHS_J2000_S, RECEIVER_ECEF_M, options).unwrap();
        let rows: Vec<Value> = (0..satellites.len())
            .map(|i| json!({
                "position": batch.positions_ecef_m[i].map(|p| p.map(b)),
                "clock": opt(batch.clocks_s[i]),
                "ionosphere": opt(batch.ionosphere_slant_delays_m[i]),
                "troposphere": opt(batch.troposphere_delays_m[i]),
                "status": format!("{:?}", batch.statuses[i]),
                "error": batch.element_errors[i].as_ref().map(|e| format!("{e:?}")),
            }))
            .collect();
        cases.push(json!({"name": name, "rows": rows}));
    }
    json!({
        "satellites": SATELLITES,
        "epochs": EPOCHS_J2000_S.map(b),
        "receiver": RECEIVER_ECEF_M.map(b),
        "cases": cases,
    })
}
