# Changelog

All notable changes to this module are documented here.

## [4.19.0] - 2027-01-02

This release uses sidereon-c v4.19.0 and the Sidereon engine 4.19.0 (`sidereon`
4.19.0, `sidereon-core` 4.19.0 and `trust-region-least-squares` 0.16.1).

### Changed

- A build through a module proxy with an existing `go.sum` downloads one
  native archive instead of all seven. Keep importing `sidereon.dev/go/v4`.
  The first `go get` still downloads every target. Run `go mod tidy` and
  commit the seven new indirect requirements and their checksums. Refresh
  an existing vendor directory with `go mod vendor`. Go keeps all eight
  modules at one version. A conflicting local module fails the build.
  A stale linked archive stops the program at startup. Each native module
  includes its licenses, notices and accompanying sources.
- Native stack traces may omit or shorten internal function names.
- On Linux, the linker can again discard unused native functions. Pass
  `-ldflags='-extldflags=-Wl,--gc-sections'` to `go build`. This reduced a
  Linux arm64 program using glibc from 45.8 MB to 34.8 MB.

## [4.18.0] - 2026-12-31

This release uses sidereon-c v4.18.0 and the Sidereon engine 4.18.0 (`sidereon`
4.18.0, `sidereon-core` 4.18.0 and `trust-region-least-squares` 0.16.1).

### Added

- `NewSBASDegradationParamsNone` returns degradation terms of zero, for a caller who knows
  that they are zero.

### Changed

- `NewSBASDegradationParams` is the case in which the degradation parameters are not
  applied: `EpsFCM` is 8, where it was 0. ICAO Annex 10 (Volume I, Appendix B, 3.5.5.6.2)
  adds 8 m to the UDRE sigma for a receiver that applies SBAS corrections without these
  parameters, so the former default was too small for everybody who did not compute the
  terms. Default protection levels get larger: for UDREI 5 `SBASSigmaFLTMForUDREI` gives
  8.91 m, where it gave 0.91 m. If you know that your terms are zero, take the new
  `NewSBASDegradationParamsNone`, which gives the former numbers. If you compute the terms
  or set `RSSUDRE`, start from `NewSBASDegradationParamsNone`: the 8 m are used with
  `RSSUDRE` true as well.
- The error of `SBASSigmaFLTMForUDREI` names the reason: invalid terms (`DeltaUDRE` has to
  be positive, the other terms non-negative, all finite), a UDREI without a variance, or a
  sigma beyond the range of float64. It said "invalid input" for all of them. The status
  is `StatusInvalidArgument` as before; `SBASUDREVarianceM2` tells a satellite that is not
  monitored before the call.
- The delays and variances of `SBASIonoGrid` and position solves with such a grid take
  less time.

### Fixed

- `go mod vendor` now copies the C header and all seven native archives.
  From 1.3.0 through 4.17.0, vendored cgo builds failed because these files
  were missing.
- `SBASSigmaFLTMForUDREI` (1.3.0 to 4.17.0) and `SBASCorrectionStore.ErrorModel` (4.16.0
  and 4.17.0) combine the degradation terms as RTCA DO-229 and ICAO Annex 10 do. With the
  values of `NewSBASDegradationParamsNone` these sums do not change.
  - With `RSSUDRE` false `EpsFCM`, `EpsRRCM`, `EpsLTCM` and `EpsERM` are added to the UDRE
    sigma. Their sum was combined with it as a root sum square, and the sigma was too
    small: 1.35 m instead of 1.91 m for UDREI 5 and one term of 1 m.
  - `DeltaUDRE` multiplies the UDRE sigma, with `RSSUDRE` false and true. It multiplied
    the variance. If you passed the square of the broadcast factor, pass the factor itself
    now.
  - `EpsIonoM` is added to the GIVE sigma of each grid point, before the interpolation and
    the obliquity factor. It was added after both, which is too small by up to the
    obliquity factor where the message has `RSS_iono` 0. Where it has `RSS_iono` 1, the
    old sigma could be too small or too large, and the new one is an upper bound.
- `SBASSigmaFLTMForUDREI` gives every sigma within the range of float64. It was refused
  with `StatusInvalidArgument` where the square of a term is beyond that range, as for
  `EpsFCM` 1e200.
- `SBASCorrectionStore.ErrorModel` multiplies the ionospheric sigma of GLONASS satellites
  by 1.0384, the squared ratio of the highest GLONASS L1 carrier to that of GPS. It was up
  to 3.8 % too small. Pierce point and obliquity factor are those at the height of the
  receiver, no longer those on the ground. A receiver at or above the ionospheric shell,
  350 km, is refused.
- `SBASIonoGrid.SlantDelayM`, `SBASIonoGrid.SlantVarianceM2WithModel`,
  `SBASIonoGrid.VarianceAtIPPM2`, `SBASCorrectionStore.IonosphereSlantDelay` and
  `SBASCorrectionStore.ErrorModel` take the same grid points, those that ICAO Annex 10
  (3.5.5.5.4) and DO-229 select from the IGP mask. The delays followed RTKLIB since 4.4.0,
  and the error model and `SBASIonoGrid.VarianceAtIPPM2` took the nearest points with a
  delay, whatever their distance, and with three points extrapolated outside their
  triangle, so a sigma could be too small. Position solves with an SBAS ionosphere grid
  change with them.
  - Between 55 and 85 degrees of latitude the corrections can change, by metres.
  - Between 75 and 85 degrees they are interpolated from two points at 75 and two at 85
    degrees, each pair to the longitude of the pierce point. There are corrections beyond
    85 degrees, up to 55 degrees from a cell of 10 by 10 degrees where there is none of 5
    by 5, and in the cells across 180 degrees of longitude.
  - There is no delay and no variance, and the error model is refused with
    `SBASProtectionInvalidErrorModel`, where a selected point is "do not use" or had no
    delay so far, where a selected point is not monitored and the other three cannot be
    used, where the mask has only three points of the cell, the pierce point is outside
    their triangle and no cell of 10 by 10 degrees holds it, and where only a larger cell
    holds the pierce point. There is no variance, and the error model is refused, where a
    point that is used has no valid GIVE variance. Position solves leave such a satellite
    out as `SPPRejectionSBASIONOUncovered`.
  - Where the same points up to 75 degrees, four or three, are selected as before with the
    same entries, delays and variances are the same to the last bit. A point that two
    bands have is read from its latest entry; it was read from the lower band.
  - For `NewSBASIonoGrid` the points given are the mask. Points whose coordinates are not
    multiples of 5 degrees are not selected any more.
- `ComputeDYBAxes` and `DYB` of the attitudes are orthonormal for every direction of the
  Sun. With the Sun nearly along the radial direction the Y axis was not perpendicular to
  D: by up to 1e-13 where the Sun was 1e-3 rad off, more the closer it was, and by any
  amount below 1e-15 rad. Below 1e-3 rad the Y axis moves by about 1e-16 divided by the
  angle in radians. For very short and very long vectors the axes were not unit vectors.
- `ComputeDYBAxes` and the attitudes have these axes for every Sun that is not exactly
  along the radial direction. Where the product of the unit vectors rounded to zero,
  `ComputeDYBAxes` refused such a Sun as degenerate geometry, and `HasDYB` was false.
  `ComputeDYBAxes` also refused nonzero vectors shorter than about 1e-162 m.
- `ComputeNominalYaw`, `GnssAttitude`, `GNSSAttitudeWithTurnTiming`, their batch forms and
  the attitude providers give orthonormal body axes for a velocity nearly parallel to the
  position. They were off by up to about 1e-8, and by up to about 1e-7 with the Sun
  exactly radial and an angle of 1e-8 rad. For such a Sun the yaw, which is undefined
  there and decided by rounding, can change. Orbits, whose velocity is never that close to
  radial, keep their results.
- `StationTideDisplace` and `StationTideDisplaceBatch` refuse a displacement beyond the
  range of float64 with a `StationTideError` for the field `displacement`. It was
  infinite.
- `DOPRTKLIB` gives zero for every DOP where one is beyond the range of float64, as for
  other geometries without a DOP. Some were infinite for satellites all within about
  1e-308 rad of the horizon and for azimuths equal to within about 1e-313 rad.
  `TryDOPRTKLIB` refused these geometries before.
- `ReliabilityFromDesign` and `ReliabilityFromARAIM` give finite numbers or an error. With
  a noncentrality near the end of the range of float64 the bias, the bias-to-noise ratio
  and the external effect were infinite. Results within the range are given now, and
  others are refused with `QualityErrorInvalidReliabilityParameter`, and
  `ReliabilityFromARAIM` with the kind `invalid_allocation`.
- `ARAIMSatelliteModelADDV30` refuses range errors and a bias outside [0, 1e30] m and a
  probability that is neither 0 nor in [1e-100, 1) with `StatusInvalidArgument` and the
  kind `invalid_ism`. It gave a model with these values, for a range error above about
  1e154 m with an infinite effective sigma. `ARAIM` refused such a model, but
  `ReliabilityFromARAIM` took one with an invalid bias or probability.

## [4.17.0] - 2026-12-30

This release uses sidereon-c v4.17.0 and the Sidereon engine 4.17.0 (`sidereon`
4.17.0, `sidereon-core` 4.17.0 and `trust-region-least-squares` 0.16.0).

### Added

- `LocateSourceBatch` locates many events with one array of sensors, on several threads if
  asked. `SourceBatch.Solution` gives for each event what `LocateSourceWith` gives, bit for
  bit. An event that cannot be solved does not fail the call: its error is that of the
  single call, with the same `StatusError` and `EngineError`. An event with another number
  of times than sensors has `StatusInvalidArgument` in both; only the batch adds an
  `EngineError`. `SourceBatch.Count` gives the number of rows, and `Close` releases them.

### Changed

- `LocateSource`, `LocateSourceWith`, `SourceDOP` and `SourceCRLB` take less time, with the
  same results to the last bit.
- The four Linux archives are a fifth smaller, with the same functions and calculations:
  the module takes about 434 MB instead of 501 MB. A program linked with the default flags
  keeps its size. One linked with `-extldflags=-Wl,--gc-sections` grows, by about 12 MB on
  Linux arm64, because the linker can no longer drop single functions.

### Fixed

- `StationTideDisplace` and `StationTideDisplaceBatch` refuse a month, day, hour or minute
  below 0 or above 255. Such a number was cut to its low 8 bits, so that month 257 gave
  the displacement of January and hour 256 that of midnight. Numbers from 0 to 255 give the
  same results and errors as before: a month 13 is refused as an invalid date.
- The refusal is a `*StationTideError` with the name of the field and the text
  `month 256 is not from 0 to 255`. In a batch it is the `Error` of its row, and the other
  rows are computed. A year beyond 32 bits is refused in the same way; it was an error
  without a type and ended the whole batch without a row. Look at the `Error` of each row,
  as for a month 13.

- `Error` and `Unwrap` of every error type with methods on the pointer take a nil pointer:
  `Error` gives a short text such as `sidereon: decompression failed`, `Unwrap` no longer
  panics. 22 types, among them `HTTPStatusError`, `DecompressionError`, `GeoidError` and
  `StatusError`, ended in a panic, and `fmt` printed `<nil>` for them; it now prints the
  text, also in the `Detail` of `DescribeAcquisitionError`. `DecompressionError` and
  `ListingError` without a reason have a text too. Types with methods on the value, such as
  `EclipseError`, `OMMParseError` and `SP3WriteRefusalError`, still panic for a nil pointer.

## [4.16.0] - 2026-12-29

This release uses sidereon-c v4.16.0 and the Sidereon engine 4.16.0 (`sidereon`
4.16.0, `sidereon-core` 4.16.0 and `trust-region-least-squares` 0.15.0).

### Added

- `DefaultSPPConfig` gives the engine's defaults of a position solve: the ionosphere and
  the troposphere both on.
- `KlobucharGPS20040101` gives the GPS coefficients that RTKLIB takes where it has no
  set, to state them where that is wanted. `GalileoUsesGPSKlobuchar` gives the value for
  `SPPInputsV3.GalileoNeQuick` that corrects Galileo with the GPS set.
- `SPPSolution.IonosphereModels`: the ionosphere model that corrected each system of a
  solution. `SPPSolution.ResidualRMSM`: the root mean square of its residuals.
- `GalileoBroadcast` in `RINEXSPPOptions.GalileoIonosphere`, the new default, and
  `HasGalileoIonosphere` to state `GalileoGPSKlobuchar`, whose value is zero.
- `SSRCorrectionStore.StalenessS` and `SetStalenessS`: the longest age of a correction as
  a property of the store. An `EphemerisSourceRef` without `SSRStalenessS` takes it;
  `HasSSRStaleness` states an age of zero.
- `DefaultAlmanacSearch`: the steps and the tolerance of the almanac searches.
  `HasStepSeconds` and `HasTimeToleranceSeconds` of `MoonElevationOptions` and
  `AlmanacJDWindow`, and `HasStepSeconds` of the pass searches, state a zero, which a search
  refuses.
- `AlmanacSeasons`, `AlmanacMoonPhases`, `AlmanacEclipses` and `AlmanacMeridianTransits`
  take a nil `SPK` for the analytic series of the Sun and the Moon.
- `SPPRobustConfig.HasHuberK` states a zero, which a solve refuses.
- `PPPMeasurementWeightsFromSigmas`: the weights for code and phase noise in metres.
- `SP3MergeOptions.Validate` checks the options of a merge without products, so before
  the first download.
- `DefaultCCSDSVersions`: the versions of new OEM, OPM and TDM messages.
  `StandardMagnitudeRangeKm`: the range that standard magnitudes refer to.
- `DefaultNTRIPGGAPosition`: a position message with the fix quality, the number of
  satellites and the HDOP that the engine takes, for a caller who states the place alone.
- `NTRIPClient.Reconnect`, an `NTRIPReconnectPolicy`: when `Run` connects again after a
  lost connection, with `Disabled` for never. `NTRIPClient.HasTimeout` with a zero
  `Timeout` sets no limit.
- `EphemerisSource`: one way to state where satellite positions and clocks come from. An
  `*SP3`, `*BroadcastEphemeris`, `*PreciseEphemerisInterpolant`,
  `*PreciseInterpolantArtifact` and an `EphemerisSourceRef` with SBAS or SSR corrections
  are one, and so is `*EphemerisFunctions`, a function of the caller. Every solve that took
  an SP3 product alone takes any of them: positions, batches, fault exclusion, DGNSS,
  precise point positions, velocities, static positions, RTK from RINEX files, reference
  stations, inputs from RTCM messages, and the fallback of `SolveWithFallback`.
- `ErrHandleInUse`: a function of the caller, such as `EphemerisFunctions.State`, that uses
  a handle which its call changes, or changes or closes one which its call uses, gets an
  error that names the handle and both calls. The function may read what the call reads, also
  while another goroutine waits to close it.
- `EphemerisSourceFromFunctions` and `IonosphereSetsAt`, which gives the ionosphere
  coefficients of a source at an instant.
- `BroadcastIonosphere.NavICL1`: the coefficients of the NavIC L1 message with the area they
  are for. `KlobucharArea.Contains` tells whether a receiver is in it.
- `SolveStaticPosition` and `SolveStaticPositionWithNequickGArithmetic`: a static position
  over any source.
- `GeometryVisibleSatellites`, `GeometryVisibilitySeries`, `GeometryPasses`,
  `ObservableStates`, `ObservableStatesShared`, `EmissionMediaBatch` and `PredictRanges` as
  functions over any source. `PredictRangesWithMedia` gives ranges with the delays of
  ionosphere and troposphere, `ObservableMediaCorrections` the delays for a stated
  direction, and `PseudorangeTransmitState` the transmission time and the satellite state
  that belong to a pseudorange.
- `GeometryDOPAt` and `GeometryDOPSeries`: the dilution of precision of the visible
  satellites at an instant or over a window.
- `DOPFromDesignRows`, `GeometryCofactorOf`, `GeometryCofactorFromDesignRows`,
  `PositionCovarianceFromGeometry`, `ErrorEllipseFromGeometry`, `HorizontalErrorEllipse`,
  `ECEFToENURotation` and `RotateCovarianceECEFToENU`: the matrices behind a dilution of
  precision.
- `SagnacRangeM` and `SagnacRotateECEFM`: the rotation of the Earth during the flight of a
  signal.
- `RTKFilter`: a baseline filter that takes one epoch at a time. `State` gives its state,
  and `NewRTKFilterFromState` goes on from it.
- The steps before a baseline solve, each on its own: `ApplyRTKElevationMask`,
  `RTKReferenceSatellites`, `SmoothRTKCode`, `PrepareRTKCycleSlips`,
  `PrepareDualRTKCycleSlips` and `RTKDoubleDifferences`.
- `RTKFloatSolution.Residuals`, `BaselineCovariance`, `AmbiguityCovariance` and
  `AmbiguityCovarianceInverse`; `RTKFixedSolution.Residuals`, `BaselineCovariance`,
  `Validation`, `AmbiguitySatellites` and `FloatSolution`; `PPPFixedSolution.Residuals` and
  `FloatSolution`.
- `EstimationStrategy` with `ReferenceEstimationStrategy`, `CanonicalEstimationStrategy`
  and `SequentialAmbiguityPolicy`: what a solve consists of. `SolveSPPWithStrategy`,
  `SolveRTKFloatWithStrategy`, `SolveRTKFixedWithStrategy`, `SolvePPPFloatWithStrategy` and
  `SolvePPPFixedWithStrategy` solve under a stated one, `SolveSPPWithSolver` with a stated
  least-squares solver.
- `PPPCorrectionLookup.WithSSRBiases` takes the code and phase biases of an SSR stream into
  a precise point position; its `PPPSSRBiasReport` tells which were applied.
  `WithStatedBiases` states biases of your own, and `SSRBiases` lists those of a lookup.
  The biases follow the signals in the new fields `Code1Signal`, `Code2Signal`,
  `Phase1Signal`, `Phase2Signal`, `HasGLONASSChannel` and `GLONASSChannel` of
  `PPPObservation`.
- `ARAIMGeometryFromSolution` and `EnumerateARAIMFaultModes`: the geometry of a position
  solution for ARAIM, and the fault modes without a run of it.
- `ResidualDiagnosticsOf` judges the residuals of a solve, and `ValidateSolutionValues`
  checks a finished solution against limits.
- `DopplerToRangeRate` and `RangeRateToDoppler`.
- `ProductCatalog` and `CenterCatalog` list the centers with their products, spans and
  sample intervals, and `OpenMirror` checks whether an open mirror has a product.
- `UltraIssueCandidates`, `LatestUltraSP3` and `UltraSP3Locations`: the issues of
  ultra-rapid orbits to look for at an instant, the latest published one, and its
  addresses. `GIMDateCandidates` and `PredictedDayOffset` do so for ionosphere maps.
- `ParseArchiveListing`, `ResolveFirstPublished` and `PublishedIssueAgeMinutes` read the
  listing of an archive and find the first of several products in it.
- `SpaceWeatherLocationFor` and `StationObservationsFor`: the names and addresses of the
  space weather files and of the daily observations of a station.
- `TerrainTileAt`, `ParseTerrainTileID`, `TerrainTileIndex.Tile` and `HGTToDTED`: the SRTM
  tile at a place, its names and address, and its conversion to DTED.
- `ProductIdentity.SHA256`, `BuildExactCacheCommitRecord` and
  `VerifyExactCacheCommitRecord`: the record that ties the bytes of a cache entry to the
  product they are.
- `SP3.Header`, `Comments` and `SkippedRecords`: the agency, the coordinate system, the
  epoch interval and the other fields of the header, the comments, and the number of
  records that were not read.
- `SP3.ClockRecord` and `ClockRecordsAt`: the clocks of a product, also of satellites
  without a position. `SP3.StateSamples` gives positions with velocities, and
  `PositioningAccuracySamples` the accuracies that a position solve takes.
- `OrientedPreciseEphemerisStateSample.ToECI`: a state sample in inertial axes.
- `BuildPreciseEphemerisSamplesCubicClock`: a sample source with cubic clocks.
- `ComparePositionSeries` compares any `EphemerisSource` with a reference series, and
  `SampleEphemeris` samples any source.
- `SP3MergeReport.SplicesInfluencingJSON` and `ViolationsInfluencingJSON`: the changes of
  center, and the breaks of continuity, that reach a time span through the interpolation.
  `CheckSampleContinuityJSON` checks samples that are in no SP3 product.
- `PreciseInterpolantArtifact.ProductEpochs`, `ProductRecords` and `IsMemoryMapped`.
- `RINEXNavFile`: a RINEX navigation file with everything in it, to read, change and write.
  `ParseRINEXNavFile` and `NewRINEXNavFile` make one. `Entries` gives the records of all
  systems and the time, ionosphere and Earth orientation frames in the order of the file;
  `Header`, `Program`, `Comments`, `IonosphereRows` and `TimeSystemCorrections` give the
  header, each with a function to set it. `Append`, `AppendCopy` and `RemoveEntry` change
  the entries, `Encode` writes the file, and `Departures` lists what was read through. A
  value that the version of the file has no place for is refused and named.
- `BroadcastEphemeris.ReadReport`: the blocks of a navigation file that are missing from
  the product, and the departures from the format.
- `BroadcastEphemeris.SelectRecordAt` and `SelectByIODEAt`: the record that a satellite uses
  at an instant, or the one with an issue. `StateByIODEAt` gives the state from that one,
  and `SingleFrequencyGroupDelayS` the group delay of a single-frequency pseudorange.
- `BroadcastEphemeris.Retain` keeps only the records that a function accepts.
- `BroadcastEphemeris.SBASRecords` with `SBASRecord.StateAt`; `GLONASSRecord.Values` and
  `ClockBiasAtS`; `BroadcastGroupDelays.ForMessage`, the delay that belongs to a message.
- `BroadcastSatelliteStateCNAV`: the orbit and the clock from GPS or QZSS CNAV elements.
- `IsBeiDouGEO`: whether a BeiDou satellite is geostationary.
- `BroadcastEphemeris.IonosphereCorrectionsAt`: the ionosphere coefficients in effect at an
  instant. `IONOCorrections` also has the sets of QZSS and NavIC and the disturbance flags
  of Galileo.
- `CompareWindow.Epochs` lists the epochs of a comparison, and `CompareWindow.MaxEpochs`
  sets how many a window may have. `DefaultCompareWindowMaxEpochs` is the limit without it.
- `BiasSet.ReceiverCodeOSBLookup` and `ReceiverCodeDSBLookup`: the code biases of a
  receiver, alone or with a satellite.
- `BiasSet.CodeBiasModelM`: the code bias of an ionosphere-free pair against the pair that
  the satellite clocks refer to, which `ClockReferences` gives.
  `BiasIonosphereFreeCoefficients` returns the factors of the combination.
- `BiasSet.Header`, `DCBMeta` and `RecordSlopeReference`. `SourceLines`, `SkippedLines` and
  `LineCounts` account for every line of the file, with the reason why a line was skipped.
- `BiasSet.SetSINEXHeader` and `SetDCBMeta` give a set what the writer of the other format
  needs, so a CODE DCB file can be written as Bias-SINEX.
- `RTCMStreamAssembler` decodes an RTCM stream that arrives in pieces.
- `RTCMMessages.BroadcastRecord`: the broadcast record of a GPS, QZSS, Galileo, BeiDou or
  NavIC ephemeris message. `EvaluateSSRVTEC` evaluates one ionosphere message without a
  store, and `RTCMGLONASSCodePhaseBiases.BiasesM` gives the biases in metres.
- `EncodeRTCMFrameWithReserved` and `RTCMFrames.Reserved`: the reserved bits of a frame.
- `ReadSBASEMSLog` and `ReadSBASRTKLIBLog` read an SBAS log under a stated policy and
  account for every line: `SBASLogBlocks.SkippedLines`, `RefusedLines` and `Departures`.
  `DecodeSBASBlockWithPolicy`, `SBASBlock.Departures` and `EncodeWithPolicy` do so for one
  message.
- `NewSBASCorrectionStoreWithOptions`: a store with a stated age limit, or one that corrects
  satellites of which only the fast or only the long-term correction is there.
- `SBASCorrectionStore.ErrorModel`: the error model for `SBASProtectionLevels` from the
  corrections of a store. Its parts are `SBASUDREVarianceM2`, `SBASGIVEVarianceM2`,
  `SBASSigmaAirMultipathM`, `SBASObliquityFactor` and `SBASSISErrorVarianceM2`.
- `SBASIonoGrid.UnavailableIGPs` and `VarianceAtIPPM2`, and `SBASGeoState.At`.
- `SSRCorrectionStore.QueryCodeBias` and `QueryPhaseBias`: a bias with its age, its solution
  and the reason when it cannot be used. `QueryPhaseBias` follows the arc of a phase bias
  with `SSRPhaseContinuity`, whose `Info` tells what the arc is.
- `SSRSignalOfIndex`: the signal behind the index of a bias.
- New fields of `EphemerisSourceRef` for SSR corrections: `SSRRegionalProviders` for more
  than one regional provider, `SSRSatelliteAntennas` with `SSRSatelliteAttitude` for orbits
  that refer to the centre of mass, and `SSRPermissiveUT1` with `SSRUT1Departure` for
  instants outside the UT1 table.
- `SingleFrequencyGroupDelayS`: the group delay that belongs to the clock of any source.
- `SBASProtectionUT1OutsideCoverage`, a reason why protection levels are refused.
- `RINEXObservation.EpochDetails`: the receiver clock offset, the picoseconds, the event
  records and the cycle slips of an epoch.
- `RINEXObservation.ValuesWithFilter` gives the observations of stated systems and codes, and
  `PseudorangesWithPolicy` takes the pseudorange of a satellite from a stated list of codes.
- `RINEXObservation.EditHeader` changes the marker, the receiver, the antenna or the position
  in the header, and returns what is different.
- `CRINEXStream`: a compact (Hatanaka) observation file as a sequence of records.
  `ParseCRINEXStream` reads one, and `NewCRINEXStream`, `Append` and `Encode` make one.
- `RINEXBandFrequency` and `RINEXBandWavelength`, from the digit of an observation code.
- `MultipathCombinationM` and `MultipathArcRMSM` for observations of the caller.
- `TECGrid.SlantTEC` and `SlantDelay`: the electron content and the delay between two
  positions. `TECGridSlantOptions.ToGeodetic` can take the place of the ellipsoid.
- `FusionFilter.UpdateTight`: the update with raw observations over any `EphemerisSource`.
- `FusionFilterState`: a navigation state with the full covariance of its errors.
  `FusionFilter.FilterState` gives that of a filter, `NewFusionFilterFromState` starts one
  from it, and `CorrectEKF` and `CorrectUKF` apply one measurement without a filter.
- `FusionFilter.LastCorrection`: the gain, the innovation covariance and the tests of the last
  update, and whether it used the Earth rotation from outside the UT1 table.
- `FusionFilter.StateJSON` and `RestoreStateJSON`: the state of a filter as JSON.
- `FusionRTSHistory.PredictedState`, `UpdatedState` and their covariances, and
  `SmoothedFusionTrajectory.State`: velocity, attitude and biases beside the position.
- `FusionSystemMatrix`, `FusionTransitionMatrix`, `FusionProcessNoise`,
  `PredictFusionCovariance`, `JosephCovarianceUpdate`, `ApplyFusionErrorState`,
  `FusionCovarianceIsPSD` and `ReprojectFusionCovariance`: the steps of the filter as
  functions.
- `NewSGP4SatelliteFromElements`, `SGP4Satellite.TLE` and `TLE.SGP4Satellite`: a satellite of
  an OMM or of elements goes into every function that takes a `*TLE`, such as passes, look
  angles, ground tracks, visibility and constellations. `TLE.Lines` refuses a satellite that
  did not come from lines.
- `EncodeTLE`, `TLELineChecksum`, `EncodeTLECatalogNumber` and `DecodeTLECatalogNumber` write
  element lines and catalog numbers up to 339999.
- `TLE.FindPassesWithValidity`, `TLE.GroundTrackWithValidity`, `GroundTracksWithValidity`,
  `CoverageLookAnglesWithValidity` and the methods of `SatelliteConstellation` that end in
  `WithValidity` accept instants outside the UT1 table and report the use of the long-term
  UT1. `VisibilityOutcomes` and `CoverageGrid.VisibleOutcomes` tell a hidden satellite from
  one that cannot be computed, and `CoverageGrid.StationCoverage` has the visible and the
  failed satellites and the largest elevation of each station.
- `DenseOutput.State` and `DenseOutput.Segments`: the state at an instant and the steps of a
  propagation. `ForceModel.Derivative` gives the derivative of a state.
- `PropagationUT1Degraded` tells whether a propagation used the long-term UT1.
- `ReducedOrbitSource` is an SP3 satellite, a TLE or an OMM. `SampleReducedOrbitSource`,
  `ReducedOrbitFitSource`, `ReducedOrbitFitPiecewiseSource`, `ReducedOrbitDriftSource` and
  `ReducedOrbitPiecewise.DriftSource` take one with a limit of the steps and a rule for UT1,
  and the other functions of reduced orbits have a form that ends in `WithValidity`.
- `FindSatelliteTCACandidates`, `FindSatelliteTCAConjunctions`,
  `ScreenSatelliteTCACandidates`, `ScreenSatelliteTCAConjunctions`,
  `ScreenTCASatelliteCatalog` and their forms with propagated covariances search the closest
  approaches of `*SGP4Satellite`. `TCACollisionProbabilityWithPropagatedCovariance` takes an
  approach that is already known.
- `ScreenCatalogPairs` and `ScreenStateVectorCatalog` compare states at one epoch.
- `CDM.Snapshot`, `OEM.Snapshot` and `OPM.Snapshot` give every field of a message, and
  `NewCDMFromData`, `NewOEMFromData` and `NewOPMFromData` make a message from fields.
  `OEM.SegmentStates`, `OEM.SegmentCovariances`, `OPM.State`, `OPM.Covariance` and
  `CDM.RelativeState` give the numbers alone.
- `TimeTables` hold leap seconds and UT1-UTC of your own, of an Earth-orientation file
  (`(*EOPFile).TimeTables`) or of the library. `TimeScalesFromScaleWithTables`,
  `TimeScalesFromInstantWithTables` and `TimeScalesFromTimeWithTables` take them, and
  `WithUT1Validity` runs a computation with a stated rule for instants outside UT1.
