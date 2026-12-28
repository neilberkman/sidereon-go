use std::collections::BTreeMap;
use std::path::Path;

use serde_json::{json, Value};
use sidereon_core::araim::{
    araim_detailed, araim_with_algorithm, AraimAlgorithm, AraimGeometry, AraimRow,
    ConstellationIsm, FaultModeStatus, IntegrityAllocation, Ism, SatelliteIsmModel,
};
use sidereon_core::astro::attitude::gnss::{
    gnss_attitude_with_turn_timing, gps_iia_default_yaw_rate_rad_s, GnssAttitudeLaw,
    OrbitAttitudeTrajectory, OrekitGnssAttitudeProvider, TurnTiming, GALILEO_IOV_BETA_X_RAD,
    GPS_IIF_DEFAULT_YAW_RATE_RAD_S, GPS_III_BETA_X_RAD, GPS_SHADOW_LIMIT_RAD,
};
use sidereon_core::astro::bodies::sun_moon::sun_moon_gcrs_at_tdb_seconds;
use sidereon_core::astro::doppler::{doppler_shift, range_rate_and_ratio};
use sidereon_core::astro::events::eclipse::{
    orekit_earth_lighting_ratio_m, orekit_earth_moon_lighting_ratio_m,
    orekit_earth_moon_shadow_fraction_m, orekit_moon_lighting_ratio_m, EarthShadowModel,
};
use sidereon_core::astro::forces::{IcgemGravityField, SolarRadiationPressure};
use sidereon_core::astro::frames::iau2006::Iau2006Rotation;
use sidereon_core::astro::frames::transforms::{
    gcrs_to_mean_of_date_vector, itrs_to_topocentric_skyfield, mean_of_date_to_gcrs_vector,
    GeodeticStationKm,
};
use sidereon_core::astro::frames::{
    EarthOrientationProvider, Iers2010EarthOrientationProvider, Iers2010EopSample,
};
use sidereon_core::astro::math::least_squares::{NetlibNumerics, SolveOptions};
use sidereon_core::astro::propagator::analytic::{
    brouwer_lyddane_mean_elements_with_orekit_terms,
    brouwer_lyddane_osculating_elements_with_orekit_terms, BrouwerLyddanePropagator,
    CircularElements, EcksteinHechlerPropagator, EcksteinHechlerTerms, KeplerianElements, MeanConversionOptions,
    ZonalHarmonics,
};
use sidereon_core::astro::propagator::{
    ForceModelKind, IntegrationMethod, IntegratorKind, IntegratorOptions, StatePropagator,
};
use sidereon_core::astro::state::CartesianState;
use sidereon_core::astro::time::scales::TimeScales;
use sidereon_core::astro::time::{j2000_seconds, Instant, RtklibEpoch, TimeScale};
use sidereon_core::ephemeris::{BroadcastEphemeris, Sp3};
use sidereon_core::frame::Wgs84Geodetic;
use sidereon_core::geometry::{
    azimuth_elevation_rtklib, dop_rtklib, try_azimuth_elevation_rtklib, LineOfSight,
};
use sidereon_core::orbit::{
    fit_gcrs_trust_region, position_velocity_gcrs_at_offset, CalendarEpoch, Elements, Model,
};
use sidereon_core::orbit_determination::{
    fit_inertial_orbit_parameters_with_formal_covariance,
    fit_sp3_ecef_orbit_parameters_with_formal_covariance, InertialPositionSample,
    NormalizedQrOptions, OrbitParameterEstimator, OrbitParameterFitOptions,
};
use sidereon_core::orbit_scoring::{
    score_orbit, score_orbit_with_earth_orientation, score_orbit_with_hermite_reference,
    tnw_components, OrbitScoreOptions, OrbitTrajectory, TrajectorySample, TriadVelocity,
};
use sidereon_core::positioning::{
    solve_rtklib, Corrections, KlobucharCoeffs, Observation, PseudorangeCode, RtklibFaultExclusion,
    RtklibSppOptions, SolveInputs,
};
use sidereon_core::quality::{
    chi2_inv_accurate, chi2_inv_cephes, chi2_isf_accurate, chi2_isf_cephes,
};
use sidereon_core::rinex::observations::{pseudoranges, RinexObs, SignalPolicy};
use sidereon_core::rtcm::{SsrVtecLayer, SsrVtecMessage};
use sidereon_core::tides::{ocean_tide_loading_rtklib, OceanLoadingBlq};
use sidereon_core::{GnssSatelliteId, GnssSystem};

fn hex(value: f64) -> Value {
    Value::String(format!("{:#018x}", value.to_bits()))
}

fn hexes(values: &[f64]) -> Value {
    Value::Array(values.iter().copied().map(hex).collect())
}

fn rows3(matrix: [[f64; 3]; 3]) -> Vec<Value> {
    matrix.iter().map(|row| hexes(row)).collect()
}

fn rtklib_section(fixtures: &Path) -> Value {
    let e0 = RtklibEpoch::new(646_272_000, 0.25).unwrap();
    let e1 = e0.checked_add_seconds(1.875).unwrap();
    let e_civil = RtklibEpoch::from_civil(2020, 6, 25, 0, 0, 12.5).unwrap();

    let sp3 = Sp3::parse(
        &std::fs::read(fixtures.join("sp3/IGS0OPSFIN_20261200945_02H30M_15M_ORB.SP3")).unwrap(),
    )
    .unwrap();
    let sat_g01: GnssSatelliteId = "G01".parse().unwrap();
    let sp3_epoch = RtklibEpoch::from_civil(2026, 4, 30, 11, 0, 0.25).unwrap();
    let pos_state = sp3.position_rtklib(sat_g01, sp3_epoch).unwrap();
    let gap = Sp3::parse(&std::fs::read(fixtures.join("GAP_G01_20201760000_15M.sp3")).unwrap())
        .unwrap()
        .position_rtklib(sat_g01, RtklibEpoch::new(646_260_300, 0.0).unwrap())
        .unwrap();
    let (tx_epoch, tx_state) = sp3
        .transmit_state_rtklib(sat_g01, sp3_epoch, 21_500_000.0)
        .unwrap();

    // RTKLIB broadcast SPP at the first ESBC observation epoch.
    let nav = crate::rtklib_selection(BroadcastEphemeris::from_nav(
        &std::fs::read_to_string(fixtures.join("nav/ESBC00DNK_R_20201770000_01D_MN.rnx")).unwrap(),
    )
    .unwrap());
    let obs_doc = RinexObs::parse(
        &std::fs::read_to_string(fixtures.join("obs/ESBC00DNK_R_20201770000_01D_30S_MO_trim.rnx"))
            .unwrap(),
    )
    .unwrap();
    let first = &obs_doc.epochs[0];
    use sidereon_core::atmosphere::ionosphere::GalileoNequickCoeffs;
    use sidereon_core::positioning::{
        spp_inputs_from_rinex_obs, GalileoIonosphereModel,
    };
    let solve = |options| {
        let assembled = spp_inputs_from_rinex_obs(&obs_doc, &nav, &options).unwrap();
        let inputs = &assembled[0].inputs;
        let solution = sidereon_core::positioning::solve_with_policy(
            &nav,
            inputs,
            false,
            sidereon_core::positioning::SolvePolicy::default(),
        )
        .unwrap();
        (inputs.galileo_nequick, solution)
    };
    let defaults = crate::rtklib_options(&obs_doc);
    let (coeffs, default_solution) =
        solve(defaults.clone().with_galileo_ionosphere(GalileoIonosphereModel::GpsKlobuchar));
    assert_eq!(coeffs, Some(GalileoNequickCoeffs::USE_GPS_KLOBUCHAR));
    let (gal, gal_solution) =
        solve(defaults.with_galileo_ionosphere(GalileoIonosphereModel::NequickG));
    let gal = gal.unwrap();
    let msm_pseudorange = galileo_msm_pseudorange(&nav);
    let first_epoch = first.epoch.unwrap();
    let rx_epoch = RtklibEpoch::from_civil(
        first_epoch.year,
        i32::from(first_epoch.month),
        i32::from(first_epoch.day),
        i32::from(first_epoch.hour),
        i32::from(first_epoch.minute),
        first_epoch.second,
    )
    .unwrap();
    let policy = SignalPolicy::default_for(obs_doc.header.version).unwrap();
    let observations: Vec<Observation> = pseudoranges(&obs_doc, first, &policy)
        .unwrap()
        .into_iter()
        .filter(|(sat, _)| sat.system == GnssSystem::Gps)
        .map(|(satellite_id, pseudorange_m)| Observation {
            satellite_id,
            pseudorange_m,
        })
        .collect();
    let inputs = SolveInputs {
        observations: observations.clone(),
        t_rx_j2000_s: 0.0,
        t_rx_second_of_day_s: 0.0,
        day_of_year: 0.0,
        initial_guess: [3_546_000.0, 527_000.0, 5_231_000.0, 0.0],
        corrections: Corrections {
            ionosphere: true,
            troposphere: true,
        },
        klobuchar: KlobucharCoeffs {
            alpha: [0.0; 4],
            beta: [0.0; 4],
        },
        beidou_klobuchar: None,
        galileo_nequick: None,
        sbas_iono: None,
        glonass_channels: BTreeMap::new(),
        met: Default::default(),
        troposphere_model: sidereon_core::positioning::TroposphereModel::Rtklib,
        robust: None,
        pseudorange_code: PseudorangeCode::SingleFrequency,
        qzss_clock: Default::default(),
    };
    let spp_sol = solve_rtklib(&nav, &inputs, rx_epoch, RtklibSppOptions::default()).unwrap();

    // Inject a 500 m fault on the first satellite so Always exclusion drops it.
    let mut faulted_inputs = inputs.clone();
    faulted_inputs.observations[0].pseudorange_m += 500.0;
    let mut excl_options = RtklibSppOptions::default();
    excl_options.fault_exclusion = RtklibFaultExclusion::Always;
    let excl_sol = solve_rtklib(&nav, &faulted_inputs, rx_epoch, excl_options).unwrap();

    // Geometry and DOP.
    let receiver = [3_546_000.0, 527_000.0, 5_231_000.0];
    let sat_positions = [
        [20_200_000.0, 13_000_000.0, 21_500_000.0],
        [-21_300_000.0, 14_500_000.0, 20_700_000.0],
        [15_200_000.0, -22_000_000.0, 19_500_000.0],
        [-18_200_000.0, -16_000_000.0, 21_000_000.0],
        [22_000_000.0, -12_000_000.0, 20_200_000.0],
        [-12_000_000.0, 23_000_000.0, 18_000_000.0],
    ];
    let azels: Vec<[f64; 2]> = sat_positions
        .iter()
        .map(|&sat| azimuth_elevation_rtklib(receiver, sat))
        .collect();
    let dop_0 = dop_rtklib(&azels, 0.0);
    let dop_10 = dop_rtklib(&azels, 10.0_f64.to_radians());

    // Ocean tide loading RTKLIB HARDISP.
    let blq = OceanLoadingBlq {
        amplitude_m: [
            [
                0.00462, 0.00171, 0.00105, 0.00046, 0.00208, 0.00109, 0.00068, 0.00029, 0.00051,
                0.00028, 0.00026,
            ],
            [
                0.00148, 0.00046, 0.00033, 0.00013, 0.00055, 0.00044, 0.00018, 0.00011, 0.00017,
                0.00009, 0.00008,
            ],
            [
                0.00112, 0.00039, 0.00024, 0.00011, 0.00035, 0.00022, 0.00011, 0.00006, 0.00010,
                0.00005, 0.00004,
            ],
        ],
        phase_deg: [
            [
                -63.7, -33.2, -85.2, -31.1, -67.3, -152.9, -69.5, 160.2, 6.0, 3.1, 1.5,
            ],
            [
                57.1, 86.2, 34.0, 88.5, 92.3, 12.1, 89.4, -27.5, -173.4, -176.2, -178.1,
            ],
            [
                64.2, 95.3, 41.6, 97.2, 54.8, -45.2, 51.3, -98.1, 15.2, 9.8, 4.1,
            ],
        ],
    };
    let ocean_disp = ocean_tide_loading_rtklib(&receiver, 2024, 6, 15, 12.5, &blq).unwrap();
    let arg2 =
        sidereon_core::tides::ocean_tide_loading_arg2(&receiver, 2024, 6, 15, 12.5, &blq).unwrap();
    let displacement =
        |station, loading: &OceanLoadingBlq| match sidereon_core::tides::ocean_tide_loading_arg2(
            &station, 2024, 6, 15, 12.5, loading,
        ) {
            Ok(values) => json!({"displacement_m": hexes(&values)}),
            Err(sidereon_core::tides::TideError::InvalidInput { field, .. }) => {
                json!({"invalid_field": field})
            }
            Err(error) => panic!("unexpected ARG2 result: {error}"),
        };
    let mut loading = OceanLoadingBlq {
        amplitude_m: [[0.0; 11]; 3],
        phase_deg: [[0.0; 11]; 3],
    };
    loading.amplitude_m[1][0] = 1.0;
    let tiny = 2.0_f64.powi(-1000);
    let west = displacement([3.0 * tiny, 2.0 * tiny, 6356752.0], &loading);
    let directions = [[0.0, 1.0], [2.0, -1.0], [-1.0, 1.0]];
    let subnormal = directions.map(|[x, y]| {
        let unit = f64::from_bits(1);
        displacement([x * unit, y * unit, 6356752.0], &loading)
    });
    let extreme = directions.map(|[x, y]| {
        [2.0_f64.powi(600), 2.0_f64.powi(-600)].map(|r| displacement([x * r, y * r, 0.0], &loading))
    });
    let hardisp_extreme = directions.map(|[x, y]| {
        [2.0_f64.powi(600), 2.0_f64.powi(-600)].map(|r| {
            hexes(
                &sidereon_core::tides::ocean_tide_loading(
                    &[x * r, y * r, 0.0],
                    2024,
                    6,
                    15,
                    12.5,
                    &loading,
                )
                .unwrap(),
            )
        })
    });
    loading.amplitude_m[1][0] = 0.0;
    let equator = [6378137.0, 0.0, 0.0];
    loading.amplitude_m[2][0] = f64::from_bits(16);
    let south = displacement(equator, &loading);
    loading.amplitude_m[1][..4].fill(1.5 * 2.0_f64.powi(1023));
    loading.phase_deg[1][..4].copy_from_slice(&[0.0, 180.0, 0.0, 180.0]);
    let mixed_south = displacement(equator, &loading);
    loading.amplitude_m[2][..4].copy_from_slice(&[
        2.0_f64.powi(1019),
        1.0,
        f64::from_bits(0x7fa1_7057_74e1_72e0),
        f64::from_bits(0x3fee_f855_a58d_c09f),
    ]);
    let mixed_cancellation = displacement(equator, &loading);
    loading.amplitude_m[2] = [0.0; 11];
    let station = [4075580.0, 931854.0, 4801568.0];
    let cancellation = displacement(station, &loading);
    loading.amplitude_m[1][2..4].fill(0.0);
    let unrepresentable = displacement(station, &loading);
    let mut up = OceanLoadingBlq {
        amplitude_m: [[0.0; 11]; 3],
        phase_deg: [[0.0; 11]; 3],
    };
    up.amplitude_m[0][..4].fill(1.5 * 2.0_f64.powi(1023));
    up.phase_deg[0][..4].copy_from_slice(&[163.2211252, 14.999731, 151.4536931, 3.5786999]);
    up.amplitude_m[0][4] = f64::from_bits(1);
    let up_cancellation = displacement(equator, &up);
    let ocean =
        sidereon_core::tides::ocean_tide_loading(&receiver, 2024, 6, 15, 12.5, &blq).unwrap();
    let checked = sidereon_core::geometry::try_dop_rtklib(&azels, 0.0).unwrap();

    let format_spp = |sol: &sidereon_core::positioning::RtklibSppSolution| {
        json!({
            "position_m": hexes(&sol.position_m),
            "gps_clock_s": hex(sol.gps_clock_s),
            "inter_system_clock_s": hexes(&sol.inter_system_clock_s),
            "iterations": sol.iterations,
            "chi_square": hex(sol.chi_square),
            "used_satellites": sol.used_satellites.iter().map(ToString::to_string).collect::<Vec<_>>(),
            "residuals_m": hexes(&sol.residuals_m),
            "variances_m2": hexes(&sol.variances_m2),
            "excluded": sol.excluded.map(|s| s.to_string()),
            "dop": hexes(&[sol.dop.gdop, sol.dop.pdop, sol.dop.hdop, sol.dop.vdop, sol.dop.tdop]),
        })
    };

    json!({
        "epoch": {
            "e0_parts": [e0.parts().0, hex(e0.parts().1)],
            "e1_parts": [e1.parts().0, hex(e1.parts().1)],
            "e_civil_parts": [e_civil.parts().0, hex(e_civil.parts().1)],
            "seconds_since": hex(e1.seconds_since(e0)),
        },
        "sp3": {
            "gap_m": hexes(&gap.position.as_array()),
            "position_m": hexes(&pos_state.position.as_array()),
            "velocity_m_s": hexes(&pos_state.velocity.unwrap().as_array()),
            "clock_s": hex(pos_state.clock_s.unwrap()),
            "clock_rate_s_s": hex(pos_state.clock_rate_s_s.unwrap()),
            "tx_epoch_parts": [tx_epoch.parts().0, hex(tx_epoch.parts().1)],
            "tx_position_m": hexes(&tx_state.position.as_array()),
            "tx_clock_s": hex(tx_state.clock_s.unwrap()),
        },
        "spp": {
            "observations": observations.iter().map(|o| json!([o.satellite_id.to_string(), hex(o.pseudorange_m)])).collect::<Vec<_>>(),
            "rx_epoch_parts": [rx_epoch.parts().0, hex(rx_epoch.parts().1)],
            "nominal": format_spp(&spp_sol),
            "excluded_always": format_spp(&excl_sol),
        },
        "azel": azels.iter().map(|pair| hexes(pair)).collect::<Vec<_>>(),
        "try_azel": sat_positions.iter()
            .map(|&sat| hexes(&try_azimuth_elevation_rtklib(receiver, sat).unwrap()))
            .collect::<Vec<_>>(),
        "dop_0": hexes(&[dop_0.gdop, dop_0.pdop, dop_0.hdop, dop_0.vdop, dop_0.tdop]),
        "dop_10": hexes(&[dop_10.gdop, dop_10.pdop, dop_10.hdop, dop_10.vdop, dop_10.tdop]),
        "ocean_tide_m": hexes(&ocean_disp),
        "arg2_m": hexes(&arg2),
        "arg2_range": {
            "tiny_horizontal": west,
            "subnormal_horizontal": subnormal,
            "extreme_radius": extreme,
            "hardisp_extreme_radius": hardisp_extreme,
            "south": south,
            "mixed_south": mixed_south,
            "mixed_cancellation": mixed_cancellation,
            "west_cancellation": cancellation,
            "up_cancellation": up_cancellation,
            "unrepresentable": unrepresentable,
        },
        "klobuchar_position": hexes(&default_solution.position.as_array()),
        "klobuchar_clock": hex(default_solution.rx_clock_s),
        "galileo": hexes(&[gal.ai0, gal.ai1, gal.ai2]),
        "galileo_position": hexes(&gal_solution.position.as_array()),
        "galileo_clock": hex(gal_solution.rx_clock_s),
        "galileo_msm_pseudorange_m": hex(msm_pseudorange),
        "default_ocean_m": hexes(&ocean),
        "checked_dop": hexes(&[checked.gdop, checked.pdop, checked.hdop, checked.vdop, checked.tdop]),
    })
}

