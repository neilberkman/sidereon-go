//! Engine results for RINEX 4 BeiDou CNAV-1/2/3 and NavIC L1 records, their
//! group delays, broadcast-store selection, and positioning with modern codes.

use serde_json::{json, Value};
use sidereon_core::ephemeris::{BroadcastEphemeris as BroadcastStore, SatelliteState};
use sidereon_core::positioning::{solve_broadcast, Corrections, Observation, SolveInputs};
use sidereon_core::rinex::nav::{
    encode_nav_file, parse_nav_file, BeidouSppSignal, ModernBroadcastRecord, ModernNavMessage,
    ModernNavParameters, NavEntry, NavFile, NavHeader, NavMessagePreference, NavVersion,
};
use sidereon_core::GnssSatelliteId;
use std::path::Path;
use std::str::FromStr;

/// GPST J2000 seconds of 2026-01-04T00:00:00.
pub const STATION_T_RX_J2000_S: f64 = 820_756_800.0;

const SIGNALS: [(&str, BeidouSppSignal); 9] = [
    ("B1I", BeidouSppSignal::B1i),
    ("B2I", BeidouSppSignal::B2i),
    ("B3I", BeidouSppSignal::B3i),
    ("B1C", BeidouSppSignal::B1c),
    ("B1C_DATA", BeidouSppSignal::B1cData),
    ("B1C_PILOT", BeidouSppSignal::B1cPilot),
    ("B2A_DATA", BeidouSppSignal::B2aData),
    ("B2A_PILOT", BeidouSppSignal::B2aPilot),
    ("B2B_I", BeidouSppSignal::B2bI),
];

fn b(value: f64) -> String {
    format!("{:016x}", value.to_bits())
}

fn opt(value: Option<f64>) -> Value {
    value.map_or(Value::Null, |v| json!(b(v)))
}

fn result(value: sidereon_core::Result<f64>) -> Value {
    match value {
        Ok(v) => json!({"ok": b(v)}),
        Err(e) => json!({"err": format!("{e:?}")}),
    }
}

fn message_code(message: ModernNavMessage) -> u32 {
    match message {
        ModernNavMessage::BeidouCnav1 => 0,
        ModernNavMessage::BeidouCnav2 => 1,
        ModernNavMessage::BeidouCnav3 => 2,
        _ => 3,
    }
}

fn satellite_state(state: &SatelliteState) -> Value {
    let o = &state.orbit;
    let c = &state.clock;
    json!({
        "orbit": ([o.a, o.n0, o.n, o.tk, o.mk, o.eccentric_anomaly, o.sin_e, o.cos_e, o.nu, o.phi, o.s2, o.c2, o.du, o.dr, o.di, o.u, o.r, o.i, o.xp, o.yp, o.omega_k, o.x_m, o.y_m, o.z_m]).map(b),
        "kepler_iterations": o.kepler_iterations,
        "clock": ([c.dt_clock_poly_s, c.dt_rel_s, c.tgd_s, c.dt_clock_total_s]).map(b),
    })
}

