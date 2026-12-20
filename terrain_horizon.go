package sidereon

import (
	"fmt"

	"sidereon.dev/go/v4/internal/native"
)

// HorizonStationKind selects how HorizonStation coordinates are interpreted.
type HorizonStationKind uint32

const (
	// HorizonStationITRF interprets coordinates as ITRF [x, y, z] metres.
	HorizonStationITRF HorizonStationKind = HorizonStationKind(native.HorizonStationKindITRFValue)
	// HorizonStationGeodetic interprets coordinates as WGS84 [latitudeRad, longitudeRad, heightM].
	HorizonStationGeodetic HorizonStationKind = HorizonStationKind(native.HorizonStationKindGeodeticValue)
	// HorizonStationTerrainSurfaceRad places the station on the terrain surface at [latitudeRad, longitudeRad].
	HorizonStationTerrainSurfaceRad HorizonStationKind = HorizonStationKind(native.HorizonStationKindTerrainSurfaceRadValue)
	// HorizonStationTerrainSurfaceDeg places the station on the terrain surface at [latitudeDeg, longitudeDeg].
	HorizonStationTerrainSurfaceDeg HorizonStationKind = HorizonStationKind(native.HorizonStationKindTerrainSurfaceDegValue)
)

// HorizonStation identifies the observer position for terrain horizon computation.
type HorizonStation struct {
	// Kind selects the coordinate convention of Coordinates.
	Kind HorizonStationKind
	// Coordinates holds [x, y, z] metres for ITRF, [latRad, lonRad, heightM] for geodetic, or [lat, lon, 0] for terrain surface.
	Coordinates [3]float64
}

// HorizonStationFromITRF constructs a terrain-horizon station from ITRF coordinates in metres.
func HorizonStationFromITRF(xM, yM, zM float64) HorizonStation {
	return HorizonStation{Kind: HorizonStationITRF, Coordinates: [3]float64{xM, yM, zM}}
}

// HorizonStationFromGeodetic constructs a terrain-horizon station from WGS84 geodetic coordinates in radians and metres.
func HorizonStationFromGeodetic(latitudeRad, longitudeRad, ellipsoidalHeightM float64) HorizonStation {
	return HorizonStation{Kind: HorizonStationGeodetic, Coordinates: [3]float64{latitudeRad, longitudeRad, ellipsoidalHeightM}}
}

// HorizonStationFromTerrainSurfaceRad constructs a terrain-surface station from latitude and longitude in radians.
func HorizonStationFromTerrainSurfaceRad(latitudeRad, longitudeRad float64) HorizonStation {
	return HorizonStation{Kind: HorizonStationTerrainSurfaceRad, Coordinates: [3]float64{latitudeRad, longitudeRad, 0}}
}

// HorizonStationFromTerrainSurfaceDeg constructs a terrain-surface station from latitude and longitude in degrees.
func HorizonStationFromTerrainSurfaceDeg(latitudeDeg, longitudeDeg float64) HorizonStation {
	return HorizonStation{Kind: HorizonStationTerrainSurfaceDeg, Coordinates: [3]float64{latitudeDeg, longitudeDeg, 0}}
}

// HorizonCoveragePolicy selects whether missing tiles, void postings, or geoid gaps fail the mask or mark sectors unknown.
type HorizonCoveragePolicy uint32

const (
	// HorizonCoverageRequireComplete returns an error when any sector encounters a missing tile, void sample, or geoid gap.
	HorizonCoverageRequireComplete HorizonCoveragePolicy = HorizonCoveragePolicy(native.HorizonCoverageRequireCompleteValue)
	// HorizonCoverageAllowPartial records missing tiles, void samples, and geoid gaps as unknown sectors.
	HorizonCoverageAllowPartial HorizonCoveragePolicy = HorizonCoveragePolicy(native.HorizonCoverageAllowPartialValue)
)