fn galileo_msm_pseudorange(nav: &BroadcastEphemeris) -> f64 {
    use sidereon_core::positioning::{spp_inputs_from_rtcm_msm, RinexSppOptions};
    use sidereon_core::rinex::observations::ObsEpochTime;
    use sidereon_core::rtcm::{MsmHeader, MsmKind, MsmMessage, MsmSatellite, MsmSignal};

    let message = MsmMessage {
        message_number: 1094,
        system: GnssSystem::Galileo,
        kind: MsmKind::Msm4,
        header: MsmHeader {
            reference_station_id: 17,
            epoch_time: 345_600_000,
            multiple_message: false,
            iods: 0,
            reserved: 0,
            clock_steering: 0,
            external_clock: 0,
            divergence_free_smoothing: false,
            smoothing_interval: 0,
        },
        signal_mask: 1 << 30,
        satellites: vec![MsmSatellite {
            id: 1,
            rough_range_ms: Some(70),
            rough_range_mod1: 512,
            extended_info: None,
            rough_phase_range_rate_m_s: None,
        }],
        signals: vec![MsmSignal {
            satellite_id: 1,
            signal_id: 2,
            fine_pseudorange: Some(10),
            fine_phase_range: Some(20),
            lock_time_indicator: Some(3),
            half_cycle_ambiguity: Some(false),
            cnr: Some(40),
            fine_phase_range_rate: None,
        }],
        trailing_bits: vec![],
    };
    let options = RinexSppOptions::new(SignalPolicy::default_for(3.05).unwrap());
    let epoch = ObsEpochTime {
        year: 2020,
        month: 6,
        day: 25,
        hour: 0,
        minute: 0,
        second: 0.0,
    };
    let inputs = spp_inputs_from_rtcm_msm(&[message], nav, &options, |_, _| {
        Some((646_315_200.0, epoch))
    })
    .unwrap();
    inputs[0].inputs.observations[0].pseudorange_m
}

fn geodesic_section() -> Value {
    use sidereon_core::geodesic::{geodesic_direct_detailed, geodesic_inverse_detailed};

    let d = geodesic_direct_detailed(37.5, 179.75, 73.0, 2_345_678.0).unwrap();
    let i = geodesic_inverse_detailed(-41.32, 174.81, 40.96, -5.50).unwrap();
    json!({
        "direct": hexes(&[d.lat2_deg, d.lon2_deg, d.azi2_deg, d.s12_m, d.a12_deg, d.m12_m, d.scale12, d.scale21]),
        "inverse": hexes(&[i.s12_m, i.azi1_deg, i.azi2_deg, i.a12_deg, i.m12_m, i.scale12, i.scale21]),
    })
}

fn time_section() -> Value {
    use sidereon_core::astro::time::scales::{tai_to_utc_jd, try_find_leap_seconds, utc_to_tai_jd};

    let dates = [
        [2_436_934.5, 0.125],
        [0.999_995, 2_457_753.5],
        [2_400_000.5, 58_000.25],
    ];
    let cases = dates.map(|utc| {
        let tai = utc_to_tai_jd(utc).unwrap();
        json!({
            "utc": hexes(&utc),
            "tai": hexes(&tai),
            "inverse": hexes(&tai_to_utc_jd(tai).unwrap()),
            "offset": hex(try_find_leap_seconds(utc[0] + utc[1]).unwrap()),
        })
    });
    json!({"dates": cases})
}

fn ppp_section() -> Value {
    let mut state = [3.25, -1.5, 0.0];
    let mut covariance = [4.0, 0.5, 0.0, 0.5, 2.0, 0.0, 0.0, 0.0, 7.0];
    sidereon_core::precise_positioning::ppp_filter_update(
        &mut state,
        &mut covariance,
        &[1.0, 0.25, 2.0, -0.75, 1.0, 3.0],
        &[0.75, -1.25],
        &[0.1, 0.02, 0.02, 0.2],
    )
    .unwrap();
    json!({"state": hexes(&state), "covariance": hexes(&covariance)})
}

fn relpos_section() -> Value {
    use sidereon_core::rtk_filter::{
        rtklib_satellite_number, rtklib_satellite_system, RelposAmbiguityMode, RelposEpoch,
        RelposGlonassAmbiguityMode, RelposObservation, RelposOptions, RelposReceiver,
        RelposRoverFix, RtklibRelpos, RTKLIB_MAXSAT,
    };
    let mut options = RelposOptions::default();
    options.dynamics = false;
    options.frequencies = 1;
    options.systems = vec![GnssSystem::Gps];
    options.ambiguity_mode = RelposAmbiguityMode::Off;
    options.glonass_ambiguity_mode = RelposGlonassAmbiguityMode::Off;
    options.base_ecef_m = [6_378_137.0, 0.0, 0.0];
    let base = options.base_ecef_m;
    let mut filter = RtklibRelpos::new(options).unwrap();
    let time = RtklibEpoch::new(646_272_000, 0.25).unwrap();
    let positions = [
        [26_000_000.0, 1_500_000.0, 500_000.0],
        [19_000_000.0, 16_000_000.0, -6_000_000.0],
        [17_000_000.0, -12_000_000.0, 17_000_000.0],
        [16_000_000.0, -16_000_000.0, -14_000_000.0],
        [18_000_000.0, 9_000_000.0, 17_000_000.0],
    ];
    let mut fix = RelposRoverFix::new(true, time, base);
    let mut rows = Vec::new();
    for receiver in [RelposReceiver::Rover, RelposReceiver::Base] {
        for (i, position) in positions.into_iter().enumerate() {
            let mut row = RelposObservation::new(GnssSystem::Gps, i as u16 + 1, receiver, time);
            row.satellite_position_m = position;
            row.satellite_health = 0;
            row.codes[0] = 1;
            row.frequency_hz[0] = 1_575_420_000.0;
            row.pseudorange_m[0] = 21_000_000.0 + i as f64 * 500_000.0;
            row.carrier_phase_cycles[0] = 110_000_000.0 + i as f64 * 2_500_000.0;
            if receiver == RelposReceiver::Rover {
                fix.azimuth_elevation_rad
                    .push(azimuth_elevation_rtklib(base, position));
                row.pseudorange_m[0] += 0.125 * i as f64;
                row.carrier_phase_cycles[0] += 0.625 * i as f64;
            }
            rows.push(row);
        }
    }
    let mut epoch = RelposEpoch::new(rows, fix);
    assert!(filter.update(&epoch).unwrap());
    let sparse = |v: &[f64]| {
        v.iter()
            .enumerate()
            .filter(|(_, x)| x.to_bits() != 0)
            .map(|(i, x)| (i.to_string(), hex(*x)))
            .collect::<serde_json::Map<_, _>>()
    };
    let satellites = (1..=RTKLIB_MAXSAT)
        .map(|sat| {
            let (system, prn) = rtklib_satellite_system(sat).unwrap();
            assert_eq!(rtklib_satellite_number(system, prn), Some(sat));
            json!({"system": format!("{system:?}"), "prn": prn})
        })
        .collect::<Vec<_>>();
    let mut result = json!({
        "satellite_ids": satellites,
        "positions": positions,
        "state": sparse(filter.state()),
        "covariance": sparse(filter.covariance()),
        "fixed_state": hexes(filter.fixed_state()),
        "fixed_covariance": hexes(filter.fixed_covariance()),
        "position": hexes(&filter.position_ecef_m()),
        "valid": (1..=RTKLIB_MAXSAT).filter(|&sat| filter.valid_satellite(sat, 0)).collect::<Vec<_>>(),
        "status": filter.status().rtklib_code(),
        "satellites": filter.satellites(),
        "ratio": hex(f64::from(filter.ratio())),
        "fix_count": filter.fix_count(),
        "epochs": filter.relative_epochs(),
    });
    let next = time.checked_add_seconds(30.0).unwrap();
    epoch.rover_fix.time = next;
    for row in &mut epoch.observations {
        row.time = next;
    }
    epoch.observations[0].lli[0] = 1;
    assert!(filter.update(&epoch).unwrap());
    result["next"] = json!({
        "state": sparse(filter.state()),
        "covariance": sparse(filter.covariance()),
        "position": hexes(&filter.position_ecef_m()),
        "status": filter.status().rtklib_code(),
        "epochs": filter.relative_epochs(),
    });
    result
}

