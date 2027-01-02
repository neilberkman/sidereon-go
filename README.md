# sidereon-go

`sidereon-go` is the Go binding for Sidereon GNSS and astrodynamics. It uses
cgo to call the committed `libsidereon` static library through the committed,
verbatim `sidereon.h` interface. Go owns the surrounding I/O and transport
work; the C library owns byte parsing and numerical evaluation.

The package name is `sidereon` and the module path is
`sidereon.dev/go/v4`.

OMM KVN and XML writers require complete CCSDS messages. Use
`OMM.ToKVNLenient` or `OMM.ToXMLLenient` to write partial messages.
The catalog API provides CelesTrak GP and NAVCEN source metadata and URL
builders. `ParseCelestrakGPResponse` parses supplied response bytes without
performing a network request.
Record TLE handles support AFSPC or improved operations mode and strict or
lenient checksum policy through `TLEWithOpsModeAndPolicy`.
Detached record, rejection and error details can be compared with
`reflect.DeepEqual`; catalog and record conversion errors also provide
`Equal`. Response and record references use native equality methods.

## Install

The binding requires cgo and a C compiler on the host. On macOS, install the
Xcode Command Line Tools. On Linux, install GCC or Clang and the development
headers for the selected libc. On Windows, use the GNU toolchain; the MSVC
ABI is not a supported target for the bundled library. A build with
`CGO_ENABLED=0` compiles, but every call that needs the native engine returns
an error reporting that the native backend is unavailable. A call without an
error result, such as `TDBFromTTJ2000Seconds` or `DefaultRelposOptions`,
panics with that error instead of returning a value. `LibraryVersion` returns
the zero `Version`.

Install a released version with `go get` and cgo enabled:

```sh
CGO_ENABLED=1 go get sidereon.dev/go/v4@v4.19.0
```

On Linux, select the matching bundled libc explicitly. For the usual glibc
distribution:

```sh
CGO_ENABLED=1 GOFLAGS='-tags=sidereon_linux_glibc' \
  go get sidereon.dev/go/v4@v4.19.0
```

Use `sidereon_linux_musl` instead when building with a musl C toolchain.

Keep importing `sidereon.dev/go/v4`. Each native archive now has its own
module. With a checked-in `go.mod` and `go.sum`, a clean build through a
module proxy downloads the Go code and one archive, about 24–26 MB instead
of 146 MB. CI and container builds get this saving when they run
`go build` or `go test` directly.

The first `go get` and `go mod tidy` still fetch all eight modules. Go
keeps their versions together. After a version change, run `go mod tidy`
and commit the seven `// indirect` requirements and their checksums.
If you vendor dependencies, run `go mod vendor` to refresh the header,
archives, licenses and accompanying sources.

A local replacement or edited vendor directory can mix releases. A
native module version that differs from the header fails the build with
`duplicate key false` in `archive_version.go`. A stale archive stops the
program at startup. Fix the replacement or regenerate the vendor directory.

For an offline mirror, run `go mod download` with the complete requirements
and mirror all eight modules. A cache filled by a single build can lack
other targets and cause `go mod tidy` to fail. Direct Git downloads still
fetch the whole repository.

In a checkout, leave `go.work` enabled. It lets `go build ./...`,
`go test ./...` and `go vet ./...` use the local archives before publication.

## Supported targets

The distribution includes one static archive for each of these target
families:

| OS | Architectures | libc / ABI |
| --- | --- | --- |
| macOS | `arm64`, `amd64` | Darwin |
| Linux | `amd64`, `arm64` | glibc and musl, separately |
| Windows | `amd64` | GNU |

Linux libc is part of target selection. A glibc program must use the glibc
archive, and a musl program must use the musl archive; the two archives are not
interchangeable. The archive selector uses both `GOOS`/`GOARCH` and the libc
variant. A Linux build must not silently fall back from one libc family to the
other.

Cross-compilation needs a C compiler that targets the same OS, CPU, and libc
as the Go build. For example, to build the checkout for Linux arm64 with musl
from a Mac, use Zig and select external linking for all commands in the module.

```sh
CGO_ENABLED=1 GOOS=linux GOARCH=arm64 \
  GOFLAGS='-tags=sidereon_linux_musl' \
  CC='zig cc -target aarch64-linux-musl' \
  go build -ldflags=-linkmode=external ./...
```

To link a program, save this as `main.go` in a separate module that depends
on Sidereon.

```go
package main

import (
	"fmt"

	"sidereon.dev/go/v4"
)

func main() {
	t, err := sidereon.CivilToJ2000Seconds(sidereon.CivilDateTime{
		Year: 2020, Month: 6, Day: 24, Hour: 12,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(t)
}
```

From that module on a Mac, build the program for each target below. The
macOS link needs the SDK library search path for `libresolv`.

```sh
CGO_ENABLED=1 GOOS=linux GOARCH=arm64 \
  GOFLAGS='-tags=sidereon_linux_musl' \
  CC='zig cc -target aarch64-linux-musl' \
  go build -ldflags=-linkmode=external -o clock-linux .

sdk=$(xcrun --sdk macosx --show-sdk-path)
CGO_ENABLED=1 GOOS=darwin GOARCH=arm64 \
  CC="zig cc -target aarch64-macos -isysroot '$sdk' '-L$sdk/usr/lib' '-F$sdk/System/Library/Frameworks'" \
  go build -ldflags=-linkmode=external -o clock-macos .

CGO_ENABLED=1 GOOS=windows GOARCH=amd64 \
  CC='zig cc -target x86_64-windows-gnu' \
  go build -o clock-windows.exe .
```

The archive, compiler target, and any SDK/sysroot must agree. A cross compiler
does not make an archive for a different libc usable.

### Using a system library

