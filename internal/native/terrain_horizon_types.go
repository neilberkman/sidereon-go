package native

import "fmt"

const (
	HorizonStationKindITRFValue              uint32 = 0
	HorizonStationKindGeodeticValue          uint32 = 1
	HorizonStationKindTerrainSurfaceRadValue uint32 = 2
	HorizonStationKindTerrainSurfaceDegValue uint32 = 3

	HorizonCoverageRequireCompleteValue uint32 = 0
	HorizonCoverageAllowPartialValue    uint32 = 1

	HorizonSectorStatusKnownValue          uint32 = 0
	HorizonSectorStatusAllSamplesVoidValue uint32 = 1
	HorizonSectorStatusMissingTileValue    uint32 = 2
	HorizonSectorStatusGeoidNoDataValue    uint32 = 3
	HorizonSectorStatusUnknownValue        uint32 = 255

	HorizonVerdictBlockedValue uint32 = 0
	HorizonVerdictClearValue   uint32 = 1
	HorizonVerdictUnknownValue uint32 = 2

	HorizonMaskErrorNoneValue                        uint32 = 0
	HorizonMaskErrorInvalidInputValue                uint32 = 1
	HorizonMaskErrorUndefinedLocalFrameValue         uint32 = 2
	HorizonMaskErrorMissingTileValue                 uint32 = 3
	HorizonMaskErrorTerrainValue                     uint32 = 4
	HorizonMaskErrorStationElevationUnavailableValue uint32 = 5
	HorizonMaskErrorGeoidNoDataValue                 uint32 = 6
	HorizonMaskErrorStationGeoidNoDataValue          uint32 = 7
	HorizonMaskErrorSampleCountOverflowValue         uint32 = 8
	HorizonMaskErrorCoincidentSampleValue            uint32 = 9
	HorizonMaskErrorNonFiniteSampleValue             uint32 = 10
	HorizonMaskErrorUnknownValue                     uint32 = 255
)

// HorizonMaskError retains the typed terrain-horizon failure kind captured from
// the same native call.
type HorizonMaskError struct {
	Kind    uint32
	Message string
}

func (e *HorizonMaskError) Error() string {
	if e == nil {
		return "sidereon: horizon mask error"
	}
	if e.Message != "" {
		return e.Message
	}
	return fmt.Sprintf("sidereon: horizon mask error (kind %d)", e.Kind)
}

// HorizonStation identifies a station in ITRF, geodetic, or terrain-surface coordinates.
type HorizonStation struct {
	Kind        uint32
	Coordinates [3]float64
}

// HorizonMaskOptions configures terrain-horizon computation.
type HorizonMaskOptions struct {
	AzimuthStepDeg     float64
	MinRangeM          float64
	MaxRangeM          float64
	RangeStepM         float64
	AntennaHeightM     float64
	Interpolation      uint32
	Coverage           uint32
	GeoidGrid          *GeoidGrid
	EGM96FifteenMinute *EGM96FifteenMinuteGeoid
}

// HorizonSector holds one azimuth sector of a computed terrain horizon.
type HorizonSector struct {
	AzimuthRad       float64
	AzimuthDeg       float64
	Status           uint32
	ElevationRad     float64
	RangeM           float64
	HorizontalRangeM float64
	LatIndex         int32
	LonIndex         int32
}
