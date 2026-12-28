//! Engine bit-exact references for request-option coverage across IONEX
//! receiver height, V2 emission-media batches, ZWD/VMF1 troposphere calls,
//! V3 SPP/DGNSS/Doppler/static solves, RINEX/RTCM signal policy and satellite
//! filtering, TCA V2 per-side default covariances and RTN process noise,
//! V3 orbit-fit geometry thresholds, INS/GNSS fusion filter options, SP3
//! merge continuity verification, SpaceWeatherSource::TableWithPolicy
//! across sampling, drag, decay, and orbit-parameter fitting, SP3 orbit events
//! with gap-fit geometry thresholds, serial SPP batches with per-epoch V3
//! inputs, and V3 epoch inputs assembled from RINEX observations.

use serde_json::{json, Value};
use sidereon_core::astro::atmosphere::{
    gtd7d, local_solar_time, Flags, NrlmsiseInput, DEFAULT_AP, DEFAULT_F107, DEFAULT_F107A,
};
use sidereon_core::astro::constants::MU_EARTH;
use sidereon_core::astro::conjunction::PcMethod;
use sidereon_core::astro::covariance::Covariance6;
use sidereon_core::astro::forces::{
    DragForce, DragParameters, ForceModel, SourcedDragForce, SpaceWeather, SpaceWeatherSource,
};
use sidereon_core::astro::math::least_squares::TrustRegionSubproblem;
use sidereon_core::astro::propagator::decay::{
    estimate_decay_with_source, estimate_decay_with_source_and_context, DecayConfig,
};
use sidereon_core::astro::propagator::{
    ForceModelKind, IntegratorKind, IntegratorOptions, ProcessNoise, PropagationContext,
    StatePropagator,
};
use sidereon_core::astro::sgp4::JulianDate;
use sidereon_core::astro::space_weather::{parse_csv, SpaceWeatherPolicy};
use sidereon_core::astro::state::CartesianState;
use sidereon_core::astro::tca::{
    find_tca_candidates_from_tles, find_tca_conjunctions_from_tles,
    find_tca_conjunctions_with_propagated_covariance_from_tles,
    screen_tca_conjunctions_from_tle_catalog_serial, tca_collision_probability,
    TcaFinderOptions, TcaPcOptions, TcaPropagatedCovariancePcOptions, TcaTle, TcaWindow,
    DEFAULT_TCA_POSITION_COVARIANCE_KM2,
};
use sidereon_core::astro::time::civil::j2000_seconds;
use sidereon_core::astro::time::exact::ExactEpoch;
use sidereon_core::astro::time::model::{Instant, JulianDateSplit, TimeScale};
use sidereon_core::astro::time::RtklibEpoch;
use sidereon_core::atmosphere::ionosphere::{
    ionex_slant_delay, ionex_slant_delay_with_policy, nequick_g_delay_m, nequick_g_stec_tecu,
    GalileoNequickCoeffs, Ionex, IonexCoveragePolicy, IonexMappingPolicy, IonexMissingNodePolicy,
    IonexSlantPolicy, KlobucharParams, NequickGRayEval,
};
use sidereon_core::atmosphere::troposphere::{
    tropo_mapping, tropo_mapping_at_rtklib_epoch, tropo_zenith, tropo_zwd_delay_xyz,
    zwd_zenith_wet_delay, AltitudeClamp, MappingModel, Met, TropoModel, ZwdEpoch, ZwdProfile,
    ZwdSlantOptions,
};
use sidereon_core::atmosphere::IonoModel;
use sidereon_core::constants::{C_M_S, F_L1_HZ};
use sidereon_core::dgnss::{solve_position as dgnss_solve_position, CodeObservation};
use sidereon_core::ephemeris::{
    merge as merge_sp3, BroadcastEphemeris, ContinuityDefect, ContinuityOptions, MergeOptions, Sp3,
    SpeedBound,
};
use sidereon_core::frame::{geodetic_to_itrf, itrf_to_geodetic, ItrfPositionM, Wgs84Geodetic};
use sidereon_core::fusion::{
    ErrorStateLayout, FusionFilterKind, GnssFixMeasurement, GnssFixStatus, GnssFixStatusWeighting,
    ImuBias, ImuCalibration, ImuErrorModel, ImuGrade, ImuSample, ImuSpec, InertialFilter,
    InertialFilterConfig, InsFilterState, NavState, NonHolonomicConstraintConfig,
    StationaryDetectorConfig, StationaryUpdateConfig, TightGnssEpoch, TightGnssObservation,
    UnscentedTransformOptions, YangPredictionAdaptiveFactor,
};
use sidereon_core::geometry_quality::GeometryQualityThresholds;
use sidereon_core::observables::{
    emission_media_batch_at_j2000_s, predict as observables_predict, predict_batch_with_media,
    EmissionMediaBatchOptions, MediaPredictOptions, ObservableIonosphereCorrection,
    ObservableMediaOptions, ObservableTroposphereCorrection, PredictOptions,
};
use sidereon_core::orbit_determination::{
    fit_inertial_orbit_parameters, fit_sp3_precise_orbit, InertialPositionSample, OrbitFitOptions,
    OrbitParameterFitOptions,
};
use sidereon_core::positioning::{
    solve_spp_from_rinex_obs, solve_static, solve_with_doppler_velocity_with_options,
    solve_with_exact_epoch_and_policy, solve_with_policy, spp_inputs_from_rinex_obs,
    spp_inputs_from_rtcm_msm, Corrections, DopplerEarthRotation, DopplerObservation,
    DopplerVelocityOptions, ExactSolveInputs, GalileoIonosphereModel, KlobucharCoeffs,
    Observation, PseudorangeCode, QzssClock, ReceiverSolution, RinexSppOptions, RobustConfig,
    SolveInputs, SolvePolicy, StaticEpoch, StaticSolveOptions, SurfaceMet, TroposphereModel,
};
use sidereon_core::quality::SolutionValidationOptions;
use sidereon_core::rinex::observations::{ObsEpochTime, RinexObs};
use sidereon_core::satellite_events::{
    sp3_orbit_events, EventEvidence, GapFitOptions, SatelliteEventReport, Sp3OrbitEventOptions,
};
use sidereon_core::rtcm::{MsmHeader, MsmKind, MsmMessage, MsmSatellite, MsmSignal};
use sidereon_core::sbas::store::{SbasIgp, SbasIonoGrid, SbasIonoVarianceModel};
use sidereon_core::{GnssSatelliteId, GnssSystem};
use std::collections::BTreeSet;
use std::path::Path;
use std::str::FromStr;
use std::sync::Arc;

fn b(value: f64) -> String {
    format!("{:016x}", value.to_bits())
}

fn opt_b(value: Option<f64>) -> Value {
    value.map_or(Value::Null, |v| json!(b(v)))
}

pub fn sol_json(solution: &ReceiverSolution) -> Value {
    let p = solution.position;
    json!({
        "position": [b(p.x_m), b(p.y_m), b(p.z_m)],
        "clock": b(solution.rx_clock_s),
        "residuals": solution.residuals_m.iter().map(|r| b(*r)).collect::<Vec<_>>(),
    })
}

fn instant_utc_secs(secs: i64, sub_ns: i64) -> Instant {
    Instant::from_nanos(TimeScale::Utc, i128::from(secs) * 1_000_000_000 + i128::from(sub_ns))
}

fn instant_split_jd(scale: TimeScale, whole: f64, frac: f64) -> Instant {
    Instant::from_julian_date(scale, JulianDateSplit::new(whole, frac).unwrap())
}

const MONTHLY_SW_CSV: &str = "DATE,BSRN,ND,KP1,KP2,KP3,KP4,KP5,KP6,KP7,KP8,KP_SUM,AP1,AP2,AP3,AP4,AP5,AP6,AP7,AP8,AP_AVG,CP,C9,ISN,F10.7_OBS,F10.7_ADJ,F10.7_DATA_TYPE,F10.7_OBS_CENTER81,F10.7_OBS_LAST81,F10.7_ADJ_CENTER81,F10.7_ADJ_LAST81\n\
2024-05-09,2556,1,23,27,30,33,40,50,47,37,287,9,12,15,18,27,48,39,22,24,1.2,5,120,165.1,162.0,OBS,150.1,149.8,147.0,146.6\n\
2024-05-10,2556,2,40,50,60,70,67,57,47,37,428,27,48,80,132,111,67,39,22,66,1.8,7,121,190.2,187.1,OBS,151.2,150.9,148.0,147.6\n\
2024-05-11,2556,3,33,30,27,23,20,17,13,10,173,18,15,12,9,7,6,5,4,10,0.8,3,119,176.3,173.0,OBS,152.3,151.1,149.0,148.2\n\
2024-06-01,2557,24,,,,,,,,,,,,,,,,,,,,,118,171.0,168.0,PRM,153.0,152.0,150.0,149.0\n";

const TCA_P1: &str = "1 25544U 98067A   20177.50000000  .00001264  00000-0  29621-4 0  9999";
const TCA_P2: &str = "2 25544  51.6443 142.0099 0001234  90.0000 270.0000 15.49500000228004";
const TCA_S1: &str = "1 43205U 18015A   20177.50000000  .00000500  00000-0  20000-4 0  9992";
const TCA_S2: &str = "2 43205  51.6400 145.0000 0002000  80.0000 280.0000 15.50000000220007";