- `(TimeScales).CoordinateTimes` and conversions between TT and TCG and between TDB and TCB.
  `LabelStatesTime` tells whether an epoch label and a count of seconds state one instant.
- `(*EOPFile).UT1Entries`, `PolarMotionSamples`, `IERS2010Samples` and
  `LeapSecondExpiration`, `(*IGSERP).Evaluate`, `PolarMotionSamples`, `IERS2010Samples` and
  `RestoreZonalTides`, `NewEOPPolarMotionProvider`,
  `NewIERS2010EarthOrientationProviderWithTables`, `ZonalTideUT1RCorrection`,
  `ZonalTideUT1SCorrection` and `LunisolarFundamentalArguments`.
- `EarthOrientationFromTimeScales` and conversions of a state with its velocity between
  ITRF and GCRF; `FrameGCRSToTEME`, `GCRSToTrueOfDateMatrix` and `FrameCatalogParametersAt`.
- `FindSunElevationCrossings` finds sunrise, sunset and twilight. `ApparentGeocentric`,
  `ApparentTopocentric`, `AlmanacGeocentricEcliptic`, `AlmanacMoonPhaseDeg`,
  `SunMoonECEFWithPolarMotion` and `ObserveBodyAtTimeScales` are new, and the look angles,
  observations and searches of the Sun, the Moon and the planets have a `…WithValidity`
  form with a stated rule for instants outside the UT1 table.
- `(*SPK).FileRecord` and `Segments` describe a kernel, `SPKSegmentState` evaluates one
  segment, `SPKKernels` joins several kernels, and `SPKInertialFrameName` and
  `SPKInertialFrameRotation` describe the inertial frames.
- `FindEventCrossings`, `FindEventExtrema` and `FindEventStateChanges` search a time window
  for the events of your own function, and `BisectEvent`, `BisectEventIterations` and
  `EventSignChangeBracketed` refine one sign change. An error of the function ends the call
  and is returned as it is.
- `AccelerationDifferenceQuotientPartials` and `(*ForceModel).DifferenceQuotientPartials`
  give the partials of an acceleration by difference quotients, also for your own function.
- `SphericalHarmonicGravityFromCoefficients` makes a gravity field from coefficients, and
  `(*SphericalHarmonicGravity).Info` has its constants, degree, order and tide system.
- `SolidEarthTideOptions` state the constants and the corrections by frequency of
  `NewSolidEarthTideGravityWithOptions`, `SolidEarthTideCoefficientCorrections` and
  `SolidEarthTideCoefficientCorrectionsForBodies`; those of a field come from
  `(*SphericalHarmonicGravity).SolidEarthTideOptions`.
- `SolidEarthPoleTideCoefficientCorrection` gives what the solid Earth pole tide adds to the
  coefficients of a gravity field, and `NewSolidEarthPoleTideGravityWithConstants` its force
  with the constants of your field.
- `NRLMSISE00Detailed` gives the density of each species and the exospheric temperature and
  takes the switches of the model. `AtmosphereLocalSolarTime` is the local time that the
  model derives.
- `GeodesicEllipsoidPropertiesOf`, `NewGRS80GeodesicEllipsoid`, `(*Geofence).Crossings`,
  `Vertices`, `EdgeCount`, `PlanarFastPathApplies` and `DistancePlanarFast`,
  `(*GeoidGrid).Info` and `Sample`, `CoarseOrthometricHeight` and `CoarseEllipsoidalHeight`.
- `GNSSAlmanacRecord.DecodedHealth` and `TOAInstant`.
- `BroadcastIonosphereDelayM` gives the delay of the Klobuchar or the Galileo model for an
  instant with its time scale: one instant has one delay in every scale.
  `GalileoEffectiveIonisationLevel` is the level that the Galileo coefficients give.
- `SiderealPeriodicityStrengthWithSampleInterval`, `SignalReplicaWithLimit`, and
  `WeightedPSDHz`, `WeightedCodeRateHz` and `WeightedAutocorrelation` for a signal of several
  modulations.
- `WriteNMEAGGAFields` writes a GGA sentence with the altitude above mean sea level, the
  geoid separation and the differential corrections; `WriteNMEAGNS`, `WriteNMEAHDT`,
  `WriteNMEATHS`, `WriteNMEAROT` and `WriteNMEAProprietary` write the other sentences.
  `NewNMEAAccumulatorWithOptions` takes a start date and a limit of sentences for an epoch.
- `FormatNTRIPGGA` gives the position message of a client without a connection, and
  `(*NTRIPSourcetable).Casters`, `Networks` and `Records` every record of a sourcetable.
- `ScenarioSimulateJSONWithSource` runs a scenario over any ephemeris source, and
  `ScenarioSourceFingerprint` and `(*IONEX).ContentFingerprint` give the digests that a
  scenario declares. `ScenarioValidateJSON`, `ScenarioEpochsFromJSON` and
  `ScenarioSatellitesFromJSON` read a scenario without a simulation.
  `(*ScenarioSimulation).SPPObservations` and `RINEXObservation` give the simulated
  observations as input of a position solve and as a RINEX file.

### Changed

- **A position solve without stated corrections gives another position than 4.15.0.** The
  inputs that the package fills in have the ionosphere and the troposphere on. With the
  ionosphere on and no stated coefficients, a solve takes those of the navigation product
  for each system, Galileo takes NeQuick-G, and over an SBAS-corrected source the grid of
  the GEO corrects every satellite. The entries below say by how much each of these moves a
  position. To get the old result:
  - For inputs of `SPPInputsV2Init` and the other functions that return defaults, set
    `Ionosphere` and `Troposphere` to false.
  - For inputs with `Ionosphere` on and no coefficients, state the GPS set of RTKLIB for
    every system in the source:

    ```go
    alpha, beta, err := sidereon.KlobucharGPS20040101()
    source := sidereon.EphemerisSourceFromBroadcast(navigation)
    source.Ionosphere = &sidereon.BroadcastIonosphere{GPS: &sidereon.KlobucharCoeffs{Alpha: alpha, Beta: beta}}
    ```

  - For observation files, do the same with the GPS set of the navigation file, which
    `BroadcastEphemeris.IonosphereCorrections` gives. A file without one took the set of
    `KlobucharGPS20040101`.
- Functions that took `*SP3` or `EphemerisSourceRef` take the interface `EphemerisSource`.
  A call compiles as before. A variable of a function type, such as
  `func(*SP3, SPPConfig) (SPPSolution, error)`, has to be declared with `EphemerisSource`.
  A nil `*SP3` still returns `ErrClosed`.
- An error of a position solve over broadcast ephemerides, a fault exclusion or a batch has
  the family `EngineErrorFamilyFacade` and the kind `spp`, as with every other source; the
  former error is in its `TypedFields["cause"]`. Read the kind there.
- `CompareBroadcastWindow` without a satellite returns `StatusInvalidArgument`. It returned
  a comparison without rows. Name the satellites to compare.
- `EphemerisSourceRef` can no longer be compared with `==` or be the key of a map, as it
  holds a list, `SSRRegionalProviders`. Such code does not compile. Two `EphemerisSource`
  values that both hold an `EphemerisSourceRef` compile with `==` and panic. Compare the
  fields you need, such as `Kind` and the pointer to the product, or use a key of your own.
- A function that takes a list with handles checks them all before it uses the first, and
  the error of a closed one names it, such as `precise[1]: sidereon: handle is closed` or
  `options.AdditionalForces[0]: sidereon: handle is closed`.
  Such an error was `ErrClosed` itself; compare it with `errors.Is(err, ErrClosed)`.
- A composite literal without field names no longer compiles for the types with new fields:
  `AlmanacJDWindow`, `CompareWindow`, `EphemerisSourceRef`, `ExactPassOptions`,
  `IONOCorrections`, `MoonElevationOptions`, `NTRIPClient`, `PPPObservation`,
  `PassFinderOptions`, `SPPRobustConfig` and `SPPSolution`. Write the field names.
- `EncodeRINEXNav` and `EncodeRINEXNavV4Modern` refuse a record that states a value the
  format has no place for, or would state differently, and name the field. They left the
  value out or changed it: a Galileo group delay on a GPS record, a `Toc` with a fraction of
  a second, a fit interval of 21600 s for QZSS. Clear the field to write the record without
  it.
- `ModernBroadcastRecord.ToRINEX` refuses a `Toc` or `Toe` that is not the instant the frame
  states by its clock epoch and time of week. It wrote the frame, which read back with other
  instants.
- `RepairRINEXObservation` sorts and joins the epochs between two event or cycle slip records
  too, and the records keep their place. A file with such records kept its order and its
  epochs that are there twice. Without `SortRecords` the epochs keep the order of the file,
  and an epoch that is there twice is joined where it is first; they were sorted all the
  same. No option gives the old result for a file with events: use the product as parsed.
- `FusionFilter.UpdateTightSP3` and `UpdateTightBroadcast` refuse a history in another mode
  than `FusionTightRecorded`. It recorded nothing. Pass nil there.
- RINEX 4 `> ION`, `> STO` and `> EOP` markers that state the system and no satellite number
  are read. `ParseRINEXIONOCorrections` refused a file with such an `> ION` marker.
- The functions that return defaults or assemble inputs have the ionosphere and the
  troposphere on, as the engine corrects by default: `SPPInputsV2Init`,
  `SPPInputsV3Init`, `SBASCorrectionStore.DefaultSPPConfig` and those for batches, static
  positions and `SolveRTKLIB`. Both were off, or on with a grid alone. The mean error of
  single-frequency positions at three stations is 3.2 m, 3.2 m and 1.5 m with the
  corrections, and 18.0 m, 18.4 m and 14.0 m without. To get the old result, set
  `Ionosphere` and `Troposphere` to false. An `SPPConfig` written as a literal is not
  changed: a correction that it does not name is off.
- Eight zeros in `KlobucharAlpha` and `KlobucharBeta` state no GPS set. With the ionosphere
  on, a solve takes the coefficients of the navigation product, and returns `StatusSolve`
  naming `klobuchar` where the product has none and a satellite needs them. It took
  RTKLIB's coefficients of 2004-01-01, also for files without a set and in `SolveRTKLIB`;
  positions by day differ by 6 m on average. Eight zeros in `BeidouKlobucharAlpha` and
  `BeidouKlobucharBeta` state no BeiDou set either, also with `BeidouKlobucharEnabled`; it
  took the same coefficients of 2004. To get the old result, state the set of
  `KlobucharGPS20040101`.
- Galileo takes NeQuick-G where the navigation product has the coefficients, in solves of
  rows and of files. It took the GPS Klobuchar delay. Positions of a GPS and Galileo
  station move by 0.5 m on average at night, and an epoch with 7 Galileo satellites takes
  about 4 ms, against 0.1 ms. To get the old result, state `GalileoGPSKlobuchar` with
  `HasGalileoIonosphere` for files, and what `GalileoUsesGPSKlobuchar` gives with
  `GalileoNeQuickEnabled` for rows.
- Every solve except `SolveRTKLIB` puts the BeiDou coefficients into the model of
  BDS-SIS-ICD-B1I-3.0, 5.2.4.7. It put them into the GPS form of the Klobuchar model, as
  RTKLIB does. The BeiDou model has its own geometry and time, and its delay is on B1I;
  the old delays were scaled from L1. With a broadcast set of 2020 the delays above 50
  degrees change by 0.7 m (RMS) by day and 0.3 m at night, and below 20 degrees by 2.1 m
  and 0.3 m, at most by 7.2 m. No option puts a BeiDou set into the old form. A GPS set
  stated as the BeiDou set goes into the BeiDou model too; to correct BeiDou with the GPS
  set, leave BeiDou out of `EphemerisSourceRef.Ionosphere`.
- QZSS and NavIC satellites take their own Klobuchar coefficients from the navigation
  product inside the area these are for. They took the GPS set. At noon in Tokyo the
  delays of QZSS satellites change by 1.2 m to 1.7 m. To get the old result, state the sets
  of the solve in `EphemerisSourceRef.Ionosphere` without these two. Inside their area these
  satellites no longer need a GPS set.
- `SolveWithFallback` and its variants take the ionosphere coefficients of the broadcast
  product for the precise solve where the inputs state none. They took the GPS set for
  BeiDou and Galileo. To get the old result, solve over the precise product with
  `SolveSPPV3` and state the coefficients.
- A position solve with `Ionosphere` on over an SBAS-corrected `EphemerisSourceRef` takes
  the ionosphere grid of the GEO for every satellite, where the inputs state no grid and no
  coefficients and the store has a usable grid at the receive time. It took the Klobuchar
  delay. This holds for single epochs, batches, fault exclusion, static positions,
  velocities, the epochs of `SolveSPPFromRINEXObsWithSource` and of RTCM messages, and the
  solve over the source in a fallback. A satellite outside of the grid is left out with
  `SPPRejectionSBASIONOUncovered`, so a solution can have fewer satellites, or fail with too
  few; `SPPSolution.IonosphereModels` tells what it took. To get the old result, state
  coefficients in the inputs or in `EphemerisSourceRef.Ionosphere`. The methods of
  `SBASCorrectionStore` took the grid already and put it before stated coefficients, as
  before. `NequickGArithmeticFast` is refused where the grid is taken.
- `RINEXSPPInputs.EpochInputsV3` gives that grid in `SBASIono` for the epochs assembled with
  it, without the coefficients of the product. `EpochInputs` gives these and no grid. The
  precise solve of `SolveWithFallbackV2` takes a stated grid too. To solve on the precise
  product without it, give a copy of the inputs with a nil `SBASIono`, and the inputs
  themselves as `FallbackOptions.BroadcastInputs`.
- A solve with `PseudorangeCodeIonosphereFree` and `Ionosphere` on is refused with
  `StatusInvalidArgument`. It subtracted a delay that the combination does not have. Set
  `Ionosphere` to false.
- `SPPConfig.InitialGuess` and `RINEXSPPOptions.InitialGuess` accept a clock without a
  position. They refused it. A static solve without `InitialPositionM` starts at the guess
  of its first epoch and no longer at the center of the Earth.
- `SolveSPPV3` and the other solves with `GLONASSChannels` refuse a slot that is there
  twice. The last one counted.
- RAIM and fault exclusion with `FDEWeightsBySatellite` need a weight for every used
  satellite and return a `QualityError` of the kind `QualityErrorInvalidWeight`
  otherwise. A satellite without a weight had the weight 1; state it to get the old
  result, or use `FDEWeightsUnit` for equal weights.
- A ratio threshold for integer ambiguities is 0, which turns the test off, or at least 1,
  for LAMBDA, fixed precise point positions and RTK. A value between them is refused; it
  accepted every result, as 0 does. RTK refused 0 and accepts it now.
- `BaseSatellitePositions` and `RoverSatellitePositions` of an RTK epoch refuse an empty
  list that is not nil. It took the shared positions, as nil does.
- Precise point positions refuse an epoch whose `Civil`, split Julian date and `TRxJ2000S`
  state different instants, to within 1e-4 s. Each correction read one or the other, so a
  contradiction gave corrections for another time. State the same instant three times.
- `CoverageGrid.MaxElevationDeg`, `VisibleMask`, `AccessCounts` and their other forms refuse
  a grid with a failed cell, with the error of the cell, and
  `SatelliteConstellation.Visible` returns the error of a satellite that cannot be
  computed. They gave the values without that satellite, as if it were below the mask.
- An instant outside the UT1 table gives `StatusUT1OutsideCoverage` in every function that
  reads UT1: for the Sun, the Moon, planets and time scales, ground tracks and look angles,
  Doppler, position solves, precise point positions and DGNSS, orbit fits, propagation,
  decay, reduced orbits, close approaches, eclipse seasons and broadcast comparisons. They
  gave `StatusInvalidArgument` or `StatusSolve`. Look angles and ground tracks of a batch
  give `StatusInvalidArgument` for an epoch out of range, as those of one satellite do;
  they gave `StatusSolve`.
- The refusal of one epoch of a batch or of a static solve names that epoch in every case,
  counted from 0: `epoch 1` is the second one.
- What is named twice is refused, where each satellite, ambiguity or row counts once. Name
  each one once:
  - An ambiguity that an RTK epoch, a list or a state names twice is refused with its name.
  - Precise point positions refuse an epoch with an ambiguity id or a satellite that is
    there twice. Both observations were taken, and the satellite counted twice. Two signals
    of one satellite are solved as before: state an `AmbiguityID` of its own for each, and
    different signals or carrier frequencies. The float and fixed solves and the fault
    exclusion return `StatusSolve` with the ambiguity id of the later observation, and
    `SolvePPPKinematic`, `CorrectPPPKinematicState` and `SolvePPPVelocityLeastSquares`
    return `StatusInvalidArgument`.
  - `SolveRTKArc`, `SolveStaticRTKArc`, `FixWideLaneRTKArc` and
    `PrepareIonosphereFreeRTKArc` refuse a satellite that the base or the rover names twice
    in one epoch, with `StatusInvalidArgument` and its name. The arc solves took the last of
    the two observations.
  - `RunRangeFDE` and `ReliabilityFromDesign` refuse two rows with one id, with
    `StatusInvalidArgument`. `ReliabilityFromARAIM` and `SBASProtectionLevels` refuse a
    satellite that is there twice as insufficient geometry. The protection level of such a
    geometry came out too small.
- `SolvePPPVelocityLeastSquares` returns `StatusInvalidArgument` for every input value that
  it refuses, such as a sigma that is not positive. It returned `StatusSolve`, which stays
  the status for too few observations and a singular geometry.
- `FusionFilter.Restore` leaves the filter as it was when it refuses the data. A state with
  a refused receiver clock had already replaced the navigation state.
- SBAS records of a RINEX 2.10 navigation file are ordered by their message frame time as a
  second of the GPS day, as that version defines it. It was taken for a second of the week,
  so around midnight another record could be used. `SolveRTKLIB` keeps the old order, which
  is that of RTKLIB.
- The refusal to write a CODE DCB product with receivers as Bias-SINEX names the DOMES
  number, for which the format has no place. To write such a product, read it from a text
  that names the receivers by their four-character codes alone.
- SBAS protection levels take the Earth radius of the SBAS standard, 6378.1363 km, for the
  slant of the ionosphere error. It was 6371 km. The factor at an elevation of 0.7 rad is
  1.45203; it was 1.45194.
- The navigation writers convert what another version of RINEX states in another way: the
  frame time of GLONASS and SBAS, and the area of a QZSS ionosphere frame. A GLONASS record
  of a Wednesday with the time 300600 s of the week has 41400 s of the day in RINEX 2.11.
  RINEX 4.00 and 4.01 refuse frames of the messages L1NV, L1OC, L3OC and LXOC and the CNAV
  flags, which came with 4.02; clear the flags to write the record. A file that has them in
  another version is still read, with an entry in `Departures`, and comes back unchanged.
- A system in `RINEXSPPOptionsV3.SignalPolicy` with an empty list of codes is refused. It
  left the satellites of the system out; name the satellites to use in `Satellites`.
- The space-weather indices of drag have to be stated. `DragParameters.Weather` with three
  zeros is refused with `StatusInvalidArgument` where a call has no `SpaceWeatherTable`; it
  counted as a quiet Sun. To get the old result, state `DefaultSpaceWeather()`.
- `DefaultAtmosphereInput` leaves `F107`, `F107A` and `Ap` as NaN, and `NRLMSISE00` refuses
  an input that states none. They were 150, 150 and 4; `DefaultSpaceWeather` gives these.
- A step or tolerance of zero in `AlmanacJDWindow` has the engine's default. The searches
  refused it.
- DGNSS corrections are matched by satellite and not by the text of its name. A rover row
  `G5` takes the correction of base `G05`; it was dropped.
- A reduced orbit is not fitted to, or compared with, a source that has no position for a
  step of the window. The other steps were used. Choose a window that the source covers.
- `NTRIPClient.Run` connects again when the connection cannot be made, is lost, falls
  silent or carries a corrupted stream: after 1 s, then twice as long each time and at
  most 60 s, without a limit of the number. It returned with the end of the first
  connection. The callback gets a further `NTRIPEventConnected` each time. `Run` still ends
  after a rejection, a sourcetable, an error of the callback and the end of the context. To
  get the old behavior, set `Reconnect.Disabled`.
- `NTRIPClient.Timeout` of zero is 30 s: a stream from which nothing arrives for this time
  ends with a timeout. It set no limit. To get the old behavior, set `HasTimeout`.
- `HTTPAcquirer` starts no attempt after `TotalTimeout`, over HTTP and FTP. A download whose
  next attempt would be due later ends at once with the `HTTPTimeoutError` that has `Total`
  set. It waited until then.

## [4.15.0] - 2026-12-28

This release uses sidereon-c v4.15.0 and the Sidereon engine 4.15.0 (`sidereon`
4.15.0, `sidereon-core` 4.15.0 and `trust-region-least-squares` 0.15.0).

### Added

- `CodeDCBOptions.HasTimeScale` states a `TimeScale` that is UTC, whose value is zero.
- `BiasSet.CodeOSBLookupInTimeScale`, `PhaseOSBLookupInTimeScale` and
  `CodeDSBLookupInTimeScale` look up a bias at an epoch in a stated time scale. In
  another scale than that of the product the result has the status
  `BiasLookupUnsupportedScale`. `CodeOSBLookup`, `PhaseOSBLookup` and `CodeDSBLookup`
  read the epoch in the scale of the product, as before.
- `TLEBatchExactPasses.ErrorPayload` and `ErrorDetail` give the reason why a satellite of
  a batch has no passes.
- `ConstellationPassErrorFields.SGP4Code`: the error code of SGP4, such as 6 for a
  satellite that has decayed, and nil where SGP4 gave none.
- `interface/coverage.tsv` lists the features of the engine with the functions that give
  them here, and what is not available yet.

### Changed

- An empty list that is not nil is refused with `StatusInvalidArgument` where nil leaves
  the list out. It counted as left out, so a filter without a member kept everything:
  `SP3MergeOptions.Systems` in `MergeSP3` and `BuildSP3MergeInputIdentity`, the systems of
  `SP3.GeometryPasses`, `GeometryVisible` and `GeometryVisibilitySeries`,
  `RINEXSPPOptionsV3.Satellites`, the `Weights` of `StaticPositionEpoch`,
  `StaticPositionEpochV3` and `SGP4FitConfig`,
  `PPPCorrectionsOptions.CodeBiasClockReference` without `HasCodeBiasClockReference`,
  `TECGridInput.Presence` and the three presence lists of `TECGridSamples`. Pass nil to
  leave a list out.
- A selection of satellites that is switched on and names none is refused with
  `StatusInvalidArgument`. The result was empty without an error, which looks like a search
  that found nothing:
  - `SatelliteSelectionKindSatellites` with an empty list in the options of
    `SP3OrbitEvents`, `SP3ClockEvents` and `BroadcastEvents`. For every satellite set `Kind`
    to `SatelliteSelectionKindAll`.
  - `RINEXSPPOptionsV3.SatellitesEnabled` with an empty `Satellites`. For every satellite
    leave `SatellitesEnabled` false.
- Options that a call does not read are refused with `StatusInvalidArgument` when they are
  stated with another value than the default. They had no effect. Leave them out:
  - `FDEOptions.MaxExclusions`, `MaxExclusionRMSM` and `UseValidationOptions` in
    `SPPSolutionHandle.RAIM`, `FDEResult.RAIM` and `RAIMForSolution`, which test a solution
    and exclude nothing. `SolveFDE` and its variants read them.
  - `SeasonOptions`: the limit and the steps in `EclipseSeasonGeometry`; the limit and
    `EarthModel` in `FindGNSSTurnSeasons`.
  - `ClockJumpOptions.Satellites` in `ClockSeriesJumps`, and
    `BroadcastEventOptions.Satellites` in `PostEventBroadcastSeed`.
  - `RINEXRepairOptions` in `RepairRINEXNav`: `Program`, `RunBy`, `Date`, `SetInterval`,
    `SetTimeOfLastObs`, `SetObservationCounts` and `DropEmptyRecords`, which belong to
    observation files.
  - `ObservablesOptions.CarrierHz` in `PredictRanges` of `SP3` and
    `PreciseEphemerisSamples`.
  - `PredictionQualityOptions.SISREWeights` in `AssessPredictionContinuity`, and
    `OrbitScoreOptions.VelocityHalfStepS` in `ScoreOrbitWithHermiteReference`.
- `ParseCodeDCB`, `LoadCodeDCB` and their variants read a CODE DCB file in GPST when the
  options state no time scale, as they did without options. Options without `TimeScale`
  gave a product in UTC, so a lookup in GPST had the status `BiasLookupUnsupportedScale`.
  For a file in UTC set `HasTimeScale` with `TimeScale: UTC`.
- `MergeSP3` returns `StatusInvalidArgument` for `OutlierRejectEnabled` with
  `SP3MergeCombineMean` or `SP3MergeCombineMedian`, which ignored it. Leave it out there:
  these two leave out outliers by `PositionToleranceM` and `ClockToleranceS`.
- A time window that ends before it starts is an error in every function that searches or
  samples one. The searches for exact passes, `SP3.GeometryPasses`,
  `SP3.GeometryVisibilitySeries` and other functions returned an empty result. Equal ends
  are one instant in all of them: `TLE.FindPasses` and `SatelliteConstellation.Passes`
  refused them and now return no passes, and `FindEclipseSeasons` refused them and now
  gives the season under way at that instant. `AlmanacEclipses` could return an eclipse
  whose maximum is at that instant and now returns none, as `AlmanacLunarSolarEclipsesJD`
  does.
- `ConstellationSeasonsSerial` and `ConstellationSeasonsParallel` return
  `StatusInvalidArgument` and no result for an `endS` before `startS`. They returned a
  result with that error for each satellite, so check the error of the call. This and
  `BatchTLEFindExactPasses` refuse such a window without satellites too.
- `TLE.FindPasses`, `TLE.FindExactPasses` and `TLE.FindExactPassesWithValidity` return
  `StatusInvalidArgument` for a satellite that has no SGP4 state anywhere in the window,
  such as one that decayed before it. They returned an empty list, as for a satellite that
  stays below the horizon. In a constellation `ErrorDetail` gives this reason.
- `BatchTLEFindExactPasses` returns the passes of the other satellites when SGP4 refuses the
  elements of one, or gives no state for it in the window, and also when the lines of one
  are no valid TLE, such as a wrong checksum, an empty line, or one that is longer than 128
  bytes or not UTF-8. Lines like these ended the whole call with `StatusInvalidArgument`, so
  check the satellites one by one where you relied on that. Only a line with a NUL byte
  still ends the call. For a satellite without a result `PassCount`, `Values`,
  `ToUTCPasses` and `UT1Degraded` return `StatusInvalidArgument`; they gave an empty list.
  Read the reason with `ErrorDetail`.
- With the ionosphere on and no BeiDou coefficients stated, a solve over broadcast
  ephemeris uses the BeiDou Klobuchar coefficients of the navigation file that are valid at
  reception, so positions with BeiDou satellites change. It applied the GPS coefficients to
  BeiDou. Coefficients stated in `BeidouKlobucharAlpha` and `BeidouKlobucharBeta` are still
  used, and without a set in the file the GPS coefficients still apply. To keep the old
  result, state the GPS coefficients there.
- A Klobuchar set of eight zeros in a navigation file, in the header or a RINEX 4
  ionosphere frame, counts as not transmitted, for GPS, BeiDou, QZSS and NavIC. An earlier
  frame with coefficients gives the set, then the header. Without one,
  `ParseRINEXIONOCorrections` and `BroadcastEphemeris.IonosphereCorrections` give
  `GPSPresent` or `BeiDouPresent` false; they gave the zeros with true. Inputs assembled
  from RINEX or RTCM with such a BeiDou set have `BeidouKlobucharEnabled` false, and BeiDou
  takes the GPS coefficients. It took RTKLIB's coefficients of 2004, which a solve uses for
  a set of zeros. To get the old result, set `BeidouKlobucharEnabled` and leave
  `BeidouKlobucharAlpha` and `BeidouKlobucharBeta` zero. Zeros for Galileo are given as
  before.

## [4.14.0] - 2026-12-27

This release uses sidereon-c v4.14.0 and the Sidereon engine 4.14.0 (`sidereon`
4.14.0, `sidereon-core` 4.14.0 and `trust-region-least-squares` 0.15.0).

### Added

- `HTTPAcquirer.TotalTimeout` limits the time for the download of one address, over
  HTTP and FTP, with all its attempts, redirects and waits. `Timeout` alone does not
  end a download from which a part arrives now and then. The default is 15 minutes;
  `HasTotalTimeout` with zero states no limit. A download that takes longer ends
  with an `HTTPTimeoutError` with `Total` set, without another attempt.
- `SP3OrbitEventOptions.OrbitTolerance`: the constants and orbit limits of the
  hold-out tolerance that follows the orbit, as in `SP3ContinuityPolicy`.
- `SP3OrbitEventOptions.EnableHoldOut` and `EnableProductDisagreement`, with
  `HasEnableHoldOut` and `HasEnableProductDisagreement`, switch these two tests off.
  There was no way to do so.
- `UntestedReasonToleranceAboveMaximum` and `UntestedReasonNoOrbitLimits`: spans in
  which `SP3OrbitEvents` could not judge the hold-out residual.

### Changed

- `SP3OrbitEvents` judges the hold-out residual by the tolerance that follows the orbit of
  the satellite, as the continuity checks do, no longer by a flat 1 m. A stated
  `HoldOutToleranceM` is used as a flat tolerance instead. For the nearly circular GNSS
  orbits the tolerance is lower than 1 m, so smaller discontinuities are found, and an
  event can begin and end a few samples farther out. A satellite without built-in orbit
  limits, such as one of SBAS or NavIC, is listed as untested, until limits are stated in
  `OrbitTolerance` or a flat tolerance in `HoldOutToleranceM`. At a spacing of 1800 s the
  interpolation error is too large for the check for most satellites, and those spans are
  listed as untested as well.
- `SP3.CheckContinuity`, the continuity report and the continuity verdict run the
  check once for each result, and not again for the same product with the same
  options. They ran it twice, once for the length of the report and once for its text.

### Fixed

- `SP3OrbitEvents`: in products with a spacing of 900 s, the Galileo satellites E14 and
  E18 had maneuvers that never took place. Their orbits have an eccentricity of 0.16,
  and the interpolation alone leaves up to 20 m there. These spans are now listed as
  untested.