The `sidereon_use_system_lib` build tag links against a separately installed
`libsidereon`. Use the [sidereon-c v4.19.0 release](https://github.com/neilberkman/sidereon-c/releases/tag/v4.19.0),
which uses the Sidereon engine 4.19.0. To build the library from that release's
source, run `cargo build --locked --release -p sidereon-c` in its checkout.
Supply the library search and link flags through `CGO_LDFLAGS`.

```sh
CGO_ENABLED=1 \
  CGO_LDFLAGS='-L./lib -lsidereon' \
  go build -tags sidereon_use_system_lib ./...
```

### Native archive rebuilding

On Linux, each native function has its own section. To let the linker discard
unused functions, add `-ldflags='-extldflags=-Wl,--gc-sections'` to your
`go build` command. Go rejects this flag in a package's cgo directives.
On Linux arm64 with glibc, the flag reduced a Go program that converts time,
reads SP3 files and calls the SPP and RTK solvers from 45.8 MB to 34.8 MB.
The saving depends on which functions the program uses.

The bundled archives use sidereon-c v4.19.0. The build uses optimization
level 3, one codegen unit per crate and fat link-time optimization across the
library. Internal function names may be absent or shortened in native stack
traces. To rebuild from the matching C source and header with Rust 1.98.1, run

```sh
./scripts/build-native-archives.sh
```

Alternatively, link against an external compatible `libsidereon` using `-tags sidereon_use_system_lib`.

## Quickstarts

### Precise positioning

The PPP API supports float, fixed, single-epoch, and strategy-selected
auto-initialized solves. `PPPFloatConfig.EstimateResidualIonosphere` makes a
float solve estimate the residual ionosphere; fixed solves refuse the option and
a float solution that estimated it. `BuildPPPLookup` creates owned,
indexed correction tables, and fixed solutions can clone owned ambiguity-search
metadata. Float and fixed solutions expose posterior variance; float solutions
also expose residual ionosphere, weighted residuals and decorrelation time.
The low-level range-rate API predicts pseudorange rate and solves receiver
velocity and clock drift, with optional robust reweighting.
`PPPFilterUpdate` applies a linearized epoch to
a state vector and its covariance in place. Supply column-major matrices.
An error leaves both outputs unchanged. `PPPFilterError` reports a singular
innovation covariance or a negative posterior variance through `errors.As`.

Kinematic PPP runs an extended Kalman filter over ordered epochs.
`DefaultPPPKinematicConfig` returns the configuration; `SetDynamics`,
`SetInitialState` and `SetMeasurementConfig` change its motion model, process
noise, initial condition and measurement inputs. `SolvePPPKinematic` returns
one `PPPKinematicEpochSolution` per epoch. `PredictPPPKinematicState` and
`CorrectPPPKinematicState` step a `PPPKinematicState` and its covariance in
place, one epoch at a time. `NewPPPKinematicState` takes the ambiguities in
any order with a row-major covariance in that order; `Values` returns them in
ascending identifier order.

PPP snapshot RAIM works on float residual rows. `PPPRAIMGlobalTest` runs the
chi-square global test, `PPPRAIMGlobalTestWithGeometry` and
`PPPRAIMPerSatelliteStatistics` add per-satellite statistics and fault
identification, and `ComputePPPRAIMProtectionLevels`,
`ComputePPPRAIMProtectionLevelsWithWeights` and
`PPPRAIMFaultFreeAccuracyBounds` return horizontal and vertical bounds.
`PPPRAIMFDEFloatEpoch` and `SolvePPPFloatEpochWithRAIM` solve one epoch with
fault detection and exclusion and return the final solution, RAIM result and
excluded satellites.

Dual-frequency preprocessing starts from `PPPDualFrequencyEpoch` values.
`DetectPPPCycleSlips` flags slips with loss-of-lock, data-gap, geometry-free
and Melbourne-Wübbena tests; `PPPSatelliteCycleSlipState` with
`UpdatePPPGeometryFree` and `UpdatePPPMelbourneWubbena` runs the same detectors
one observation at a time. `SplitPPPFloatCycleSlipEpochs` assigns new
ambiguity identifiers after a slip, and `PreparePPPWideLaneFixedEpochs` fixes
wide-lane integers and forms the ionosphere-free observations, wavelengths and
offsets of a fixed solve.

Each of these calls reports a refusal as a `StatusError` whose `EngineError`
carries the family (`EngineErrorFamilyPPPKinematic`, `EngineErrorFamilyPPPRaim`,
`EngineErrorFamilyPPPCycleSlip`, `EngineErrorFamilyPPPPrep`), the kind and the
refused field. Option structs such as `PPPRAIMConfig` and `PPPCycleSlipConfig`
take their defaults from the matching `Default...` function and are filled by
field name.

SSR bias records, application reports, aggregate status, phase-continuity
tokens, `SsrPppBiasOptions`, and `with_ssr_biases` are not yet exposed by the C
library and therefore are not available in this Go binding.

The Go surface follows the C binding's byte-oriented contracts. Names below
show the package-level API used by the release examples; all input bytes may
come from a file, an HTTP response, or another Go-owned reader.

### Total electron content

`EstimateTEC` turns time-ordered dual-frequency epochs into leveled slant and
vertical TEC with a thin-shell pierce point for every sample. Observations
group into arcs by satellite and ambiguity identifier, and every arc needs at
least two samples.

```go
config, err := sidereon.DefaultTECConfig()
if err != nil {
	return err
}
estimate, err := sidereon.EstimateTEC(epochs, config)
if err != nil {
	var refusal *sidereon.TECError
	if errors.As(err, &refusal) && refusal.Kind == sidereon.TECErrorInsufficientArcSamples {
		// an arc had a single sample
	}
	return err
}
defer estimate.Close()
arcs, err := estimate.Arcs()
```

The steps are also available on their own: `TECCodeGeometryFreeM`,
`TECPhaseGeometryFreeM`, `SlantTECFromCodeGeometryFreeM`,
`SlantTECFromPhaseGeometryFreeM`, `EstimateCodeSlantTEC`,
`EstimatePhaseSlantTEC`, `ThinShellMappingFunction`,
`VerticalTECFromSlantTEC`, `LevelSlantTECArc` and
`TECIonosphericPiercePoint`. Angles are radians, TEC is TECU and lengths are
metres. `TECEstimate`, `TECLevelingResult`, `TECCodeSlantEstimate` and
`TECPhaseSlantEstimate` own native results: read detached copies with their
accessors, compare them with `Equal`, and `Close` them. `TECConfig`,
`TECEpoch`, `TECObservation`, `TECLevelingSample` and
`PPPDualFrequencyObservation` are set by field name. A refusal is a
`*StatusError` that unwraps to `*TECError`, whose `Kind` is one of the
`TECErrorKind` values. `LevelSlantTECArc` and `EstimateTEC` return no
infinite or NaN TEC: a result that leaves the double range is refused with
`TECErrorNonFiniteTEC`.

### CCSDS TDM

`ParseTDMKVN` and `ParseTDMKVNWithPolicy` read CCSDS Tracking Data Messages.
`NewTDM` constructs a message from raw header, metadata, comment, and record
values. A `TDM` retains lossless KVN text, exposes participants, paths,
segments, and records, and supports atomic header, metadata, and data edits.
`TDM.Equal` delegates complete message value equality to the engine. Plain TDM
value structs use Go's `==` where comparable and provide `Equal` otherwise.
Strict operations reject non-conforming messages; explicit read and write
policies return typed warnings and departures when a rule is forgiven.
Edits use `TDMHeaderValues`, `TDMCommentInput`, `TDMFieldInput`, and
`TDMRecordInput`; read methods return the corresponding lossless output types.
Optional header text uses `TDMStringField`, for example
`TDMStringField{Present: true, Value: "2026-001T00:00:00"}`.

```go
tdm, warnings, err := sidereon.ParseTDMKVNWithPolicy(data, sidereon.LenientTDMPolicy())
if err != nil {
	return err
}
defer tdm.Close()

kvn, departures, err := tdm.ToKVNWithPolicy(sidereon.StrictTDMWritePolicy())
```

Parse a TLE and propagate one epoch:

```go
package main

import (
	"fmt"
	"time"

	"sidereon.dev/go/v4"
)

func main() {
	tle, err := sidereon.ParseTLE(
		"1 25544U 98067A   24001.50000000  .00016717  00000-0  10270-3 0  9009",
		"2 25544  51.6400 208.8657 0002644 250.3037 109.7782 15.49560812999990",
	)
	if err != nil {
		panic(err)
	}
	states, err := tle.Propagate([]time.Time{time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)})
	if err != nil {
		panic(err)
	}
	fmt.Println(states[0].PositionKm)
}
```

Load SP3 bytes and run a single-point positioning solve. The observations and
initial guess use the same units and shape as the public C and Python
examples: pseudoranges in metres, receiver time in seconds, and an ECEF
initial guess in metres.

```go
package main

import (
	"fmt"
	"os"

	"sidereon.dev/go/v4"
)

func main() {
	sp3Bytes, err := os.ReadFile("trimmed.sp3")
	if err != nil {
		panic(err)
	}
	sp3, err := sidereon.LoadSP3(sp3Bytes)
	if err != nil {
		panic(err)
	}
	defer sp3.Close()

	solution, err := sidereon.SolveSPP(sp3, sidereon.SPPConfig{
		Observations: []sidereon.SPPObservation{
			{SatelliteID: "G08", PseudorangeM: 23825519.8},
			{SatelliteID: "G10", PseudorangeM: 22717690.1},
			{SatelliteID: "G16", PseudorangeM: 20478653.4},
			{SatelliteID: "G18", PseudorangeM: 21768335.2},
			{SatelliteID: "G20", PseudorangeM: 21248327.7},
			{SatelliteID: "G21", PseudorangeM: 20808709.8},
		},
		TRxJ2000S:       646272000.0,
		TRxSecondOfDayS: 43200.0,
		DayOfYear:       176.5,
		InitialGuess:    [4]float64{4.5e6, 0.5e6, 4.5e6, 0},
		Ionosphere:      false,
		Troposphere:     false,
		WithGeodetic:    true,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(solution.PositionM)
}
```

### SP3 interpolation options and continuity checks

The default eleven-node RTKLIB position
interpolation can span missing epochs and extrapolate up to 900 seconds.
Parsed product clocks interpolate linearly between adjacent records.
Use `WithGapThresholdFactor` or an options struct to select an explicit
gap policy for interpolation or continuity checks. Use `PreciseSamplesV2`
and the V2 constructors to preserve tagged epochs when rebuilding a source.

```go
// Load an SP3 product with a custom gap threshold factor (e.g. 13.0)
sp3, err := sidereon.LoadSP3(sp3Bytes, sidereon.WithGapThresholdFactor(13.0))
if err != nil {
	panic(err)
}
defer sp3.Close()

// Inspect the configured factor
factor, err := sp3.GapThresholdFactor()

// Evaluate physical continuity and holdout defects with custom options
continuity, err := sp3.ContinuityWithOptions(1, 1.0, sidereon.SP3ContinuityOptions{
	GapThresholdFactor: 13.0,
})

// Or obtain the continuity verdict JSON
verdictJSON, err := sp3.ContinuityVerdictJSON(1, 1.0, fromJ2000S, throughJ2000S, sidereon.WithGapThresholdFactor(13.0))
```

To opt into record-column quantization while writing, call
`SP3.ToSP3StringWithRounding()`. It writes a copy, returns the maximum change
per position, velocity, clock, and clock-rate component in SI units, and keeps
a typed writer refusal in `SP3WriteRefusalError` when the product still cannot
be written. The refusal error retains its `SP3WriteOutcome`; the source product
remains unchanged.

Merging or aligning inputs already on SP3 record columns returns records on
those columns. Merge agreement metrics describe contributor dispersion before
that final rounding; higher-precision inputs retain their precision.

These examples demonstrate the public operation and units; they do not imply
that every sibling-language convenience name is present in Go. Consult the Go
package documentation for the routes included in the current module.

## Options and defaults

A field left out of an options literal has the engine's default, the same value
that the `Default...` function of the type returns. Where zero or `false` is a
choice of its own, a field `HasX` beside `X` states it:

```go
// Light time off, everything else as by default.
options := sidereon.BodyObserveOptions{HasLightTime: true}

// Three attempts by default; one attempt without a time limit when stated.
acquirer := sidereon.HTTPAcquirer{Retries: 1, HasTimeout: true, HasTotalTimeout: true}
```

A value that is not zero counts as stated without its flag. This holds for every
switch beside a value, such as `HasMaxPDOP`, `UseValidationOptions`,
`RobustEnabled` or `HasCredentials`: to turn something off, clear the value too.

The `Default...` functions set these flags, so a field of their result can be
changed to zero directly. A stated option takes effect. One that the chosen mode
does not use, such as a VMF1 coefficient with the Niell mapping, is refused with
`StatusInvalidArgument` and the name of its field, unless it has the default value.
The data of a correction may stay in place when a flag states that the correction
is off, as in `RINEXSPPOptions{HasIonosphere: true}`.

A few values count as not stated: a zero in a field that takes only positive
values and has no flag, and a value equal to the one that the `Default...`
function returns beside a switch that is off. The two corrections of an
`SPPConfig` have no flag: a literal that does not name `Ionosphere` or
`Troposphere` states them off, and `DefaultSPPConfig` has both on. The GPS
Klobuchar set of a solve and the space-weather indices of drag and of the density
model have no default either: a call that needs them is refused. Nil leaves a list
out; a list that is empty and not nil is refused.

## Time conversions

`InstantFromTime`, `InstantFromUTCUnixSeconds`, `InstantFromCalendar`,
`InstantFromGNSSWeekTow`, `InstantFromJulianDate` and the related functions make
a `ClockEpoch` in a time scale, with leap seconds applied. Its methods
`Calendar`, `GNSSWeekTow`, `JulianDate`, `J2000Seconds` and `UTCUnixSeconds` go
back. A value that the target cannot hold is refused with a
`TimeConversionError`; the `Rounded` forms round it.

```go
epoch, err := sidereon.InstantFromTime(time.Now(), sidereon.GPST)
if err != nil {
	panic(err)
}
week, err := epoch.GNSSWeekTow()
if err != nil {
	panic(err)
}
fmt.Println(week.Week, week.TOWSeconds)
```

## Downloading products

`HTTPAcquirer` downloads a catalog product, checks it and returns its bytes. It
makes 3 attempts, gives up on a silent server after 30 s, and on the whole
download of one address after 15 minutes. NASA CDDIS asks for
an Earthdata login: set `Earthdata` to a bearer token or to the netrc file. The
credential goes over https to the two NASA hosts only. One login serves all attempts
of a call, and the call logs in again when CDDIS ends the session.

```go
acquirer := sidereon.NewHTTPAcquirer(nil)
acquirer.Earthdata = &sidereon.EarthdataAuth{UseNetrc: true}

product, err := acquirer.Acquire(ctx, sidereon.AcquireRequest{
	CatalogRequest: request, // a sidereon.CatalogRequest
	Source:         sidereon.DistributionSourceNASACDDIS,
})
```

The archive of `wum_nrt` is an FTP server. `HTTPAcquirer` fetches such an address
over anonymous FTP in passive mode, without the `Client`, and with the same
limits, attempts and timeout. A file that is not there is an `HTTPStatusError`
with status 404 on either kind of archive, on an FTP server only for reply 550 to
the command that names the file or folder; any other refusal of an FTP server is
an `FTPReplyError`. Replies below 500 lead to another attempt, those from 500 on
do not. Set `FTPDialContext` to open the connections yourself, for
example through a proxy.

`AcquireLatest` finds the newest published product in the listing of this GPS week
or, when that has none or is not there yet, in the listing of the week before. A
listing that cannot be read ends the call with its error: the product of the week
before is never returned in its place.

`DescribeAcquisitionError` names what an error of a download or of the cache
stands for: a type such as `authentication_failed`, `http_status` or
`transport_failure`, with the detail, the address and the HTTP status. The names
are the same in every interface of the engine.

```go
failure, describeErr := sidereon.DescribeAcquisitionError(err)
if describeErr == nil && failure.Type == "transport_failure" {
	log.Printf("%s at %s", failure.Detail, failure.URL) // timeout, connection, ...
}
```

To try several candidates of a product at several sources, such as the issues of
an ultra-rapid center from the newest to the oldest, ask `NextCandidateWalkStep`
which source to ask for which candidate, and record how each attempt ended with
`AcquisitionFailure.Outcome`. The walk ends with the first product: stop by
yourself then. It goes on past a source that failed if another one said that the
candidate is not there.

`BeginExactCacheFlight` opens a cache entry so that only one process downloads a
product. `PruneExactCache` removes entries by age and total size; `DryRun`
reports the same selection without a change.

```go
report, err := sidereon.PruneExactCache(cacheRoot, sidereon.ExactCachePruneOptions{
	MaxAge:        30 * 24 * time.Hour,
	MaxTotalBytes: 5 << 30,
	DryRun:        true,
})
```

## RTKLIB positioning and integrity

`RTKLIBEpoch` retains whole and fractional GPS-time seconds past J2000.
Construct it with `NewRTKLIBEpoch` or `RTKLIBEpochFromCivil` and use
`CheckedAddSeconds` for elapsed-time arithmetic. `SP3.PositionRTKLIB` and
`SP3.TransmitStateRTKLIB` use RTKLIB interpolation and clock evaluation.

`SolveRTKLIB` takes a broadcast ephemeris, single-frequency pseudoranges,
a receiver seed and a split receive epoch. Its detached result includes the
GPS and inter-system clocks, pre-update residuals and variances, DOP, and
the selected satellite in `Excluded` when `HasExcluded` is true. Use
`RTKLIBSPPOptions.FaultExclusion` to choose when to test exclusions.
`RTKLIBSPPError` exposes failure kinds through `errors.As`.
`AzimuthElevationRTKLIB`, `TryAzimuthElevationRTKLIB` and `DOPRTKLIB` use
angles in radians. `TryAzimuthElevationRTKLIB` reports a typed DOP error for
undefined angles, including at coincident positions.
`OceanTideLoadingRTKLIB` computes the HARDISP displacement from BLQ
coefficients in ECEF metres.

`TryDOPRTKLIB` reports invalid input,
insufficient satellites and singular geometry. `OceanTideLoading` uses
HARDISP by default. Use `OceanTideLoadingARG2` for the eleven constituents.
`GeodesicDirectDetailed` and `GeodesicInverseDetailed` include the auxiliary
arc, reduced length and both geodesic scales. `TryFindLeapSeconds` checks
UTC coverage from 1960 onward. `UTCToTAIJD` and `TAIToUTCJD` preserve the
order of the two parts of a `JulianDate`. All three report a
`TimeCoverageError` for a date before 1960, out of range or not finite, and
`TimeScalesFromUTC` refuses UTC before 1960.

Single-point positioning defaults to RTKLIB demo5 `pntpos` `estpos` iteration
with `satposs` placement for broadcast ephemerides, `valsol` GDOP validation
(rejecting zero or GDOP above 30 for native broadcast and precise placement),
and DOP from the last pre-update geometry. Robust solves start from the
`estpos` result and apply trust-region reweighting with SciPy 1.18.0's robust
losses, the step of MINPACK's `lmpar` and Reference BLAS/LAPACK 3.12.1 built
without contraction. Static solves take SciPy's step with
`StaticPositionOptions.Subproblem` set to `TrustRegionSubproblemSciPy`;
single-epoch solves have no option for it. Doppler velocity
solves (`SolveSPPWithDopplerVelocity` and `SolveBroadcastWithDopplerVelocity`)
use RTKLIB demo5 `estvel`. Galileo takes NeQuick-G where the navigation product has its coefficients, and
the GPS Klobuchar set elsewhere. To refuse an epoch without the coefficients, pass
the `RINEXSPPOptionsV2` from `options.WithGalileoIonosphere(GalileoNeQuickG)`; to
take the GPS set in any case, `GalileoGPSKlobuchar`. They go
to `SolveSPPFromRINEXObsV2`, `SPPInputsFromRINEXObsV2` or
`SPPInputsFromRTCMMSM`. RINEX assembly converts receive epochs from the
observation file's declared time system to GPS time for broadcast and model
arguments and to the product time scale for SP3 and precise interpolants,
refusing receive epochs that have no label in the target time scale. Each
RTCM receive time must match its civil label in J2000 seconds. Assembled
inputs retain the broadcast GAL coefficients for each applicable epoch.
Inspect them with `GalileoNeQuick` or call `Solve` on the inputs.
`RINEXSPPError` reports assembly failures such as an epoch with a Galileo
pseudorange and no GAL coefficients (`missing_galileo_nequick_coefficients`) or
a receive epoch with no label in the target time scale
(`undefined_receive_time`, carrying `epoch_index`, `observation_scale` and
`target_scale`). Query source time scales with `QueryTimeScale` and
`RINEXSPPReceiveTimeScale`, and evaluate split-epoch transmission velocities
with `VelocitySelectedAtEpochQuery` and
`BroadcastEphemeris.RecordVelocityAtEpochQueries`.

```go
// base is the RINEXSPPOptions used with SolveSPPFromRINEXObs.
options := base.WithGalileoIonosphere(sidereon.GalileoNeQuickG)

solutions, err := sidereon.SolveSPPFromRINEXObsV2(broadcast, obs, &options, true, nil)
if err != nil {
	panic(err)
}
defer solutions.Close()
```

NeQuick-G is exact by default: the exact value of the published equations for
the given inputs, rounded once to the nearest double. One ray takes about 0.6
ms on an Apple M4 core. `NequickGArithmeticFast` is double arithmetic, about
0.1 ms per ray. In a million random rays from the ground to navigation
satellites its largest error found was about 2e-12 relative and 3e-11 TECU.
Rare special rays have larger errors, up to 7e-3 relative and 0.5 TECU, where
rounding makes the adaptive integration choose other panels. These are the
largest errors found, not bounds.

Pass the choice to `NequickGStecTecuWithArithmetic`,
`NequickGDelayMWithArithmetic`, or the `WithNequickGArithmetic` form of a
solve, such as `SolveSPPV3WithNequickGArithmetic` or
`SolveSPPFromRINEXObsV2WithNequickGArithmetic`. `NequickGArithmeticFast` is
refused where a solve does not evaluate NeQuick-G: without its coefficients,
without the ionosphere correction, or with an SBAS grid. Assembled inputs do
not carry the choice. State it again in
`(*RINEXSPPInputs).SolveWithNequickGArithmetic`; otherwise the solve is exact.

`GLONASSBroadcastRecord` converts an RTCM 1020 message to a GLONASS state
vector using its GPST reception time. Use `ToBroadcastRecord` for detached
ephemeris fields.

For relative positioning, start with
`DefaultRelposOptions()`. Set `BaseECEFM`, disable `Dynamics` and set
`GLONASSAmbiguityMode` to `RelposGLONASSOff` or `RelposGLONASSOn` for the
default systems. Keep one `NewRTKLIBRelpos` filter per baseline. Call
`Update` with rover observations followed by base observations in
satellite number order. Supply one angle pair per rover observation.
Inspect `Solution` for the fix status, `State` and `Covariance` for the
float estimate, and `ValidSatellite` for carrier validity. Use
`RTKLIBSatelliteNumber` and `RTKLIBSatelliteSystem` to convert between
one-based indices and system/PRN pairs. Close the filter after use.
An `Update` error leaves the filter unchanged. `RelposError` identifies a
refused configuration or epoch through `errors.As`.

```go
options := sidereon.DefaultRelposOptions()
options.BaseECEFM = baseECEFM
options.Dynamics = false
options.GLONASSAmbiguityMode = sidereon.RelposGLONASSOff

filter, err := sidereon.NewRTKLIBRelpos(options)
if err != nil {
	panic(err)
}
defer filter.Close()

// epochs is a []sidereon.RelposEpoch built with NewRelposEpoch.
for _, epoch := range epochs {
	if _, err := filter.Update(epoch); err != nil {
		panic(err)
	}
	solution, err := filter.Solution()
	if err != nil {
		panic(err)
	}
	if solution.Status == sidereon.RelposStatusFixed {
		println(solution.FixedState[0], solution.FixedState[1], solution.FixedState[2])
	}
}
```

`RunARAIM` uses the two-pass WG-C Reference ADD v3.1 MHSS algorithm up to
`ARAIMAllocation.MaxFaultOrder`. `ARAIMWithAlgorithm` also accepts
`ARAIMAlgorithmAddFirstPass` and `ARAIMAlgorithmMAASTAutomatic`. The automatic
variant derives the maximum fault order from event probabilities and the
unmonitored-risk threshold (Milestone 3 Report Annex A). `ARAIMDetailed`
returns each mode's status in the same order as the report's fault modes. Close
both the detailed result and any report obtained from it.

ARAIM results are exact for the given doubles and rounded once: the protection
levels of the two-pass algorithms up, all other numbers to the nearest double.
If a fault mode leaves satellites that give no position, for example all at one
elevation, the mode is `FaultModeStatusUnmonitorable`, and if its probability is
too large for the allocation, the levels are `+Inf` and `Available` is false.
Range sigmas go from 1e-30 to 1e30 m with a ratio of at most 1e15, nominal
biases go up to 1e30 m, and probabilities are 0 or at least 1e-100; other inputs
return `StatusInvalidArgument`.

`ChiSquareInverse` and `ChiSquareInverseSurvival` use Cephes with a
compensated fallback when the Cephes arithmetic becomes non-finite. Use `Chi2InvAccurate` and
`Chi2IsfAccurate` to select the compensated calculation directly, or
`Chi2InvCephes` and `Chi2IsfCephes` for the unguarded Cephes calculation.

## Orbital dynamics

`PropagateState` and the covariance and orbit-fit operations use elapsed
terrestrial time for integration. Cartesian propagation epochs remain
absolute TDB seconds past J2000. Drag uses UT1 Earth orientation and UTC
for the atmospheric calendar and space-weather lookup.

`PropagateStateWithForceModel(config, epochs, environment, additionalForces)`
samples a GCRF ephemeris. `PropagateStateWithDenseOutput(config, target, environment, additionalForces)`
returns the final GCRF state and continuous DP5(4) output when available.
Both use the built-in force model and optional drag in `PropagationConfig`.
Set `PropagationEnvironment.SpaceWeather` for table-driven drag, or use
the fixed weather in `DragParameters`. The engine adds the `[]Force` slice
in order after the configured forces and drag. Pass nil for no additional
forces. Use `DenseOutput.Coverage` to read the inclusive TDB interval.
Close the returned ephemeris or dense output when done.
`PropagateStateWithMethod` and `PropagateStateWithDenseOutputAndMethod`
accept an explicit RK4, Dormand–Prince 5(4), or Dormand–Prince 8(5,3) method.
Select Dormand–Prince 5(4) for a reusable dense output. An explicit
Dormand–Prince 8(5,3) dense-output request returns a typed invalid-input error.
Use `PropagateStateWithMethod` to sample that trajectory at selected epochs.
For `PropagateVariational`, set `IntegratorOptions.HasMethod` and `Method`.
`IntegrationMethodAutomatic` selects
Dormand–Prince 8(5,3) for adaptive propagation, RK4 for fixed steps and
the estimator default for orbit fits. `DefaultPropagationConfig` and
`DefaultIntegratorOptions` use `PropagationIntegratorAutomatic`.
`Integrator` selects the propagation scheme when `HasMethod` is false. For
Dormand–Prince 8(5,3), set `AbsTol` to the position tolerance in kilometres.

Use `Equal` to compare `PropagationConfig`, `OrbitFitOptions`,
`OrbitFitOptionsV2`, `OrbitParameterFitOptions`, and `TCAForceOptions`. It compares enabled
force components and ignores the payloads of disabled components.

`NewCompositeForceModel` combines concrete force handles in evaluation order.
Force handles provide parameter names, replacement values and derivatives.
Use `PropagateVariational` for state-transition matrices and force-parameter
sensitivities. `FitInertialOrbitParameters` and `FitSP3ECEFOrbitParameters`
estimate selected force parameters together with the initial state. The fit
options take the same additional force list and an optional gravity tide
convention, which defaults to tide-free. `ForceParameters` returns estimates
in fit order. Compare `EstimatedForceParameter` values with `==`.
`OrbitParameterFit.Sigma(name)` reads the standard deviation from the
a-posteriori scaled covariance.

The default orbit-parameter fit and state-only SP3 orbit fit agree with
Orekit 13.1.10's batch least-squares estimator on reference fits with the same
force models and ephemerides. State-only orbit fits default to normalized
Gauss–Newton with QR and Dormand–Prince 8(5,3) and recover through trust
region on error; non-default solver tolerances select trust region directly.
Use `OrbitFitOptionsV2` (`OrbitFitOptionsV2Defaults` or
`OrbitFitOptionsV2TrustRegion`) with `FitSP3PreciseOrbitV2`,
`FitSP3ECEFPreciseOrbitV2`, `FitSP3ECEFPreciseOrbitsV2`,
`FitAllSP3ECEFPreciseOrbitsV2` or `FitPreciseEphemerisSamplesV2` to select
`OrbitFitEstimator`, `TrustRegionSolve` or an explicit integration method.
`DefaultOrbitParameterFitOptions` selects normalized Gauss–Newton with QR,
a limit of 40 Gauss–Newton steps, and Dormand–Prince 8(5,3) with a 1 µm
position tolerance. When `HasMethod` is set, `IntegratorOptions.Method` takes
precedence. Otherwise `IntegratorOptions.Integrator` selects RK4 or
Dormand–Prince 5(4) explicitly, or with `PropagationIntegratorAutomatic`
leaves the choice to the estimator. To select the 4.2.0
algorithm, set `Estimator` to `OrbitParameterEstimatorColumnScaled()`,
`IntegratorOptions` to `DefaultIntegratorOptions()`, and `MaxIterations` to
`25`. These settings select Dormand–Prince 5(4). Use
`OrbitParameterEstimatorNormalizedQR` to customize the position tolerance,
driver scales, thresholds, and evaluation budget.

Conjunction screening (`FindTCACandidates`, `FindTCAConjunctions*`, and the
`ScreenTCA*` entry points) defaults to Skyfield 1.54 TEME range minima when
`TCAFinderOptions` fields are zero (as `DefaultTCAFinderOptions` now returns).
`BuildEncounterFrame`, `EncounterPlaneCovariance`, and `CollisionProbability`
follow Orekit 13.1.10 and Hipparchus 4.0.3, and `SmoothCode` and
`SmoothIonoFreeCode` follow Orekit 13.1.10's `HatchFilter`.

The `WithFormalCovariance` fit functions return an owned
`FormalOrbitParameterFit`. Its `FormalCovariance` accessor provides the
unscaled covariance, correlation matrix and optional variance factor.
`Sigma` and `Correlation` select formal entries by parameter name.
`Fit` returns an independently owned `OrbitParameterFit`. A zero-degree-of-freedom
arc can have formal covariance with no variance factor.
`OrbitParameterFitSummary.Iterations` counts Gauss–Newton steps after the
initial evaluation. `FormalOrbitParameterFit.Evaluations` returns the
normalized-QR count, including the seed, and is absent for column-scaled fits.

The reduced-orbit fit functions use SciPy's unbounded trust-region reflective
formulation with the step of MINPACK's `lmpar` and Reference BLAS/LAPACK 3.12.1.
They have no option for SciPy's own step. `SGP4FitConfig`, `BroadcastFitOptions`,
`SourceLocateOptions` and `GeodeticTrajectoryFitOptions` have the same default and
take SciPy's step with `Subproblem: TrustRegionSubproblemSciPy`.
`FitGCRSTrustRegion` takes GCRS position samples, initial
`ReducedOrbitElements` and parameter scales. `PositionVelocityGCRSAtOffset`
evaluates the elements in metres and metres per second.

Solar radiation pressure uses the apparent solar disc, an oblate WGS84
Earth and lunar occultation by default. To override it in a built-in force
configuration, set `SolarRadiationPressure.HasShadow` and supply `Shadow`.
Set `ForceModelComponents.HasEarthRadiationPressure` and supply
`EarthRadiationPressure` to enable albedo and infrared pressure. Both
configurations provide `Equal` methods that compare enabled settings. The
radiation and third-body forces use GCRS Sun and Moon positions. Supply
a `DEEphemeris` through `PropagationContext` to use
a JPL planetary ephemeris. An `IERS2010EarthOrientationProvider` supplies
Earth orientation from daily observations.

`ParseICGEMGravityField` reads static and time-variable gravity
coefficients and their uncertainty columns. The geopotential uses
Holmes–Featherstone recursion for embedded EGM96 and ICGEM fields.
Eckstein–Hechler and Brouwer–Lyddane propagators convert between mean and
osculating elements and evaluate analytic ephemerides. The
Brouwer–Lyddane entry points ending in `WithOrekitTerms` use Orekit's
periodic terms. `SphericalHarmonicGravity.BodyFixedPerturbationAtSI`
returns degree-two and higher potential and acceleration in SI units.

## Frames and Earth orientation

`GCRSToMeanOfDateVector` and `MeanOfDateToGCRSVector` use IAU 2006
precession at split TT. The analytic Sun and Moon use the same frame
rotation. `ITRSToTopocentricSkyfield` uses Skyfield's station geometry to
return azimuth, elevation and range. `IAU2006Rotation` provides separate
celestial and terrestrial intermediate matrices from split TT and UT1 or
from UTC and bracketing daily Earth orientation records.

`ITRFToGCRFPositionM` rotates a position using TT, UT1 and polar motion.
The IERS 2010 provider's `ITRFToGCRFPositionMAtTDBSeconds` and
`ITRFToGCRFPositionMAtUTCMJD` apply the quaternion at the requested epoch.

## Orbit scoring and GNSS attitude

`ScoreOrbit` compares predicted SP3, broadcast or sampled trajectories
with a reference SP3 product. Reports include radial, transverse and
normal errors, clock and SISRE statistics, prediction-horizon bins and
coverage counts by satellite and constellation. Scoring sources retain their
backing products. Broadcast sources keep the navigation-message preference
active at construction. `Equal` compares scoring options, frame reconciliation
options, epoch selections and trajectory samples using engine value semantics.
Use `Equal` on optional orbit scalars, source states, score summaries and
attitude values to compare only the payloads that are present.

The default inertial triad uses Hermite reference states through up to 11
records, IERS 2010 Earth orientation with zero daily corrections, and GCRF
QSW axes. UTC scoring preserves civil epoch labels and measures prediction
horizons in elapsed SI seconds when the source supplies a UTC origin.
`ScoreOrbitWithEarthOrientation` takes a caller-supplied provider for that
inertial path. The Earth-fixed triad uses finite differences. Choose
`ScoreOrbitWithHermiteReference` to use a Hermite reference with the
Earth-fixed triad. `TNWComponents` resolves a difference in the tangent,
in-plane normal and cross-track directions.

`GNSSBlock` identifies satellite blocks from IGS names or constellation
metadata. `GNSSAttitudeLawForBlock` selects the block's yaw law. Use
`ComputeNominalYaw` and `ComputeDYBAxes` for geocentric position and
velocity data. GNSS attitude defaults to geometric turn timing. Nominal yaw
and body axes in nominal mode follow Orekit 13.1.10's rotation.
The eclipse functions provide lunar and combined
Earth–Moon shadow fractions, classifications and position gradients.
The Orekit lighting functions accept metre positions and include mutual
Earth–Moon occultation. `NewSolarRadiationPressureForceWithPressureAndSpacecraft`
takes the cross section, mass, reference pressure and distance separately.
`AccelerationWithOrekitEclipseM` applies that lighting to the cannonball model.

`GnssAttitude` evaluates a yaw law along an `OrbitAttitudeTrajectory` at TDB
seconds past J2000. Its body and DYB axes are in GCRF. `Sample` returns GCRF
satellite and geocentric Sun positions in metres and satellite velocity in
metres per second.

Create a trajectory from SP3, broadcast navigation, an orbit scoring source,
a GCRF Eckstein–Hechler or Brouwer–Lyddane propagator, or continuous DP5(4)
output from `PropagateStateWithDenseOutput`. Earth-fixed sources must use
positions aligned with the orientation provider's ITRF. Pass nil for the
default TDB provider, or supply an `IERS2010EarthOrientationProvider`. Set the
velocity difference half step in source time-scale seconds with
`WithVelocityHalfStepS`. The Sun comes from the analytic ephemeris by default
and can be set to a JPL DE ephemeris with `WithDEEphemeris`.

Close the trajectory when done. It retains the source data after the
original handles close. Requests beyond orbit, Earth orientation or Sun
coverage return a typed `GNSSAttitudeError` with kind
`trajectory_unavailable`. Some laws also sample around the requested epoch.

`GNSSAttitudeWithTurnTiming`, `GNSSAttitudeBatch` and
`GNSSAttitudeBatchWithTurnTiming` evaluate single or batched epochs with
geometric or single-epoch Orekit timing. `GNSSAttitudeProvider` caches solved
geometric turn windows across single and batch calls (`ClearCache` resets it
before changing trajectories), and `OrekitGNSSAttitudeProvider` retains Orekit
turn spans across `Attitude` and `AttitudeBatch` calls.
Call them in the desired sequence and close providers when done.
Both operations expose optional nominal yaw and orbit angle alongside the
body axes. `GNSSAttitudeLawGalileoIOVYawRate` selects the Galileo IOV law
with an explicit yaw rate.

### Ephemeris sources

A solve, a prediction or a visibility search takes an `EphemerisSource`: an `*SP3`
product, `*BroadcastEphemeris`, a `*PreciseEphemerisInterpolant`, a
`*PreciseInterpolantArtifact`, an `EphemerisSourceRef` for broadcast ephemerides with SBAS
or SSR corrections, or `*EphemerisFunctions`, a function of your own:

```go
source := &sidereon.EphemerisFunctions{
	TimeScale: sidereon.GPST,
	State: func(satellite string, tJ2000S, remainderS float64) (sidereon.EphemerisFunctionState, error) {
		position, clockS, ok := orbits.At(satellite, tJ2000S+remainderS)
		if !ok {
			return sidereon.EphemerisFunctionState{}, nil // no ephemeris of this satellite
		}
		return sidereon.EphemerisFunctionState{PositionECEFM: position, HasClock: true, ClockS: clockS}, nil
	},
}
solution, err := sidereon.SolveSPP(source, config)
```

An error of the function ends the call, which returns it unchanged. The parallel batches
refuse a source with a function.

### Additional positioning, ephemeris, metadata, and integrity surfaces

- **Polymorphic ephemeris sources and optional-clock queries**: `EphemerisSourceRef`
  (`EphemerisSourceFromSP3`, `EphemerisSourceFromBroadcast`,
  `EphemerisSourceFromPreciseInterpolant`, `EphemerisSourceFromPreciseArtifact`,
  `EphemerisSourceFromSBAS`, `EphemerisSourceFromSSR`,
  `EphemerisSourceFromFunctions`) dispatches SPP (`SolveSPPV3`),
  FDE (`SolveFDEV2`, `SolveFDEBroadcastV2`, `SolveFDEWithSource`),
  robust FDE (`SolveRobustFDEV2`, `SolveRobustFDEBroadcastV2`,
  `SolveRobustFDEWithSource`), RINEX observation SPP assembly/solves
  (`SPPInputsFromRINEXObsWithSource`, `SolveSPPFromRINEXObsWithSource`,
  `SPPInputsFromRINEXObsWithSourceV2`, `SolveSPPFromRINEXObsWithSourceV2`),
  PPP auto-initialization (`SolvePPPAutoInitFloatWithSource`,
  `SolvePPPAutoInitFixedWithSource`), and optional-clock position reads
  (`PositionOptionalClockSelectedAtJ2000S`) across all ephemeris backends,
  with epoch-preserving `SBASIGPV2` grids (`NewSBASIonoGrid`, `SBASIonoGrid`).
  `(*SPPSolutionHandle).RAIM` and `RAIMForSolution` evaluate RAIM directly on
  an SPP solution handle, `ClassifyGeometryQuality` classifies geometry
  observability against `DefaultGeometryQualityThresholds`, and
  `SolveWideLaneFixedRTKArc` / `PrepareIonosphereFreeRTKArc` expose
  wide-lane fixed-arc and ionosphere-free RTK routes.
- **Satellite maneuver, clock-jump, and broadcast-outage events**:
  `SP3OrbitEvents`, `SP3ClockEvents`, `ClockSeriesJumps`, `BroadcastEvents`,
  `SatelliteEventReport` (including `Combine`, `Timeline`, `Events`,
  `EventFreeArcs`), `SatelliteTimeline` (including `EventsOf`, `Untested`,
  `CleanHistoryAfterS`, `EventFreeArcs`), `SatelliteEvent` (including
  `SetBounds` preserving open-ended versus ended events),
  `PostEventBroadcastSeed`, `PostEventSeed.HistorySAt`, and typed
  `SatelliteEventError` (`EngineErrorFamilySatelliteEvents`).
- **IGS satellite metadata SINEX and dated catalogs**: `ParseSatelliteMetadata`
  parses IGS SINEX metadata with `SVN`, `MetadataEpoch`, `MetadataValidity`,
  block/PRN/reassignment/mass/center-of-mass/eccentricity/TX-power/GLONASS-channel
  queries, `SatellitesAt`, `ConstellationFromSatMetadataAt`, and
  `(*Constellation).MergeSatMetadataAt` returning `DatedCatalog`.
- **Product catalog and archive listings**: `ProductCatalog`, `CenterCatalog` and
  `OpenMirror` list what each center provides. `UltraIssueCandidates`,
  `LatestUltraSP3`, `UltraSP3Locations` and `GIMDateCandidates` name the products to look
  for at an instant, and `ParseArchiveListing` with `ResolveFirstPublished` finds them in
  an archive listing. `SpaceWeatherLocationFor`, `StationObservationsFor` and
  `TerrainTileAt` name the other files. None of them connects to a server.
- **RINEX navigation files**: `ParseRINEXNavFile` keeps a whole file, with the records of
  every system, the time, ionosphere and Earth orientation frames, and the header.
  `RINEXNavFile` can be changed and written with `Encode`. `ParseBroadcastEphemeris`
  makes the product for positions, whose `ReadReport` lists what the file has and the
  product has not.
- **RTCM streams, SBAS logs, and SSR biases**: `RTCMStreamAssembler` decodes a stream in
  pieces. `ReadSBASEMSLog` and `ReadSBASRTKLIBLog` account for every line of a log, and
  `(*SBASCorrectionStore).ErrorModel` gives the error model for `SBASProtectionLevels`.
  `(*SSRCorrectionStore).QueryCodeBias` and `QueryPhaseBias` return a bias with the
  reason when it cannot be used.
- **Observation files in detail**: `(*RINEXObservation).EpochDetails` gives event records and
  cycle slips, `PseudorangesWithPolicy` takes stated codes, `EditHeader` changes the header,
  and `CRINEXStream` reads and writes a compact file record by record.
- **The inertial filter step by step**: `(*FusionFilter).UpdateTight` takes any ephemeris
  source, `LastCorrection` gives the gain of an update, and `FusionFilterState` corrects a
  state without a filter.
- **Orbits without element lines, and messages from fields**: `NewSGP4SatelliteFromElements`
  and `(*SGP4Satellite).TLE` give an OMM the passes, look angles and close approaches of a
  TLE. `NewOEMFromData`, `NewOPMFromData` and `NewCDMFromData` write a message from its
  fields, and `(*DenseOutput).Segments` gives the steps of a propagation.
- **Time tables, Earth orientation and bodies**: `NewTimeTables` and `(*EOPFile).TimeTables`
  give time scales with your own leap seconds and UT1, `FindSunElevationCrossings` finds
  sunrise, sunset and twilight, and `NewSPKKernels` joins several SPK kernels.
- **Events, forces, models and messages of your own**: `FindEventCrossings` searches the
  events of a function, `AccelerationDifferenceQuotientPartials` gives the partials of an
  own force, `BroadcastIonosphereDelayM` takes an instant in any time scale,
  `WriteNMEAGGAFields` and the other writers make NMEA sentences, and
  `ScenarioSimulateJSONWithSource` simulates over any ephemeris source.
- **Source localization (ToA/TDOA) from arrival times at known sensors**: `LocateSource`
  locates one event, `LocateSourceBatch` many with one array of sensors.
- **GPS broadcast ephemeris fitting and quantization**: `FitBroadcastEphemeris`,
  `BroadcastRecordFitAccuracy`, `QuantizeBroadcastRecord`,
  `DefaultBroadcastFitOptions`, `BroadcastFitOptionsForMessage`, and message
  accessors fit and quantize GPS LNAV and CNAV navigation records against any
  `EphemerisSource`.
- **Eclipse seasons and GNSS yaw-turn seasons**: `FindEclipseSeasons`,
  `FindGNSSTurnSeasons`, `ConstellationSeasonsSerial`,
  `ConstellationSeasonsParallel`, `EclipseSeasonGeometry`,
  `EclipseSeasonGNSSTurnLimits`, and `EclipseSeasonYawRateBetaLimitRad`
  compute eclipse seasons, shadow passes, and yaw-turn spans over attitude
  trajectories.
- **Prediction quality and continuity**: `AssessPrediction` and
  `AssessPredictionContinuity` evaluate orbit, clock, SISRE, and receiver-grid
  line-of-sight errors over a `PredictionSpan` and `ReceiverGrid`.
- **Orbit determination validity and state-sample fits**:
  `FitSP3PreciseOrbitWithValidity`, `FitSP3PreciseOrbitWithInitialState*`,
  `FitSP3PreciseOrbits*`, `FitAllSP3PreciseOrbits*`,
  `FitSP3ECEFPreciseOrbit*WithValidity`, `FitPreciseEphemerisSampleOrbit*`,
  and `FitPreciseEphemerisStateSampleOrbit*` expose explicit UT1 validity modes,
  initial-state seeds, and oriented ECEF state-sample fits.
- **Galileo HAS MT1 codec and SSR ingestion**: `NewHASMT1Message`,
  `DecodeHASMT1Message`, `DecodeHASMT1MessageWithContext`, `HASMT1Context`,
  `HASDCMMultiplier`, `HASValidityIntervalS`, `HASMT1ReferenceJ2000S`,
  `HASPhaseBias.Conversion`, `HASPhaseBias.BiasM`,
  `(*SSRCorrectionStore).IngestHASMT1`, and
  `(*SSRCorrectionStore).IngestHASMT1WithReport` (`HASIngestionReport`).
- **Geocentric NEU basis, integrity helpers, and engine tolerances**:
  `FrameGeocentricUp`, `FrameGeocentricEast`, `FrameGeocentricNEUBasis`,
  `IntegrityErrorEllipse2x2`, `IntegrityErrorEllipse2x2Unit`,
  `IntegrityMetricSigma`, `IntegrityMetricCross`, `IntegrityNormalQ`,
  `IntegrityErfcInv`, `IntegrityNormalQInv`, `EngineTolerances`, and the
  `Tolerance*` constants.
- **Terrain horizon masks**: `DefaultHorizonMaskOptions`,
  `TerrainHorizonFromDTED`, `(*DTEDTerrain).HorizonMask`,
  `TerrainHorizonFromMMap`, `(*MMapTerrain).HorizonMask`, `HorizonMask`
  (`Sectors`, `SectorAtAzimuthRad`, `SectorAtAzimuthDeg`, `VerdictRad`,
  `VerdictDeg`, `VerdictForTarget`), `HorizonStationFromITRF`,
  `HorizonStationFromGeodetic`, `HorizonStationFromTerrainSurfaceRad`,
  `HorizonStationFromTerrainSurfaceDeg`, `EngineErrorFamilyHorizonMask`, and
  typed `HorizonMaskError`.
- **Regional geoid grids and datum-checked queries**: `GeoidGridFromPROJGTX`,
  `GeoidGridFromNGSBin`, `GeoidGridFromISG`, `GeoidGridFromSamples`,
  `(*GeoidGrid).ReferenceText`, `(*GeoidGrid).PrescribedInterpolation`,
  `(*GeoidGrid).Reference`, `(*GeoidGrid).SetReference`,
  `(*GeoidGrid).CheckFrameCompatibility`, `(*GeoidGrid).Query` (`GeoidQuery`,
  `GeoidQueryResult`), `EngineErrorFamilyGeoidLookup`, and typed
  `GeoidLookupError`.
- **Custom geodesic ellipsoids and polygons**: `NewGeodesicEllipsoid`,
  `(*GeodesicEllipsoid).Direct`, `(*GeodesicEllipsoid).Inverse`,
  `NewGeodesicPolygon`, `(*GeodesicEllipsoid).NewPolygon`, `GeodesicPolygon`
  (`AddPoint`, `AddEdge`, `Compute`, `TestPoint`, `TestEdge`),
  `GeodesicPolygonWithHolesAreaPerimeter`, and
  `(*GeodesicEllipsoid).PolygonWithHolesAreaPerimeter`.
- **ITRF plate motion models**: `PlateMotionPoles`, `PlateVelocity`,
  `PlateVelocityENU`, `PlateDisplacement`, `PropagatePositionOnPlate`, and
  `TransformTerrestrialBetweenEpochs` (`PlateMotionModel`,
  `PlateRotationPole`).
- **Extended NMEA sentences and writers**: `ParseNMEAMessage`,
  `ParseNMEAMessageJSON`, `RewriteNMEAMessage`, `WriteNMEAVTG`, and
  `WriteNMEAGST` covering GNS, HDT, THS, ROT, and proprietary sentences.
- **GNSS almanacs (SEM and YUMA)**: `ParseGNSSAlmanac`, `NewGNSSAlmanac`,
  `(*GNSSAlmanac).Records`, `(*GNSSAlmanac).Write`,
  `(*GNSSAlmanac).SatelliteStateAt`, `EngineErrorFamilyGNSSAlmanac`, and typed
  `GNSSAlmanacError`.
- **IGS ERP files, EOP and leap-second files, and EOP product catalog**:
  `ParseIGSERP` (`EvaluateAtUTCMJD`, `RecordsJSON`, `Records`,
  `ToIERS2010Provider`), `EngineErrorFamilyIGSERP`, typed `IGSERPError`,
  `ParseEOPFile`, `DefaultEOPConversionOptions`, `(*EOPFile).InfoJSON`,
  `(*EOPFile).RowJSON`, `(*EOPFile).TAIMinusUTCAtMJD`,
  `(*EOPFile).ToIERS2010Provider`, `(*EOPFile).ToPolarMotionProvider`
  (`EOPPolarMotionProvider`), `TimeScalesFromScaleWithEOP`,
  `DataEarthOrientationProductJSON`, `DataEarthOrientationProduct`,
  `EngineErrorFamilyEOPFile`, and typed `EOPFileError`.
- **Split-JD almanac, all-pairs TCA catalog screening, and Eckstein–Hechler terms**:
  `AlmanacSeasonsJD`, `AlmanacMoonPhasesJD`, `AlmanacLunarSolarEclipsesJD`,
  `AlmanacMoonPhaseDegJD`, `DefaultTCACatalogScreeningOptions`,
  `ScreenTCACatalog`, `TCACatalogScreeningReport` (`Hits`, `HitName`,
  `ErrorsJSON`, `Errors`, `StageCounts`), `EcksteinHechlerTerms`,
  `EcksteinHechlerMeanElementsWithTerms`,
  `EcksteinHechlerOsculatingElementsWithTerms`,
  `EcksteinHechlerPropagatorFromMeanElementsWithTerms`,
  `NewEcksteinHechlerPropagatorWithTerms`, and
  `(*EcksteinHechlerPropagator).Terms`.
- **Navigation, LAMBDA, Relpos V2, IONEX receiver heights, and dense optimization**:
  `DefaultBroadcastOptions`, `(*BroadcastEphemeris).SetOptions`,
  `BroadcastBeiDouGroupDelays`,
  `(*BroadcastEphemeris).BeiDouIonosphereFreeCodeAt`,
  `(*BroadcastEphemeris).TransmissionTimes`, `RINEXNavFrameTransmissionTimes`,
  `SolveSPPWithPlacementPseudoranges`, `SolveSPPWithDopplerVelocityV2`,
  `SolveBroadcastWithDopplerVelocityV2`, `(*SBASIonoGrid).SetVarianceModel`,
  `(*SBASIonoGrid).SlantVarianceM2WithModel`, `MaxLambdaSearchIterations`,
  `DefaultLambdaSearchOptions`, `LambdaILSWithOptions`,
  `DefaultRelposOptionsV2`, `NewRTKLIBRelposV2`, optional `ReceiverHeightM` on
  `IONEXSlantRequest` and `IONEXInstantSlantRequest` alongside
  `(*IONEX).SlantDelayResults` (`IONEXSlantResult`, `IONEXSlantResultList`),
  `DefaultLinearLeastSquaresOptions`, `SolveBVLS`, `NNLSOptions`,
  `DefaultNNLSOptions`, `SolveNNLS`, `LinearLeastSquaresSolution`,
  `DefaultDenseQPOptions`, `SolveDenseQP`, `DenseQPSolution`,
  `DenseQPStatus`,
  `DefaultTRLSSolveOptions`, `SolveTRLSWithOptions`, and
  `SolveTRLSDropOneWithOptions`.
- **Full-precision passes, instant look angles, and `RTKLIBEpoch` atmosphere**:
  `ExactSatellitePass`, `ExactPassOptions`, `DefaultExactPassOptions`,
  `LookAngleOptions`, `DefaultLookAngleOptions`, `ExactPassList`,
  `(*TLE).FindExactPasses`, `(*TLE).FindExactPassesValues`,
  `(*TLE).FindExactPassesWithValidity`, `TLEBatchExactPasses`,
  `BatchTLEFindExactPasses`, `ConstellationExactPasses`,
  `(*SatelliteConstellation).ExactPasses`,
  `(*SatelliteConstellation).LookAnglesAtInstants`,
  `(*ConstellationLookAngleArcs).UT1Degraded`, `(*TLE).LookAngleAtInstant`,
  `(*TLE).LookAngleAtInstantWithValidity`, `(*TLE).LookAnglesAtInstants`,
  `(*TLE).LookAnglesAtInstantsWithValidity`, `BatchTLELookAnglesAtInstants`,
  `BatchTLELookAnglesAtInstantsWithValidity`, `PassInstantToUTCEpoch`,
  `TropoMappingModel`, `TropoMappingOptions`, `DefaultTropoMappingOptions`,
  `TropoMappingFactorsAtRTKLIBEpoch`,
  `TropoMappingFactorsCheckedAtRTKLIBEpoch`, `TropoSlantDelayAtRTKLIBEpoch`,
  `(*IONEX).SlantDelayAtRTKLIBEpoch`, and
  `(*IONEX).SlantDelayWithPolicyAtRTKLIBEpoch`.
- **TEME-to-GCRS rotation and close-approach covariance frame**:
  `FrameTEMEToGCRSMatrix` and `TCATEMEToGCRSPositionCovariance` for rotating
  TEME vectors and 3x3 position covariances into GCRS before
  `TCACollisionProbability`.
- **Time formats and split Terrestrial Time**: `TimeScalesFromTTSplit`,
  `TimeScalesFromTTSplitValidated`, ISO 8601 / RFC 3339 codecs
  (`DefaultISO8601ParseOptions`, `RFC3339ParseOptions`,
  `FullPrecisionISO8601FormatOptions`, `FixedPrecisionISO8601FormatOptions`,
  `ParseISO8601DateTime`, `ParseISO8601TimeScales`, `ParseISO8601Instant`,
  `(ClockEpoch).ToISO8601`, `(ClockEpoch).ToISO8601FullPrecision`,
  `(ClockEpoch).ToISO8601WithOptions`, `EngineErrorFamilyISO8601`,
  `ISO8601Error`), GPS coordinate seconds and days (`NewGPSCoordSeconds`,
  `GPSCoordSecondsFromSeconds`, `InstantFromGPSCoordSeconds`,
  `(ClockEpoch).GPSCoordSeconds`, `InstantFromGPSCoordSecondsSplit`,
  `(ClockEpoch).GPSCoordSecondsSplit`, `NewGPSCoordDays`,
  `InstantFromGPSCoordDays`, `(ClockEpoch).GPSCoordDays`), split Modified
  Julian Dates (`NewModifiedJulianDateSplit`,
  `InstantFromModifiedJulianDateSplit`, `(ClockEpoch).ModifiedJulianDateSplit`),
  and CCSDS 301.0-B-4 CDS and CUC binary time codes
  (`DefaultCCSDSCDSDecodeOptions`, `CCSDSCDSPFieldFromByte`, `DecodeCCSDSCDS`,
  `EncodeCCSDSCDS`, `InstantFromCCSDSCDS`, `(ClockEpoch).ToCCSDSCDS`,
  `DefaultCCSDSCUCDecodeOptions`, `CCSDSCUCPFieldFromBytes`, `DecodeCCSDSCUC`,
  `EncodeCCSDSCUC`, `InstantFromCCSDSCUC`, `(ClockEpoch).ToCCSDSCUC`,
  `EngineErrorFamilyCCSDSTime`, `CCSDSTimeError`).
- **Media-corrected batch observables and direct DTED terrain stores**:
  `ObservableIonosphereKind`, `MediaPredictOptions`,
  `DefaultMediaPredictOptions`, `AppliedMediaCorrections`,
  `MediaPredictedObservables`, `PredictedObservableRow`,
  `MediaPredictedObservableRow`, `(*SP3).PredictObservablesBatchWithMedia`,
  `(*BroadcastEphemeris).PredictObservablesBatchWithMedia`,
  `(EphemerisSourceRef).PredictObservablesBatch`,
  `(EphemerisSourceRef).PredictObservablesBatchWithMedia`,
  `MMapTerrainFromDTEDTileList`, and `MMapTerrainFromDTEDTree`.
- **Non-Earth body-fixed frames, binary PCK, lunar frames, and surface observers**:
  frame-tagged positions and states (`BodyFixedFrame`, `IAUBodyFixedFrame`,
  `MoonPABodyFixedFrame`, `MoonMEBodyFixedFrame`, `PCKBodyFixedFrame`,
  `BodyFixedPositionKm`, `BodyFixedStateKm`, `BodyInertialPositionKm`,
  `BodyInertialStateKm`), IAU WGCCRE 2015 orientations (`IAUBody`,
  `IAUBodies`, `IAUBodyFromNAIFID`, `IAUOrientation`, `IAUOrientationByNAIFID`,
  `IAUOrientationAnglesAt`, `BodyOrientation`), NAIF binary PCK kernels
  (`ParseBinaryPCK`, `LoadBinaryPCK`, `BinaryPCK`, `NewBinaryPCKKernels`,
  `BinaryPCKKernels`), lunar Principal-Axis and Mean-Earth frames
  (`MoonFrameSeries`, `MoonPAToMEMatrix`, `MoonMEToPAMatrix`,
  `MoonPAToMEPosition`, `MoonMEToPAPosition`, `MoonPAToMEState`,
  `MoonMEToPAState`, `MoonPAToMEOrientation`, `MoonMEToPAOrientation`,
  `MoonPAOrientationFromPCK`, `MoonMEOrientationFromPCK`,
  `MoonPAOrientationFromKernels`, `MoonMEOrientationFromKernels`), ellipsoids
  (`BodyEllipsoidSphere`, `BodyEllipsoidOblate`, `BodyEllipsoidTriaxial`,
  `BodyEllipsoidFromFlattening`, `BodyEllipsoidFromIAUBody`), planetocentric
  and planetographic coordinates (`PlanetocentricFromRadians`,
  `PlanetocentricToBodyFixed`, `BodyFixedToPlanetocentric`,
  `PlanetocentricSurfaceToBodyFixed`, `PositiveLongitudeSense`,
  `PlanetographicFromDegrees`, `PlanetographicToBodyFixed`,
  `BodyFixedToPlanetographic`), sub-observer points
  (`SubObserverPointOnBody`), illumination angles
  (`SurfaceIlluminationAngles`), and surface observations
  (`BodySurfaceObserver`, `BodyObserveOptions`, `ObserveFromBodySurfaceSPK`,
  `ObserveFromBodySurfaceSPKKernels`, `ObserveFromBodySurfaceBarycentricState`,
  `ObserveFromBodySurfaceDirect`, `BodyObserveError.SpeedLimit`).
- **BeiDou CNAV-1/2/3 and NavIC L1 records**: `ModernBroadcastRecord`,
  `ParseRINEXNavModernRecords`, `ModernBroadcastRecordFromRINEX`,
  `EncodeRINEXNavV4Modern`, `BroadcastEphemerisFromModernRecords`,
  `(*BroadcastEphemeris).ExtendModernRecords`, `ModernRecords`,
  `SelectModernRecordAt`, `SelectModernByIssueAt`,
  `(BroadcastGroupDelays).TryBeiDouCodeDelayM`, the B1C, B2a, and B2b BeiDou
  codes (`BeiDouSPPSignalB1CData` through `BeiDouSPPSignalB2BI`), and
  `NavMessagePreferLegacy`/`NavMessagePreferModern`.
- **Positioning inputs**: `SolveDGNSSPositionV2` (DGNSS from `SPPInputsV2`
  with the robust loss and GLONASS channels), `SPPConfig.PseudorangeCode`
  (single-frequency or ionosphere-free code on every solve that takes an
  `SPPConfig`), `EmissionMediaOptions` V2 fields (`TropoMappingModel`,
  `TropoVMF1Ah`, `TropoVMF1Aw`, `IonosphereKind`, `KlobucharAlpha`,
  `KlobucharBeta`, `GalileoNeQuickAI0`, `GalileoNeQuickAI1`,
  `GalileoNeQuickAI2`, `IONEX`, `IONEXPolicyEnabled`, `IONEXPolicy`),
  single-query IONEX receiver height (`(*IONEX).SlantDelayAtHeight`,
  `SlantDelayWithPolicyAtHeight`, `SlantDelayWithSlantPolicyAtHeight`,
  `SlantDelayAtInstantAtHeight`, `SlantDelayAtInstantWithPolicyAtHeight`),
  altitude-scaled zenith wet delay and split-JD VMF1 mapping
  (`TropoZenithModel`, `ZWDProfile`, `TropoZenithOptions`, `ZWDSlantOptions`,
  `DefaultZWDProfile`, `DefaultTropoZenithOptions`, `DefaultZWDSlantOptions`,
  `TropoZenithDelayWithOptions`, `ZWDZenithWetDelay`, `TropoZWDDelayXYZ`,
  `TropoMappingFactorsWithOptions`, `TropoMappingFactorsCheckedWithOptions`),
  V3 SPP/DGNSS/Doppler/static solves (`SolveSPPBatchSerialV3`,
  `SolveSPPBatchParallelV3`, `SolveSPPBatchV3Serial` with per-epoch solve
  policy, `SolveSPPV3AtExactEpoch`,
  `SolveSPPWithDopplerVelocityV3`, `SolveBroadcastWithDopplerVelocityV3`,
  `SolveDGNSSPositionV3`, `StaticPositionEpochV3`, `StaticPositionEpochV3Init`,
  `SolveStaticPositionSP3V3`, `SolveStaticPositionBroadcastV3`), and V3
  RINEX/RTCM signal-policy and satellite-filter assembly (`SignalPolicyEntry`,
  `RINEXSPPOptionsV3`, `RINEXSPPOptionsV3Init`, `SPPInputsFromRINEXObsV3`,
  `SolveSPPFromRINEXObsV3`, `SPPInputsFromRINEXObsWithSourceV3`,
  `SolveSPPFromRINEXObsWithSourceV3`, `SPPInputsFromRTCMMSMV2`), and
  assembled epochs as `SPPInputsV3` with their Galileo NeQuick-G
  coefficients, QZSS clock, and troposphere model
  (`(*RINEXSPPInputs).EpochInputsV3`).
- **Conjunctions, orbit fitting, fusion, SP3 continuity, and space-weather policies**:
  per-side default covariances and RTN process noise (`TCAPCOptionsV2`,
  `DefaultTCAPCOptionsV2`, `TCACollisionProbabilityV2`,
  `FindTCAConjunctionsV2`, `ScreenTCAConjunctionsFromTLECatalogV2`,
  `DefaultTCAPropagatedCovariancePCOptionsV2`,
  `TCAPropagatedCovariancePCOptions.ProcessNoise`), V3 orbit-fit geometry
  thresholds (`OrbitFitOptionsV2.GeometryThresholds`,
  `OrbitFitOptionsV3Defaults`, `OrbitFitOptionsV3TrustRegion`, and the custom
  gap fit of `SP3OrbitEvents` through `GapFitOptions.Fit`), full INS/GNSS
  `FusionFilterConfig` options (`FusionConingCorrection`, `FusionIMUModel`,
  `FusionMechanizationConfig`, `FusionFixStatusWeighting`,
  `FusionYangPredictionAdaptiveFactor`, `FusionStationaryDetectorConfig`,
  `FusionStationaryUpdateConfig`, `FusionNonHolonomicConstraintConfig`,
  `FusionUKFTransform`), `SP3MergeOptions.VerifyContinuity`, and
  policy-attached space-weather tables (`(*SpaceWeatherTable).WithPolicy`,
  `(*SpaceWeatherTable).Policy`, `NewSourcedDragForceWithPolicy`,
  `EstimateDecayWithSpaceWeatherTableAndPolicy`,
  `EstimateDecayWithSourcePolicyAndContext`).

## Ownership, concurrency, and I/O

Go owns HTTP clients, sockets, TLS, retries, filesystem paths, transport
decompression, and presentation adapters. The native library decides which
redirects a download may follow and where a credential may go, and it locks,
publishes and prunes the product cache. Pass downloaded or read
data to the binding as byte slices. The binding copies data needed for a C
call; the C library does not retain Go pointers after the call returns.

Owning C handles have an explicit, idempotent `Close` method. Call `Close` when
the handle is no longer needed, even though the binding also has a garbage
collection cleanup backstop. Where a handle documents concurrent use with
`Close`, an operation can finish with its retained data or return `ErrClosed`
if the handle closes first.

Read-only operations on a live handle may be shared when the type documents
that behavior. Mutating operations and `Close` are serialized per handle.
Errors are read immediately on the same OS thread as the fallible C call
because the C error detail is thread-local.

### Error handling

Fallible operations using the general C status contract return a `*StatusError` on native failure; operation-specific failures may return dedicated types such as `*SelectionError` or `*FDEUnresolvedError`. Use `errors.As` to inspect supported error types:

```go
var statusErr *sidereon.StatusError
if errors.As(err, &statusErr) {
	// Status code, stable status name, and same-call diagnostic detail:
	fmt.Printf("status %s (%d): %s\n", statusErr.Text, statusErr.Code, statusErr.Detail)

	// Access Schema 1 generic engine error details when present:
	if engErr := statusErr.Engine; engErr != nil {
		fmt.Printf("engine error family=%s (%d) op=%s kind=%s\n",
			engErr.FamilyName, engErr.Family, engErr.Operation, engErr.Kind)
		// Access raw payload bytes or unmarshal structured fields:
		// engErr.UnmarshalFields(&customFields)
	}
}
```

- **Lossless payload & partial capture**: `EngineError` preserves raw JSON fields (`Fields`) and complete payload bytes (`Payload`) without truncating future variants or rounding integer lexemes. If diagnostic capture or payload decoding encounters an issue, partial error data is retained on `EngineError` alongside `CaptureError`.
- **Batch SPP row errors**: `batch.EngineError(i)` returns a row-owned `*EngineError` for failed epochs (and `nil, nil` for successful epochs) directly from the batch handle, avoiding transient thread-local storage races. Calling `batch.Solution(i)` on a failed epoch returns `StatusSolve` with the row cause attached to `statusErr.Engine`.
- **Thread-local reset**: Generic error state is stored per OS thread, and `sidereon.ClearEngineError()` only clears the executing OS thread. Ordinary wrapper calls already capture errors and reset generic state at operation entry, and owned error records remain valid. For a deliberate cross-call native TLS sequence, the caller must hold `runtime.LockOSThread()` and `defer runtime.UnlockOSThread()`.

## Versioning

Go, C, and the canonical Sidereon engine release in lockstep: a published
`v4.19.0` Go module uses the matching C header macros and static library for
`4.19.0`. Go semantic import versioning requires the module path to carry the
major version from 2 onward, so the module path is
`sidereon.dev/go/v4` and each later major version moves
the suffix with it (`/v5`, ...), whether or not the Go API itself changed.
The package name stays `sidereon`.

## License

The Go module is MIT licensed; see [LICENSE](LICENSE). The statically linked C
library and its dependencies have additional attributions in
[THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md).
