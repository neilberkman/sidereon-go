package native

const (
	TropoMappingModelNiellValue uint32 = 0
	TropoMappingModelVMF1Value  uint32 = 1
)

// ExactSatellitePass holds a full-precision pass with scale-tagged event instants.
type ExactSatellitePass struct {
	AOS             NativeClockEpoch
	LOS             NativeClockEpoch
	Culmination     NativeClockEpoch
	MaxElevationDeg float64
}

// ExactPassOptions configures full-precision pass finding and UT1 validity.
type ExactPassOptions struct {
	ElevationMaskDeg     float64
	StepSeconds          float64
	TimeToleranceSeconds float64
	PermissiveUT1        bool
}

// LookAngleOptions configures UT1 validity for instant look-angle queries.
type LookAngleOptions struct {
	PermissiveUT1 bool
}

// FleetExactPass pairs a constellation-order satellite index with a full-precision pass.
type FleetExactPass struct {
	SatelliteIndex int
	Pass           ExactSatellitePass
}

// TropoMappingOptions configures troposphere mapping at an RTKLIB epoch.
type TropoMappingOptions struct {
	Model  uint32
	VMF1Ah float64
	VMF1Aw float64
}
