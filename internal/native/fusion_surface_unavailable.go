//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type NativeFusionInnovationGate struct {
	ThresholdSigma float64
	MinRows        uint64
}

type NativeFusionReweighting struct {
	K0, K1 float64
}

type NativeFusionTightModel struct {
	LightTime, Sagnac                                bool
	BiasVariance, DriftVariance, BiasWalk, DriftWalk float64
}

type NativeFusionIMUModel struct {
	BiasAccel, BiasGyro                           [3]float64
	AccelScaleMisalignment, GyroScaleMisalignment [9]float64
}

type NativeFusionMechanizationConfig struct {
	ConingCorrection uint32
}

type NativeFusionFixStatusWeighting struct {
	Single, Float, Fixed float64
}

type NativeFusionYangPredictionAdaptiveFactor struct {
	Threshold, OutlierGateProbability float64
}

type NativeFusionStationaryUpdateConfig struct {
	WindowLen                       uint64
	MaxSpecificForceNormErrorMPerS2 float64
	MaxBodyRateWrtECEFNormRadPerS   float64
	ZeroVelocitySigmaMPerS          float64
	ZeroAngularRateSigmaRadPerS     float64
}

type NativeFusionNonHolonomicConstraintConfig struct {
	LateralVelocitySigmaMPerS     float64
	VerticalVelocitySigmaMPerS    float64
	MinSpeedMPerS                 float64
	MaxBodyRateWrtECEFNormRadPerS float64
}

type NativeFusionUKFTransform struct {
	Alpha, Beta, Kappa float64
}

type NativeFusionConfig struct {
	LooseGate, TightGate, UKFGate                                                 *NativeFusionInnovationGate
	Reweighting                                                                   *NativeFusionReweighting
	TightModel                                                                    *NativeFusionTightModel
	HasLooseJointGate, HasTightJointGate, HasUKFJointGate                         bool
	LooseJointGateProbability, TightJointGateProbability, UKFJointGateProbability float64
	FilterKind, Layout                                                            uint32
	IMUSpec                                                                       NativeFusionIMUSpec
	TimeSyncIMUCapacity, TimeSyncCheckpointCapacity                               uint64
	IMUModel                                                                      *NativeFusionIMUModel
	IMUToBodyDCM                                                                  *[9]float64
	Mechanization                                                                 *NativeFusionMechanizationConfig
	LooseLeverArmBodyM                                                            [3]float64
	LooseFixStatusWeighting                                                       *NativeFusionFixStatusWeighting
	LoosePredictionAdaptation                                                     *NativeFusionYangPredictionAdaptiveFactor
	LooseStationaryUpdates                                                        *NativeFusionStationaryUpdateConfig
	LooseNonHolonomic                                                             *NativeFusionNonHolonomicConstraintConfig
	TightLeverArmBodyM                                                            [3]float64
	UKFTransform                                                                  *NativeFusionUKFTransform
}

type NativeFusionNavState struct {
	Epoch                                      float64
	Position, Velocity                         [3]float64
	Attitude                                   [9]float64
	AccelBias, GyroBias, AccelScale, GyroScale [3]float64
}

type NativeFusionState struct {
	Epoch                                      float64
	Position, Velocity                         [3]float64
	Attitude                                   [9]float64
	AccelBias, GyroBias, AccelScale, GyroScale [3]float64
	CovarianceDimension                        uint64
	LastBodyRate                               [3]float64
	ClockBias, ClockDrift                      float64
	ClockCovariance                            [4]float64
}

type NativeFusionTimeSyncStatus struct {
	IMUCapacity, IMULength, CheckpointCapacity, CheckpointLength         uint64
	HasOldestIMU, HasNewestIMU, HasOldestCheckpoint, HasNewestCheckpoint bool
	OldestIMU, NewestIMU, OldestCheckpoint, NewestCheckpoint             float64
}

type NativeFusionLooseMeasurement struct {
	Epoch              float64
	Position, Velocity [3]float64
	HasVelocity        bool
	Covariance         []float64
	SatellitesUsed     uint64
	SolutionValid      bool
	FixStatus          uint32
}

type NativeFusionUpdate struct {
	HasGate, GateCoasted                                         bool
	GateInputRows, GateAcceptedRows, GateRejectedRows            uint64
	HasJointGate                                                 bool
	JointGateStatistic, JointGateThreshold, JointGateProbability float64
	JointGateDOF                                                 uint64
	JointGateAccepted                                            bool
	Applied                                                      bool
	NIS                                                          float64
	Rows, AcceptedRows, RejectedRows                             uint64
}

type NativeFusionTimeSyncUpdate struct {
	Update                      NativeFusionUpdate
	Late                        bool
	Replayed                    uint64
	RestoredEpoch, CurrentEpoch float64
}

type NativeFusionTightRangeRate struct {
	Measured, Sigma, ClockDrift float64
}

type NativeFusionTightCarrierPhase struct {
	PhaseRange, Sigma, FloatAmbiguity float64
}

type NativeFusionTightObservation struct {
	SatelliteID             string
	Pseudorange, Sigma      float64
	HasRangeRate            bool
	RangeRate               NativeFusionTightRangeRate
	HasCarrierPhase         bool
	CarrierPhase            NativeFusionTightCarrierPhase
	Ionosphere, Troposphere float64
}

