# Changelog

All notable changes to this module are documented here.

## [Unreleased]

### Changed

- SSR VTEC evaluation follows BNC 2.13.7's station and pierce-point geometry,
  solar phase and harmonic summation for RTCM 1264 and IGS SSR 201. The layer
  geometry, slant TEC, pseudorange delay and carrier-phase advance can change.

### Fixed

- Keep RTCM observations from different reference stations in separate epochs
  and preserve valid single-point positioning inputs up to midnight.
- Checked DOP and PPP updates reject rank-deficient systems. A rejected PPP
  update preserves the prior state and covariance.
- ARG2 and HARDISP accept finite station directions at extreme radii. ARG2
  retains finite displacements when large constituents cancel.

## [4.3.0] - 2026-12-03

### Added

- Add split RTKLIB epochs, SP3 position and transmit interpolation, broadcast
  single-point positioning with fault exclusion, single-clock DOP and HARDISP
  ocean loading.
- Select the ARAIM algorithm and read the disposition of each fault mode.
  Add compensated and Cephes chi-square quantile entry points.
- Select GNSS turn timing, retain Orekit turn history, and use the Galileo IOV
  yaw-rate law. Add Orekit Earth–Moon lighting and SI cannonball radiation
  pressure.
- Add IAU 2006 intermediate rotations, mean-of-date vector transforms,
  Skyfield topocentric angles, and ITRF-to-GCRF position transforms.
- Add Brouwer–Lyddane Orekit terms and SI body-fixed gravity perturbations.
- Score with caller-supplied Earth orientation or Earth-fixed Hermite
  interpolation. Add TNW projection.
- Select integration methods and orbit-parameter estimators. Read unscaled
  formal covariance and correlations. Fit reduced elements directly from
  inertial positions and evaluate them at elapsed offsets.
- Add `FormalOrbitParameterFit.Evaluations` for the optional normalized-QR
  evaluation count, including the seed.
- Add `ARAIMAlgorithmMAASTAutomatic` to derive fault order from event
  probabilities and the unmonitored-risk threshold.
- Add `TryAzimuthElevationRTKLIB` with typed DOP errors for undefined angles.

### Changed

- Frame rotations and analytic Sun and Moon positions use split TT.
  Earth-fixed look angles use Skyfield station geometry.
- Default orbit scoring uses GCRF Hermite reference states through up to 11
  records and IERS 2010 Earth orientation with zero daily corrections. UTC
  scoring preserves civil epoch labels and uses elapsed SI seconds for
  prediction horizons when the source supplies a UTC origin.
- Default orbit-parameter fits agree with Orekit 13.1.10's batch least-squares
  estimator on reference fits with the same force models and ephemerides.
  The default uses normalized QR and Dormand–Prince 8(5,3). The iteration
  count is the number of Gauss–Newton steps. To select the 4.2.0
  algorithm, set `Estimator` to `OrbitParameterEstimatorColumnScaled()`,
  `IntegratorOptions` to `DefaultIntegratorOptions()`, and `MaxIterations` to
  `25`.
- Default single-point positioning and reduced-orbit fits use SciPy's
  unbounded trust-region reflective formulation with Reference BLAS/LAPACK 3.12.1.
- Update Eckstein–Hechler propagation, spherical-harmonic gravity, solid
  Earth tide coefficients and nominal GNSS yaw. Keep geometric turn timing
  as the default for GNSS attitude.
- Default ARAIM uses MAAST 0.4 up to the caller's maximum fault order.
  Default chi-square quantiles use Cephes with a compensated fallback for
  non-finite arithmetic.

### Fixed

- Preserve the supplied spacecraft and reference inputs in solar radiation
  pressure. Improve J2 behavior at extreme finite magnitudes.
- Apply the VMF1 mapping and solid Earth station tide arithmetic in the
  prescribed order.

## [4.2.0] - 2026-11-26

### Added

- Add JPL DE planetary ephemerides, GCRS Sun and Moon positions, TT/TDB
  conversions and an IERS 2010 Earth-orientation provider.
- Add analytic orbit propagation, mean and osculating element conversion,
  and static and time-variable ICGEM gravity.
- Add lunar eclipse geometry, shadow gradients, GNSS blocks, yaw laws and
  nominal attitude axes.
