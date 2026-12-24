#include <sidereon.h>
#include <inttypes.h>
#include <math.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#ifndef SIDEREON_CORE_VERSION
#error "verified core release required"
#endif
#ifndef SIDEREON_C_REVISION
#error "verified C revision required"
#endif

static void check(uint32_t status) {
    if (status != SIDEREON_STATUS_OK) {
        char message[512];
        sidereon_last_error_message(message, sizeof message);
        fprintf(stderr, "%s\n", message);
        exit(1);
    }
}

static uint8_t *fixture(const char *path, size_t *size) {
    FILE *file = fopen(path, "rb");
    if (!file || fseek(file, 0, SEEK_END)) exit(1);
    long length = ftell(file);
    if (length <= 0) exit(1);
    *size = (size_t)length;
    rewind(file);
    uint8_t *data = calloc(*size + 1, 1);
    if (!data || fread(data, 1, *size, file) != *size) exit(1);
    fclose(file);
    return data;
}

static void field(const char *name, const double *values, size_t n) {
    printf(",\n  \"%s\": [", name);
    for (size_t i = 0; i < n; ++i) {
        uint64_t bits;
        memcpy(&bits, &values[i], sizeof bits);
        printf("%s\"0x%016" PRIx64 "\"", i ? ", " : "", bits);
    }
    printf("]");
}

static void geoid(void) {
    SidereonGeoidPoint points[] = {{37, -122}, {0.125, -179.875}};
    size_t written, required;
    double heights[2];
    check(sidereon_egm96_undulations_deg(points, 2, heights, 2, &written, &required));
    if (written != 2) exit(1);
    field("egm96", heights, 2);
}

static double from_bits(uint64_t bits) {
    double x;
    memcpy(&x, &bits, sizeof x);
    return x;
}

static void geometry(void) {
    const uint64_t directions[][3] = {
        {0x3fdaa2fbd945ccc0, 0x3fb2c97bb8ccdf37, 0x3fed0079302dd766},
        {0x3fe09f95aba18faf, 0x3feb4d27ce94dbce, 0x3fa8408293b0d4f0},
        {0x3fe8f55f9ae5db06, 0xbfe3f829842cce52, 0x3fa8408293b0d4b8},
        {0xbfd3493dd2a6d2aa, 0x3fe97b2bf4a3bea0, 0x3fe0c8dc2e423980}
    };
    SidereonLineOfSight rows[4];
    for (int i = 0; i < 4; ++i) {
        rows[i].e_x = from_bits(directions[i][0]);
        rows[i].e_y = from_bits(directions[i][1]);
        rows[i].e_z = from_bits(directions[i][2]);
    }
    SidereonGeodetic site = {.lat_rad = from_bits(0x3fe921fb54442d18),
                             .lon_rad = from_bits(0x3fc657184ae74487)};
    SidereonDop dop;
    check(sidereon_dop(rows, (double[]){1, 1, 1, 1}, 4, site, &dop));
    field("dop", (double[]){dop.gdop, dop.pdop, dop.hdop, dop.vdop, dop.tdop}, 5);
    double covariance[] = {9, 0, 0, 0, 9, 0, 0, 0, 9}, vertical;
    SidereonPositionErrorMetrics m;
    uint32_t kind;
    check(sidereon_error_metrics_from_enu_covariance_m2(covariance, &m, &kind));
    check(sidereon_error_metrics_vertical_radius_at(9, 0.5, &vertical, &kind));
    field("ellipse", (double[]){m.ellipse.semi_major_m, m.ellipse.semi_minor_m,
          m.ellipse.orientation_rad}, 3);
    field("radii", (double[]){m.r95_m.radius_m, m.sep_m.radius_m, vertical}, 3);
}

static void velocity(const SidereonSp3 *product) {
    const char *ids[] = {"G08", "G10", "G16", "G18", "G20", "G21", "G26", "G27"};
    SidereonVelocityObservation observations[8] = {0};
    for (int i = 0; i < 8; ++i) observations[i].sat_id = ids[i];
    double receiver[] = {4476130, 530371, 4481350};
    SidereonVelocitySolution *solution;
    check(sidereon_solve_velocity(product, observations, 8, receiver, 646272000, NULL, &solution));
    size_t written, required;
    double v[3], drift, speed, residuals[8], covariance[16];
    check(sidereon_velocity_solution_velocity(solution, v, 3));
    check(sidereon_velocity_solution_clock_drift(solution, &drift));
    check(sidereon_velocity_solution_speed(solution, &speed));
    check(sidereon_velocity_solution_residuals(solution, residuals, 8, &written, &required));
    if (written != 8) exit(1);
    check(sidereon_velocity_solution_state_covariance(solution, covariance, 16));
    field("sp3_velocity", v, 3);
    field("drift_speed", (double[]){drift, speed}, 2);
    field("velocity_residuals", residuals, 8);
    field("velocity_covariance", covariance, 16);
    sidereon_velocity_solution_free(solution);
}