// HorizonMaskOptions configures azimuth sampling, range stepping, antenna height, interpolation, coverage, and geoid model.
// Supply at most one of GeoidGrid or EGM96FifteenMinute; leaving both nil uses the embedded one-degree EGM96 geoid.
type HorizonMaskOptions struct {
	// AzimuthStepDeg is the angular width of each azimuth sector in degrees.
	AzimuthStepDeg float64
	// MinRangeM is the minimum horizontal search distance from the station in metres.
	MinRangeM float64
	// MaxRangeM is the maximum horizontal search distance from the station in metres.
	MaxRangeM float64
	// RangeStepM is the radial sample spacing along each ray in metres.
	RangeStepM float64
	// AntennaHeightM is the vertical offset above the station surface in metres.
	AntennaHeightM float64
	// Interpolation selects nearest-posting or bilinear DTED interpolation.
	Interpolation DTEDInterpolation
	// Coverage selects complete-coverage refusal or partial-coverage unknown sectors.
	Coverage HorizonCoveragePolicy
	// GeoidGrid optionally supplies a custom geoid grid for orthometric-to-ellipsoidal conversion.
	GeoidGrid *GeoidGrid
	// EGM96FifteenMinute optionally supplies a loaded WW15MGH.DAC 15-arcminute EGM96 geoid handle.
	EGM96FifteenMinute *EGM96FifteenMinuteGeoid
}

// HorizonSectorStatus classifies whether a horizon sector has a known limiting elevation or why it is unknown.
type HorizonSectorStatus uint32

const (
	// HorizonSectorKnown indicates ElevationRad, RangeM, and HorizontalRangeM are populated.
	HorizonSectorKnown HorizonSectorStatus = HorizonSectorStatus(native.HorizonSectorStatusKnownValue)
	// HorizonSectorAllSamplesVoid indicates every terrain sample along the sector ray was void.
	HorizonSectorAllSamplesVoid HorizonSectorStatus = HorizonSectorStatus(native.HorizonSectorStatusAllSamplesVoidValue)
	// HorizonSectorMissingTile indicates a required DTED tile was missing; LatIndex and LonIndex name the tile.
	HorizonSectorMissingTile HorizonSectorStatus = HorizonSectorStatus(native.HorizonSectorStatusMissingTileValue)
	// HorizonSectorGeoidNoData indicates the geoid grid had a no-data posting along the sector ray.
	HorizonSectorGeoidNoData HorizonSectorStatus = HorizonSectorStatus(native.HorizonSectorStatusGeoidNoDataValue)
	// HorizonSectorUnknown preserves a future unknown status code.
	HorizonSectorUnknown HorizonSectorStatus = HorizonSectorStatus(native.HorizonSectorStatusUnknownValue)
)

// HorizonSector holds the computed horizon result for one azimuth sector.
type HorizonSector struct {
	// AzimuthRad is the sector centre azimuth in radians clockwise from north.
	AzimuthRad float64
	// AzimuthDeg is the sector centre azimuth in degrees clockwise from north.
	AzimuthDeg float64
	// Status reports whether the limiting point is known or why it is unknown.
	Status HorizonSectorStatus
	// ElevationRad is the limiting terrain elevation angle in radians when Status is HorizonSectorKnown.
	ElevationRad float64
	// RangeM is the 3D slant range to the limiting point in metres when Status is HorizonSectorKnown.
	RangeM float64
	// HorizontalRangeM is the horizontal ground range to the limiting point in metres when Status is HorizonSectorKnown.
	HorizontalRangeM float64
	// LatIndex is the integer-degree latitude index of the missing tile when Status is HorizonSectorMissingTile.
	LatIndex int32
	// LonIndex is the integer-degree longitude index of the missing tile when Status is HorizonSectorMissingTile.
	LonIndex int32
}

// HorizonVerdict classifies a line of sight against a computed HorizonMask.
type HorizonVerdict uint32

