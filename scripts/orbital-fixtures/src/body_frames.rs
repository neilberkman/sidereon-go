//! Engine results for non-Earth body-fixed frames, binary PCK kernels, lunar
//! frames, ellipsoid geometry, and surface observations.

use serde_json::{json, Value};
use sidereon_core::astro::body_frames::{
    body_fixed_to_planetocentric, body_fixed_to_planetographic, iau_orientation,
    iau_orientation_angles, iau_orientation_by_naif_id, moon_me_orientation_from_kernels,
    moon_me_orientation_from_pck, moon_me_to_pa_matrix, moon_me_to_pa_orientation,
    moon_me_to_pa_position, moon_me_to_pa_state, moon_pa_orientation_from_kernels,
    moon_pa_orientation_from_pck, moon_pa_to_me_matrix, moon_pa_to_me_orientation,
    moon_pa_to_me_position, moon_pa_to_me_state, observe_from_body_surface,
    planetocentric_surface_to_body_fixed, planetocentric_to_body_fixed,
    planetographic_to_body_fixed, sub_observer_point_on_body, surface_illumination_angles,
    BinaryPck, BinaryPckKernels, BodyEllipsoid, BodyFixedFrame, BodyFixedPositionKm,
    BodyFixedStateKm, BodyInertialPositionKm, BodyInertialStateKm, BodyObserveError,
    BodyObserveOptions, BodyOrientation, BodySurfaceObservation, BodySurfaceObserver, BodyTarget,
    IauBody, MoonFrameSeries, PckTransform, PlanetocentricPosition, PlanetographicPosition,
    PositiveLongitudeSense, SubPointMethod,
};
use sidereon_core::astro::spk::{Spk, SpkKernels};
use std::path::Path;

/// Epoch shared by the kernel excerpts, in TDB seconds past J2000.
pub const ET: f64 = 755_000_000.5;

fn b(value: f64) -> String {
    format!("{:016x}", value.to_bits())
}

fn v3(value: [f64; 3]) -> Value {
    json!(value.map(b))
}

fn m3(value: [[f64; 3]; 3]) -> Value {
    json!(value.iter().flatten().map(|x| b(*x)).collect::<Vec<_>>())
}

fn m6(value: [[f64; 6]; 6]) -> Value {
    json!(value.iter().flatten().map(|x| b(*x)).collect::<Vec<_>>())
}

fn sense(value: PositiveLongitudeSense) -> u32 {
    match value {
        PositiveLongitudeSense::East => 0,
        _ => 1,
    }
}

fn iau_index(body: IauBody) -> usize {
    IauBody::ALL.iter().position(|b| *b == body).unwrap()
}

fn frame(value: BodyFixedFrame) -> Value {
    match value {
        BodyFixedFrame::Iau(body) => json!({"kind": 0, "iau_body": iau_index(body), "body_id": value.center_body_id()}),
        BodyFixedFrame::MoonPa(series) => json!({"kind": 1, "moon_series": series_code(series), "body_id": value.center_body_id()}),
        BodyFixedFrame::MoonMe(series) => json!({"kind": 2, "moon_series": series_code(series), "body_id": value.center_body_id()}),
        BodyFixedFrame::PckFrame { frame_id, body_id } => json!({"kind": 3, "pck_frame_id": frame_id, "body_id": body_id}),
        _ => json!({"kind": -1}),
    }
}

fn series_code(series: MoonFrameSeries) -> u32 {
    match series {
        MoonFrameSeries::De421 => 0,
        _ => 1,
    }
}

fn orientation(value: &BodyOrientation) -> Value {
    json!({
        "frame": frame(value.frame),
        "et": b(value.et_tdb_s),
        "rotation": m3(value.rotation_icrf_to_fixed),
        "rate": m3(value.rotation_rate_icrf_to_fixed),
        "xform": m6(value.state_transform_6x6()),
        "av_icrf": v3(value.angular_velocity_icrf_rad_s()),
        "av_fixed": v3(value.angular_velocity_fixed_rad_s()),
    })
}

