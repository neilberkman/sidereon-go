# Sidereon Go coverage review

Gate result: PASS

The vendored C header, `internal/native/include/sidereon.h`, belongs to the
sidereon-c version in `internal/native/lib/sidereon-c.ref`. Between releases it
can be ahead of that version; `./scripts/check-release.sh` refuses to release
until the two agree.

## C interface inventory

<!-- counts, written by scripts/check-abi-coverage.sh -->
The C header declares 4300 functions. `audit/ABI_IMPLEMENTATION_MAP.md` lists
each one: 4108 direct calls, 159 composed operations, and 33 intentional
exclusions.
<!-- end of counts -->

The declarations added after 4.6.0 are all direct calls:

- Terrain horizon masks (`sidereon_horizon_mask_*`,
  `sidereon_terrain_horizon_from_*`) and DTED stores built in memory
  (`sidereon_mmap_terrain_from_dted_*`).
- Regional geoid grids and their reference data (`sidereon_geoid_grid_*`),
  geodesics and polygons on any ellipsoid (`sidereon_geodesic_ellipsoid_*`,
  `sidereon_geodesic_polygon_*`), and plate motion
  (`sidereon_frame_catalog_plate_*`,
  `sidereon_frame_catalog_propagate_position_on_plate`,
  `sidereon_frame_catalog_transform_between_epochs`).
- Earth orientation files (`sidereon_eop_*`), IGS ERP files
  (`sidereon_igs_erp_*`), GNSS almanacs (`sidereon_gnss_almanac_*`), and NMEA
  messages (`sidereon_nmea_parse_message`, `sidereon_nmea_rewrite_message`,
  `sidereon_nmea_write_gst`, `sidereon_nmea_write_vtg`).
- Split TT, GPS coordinate, and split MJD epochs, ISO 8601, and CCSDS CDS and
  CUC time codes (`sidereon_timescales_from_*`, `sidereon_gps_coord_*`,
  `sidereon_mjd_split_*`, `sidereon_instant_*`, `sidereon_iso8601_*`,
  `sidereon_ccsds_*`).
- Exact passes and look angles at instants (`sidereon_exact_pass_*`,
  `sidereon_tle_*`, `sidereon_satellite_constellation_*`), delays and mapping
  factors at RTKLIB epochs (`sidereon_*_at_rtklib_epoch`), split-date almanac
  events (`sidereon_almanac_*_jd`), and the TEME to GCRS matrix.
- Eckstein-Hechler zonal terms (`sidereon_eckstein_hechler_*_with_terms`),
  catalog screening (`sidereon_screen_tca_catalog`,
  `sidereon_tca_catalog_*`), and the TCA position covariance transform.
- Dense quadratic programs, bounded and non-negative least squares, and solve
  options (`sidereon_dense_qp_*`, `sidereon_linear_least_squares_*`,
  `sidereon_lsq_linear_bvls`, `sidereon_nnls*`,
  `sidereon_solve_data_problem*_with_options`).
- Broadcast store options and transmission times, BeiDou group delays, SBAS
  ionosphere variance models, Doppler velocity V2 solves, SPP with placement
  pseudoranges, integer search options, and relative positioning V2
  (`navigation_47.go`, `lambda_relpos_47.go`).
- Observables batches with media (`sidereon_*_observables_batch*`) and IONEX
  slant delay results (`sidereon_ionex_slant_delay_results*_v2`,
  `sidereon_ionex_slant_delays_v2`).
- The NeQuick-G arithmetic of the positioning solves
  (`sidereon_*_with_nequick_g_arithmetic`), chosen with
  `NequickGArithmetic`.