fn araim_section() -> Value {
    let receiver = Wgs84Geodetic::new(0.85, 0.15, 100.0).unwrap();
    let unit = |x: f64, y: f64, z: f64| {
        let n = (x * x + y * y + z * z).sqrt();
        LineOfSight::new(x / n, y / n, z / n)
    };
    let rows = vec![
        AraimRow {
            id: "G01".parse().unwrap(),
            line_of_sight: unit(0.6, 0.3, 0.7),
            system: GnssSystem::Gps,
            elevation_rad: 0.7,
        },
        AraimRow {
            id: "G02".parse().unwrap(),
            line_of_sight: unit(-0.5, 0.5, 0.7),
            system: GnssSystem::Gps,
            elevation_rad: 0.65,
        },
        AraimRow {
            id: "G03".parse().unwrap(),
            line_of_sight: unit(0.2, -0.7, 0.68),
            system: GnssSystem::Gps,
            elevation_rad: 0.6,
        },
        AraimRow {
            id: "G04".parse().unwrap(),
            line_of_sight: unit(-0.6, -0.4, 0.68),
            system: GnssSystem::Gps,
            elevation_rad: 0.55,
        },
        AraimRow {
            id: "G05".parse().unwrap(),
            line_of_sight: unit(0.1, 0.1, 0.99),
            system: GnssSystem::Gps,
            elevation_rad: 1.2,
        },
        AraimRow {
            id: "E01".parse().unwrap(),
            line_of_sight: unit(0.7, -0.2, 0.68),
            system: GnssSystem::Galileo,
            elevation_rad: 0.72,
        },
        AraimRow {
            id: "E02".parse().unwrap(),
            line_of_sight: unit(-0.3, 0.7, 0.65),
            system: GnssSystem::Galileo,
            elevation_rad: 0.62,
        },
        AraimRow {
            id: "E03".parse().unwrap(),
            line_of_sight: unit(-0.7, -0.1, 0.7),
            system: GnssSystem::Galileo,
            elevation_rad: 0.68,
        },
        AraimRow {
            id: "E04".parse().unwrap(),
            line_of_sight: unit(0.2, 0.65, 0.73),
            system: GnssSystem::Galileo,
            elevation_rad: 0.75,
        },
        AraimRow {
            id: "E05".parse().unwrap(),
            line_of_sight: unit(-0.1, -0.7, 0.7),
            system: GnssSystem::Galileo,
            elevation_rad: 0.66,
        },
    ];
    let geometry = AraimGeometry {
        rows,
        receiver,
        clock_systems: vec![GnssSystem::Gps, GnssSystem::Galileo],
        ut1_degraded: None,
    };
    let ism = Ism {
        constellations: vec![
            ConstellationIsm {
                system: GnssSystem::Gps,
                p_const: 1.0e-4,
                default_sat: SatelliteIsmModel {
                    sigma_ura_m: 1.0,
                    sigma_ure_m: 0.5,
                    effective_sigma_int_m: Some(1.0),
                    effective_sigma_acc_m: Some(0.5),
                    b_nom_m: 0.75,
                    p_sat: 1.0e-5,
                },
            },
            ConstellationIsm {
                system: GnssSystem::Galileo,
                p_const: 1.0e-4,
                default_sat: SatelliteIsmModel {
                    sigma_ura_m: 1.0,
                    sigma_ure_m: 0.5,
                    effective_sigma_int_m: Some(1.0),
                    effective_sigma_acc_m: Some(0.5),
                    b_nom_m: 0.75,
                    p_sat: 1.0e-5,
                },
            },
        ],
        satellites: Vec::new(),
    };
    let allocation = IntegrityAllocation {
        phmi_total: 1.0e-7,
        phmi_vert: 9.8e-8,
        phmi_hor: 2.0e-9,
        pfa_vert: 3.9e-6,
        pfa_hor: 9.0e-8,
        p_threshold_unmonitored: 8.0e-8,
        max_fault_order: 2,
        p_emt: 1.0e-5,
    };
    let status_label = |status: FaultModeStatus| match status {
        FaultModeStatus::Monitored => "monitored",
        FaultModeStatus::Unmonitorable => "unmonitorable",
        FaultModeStatus::RemovedInAllocation => "removed_in_allocation",
        _ => unreachable!(),
    };
    let run = |alg: AraimAlgorithm, allocation: &IntegrityAllocation| {
        let detailed = araim_detailed(&geometry, &ism, allocation, alg).unwrap();
        let simple = araim_with_algorithm(&geometry, &ism, allocation, alg).unwrap();
        assert_eq!(detailed.result, simple);
        json!({
            "hpl_m": hex(detailed.result.hpl_m),
            "vpl_m": hex(detailed.result.vpl_m),
            "emt_m": hex(detailed.result.emt_m),
            "p_unmonitored": hex(detailed.result.p_unmonitored),
            "available": detailed.result.available,
            "mode_statuses": detailed.mode_statuses.iter().copied().map(status_label).collect::<Vec<_>>(),
        })
    };
    // 5-satellite single-constellation geometry with max_fault_order=2 has unmonitorable dual-fault modes.
    let small_geometry = AraimGeometry {
        rows: geometry.rows[..5].to_vec(),
        receiver,
        clock_systems: vec![GnssSystem::Gps],
        ut1_degraded: None,
    };
    let small_ism = Ism {
        constellations: vec![ism.constellations[0]],
        satellites: Vec::new(),
    };
    let small_alloc = IntegrityAllocation {
        phmi_total: 1.0e-4,
        phmi_vert: 9.0e-5,
        phmi_hor: 1.0e-5,
        pfa_vert: 3.9e-6,
        pfa_hor: 9.0e-8,
        p_threshold_unmonitored: 1.0e-12,
        max_fault_order: 2,
        p_emt: 1.0e-5,
    };
    let small_detailed = araim_detailed(
        &small_geometry,
        &small_ism,
        &small_alloc,
        AraimAlgorithm::Conservative,
    )
    .unwrap();
    let order_one = IntegrityAllocation {
        max_fault_order: 1,
        p_threshold_unmonitored: 1.0e-9,
        ..allocation
    };
    json!({
        "conservative": run(AraimAlgorithm::Conservative, &allocation),
        "add_first_pass": run(AraimAlgorithm::AddFirstPass, &allocation),
        "maast_automatic": run(AraimAlgorithm::MaastAutomatic, &order_one),
        "conservative_order_one": run(AraimAlgorithm::Conservative, &order_one),
        "small_statuses": small_detailed.mode_statuses.iter().copied().map(status_label).collect::<Vec<_>>(),
    })
}

fn chi2_section() -> Value {
    json!({
        "inv_acc_095_4": hex(chi2_inv_accurate(0.95, 4).unwrap()),
        "isf_acc_005_4": hex(chi2_isf_accurate(0.05, 4).unwrap()),
        "inv_ceph_095_4": hex(chi2_inv_cephes(0.95, 4).unwrap()),
        "isf_ceph_005_4": hex(chi2_isf_cephes(0.05, 4).unwrap()),
        "isf_acc_tail": hex(chi2_isf_accurate(1.0e-300, 5).unwrap()),
        "isf_ceph_tail": hex(chi2_isf_cephes(1.0e-300, 5).unwrap()),
        "inv_acc_tail": hex(chi2_inv_accurate(1.0e-300, 5).unwrap()),
        "inv_ceph_tail": hex(chi2_inv_cephes(1.0e-300, 5).unwrap()),
    })
}

fn attitude_section() -> Value {
    let gravity = ZonalHarmonics::earth();
    let turn_orbit = EcksteinHechlerPropagator::from_mean_elements_with_terms(
        0.0,
        CircularElements {
            a_km: 26560.0,
            ex: 0.0,
            ey: 0.0,
            i_rad: 0.409,
            raan_rad: 0.0,
            mean_latitude_argument_rad: 4.9,
        },
        &gravity,
        EcksteinHechlerTerms::Orekit,
    )
    .unwrap();
    let traj = OrbitAttitudeTrajectory::from_eckstein_hechler(&turn_orbit);
    let gps_iir = GnssAttitudeLaw::for_block(
        sidereon_core::astro::attitude::gnss::GnssBlock::GpsIIR,
        None,
    )
    .unwrap();
    let galileo_rate = GnssAttitudeLaw::GalileoIovYawRate {
        yaw_rate_rad_s: 0.002,
    };

    let format_eval = |e: sidereon_core::astro::attitude::gnss::GnssAttitudeEvaluation| {
        json!({
            "mode": e.mode as u32,
            "dyb": e.dyb.map(|axes| [hexes(&axes.d), hexes(&axes.y), hexes(&axes.b)]),
            "yaw_rad": hex(e.yaw_rad),
            "nominal_yaw_rad": e.nominal_yaw_rad.map(hex),
            "beta_rad": hex(e.beta_rad),
            "orbit_angle_rad": e.orbit_angle_rad.map(hex),
            "body_x": hexes(&e.body_x),
            "body_y": hexes(&e.body_y),
            "body_z": hexes(&e.body_z),
        })
    };

    let geo = gnss_attitude_with_turn_timing(&gps_iir, &traj, 0.0, TurnTiming::Geometric).unwrap();
    let single =
        gnss_attitude_with_turn_timing(&gps_iir, &traj, 0.0, TurnTiming::OrekitSingleEpoch)
            .unwrap();
    let gal_eval =
        gnss_attitude_with_turn_timing(&galileo_rate, &traj, 0.0, TurnTiming::OrekitSingleEpoch)
            .unwrap();

    // Sequential OrekitGnssAttitudeProvider calls across a noon turn and past exit.
    let seq_epochs = [-600.0, 0.0, 400.0, 800.0];
    let mut provider = OrekitGnssAttitudeProvider::new(gps_iir);
    let seq_reused: Vec<Value> = seq_epochs
        .iter()
        .map(|&t| format_eval(provider.attitude(&traj, t).unwrap()))
        .collect();
    let seq_single: Vec<Value> = seq_epochs
        .iter()
        .map(|&t| {
            format_eval(
                gnss_attitude_with_turn_timing(&gps_iir, &traj, t, TurnTiming::OrekitSingleEpoch)
                    .unwrap(),
            )
        })
        .collect();

    // Dense-output two-body orbit with satellite position collinear with Sun at t = 0,
    // so nominal_yaw_rad and dyb are None under Orekit timing while OrbitNormal succeeds.
    let sun0 = sun_moon_gcrs_at_tdb_seconds(0.0).unwrap().sun;
    let r0_km = sun0.map(|v| (v / 1000.0) * 2.0_f64.powi(-13));
    let v0_km_s = [-r0_km[1] * 1.0e-4, r0_km[0] * 1.0e-4, 0.0];
    let mut dense_opts = IntegratorOptions::default();
    dense_opts.method = Some(IntegrationMethod::DormandPrince54);
    dense_opts.dense_output = true;
    let radial_dense = StatePropagator::new(
        0.0,
        r0_km,
        v0_km_s,
        ForceModelKind::two_body(),
        IntegratorKind::Dp54,
    )
    .with_options(dense_opts)
    .propagate_to(300.0)
    .unwrap()
    .dense
    .unwrap();
    let radial_traj = OrbitAttitudeTrajectory::from_dense_output(&radial_dense);
    let radial_eval = gnss_attitude_with_turn_timing(
        &GnssAttitudeLaw::OrbitNormal,
        &radial_traj,
        0.0,
        TurnTiming::OrekitSingleEpoch,
    )
    .unwrap();
    assert!(radial_eval.nominal_yaw_rad.is_none());
    assert!(radial_eval.dyb.is_none());

    json!({
        "constants": hexes(&[GALILEO_IOV_BETA_X_RAD, GPS_III_BETA_X_RAD, GPS_IIF_DEFAULT_YAW_RATE_RAD_S, GPS_SHADOW_LIMIT_RAD]),
        "iia_rates": hexes(&[1, 2, 5, 18, 19, 26].map(|prn| gps_iia_default_yaw_rate_rad_s(prn).unwrap())),
        "geometric": format_eval(geo),
        "orekit_single": format_eval(single),
        "galileo_iov_yaw_rate": format_eval(gal_eval),
        "seq_epochs": hexes(&seq_epochs),
        "seq_reused": seq_reused,
        "seq_single": seq_single,
        "radial_sun_r0_km": hexes(&r0_km),
        "radial_sun_v0_km_s": hexes(&v0_km_s),
        "radial_sun_eval": format_eval(radial_eval),
    })
}

