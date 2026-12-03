package native

type RTKLIBEpoch struct {
	WholeJ2000S int64
	FractionS   float64
}

type RTKLIBSPPOptions struct {
	ElevationMaskRad float64
	FaultExclusion   uint32
}

type RTKLIBSPPInputs struct {
	Observations     []SPPObservation
	InitialPositionM [3]float64
	Ionosphere       bool
	Troposphere      bool
	KlobucharAlpha   [4]float64
	KlobucharBeta    [4]float64
	PseudorangeCode  uint32
}

type RTKLIBSPPSolution struct {
	PositionM         [3]float64
	GPSClockS         float64
	InterSystemClockS [5]float64
	UsedSatellites    []string
	ResidualsM        []float64
	VariancesM2       []float64
	ChiSquare         float64
	DOP               Dop
	Iterations        uint64
	Excluded          string
	HasExcluded       bool
}

type AzimuthElevationRad struct {
	AzimuthRad   float64
	ElevationRad float64
}