- FTP downloads ask with `EPSV` after every refusal of `PASV`. After reply 550 they
  gave up.
- The netrc file of the Earthdata login (`EarthdataAuth.UseNetrc`): in a malformed file
  the login of another host could be sent, for example after a password without a value.
  Such a file is refused: an unknown word in the place of a keyword, a missing value, a
  login or password stated twice in one entry, and a quote or a backslash at the end of a
  line. A line that begins with `#` is a comment, a word can stand in double quotes or
  have characters after a backslash, and of two entries for the login host the last one
  counts.

## [4.13.1] - 2026-12-27

This release uses sidereon-c v4.13.1 and the Sidereon engine 4.13.1 (`sidereon`
4.13.1, `sidereon-core` 4.13.1 and `trust-region-least-squares` 0.15.0).

### Changed

- `FitSGP4TLE` accepts a fraction of any sign and size in `JDFraction` of a sample
  and in the epoch of the config. It refused a fraction outside `[0, 1)`.

### Fixed

- `FitSGP4TLE`: the epoch in the fitted TLE could be up to 12 hours off without an
  error. It was wrong when the whole part of the split Julian date of the fit epoch
  was neither a midnight (`.5`) nor a noon (`.0`): 6 hours early with `2461208.25`,
  6 hours late with `2461208.75`, close to 12 hours just beside a midnight. The fit
  epoch is the time of a sample or the epoch stated in the config. The OMM and the
  other elements were right, so SGP4 with that TLE gave positions for the wrong
  time. An affected fit shows it: `TLERMSPositionKm` of the statistics was thousands
  of kilometers for a low orbit. The epoch is now right for every split.
- `RINEXClock.BiasAtEpoch` and `NewRINEXClockFromPoints`: in UTC, a midnight after a
  leap second with a negative fraction, such as `(2457754.5, -0.25)`, was taken 1 s
  late, and rows in the right order could be refused. At the steps before 1972 the
  error was the size of the step. The time is now the same for every split.
- `RINEXClock.Write`: with epochs at the nearest microsecond allowed, a UTC time in
  the last second before a step shorter than that second, in the years before 1972,
  is written as `23:59:59.x`. It was written as the midnight after it.
- `TCATEMEToGCRSPositionCovariance` and the conjunction functions take a time less
  than a rounding error before a midnight, such as `(2461209.0,
  0.49999999999999994)`, as that midnight. They refused it as out of range.

## [4.13.0] - 2026-12-26

This release uses sidereon-c v4.13.0 and the Sidereon engine 4.13.0 (`sidereon`
4.13.0, `sidereon-core` 4.13.0 and `trust-region-least-squares` 0.15.0).

### Changed

- No function, type or constant changes. The scenario results and the default NTRIP
  `User-Agent` contain the engine version and change with it for identical inputs.

### Fixed

- `SGP4TLEFit.OMM`, `Result` and `ResultPayload`: the epoch of a message made from
  fitted elements states a whole second if the split Julian date of the elements is
  the one nearest to that second. With a split from midnight it was up to 8 ps
  beside the second for one whole second in eight, and for half of those in the
  second before. The epoch is now the shortest decimal that stands for the split
  Julian date, or the nearest femtosecond where that takes more than 15 digits. SGP4
  with a message read back from its text can change. Where the epoch has whole
  microseconds, the message gets the epoch split that python-sgp4 makes of it, less
  than a microsecond from the fitted one, and B\* as stated. With more digits it is
  read as a TLE, with B\* rounded to five digits.

## [4.12.0] - 2026-12-25

This release uses sidereon-c v4.12.0 and the Sidereon engine 4.12.0 (`sidereon`
4.12.0, `sidereon-core` 4.12.0 and `trust-region-least-squares` 0.15.0).

### Added

- `ProductSourceCacheFailed`: the caller's own cache cannot be read, locked or
  written. It stops the source list in `ProductSourceOutcome.Action` and ends every
  walk, as before.

### Changed

- `AcquisitionFailure.Outcome` gives `ProductSourceCacheFailed` for
  `cache_read_failure` and `cache_write_failure`, which were `ProductSourceRejected`.
- `NextCandidateWalkStep`: a rejected attempt (wrong checksum or content, refused
  redirect, final refusal of an FTP server, any other HTTP status) no longer ends the
  walk if an earlier source answered that it does not have the candidate. The walk
  goes on to the next candidate and asks both sources there. The same holds without
  network access if the cache lacks the candidate for an earlier source and none
  before failed. Without a product the first failure is the result. The walk ended
  there before, so a second source could cost a center the older products of the first
  one. A rejection at the first source, or without such an answer before it, still
  ends the walk. The rule of `ProductSourceOutcome.Action` for one exact product is
  unchanged.
- One Earthdata login serves a whole call of `HTTPAcquirer.Acquire` or
  `AcquireLatest` with all its attempts. Its cookies live in memory until the call
  ends. Before, every attempt logged in anew.

## [4.11.0] - 2026-12-25

This release uses sidereon-c v4.11.0 and the Sidereon engine 4.11.0 (`sidereon`
4.11.0, `sidereon-core` 4.11.0 and `trust-region-least-squares` 0.15.0).

### Changed

- No function, type or constant changes. The scenario results and the default NTRIP
  `User-Agent` contain the engine version and change with it for identical inputs.

## [4.10.0] - 2026-12-25

This release uses sidereon-c v4.10.0 and the Sidereon engine 4.10.0 (`sidereon`
4.10.0, `sidereon-core` 4.10.0 and `trust-region-least-squares` 0.15.0).

### Added

- Add `report` to the JSON of every SP3 continuity verdict
  (`SP3.ContinuityVerdictJSON`, `ContinuityVerdictJSONWithOptions`,
  `ContinuityVerdictJSONWithPolicy` and `SP3MergeReport.ContinuityVerdictJSON`):
  the whole report of the same check, as `ContinuityReportJSON` and
  `SP3MergeReport.ContinuityJSON` return it. A caller who also wants the counts,
  `attested` and every sample that was not judged does not run the check again.
  `all_defects` and `all_splices` stay.
- `SP3ContinuityPolicy.OrbitTolerance` also applies to
  `SP3MergeOptions.VerifyContinuity`. `MergeSP3` and
  `BuildSP3MergeInputIdentity` refused it there.
- Add `DescribeAcquisitionError`, which names the failure that an error of
  `HTTPAcquirer`, of the exact product cache or of the catalog stands for, also when
  the error is wrapped or joined. `AcquisitionFailure` holds the type, the detail,
  the address and the HTTP status in the names of the fetch reports, and `Outcome`
  says how the attempt counts for the next source.
- Add `AcquisitionFailureKind` and `TransportFailureKind` with their names,
  `AcquisitionFailureKindFromCode` and `AcquisitionFailureKindFromStatus`.
- Add `NextCandidateWalkStep`, the rule for a walk over several candidates of a
  product at a list of sources. If one source does not have a candidate and another
  one fails with its login, a timeout, its connection or an HTTP status 408, 429 or
  5xx, the walk goes on to the next candidate and does not ask the failed source
  again. `ProductSourceOutcome.Action`, the rule for one exact product, is
  unchanged.
- Add `ProductSourceLoginFailed`, 15 values of `CenterAbsenceReason`, one for every
  failure of a source, `CenterAbsenceReasonFromCode` and
  `CenterAbsenceReasonFromFailure`. The present values are unchanged.
- Add the error types `WebPageError`, `DecompressionError` and `ListingError`, and
  the fields `HTTPStatusError.CredentialsStated`, `RedirectPolicyError.From`,
  `RedirectPolicyError.Status` and `EarthdataAuthError.Missing`.

### Changed

- A web page in the place of a product is now an error for every host, not only for
  the login host of NASA CDDIS. `HTTPAcquirer` returns a `WebPageError` for the
  content type `text/html` or `application/xhtml+xml` and for content that starts
  as HTML. For a compressed product the page failed in the
  decompression, as the login page of `urs.earthdata.nasa.gov` did; for an
  uncompressed one its bytes were returned as the product.
- A transport error of `HTTPAcquirer` that named no address, such as one of an FTP
  download or of a response body, is a `*url.Error` with the address around the same
  error. Its text now starts with `Get` and the address.
- `HTTPTimeoutError.URL` is the address that was silent, such as that of a login at
  `urs.earthdata.nasa.gov`. After a redirect it was still the first address.
- FTP reply 550 means that a file or folder is not there only as the answer to `RETR`
  or `LIST`. As the answer to `USER`, `PASS`, `TYPE`, `PASV` or `EPSV`, or after the
  data, it is an `FTPReplyError` with code 550. It was an `HTTPStatusError` with
  status 404, and `AcquireLatest` went on to the week before.
- `CenterAbsenceUnclassified.Code` returns `unclassified_failure`, the name of this
  failure in the fetch reports. It returned `unclassified`.
  `CenterAbsenceReasonFromCode` reads both.
- `HTTPAcquirer.AcquireLatest` returns the error of a listing that it cannot read:
  HTTP status 401, 403, 5xx and any other but 404 and 410, a refused redirect, a
  failed connection, a timeout or a refusal by an FTP server. It went on to the
  listing of the week before and returned that week's product without an error.
  It still goes on when the listing of this week is not there (status 404 or 410,
  or an empty FTP directory) or names no such product.

### Fixed

- **A body that was cut by `HTTPAcquirer.Timeout`, or by the end of the caller's
  context, could count as complete.** Over TLS a server can notice the end and
  close its answer in due form before the connection is gone. The part that had
  arrived was then used as the whole file or listing. A compressed product failed
  with a decompression error instead of `HTTPTimeoutError`; a listing or a product
  without compression could come back short. An attempt that has ended is now never
  a success. 4.8.0 and 4.9.0 have this defect; earlier versions, without
  `Timeout`, have it for the caller's context.

### Documentation

- `SP3MergePrecedenceCell` and `SP3OrbitResidualTolerance.BaseM` describe
  products that alternate between a source with a coarser and one with a finer
  spacing: which order needs no setting, and which `BaseM` serves for the other,
  with its price.

## [4.9.0] - 2026-12-24

This release uses sidereon-c v4.9.0 and the Sidereon engine 4.9.0 (`sidereon`
4.9.0, `sidereon-core` 4.9.0 and `trust-region-least-squares` 0.15.0).

### Added

- `HTTPAcquirer` fetches the products of `wum_nrt`, whose archive is an FTP
  server. `Acquire` and `AcquireLatest` refused the address before any request.
  The download is anonymous and in passive mode, only from catalog addresses, and
  keeps the byte limits, attempts, delays and timeout of the acquirer. A missing
  file is an `HTTPStatusError` with status 404.
- Add `FTPReplyError`, a refusal by an FTP server, and
  `HTTPAcquirer.FTPDialContext`, which opens the connections to one.

### Changed

- The SP3 continuity checks with the tolerance that follows the orbit, the
  default, choose the built-in orbit limits of a Galileo satellite by the orbit its
  samples show, not by its number alone. If the samples of E14 or E18 show one
  orbit without published limits, no sample passes, and those without a finding
  are untested with the reason `no_orbit_limits`. Limits in
  `SP3OrbitResidualTolerance.Limits` are used as stated.
- The built-in limits of the eccentric orbits of E14 and E18 go by the date,
  because their eccentricity grows. The largest eccentricity is 0.17 until the end
  of 2026, as before, 0.176 until the end of November 2027, and 0.21 from then on.
  With 0.176 the default tolerance in the middle of a run at 600 s is 0.99 m instead
  of 0.84 m. With 0.21 both satellites are judged at 300 s and no longer at 600 s.
- The error texts for a missing issue are "no issue at or before target" and
  "no available issue at or before target". They named ultra-rapid issues. The
  error codes are unchanged.

### Fixed

- A download that ends at the deadline of its context always reports
  `context.DeadlineExceeded`. It could report only the timeout of the connection.
- The documentation of `UltraIssue` named only ultra-rapid products. Every center
  whose catalog entry lists issues takes part in a `CommonIssuePlan`, the
  near-real-time center `wum_nrt` with its hourly issues included. Which centers
  are asked is unchanged.

## [4.8.0] - 2026-12-24

This release uses sidereon-c v4.8.0 and the Sidereon engine 4.8.0 (`sidereon`
4.8.0, `sidereon-core` 4.8.0 and `trust-region-least-squares` 0.15.0).

### Added

- Add conversions between time representations: instants from and to Unix
  counts, calendar fields, days of the year, two-part Julian dates and
  Modified Julian Dates, GNSS weeks and J2000 seconds (`InstantFromTime`,
  `InstantFromUnixSeconds`, `InstantFromUnixMicroseconds`,
  `InstantFromUnixNanoseconds`, `InstantFromUnixTime`,
  `InstantFromUTCUnixSeconds`, `InstantFromUTCUnixMicroseconds`,
  `InstantFromUTCUnixNanoseconds`, `InstantFromUTCUnixTime`,
  `InstantFromCalendar`, `InstantFromDayOfYear`, `InstantFromJulianDate`,
  `InstantFromModifiedJulianDate`, `InstantFromGNSSWeekTow`,
  `InstantFromJ2000Seconds`, `InstantFromWholeJ2000Seconds`, the
  `ClockEpoch` methods `UnixSeconds`, `UnixMicroseconds`, `UnixNanoseconds`,
  `UTCUnixSeconds`, `UTCUnixMicroseconds`, `UTCUnixNanoseconds`,
  `RoundedUnixSeconds`, `RoundedUnixMicroseconds`, `RoundedUTCUnixSeconds`,
  `RoundedUTCUnixMicroseconds`, `RoundedWholeJ2000Seconds`,
  `WholeJ2000Seconds`, `J2000Seconds`, `JulianDate`, `ModifiedJulianDate`,
  `GNSSWeekTow`, `DayOfYear` and `Calendar`, and `TimeRounding`,
  `LeapSecondHandling` and `CalendarDateTime`). Leap seconds and the last
  digit are handled by the native library.
- Add `NormalizeJulianDate`, `NormalizeModifiedJulianDate`,
  `J2000SecondsToJulianDate`, `JulianDateToModified`,
  `(ModifiedJulianDateSplit).JulianDate`, `TimeScalesFromTime`,
  `TimeScalesFromUTCUnixSeconds` and `TimeScalesFromUTCUnixMicroseconds`.
- Add the error families `EngineErrorFamilyTimeConversion`,
  `EngineErrorFamilyProductRequest` and `EngineErrorFamilyCommonIssue` with
  `TimeConversionError`, `ProductRequestError` and `CommonIssueError`.
- Add `SolveWithFallbackV2`, `FallbackOptions` and `DefaultFallbackOptions`:
  the fallback solve with the complete `SPPInputsV3`, limits and a coarse
  search for either source, separate inputs for broadcast and a choice of the
  NeQuick-G arithmetic. `FallbackError` has the engine error in `Engine`, and
  `FallbackUT1OutsideCoverage` names the refusal of an epoch outside the UT1
  table, which was reported as an invalid status.
- Add `HasPFA` to `FDEOptions`, `RAIMOptions` and `RangeFDEOptions` to state a
  false-alarm probability of 0, which is refused. Without it 0 is the default,
  which now comes from the native library; it is still 1e-3.
- Options left out of a literal have the engine's defaults (see Changed).
  Where zero or `false` is a choice of its own, a field `HasX` beside `X` states
  it, for example `&BodyObserveOptions{HasLightTime: true}`. The functions that
  return defaults set these fields. New fields:
  - Bodies, passes and seasons: `HasAberration`, `HasDeflection`,
    `HasLightTime`, `HasElevationThresholdDeg`, `HasShadowPasses` and
    `HasEarthModel`.
  - Propagation and orbit fits: `HasMinStepS`, `HasMinStepSeconds`,
    `HasReentryAltitudeKm`, `HasCutoffAltitudeKm`, `HasMoonEclipseEnabled`,
    `HasLinearSolve`, `HasCovarianceThreshold`, `HasQRThreshold`,
    `HasFitBStar`, `HasUseVelocity` and `HasElementSetNumber`.
  - Observables and positioning: `HasSagnac`, `HasLightTime`, `HasIonosphere`,
    `HasTroposphere`, `HasElevationMaskRad`, `HasMaxStalenessS`, `HasAM`,
    `HasBM`, `HasCN0ScaleM2`, `HasBeiDouIFBiasCorrected`, `HasPEMT`,
    `HasEnableCodeDGNSS` and `HasEnableCarrierRTK`.
  - RTK and PPP: `HasRatioThreshold`, `HasApplyTroposphere`,
    `HasIncludePredictionTime`, `HasWarmStart` and one flag for each optional
    field of `RelposOptions` and `RelposOptionsV2`.
  - Files, events and time series: `HasEnableGapFit`, `HasPermissiveUT1`,
    `HasMaxExtrapolationS`, `HasMinOffsetM`, `HasMinSeparationYears`,
    `HasPeriodToleranceYears`, `HasIncludeAnnual`, `HasIncludeSemiannual`,
    the flags of `EOPConversionOptions`, `SpaceWeatherPolicy`,
    `ISO8601ParseOptions`, `NMEAGGAOptions` and `ZWDProfile`,
    `HasResidualToleranceEnabled`, `HasAllowProprietary`,
    `HasAutoDetectQZSSPRNs` and `HasSignedArea`.
  - Other: `HasTolerance`, `HasFTOL`, `HasXTOL`, `HasGTOL`, `HasSeed`,
    `HasDopplerRange` and `HasTerms` of `StationTideOptions`.
- Add `PropagationForceModelDefault`, the zero value of
  `PropagationForceModel`: the force model of the engine for the call.
- Add `DefaultSPPRobustConfig`, `DefaultAcquisitionOptions`,
  `DefaultReplicaOptions`, `DefaultCorrelateOptions`, `DefaultNTRIPConfig`,
  `DefaultStationTideOptions`, `DefaultSPPPlacementOptions`,
  `DefaultGNSSAlmanacParseOptions`, `DefaultIGSERPEvalOptions`,
  `DefaultNMEAParseOptions`, `DefaultGeodeticTrajectoryModel`,
  `DefaultInertialSimulationOptions` and `DefaultMovingBaselineConfig`.
- Add `HTTPAcquirer.Earthdata` and `EarthdataAuth` for downloads from NASA
  CDDIS with an Earthdata login. Each request goes over https to
  `cddis.nasa.gov` or `urs.earthdata.nasa.gov`; a redirect of these hosts to
  http is requested over https, and every other one is refused. A bearer token
  goes to both hosts, the user name and password of a netrc file only to the
  login host. `EarthdataAuthError` reports an unusable credential.
- Add `Timeout`, `HasTimeout` and `HasBackoff` to `HTTPAcquirer`,
  `HTTPTimeoutError` and `RedirectPolicyError.Err`.
- Add the engine's download rules: `ProductRequestTargetFor`,
  `ResolveProductRedirect`, `MaxProductRedirects`,
  `(ProductSourceOutcome).Action`, `SummarizeProductSources`,
  `DefaultCenterFailurePolicy`, `CenterAbsenceReason` with `Code` and
  `IsFailure`, and `CommonIssuePlan`, which finds the newest issue that several
  analysis centers have.
- Add the path of a product in the cache, `ProductCacheLayoutRoot` and
  `ProductCacheRelativePath`, and the `ProductIdentity` methods
  `WithoutFormatVersion`, `IsSatisfiedBy`, `IsServedByCached` and
  `CacheLookupAlternatives`, which find a product cached with or without its
  format version.
- Add `PruneExactCache`, `ExactCachePruneOptions` and
  `DefaultExactCachePruneOptions`: remove cached products by age and total
  size, with a dry run and a report.
- Add `BeginExactCacheFlight` and `ExactCacheFlight`: open a cache entry step by
  step or with a context, and replace an entry that the caller refused or that
  cannot be read.
- Add `NTRIPVersionAuto`, the zero value of `NTRIPVersion`.
- Add `SolveWideLaneFixedRINEXRTKBaselineWithOptions`,
  `RTKRINEXWideLaneOptions` and `DefaultRTKRINEXWideLaneOptions`: the wide-lane
  fixed baseline with a choice of the cycle-slip search and of the wide-lane
  estimate.
- Add `CorrectionLookup` to `PPPFloatConfig` and `PPPFixedConfig` and
  `(*PPPKinematicConfig).SetCorrectionLookup`: the correction tables of a
  `PPPCorrectionLookup` in the float, fixed, self-starting, RAIM and kinematic
  solves. The float and the fixed step of a self-starting fixed solve take the
  same tables.
- Add `FollowPPPTroposphere` with `HasFollowPPPTroposphere` and `Policy` to
  `PPPAutoInitOptions`: whether the code solves that find the start correct the
  troposphere as the PPP solve does, and their limits and coarse search.
  `FollowPPPTroposphere: true` beside `SPPTroposphere` is refused, and
  `DefaultPPPAutoInitOptions` leaves the field unstated, which means on.
- Add `SetExtrapolation` to `SP3`, `PreciseEphemerisSamples`,
  `PreciseEphemerisInterpolant` and `PreciseInterpolantArtifact`: allow
  predictions up to 900 s outside the records. `EphemerisExtrapolatesAtJ2000S`,
  `SPPSolution.ExtrapolatedSatelliteIDs` and
  `(*VelocitySolution).ExtrapolatedSatelliteIDs` tell where a state is
  extrapolated.
- Add `SolutionValidationOptionsNone`: limits that accept every solution.
- Add `CoarseGeoidUndulation`, `CoarseGeoidUndulationsRad` and
  `CoarseGeoidUndulationsDeg`, which read the 30-degree grid that the functions
  without `Coarse` read before.
- Add `EOPMissingFieldPolicy`, `MissingLOD` and `MissingCelestialPole` in
  `EOPConversionOptions` and `(*IGSERP).ToIERS2010ProviderWithPolicy`: what a
  blank length of day or pole offset means.
- Add `(*SBASCorrectionStore).DefaultSPPConfig` and `HasUsableIonosphereGrid`.
  The configuration has `Ionosphere` on where the store has a usable grid of the
  satellite at the receive time. A `SPPConfig` literal has it off, as before.
- Add `CodePolicy` to `StaticReferenceStationRinexConfig`: the limits and the
  coarse search of its code solves.
- Add `MinAmbiguityEpochs` to `RTKArcConfig` and `NoCycleSlipSearch` to the RTK
  arc and RINEX options with a cycle-slip policy, and `HasSkipShort` to
  `RTKWideLaneOptions`.
- Add `OrbitTolerance` and `HasResidualToleranceM` to `SP3ContinuityPolicy`,
  `SP3OrbitResidualTolerance`, `SP3OrbitLimits` and
  `DefaultSP3OrbitResidualTolerance`: a continuity tolerance that follows the
  orbit of each satellite.
- Add `Subproblem` to `StaticPositionOptions`, `SGP4FitConfig`,
  `BroadcastFitOptions`, `SourceLocateOptions` and `GeodeticTrajectoryFitOptions`:
  the step of their trust-region solver. `TrustRegionSubproblemSciPy` is the
  step of 4.7.0.
- Add `SP3ErrorReasonOutOfRange`.

### Changed

- Structs have new fields, for example `RINEXSPPOptions`. A literal without field
  names has to name its fields.
- The defaults of the native library changed. They apply where an option is left
  out and in the functions without the option; state the old value for the old
  result.

  | Default | New | Old |
  | --- | --- | --- |
  | Limits of a receiver solve without a stated limit | radius 6,344,752 to 8,378,137 m, residual RMS up to 10 km, full rank | none |
  | `TroposphereModel` | `TroposphereSaastamoinenNiell` | `TroposphereRTKLIB` |
  | `BroadcastSelectionPolicy` | `BroadcastSelectionLatestUsable` | `BroadcastSelectionRTKLIBNearestReference` |
  | `DopplerEarthRotation` | `DopplerEarthRotationRangeDerivative` | `DopplerEarthRotationRTKLIBResdop` |
  | `SBASIonoVarianceModel` | `SBASIonoVarianceDO229` | `SBASIonoVarianceRTKLIBAgeScaled` |
  | `PCMethod` | `PCMethodAlfano2005` | `PCMethodFosterEqualArea` |
  | `EcksteinHechlerTerms` | `EcksteinHechlerTermsPublished` | `EcksteinHechlerTermsOrekit` |
  | Earth shadow of `SeasonOptions` | `EarthShadowWGS84Oblate` | `EarthShadowSpherical` |
  | Step of the nonlinear fits and solves, `TrustRegionSubproblem` | `TrustRegionSubproblemMinpackLMPar` | `TrustRegionSubproblemSciPy` |
  | `DefaultTrustRegionSolve`, and `LinearSolve` left out of an `OrbitFitOptionsV2` literal | `TrustRegionSolveOwnedGaussianFirstTie` | `TrustRegionSolveNalgebraLU` |
  | Troposphere of the code solves that start a PPP solve | that of the PPP solve | off |
  | Cycle slips in RTK arcs and static RINEX baselines | `RTKCycleSlipSplitArc` | not searched, `NoCycleSlipSearch` |
  | Fewest epochs of a part of a split RTK arc | 2 | 1 |
  | Cycle slips in `SolveWideLaneFixedRINEXRTKBaseline` | `RTKCycleSlipSplitArc` | `RTKCycleSlipDropSatellite` |
  | `RTKWideLaneOptions` there | 10 epochs, 0.5 cycles, `SkipShort` on | 2 epochs, 0.5 cycles, `SkipShort` off |
  | `RTKWideLaneOptions` of `DefaultRTKWideLaneFixedArcConfig` | 10 epochs, 0.5 cycles, `SkipShort` on | 2 epochs, 0.5 cycles, `SkipShort` off |
  | `RelposOptions.Dynamics` | off | on |
  | `RelposGLONASSAmbiguityMode` | `RelposGLONASSOff` | `RelposGLONASSFixAndHold` |
  | Blank length of day, dX and dY in Earth orientation data | missing | 0 |
  | Geoid grid | EGM96, 1 degree | 30 degrees |
  | Continuity tolerance of SP3 orbits | follows the orbit | 1 m |
  | Integrator of a trust-region orbit fit | Dormand-Prince 8(5,3) | 5(4) |
  | Wait for an exact-cache lock | 30 minutes | 30 s |

  - The troposphere model moves positions up by 0.2 to 0.5 m.
  - The Doppler convention changes the range rate of a GPS satellite by 2 to
    12 mm/s.
  - The Eckstein-Hechler terms move positions by about 21 m at an eccentricity of
    0.001.
  - The geoid grids differ by 20 m RMS over the Earth.
  - Eclipse seasons of GNSS and geostationary orbits end 0.5 to 2 hours earlier or
    start as much later.
  - The step of the nonlinear fits leads to the same minimum by another path.
    Broadcast fits usually keep their bits; the cost of one fit of G01 changes by
    1.2e-6 of its value. Sources move by less than 1e-9 m where the sensors
    determine them well and by up to 0.07 m where they do not,
    single-epoch positions by up to 8e-9 m and with robust weights by up to
    0.4 mm, static solves with robust weights by up to 0.5 mm, reduced orbits by
    7 mm and TLE fits of a geostationary orbit by up to 1 m. The single-epoch
    solves and the reduced-orbit fits have no option for the old step.
  - `OrbitFitOptionsV2Defaults` returned `TrustRegionSolveOwnedGaussianFirstTie`
    before too.
  - `MinAmbiguityEpochs` is an option of the arc solves only. The static RINEX
    baselines and the reference-station solves use 2; `NoCycleSlipSearch` gives
    their old arcs.
  - A provider from an IGS ERP file without `dX` and `dY` refuses its epochs.
    `ToIERS2010ProviderWithPolicy` with `EOPMissingFieldZero` reads them as 0.
  - `NewRTKLIBRelpos` accepts the default options. It refuses `Dynamics` and
    GLONASS fix and hold.
- Without stated weather (pressure, temperature and humidity all zero) the
  troposphere correction of a receiver solve takes the standard atmosphere at the
  height of the receiver. Zeros were refused. Stated weather takes effect as
  stated, also 1013.25 hPa, 288.15 K and 0.5, the values that the functions that
  return defaults had. Those functions return zeros now. At a height of 267 m the
  two differ by 0.3 m in height. The same holds for `PPPTroposphereOptions`: at a
  station 956 m high the height error of a static solution falls from 0.96 m to
  0.09 m, and from 31 mm to 19 mm with an estimated zenith delay. `DefaultMet`
  still returns the sea-level values, which the troposphere functions with a `Met`
  use without stated weather.
- Predictions, transmit times and state batches refuse an epoch before the first
  or after the last record of the satellite in a precise product. They
  extrapolated up to 900 s without a sign of it; `SetExtrapolation` allows that.
  Receiver solves still extrapolate and name the satellites.
- An integrator option that the running method does not read is refused with
  `StatusInvalidArgument` unless it has the default value: `RelTol` and the
  initial step with Dormand-Prince 8(5,3), which the automatic choice runs, and
  the tolerances and the smallest and largest step with RK4. They had no effect.
- `SolveSPP` with SP3 orbits returns `Weights` and `PseudorangeVariancesM2` for
  every model; they were empty for the default. A fix outside `Validation` is an
  `EngineError` with the limit in `cause`, as in the other solves; the limit was
  the error itself.
- An RTK filter goes on through an epoch with fewer than three double
  differences. Such an epoch could fail with a singular geometry. A wide-lane
  solve in which every part is too short reports the count and the minimum.
- `EstimateResidualIonosphere` in float PPP solves holds the sum of the states at
  zero, for the arcs that common epochs connect. A value common to the states, the
  ambiguities and the clocks was free: the receiver clock depended on the start,
  was up to 8 km off with `Converged` true, or the solve failed as singular. The
  clocks hold the mean of the residual delays now. The position is the same to
  0.1 mm where the arc determines it. In 7 of 1,783 arcs, all with a formal position
  error of 300 m or more, it moved further: six by up to 38 mm, and one of two
  epochs and four satellites by 465 m. The condition adds one degree of freedom to
  the variance factor and the scaled covariances. The option reaches the PPP
  functions that start themselves, which ignored it.
- Fixed PPP solves refuse `EstimateResidualIonosphere`, and a float solution that
  estimated these states, with `StatusInvalidArgument` and the name of the field.
  They failed, or fixed ambiguities that the start had moved.