fn record(r: &ModernBroadcastRecord) -> Value {
    let e = &r.elements;
    let parameters = match r.parameters {
        ModernNavParameters::Beidou(f) => json!({
            "kind": 0,
            "satellite_type": f.satellite_type.map(|t| t as u8),
            "top_sow": opt(f.top_sow),
            "sisai": f.sisai,
            "sismai": f.sismai,
            "integrity": f.integrity,
            "isc_b1cd_s": opt(f.isc_b1cd_s), "isc_b2ad_s": opt(f.isc_b2ad_s),
            "tgd_b1cp_s": opt(f.tgd_b1cp_s), "tgd_b2ap_s": opt(f.tgd_b2ap_s), "tgd_b2bi_s": opt(f.tgd_b2bi_s),
            "iode": f.iode, "iodc": f.iodc,
        }),
        ModernNavParameters::Navic(f) => json!({
            "kind": 1,
            "iodec": f.iodec, "urai": f.urai, "rsf": f.rsf,
            "tgd_l1p_l5_s": opt(f.tgd_l1p_l5_s), "tgd_s_l5_s": opt(f.tgd_s_l5_s),
            "isc_s_l1p_s": opt(f.isc_s_l1p_s), "isc_l1d_l1p_s": opt(f.isc_l1d_l1p_s),
            "isc_l1p_s_s": opt(f.isc_l1p_s_s), "isc_l1d_s_s": opt(f.isc_l1d_s_s),
        }),
        _ => json!({"kind": -1}),
    };
    let is_beidou = matches!(r.parameters, ModernNavParameters::Beidou(_));
    let delays: Vec<Value> = if is_beidou {
        SIGNALS.iter().map(|(name, s)| json!({"signal": name, "delay": result(r.beidou_code_delay_s(*s))})).collect()
    } else {
        Vec::new()
    };
    let evaluations: Vec<Value> = [(-600.0, -600.0), (0.0, 0.0), (600.0, 450.25)]
        .iter()
        .map(|&(toe, toc)| match r.evaluate(toe, toc) {
            Ok((state, velocity)) => json!({"toe_offset": b(toe), "toc_offset": b(toc), "state": satellite_state(&state), "velocity": velocity.map(b)}),
            Err(err) => json!({"toe_offset": b(toe), "toc_offset": b(toc), "err": format!("{err:?}")}),
        })
        .collect();
    json!({
        "satellite": r.satellite_id.to_string(),
        "message": message_code(r.message),
        "clock_epoch": ([r.clock_epoch.year as f64, r.clock_epoch.month as f64, r.clock_epoch.day as f64, r.clock_epoch.hour as f64, r.clock_epoch.minute as f64, r.clock_epoch.second]).map(b),
        "toc": {"system": format!("{:?}", r.toc.system), "week": r.toc.week, "tow": b(r.toc.tow_s)},
        "toe": {"system": format!("{:?}", r.toe.system), "week": r.toe.week, "tow": b(r.toe.tow_s)},
        "elements": ([e.sqrt_a, e.e, e.m0, e.delta_n, e.omega0, e.i0, e.omega, e.omega_dot, e.idot, e.cuc, e.cus, e.crc, e.crs, e.cic, e.cis, e.toe_sow]).map(b),
        "clock": ([r.clock.af0, r.clock.af1, r.clock.af2, r.clock.toc_sow]).map(b),
        "adot_m_s": opt(r.adot_m_s),
        "delta_n_dot_rad_s2": opt(r.delta_n_dot_rad_s2),
        "health": r.health,
        "stated_transmission_time_sow": opt(r.stated_transmission_time_sow),
        "parameters": parameters,
        "issue": r.issue(),
        "validity_limit_s": opt(r.validity_limit_s()),
        "is_usable": r.is_usable(),
        "delta_a_m": opt(r.delta_a_m()),
        "transmission_time_sow": opt(r.transmission_time_sow()),
        "beidou_delays": delays,
        "beidou_if_b1cp_b2ap": if is_beidou { result(r.beidou_ionosphere_free_delay_s(BeidouSppSignal::B1cPilot, BeidouSppSignal::B2aPilot)) } else { Value::Null },
        "beidou_if_b1i_b3i": if is_beidou { result(r.beidou_ionosphere_free_delay_s(BeidouSppSignal::B1i, BeidouSppSignal::B3i)) } else { Value::Null },
        "navic_l1_pilot": if is_beidou { Value::Null } else { result(r.navic_l1_code_delay_s(false)) },
        "navic_l1_data": if is_beidou { Value::Null } else { result(r.navic_l1_code_delay_s(true)) },
        "navic_l5": if is_beidou { Value::Null } else { result(r.navic_l5_code_delay_s()) },
        "evaluations": evaluations,
        "rinex": r.to_rinex().unwrap(),
    })
}

fn file_section(text: &str) -> Value {
    let nav = parse_nav_file(text).unwrap();
    let records: Vec<ModernBroadcastRecord> = nav.modern_ephemerides().map(Result::unwrap).collect();
    let mut entries = Vec::new();
    for r in &records {
        entries.push(NavEntry::from_modern_ephemeris(r).unwrap());
    }
    let mut out = NavFile::new(NavHeader::new(NavVersion::new(4, 2)));
    out.entries = entries;
    json!({
        "records": records.iter().map(record).collect::<Vec<_>>(),
        "first_frame_record": record(&ModernBroadcastRecord::from_rinex(&records[0].to_rinex().unwrap()).unwrap()),
        "encoded": encode_nav_file(&out).unwrap(),
    })
}

