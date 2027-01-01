/*
 * Writes testdata/references/tec-sidereon-c.json: inputs and the bit patterns
 * the C library returns for the TEC functions. Every double is the hexadecimal
 * form of its IEEE-754 bits.
 *
 * Build and run from the repository root against the pinned archive for the
 * build machine, for example on Linux arm64 with glibc:
 *
 *   cc -std=c11 -O0 -ffp-contract=off -Iinternal/native \
 *      scripts/generate-tec-reference.c \
 *      internal/native/lib/linux-arm64-glibc/libsidereon_linux_arm64_glibc.a \
 *      -lm -lpthread -ldl -o generate-tec-reference
 *   ./generate-tec-reference > testdata/references/tec-sidereon-c.json
 */
#include <inttypes.h>
#include <stdbool.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#include <sidereon.h>

static void check(enum SidereonStatus status, const char *what) {
    if (status != SIDEREON_STATUS_OK) {
        fprintf(stderr, "%s failed with status %d\n", what, (int)status);
        exit(1);
    }
}

static void bits(double value) {
    uint64_t raw;
    memcpy(&raw, &value, sizeof raw);
    printf("\"0x%016" PRIx64 "\"", raw);
}

static void field(const char *name, double value) {
    printf("\"%s\": ", name);
    bits(value);
}

typedef enum SidereonStatus (*TextCall)(const void *, uint8_t *, size_t, size_t *, size_t *);

static void text(const char *name, const void *handle, TextCall call) {
    size_t written = 0, required = 0;
    check(call(handle, NULL, 0, &written, &required), name);
    uint8_t *buffer = calloc(required + 1, 1);
    check(call(handle, buffer, required, &written, &required), name);
    printf("\"%s\": \"%.*s\"", name, (int)written, (const char *)buffer);
    free(buffer);
}

static void observation_inputs(const struct SidereonPppDualFrequencyObservation *o) {
    printf("\"satellite_id\": \"%s\", \"ambiguity_id\": \"%s\", ", o->satellite_id, o->ambiguity_id);
    field("p1_m", o->p1_m);
    printf(", ");
    field("p2_m", o->p2_m);
    printf(", ");
    field("phi1_cyc", o->phi1_cyc);
    printf(", ");
    field("phi2_cyc", o->phi2_cyc);
    printf(", ");
    field("f1_hz", o->f1_hz);
    printf(", ");
    field("f2_hz", o->f2_hz);
    printf(", \"has_lli1\": %s, \"lli1\": %" PRId64 ", \"has_lli2\": %s, \"lli2\": %" PRId64,
           o->has_lli1 ? "true" : "false", o->lli1, o->has_lli2 ? "true" : "false", o->lli2);
}

static void pierce_point(const struct SidereonTecIonosphericPiercePoint *p) {
    printf("{");
    field("latitude_rad", p->latitude_rad);
    printf(", ");
    field("longitude_rad", p->longitude_rad);
    printf(", ");
    field("latitude_deg", p->latitude_deg);
    printf(", ");
    field("longitude_deg", p->longitude_deg);
    printf(", ");
    field("earth_central_angle_rad", p->earth_central_angle_rad);
    printf(", ");
    field("shell_height_m", p->shell_height_m);
    printf("}");
}

static enum SidereonStatus code_satellite(const void *h, uint8_t *o, size_t n, size_t *w, size_t *r) {
    return sidereon_tec_code_slant_estimate_satellite_id(h, o, n, w, r);
}
static enum SidereonStatus code_ambiguity(const void *h, uint8_t *o, size_t n, size_t *w, size_t *r) {
    return sidereon_tec_code_slant_estimate_ambiguity_id(h, o, n, w, r);
}
static enum SidereonStatus phase_satellite(const void *h, uint8_t *o, size_t n, size_t *w, size_t *r) {
    return sidereon_tec_phase_slant_estimate_satellite_id(h, o, n, w, r);
}
static enum SidereonStatus phase_ambiguity(const void *h, uint8_t *o, size_t n, size_t *w, size_t *r) {
    return sidereon_tec_phase_slant_estimate_ambiguity_id(h, o, n, w, r);
}

