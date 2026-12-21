//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type OrbitFitOptions struct {
	ForceModel                                       uint32
	ForceComponents                                  ForceModelComponents
	MuKm3PerS2Enabled                                bool
	MuKm3PerS2                                       float64
	Integrator                                       uint32
	AbsTol, RelTol, InitialStepS, MinStepS, MaxStepS float64
	MaxSteps                                         uint32
	SolverGTol, SolverFTol, SolverXTol               float64
	SolverMaxNFEV, MinLedgerSamples                  int
	HasDrag                                          bool
	Drag                                             DragParameters
}

type OrbitFitOptionsV2 struct {
	Base               OrbitFitOptions
	Estimator          uint32
	LinearSolve        uint32
	HasExplicitMethod  bool
	ExplicitMethod     uint32
	GeometryThresholds *GeometryQualityThresholds
}

type OrbitFitCovariance struct {
	Kind   uint32
	Matrix [36]float64
}

type OrbitFitSolution struct {
	Satellite             string
	InitialState          CartesianState
	Covariance            OrbitFitCovariance
	GeometryQuality       GeometryQuality
	SeedRMS3DM, FitRMS3DM float64
	Iterations            int
}

type OrbitResidualStats struct {
	RadialRMSM, AlongRMSM, CrossRMSM, RMS3DM float64
	N                                        int
	LowSampleCount                           bool
}

type OrbitSatelliteResidualEntry struct {
	Satellite string
	Stats     OrbitResidualStats
}

type OrbitConstellationResidualEntry struct {
	System uint32
	Stats  OrbitResidualStats
}

type OrbitArcSpan struct {
	TimeScale                         uint32
	StartJ2000S, EndJ2000S, DurationS float64
}

type OrbitFitReport struct{}

func FitSP3PreciseOrbit(*SP3, string, *OrbitFitOptions) (*OrbitFitReport, error) {
	return nil, unavailable()
}
func FitSP3ECEFPreciseOrbit(*SP3, string, *OrbitFitOptions) (*OrbitFitReport, error) {
	return nil, unavailable()
}
func FitSP3ECEFPreciseOrbits(*SP3, []string, *OrbitFitOptions, bool) (*OrbitFitReport, error) {
	return nil, unavailable()
}
func FitPreciseEphemerisSamples([]PreciseEphemerisSample, string, *OrbitFitOptions) (*OrbitFitReport, error) {
	return nil, unavailable()
}
func OrbitFitOptionsDefaults() (OrbitFitOptions, error) {
	return OrbitFitOptions{}, unavailable()
}
func DefaultOrbitFitEstimator() uint32 { panic(unavailable()) }
func DefaultTrustRegionSolve() uint32  { panic(unavailable()) }
func OrbitFitOptionsV2Defaults() (OrbitFitOptionsV2, error) {
	return OrbitFitOptionsV2{}, unavailable()
}
func OrbitFitOptionsV2TrustRegion(uint32) (OrbitFitOptionsV2, error) {
	return OrbitFitOptionsV2{}, unavailable()
}
func OrbitFitOptionsV3Defaults() (OrbitFitOptionsV2, error) {
	return OrbitFitOptionsV2{}, unavailable()
}
func OrbitFitOptionsV3TrustRegion(uint32) (OrbitFitOptionsV2, error) {
	return OrbitFitOptionsV2{}, unavailable()
}
func FitSP3PreciseOrbitV2(*SP3, string, *OrbitFitOptionsV2, bool, PropagationEnvironment) (*OrbitFitReport, error) {
	return nil, unavailable()
}
func FitSP3ECEFPreciseOrbitsV2(*SP3, []string, *OrbitFitOptionsV2, bool, PropagationEnvironment) (*OrbitFitReport, error) {
	return nil, unavailable()
}
func FitPreciseEphemerisSamplesV2([]PreciseEphemerisSample, string, *OrbitFitOptionsV2, PropagationEnvironment) (*OrbitFitReport, error) {
	return nil, unavailable()
}
func (*OrbitFitReport) ArcSpan() (OrbitArcSpan, error) {
	return OrbitArcSpan{}, unavailable()
}
func (*OrbitFitReport) Close() error {
	return nil
}
func (*OrbitFitReport) ConstellationLedger() ([]OrbitConstellationResidualEntry, error) {
	return nil, unavailable()
}
func (*OrbitFitReport) Fits() ([]OrbitFitSolution, error) {
	return nil, unavailable()
}
func (*OrbitFitReport) SatelliteLedger() ([]OrbitSatelliteResidualEntry, error) {
	return nil, unavailable()
}