const (
	// HorizonVerdictBlocked indicates the line of sight lies at or below the terrain horizon.
	HorizonVerdictBlocked HorizonVerdict = HorizonVerdict(native.HorizonVerdictBlockedValue)
	// HorizonVerdictClear indicates the line of sight clears the terrain horizon.
	HorizonVerdictClear HorizonVerdict = HorizonVerdict(native.HorizonVerdictClearValue)
	// HorizonVerdictUnknown indicates the matching sector has unknown terrain or geoid coverage.
	HorizonVerdictUnknown HorizonVerdict = HorizonVerdict(native.HorizonVerdictUnknownValue)
)

// HorizonMaskErrorKind identifies a typed terrain-horizon refusal.
type HorizonMaskErrorKind uint32

const (
	// HorizonMaskErrorNone indicates no terrain-horizon failure was recorded.
	HorizonMaskErrorNone HorizonMaskErrorKind = HorizonMaskErrorKind(native.HorizonMaskErrorNoneValue)
	// HorizonMaskErrorInvalidInput reports an invalid station, option, or query argument.
	HorizonMaskErrorInvalidInput HorizonMaskErrorKind = HorizonMaskErrorKind(native.HorizonMaskErrorInvalidInputValue)
	// HorizonMaskErrorUndefinedLocalFrame reports a station where the local ENU frame is undefined.
	HorizonMaskErrorUndefinedLocalFrame HorizonMaskErrorKind = HorizonMaskErrorKind(native.HorizonMaskErrorUndefinedLocalFrameValue)
	// HorizonMaskErrorMissingTile reports a missing DTED tile under HorizonCoverageRequireComplete.
	HorizonMaskErrorMissingTile HorizonMaskErrorKind = HorizonMaskErrorKind(native.HorizonMaskErrorMissingTileValue)
	// HorizonMaskErrorTerrain reports a DTED or terrain-store lookup error along a ray.
	HorizonMaskErrorTerrain HorizonMaskErrorKind = HorizonMaskErrorKind(native.HorizonMaskErrorTerrainValue)
	// HorizonMaskErrorStationElevationUnavailable reports that a terrain-surface station height could not be read.
	HorizonMaskErrorStationElevationUnavailable HorizonMaskErrorKind = HorizonMaskErrorKind(native.HorizonMaskErrorStationElevationUnavailableValue)
	// HorizonMaskErrorGeoidNoData reports a geoid no-data posting along a ray under HorizonCoverageRequireComplete.
	HorizonMaskErrorGeoidNoData HorizonMaskErrorKind = HorizonMaskErrorKind(native.HorizonMaskErrorGeoidNoDataValue)
	// HorizonMaskErrorStationGeoidNoData reports a geoid no-data posting under a terrain-surface station.
	HorizonMaskErrorStationGeoidNoData HorizonMaskErrorKind = HorizonMaskErrorKind(native.HorizonMaskErrorStationGeoidNoDataValue)
	// HorizonMaskErrorSampleCountOverflow reports a ray or sector sample count exceeding limits.
	HorizonMaskErrorSampleCountOverflow HorizonMaskErrorKind = HorizonMaskErrorKind(native.HorizonMaskErrorSampleCountOverflowValue)
	// HorizonMaskErrorCoincidentSample reports a ray sample coincident with the observer position.
	HorizonMaskErrorCoincidentSample HorizonMaskErrorKind = HorizonMaskErrorKind(native.HorizonMaskErrorCoincidentSampleValue)
	// HorizonMaskErrorNonFiniteSample reports a non-finite terrain or geometry sample.
	HorizonMaskErrorNonFiniteSample HorizonMaskErrorKind = HorizonMaskErrorKind(native.HorizonMaskErrorNonFiniteSampleValue)
	// HorizonMaskErrorUnknown preserves an unrecognized future error kind.
	HorizonMaskErrorUnknown HorizonMaskErrorKind = HorizonMaskErrorKind(native.HorizonMaskErrorUnknownValue)
)

