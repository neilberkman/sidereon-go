//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type PppKinematicMotionModel struct {
	Kind       uint32
	VelocityMS [3]float64
}

type PppKinematicPositionProcessNoise struct {
	Kind            uint32
	SpectralDensity float64
}

type PppKinematicProcessNoise struct {
	Position         PppKinematicPositionProcessNoise
	ClockWhiteM2S    float64
	ZTDRandomWalkM2S float64
	AmbiguityHoldM2S float64
}

type PppKinematicConfigInfo struct {
	Motion                        PppKinematicMotionModel
	ProcessNoise                  PppKinematicProcessNoise
	NewAmbiguityVarianceM2        float64
	Weights                       PppMeasurementWeights
	TropoEnabled                  bool
	EstimateZTD                   bool
	EstimateTropoGradients        bool
	InitialCovarianceElementCount int
}

type PppKinematicStateValues struct {
	PositionM    [3]float64
	ClockM       float64
	ZTDResidualM float64
	Ambiguities  []PppFloatMapEntry
	Dimension    int
	CovarianceM2 []float64
}

type PppKinematicUpdateSummaryValues struct {
	InnovationRMSM       float64
	UsedSatellites       []string
	SSRBiasExclusions    []PppSsrBiasExclusion
	UnplacedObservations []PppUnplacedObservationV2
}

type PppKinematicEpochSolution struct {
	PositionM            [3]float64
	ClockM               float64
	ZTDResidualM         float64
	PositionCovarianceM2 [3][3]float64
	InnovationRMSM       float64
	Status               uint32
	Ambiguities          []PppFloatMapEntry
	UsedSatellites       []string
	SSRBiasExclusions    []PppSsrBiasExclusion
	UnplacedObservations []PppUnplacedObservationV2
}

type PppKinematicConfig struct{}

type PppKinematicState struct{}

type PppKinematicUpdateSummary struct{}

type PppKinematicResult struct{}

const (
	PppKinematicMotionHoldValue                     = uint32(0)
	PppKinematicMotionConstantVelocityValue         = uint32(1)
	PppKinematicPositionRandomWalkValue             = uint32(0)
	PppKinematicPositionWhiteNoiseAccelerationValue = uint32(1)
	PppKinematicEpochUpdatedValue                   = uint32(0)
	PppKinematicEpochPredictedOnlyValue             = uint32(1)
	PppKinematicSolveErrorNoEphemerisValue          = uint32(0)
	PppKinematicSolveErrorSingularGeometryValue     = uint32(1)
	PppKinematicSolveErrorInvalidSolveOptionValue   = uint32(2)
	PppKinematicSolveErrorInvalidInputValue         = uint32(3)
	PppKinematicSolveErrorMissingCorrectionValue    = uint32(4)
	PppKinematicSolveErrorUT1OutsideCoverageValue   = uint32(5)
)

func PppKinematicSolveErrorText(uint32) (string, error) {
	return "", unavailable()
}
func PppKinematicConfigDefault() (*PppKinematicConfig, error) {
	return nil, unavailable()
}
func PppKinematicStateDefault() (*PppKinematicState, error) {
	return nil, unavailable()
}
func NewPppKinematicState([3]float64, float64, float64, []PppFloatMapEntry, []float64) (*PppKinematicState, error) {
	return nil, unavailable()
}
func PppPredictKinematicState(*PppKinematicState, float64, []string, *PppKinematicConfig) error {
	return unavailable()
}
func PppCorrectKinematicState(EphemerisSourceRef, int, PppEpoch, *PppKinematicState, *PppKinematicConfig) (*PppKinematicUpdateSummary, error) {
	return nil, unavailable()
}
func PppSolveKinematic(EphemerisSourceRef, []PppEpoch, *PppKinematicConfig) (*PppKinematicResult, error) {
	return nil, unavailable()
}
func (*PppKinematicConfig) Close() error {
	return nil
}
func (*PppKinematicConfig) Equal(*PppKinematicConfig) (bool, error) {
	return false, unavailable()
}
func (*PppKinematicConfig) Info() (PppKinematicConfigInfo, error) {
	return PppKinematicConfigInfo{}, unavailable()
}
func (*PppKinematicConfig) InitialState() (*PppKinematicState, error) {
	return nil, unavailable()
}
func (*PppKinematicConfig) SetDynamics(PppKinematicMotionModel, PppKinematicProcessNoise, float64) error {
	return unavailable()
}
func (*PppKinematicConfig) SetInitialState(*PppKinematicState) error {
	return unavailable()
}
func (*PppKinematicConfig) SetMeasurementConfig(PppFloatConfig) error {
	return unavailable()
}
func (*PppKinematicConfig) SetCorrectionLookup(*PppCorrectionLookup) error {
	return unavailable()
}
func (*PppKinematicResult) Close() error {
	return nil
}
func (*PppKinematicResult) Epochs() ([]PppKinematicEpochSolution, error) {
	return nil, unavailable()
}
func (*PppKinematicResult) Equal(*PppKinematicResult) (bool, error) {
	return false, unavailable()
}
func (*PppKinematicState) Close() error {
	return nil
}
func (*PppKinematicState) Equal(*PppKinematicState) (bool, error) {
	return false, unavailable()
}
func (*PppKinematicState) Values() (PppKinematicStateValues, error) {
	return PppKinematicStateValues{}, unavailable()
}
func (*PppKinematicUpdateSummary) Close() error {
	return nil
}
func (*PppKinematicUpdateSummary) Equal(*PppKinematicUpdateSummary) (bool, error) {
	return false, unavailable()
}
func (*PppKinematicUpdateSummary) Values() (PppKinematicUpdateSummaryValues, error) {
	return PppKinematicUpdateSummaryValues{}, unavailable()
}
