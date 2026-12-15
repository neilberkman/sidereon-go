package native

// TEC model constants from the vendored header.
const (
	TecDefaultIonosphericShellHeightM = 350000.0
	TecElectronsPerTECUM2             = 1.0e16
	TecGroupDelayCoefficient          = 4.0308e17
)

type PppDualFrequencyObservation struct {
	SatelliteID, AmbiguityID         string
	P1M, P2M, Phi1Cycles, Phi2Cycles float64
	F1Hz, F2Hz                       float64
	HasLLI1                          bool
	LLI1                             int64
	HasLLI2                          bool
	LLI2                             int64
}

type TecConfig struct{ ShellHeightM, EarthRadiusM float64 }

type TecObservation struct {
	Observation              PppDualFrequencyObservation
	ElevationRad, AzimuthRad float64
}

type TecEpoch struct {
	TimeS, ReceiverLatitudeRad, ReceiverLongitudeRad float64
	Observations                                     []TecObservation
}

type TecPiercePoint struct {
	LatitudeRad, LongitudeRad, LatitudeDeg, LongitudeDeg float64
	EarthCentralAngleRad, ShellHeightM                   float64
}

type TecEstimateSample struct {
	TimeS, ElevationRad, AzimuthRad                 float64
	CodeGeometryFreeM, PhaseGeometryFreeM           float64
	CodeSlantTECU, PhaseSlantTECU, LeveledSlantTECU float64
	MappingFunction, VerticalTECU                   float64
	PiercePoint                                     TecPiercePoint
}

type TecLevelingSample struct{ CodeSlantTECU, PhaseSlantTECU, ElevationRad float64 }

type TecLeveledSample struct {
	CodeSlantTECU, PhaseSlantTECU, LeveledSlantTECU float64
	MappingFunction, VerticalTECU                   float64
}

type TecSlantInfo struct{ GeometryFreeM, SlantTECU float64 }