// HorizonMaskError retains the typed terrain-horizon failure kind captured on the same native call.
type HorizonMaskError struct {
	// Kind identifies the terrain-horizon refusal category.
	Kind HorizonMaskErrorKind
	// Message carries the native diagnostic text with coordinates and sample details.
	Message string
}

// Error returns the HorizonMaskError diagnostic message.
func (e *HorizonMaskError) Error() string {
	if e == nil {
		return "sidereon: horizon mask error"
	}
	if e.Message != "" {
		return e.Message
	}
	return fmt.Sprintf("sidereon: horizon mask error (kind %d)", e.Kind)
}

// HorizonMask owns an immutable native terrain horizon independent of the
// terrain and geoid handles used to build it. Read methods may run
// concurrently. Close is idempotent. The handle must not be copied after first use.
type HorizonMask struct {
	_      noCopy
	native *native.HorizonMask
}

// DefaultHorizonMaskOptions returns the engine default options for terrain-horizon computation.
func DefaultHorizonMaskOptions() (HorizonMaskOptions, error) {
	v, err := native.DefaultHorizonMaskOptions()
	if err != nil {
		return HorizonMaskOptions{}, publicError(err)
	}
	return HorizonMaskOptions{
		AzimuthStepDeg: v.AzimuthStepDeg,
		MinRangeM:      v.MinRangeM,
		MaxRangeM:      v.MaxRangeM,
		RangeStepM:     v.RangeStepM,
		AntennaHeightM: v.AntennaHeightM,
		Interpolation:  DTEDInterpolation(v.Interpolation),
		Coverage:       HorizonCoveragePolicy(v.Coverage),
	}, nil
}

func nativeHorizonMaskOptions(options *HorizonMaskOptions) (*native.HorizonMaskOptions, error) {
	if options == nil {
		return nil, nil
	}
	out := &native.HorizonMaskOptions{
		AzimuthStepDeg: options.AzimuthStepDeg,
		MinRangeM:      options.MinRangeM,
		MaxRangeM:      options.MaxRangeM,
		RangeStepM:     options.RangeStepM,
		AntennaHeightM: options.AntennaHeightM,
		Interpolation:  uint32(options.Interpolation),
		Coverage:       uint32(options.Coverage),
	}
	if options.GeoidGrid != nil {
		if options.GeoidGrid.native == nil {
			return nil, ErrClosed
		}
		out.GeoidGrid = options.GeoidGrid.native
	}
	if options.EGM96FifteenMinute != nil {
		if options.EGM96FifteenMinute.native == nil {
			return nil, ErrClosed
		}
		out.EGM96FifteenMinute = options.EGM96FifteenMinute.native
	}
	return out, nil
}

func publicHorizonSector(v native.HorizonSector) HorizonSector {
	return HorizonSector{
		AzimuthRad:       v.AzimuthRad,
		AzimuthDeg:       v.AzimuthDeg,
		Status:           HorizonSectorStatus(v.Status),
		ElevationRad:     v.ElevationRad,
		RangeM:           v.RangeM,
		HorizontalRangeM: v.HorizontalRangeM,
		LatIndex:         v.LatIndex,
		LonIndex:         v.LonIndex,
	}
}

// TerrainHorizonFromDTED computes a terrain horizon mask from a DTED directory cache.
// Passing nil options uses the engine defaults.
func TerrainHorizonFromDTED(terrain *DTEDTerrain, station HorizonStation, options *HorizonMaskOptions) (*HorizonMask, error) {
	if terrain == nil || terrain.native == nil {
		return nil, ErrClosed
	}
	nOpts, err := nativeHorizonMaskOptions(options)
	if err != nil {
		return nil, err
	}
	handle, err := native.TerrainHorizonFromDTED(terrain.native, native.HorizonStation{
		Kind:        uint32(station.Kind),
		Coordinates: station.Coordinates,
	}, nOpts)
	if err != nil {
		return nil, publicError(err)
	}
	return &HorizonMask{native: handle}, nil
}

