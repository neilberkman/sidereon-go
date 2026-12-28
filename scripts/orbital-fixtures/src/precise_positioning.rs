use std::collections::BTreeMap;
use std::path::Path;

use serde_json::{json, Value};
use sidereon_core::carrier_phase::CycleSlipOptions;
use sidereon_core::ephemeris::Sp3;
use sidereon_core::geometry::LineOfSight;
use sidereon_core::ppp_corrections::CivilDateTime;
use sidereon_core::precise_positioning::raim::{
    global_test, global_test_with_geometry, per_satellite_statistics,
};
use sidereon_core::precise_positioning::{
    correct_kinematic_state, detect_cycle_slips, geometry_free_m, melbourne_wubbena_cycles,
    predict_kinematic_state, prepare_widelane_fixed_epochs, solve_kinematic_ppp,
    split_float_cycle_slip_epochs, update_geometry_free, update_melbourne_wubbena, CycleSlipConfig,
    CycleSlipPolicy, DualFrequencyEpoch, DualFrequencyObservation, FloatCycleSlipEpoch,
    FloatCycleSlipObservation, FloatEpoch, FloatObservation, FloatResidual, KinematicConfig,
    KinematicMotionModel, KinematicPositionProcessNoise, KinematicProcessNoise, KinematicState,
    RaimConfig, RaimGeometryRow, RaimResult, SatelliteCycleSlipState, SatelliteTestStatistic,
    WideLanePrepOptions, WideLanePrepResult,
};

const F1_HZ: f64 = 1_575_420_000.0;
const F2_HZ: f64 = 1_227_600_000.0;
const C_M_S: f64 = 299_792_458.0;

fn bits(value: f64) -> Value {
    json!(format!("0x{:016x}", value.to_bits()))
}

fn bits_all(values: &[f64]) -> Value {
    values.iter().copied().map(bits).collect()
}

fn optional_bits(value: Option<f64>) -> Value {
    value.map_or(Value::Null, bits)
}

fn float_map(values: &BTreeMap<String, f64>) -> Value {
    values
        .iter()
        .map(|(id, value)| json!({"id": id, "value": bits(*value)}))
        .collect()
}

fn debug_names<T: core::fmt::Debug>(values: &[T]) -> Value {
    values.iter().map(|value| format!("{value:?}")).collect()
}

/// One satellite of the synthetic dual-frequency arc: a linear range, a slowly
/// varying first-frequency ionosphere delay, and integer ambiguities that may
/// step at one epoch.
struct ArcSatellite {
    id: &'static str,
    range_m: f64,
    range_rate_m_s: f64,
    n1_cycles: f64,
    n2_cycles: f64,
    step_epoch: Option<usize>,
    lli_epoch: Option<usize>,
}

const ARC_TIMES_S: [f64; 8] = [0.0, 30.0, 60.0, 90.0, 120.0, 150.0, 600.0, 630.0];
const PREPARED_EPOCHS: usize = 6;

const ARC_SATELLITES: [ArcSatellite; 3] = [
    ArcSatellite {
        id: "G01",
        range_m: 20_200_000.125,
        range_rate_m_s: 412.5,
        n1_cycles: 1_234_567.0,
        n2_cycles: 1_234_574.0,
        step_epoch: None,
        lli_epoch: None,
    },
    ArcSatellite {
        id: "G02",
        range_m: 22_850_000.5,
        range_rate_m_s: -655.25,
        n1_cycles: -250_003.0,
        n2_cycles: -250_009.0,
        step_epoch: Some(3),
        lli_epoch: None,
    },
    ArcSatellite {
        id: "G03",
        range_m: 24_100_000.75,
        range_rate_m_s: 87.125,
        n1_cycles: 40.0,
        n2_cycles: 41.0,
        step_epoch: None,
        lli_epoch: Some(5),
    },
];

