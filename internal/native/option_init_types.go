package native

type SPPRobustDefaults struct {
	HuberK, ScaleFloorM float64
	MaxOuter            int
	OuterToleranceM     float64
}

type SignalDefaults struct {
	SampleRateHz                              float64
	NumSamples                                int
	DopplerMinHz, DopplerMaxHz, DopplerStepHz float64
	DopplerHz, CodePhaseChips, CodeDopplerHz  float64
}

type NTRIPDefaults struct {
	Port    uint16
	Version uint32
}

type StationTideDefaults struct {
	SolidEarthTide, PoleTide bool
	Constants, ValidityMode  uint32
}

type GeodeticTrajectoryModelDefaults struct{ IncludeAnnual, IncludeSemiannual bool }

type InertialSimulationDefaults struct {
	Output uint32
	Seed   uint64
}