- One error has one status in all PPP solves: refused input, including no epochs
  and an ambiguity without its wavelength or offset in a fixed solve, is
  `StatusInvalidArgument`, and a solve that does not succeed is `StatusSolve`. The
  functions that start themselves returned `StatusSolve` for both, also where the
  code solve that finds the start refuses the input. So did `SolvePPPFloat` for
  refused input and `SolvePPPFixed` for some, among them a missing wavelength or
  offset.
- `RelposGLONASSOff` leaves the GLONASS ambiguities float. It resolved them as
  `RelposGLONASSOn` does.
- SP3 epochs labelled `:60` have a place of their own between `:59` and `:00`, in
  merges and clock alignment too. Precise samples from cubic clock data keep an
  epoch with a fraction of a second; it was put on the whole second, which moved a
  satellite by up to 3.2 km.
- UT1 - UTC in the last microseconds before a leap second and inside it is that of
  the ending day. It was one second too large.
- Atmospheric drag has a density where the temperature of NRLMSISE-00 leaves its
  range, at high latitudes between about 108 and 119 km with a daily `Ap` above
  about 200. The density fell towards zero, or the propagation failed.
- The troposphere of the single-point and PPP solves covers receivers from
  5,000 m below the ellipsoid to 84,852 m above it. It was zero below -100 m and
  above 10,000 m. The RTKLIB model keeps its limits.
- The lighting ratio with the Earth and Moon terms of Orekit is never below 0.
- A least-squares solve whose cost is beyond the range of `float64` fails with
  `StatusSolve`. It could return an infinite cost.
- The SP3 continuity checks do not judge a sample whose prediction lies outside
  its nodes. The report names such samples in `untested`, the verdict in
  `influencing_untested`, and a window that they can influence is not attested.
- A coarse search takes at most 10,000 seeds, and when it finds no solution its
  error names the limit that refused a position. Replica generation and the
  functions that make a list from a start, an end and a step refuse a request that
  no memory holds.
- `PropagateStateWithDenseOutputAndMethod` with Dormand-Prince 8(5,3) returns the
  final state and no dense output, as with RK4. It was refused.

- `EpochJ2000S` of the states that `(*TLE).Propagate`, `PropagateTLEBatch`
  and `(*SatelliteConstellation).Propagate` return is the `float64` nearest to
  the epoch. It could be one unit in the last place away. Positions and
  velocities are unchanged.
- A `time.Time` that does not fit in Unix microseconds is refused with a
  `StatusError` and a `TimeConversionError` of kind `out_of_range`, not with
  an untyped error.
- SP3 epochs in seconds since J2000 are the nearest `float64`; about one in
  5,000 epochs with a fraction changes in the last bit. An SP3 record labelled
  `:60` counts as the second that follows: 2016-12-31T23:59:60.25 is
  536500800.25 and was 536500799.25.
- Two-part Julian dates in broadcast comparison and troposphere calls have
  their whole days carried before use. A day number above 2^50 is refused with
  another error family.
- `SolveWithFallback` applies `Models` and every limit of `Validation`, on
  either source. `Models`, `MaxPDOP`, the radius limits and the residual limit
  had no effect, and `MaxGDOP` was refused.
- `SolveSPPWithDopplerVelocity`, `SolveBroadcastWithDopplerVelocity` and their
  V2 and V3 forms apply the stated limits, the coarse search and the models. A
  position that a limit refuses is `StatusSolve` with the family
  `EngineErrorFamilySppPolicy` and no solution. The first forms dropped models,
  coarse search and all limits but `MaxGDOP`, which they refused; the V2 and V3
  forms refused every stated policy with `StatusInvalidArgument`.
- `SolveFDE`, `SolveFDEBroadcast`, `SolveRobustFDE` and
  `SolveRobustFDEBroadcast` apply `SPPConfig.Models`, which they dropped. The
  V2 and source forms apply the limits of `Base.Policy` and `Base.Validation`.
  They dropped them, except `MaxGDOP`, which they refused. A coarse search, which
  they also dropped, applies too.
- `SolveDGNSSPosition`, its V2 and V3 forms, the solves with placement
  pseudoranges and the static solves apply the stated limits, the coarse search
  and `QZSSClock`. They ignored the limits, or refused them. A static solve takes a
  setting that its epochs state alike for the whole solve; epochs that state
  different ones are refused, and so are robust weights in an epoch, which it
  ignored.
- `SolveSPPBatchSerial`, `SolveSPPBatchParallel`, `SolveSPPBatchSerialV3` and
  `SolveSPPBatchParallelV3` solve an epoch with the limits and the coarse search
  that it states. The first two dropped them, except `MaxGDOP`, which they
  refused; the V3 forms refused them all with `StatusInvalidArgument`. The policy
  of the batch applies to the epochs that state none. Two different policies for
  an epoch are refused.
- `SolveSPPBatchSerial` and `SolveSPPBatchParallel` apply the `Models` of each
  epoch. They dropped them.
- `SolveBroadcast` of `SBASCorrectionStore` and `SSRCorrectionStore` applies
  `SPPConfig.Models` and `Validation`, which it dropped.
- `SPPInputsV2.Base.Models` applies when `SPPInputsV2.Models` is unset. It was
  dropped. Two different values are refused, and so is a static-position epoch
  whose models differ from stated `StaticPositionOptions.Models`.
- A gravitational parameter stated with `PropagationForceModelEarthPhaseA` or
  `PropagationForceModelEarthPhaseB` is refused with `StatusInvalidArgument`.
  It was ignored. This holds for propagation, orbit fits, parameter fits and
  covariance propagation.
- A value that is not zero counts as stated without the switch beside it (a
  `Has...`, `Use...`, `...Enabled` or `...Present` field). It was ignored. The
  switch is needed only for a value that is zero or false. Among others these
  values take effect now without their switch:
  - `Validation` limits such as `MaxPDOP` without `HasMaxPDOP`, `Policy.Validation`
    without `UseValidationOptions`, and `Robust` without `RobustEnabled`. The solve
    refuses a fix outside the limits, or weights the measurements.
  - `NTRIPConfig.Username` and `Password` without `HasCredentials`. The client
    sends the login.
  - The tolerances, `MaxNFEV` and `VelocityWeightS` of `SGP4FitConfig`.
  - `SP3OrbitEventOptions` tolerances, and `Fit` and `Environment` of
    `GapFitOptions` without `UseCustomFit`.
  - `ForceModelComponents`: a degree or a coefficient selects its force.
    `HasTwoBody` is still needed for two-body gravity.
  - Optional fields of records that are written or encoded, such as RTCM, TDM,
    RINEX and SP3 records. `HeightMapsKm` and `RMSMAPsTECU` of `TECGridSamples`
    are read without `HeightPresent` and `RMSPresent`.

  To turn something off, clear the value too. `Equal` of the option types follows
  the same rule.
- A stated value that the chosen mode does not use is refused with
  `StatusInvalidArgument` and the name of its field. It was ignored. The engine's
  default is accepted, and so is a force that the force model has anyway.
  Examples:
  - Klobuchar, NeQuick-G and SBAS ionosphere data and `NequickGArithmeticFast`
    without `Ionosphere`; pressure, temperature, humidity and
    `Models.TroposphereModel` without `Troposphere`; both switches and the data in
    a DGNSS solve. `RINEXSPPOptions` accepts such data, because `HasIonosphere`
    and `HasTroposphere` state there that the correction is off.
  - `NequickGArithmeticFast` where no solve uses NeQuick-G, coefficients of
    another ionosphere model beside an SBAS grid, and weather with
    `TroposphereRTKLIB`.
  - An initial clock without an initial position in a single-epoch solve.
  - `InitialState` in the PPP functions that start themselves, and
    `SPPInitialGuess`, `SPPTroposphere` and `Policy` beside `InitialGuessPosition`.
  - The Moon with `ShadowFunctionConical`, polar motion for the Sun and the Moon in
    `ObserveBody`, and the direction of energy of `LambertBattin` without a
    revolution.
  - `ForceComponents` with a model other than `PropagationForceModelComposite`;
    `PropagationForceModelEarthPhaseA` and `PropagationForceModelEarthPhaseB`
    accept the components that they use.
  - The branch of `RTKWideLaneFixedArcConfig` that is not selected, and priors and
    filter options in static RTK solves.
  - A covariance beside `UseDefaultCovariance`, `UseDefaultPrimaryCovariance` or
    `UseDefaultSecondaryCovariance`.
  - `CN0ScaleM2` with `PseudorangeVarianceElevation`, unless an entry of
    `WeightVector` or `PseudorangeSigmas` has its own `CN0DBHz`.
  - `AmbiguityFilter` stated as false with `RelposAmbiguityOff`.
  - `NTRIPClient.TLSConfig` without `TLS`.
  - `LinearSolve` with `OrbitFitEstimatorNormalizedQR`, unless it is the default.
  - `SP3MergePrecedenceSatelliteArc` without `SP3MergeCombinePrecedence` in
    `MergeSP3`. `BuildSP3MergeInputIdentity` accepts it, so an identity that 4.7.0
    recorded with that pair can be formed again.
- `EpochInputs` and `EpochInputsV3` of `RINEXSPPInputs` leave out the ionosphere
  coefficients of an epoch that was assembled without the ionosphere correction,
  and the weather and the troposphere model of one without the troposphere
  correction. `GalileoNeQuick` reports no coefficients for an epoch without the
  ionosphere correction. The epochs held data that their solve did not use.
- The RTCM builders refuse a stated count that differs from the length of its
  list, and `CNAVURANEDM` refuses a time of ephemeris in a scale other than GPST
  or QZSST.
- Downloads from every source follow the redirect rule of the engine: https only,
  and only to a host that the engine allows for the source. This holds for direct
  downloads and listings too, and `CheckRedirect` of a stated `http.Client` is not
  used. A redirect of an archive to a login page is a `RedirectPolicyError`.
- A field that is left at its zero value in an option type has the engine's
  default, the same value as in the function that returns the defaults. Before,
  the zero was passed on. Examples, new against old for a field left out:
  - `RTKMeasurementModel`, `ObservablesOptions` and `VelocityOptions`: the
    Sagnac correction, and light time in the last two, on; was off.
  - `BodyObserveOptions` and `ObserveOptions`: light time, deflection and
    aberration on; were off.
  - `RINEXSPPOptions`: ionosphere and troposphere on; were off.
  - `Met`: pressure, temperature and humidity all zero have the values of
    `DefaultMet`; were 0.
  - F10.7, its 81-day mean and Ap all zero: 150, 150 and 4; were 0.
  - `SpaceWeatherPolicy`: interpolated and predicted values allowed; were
    refused. `RequireGeomagnetic` on; was off.
  - `EOPConversionOptions`: Bulletin B preferred, predictions and pole rates
    used; an empty value was refused.
  - `ISO8601ParseOptions` and `NMEAParseOptions`: 24:00, a space, ordinal
    dates, lowercase letters and proprietary sentences accepted; were refused.
  - `StalenessPolicy`: 259200 s; was 0 s.
  - `RTKLIBSPPOptions.ElevationMaskRad`: 10 degrees; was 0.
  - `RTKArcUpdateOptions`, `PPPFixedAmbiguityOptions` and
    `RTKFixedOptions.RatioThreshold`: 3; was 0.
  - `GeodesicPolygonOptions`: signed area; was unsigned.
  - `ForceModel` left out of a `DecayConfig` or `TCAPropagatedCovariancePCOptions`
    literal: two-body with J2; was two-body. `DefaultDecayConfig` and
    `DefaultTCAPropagatedCovariancePCOptionsV2` returned two-body with J2 before
    too.
  - `StationTideOptions` without a term: the solid Earth tide; was no tide.
  - `TCAPCOptions` and `TCAPCOptionsV2` without a covariance: the engine's
    covariance of 1 km²; was a zero covariance.
- The zero value of these types is the engine's default. The names are the same
  and their numbers changed, so a number that a program stored has to be
  translated:

  | Constant | New | Old |
  | --- | --- | --- |
  | `OpsModeImproved` | 0 | 1 |
  | `OpsModeAFSPC` | 1 | 0 |
  | `PropagationIntegratorAutomatic` | 0 | 2 |
  | `PropagationIntegratorDP54` | 1 | 0 |
  | `PropagationIntegratorRK4` | 2 | 1 |
  | `PropagationForceModelTwoBody` | 1 | 0 |
  | `PropagationForceModelTwoBodyJ2` | 2 | 1 |
  | `PropagationForceModelComposite` | 3 | 2 |
  | `PropagationForceModelEarthPhaseA` | 4 | 3 |
  | `PropagationForceModelEarthPhaseB` | 5 | 4 |
  | `IONEXMappingSingleLayer` | 0 | 1 |
  | `IONEXMappingDeclared` | 1 | 0 |
  | `EarthShadowWGS84Oblate` | 0 | 1 |
  | `EarthShadowSpherical` | 1 | 0 |
  | `DTEDBilinear` | 0 | 1 |
  | `DTEDNearestPosting` | 1 | 0 |
  | `RelposAmbiguityFixAndHold` | 0 | 3 |
  | `RelposAmbiguityOff` | 1 | 0 |
  | `RelposAmbiguityContinuous` | 2 | 1 |
  | `RelposAmbiguityInstantaneous` | 3 | 2 |
  | `TroposphereSaastamoinenNiell` | 0 | 1 |
  | `TroposphereRTKLIB` | 1 | 0 |
  | `BroadcastSelectionLatestUsable` | 0 | 1 |
  | `BroadcastSelectionRTKLIBNearestReference` | 1 | 0 |
  | `DopplerEarthRotationRangeDerivative` | 0 | 1 |
  | `DopplerEarthRotationRTKLIBResdop` | 1 | 0 |
  | `SBASIonoVarianceDO229` | 0 | 1 |
  | `SBASIonoVarianceRTKLIBAgeScaled` | 1 | 0 |
  | `EcksteinHechlerTermsPublished` | 0 | 1 |
  | `EcksteinHechlerTermsOrekit` | 1 | 0 |
  | `TrustRegionSubproblemMinpackLMPar` | 0 | 1 |
  | `TrustRegionSubproblemSciPy` | 1 | 0 |
  | `TrustRegionSolveOwnedGaussianFirstTie` | 0 | 1 |
  | `TrustRegionSolveNalgebraLU` | 1 | 0 |
  | `PCMethodAlfano2005` | 0 | 2 |
  | `PCMethodFosterEqualArea` | 1 | 0 |
  | `PCMethodFosterNumerical` | 2 | 1 |
  | `RTKCycleSlipSplitArc` | 0 | 2 |
  | `RTKCycleSlipError` | 1 | 0 |
  | `RTKCycleSlipDropSatellite` | 2 | 1 |
  | `PPPPrepCycleSlipPolicySplitArc` | 0 | 2 |
  | `PPPPrepCycleSlipPolicyError` | 1 | 0 |
  | `PPPPrepCycleSlipPolicyDropSatellite` | 2 | 1 |
  | `SP3SpeedBoundOrbitClass` | 0 | 1 |
  | `SP3SpeedBoundNone` | 1 | 0 |
  | `InertialSimulationIncrement` | 0 | 1 |
  | `InertialSimulationRate` | 1 | 0 |

- `RelposAmbiguityMode` is a type of its own. It was an alias of an internal type,
  so the name that `%T` and `reflect` give changes; programs compile as before.
- `ParseTLE`, `ParseTLEWithPolicy`, `ParseTLEFile`, `ParseTLEFileWithPolicy`
  and the TLE functions of the CelesTrak client propagate with
  `OpsModeImproved`; it was `OpsModeAFSPC`. State `OpsModeAFSPC` with
  `ParseTLEWithOpsMode` for the old positions.
- The default integrator of `IntegratorOptions` and of the orbit and parameter
  fits is `PropagationIntegratorAutomatic`; `DefaultOrbitParameterFitOptions`
  returned the number of `PropagationIntegratorDP54`, which a fit ran as the
  automatic choice. `PropagationIntegratorDP54` runs the 5(4) method in a fit
  too.
- Single-epoch, static and reference-station positions always have their
  geodetic coordinate. It was there only with `WithGeodetic`.
- `DefaultGeodesicPolygonOptions`, `DefaultIONEXSlantPolicy` and
  `IONEXSlantPolicyFromCoverage` read the engine's values, which are the values
  they returned before, and panic without the native library.
- The conversion to Eckstein-Hechler mean elements with an empty
  `MeanConversionOptions` uses the engine's tolerance and iteration limit for
  that theory.
- `HTTPAcquirer` makes 3 attempts with a delay of 0.5 s before the second one
  and twice that before the third, and gives up on an answer or a further part
  of the body after 30 s; it made 1 attempt without a time limit. This holds for
  `NewHTTPAcquirer`, for fields left at zero and for the listings of
  `AcquireLatest`, which had a single attempt whatever `Retries` was. HTTP status
  408 and 429 and a body that breaks off lead to another attempt too; before,
  only 5xx and failed requests did. A refused redirect is not repeated. State
  `Retries: 1` and `HasTimeout` for the old behavior.
- `HTTPAcquirer` follows 8 redirects; it followed 7.
- The addresses in `HTTPStatusError`, `RedirectPolicyError`, in transport errors
  and in `AcquisitionProvenance.FinalURL` have no query, user name or password.
- `NTRIPClient` with `Version` 0 repeats its request with revision 1 if the
  caster ends the connection before a complete response or answers with neither
  an NTRIP nor an HTTP status. It asked with revision 2 only; state
  `NTRIPVersionRev2` for that. `NTRIPRequestBytes` and `NewNTRIPMachine` use
  revision 2 as before.
- `ValidateExactProductSet` accepts, for an expected identity without a format
  version, the one available identity that is equal in every other field. Such a
  set was refused, so a product requested from the catalog did not match its own
  download.
- Versions 4.4.0 to 4.6.0 are retracted in `go.mod`. Use 4.7.0 or later.
- The default pass search (`TimeToleranceSeconds` 0 in `FindPasses`, `FindExactPasses`,
  their batch and constellation forms) finds dips below the mask between two
  maxima, or a maximum and an end of the window, and, for satellites of at most
  six revolutions per day at apogee, dips and short passes between two samples.
  Two passes were given as one, and a pass that ended before a second one still open
  at the end of the window was missing: from latitude 0, longitude 0 with a mask of
  10 degrees, the six hours from 2026-12-23 00:00 UTC lacked the pass of COSMOS 2476
  from 1,936 to 14,312 s. This concerns medium, geosynchronous and eccentric orbits;
  all other passes keep their bits. Dips and passes of at most 0.5 s can still be
  missed, and with a positive tolerance those between two samples of its scan.
- With a positive `TimeToleranceSeconds` the same functions give the crest as
  `Culmination` where it lies in the first or last sampling step of a pass. They
  gave the start or the end of the pass, or a lower maximum, mostly for a pass open
  at the start of the window with its crest soon after. A crest within a second of
  an end of the window can still be given about half a second off. All other
  culminations keep their bits.

### Deprecated

- `WithGeodetic` of `SPPConfig`, `StaticPositionOptions` and
  `StaticReferenceStationRinexConfig` has no effect. The parameters
  `withGeodetic` of the batch and RINEX functions apply as before.

## [4.7.0] - 2026-12-22

This release uses sidereon-c v4.7.0 and the Sidereon engine 4.7.0 (`sidereon`
4.7.0, `sidereon-core` 4.7.0 and `trust-region-least-squares` 0.14.0).

### Added

- Add terrain horizon mask computation from DTED directory caches and
  memory-mapped terrain stores (`HorizonStationKind`, `HorizonStation`,
  `HorizonStationFromITRF`, `HorizonStationFromGeodetic`,
  `HorizonStationFromTerrainSurfaceRad`, `HorizonStationFromTerrainSurfaceDeg`,
  `HorizonCoveragePolicy`, `HorizonMaskOptions`, `DefaultHorizonMaskOptions`,
  `HorizonSectorStatus`, `HorizonSector`, `HorizonVerdict`,
  `EngineErrorFamilyHorizonMask`, `HorizonMaskError`, `HorizonMask`,
  `TerrainHorizonFromDTED`, `(*DTEDTerrain).HorizonMask`,
  `TerrainHorizonFromMMap`, `(*MMapTerrain).HorizonMask`, and
  `HorizonMask` sector and verdict methods).
- Add regional geoid grid constructors, reference metadata inspection and
  mutation, frame compatibility checks, and datum-checked queries
  (`GeoidInterpolation`, `GeoidLengthUnit`, `GeoidReferenceField`,
  `GeoidGridRegistration`, `GeoidGridRowOrder`, `GeoidQueryKind`,
  `GeoidReference`, `GeoidGridSpec`, `GeoidQuery`, `GeoidQueryResult`,
  `GeoidGridFromPROJGTX`, `GeoidGridFromNGSBin`, `GeoidGridFromISG`,
  `GeoidGridFromSamples`, `(*GeoidGrid).ReferenceText`,
  `(*GeoidGrid).PrescribedInterpolation`, `(*GeoidGrid).Reference`,
  `(*GeoidGrid).SetReference`, `(*GeoidGrid).CheckFrameCompatibility`,
  `(*GeoidGrid).Query`, `EngineErrorFamilyGeoidLookup`, and
  `GeoidLookupError`).
- Add custom geodesic ellipsoid direct/inverse solvers and geodesic polygon
  perimeter and area computation including holes (`GeodesicEllipsoid`,
  `NewGeodesicEllipsoid`, `(*GeodesicEllipsoid).Direct`,
  `(*GeodesicEllipsoid).Inverse`, `GeodesicPolygonOptions`,
  `DefaultGeodesicPolygonOptions`, `GeodesicPolygonResult`,
  `GeodesicPolygonWithHolesResult`, `GeodesicPolygon`, `NewGeodesicPolygon`,
  `(*GeodesicEllipsoid).NewPolygon`, `(*GeodesicPolygon).AddPoint`,
  `(*GeodesicPolygon).AddEdge`, `(*GeodesicPolygon).Compute`,
  `(*GeodesicPolygon).TestPoint`, `(*GeodesicPolygon).TestEdge`,
  `GeodesicPolygonWithHolesAreaPerimeter`, and
  `(*GeodesicEllipsoid).PolygonWithHolesAreaPerimeter`).
- Add ITRF plate motion models and cross-epoch terrestrial frame transforms
  (`PlateMotionModel`, `PlateRotationPole`, `PlateMotionPoles`,
  `PlateVelocity`, `PlateVelocityENU`, `PlateDisplacement`,
  `PropagatePositionOnPlate`, and `TransformTerrestrialBetweenEpochs`).
- Add extended NMEA message parsing, rewriting, and VTG/GST writers
  (`NMEAParseOptions`, `NMEAGNS`, `NMEAHDT`, `NMEATHS`, `NMEAROT`,
  `NMEAProprietary`, `NMEAMessageBody`, `NMEAMessage`, `NMEAVTGWriteOptions`,
  `NMEAGSTWriteOptions`, `ParseNMEAMessageJSON`, `ParseNMEAMessage`,
  `RewriteNMEAMessage`, `WriteNMEAVTG`, and `WriteNMEAGST`).
- Add GPS SEM and YUMA GNSS almanac parsing, construction, serialization, and
  satellite state propagation (`GNSSAlmanacFormat`, `GNSSAlmanacParseOptions`,
  `GNSSAlmanacRecord`, `GNSSAlmanacState`, `GNSSAlmanac`, `ParseGNSSAlmanac`,
  `NewGNSSAlmanac`, `(*GNSSAlmanac).Records`, `(*GNSSAlmanac).Write`,
  `(*GNSSAlmanac).SatelliteStateAt`, `EngineErrorFamilyGNSSAlmanac`, and
  `GNSSAlmanacError`).
- Add IGS ERP version 2 file parsing, evaluation, JSON/typed record access,
  and IERS 2010 provider conversion (`IGSERPEvalOptions`, `IGSERPValue`,
  `IGSERPCorrelations`, `IGSERPNutationOffset`, `IGSERPRecord`,
  `IGSERPDocument`, `IGSERP`, `ParseIGSERP`, `(*IGSERP).EvaluateAtUTCMJD`,
  `(*IGSERP).RecordsJSON`, `(*IGSERP).Records`,
  `(*IGSERP).ToIERS2010Provider`, `EngineErrorFamilyIGSERP`, and
  `IGSERPError`).
- Add IERS/USNO/IANA Earth-orientation and leap-second file parsing,
  polar-motion provider construction, EOP-backed time-scale conversion, and
  catalog product lookup (`EOPFileFormat`, `EngineErrorFamilyEOPFile`,
  `EOPFileError`, `EOPConversionOptions`, `DefaultEOPConversionOptions`,
  `EOPFile`, `ParseEOPFile`, `(*EOPFile).InfoJSON`, `(*EOPFile).RowJSON`,
  `(*EOPFile).TAIMinusUTCAtMJD`, `(*EOPFile).ToIERS2010Provider`,
  `EOPPolarMotionProvider`, `(*EOPFile).ToPolarMotionProvider`,
  `(*EOPPolarMotionProvider).OrientationAtTDBSeconds`,
  `TimeScalesFromScaleWithEOP`, `EarthOrientationProductInfo`,
  `DataEarthOrientationProductJSON`, and `DataEarthOrientationProduct`).
- Add split-Julian-Date almanac event queries (`AlmanacTimeScale`,
  `AlmanacJDWindow`, `SeasonEventJD`, `MoonPhaseEventJD`, `EclipseEventJD`,
  `AlmanacSeasonsJD`, `AlmanacMoonPhasesJD`, `AlmanacLunarSolarEclipsesJD`,
  and `AlmanacMoonPhaseDegJD`). Without an `SPK` they take only dates within two
  centuries of J2000.0, TT Julian dates 2378495.0 to 2524595.0.
- Add all-pairs TLE catalog conjunction screening (`TCACatalogEntry`,
  `TCACatalogScreeningOptions`, `DefaultTCACatalogScreeningOptions`,
  `TCACatalogHit`, `TCACatalogStageCounts`, `TCACatalogSatelliteError`,
  `TCACatalogScreeningReport`, `ScreenTCACatalog`, and report accessors
  `Hits`, `HitName`, `ErrorsJSON`, `Errors`, and `StageCounts`).
- Add navigation extensions for broadcast selection policy, BeiDou group
  delays and ionosphere-free code combinations, RINEX transmission-time
  inspection, placement-pseudorange SPP, Doppler velocity earth-rotation
  options, and SBAS ionospheric variance models (`BroadcastSelectionPolicy`,
  `BeiDouSPPSignal`, `BroadcastOptions`, `DefaultBroadcastOptions`,
  `(*BroadcastEphemeris).SetOptions`, `BeiDouGroupDelay`,
  `BroadcastBeiDouGroupDelays`,
  `(*BroadcastEphemeris).BeiDouIonosphereFreeCodeAt`,
  `BroadcastTransmissionRecordKind`, `BroadcastTransmissionTime`,
  `(*BroadcastEphemeris).TransmissionTimes`, `RINEXNavFrameTransmissionTimes`,
  `DopplerEarthRotation`, `DopplerVelocityOptions`, `SPPPlacementPseudorange`,
  `SPPPlacementOptions`, `SolveSPPWithPlacementPseudoranges`,
  `SolveSPPWithDopplerVelocityV2`, `SolveBroadcastWithDopplerVelocityV2`,
  `SBASIonoVarianceModel`, `(*SBASIonoGrid).SetVarianceModel`, and
  `(*SBASIonoGrid).SlantVarianceM2WithModel`).
- Add configurable LAMBDA search options and relative-positioning V2 options
  (`MaxLambdaSearchIterations`, `LambdaSearchOptions`,
  `DefaultLambdaSearchOptions`, `LambdaILSWithOptions`, `RelposOptionsV2`,
  `DefaultRelposOptionsV2`, and `NewRTKLIBRelposV2`).
- Add Eckstein–Hechler theory-term selection (`EcksteinHechlerTerms`,
  `EcksteinHechlerTermsOrekit`, `EcksteinHechlerTermsPublished`,
  `EcksteinHechlerMeanElementsWithTerms`,
  `EcksteinHechlerOsculatingElementsWithTerms`,
  `EcksteinHechlerPropagatorFromMeanElementsWithTerms`,
  `NewEcksteinHechlerPropagatorWithTerms`, and
  `(*EcksteinHechlerPropagator).Terms`).
- Add dense linear least-squares (BVLS/NNLS), dense active-set quadratic
  programming, and configurable TRLS solve options (`LinearLeastSquaresKind`,
  `BVLSStatus`, `DenseLinearProblem`, `LinearLeastSquaresOptions`,
  `LinearLeastSquaresSummary`, `LinearLeastSquaresSolution`,
  `DefaultLinearLeastSquaresOptions`, `SolveBVLS`, `NNLSOptions`,
  `DefaultNNLSOptions`, `SolveNNLS`, `DenseQPConstraintKind`,
  `DenseQPConstraint`, `DenseQPConstraintBlock`, `DenseQPProblem`,
  `DenseQPOptions`, `DenseQPSummary`, `DenseQPSolution`,
  `DenseQPStatus`, `(*DenseQPSolution).Status`, `DefaultDenseQPOptions`,
  `SolveDenseQP`, `TrustRegionSubproblem`,
  `DiffStepKind`, `FiniteDiffScaling`, `TRLSSolveOptions`,
  `DefaultTRLSSolveOptions`, `SolveTRLSWithOptions`, and
  `SolveTRLSDropOneWithOptions`).
  `SolveBVLS`, `SolveNNLS` and `SolveDenseQP` return the exact minimizer for the
  given doubles, each number rounded once. Residuals, cost, residual norm,
  objective and multipliers belong to the exact minimizer, not to the rounded
  one. Dependent columns give the minimizer of least norm, and multipliers that
  are not unique have the least norm. A start changes `Iterations` and
  `Factorizations` and not the result, unless `MaxIterations` or the limit of
  work ends the solve. Infeasible, unbounded and nonconvex problems are decided
  exactly. A result beyond the range of binary64, or an exact solve beyond a
  fixed limit of work, returns `StatusSolve` (`numerical_failure`).
  If the constraints of `SolveDenseQP` have no common point, often by rounding
  as with `x = 0.1`, `y = 0.2` and `x + y = 0.3`, all equalities and
  inequalities are relaxed by `DenseQPOptions.Tolerance`, and the solution has
  the status `DenseQPStatusRelaxed`.
  `SolveTRLSWithOptions` and `SolveTRLSDropOneWithOptions` return finite numbers
  only: a final cost beyond the range of binary64 is an error.