- Evaluate GNSS yaw laws and sample GCRF satellite and Sun states along SP3,
  broadcast, scoring, analytic and continuous DP5(4) trajectories at TDB
  epochs. Support IERS 2010 Earth orientation and JPL DE Sun ephemerides.
- Add ECOM1, ECOM2 and empirical RTN forces, composite force handles,
  variational propagation and joint state and force-parameter estimation.
- Propagate Cartesian states and generate continuous DP5(4) output with
  built-in forces, optional fixed or table-driven drag, and an ordered
  list of additional force objects.
- Read the inclusive TDB coverage of continuous propagation output with
  `DenseOutput.Coverage`.
- Select the gravity tide system for orbit-parameter fits.
- Return fitted force-parameter rows in estimation order. Read formal
  standard deviations by name with `OrbitParameterFit.Sigma`.
- Add scoring of predicted SP3, broadcast and sampled orbits with RTN,
  clock, SISRE and prediction-horizon statistics.
- Compare scoring options, frame reconciliation options, epoch selections
  and trajectory samples by engine value equality. Compare optional orbital
  values and presence-flagged fields with `Equal`, including propagation,
  orbit-fit, orbit-parameter-fit, and conjunction force options.

### Changed

- Update the bundled C binding and numerical engine to 4.2.0.
- Numerical propagation integrates on TT. Orbit fits convert observation
  epochs to TT and TDB. Drag uses UT1 for Earth orientation and UTC for
  space-weather and atmospheric calendar inputs.
- Solar radiation pressure defaults to apparent-disc lighting with an
  oblate WGS84 Earth and lunar occultation. Radiation and third-body
  forces use GCRS Sun and Moon positions.
- Spherical-harmonic gravity uses Holmes–Featherstone recursion.
- J2 acceleration and position partials follow Orekit's
  `J2OnlyPerturbation` operation order.

### Fixed

- Force models return finite results or typed errors. They check non-finite
  inputs they use and recover representable results when intermediate
  values exceed the floating-point exponent range.
- Orbit scoring sources and attitude trajectories retain their input data
  independently of the original handles and navigation-message changes.
- Acquire native handles in one order so concurrent trajectory construction,
  orbit-parameter fitting and handle closure can complete.

## 4.1.0 - 2026-11-19

### Added

- Add `BatchTLEGroundTracks` and `TLEBatchGroundTracks` (`Close`, `Shape`,
  `Values`) wrapping `sidereon_tle_batch_ground_tracks`,
  `sidereon_tle_batch_ground_tracks_shape`,
  `sidereon_tle_batch_ground_tracks_values`, and
  `sidereon_tle_batch_ground_tracks_free`, with serial and parallel execution.

### Changed

- Update the bundled C binding to `sidereon-c` `4.1.0` (commit
  `624020c22c978240e7453f3b8449437353666704`) and the underlying engine to
  `sidereon` / `sidereon-core` `4.1.0`.
- `SatelliteConstellation.GroundTracks` and the batch look-angle, visibility,
  and coverage-grid operations share each epoch's frame matrices across
  satellites with bit-identical results.

### Fixed

- Return `StatusInvalidArgument` with typed invalid-datetime engine errors
  (`field: "datetime"`, `reason: "invalid UTC instant"`) when instants outside
  UTC years 0 through 9999 are passed to pass searches, coverage grids,
  Sun/Moon, almanac, transit, eclipse, rise/set, and body-observation
  operations instead of panicking, returning empty results, or reporting a
  time-window error.

## 4.0.0 - 2026-11-16

### Breaking

- Change the module path to `sidereon.dev/go/v4`.
- OMM KVN and XML writers require the mandatory CCSDS fields.
- Options for an inactive fusion filter kind are refused. Per-row and joint
  gates are mutually exclusive; joint probabilities must be finite in (0, 1).

### Added

- Add per-row innovation gate reports, separate EKF/UKF gate settings, loose
  IGG III reweighting options, and tight measurement and clock options.

- Name the non-finite and non-positive pseudorange rejection reasons for SPP
  and static positioning, and retain them in rejected-satellite results.
- Add the chi-square inverse survival function and checked coverage operations;
  deprecate the legacy coverage methods without changing their behavior.