fn ionex_height_section(fixtures: &Path) -> Value {
    let ionex = Ionex::parse(&std::fs::read(fixtures.join("ionex/synthetic_2map_7x7.20i")).unwrap())
        .unwrap();
    let lat_deg = 40.0_f64;
    let lon_deg = 10.0_f64;
    let az_deg = 0.0_f64;
    let el_deg = 10.0_f64;
    let epoch_in_s = j2000_seconds(2020, 6, 24, 1, 0, 0.0) as i64;
    let epoch_hold_s = j2000_seconds(2020, 6, 24, 4, 0, 0.0) as i64;
    let inst_in = instant_utc_secs(epoch_in_s, 375_000_000);
    let inst_hold = instant_utc_secs(epoch_hold_s, 250_000_000);

    let rcv = |h: f64| Wgs84Geodetic::new(lat_deg.to_radians(), lon_deg.to_radians(), h).unwrap();
    let hold_cov = IonexSlantPolicy::default().with_coverage(IonexCoveragePolicy::Hold);
    let hold_full = IonexSlantPolicy::default()
        .with_coverage(IonexCoveragePolicy::Hold)
        .with_missing_nodes(IonexMissingNodePolicy::Renormalize)
        .with_mapping(IonexMappingPolicy::SingleLayer);

    let d0 = ionex_slant_delay(
        &ionex,
        rcv(0.0),
        el_deg.to_radians(),
        az_deg.to_radians(),
        instant_utc_secs(epoch_in_s, 0),
        F_L1_HZ,
    )
    .unwrap();
    let d3 = ionex_slant_delay(
        &ionex,
        rcv(3000.0),
        el_deg.to_radians(),
        az_deg.to_radians(),
        instant_utc_secs(epoch_in_s, 0),
        F_L1_HZ,
    )
    .unwrap();
    let d10 = ionex_slant_delay(
        &ionex,
        rcv(10000.0),
        el_deg.to_radians(),
        az_deg.to_radians(),
        instant_utc_secs(epoch_in_s, 0),
        F_L1_HZ,
    )
    .unwrap();
    assert_ne!(d0.to_bits(), d3.to_bits());
    assert_ne!(d3.to_bits(), d10.to_bits());

    let ev_cov = ionex_slant_delay_with_policy(
        &ionex,
        rcv(3000.0),
        el_deg.to_radians(),
        az_deg.to_radians(),
        instant_utc_secs(epoch_hold_s, 0),
        F_L1_HZ,
        hold_cov,
    )
    .unwrap();
    let ev_full = ionex_slant_delay_with_policy(
        &ionex,
        rcv(3000.0),
        el_deg.to_radians(),
        az_deg.to_radians(),
        instant_utc_secs(epoch_hold_s, 0),
        F_L1_HZ,
        hold_full,
    )
    .unwrap();
    let d_inst = ionex_slant_delay(
        &ionex,
        rcv(3000.0),
        el_deg.to_radians(),
        az_deg.to_radians(),
        inst_in,
        F_L1_HZ,
    )
    .unwrap();
    let ev_inst = ionex_slant_delay_with_policy(
        &ionex,
        rcv(3000.0),
        el_deg.to_radians(),
        az_deg.to_radians(),
        inst_hold,
        F_L1_HZ,
        hold_full,
    )
    .unwrap();

    json!({
        "epoch_in_s": epoch_in_s,
        "epoch_hold_s": epoch_hold_s,
        "delay_h0": b(d0),
        "delay_h3000": b(d3),
        "delay_h10000": b(d10),
        "hold_cov_delay": b(ev_cov.delay_m),
        "hold_cov_held": ev_cov.status.held.is_some(),
        "hold_full_delay": b(ev_full.delay_m),
        "hold_full_held": ev_full.status.held.is_some(),
        "inst_delay": b(d_inst),
        "inst_hold_delay": b(ev_inst.delay_m),
        "inst_hold_held": ev_inst.status.held.is_some(),
    })
}

fn emission_media_v2_section(fixtures: &Path) -> Value {
    let sp3 = Sp3::parse(&std::fs::read(fixtures.join("trimmed.sp3")).unwrap()).unwrap();
    let nav = crate::rtklib_selection(BroadcastEphemeris::from_nav(
        &std::fs::read_to_string(fixtures.join("nav/ESBC00DNK_R_20201770000_01D_MN.rnx")).unwrap(),
    )
    .unwrap());
    let ionex = Ionex::parse(&std::fs::read(fixtures.join("ionex/synthetic_2map_7x7.20i")).unwrap())
        .unwrap();

    let receiver_geo =
        Wgs84Geodetic::new(40.0_f64.to_radians(), 10.0_f64.to_radians(), 2000.0).unwrap();
    let receiver_ecef = geodetic_to_itrf(receiver_geo).unwrap().as_array();
    let sats_sp3 = ["G08", "G10", "G16"];
    let epochs_sp3 = [646_271_930.0, 646_271_929.5, 646_271_931.25];
    let sats_nav = ["G02", "G05", "E01"];
    let epochs_nav = [646_315_200.0, 646_315_200.0, 646_315_200.0];

    let met = Met::new(795.0, 275.0, 0.20).unwrap();
    let vmf1 = MappingModel::Vmf1 {
        ah: 0.00123,
        aw: 0.00056,
    };
    let klob = KlobucharParams {
        alpha: [1.1176e-08, 7.4506e-09, -5.9605e-08, -5.9605e-08],
        beta: [90112.0, 0.0, -196608.0, -65536.0],
    };
    let neq = GalileoNequickCoeffs {
        ai0: 63.7,
        ai1: 0.25,
        ai2: 0.001,
    };
    let hold_policy = IonexSlantPolicy::default()
        .with_coverage(IonexCoveragePolicy::Hold)
        .with_missing_nodes(IonexMissingNodePolicy::Renormalize)
        .with_mapping(IonexMappingPolicy::SingleLayer);

    let encode_batch = |batch: &sidereon_core::observables::EmissionMediaBatch| -> Vec<Value> {
        (0..batch.statuses.len())
            .map(|i| {
                json!({
                    "position": batch.positions_ecef_m[i].map(|p| p.map(b)),
                    "clock": opt_b(batch.clocks_s[i]),
                    "ionosphere": opt_b(batch.ionosphere_slant_delays_m[i]),
                    "troposphere": opt_b(batch.troposphere_delays_m[i]),
                    "status": format!("{:?}", batch.statuses[i]),
                })
            })
            .collect()
    };

    let run = |mode: &str, use_nav: bool| -> Value {
        let mut media = ObservableMediaOptions::default();
        media.troposphere = Some(ObservableTroposphereCorrection {
            met,
            mapping: vmf1,
        });
        media.ionosphere = match mode {
            "vmf1_klobuchar" => Some(ObservableIonosphereCorrection::Broadcast(
                IonoModel::Klobuchar(klob),
            )),
            "vmf1_nequick" => Some(ObservableIonosphereCorrection::Broadcast(
                IonoModel::GalileoNequickG(neq),
            )),
            "vmf1_ionex_policy" => Some(ObservableIonosphereCorrection::IonexWithPolicy(
                &ionex,
                hold_policy,
            )),
            _ => unreachable!(),
        };
        let mut opts = EmissionMediaBatchOptions::default();
        opts.carrier_hz = F_L1_HZ;
        opts.media = media;
        opts.min_elevation_rad = Some(0.05);
        if use_nav {
            let sids: Vec<_> = sats_nav
                .iter()
                .map(|s| GnssSatelliteId::from_str(s).unwrap())
                .collect();
            let batch =
                emission_media_batch_at_j2000_s(&nav, &sids, &epochs_nav, receiver_ecef, opts)
                    .unwrap();
            json!(encode_batch(&batch))
        } else {
            let sids: Vec<_> = sats_sp3
                .iter()
                .map(|s| GnssSatelliteId::from_str(s).unwrap())
                .collect();
            let batch =
                emission_media_batch_at_j2000_s(&sp3, &sids, &epochs_sp3, receiver_ecef, opts)
                    .unwrap();
            json!(encode_batch(&batch))
        }
    };

    json!({
        "receiver_ecef": receiver_ecef.map(b),
        "sp3_vmf1_klobuchar": run("vmf1_klobuchar", false),
        "sp3_vmf1_nequick": run("vmf1_nequick", false),
        "sp3_vmf1_ionex_policy": run("vmf1_ionex_policy", false),
        "nav_vmf1_klobuchar": run("vmf1_klobuchar", true),
        "nav_vmf1_nequick": run("vmf1_nequick", true),
    })
}

fn tropo_section() -> Value {
    let receiver =
        Wgs84Geodetic::new(47.0_f64.to_radians(), 11.0_f64.to_radians(), 1250.0).unwrap();
    let met = Met::new(875.0, 280.0, 0.65).unwrap();
    let profile = ZwdProfile {
        altitude_clamp: AltitudeClamp {
            min_m: -200.0,
            max_m: 8500.0,
        },
        sea_level_zenith_wet_delay_m: 0.31,
        wet_scale_height_m: 2350.0,
    };
    let z_saast = tropo_zenith(TropoModel::Saastamoinen, receiver, met).unwrap();
    let z_zwd = tropo_zenith(TropoModel::ZwdAltitudeScaled(profile), receiver, met).unwrap();
    let wet_h = zwd_zenith_wet_delay(profile, 1250.0).unwrap();
    assert_ne!(z_saast.wet_m.to_bits(), z_zwd.wet_m.to_bits());

    let rcv_xyz = geodetic_to_itrf(receiver).unwrap().as_array();
    let sat_xyz = [
        rcv_xyz[0] + 12_000_000.0,
        rcv_xyz[1] + 8_000_000.0,
        rcv_xyz[2] + 14_000_000.0,
    ];
    let zwd_opts =
        ZwdSlantOptions::new(ZwdEpoch::new(1_700_000_000_000_000_000, 185).unwrap(), profile)
            .unwrap();
    let xyz_derived = tropo_zwd_delay_xyz(zwd_opts, &sat_xyz, &rcv_xyz, |xyz| {
        let g = itrf_to_geodetic(ItrfPositionM::new(xyz[0], xyz[1], xyz[2]).unwrap()).unwrap();
        [g.lon_rad.to_degrees(), g.lat_rad.to_degrees(), g.height_m]
    })
    .unwrap();
    let explicit_lla = [11.0_f64, 47.0_f64, 1500.0_f64];
    let xyz_explicit = tropo_zwd_delay_xyz(zwd_opts, &sat_xyz, &rcv_xyz, |_| explicit_lla).unwrap();
    assert_ne!(xyz_derived.to_bits(), xyz_explicit.to_bits());

    let jd_whole = 2459025.0;
    let jd_frac = 0.25;
    let epoch = instant_split_jd(TimeScale::Gpst, jd_whole, jd_frac);
    let vmf1 = MappingModel::Vmf1 {
        ah: 0.00123,
        aw: 0.00056,
    };
    let el = 12.0_f64.to_radians();
    let mf_niell = tropo_mapping(MappingModel::Niell, el, receiver, epoch).unwrap();
    let mf_vmf1 = tropo_mapping(vmf1, el, receiver, epoch).unwrap();
    assert_ne!(mf_niell.dry.to_bits(), mf_vmf1.dry.to_bits());

    json!({
        "rcv_xyz": rcv_xyz.map(b),
        "sat_xyz": sat_xyz.map(b),
        "zenith_saast": [b(z_saast.dry_m), b(z_saast.wet_m)],
        "zenith_zwd": [b(z_zwd.dry_m), b(z_zwd.wet_m)],
        "zwd_wet_1250": b(wet_h),
        "xyz_derived": b(xyz_derived),
        "xyz_explicit": b(xyz_explicit),
        "mf_niell": [b(mf_niell.dry), b(mf_niell.wet)],
        "mf_vmf1": [b(mf_vmf1.dry), b(mf_vmf1.wet)],
    })
}

/// The grid with the variances of RTKLIB, which the reference values are from.
fn rtklib_variance(grid: SbasIonoGrid) -> SbasIonoGrid {
    grid.with_variance_model(SbasIonoVarianceModel::RtklibAgeScaled)
}