static void broadcast_velocity(const SidereonBroadcastEphemeris *nav, double t) {
    const char *ids[] = {"C05", "C06", "C07", "C08", "C09", "C10", "C11", "C12"};
    SidereonVelocityObservation observations[8] = {0};
    for (int i = 0; i < 8; ++i) observations[i].sat_id = ids[i];
    double receiver[] = {4476130, 530371, 4481350}, v[3];
    SidereonVelocitySolution *solution;
    check(sidereon_solve_velocity_broadcast(nav, observations, 8, receiver, t, NULL, &solution));
    check(sidereon_velocity_solution_velocity(solution, v, 3));
    field("broadcast_velocity", v, 3);
    sidereon_velocity_solution_free(solution);
}

static void source_geometry(void) {
    SidereonSourceSensor sensors[4] = {0};
    for (int i = 0; i < 4; ++i) {
        sensors[i].dimension = 3;
        if (i) sensors[i].position_m[i - 1] = 1000;
    }
    double source[] = {200, 300, 400};
    SidereonDop dop;
    SidereonSourceCrlb bound;
    check(sidereon_source_dop(sensors, 4, source, 3, 299792458, &dop));
    check(sidereon_source_crlb(sensors, 4, source, 3, 299792458, 1e-9, &bound));
    field("source_dop", (double[]){dop.gdop, dop.pdop, dop.hdop, dop.vdop, dop.tdop}, 5);
    field("source_state", bound.covariance.state, 16);
    field("source_position", bound.covariance.position_m2, 9);
    field("source_time", &bound.covariance.origin_time_s2, 1);
}

static void emission(const SidereonBroadcastEphemeris *nav, const uint8_t *data, size_t size,
                     const double *receiver) {
    SidereonSp3 *product;
    check(sidereon_sp3_load(data, size, &product));
    velocity(product);
    double t, position[3], clock, iono, tropo;
    bool has_position, has_clock, has_iono, has_tropo;
    SidereonEmissionMediaStatus media;
    SidereonStatus result;
    const char *sat = "G08";
    check(sidereon_civil_to_j2000_seconds(2020, 6, 24, 11, 45, 0, &t));
    check(sidereon_sp3_emission_media_batch_at_j2000_s(
        product, &sat, &t, 1, receiver, NULL, position, &has_position, &clock, &has_clock,
        &iono, &has_iono, &tropo, &has_tropo, &media, &result));
    check(result);
    if (!has_position || !has_clock) exit(1);
    field("sp3", (double[]){position[0], position[1], position[2], clock}, 4);
    sidereon_sp3_free(product);
    sat = "C05";
    check(sidereon_civil_to_j2000_seconds(2020, 6, 24, 22, 0, 0, &t));
    check(sidereon_broadcast_emission_media_batch_at_j2000_s(
        nav, &sat, &t, 1, receiver, NULL, position, &has_position, &clock, &has_clock,
        &iono, &has_iono, &tropo, &has_tropo, &media, &result));
    check(result);
    if (!has_position || !has_clock) exit(1);
    field("broadcast", (double[]){position[0], position[1], position[2], clock}, 4);
}

static void rinex_arc(const SidereonSp3 *product) {
    size_t size, written, required;
    uint8_t *data = fixture("testdata/obs/ESBC00DNK_R_20201770000_01D_30S_MO_trim.rnx", &size);
    SidereonRinexObs *obs;
    check(sidereon_rinex_obs_parse(data, size, &obs));
    free(data);
    SidereonRtkRinexSignalPair pair = {
        .system = SIDEREON_GNSS_SYSTEM_GPS, .code_observable = "C1C", .phase_observable = "L1C"
    };
    SidereonRtkRinexArcOptions options = {
        .signal_pairs = &pair, .signal_pair_count = 1, .has_max_epochs = true,
        .max_epochs = 2, .min_common_satellites = 4, .include_prediction_time = true
    };
    SidereonRtkRinexArc *arc;
    check(sidereon_build_rinex_rtk_arc(product, obs, obs, &options, &arc));
    SidereonRtkArcPositionOut positions[4];
    check(sidereon_rtk_rinex_arc_epoch_base_satellite_positions(
        arc, 0, positions, 4, &written, &required));
    if (written != 4) exit(1);
    field("transmitted", positions[0].pos, 3);
    sidereon_rtk_rinex_arc_free(arc);
    sidereon_rinex_obs_free(obs);
}

