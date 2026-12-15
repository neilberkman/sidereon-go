//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type PppCycleSlipConfig struct {
	MelbourneWubbenaThresholdCycles float64
	GeometryFreeThresholdM          float64
	MinimumArcLength                int
	RunningStatisticKFactor         float64
	MaximumGapS                     float64
}

type PppCycleSlipConvertedError struct {
	Kind           uint32
	HasConfigCause bool
	ConfigCause    uint32
}

type PppDualFrequencyEpoch struct {
	HasGapTimeS  bool
	GapTimeS     float64
	GapEpoch     *ExactEpoch
	Observations []PppDualFrequencyObservation
}

type PppCycleSlipFlagObservation struct {
	SatelliteID string
	Slip        bool
	Reasons     []uint32
}

type PppCycleSlipFlagEpoch struct {
	HasGapTimeS  bool
	GapTimeS     float64
	HasGapEpoch  bool
	Observations []PppCycleSlipFlagObservation
}

type PppRunningMeanVarianceInfo struct {
	SampleCount          int
	Mean, Variance       float64
	HasStandardDeviation bool
	StandardDeviation    float64
}

type PppSatelliteCycleSlipStateInfo struct {
	HasPreviousEpochTimeS             bool
	PreviousEpochTimeS                float64
	HasPreviousEpoch                  bool
	HasPreviousMelbourneWubbenaCycles bool
	PreviousMelbourneWubbenaCycles    float64
	MelbourneWubbena                  PppRunningMeanVarianceInfo
	HasPreviousGeometryFreeM          bool
	PreviousGeometryFreeM             float64
}

type PppGeometryFreeUpdate struct {
	GeometryFreeM float64
	Slip, Reset   bool
}

type PppMelbourneWubbenaUpdate struct {
	MelbourneWubbenaCycles float64
	Slip                   bool
}

type PppFloatCycleSlipObservation struct {
	SatelliteID, AmbiguityID string
	Raw                      *PppDualFrequencyObservation
}

type PppFloatCycleSlipEpoch struct {
	HasGapTimeS  bool
	GapTimeS     float64
	GapEpoch     *ExactEpoch
	Observations []PppFloatCycleSlipObservation
}

type PppFloatCycleSlipTag struct {
	SatelliteID, AmbiguityID string
}

type PppWideLanePrepOptions struct {
	MinEpochs       int
	ToleranceCycles float64
}

type PppPreparedFloatObservation struct {
	SatelliteID, AmbiguityID string
	CodeM, PhaseM            float64
}

type PppPreparedFloatEpoch struct {
	EpochIndex   int
	Observations []PppPreparedFloatObservation
}

type PppWideLaneInteger struct {
	ID     string
	Cycles int64
}

type PppSplitArc struct {
	SatelliteID, AmbiguityID       string
	StartEpochIndex, EndEpochIndex int
	EpochCount                     int
}

type PppWideLanePrepValues struct {
	Epochs            []PppPreparedFloatEpoch
	WavelengthsM      []PppFloatMapEntry
	OffsetsM          []PppFloatMapEntry
	WideLaneCycles    []PppWideLaneInteger
	DroppedSatellites []string
	SplitArcs         []PppSplitArc
}

type PppCycleSlipDetection struct{}

type PppRunningMeanVariance struct{}

type PppSatelliteCycleSlipState struct{}

type PppFloatCycleSlipTaggedResult struct{}

type PppWideLanePrepResult struct{}

const (
	PppCycleSlipReasonLLIValue                                   = uint32(0)
	PppCycleSlipReasonDataGapValue                               = uint32(1)
	PppCycleSlipReasonGeometryFreeValue                          = uint32(2)
	PppCycleSlipReasonMelbourneWubbenaValue                      = uint32(3)
	PppCycleSlipConfigErrorInvalidMelbourneWubbenaThresholdValue = uint32(0)
	PppCycleSlipConfigErrorInvalidGeometryFreeThresholdValue     = uint32(1)
	PppCycleSlipConfigErrorInvalidMinimumArcLengthValue          = uint32(2)
	PppCycleSlipConfigErrorInvalidRunningStatisticKFactorValue   = uint32(3)
	PppCycleSlipConfigErrorInvalidMaximumGapValue                = uint32(4)
	PppCycleSlipCarrierPhaseErrorEqualFrequenciesValue           = uint32(0)
	PppCycleSlipCarrierPhaseErrorInvalidFrequencyValue           = uint32(1)
	PppCycleSlipCarrierPhaseErrorInvalidObservationValue         = uint32(2)
	PppCycleSlipCarrierPhaseErrorInvalidThresholdValue           = uint32(3)
	PppCycleSlipErrorInvalidConfigValue                          = uint32(0)
	PppCycleSlipErrorNonFiniteObservationValue                   = uint32(1)
	PppCycleSlipErrorNonFiniteEpochTimeValue                     = uint32(2)
	PppCycleSlipErrorEpochsNotOrderedValue                       = uint32(3)
	PppCycleSlipErrorInvalidFrequencyValue                       = uint32(4)
	PppCycleSlipErrorEqualFrequenciesValue                       = uint32(5)
	PppPrepCycleSlipPolicyErrorValue                             = uint32(0)
	PppPrepCycleSlipPolicyDropSatelliteValue                     = uint32(1)
	PppPrepCycleSlipPolicySplitArcValue                          = uint32(2)
)