fn arc_observation(
    satellite: &ArcSatellite,
    epoch_index: usize,
    time_s: f64,
) -> DualFrequencyObservation {
    let gamma = (F1_HZ / F2_HZ) * (F1_HZ / F2_HZ);
    let range_m = satellite.range_m + satellite.range_rate_m_s * time_s;
    let ionosphere_m = 2.5 + 0.0005 * time_s;
    let stepped = satellite.step_epoch.is_some_and(|step| epoch_index >= step);
    let (n1, n2) = if stepped {
        (satellite.n1_cycles + 5.0, satellite.n2_cycles - 2.0)
    } else {
        (satellite.n1_cycles, satellite.n2_cycles)
    };
    DualFrequencyObservation {
        satellite_id: satellite.id.to_string(),
        ambiguity_id: satellite.id.to_string(),
        p1_m: range_m + ionosphere_m,
        p2_m: range_m + gamma * ionosphere_m,
        phi1_cyc: (range_m - ionosphere_m) * F1_HZ / C_M_S + n1,
        phi2_cyc: (range_m - gamma * ionosphere_m) * F2_HZ / C_M_S + n2,
        f1_hz: F1_HZ,
        f2_hz: F2_HZ,
        lli1: (satellite.lli_epoch == Some(epoch_index)).then_some(1),
        lli2: None,
    }
}

fn arc(epoch_count: usize, satellites: &[ArcSatellite]) -> Vec<DualFrequencyEpoch> {
    ARC_TIMES_S[..epoch_count]
        .iter()
        .enumerate()
        .map(|(epoch_index, &time_s)| DualFrequencyEpoch {
            gap_time_s: Some(time_s),
            gap_epoch: None,
            observations: satellites
                .iter()
                .map(|satellite| arc_observation(satellite, epoch_index, time_s))
                .collect(),
        })
        .collect()
}

fn observation_json(observation: &DualFrequencyObservation) -> Value {
    json!({
        "satellite_id": observation.satellite_id,
        "ambiguity_id": observation.ambiguity_id,
        "p1_m": bits(observation.p1_m),
        "p2_m": bits(observation.p2_m),
        "phi1_cycles": bits(observation.phi1_cyc),
        "phi2_cycles": bits(observation.phi2_cyc),
        "f1_hz": bits(observation.f1_hz),
        "f2_hz": bits(observation.f2_hz),
        "lli1": observation.lli1,
        "lli2": observation.lli2,
    })
}

fn arc_json(epochs: &[DualFrequencyEpoch]) -> Value {
    epochs
        .iter()
        .map(|epoch| {
            json!({
                "gap_time_s": optional_bits(epoch.gap_time_s),
                "observations": epoch.observations.iter().map(observation_json).collect::<Vec<_>>(),
            })
        })
        .collect()
}

fn prepared_json(result: &WideLanePrepResult) -> Value {
    json!({
        "epochs": result.epochs.iter().map(|epoch| json!({
            "epoch_index": epoch.epoch_index,
            "observations": epoch.observations.iter().map(|observation| json!({
                "satellite_id": observation.satellite_id,
                "ambiguity_id": observation.ambiguity_id,
                "code_m": bits(observation.code_m),
                "phase_m": bits(observation.phase_m),
            })).collect::<Vec<_>>(),
        })).collect::<Vec<_>>(),
        "wavelengths_m": float_map(&result.wavelengths_m),
        "offsets_m": float_map(&result.offsets_m),
        "wide_lane_cycles": result.wide_lane_cycles.iter()
            .map(|(id, cycles)| json!({"id": id, "cycles": cycles})).collect::<Vec<_>>(),
        "dropped_satellites": result.dropped_sats,
        "split_arcs": result.split_arcs.iter().map(|arc| json!({
            "satellite_id": arc.satellite_id,
            "ambiguity_id": arc.ambiguity_id,
            "start_epoch_index": arc.start_epoch_index,
            "end_epoch_index": arc.end_epoch_index,
            "epoch_count": arc.n_epochs,
        })).collect::<Vec<_>>(),
    })
}