fn transform(value: &PckTransform) -> Value {
    json!({
        "frame_id": value.frame_id,
        "base_frame_id": value.base_frame_id,
        "et": b(value.et_tdb_s),
        "rotation": m3(value.rotation),
        "rate": m3(value.rotation_rate),
        "xform": m6(value.state_transform_6x6()),
        "av_base": v3(value.angular_velocity_base_rad_s()),
    })
}

fn position(value: BodyFixedPositionKm) -> Value {
    json!({"frame": frame(value.frame), "position": v3(value.position_km)})
}

fn state(value: BodyFixedStateKm) -> Value {
    json!({"frame": frame(value.frame), "position": v3(value.position_km), "velocity": v3(value.velocity_km_s)})
}

fn observation(value: &BodySurfaceObservation) -> Value {
    let look = value.look_angle;
    json!({
        "look": [b(look.azimuth_deg), b(look.elevation_deg), b(look.range_km), b(look.azimuth_rad), b(look.elevation_rad)],
        "enu": v3(look.topocentric_enu_km),
        "light_time": b(value.light_time_s),
        "astrometric": v3(value.astrometric_icrf_km),
        "apparent": v3(value.apparent_icrf_km),
        "apparent_fixed": v3(value.apparent_body_fixed_km),
    })
}

fn debug<E: std::fmt::Debug>(error: E) -> Value {
    json!(format!("{error:?}"))
}

fn read(fixtures: &Path, name: &str) -> Vec<u8> {
    std::fs::read(fixtures.join("body_frames").join(name)).unwrap()
}

fn iau_section() -> Value {
    let bodies: Vec<Value> = IauBody::ALL
        .iter()
        .map(|&body| {
            let angles = iau_orientation_angles(body, ET).unwrap();
            let rotation = iau_orientation(body, ET).unwrap();
            let ellipsoid = BodyEllipsoid::from_iau_body(body);
            let ellipsoid = v3([ellipsoid.a_km, ellipsoid.b_km, ellipsoid.c_km]);
            json!({
                "naif_id": body.naif_id(),
                "name": body.name(),
                "frame_name": body.iau_frame_name(),
                "radii": v3(body.radii_km()),
                "retrograde": body.is_retrograde(),
                "sense": sense(PositiveLongitudeSense::for_iau_body(body)),
                "ellipsoid": ellipsoid,
                "angles": [
                    b(angles.pole_ra_rad), b(angles.pole_dec_rad), b(angles.prime_meridian_rad),
                    b(angles.pole_ra_rate_rad_s), b(angles.pole_dec_rate_rad_s),
                    b(angles.prime_meridian_rate_rad_s), b(angles.pole_ra_0_2pi_rad()),
                    b(angles.prime_meridian_0_2pi_rad()),
                ],
                "rotation": m3(rotation.rotation_icrf_to_fixed),
                "rate": m3(rotation.rotation_rate_icrf_to_fixed),
            })
        })
        .collect();
    let detail_epochs = [0.0, ET, -3.2e9, 1.6e9];
    let detail: Vec<Value> = [IauBody::Mars, IauBody::Uranus, IauBody::Earth, IauBody::Moon]
        .iter()
        .flat_map(|&body| {
            detail_epochs.iter().map(move |&et| {
                json!({"naif_id": body.naif_id(), "et": b(et), "orientation": orientation(&iau_orientation(body, et).unwrap())})
            })
        })
        .collect();
    json!({
        "et": b(ET),
        "bodies": bodies,
        "detail": detail,
        "by_naif_499": orientation(&iau_orientation_by_naif_id(499, ET).unwrap()),
        "unknown_naif_12345": debug(iau_orientation_by_naif_id(12345, ET).unwrap_err()),
        "nan_epoch": debug(iau_orientation_angles(IauBody::Mars, f64::NAN).unwrap_err()),
    })
}