- Add the opt-in GDOP validation ceiling and retain its structured refusal.
  Forward it through validation policies and refuse routes without a policy.
- Add PPP variance-factor estimation flags, RTK per-epoch rover-mask/reference
  diagnostics and released-hold reasons, static RTK mask convergence, the ADD
  v3.0 ARAIM satellite model, and RTKLIB shared-clock SPP DOP.
- Expose EKF and UKF joint innovation gate configuration and a separate joint
  report containing statistic, degrees of freedom, threshold, probability,
  and verdict.
- Support GPS and BeiDou together in the combined wide-lane/ionosphere-free RTK driver.
- Add `OMM.ToKVNLenient` and `OMM.ToXMLLenient` for partial CCSDS messages.
- Add CelesTrak GP and NAVCEN source metadata and URL builders, GP response
  parsing, OMM source spans and conversions, and an SGP4 fit OMM header.
- Allow GP TLE handles to select the operations mode and checksum policy.

### Changed

- Tight EKF joint innovation gates now return diagnostics for acceptance and
  rejection; rejection preserves state and covariance.
- Rejected loose updates preserve carried tight covariance cross-terms.
- Loose IGG III updates coast when every row is removed; per-row reports count
  those removals and joint diagnostics remain absent.
- FDE and robust FDE validation errors retain structured GDOP and its ceiling.

- TLE element conversion rejects negative, non-finite, or 1000-and-greater
  epoch days. The SBAS constellation maps to the `sbas` CelesTrak group.

- Add precise-positioning auto-init strategies, single-epoch and residual-ionosphere
  solves, indexed correction lookups, ambiguity-search metadata, weighted residual
  diagnostics, value equality, and the range-rate receiver-velocity model with
  typed engine errors.

- Add the complete CCSDS TDM API: strict and policy-aware parsing and writing,
  lossless headers/comments/fields/records, typed warnings and departures,
  policy presets, construction, atomic segment/metadata/data editing, and
  value equality for complete messages and their public value types.

### Fixed

- Native archives no longer carry LLVM bitcode sections, including macOS
  `__LLVM,__bitcode` and Linux/Windows `.llvmbc` sections, which current Go
  toolchains reject when linking.

## 3.0.6 - 2026-10-30

- Add `SP3.ToSP3StringWithAccuracyRounding`, with a required conservative
  policy and a detailed report separating record-value changes from accuracy
  sigma increases.
- Preserve merge output accuracy bases when contributor codes cannot be
  represented exactly under one shared base, so strict writing retains its
  refusal and the explicit accuracy writer can conservatively convert values.

## 3.0.5 - 2026-10-30

- Update the bundled engine to sidereon-core 3.0.5 at
  `da59d0eba8e273cc37821eac5535662e5d991126`: normalize large finite quaternions
  without norm overflow and enforce the open `(0, 1)` domain for NIS confidence
  and CA-CFAR false-alarm probabilities, including positive and negative zero.
- Add `SP3.ToSP3StringWithRounding`, an opt-in writer that quantizes a copy,
  reports maximum changes per SI field, and retains typed writer refusals.
- Merge and clock-alignment products from column-grid inputs return on those
  columns, including mean and alignment arithmetic; higher-resolution inputs
  retain their precision.
- Preserve whether parsed TLE ephemeris type, element-set number, and revolution
  number fields were present instead of collapsing absent fields into zero.

## 3.0.4 - 2026-10-18

- Reject RINEX 2 observation and cycle-slip epochs before an observation-type
  declaration takes effect, including empty epochs written with version 3 record
  layout.

## 3.0.3 - 2026-10-12

- Preserve required RTCM MSM fields when building messages, expose policy-departure stream skips, and retain bias-record family, unit, and source-line metadata.
- Decode GPS LNAV HOW fields correctly when a full subframe carries complemented data bits.
- Emit one terminal sourcetable event when an NTRIP stream ends with an unterminated `ENDSOURCETABLE` line.
- Apply configured SPP meteorology to PPP automatic initialization when its optional troposphere correction is enabled, including validation errors for invalid values.

## 3.0.2 - 2026-10-05

- NMEA epoch snapshots follow the canonical UTC validation for their optional instant, including fractional leap seconds and missing date or time components.
- PPP correction builders preserve native strict UT1 coverage status and detail; permissive evaluation continues to return a degraded correction.