- Non-Earth body-fixed frames (`sidereon_body_fixed_frame_*`,
  `sidereon_body_fixed_*_km_new`, `sidereon_body_inertial_*_km_new`),
  IAU WGCCRE 2015 orientations (`sidereon_iau_*`), body orientations
  (`sidereon_body_orientation_*`), binary PCK kernels and kernel pools
  (`sidereon_binary_pck_*`), lunar Principal-Axis and Mean-Earth frames
  (`sidereon_moon_*`), ellipsoids (`sidereon_body_ellipsoid_*`),
  planetocentric and planetographic coordinates, sub-observer points,
  illumination angles, surface observers, and surface observations
  (`sidereon_observe_from_body_surface_*`) bind `body_frames.go`.
- RINEX 4 BeiDou CNAV-1/2/3 and NavIC L1 records
  (`sidereon_modern_*`, `sidereon_beidou_*`, `sidereon_navic_l1_fields_default`,
  `sidereon_parse_rinex_nav_modern_records`, `sidereon_rinex_nav_modern_records_*`,
  `sidereon_encode_rinex_nav_v4_modern`), the modern records of broadcast stores
  (`sidereon_broadcast_ephemeris_*modern*`), and the checked legacy BeiDou
  delay (`sidereon_broadcast_group_delays_try_beidou_code_delay_m`) bind
  `modern_nav.go`.
- Single-query IONEX receiver height (`sidereon_ionex_slant_delay*_v2`),
  V2 emission-media options (`sidereon_emission_media_options_v2_init`,
  `sidereon_*_emission_media_batch_v2`), ZWD/VMF1 troposphere zenith, slant,
  and split-JD mapping (`sidereon_tropo_zwd_*`, `sidereon_tropo_zenith_*`,
  `sidereon_tropo_mapping_factors*_with_options`), V3 SPP/DGNSS/Doppler/static
  solves (`sidereon_solve_spp_batch_*_v3`, `sidereon_solve_spp_v3_at_exact_epoch`,
  `sidereon_solve_*_with_doppler_v3`, `sidereon_dgnss_position_solve_v3`,
  `sidereon_static_position_epoch_v3_init`, `sidereon_solve_static_position_*_v3`),
  V3 RINEX/RTCM signal-policy and satellite-filter assembly and solves
  (`sidereon_rinex_spp_options_v3_init`, `sidereon_*_from_rinex_obs*_v3`,
  `sidereon_spp_inputs_from_rtcm_msm_v2`), V2 TCA independent default
  covariances and RTN process noise (`sidereon_tca_pc_options_v2_init`,
  `sidereon_tca_collision_probability_v2`, `sidereon_tca_find_conjunctions_v2`,
  `sidereon_tca_screen_conjunctions_from_tle_catalog_v2`,
  `sidereon_tca_propagated_covariance_pc_options_v2_init`,
  `sidereon_tca_find_conjunctions_with_propagated_covariance_from_tles_v2`),
  V3 orbit-fit geometry thresholds (`sidereon_orbit_fit_options_v3_*`,
  `sidereon_fit_*_v3`), SP3 orbit events whose gap fit takes them
  (`sidereon_gap_fit_options_v2_default`,
  `sidereon_sp3_orbit_event_options_v2_default`, `sidereon_sp3_orbit_events_v2`),
  the serial SPP batch with per-epoch V3 inputs
  (`sidereon_spp_batch_input_v3_init`, `sidereon_solve_spp_batch_v3_serial`),
  RINEX epoch inputs as V3 inputs
  (`sidereon_rinex_spp_inputs_epoch_inputs_v3`), and space-weather table
  policies across sampling, drag,
  decay, and orbit parameter fitting (`sidereon_space_weather_table_with_policy`,
  `sidereon_space_weather_table_policy`,
  `sidereon_sourced_drag_force_new_with_policy`,
  `sidereon_estimate_decay_with_space_weather_table_and_policy`,
  `sidereon_estimate_decay_with_source_policy_and_context`) bind
  `ionex_height.go`, `observables.go`, `tropo_options.go`, `spp_v3_solves.go`,
  `rinex_spp_v3.go`, `spp_remaining.go`, `tca_v2.go`, `conjunction.go`,
  `orbit_fit.go`, `satellite_events.go`, and `space_weather_policy.go`.