struct ArcRef {
    const struct SidereonTecEstimate *estimate;
    size_t arc;
};
static enum SidereonStatus arc_satellite(const void *h, uint8_t *o, size_t n, size_t *w, size_t *r) {
    const struct ArcRef *ref = h;
    return sidereon_tec_estimate_arc_satellite_id(ref->estimate, ref->arc, o, n, w, r);
}
static enum SidereonStatus arc_ambiguity(const void *h, uint8_t *o, size_t n, size_t *w, size_t *r) {
    const struct ArcRef *ref = h;
    return sidereon_tec_estimate_arc_ambiguity_id(ref->estimate, ref->arc, o, n, w, r);
}
static enum SidereonStatus error_text(const void *h, uint8_t *o, size_t n, size_t *w, size_t *r) {
    return sidereon_tec_error_text(*(const enum SidereonTecErrorKind *)h, o, n, w, r);
}

#define COUNT(a) (sizeof(a) / sizeof((a)[0]))

int main(void) {
    const double pi = 3.141592653589793;
    const double l1 = 1575420000.0, l2 = 1227600000.0, l5 = 1176450000.0;
    const double e1 = 1575420000.0, e5a = 1176450000.0;

    struct SidereonTecConfig config;
    check(sidereon_tec_config_default(&config), "config_default");
    check(sidereon_tec_config_validate(config), "config_validate");
    struct SidereonTecConfig high = {450000.0, 6378137.0};

    printf("{\n\"source\": \"sidereon-c %d.%d.%d\",\n", SIDEREON_VERSION_MAJOR, SIDEREON_VERSION_MINOR, SIDEREON_VERSION_PATCH);
    printf("\"config\": {");
    field("shell_height_m", config.shell_height_m);
    printf(", ");
    field("earth_radius_m", config.earth_radius_m);
    printf("},\n");

    printf("\"error_texts\": [");
    for (int kind = 0; kind <= (int)SIDEREON_TEC_ERROR_KIND_INSUFFICIENT_ARC_SAMPLES; kind++) {
        enum SidereonTecErrorKind value = (enum SidereonTecErrorKind)kind;
        printf("%s{", kind ? ", " : "");
        text("text", &value, error_text);
        printf("}");
    }
    printf("],\n");

    const struct SidereonPppDualFrequencyObservation observations[] = {
        {"G01", "G01", 20000002.0, 20000000.0, 110000000.0, 85000000.0, l1, l2, false, 0, false, 0},
        {"G07", "G07:L1L2", 22345678.912, 22345684.337, 117425311.4821, 91500271.7313, l1, l2, true, 0, true, 1},
        {"G24", "G24:L1L5", 24098113.071, 24098121.456, 126636581.2207, 94565217.9944, l1, l5, false, 0, true, 4},
        {"E11", "E11", 25711934.605, 25711929.118, 135117553.0462, 100898011.6238, e1, e5a, true, 2, false, 0},
    };
    printf("\"observations\": [\n");
    for (size_t i = 0; i < COUNT(observations); i++) {
        const struct SidereonPppDualFrequencyObservation *o = &observations[i];
        double code_gf, phase_gf;
        check(sidereon_tec_code_geometry_free_m(o, &code_gf), "code_geometry_free_m");
        check(sidereon_tec_phase_geometry_free_m(o, &phase_gf), "phase_geometry_free_m");
        struct SidereonTecCodeSlantEstimate *code = NULL;
        struct SidereonTecPhaseSlantEstimate *phase = NULL;
        check(sidereon_tec_estimate_code_slant(o, &code), "estimate_code_slant");
        check(sidereon_tec_estimate_phase_slant(o, &phase), "estimate_phase_slant");
        struct SidereonTecCodeSlantEstimateInfo code_info;
        struct SidereonTecPhaseSlantEstimateInfo phase_info;
        check(sidereon_tec_code_slant_estimate_info(code, &code_info), "code_slant_estimate_info");
        check(sidereon_tec_phase_slant_estimate_info(phase, &phase_info), "phase_slant_estimate_info");
        printf("%s{", i ? ",\n" : "");
        observation_inputs(o);
        printf(", ");
        field("code_geometry_free_m", code_gf);
        printf(", ");
        field("phase_geometry_free_m", phase_gf);
        printf(",\n \"code\": {");
        text("satellite_id", code, code_satellite);
        printf(", ");
        text("ambiguity_id", code, code_ambiguity);
        printf(", ");
        field("geometry_free_m", code_info.code_geometry_free_m);
        printf(", ");
        field("slant_tec_tecu", code_info.slant_tec_tecu);
        printf("},\n \"phase\": {");
        text("satellite_id", phase, phase_satellite);
        printf(", ");
        text("ambiguity_id", phase, phase_ambiguity);
        printf(", ");
        field("geometry_free_m", phase_info.phase_geometry_free_m);
        printf(", ");
        field("slant_tec_tecu", phase_info.slant_tec_tecu);
        printf("}}");
        sidereon_tec_code_slant_estimate_free(code);
        sidereon_tec_phase_slant_estimate_free(phase);
    }
    printf("\n],\n");

    const double slant_inputs[][3] = {
        {2.0, l1, l2}, {-5.425, l1, l2}, {8.385, l1, l5}, {0.0, l1, l2}, {1.0e-9, e1, e5a}, {-3.7251, l2, l1},
    };
    printf("\"slant\": [\n");
    for (size_t i = 0; i < COUNT(slant_inputs); i++) {
        double code, phase;
        check(sidereon_tec_slant_from_code_geometry_free_m(slant_inputs[i][0], slant_inputs[i][1], slant_inputs[i][2], &code), "slant_from_code");
        check(sidereon_tec_slant_from_phase_geometry_free_m(slant_inputs[i][0], slant_inputs[i][1], slant_inputs[i][2], &phase), "slant_from_phase");
        printf("%s{", i ? ",\n" : "");
        field("geometry_free_m", slant_inputs[i][0]);
        printf(", ");
        field("f1_hz", slant_inputs[i][1]);
        printf(", ");
        field("f2_hz", slant_inputs[i][2]);
        printf(", ");
        field("code_slant_tec_tecu", code);
        printf(", ");
        field("phase_slant_tec_tecu", phase);
        printf("}");
    }
    printf("\n],\n");

    const double elevations[] = {0.0, 0.08726646259971647, 0.3, 0.7853981633974483, 1.2, pi / 2};
    const struct SidereonTecConfig configs[] = {config, high};
    printf("\"mapping\": [\n");
    for (size_t c = 0; c < COUNT(configs); c++) {
        for (size_t i = 0; i < COUNT(elevations); i++) {
            double slant = 17.25 + 3.5 * (double)i, mapping, vertical;
            check(sidereon_tec_thin_shell_mapping_function(elevations[i], configs[c], &mapping), "mapping_function");
            check(sidereon_tec_vertical_from_slant(slant, elevations[i], configs[c], &vertical), "vertical_from_slant");
            printf("%s{", (c || i) ? ",\n" : "");
            field("elevation_rad", elevations[i]);
            printf(", ");
            field("shell_height_m", configs[c].shell_height_m);
            printf(", ");
            field("earth_radius_m", configs[c].earth_radius_m);
            printf(", ");
            field("mapping_function", mapping);
            printf(", ");
            field("slant_tec_tecu", slant);
            printf(", ");
            field("vertical_tec_tecu", vertical);
            printf("}");
        }
    }
    printf("\n],\n");

    const double pierce_inputs[][4] = {
        {0.4, -1.2, pi / 2, 0.7},  {0.0, 0.0, pi / 2, 0.0},     {0.6981317007977318, 3.1, 0.2, 1.5},
        {-0.9, -3.0, 0.35, 4.4},   {1.5533430342749532, 0.3, 0.1, 0.0}, {0.25, 2.0, 0.0, 5.9},
        {-pi / 2, 1.0, 0.5, 2.2},
    };
    printf("\"pierce\": [\n");
    for (size_t c = 0; c < COUNT(configs); c++) {
        for (size_t i = 0; i < COUNT(pierce_inputs); i++) {
            struct SidereonTecIonosphericPiercePoint point;
            check(sidereon_tec_ionospheric_pierce_point(pierce_inputs[i][0], pierce_inputs[i][1], pierce_inputs[i][2], pierce_inputs[i][3], configs[c], &point), "pierce_point");
            printf("%s{", (c || i) ? ",\n" : "");
            field("receiver_latitude_rad", pierce_inputs[i][0]);
            printf(", ");
            field("receiver_longitude_rad", pierce_inputs[i][1]);
            printf(", ");
            field("elevation_rad", pierce_inputs[i][2]);
            printf(", ");
            field("azimuth_rad", pierce_inputs[i][3]);
            printf(", ");
            field("shell_height_m", configs[c].shell_height_m);
            printf(", ");
            field("earth_radius_m", configs[c].earth_radius_m);
            printf(", \"point\": ");
            pierce_point(&point);
            printf("}");
        }
    }
    printf("\n],\n");

    const struct SidereonTecLevelingSample arc[] = {
        {21.37, 148.912, 0.31}, {20.84, 149.377, 0.42}, {22.905, 150.041, 0.55}, {19.66, 148.25, 0.71}, {18.13, 146.903, 0.93},
    };
    struct SidereonTecLevelingResult *leveled = NULL;
    check(sidereon_tec_level_slant_arc(arc, COUNT(arc), config, &leveled), "level_slant_arc");
    double bias;
    size_t leveled_count;
    check(sidereon_tec_leveling_result_info(leveled, &bias, &leveled_count), "leveling_result_info");
    struct SidereonTecLeveledSample *rows = calloc(leveled_count, sizeof *rows);
    size_t written = 0, required = 0;
    check(sidereon_tec_leveling_result_samples(leveled, rows, leveled_count, &written, &required), "leveling_result_samples");
    printf("\"leveling\": {\"samples\": [\n");
    for (size_t i = 0; i < COUNT(arc); i++) {
        printf("%s{", i ? ",\n" : "");
        field("code_slant_tec_tecu", arc[i].code_slant_tec_tecu);
        printf(", ");
        field("phase_slant_tec_tecu", arc[i].phase_slant_tec_tecu);
        printf(", ");
        field("elevation_rad", arc[i].elevation_rad);
        printf("}");
    }
    printf("\n], ");
    field("phase_bias_tecu", bias);
    printf(", \"leveled\": [\n");
    for (size_t i = 0; i < written; i++) {
        printf("%s{", i ? ",\n" : "");
        field("code_slant_tec_tecu", rows[i].code_slant_tec_tecu);
        printf(", ");
        field("phase_slant_tec_tecu", rows[i].phase_slant_tec_tecu);
        printf(", ");
        field("leveled_slant_tec_tecu", rows[i].leveled_slant_tec_tecu);
        printf(", ");
        field("mapping_function", rows[i].mapping_function);
        printf(", ");
        field("vertical_tec_tecu", rows[i].vertical_tec_tecu);
        printf("}");
    }
    printf("\n]},\n");
    free(rows);
    sidereon_tec_leveling_result_free(leveled);

    /* Four epochs. G24 changes its ambiguity identifier at the third epoch, so
     * the stream holds four arcs. */
    enum { EPOCHS = 4, SATELLITES = 3 };
    const char *satellites[SATELLITES] = {"G07", "E11", "G24"};
    const double second[SATELLITES] = {l2, e5a, l5};
    const double range[SATELLITES] = {22345678.912, 25711934.605, 24098113.071};
    const double code_delay[SATELLITES] = {5.425, 3.118, 8.385};
    const double elevation0[SATELLITES] = {0.62, 1.05, 0.33};
    const double azimuth0[SATELLITES] = {0.8, 3.9, 5.5};
    struct SidereonTecObservation stream[EPOCHS][SATELLITES];
    struct SidereonTecEpoch epochs[EPOCHS];
    for (int e = 0; e < EPOCHS; e++) {
        for (int s = 0; s < SATELLITES; s++) {
            const char *ambiguity = satellites[s];
            if (s == 2) {
                ambiguity = e < 2 ? "G24:a" : "G24:b";
            }
            double step = (double)e;
            double p1 = range[s] + 311.25 * step;
            double p2 = p1 + code_delay[s] + 0.0625 * step + 0.03125 * (double)((e + s) % 2);
            double phi1 = p1 * l1 / 299792458.0 + 1234.5 + 100.0 * (double)s;
            double phi2 = (p2 - 0.4 * code_delay[s]) * second[s] / 299792458.0 - 987.25 + 50.0 * (double)(e >= 2 && s == 2);
            stream[e][s].observation = (struct SidereonPppDualFrequencyObservation){
                satellites[s], ambiguity, p1, p2, phi1, phi2, l1, second[s], false, 0, false, 0};
            stream[e][s].elevation_rad = elevation0[s] + 0.0125 * step;
            stream[e][s].azimuth_rad = azimuth0[s] - 0.02 * step;
        }
        epochs[e].time_s = 30.0 * (double)e;
        epochs[e].receiver_latitude_rad = 0.6981317007977318;
        epochs[e].receiver_longitude_rad = -1.8325957145940461;
        epochs[e].observations = stream[e];
        epochs[e].observation_count = SATELLITES;
    }
    struct SidereonTecEstimate *estimate = NULL;
    check(sidereon_tec_estimate(epochs, EPOCHS, config, &estimate), "estimate");
    printf("\"estimate\": {\"epochs\": [\n");
    for (int e = 0; e < EPOCHS; e++) {
        printf("%s{", e ? ",\n" : "");
        field("time_s", epochs[e].time_s);
        printf(", ");
        field("receiver_latitude_rad", epochs[e].receiver_latitude_rad);
        printf(", ");
        field("receiver_longitude_rad", epochs[e].receiver_longitude_rad);
        printf(", \"observations\": [\n");
        for (int s = 0; s < SATELLITES; s++) {
            printf("%s {\"observation\": {", s ? ",\n" : "");
            observation_inputs(&stream[e][s].observation);
            printf("}, ");
            field("elevation_rad", stream[e][s].elevation_rad);
            printf(", ");
            field("azimuth_rad", stream[e][s].azimuth_rad);
            printf("}");
        }
        printf("]}");
    }
    printf("\n], \"arcs\": [\n");
    size_t arc_count;
    check(sidereon_tec_estimate_arc_count(estimate, &arc_count), "estimate_arc_count");
    for (size_t a = 0; a < arc_count; a++) {
        struct ArcRef ref = {estimate, a};
        double arc_bias;
        size_t sample_count;
        check(sidereon_tec_estimate_arc_info(estimate, a, &arc_bias, &sample_count), "estimate_arc_info");
        printf("%s{", a ? ",\n" : "");
        text("satellite_id", &ref, arc_satellite);
        printf(", ");
        text("ambiguity_id", &ref, arc_ambiguity);
        printf(", ");
        field("phase_bias_tecu", arc_bias);
        printf(", \"samples\": [\n");
        for (size_t i = 0; i < sample_count; i++) {
            struct SidereonTecEstimateSample sample;
            check(sidereon_tec_estimate_sample(estimate, a, i, &sample), "estimate_sample");
            printf("%s {", i ? ",\n" : "");
            field("time_s", sample.time_s);
            printf(", ");
            field("elevation_rad", sample.elevation_rad);
            printf(", ");
            field("azimuth_rad", sample.azimuth_rad);
            printf(", ");
            field("code_geometry_free_m", sample.code_geometry_free_m);
            printf(", ");
            field("phase_geometry_free_m", sample.phase_geometry_free_m);
            printf(", ");
            field("code_slant_tec_tecu", sample.code_slant_tec_tecu);
            printf(", ");
            field("phase_slant_tec_tecu", sample.phase_slant_tec_tecu);
            printf(", ");
            field("leveled_slant_tec_tecu", sample.leveled_slant_tec_tecu);
            printf(", ");
            field("mapping_function", sample.mapping_function);
            printf(", ");
            field("vertical_tec_tecu", sample.vertical_tec_tecu);
            printf(", \"pierce_point\": ");
            pierce_point(&sample.pierce_point);
            printf("}");
        }
        printf("]}");
    }
    printf("\n]}\n}\n");
    sidereon_tec_estimate_free(estimate);
    return 0;
}