## 3.0.1 - 2026-10-04

- Preserve UT1 table-coverage status in time-scale values so frame and Doppler
  operations reject dates outside the supported UT1 table.
- Add opt-in HTTP transport diagnostics that report bounded concrete type and
  function-name metadata without exposing request data, error text, or panic values.

## 3.0.0 - 2026-10-04

- Module path is now `sidereon.dev/go/v3`, as Go semantic
  import versioning requires for major version 3. Import the package as
  `sidereon.dev/go/v3`; the package name is unchanged.
- Structured engine error inspection: `StatusError.Engine` (`*EngineError`) and
  `StatusError.EngineError()` provide access to the core engine's Schema 1 generic
  error details. `errors.As(err, &statusErr)` and `errors.As(err, &engineErr)`
  unwrap and inspect engine failures.
- Lossless payload and forward compatibility: `EngineError` preserves `Family`
  (`EngineErrorFamily`), `FamilyName`, `Schema` (uint32 1), `Operation`, `Kind`,
  `Fields` (`json.RawMessage`), `Payload` (`json.RawMessage`), and `CaptureError`.
  `UnmarshalFields(target any)` decodes `Fields` using `json.Number` to preserve
  integer lexemes without lossy `float64` conversion. Raw JSON fields retain future
  error codes and unknown variants without truncation. Exact floating-point values
  are preserved via `EngineFloat` with `decimal` string and `bits_hex` string (IEEE-754 hex).
- Partial capture contract: when native diagnostic capture, payload extraction, or
  JSON decoding encounters an error, partial error data (such as `Family`,
  `FamilyName`, and raw `Payload`) is preserved on `EngineError` alongside the
  non-nil diagnostic refusal in `CaptureError`.
- Explicit generic error reset: `ClearEngineError()` explicitly clears the generic
  engine error thread-local storage slot on the calling OS thread.
- SPP batch row-owned error handling:
  - `SPPBatch.EngineError(i int) (*EngineError, error)` returns `nil, nil` for an
    epoch that solved successfully, and returns the row-owned `*EngineError` for a
    failed epoch. If secondary diagnostic capture encounters an error, a partial
    `EngineError` is returned alongside `CaptureError`.
  - `SPPBatch.Solution(i int)`: when an epoch failed, returns `StatusError` with
    code `StatusSolve`, attaching the row's engine error cause to `statusErr.Engine`.
  - `SPPBatch.Error(i int)` preserves human-readable diagnostic error text as a
    compatibility method.
- Major surface additions verified in public source types:
  - FDE and RAIM: `SolveFDE`, `FDEOptions` (`PFA`, `MaxExclusions`,
    `MaxExclusionRMSM`, `WeightsMode`, `Weights`, `Systems`), `FDEResult`,
    `FDEUnresolvedError` (retaining last faulted solution, exclusions, iterations,
    RAIM result, normalized residuals, and `CaptureError`), `RAIMResult`,
    `RangeFDEOptions`, `RangeFDEResult`, and `DefaultRangeFDEOptions`.
  - Exact time and source queries: `ExactEpoch` (attosecond resolution),
    `ExactEpochQuery`, `NewExactEpoch`, `ExactEpochComponents`, and `ExactOrdering`.
    Precise ephemeris sources (`SP3`, `PreciseEphemerisInterpolant`,
    `PreciseInterpolantArtifact`) support exact time and source queries:
    `SourceStateAtEpochQueries`, `TransmitEpochClockAtEpochQueries`,
    `ClockRelativityAtEpochQuery`, and `EphemerisVarianceAtEpochQueries`, returning
    `EphemerisSourceState`, `TransmitEpochClock`, `ClockRelativity`, and `UT1DegradeReason`.
- Native toolchain and static archives:
  - Build scripts (`scripts/build-native-archives.sh`) and `rust-toolchain.toml`
    pin Rust toolchain 1.98.1.
  - Builds from a source checkout without matching prebuilt archives require
    rebuilding native static archives (`libsidereon.a`) using Rust 1.98.1 via
    `scripts/build-native-archives.sh`, or specifying an external library with
    `-tags sidereon_use_system_lib`.

## 2.1.0 - 2026-09-06