fn eclipse_srp_section() -> Value {
    let sun = [149_597_870_700.0, 0.0, 0.0];
    let sat_umbra = [-7_000_000.0, 0.0, 0.0];
    let sat_penumbra = [-10_000_000.0, 6_410_000.0, 0.0];
    let sat_sunlit = [7_000_000.0, 0.0, 0.0];
    let moon_eclipse = [384_400_000.0, 0.0, 0.0];
    let sat_lunar = [380_000_000.0, 1_500_000.0, 0.0];
    let moon_overlap = [-7_000_000.0 + 384_400_000.0, 6_410_000.0, 0.0];

    let srp_moon = SolarRadiationPressure::with_pressure_and_spacecraft(
        1.25,
        15.0,
        1200.0,
        4.56e-6,
        149_597_870_700.0,
    )
    .unwrap();
    let srp_no_moon = srp_moon.with_moon_eclipse(false);

    let acc_moon = srp_moon
        .acceleration_with_orekit_eclipse_m(sat_penumbra.into(), sun.into(), moon_overlap.into())
        .unwrap();
    let acc_no_moon = srp_no_moon
        .acceleration_with_orekit_eclipse_m(sat_penumbra.into(), sun.into(), moon_overlap.into())
        .unwrap();

    json!({
        "earth_umbra_sph": hex(orekit_earth_lighting_ratio_m(sat_umbra, sun, EarthShadowModel::Spherical).unwrap()),
        "earth_penumbra_wgs84": hex(orekit_earth_lighting_ratio_m(sat_penumbra, sun, EarthShadowModel::Wgs84Oblate).unwrap()),
        "earth_sunlit_sph": hex(orekit_earth_lighting_ratio_m(sat_sunlit, sun, EarthShadowModel::Spherical).unwrap()),
        "moon_partial": hex(orekit_moon_lighting_ratio_m(sat_lunar, sun, moon_eclipse).unwrap()),
        "earth_moon_lighting": hex(orekit_earth_moon_lighting_ratio_m(sat_penumbra, sun, moon_overlap, EarthShadowModel::Wgs84Oblate).unwrap()),
        "earth_moon_shadow": hex(orekit_earth_moon_shadow_fraction_m(sat_penumbra, sun, moon_overlap, EarthShadowModel::Wgs84Oblate).unwrap()),
        "srp_acc_moon": hexes(&[acc_moon.x, acc_moon.y, acc_moon.z]),
        "srp_acc_no_moon": hexes(&[acc_no_moon.x, acc_no_moon.y, acc_no_moon.z]),
    })
}

fn frames_section() -> Value {
    let ts = TimeScales::from_utc(2020, 6, 24, 12, 0, 0.0).unwrap();
    let vec = [7000.0, -1200.0, 3400.0];
    let to_mod = gcrs_to_mean_of_date_vector(vec, &ts).unwrap();
    let back_gcrs = mean_of_date_to_gcrs_vector(to_mod, &ts).unwrap();

    let station = GeodeticStationKm {
        latitude_deg: 51.4769,
        longitude_deg: -0.0005,
        altitude_km: 0.05,
    };
    let (az, el, rng) = itrs_to_topocentric_skyfield([4200.0, 1200.0, 5100.0], &station).unwrap();
    let doppler_time = TimeScales::from_utc(2020, 6, 24, 0, 0, 0.0).unwrap();
    let pos = [7000.0, -1210.0, 1300.0];
    let vel = [0.2, 7.2, 1.0];
    let (rate, ratio) = range_rate_and_ratio(pos, vel, 51.5, -0.1, 0.08, &doppler_time).unwrap();
    let shift = doppler_shift(pos, vel, 51.5, -0.1, 0.08, &doppler_time, 1575.42e6).unwrap();

    let rot_new = Iau2006Rotation::new(
        [2_459_024.5, 0.5],
        [2_459_024.5, 0.499_998],
        [1.0e-6, 1.5e-6],
    )
    .unwrap();
    let before = Iers2010EopSample {
        mjd_utc: 59_024,
        xp_arcsec: 0.12,
        yp_arcsec: 0.34,
        ut1_minus_utc_s: -0.21,
        lod_s: 0.0005,
        dx_arcsec: 0.0,
        dy_arcsec: 0.0,
        pole_rates_rad_s: None,
    };
    let after = Iers2010EopSample {
        mjd_utc: 59_025,
        xp_arcsec: 0.13,
        yp_arcsec: 0.35,
        ut1_minus_utc_s: -0.211,
        lod_s: 0.0005,
        dx_arcsec: 0.0,
        dy_arcsec: 0.0,
        pole_rates_rad_s: None,
    };
    let rot_utc = Iau2006Rotation::from_utc([2_459_024.5, 0.5], before, after).unwrap();
    let rot_upper = Iau2006Rotation::from_utc([2_459_025.5, 0.0], before, after).unwrap();
    let pre72_lo = Iers2010EopSample {
        mjd_utc: 38_761,
        xp_arcsec: 0.05,
        yp_arcsec: 0.15,
        ut1_minus_utc_s: 0.01,
        lod_s: 0.0,
        dx_arcsec: 0.0,
        dy_arcsec: 0.0,
        pole_rates_rad_s: None,
    };
    let pre72_hi = Iers2010EopSample {
        mjd_utc: 38_762,
        xp_arcsec: 0.06,
        yp_arcsec: 0.16,
        ut1_minus_utc_s: 0.008,
        lod_s: 0.0,
        dx_arcsec: 0.0,
        dy_arcsec: 0.0,
        pole_rates_rad_s: None,
    };
    let rot_pre72 = Iau2006Rotation::from_utc([2_438_761.5, 0.25], pre72_lo, pre72_hi).unwrap();

    let eop = Iers2010EarthOrientationProvider::new(vec![before, after]).unwrap();
    let orient = eop.orientation_at_utc_mjd(59_024, 43_200.0).unwrap();
    let gcrf_pos = orient
        .itrf_to_gcrf_position_m([4_500_000.0, 500_000.0, 4_500_000.0])
        .unwrap();

    json!({
        "gcrs_to_mod": hexes(&to_mod),
        "mod_to_gcrs": hexes(&back_gcrs),
        "topocentric_skyfield": hexes(&[az, el, rng]),
        "doppler_range_rate": hexes(&[rate, ratio]),
        "doppler_shift": hexes(&[shift.range_rate_km_s, shift.doppler_hz, shift.doppler_ratio]),
        "iau_new": {
            "gcrs_to_cirs": rows3(*rot_new.gcrs_to_cirs_matrix()),
            "cirs_to_itrs": rows3(*rot_new.cirs_to_itrs_matrix()),
            "to_itrs": hexes(&rot_new.to_itrs(vec)),
            "to_gcrs": hexes(&rot_new.to_gcrs(vec)),
        },
        "iau_utc_to_itrs": hexes(&rot_utc.to_itrs(vec)),
        "iau_upper_to_gcrs": hexes(&rot_upper.to_gcrs(vec)),
        "iau_pre72_to_itrs": hexes(&rot_pre72.to_itrs(vec)),
        "itrf_to_gcrf_position_m": hexes(&gcrf_pos),
        "itrf_to_gcrf_tdb_position_m": hexes(&eop.orientation_at_tdb_seconds(646_272_000.25)
            .unwrap().itrf_to_gcrf_position_m([4_500_000.0, 500_000.0, 4_500_000.0]).unwrap()),
        "itrf_to_gcrf_polar_motion_position_m": hexes(&sidereon_core::astro::frames::EarthOrientation::from_time_scales_with_polar_motion(
            &ts, sidereon_core::astro::frames::transforms::PolarMotion::from_arcseconds(0.12, 0.34).unwrap()
        ).unwrap().itrf_to_gcrf_position_m([4_500_000.0, 500_000.0, 4_500_000.0]).unwrap()),
    })
}

fn ssr_vtec_section() -> Value {
    let vtec = SsrVtecMessage {
        message_number: 4076,
        igs_ssr_version: Some(1),
        epoch_time_s: 100_000,
        update_interval: 3,
        multiple_message: false,
        iod_ssr: 4,
        provider_id: 7,
        solution_id: 2,
        quality_indicator: 123,
        layers: vec![SsrVtecLayer {
            height: 45,
            degree: 1,
            order: 1,
            cosine: vec![100, 200, 0],
            sine: vec![0],
        }],
        trailing_bits: vec![],
    };
    let result = vtec
        .evaluate(
            [0.0, 0.0, 6_370_000.0],
            [0.0, 0.0, 26_000_000.0],
            f64::from(vtec.epoch_time_s % 86_400),
            1.0e9,
        )
        .unwrap();
    let layer = &result.layers[0];
    json!({
        "result": hexes(&[result.stec_tecu, result.pseudorange_delay_m, result.phase_range_advance_m]),
        "layer": hexes(&[layer.pierce_latitude_rad, layer.pierce_longitude_rad, layer.sun_fixed_longitude_rad,
            layer.vtec_tecu, layer.mapping_factor, layer.stec_tecu]),
    })
}

fn rtcm_glonass_section() -> Value {
    use sidereon_core::rtcm::{encode_frame, GlonassEphemeris};

    let ephemeris = GlonassEphemeris {
        satellite_id: 5,
        frequency_channel: 4,
        almanac_health: true,
        almanac_health_availability: true,
        p1: 2,
        t_k: (3 << 7) | (5 << 1) | 1,
        b_n_msb: true,
        p2: true,
        t_b: 12,
        xn_dot: 0,
        xn: 1_000_000,
        xn_dot_dot: -3,
        yn_dot: 2_000,
        yn: -2_000_000,
        yn_dot_dot: 4,
        zn_dot: -3_000,
        zn: 3_000_000,
        zn_dot_dot: -5,
        p3: true,
        gamma_n: -100,
        m_p: 2,
        m_l_n_third: true,
        tau_n: -10_000,
        delta_tau_n: -6,
        e_n: 17,
        m_p4: true,
        m_f_t: 9,
        m_n_t: 700,
        m_m: 2,
        additional_data_available: false,
        n_a: 0,
        tau_c: 0,
        m_n4: 0,
        m_tau_gps: 0,
        m_l_n_fifth: false,
        reserved: 0,
        negative_zero: GlonassEphemeris::NEGATIVE_ZERO_XN_DOT,
        trailing_bits: vec![],
    };
    let frame = encode_frame(&ephemeris.encode().unwrap()).unwrap();
    let mut detached = ephemeris.clone();
    detached.negative_zero = 0;
    let record = |eph: &GlonassEphemeris, reception| {
        let r = eph.to_broadcast_record(reception).unwrap();
        json!({
            "satellite_id": r.satellite_id.to_string(),
            "channel": r.freq_channel,
            "stated_channel": r.stated_freq_channel,
            "position_m": hexes(&r.pos_m),
            "velocity_m_s": hexes(&r.vel_m_s),
            "acceleration_m_s2": hexes(&r.acc_m_s2),
            "epochs_and_clock": hexes(&[r.toe_utc_j2000_s, r.epoch_utc_j2000_s,
                r.message_frame_time_s.unwrap(), r.clk_bias, r.gamma_n]),
            "status": hexes(&[r.sv_health, r.age_days.unwrap(), r.status_flags.unwrap(),
                r.l1_l2_group_delay_field_s.unwrap(), r.urai.unwrap(), r.health_flags.unwrap()]),
        })
    };
    let cases = [646_315_217.75, 646_315_218.25].map(|reception| {
        json!({
            "reception_gpst_j2000_s": hex(reception),
            "frame_record": record(&ephemeris, reception),
            "detached_record": record(&detached, reception),
        })
    });
    json!({"frame": frame, "cases": cases})
}