fn transforms_section() -> Value {
    let mars = iau_orientation(IauBody::Mars, ET).unwrap();
    let fixed = BodyFixedPositionKm::new(BodyFixedFrame::Iau(IauBody::Mars), [3396.19, -12.5, 1.25e3]).unwrap();
    let fixed_state = BodyFixedStateKm::new(BodyFixedFrame::Iau(IauBody::Mars), [3396.19, -12.5, 1.25e3], [0.0125, -0.24, 0.003]).unwrap();
    let inertial = BodyInertialPositionKm::new(499, [-1200.5, 2500.25, 3000.0]).unwrap();
    let inertial_state = BodyInertialStateKm::new(499, [-1200.5, 2500.25, 3000.0], [0.5, -0.25, 0.125]).unwrap();
    let wrong_frame = BodyFixedPositionKm::new(BodyFixedFrame::Iau(IauBody::Earth), [1.0, 2.0, 3.0]).unwrap();
    let wrong_center = BodyInertialPositionKm::new(399, [1.0, 2.0, 3.0]).unwrap();
    let to_icrf = mars.body_fixed_to_icrf_position(fixed).unwrap();
    let to_icrf_state = mars.body_fixed_to_icrf_state(fixed_state).unwrap();
    let to_fixed = mars.icrf_to_body_fixed_position(inertial).unwrap();
    let to_fixed_state = mars.icrf_to_body_fixed_state(inertial_state).unwrap();
    json!({
        "body_fixed_to_icrf": {"center": to_icrf.center_body_id, "position": v3(to_icrf.position_km)},
        "body_fixed_to_icrf_state": {"center": to_icrf_state.center_body_id, "position": v3(to_icrf_state.position_km), "velocity": v3(to_icrf_state.velocity_km_s)},
        "icrf_to_body_fixed": position(to_fixed),
        "icrf_to_body_fixed_state": state(to_fixed_state),
        "frame_mismatch": debug(mars.body_fixed_to_icrf_position(wrong_frame).unwrap_err()),
        "center_mismatch": debug(mars.icrf_to_body_fixed_position(wrong_center).unwrap_err()),
        "nonfinite_position": debug(BodyFixedPositionKm::new(BodyFixedFrame::Iau(IauBody::Mars), [f64::NAN, 0.0, 0.0]).unwrap_err()),
    })
}