fn cycle_slip_section() -> Value {
    let config = CycleSlipConfig::default();
    let options = CycleSlipOptions::default();
    let epochs = arc(ARC_TIMES_S.len(), &ARC_SATELLITES);

    // The stepped satellite alone, through the single-satellite state.
    let mut state = SatelliteCycleSlipState::new();
    let mut updates = Vec::new();
    for epoch in &epochs {
        let observation = &epoch.observations[1];
        let geometry_free = geometry_free_m(observation).unwrap();
        let melbourne_wubbena = melbourne_wubbena_cycles(observation).unwrap();
        let wide = update_melbourne_wubbena(&mut state, observation, config).unwrap();
        let free =
            update_geometry_free(&mut state, observation, epoch.gap_time_s, None, config).unwrap();
        updates.push(json!({
            "geometry_free_m": bits(geometry_free),
            "melbourne_wubbena_cycles": bits(melbourne_wubbena),
            "update_melbourne_wubbena_cycles": bits(wide.melbourne_wubbena_cycles),
            "melbourne_wubbena_slip": wide.slip,
            "update_geometry_free_m": bits(free.geometry_free_m),
            "geometry_free_slip": free.slip,
            "reset": free.reset,
            "sample_count": state.melbourne_wubbena.sample_count,
            "mean": bits(state.melbourne_wubbena.mean),
            "variance": bits(state.melbourne_wubbena.variance),
            "standard_deviation": optional_bits(state.melbourne_wubbena.standard_deviation()),
            "previous_epoch_time_s": optional_bits(state.previous_epoch_time_s),
            "previous_melbourne_wubbena_cycles": optional_bits(state.previous_melbourne_wubbena_cycles),
            "previous_geometry_free_m": optional_bits(state.previous_geometry_free_m),
        }));
    }

    let flags = detect_cycle_slips(&epochs, config)
        .unwrap()
        .iter()
        .map(|epoch| {
            json!({
                "gap_time_s": optional_bits(epoch.gap_time_s),
                "observations": epoch.observations.iter().map(|observation| json!({
                    "satellite_id": observation.satellite_id,
                    "slip": observation.slip,
                    "reasons": debug_names(&observation.reasons),
                })).collect::<Vec<_>>(),
            })
        })
        .collect::<Vec<_>>();

    let float_epochs = epochs
        .iter()
        .map(|epoch| FloatCycleSlipEpoch {
            gap_time_s: epoch.gap_time_s,
            gap_epoch: None,
            observations: epoch
                .observations
                .iter()
                .map(|observation| FloatCycleSlipObservation {
                    satellite_id: observation.satellite_id.clone(),
                    ambiguity_id: observation.ambiguity_id.clone(),
                    raw: Some(observation.clone()),
                })
                .collect(),
        })
        .collect::<Vec<_>>();
    let tags = split_float_cycle_slip_epochs(&float_epochs, options)
        .iter()
        .map(|epoch| {
            epoch
                .observations
                .iter()
                .map(|observation| {
                    json!({
                        "satellite_id": observation.satellite_id,
                        "ambiguity_id": observation.ambiguity_id,
                    })
                })
                .collect::<Vec<_>>()
        })
        .collect::<Vec<_>>();

    let prepared_epochs = arc(PREPARED_EPOCHS, &ARC_SATELLITES[..2]);
    let wide_lane = WideLanePrepOptions::new(2, 0.25);
    let prepare =
        |policy| prepare_widelane_fixed_epochs(&prepared_epochs, wide_lane, policy, options);
    assert!(prepare(CycleSlipPolicy::Error).is_err());

    json!({
        "epochs": arc_json(&epochs),
        "stepped_observation_index": 1,
        "updates": updates,
        "flags": flags,
        "tags": tags,
        "prepared_epochs": arc_json(&prepared_epochs),
        "wide_lane_min_epochs": wide_lane.min_epochs,
        "wide_lane_tolerance_cycles": bits(wide_lane.tolerance_cycles),
        "drop_satellite": prepared_json(&prepare(CycleSlipPolicy::DropSatellite).unwrap()),
        "split_arc": prepared_json(&prepare(CycleSlipPolicy::SplitArc).unwrap()),
    })
}