- Add optional `ReceiverHeightM *float64` to `IONEXSlantRequest` and
  `IONEXInstantSlantRequest` (nil preserves existing sea-level behavior), and
  expose per-row slant-delay evaluations via `(*IONEX).SlantDelayResults`,
  `IONEXSlantResult`, and `IONEXSlantResultList`.
- Add full-precision satellite pass searches, full-precision instant look
  angles, pass-instant-to-UTC-epoch conversion, and `RTKLIBEpoch` atmospheric
  delays (`ExactSatellitePass`, `ExactPassOptions`, `DefaultExactPassOptions`,
  `LookAngleOptions`, `DefaultLookAngleOptions`, `FleetExactPass`,
  `ExactPassList` (`Count`, `Values`, `ToUTCPasses`, `UT1Degraded`, `Close`),
  `(*TLE).FindExactPasses`, `(*TLE).FindExactPassesValues`,
  `(*TLE).FindExactPassesWithValidity`, `TLEBatchExactPasses`
  (`SatelliteCount`, `PassCount`, `Values`, `ToUTCPasses`, `UT1Degraded`,
  `Close`), `BatchTLEFindExactPasses`, `ConstellationExactPasses` (`Count`,
  `Values`, `ToUTCPasses`, `UT1Degraded`, `ErrorPayload`, `ErrorDetail`,
  `Close`), `(*SatelliteConstellation).ExactPasses`,
  `(*SatelliteConstellation).LookAnglesAtInstants`,
  `(*ConstellationLookAngleArcs).UT1Degraded`, `(*TLE).LookAngleAtInstant`,
  `(*TLE).LookAngleAtInstantWithValidity`, `(*TLE).LookAnglesAtInstants`,
  `(*TLE).LookAnglesAtInstantsWithValidity`, `BatchTLELookAnglesAtInstants`,
  `BatchTLELookAnglesAtInstantsWithValidity`, `PassInstantToUTCEpoch`,
  `TropoMappingModel` (`TropoMappingModelNiell`, `TropoMappingModelVMF1`),
  `TropoMappingOptions`, `DefaultTropoMappingOptions`,
  `TropoMappingFactorsAtRTKLIBEpoch`,
  `TropoMappingFactorsCheckedAtRTKLIBEpoch`, `TropoSlantDelayAtRTKLIBEpoch`,
  `(*IONEX).SlantDelayAtRTKLIBEpoch`, and
  `(*IONEX).SlantDelayWithPolicyAtRTKLIBEpoch`).
- Add TEME-to-GCRS rotation matrix (`FrameTEMEToGCRSMatrix`) and TEME-to-GCRS
  position covariance rotation (`TCATEMEToGCRSPositionCovariance`), and
  document the GCRS covariance frame on `TCAPCOptions`,
  `TCACollisionProbability`, `FindTCAConjunctions`, and
  `ScreenTCAConjunctionsFromTLECatalog`.
- Add split Terrestrial Time scale resolution (`TimeScalesFromTTSplit`,
  `TimeScalesFromTTSplitValidated`), ISO 8601 / RFC 3339 timestamp parsing and
  formatting with byte-offset errors (`ISO8601GuaranteedFractionalDigits`,
  `ISO8601LeapSecondGuaranteedFractionalDigits`,
  `ISO8601MaxFixedFractionalDigits`, `ISO8601DateFormat`, `ISO8601Separator`,
  `ISO8601PrecisionMode`, `ISO8601UTCSuffix`, `ISO8601ParseOptions`,
  `ISO8601FormatOptions`, `ISO8601DateTime`, `DefaultISO8601ParseOptions`,
  `RFC3339ParseOptions`, `FullPrecisionISO8601FormatOptions`,
  `FixedPrecisionISO8601FormatOptions`, `ParseISO8601DateTime`,
  `ParseISO8601TimeScales`, `ParseISO8601Instant`, `(ClockEpoch).ToISO8601`,
  `(ClockEpoch).ToISO8601FullPrecision`, `(ClockEpoch).ToISO8601WithOptions`,
  `EngineErrorFamilyISO8601`, `ISO8601Error`), scale-dependent GPS coordinate
  seconds and days (`GPSEpochJD`, `GPSEpochMJD`, `GPSEpochJDN`,
  `GPSCoordSeconds`, `NewGPSCoordSeconds`, `GPSCoordSecondsFromSeconds`,
  `(GPSCoordSeconds).ToSeconds`, `InstantFromGPSCoordSeconds`,
  `(ClockEpoch).GPSCoordSeconds`, `InstantFromGPSCoordSecondsSplit`,
  `(ClockEpoch).GPSCoordSecondsSplit`, `GPSCoordDays`, `NewGPSCoordDays`,
  `(GPSCoordDays).ToDays`, `InstantFromGPSCoordDays`,
  `(ClockEpoch).GPSCoordDays`), split Modified Julian Dates
  (`ModifiedJulianDateSplit`, `NewModifiedJulianDateSplit`,
  `(ModifiedJulianDateSplit).ToMJD`, `InstantFromModifiedJulianDateSplit`,
  `(ClockEpoch).ModifiedJulianDateSplit`), and CCSDS 301.0-B-4 CDS and CUC
  binary time-code codecs (`CCSDSEpochMJD`, `CCSDSEpochJD`,
  `CCSDSAgency1950EpochMJD`, `CCSDSCDSEpochKind`, `CCSDSCDSDayWidth`,
  `CCSDSCDSSubmillisResolution`, `CCSDSCDSEpoch`, `CCSDSCDSPField`,
  `CCSDSCDSTime`, `CCSDSCDSDecodeOptions`, `DefaultCCSDSCDSDecodeOptions`,
  `CCSDSCDSPFieldFromByte`, `(CCSDSCDSPField).ToByte`, `DecodeCCSDSCDS`,
  `EncodeCCSDSCDS`, `InstantFromCCSDSCDS`, `(ClockEpoch).ToCCSDSCDS`,
  `CCSDSCUCEpochKind`, `CCSDSCUCEpoch`, `CCSDSCUCPField`, `CCSDSCUCTime`,
  `CCSDSCUCDecodeOptions`, `DefaultCCSDSCUCDecodeOptions`,
  `CCSDSCUCPFieldFromBytes`, `(CCSDSCUCPField).ToBytes`, `DecodeCCSDSCUC`,
  `EncodeCCSDSCUC`, `InstantFromCCSDSCUC`, `(ClockEpoch).ToCCSDSCUC`,
  `EngineErrorFamilyCCSDSTime`, `CCSDSTimeError`).
- Add polymorphic and media-corrected batch observable prediction
  (`ObservableIonosphereKind`, `MediaPredictOptions`,
  `DefaultMediaPredictOptions`, `AppliedMediaCorrections`,
  `MediaPredictedObservables`, `PredictedObservableRow`,
  `MediaPredictedObservableRow`, `(*SP3).PredictObservablesBatchWithMedia`,
  `(*BroadcastEphemeris).PredictObservablesBatchWithMedia`,
  `(EphemerisSourceRef).PredictObservablesBatch`,
  `(EphemerisSourceRef).PredictObservablesBatchWithMedia`) and direct DTED
  memory-mappable terrain-store builders (`MMapTerrainFromDTEDTileList`,
  `MMapTerrainFromDTEDTree`).
- Add non-Earth body-fixed frames from the engine's `astro::body_frames`:
  frame-tagged positions and states (`BodyFixedFrameKind`, `BodyFixedFrame`,
  `IAUBodyFixedFrame`, `MoonPABodyFixedFrame`, `MoonMEBodyFixedFrame`,
  `PCKBodyFixedFrame`, `(BodyFixedFrame).CenterBodyID`, `BodyFixedPositionKm`,
  `NewBodyFixedPositionKm`, `BodyFixedStateKm`, `NewBodyFixedStateKm`,
  `BodyInertialPositionKm`, `NewBodyInertialPositionKm`,
  `BodyInertialStateKm`, `NewBodyInertialStateKm`); IAU WGCCRE 2015
  orientation models for 61 bodies (`IAUBody` and its 61 constants,
  `IAUBodyCount`, `IAUBodies`, `IAUBodyFromNAIFID`, `(IAUBody).Info`,
  `IAUBodyInfo`, `IAUOrientationAngles`, `IAUOrientationAnglesAt`,
  `IAUOrientation`, `IAUOrientationByNAIFID`); orientations with their rate
  (`BodyOrientation`, `BodyOrientationInfo`, `(*BodyOrientation).Info`,
  `StateTransform6x6`, `AngularVelocityICRFRadS`, `AngularVelocityFixedRadS`,
  `BodyFixedToICRFPosition`, `BodyFixedToICRFState`, `ICRFToBodyFixedPosition`,
  `ICRFToBodyFixedState`, `Close`); NAIF binary PCK kernels of segment types 2,
  3, and 20 (`ParseBinaryPCK`, `LoadBinaryPCK`, `BinaryPCK`,
  `(*BinaryPCK).FileRecord`, `Segments`, `RawTransform`,
  `TransformFromInertialFrame`, `Orientation`, `Close`, `DAFByteOrder`,
  `DAFFileRecord`, `PCKSegmentDescriptor`, `PCKTransform`,
  `NewBinaryPCKKernels`, `BinaryPCKKernels`, `(*BinaryPCKKernels).Push`,
  `PushBytes`, `Load`, `Len`, `RawTransform`, `TransformFromInertialFrame`,
  `Orientation`, `Close`); lunar Principal-Axis and Mean-Earth frames for DE421
  and DE440 (`NAIFMoonID`, `MoonMeanRadiusKm`, `MoonPADE421FrameID`,
  `MoonMEDE421FrameID`, `MoonPADE440FrameID`, `MoonMEDE440ME421FrameID`,
  `MoonFrameSeries`, `MoonFrameSeriesInfo`, `(MoonFrameSeries).Info`,
  `MoonPAToMEMatrix`, `MoonMEToPAMatrix`, `MoonPAToMEPosition`,
  `MoonMEToPAPosition`, `MoonPAToMEState`, `MoonMEToPAState`,
  `MoonPAToMEOrientation`, `MoonMEToPAOrientation`, `MoonPAOrientationFromPCK`,
  `MoonMEOrientationFromPCK`, `MoonPAOrientationFromKernels`,
  `MoonMEOrientationFromKernels`); ellipsoids (`BodyEllipsoid`,
  `BodyEllipsoidSphere`, `BodyEllipsoidOblate`, `BodyEllipsoidTriaxial`,
  `BodyEllipsoidFromFlattening`, `BodyEllipsoidFromIAUBody`,
  `(BodyEllipsoid).Flattening`, `IsBiaxial`, `NearestPoint`,
  `SurfaceIntercept`, `SurfaceNormal`, `SurfacePointAtDirection`);
  planetocentric and planetographic coordinates with the longitude sense
  (`PlanetocentricPosition`, `PlanetocentricFromRadians`,
  `PlanetocentricFromDegrees`, `(PlanetocentricPosition).Degrees`,
  `PlanetocentricToBodyFixed`, `BodyFixedToPlanetocentric`,
  `PlanetocentricSurfaceToBodyFixed`, `PositiveLongitudeSense`,
  `PositiveLongitudeSenseForIAUBody`, `(PositiveLongitudeSense).Sign`,
  `PlanetographicPosition`, `PlanetographicFromRadians`,
  `PlanetographicFromDegrees`, `(PlanetographicPosition).Degrees`,
  `PlanetographicToBodyFixed`, `BodyFixedToPlanetographic`); sub-observer
  points and illumination angles (`SubPointMethod`, `SubPointResult`,
  `SubObserverPointOnBody`, `IlluminationAngles`, `SurfaceIlluminationAngles`);
  and surface observers with light time, solar deflection, stellar aberration,
  and the observer speed limit (`BodySurfaceObserver`,
  `BodySurfaceObserverFromBodyFixed`, `BodySurfaceObserverFromPlanetocentric`,
  `BodySurfaceObserverFromPlanetographic`, `(BodySurfaceObserver).Position`,
  `SurfaceNormal`, `LocalENUBasis`, `LookAngleFromBodyFixed`, `LocalENUBasis`
  type, `BodySurfaceLookAngle`, `BodyObserveOptions`, `DefaultBodyObserveOptions`,
  `GeometricBodyObserveOptions`, `AstrometricBodyObserveOptions`,
  `BodySurfaceObservation`, `BodySurfaceDirectStates`,
  `ObserveFromBodySurfaceSPK`, `ObserveFromBodySurfaceSPKKernels`,
  `ObserveFromBodySurfaceBarycentricState`, `ObserveFromBodySurfaceDirect`).
  Errors arrive in the families `EngineErrorFamilyBodyFrame`,
  `EngineErrorFamilyPCK`, and `EngineErrorFamilyBodyObserve` as
  `BodyFrameError`, `PCKError`, and `BodyObserveError`;
  `(*BodyObserveError).SpeedLimit` returns the composed observer speed and the
  limit.
- Add RINEX 4 BeiDou CNAV-1/2/3 and NavIC L1 ephemerides
  (`ModernNavMessage`, `ModernNavMessageFromRINEX`,
  `(ModernNavMessage).RINEXToken`, `BeiDouSatelliteType`,
  `BeiDouSatelliteTypeFromCode`, `(BeiDouSatelliteType).ReferenceAxisM`,
  `ModernNavParametersKind`, `NavEpoch`, `BeiDouCNAVFields`,
  `DefaultBeiDouCNAVFields`, `NavICL1Fields`, `DefaultNavICL1Fields`,
  `ModernBroadcastRecord`, `ModernBroadcastEvaluation`,
  `ModernBroadcastRecordFromRINEX`, `ParseRINEXNavModernRecords`,
  `EncodeRINEXNavV4Modern`, `(ModernBroadcastRecord).Validate`, `ToRINEX`,
  `BeiDouCodeDelayS`, `BeiDouIonosphereFreeDelayS`, `NavICL1CodeDelayS`,
  `NavICL5CodeDelayS`, `Issue`, `ValidityLimitS`, `IsUsable`, `DeltaAM`,
  `TransmissionTimeSOW`, `Evaluate`), their broadcast stores
  (`BroadcastEphemerisFromModernRecords`,
  `(*BroadcastEphemeris).ExtendModernRecords`, `ModernRecordCount`,
  `ModernRecords`, `SelectModernRecordAt`, `SelectModernByIssueAt`), the
  checked legacy BeiDou delay (`(BroadcastGroupDelays).TryBeiDouCodeDelayM`),
  the B1C, B2a, and B2b BeiDou codes (`BeiDouSPPSignalB1CData`,
  `BeiDouSPPSignalB1CPilot`, `BeiDouSPPSignalB2AData`,
  `BeiDouSPPSignalB2APilot`, `BeiDouSPPSignalB2BI`), the navigation-message
  preference values (`NavMessagePreferLegacy`, `NavMessagePreferModern`), and
  the error family `EngineErrorFamilyRINEXNav` with `RINEXNavError`.
- Add `SolveDGNSSPositionV2`, a DGNSS solve from `SPPInputsV2` whose robust
  loss, pseudorange code, and GLONASS channels reach the engine. The DGNSS
  solve applies no atmospheric correction and takes no solve policy, so
  `Base.Ionosphere`, `Base.Troposphere`, `BeidouKlobucharEnabled`, coarse
  search, a validation limit that differs from `SPPInputsV2Init`'s, and
  non-zero `Models` return `StatusInvalidArgument` with the name of the field.
- Add `SPPConfig.PseudorangeCode`, which states whether the pseudoranges are
  single-frequency code (the zero value, as before) or ionosphere-free code.
  It reaches every solve that takes an `SPPConfig`, directly or as
  `SPPInputsV2.Base`, including `SolveSPP`, `SolveSPPV2`, `SolveBroadcast`,
  `SolveFDE`, `SolveDGNSSPosition`, and `SolveDGNSSPositionV2`, and
  `(*RINEXSPPInputs).EpochInputs` returns the code of the assembled epoch. In
  `SPPInputsV3`, `Base.Base.PseudorangeCode` applies when `PseudorangeCode` is
  single-frequency, and two different non-zero codes return
  `StatusInvalidArgument`.
- Add `EmissionMediaOptions.IONEX`, `IONEXPolicyEnabled`, and `IONEXPolicy`,
  which apply an IONEX slant delay, with or without a slant policy, to
  `(*SP3).EmissionMediaBatch` and `(*BroadcastEphemeris).EmissionMediaBatch`,
  plus V2 model fields (`TropoMappingModel`, `TropoVMF1Ah`, `TropoVMF1Aw`,
  `IonosphereKind`, `KlobucharAlpha`, `KlobucharBeta`, `GalileoNeQuickAI0`,
  `GalileoNeQuickAI1`, `GalileoNeQuickAI2`) supporting VMF1 troposphere
  mapping, broadcast Klobuchar, Galileo NeQuick-G, and IONEX policies.
- Add single-query receiver-height IONEX slant delay methods
  (`(*IONEX).SlantDelayAtHeight`, `(*IONEX).SlantDelayWithPolicyAtHeight`,
  `(*IONEX).SlantDelayWithSlantPolicyAtHeight`,
  `(*IONEX).SlantDelayAtInstantAtHeight`, and
  `(*IONEX).SlantDelayAtInstantWithPolicyAtHeight`).
- Add altitude-scaled zenith wet delay and split-Julian-date VMF1 troposphere
  calls (`TropoZenithModel`, `TropoZenithSaastamoinen`,
  `TropoZenithZWDAltitudeScaled`, `ZWDProfile`, `TropoZenithOptions`,
  `ZWDSlantOptions`, `DefaultZWDProfile`, `DefaultTropoZenithOptions`,
  `DefaultZWDSlantOptions`, `TropoZenithDelayWithOptions`,
  `ZWDZenithWetDelay`, `TropoZWDDelayXYZ`, `TropoMappingFactorsWithOptions`,
  and `TropoMappingFactorsCheckedWithOptions`).
- Add V3 SPP, DGNSS, Doppler-velocity, and static-position solves carrying
  complete `SPPInputsV3` options (`SolveSPPBatchSerialV3`,
  `SolveSPPBatchParallelV3`, `SolveSPPV3AtExactEpoch`,
  `SolveSPPWithDopplerVelocityV3`, `SolveBroadcastWithDopplerVelocityV3`,
  `SolveDGNSSPositionV3`, `StaticPositionEpochV3`,
  `StaticPositionEpochV3Init`, `SolveStaticPositionSP3V3`, and
  `SolveStaticPositionBroadcastV3`).
- Add V3 RINEX and V2 RTCM MSM SPP assembly and solve functions with
  per-constellation signal-priority overrides and satellite allow-lists
  (`SignalPolicyEntry`, `RINEXSPPOptionsV3`, `RINEXSPPOptionsV3Init`,
  `SPPInputsFromRINEXObsV3`, `SolveSPPFromRINEXObsV3`,
  `SPPInputsFromRINEXObsWithSourceV3`, `SolveSPPFromRINEXObsWithSourceV3`,
  and `SPPInputsFromRTCMMSMV2`).
- Add V2 TCA collision-probability options with independent per-side default
  covariances and RTN acceleration process noise for covariance transport
  (`TCAPCOptionsV2`, `DefaultTCAPCOptionsV2`, `TCACollisionProbabilityV2`,
  `FindTCAConjunctionsV2`, `ScreenTCAConjunctionsFromTLECatalogV2`,
  `DefaultTCAPropagatedCovariancePCOptionsV2`, and
  `TCAPropagatedCovariancePCOptions.ProcessNoise`).
- Add `OrbitFitOptionsV2.GeometryThresholds`, `OrbitFitOptionsV3Defaults`,
  and `OrbitFitOptionsV3TrustRegion` routing all V2 precise-orbit fit calls
  through the V3 geometry-threshold entry points when `GeometryThresholds` is
  non-nil. `SP3OrbitEvents` applies a non-nil
  `GapFitOptions.Fit.GeometryThresholds` to the custom gap fit when
  `EnableGapFit` and `GapFit.UseCustomFit` are true, and refuses thresholds
  that are not finite and positive with `StatusInvalidArgument`, as
  `FitSP3PreciseOrbitV2` does. The thresholds set the geometry-quality tier
  of each gap fit; the arc-fit test reads only the fit's RMS residual, so the
  event report is the same as with the default thresholds.
- Add `SolveSPPBatchV3Serial`, a serial SPP batch in which each epoch's
  `SPPInputsV3` (Galileo NeQuick-G coefficients, SBAS ionospheric grid,
  QZSS clock and troposphere models, `Base.Base.WithGeodetic`, and
  `Base.Policy`) applies to that epoch alone.
- Add `(*RINEXSPPInputs).EpochInputsV3`, returning an assembled RINEX epoch
  as `SPPInputsV3` with its Galileo NeQuick-G coefficients and the QZSS clock
  and troposphere model of the assembly options, which `EpochInputs` leaves
  out.
- Add the remaining `FusionFilterConfig` fields (`IMUModel`, `IMUToBodyDCM`,
  `Mechanization`, `LooseLeverArmBodyM`, `LooseFixStatusWeighting`,
  `LoosePredictionAdaptation`, `LooseStationaryUpdates`, `LooseNonHolonomic`,
  `TightLeverArmBodyM`, and `UKFTransform` with supporting types
  `FusionConingCorrection`, `FusionConingCorrectionOff`, `FusionIMUModel`,
  `FusionMechanizationConfig`, `FusionFixStatusWeighting`,
  `FusionYangPredictionAdaptiveFactor`, `FusionStationaryDetectorConfig`,
  `FusionStationaryUpdateConfig`, `FusionNonHolonomicConstraintConfig`, and
  `FusionUKFTransform`) and `SP3MergeOptions.VerifyContinuity`.
- Add policy-attached space-weather table handles and explicit policy routes
  for drag, decay, and orbit parameter fitting (`(*SpaceWeatherTable).WithPolicy`,
  `(*SpaceWeatherTable).Policy`, `NewSourcedDragForceWithPolicy`,
  `EstimateDecayWithSpaceWeatherTableAndPolicy`, and
  `EstimateDecayWithSourcePolicyAndContext`).
- Add a choice of the NeQuick-G arithmetic (`NequickGArithmetic`:
  `NequickGArithmeticExact`, the default, and `NequickGArithmeticFast`) to the
  direct calls (`NequickGStecTecuWithArithmetic`,
  `NequickGDelayMWithArithmetic`) and to every solve that can evaluate
  NeQuick-G: single point (`SolveSPPV3WithNequickGArithmetic`,
  `SolveSPPV3AtExactEpochWithNequickGArithmetic`,
  `SolveSPPWithPlacementPseudorangesWithNequickGArithmetic`), batch
  (`SolveSPPBatchSerialV3WithNequickGArithmetic`,
  `SolveSPPBatchParallelV3WithNequickGArithmetic`,
  `SolveSPPBatchV3SerialWithNequickGArithmetic`), Doppler
  (`SolveSPPWithDopplerVelocityV3WithNequickGArithmetic`,
  `SolveBroadcastWithDopplerVelocityV3WithNequickGArithmetic`), fault exclusion
  (`SolveFDEV2WithNequickGArithmetic`,
  `SolveFDEBroadcastV2WithNequickGArithmetic`,
  `SolveFDEWithSourceWithNequickGArithmetic`,
  `SolveRobustFDEV2WithNequickGArithmetic`,
  `SolveRobustFDEBroadcastV2WithNequickGArithmetic`,
  `SolveRobustFDEWithSourceWithNequickGArithmetic`), static
  (`SolveStaticPositionSP3V3WithNequickGArithmetic`,
  `SolveStaticPositionBroadcastV3WithNequickGArithmetic`), and RINEX or RTCM
  (`SolveSPPFromRINEXObsV2WithNequickGArithmetic`,
  `SolveSPPFromRINEXObsV3WithNequickGArithmetic`,
  `SolveSPPFromRINEXObsWithSourceV2WithNequickGArithmetic`,
  `SolveSPPFromRINEXObsWithSourceV3WithNequickGArithmetic`,
  `(*RINEXSPPInputs).SolveWithNequickGArithmetic`). An unknown value returns
  `StatusInvalidArgument`. Assembled RINEX and RTCM inputs do not carry the
  choice; without it in the solve, the solve is exact. Fast takes about a fifth
  of the time. Its largest error found in a million random rays from the ground
  to navigation satellites is about `2e-12` relative and `3e-11` TECU; rare
  special rays have larger errors, up to `7e-3` relative and `0.5` TECU. These
  are not bounds.

### Changed

- Engine changes reach these calls that existed in 4.6.0:
  - `LoadSPK`, `(*SPK).State`, `(*SPK).StateInFrame`, and the calls that read
    an `SPK` (`ObserveBody`, `ObserveSPKBody`, `AlmanacSeasons`,
    `AlmanacMoonPhases`, `AlmanacPlanetaryEvents`, `AlmanacEclipses`,
    `AlmanacMeridianTransits`, `AlmanacSeasonsJD`, `AlmanacMoonPhasesJD`,
    `AlmanacLunarSolarEclipsesJD`, `AlmanacMoonPhaseDegJD`) read big-endian (`BIG-IEEE`) DAF/SPK files and evaluate SPK segment types 1, 5,
    8, 9, 12, 13, 14, 15, 17, 18 (subtypes 0 and 1), and 19 (subtypes 0, 1,
    and 2), where they returned the `unsupported_binary_format` or
    `unsupported_state_segment_type` SPK error.
  - SPK Type 21 segments return the correctly rounded finite state when
    binary64 intermediates overflow, where they returned an error; every state
    returned before keeps its bits.
  - `ParseBroadcastEphemeris` and `LoadBroadcastEphemeris` decode and keep
    RINEX 4 BeiDou CNAV-1/2/3 and NavIC L1 records. Legacy D1/D2 and NavIC
    LNAV records stay the default under `NavMessagePreferLegacy` with legacy
    BeiDou codes. `SetNavMessagePreference(NavMessagePreferModern)` or a modern
    BeiDou code in `SetOptions` now evaluates the modern records in broadcast
    state queries, observables, `BeiDouIonosphereFreeCodeAt`,
    `SolveBroadcast`, the RTKLIB solves, static broadcast positioning, and SBAS,
    SSR, and tight-fusion broadcast sources.
  - A missing code group delay is a typed error instead of a NaN or an
    omitted delay: `RINEXNavError` of kind `missing_broadcast_group_delay`
    (including from `BroadcastBeiDouGroupDelays` and broadcast and SSR sources,
    with `StatusInvalidArgument`), an SPP error of kind `invalid_input` with
    kind `missing`, or an RTKLIB SPP error of kind `missing_group_delay`
    (`StatusInvalidArgument`).
  - Broadcast, SBAS and SSR sources measure a transmission time that lies more
    than a week from the reference epoch of the selected record by the full
    time difference, with one week crossover. 4.6.0 reduced times in seconds to
    the week. The clock polynomial is therefore extrapolated over whole weeks,
    and a satellite whose position or clock is then not finite has no state.
    Times within a week keep their bits.

- TLE assumed-decimal decoding for `B*` and the second mean-motion derivative
  scales by `libm::pow(10.0, exp)` instead of integer powers, shifting
  exponent `-5` by one ULP and changing decoded values and dependent SGP4
  propagations at that exponent (`ParseTLE`, `ParseTLEWithOpsMode`,
  `ParseTLEWithPolicy`, `ParseTLEWithOpsModeAndPolicy`, `ParseTLEFile*`,
  `(*OMM).ToElementSet`, `NewSGP4SatelliteFromOMM`).
- SGP4 element-set bridges and constructors refuse non-SGP4 `ephemeris_type`
  values outside blank, `0`, or `2` (including type `4`, SGP4-XP) with a typed
  error (`ParseTLE*`, `ParseTLEFile*`, `OMMFromTLE`, `(*OMM).ToElementSet`,
  `NewSGP4SatelliteFromOMM`, and TLE propagation, pass, look-angle, and TCA
  screening calls). TLE and OMM parsing and serialization continue to preserve
  any ephemeris type.
- Post-decay SGP4 rebound states are detected directly from the secular
  semi-major-axis polynomial in `(*TLE).PropagateWithDecayLatch`, pass
  finders, look-angle and visibility helpers, coverage, and TCA screening,
  returning a decay error rather than a quadratic-rebound position. Plain
  `(*TLE).Propagate` retains Vallado's reference bits unchanged.
- Multi-GNSS ionosphere-free broadcast SPP positions, clocks, residuals,
  covariances, and validation statistics, dependent static solutions and PPP
  auto-initialization, and differential code corrections account for the
  BeiDou B3I broadcast clock datum. Precise SP3 clocks with broadcast context
  retain their product clock datum unless falling back to broadcast; SBAS and
  SSR differential code corrections use the configured BeiDou carrier and
  IOD-matched group delay; BeiDou source transcripts include the code delay
  and carrier (which can change scenario determinism fingerprints); and
  exact-epoch BeiDou broadcast record selection applies the 14 s GPST/BDT
  offset when comparing `toe` distances.
- LAMBDA's default search budget increases from 10,000 to 1,000,000 iterations
  (`LambdaILS`, `RTKLIBRelpos`), allowing larger ambiguity sets to fix where
  the previous cap remained float.
- `RTKLIBMaxSat` increases from 204 to 221 to include BeiDou PRNs 47 through
  63 at the end of the satellite numbering table; `RTKLIBRelpos` covariance
  row stride increases accordingly from 207 to 224 while existing satellite
  numbers and state estimates remain unchanged. `RTKLIBRelpos` also masks
  caller-supplied `RelposObservation.LLI` flags to the standard RINEX/RTCM
  `0x03` loss-of-lock bits on ingestion and cycle-slip detection.
- Gravitational light deflection inside a deflecting body's apparent disc in
  `ObserveBody`, `ObserveSPKBody`, and `Almanac*` apparent-place reductions
  follows ERFA 2.0.1 `eraLdsun`/`eraLd` inside the ERFA limiter cone instead
  of diverging near the centre; values outside the limiter remain unchanged.