fn spp_v3_section(fixtures: &Path) -> Value {
    let sp3 = Sp3::parse(&std::fs::read(fixtures.join("trimmed.sp3")).unwrap()).unwrap();
    let nav = crate::rtklib_selection(BroadcastEphemeris::from_nav(
        &std::fs::read_to_string(fixtures.join("nav/ESBC00DNK_R_20201770000_01D_MN.rnx")).unwrap(),
    )
    .unwrap());
    let obs = RinexObs::parse(
        &std::fs::read_to_string(fixtures.join("obs/ESBC00DNK_R_20201770000_01D_30S_MO_trim.rnx"))
            .unwrap(),
    )
    .unwrap();

    let base_pos = [4_484_137.56180868, 550_578.016017378, 4_487_569.615357698];
    let rover_pos = [base_pos[0] + 400.0, base_pos[1] - 250.0, base_pos[2] + 150.0];
    let t_rx = 646_272_000.0;
    let t_rx_2 = 646_272_030.0;

    let mut igps = Vec::new();
    for lat in [30.0, 35.0, 40.0, 45.0, 50.0, 55.0, 60.0] {
        for lon in [-15.0, -10.0, -5.0, 0.0, 5.0, 10.0, 15.0, 20.0, 25.0] {
            igps.push(SbasIgp {
                lat_deg: lat,
                lon_deg: lon,
                vertical_delay_m: 2.5,
                give_variance_m2: Some(0.09),
                t0_j2000_s: t_rx,
            });
        }
    }
    let sbas_grid = rtklib_variance(SbasIonoGrid::new(igps, 1));

    let make_sp3_obs = |rx: [f64; 3], epoch: f64| -> (Vec<Observation>, Vec<DopplerObservation>) {
        let mut code_obs = Vec::new();
        let mut dop_obs = Vec::new();
        for sat_str in ["G08", "G10", "G16", "G18", "G20", "G21", "G26", "G27"] {
            let sat = GnssSatelliteId::from_str(sat_str).unwrap();
            let p = observables_predict(&sp3, sat, rx, epoch, PredictOptions::default()).unwrap();
            let sat_clk_m = p.sat_clock_s.unwrap_or(0.0) * C_M_S;
            code_obs.push(Observation {
                satellite_id: sat,
                pseudorange_m: p.geometric_range_m - sat_clk_m + 15.0,
            });
            dop_obs.push(DopplerObservation {
                satellite_id: sat,
                doppler_hz: p.doppler_hz,
                carrier_hz: F_L1_HZ,
                sat_clock_drift_s_s: 0.0,
            });
        }
        (code_obs, dop_obs)
    };
    let (obs1, dop1) = make_sp3_obs(rover_pos, t_rx);
    let (obs2, _) = make_sp3_obs(rover_pos, t_rx_2);

    let make_v3_inputs = |observations: Vec<Observation>, epoch: f64, with_sbas: bool| -> SolveInputs {
        let mut i = SolveInputs::default();
        i.observations = observations;
        i.t_rx_j2000_s = epoch;
        i.t_rx_second_of_day_s = 43_200.0 + (epoch - t_rx);
        i.day_of_year = 176.5;
        i.initial_guess = [rover_pos[0] + 10.0, rover_pos[1] - 10.0, rover_pos[2] + 5.0, 0.0];
        i.corrections = Corrections {
            ionosphere: true,
            troposphere: true,
        };
        i.klobuchar = KlobucharCoeffs {
            alpha: [1.1176e-08, 7.4506e-09, -5.9605e-08, -5.9605e-08],
            beta: [90112.0, 0.0, -196608.0, -65536.0],
        };
        i.galileo_nequick = Some(GalileoNequickCoeffs {
            ai0: 63.7,
            ai1: 0.25,
            ai2: 0.001,
        });
        if with_sbas {
            i.sbas_iono = Some(sbas_grid.clone());
        }
        i.met = SurfaceMet {
            pressure_hpa: 950.0,
            temperature_k: 280.0,
            relative_humidity: 0.3,
        };
        i.qzss_clock = QzssClock::Separate;
        i.troposphere_model = TroposphereModel::SaastamoinenNiell;
        i
    };

    let in1 = make_v3_inputs(obs1.clone(), t_rx, true);
    let in2 = make_v3_inputs(obs2.clone(), t_rx_2, true);
    let batch1 = solve_with_policy(&sp3, &in1, true, SolvePolicy::default()).unwrap();
    let batch2 = solve_with_policy(&sp3, &in2, true, SolvePolicy::default()).unwrap();

    let exact_epoch = ExactEpoch::new(646_272_000, 250_000_000_000_000_000).unwrap();
    let (obs_exact, _) = make_sp3_obs(rover_pos, exact_epoch.j2000_seconds());
    let mut in_exact = make_v3_inputs(obs_exact, exact_epoch.j2000_seconds(), true);
    in_exact.t_rx_j2000_s = exact_epoch.j2000_seconds();
    let exact_sol = solve_with_exact_epoch_and_policy(
        &sp3,
        &ExactSolveInputs {
            inputs: in_exact,
            receive_epoch: exact_epoch,
        },
        true,
        SolvePolicy::default(),
    )
    .unwrap();

    let dop_opts =
        DopplerVelocityOptions::default().with_earth_rotation(DopplerEarthRotation::RangeDerivative);
    let dop_sp3 =
        solve_with_doppler_velocity_with_options(&sp3, &in1, &dop1, true, dop_opts).unwrap();

    let mut esbc_opts = RinexSppOptions::default_for(&obs)
        .unwrap()
        .with_galileo_ionosphere(GalileoIonosphereModel::NequickG);
    esbc_opts.met = SurfaceMet::STANDARD_SEA_LEVEL;
    let esbc_epochs = spp_inputs_from_rinex_obs(&obs, &nav, &esbc_opts).unwrap();
    let mut nav_in = esbc_epochs[0].inputs.clone();
    nav_in.troposphere_model = TroposphereModel::SaastamoinenNiell;
    nav_in.qzss_clock = QzssClock::Separate;
    let nav_rx = [3_582_105.291, 532_589.7313, 5_232_754.8054];
    let mut nav_dop = Vec::new();
    for o in &nav_in.observations {
        if let Ok(p) = observables_predict(
            &nav,
            o.satellite_id,
            nav_rx,
            nav_in.t_rx_j2000_s,
            PredictOptions::default(),
        ) {
            nav_dop.push(DopplerObservation {
                satellite_id: o.satellite_id,
                doppler_hz: p.doppler_hz,
                carrier_hz: F_L1_HZ,
                sat_clock_drift_s_s: 0.0,
            });
        }
    }
    let dop_nav =
        solve_with_doppler_velocity_with_options(&nav, &nav_in, &nav_dop, true, dop_opts).unwrap();

    let (base_obs_raw, _) = make_sp3_obs(base_pos, t_rx);
    let base_dgnss: Vec<CodeObservation> = base_obs_raw
        .iter()
        .map(|o| CodeObservation::new(o.satellite_id.to_string(), o.pseudorange_m))
        .collect();
    let rover_dgnss: Vec<CodeObservation> = obs1
        .iter()
        .enumerate()
        .map(|(idx, o)| {
            let fault = if idx == 0 { 250.0 } else { 0.0 };
            CodeObservation::new(o.satellite_id.to_string(), o.pseudorange_m + fault)
        })
        .collect();
    let mut dgnss_in = SolveInputs::default();
    dgnss_in.t_rx_j2000_s = t_rx;
    dgnss_in.t_rx_second_of_day_s = 43_200.0;
    dgnss_in.day_of_year = 176.5;
    dgnss_in.initial_guess = [rover_pos[0] + 10.0, rover_pos[1] - 10.0, rover_pos[2] + 5.0, 0.0];
    dgnss_in.robust = Some(RobustConfig::default());
    dgnss_in.pseudorange_code = PseudorangeCode::IonosphereFree;
    dgnss_in.qzss_clock = QzssClock::Separate;
    let dgnss_v3 =
        dgnss_solve_position(&sp3, base_pos, &base_dgnss, &rover_dgnss, dgnss_in, true).unwrap();

    let mut static_opts = StaticSolveOptions::default();
    static_opts.initial_position_m = [rover_pos[0] + 10.0, rover_pos[1] - 10.0, rover_pos[2] + 5.0];
    static_opts.with_geodetic = true;
    static_opts.subproblem = TrustRegionSubproblem::SciPy;
    static_opts.qzss_clock = QzssClock::Separate;
    static_opts.troposphere_model = TroposphereModel::SaastamoinenNiell;
    let static_sp3 = solve_static(
        &sp3,
        &[
            StaticEpoch::from_solve_inputs(in1.clone()),
            StaticEpoch::from_solve_inputs(in2.clone()),
        ],
        static_opts.clone(),
    )
    .unwrap();
    let mut nav_static_opts = static_opts;
    nav_static_opts.initial_position_m = nav_rx;
    let mut nav_ep0 = esbc_epochs[0].inputs.clone();
    nav_ep0.troposphere_model = TroposphereModel::SaastamoinenNiell;
    nav_ep0.qzss_clock = QzssClock::Separate;
    let static_nav =
        solve_static(&nav, &[StaticEpoch::from_solve_inputs(nav_ep0)], nav_static_opts).unwrap();

    let dop_sp3_vel = dop_sp3.velocity.as_ref().unwrap();
    let dop_nav_vel = dop_nav.velocity.as_ref().unwrap();
    json!({
        "base_pos": base_pos.map(b),
        "rover_pos": rover_pos.map(b),
        "obs1": obs1.iter().map(|o| json!({"sat": o.satellite_id.to_string(), "pr": b(o.pseudorange_m)})).collect::<Vec<_>>(),
        "obs2": obs2.iter().map(|o| json!({"sat": o.satellite_id.to_string(), "pr": b(o.pseudorange_m)})).collect::<Vec<_>>(),
        "dop1": dop1.iter().map(|d| json!({"sat": d.satellite_id.to_string(), "doppler": b(d.doppler_hz)})).collect::<Vec<_>>(),
        "base_dgnss": base_dgnss.iter().map(|o| json!({"sat": o.satellite_id, "pr": b(o.pseudorange_m)})).collect::<Vec<_>>(),
        "rover_dgnss": rover_dgnss.iter().map(|o| json!({"sat": o.satellite_id, "pr": b(o.pseudorange_m)})).collect::<Vec<_>>(),
        "nav_dop": nav_dop.iter().map(|d| json!({"sat": d.satellite_id.to_string(), "doppler": b(d.doppler_hz)})).collect::<Vec<_>>(),
        "batch": [sol_json(&batch1), sol_json(&batch2)],
        "exact": sol_json(&exact_sol),
        "dop_sp3": {
            "position": [b(dop_sp3.receiver.position.x_m), b(dop_sp3.receiver.position.y_m), b(dop_sp3.receiver.position.z_m)],
            "velocity": dop_sp3_vel.velocity_m_s.map(b),
            "clock_drift": b(dop_sp3_vel.clock_drift_s_s),
        },
        "dop_nav": {
            "position": [b(dop_nav.receiver.position.x_m), b(dop_nav.receiver.position.y_m), b(dop_nav.receiver.position.z_m)],
            "velocity": dop_nav_vel.velocity_m_s.map(b),
            "clock_drift": b(dop_nav_vel.clock_drift_s_s),
        },
        "dgnss_v3": {
            "position": [b(dgnss_v3.solution.position.x_m), b(dgnss_v3.solution.position.y_m), b(dgnss_v3.solution.position.z_m)],
            "clock": b(dgnss_v3.solution.rx_clock_s),
            "baseline": b(dgnss_v3.baseline_m),
        },
        "static_sp3": [b(static_sp3.position.x_m), b(static_sp3.position.y_m), b(static_sp3.position.z_m)],
        "static_nav": [b(static_nav.position.x_m), b(static_nav.position.y_m), b(static_nav.position.z_m)],
    })
}