fn statistics_json(statistics: &[SatelliteTestStatistic]) -> Value {
    statistics
        .iter()
        .map(|statistic| {
            json!({
                "satellite_id": statistic.satellite_id,
                "code": bits(statistic.code),
                "phase": bits(statistic.phase),
                "statistic": bits(statistic.statistic),
                "code_testable": statistic.code_testable,
                "phase_testable": statistic.phase_testable,
            })
        })
        .collect()
}

fn raim_result_json(result: &RaimResult) -> Value {
    json!({
        "status": format!("{:?}", result.status),
        "detected": result.detected,
        "test_statistic": bits(result.test_statistic),
        "threshold": optional_bits(result.threshold),
        "redundancy": result.redundancy,
        "satellite_statistics": statistics_json(&result.satellite_statistics),
        "most_likely_fault": result.most_likely_fault,
        "hpl_m": optional_bits(result.hpl_m),
        "vpl_m": optional_bits(result.vpl_m),
    })
}

fn raim_section() -> Value {
    let lines = [
        [0.6344032590235116, 0.46455589189480495, 0.6178351950529927],
        [-0.768437944530727, 0.4248832010764284, 0.4785158208966958],
        [
            0.39884251403596477,
            -0.7774239880720021,
            0.48635027682493903,
        ],
        [
            -0.6862316055536619,
            -0.5303441482709921,
            0.49781650026285734,
        ],
        [0.6848692875740128, -0.4734637628313619, 0.5538827711920927],
        [-0.5179745434021694, 0.7419074039750468, 0.42576493081784084],
    ];
    let code_m = [0.8, -1.1, 0.4, 2.9, -0.6, 0.3];
    let phase_m = [0.004, -0.007, 0.002, 0.011, -0.003, 0.005];
    let code_weight = [1.0, 0.9, 1.1, 0.8, 1.2, 1.0];
    let phase_weight = [100.0, 95.0, 105.0, 90.0, 110.0, 100.0];
    let ids = ["G01", "G02", "G03", "G04", "G05", "G06"];
    let geometry = ids
        .iter()
        .zip(lines)
        .map(|(id, line)| RaimGeometryRow {
            satellite_id: id.to_string(),
            line_of_sight: LineOfSight {
                e_x: line[0],
                e_y: line[1],
                e_z: line[2],
            },
        })
        .collect::<Vec<_>>();
    let residuals = (0..ids.len())
        .map(|index| FloatResidual {
            epoch_index: 0,
            satellite_id: ids[index].to_string(),
            ambiguity_id: ids[index].to_string(),
            code_m: code_m[index],
            phase_m: phase_m[index],
            code_weight: code_weight[index],
            phase_weight: phase_weight[index],
        })
        .collect::<Vec<_>>();
    let mut faulted = residuals.clone();
    faulted[3].code_m = 45.0;
    faulted[3].phase_m = 0.25;

    let config = RaimConfig::default();
    let mut scaled = RaimConfig::default();
    scaled.measurement_sigma_m = 1.75;
    scaled.chi_square_threshold = Some(20.0);
    let identification = |rows: &[FloatResidual], config| {
        let result = per_satellite_statistics(rows, &geometry, config).unwrap();
        json!({
            "statistics": statistics_json(&result.statistics),
            "most_likely_fault": result.most_likely_fault,
        })
    };

    json!({
        "lines_of_sight": lines.iter().map(|line| bits_all(line)).collect::<Vec<_>>(),
        "residuals": residuals.iter().map(|row| json!({
            "satellite_id": row.satellite_id,
            "code_m": bits(row.code_m),
            "phase_m": bits(row.phase_m),
            "code_weight": bits(row.code_weight),
            "phase_weight": bits(row.phase_weight),
        })).collect::<Vec<_>>(),
        "faulted_index": 3,
        "faulted_code_m": bits(faulted[3].code_m),
        "faulted_phase_m": bits(faulted[3].phase_m),
        "scaled_measurement_sigma_m": bits(scaled.measurement_sigma_m),
        "scaled_chi_square_threshold": optional_bits(scaled.chi_square_threshold),
        "state_count": 5,
        "global": raim_result_json(&global_test(&residuals, 5, scaled).unwrap()),
        "geometry": raim_result_json(&global_test_with_geometry(&residuals, &geometry, config).unwrap()),
        "geometry_scaled": raim_result_json(&global_test_with_geometry(&residuals, &geometry, scaled).unwrap()),
        "geometry_faulted": raim_result_json(&global_test_with_geometry(&faulted, &geometry, config).unwrap()),
        "identification": identification(&residuals, config),
        "identification_scaled": identification(&residuals, scaled),
        "identification_faulted": identification(&faulted, config),
    })
}