fn pck_section(fixtures: &Path) -> Value {
    let mut kernels = Vec::new();
    for name in [
        "moon_pa_de440_excerpt.bpc",
        "moon_pa_de421_excerpt.bpc",
        "earth_itrf93_excerpt.bpc",
        "synthetic_type3.bpc",
        "synthetic_type20.bpc",
    ] {
        let pck = BinaryPck::from_bytes(&read(fixtures, name)).unwrap();
        let record = pck.file_record();
        let segments: Vec<Value> = pck
            .segments()
            .iter()
            .map(|s| json!({"name": s.name, "start": b(s.start_et), "stop": b(s.stop_et), "frame_id": s.frame_id, "base_frame_id": s.base_frame_id, "data_type": s.data_type, "start_address": s.start_address, "end_address": s.end_address}))
            .collect();
        let first = &pck.segments()[0];
        let mid = first.start_et + (first.stop_et - first.start_et) * 0.375;
        let frame_id = first.frame_id;
        let raw = pck.raw_transform(frame_id, mid).unwrap();
        let from_j2000 = pck.transform_from_inertial_frame(frame_id, 1, mid).unwrap();
        let from_eclip = pck.transform_from_inertial_frame(frame_id, 17, mid).unwrap();
        let center = match frame_id {
            3000 => 399,
            31006 | 31008 => 301,
            _ => 499,
        };
        let oriented = pck.orientation(frame_id, center, mid).unwrap();
        kernels.push(json!({
            "file": name,
            "record": {
                "id_word": record.id_word, "file_type": record.file_type,
                "nd": record.double_components, "ni": record.integer_components,
                "internal_name": record.internal_name, "forward": record.forward_record,
                "backward": record.backward_record, "free": record.free_address,
                "binary_format": record.binary_format,
            },
            "segments": segments,
            "et": b(mid),
            "center": center,
            "raw": transform(&raw),
            "from_j2000": transform(&from_j2000),
            "from_eclipj2000": transform(&from_eclip),
            "orientation": orientation(&oriented),
            "unknown_frame": debug(pck.raw_transform(99_999, mid).unwrap_err()),
            "coverage_gap": debug(pck.raw_transform(frame_id, first.stop_et + 4.0e9).unwrap_err()),
            "non_inertial": debug(pck.transform_from_inertial_frame(frame_id, 100_001, mid).unwrap_err()),
        }));
    }
    let mut pool = BinaryPckKernels::new();
    pool.push_bytes(&read(fixtures, "moon_pa_de421_excerpt.bpc")).unwrap();
    pool.push(BinaryPck::from_bytes(&read(fixtures, "moon_pa_de440_excerpt.bpc")).unwrap());
    pool.push_bytes(&read(fixtures, "earth_itrf93_excerpt.bpc")).unwrap();
    json!({
        "kernels": kernels,
        "pool": {
            "len": pool.len(),
            "raw_31008": transform(&pool.raw_transform(31008, ET).unwrap()),
            "raw_31006": transform(&pool.raw_transform(31006, ET).unwrap()),
            "from_j2000_3000": transform(&pool.transform_from_inertial_frame(3000, 1, ET).unwrap()),
            "orientation_3000": orientation(&pool.orientation(3000, 399, ET).unwrap()),
            "unknown_frame": debug(pool.raw_transform(99_999, ET).unwrap_err()),
        },
        "garbage": debug(BinaryPck::from_bytes(b"DAF/SPK garbage").unwrap_err()),
        "empty": debug(BinaryPck::from_bytes(b"").unwrap_err()),
    })
}

fn moon_section(fixtures: &Path) -> Value {
    let de440 = BinaryPck::from_bytes(&read(fixtures, "moon_pa_de440_excerpt.bpc")).unwrap();
    let de421 = BinaryPck::from_bytes(&read(fixtures, "moon_pa_de421_excerpt.bpc")).unwrap();
    let mut pool = BinaryPckKernels::new();
    pool.push(de421.clone());
    pool.push(de440.clone());
    let mut series_out = Vec::new();
    for (series, pck) in [(MoonFrameSeries::De421, &de421), (MoonFrameSeries::De440, &de440)] {
        let pa = moon_pa_orientation_from_pck(pck, series, ET).unwrap();
        let me = moon_me_orientation_from_pck(pck, series, ET).unwrap();
        let pa_position = BodyFixedPositionKm::new(BodyFixedFrame::MoonPa(series), [1737.4, -250.5, 600.25]).unwrap();
        let me_position = BodyFixedPositionKm::new(BodyFixedFrame::MoonMe(series), [-900.0, 1400.5, -350.75]).unwrap();
        let pa_state = BodyFixedStateKm::new(BodyFixedFrame::MoonPa(series), [1737.4, -250.5, 600.25], [0.001, -0.002, 0.0005]).unwrap();
        let me_state = BodyFixedStateKm::new(BodyFixedFrame::MoonMe(series), [-900.0, 1400.5, -350.75], [-0.003, 0.0001, 0.002]).unwrap();
        series_out.push(json!({
            "series": series_code(series),
            "pa_to_me_matrix": m3(moon_pa_to_me_matrix(series)),
            "me_to_pa_matrix": m3(moon_me_to_pa_matrix(series)),
            "pa_to_me_position": position(moon_pa_to_me_position(pa_position).unwrap()),
            "me_to_pa_position": position(moon_me_to_pa_position(me_position).unwrap()),
            "pa_to_me_state": state(moon_pa_to_me_state(pa_state).unwrap()),
            "me_to_pa_state": state(moon_me_to_pa_state(me_state).unwrap()),
            "pa_orientation": orientation(&pa),
            "me_orientation": orientation(&me),
            "pa_to_me_orientation": orientation(&moon_pa_to_me_orientation(&pa).unwrap()),
            "me_to_pa_orientation": orientation(&moon_me_to_pa_orientation(&me).unwrap()),
            "pa_from_kernels": orientation(&moon_pa_orientation_from_kernels(&pool, series, ET).unwrap()),
            "me_from_kernels": orientation(&moon_me_orientation_from_kernels(&pool, series, ET).unwrap()),
            "pa_to_me_wrong_frame": debug(moon_pa_to_me_position(me_position).unwrap_err()),
            "pa_to_me_orientation_wrong_frame": debug(moon_pa_to_me_orientation(&me).unwrap_err()),
        }));
    }
    json!({"et": b(ET), "series": series_out})
}

