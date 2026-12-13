#ifndef SIDEREON_4_4_H
#define SIDEREON_4_4_H
#include <sidereon.h>

/* Additional declarations for the 4.4 system library. */
#define SIDEREON_PROPAGATION_INTEGRATOR_AUTOMATIC 2

enum SidereonStatus sidereon_rtcm_glonass_ephemeris_to_broadcast_record(
    const struct SidereonRtcmGlonassEphemeris *eph,
    double reception_gpst_j2000_s,
    struct SidereonGlonassRecord *out);

typedef enum SidereonRelposStatus {
    SIDEREON_RELPOS_STATUS_NONE = 0,
    SIDEREON_RELPOS_STATUS_FIXED = 1,
    SIDEREON_RELPOS_STATUS_FLOAT = 2,
    SIDEREON_RELPOS_STATUS_DIFFERENTIAL = 4,
    SIDEREON_RELPOS_STATUS_SINGLE = 5,
} SidereonRelposStatus;

typedef enum SidereonGalileoIonosphereModel {
    SIDEREON_GALILEO_IONOSPHERE_MODEL_GPS_KLOBUCHAR = 0,
    SIDEREON_GALILEO_IONOSPHERE_MODEL_NEQUICK_G = 1,
} SidereonGalileoIonosphereModel;

typedef enum SidereonRelposMode {
    SIDEREON_RELPOS_MODE_KINEMATIC = 0,
    SIDEREON_RELPOS_MODE_STATIC = 1,
} SidereonRelposMode;

typedef enum SidereonRelposAmbiguityMode {
    SIDEREON_RELPOS_AMBIGUITY_MODE_OFF = 0,
    SIDEREON_RELPOS_AMBIGUITY_MODE_CONTINUOUS = 1,
    SIDEREON_RELPOS_AMBIGUITY_MODE_INSTANTANEOUS = 2,
    SIDEREON_RELPOS_AMBIGUITY_MODE_FIX_AND_HOLD = 3,
} SidereonRelposAmbiguityMode;

typedef enum SidereonRelposGlonassAmbiguityMode {
    SIDEREON_RELPOS_GLONASS_AMBIGUITY_MODE_OFF = 0,
    SIDEREON_RELPOS_GLONASS_AMBIGUITY_MODE_ON = 1,
    SIDEREON_RELPOS_GLONASS_AMBIGUITY_MODE_AUTOCAL = 2,
    SIDEREON_RELPOS_GLONASS_AMBIGUITY_MODE_FIX_AND_HOLD = 3,
} SidereonRelposGlonassAmbiguityMode;

typedef enum SidereonRelposReceiver {
    SIDEREON_RELPOS_RECEIVER_ROVER = 1,
    SIDEREON_RELPOS_RECEIVER_BASE = 2,
} SidereonRelposReceiver;

typedef struct SidereonRtklibRelpos SidereonRtklibRelpos;

typedef struct SidereonGeodesicDirectDetailedResult {
    double lat2_deg;
    double lon2_deg;
    double azi2_deg;
    double s12_m;
    double a12_deg;
    double m12_m;
    double scale12;
    double scale21;
} SidereonGeodesicDirectDetailedResult;

typedef struct SidereonGeodesicInverseDetailedResult {
    double s12_m;
    double azi1_deg;
    double azi2_deg;
    double a12_deg;
    double m12_m;
    double scale12;
    double scale21;
} SidereonGeodesicInverseDetailedResult;