- Pre-1972 `TimeScalesFromUTC` evaluations keep rubber-second `TAI - UTC`
  offsets separate from the Julian-day second count and evaluate `:60` labels
  at day fraction `1.0` so pre-1972 UTC labels remain strictly ordered.
  EOP-backed constructors (`TimeScalesFromScaleWithEOP`,
  `(*EOPFile).ToIERS2010Provider`, `(*EOPFile).ToPolarMotionProvider`) extend
  UT1 coverage into 1960–1971 when paired with a standard post-1972
  leap-second table starting at MJD 41317.
- RINEX 3/4 `.9999E+09` unknown transmission-time sentinels on Keplerian,
  GLONASS, and SBAS navigation records are treated as unknown during broadcast
  selection and `(satellite, toe, issue)` deduplication while retaining the
  stated value for inspection and writing; GLONASS and SBAS broadcast
  selectors reject non-finite query epochs.
- Fault detection and exclusion (`SolveFDE`, `SolveFDEBroadcast`, `SolveFDEV2`,
  `SolveFDEBroadcastV2`, `SolveFDEWithSource`, and `SolveRobustFDE*`) admits
  `degenerate_geometry_gdop` failures to the leave-one-out exclusion search.
- Multi-satellite orbit determination (`FitSP3PreciseOrbits`,
  `FitSP3PreciseOrbitsWithValidity`, `FitSP3ECEFPreciseOrbits*`,
  `FitPreciseEphemerisSampleOrbits*`, and
  `FitPreciseEphemerisStateSampleOrbits*`) deduplicates and orders requested
  satellite IDs before fitting so duplicate entries do not double-count
  residuals and constellation statistics do not depend on input order.
- Built-in and existing geoid constructors (`GeoidGridFromEGM96DAC`,
  `GeoidGridFromPROJEGM96GTX`, `GeoidGridFromEGM2008Raster`, and
  `GeoidGridFromEGM2008RasterWindow`) automatically attach their
  `GeoidReference` datum metadata (EGM96, EGM2008, or WGS 84).
- `AllowedHosts` adds the four IERS, USNO, and IANA hosts for Earth-orientation
  and leap-second data products (`datacenter.iers.org`, `hpiers.obspm.fr`,
  `maia.usno.navy.mil`, and `data.iana.org`).
- Partial eclipse lighting and shadow fractions and solar radiation pressure
  accelerations use the engine's cancellation-free apparent-disc overlap
  calculation.
- `RAIM` and `RAIMForSolution` use the chi-square survival-function inverse
  (`chi2_isf`) for the global threshold, accepting upper-tail false-alarm
  probabilities down to the smallest positive binary64 value and potentially
  shifting the default threshold by up to one ULP.
- `DGNSSPseudorangeCorrections` and `SolveDGNSSPosition` refuse duplicate base
  observations whose satellite tokens resolve to the same satellite (including
  distinct spellings such as `"G05"` and `"G5"`) in any order with
  `StatusInvalidArgument` and `EngineErrorFamilyDgnss`
  (`kind = "invalid_input"`, `field = "base_observations"`,
  `reason = "duplicate satellite observation"`) instead of keeping the last
  entry.
- Broadcast FDE (`SolveFDEBroadcast`, `SolveFDEBroadcastV2`,
  `SolveRobustFDEBroadcast`, `SolveRobustFDEBroadcastV2`, and
  `SolveFDEWithSource` / `SolveRobustFDEWithSource` on broadcast sources)
  places broadcast satellites and selects broadcast records at `TRxJ2000S`
  rather than shifting placement to `TRxSecondOfDayS`, matching
  `SolveBroadcast` and `SolveSPPWithPlacementPseudoranges`; broadcast SPP and
  FDE retain `TRxSecondOfDayS`'s finer sub-second fraction when consistent with
  `TRxJ2000S`.
- Pre-1972 `TimeScalesFromUTC` and `TimeScalesFromScaleWithEOP` evaluations
  keep rubber-second `TAI - UTC` offsets separate from the Julian-day second
  count (removing up to `2^-15 s` of TT rounding error relative to ERFA 2.0.1),
  evaluate pre-1972 `:60` labels at day fraction `1.0`, evaluate pre-1972
  TAI-to-UTC lookups on split dates (eliminating +50 ms and +100 ms TT jumps
  near the 1961-08-01 and 1968-02-01 negative UTC steps), and accept valid year
  `0000` labels in TAI, TT, and TDB.
- `(*IONEX).SlantDelayAtInstant`, `(*IONEX).SlantDelayAtInstantWithPolicy`, and
  the instant-batch IONEX delay calls convert fractional-second
  split-Julian-date instants through exact split seconds rather than collapsing
  through a single binary64 J2000 second.
- `SPPInputsFromRINEXObs`, `SPPInputsFromRINEXObsV2`,
  `SPPInputsFromRINEXObsWithSource`, and `SPPInputsFromRINEXObsWithSourceV2`
  roll converted receive-time civil labels whose exact second rounds up to
  `60.0` onto the start of the next minute instead of failing with
  `undefined_receive_time`, and `SPPInputsFromRTCMMSM` falls back to the next
  preferred signal code on a satellite when a higher-priority cell carries an
  invalid or missing pseudorange.
- `SolveDGNSSPosition` returns `StatusInvalidArgument` for non-zero
  `SPPConfig.Models`, and for an `SPPConfig.Validation` whose limits differ
  from `SPPInputsV2Init`'s `Policy.Validation`; it accepted both and solved
  without them, because the DGNSS solve has no model options and no solve
  policy. An enabled `HasMaxGDOP` keeps its earlier refusal.
- `SolveDGNSSPosition` rejects solutions whose doubled differential covariance
  or baseline vector overflows binary64 and computes baseline length via nested
  `hypot` when the squared norm is not normal; positioning residual RMS
  calculations scale non-normal squared sums so small nonzero residuals do not
  underflow to `0.0`.
- `SmoothCode` evaluates phase differences in exact rational arithmetic when
  either endpoint overflows binary64, recovering finite Hatch-smoothed code for
  finite phase changes; `ClosedFormInitialGuess`, `LocateSource`, and
  `LocateSourceWith` scale non-normal ToA/TDOA residual sums and opposite-sign
  extreme travel times to avoid overflow or SSE underflow.
- `SPPInputsV2Init` and `SPPInputsV3Init` initialize `DayOfYear` to `1.0` and
  surface meteorology to `1013.25` hPa, `288.15` K, and `0.5` relative
  humidity, matching the engine defaults rather than zero.
- `SolveSPPWithPlacementPseudoranges` refuses duplicate satellite entries with
  `StatusInvalidArgument` instead of keeping the first row.
- **Protection levels could be too small.** With several constellations, or
  with very uneven fault probabilities, `RunARAIM`, `ARAIMWithAlgorithm`, and
  `ARAIMDetailed` (`ARAIMAlgorithmConservative` and
  `ARAIMAlgorithmMAASTAutomatic`) left out fault modes that EU-US Working Group
  C Reference ADD v3.1 keeps, leaving integrity risk up to 3 % above the
  allocation and vertical levels up to 2 m (horizontal up to 0.3 m) too small;
  those modes are now kept, and other measured cases tighten by up to 0.05 m.
  `EMTM` changes by up to 0.2 m, `PUnmonitored` counts modes excluded in the
  second pass, equal-prior ties no longer depend on satellite row order
  (shifting `ARAIMAlgorithmAddFirstPass` levels by less than 0.0001 m), and
  zero `PFAVertical` or `PFAHorizontal` on an active axis is accepted when no
  fault modes are monitored. `RunARAIM`, `ARAIMWithAlgorithm`, and
  `ARAIMDetailed` now refuse out-of-range sigmas (`[1e-30, 1e30]` m and geometry
  sigma ratios `<= 1e15`), nominal biases (`[0, 1e30]` m), tiny nonzero
  probabilities (`< 1e-100`), or allocations with both `PHMIVertical` and
  `PHMIHorizontal` zero with `StatusInvalidArgument` and
  `EngineErrorFamilyAraim` (`invalid_ism` or `invalid_allocation`);
  `ReliabilityFromARAIM` enforces only the `[1e-30, 1e30]` m resolved effective
  range-sigma bounds (`EffectiveAccuracyM <= EffectiveIntegrityM`) and positive
  finite row elevations (`invalid_ism`).
- **ARAIM results are exact for the given doubles and rounded once.** With
  `ARAIMAlgorithmConservative` and `ARAIMAlgorithmMAASTAutomatic`, `VPLM` is the
  smallest double at which the integrity equation holds, and `HPLM` is the exact
  root of the sum of squares of both horizontal levels, rounded up. The levels
  of `ARAIMAlgorithmAddFirstPass` and all other numbers are rounded to the
  nearest double. Budgets that the unmonitored probability or the fault priors
  almost use up keep full accuracy; their levels could be too small. Fault
  priors may take exactly a target, or leave far less of it than a double can
  show; a level that exists is found then too. Two different numbers of the
  geometry count as equal by chance once in about `2^186`. Two jumps of the risk
  whose separations and biases both differ, or the risk and its target, count as
  equal if they agree to 3000 bits.
- One ARAIM solution takes about as long as in 4.6.0 for ordinary inputs: tens
  of microseconds for ten satellites, a few milliseconds for several hundred
  fault modes. Levels that lie exactly at the jump of a fault mode, jumps that
  nearly agree, and satellites placed symmetrically take longer: up to about
  50 ms with a few fault modes, and up to 0.5 s if line-of-sight components or
  nominal biases are below `1e-120` but not zero. 4,300 fault modes of a
  symmetric sky take about 75 ms (27 ms in 4.6.0), and 4,900 with very uneven
  sigmas 130 ms (34 ms). 150,000 fault modes take about 1 s and 0.1 GB; lists of
  millions of fault modes take up to 4 kB for each. A list that no memory can be
  reserved for returns `StatusSolve` with `EngineErrorFamilyAraim`
  (`numerical_failure`); a system that promises more memory than it has can
  still end the process.
- ARAIM has one rule for ties in the second pass. Where the level of an axis is
  the point at which the tail of a fault mode jumps from 1 to 1/2, the mode
  counts 1/2 there. A mode whose tails add up to exactly 1 is removed
  (`FaultModeStatusRemovedInAllocation`).
- `CWStateTransitionMatrix` and `CWPropagate` return the doubles nearest to the
  exact values of the closed-form Hill / Clohessy-Wiltshire solution, shifting
  realistic matrix norms by up to `7e-13` relative (`5e-8` relative on non-root
  entries), propagated positions by up to `2e-11` relative, and velocities by up
  to `4e-12` relative. At zero elapsed time `CWPropagate` returns the exact
  input state, and extreme-scale states whose propagated coordinates overflow
  binary64 return `StatusInvalidArgument` with `EngineErrorFamilyRtnFrame`
  (`invalid_input`).
- Site-wise VMF1 mapping (`TropoMappingFactorsWithOptions`,
  `TropoMappingFactorsCheckedWithOptions`,
  `TropoMappingFactorsAtRTKLIBEpoch`,
  `TropoMappingFactorsCheckedAtRTKLIBEpoch`, `(*SP3).EmissionMediaBatch`,
  `(*BroadcastEphemeris).EmissionMediaBatch`,
  `(*SP3).PredictObservablesBatchWithMedia`,
  `(*BroadcastEphemeris).PredictObservablesBatchWithMedia`,
  `(EphemerisSourceRef).PredictObservablesBatchWithMedia`, and PPP troposphere
  paths selecting `PPPTropoMappingVMF1`) returns the exact value of the
  published VMF1 equations for the given doubles and epoch, rounded once.
  Realistic hydrostatic mapping factors change by up to `6e-10` relative and
  wet mapping factors by up to `2e-9` relative. Coefficients near the end of
  the binary64 range give the finite value instead of `0.0`. One evaluation
  takes about 0.4 microseconds instead of 0.05.
- `ResidualShapiroWilk` returns the exact `W` and `PValue` of the published
  Shapiro-Wilk (1965) and Royston (1992) equations for the given sample, each
  rounded once. For ordinary samples of 3 to 6000 values `W` changes by up to
  `7e-9` and `PValue` by up to `2e-6`. Scaling a sample by a power of two,
  reversing it, or changing its sign does not change a bit. A call takes about
  3.3 times as long as before for three to five values, 1.7 times for 100, and
  1.1 times from 500 on.
- `(*SSRCorrectionStore).EvaluateVTEC` returns the exact value of the equations
  of IGS SSR Format Version 1.00, section 4.5.1, for the given doubles, rounded
  once, for every output of RTCM 1264 and IGS SSR 4076 subtype 201 corrections.
  Whether the satellite is above the horizon and a layer above the receiver is
  decided on exact values too. For receivers on the ground, satellites above 5
  degrees of elevation, and one layer of degree 4 to 16, 99.9 % of the angles
  change by less than `2e-13` rad; with coefficients other than `C_00` up to
  5 TECU, 99.9 % of the changes are below `4e-10` TECU for VTEC, `7e-10` TECU
  for STEC, and `2e-10` m for the delay. Single cases change by up to `1e-10`
  rad, `4e-7` TECU, and `1e-7` m, and results next to the poles, the horizon, or
  a layer by more. With positive STEC, a frequency whose square overflows
  returns a delay of `+0.0` m and a phase advance of `-0.0` m instead of an
  error.
- `NequickGStecTecu`, `NequickGDelayM`, and positioning, FDE, Doppler, static,
  and RINEX calls enabling `GalileoNeQuickG` or setting
  `SPPInputsV3.GalileoNeQuickEnabled` (`SolveSPPV3`, `SolveSPPV3AtExactEpoch`,
  `SolveSPPBatchSerialV3`, `SolveSPPBatchParallelV3`, `SolveSPPBatchV3Serial`,
  `SolveSPPWithPlacementPseudoranges`, `SolveSPPWithDopplerVelocityV3`,
  `SolveBroadcastWithDopplerVelocityV3`, `SolveStaticPositionSP3V3`,
  `SolveStaticPositionBroadcastV3`, `SolveFDEV2`, `SolveFDEBroadcastV2`,
  `SolveFDEWithSource`, `SolveRobustFDEV2`, `SolveRobustFDEBroadcastV2`,
  `SolveRobustFDEWithSource`, `SolveSPPFromRINEXObsV2`,
  `SolveSPPFromRINEXObsWithSourceV2`, `SolveSPPFromRINEXObsV3`,
  `SolveSPPFromRINEXObsWithSourceV3`, and `(*RINEXSPPInputs).Solve`, plus
  loosely coupled fusion of those fixes) return the exact value of the equations
  of European Commission Issue 1.2 for the given doubles, rounded once to the
  nearest double. This fixes wrong delays of up to `500` TECU (`80` m on E1) for
  a receiver at a pole and changes the slant TEC of 12,000 rays from the ground
  by up to `4e-7` TECU, 99 % of them by less than `7e-12` TECU. An exact ray
  takes 5 to 9 times as long as in 4.6.0: on an Apple M4 core 0.58 ms instead of
  0.09 ms in the median from the ground to a navigation satellite. Rare rays
  take much longer, an exact tie up to about a second. `NequickGArithmeticFast`
  keeps the speed. Large longitudes wrap without precision loss, unobstructed
  limb rays are accepted, and sub-surface chords return an error. A ray from
  height 0 to a satellite that is below the horizon only by rounding is now
  refused.
- `NRLMSISE00` and NRLMSISE-00 drag and decay calls (`DragForceAcceleration`,
  `NewDragForce`, `NewSourcedDragForce`, `NewSourcedDragForceWithPolicy`,
  `EstimateDecay`, `EstimateDecayWithContext`,
  `EstimateDecayWithSpaceWeatherTable`, `EstimateDecayWithSourceAndContext`,
  `EstimateDecayWithSpaceWeatherTableAndPolicy`,
  `EstimateDecayWithSourcePolicyAndContext`, and drag-enabled propagations and
  orbit fits) equal the NRL Fortran source of NRLMSISE-00, compiled in double
  precision, bit for bit. At exactly 200 km helium now gets its turbopause and
  chemistry correction, which changes total mass density by up to `2e-6`
  relative. At other altitudes, results with a daily `Ap` and an explicit `LST`
  keep their bits; with a derived local solar time, and for drag at epochs
  without a split TT, densities change by up to `3e-14` relative, and by up to
  `1e-7` right at local midnight.
- `NRLMSISE00` refuses `DayOfYear` outside `1..=366`, `LatitudeDeg` outside
  `[-90, 90]`, and negative entries in `ApArray` when `HasApArray` is true with
  `StatusInvalidArgument` and `EngineErrorFamilyAtmosphere` (`out_of_domain`),
  and non-finite entries in `ApArray` when `HasApArray` is true with
  `non_finite_input`. Every finite result is returned, a negative density
  included: below 62.5 km, inputs with an `Ap` above about 590 that were
  refused now give a result.
- The anomaly conversions (`SolveKepler`, `MeanToEccentricAnomaly`,
  `MeanToTrueAnomaly`, `EccentricToMeanAnomaly`, `EccentricToTrueAnomaly`,
  `TrueToEccentricAnomaly`, `TrueToMeanAnomaly`) and `PropagateKepler` return
  the double nearest to the exact result over the whole supported input range.
  Realistic results change by up to `2e-10` rad for ellipses and `2e-7` relative
  for open orbits, and `PropagateKepler` by up to `2e-13` rad.
  `KeplerSolution.Iterations` can differ, because the starting values and steps
  differ; it is zero for parabolic and exactly circular orbits, and an orbit
  with an eccentricity above zero and up to `1e-10`, which gave 0, now has a
  count.
- `TrueToEccentricAnomaly`, `TrueToMeanAnomaly`, `PropagateKepler` and
  `ClassicalToEquinoctial` take every true anomaly of an open orbit up to the
  last double before the asymptote. 4.6.0 refused the last few and lost digits
  before them. The double nearest to pi counts as the asymptote of a parabola.
- `CartesianToClassical` and `ClassicalToCartesian` return the double nearest to
  the exact result for every element and vector component over the whole
  supported input range. Realistic angles change by up to `2e-8` rad, the
  semi-major axis by up to `3e-14` relative, and positions and velocities by up
  to `4e-15` relative. `RelativeMeanMotionFromState` changes in the last bits
  with the semi-major axis.
- The equinoctial conversions (`CartesianToEquinoctial`,
  `EquinoctialToCartesian`, `CartesianToModifiedEquinoctial`,
  `ModifiedEquinoctialToCartesian`, `ClassicalToEquinoctial`,
  `EquinoctialToClassical`, `ClassicalToModifiedEquinoctial`,
  `ModifiedEquinoctialToClassical`) return the double nearest to the exact
  result as well. Realistic results change by up to `6e-10` rad in angles,
  `7e-9` in inclination components, and `2e-10` relative in positions and
  velocities. `EquinoctialToClassical` derives the argument of
  latitude and true longitude of circular orbits from the true longitude, and
  the mean longitude of a hyperbolic orbit is `atan2(H, K)` plus the mean
  anomaly. 4.6.0 used the sum or difference of node and argument of perigee in
  place of `atan2(H, K)`, so the mean longitude changes by one or two turns
  where that angle lies outside `(-pi, pi]`. The singular
  inclination of the retrograde factor is refused with `retrograde_pole` only
  within `1e-10` rad of it, where 4.6.0 refused it within `1e-8` rad.
- `ClassicalToCartesian`, `ClassicalToEquinoctial` and
  `ClassicalToModifiedEquinoctial` refuse a circular orbit type with an
  eccentricity of `1e-10` or more, which 4.6.0 accepted. The error kind is
  `degenerate_orbit` for `ClassicalToCartesian` and `anomaly` with the cause
  `inconsistent_elements` for the others.
- `ClassicalToEquinoctial` and `ClassicalToModifiedEquinoctial` also refuse an
  inclination that does not fit the orbit type or lies outside `[0, pi]`.
  `ClassicalToModifiedEquinoctial` and `ClassicalToCartesian` refuse a negative
  eccentricity, and `ClassicalToEquinoctial` refuses an `A` whose sign does not
  fit the eccentricity. 4.6.0 returned a result for all of these.
- `PropagateKepler` refuses an inclination that lies `1e-10` rad or more outside
  `[0, pi]` for every orbit type. 4.6.0 accepted one above `pi` for the inclined
  types and one below 0 for the equatorial types.
- `PropagateKepler` accepts circular and equatorial element sets of
  `OrbitEllipticalInclined`, and circular ones of `OrbitEllipticalEquatorial`.
  4.6.0 refused an eccentricity below `1e-10` for both types, and an equatorial
  inclination for `OrbitEllipticalInclined`, with `inconsistent_elements`.
- `ClassicalToCartesian`, `ClassicalToModifiedEquinoctial`,
  `ModifiedEquinoctialToClassical` and `ModifiedEquinoctialToCartesian` refuse
  an open orbit at or beyond the asymptote, where 4.6.0 returned a result.
  `ClassicalToCartesian` and `ModifiedEquinoctialToCartesian` also refuse one
  short of it with `1 + e cos(nu)` below `5e-31`, which is a parabola within
  about `1e-15` rad of the asymptote. 4.6.0 returned NaN for these.
- `CartesianToClassical` returns an infinite `A` only for an orbital energy of
  exactly zero. 4.6.0 returned it for every energy within `1e-10` km^2/s^2 of
  zero, so `RelativeMeanMotionFromState` now accepts the ellipses among these
  states.
- Trust-region solves (`SolveTRLS`, `LocateSource` and others) that end because
  a cost, the gradient, a sum of squared parameters or another number inside a
  step is beyond the range of binary64 name it in `StatusError.Detail`.
  Residuals or parameters above about `1e154` have squares beyond that range,
  higher powers inside a step can leave it earlier, and such a solve can be
  refused although its minimum is in range.
- The pass searches (`(*TLE).FindPasses`, `(*TLE).FindPassesValues` and
  `(*SatelliteConstellation).Passes`) and the new exact pass searches
  (`(*TLE).FindExactPasses`, `(*TLE).FindExactPassesValues`,
  `(*TLE).FindExactPassesWithValidity`, `BatchTLEFindExactPasses` and
  `(*SatelliteConstellation).ExactPasses`) refuse a search of more than `1e8`
  sampling steps with `StatusInvalidArgument`. The reason is
  `too many samples`, and the field names the input that causes it, such as
  `coarse_step_seconds`, `elevation_mask_deg`, `mean_motion_rev_per_day` or
  `end_time`. For such requests the searches of 4.6.0 overflowed, ran for a
  very long time or ran without end.
- `(*TLE).FindPasses`, `(*TLE).FindPassesValues` and
  `(*SatelliteConstellation).Passes` with a positive `TimeToleranceSeconds` no
  longer refuse some searches of more than a million steps whose step is not a
  whole number of seconds, such as 0.7 s over nine days.
- `InitialOrbitGibbs`, `InitialOrbitHerrickGibbs` and `InitialOrbitGaussAngles`
  return the double nearest to the exact value of the published formulas for
  the given inputs. On arcs of 20 seconds to 50 minutes between Earth orbits of
  6,600 to 50,000 km, the median velocity change is `6e-14` relative for
  `InitialOrbitGibbs`, `8e-15` for `InitialOrbitHerrickGibbs`, and `3e-11` for
  `InitialOrbitGaussAngles`, whose positions change by `3e-13` in the median.
  Short arcs change more. The 5 degree limit and the limit of the line-of-sight
  determinant are decided on exact values, so an input within rounding of them
  can change between accepted and refused. `InitialOrbitGaussAngles` now accepts
  orbits beyond the geostationary altitude and epochs in any order.
  `InitialOrbitGibbs` refuses collinear pairs on the same side and positions
  that no conic section joins (`orbit_not_possible`).
- `LambertBattin` returns the exact solution: every velocity component is
  rounded once to the nearest double, for all revolution counts, both energy
  branches, both directions, and 180-degree transfers. On random transfers
  between radii of 6,600 and 45,000 km, velocities change by up to 4 % without
  revolutions (`2e-5` relative in the median) and by up to `3e-8` relative with
  one to five. Fast hyperbolic transfers, which 4.6.0 could get entirely wrong,
  change by more. Next to the least time for a revolution count, some transfers
  that were refused are now solved, and some that do not exist are refused. A
  finite `v1` is checked only for a 180-degree transfer, the only one that uses
  it.
- The two-body conversions, initial orbit determination and `LambertBattin`
  refuse inputs far beyond any orbit with their existing errors, for example
  lengths outside `[1e-9, 1e15]` km or angles above `1e9` rad, and position and
  velocity on one line. Components below `1e-20` of their vector count as zero.
  The documentation of each call gives its range.
- `FitSGP4TLE` starts from the new equinoctial conversion, and the precise-orbit
  fits (`FitSP3PreciseOrbit*`, `FitSP3ECEFPreciseOrbit*`,
  `FitPreciseEphemerisSampleOrbit*`, `FitPreciseEphemerisStateSampleOrbit*` and
  the orbit-parameter fits) without an initial state from the new Herrick-Gibbs
  estimate, so their results can change in the last digits.
- Orbit and orbit-parameter fits refuse estimator options out of range, such as
  `NormalizedQROptions.PositionScaleM` of zero, with the message
  `Cartesian batch fit options` instead of
  `Cartesian batch fit parameters or measurements`. The status is unchanged.

### Fixed

- **ARAIM could use a set of satellites that gives no position.** When the
  satellites that remain without one fault mode all lie on one cone, for example
  at one elevation, they do not determine a position. Rounding decided whether
  `RunARAIM`, `ARAIMWithAlgorithm` and `ARAIMDetailed` noticed this. With seven
  satellites, six of them at the same elevation, they returned a horizontal
  level of 18.4 m and a vertical level of 27.5 m as available, although no level
  exists. The result is now unavailable with levels of `+Inf`. A fault mode is
  monitorable when the line-of-sight components of the remaining satellites,
  taken per receiver clock, differ from their mean by more than `2^-46` (root
  sum of squares) along every direction. The test uses the exact numbers for the
  given doubles, so rounding, satellite order and weights do not matter. Levels
  for satellites close to one cone were too small as well.
- Structures with pointers that a call passes to the C library are built in
  zeroed memory. In 4.6.0 and earlier the garbage collector could read old
  content of that memory as a pointer and end the program with `found bad
  pointer in Go heap`.
- Modern RINEX 4 record accessors and writers (`IsUsable`, `ToRINEX`,
  `EncodeRINEXNavV4Modern`, `DeltaAM`, `Issue`, `ValidityLimitS`,
  `TransmissionTimeSOW`, `BeiDouCodeDelayS`, `BeiDouIonosphereFreeDelayS`,
  `NavICL1CodeDelayS`, and `NavICL5CodeDelayS`) accept parsed records with
  non-positive `SqrtA` or out-of-range eccentricity and report
  `not_representable` for out-of-range D19.12 fields, while `Validate`,
  `Evaluate`, `BroadcastEphemerisFromModernRecords`, and
  `ExtendModernRecords` retain full orbital-element validation.

- `SolveFDE`, `SolveFDEBroadcast`, `SolveRobustFDE`, and
  `SolveRobustFDEBroadcast` pass `SPPConfig.KlobucharAlpha`, `KlobucharBeta`,
  `PressureHPA`, `TemperatureK`, and `RelativeHumidity` to the solve. They
  solved with zero Klobuchar coefficients and zero meteorology, so their
  results change wherever `Ionosphere` is set.
- Nominal GNSS yaw, GNSS attitude turn timing, and eclipse-season geometry
  return defined finite values even when intermediate vector norms or products
  overflow or underflow.
- `ParseSatelliteMetadata` rejects trailing non-space text on `%ENDSNX`
  footers and indexes identifier uniqueness and validity intervals in
  O(N log N) time.
- `BroadcastRecordFitAccuracy` validates only the sampling options
  (`FitIntervalS`, `SampleStepS`) rather than unread solver options,
  normalizes `-0.0` reference times to `+0.0`, and preserves finite
  radial/transverse URE components at large position differences.
- `RAIM` and `RAIMForSolution` return an error when a normalized residual, state
  correction, covariance or test statistic of the result is not finite. A
  statistic that overflows during the fault search is a detected fault, so an
  outlier whose square is above the binary64 range is still excluded, as in
  4.6.0. They recover finite weighted sums across intermediate
  overflow/subnormals, and use Temme's uniform asymptotic
  expansion in chi-square inverse evaluations at large degrees of freedom
  (`dof >= 20,000,000`); `PseudorangeVariance` recovers finite elevation-CN0
  variances when `10^(-cn0/10)` alone underflows, and with elevation and CN0
  `PseudorangeVariance`, `PseudorangeSigmas` and `WeightVector` can change by one
  ULP for ordinary inputs.
- `SolidEarthTide` returns `StatusInvalidArgument` when a Sun or Moon position
  close to the geocenter gives a displacement beyond the binary64 range, instead
  of NaN without an error.
- `DTEDTerrain` lookups return a terrain error when a tile file or directory
  cannot be examined, for example without search permission, instead of the
  sea-level height of a missing tile. Where several tiles of a terrain store
  build are damaged, the error can name another tile than in 4.6.0, because all
  headers are checked first.
- `DTEDTerrain` requires the exact lowercase tile and block directory names on
  case-insensitive file systems too, so lookups give the same result on every
  file system.
- The undulations and height conversions of `GeoidGrid`, and the package
  functions for the geoid and EGM96, reduce a longitude of `2^55` rad (about
  `3.6e16`) or more in magnitude as the exact value of the number given. 4.6.0
  read an unrelated meridian there, and a regional grid gave NaN above about
  `3e306` rad. Smaller longitudes and `(*GeoidGrid).UndulationPROJRad` keep
  their bits.
- `LocateSource` and `LocateSourceWith` refuse a solution whose cost,
  optimality, condition number or GDOP is beyond the range of binary64 with
  `StatusInvalidArgument`. 4.6.0 could return an infinite cost.
- `SiderealPeriodicityStrength` takes memory only for the phase bins that hold
  samples. 4.6.0 allocated every bin of a period, so a period of very many
  sample intervals ended the process. Where a sum, median, spread or residual of
  samples near the largest binary64 value is beyond the range of binary64, the
  whole score is computed with 53 bits and an unbounded exponent range; 4.6.0
  could return NaN, a wrong score or an error there. All other scores are
  unchanged.