fn analytic_gravity_scoring_section(fixtures: &Path) -> Value {
    let gravity = ZonalHarmonics::earth();
    let mean_kep = KeplerianElements {
        a_km: 7000.0,
        e: 0.03,
        i_rad: 0.7,
        arg_perigee_rad: 0.2,
        raan_rad: 0.3,
        mean_anomaly_rad: 0.4,
    };
    let prop_from_mean = BrouwerLyddanePropagator::from_mean_elements_with_orekit_terms(
        0.0, mean_kep, &gravity, 1e-17,
    )
    .unwrap();
    let s0 = prop_from_mean.propagate(0.0).unwrap();
    let s600 = prop_from_mean.propagate(600.0).unwrap();
    let prop_from_state = BrouwerLyddanePropagator::new_with_orekit_terms(
        &s0,
        &gravity,
        1e-17,
        MeanConversionOptions::BROUWER_LYDDANE_DEFAULT,
    )
    .unwrap();
    let mean_conv = brouwer_lyddane_mean_elements_with_orekit_terms(
        &s0,
        &gravity,
        MeanConversionOptions::BROUWER_LYDDANE_DEFAULT,
    )
    .unwrap();
    let osc_conv =
        brouwer_lyddane_osculating_elements_with_orekit_terms(&mean_kep, &gravity).unwrap();

    let gfc = "\
begin_of_head ================================================
product_type               gravity_field
modelname                  TEST_SI
earth_gravity_constant     3.9860044150e+14
radius                     6.3781363000e+06
max_degree                 2
errors                     no
norm                       fully_normalized
tide_system                tide_free
end_of_head ==================================================
gfc 0 0 1.0 0.0
gfc 1 0 0.0 0.0
gfc 1 1 0.0 0.0
gfc 2 0 -4.84165371736e-04 0.0
gfc 2 1 0.0 0.0
gfc 2 2 2.43914352398e-06 -1.40016683654e-06
";
    let field = IcgemGravityField::parse(gfc).unwrap();
    let shg = field.gravity(2, 2).unwrap();
    let (pot_si, acc_si) = shg
        .body_fixed_perturbation_at_si([6_800_000.0, 1_200_000.0, 2_100_000.0], 0.0)
        .unwrap();

    let tnw = tnw_components(
        [1.5, -2.25, 0.75],
        [15_000_000.0, 20_000_000.0, 5_000_000.0],
        [-2_200.0, 1_900.0, 2_400.0],
    )
    .unwrap();

    let reference = Sp3::parse(
        &std::fs::read(fixtures.join("sp3/IGS0OPSFIN_20261200945_02H30M_15M_ORB.SP3")).unwrap(),
    )
    .unwrap();
    let sat: GnssSatelliteId = "G01".parse().unwrap();
    let origin = Instant::from_nanos(
        TimeScale::Gpst,
        (j2000_seconds(2026, 4, 30, 9, 45, 0.0) as i128) * 1_000_000_000,
    );
    let traj_samples: Vec<_> = (0..reference.epoch_count())
        .map(|idx| {
            let st = reference.state(sat, idx).unwrap();
            let pos = st.position.as_array();
            TrajectorySample {
                satellite: sat,
                epoch: reference.epochs[idx],
                position_ecef_m: [pos[0] + 1.0, pos[1] - 0.5, pos[2] + 0.25],
                clock_s: st.clock_s,
            }
        })
        .collect();
    let source = OrbitTrajectory::new(
        reference.header.coordinate_system.clone(),
        origin,
        traj_samples,
    )
    .unwrap();
    let eop = Iers2010EarthOrientationProvider::new(vec![
        Iers2010EopSample {
            mjd_utc: 61_159,
            xp_arcsec: 0.13,
            yp_arcsec: 0.32,
            ut1_minus_utc_s: 0.085,
            lod_s: 0.001,
            dx_arcsec: 0.00012,
            dy_arcsec: -0.00021,
            pole_rates_rad_s: None,
        },
        Iers2010EopSample {
            mjd_utc: 61_161,
            xp_arcsec: 0.14,
            yp_arcsec: 0.33,
            ut1_minus_utc_s: 0.083,
            lod_s: 0.002,
            dx_arcsec: 0.00015,
            dy_arcsec: -0.00024,
            pole_rates_rad_s: None,
        },
    ])
    .unwrap();
    let options_inertial = OrbitScoreOptions::new(vec![-1.0, 9000.0]);
    let default_inertial = score_orbit(&source, &reference, &[sat], &options_inertial).unwrap();
    let hermite_inertial =
        score_orbit_with_earth_orientation(&source, &reference, &[sat], &options_inertial, &eop)
            .unwrap();
    let mut options_ef = OrbitScoreOptions::new(vec![-1.0, 9000.0]);
    options_ef.triad = TriadVelocity::EarthFixed;
    let finite_difference_ef = score_orbit(&source, &reference, &[sat], &options_ef).unwrap();
    let hermite_ef =
        score_orbit_with_hermite_reference(&source, &reference, &[sat], &options_ef, None).unwrap();

    let kep_arr = |k: KeplerianElements| {
        hexes(&[
            k.a_km,
            k.e,
            k.i_rad,
            k.arg_perigee_rad,
            k.raan_rad,
            k.mean_anomaly_rad,
        ])
    };
    json!({
        "bl_orekit": {
            "s0": [hexes(&s0.position_array()), hexes(&s0.velocity_array())],
            "s600": [hexes(&s600.position_array()), hexes(&s600.velocity_array())],
            "from_state_mean": kep_arr(prop_from_state.mean_elements()),
            "mean_iterations": mean_conv.iterations,
            "mean_elements": kep_arr(mean_conv.elements),
            "osc_elements": kep_arr(osc_conv),
        },
        "gravity_si": {
            "potential": hex(pot_si),
            "acceleration": hexes(&acc_si),
        },
        "tnw": hexes(&tnw),
        "default_inertial_bin": {
            "radial_rms": hex(default_inertial.per_satellite[0].bins[0].radial.unwrap().rms_m),
            "transverse_rms": hex(default_inertial.per_satellite[0].bins[0].transverse.unwrap().rms_m),
            "normal_rms": hex(default_inertial.per_satellite[0].bins[0].normal.unwrap().rms_m),
            "rms_3d": hex(default_inertial.per_satellite[0].bins[0].orbit_3d.unwrap().rms_m),
        },
        "hermite_inertial_bin": {
            "radial_rms": hex(hermite_inertial.per_satellite[0].bins[0].radial.unwrap().rms_m),
            "transverse_rms": hex(hermite_inertial.per_satellite[0].bins[0].transverse.unwrap().rms_m),
            "normal_rms": hex(hermite_inertial.per_satellite[0].bins[0].normal.unwrap().rms_m),
            "rms_3d": hex(hermite_inertial.per_satellite[0].bins[0].orbit_3d.unwrap().rms_m),
        },
        "finite_difference_ef_bin": {
            "radial_rms": hex(finite_difference_ef.per_satellite[0].bins[0].radial.unwrap().rms_m),
            "transverse_rms": hex(finite_difference_ef.per_satellite[0].bins[0].transverse.unwrap().rms_m),
            "normal_rms": hex(finite_difference_ef.per_satellite[0].bins[0].normal.unwrap().rms_m),
        },
        "hermite_ef_bin": {
            "radial_rms": hex(hermite_ef.per_satellite[0].bins[0].radial.unwrap().rms_m),
            "transverse_rms": hex(hermite_ef.per_satellite[0].bins[0].transverse.unwrap().rms_m),
            "normal_rms": hex(hermite_ef.per_satellite[0].bins[0].normal.unwrap().rms_m),
        },
    })
}

fn fits_and_reduced_orbit_section(fixtures: &Path) -> Value {
    let initial = CartesianState::new(0.0, [7000.0, 0.0, 0.0], [0.0, 7.5, 0.5]);
    let mut dp853_opts = IntegratorOptions::default();
    dp853_opts.method = Some(IntegrationMethod::DormandPrince853);
    let prop_dp853 = StatePropagator::new(
        0.0,
        initial.position_array(),
        initial.velocity_array(),
        ForceModelKind::two_body(),
        IntegratorKind::Dp54,
    )
    .with_options(dp853_opts);
    let dp853_state = prop_dp853.propagate_to(300.0).unwrap().final_state;
    let automatic = [IntegratorKind::Dp54, IntegratorKind::Rk4].map(|kind| {
        let state = StatePropagator::new(
            0.0,
            initial.position_array(),
            initial.velocity_array(),
            ForceModelKind::two_body(),
            kind,
        )
        .propagate_to(300.0)
        .unwrap()
        .final_state;
        [
            hexes(&state.position_array()),
            hexes(&state.velocity_array()),
        ]
    });

    let variational = sidereon_core::astro::propagator::propagate_variational(
        initial,
        &[sidereon_core::astro::propagator::VariationalEpoch::from_tdb_seconds(0.0, 300.0)],
        &sidereon_core::astro::propagator::VariationalEquations {
            force: &sidereon_core::astro::forces::TwoBodyGravity { mu: 398_600.441_8 },
            parameters: &[],
            sensitivity_parameters: &[],
        },
        IntegratorKind::Dp54,
        &dp853_opts,
        &Default::default(),
    )
    .unwrap();
    let variational = &variational[0];
    let epoch_seconds = [0, 120, 240, 360, 480];
    let sample_states = prop_dp853.ephemeris(&epoch_seconds.map(f64::from)).unwrap();
    let samples: Vec<_> = sample_states
        .iter()
        .zip(epoch_seconds)
        .map(|(st, sec)| InertialPositionSample {
            epoch: Instant::from_nanos(TimeScale::Tdb, i128::from(sec) * 1_000_000_000),
            position_gcrf_m: st.position_array().map(|v| v * 1000.0),
        })
        .collect();

    let mut qr_opts = NormalizedQrOptions::default();
    qr_opts.position_tolerance_m = Some(1.0e-6);
    let mut fit_opts = OrbitParameterFitOptions::default();
    fit_opts.force_model = ForceModelKind::two_body();
    fit_opts.estimator = OrbitParameterEstimator::NormalizedQr(qr_opts);
    let mut method_fits = serde_json::Map::new();
    for (estimator_key, estimator) in [
        ("normalized_qr", fit_opts.estimator.clone()),
        ("column_scaled", OrbitParameterEstimator::ColumnScaled),
    ] {
        for (method_key, method, integrator) in [
            ("default", None, IntegratorKind::Dp54),
            (
                "automatic",
                Some(IntegrationMethod::Automatic),
                IntegratorKind::Dp54,
            ),
            ("rk4_fallback", None, IntegratorKind::Rk4),
            (
                "explicit_dp54",
                Some(IntegrationMethod::DormandPrince54),
                IntegratorKind::Rk4,
            ),
            (
                "explicit_dp853",
                Some(IntegrationMethod::DormandPrince853),
                IntegratorKind::Rk4,
            ),
        ] {
            let mut options = fit_opts.clone();
            options.estimator = estimator.clone();
            options.integrator = integrator;
            options.integrator_options.method = method;
            let formal = fit_inertial_orbit_parameters_with_formal_covariance(
                &samples,
                "G01".parse().unwrap(),
                None,
                &options,
            )
            .unwrap();
            let fit = &formal.fit;
            method_fits.insert(
                format!("{estimator_key}_{method_key}"),
                json!({
                    "state": [hexes(&fit.initial_state.position_array()), hexes(&fit.initial_state.velocity_array())],
                    "rms": hex(fit.residual_stats.rms_3d_m),
                    "iterations": fit.iterations,
                    "evaluations": formal.evaluations,
                }),
            );
        }
    }
    let formal_fit = fit_inertial_orbit_parameters_with_formal_covariance(
        &samples,
        "G01".parse().unwrap(),
        None,
        &fit_opts,
    )
    .unwrap();
    let formal_cov = formal_fit.formal_covariance.as_ref().unwrap();

    // Zero-DOF arc (2 samples = 6 coordinates, 6 state parameters).
    let zero_dof = fit_inertial_orbit_parameters_with_formal_covariance(
        &samples[..2],
        "G01".parse().unwrap(),
        None,
        &fit_opts,
    )
    .unwrap();
    let zero_dof_cov = zero_dof.formal_covariance.as_ref().unwrap();

    // SP3 ECEF formal covariance fit.
    let sp3 = Sp3::parse(
        &std::fs::read(fixtures.join("sp3/IGS0OPSFIN_20261200945_02H30M_15M_ORB.SP3")).unwrap(),
    )
    .unwrap();
    let eop = Iers2010EarthOrientationProvider::new(vec![
        Iers2010EopSample {
            mjd_utc: 61_159,
            xp_arcsec: 0.0,
            yp_arcsec: 0.0,
            ut1_minus_utc_s: 0.0,
            lod_s: 0.0,
            dx_arcsec: 0.0,
            dy_arcsec: 0.0,
            pole_rates_rad_s: None,
        },
        Iers2010EopSample {
            mjd_utc: 61_161,
            xp_arcsec: 0.0,
            yp_arcsec: 0.0,
            ut1_minus_utc_s: 0.0,
            lod_s: 0.0,
            dx_arcsec: 0.0,
            dy_arcsec: 0.0,
            pole_rates_rad_s: None,
        },
    ])
    .unwrap();
    let mut sp3_opts = OrbitParameterFitOptions::default();
    sp3_opts.force_model = ForceModelKind::two_body();
    let sp3_formal = fit_sp3_ecef_orbit_parameters_with_formal_covariance(
        &sp3,
        "G01".parse().unwrap(),
        &eop,
        None,
        &sp3_opts,
    )
    .unwrap();
    let sp3_cov = sp3_formal.formal_covariance.as_ref().unwrap();

    // Reduced-orbit fit_gcrs_trust_region + position_velocity_gcrs_at_offset.
    let ref_epoch = CalendarEpoch::new(2026, 4, 30, 10, 0, 0.0);
    let truth_elements = Elements {
        model: Model::EccentricSecular,
        epoch: ref_epoch,
        a_m: 26_560_000.0,
        e: 0.01,
        i_rad: 0.96,
        raan_rad: 1.2,
        raan_rate_rad_s: -1.4e-8,
        raan_rate_j2_rad_s: 0.0,
        arg_lat_rad: 0.4,
        mean_motion_rad_s: 1.4585e-4,
        h: 0.006,
        k: 0.008,
        arg_perigee_rad: 0.006_f64.atan2(0.008),
    };
    let offsets = [0.0, 900.0, 1800.0, 2700.0, 3600.0, 4500.0, 5400.0, 6300.0];
    let gcrs_samples: Vec<(f64, [f64; 3])> = offsets
        .iter()
        .map(|&dt| {
            let (pos, _) =
                position_velocity_gcrs_at_offset(&truth_elements, dt, TimeScale::Utc).unwrap();
            (dt, pos)
        })
        .collect();
    let mut perturbed = truth_elements;
    perturbed.a_m += 200.0;
    perturbed.i_rad += 1.0e-5;
    perturbed.h += 1.0e-5;
    let scales = [
        1.0e5, 1.0e-3, 1.0e-3, 1.0e-9, 1.0e-3, 1.0e-3, 1.0e-3, 1.0e-7,
    ];
    let mut trf_opts = SolveOptions::default();
    trf_opts.max_nfev = 200;
    let fitted_gcrs = fit_gcrs_trust_region(
        &gcrs_samples,
        &perturbed,
        TimeScale::Utc,
        &scales,
        &trf_opts,
        &NetlibNumerics,
    )
    .unwrap();
    let (eval_pos, eval_vel) =
        position_velocity_gcrs_at_offset(&fitted_gcrs.elements, 1234.5, TimeScale::Utc).unwrap();

    json!({
        "dp853_state": [hexes(&dp853_state.position_array()), hexes(&dp853_state.velocity_array())],
        "method_fits": method_fits,
        "automatic": automatic,
        "dp853_variational": {
            "position": hexes(&variational.state.position_array()),
            "velocity": hexes(&variational.state.velocity_array()),
            "state_transition": (0..6).map(|i| {
                hexes(&std::array::from_fn::<_, 6, _>(|j| variational.state_transition[(i, j)]))
            }).collect::<Vec<_>>(),
        },
        "inertial_samples": samples.iter().map(|s| hexes(&s.position_gcrf_m)).collect::<Vec<_>>(),
        "inertial_formal": {
            "evaluations": formal_fit.evaluations,
            "matrix": (0..formal_cov.matrix.nrows())
                .map(|r| {
                    Value::Array(
                        (0..formal_cov.matrix.ncols())
                            .map(|c| hex(formal_cov.matrix[(r, c)]))
                            .collect(),
                    )
                })
                .collect::<Vec<_>>(),
            "correlation": (0..formal_cov.correlation.nrows())
                .map(|r| {
                    Value::Array(
                        (0..formal_cov.correlation.ncols())
                            .map(|c| hex(formal_cov.correlation[(r, c)]))
                            .collect(),
                    )
                })
                .collect::<Vec<_>>(),
            "variance_factor": formal_cov.variance_factor.map(hex),
            "degrees_of_freedom": formal_cov.degrees_of_freedom,
            "sigma_x_km": hex(formal_fit.sigma("x_km").unwrap()),
            "corr_x_vx": hex(formal_fit.correlation("x_km", "vx_km_s").unwrap()),
        },
        "zero_dof": {
            "evaluations": zero_dof.evaluations,
            "variance_factor": zero_dof_cov.variance_factor.map(hex),
            "degrees_of_freedom": zero_dof_cov.degrees_of_freedom,
            "sigma_x_km": hex(zero_dof.sigma("x_km").unwrap()),
        },
        "sp3_formal": {
            "evaluations": sp3_formal.evaluations,
            "degrees_of_freedom": sp3_cov.degrees_of_freedom,
            "variance_factor": sp3_cov.variance_factor.map(hex),
            "sigma_x_km": hex(sp3_formal.sigma("x_km").unwrap()),
            "corr_x_y": hex(sp3_formal.correlation("x_km", "y_km").unwrap()),
        },
        "reduced_orbit_gcrs": {
            "samples": gcrs_samples.iter().map(|(_, pos)| hexes(pos)).collect::<Vec<_>>(),
            "seed": hexes(&[perturbed.a_m, perturbed.i_rad, perturbed.h, perturbed.arg_perigee_rad]),
            "fitted": hexes(&[
                fitted_gcrs.elements.a_m,
                fitted_gcrs.elements.i_rad,
                fitted_gcrs.elements.raan_rad,
                fitted_gcrs.elements.raan_rate_rad_s,
                fitted_gcrs.elements.h,
                fitted_gcrs.elements.k,
                fitted_gcrs.elements.arg_lat_rad,
                fitted_gcrs.elements.mean_motion_rad_s,
                fitted_gcrs.stats.rms_m,
                fitted_gcrs.stats.max_m,
            ]),
            "eval_pos_m": hexes(&eval_pos),
            "eval_vel_m_s": hexes(&eval_vel),
        },
    })
}