func PppCycleSlipConfigDefault() (PppCycleSlipConfig, error) {
	return PppCycleSlipConfig{}, unavailable()
}
func PppCycleSlipConfigValidate(PppCycleSlipConfig) error {
	return unavailable()
}
func PppCycleSlipConfigErrorText(uint32) (string, error) {
	return "", unavailable()
}
func PppCycleSlipErrorText(uint32) (string, error) {
	return "", unavailable()
}
func PppCycleSlipErrorFromCarrierPhase(uint32) (PppCycleSlipConvertedError, error) {
	return PppCycleSlipConvertedError{}, unavailable()
}
func PppCycleSlipErrorFromConfig(uint32) (PppCycleSlipConvertedError, error) {
	return PppCycleSlipConvertedError{}, unavailable()
}
func PppGeometryFreeM(PppDualFrequencyObservation) (float64, error) {
	return 0, unavailable()
}
func PppMelbourneWubbenaCycles(PppDualFrequencyObservation) (float64, error) {
	return 0, unavailable()
}
func PppDualFrequencyObservationEqual(PppDualFrequencyObservation, PppDualFrequencyObservation) (bool, error) {
	return false, unavailable()
}
func PppDualFrequencyEpochEqual(PppDualFrequencyEpoch, PppDualFrequencyEpoch) (bool, error) {
	return false, unavailable()
}
func PppDetectCycleSlips([]PppDualFrequencyEpoch, PppCycleSlipConfig) (*PppCycleSlipDetection, error) {
	return nil, unavailable()
}
func NewPppRunningMeanVariance() (*PppRunningMeanVariance, error) {
	return nil, unavailable()
}
func NewPppSatelliteCycleSlipState() (*PppSatelliteCycleSlipState, error) {
	return nil, unavailable()
}
func PppFloatCycleSlipObservationEqual(PppFloatCycleSlipObservation, PppFloatCycleSlipObservation) (bool, error) {
	return false, unavailable()
}
func PppFloatCycleSlipEpochEqual(PppFloatCycleSlipEpoch, PppFloatCycleSlipEpoch) (bool, error) {
	return false, unavailable()
}
func PppSplitFloatCycleSlipEpochs([]PppFloatCycleSlipEpoch, CycleSlipOptions) (*PppFloatCycleSlipTaggedResult, error) {
	return nil, unavailable()
}
func PppWideLanePrepOptionsNew(int, float64) (PppWideLanePrepOptions, error) {
	return PppWideLanePrepOptions{}, unavailable()
}
func PppPrepareWidelaneFixedEpochs([]PppDualFrequencyEpoch, PppWideLanePrepOptions, uint32, CycleSlipOptions) (*PppWideLanePrepResult, error) {
	return nil, unavailable()
}
func (*PppCycleSlipDetection) Close() error {
	return nil
}
func (*PppCycleSlipDetection) Epochs() ([]PppCycleSlipFlagEpoch, error) {
	return nil, unavailable()
}
func (*PppCycleSlipDetection) Equal(*PppCycleSlipDetection) (bool, error) {
	return false, unavailable()
}
func (*PppCycleSlipDetection) GapEpoch(int) (*ExactEpoch, error) {
	return nil, unavailable()
}
func (*PppFloatCycleSlipTaggedResult) Close() error {
	return nil
}
func (*PppFloatCycleSlipTaggedResult) Epochs() ([][]PppFloatCycleSlipTag, error) {
	return nil, unavailable()
}
func (*PppFloatCycleSlipTaggedResult) Equal(*PppFloatCycleSlipTaggedResult) (bool, error) {
	return false, unavailable()
}
func (*PppRunningMeanVariance) Close() error {
	return nil
}
func (*PppRunningMeanVariance) Equal(*PppRunningMeanVariance) (bool, error) {
	return false, unavailable()
}
func (*PppRunningMeanVariance) Info() (PppRunningMeanVarianceInfo, error) {
	return PppRunningMeanVarianceInfo{}, unavailable()
}
func (*PppRunningMeanVariance) Push(float64) error {
	return unavailable()
}
func (*PppSatelliteCycleSlipState) Close() error {
	return nil
}
func (*PppSatelliteCycleSlipState) Equal(*PppSatelliteCycleSlipState) (bool, error) {
	return false, unavailable()
}
func (*PppSatelliteCycleSlipState) Info() (PppSatelliteCycleSlipStateInfo, error) {
	return PppSatelliteCycleSlipStateInfo{}, unavailable()
}
func (*PppSatelliteCycleSlipState) PreviousEpoch() (*ExactEpoch, error) {
	return nil, unavailable()
}
func (*PppSatelliteCycleSlipState) ResetArc() error {
	return unavailable()
}
func (*PppSatelliteCycleSlipState) UpdateGeometryFree(PppDualFrequencyObservation, bool, float64, *ExactEpoch, PppCycleSlipConfig) (PppGeometryFreeUpdate, error) {
	return PppGeometryFreeUpdate{}, unavailable()
}
func (*PppSatelliteCycleSlipState) UpdateMelbourneWubbena(PppDualFrequencyObservation, PppCycleSlipConfig) (PppMelbourneWubbenaUpdate, error) {
	return PppMelbourneWubbenaUpdate{}, unavailable()
}
func (*PppWideLanePrepResult) Close() error {
	return nil
}
func (*PppWideLanePrepResult) Equal(*PppWideLanePrepResult) (bool, error) {
	return false, unavailable()
}
func (*PppWideLanePrepResult) Values() (PppWideLanePrepValues, error) {
	return PppWideLanePrepValues{}, unavailable()
}