fn store_section(text: &str) -> Value {
    let sat = |s: &str| GnssSatelliteId::from_str(s).unwrap();
    let mut selections = Vec::new();
    for preference in [NavMessagePreference::PreferLegacy, NavMessagePreference::PreferModern] {
        for (name, first) in [("B1I", BeidouSppSignal::B1i), ("B1C_PILOT", BeidouSppSignal::B1cPilot), ("B2A_DATA", BeidouSppSignal::B2aData), ("B2B_I", BeidouSppSignal::B2bI)] {
            let mut store = BroadcastStore::from_nav(text).unwrap();
            store.set_message_preference(preference);
            let set = store.set_beidou_spp_signals(first, BeidouSppSignal::B3i);
            for satellite in ["C19", "C38", "C59"] {
                let selected = set
                    .as_ref()
                    .ok()
                    .and_then(|_| store.select_modern_record_at(sat(satellite), STATION_T_RX_J2000_S + 1800.0));
                selections.push(json!({
                    "preference": matches!(preference, NavMessagePreference::PreferModern),
                    "first": name,
                    "set_ok": set.is_ok(),
                    "satellite": satellite,
                    "selected": selected.map(|r| json!({"message": message_code(r.message), "toe": b(r.toe.tow_s)})),
                }));
            }
        }
    }
    let store = BroadcastStore::from_nav(text).unwrap();
    let by_issue: Vec<Value> = store
        .modern_records()
        .iter()
        .filter_map(|r| r.issue().map(|issue| (r, issue)))
        .map(|(r, issue)| {
            let found = store.select_modern_by_issue_at(r.satellite_id, r.message, issue, STATION_T_RX_J2000_S + 1800.0);
            json!({"satellite": r.satellite_id.to_string(), "message": message_code(r.message), "issue": issue, "found_toe": found.map(|f| b(f.toe.tow_s))})
        })
        .collect();
    json!({
        "modern_count": store.modern_records().len(),
        "selections": selections,
        "by_issue": by_issue,
        "by_issue_missing": store.select_modern_by_issue_at(sat("C19"), ModernNavMessage::BeidouCnav1, 255, STATION_T_RX_J2000_S).is_none(),
    })
}

fn station_section(fixtures: &Path) -> Value {
    let nav = std::fs::read_to_string(fixtures.join("rinex_nav_modern/station.rnx")).unwrap();
    let rows = std::fs::read_to_string(fixtures.join("rinex_nav_modern/station.tsv")).unwrap();
    let mut first = Vec::new();
    let mut second = Vec::new();
    for line in rows.lines().filter(|l| !l.starts_with('#')).skip(1) {
        let fields: Vec<&str> = line.split_ascii_whitespace().collect();
        let satellite_id = GnssSatelliteId::from_str(fields[0]).unwrap();
        first.push(Observation { satellite_id, pseudorange_m: fields[1].parse().unwrap() });
        second.push(Observation { satellite_id, pseudorange_m: fields[2].parse().unwrap() });
    }
    let solve = |signal: BeidouSppSignal, observations: &Vec<Observation>, preference: NavMessagePreference| {
        let mut store = BroadcastStore::from_nav(&nav).unwrap();
        store.set_message_preference(preference);
        store.set_beidou_spp_signals(signal, BeidouSppSignal::B3i).unwrap();
        let mut inputs = SolveInputs::default();
        inputs.observations = observations.clone();
        inputs.t_rx_j2000_s = STATION_T_RX_J2000_S;
        inputs.t_rx_second_of_day_s = 0.0;
        inputs.day_of_year = 4.0;
        inputs.corrections = Corrections { ionosphere: false, troposphere: false };
        match solve_broadcast(&store, &inputs, false) {
            Ok(solution) => json!({
                "position": ([solution.position.x_m, solution.position.y_m, solution.position.z_m]).map(b),
                "clock": b(solution.rx_clock_s),
                "used": solution.used_sats.iter().map(|s| s.to_string()).collect::<Vec<_>>(),
                "residuals": solution.residuals_m.iter().map(|r| b(*r)).collect::<Vec<_>>(),
            }),
            Err(err) => json!({"err": format!("{err:?}")}),
        }
    };
    json!({
        "t_rx_j2000_s": b(STATION_T_RX_J2000_S),
        "b1c_pilot": solve(BeidouSppSignal::B1cPilot, &first, NavMessagePreference::PreferLegacy),
        "b2a_pilot": solve(BeidouSppSignal::B2aPilot, &second, NavMessagePreference::PreferModern),
        "b2b_i_missing": solve(BeidouSppSignal::B2bI, &first, NavMessagePreference::PreferModern),
    })
}

pub fn section(fixtures: &Path) -> Value {
    let beidou = std::fs::read_to_string(fixtures.join("rinex_nav_modern/beidou.rnx")).unwrap();
    let navic = std::fs::read_to_string(fixtures.join("rinex_nav_modern/navic.rnx")).unwrap();
    let legacy = BroadcastStore::from_nav(&beidou).unwrap();
    let legacy_delays: Vec<Value> = legacy
        .records()
        .iter()
        .filter(|r| r.satellite_id.to_string().starts_with('C'))
        .take(1)
        .flat_map(|r| SIGNALS.iter().map(move |(name, s)| json!({"satellite": r.satellite_id.to_string(), "signal": name, "delay": result(r.group_delays.try_beidou_code_delay_m(*s))})))
        .collect();
    json!({
        "beidou": file_section(&beidou),
        "navic": file_section(&navic),
        "store": store_section(&beidou),
        "legacy_try_delays": legacy_delays,
        "station": station_section(fixtures),
    })
}