fn default_models_section(fixtures: &Path) -> Value {
    let sp3 = Sp3::parse(&std::fs::read(fixtures.join("trimmed.sp3")).unwrap()).unwrap();
    let observations = [
        ("G08", 0x4176b8c6fd82e861),
        ("G10", 0x4175aa4fa1a0c21f),
        ("G16", 0x417387abd6052c3b),
        ("G18", 0x4174c288f3bd1166),
        ("G20", 0x417443947bd00bd6),
        ("G21", 0x4173d8405cd09f84),
        ("G26", 0x417425d51967e798),
        ("G27", 0x41745a4b78a81707),
    ]
    .into_iter()
    .map(|(id, range)| Observation {
        satellite_id: id.parse().unwrap(),
        pseudorange_m: f64::from_bits(range),
    })
    .collect();
    let spp = sidereon_core::positioning::solve_with_policy(
        &sp3,
        &SolveInputs {
            observations,
            t_rx_j2000_s: 646_272_000.0,
            t_rx_second_of_day_s: 43_200.0,
            day_of_year: 176.5,
            initial_guess: [4.5e6, 0.5e6, 4.5e6, 0.0],
            corrections: Corrections {
                ionosphere: false,
                troposphere: false,
            },
            klobuchar: KlobucharCoeffs {
                alpha: [0.0; 4],
                beta: [0.0; 4],
            },
            beidou_klobuchar: None,
            galileo_nequick: None,
            sbas_iono: None,
            glonass_channels: BTreeMap::new(),
            met: Default::default(),
            troposphere_model: Default::default(),
            robust: None,
            pseudorange_code: PseudorangeCode::SingleFrequency,
            qzss_clock: Default::default(),
        },
        true,
        sidereon_core::positioning::SolvePolicy::default(),
    )
    .unwrap();

    let reduced_truth = Elements {
        model: Model::CircularSecular,
        epoch: CalendarEpoch::new(2020, 6, 25, 0, 0, 0.0),
        a_m: 26_560_000.0,
        e: 0.0,
        i_rad: 0.96,
        raan_rad: 1.2,
        raan_rate_rad_s: -1.4e-8,
        raan_rate_j2_rad_s: 0.0,
        arg_lat_rad: 0.4,
        mean_motion_rad_s: 1.4585e-4,
        h: 0.0,
        k: 0.0,
        arg_perigee_rad: 0.0,
    };
    let reduced_samples: Vec<_> = (0..12)
        .map(|hour| {
            let epoch = CalendarEpoch::new(2020, 6, 25, hour, 0, 0.0);
            let [x, y, z] = sidereon_core::orbit::position(
                &reduced_truth,
                epoch,
                TimeScale::Utc,
                sidereon_core::orbit::Frame::Ecef,
            )
            .unwrap();
            sidereon_core::orbit::EcefSample::new(epoch, x, y, z)
        })
        .collect();
    let reduced = sidereon_core::orbit::fit(&reduced_samples, TimeScale::Utc).unwrap();
    let elements = reduced.elements;
    let solid_tide = sidereon_core::tides::solid_earth_tide(
        &[4_075_578.385, 931_852.890, 4_801_570.154],
        2009,
        4,
        13,
        0.0,
        &[137_859_926_952.015, 54_228_127_881.435, 23_509_422_341.696],
        &[
            -179_996_231.920_342,
            -312_468_450.131_567,
            -169_288_918.592_160,
        ],
    )
    .unwrap();
    json!({
        "spp": {
            "position": hexes(&spp.position.as_array()),
            "clock": hex(spp.rx_clock_s),
            "residuals": hexes(&spp.residuals_m),
            "iterations": spp.metadata.iterations,
        },
        "reduced": {
            "samples": reduced_samples.iter().map(|row| hexes(&[row.x_m, row.y_m, row.z_m])).collect::<Vec<_>>(),
            "elements": hexes(&[elements.a_m, elements.i_rad, elements.raan_rad, elements.raan_rate_rad_s,
                elements.raan_rate_j2_rad_s, elements.arg_lat_rad, elements.mean_motion_rad_s]),
            "rms": hex(reduced.stats.rms_m),
            "max": hex(reduced.stats.max_m),
        },
        "solid_earth_tide": hexes(&solid_tide),
        "chi_square_inverse": hex(sidereon_core::quality::chi2_inv(0.999, 1).unwrap()),
        "chi_square_inverse_survival": hex(sidereon_core::quality::chi2_isf(1.0e-15, 8).unwrap()),
    })
}

fn time_scale_c_code(scale: TimeScale) -> u32 {
    match scale {
        TimeScale::Utc => 0,
        TimeScale::Tai => 1,
        TimeScale::Tt => 2,
        TimeScale::Tdb => 3,
        TimeScale::Gpst => 4,
        TimeScale::Gst => 5,
        TimeScale::Bdt => 6,
        TimeScale::Glonasst => 7,
        TimeScale::Qzsst => 8,
        TimeScale::Tcg => 9,
        TimeScale::Tcb => 10,
    }
}