type NativeFusionTightEpoch struct {
	Epoch        float64
	Observations []NativeFusionTightObservation
}

type NativeFusionRTSEpoch struct {
	Epoch                                   float64
	CovarianceDimension, AugmentedDimension uint64
	HasTransition                           bool
}

type FusionFilter struct{}

type FusionRTSHistoryBuilder struct{}

type FusionRTSHistory struct{}

func FusionConfigDefault() (NativeFusionConfig, error) {
	return NativeFusionConfig{}, unavailable()
}
func NewFusionFilter(NativeFusionNavState, []float64, NativeFusionConfig) (*FusionFilter, error) {
	return nil, unavailable()
}
func NewFusionRTSHistoryBuilder() (*FusionRTSHistoryBuilder, error) {
	return nil, unavailable()
}
func NewFusionRTSHistoryBuilderFromFilter(*FusionFilter) (*FusionRTSHistoryBuilder, error) {
	return nil, unavailable()
}
func FusionLabels(uint32, uint32, uint32) (string, string, string, error) {
	return "", "", "", unavailable()
}
func FusionLayoutDimension(uint32) (int, error) {
	return 0, unavailable()
}
func FusionIMUPreset(uint32) (NativeFusionIMUSpec, error) {
	return NativeFusionIMUSpec{}, unavailable()
}
func (*FusionFilter) Close() error {
	return nil
}
func (*FusionFilter) ConfigureTimeSync(uint64, uint64) error {
	return unavailable()
}
func (*FusionFilter) Covariance() ([]float64, error) {
	return nil, unavailable()
}
func (*FusionFilter) Encode() ([]byte, error) {
	return nil, unavailable()
}
func (*FusionFilter) Propagate(NativeFusionIMUSample) error {
	return unavailable()
}
func (*FusionFilter) PropagateRecorded(NativeFusionIMUSample, *FusionRTSHistoryBuilder) error {
	return unavailable()
}
func (*FusionFilter) Restore([]byte) error {
	return unavailable()
}
func (*FusionFilter) State() (NativeFusionState, error) {
	return NativeFusionState{}, unavailable()
}
func (*FusionFilter) TimeSync() (NativeFusionTimeSyncStatus, error) {
	return NativeFusionTimeSyncStatus{}, unavailable()
}
func (*FusionFilter) UpdateLoose(NativeFusionLooseMeasurement) (NativeFusionUpdate, error) {
	return NativeFusionUpdate{}, unavailable()
}
func (*FusionFilter) UpdateLooseRecorded(NativeFusionLooseMeasurement, *FusionRTSHistoryBuilder) (NativeFusionUpdate, error) {
	return NativeFusionUpdate{}, unavailable()
}
func (*FusionFilter) UpdateLooseTimeSync(NativeFusionLooseMeasurement) (NativeFusionTimeSyncUpdate, error) {
	return NativeFusionTimeSyncUpdate{}, unavailable()
}
func (*FusionFilter) UpdateNonHolonomic() (NativeFusionUpdate, bool, error) {
	return NativeFusionUpdate{}, false, unavailable()
}
func (*FusionFilter) UpdateNonHolonomicRecorded(*FusionRTSHistoryBuilder) (NativeFusionUpdate, bool, error) {
	return NativeFusionUpdate{}, false, unavailable()
}
func (*FusionFilter) UpdateStationary() (NativeFusionUpdate, bool, error) {
	return NativeFusionUpdate{}, false, unavailable()
}
func (*FusionFilter) UpdateStationaryRecorded(*FusionRTSHistoryBuilder) (NativeFusionUpdate, bool, error) {
	return NativeFusionUpdate{}, false, unavailable()
}
func (*FusionFilter) UpdateTightBroadcast(NativeFusionTightEpoch, *BroadcastEphemeris, *FusionRTSHistoryBuilder, uint32) (NativeFusionUpdate, NativeFusionTimeSyncUpdate, error) {
	return NativeFusionUpdate{}, NativeFusionTimeSyncUpdate{}, unavailable()
}
func (*FusionFilter) UpdateTightSP3(NativeFusionTightEpoch, *SP3, *FusionRTSHistoryBuilder, uint32) (NativeFusionUpdate, NativeFusionTimeSyncUpdate, error) {
	return NativeFusionUpdate{}, NativeFusionTimeSyncUpdate{}, unavailable()
}
func (*FusionRTSHistory) Close() error {
	return nil
}
func (*FusionRTSHistory) Epoch(int) (NativeFusionRTSEpoch, error) {
	return NativeFusionRTSEpoch{}, unavailable()
}
func (*FusionRTSHistory) EpochCount() (int, error) {
	return 0, unavailable()
}
func (*FusionRTSHistory) Values(int, uint32) ([]float64, error) {
	return nil, unavailable()
}
func (*FusionRTSHistoryBuilder) Close() error {
	return nil
}
func (*FusionRTSHistoryBuilder) Finish() (*FusionRTSHistory, error) {
	return nil, unavailable()
}
