//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type RtkRinexWideLaneFixedConfig struct {
	BaseM                [3]float64
	ArcOptions           RtkRinexDualArcOptions
	ReferenceMode        uint32
	ReferenceSatellite   string
	ReferencePerSystem   []RtkArcReferenceEntry
	Model                RtkMeasurementModel
	BaselinePriorSigmaM  float64
	AmbiguityPriorSigmaM float64
	InitialBaselineM     [3]float64
	UpdateOptions        RtkArcUpdateOptions
	FloatOptions         RtkFloatOptions
	FixedOptions         RtkFixedOptions
	ResidualOptions      RtkResidualValidationOptions
	ApplyTroposphere     bool
}

type RtkStaticArcConfigInput struct {
	Arc             RtkArcConfigInput
	FloatOptions    RtkFloatOptions
	FixedOptions    RtkFixedOptions
	ResidualOptions RtkResidualValidationOptions
}

type RtkStaticArcSolution struct{}

type RtkWideLaneFixedRinexMetadata struct {
	WideLaneFixed          bool
	WideLaneAmbiguityCount int
	DroppedCycleSlipCount  int
	SplitCycleSlipCount    int
}

type RtkWideLaneFixedRinexSolution struct{}

func RtkRinexStaticBaselineConfigInit() (RtkRinexStaticBaselineConfig, error) {
	return RtkRinexStaticBaselineConfig{}, unavailable()
}
func RtkRinexWideLaneFixedConfigInit() (RtkRinexWideLaneFixedConfig, error) {
	return RtkRinexWideLaneFixedConfig{}, unavailable()
}
func SolveStaticRtkArc([]RtkArcEpochInput, RtkStaticArcConfigInput) (*RtkStaticArcSolution, error) {
	return nil, unavailable()
}
func SolveStaticRinexRtkBaseline(EphemerisSourceRef, *RinexObs, *RinexObs, RtkRinexStaticBaselineConfig) (*RtkStaticArcSolution, error) {
	return nil, unavailable()
}

type RtkRinexWideLaneOptions struct {
	HasCycleSlip     bool
	CycleSlipPolicy  uint32
	CycleSlipOptions CycleSlipOptions
	WideLane         RtkWideLaneOptions
}

func RtkRinexWideLaneOptionsInit() (RtkRinexWideLaneOptions, error) {
	return RtkRinexWideLaneOptions{}, unavailable()
}

func SolveWideLaneFixedRinexRtkBaseline(EphemerisSourceRef, *RinexObs, *RinexObs, RtkRinexWideLaneFixedConfig, *RtkRinexWideLaneOptions) (*RtkWideLaneFixedRinexSolution, error) {
	return nil, unavailable()
}
func (*RtkStaticArcSolution) AmbiguityIDs() ([]string, error) {
	return nil, unavailable()
}
func (*RtkStaticArcSolution) AmbiguitySatellites() ([]RtkAmbiguitySatellite, error) {
	return nil, unavailable()
}
func (*RtkStaticArcSolution) Close() error {
	return nil
}
func (*RtkStaticArcSolution) DroppedSatellites() ([]string, error) {
	return nil, unavailable()
}
func (*RtkStaticArcSolution) ElevationMaskConverged() (bool, error) {
	return false, unavailable()
}
func (*RtkStaticArcSolution) ElevationMaskedSatellites() ([]string, error) {
	return nil, unavailable()
}
func (*RtkStaticArcSolution) FixedAmbiguities() ([]RtkFixedAmbiguity, error) {
	return nil, unavailable()
}
func (*RtkStaticArcSolution) FixedBaselineECEF() ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func (*RtkStaticArcSolution) FixedFreeAmbiguities() ([]RtkAmbiguity, error) {
	return nil, unavailable()
}
func (*RtkStaticArcSolution) FixedMetadata() (RtkFixedMetadata, error) {
	return RtkFixedMetadata{}, unavailable()
}
func (*RtkStaticArcSolution) FloatAmbiguities() ([]RtkAmbiguity, error) {
	return nil, unavailable()
}
func (*RtkStaticArcSolution) FloatBaselineECEF() ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func (*RtkStaticArcSolution) FloatMetadata() (RtkFloatMetadata, error) {
	return RtkFloatMetadata{}, unavailable()
}
func (*RtkStaticArcSolution) GeometryQuality() (GeometryQuality, error) {
	return GeometryQuality{}, unavailable()
}
func (*RtkStaticArcSolution) References() ([]RtkArcReference, error) {
	return nil, unavailable()
}
func (*RtkStaticArcSolution) SplitCycleSlipArcs() ([]RtkArcSplitArc, error) {
	return nil, unavailable()
}
func (*RtkWideLaneArcSolution) DroppedSatellites() ([]string, error) {
	return nil, unavailable()
}
func (*RtkWideLaneArcSolution) EpochCount() (int, error) {
	return 0, unavailable()
}
func (*RtkWideLaneArcSolution) GeometryQuality() (GeometryQuality, error) {
	return GeometryQuality{}, unavailable()
}
func (*RtkWideLaneArcSolution) References() ([]RtkArcReference, error) {
	return nil, unavailable()
}
func (*RtkWideLaneArcSolution) SplitCycleSlipArcs() ([]RtkArcSplitArc, error) {
	return nil, unavailable()
}
func (*RtkWideLaneArcSolution) WideLaneCycles() ([]RtkWideLaneCycleInput, error) {
	return nil, unavailable()
}
func (*RtkWideLaneFixedRinexSolution) Close() error {
	return nil
}
func (*RtkWideLaneFixedRinexSolution) FixedBaselineECEF() ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func (*RtkWideLaneFixedRinexSolution) FixedMetadata() (RtkFixedMetadata, error) {
	return RtkFixedMetadata{}, unavailable()
}
func (*RtkWideLaneFixedRinexSolution) FloatBaselineECEF() ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func (*RtkWideLaneFixedRinexSolution) FloatMetadata() (RtkFloatMetadata, error) {
	return RtkFloatMetadata{}, unavailable()
}
func (*RtkWideLaneFixedRinexSolution) Metadata() (RtkWideLaneFixedRinexMetadata, error) {
	return RtkWideLaneFixedRinexMetadata{}, unavailable()
}
func (*RtkWideLaneFixedRinexSolution) WideLaneCycles() ([]RtkWideLaneCycleInput, error) {
	return nil, unavailable()
}