fn rinex_spp_v3_section(fixtures: &Path) -> Value {
    let nav = crate::rtklib_selection(BroadcastEphemeris::from_nav(
        &std::fs::read_to_string(fixtures.join("nav/ESBC00DNK_R_20201770000_01D_MN.rnx")).unwrap(),
    )
    .unwrap());
    let obs = RinexObs::parse(
        &std::fs::read_to_string(fixtures.join("obs/ESBC00DNK_R_20201770000_01D_30S_MO_trim.rnx"))
            .unwrap(),
    )
    .unwrap();
    let default_opts = crate::rtklib_options(&obs);
    let default_inputs = spp_inputs_from_rinex_obs(&obs, &nav, &default_opts).unwrap();
    let default_sol =
        solve_spp_from_rinex_obs(&nav, &obs, &default_opts, false, SolvePolicy::default()).unwrap();

    let mut custom_opts = default_opts.clone();
    custom_opts.signal_policy.codes.insert(
        GnssSystem::Gps,
        vec!["C1W".to_string(), "C1C".to_string()],
    );
    let allow: BTreeSet<GnssSatelliteId> = default_inputs[0]
        .inputs
        .observations
        .iter()
        .filter(|o| o.satellite_id.system == GnssSystem::Gps)
        .take(6)
        .map(|o| o.satellite_id)
        .collect();
    let allow_names: Vec<String> = allow.iter().map(|s| s.to_string()).collect();
    custom_opts.satellites = Some(allow);
    let custom_inputs = spp_inputs_from_rinex_obs(&obs, &nav, &custom_opts).unwrap();
    let custom_sol =
        solve_spp_from_rinex_obs(&nav, &obs, &custom_opts, false, SolvePolicy::default()).unwrap();
    let def_fix = default_sol[0].solution.as_ref().unwrap();
    let cus_fix = custom_sol[0].solution.as_ref().unwrap();
    assert_ne!(def_fix.position.x_m.to_bits(), cus_fix.position.x_m.to_bits());

    let msm = MsmMessage {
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
        signal_mask: 1u32 << (32 - 2),
        satellites: vec![
            MsmSatellite {
                id: 1,
                rough_range_ms: Some(70),
                rough_range_mod1: 512,
                extended_info: None,
                rough_phase_range_rate_m_s: None,
            },
            MsmSatellite {
                id: 2,
                rough_range_ms: Some(72),
                rough_range_mod1: 256,
                extended_info: None,
                rough_phase_range_rate_m_s: None,
            },
        ],
        signals: vec![
            MsmSignal {
                satellite_id: 1,
                signal_id: 2,
                fine_pseudorange: Some(10),
                fine_phase_range: Some(20),
                lock_time_indicator: Some(3),
                half_cycle_ambiguity: Some(false),
                cnr: Some(40),
                fine_phase_range_rate: None,
            },
            MsmSignal {
                satellite_id: 2,
                signal_id: 2,
                fine_pseudorange: Some(15),
                fine_phase_range: Some(25),
                lock_time_indicator: Some(3),
                half_cycle_ambiguity: Some(false),
                cnr: Some(42),
                fine_phase_range_rate: None,
            },
        ],
        trailing_bits: Vec::new(),
    };
    let mut rtcm_opts = RinexSppOptions::default_for(&obs).unwrap();
    rtcm_opts.satellites = Some(
        [GnssSatelliteId::from_str("E02").unwrap()]
            .into_iter()
            .collect(),
    );
    let civil = ObsEpochTime {
        year: 2020,
        month: 6,
        day: 25,
        hour: 0,
        minute: 0,
        second: 0.0,
    };
    let rtcm_rows = spp_inputs_from_rtcm_msm(&[msm], &nav, &rtcm_opts, |sys, tag| {
        (sys == GnssSystem::Galileo && tag == 345_600_000).then_some((646_315_200.0, civil))
    })
    .unwrap();

    json!({
        "allow_satellites": allow_names,
        "custom_obs_sats": custom_inputs[0].inputs.observations.iter().map(|o| o.satellite_id.to_string()).collect::<Vec<_>>(),
        "custom_obs_prs": custom_inputs[0].inputs.observations.iter().map(|o| b(o.pseudorange_m)).collect::<Vec<_>>(),
        "custom_sol": sol_json(cus_fix),
        "default_sol": sol_json(def_fix),
        "rtcm_sats": rtcm_rows[0].inputs.observations.iter().map(|o| o.satellite_id.to_string()).collect::<Vec<_>>(),
        "rtcm_prs": rtcm_rows[0].inputs.observations.iter().map(|o| b(o.pseudorange_m)).collect::<Vec<_>>(),
    })
}

fn tca_v2_section() -> Value {
    let start = JulianDate(2459025.0, 0.0);
    let end = JulianDate(2459025.0, 0.25);
    let finder = TcaFinderOptions::default();
    let candidates = find_tca_candidates_from_tles(
        TCA_P1, TCA_P2, TCA_S1, TCA_S2, start, end, finder,
    )
    .unwrap();
    let mut small_cov = [[0.0; 3]; 3];
    small_cov[0][0] = 0.01;
    small_cov[1][1] = 0.01;
    small_cov[2][2] = 0.01;
    let mut big_cov = [[0.0; 3]; 3];
    big_cov[0][0] = 100.0;
    big_cov[1][1] = 100.0;
    big_cov[2][2] = 100.0;

    let pc_primary_custom = TcaPcOptions::with_covariances(
        0.02,
        PcMethod::FosterEqualArea,
        small_cov,
        DEFAULT_TCA_POSITION_COVARIANCE_KM2,
    );
    let pc_secondary_custom = TcaPcOptions::with_covariances(
        0.02,
        PcMethod::FosterEqualArea,
        DEFAULT_TCA_POSITION_COVARIANCE_KM2,
        big_cov,
    );
    let conj_p = tca_collision_probability(candidates[0], pc_primary_custom).unwrap();
    let conj_s = tca_collision_probability(candidates[0], pc_secondary_custom).unwrap();
    let conj_both_def = tca_collision_probability(
        candidates[0],
        TcaPcOptions::with_default_covariance(0.02, PcMethod::FosterEqualArea),
    )
    .unwrap();
    assert_ne!(
        conj_p.collision_probability.pc.to_bits(),
        conj_both_def.collision_probability.pc.to_bits()
    );
    assert_ne!(
        conj_s.collision_probability.pc.to_bits(),
        conj_both_def.collision_probability.pc.to_bits()
    );

    let find_v2 = find_tca_conjunctions_from_tles(
        TcaTle::new(TCA_P1, TCA_P2),
        TcaTle::new(TCA_S1, TCA_S2),
        start,
        end,
        finder,
        pc_primary_custom,
    )
    .unwrap();
    let screen_v2 = screen_tca_conjunctions_from_tle_catalog_serial(
        TcaTle::new(TCA_P1, TCA_P2),
        &[TcaTle::new(TCA_S1, TCA_S2)],
        TcaWindow { start, end },
        1.0e9,
        finder,
        pc_secondary_custom,
    )
    .unwrap();

    let c6 = Covariance6::from_diagonal([1.0e-2; 6]).unwrap();
    let mut iopts = IntegratorOptions::default();
    iopts.method = None;
    iopts.abs_tol = 1e-9;
    iopts.rel_tol = 1e-9;
    iopts.initial_step = 1.0;
    iopts.min_step = 1e-3;
    iopts.max_step = 60.0;
    iopts.max_steps = 100_000;
    let base_prop = TcaPropagatedCovariancePcOptions::new(0.02, PcMethod::FosterEqualArea, c6, c6)
        .with_covariance_propagator(ForceModelKind::two_body_j2(), IntegratorKind::Dp54, iopts);
    let noisy_prop = base_prop.clone().with_process_noise(ProcessNoise::RtnAccelerationPsd {
        q_radial_km2_s3: 1.0e-11,
        q_transverse_km2_s3: 2.0e-11,
        q_normal_km2_s3: 3.0e-11,
    });
    let res_none = find_tca_conjunctions_with_propagated_covariance_from_tles(
        TcaTle::new(TCA_P1, TCA_P2),
        TcaTle::new(TCA_S1, TCA_S2),
        start,
        end,
        finder,
        base_prop,
    )
    .unwrap();
    let res_noisy = find_tca_conjunctions_with_propagated_covariance_from_tles(
        TcaTle::new(TCA_P1, TCA_P2),
        TcaTle::new(TCA_S1, TCA_S2),
        start,
        end,
        finder,
        noisy_prop,
    )
    .unwrap();
    assert_ne!(
        res_none[0].collision_probability.pc.to_bits(),
        res_noisy[0].collision_probability.pc.to_bits()
    );

    json!({
        "pc_primary_custom": b(conj_p.collision_probability.pc),
        "pc_secondary_custom": b(conj_s.collision_probability.pc),
        "find_v2_pcs": find_v2.iter().map(|c| b(c.collision_probability.pc)).collect::<Vec<_>>(),
        "screen_v2_pcs": screen_v2.iter().map(|h| b(h.conjunction.collision_probability.pc)).collect::<Vec<_>>(),
        "prop_none_pcs": res_none.iter().map(|c| b(c.collision_probability.pc)).collect::<Vec<_>>(),
        "prop_noisy_pcs": res_noisy.iter().map(|c| b(c.collision_probability.pc)).collect::<Vec<_>>(),
    })
}

fn orbit_fit_v3_section(fixtures: &Path) -> Value {
    let sp3 = Sp3::parse(&std::fs::read(fixtures.join("trimmed.sp3")).unwrap()).unwrap();
    let sat_id = GnssSatelliteId::from_str("G08").unwrap();
    let mut def_opts = OrbitFitOptions::default();
    let rep_def = fit_sp3_precise_orbit(&sp3, sat_id, &def_opts).unwrap();
    def_opts.geometry_thresholds = GeometryQualityThresholds {
        cond_cutoff: 1.0,
        gdop_cutoff: 0.1,
    };
    let rep_tight = fit_sp3_precise_orbit(&sp3, sat_id, &def_opts).unwrap();
    let f_def = &rep_def.fits[&sat_id];
    let f_tight = &rep_tight.fits[&sat_id];
    assert_ne!(
        format!("{:?}", f_def.geometry_quality.tier),
        format!("{:?}", f_tight.geometry_quality.tier)
    );
    json!({
        "default_tier": format!("{:?}", f_def.geometry_quality.tier),
        "tight_tier": format!("{:?}", f_tight.geometry_quality.tier),
        "tight_pos": f_tight.initial_state.position_km.as_slice().iter().map(|v| b(*v)).collect::<Vec<_>>(),
        "tight_vel": f_tight.initial_state.velocity_km_s.as_slice().iter().map(|v| b(*v)).collect::<Vec<_>>(),
        "tight_cond": b(f_tight.geometry_quality.condition_number),
        "tight_gdop": b(f_tight.geometry_quality.gdop),
    })
}