typedef struct SidereonRelposOptions {
    uint32_t mode;
    bool dynamics;
    size_t frequencies;
    uint32_t systems;
    double elevation_mask_rad;
    uint32_t ambiguity_mode;
    uint32_t glonass_ambiguity_mode;
    bool beidou_ambiguities;
    bool ambiguity_filter;
    uint32_t max_outage;
    int32_t min_lock;
    int32_t min_fix_satellites;
    int32_t min_hold_satellites;
    int32_t min_drop_satellites;
    int32_t min_fix;
    double code_phase_ratio[3];
    double phase_error_m;
    double phase_error_elevation_m;
    double phase_error_baseline_m;
    double satellite_clock_stability;
    double initial_bias_std_cycles;
    double bias_process_noise;
    double ratio_threshold;
    double max_position_variance_m2;
    double min_ratio_threshold;
    double max_ratio_threshold;
    double ambiguity_elevation_mask_rad;
    double hold_elevation_mask_rad;
    double slip_threshold_m;
    double hold_variance_cycles2;
    double max_age_s;
    double max_innovation_m[2];
    size_t iterations;
    double base_ecef_m[3];
    bool solid_earth_tide;
    double antenna_offset_enu_m[2][3][3];
    double antenna_delta_enu_m[2][3];
} SidereonRelposOptions;

typedef struct SidereonRinexSppOptionsV2 {
    struct SidereonRinexSppOptions base;
    struct SidereonSppModelOptions models;
    uint32_t galileo_ionosphere;
} SidereonRinexSppOptionsV2;

typedef struct SidereonRelposSolution {
    uint8_t status;
    uint8_t satellites;
    float ratio;
    int32_t fix_count;
    uint64_t relative_epochs;
    double position_ecef_m[3];
    double base_ecef_m[3];
    double fixed_state[3];
    double fixed_covariance[9];
} SidereonRelposSolution;

typedef struct SidereonRelposObservation {
    uint32_t system;
    uint16_t prn;
    uint32_t receiver;
    struct SidereonRtklibEpoch time;
    uint8_t codes[3];
    uint8_t lli[3];
    double frequency_hz[3];
    double carrier_phase_cycles[3];
    double pseudorange_m[3];
    double satellite_position_m[3];
    double satellite_clock_s;
    double ephemeris_variance_m2;
    int32_t satellite_health;
} SidereonRelposObservation;

typedef struct SidereonRelposRoverFix {
    bool solved;
    struct SidereonRtklibEpoch time;
    double ecef_m[3];
    uint8_t status;
    uint8_t satellites;
    float ratio;
    const struct SidereonAzimuthElevationRad *azimuth_elevation_rad;
    size_t angle_count;
} SidereonRelposRoverFix;

typedef struct SidereonRelposEpoch {
    const struct SidereonRelposObservation *observations;
    size_t observation_count;
    struct SidereonRelposRoverFix rover_fix;
} SidereonRelposEpoch;

typedef struct SidereonRtcmSppEpochTime {
    uint32_t system;
    uint32_t epoch_time;
    double t_rx_j2000_s;
    struct SidereonCalendarEpoch epoch;
} SidereonRtcmSppEpochTime;

enum SidereonStatus sidereon_geodesic_direct_detailed(double lat1_deg,
                                                      double lon1_deg,
                                                      double azi1_deg,
                                                      double distance_m,
                                                      struct SidereonGeodesicDirectDetailedResult *out_result);

enum SidereonStatus sidereon_geodesic_inverse_detailed(double lat1_deg,
                                                       double lon1_deg,
                                                       double lat2_deg,
                                                       double lon2_deg,
                                                       struct SidereonGeodesicInverseDetailedResult *out_result);

enum SidereonStatus sidereon_ocean_tide_loading_arg2(const double *station_ecef_m,
                                                     int32_t year,
                                                     int32_t month,
                                                     int32_t day,
                                                     double fhr,
                                                     const struct SidereonOceanLoadingBlq *blq,
                                                     double *out_m);

enum SidereonStatus sidereon_ppp_filter_update(double *state,
                                               size_t n,
                                               double *covariance,
                                               size_t covariance_len,
                                               const double *design,
                                               size_t design_len,
                                               const double *innovation,
                                               size_t m,
                                               const double *noise,
                                               size_t noise_len);

struct SidereonRelposOptions sidereon_relpos_options_default(void);