The new SPK segment types need no new declaration: `LoadSPK`, `SPK.State`, and
`SPK.StateInFrame` read them. The error families `body_frame`, `pck`,
`body_observe`, and `rinex_nav` map to `BodyFrameError`, `PCKError`,
`BodyObserveError`, and `RINEXNavError`.

## Historical Python 1.1.1 surface

The baseline is `../../repos/sidereon-python` at HEAD `53be271eaf9974b3cf451065d0b0225f436bb944`, with `python/sidereon/__init__.pyi` SHA-256 `24d0712209e561c03f52148006540a151e12aa048dc3bcd7ceb845f87be848f9`. The package implementation exposes 1,194 unique names in its final `__all__` construction. The typed surface has 701 classes and 465 function declarations, or 464 unique function names because `raim` is overloaded. Auxiliary stubs contain 81 classes and 62 functions across `data.pyi`, `distribution.pyi`, `exact_cache.pyi`, `exact_sp3.pyi`, and `ntrip.pyi`.

The complete family review is in `audit/COVERAGE_MAP.md`. It covers the positioning families (SP3, exact products, SPP, DGNSS, RTK, PPP, broadcast, observations, RINEX, RTCM, NMEA), astro families (TLE/SGP4, frames, time, passes, conjunction/TCA, orbit utilities and codecs), distribution families (SBAS, SSR, NTRIP, data/catalog/cache), geodesy families (coordinates, geoid, terrain, DTED, antenna/ANTEX, atmospheric and RF helpers), estimation families (metrics, covariance, DOP, RAIM/FDE, filters, NIS, clock/Allan), and presentation/path adapters. Each family has a C route or an explicitly Go-owned adapter; no documented numeric/parser family is left without an expression.

## Historical C 1.2.0 interface comparison

| Capability | Python evidence | Current C/Rust evidence | Finding |
| --- | --- | --- | --- |
| `build_rinex_rtk_arc` | `__init__.pyi:3482`; `src/rtk.rs:2796` | header:19718; `bindings/c/src/rtk.rs:4287` | Dedicated builder. Count, epoch metadata, base/rover observations, satellite positions, wavelengths, offsets, skipped count, ownership and free are present. |
| `build_dual_frequency_rinex_rtk_arc` | `__init__.pyi:3717`; `src/rtk.rs:2814` | header:19703; `bindings/c/src/rtk.rs:4342` | Dedicated builder. Count, metadata, sort key, observations, all/base/rover satellite positions, skipped count, ownership and free are present. |
| covariance6 km↔m, diagonal, PSD interpolation | `__init__.pyi:13376-13382`; `src/covariance.rs:558-594` | header:20845-20878; `bindings/c/src/covariance.rs:293-375` | Complete 6x6 matrix input/output and unit/interpolation/validation operations are present. |
| covariance6 ECI↔RTN | `__init__.pyi:13385-13388`; `src/covariance.rs:597-622` | header:20834-20901; `bindings/c/src/covariance.rs:423-489` | Both transforms and validation delegate to public `Covariance6` semantics; full matrix output is copied. |
| `parse_rinex_nav_lenient` | `__init__.pyi:13290`; `src/rinex.rs:2821` | header:26188-26200; `bindings/c/src/rinex.rs:867-1020` | Dedicated owned result with record count/items and skipped count/items/messages. Diagnostics are not discarded. |
| `parse_sbas_ems_lines` | `__init__.pyi:12553`; `src/sbas_ssr.rs:2224` | header:26210; `bindings/c/src/sbas.rs:79-116` | Dedicated line parser returns owned blocks; count/item and byte query/copy accessors are present. |
| `parse_sbas_rtklib_lines` | `__init__.pyi:12554`; `src/sbas_ssr.rs:2232` | header:26221; `bindings/c/src/sbas.rs:99-116` | Dedicated line parser returns owned blocks with the same complete access pattern. |
| `parse_rinex_glonass_records` | `__init__.pyi:6293`; `src/rinex.rs:2904` | header:26153-26164, 27979-28017; `bindings/c/src/rinex.rs:1276-1512` | Representable records and skipped raw tokens are separate copied outputs, including extended slots that cannot become a typed record. |
| `parse_rinex_iono_corrections` | `__init__.pyi:6294`; `src/rinex.rs:2914` | header:26164; `bindings/c/src/rinex.rs:1479-1527` | Presence-tagged GPS/BeiDou alpha/beta values are retained. |
| `parse_rinex_leap_seconds` | `__init__.pyi:6295`; `src/rinex.rs:2920` | header:26175; `bindings/c/src/rinex.rs:1529-1567` | Optional value and presence flag are retained. |
| bare SSR decode and bias/accessor surface | `__init__.pyi:12664-12723`; `src/sbas_ssr.rs:2253-2261` | header:33825-33944; `bindings/c/src/ssr.rs:403-735` | Header fields plus orbit, clock, URA, code-bias and phase-bias counts and records are exposed. Nested signal arrays have count and query/copy accessors; free is present. |
| `sbas_prn_to_satellite_id` | `__init__.pyi:12555`; `src/sbas_ssr.rs:2240` | header:30715; `bindings/c/src/sbas.rs:39-59` | Exact token mapping is returned as copied bytes; no-match is successful zero-length output. |
| reverse `satellite_id_to_sbas_prn` | `__init__.pyi:12556`; `src/sbas_ssr.rs:2246-2248` | forward route at header:30715; core semantics at `crates/sidereon-core/src/sbas/store.rs:747-758` | No direct reverse C name exists, but the finite inverse is fully expressible by testing the documented PRN domain against the exact C forward route. It is a Go convenience, not a second numeric implementation. |
| bare `SsrMessage.encode` | `__init__.pyi:12695`; SSR implementation | generic `sidereon_rtcm_message_encode` and `sidereon_rtcm_message_to_frame`; header:28755, 28968 | Retain the decoded body or pass the generic message to the encoder; return copied frame bytes. This preserves the documented operation without a bare-message-only encoder symbol. |