fn fusion_section(fixtures: &Path) -> Value {
    let pos0 = [4_000_000.0, 3_000_000.0, 4_000_000.0];
    let vel0 = [10.0, -5.0, 2.0];
    let att0 = [[1.0, 0.0, 0.0], [0.0, 1.0, 0.0], [0.0, 0.0, 1.0]];
    let nav0 = NavState::new(0.0, pos0, vel0, att0).unwrap();
    let diag15 = [
        10.0, 10.0, 10.0, 1.0, 1.0, 1.0, 0.01, 0.01, 0.01, 1e-4, 1e-4, 1e-4, 1e-6, 1e-6, 1e-6,
    ];
    let state0 = InsFilterState::from_diagonal(nav0, ErrorStateLayout::Fifteen, &diag15).unwrap();
    let imu_spec = ImuSpec::preset(ImuGrade::Mems);

    let mut cfg = InertialFilterConfig::new(imu_spec).unwrap();
    cfg.imu_model = ImuErrorModel {
        bias: ImuBias {
            accel_mps2: [0.05, -0.02, 0.01],
            gyro_rps: [0.001, -0.002, 0.0005],
        },
        calibration: ImuCalibration {
            accel_scale_misalignment: [
                [0.002, 0.0001, -0.0001],
                [-0.0001, -0.001, 0.0002],
                [0.0002, -0.0002, 0.0015],
            ],
            gyro_scale_misalignment: [
                [0.001, 0.0, 0.0],
                [0.0, -0.001, 0.0],
                [0.0, 0.0, 0.002],
            ],
        },
    };
    cfg.imu_to_body_dcm = [[0.0, -1.0, 0.0], [1.0, 0.0, 0.0], [0.0, 0.0, 1.0]];
    cfg.loose.lever_arm_body_m = [0.5, -0.25, 0.3];
    cfg.loose.fix_status_weighting = GnssFixStatusWeighting {
        single_sigma_multiplier: 2.0,
        float_sigma_multiplier: 1.5,
        fixed_sigma_multiplier: 0.75,
    };
    cfg.loose.prediction_adaptation = Some(YangPredictionAdaptiveFactor {
        threshold: 0.2,
        outlier_gate_probability: 0.99,
    });
    cfg.loose.stationary_updates = Some(StationaryUpdateConfig::new(
        StationaryDetectorConfig::new(3, 0.25, 0.05),
        0.02,
        0.002,
    ));
    cfg.loose.non_holonomic = Some(NonHolonomicConstraintConfig::new(0.1, 0.1, 1.0, 0.5));
    cfg.tight.lever_arm_body_m = [0.4, 0.1, -0.2];

    let sample = ImuSample::rate(0.1, [0.1, -0.2, 9.8], [0.01, -0.02, 0.03]);
    let cov_gnss = vec![
        vec![4.0, 0.0, 0.0],
        vec![0.0, 4.0, 0.0],
        vec![0.0, 0.0, 9.0],
    ];
    let fix = GnssFixMeasurement {
        t_j2000_s: 0.1,
        position_ecef_m: [pos0[0] + 5.0, pos0[1] - 3.5, pos0[2] + 2.5],
        velocity_ecef_mps: None,
        covariance: cov_gnss,
        fix_status: GnssFixStatus::Float,
        satellites_used: 8,
        solution_valid: true,
    };

    let run_ekf_loose = |c: InertialFilterConfig| -> ([u64; 3], [u64; 3], u64) {
        let mut f = InertialFilter::with_config(state0.clone(), c).unwrap();
        f.propagate(sample).unwrap();
        let u = f.update_loose(&fix).unwrap();
        (
            f.state().nominal.position_ecef_m.map(f64::to_bits),
            f.state().nominal.velocity_ecef_mps.map(f64::to_bits),
            u.nis.to_bits(),
        )
    };

    let mut ekf = InertialFilter::with_config(state0.clone(), cfg.clone()).unwrap();
    ekf.propagate(sample).unwrap();
    let ekf_upd = ekf.update_loose(&fix).unwrap();
    let ekf_pos = ekf.state().nominal.position_ecef_m;
    let ekf_vel = ekf.state().nominal.velocity_ecef_mps;
    let ekf_sig = (
        ekf_pos.map(f64::to_bits),
        ekf_vel.map(f64::to_bits),
        ekf_upd.nis.to_bits(),
    );

    // Confirm each active loose/IMU field alters the engine output bits.
    let mut no_imu_model = cfg.clone();
    no_imu_model.imu_model = ImuErrorModel::default();
    assert_ne!(run_ekf_loose(no_imu_model), ekf_sig);

    let mut no_dcm = cfg.clone();
    no_dcm.imu_to_body_dcm = [[1.0, 0.0, 0.0], [0.0, 1.0, 0.0], [0.0, 0.0, 1.0]];
    assert_ne!(run_ekf_loose(no_dcm), ekf_sig);

    let mut no_loose_lever = cfg.clone();
    no_loose_lever.loose.lever_arm_body_m = [0.0; 3];
    assert_ne!(run_ekf_loose(no_loose_lever), ekf_sig);

    let mut no_fix_weight = cfg.clone();
    no_fix_weight.loose.fix_status_weighting = GnssFixStatusWeighting::default();
    assert_ne!(run_ekf_loose(no_fix_weight), ekf_sig);

    let mut no_adapt = cfg.clone();
    no_adapt.loose.prediction_adaptation = None;
    assert_ne!(run_ekf_loose(no_adapt), ekf_sig);

    // Non-holonomic constraint update on the moving EKF state.
    let nhc_upd = ekf
        .update_non_holonomic()
        .unwrap()
        .expect("non-holonomic update must apply");
    assert!(nhc_upd.applied);
    let nhc_pos = ekf.state().nominal.position_ecef_m;
    let nhc_vel = ekf.state().nominal.velocity_ecef_mps;
    assert_ne!(nhc_vel.map(f64::to_bits), ekf_vel.map(f64::to_bits));

    let mut no_nhc_cfg = cfg.clone();
    no_nhc_cfg.loose.non_holonomic = None;
    let mut no_nhc = InertialFilter::with_config(state0.clone(), no_nhc_cfg).unwrap();
    no_nhc.propagate(sample).unwrap();
    no_nhc.update_loose(&fix).unwrap();
    assert!(no_nhc.update_non_holonomic().unwrap().is_none());

    let mut alt_nhc_cfg = cfg.clone();
    alt_nhc_cfg.loose.non_holonomic = Some(NonHolonomicConstraintConfig::new(0.2, 0.2, 1.0, 0.5));
    let mut alt_nhc = InertialFilter::with_config(state0.clone(), alt_nhc_cfg).unwrap();
    alt_nhc.propagate(sample).unwrap();
    alt_nhc.update_loose(&fix).unwrap();
    let alt_nhc_upd = alt_nhc.update_non_holonomic().unwrap().unwrap();
    assert_ne!(alt_nhc_upd.nis.to_bits(), nhc_upd.nis.to_bits());

    // Stationary update over WindowLen = 3 stationary IMU samples.
    let stat_pos0 = [6_378_137.0, 0.0, 0.0];
    let stat_vel0 = [0.05, -0.04, 0.03];
    let stat_nav0 = NavState::new(0.0, stat_pos0, stat_vel0, att0).unwrap();
    let stat_state0 =
        InsFilterState::from_diagonal(stat_nav0, ErrorStateLayout::Fifteen, &diag15).unwrap();
    let mut stat_cfg = InertialFilterConfig::new(imu_spec).unwrap();
    stat_cfg.loose.stationary_updates = Some(StationaryUpdateConfig::new(
        StationaryDetectorConfig::new(3, 0.25, 0.05),
        0.02,
        0.002,
    ));
    let stat_samples = [
        ImuSample::rate(0.1, [9.78, 0.0, 0.0], [0.001, -0.0005, 0.0002]),
        ImuSample::rate(0.2, [9.78, 0.0, 0.0], [0.001, -0.0005, 0.0002]),
        ImuSample::rate(0.3, [9.78, 0.0, 0.0], [0.001, -0.0005, 0.0002]),
    ];
    let mut stat_filter =
        InertialFilter::with_config(stat_state0.clone(), stat_cfg.clone()).unwrap();
    stat_filter.propagate(stat_samples[0]).unwrap();
    stat_filter.propagate(stat_samples[1]).unwrap();
    assert!(stat_filter.update_stationary().unwrap().is_none());
    stat_filter.propagate(stat_samples[2]).unwrap();
    let stat_upd = stat_filter
        .update_stationary()
        .unwrap()
        .expect("stationary update must apply after WindowLen samples");
    assert!(stat_upd.applied);
    let stat_pos = stat_filter.state().nominal.position_ecef_m;
    let stat_vel = stat_filter.state().nominal.velocity_ecef_mps;
    let stat_gyro_bias = stat_filter.state().nominal.gyro_bias_rps;

    let no_stat_cfg = InertialFilterConfig::new(imu_spec).unwrap();
    let mut no_stat = InertialFilter::with_config(stat_state0.clone(), no_stat_cfg).unwrap();
    for s in stat_samples {
        no_stat.propagate(s).unwrap();
    }
    assert!(no_stat.update_stationary().unwrap().is_none());

    let mut alt_stat_cfg = stat_cfg.clone();
    alt_stat_cfg.loose.stationary_updates = Some(StationaryUpdateConfig::new(
        StationaryDetectorConfig::new(3, 0.25, 0.05),
        0.04,
        0.004,
    ));
    let mut alt_stat = InertialFilter::with_config(stat_state0, alt_stat_cfg).unwrap();
    for s in stat_samples {
        alt_stat.propagate(s).unwrap();
    }
    let alt_stat_upd = alt_stat.update_stationary().unwrap().unwrap();
    assert_ne!(alt_stat_upd.nis.to_bits(), stat_upd.nis.to_bits());

    // Tight-coupled SP3 update exercising TightLeverArmBodyM.
    let sp3 = Sp3::parse(&std::fs::read(fixtures.join("trimmed.sp3")).unwrap()).unwrap();
    let t_tight = 646_272_000.0;
    let tight_pos0 = [4_484_537.56180868, 550_328.016017378, 4_487_719.615357698];
    let tight_nav0 = NavState::new(t_tight, tight_pos0, vel0, att0).unwrap();
    let tight_state0 =
        InsFilterState::from_diagonal(tight_nav0, ErrorStateLayout::Fifteen, &diag15).unwrap();
    let mut tight_obs = Vec::new();
    let mut tight_obs_json = Vec::new();
    for sat_str in ["G08", "G10", "G16", "G18", "G20", "G21", "G26", "G27"] {
        let sat = GnssSatelliteId::from_str(sat_str).unwrap();
        let p = observables_predict(&sp3, sat, tight_pos0, t_tight, PredictOptions::default())
            .unwrap();
        let sat_clk_m = p.sat_clock_s.unwrap_or(0.0) * C_M_S;
        let pr_m = p.geometric_range_m - sat_clk_m + 15.0;
        let sigma_m = 2.0;
        tight_obs.push(TightGnssObservation::pseudorange(sat, pr_m, sigma_m).unwrap());
        tight_obs_json.push(json!({
            "sat": sat_str,
            "pseudorange_m": b(pr_m),
            "sigma_m": b(sigma_m),
        }));
    }
    let tight_epoch = TightGnssEpoch::new(t_tight, tight_obs).unwrap();

    let mut tight_cfg = InertialFilterConfig::new(imu_spec).unwrap();
    tight_cfg.tight.lever_arm_body_m = [0.4, 0.1, -0.2];
    let mut tight_filter =
        InertialFilter::with_config(tight_state0.clone(), tight_cfg).unwrap();
    let tight_upd = tight_filter.update_tight(&sp3, &tight_epoch).unwrap();
    assert!(tight_upd.applied);

    let tight_zero_cfg = InertialFilterConfig::new(imu_spec).unwrap();
    let mut tight_zero = InertialFilter::with_config(tight_state0, tight_zero_cfg).unwrap();
    let tight_zero_upd = tight_zero.update_tight(&sp3, &tight_epoch).unwrap();
    assert_ne!(
        tight_filter.state().nominal.position_ecef_m.map(f64::to_bits),
        tight_zero.state().nominal.position_ecef_m.map(f64::to_bits),
    );
    assert_ne!(tight_upd.nis.to_bits(), tight_zero_upd.nis.to_bits());

    let mut ukf_cfg = InertialFilterConfig::new(imu_spec).unwrap();
    ukf_cfg.filter_kind = FusionFilterKind::Ukf;
    ukf_cfg.loose.lever_arm_body_m = [0.5, -0.25, 0.3];
    let mut ukf_default_transform =
        InertialFilter::with_config(state0.clone(), ukf_cfg.clone()).unwrap();
    ukf_default_transform.propagate(sample).unwrap();
    let ukf_def_upd = ukf_default_transform.update_loose(&fix).unwrap();

    let mut transform = UnscentedTransformOptions::default();
    transform.alpha = 0.1;
    transform.beta = 2.5;
    transform.kappa = 1.0;
    ukf_cfg.ukf_update_options.transform = transform;
    let mut ukf = InertialFilter::with_config(state0, ukf_cfg).unwrap();
    ukf.propagate(sample).unwrap();
    let ukf_upd = ukf.update_loose(&fix).unwrap();
    assert_ne!(ukf_upd.nis.to_bits(), ukf_def_upd.nis.to_bits());

    json!({
        "ekf_pos": ekf_pos.map(b),
        "ekf_vel": ekf_vel.map(b),
        "ekf_nis": b(ekf_upd.nis),
        "nhc_pos": nhc_pos.map(b),
        "nhc_vel": nhc_vel.map(b),
        "nhc_nis": b(nhc_upd.nis),
        "stationary_pos": stat_pos.map(b),
        "stationary_vel": stat_vel.map(b),
        "stationary_gyro_bias": stat_gyro_bias.map(b),
        "stationary_nis": b(stat_upd.nis),
        "tight_epoch": b(t_tight),
        "tight_obs": tight_obs_json,
        "tight_pos": tight_filter.state().nominal.position_ecef_m.map(b),
        "tight_vel": tight_filter.state().nominal.velocity_ecef_mps.map(b),
        "tight_clock_bias_m": b(tight_filter.tight_clock_state().unwrap().bias_m),
        "tight_nis": b(tight_upd.nis),
        "ukf_pos": ukf.state().nominal.position_ecef_m.map(b),
        "ukf_vel": ukf.state().nominal.velocity_ecef_mps.map(b),
        "ukf_nis": b(ukf_upd.nis),
    })
}