enum SidereonStatus sidereon_rinex_spp_inputs_galileo_nequick(const struct SidereonRinexSppInputs *inputs,
                                                              size_t index,
                                                              struct SidereonGalileoNequickCoeffs *out);

enum SidereonStatus sidereon_rinex_spp_inputs_solve(const struct SidereonRinexSppInputs *inputs,
                                                    const struct SidereonBroadcastEphemeris *broadcast,
                                                    bool with_geodetic,
                                                    const struct SidereonSppSolvePolicy *policy,
                                                    struct SidereonRinexSppSolutions **out_solutions);

struct SidereonRinexSppOptionsV2 sidereon_rinex_spp_options_v2_default(void);

enum SidereonStatus sidereon_rtklib_relpos_covariance(const struct SidereonRtklibRelpos *filter,
                                                      double *out,
                                                      size_t capacity,
                                                      size_t *out_written,
                                                      size_t *out_required);

void sidereon_rtklib_relpos_free(struct SidereonRtklibRelpos *filter);

enum SidereonStatus sidereon_rtklib_relpos_new(const struct SidereonRelposOptions *options,
                                               struct SidereonRtklibRelpos **out_filter);

enum SidereonStatus sidereon_rtklib_relpos_solution(const struct SidereonRtklibRelpos *filter,
                                                    struct SidereonRelposSolution *out);

enum SidereonStatus sidereon_rtklib_relpos_state(const struct SidereonRtklibRelpos *filter,
                                                 double *out,
                                                 size_t capacity,
                                                 size_t *out_written,
                                                 size_t *out_required);

enum SidereonStatus sidereon_rtklib_relpos_update(struct SidereonRtklibRelpos *filter,
                                                  const struct SidereonRelposEpoch *epoch,
                                                  bool *out_solved);

enum SidereonStatus sidereon_rtklib_relpos_valid_satellite(const struct SidereonRtklibRelpos *filter,
                                                           size_t sat,
                                                           size_t frequency,
                                                           bool *out);

enum SidereonStatus sidereon_rtklib_satellite_number(uint32_t system,
                                                     uint16_t prn,
                                                     size_t *out_sat);

enum SidereonStatus sidereon_rtklib_satellite_system(size_t sat,
                                                     uint32_t *out_system,
                                                     uint16_t *out_prn);

enum SidereonStatus sidereon_solve_spp_from_rinex_obs_v2(const struct SidereonBroadcastEphemeris *broadcast,
                                                         const struct SidereonRinexObs *obs,
                                                         const struct SidereonRinexSppOptionsV2 *options,
                                                         bool with_geodetic,
                                                         const struct SidereonSppSolvePolicy *policy,
                                                         struct SidereonRinexSppSolutions **out_solutions);

enum SidereonStatus sidereon_spp_inputs_from_rinex_obs_v2(const struct SidereonRinexObs *obs,
                                                          const struct SidereonBroadcastEphemeris *broadcast,
                                                          const struct SidereonRinexSppOptionsV2 *options,
                                                          struct SidereonRinexSppInputs **out_inputs);

enum SidereonStatus sidereon_spp_inputs_from_rtcm_msm(const struct SidereonRtcmMessages *messages,
                                                      const struct SidereonBroadcastEphemeris *broadcast,
                                                      const struct SidereonRinexSppOptionsV2 *options,
                                                      const struct SidereonRtcmSppEpochTime *times,
                                                      size_t time_count,
                                                      struct SidereonRinexSppInputs **out_inputs);

enum SidereonStatus sidereon_tai_to_utc_jd(double part1, double part2, double *out_jd);

enum SidereonStatus sidereon_try_dop_rtklib(const struct SidereonAzimuthElevationRad *azimuth_elevation_rad,
                                            size_t count,
                                            double elevation_mask_rad,
                                            struct SidereonDop *out_dop);

enum SidereonStatus sidereon_try_find_leap_seconds(double jd_utc, double *out_seconds);

enum SidereonStatus sidereon_utc_to_tai_jd(double part1, double part2, double *out_jd);

#endif