fn surface_section() -> Value {
    let sphere = BodyEllipsoid::sphere(1737.4).unwrap();
    let oblate = BodyEllipsoid::oblate(3396.19, 3376.2).unwrap();
    let triaxial = BodyEllipsoid::triaxial(13.0, 11.4, 9.1).unwrap();
    let flattened = BodyEllipsoid::from_flattening(6378.137, 1.0 / 298.257_223_563).unwrap();
    let ellipsoids: Vec<Value> = [sphere, oblate, triaxial, flattened]
        .iter()
        .map(|e| {
            let (nearest_out, alt_out) = e.nearest_point([e.a_km * 1.5, -e.b_km * 0.25, e.c_km * 0.75]).unwrap();
            let (nearest_in, alt_in) = e.nearest_point([e.a_km * 0.25, e.b_km * 0.125, -e.c_km * 0.5]).unwrap();
            let hit = e.surface_intercept([e.a_km * 3.0, 0.5, 0.25], [-1.0, 0.0125, 0.001]).unwrap();
            let miss = e.surface_intercept([e.a_km * 3.0, 0.0, 0.0], [1.0, 0.0, 0.0]).unwrap();
            let surface = e.surface_point_at_direction([1.0, -2.0, 0.5]).unwrap();
            json!({
                "axes": v3([e.a_km, e.b_km, e.c_km]),
                "flattening": b(e.flattening()),
                "is_biaxial": e.is_biaxial(),
                "nearest_outside": v3(nearest_out), "altitude_outside": b(alt_out),
                "nearest_inside": v3(nearest_in), "altitude_inside": b(alt_in),
                "intercept": v3(hit.unwrap()), "miss": miss.is_none(),
                "surface_point": v3(surface),
                "normal": v3(e.surface_normal(surface).unwrap()),
            })
        })
        .collect();
    let mars = BodyFixedFrame::Iau(IauBody::Mars);
    let mars_ell = BodyEllipsoid::from_iau_body(IauBody::Mars);
    let phobos = BodyFixedFrame::Iau(IauBody::Phobos);
    let phobos_ell = BodyEllipsoid::from_iau_body(IauBody::Phobos);
    let pc_rad = PlanetocentricPosition::from_radians(-2.25, 0.4375, 3400.5).unwrap();
    let pc_deg = PlanetocentricPosition::from_degrees(137.4, -4.5895, 3390.0).unwrap();
    let pc_fixed = planetocentric_to_body_fixed(mars, pc_rad).unwrap();
    let pg_west = PlanetographicPosition::from_degrees(184.702, -14.64, 1.25, PositiveLongitudeSense::West).unwrap();
    let pg_east = PlanetographicPosition::from_radians(0.75, 0.625, -0.5, PositiveLongitudeSense::East).unwrap();
    let pg_west_fixed = planetographic_to_body_fixed(mars, mars_ell, pg_west).unwrap();
    let pg_tri = PlanetographicPosition::from_degrees(33.0, 21.5, 0.75, PositiveLongitudeSense::West).unwrap();
    let pg_tri_fixed = planetographic_to_body_fixed(phobos, phobos_ell, pg_tri).unwrap();
    let observer_far = BodyFixedPositionKm::new(mars, [9000.0, -4000.0, 2500.0]).unwrap();
    let illum_point = planetocentric_surface_to_body_fixed(mars, mars_ell, 0.5, 0.25).unwrap();
    let sun_far = BodyFixedPositionKm::new(mars, [2.0e8, 5.0e7, -1.0e7]).unwrap();
    let earth_frame = BodyFixedPositionKm::new(BodyFixedFrame::Iau(IauBody::Earth), [1.0, 2.0, 3.0]).unwrap();
    let site = BodySurfaceObserver::from_planetographic(mars, mars_ell, pg_west).unwrap();
    let site_pc = BodySurfaceObserver::from_planetocentric(mars, mars_ell, pc_deg).unwrap();
    let site_fixed = BodySurfaceObserver::from_body_fixed(pc_fixed, mars_ell).unwrap();
    let enu = site.local_enu_basis().unwrap();
    let target = BodyFixedPositionKm::new(mars, [6000.0, 1500.0, -900.0]).unwrap();
    let look = site.look_angle_from_body_fixed(target).unwrap();
    let near = sub_observer_point_on_body(mars_ell, observer_far, SubPointMethod::NearPoint).unwrap();
    let intercept = sub_observer_point_on_body(phobos_ell, BodyFixedPositionKm::new(phobos, [40.0, -15.0, 22.0]).unwrap(), SubPointMethod::Intercept).unwrap();
    let illum = surface_illumination_angles(mars_ell, illum_point, observer_far, sun_far).unwrap();
    let fixed_to_pc = {
        let p = body_fixed_to_planetocentric(pg_west_fixed).unwrap();
        v3([p.longitude_east_rad, p.latitude_rad, p.radius_km])
    };
    let fixed_to_pg_west = {
        let p = body_fixed_to_planetographic(pc_fixed, mars_ell, PositiveLongitudeSense::West).unwrap();
        json!([b(p.longitude_rad), b(p.latitude_rad), b(p.altitude_km), sense(p.longitude_sense)])
    };
    let fixed_to_pg_east = {
        let p = body_fixed_to_planetographic(pc_fixed, mars_ell, PositiveLongitudeSense::East).unwrap();
        json!([b(p.longitude_rad), b(p.latitude_rad), b(p.altitude_km), sense(p.longitude_sense)])
    };
    let triaxial_back = {
        let p = body_fixed_to_planetographic(pg_tri_fixed, phobos_ell, PositiveLongitudeSense::West).unwrap();
        json!([b(p.longitude_rad), b(p.latitude_rad), b(p.altitude_km)])
    };
    let observer_json = |o: &BodySurfaceObserver| json!({"frame": frame(o.frame), "ellipsoid": v3([o.ellipsoid.a_km, o.ellipsoid.b_km, o.ellipsoid.c_km]), "position": v3(o.position_km)});
    json!({
        "ellipsoids": ellipsoids,
        "sphere_negative": debug(BodyEllipsoid::sphere(-1.0).unwrap_err()),
        "flattening_one": debug(BodyEllipsoid::from_flattening(6378.137, 1.0).unwrap_err()),
        "direction_zero": debug(sphere.surface_point_at_direction([0.0; 3]).unwrap_err()),
        "planetocentric_radians": v3([pc_rad.longitude_east_rad, pc_rad.latitude_rad, pc_rad.radius_km]),
        "planetocentric_degrees_in": v3([pc_deg.longitude_east_rad, pc_deg.latitude_rad, pc_deg.radius_km]),
        "planetocentric_degrees_out": [b(pc_rad.longitude_east_deg()), b(pc_rad.latitude_deg())],
        "planetocentric_to_fixed": position(pc_fixed),
        "fixed_to_planetocentric": fixed_to_pc,
        "planetocentric_surface": position(illum_point),
        "planetocentric_bad_latitude": debug(PlanetocentricPosition::from_radians(0.0, 2.0, 1.0).unwrap_err()),
        "planetographic_west_in": [b(pg_west.longitude_rad), b(pg_west.latitude_rad), b(pg_west.altitude_km)],
        "planetographic_east_in": [b(pg_east.longitude_rad), b(pg_east.latitude_rad), b(pg_east.altitude_km)],
        "planetographic_west_degrees": [b(pg_west.longitude_deg()), b(pg_west.latitude_deg())],
        "planetographic_west_fixed": position(pg_west_fixed),
        "planetographic_east_fixed": position(planetographic_to_body_fixed(mars, mars_ell, pg_east).unwrap()),
        "fixed_to_planetographic_west": fixed_to_pg_west,
        "fixed_to_planetographic_east": fixed_to_pg_east,
        "triaxial_fixed": position(pg_tri_fixed),
        "triaxial_back": triaxial_back,
        "sub_near": {"point": position(near.surface_point), "to_surface": v3(near.observer_to_surface_km), "range": b(near.range_km), "altitude": b(near.altitude_km), "normal": v3(near.surface_normal)},
        "sub_intercept": {"point": position(intercept.surface_point), "to_surface": v3(intercept.observer_to_surface_km), "range": b(intercept.range_km), "altitude": b(intercept.altitude_km), "normal": v3(intercept.surface_normal)},
        "illumination": [b(illum.phase_rad), b(illum.incidence_rad), b(illum.emission_rad), b(illum.phase_deg()), b(illum.incidence_deg()), b(illum.emission_deg()), b(illum.illuminator_elevation_deg())],
        "illumination_mismatch": debug(surface_illumination_angles(mars_ell, illum_point, earth_frame, sun_far).unwrap_err()),
        "site_planetographic": observer_json(&site),
        "site_planetocentric": observer_json(&site_pc),
        "site_fixed": observer_json(&site_fixed),
        "site_normal": v3(site.surface_normal().unwrap()),
        "site_enu": [v3(enu.east), v3(enu.north), v3(enu.up)],
        "site_look": {"look": [b(look.azimuth_deg), b(look.elevation_deg), b(look.range_km), b(look.azimuth_rad), b(look.elevation_rad)], "enu": v3(look.topocentric_enu_km)},
        "site_look_mismatch": debug(site.look_angle_from_body_fixed(earth_frame).unwrap_err()),
    })
}