fn sp3_merge_continuity_section(fixtures: &Path) -> Value {
    let sp3 = Sp3::parse(&std::fs::read(fixtures.join("trimmed.sp3")).unwrap()).unwrap();
    let mut opts = MergeOptions::default();
    opts.min_agree = 1;
    let cont = ContinuityOptions::new(Some(SpeedBound::ExplicitMaxSpeed(1500.0)), None).unwrap();
    opts.verify_continuity = Some(cont);
    let (_combined, report) = merge_sp3(&[sp3], &opts).unwrap();
    let mc = report.continuity.as_ref().unwrap();
    let mut speed_defects = Vec::new();
    for d in &mc.report.defects {
        if let ContinuityDefect::SpeedBound {
            sat,
            from_j2000_s,
            to_j2000_s,
            interval_s,
            displacement_m,
            implied_speed_m_s,
            bound_m_s,
        } = d
        {
            speed_defects.push(json!({
                "sat": sat.to_string(),
                "from_j2000_s": b(*from_j2000_s),
                "to_j2000_s": b(*to_j2000_s),
                "interval_s": b(*interval_s),
                "displacement_m": b(*displacement_m),
                "implied_speed_m_s": b(*implied_speed_m_s),
                "bound_m_s": b(*bound_m_s),
            }));
        }
    }
    assert!(!speed_defects.is_empty());
    json!({
        "attested": mc.attested(),
        "pairs_checked": mc.report.pairs_checked,
        "residuals_checked": mc.report.residuals_checked,
        "residuals_skipped": mc.report.residuals_skipped,
        "defects_count": mc.report.defects.len(),
        "violations_count": mc.violations.len(),
        "first_speed_defect": speed_defects[0],
    })
}

fn space_weather_policy_section() -> Value {
    let table = Arc::new(parse_csv(MONTHLY_SW_CSV).unwrap().value);
    let lenient = SpaceWeatherPolicy::lenient();
    let epoch_s = j2000_seconds(2024, 6, 15, 12, 0, 0.0);
    let sample = table.sample_at_with_policy(epoch_s, lenient).unwrap();

    let drag_state = CartesianState::new(epoch_s, [6778.137, 0.0, 0.0], [0.0, 7.6686, 0.0]);
    let drag = DragParameters::from_bc_factor_m2_kg(
        0.02,
        SpaceWeather::default(),
        DragForce::DEFAULT_REENTRY_ALTITUDE_KM,
    )
    .unwrap();
    let drag_force = SourcedDragForce::new(
        drag,
        SpaceWeatherSource::TableWithPolicy(table.clone(), lenient),
    );
    let accel = drag_force
        .acceleration(&drag_state, &PropagationContext::default())
        .unwrap();

    let decay_state = CartesianState::new(epoch_s, [6528.137, 0.0, 0.0], [0.0, 7.814, 0.0]);
    let mut decay_cfg = DecayConfig::new(drag);
    decay_cfg.force_model = sidereon_core::astro::propagator::driver::PropagationForceModel::TwoBody;
    decay_cfg.scan_step_s = 30.0;
    decay_cfg.max_duration_s = 86_400.0;
    let source = SpaceWeatherSource::TableWithPolicy(table.clone(), lenient);
    let decay = estimate_decay_with_source(decay_state, &decay_cfg, &source).unwrap();
    let decay_ctx = estimate_decay_with_source_and_context(
        decay_state,
        &decay_cfg,
        &source,
        &PropagationContext::default(),
    )
    .unwrap();
    assert_eq!(
        decay.time_to_decay_s.to_bits(),
        decay_ctx.time_to_decay_s.to_bits()
    );

    let fit_drag = DragParameters::from_bc_factor_m2_kg(
        0.025,
        SpaceWeather::default(),
        DragForce::DEFAULT_REENTRY_ALTITUDE_KM,
    )
    .unwrap();
    let true_state = CartesianState::new(epoch_s, [6678.137, 0.0, 0.0], [0.0, 7.7258, 0.0]);
    let prop = StatePropagator {
        initial: true_state,
        force_model: ForceModelKind::TwoBody {
            mu_km3_s2: MU_EARTH,
        },
        integrator: IntegratorKind::Dp54,
        options: IntegratorOptions::default(),
        drag: Some(fit_drag),
        space_weather: Some(source.clone()),
    };
    let epochs: Vec<f64> = (0..16).map(|i| epoch_s + (i as f64) * 120.0).collect();
    let truth_states = prop.ephemeris(&epochs).unwrap();
    let mut obs_samples = Vec::new();
    let mut obs_json = Vec::new();
    for st in &truth_states {
        let pos_m = [
            st.position_km[0] * 1000.0,
            st.position_km[1] * 1000.0,
            st.position_km[2] * 1000.0,
        ];
        obs_samples.push(InertialPositionSample {
            epoch: Instant::from_nanos(TimeScale::Tdb, (st.epoch_tdb_seconds as i128) * 1_000_000_000),
            position_gcrf_m: pos_m,
        });
        obs_json.push(json!({"t_s": b(st.epoch_tdb_seconds), "pos_m": pos_m.map(b)}));
    }
    let mut fit_opts = OrbitParameterFitOptions::default();
    fit_opts.force_model = ForceModelKind::TwoBody {
        mu_km3_s2: MU_EARTH,
    };
    fit_opts.drag = Some(fit_drag);
    fit_opts.space_weather = Some(source);
    fit_opts.integrator_options.max_steps = 50_000;
    let seed = CartesianState::new(
        epoch_s,
        [
            true_state.position_km[0] + 0.01,
            true_state.position_km[1] - 0.005,
            true_state.position_km[2] + 0.003,
        ],
        [
            true_state.velocity_km_s[0] + 0.0001,
            true_state.velocity_km_s[1] - 0.00005,
            true_state.velocity_km_s[2] - 0.0001,
        ],
    );
    let fit = fit_inertial_orbit_parameters(
        &obs_samples,
        GnssSatelliteId::from_str("G01").unwrap(),
        Some(seed),
        &fit_opts,
    )
    .unwrap();

    json!({
        "epoch_s": b(epoch_s),
        "sample_f107": b(sample.space_weather.f107),
        "sample_f107a": b(sample.space_weather.f107a),
        "sample_ap": b(sample.space_weather.ap),
        "drag_accel": accel.as_slice().iter().map(|v| b(*v)).collect::<Vec<_>>(),
        "decay_time_s": b(decay.time_to_decay_s),
        "decay_alt_km": b(decay.reentry_altitude_km),
        "decay_pos_km": decay.reentry_state.position_km.as_slice().iter().map(|v| b(*v)).collect::<Vec<_>>(),
        "fit_obs": obs_json,
        "fit_pos_km": fit.initial_state.position_km.as_slice().iter().map(|v| b(*v)).collect::<Vec<_>>(),
        "fit_vel_km_s": fit.initial_state.velocity_km_s.as_slice().iter().map(|v| b(*v)).collect::<Vec<_>>(),
    })
}