fn api_45_section(fixtures: &Path) -> Value {
    use sidereon_core::astro::attitude::gnss::{
        gnss_attitude_batch, gnss_attitude_batch_with_turn_timing, GnssAttitude,
        GnssAttitudeEvaluation, GnssAttitudeProvider, GnssBlock,
    };
    use sidereon_core::astro::frames::TdbEarthOrientationProvider;
    use sidereon_core::astro::math::least_squares::TrustRegionSolve;
    use sidereon_core::astro::time::ExactEpoch;
    use sidereon_core::ephemeris::{
        fit_all_sp3_ecef_precise_orbits, fit_precise_ephemeris_sample_orbit,
        fit_sp3_ecef_precise_orbit, fit_sp3_ecef_precise_orbits, fit_sp3_precise_orbit,
        MmapPreciseEphemerisInterpolant, OrbitFitOptions, OrbitFitReport,
        PreciseEphemerisInterpolant, PreciseEphemerisSamples,
    };
    use sidereon_core::observables::ObservableEphemerisSource;
    use sidereon_core::orbit_determination::OrbitFitEstimator;
    use sidereon_core::positioning::{
        spp_inputs_from_rinex_obs, EphemerisSource, RinexSppAssemblySource, RinexSppError,
        RinexSppOptions,
    };
    use sidereon_core::sbas::{
        IssueAwareBroadcast, SbasCorrectedEphemeris, SbasCorrectionStore, SbasSolveMode,
    };
    use sidereon_core::ssr::{
        MissingCorrectionAction, RegionalPolicy, SsrCorrectedEphemeris, SsrCorrectionSizePolicy,
        SsrCorrectionStore, SsrFallbackPolicy,
    };
    use sidereon_core::staleness::StalenessPolicy;

    let nav = crate::rtklib_selection(BroadcastEphemeris::from_nav(
        &std::fs::read_to_string(fixtures.join("nav/ESBC00DNK_R_20201770000_01D_MN.rnx")).unwrap(),
    )
    .unwrap());
    let sp3_bytes = std::fs::read(fixtures.join("trimmed.sp3")).unwrap();
    let sp3 = Sp3::parse(&sp3_bytes).unwrap();
    let sp3_text = std::str::from_utf8(&sp3_bytes).unwrap();
    let glo_sp3_text = sp3_text.replacen(" GPS ", " GLO ", 1);
    assert_ne!(glo_sp3_text, sp3_text);
    let glo_sp3 = Sp3::parse(glo_sp3_text.as_bytes()).unwrap();
    let interpolant = PreciseEphemerisInterpolant::from_sp3(&sp3);
    let samples = PreciseEphemerisSamples::from_samples(sp3.precise_ephemeris_samples()).unwrap();
    let artifact_bytes = sp3.precise_interpolant_store_bytes().unwrap();
    let artifact = MmapPreciseEphemerisInterpolant::from_vec(artifact_bytes).unwrap();
    let sbas_store = SbasCorrectionStore::new();
    let geo_s35: GnssSatelliteId = "S35".parse().unwrap();
    let sbas_source =
        SbasCorrectedEphemeris::new(&nav, &sbas_store, geo_s35).with_mode(SbasSolveMode::MixedAugmentation);
    let ssr_store = SsrCorrectionStore::new();
    let ssr_source = SsrCorrectedEphemeris::new(&nav, &ssr_store)
        .with_staleness(StalenessPolicy::seconds(600.0))
        .with_fallback(SsrFallbackPolicy {
            on_missing_correction: MissingCorrectionAction::FallBackToBroadcast,
            regional: RegionalPolicy::DeclineRegional,
        })
        .with_correction_size_policy(SsrCorrectionSizePolicy::Strict);

    let time_scales = json!({
        "broadcast_query": EphemerisSource::query_time_scale(&nav).map(time_scale_c_code),
        "broadcast_rinex_rx": RinexSppAssemblySource::rinex_spp_receive_time_scale(&nav).map(time_scale_c_code),
        "sp3_gps_query": EphemerisSource::query_time_scale(&sp3).map(time_scale_c_code),
        "sp3_gps_rinex_rx": RinexSppAssemblySource::rinex_spp_receive_time_scale(&sp3).map(time_scale_c_code),
        "sp3_glo_query": EphemerisSource::query_time_scale(&glo_sp3).map(time_scale_c_code),
        "sp3_glo_rinex_rx": RinexSppAssemblySource::rinex_spp_receive_time_scale(&glo_sp3).map(time_scale_c_code),
        "interpolant_query": EphemerisSource::query_time_scale(&interpolant).map(time_scale_c_code),
        "artifact_query": EphemerisSource::query_time_scale(&artifact).map(time_scale_c_code),
        "sbas_query": EphemerisSource::query_time_scale(&sbas_source).map(time_scale_c_code),
        "ssr_query": EphemerisSource::query_time_scale(&ssr_source).map(time_scale_c_code),
    });

    // UndefinedReceiveTime end-to-end from a pre-1960 UTC RINEX observation file.
    let obs_source = std::fs::read_to_string(
        fixtures.join("obs/ESBC00DNK_R_20201770000_01D_30S_MO_trim.rnx"),
    )
    .unwrap();
    let mut mutated = String::with_capacity(obs_source.len());
    let mut changed_header = false;
    let mut changed_epoch = false;
    for line in obs_source.lines() {
        if line.contains("TIME OF FIRST OBS") {
            let updated = line.replacen("GPS", "UTC", 1);
            assert_ne!(updated, line);
            mutated.push_str(&updated);
            changed_header = true;
        } else if !changed_epoch && line.starts_with("> 2020 ") {
            mutated.push_str(&line.replacen("> 2020 ", "> 1959 ", 1));
            changed_epoch = true;
        } else {
            mutated.push_str(line);
        }
        mutated.push('\n');
    }
    assert!(changed_header && changed_epoch);
    let pre1960_obs = RinexObs::parse(&mutated).unwrap();
    let pre1960_opts = RinexSppOptions::default_for(&pre1960_obs).unwrap();
    let undefined_receive_time =
        match spp_inputs_from_rinex_obs(&pre1960_obs, &nav, &pre1960_opts).unwrap_err() {
            RinexSppError::UndefinedReceiveTime {
                epoch_index,
                observation_scale,
                target_scale,
            } => json!({
                "epoch_index": epoch_index,
                "observation_scale": observation_scale.abbrev(),
                "target_scale": target_scale.abbrev(),
            }),
            other => panic!("expected UndefinedReceiveTime, got {other:?}"),
        };

    // GNSS attitude batch APIs and geometric provider.
    let gravity = ZonalHarmonics::earth();
    let turn_orbit = EcksteinHechlerPropagator::from_mean_elements_with_terms(
        0.0,
        CircularElements {
            a_km: 26560.0,
            ex: 0.0,
            ey: 0.0,
            i_rad: 0.409,
            raan_rad: 0.0,
            mean_latitude_argument_rad: 4.9,
        },
        &gravity,
        EcksteinHechlerTerms::Orekit,
    )
    .unwrap();
    let second_orbit = EcksteinHechlerPropagator::from_mean_elements_with_terms(
        0.0,
        CircularElements {
            a_km: 26560.0,
            ex: 0.0,
            ey: 0.0,
            i_rad: 0.96,
            raan_rad: 0.5,
            mean_latitude_argument_rad: 1.2,
        },
        &gravity,
        EcksteinHechlerTerms::Orekit,
    )
    .unwrap();
    let traj = OrbitAttitudeTrajectory::from_eckstein_hechler(&turn_orbit);
    let second_traj = OrbitAttitudeTrajectory::from_eckstein_hechler(&second_orbit);
    let gps_iir = GnssAttitudeLaw::for_block(GnssBlock::GpsIIR, None).unwrap();
    let seq_epochs = [-600.0, 0.0, 400.0, 800.0];

    let format_attitude = |a: GnssAttitude| {
        json!({
            "mode": a.mode as u32,
            "yaw_rad": hex(a.yaw_rad),
            "nominal_yaw_rad": hex(a.nominal_yaw_rad),
            "beta_rad": hex(a.beta_rad),
            "orbit_angle_rad": hex(a.orbit_angle_rad),
            "body_x": hexes(&a.body_x),
            "body_y": hexes(&a.body_y),
            "body_z": hexes(&a.body_z),
            "dyb": a.dyb.map(|axes| [hexes(&axes.d), hexes(&axes.y), hexes(&axes.b)]),
        })
    };
    let format_eval = |e: GnssAttitudeEvaluation| {
        json!({
            "mode": e.mode as u32,
            "dyb": e.dyb.map(|axes| [hexes(&axes.d), hexes(&axes.y), hexes(&axes.b)]),
            "yaw_rad": hex(e.yaw_rad),
            "nominal_yaw_rad": e.nominal_yaw_rad.map(hex),
            "beta_rad": hex(e.beta_rad),
            "orbit_angle_rad": e.orbit_angle_rad.map(hex),
            "body_x": hexes(&e.body_x),
            "body_y": hexes(&e.body_y),
            "body_z": hexes(&e.body_z),
        })
    };

    let batch_attitudes: Vec<Value> = gnss_attitude_batch(&gps_iir, &traj, &seq_epochs)
        .unwrap()
        .into_iter()
        .map(format_attitude)
        .collect();
    let batch_geo: Vec<Value> = gnss_attitude_batch_with_turn_timing(
        &gps_iir,
        &traj,
        &seq_epochs,
        TurnTiming::Geometric,
    )
    .unwrap()
    .into_iter()
    .map(format_eval)
    .collect();
    let batch_orekit_single: Vec<Value> = gnss_attitude_batch_with_turn_timing(
        &gps_iir,
        &traj,
        &seq_epochs,
        TurnTiming::OrekitSingleEpoch,
    )
    .unwrap()
    .into_iter()
    .map(format_eval)
    .collect();
    let mut geo_provider = GnssAttitudeProvider::new(gps_iir);
    let provider_single: Vec<Value> = seq_epochs
        .iter()
        .map(|&t| format_attitude(geo_provider.attitude(&traj, t).unwrap()))
        .collect();
    let provider_eval_single: Vec<Value> = seq_epochs
        .iter()
        .map(|&t| format_eval(geo_provider.evaluation(&traj, t).unwrap()))
        .collect();
    geo_provider.clear_cache();
    let provider_after_clear = format_attitude(geo_provider.attitude(&second_traj, 0.0).unwrap());
    let mut geo_provider_batch = GnssAttitudeProvider::new(gps_iir);
    let provider_att_batch: Vec<Value> = geo_provider_batch
        .attitude_batch(&traj, &seq_epochs)
        .unwrap()
        .into_iter()
        .map(format_attitude)
        .collect();
    let provider_eval_batch: Vec<Value> = geo_provider_batch
        .evaluation_batch(&traj, &seq_epochs)
        .unwrap()
        .into_iter()
        .map(format_eval)
        .collect();
    let mut orekit_provider = OrekitGnssAttitudeProvider::new(gps_iir);
    let orekit_batch: Vec<Value> = orekit_provider
        .attitude_batch(&traj, &seq_epochs)
        .unwrap()
        .into_iter()
        .map(format_eval)
        .collect();

    let attitude_batch = json!({
        "epochs": hexes(&seq_epochs),
        "batch": batch_attitudes,
        "batch_geometric": batch_geo,
        "batch_orekit_single": batch_orekit_single,
        "provider_attitude": provider_single,
        "provider_evaluation": provider_eval_single,
        "provider_attitude_batch": provider_att_batch,
        "provider_evaluation_batch": provider_eval_batch,
        "provider_after_clear_cache": provider_after_clear,
        "orekit_batch": orekit_batch,
    });

    // Orbit-fit estimator and trust-region solver selection (OrbitFitOptionsV2).
    let estimator_code = |e: OrbitFitEstimator| match e {
        OrbitFitEstimator::Auto => 0u32,
        OrbitFitEstimator::NormalizedQr => 1u32,
        OrbitFitEstimator::TrustRegion => 2u32,
        _ => unreachable!(),
    };
    let tr_solve_code = |s: TrustRegionSolve| match s {
        TrustRegionSolve::NalgebraLu => 1u32,
        TrustRegionSolve::OwnedGaussianFirstTie => 0u32,
    };
    let format_fit_opts = |o: &OrbitFitOptions| {
        let (has_explicit_method, explicit_method) = match o.integrator_options.method {
            None | Some(IntegrationMethod::Automatic) => (false, 3u32),
            Some(IntegrationMethod::RungeKutta4) => (true, 0u32),
            Some(IntegrationMethod::DormandPrince54) => (true, 1u32),
            Some(IntegrationMethod::DormandPrince853) => (true, 2u32),
            Some(_) => unreachable!(),
        };
        json!({
            "estimator": estimator_code(o.estimator),
            "linear_solve": tr_solve_code(o.linear_solve),
            "abs_tol": hex(o.integrator_options.abs_tol),
            "rel_tol": hex(o.integrator_options.rel_tol),
            "solver_gtol": hex(o.solver_options.gtol),
            "solver_ftol": hex(o.solver_options.ftol),
            "solver_xtol": hex(o.solver_options.xtol),
            "solver_max_nfev": o.solver_options.max_nfev,
            "min_ledger_samples": o.min_ledger_samples,
            "has_explicit_method": has_explicit_method,
            "explicit_method": explicit_method,
        })
    };
    let format_report = |report: &OrbitFitReport| {
        let fits: Vec<Value> = report
            .fits
            .values()
            .map(|fit| {
                json!({
                    "satellite": fit.satellite.to_string(),
                    "epoch_tdb_s": hex(fit.initial_state.epoch_tdb_seconds),
                    "position_km": hexes(&fit.initial_state.position_array()),
                    "velocity_km_s": hexes(&fit.initial_state.velocity_array()),
                    "seed_rms_3d_m": hex(fit.seed_rms_3d_m),
                    "fit_rms_3d_m": hex(fit.fit_rms_3d_m),
                    "iterations": fit.iterations,
                })
            })
            .collect();
        json!({"fits": fits})
    };

    let opts_default = OrbitFitOptions::default();
    let mut opts_nqr = OrbitFitOptions::default();
    opts_nqr.estimator = OrbitFitEstimator::NormalizedQr;
    let opts_tr_lu = OrbitFitOptions::trust_region(TrustRegionSolve::NalgebraLu);
    let opts_tr_gauss = OrbitFitOptions::trust_region(TrustRegionSolve::OwnedGaussianFirstTie);

    // The fits of the reference values integrate with Dormand-Prince 5(4).
    let dp54 = |mut options: OrbitFitOptions| {
        options.integrator_options.method = Some(IntegrationMethod::DormandPrince54);
        options
    };
    let (fit_lu, fit_gauss) = (dp54(opts_tr_lu.clone()), dp54(opts_tr_gauss.clone()));

    let g08: GnssSatelliteId = "G08".parse().unwrap();
    let g10: GnssSatelliteId = "G10".parse().unwrap();
    let orientation = TdbEarthOrientationProvider::new();
    let sp3_samples = sp3.precise_ephemeris_samples();

    let orbit_fit_v2 = json!({
        "default_estimator": estimator_code(OrbitFitEstimator::default()),
        "default_trust_region_solve": tr_solve_code(TrustRegionSolve::default()),
        "options_default": format_fit_opts(&opts_default),
        "options_trust_region_lu": format_fit_opts(&opts_tr_lu),
        "options_trust_region_gaussian": format_fit_opts(&opts_tr_gauss),
        "sp3_g08_normalized_qr": format_report(&fit_sp3_precise_orbit(&sp3, g08, &opts_nqr).unwrap()),
        "sp3_g08_trust_region_lu": format_report(&fit_sp3_precise_orbit(&sp3, g08, &fit_lu).unwrap()),
        "sp3_g08_trust_region_gaussian": format_report(&fit_sp3_precise_orbit(&sp3, g08, &fit_gauss).unwrap()),
        "sp3_ecef_g08_normalized_qr": format_report(&fit_sp3_ecef_precise_orbit(&sp3, g08, &orientation, &opts_nqr).unwrap()),
        "sp3_ecef_g08_trust_region_lu": format_report(&fit_sp3_ecef_precise_orbit(&sp3, g08, &orientation, &fit_lu).unwrap()),
        "sp3_ecef_selected_normalized_qr": format_report(&fit_sp3_ecef_precise_orbits(&sp3, &[g08, g10], &orientation, &opts_nqr).unwrap()),
        "sp3_ecef_all_normalized_qr": format_report(&fit_all_sp3_ecef_precise_orbits(&sp3, &orientation, &opts_nqr).unwrap()),
        "samples_g08_trust_region_gaussian": format_report(&fit_precise_ephemeris_sample_orbit(&sp3_samples, g08, &fit_gauss).unwrap()),
    });

    // Split-epoch satellite velocity queries across every exposed source.
    let g01: GnssSatelliteId = "G01".parse().unwrap();
    let nav_rec = nav
        .records()
        .iter()
        .find(|r| r.satellite_id == g01 && r.issue_of_data.is_some())
        .unwrap();
    let iode = nav_rec.issue_of_data.unwrap().issue as u8;
    let nav_sel_s = 646_329_600.0;
    let nav_tx = ExactEpoch::from_binary_j2000_seconds(646_329_599.0)
        .unwrap()
        .checked_add_binary_seconds(0.925_123_456)
        .unwrap();
    let nav_rx = ExactEpoch::from_binary_j2000_seconds(nav_sel_s).unwrap();

    let sp3_base_s = sp3.epochs_j2000_seconds()[6];
    let sp3_tx = ExactEpoch::from_binary_j2000_seconds(sp3_base_s)
        .unwrap()
        .checked_add_binary_seconds(0.375_25)
        .unwrap();

    let split_epoch_velocity = json!({
        "broadcast_iode": iode,
        "broadcast_selected": hexes(&ObservableEphemerisSource::velocity_selected_at_epoch_query(&nav, g01, &nav_tx, nav_sel_s).unwrap()),
        "broadcast_record_no_iode": hexes(&IssueAwareBroadcast::record_velocity_at_epoch_query(&nav, g01, None, &nav_tx, &nav_rx).unwrap()),
        "broadcast_record_with_iode": hexes(&IssueAwareBroadcast::record_velocity_at_epoch_query(&nav, g01, Some(iode), &nav_tx, &nav_rx).unwrap()),
        "sp3_base_s": hex(sp3_base_s),
        "sp3_selected": hexes(&ObservableEphemerisSource::velocity_selected_at_epoch_query(&sp3, g08, &sp3_tx, sp3_base_s).unwrap()),
        "interpolant_selected": hexes(&ObservableEphemerisSource::velocity_selected_at_epoch_query(&interpolant, g08, &sp3_tx, sp3_base_s).unwrap()),
        "samples_selected": hexes(&ObservableEphemerisSource::velocity_selected_at_epoch_query(&samples, g08, &sp3_tx, sp3_base_s).unwrap()),
        "artifact_selected": hexes(&ObservableEphemerisSource::velocity_selected_at_epoch_query(&artifact, g08, &sp3_tx, sp3_base_s).unwrap()),
        "sbas_selected": hexes(&ObservableEphemerisSource::velocity_selected_at_epoch_query(&sbas_source, g01, &nav_tx, nav_sel_s).unwrap()),
        "ssr_selected": hexes(&ObservableEphemerisSource::velocity_selected_at_epoch_query(&ssr_source, g01, &nav_tx, nav_sel_s).unwrap()),
    });

    // SP3 SPP + Doppler velocity (RTKLIB demo5 estvel, non-zero Doppler rows).
    let spp_obs = [
        ("G08", 0x4176b8c6fd82e861u64),
        ("G10", 0x4175aa4fa1a0c21f),
        ("G16", 0x417387abd6052c3b),
        ("G18", 0x4174c288f3bd1166),
        ("G20", 0x417443947bd00bd6),
        ("G21", 0x4173d8405cd09f84),
        ("G26", 0x417425d51967e798),
        ("G27", 0x41745a4b78a81707),
    ];
    let spp_inputs = SolveInputs {
        observations: spp_obs
            .iter()
            .map(|&(id, bits)| Observation {
                satellite_id: id.parse().unwrap(),
                pseudorange_m: f64::from_bits(bits),
            })
            .collect(),
        t_rx_j2000_s: 646_272_000.0,
        t_rx_second_of_day_s: 43_200.0,
        day_of_year: 176.5,
        initial_guess: [4.5e6, 0.5e6, 4.5e6, 0.0],
        corrections: Corrections {
            ionosphere: false,
            troposphere: false,
        },
        klobuchar: KlobucharCoeffs {
            alpha: [0.0; 4],
            beta: [0.0; 4],
        },
        beidou_klobuchar: None,
        galileo_nequick: None,
        sbas_iono: None,
        glonass_channels: BTreeMap::new(),
        met: Default::default(),
        troposphere_model: Default::default(),
        robust: None,
        pseudorange_code: PseudorangeCode::SingleFrequency,
        qzss_clock: Default::default(),
    };
    let doppler_rows: Vec<sidereon_core::positioning::DopplerObservation> = spp_obs
        .iter()
        .map(|&(id, _)| sidereon_core::positioning::DopplerObservation {
            satellite_id: id.parse().unwrap(),
            doppler_hz: 1000.0,
            carrier_hz: 1_575_420_000.0,
            sat_clock_drift_s_s: 0.0,
        })
        .collect();
    let spp_doppler = sidereon_core::positioning::solve_with_doppler_velocity_with_options(
        &sp3,
        &spp_inputs,
        &doppler_rows,
        false,
        sidereon_core::positioning::DopplerVelocityOptions::default()
            .with_earth_rotation(sidereon_core::positioning::DopplerEarthRotation::RtklibResdop),
    )
    .unwrap();
    let doppler_vel = spp_doppler.velocity.as_ref().unwrap();
    let cov_flat: Vec<f64> = doppler_vel
        .state_covariance
        .iter()
        .flat_map(|row| row.iter().copied())
        .collect();
    let res_flat: Vec<f64> = doppler_vel.residuals_m_s.iter().map(|&(_, r)| r).collect();
    let spp_doppler_sp3 = json!({
        "velocity_m_s": hexes(&doppler_vel.velocity_m_s),
        "clock_drift_s_s": hex(doppler_vel.clock_drift_s_s),
        "speed_m_s": hex(doppler_vel.speed_m_s),
        "state_covariance": hexes(&cov_flat),
        "residuals_m_s": hexes(&res_flat),
    });

    // Static reference station carrier-mode geodetic coordinates (Skyfield 1.54 radians).
    let mut retimed_sp3_text = sp3_text.to_string();
    for (from, to) in [
        ("#cP2020  6 24 10 30  0.00000000", "#cP2020  6 24 22 45  0.00000000"),
        (
            "## 2111 297000.00000000   900.00000000 59024 0.4375000000000",
            "## 2111 341100.00000000   900.00000000 59024 0.9479166666667",
        ),
        ("  2020  6 24 10 30  0.00000000", "  2020  6 24 22 45  0.00000000"),
        ("  2020  6 24 10 45  0.00000000", "  2020  6 24 23  0  0.00000000"),
        ("  2020  6 24 11  0  0.00000000", "  2020  6 24 23 15  0.00000000"),
        ("  2020  6 24 11 15  0.00000000", "  2020  6 24 23 30  0.00000000"),
        ("  2020  6 24 11 30  0.00000000", "  2020  6 24 23 45  0.00000000"),
        ("  2020  6 24 11 45  0.00000000", "  2020  6 25  0  0  0.00000000"),
        ("  2020  6 24 12  0  0.00000000", "  2020  6 25  0 15  0.00000000"),
        ("  2020  6 24 12 15  0.00000000", "  2020  6 25  0 30  0.00000000"),
        ("  2020  6 24 12 30  0.00000000", "  2020  6 25  0 45  0.00000000"),
        ("  2020  6 24 12 45  0.00000000", "  2020  6 25  1  0  0.00000000"),
        ("  2020  6 24 13  0  0.00000000", "  2020  6 25  1 15  0.00000000"),
        ("  2020  6 24 13 15  0.00000000", "  2020  6 25  1 30  0.00000000"),
        ("  2020  6 24 13 30  0.00000000", "  2020  6 25  1 45  0.00000000"),
    ] {
        retimed_sp3_text = retimed_sp3_text.replace(from, to);
    }
    let retimed_sp3 = Sp3::parse(retimed_sp3_text.as_bytes()).unwrap();
    let esbc_obs = RinexObs::parse(&obs_source).unwrap();
    let ref_pos = [3_582_105.291, 532_589.7313, 5_232_754.8054];
    let rtk_arc_cfg = sidereon_core::rtk_filter::RtkArcConfig::new(
        ref_pos,
        sidereon_core::rtk::BaselineReferenceSelection::Auto,
        sidereon_core::rtk_filter::MeasModel {
            code_sigma_m: sidereon_core::rtk_filter::defaults::CODE_SIGMA_M,
            phase_sigma_m: sidereon_core::rtk_filter::defaults::PHASE_SIGMA_M,
            sagnac: true,
            stochastic: sidereon_core::rtk_filter::StochasticModel::Simple {
                elevation_weighting: false,
            },
        },
        30.0,
        30.0,
        [0.0; 3],
        BTreeMap::new(),
        BTreeMap::new(),
        sidereon_core::rtk_filter::UpdateOpts {
            hold_sigma_m: sidereon_core::rtk_filter::defaults::AMBIGUITY_TOL_M,
            position_tol_m: sidereon_core::rtk_filter::defaults::POSITION_TOL_M,
            ambiguity_tol_m: sidereon_core::rtk_filter::defaults::AMBIGUITY_TOL_M,
            max_iterations: sidereon_core::rtk_filter::defaults::MAX_ITERATIONS,
            process_noise_baseline_sigma_m: 0.0,
            dynamics_model: sidereon_core::rtk_filter::DynamicsModel::ConstantPosition,
            float_only_systems: Vec::new(),
            report_residuals: false,
            receiver_antenna_corrections: None,
            ar_arming_sigma_m: None,
            search: sidereon_core::rtk_filter::SearchOpts {
                ratio_threshold: sidereon_core::rtk_filter::defaults::RATIO_THRESHOLD,
            },
        },
        sidereon_core::rtk_filter::RtkArcPreprocessing::default(),
    );
    let static_opts = sidereon_core::positioning::StaticReferenceStationRinexOptions::code_and_carrier(
        RinexSppOptions::default_for(&esbc_obs).unwrap(),
        sidereon_core::positioning::StaticReferenceCarrierRinexOptions::new(
            sidereon_core::rtk_filter::RtkRinexArcOptions::gps_l1_c(),
            sidereon_core::rtk_filter::RtkStaticArcConfig::new(
                rtk_arc_cfg,
                sidereon_core::rtk_filter::ValidatedFixedSolveOpts {
                    float: sidereon_core::rtk_filter::FloatSolveOpts {
                        position_tol_m: sidereon_core::rtk_filter::defaults::POSITION_TOL_M,
                        ambiguity_tol_m: sidereon_core::rtk_filter::defaults::AMBIGUITY_TOL_M,
                        max_iterations: sidereon_core::rtk_filter::defaults::MAX_ITERATIONS,
                    },
                    fixed: sidereon_core::rtk_filter::FixedSolveOpts {
                        position_tol_m: sidereon_core::rtk_filter::defaults::POSITION_TOL_M,
                        ambiguity_tol_m: sidereon_core::rtk_filter::defaults::AMBIGUITY_TOL_M,
                        max_iterations: sidereon_core::rtk_filter::defaults::MAX_ITERATIONS,
                        ratio_threshold: sidereon_core::rtk_filter::defaults::RATIO_THRESHOLD,
                        partial_ambiguity_resolution: false,
                        partial_min_ambiguities:
                            sidereon_core::rtk_filter::defaults::PARTIAL_MIN_AMBIGUITIES,
                    },
                    residual: sidereon_core::rtk_filter::ResidualValidationOpts {
                        threshold_sigma: None,
                        max_exclusions: 0,
                    },
                },
            ),
        ),
        true,
    );
    let static_ref = sidereon_core::positioning::solve_static_reference_station_rinex(
        &retimed_sp3,
        &esbc_obs,
        &esbc_obs,
        ref_pos,
        &static_opts,
    )
    .unwrap();
    let static_geo = static_ref.geodetic.unwrap();
    let static_reference_geodetic = hexes(&[static_geo.lat_rad, static_geo.lon_rad, static_geo.height_m]);

    json!({
        "time_scales": time_scales,
        "undefined_receive_time": undefined_receive_time,
        "attitude_batch": attitude_batch,
        "orbit_fit_v2": orbit_fit_v2,
        "split_epoch_velocity": split_epoch_velocity,
        "spp_doppler_sp3": spp_doppler_sp3,
        "static_reference_geodetic": static_reference_geodetic,
    })
}

pub fn section(fixtures: &Path) -> Value {
    json!({
        "core": super::core_release(),
        "rtklib": rtklib_section(fixtures),
        "geodesic": geodesic_section(),
        "time": time_section(),
        "ppp": ppp_section(),
        "relpos": relpos_section(),
        "default_models": default_models_section(fixtures),
        "araim": araim_section(),
        "chi2": chi2_section(),
        "attitude": attitude_section(),
        "eclipse_srp": eclipse_srp_section(),
        "frames": frames_section(),
        "ssr_vtec": ssr_vtec_section(),
        "rtcm_glonass": rtcm_glonass_section(),
        "analytic_gravity_scoring": analytic_gravity_scoring_section(fixtures),
        "fits_and_reduced_orbit": fits_and_reduced_orbit_section(fixtures),
        "api_45": api_45_section(fixtures),
    })
}