fn observe_section(fixtures: &Path) -> Value {
    let spk_bytes = read(fixtures, "moon_mars_de440s_excerpt.bsp");
    let spk = Spk::from_bytes(&spk_bytes).unwrap();
    let mut pool = SpkKernels::new();
    pool.push(spk.clone());
    let pck = BinaryPck::from_bytes(&read(fixtures, "moon_pa_de440_excerpt.bpc")).unwrap();
    let me = moon_me_orientation_from_pck(&pck, MoonFrameSeries::De440, ET).unwrap();
    let moon_frame = BodyFixedFrame::MoonMe(MoonFrameSeries::De440);
    let moon_ell = BodyEllipsoid::from_iau_body(IauBody::Moon);
    let tranquility = PlanetocentricPosition::from_degrees(23.47314, 0.67416, 1735.4).unwrap();
    let observer = BodySurfaceObserver::from_planetocentric(moon_frame, moon_ell, tranquility).unwrap();
    let options = [
        ("default", BodyObserveOptions::default()),
        ("geometric", BodyObserveOptions::geometric()),
        ("astrometric", BodyObserveOptions::astrometric()),
        ("aberration_only", BodyObserveOptions::geometric().with_aberration(true)),
    ];
    let mut spk_cases = Vec::new();
    for target in [399, 10, 4] {
        for (name, opt) in options {
            let single = observe_from_body_surface(&observer, &me, BodyTarget::Spk { kernel: &spk, naif_id: target }, opt).unwrap();
            let stacked = observe_from_body_surface(&observer, &me, BodyTarget::SpkKernels { kernels: &pool, naif_id: target }, opt).unwrap();
            assert_eq!(single, stacked);
            spk_cases.push(json!({"target": target, "options": name, "observation": observation(&single)}));
        }
    }
    let moon_ssb = spk.spk_state_in_frame(301, 0, ET, 1).unwrap();
    let sun_ssb = spk.spk_state_in_frame(10, 0, ET, 1).unwrap();
    let mars_ssb = spk.spk_state_in_frame(4, 0, ET, 1).unwrap();
    let bary = observe_from_body_surface(&observer, &me, BodyTarget::BarycentricState { kernel: &spk, position_km: mars_ssb.position_km, velocity_km_s: mars_ssb.velocity_km_s }, BodyObserveOptions::default()).unwrap();
    let direct_sun = observe_from_body_surface(&observer, &me, BodyTarget::DirectBarycentricStates {
        observer_body_position_km: moon_ssb.position_km, observer_body_velocity_km_s: moon_ssb.velocity_km_s,
        target_position_km: mars_ssb.position_km, target_velocity_km_s: mars_ssb.velocity_km_s,
        sun_position_km: Some(sun_ssb.position_km),
    }, BodyObserveOptions::default()).unwrap();
    let direct_no_sun = observe_from_body_surface(&observer, &me, BodyTarget::DirectBarycentricStates {
        observer_body_position_km: moon_ssb.position_km, observer_body_velocity_km_s: moon_ssb.velocity_km_s,
        target_position_km: mars_ssb.position_km, target_velocity_km_s: mars_ssb.velocity_km_s,
        sun_position_km: None,
    }, BodyObserveOptions::astrometric().with_aberration(true)).unwrap();
    let fast = observe_from_body_surface(&observer, &me, BodyTarget::DirectBarycentricStates {
        observer_body_position_km: moon_ssb.position_km, observer_body_velocity_km_s: [2.0e5, 0.0, 0.0],
        target_position_km: mars_ssb.position_km, target_velocity_km_s: mars_ssb.velocity_km_s,
        sun_position_km: None,
    }, BodyObserveOptions::default()).unwrap_err();
    let speed = match fast {
        BodyObserveError::ObserverSpeedExceedsLimit { speed_km_s, limit_km_s } => json!({"speed": b(speed_km_s), "limit": b(limit_km_s)}),
        other => panic!("unexpected {other:?}"),
    };
    let mars_frame_observer = BodySurfaceObserver::from_planetographic(
        BodyFixedFrame::Iau(IauBody::Mars),
        BodyEllipsoid::from_iau_body(IauBody::Mars),
        PlanetographicPosition::from_degrees(184.702, -14.64, 0.0, PositiveLongitudeSense::West).unwrap(),
    ).unwrap();
    json!({
        "et": b(ET),
        "observer": {"frame": frame(observer.frame), "position": v3(observer.position_km)},
        "spk": spk_cases,
        "barycentric_mars": observation(&bary),
        "direct_mars_with_sun": observation(&direct_sun),
        "direct_mars_without_sun": observation(&direct_no_sun),
        "speed_limit": speed,
        "frame_mismatch": debug(observe_from_body_surface(&mars_frame_observer, &me, BodyTarget::Spk { kernel: &spk, naif_id: 399 }, BodyObserveOptions::default()).unwrap_err()),
        "unknown_target": debug(observe_from_body_surface(&observer, &me, BodyTarget::Spk { kernel: &spk, naif_id: 599 }, BodyObserveOptions::default()).unwrap_err()),
    })
}

pub fn section(fixtures: &Path) -> Value {
    json!({
        "iau_all_naif": IauBody::ALL.iter().map(|b| b.naif_id()).collect::<Vec<_>>(),
        "iau": iau_section(),
        "transforms": transforms_section(),
        "pck": pck_section(fixtures),
        "moon": moon_section(fixtures),
        "surface": surface_section(),
        "observe": observe_section(fixtures),
    })
}