// HorizonMask computes a terrain horizon mask from this DTED cache.
func (t *DTEDTerrain) HorizonMask(station HorizonStation, options *HorizonMaskOptions) (*HorizonMask, error) {
	return TerrainHorizonFromDTED(t, station, options)
}

// TerrainHorizonFromMMap computes a terrain horizon mask from a memory-mapped terrain store.
// Passing nil options uses the engine defaults.
func TerrainHorizonFromMMap(terrain *MMapTerrain, station HorizonStation, options *HorizonMaskOptions) (*HorizonMask, error) {
	if terrain == nil || terrain.native == nil {
		return nil, ErrClosed
	}
	nOpts, err := nativeHorizonMaskOptions(options)
	if err != nil {
		return nil, err
	}
	handle, err := native.TerrainHorizonFromMmap(terrain.native, native.HorizonStation{
		Kind:        uint32(station.Kind),
		Coordinates: station.Coordinates,
	}, nOpts)
	if err != nil {
		return nil, publicError(err)
	}
	return &HorizonMask{native: handle}, nil
}

// HorizonMask computes a terrain horizon mask from this memory-mapped terrain store.
func (t *MMapTerrain) HorizonMask(station HorizonStation, options *HorizonMaskOptions) (*HorizonMask, error) {
	return TerrainHorizonFromMMap(t, station, options)
}

// Close releases the native horizon mask handle and is idempotent.
func (m *HorizonMask) Close() error {
	if m == nil || m.native == nil {
		return nil
	}
	return publicError(m.native.Close())
}

// Sectors returns all horizon sectors in ascending azimuth order.
func (m *HorizonMask) Sectors() ([]HorizonSector, error) {
	if m == nil || m.native == nil {
		return nil, ErrClosed
	}
	raw, err := m.native.Sectors()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]HorizonSector, len(raw))
	for i := range raw {
		out[i] = publicHorizonSector(raw[i])
	}
	return out, nil
}

// SectorAtAzimuthRad returns the nearest horizon sector for an azimuth in radians.
func (m *HorizonMask) SectorAtAzimuthRad(azimuthRad float64) (HorizonSector, error) {
	if m == nil || m.native == nil {
		return HorizonSector{}, ErrClosed
	}
	v, err := m.native.SectorAtAzimuth(azimuthRad, false)
	return publicHorizonSector(v), publicError(err)
}

// SectorAtAzimuthDeg returns the nearest horizon sector for an azimuth in degrees.
func (m *HorizonMask) SectorAtAzimuthDeg(azimuthDeg float64) (HorizonSector, error) {
	if m == nil || m.native == nil {
		return HorizonSector{}, ErrClosed
	}
	v, err := m.native.SectorAtAzimuth(azimuthDeg, true)
	return publicHorizonSector(v), publicError(err)
}

// VerdictRad classifies a look direction given in radians against the horizon mask.
func (m *HorizonMask) VerdictRad(azimuthRad, elevationRad float64) (HorizonVerdict, error) {
	if m == nil || m.native == nil {
		return 0, ErrClosed
	}
	v, err := m.native.Verdict(azimuthRad, elevationRad, false)
	return HorizonVerdict(v), publicError(err)
}

// VerdictDeg classifies a look direction given in degrees against the horizon mask.
func (m *HorizonMask) VerdictDeg(azimuthDeg, elevationDeg float64) (HorizonVerdict, error) {
	if m == nil || m.native == nil {
		return 0, ErrClosed
	}
	v, err := m.native.Verdict(azimuthDeg, elevationDeg, true)
	return HorizonVerdict(v), publicError(err)
}

// VerdictForTarget classifies an ITRF target position [x, y, z] in metres against the horizon mask.
func (m *HorizonMask) VerdictForTarget(targetM [3]float64) (HorizonVerdict, error) {
	if m == nil || m.native == nil {
		return 0, ErrClosed
	}
	v, err := m.native.VerdictForTarget(targetM)
	return HorizonVerdict(v), publicError(err)
}