- Module path is now `github.com/neilberkman/sidereon-go/v2`, as Go semantic
  import versioning requires from major version 2 onward. The `v2.0.0` tag
  was never resolvable as a module version for that reason; `v2.1.0` is the
  first installable 2.x release (`go get github.com/neilberkman/sidereon-go/v2@v2.1.0`).
  Import the package as `github.com/neilberkman/sidereon-go/v2`; the package
  name is unchanged.
- Fixed: the ionosphere-free override band strings passed to the RTK surface
  were never freed, because the deferred release captured the slice before
  anything was appended to it.
- Engine update: sidereon-c 2.1.0 (sidereon-core 2.1.0), additive. The SP3
  coverage-gap threshold is now a validated, product-carried policy with the
  1.5 default bit-identical to before; the window-scoped continuity reach
  follows the interpolator's actual selectable node spans; RINEX 4 CNAV
  week/TOW round trips are stable at the week boundary.
- Native archives are built with Rust 1.98.0 (was 1.94.0); a
  `rust-toolchain.toml` pins the same compiler for local rebuilds.
- Expose the new sidereon-c 2.1.0 SP3 interpolation-policy entry points:
  - Options types `SP3InterpolationOptions`, `SP3LoadOptions`, `SP3ContinuityOptions`,
    and functional option `WithGapThresholdFactor`.
  - Option-aware loaders `LoadSP3WithOptions` and `LoadExactSP3WithOptions`, with
    backward-compatible variadic `opts ...SP3Option` on `LoadSP3` and `LoadExactSP3`.
  - Gap threshold factor getters on `SP3`, `PreciseEphemerisSamples`,
    `PreciseEphemerisInterpolant`, and `PreciseInterpolantArtifact`.
  - Option-aware continuity check routes `ContinuityWithOptions`, `CheckContinuity`,
    `CheckContinuityWithOptions`, and `ContinuityVerdictJSONWithOptions`.
  - Option-aware ephemeris builders `BuildPreciseEphemerisSamplesWithOptions` and
    `BuildPreciseEphemerisInterpolantWithOptions`.

## 2.0.0 - 2026-09-03

- Engine update: sidereon-c 2.0.0 (sidereon-core 2.0.0). The upstream engine
  has breaking changes on its Rust API (public input structs are non_exhaustive;
  terrain, IONEX TEC grid, and dense-output return typed error enums), but the C
  ABI and this Go API are unchanged, so nothing a Go caller writes has to move.

## 1.4.1 - 2026-08-31

- Engine update: sidereon-c 1.4.1 (sidereon-core 1.4.1; 1.4.0 is skipped, it
  reported a different first-order optimality for fits). Every
  transcendental and fused multiply-add now goes through portable kernels and
  decompositions run on a portable scalar, so results are bit-identical across
  the seven bundled targets; SVD-derived covariance and geometry diagnostics
  take the values 1.3.3 produced on x86_64/glibc. The static-position
  fixture pins move accordingly; positions, clocks, and residuals do not. No
  Go API changes.

## 1.3.3 - 2026-08-30

- Engine update: sidereon-c 1.3.3 (sidereon-core 1.3.3). Archive-listing
  parsing in the engine is no longer quadratic, and transcendental math is
  bit-identical across x86_64 and arm64. 1.3.2 is skipped: its Moon
  ephemeris lost the parallax sine and placed the Moon ~17 km off; 1.3.3
  restores it. No Go API changes.

## 1.3.1 - 2026-08-29

- Relicense the module from Apache-2.0 to the MIT License, matching the engine
  and every other Sidereon language interface. The Apache-2.0 text remains in
  `LICENSES/Apache-2.0.txt` for the Apache-licensed dependency choices.
- Engine update: sidereon 1.3.1 / sidereon-core 1.3.1. Coordination release
  keeping the shared release number across the language interfaces. No API
  changes.

## 1.3.0 - 2026-08-29

- Prepare the cgo binding for the lockstep Sidereon 1.3.0 release.
- Document supported targets, libc-specific archive selection, system-library
  builds, ownership, concurrency, and Go-owned I/O.
- Add release/version checks, packed-module consumer coverage, and ordinary CI.
- Include the applicable third-party notices and IERS-derived tide sources.

This section has no release date because `v1.3.0` has not been published.