- `FilterSidereal` and `SiderealFilter` refuse a period of more than `2^32`
  sample intervals, or one for whose phase bins the system refuses the memory,
  with `StatusInvalidArgument` and `EngineErrorFamilySidereal`
  (`invalid_input`, field `period`), where 4.6.0 ended the process. Where the
  system grants more memory than it can provide, a long period below that limit
  can still end the process. The mean of samples whose sum is beyond the range
  of binary64 is the exact mean rounded once. `SiderealTemplateRobustMAD`
  rejects outliers, and `SiderealTemplateEWMA` forms its template, also where a
  difference of two samples is beyond that range. A series with a filtered
  sample beyond it is refused (field `series`). 4.6.0 returned infinite, NaN or,
  with `SiderealTemplateRobustMAD`, wrong finite values in such cases.
- `MADSpread` gives the spread of samples of about `1e307` and more also where a
  sum or a deviation is beyond the range of binary64, and refuses a spread that
  is itself beyond it. 4.6.0 could return infinity in these cases. `EWMA` and
  `EWMAPowerOfTwo` give the exact update rounded once where the difference of
  their arguments is beyond the range, where 4.6.0 returned an infinite or NaN
  value.
- `NewSBASIonoGrid`, `(*SBASIonoGrid).SlantDelayM` and the solves that use an
  SBAS grid reduce grid longitudes of many turns in one step. 4.6.0 took off one
  turn at a time and did not return for a grid point at a longitude such as
  `1e160` degrees. `(*SBASIonoGrid).SlantDelayM` and
  `(*SBASCorrectionStore).IonosphereSlantDelay` report no delay (`false`) for
  one beyond the range of binary64, where 4.6.0 returned an infinite one. A
  delay within that range is returned also where a squared frequency ratio or a
  sum is beyond it, such as a zero delay at `4e-148` Hz, where 4.6.0 gave a NaN
  or infinite delay.
- `EncodeCRINEX` and `NewestPublishedProduct` no longer fail with `StatusPanic`
  on text with characters of more than one byte.
- `CollisionProbability` recovers small transverse spreads under high-aspect
  covariances and evaluates normalized polar grids at large scales;
  eclipse-season umbra bracketing avoids collapsing to the deepest instant
  under coarse tolerances; SP3 and broadcast satellite-event detectors order
  tied records deterministically; and exact SP3 validation accepts nonnegative
  decimal seconds with an omitted leading zero.
- Split-Julian-date to `RTKLIBEpoch` conversions step from the exact sum rather
  than a cancelling binary64 estimate, preventing unbounded loops on large
  opposite-sign split Julian dates across SP3 interpolation, troposphere
  mapping and slant delays, Klobuchar, IONEX slant delays,
  `TimeScalesFromTTSplit`, and `PassInstantToUTCEpoch`; Earth-orientation
  lookups within half an ULP of `60.0` s before a positive leap second in UTC
  or GLONASST resolve to `23:59:60.0` instead of jumping to the next midnight.
- Terrain-store builders and verifiers (`MMapTerrainFromBytes`,
  `MMapTerrainFromPath`, `MMapTerrainFromPathAttested`,
  `MMapTerrainFromDTEDTileList`, `MMapTerrainFromDTEDTree`,
  `(*MMapTerrain).Verify`, `DTEDTileListToMMapStore`, `DTEDTreeToMMapStore`,
  `WriteDTEDTileListToMMapStore`, `WriteDTEDTreeToMMapStore`) clear prior
  thread-local terrain-store and engine error slots at entry, and batch
  observable prediction calls (`(*SP3).PredictObservablesBatch`,
  `(*BroadcastEphemeris).PredictObservablesBatch`,
  `(*SP3).PredictObservablesBatchWithMedia`,
  `(*BroadcastEphemeris).PredictObservablesBatchWithMedia`,
  `(EphemerisSourceRef).PredictObservablesBatch`,
  `(EphemerisSourceRef).PredictObservablesBatchWithMedia`) clear prior
  observable error state, reject overlapping output buffers, and record per-row
  errors.
- `CatalogIdentityCacheKey`, `ValidateExactProductSet`,
  `ExactSP3RequestFromIdentity`, and `BuildSP3MergeInputIdentity` now convert
  `ProductIdentity.Date` to UTC before extracting year, month, and day so
  timestamps with non-UTC offsets resolve to the same calendar date as UTC.
- `NRLMSISE00` now evaluates NRLMSISE-00 in 3-hour `Ap`-history mode
  (`gtd7d` with `switches[9] = -1`) when `AtmosphereInput.HasApArray` is true;
  previously `ApArray` was accepted and not used, and daily scalar `Ap` was
  evaluated instead.
- `SP3OrbitEvents` returns `StatusInvalidArgument` with
  `EngineErrorFamilySatelliteEvents` (`gap_fit_options`, with the refusal of
  the orbit fit as its `cause`) when no samples can be fitted with the options
  in `GapFitOptions.Fit`, with or without a gap in the series. Before, every
  gap was listed as `UntestedReasonFitFailed` and a maneuver in it stayed
  unseen. A fit that fails on the samples of one gap is still listed for that
  gap.
- Orbit fits, orbit-parameter fits and gap fits with permissive UT1
  (`permissiveUT1`, `permissive`, `GapFitOptions.PermissiveUT1`) run with the
  built-in Earth orientation when the force model needs one
  (`PropagationForceModelEarthPhaseB`, solid-Earth tide, pole tide or spherical
  harmonics) and the call gives no provider. Before, the built-in provider
  stayed strict: the fits were refused with `ut1_validity_mismatch`, and a gap
  fit, which is permissive by default, left every gap as
  `UntestedReasonFitFailed`. Strict calls, calls without a UT1 policy and calls
  with a provider are unchanged; a provider whose policy differs from the call
  is still refused.

## [4.6.0] - 2026-12-19

This release uses sidereon-c v4.6.0 and the Sidereon engine 4.6.0 (`sidereon`
4.6.0, `sidereon-core` 4.6.0 and `trust-region-least-squares` 0.13.1).

### Added

- Add `EphemerisSourceRef` polymorphic dispatch (`EphemerisSourceFromSP3`,
  `EphemerisSourceFromBroadcast`, `EphemerisSourceFromPreciseInterpolant`,
  `EphemerisSourceFromPreciseArtifact`, `EphemerisSourceFromSBAS`,
  `EphemerisSourceFromSSR`, `WithRINEXBroadcastContext`) and optional-clock
  position queries (`PositionOptionalClockSelectedAtJ2000S`) across SP3,
  broadcast, precise interpolant, mapped precise artifact, SBAS-corrected, and
  SSR-corrected sources.
- Add `SPPInputsV3` (with `PseudorangeCode` and optional `*SPPModelOptions`
  override), `SPPInputsV3Init`, `SBASIGPV2`, `SBASIonoGrid`, `NewSBASIonoGrid`,
  `(*SBASCorrectionStore).IonoGrid`, `SolveSPPV3`, `SolveFDEV2`,
  `SolveFDEBroadcastV2`, `SolveFDEWithSource`, `SolveRobustFDEV2`,
  `SolveRobustFDEBroadcastV2`, `SolveRobustFDEWithSource`,
  `(*SPPSolutionHandle).RAIM`, `RAIMForSolution`, `GeometryQualityThresholds`,
  `DefaultGeometryQualityThresholds`, `ClassifyGeometryQuality`,
  `SPPInputsFromRINEXObsWithSource`, `SolveSPPFromRINEXObsWithSource`,
  `SPPInputsFromRINEXObsWithSourceV2`, `SolveSPPFromRINEXObsWithSourceV2`,
  `SolvePPPAutoInitFloatWithSource`,
  `SolvePPPAutoInitFloatWithSourceAndStrategy`,
  `SolvePPPAutoInitFixedWithSource`,
  `SolvePPPAutoInitFixedWithSourceAndStrategy`,
  `DefaultRTKWideLaneFixedArcConfig`, `SolveWideLaneFixedRTKArc`, and
  `RTKWideLaneFixedArcSolution`.
- Add satellite maneuver, clock-jump, and broadcast-outage event detection,
  event-free fit arcs, report combination, and post-event broadcast state
  recovery (`SatelliteEventKind`, `EventEvidenceKind`, `EventSizeKind`,
  `UntestedReason`, `FitTarget`, `SatelliteSelectionKind`,
  `SatelliteSelection`, `ClockSample`, `GapFitOptions`,
  `SP3OrbitEventOptions`, `ClockJumpOptions`, `BroadcastEventOptions`,
  `EventSize`, `EventEvidence`, `SatelliteEventSummary`, `UntestedInterval`,
  `EventFreeArc`, `SatelliteTimelineSummary`, `PostEventSeed`,
  `DefaultSatelliteSelection`, `DefaultGapFitOptions`,
  `DefaultSP3OrbitEventOptions`, `DefaultClockJumpOptions`,
  `DefaultBroadcastEventOptions`, `SP3OrbitEvents`, `SP3ClockEvents`,
  `ClockSeriesJumps`, `BroadcastEvents`, `SatelliteEventReport`,
  `SatelliteTimeline`, `SatelliteEvent`, `PostEventBroadcastSeed`, and
  `PostEventSeed.HistorySAt`).
- Add IGS satellite metadata SINEX parsing and dated constellation catalogs:
  `SVN`, `MetadataEpoch`, `MetadataValidity`, `ParseSatelliteMetadata`,
  `SatelliteMetadata`, `SatelliteIdentityList`, `ConstellationFromSatMetadataAt`,
  `(*Constellation).MergeSatMetadataAt`, and `DatedCatalog`.
- Add GPS LNAV and CNAV broadcast ephemeris fitting, accuracy evaluation, and
  field quantization: `BroadcastFitMessage`, `DefaultBroadcastFitOptions`,
  `BroadcastFitOptionsForMessage`, `FitBroadcastEphemeris`,
  `BroadcastRecordFitAccuracy`, `QuantizeBroadcastRecord`, `GPSCNAVARefM`, and
  `GPSCNAVOmegaDotRefSemicirclesPerS`.
- Add eclipse-season and GNSS yaw-turn-season analysis: `DefaultSeasonOptions`,
  `EclipseSeasonYawRateBetaLimitRad`, `EclipseSeasonGNSSTurnLimits`,
  `EclipseSeasonGeometry`, `FindEclipseSeasons`, `EclipseSeasons`,
  `FindGNSSTurnSeasons`, `GNSSTurnSeasons`, `ConstellationSeasonsSerial`,
  `ConstellationSeasonsParallel`, and `ConstellationSeasons`.
- Add ephemeris prediction quality and inter-prediction continuity reports:
  `PredictionSpan`, `NewPredictionSpan`, `InstantPredictionSpan`,
  `ReceiverGrid`, `DefaultReceiverGrid`, `EqualAreaReceiverGrid`,
  `ReceiverGridFromECEFM`, `DefaultPredictionQualityOptions`,
  `AssessPrediction`, `PredictionQualityReport`, `AssessPredictionContinuity`,
  `PredictionContinuityReport`, and the `Prediction*` grid/span constants.
- Add orbit-determination explicit UT1 validity, initial-state seed, multi-SV,
  and oriented ECEF state-sample entry points (`PreciseEphemerisStateSample`,
  `OrientedPreciseEphemerisStateSample`, `OrbitFitError`,
  `FitSP3PreciseOrbitWithValidity`, `FitSP3PreciseOrbitWithInitialState*`,
  `FitSP3PreciseOrbits*`, `FitAllSP3PreciseOrbits*`,
  `FitSP3ECEFPreciseOrbit*WithValidity`, `FitPreciseEphemerisSampleOrbit*`,
  and `FitPreciseEphemerisStateSampleOrbit*`).
- Add Galileo HAS MT1 codec, helpers, and SSR store ingestion:
  `HASMT1Message`, `HASMT1Context` (including `MaskSystemSatellites`,
  `MaskSystemSignals`, and `MaskSystemCellMask`), `HASIngestionReport`,
  `HASDCMMultiplier`, `HASMT1ReferenceJ2000S`, `HASValidityIntervalS`,
  `HASPhaseBias.Conversion`, `HASPhaseBias.BiasM`, `NewHASMT1Message`,
  `DecodeHASMT1Message`, `DecodeHASMT1MessageWithContext`,
  `(*SSRCorrectionStore).IngestHASMT1`,
  `(*SSRCorrectionStore).IngestHASMT1WithReport`, and the `HAS*Invalid` /
  `HASClockDoNotUse` sentinel constants.
- Add geocentric NEU basis helpers (`FrameGeocentricUp`, `FrameGeocentricEast`,
  `FrameGeocentricNEUBasis`), integrity helpers (`IntegrityErrorEllipse2x2`,
  `IntegrityErrorEllipse2x2Unit`, `IntegrityMetricSigma`,
  `IntegrityMetricCross`, `IntegrityNormalQ`, `IntegrityErfcInv`,
  `IntegrityNormalQInv`), named engine tolerances (`EngineTolerances`,
  `Tolerances`, and `Tolerance*` constants), and typed engine error families
  `EngineErrorFamilyIntegrity`, `EngineErrorFamilySatMetadata`,
  `EngineErrorFamilyBroadcastFit`, `EngineErrorFamilyBroadcastQuantize`,
  `EngineErrorFamilyEclipseSeason`, `EngineErrorFamilyPredictionQuality`,
  `EngineErrorFamilyHAS`, and `EngineErrorFamilySatelliteEvents` with their
  typed error structs (`IntegrityError`, `SatMetadataError`,
  `BroadcastFitError`, `BroadcastQuantizeError`, `EclipseSeasonError`,
  `PredictionQualityError`, `HASError`, and `SatelliteEventError`).

### Changed

- The scenario determinism fingerprint (`ScenarioSummary.DeterminismFingerprint`)
  from `ScenarioSimulationSummary` and `(*ScenarioSimulation).Summary` and the
  JSON bytes from `ScenarioSimulationJSON` and `(*ScenarioSimulation).JSON`
  include the engine version (`4.6.0:scenario-observables-v1`) and change with
  4.6.0 for identical scenario inputs.
- When `NTRIPConfig.UserAgent` is empty, the default NTRIP `User-Agent`
  product token emitted by `NTRIPRequestBytes`,
  `(*NTRIPMachine).ConnectionRequest`, and `(*NTRIPClient).Connect` changes
  from `sidereon/4.5.1` to `sidereon/4.6.0`.

## [4.5.1] - 2026-12-18

This release uses sidereon-c 4.5.1 and the Sidereon engine 4.5.1 (`sidereon`
4.5.1, `sidereon-core` 4.5.1 and `trust-region-least-squares` 0.13.1). Linux
and macOS outputs are unchanged from 4.5.0.

### Fixed

- On `windows/amd64` (Windows GNU, `x86_64-pc-windows-gnu`), runtime integer
  powers in the engine now evaluate by repeated multiplication on every target
  instead of calling the C library's `pow`. This resolves the 4.5.0 Windows GNU
  difference in zonal gravity and in state-only precise-orbit fits that execute
  the trust-region estimator with the default Earth Phase A force model (J2–J6
  zonal gravity) and Dormand–Prince 5(4) integration (`FitSP3PreciseOrbitV2`,
  `FitSP3ECEFPreciseOrbitV2`, `FitSP3ECEFPreciseOrbitsV2`,
  `FitAllSP3ECEFPreciseOrbitsV2` and `FitPreciseEphemerisSamplesV2` with
  `OrbitFitEstimatorTrustRegion`, and `OrbitFitEstimatorAuto` or the v1
  `FitSP3PreciseOrbit*`, `FitSP3ECEFPreciseOrbit*` and
  `FitPreciseEphemerisSamples*` entry points when they select or fall back to
  trust region), as well as last-bit differences in robust-loss trust-region
  fits. In 4.5.0, the 1–2 ulp difference per zonal radius power shifted those
  reference trust-region fits on Windows by up to `1.60e-4` m in 3D position
  (`6.05e-12` relative, up to `6.40e-11` per component), `2.98e-8` m/s in 3D
  velocity (`7.64e-12` relative, up to `6.19e-11` per component) and `8.32e-10`
  m (`1.45e-10` relative) in 3D fit RMS and could add one iteration near the
  `SolverFTol` stopping threshold. With engine 4.5.1, the Windows GNU archive
  evaluates those powers as Linux and macOS do, matching Linux and macOS bit
  for bit; Linux and macOS outputs are unchanged.

## [4.5.0] - 2026-12-18

This release uses sidereon-c 4.5.0 and the Sidereon engine 4.5.0.

### Added

- Add kinematic PPP. `DefaultPPPKinematicConfig` returns a
  `PPPKinematicConfig` with `Info`, `InitialState`, `SetDynamics`,
  `SetInitialState`, `SetMeasurementConfig`, `Equal` and `Close`.
  `DefaultPPPKinematicState` and `NewPPPKinematicState` build a
  `PPPKinematicState` with `Values`, `Dimension`, `Equal` and `Close`.
  `SolvePPPKinematic` returns a `PPPKinematicResult` of
  `PPPKinematicEpochSolution` values, and `PredictPPPKinematicState` and
  `CorrectPPPKinematicState` step a state and its covariance in place, the
  latter returning a `PPPKinematicUpdateSummary`. `NewPPPKinematicState`
  accepts the ambiguities in any order and reads the covariance in that
  order; `Values` returns them in ascending identifier order. Add
  `PPPKinematicDynamics`, `PPPKinematicMotionModel`,
  `PPPKinematicProcessNoise`, `PPPKinematicPositionProcessNoise`,
  `PPPKinematicConfigInfo`, `PPPKinematicStateValues`,
  `PPPKinematicUpdateSummaryValues`, `PPPKinematicEpochStatus` and
  `PPPKinematicSolveErrorKind`.
- Add PPP snapshot RAIM: `PPPRAIMGlobalTest`,
  `PPPRAIMGlobalTestWithGeometry`, `PPPRAIMPerSatelliteStatistics`,
  `ComputePPPRAIMProtectionLevels`,
  `ComputePPPRAIMProtectionLevelsWithWeights`,
  `PPPRAIMFaultFreeAccuracyBounds`, `PPPRAIMFDEFloatEpoch` and
  `SolvePPPFloatEpochWithRAIM`, with `PPPRAIMConfig`,
  `DefaultPPPRAIMConfig`, `PPPRAIMGeometryRow`, `PPPRAIMResult`,
  `PPPRAIMResultValues`, `PPPRAIMIdentification`,
  `PPPRAIMIdentificationValues`, `PPPRAIMSatelliteStatistic`,
  `PPPRAIMProtectionLevels`, `PPPRAIMFDEResult`, `PPPRAIMStatus`,
  `PPPRAIMFDEStatus`, `PPPRAIMErrorKind` and `PPPRAIMFDEErrorKind`.
- Add dual-frequency PPP cycle-slip detection: `DetectPPPCycleSlips` and
  `PPPCycleSlipDetection`, the stepwise `PPPSatelliteCycleSlipState` with
  `UpdatePPPGeometryFree` and `UpdatePPPMelbourneWubbena`,
  `PPPRunningMeanVariance`, the combinations `PPPGeometryFreeM` and
  `PPPMelbourneWubbenaCycles`, and `PPPCycleSlipConfig` with
  `DefaultPPPCycleSlipConfig` and `Validate`. Add
  `PPPDualFrequencyObservation`, `PPPDualFrequencyEpoch`,
  `PPPCycleSlipFlagEpoch`, `PPPCycleSlipFlagObservation`,
  `PPPCycleSlipReason`, `PPPGeometryFreeUpdateOptions`,
  `PPPGeometryFreeUpdate`, `PPPMelbourneWubbenaUpdate`,
  `PPPRunningMeanVarianceInfo`, `PPPSatelliteCycleSlipStateInfo`,
  `PPPCycleSlipErrorKind`, `PPPCycleSlipConfigErrorKind`,
  `PPPCycleSlipCarrierPhaseErrorKind`, `PPPCycleSlipConvertedError`,
  `PPPCycleSlipErrorFromConfig` and `PPPCycleSlipErrorFromCarrierPhase`.
- Add float ambiguity tagging and wide-lane preparation:
  `SplitPPPFloatCycleSlipEpochs` with `PPPFloatCycleSlipEpoch`,
  `PPPFloatCycleSlipObservation`, `PPPFloatCycleSlipTags` and
  `PPPFloatCycleSlipTag`, and `PreparePPPWideLaneFixedEpochs` with
  `PPPWideLanePrepOptions`, `NewPPPWideLanePrepOptions`,
  `PPPPrepCycleSlipPolicy`, `PPPWideLanePrep`, `PPPWideLanePrepValues`,
  `PPPPreparedFloatEpoch`, `PPPPreparedFloatObservation`,
  `PPPWideLaneInteger` and `PPPSplitArc`.
- Add dual-frequency TEC estimation. `EstimateTEC` groups time-ordered
  `TECEpoch` values into arcs by satellite and ambiguity identifier and
  returns a `TECEstimate` whose `Arcs`, `Arc` and `ArcCount` give each arc's
  phase bias and, per sample, the geometry-free combinations, code, phase and
  leveled slant TEC, mapping function, vertical TEC and
  `IonosphericPiercePoint`.
- Add the single steps of that estimate: `TECCodeGeometryFreeM`,
  `TECPhaseGeometryFreeM`, `SlantTECFromCodeGeometryFreeM`,
  `SlantTECFromPhaseGeometryFreeM`, `EstimateCodeSlantTEC`,
  `EstimatePhaseSlantTEC` (returning `TECCodeSlantEstimate` and
  `TECPhaseSlantEstimate`, read through `Values` as `TECSlantValues`),
  `ThinShellMappingFunction`, `VerticalTECFromSlantTEC`,
  `TECIonosphericPiercePoint` and `LevelSlantTECArc`, which returns a
  `TECLevelingResult` with `PhaseBiasTECU`, `Len` and `Samples`.
- Add the inputs `TECObservation`, `TECEpoch`, `TECLevelingSample` and
  `TECConfig` with `DefaultTECConfig` and `TECConfig.Validate`. The raw
  observation of a `TECObservation` is the `PPPDualFrequencyObservation` of
  cycle-slip detection. They are set by field name. `TECObservation.Equal`
  and `TECEpoch.Equal` and the `Equal` method of each result handle use the
  engine's value equality.
- Add `TECError` and `TECErrorKind`. A refused TEC operation returns a
  `*StatusError` that unwraps to `*TECError`; `TECErrorKind.String` gives the
  engine's name for the kind and `TECErrorKind.Text` its message.
  `LevelSlantTECArc` and `EstimateTEC` also refuse, with
  `TECErrorNonFiniteTEC` and a nil `TECError.Engine`, a result whose phase
  bias or leveled values are infinite or NaN. The engine sums an arc's
  differences before dividing, so this includes arcs of finite inputs near the
  limit of the double range whose exact mean is representable.
- Add the constants `TECDefaultIonosphericShellHeightM`,
  `TECElectronsPerTECUM2` and `TECGroupDelayCoefficient`.
- Add ephemeris query time-scale accessors (`QueryTimeScale` on
  `BroadcastEphemeris`, `SP3`, `PreciseEphemerisInterpolant`,
  `PreciseInterpolantArtifact`, `SBASCorrectionStore` and
  `SSRCorrectionStore`). Follows core `EphemerisSource::query_time_scale`.
- Add RINEX SPP receive time-scale accessors (`RINEXSPPReceiveTimeScale` on
  `BroadcastEphemeris` and `SP3`) and report core
  `RinexSppError::UndefinedReceiveTime` through `RINEXSPPError` with
  `StatusInvalidArgument`, kind `undefined_receive_time`, and fields
  `epoch_index`, `observation_scale` and `target_scale`. Follows core
  `RinexSppAssemblySource::rinex_spp_receive_time_scale` and
  `RinexSppError::UndefinedReceiveTime`.
- Add GNSS attitude batch evaluation and stateful geometric turn-window
  caching: `GNSSAttitudeBatch`, `GNSSAttitudeBatchWithTurnTiming`,
  `GNSSAttitudeProvider` (`NewGNSSAttitudeProvider`, `Law`, `ClearCache`,
  `Attitude`, `AttitudeBatch`, `Evaluation`, `EvaluationBatch` and `Close`),
  and `OrekitGNSSAttitudeProvider.AttitudeBatch`. Follows core
  `GnssAttitudeProvider`, `gnss_attitude_batch`,
  `gnss_attitude_batch_with_turn_timing` and
  `OrekitGnssAttitudeProvider::attitude_batch`.
- Add state-only orbit-fit estimator and trust-region solver selection:
  `OrbitFitEstimator` (`OrbitFitEstimatorAuto`,
  `OrbitFitEstimatorNormalizedQR`, `OrbitFitEstimatorTrustRegion`,
  `DefaultOrbitFitEstimator`), `TrustRegionSolve`
  (`TrustRegionSolveNalgebraLU`, `TrustRegionSolveOwnedGaussianFirstTie`,
  `DefaultTrustRegionSolve`), `OrbitFitOptionsV2` (`OrbitFitOptionsV2Defaults`,
  `OrbitFitOptionsV2TrustRegion`, `Equal`), and `FitSP3PreciseOrbitV2`,
  `FitSP3ECEFPreciseOrbitV2`, `FitSP3ECEFPreciseOrbitsV2`,
  `FitAllSP3ECEFPreciseOrbitsV2` and `FitPreciseEphemerisSamplesV2`. Follows
  core `OrbitFitEstimator`, `OrbitFitOptions::estimator` and
  `OrbitFitOptions::trust_region`.
- Add split-epoch satellite velocity queries (`VelocitySelectedAtEpochQuery` on
  `BroadcastEphemeris`, `SP3`, `PreciseEphemerisInterpolant`,
  `PreciseEphemerisSamples`, `PreciseInterpolantArtifact`,
  `SBASCorrectionStore` and `SSRCorrectionStore`, and
  `BroadcastEphemeris.RecordVelocityAtEpochQueries`). Follows core
  `ObservableEphemerisSource::velocity_selected_at_epoch_query` and
  `IssueAwareBroadcast::record_velocity_at_epoch_query`.

### Changed

- Since 4.4.0, `SP3.ArtifactBytes` writes version 3 precise-interpolant
  stores, or version 6 for products in UTC or GLONASS time, where 4.3.0
  wrote version 2. `OpenPreciseInterpolantArtifact` in 4.4.0 and later opens
  versions 1 through 6. The 4.3.0 reader opens only versions 1 and 2, so it
  rejects stores written by 4.4.0. In 4.5.0, newly written version 3 stores
  for GPS-labelled SP3 with default interpolation use time-scale tag 12 and
  require a reader newer than 4.4.0; earlier stores remain readable, and
  rebuilding them from the original GPS-labelled SP3 enables precise
  placement. Follows core `Sp3::precise_interpolant_store_bytes`.
- `BuildPreciseEphemerisSamples`, `BuildPreciseEphemerisInterpolant` (including
  their `WithOptions` and `WithAccuracy` variants) and
  `FitPreciseEphemerisSamples*` split each scalar `PreciseEphemerisSample` and
  `PreciseEphemerisAccuracySample` `EpochJ2000S` at the civil midnight that
  opens its day instead of at J2000 noon, matching sidereon-c 4.5.0. Whole-second
  samples reproduce parsed SP3 record splits bit for bit; non-whole-second sample
  nodes can move by a few picoseconds, changing last bits of interpolated
  positions, clocks, ranges and orbit fits.
- The scenario determinism fingerprint from `ScenarioSimulation.Summary` and the
  JSON bytes from `ScenarioSimulation.JSON` include the engine version and
  change with 4.5.0 for identical scenario inputs.
- Default single-point solves (`SolveSPP`, `SolveSPPV2`,
  `SolveSPPV2AtExactEpoch`, `SolveSPPBatch*`, `SolveBroadcast`,
  `SolveBroadcastV2AtExactEpoch`, `SolveWithFallback`, `SolveSPPFromRINEXObs*`,
  `RINEXSPPInputs.Solve` and dependent Doppler, validation, fusion and PPP
  initialization calls) use RTKLIB demo5 `pntpos` (`75a2e562`) `estpos`
  iteration for every ephemeris source, apply `valsol`'s GDOP ceiling of 30
  for native broadcast or precise placement, and report DOP from the angles
  and lines of sight before the final receiver update. Native RTKLIB placement
  validates all observations, including duplicates at any index, and considers
  the first 96 rows. Default broadcast RINEX solves preserve the civil
  receive-time fraction for satellite placement. Robust solves and the
  trust-region SPP stage use SciPy 1.18.0 with netlib built without
  floating-point contraction. `SPPConfig.Validation`
  (`sidereon_validate_receiver_solution`, and `SPPSolvePolicy` validation)
  applies recovered residual RMS and geocentric radius values to its
  plausibility limits (`MinPlausibleRadiusM`, `MaxPlausibleRadiusM`,
  `MaxConvergedResidualRMSM`). Follows the core 4.5.0 single-point
  positioning and receiver-validation entries.
- Without robust reweighting (including a robust budget of one solve),
  `SolveFDEBroadcast` uses RTKLIB demo5 `estpos` and `raim_fde` for its full
  solve and leave-one-out search, and `FDEResult.RAIM` (core
  `raim_for_solution` under `RaimWeights::Solution`) matches the last
  pre-update residuals by satellite ID, whitens them with the current
  variances, uses RTKLIB `valsol`'s reverse-order dot product, and returns
  `QualityErrorInvalidResiduals` if that statistic is non-finite.
  Single-epoch unweighted `SolveStaticPositionBroadcast` applies the same
  GDOP check and returns the `estpos` solution and covariance. Multi-epoch
  `SolveStaticPositionSP3` and `SolveStaticPositionBroadcast` use SciPy
  1.18.0's dense trust-region reflective solver built without floating-point
  contraction and compute GDOP from the thin SVD of the unweighted stacked
  design matrix. For `SolveStaticReferenceStationRINEX`, single-epoch code
  mode inherits `SolveDGNSSPosition`'s RTKLIB `satposs` placement;
  multi-epoch code mode forms each epoch's base corrections via RTKLIB
  `satposs` two-`timeadd` steps honoring `pseudorange_code`, places each rover
  satellite from its raw rover code rather than the corrected code, and solves
  with SciPy's multi-epoch `solve_static` without contraction (when carrier
  mode fails, the station result falls back to the code solution only when
  the code solution succeeds); carrier mode computes geodetic latitude and
  longitude in radians via Skyfield 1.54 `wgs84.geographic_position_of` and
  rotates ENU covariance via RTKLIB demo5 `covenu`; and per-epoch code, phase
  and combined residual RMS diagnostics use NumPy's pairwise-summed
  `sqrt(mean(square(r)))`. Follows the core `fde_spp`, `raim_for_solution`,
  `solve_static` and `solve_static_reference_station_rinex` entries.