pub fn satellite_event_report_json(report: &SatelliteEventReport) -> Value {
    let satellites: Vec<Value> = report
        .satellites
        .iter()
        .map(|(sat, timeline)| {
            let events: Vec<Value> = timeline
                .events
                .iter()
                .map(|event| {
                    let evidence: Vec<Value> = event
                        .evidence
                        .iter()
                        .map(|item| match item {
                            EventEvidence::ArcFitResidual {
                                rms_3d_m,
                                bound_m,
                                samples,
                                ..
                            } => json!({
                                "kind": "ArcFitResidual",
                                "rms_3d_m": b(*rms_3d_m),
                                "bound_m": b(*bound_m),
                                "samples": samples,
                            }),
                            other => json!({ "kind": format!("{other:?}") }),
                        })
                        .collect();
                    json!({
                        "kind": format!("{:?}", event.kind),
                        "start": b(event.start_j2000_s),
                        "end": opt_b(event.end_j2000_s),
                        "evidence": evidence,
                    })
                })
                .collect();
            let untested: Vec<Value> = timeline
                .untested
                .iter()
                .map(|span| {
                    json!({
                        "start": b(span.start_j2000_s),
                        "end": b(span.end_j2000_s),
                        "reason": format!("{:?}", span.reason),
                    })
                })
                .collect();
            json!({
                "satellite": sat.to_string(),
                "first": b(timeline.first_j2000_s),
                "last": b(timeline.last_j2000_s),
                "events": events,
                "untested": untested,
            })
        })
        .collect();
    json!({ "satellites": satellites })
}

/// SP3 orbit events with custom gap-fit orbit options that carry geometry
/// thresholds. The gap-fit test keeps only the RMS residual of each fit
/// (`fit_gaps` in the engine's `satellite_events/orbit.rs`), and the rank test
/// that can fail a fit does not read the thresholds, so the report with tight
/// thresholds equals the report with the default ones; the generator asserts
/// that equality.
fn sp3_orbit_events_v2_section(fixtures: &Path) -> Value {
    let products: Vec<Sp3> = [
        "sp3/IGS0OPSFIN_20240040000_01D_15M_ORB_G03_G04_G05.SP3",
        "sp3/IGS0OPSFIN_20240050000_01D_15M_ORB_G03_G04_G05.SP3",
        "sp3/IGS0OPSFIN_20240060000_01D_15M_ORB_G03_G04_G05.SP3",
    ]
    .iter()
    .map(|name| Sp3::parse(&std::fs::read(fixtures.join(name)).unwrap()).unwrap())
    .collect();
    let refs: Vec<&Sp3> = products.iter().collect();
    let thresholds = GeometryQualityThresholds {
        cond_cutoff: 1.0,
        gdop_cutoff: 0.1,
    };
    let mut gap = GapFitOptions::default();
    gap.fit.geometry_thresholds = thresholds;
    let mut options = Sp3OrbitEventOptions::default();
    options.gap_fit = Some(gap);
    let report = sp3_orbit_events(&refs, &options).unwrap();
    let default_report = sp3_orbit_events(&refs, &Sp3OrbitEventOptions::default()).unwrap();
    assert_eq!(report, default_report);
    let arc_fit_events = report
        .satellites
        .values()
        .flat_map(|timeline| timeline.events.iter())
        .flat_map(|event| event.evidence.iter())
        .filter(|item| matches!(item, EventEvidence::ArcFitResidual { .. }))
        .count();
    assert!(arc_fit_events > 0);
    json!({
        "cond_cutoff": b(thresholds.cond_cutoff),
        "gdop_cutoff": b(thresholds.gdop_cutoff),
        "report": satellite_event_report_json(&report),
    })
}

fn sp3_batch_v3_serial_obs(
    sp3: &Sp3,
    rx: [f64; 3],
    epoch: f64,
    satellites: &[&str],
) -> Vec<Observation> {
    satellites
        .iter()
        .map(|sat_str| {
            let sat = GnssSatelliteId::from_str(sat_str).unwrap();
            let p = observables_predict(sp3, sat, rx, epoch, PredictOptions::default()).unwrap();
            let sat_clk_m = p.sat_clock_s.unwrap_or(0.0) * C_M_S;
            Observation {
                satellite_id: sat,
                pseudorange_m: p.geometric_range_m - sat_clk_m + 15.0,
            }
        })
        .collect()
}

/// Serial SPP batch whose epochs each carry their own Galileo NeQuick-G
/// coefficients, SBAS grid, QZSS clock, troposphere model, geodetic flag, and
/// solve policy. Receiver near Tokyo on 2020-06-25 01:00 GPST, so that GPS,
/// Galileo, and QZSS satellites are all in view of the multi-constellation
/// product. Each contrast solve changes one field of one epoch and must change
/// the solution bits.
fn spp_batch_v3_serial_section(fixtures: &Path) -> Value {
    let sp3 = Sp3::parse(
        &std::fs::read(fixtures.join("rtk/GBM0MGXRAP_20201770000_01D_05M_ORB_120epoch.sp3"))
            .unwrap(),
    )
    .unwrap();
    let rx_geo = Wgs84Geodetic::new(35.68_f64.to_radians(), 139.77_f64.to_radians(), 40.0).unwrap();
    let rx = geodetic_to_itrf(rx_geo).unwrap().as_array();
    let t0 = 646_318_800.0;
    let epochs = [t0, t0 + 30.0, t0 + 60.0];

    let candidates: Vec<String> = sp3
        .satellites()
        .iter()
        .map(|sat| sat.to_string())
        .filter(|name| name.starts_with('G') || name.starts_with('E') || name.starts_with('J'))
        .collect();
    let visible: Vec<String> = candidates
        .into_iter()
        .filter(|name| {
            let sat = GnssSatelliteId::from_str(name).unwrap();
            epochs.iter().all(|epoch| {
                observables_predict(&sp3, sat, rx, *epoch, PredictOptions::default())
                    .map(|p| p.elevation_deg > 15.0 && p.sat_clock_s.is_some())
                    .unwrap_or(false)
            })
        })
        .collect();
    let visible_refs: Vec<&str> = visible.iter().map(String::as_str).collect();
    assert!(visible_refs.iter().filter(|s| s.starts_with('E')).count() >= 3);
    assert!(visible_refs.iter().any(|s| s.starts_with('J')));

    let mut igps = Vec::new();
    for lat in [20.0, 25.0, 30.0, 35.0, 40.0, 45.0, 50.0] {
        for lon in [120.0, 125.0, 130.0, 135.0, 140.0, 145.0, 150.0, 155.0, 160.0] {
            igps.push(SbasIgp {
                lat_deg: lat,
                lon_deg: lon,
                vertical_delay_m: 3.25,
                give_variance_m2: Some(0.16),
                t0_j2000_s: t0,
            });
        }
    }
    let grid = rtklib_variance(SbasIonoGrid::new(igps, 2));

    let base_inputs = |epoch: f64| -> SolveInputs {
        let mut i = SolveInputs::default();
        i.observations = sp3_batch_v3_serial_obs(&sp3, rx, epoch, &visible_refs);
        i.t_rx_j2000_s = epoch;
        i.t_rx_second_of_day_s = 3_600.0 + (epoch - t0);
        i.day_of_year = 177.0 + (3_600.0 + (epoch - t0)) / 86_400.0;
        i.initial_guess = [rx[0] + 40.0, rx[1] - 25.0, rx[2] + 30.0, 0.0];
        i.corrections = Corrections {
            ionosphere: true,
            troposphere: true,
        };
        i.klobuchar = KlobucharCoeffs {
            alpha: [4.6566e-09, 1.4901e-08, -5.9605e-08, -1.1921e-07],
            beta: [81920.0, 98304.0, -65536.0, -524290.0],
        };
        i.met = SurfaceMet {
            pressure_hpa: 1005.0,
            temperature_k: 296.0,
            relative_humidity: 0.7,
        };
        i.troposphere_model = TroposphereModel::Rtklib;
        i
    };
    let nequick = GalileoNequickCoeffs {
        ai0: 28.25,
        ai1: 0.0078125,
        ai2: 0.010071,
    };

    // Epoch 0: NeQuick-G for Galileo, separate QZSS clock, Saastamoinen with
    // Niell mapping, geodetic output, default policy.
    let mut e0 = base_inputs(epochs[0]);
    e0.galileo_nequick = Some(nequick);
    e0.qzss_clock = QzssClock::Separate;
    e0.troposphere_model = TroposphereModel::SaastamoinenNiell;
    // Epoch 1: the SBAS grid, which takes precedence over NeQuick-G; no
    // geodetic output.
    let mut e1 = base_inputs(epochs[1]);
    e1.galileo_nequick = Some(nequick);
    e1.sbas_iono = Some(grid.clone());
    // Epoch 2: a maximum GDOP that no geometry meets.
    let e2 = base_inputs(epochs[2]);
    let mut strict_validation = SolutionValidationOptions::default();
    strict_validation.max_gdop = Some(0.5);
    let strict = SolvePolicy {
        validation: strict_validation,
        coarse_search_seeds: None,
    };

    let s0 = solve_with_policy(&sp3, &e0, true, SolvePolicy::default()).unwrap();
    let s1 = solve_with_policy(&sp3, &e1, false, SolvePolicy::default()).unwrap();
    let e2_strict = solve_with_policy(&sp3, &e2, false, strict);
    assert!(e2_strict.is_err());
    let s2 = solve_with_policy(&sp3, &e2, false, SolvePolicy::default()).unwrap();
    assert!(s0.geodetic.is_some());
    assert!(s1.geodetic.is_none());

    let mut e0_no_nequick = e0.clone();
    e0_no_nequick.galileo_nequick = None;
    let mut e0_qzss_gps = e0.clone();
    e0_qzss_gps.qzss_clock = QzssClock::Gps;
    let mut e0_rtklib_tropo = e0.clone();
    e0_rtklib_tropo.troposphere_model = TroposphereModel::Rtklib;
    let mut e1_no_sbas = e1.clone();
    e1_no_sbas.sbas_iono = None;
    let c_no_nequick = solve_with_policy(&sp3, &e0_no_nequick, true, SolvePolicy::default()).unwrap();
    let c_qzss_gps = solve_with_policy(&sp3, &e0_qzss_gps, true, SolvePolicy::default()).unwrap();
    let c_rtklib_tropo =
        solve_with_policy(&sp3, &e0_rtklib_tropo, true, SolvePolicy::default()).unwrap();
    let c_no_sbas = solve_with_policy(&sp3, &e1_no_sbas, false, SolvePolicy::default()).unwrap();
    for (base, contrast) in [
        (&s0, &c_no_nequick),
        (&s0, &c_qzss_gps),
        (&s0, &c_rtklib_tropo),
        (&s1, &c_no_sbas),
    ] {
        assert_ne!(
            base.position.x_m.to_bits(),
            contrast.position.x_m.to_bits()
        );
    }

    json!({
        "t0": b(t0),
        "rx": rx.map(b),
        "satellites": visible,
        "obs": epochs.iter().map(|epoch| {
            sp3_batch_v3_serial_obs(&sp3, rx, *epoch, &visible_refs)
                .iter()
                .map(|o| json!({"sat": o.satellite_id.to_string(), "pr": b(o.pseudorange_m)}))
                .collect::<Vec<_>>()
        }).collect::<Vec<_>>(),
        "e0": sol_json(&s0),
        "e0_geodetic": s0.geodetic.map(|g| [b(g.lat_rad), b(g.lon_rad), b(g.height_m)]),
        "e1": sol_json(&s1),
        "e2_strict_error": format!("{:?}", e2_strict.unwrap_err()),
        "e2": sol_json(&s2),
        "e0_no_nequick": sol_json(&c_no_nequick),
        "e0_qzss_gps": sol_json(&c_qzss_gps),
        "e0_rtklib_tropo": sol_json(&c_rtklib_tropo),
        "e1_no_sbas": sol_json(&c_no_sbas),
    })
}

