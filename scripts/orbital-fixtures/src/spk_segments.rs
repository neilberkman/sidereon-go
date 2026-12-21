//! Engine states for SPK segment types 1, 5, 8, 9, 12 through 15, and 17
//! through 19 in both DAF byte orders, read through the kernel queries.

use serde_json::{json, Value};
use sidereon_core::astro::spk::{Spk, SpkKernels};
use std::path::Path;

fn rows(text: &str) -> Vec<(i32, i32, i32, i32, f64, [u64; 6])> {
    text.lines()
        .skip(1)
        .map(|line| {
            let mut fields = line.split_ascii_whitespace();
            let [kind, target, center, frame]: [i32; 4] =
                core::array::from_fn(|_| fields.next().unwrap().parse().unwrap());
            let et = f64::from_bits(u64::from_str_radix(fields.next().unwrap(), 16).unwrap());
            let oracle: [u64; 6] =
                core::array::from_fn(|_| u64::from_str_radix(fields.next().unwrap(), 16).unwrap());
            (kind, target, center, frame, et, oracle)
        })
        .collect()
}

fn state_bits(spk: &Spk, target: i32, center: i32, et: f64, frame: i32) -> Option<[u64; 6]> {
    let state = spk.spk_state_in_frame(target, center, et, frame).ok()?;
    let [x, y, z] = state.position_km;
    let [vx, vy, vz] = state.velocity_km_s;
    Some([x, y, z, vx, vy, vz].map(f64::to_bits))
}

fn line(kind: i32, target: i32, center: i32, frame: i32, et: f64, bits: [u64; 6]) -> String {
    let mut out = format!("{kind} {target} {center} {frame} {:016x}", et.to_bits());
    for word in bits {
        out.push_str(&format!(" {word:016x}"));
    }
    out
}

pub fn section(fixtures: &Path, decompressed: &Path) -> Value {
    let little_bytes = std::fs::read(decompressed.join("segment_types.bsp")).unwrap();
    let big_bytes = std::fs::read(decompressed.join("segment_types_big.bsp")).unwrap();
    let little = Spk::from_bytes(&little_bytes).unwrap();
    let big = Spk::from_bytes(&big_bytes).unwrap();
    let mut pool = SpkKernels::new();
    pool.push(little.clone());
    pool.push(big.clone());
    let oracle = std::fs::read_to_string(fixtures.join("spk/segment_types.txt")).unwrap();
    let mut out = Vec::new();
    let mut equal_to_oracle = 0usize;
    let mut kinds = std::collections::BTreeSet::new();
    for (kind, target, center, frame, et, expected) in rows(&oracle) {
        let a = state_bits(&little, target, center, et, frame).unwrap();
        let b = state_bits(&big, target, center, et, frame).unwrap();
        let state = pool.spk_state_in_frame(target, center, et, frame).unwrap();
        let [x, y, z] = state.position_km;
        let [vx, vy, vz] = state.velocity_km_s;
        assert_eq!(a, b, "{kind} {target} byte orders differ");
        assert_eq!(a, [x, y, z, vx, vy, vz].map(f64::to_bits), "{kind} {target} kernel set differs");
        equal_to_oracle += usize::from(a == expected);
        kinds.insert(kind);
        out.push(line(kind, target, center, frame, et, a));
    }
    let galileo_bytes = std::fs::read(fixtures.join("spk/galileo_type1.bsp")).unwrap();
    let galileo = Spk::from_bytes(&galileo_bytes).unwrap();
    let galileo_oracle = std::fs::read_to_string(fixtures.join("spk/galileo_type1.txt")).unwrap();
    let mut galileo_rows = Vec::new();
    let mut galileo_equal = 0usize;
    for (kind, target, center, frame, et, expected) in rows(&galileo_oracle) {
        let bits = state_bits(&galileo, target, center, et, frame).unwrap();
        galileo_equal += usize::from(bits == expected);
        galileo_rows.push(line(kind, target, center, frame, et, bits));
    }
    let first = &little.segments()[0];
    let unknown = little
        .spk_state_in_frame(first.target, first.center, first.start_et, 100_001)
        .unwrap_err();
    let zero = little
        .spk_state_in_frame(first.target, first.center, first.start_et, 0)
        .unwrap_err();
    json!({
        "kinds": kinds.into_iter().collect::<Vec<_>>(),
        "byte_orders": [format!("{:?}", little.file_record().byte_order), format!("{:?}", big.file_record().byte_order)],
        "rows": out,
        "rows_equal_to_oracle": equal_to_oracle,
        "galileo_rows": galileo_rows,
        "galileo_rows_equal_to_oracle": galileo_equal,
        "unknown_frame": {"target": first.target, "center": first.center, "et": format!("{:016x}", first.start_et.to_bits()), "frame": 100_001, "error": format!("{unknown:?}")},
        "frame_zero": {"error": format!("{zero:?}")},
    })
}