These checks verify semantic output and accessors, not just similarly named functions. For the RINEX and SBAS parsers, the result container and diagnostic/raw-byte routes were inspected. For covariance, the C Rust functions delegate to the public core six-by-six operations. For SSR, the C Rust mappings include every documented record group and nested signal group.

## ABI ownership, errors, query/copy, and concurrency

The C header contract at lines 7-48 identifies owning handles, matching frees, thread-local error text, status behavior, and variable output rules. Rust implementation anchors are `bindings/c/src/lib.rs:417-468` for thread-local error and panic containment, `:740-755` for slice validation, `:800-804` for release, and `:836-871` for query/copy output.

Go wrapper decisions:

- C-owned pointers become non-copying Go handles. Constructors transfer ownership only on OK; `Close` is idempotent, clears the pointer, and has a `runtime.AddCleanup` backstop.
- Every non-OK status becomes a typed `StatusError` with the numeric status, stable status text, and same-call thread-local detail. The call and error read stay on one locked OS thread.
- Borrowed structs, strings, bytes, and arrays are copied into Go memory before release. Variable outputs use the C query-then-copy protocol and treat short buffers as invalid arguments.
- Live read-only handles may be shared. Mutating calls and `Close` are serialized; callers cannot use a handle concurrently with `Close`. C does not retain Go pointers.
- Go owns sockets, TLS, retries, filesystem paths, cache locking, decompression, and presentation aliases. The C ABI is used for byte parsing, numerical evaluation, validation, and protocol state.

## Exclusions and gate

The current C symbol dispositions, including intentional exclusions, are listed in `audit/ABI_IMPLEMENTATION_MAP.md`. C free functions are represented by `Close`; status and version helpers are support APIs. Go-owned I/O and protocol transport are composition decisions, not missing C numerical capability. The map identifies composed operations and their native routes.

The C declaration count and map row count agree. Every declaration has a disposition.