/// V3 epoch inputs assembled from a RINEX file with NeQuick-G for Galileo, a
/// separate QZSS clock, and Saastamoinen with Niell mapping. The file's
/// epoch has Galileo but no QZSS observations, so the NeQuick-G coefficients
/// and the troposphere model each change the solution and the QZSS clock does
/// not; the generator asserts all three.
fn rinex_epoch_inputs_v3_section(fixtures: &Path) -> Value {
    let nav = crate::rtklib_selection(BroadcastEphemeris::from_nav(
        &std::fs::read_to_string(fixtures.join("nav/ESBC00DNK_R_20201770000_01D_MN.rnx")).unwrap(),
    )
    .unwrap());
    let obs = RinexObs::parse(
        &std::fs::read_to_string(fixtures.join("obs/ESBC00DNK_R_20201770000_01D_30S_MO_trim.rnx"))
            .unwrap(),
    )
    .unwrap();
    let mut options = RinexSppOptions::default_for(&obs)
        .unwrap()
        .with_galileo_ionosphere(GalileoIonosphereModel::NequickG);
    options.qzss_clock = QzssClock::Separate;
    options.troposphere_model = TroposphereModel::SaastamoinenNiell;
    options.met = SurfaceMet::STANDARD_SEA_LEVEL;
    let epochs = spp_inputs_from_rinex_obs(&obs, &nav, &options).unwrap();
    let inputs = &epochs[0].inputs;
    let gal = inputs.galileo_nequick.unwrap();
    assert_eq!(inputs.qzss_clock, QzssClock::Separate);
    assert_eq!(inputs.troposphere_model, TroposphereModel::SaastamoinenNiell);
    let solve = |i: &SolveInputs| solve_with_policy(&nav, i, false, SolvePolicy::default()).unwrap();
    let full = solve(inputs);
    let mut no_nequick = inputs.clone();
    no_nequick.galileo_nequick = Some(GalileoNequickCoeffs::USE_GPS_KLOBUCHAR);
    let mut qzss_gps = inputs.clone();
    qzss_gps.qzss_clock = QzssClock::Gps;
    let mut rtklib_tropo = inputs.clone();
    rtklib_tropo.troposphere_model = TroposphereModel::Rtklib;
    rtklib_tropo.met = SurfaceMet::UNSTATED;
    let mut v2_view = inputs.clone();
    v2_view.galileo_nequick = None;
    v2_view.qzss_clock = QzssClock::Gps;
    v2_view.troposphere_model = TroposphereModel::Rtklib;
    v2_view.met = SurfaceMet::UNSTATED;
    let s_no_nequick = solve(&no_nequick);
    let s_qzss_gps = solve(&qzss_gps);
    let s_rtklib = solve(&rtklib_tropo);
    let s_v2 = solve(&v2_view);
    assert_ne!(full.position.x_m.to_bits(), s_no_nequick.position.x_m.to_bits());
    assert_ne!(full.position.x_m.to_bits(), s_rtklib.position.x_m.to_bits());
    assert_ne!(full.position.x_m.to_bits(), s_v2.position.x_m.to_bits());
    assert_eq!(full.position.x_m.to_bits(), s_qzss_gps.position.x_m.to_bits());
    assert!(!inputs
        .observations
        .iter()
        .any(|o| o.satellite_id.system == GnssSystem::Qzss));
    json!({
        "epoch_count": epochs.len(),
        "galileo_nequick": [b(gal.ai0), b(gal.ai1), b(gal.ai2)],
        "obs_sats": inputs.observations.iter().map(|o| o.satellite_id.to_string()).collect::<Vec<_>>(),
        "obs_prs": inputs.observations.iter().map(|o| b(o.pseudorange_m)).collect::<Vec<_>>(),
        "t_rx": b(inputs.t_rx_j2000_s),
        "full": sol_json(&full),
        "no_nequick": sol_json(&s_no_nequick),
        "rtklib_tropo": sol_json(&s_rtklib),
        "v2_view": sol_json(&s_v2),
    })
}

fn atmosphere_ap_history_section() -> Value {
    let sec = 43_200.0;
    let lon_deg = 12.0;
    let derived_lst = local_solar_time(sec, lon_deg);
    let base = NrlmsiseInput {
        year: 2020,
        doy: 175,
        sec,
        alt: 400.0,
        g_lat: 55.0,
        g_long: lon_deg,
        lst: derived_lst,
        f107a: DEFAULT_F107A,
        f107: DEFAULT_F107,
        ap: DEFAULT_AP,
        ap_array: None,
    };
    let quiet = gtd7d(&base, &Flags::metric()).unwrap();

    let mut ap_switches = [1; 24];
    ap_switches[9] = -1;
    let ap_flags = Flags::new(ap_switches);

    let storm_array = [100.0, 80.0, 90.0, 110.0, 70.0, 60.0, 50.0];
    let mut storm_in = base;
    storm_in.ap_array = Some(storm_array);
    let storm = gtd7d(&storm_in, &ap_flags).unwrap();
    assert_ne!(storm.density().to_bits(), quiet.density().to_bits());
    assert_ne!(
        storm.temperature_alt().to_bits(),
        quiet.temperature_alt().to_bits()
    );

    let mut mod_array = storm_array;
    mod_array[6] = 200.0;
    let mut mod_in = storm_in;
    mod_in.ap_array = Some(mod_array);
    let storm_modified = gtd7d(&mod_in, &ap_flags).unwrap();
    assert_ne!(
        storm_modified.density().to_bits(),
        storm.density().to_bits()
    );

    let mut lst_in = storm_in;
    lst_in.lst = 14.25;
    let storm_explicit_lst = gtd7d(&lst_in, &ap_flags).unwrap();
    assert_ne!(
        storm_explicit_lst.density().to_bits(),
        storm.density().to_bits()
    );

    let out_json = |o: sidereon_core::astro::atmosphere::NrlmsiseOutput| {
        json!({
            "density_kg_m3": b(o.density()),
            "temperature_k": b(o.temperature_alt()),
        })
    };
    json!({
        "quiet": out_json(quiet),
        "storm": out_json(storm),
        "storm_modified": out_json(storm_modified),
        "storm_explicit_lst": out_json(storm_explicit_lst),
    })
}

fn reworked_pins_section(fixtures: &Path) -> Value {
    let deg_to_rad = std::f64::consts::PI / 180.0;
    let rx_geo =
        Wgs84Geodetic::new(37.7749 * deg_to_rad, -122.4194 * deg_to_rad, 50.0).unwrap();
    let rtk_culm = RtklibEpoch::new(583_972_558, f64::from_bits(0x3fd1642890640000)).unwrap();
    let mf_vmf1 = tropo_mapping_at_rtklib_epoch(
        MappingModel::Vmf1 {
            ah: 0.00123,
            aw: 0.00055,
        },
        25.0 * deg_to_rad,
        rx_geo,
        rtk_culm,
    )
    .unwrap();

    let sp3 = Sp3::parse(&std::fs::read(fixtures.join("trimmed.sp3")).unwrap()).unwrap();
    let rx_sp3 = [4_484_137.5, 550_578.0, 4_487_569.6];
    let t_sp3 = 646_272_000.0;
    let reqs = [
        (GnssSatelliteId::from_str("G08").unwrap(), rx_sp3, t_sp3),
        (GnssSatelliteId::from_str("G10").unwrap(), rx_sp3, t_sp3),
    ];
    let mut media = ObservableMediaOptions::default();
    media.troposphere = Some(ObservableTroposphereCorrection {
        met: Met {
            pressure_hpa: 1013.25,
            temperature_k: 291.15,
            relative_humidity: 0.5,
        },
        mapping: MappingModel::Vmf1 {
            ah: 0.00123,
            aw: 0.00055,
        },
    });
    media.ionosphere = Some(ObservableIonosphereCorrection::Broadcast(
        IonoModel::GalileoNequickG(GalileoNequickCoeffs {
            ai0: 65.0,
            ai1: 0.25,
            ai2: 0.005,
        }),
    ));
    let mut pred_opts = MediaPredictOptions::default();
    pred_opts.prediction = PredictOptions::default();
    pred_opts.media = media;
    let vn = predict_batch_with_media(&sp3, &reqs, pred_opts);
    let vn_json: Vec<Value> = vn
        .into_iter()
        .map(|row| {
            let r = row.unwrap();
            json!({
                "range_m": b(r.range_m),
                "troposphere_m": b(r.media.troposphere_m),
                "ionosphere_m": b(r.media.ionosphere_m),
                "total_m": b(r.media.total_m),
            })
        })
        .collect();

    let neq_ray = NequickGRayEval {
        month: 1,
        utc_hours: 12.0,
        station_lon_deg: 0.0,
        station_lat_deg: 45.0,
        station_height_m: 100.0,
        satellite_lon_deg: 10.0,
        satellite_lat_deg: 20.0,
        satellite_height_m: 20_200_000.0,
    };
    let neq_coeffs = GalileoNequickCoeffs {
        ai0: 1.0,
        ai1: 0.0,
        ai2: 0.0,
    };
    let neq_stec = nequick_g_stec_tecu(&neq_coeffs, &neq_ray).unwrap();
    let neq_delay = nequick_g_delay_m(&neq_coeffs, &neq_ray, 1_575_420_000.0).unwrap();

    json!({
        "vmf1_rtklib_epoch": {
            "dry": b(mf_vmf1.dry),
            "wet": b(mf_vmf1.wet),
        },
        "observables_batch_vmf1": vn_json,
        "nequick_smoke": {
            "stec_tecu": b(neq_stec),
            "delay_m": b(neq_delay),
        },
    })
}

pub fn section(fixtures: &Path) -> Value {
    json!({
        "sp3_orbit_events_v2": sp3_orbit_events_v2_section(fixtures),
        "spp_batch_v3_serial": spp_batch_v3_serial_section(fixtures),
        "rinex_epoch_inputs_v3": rinex_epoch_inputs_v3_section(fixtures),
        "ionex_height": ionex_height_section(fixtures),
        "emission_media_v2": emission_media_v2_section(fixtures),
        "tropo": tropo_section(),
        "spp_v3": spp_v3_section(fixtures),
        "rinex_spp_v3": rinex_spp_v3_section(fixtures),
        "tca_v2": tca_v2_section(),
        "orbit_fit_v3": orbit_fit_v3_section(fixtures),
        "fusion": fusion_section(fixtures),
        "sp3_merge_continuity": sp3_merge_continuity_section(fixtures),
        "space_weather_policy": space_weather_policy_section(),
        "atmosphere_ap_history": atmosphere_ap_history_section(),
        "reworked_pins": reworked_pins_section(fixtures),
    })
}