- `SPPInputsFromRINEXObs`, `SPPInputsFromRINEXObsV2`,
  `SolveSPPFromRINEXObs*` and the code mode of
  `SolveStaticReferenceStationRINEX` convert RINEX receive epochs from the
  observation file's declared time system (including UTC, GLONASST, BDT, TAI
  and TT/TDB/TCG/TCB) to GPS time for broadcast ephemerides and ionosphere or
  troposphere model arguments and to the product time scale for SP3 sources,
  refusing receive epochs that have no label in GPS time or in the ephemeris
  time scale. `SPPInputsFromRTCMMSM` respects the `Satellites` allow-list,
  skipping epochs left without listed satellites before checking Galileo
  NeQuick-G coefficients. Follows the core RINEX and RTCM assembly entries.
- `SolveSPPWithDopplerVelocity` and `SolveBroadcastWithDopplerVelocity` use
  RTKLIB demo5 `estvel` at the SPP receiver position (with single-precision
  Doppler, a 1 Hz error model, Earth rotation in each range-rate residual and
  covariance feedback, skipping rows with zero Doppler, carrier frequency or
  satellite speed) and evaluate satellite velocity at the split transmission
  epoch across broadcast, SP3, SSR, SBAS and scenario sources; loose GNSS/INS
  filters using these fixes can inherit the changes. `SolveDGNSSPosition`
  places each base code's satellite transmission epoch with RTKLIB `satposs`'s
  two `timeadd` steps (subtracting flight time and then placement clock from
  the receive-epoch fraction), dropping base codes whose placement overflows
  signed 64-bit whole seconds. Follows the core Doppler velocity and DGNSS
  entries.
- State-only precise orbit fits (`FitSP3PreciseOrbit*`,
  `FitSP3ECEFPreciseOrbit*`, `FitPreciseEphemerisSamples*`) default to Orekit
  13.1.10's `BatchLSEstimator` normalized Gauss–Newton QR with six Cartesian
  drivers and Dormand–Prince 8(5,3), recovering through trust region on error
  (non-default solver tolerances select trust region directly). Normalized QR
  fits (including `FitSP3ECEFOrbitParameters*`) use each sample's stored TDB
  epoch for frame and force queries, retain split TT in drag partials, and
  can buffer Dormand–Prince 8(5,3) integration by one second on either side
  of the measurement span when force models need no frame or weather data
  there. Follows the core orbit-fit and normalized QR entries.
- `BuildEncounterFrame`, `EncounterPlaneCovariance` and `CollisionProbability`
  match Orekit 13.1.10 / Hipparchus 4.0.3 arithmetic, including
  `PCMethodAlfano2005`, `PCMethodFosterNumerical` and zero-extent covariance
  handling. `DefaultTCAFinderOptions()` now returns `0` / `0` instead of
  `60` s / `0.001` s, selecting Skyfield 1.54 TEME range minima by default
  for `FindTCACandidates`, `FindTCAConjunctions*` and `ScreenTCA*` (setting
  either option to a positive value selects the fixed-step scan, with a zero
  step defaulting to `60` s and a zero tolerance to `0.001` s; on the
  Skyfield path, `TCASecondsSinceWindowStart` is elapsed split TT including
  crossed positive UTC leap seconds, and default searches exceeding 1,000,000
  grid steps return an error). Follows the core encounter-frame,
  collision-probability and TCA entries.
- `LocateSource`, `LocateSourceWith`, `SourceDOP` and `SourceCRLB` use SciPy
  1.18.0 `least_squares` with Jacobian scaling and netlib built without
  floating-point contraction, column-scaled timing-design rank checks (with
  reconciled TDOA near-cancelling differences), sensor bounding-box midpoint
  seeds, closed-form initial seeds (`ClosedFormInitialGuess` and
  `ChanHOInitialGuess` / `ChanHoInitialGuess`) that retain the quadratic term
  for large layouts and use relative ToA timestamps, NumPy summation order for
  TDOA origin times and SciPy inverse-half-power Huber and soft-L1 weights.
  `SBASProtectionLevels` uses SciPy/LAPACK DGESV and DSYEVD with an explicit
  rank check. `SmoothCode` and `SmoothIonoFreeCode` match Orekit 13.1.10's
  `HatchFilter`. Follows the core source-localization, SBAS protection-level
  and Hatch-filter entries.
- `FrameGeodeticFromECEFProj` returns `+0.0` longitude (matching PROJ 9.3.0)
  where 4.4.0 returned `-0.0` for ECEF positions with `y = -0.0` and
  `x = +0.0` or `x > 0` (including the prime meridian half-plane, and not
  `x = -0.0, y = -0.0`). `IONEX.SlantDelay*` now serves representable finite
  delays (and signed zero delays) on carriers below about `1.2e-145` Hz where
  RTKLIB's squared frequency ratio `SQR(FREQL1/freq)` overflows binary64,
  returning an invalid-input error only when the resulting delay leaves
  binary64 range; `KlobucharNative` refuses finite L1 delays whose RTKLIB
  squared-frequency scaling overflows past the largest finite binary64 value
  with an invalid-input error instead of returning a finite value near the
  limit. Beside a satellite outage (and under a non-default gap threshold
  factor), `SP3`, `PreciseEphemerisInterpolant`,
  `PreciseInterpolantArtifact` and `SP3.CheckContinuity*` fall back from a
  preferred short run (< 11 nodes) to the earlier complete run's last 11
  nodes when it ends within one nominal spacing of the query, returning
  RTKLIB `peph2pos`'s nonzero ephemeris variance over those 11 nodes instead
  of `InsufficientPreciseNodes`. `GnssAttitude` and
  `GNSSAttitudeWithTurnTiming` avoid solving the preceding half-orbit once
  the requested epoch is more than 1800 s past the current half-orbit's
  start, returning the defined nominal attitude instead of
  `TrajectoryUnavailable` when the preceding half-orbit lies outside
  trajectory coverage. Follows the core geodetic, IONEX, Klobuchar, SP3 and
  GNSS attitude entries.
- `TimeScales`, `BiasSet`, `IONEX` and `RINEXClock` inherit engine 4.5.0
  leap-second, GLONASST three-hour-shift and extreme-table output changes:
  UTC conversions validate leap labels in the governing minute (returning
  `OutOfRange` for `leap_seconds` before minute checks on uncovered dates and
  skipped 1961/1968 labels on embedded tables); GLONASST conversions carry
  minute and second unchanged to the UTC label three hours earlier without
  losing fractional seconds (shifting TT, TDB, UT1 and derived frame,
  reduced-orbit and orbit-fit results by up to 1 ulp, admitting leap labels
  at 02:59 on the shifted day, rejecting misplaced 23:59 or skipped labels,
  and returning `OutOfRange` for `leap_seconds` on `0000-01-01` before
  03:00); `BiasSet` queries admit fractional UTC leap labels, apply the
  shifted GLONASST leap rules, reject labels inside a deletion, and count
  inserted seconds in validity and slopes; `IONEX` UTC instant queries return
  `IONEXEpochErrorInsertedLeapSecond` for fractional UTC and GLONASST leap
  labels; `RINEXClock` lookups (`BiasAtCivil`, `BiasAtEpoch`) use consistent
  elapsed time through insertions (and the time before insertion at the last
  ordinary UTC tick) while lenient `RINEXClock.Write` carries a UTC leap
  label to midnight when the nearest microsecond reaches the end of a
  fractional insertion; `TimeScales` (`TimeScalesFromUTC*`,
  `TimeScalesFromScale*`) and `IAU2006RotationFromUTC` recover finite UT1
  dates and rotations across extreme DUT1 and polar-motion samples on covered
  intervals (strict custom tables report `OutsideCoverage` before delta-T
  evaluation, permissive tables retain representable extrapolations, and
  extreme polar-motion inputs can change recovered angles and terrestrial
  rotation near a zero crossing); and `IERS2010EarthOrientationProvider`
  applies the updated UTC/GLONASST leap-label and 1960 UTC segment handling
  for instant lookups. Follows the core `TimeScales`, bias, IONEX, RINEX
  clock and Earth-orientation entries.
- `SP3.GeometryVisible` now returns an invalid-input error (`t_rx_j2000_s`)
  for a non-finite reception epoch even when the satellite selection is empty
  or filtered to no satellites (where 4.4.0 returned an empty slice).
  `WeightVector` omits a satellite (`Present == false`) when the reciprocal of
  its finite variance overflows (where 4.4.0 returned `+Inf` with
  `Present == true`), while `PseudorangeSigmas` and `PseudorangeVariance`
  retain representable entries at tiny nonzero elevations and near the
  subnormal floor (with the C/N0 term able to raise a tiny variance to the
  first positive subnormal, keeping its sigma available) and check complete
  sums near the upper binary64 limit. `PhaseMeters`, dual-frequency carrier
  and ionosphere-free combinations (`CodeMinusCarrier`, `MelbourneWubbena`,
  `NarrowLaneCode`, `WideLaneCycles`, `IonosphericGamma`,
  `IonosphereFreeNoiseAmplification`, `IonosphereFreePseudorange`,
  `IonosphereFreePhaseCycles`, `IonosphereFreePhaseMeters`,
  `CombineIonosphereFreePseudoranges`), `DetectCycleSlips`, and both Hatch
  smoothers (`SmoothCode`, `SmoothIonoFreeCode`) retain finite representable
  outputs across intermediate overflow or underflow (including `PhaseMeters`
  when the wavelength overflows, extreme frequency pairs in
  `IonosphericGamma` and `IonosphereFreeNoiseAmplification`, subnormal phases
  before amplification in cycle combinations, geometry-free and wide-lane
  differences in `DetectCycleSlips` across metre overflow, and propagated
  codes and numerators in `SmoothCode` and `SmoothIonoFreeCode`), and report
  an invalid-observation error when a cycle combination or Hatch update result
  exceeds binary64 range. `MatrixVectorMultiply` returns finite results after
  intermediate overflow with cancellation; `FrameTEMEToGCRS` retains
  representable positions and velocities across astronomical-unit conversion
  overflow; and `PropagateTerrestrialPosition`, `TransformTerrestrialState`
  and `TransformTerrestrialFromEpoch` follow the updated terrestrial epoch
  update (returning finite results after cancellation across overflowing epoch
  differences or rates) and `HelmertTransform` overflow handling (including
  `InvalidInput` for `epoch_delta_years` when both the epoch difference and an
  updated parameter exceed binary64 range). Follows the core visibility,
  weighting, carrier-combination and frame overflow entries.

### Fixed

- Builds with `CGO_ENABLED=0` compile. In 4.4.0 they stopped at a deliberate
  compile error, and many types and functions, among them the PPP and TEC
  APIs, had no definition without the native library. Such a build now has
  the same public API, and every call that needs the native library returns
  an error reporting that the native backend is unavailable. Calls without
  an error result whose value comes from the engine, among them
  `TDBFromTTJ2000Seconds`, `CircularElements.Eccentricity`, the GNSS
  attitude constants, `DefaultRelposOptions`, `DefaultTDMPolicy` and the
  `String` methods of `AnalyticTheory`, `GNSSBlock`, `OrbitRegime` and
  `ScoredProduct`, panic with that error. `LibraryVersion` returns the zero
  `Version`. A Galileo ionosphere selection for RINEX single-point assembly
  still returns `UnsupportedGalileoIonosphereError`.
- `.github/workflows/native-archives.yml` reads `SIDEREON_RELEASE_VERSION`
  from the checked-out ref's archive manifest and C source pin and fails on
  any version mismatch against the vendored header or requested tag, instead
  of fixing one release version for every dispatch.
- Inherit engine 4.5.0 fixes across precise ephemeris sampling, orbit
  fitting, RTCM assembly, conjunctions, static positioning, source
  localization and time scales: `BuildPreciseEphemeris*` aligns copied SP3
  whole-second samples to product nodes and returns exact-epoch clocks after
  a missing preceding clock; `SPPInputsFromRTCMMSM` filters `Satellites`
  before empty-epoch skipping and Galileo NeQuick-G checks; normalized QR
  orbit fits accept frame and space-weather tables bounded to the observed
  arc, recover finite covariance on full-rank short arcs with positive
  redundancy, report the first sample's stored TDB epoch and preserve
  near-midnight UTC and GLONASST Julian-date labels; `BuildEncounterFrame`,
  `CollisionProbability`, multi-epoch `SolveStaticPosition*` and
  `LocateSource*` apply power-of-two scaling across intermediate overflow,
  and `SolveStaticPosition*` validates ENU covariance before reporting
  validated geometry; and `TimeScales` conversions validate leap labels in
  the governing UTC minute, shift GLONASST labels by three hours without
  losing fractional seconds, and validate custom tables.

## [4.4.0] - 2026-12-14

This release uses sidereon-c 4.4.0 and the Sidereon engine 4.4.0.

### Added

- Add `PPPFilterUpdate`, the RTKLIB demo5 PPP measurement update of a state
  and its covariance in place. `PPPFilterError` reports a singular innovation
  covariance or a negative posterior variance, and both buffers keep the
  prior.
- Add `NewRTKLIBRelpos` and `RTKLIBRelpos`, the RTKLIB demo5 filter for
  static and kinematic baselines, with `Update`, `Solution`, `State`,
  `Covariance`, `ValidSatellite` and `Close`. Add `RelposOptions`,
  `DefaultRelposOptions`, `RelposEpoch`, `RelposObservation`,
  `RelposRoverFix`, `RelposSolution`, `RelposStatus`, `RelposMode`,
  `RelposAmbiguityMode`, `RelposGLONASSAmbiguityMode`, `RelposReceiver`,
  their constructors and `RelposError`. An `Update` error leaves the filter
  unchanged. `RelposStatus.RTKLIBCode` and `RelposStatusFromRTKLIBCode`
  convert solution status codes.
- Add `RTKLIBMaxSat`, `RTKLIBSatelliteNumber` and `RTKLIBSatelliteSystem` to
  convert between RTKLIB satellite numbers and system/PRN pairs.
- Select the Galileo ionosphere model for RINEX and RTCM single-point
  assembly with `GalileoIonosphereModel` (`GalileoGPSKlobuchar`,
  `GalileoNeQuickG`), `RINEXSPPOptions.WithGalileoIonosphere`,
  `RINEXSPPOptionsV2`, `SolveSPPFromRINEXObsV2` and
  `SPPInputsFromRINEXObsV2`. `RINEXSPPError` reports assembly failures such
  as missing `GAL` coefficients. `UnsupportedGalileoIonosphereError`
  reports a selection on a build without native support. Use keyed literals
  for `RINEXSPPOptionsV2` and `RelposOptions`.
- Add `SPPInputsFromRTCMMSM` and `RTCMSPPEpochTime` to assemble single-point
  inputs from RTCM MSM. Reference stations that report the same system and
  epoch produce separate epochs.
- Add `RINEXSPPInputs.GalileoNeQuick`, `GalileoNeQuickCoeffs` and
  `RINEXSPPInputs.Solve` to read the retained `GAL` coefficients and solve
  assembled epochs with them.
- Add `RTCMMessages.GLONASSBroadcastRecord` and
  `RTCMGLONASSEphemeris.ToBroadcastRecord` to convert RTCM 1020 to a
  `GLONASSRecord` in SI units at a GPST reception time.
- Add `GeodesicDirectDetailed` and `GeodesicInverseDetailed` with
  `GeodesicDirectDetailedResult` and `GeodesicInverseDetailedResult` for the
  auxiliary arc, reduced length and both geodesic scales.
- Add `OceanTideLoadingARG2` for the IERS eleven-constituent model that
  `OceanTideLoading` used in 4.3.0.
- Add `TryDOPRTKLIB` with typed errors for invalid input, too few satellites
  and singular geometry.
- Add `TryFindLeapSeconds`, `UTCToTAIJD` and `TAIToUTCJD` with
  `TimeCoverageError` for dates before 1960, out of range or not finite.
- Add `IntegrationMethodAutomatic` and `PropagationIntegratorAutomatic`.
- Add `EngineErrorFamilyPPPFilter`, `EngineErrorFamilyRelpos` and
  `EngineErrorFamilyTimeCoverage`.

### Changed

- `DefaultPropagationConfig` and `DefaultIntegratorOptions` select
  `PropagationIntegratorAutomatic`. Adaptive state and variational
  propagation uses Dormand–Prince 8(5,3) with Orekit 13.1.10's configuration,
  and `AbsTol` is the position tolerance in kilometres. States, transition
  matrices, sensitivities, covariances and decay estimates can change.
  Follows core `IntegratorOptions::default().method`.
- An explicit `IntegrationMethodDormandPrince853` integrates in SI units.
  `PropagateStateWithDenseOutputAndMethod` returns a typed invalid-input error
  for explicit DP853. Use `PropagateStateWithMethod` to sample explicit DP853
  trajectories and DP5(4) for a reusable dense output. Follows core explicit
  `IntegrationMethod::DormandPrince853` and the DP853 dense interpolant fix.
- Parsed SP3 products and sources built with the 4.4.0 defaults use
  RTKLIB's eleven-node `pephpos` for positions and linear interpolation for
  clocks. A complete stencil spans missing epochs and extrapolates up to
  900 s, so `ObservableState`,
  `Interpolate`, sample and interpolant states and artifact `State` return a
  position where 4.3.0 reported `ObservableStateGap`. A non-default
  `GapThresholdFactor` restricts interpolation to contiguous arcs. A missing
  clock at either end of an interval gives no clock. Extracting samples drops
  empty epochs, which can change the stencil and the interpolated position.
  Rebuilding through the scalar sample or interpolant constructor can also
  change the last bits of the interpolated position after conversion through
  floating-point J2000 seconds.
  The V2 sample APIs preserve tagged epochs during reconstruction and accept
  distinct subsecond epochs within one second. Follows core `Sp3::position`,
  parsed SP3 product clocks and the default precise sample constructors.
- SP3 satellite variances use RTKLIB `pephpos` orbit and clock variances,
  which changes measurement weights in SP3 single-point and static solves.
  Follows core `EphemerisSource::ephemeris_variance_m2`.
- UTC SP3 products before 1972 interpolate on the historical TAI−UTC axis,
  GLO products place the leap at 03:00 GLO time, and a UTC leap-second label
  stays distinct from the following midnight. Follows the core SP3 UTC, GLO
  and `Sp3::epochs_j2000_seconds` entries.
- `PredictObservables`, `PredictObservablesBatch`, `PredictRanges` and the
  transmit-geometry calls place the transmit epoch with RTKLIB `timeadd`,
  form the range with RTKLIB `norm` and the angles with `satazel`, and read
  the satellite velocity from RTKLIB `peph2pos`. Follows core `predict`,
  `RangeRecipe::RtklibSatpossPseudorange` and
  `ObservableEphemerisSource::velocity_at_j2000_s`.
- A receiver at the geocentre has no local frame. `GeometryVisible`,
  `GeometryVisibilitySeries`, `GeometryPasses`, DOP at an epoch and
  observable predictions return an invalid-input error there, and
  `AzimuthElevationRTKLIB` returns NaN. Visibility and default DOP need only
  satellite positions at reception. Follows core `geometry::visible` and the
  entry for receivers at or below `-RE_WGS84`.
- Single-point and single-epoch static positioning whiten the settled
  selection and apply RTKLIB's scaled-pivot least-squares step. The
  measurement model uses RTKLIB `ionmodel`, `geodist` and `satazel`, gives
  Galileo pseudoranges the GPS Klobuchar delay by default, and scales the
  Klobuchar variance as `ionocorr` does off L1. Position, clocks, iteration
  count, selection, residuals and variances can change. Follows the core
  single-point measurement model entries and `NetlibNumerics` thin SVD.
- `KlobucharNative` is RTKLIB `ionmodel` bit for bit and uses its 2004
  coefficients when all eight are zero. Follows core `atmosphere::klobuchar`.
- `TropoZenithDelay`, `TropoMappingFactors` and `TropoSlantDelay` follow
  RTKLIB `tropmodel` and `tropmapf`. Follows core `tropo_zenith` and
  `tropo_mapping`.
- Broadcast satellite velocities use RTKLIB `ephpos`'s 1 ms difference. CNAV
  and CNAV-2 positions and clocks follow Orekit 13.1.10. RTCM 1019, 1041,
  1042, 1044, 1045 and 1046 records use RTKLIB's scale constants. Broadcast
  states, comparisons and solutions can change. Follows core
  `satellite_state_cnav`, `BroadcastStore` and the RTCM broadcast record
  entry.
- Doppler velocity solves, including `SolveSPPWithDopplerVelocity` and
  `SolveBroadcastWithDopplerVelocity`, use the RTKLIB normal-matrix solve
  and return its full inverse. Velocity, speed, clock drift, residuals and
  covariance can change. Follows core standalone velocity least squares.
- `ComputeDopplerRangeRate` and `ComputeDopplerShift` follow Skyfield 1.54's
  `frame_latlon_and_rates`. Follows core `range_rate_and_ratio`.
- RTK and PPP use RTKLIB's Melbourne–Wübbena and geometry-free slip
  measurements and ionosphere-free combination order, and `LambdaILS`
  reports RTKLIB's decorrelated residuals and tie order. Arc splits, fixed
  ambiguities, ratios, positions and residuals can change. Follows core
  Melbourne–Wübbena, ionosphere-free code and `ils::lambda_ils_search`.
- `DGNSSPseudorangeCorrections`, `ApplyDGNSSCorrections` and
  `SolveDGNSSPosition` share the placed pseudorange geometry. Follows core
  exact-epoch DGNSS base corrections.
- Single-clock and multi-system DOP invert the weighted normal matrix as
  NumPy's `linalg.inv` does and accept full-rank geometry with small pivots.
  `DOPRTKLIB` returns zero DOPs for a NaN mask. Checked RTKLIB DOP can
  return a singular error. Follows core multi-system DOP, single-clock DOP,
  `dop_rtklib` and checked RTKLIB DOPs.
- Confidence ellipses follow NumPy's `linalg.eigh`, percentile radii use
  SciPy 1.18's `erfcinv`, and `MADSpread` follows SciPy's
  `median_abs_deviation`. ARAIM protection levels are `+Inf` on an axis with
  zero integrity allocation. Follows core confidence ellipses,
  `error_metrics`, `integrity::erfc_inv`, `estimation::mad_spread` and ARAIM
  protection levels.
- SSR VTEC evaluation follows BNC 2.13.7's station and pierce-point geometry,
  solar phase and harmonic summation for RTCM 1264 and IGS SSR 201. The layer
  geometry, slant TEC, pseudorange delay and carrier-phase advance can change.
  Follows core `SsrVtecMessage::evaluate`.
- A high-rate SSR clock correction with another IOD SSR replaces the stored
  one, and no high-rate term applies until a matching clock arrives. Follows
  the core SSR high-rate clock entry.
- SBAS ionosphere delays and variances are RTKLIB `sbsioncorr`. Fast and
  long-term corrections expire after 30 s and 1800 s, follow the active PRN
  mask and add the clock terms as `sbssatcorr` does. Follows core
  `SbasIonoGrid::slant_delay_m`, `SbasCorrectionStore::ingest` and the SBAS
  correction entries.
- The IONEX slant delay follows RTKLIB `iontec` and uses the receiver
  height. Follows the core IONEX slant delay entries.
- `OceanTideLoading` evaluates RTKLIB's HARDISP model in place of ARG2.
  `SolidEarthPoleTide` follows RTKLIB `tide_pole` with the IERS 2018 secular
  pole. Follows core `tides::ocean_tide_loading` and
  `solid_earth_pole_tide`.
- Analytic Sun and Moon positions match RTKLIB `sunpos_eci` and
  `moonpos_eci`. Third-body and radiation-pressure accelerations, eclipse
  fractions, solid Earth tides and PPP corrections can change in their last
  bits. Follows core `sun_moon_eci`.
- Pre-1972 TAI−UTC is ERFA 2.0.1 `eraDat`'s. `TimeScalesFromUTC` and the
  paths built on it return an invalid-argument error for UTC before
  1960-01-01. Follows core pre-1972 TAI-UTC and `TimeScales::from_utc`.
- TEME and GCRS transforms rotate in astronomical units and days, IAU 2000A
  nutation sums as Skyfield 1.54 does, and IAU 1982 sidereal angles
  normalize turns first. Look angles, ground tracks and simulated receiver
  states can change in their last bits. Follows core default TEME/GCRS
  transforms, IAU 2000A nutation and IAU 1982 Greenwich sidereal angles.
- Delta T within the UT1 table uses Skyfield's slope-first interpolation,
  which can change a rounded Delta T or UT1 result. Follows the core Delta T
  entry.
- Trust-region least squares follows SciPy's reflective iteration with
  netlib, and reported covariances use SciPy's SVD arithmetic. Parameters,
  cost, iteration count, termination status and covariance can change in
  static positioning, reduced-orbit fits and orbit determination. Follows
  core `astro::math::least_squares::solve_trf` and `normal_covariance`.
- `FindPasses` uses Skyfield 1.54's orbital-period sampling and 0.5 s
  refinement with default search controls. Rise, set and culmination times
  and peak elevations can change. Follows core `find_passes`.
- `AlmanacSeasons`, `AlmanacMoonPhases`, `AlmanacPlanetaryEvents`,
  `AlmanacEclipses` and `AlmanacMeridianTransits` use Skyfield 1.54's
  searches. Follows core `almanac::seasons`, `almanac::lunar_solar_eclipses`
  and `almanac::meridian_transits`.
- `Observe`, `ObserveBody` and `ObserveSPKBody` use split TDB and Skyfield
  1.54's deflection, aberration and true-of-date rotation. Follows core full
  SPK and supplied-state observations.
- Classical and equinoctial element conversions, Kepler solves and Kepler
  propagation follow Vallado's reference code. `LambertBattin`, `IODGibbs`,
  `IODHGibbs` and `IODGaussAngles` use Vallado's arithmetic order and Netlib
  products. Follows core `rv2coe`, `solve_kepler`, `propagate_kepler`,
  `coe2eq`, `lambert::battin` and `iod::gibbs`.
- `RTNToECI`, `ECIToRTN`, `CovarianceECIToRTN`, `CovarianceRTNToECI`,
  `RelativeState` and `AbsoluteFromRelative` follow Orekit 13.1.10's QSW
  frame. `CWPropagate` and `CWSTM` evaluate Vallado's `hillsr`. Follows core
  `rtn_to_eci_rotation`, `relative_state` and `cw_propagate`.
- `PropagateCovariance` forms `Φ (P Φᵀ)` without averaging mirrored entries.
  `CollisionProbability` and `EncounterPlaneCovariance` accept mirrored
  entries that differ by up to `1e-9` times the largest absolute entry.
  Follows core `Covariance6::propagate_with_stm` and
  `encounter_plane_covariance`.
- Space weather lookups follow Orekit 13.1.10 `CssiSpaceWeatherData` for Ap
  history and the centered 81-day flux, which can change table-driven drag
  and `EstimateDecayWithSpaceWeatherTable`. Follows core
  `SpaceWeatherTable::ap_array_at` and `sample_at`.
- `NRLMSISE00` reports an error for a non-finite density or temperature.
  SGP4 returns a finite state or an SGP4 error at extreme times, and
  `FitSGP4TLE` can change in its last bits. Follows core `atmosphere::gtd7`,
  SGP4 propagation and `fit_tle`.
- `GeodesicDirect` and `GeodesicInverse` follow GeographicLib 2.2. Geoid
  undulations and height conversions follow PROJ 9.3.0, including
  `EGM96UndulationsDeg`. Bilinear DTED heights follow GDAL 3.10.3. Follows
  core `geodesic_direct`, `GeoidGrid` and bilinear DTED heights.
- `AngularSeparation`, `AngularSeparationCoords`, `PositionAngle` and
  `ParallacticAngle` use ERFA 2.0.1's arithmetic. The parallactic angle can
  change by 180° at the zenith. Follows core `angles::angular_separation`
  and `parallactic_angle_deg`.
- RINEX clock interpolation follows RTKLIB `pephclk`, zenith-only antenna
  PCV rows follow `interpvar`, and observation QC uses compensated sums.
  Follows core `RinexClock::clock_s`, `Antenna::pcv` and `observation_qc`.
- Orbit scoring, reduced-orbit ECEF evaluation and fits, scenario
  fingerprints and loose GNSS/INS fusion inherit the SP3, frame, velocity
  and gravity changes. Follows core GLO orbit scoring, reduced-orbit ECEF
  positions, `scenario_source_transcript_fingerprint` and
  `gravity_ecef_mps2`.

### Fixed

- Preserve valid single-point positioning inputs up to midnight. RINEX and
  RTCM assembly keep both solver clock fields in range at the end of a civil
  day or during a leap second. RTCM MSM accepts positive leap-second labels
  and rejects skipped UTC labels, including fractional historical adjustments.
- RTCM 1020 broadcast conversion rejects orbit, clock, age and accuracy
  values outside their encoded field widths.
- Checked DOP and PPP updates reject rank-deficient systems. A rejected PPP
  update preserves the prior state and covariance, including when a
  measurement update would produce a negative posterior variance.
- ARG2 and HARDISP accept finite station directions at extreme radii. ARG2
  retains finite displacements when large constituents cancel.
- The last minute of a UTC day ends where ERFA 2.0.1 `eraDtf2d` ends it.
  UTC labels past that second return an invalid-input error from the time
  scale, SP3, RINEX and OMM readers.
- The IONEX slant delay reads the far-side grid when the line of sight
  crosses a pole.
- SP3 cubic clock splines use SciPy's not-a-knot condition at the last node,
  and `PositionRTKLIB` sums the relativistic clock term in RTKLIB's axis
  order.
- Parabolic Kepler propagation advances at the full Barker rate. Equinoctial
  conversions no longer reflect the longitudes of retrograde equatorial
  orbits.
- Geoid lookups return NaN for an infinite latitude and read regional grids
  that reach or cross 180 degrees as PROJ 9.3.0 does.
- Extreme finite inputs that overflowed or underflowed an intermediate
  return finite results or typed errors in integration, SPK, element
  conversion, DOP, error metrics, RTN frames, Doppler and Klobuchar
  evaluation.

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