fn kinematic_state_json(state: &KinematicState, covariance_m2: &[Vec<f64>]) -> Value {
    json!({
        "position_m": bits_all(&state.position_m),
        "clock_m": bits(state.clock_m),
        "ztd_residual_m": bits(state.ztd_residual_m),
        "ambiguities": float_map(&state.ambiguities_m),
        "covariance_m2": bits_all(&covariance_m2.concat()),
    })
}

fn kinematic_section(fixtures: &Path) -> Value {
    let sp3 =
        Sp3::parse(&std::fs::read(fixtures.join("ppp-static-known-truth.sp3")).unwrap()).unwrap();
    let manifest: Value = serde_json::from_slice(
        &std::fs::read(fixtures.join("ppp-static-known-truth.json")).unwrap(),
    )
    .unwrap();
    let receiver_m = [4.5e6, 0.5e6, 4.5e6];
    let ids = ["G08", "G10", "G16", "G18", "G20", "G21"];
    let observations = ids
        .iter()
        .enumerate()
        .map(|(index, id)| {
            // Code and phase differ by a per-satellite offset so that the
            // ambiguity states are not zero.
            let range_m = manifest["satellites"][id]["code_phase_range_m"]
                .as_f64()
                .unwrap();
            FloatObservation {
                sat: id.parse().unwrap(),
                satellite_id: id.to_string(),
                ambiguity_id: id.to_string(),
                code_m: range_m + 0.25 * index as f64,
                phase_m: range_m + 1.5 - 0.375 * index as f64,
                freq1_hz: F1_HZ,
                freq2_hz: F2_HZ,
                glonass_channel: None,
                signals: None,
            }
        })
        .collect::<Vec<_>>();
    let epoch = FloatEpoch {
        epoch: CivilDateTime {
            year: 2020,
            month: 6,
            day: 24,
            hour: 12,
            minute: 0,
            second: 0.0,
        },
        jd_whole: 2_459_025.0,
        jd_fraction: 0.0,
        t_rx_j2000_s: 646_272_000.0,
        observations,
    };

    // Batch solve from an offset initial state.
    let mut batch = KinematicConfig::default();
    batch.initial_state = KinematicState {
        position_m: [
            receiver_m[0] + 10.0,
            receiver_m[1] - 20.0,
            receiver_m[2] + 30.0,
        ],
        clock_m: 3.0,
        ztd_residual_m: 0.125,
        ambiguities_m: BTreeMap::new(),
    };
    let solutions = solve_kinematic_ppp(&sp3, std::slice::from_ref(&epoch), batch.clone()).unwrap();
    let solution = &solutions[0];

    // One time update and one measurement update from a correlated state.
    let mut stepwise = KinematicConfig::default();
    stepwise.motion = KinematicMotionModel::ConstantVelocity {
        velocity_m_s: [0.125, -0.25, 0.375],
    };
    stepwise.process_noise = KinematicProcessNoise {
        position: KinematicPositionProcessNoise::WhiteNoiseAcceleration {
            spectral_density_m2_s3: 0.25,
        },
        clock_white_m2_s: 5.0,
        ztd_random_walk_m2_s: 1.0e-4,
        ambiguity_hold_m2_s: 0.01,
    };
    stepwise.new_ambiguity_variance_m2 = 1.0e6;
    let mut state = KinematicState {
        position_m: [
            receiver_m[0] + 3.0,
            receiver_m[1] + 4.0,
            receiver_m[2] - 5.0,
        ],
        clock_m: -2.0,
        ztd_residual_m: 0.0625,
        ambiguities_m: BTreeMap::from([("G08".to_string(), 1.5), ("G10".to_string(), -2.5)]),
    };
    let diagonal = [100.0, 110.0, 120.0, 50.0, 0.01, 25.0, 36.0];
    let mut covariance_m2 = vec![vec![0.0; diagonal.len()]; diagonal.len()];
    for (index, variance) in diagonal.iter().enumerate() {
        covariance_m2[index][index] = *variance;
    }
    for (row, column, value) in [
        (0, 1, 1.0),
        (0, 5, 0.5),
        (2, 3, -0.75),
        (3, 6, 0.25),
        (5, 6, 2.0),
    ] {
        covariance_m2[row][column] = value;
        covariance_m2[column][row] = value;
    }
    let initial = kinematic_state_json(&state, &covariance_m2);
    let dt_s = 30.0;
    let active = ids.iter().map(|id| id.to_string()).collect::<Vec<_>>();
    predict_kinematic_state(&mut state, &mut covariance_m2, dt_s, &active, &stepwise).unwrap();
    let predicted = kinematic_state_json(&state, &covariance_m2);
    let summary =
        correct_kinematic_state(&sp3, 0, &epoch, &mut state, &mut covariance_m2, &stepwise)
            .unwrap();
    let corrected = kinematic_state_json(&state, &covariance_m2);
    let (velocity_m_s, spectral_density) = match (stepwise.motion, stepwise.process_noise.position)
    {
        (
            KinematicMotionModel::ConstantVelocity { velocity_m_s },
            KinematicPositionProcessNoise::WhiteNoiseAcceleration {
                spectral_density_m2_s3,
            },
        ) => (velocity_m_s, spectral_density_m2_s3),
        _ => unreachable!(),
    };

    json!({
        "t_rx_j2000_s": bits(epoch.t_rx_j2000_s),
        "observations": epoch.observations.iter().map(|observation| json!({
            "satellite_id": observation.satellite_id,
            "code_m": bits(observation.code_m),
            "phase_m": bits(observation.phase_m),
            "frequency1_hz": bits(observation.freq1_hz),
            "frequency2_hz": bits(observation.freq2_hz),
        })).collect::<Vec<_>>(),
        "batch": {
            "initial": kinematic_state_json(&batch.initial_state, &batch.initial_covariance_m2),
            "solution": {
                "position_m": bits_all(&solution.position_m),
                "clock_m": bits(solution.clock_m),
                "ztd_residual_m": bits(solution.ztd_residual_m),
                "ambiguities": float_map(&solution.ambiguities_m),
                "position_covariance_m2": bits_all(&solution.position_covariance_m2.concat()),
                "used_satellites": solution.used_sats,
                "innovation_rms_m": bits(solution.innovation_rms_m),
                "status": format!("{:?}", solution.status),
            },
        },
        "stepwise": {
            "velocity_m_s": bits_all(&velocity_m_s),
            "position_spectral_density": bits(spectral_density),
            "clock_white_m2_s": bits(stepwise.process_noise.clock_white_m2_s),
            "ztd_random_walk_m2_s": bits(stepwise.process_noise.ztd_random_walk_m2_s),
            "ambiguity_hold_m2_s": bits(stepwise.process_noise.ambiguity_hold_m2_s),
            "new_ambiguity_variance_m2": bits(stepwise.new_ambiguity_variance_m2),
            "dt_s": bits(dt_s),
            "active_ambiguities": active,
            "initial": initial,
            "predicted": predicted,
            "corrected": corrected,
            "innovation_rms_m": bits(summary.innovation_rms_m),
            "used_satellites": summary.used_sats,
        },
    })
}

pub fn section(fixtures: &Path) -> Value {
    json!({
        "core": super::core_release(),
        "cycle_slip": cycle_slip_section(),
        "raim": raim_section(),
        "kinematic": kinematic_section(fixtures),
    })
}