static void comparison(const SidereonBroadcastEphemeris *nav, uint8_t *data, size_t size) {
    // Shift the 13 epochs to 22:45 through 01:45 at the same cadence.
    char *line = (char *)data;
    for (int i = 0; i < 13; ++i) {
        line = strstr(line, "\n*  ");
        if (!line) exit(1);
        int minutes = 22 * 60 + 45 + i * 15;
        char date[32];
        int n = snprintf(date, sizeof date, "*  2020  6 %2d %2d %2d",
                         24 + minutes / 1440, minutes / 60 % 24, minutes % 60);
        memcpy(++line, date, n);
    }
    SidereonSp3 *product;
    check(sidereon_sp3_load(data, size, &product));
    double t;
    check(sidereon_civil_to_j2000_seconds(2020, 6, 25, 0, 15, 0, &t));
    double jd = t / 86400 + 2451545, whole = floor(jd), fraction = jd - whole;
    SidereonCompareEpoch epoch = {t, whole, fraction, whole, fraction, whole, fraction};
    const char *sat = "G08";
    SidereonRtklibEpoch rx;
    SidereonSp3State state;
    check(sidereon_rtklib_epoch_from_civil(2020, 6, 25, 0, 0, 0, &rx));
    check(sidereon_sp3_position_rtklib(product, sat, rx, &state));
    field("shared", state.position_m, 3);
    rinex_arc(product);
    SidereonBroadcastComparison *report;
    check(sidereon_broadcast_comparison_compare(nav, product, &sat, 1, &epoch, 1, 1, &report));
    SidereonCompareStats stats;
    check(sidereon_broadcast_comparison_overall(report, &stats));
    if (stats.count != 1) exit(1);
    field("comparison", (double[]){stats.orbit_3d_rms_m, stats.clock_rms_m}, 2);
    sidereon_broadcast_comparison_free(report);
    sidereon_sp3_free(product);
}

static void prediction(const SidereonBroadcastEphemeris *nav, const double *receiver) {
    double t;
    check(sidereon_civil_to_j2000_seconds(2020, 6, 24, 22, 0, 0, &t));
    broadcast_velocity(nav, t);
    SidereonPredictedObservables p;
    check(sidereon_broadcast_observables(nav, "C05", receiver, t, NULL, &p));
    if (!p.has_sat_clock_s) exit(1);
    printf(",\n  \"transmit_offset_us\": %" PRId64, p.transmit_offset_us);
    field("receiver", receiver, 3);
    field("prediction", (double[]){p.geometric_range_m, p.range_rate_m_s, p.doppler_hz,
          p.sat_clock_s, p.elevation_deg, p.azimuth_deg, p.transmit_time_j2000_s}, 7);
    field("los", p.los_unit, 3);
    field("position", p.sat_pos_ecef_m, 3);
    field("velocity", p.sat_velocity_m_s, 3);
}

int main(void) {
    size_t size;
    uint8_t *data = fixture("testdata/nav/ESBC00DNK_R_20201770000_01D_MN.rnx", &size);
    SidereonBroadcastEphemeris *nav;
    check(sidereon_broadcast_ephemeris_parse_nav(data, size, &nav));
    free(data);
    printf("{\n  \"core\": \"crates.io:sidereon-core@%s\"", SIDEREON_CORE_VERSION);
    printf(",\n  \"native\": \"git:sidereon-c@%s\"", SIDEREON_C_REVISION);
    geoid();
    geometry();
    source_geometry();
    const double coefficients[4] = {0};
    double klobuchar;
    check(sidereon_klobuchar_native(coefficients, coefficients, 0, 0, 0, 45, 43200, 1575420000, &klobuchar));
    field("klobuchar_default_m", &klobuchar, 1);
    const double receiver[] = {4500000, 500000, 4500000};
    prediction(nav, receiver);
    data = fixture("testdata/trimmed.sp3", &size);
    emission(nav, data, size, receiver);
    SidereonBroadcastOptionsV1 options = sidereon_broadcast_options_v1_default();
    options.selection_policy = SIDEREON_BROADCAST_SELECTION_POLICY_RTKLIB_NEAREST_REFERENCE;
    check(sidereon_broadcast_ephemeris_set_options_v1(nav, &options));
    comparison(nav, data, size);
    free(data);
    sidereon_broadcast_ephemeris_free(nav);
    printf("\n}\n");
    return 0;
}
