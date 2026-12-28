package sidereon

import (
	"errors"

	"sidereon.dev/go/v4/internal/native"
)

// FusionFilterKind selects the native nonlinear filter.
type FusionFilterKind uint32

const (
	// FusionEKF selects the extended Kalman filter.
	FusionEKF FusionFilterKind = FusionFilterKind(native.FusionFilterEKFValue)
	// FusionUKF selects the unscented Kalman filter.
	FusionUKF FusionFilterKind = FusionFilterKind(native.FusionFilterUKFValue)
)

// FusionErrorStateLayout selects the error-state dimension.
type FusionErrorStateLayout uint32

const (
	// FusionFifteenState selects the 15-state layout.
	FusionFifteenState FusionErrorStateLayout = FusionErrorStateLayout(native.FusionLayoutFifteenValue)
	// FusionTwentyOneState selects the 21-state layout.
	FusionTwentyOneState FusionErrorStateLayout = FusionErrorStateLayout(native.FusionLayoutTwentyOneValue)
)

// FusionIMUGrade selects a native IMU performance grade.
type FusionIMUGrade uint32

const (
	// FusionIMUMEMS selects a MEMS-grade IMU.
	FusionIMUMEMS FusionIMUGrade = FusionIMUGrade(native.FusionImuGradeMEMSValue)
	// FusionIMUTactical selects a tactical-grade IMU.
	FusionIMUTactical FusionIMUGrade = FusionIMUGrade(native.FusionImuGradeTacticalValue)
	// FusionIMUNavigation selects a navigation-grade IMU.
	FusionIMUNavigation FusionIMUGrade = FusionIMUGrade(native.FusionImuGradeNavigationValue)
)

// FusionIMUSampleKind selects rate or increment IMU measurements.
type FusionIMUSampleKind uint32

const (
	// FusionIMURate supplies instantaneous rates and specific force.
	FusionIMURate FusionIMUSampleKind = FusionIMUSampleKind(native.FusionSampleRateValue)
	// FusionIMUIncrement supplies integrated delta measurements.
	FusionIMUIncrement FusionIMUSampleKind = FusionIMUSampleKind(native.FusionSampleIncrementValue)
)

// FusionGNSSFixStatus identifies the GNSS ambiguity-fix state.
type FusionGNSSFixStatus uint32

const (
	// FusionFixSingle identifies a single-point fix.
	FusionFixSingle FusionGNSSFixStatus = FusionGNSSFixStatus(native.FusionFixSingleValue)
	// FusionFixFloat identifies a float ambiguity fix.
	FusionFixFloat FusionGNSSFixStatus = FusionGNSSFixStatus(native.FusionFixFloatValue)
	// FusionFixFixed identifies an integer-fixed ambiguity fix.
	FusionFixFixed FusionGNSSFixStatus = FusionGNSSFixStatus(native.FusionFixFixedValue)
)

// FusionIMUSpec contains IMU noise and instability values in native units.
type FusionIMUSpec struct {
	// All noise fields use their unit-bearing names; scale fields are optional ppm values.
	AccelVRWMPerSqrtS, GyroARRadPerSqrtS, AccelBiasInstabilityMPerS2, GyroBiasInstabilityRadPerS, AccelBiasTauS, GyroBiasTauS float64
	HasAccelScaleInstability, HasGyroScaleInstability                                                                         bool
	AccelScaleInstabilityPPM, GyroScaleInstabilityPPM                                                                         float64
}

// FusionInnovationGate configures normalized per-row screening.
type FusionInnovationGate struct {
	// ThresholdSigma is the rejection threshold in normalized sigma units.
	ThresholdSigma float64
	// MinRows is the minimum number of retained rows needed to apply an update.
	MinRows uint64
}

// FusionIggIIIReweighting configures loose-update variance inflation.
type FusionIggIIIReweighting struct {
	// K0Sigma and K1Sigma are the lower and upper standardized-innovation breakpoints.
	K0Sigma, K1Sigma float64
}

// FusionConingCorrection selects the strapdown coning correction mode.
type FusionConingCorrection uint32

const (
	// FusionConingCorrectionOff disables strapdown coning correction.
	FusionConingCorrectionOff FusionConingCorrection = 0
)

// FusionIMUModel contains deterministic IMU biases and scale/misalignment calibration matrices.
type FusionIMUModel struct {
	// BiasAccelMPerS2 is the accelerometer bias subtracted from raw IMU samples in m/s^2.
	BiasAccelMPerS2 [3]float64
	// BiasGyroRadPerS is the gyroscope bias subtracted from raw IMU samples in rad/s.
	BiasGyroRadPerS [3]float64
	// AccelScaleMisalignment is the row-major 3x3 accelerometer scale and misalignment error matrix.
	AccelScaleMisalignment [9]float64
	// GyroScaleMisalignment is the row-major 3x3 gyroscope scale and misalignment error matrix.
	GyroScaleMisalignment [9]float64
}

// FusionMechanizationConfig configures strapdown mechanization options.
type FusionMechanizationConfig struct {
	// ConingCorrection selects the coning-correction algorithm.
	ConingCorrection FusionConingCorrection
}

// FusionFixStatusWeighting holds per-fix-status one-sigma multipliers for loose GNSS covariance.
type FusionFixStatusWeighting struct {
	// SingleSigmaMultiplier scales loose GNSS standard deviations for single-point fixes.
	SingleSigmaMultiplier float64
	// FloatSigmaMultiplier scales loose GNSS standard deviations for float ambiguity fixes.
	FloatSigmaMultiplier float64
	// FixedSigmaMultiplier scales loose GNSS standard deviations for integer-fixed ambiguity fixes.
	FixedSigmaMultiplier float64
}

// FusionYangPredictionAdaptiveFactor configures Yang predicted-covariance adaptation for loose EKF updates.
type FusionYangPredictionAdaptiveFactor struct {
	// Threshold is the two-segment predicted-residual statistic threshold.
	Threshold float64
	// OutlierGateProbability is the chi-square tail probability for the Mahalanobis outlier gate.
	OutlierGateProbability float64
}

// FusionStationaryDetectorConfig sets stationary-detection thresholds over recent IMU samples.
type FusionStationaryDetectorConfig struct {
	// WindowLen is the number of most-recent IMU samples inspected.
	WindowLen int
	// MaxSpecificForceNormErrorMPerS2 is the maximum specific-force norm error from local gravity in m/s^2.
	MaxSpecificForceNormErrorMPerS2 float64
	// MaxBodyRateWrtECEFNormRadPerS is the maximum body angular-rate norm relative to ECEF in rad/s.
	MaxBodyRateWrtECEFNormRadPerS float64
}

// FusionStationaryUpdateConfig configures zero-velocity and zero-angular-rate stationary updates.
type FusionStationaryUpdateConfig struct {
	// Detector holds the stationary-detection window and thresholds.
	Detector FusionStationaryDetectorConfig
	// ZeroVelocitySigmaMPerS is the one-sigma zero-velocity update uncertainty in m/s.
	ZeroVelocitySigmaMPerS float64
	// ZeroAngularRateSigmaRadPerS is the one-sigma zero-angular-rate update uncertainty in rad/s.
	ZeroAngularRateSigmaRadPerS float64
}

// FusionNonHolonomicConstraintConfig configures wheeled-vehicle non-holonomic constraints.
type FusionNonHolonomicConstraintConfig struct {
	// LateralVelocitySigmaMPerS is the one-sigma lateral body-frame velocity uncertainty in m/s.
	LateralVelocitySigmaMPerS float64
	// VerticalVelocitySigmaMPerS is the one-sigma vertical body-frame velocity uncertainty in m/s.
	VerticalVelocitySigmaMPerS float64
	// MinSpeedMPerS is the minimum vehicle speed required before applying the constraint in m/s.
	MinSpeedMPerS float64
	// MaxBodyRateWrtECEFNormRadPerS is the maximum body angular-rate norm relative to ECEF in rad/s.
	MaxBodyRateWrtECEFNormRadPerS float64
}

// FusionUKFTransform configures unscented-transform sigma-point scaling parameters.
type FusionUKFTransform struct {
	// Alpha controls sigma-point spread around the mean.
	Alpha float64
	// Beta incorporates prior-distribution knowledge (2 is optimal for Gaussian priors).
	Beta float64
	// Kappa is the secondary sigma-point scaling parameter.
	Kappa float64
}

// FusionTightModelOptions configures tight measurement placement and receiver clock uncertainty.
type FusionTightModelOptions struct {
	// LightTime and Sagnac enable the corresponding range corrections.
	LightTime, Sagnac bool
	// InitialClockBiasVarianceM2 and InitialClockDriftVarianceM2PerS2 initialize clock covariance.
	InitialClockBiasVarianceM2, InitialClockDriftVarianceM2PerS2 float64
	// ClockBiasRandomWalkM2PerS and ClockDriftRandomWalkM2PerS3 specify clock process noise.
	ClockBiasRandomWalkM2PerS, ClockDriftRandomWalkM2PerS3 float64
}

// FusionFilterConfig configures a fusion filter and time-sync buffers.
// Configure only the selected filter kind: inactive-kind options are refused.
// Per-row and joint gates are mutually exclusive. Joint probabilities must be
// finite and strictly between zero and one.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type FusionFilterConfig struct {
	// LooseInnovationGate and TightInnovationGate apply only to EKF updates.
	LooseInnovationGate, TightInnovationGate *FusionInnovationGate
	// UKFInnovationGate applies to loose and tight UKF updates.
	UKFInnovationGate *FusionInnovationGate
	// LooseMeasurementReweighting applies IGG III to loose updates of either filter kind.
	LooseMeasurementReweighting *FusionIggIIIReweighting
	// TightModel selects tight measurement and clock options; nil uses core defaults.
	TightModel *FusionTightModelOptions
	// HasLooseJointInnovationGateProbability enables the loose EKF joint chi-square gate.
	HasLooseJointInnovationGateProbability bool
	// LooseJointInnovationGateProbability is its false-alarm probability.
	LooseJointInnovationGateProbability float64
	// HasTightJointInnovationGateProbability enables the tight EKF joint gate.
	HasTightJointInnovationGateProbability bool
	// TightJointInnovationGateProbability is the requested false-alarm probability.
	TightJointInnovationGateProbability float64
	// HasUKFJointInnovationGateProbability enables the UKF joint chi-square gate.
	HasUKFJointInnovationGateProbability bool
	// UKFJointInnovationGateProbability is its false-alarm probability.
	UKFJointInnovationGateProbability float64
	// FilterKind selects EKF or UKF processing.
	FilterKind                                      FusionFilterKind
	Layout                                          FusionErrorStateLayout
	IMUSpec                                         FusionIMUSpec
	TimeSyncIMUCapacity, TimeSyncCheckpointCapacity int
	// IMUModel supplies deterministic IMU biases and scale/misalignment calibration; nil uses zero biases and calibration.
	IMUModel *FusionIMUModel
	// IMUToBodyDCM is the row-major 3x3 IMU-frame to body-frame direction cosine matrix; nil uses the identity matrix.
	IMUToBodyDCM *[9]float64
	// Mechanization configures strapdown mechanization options; nil uses engine defaults.
	Mechanization *FusionMechanizationConfig
	// LooseLeverArmBodyM is the body-frame lever arm from the IMU origin to the GNSS antenna in metres for loose coupling.
	LooseLeverArmBodyM [3]float64
	// LooseFixStatusWeighting sets per-fix-status one-sigma multipliers for loose GNSS covariance; nil uses engine defaults.
	LooseFixStatusWeighting *FusionFixStatusWeighting
	// LoosePredictionAdaptation enables Yang predicted-covariance adaptation on loose EKF updates; nil disables adaptation.
	LoosePredictionAdaptation *FusionYangPredictionAdaptiveFactor
	// LooseStationaryUpdates enables ZUPT/ZARU stationary updates; nil disables stationary updates.
	LooseStationaryUpdates *FusionStationaryUpdateConfig
	// LooseNonHolonomic enables wheeled-vehicle non-holonomic constraints; nil disables non-holonomic constraints.
	LooseNonHolonomic *FusionNonHolonomicConstraintConfig
	// TightLeverArmBodyM is the body-frame lever arm from the IMU origin to the GNSS antenna in metres for tight coupling.
	TightLeverArmBodyM [3]float64
	// UKFTransform sets unscented-transform sigma-point scaling for UKF filters; nil uses engine defaults.
	UKFTransform *FusionUKFTransform
}

// FusionNavState is an ECEF navigation state with metres and seconds units.
type FusionNavState struct {
	// EpochJ2000S is seconds since J2000; vectors use ECEF metres and metres per second.
	EpochJ2000S                                                         float64
	PositionECEFM, VelocityECEFMPerS                                    [3]float64
	AttitudeBodyToECEF                                                  [9]float64
	AccelBiasMPerS2, GyroBiasRadPerS, AccelScaleFactor, GyroScaleFactor [3]float64
}

// FusionIMUSample is one rate or increment IMU sample at J2000 seconds.
type FusionIMUSample struct {
	// EpochJ2000S is seconds since J2000; vector fields use body-frame units in their names.
	EpochJ2000S                                                                float64
	Kind                                                                       FusionIMUSampleKind
	SpecificForceMPerS2, AngularRateRadPerS, DeltaVelocityMPerS, DeltaThetaRad [3]float64
	DTS                                                                        float64
}

// FusionState contains a detached fusion state and covariance metadata.
type FusionState struct {
	// EpochJ2000S is seconds since J2000; state vectors use ECEF metres and metres per second.
	EpochJ2000S                                                         float64
	PositionECEFM, VelocityECEFMPerS                                    [3]float64
	AttitudeBodyToECEF                                                  [9]float64
	AccelBiasMPerS2, GyroBiasRadPerS, AccelScaleFactor, GyroScaleFactor [3]float64
	CovarianceDimension                                                 int
	LastBodyRateRadPerS                                                 [3]float64
	TightClockBiasM, TightClockDriftMPerS                               float64
	TightClockCovariance                                                [4]float64
}

// FusionTimeSyncStatus reports native IMU/checkpoint buffer occupancy.
type FusionTimeSyncStatus struct {
	// Capacity and length fields are native buffer counts; endpoint epochs are J2000 seconds.
	IMUCapacity, IMULength, CheckpointCapacity, CheckpointLength         int
	HasOldestIMU, HasNewestIMU, HasOldestCheckpoint, HasNewestCheckpoint bool
	OldestIMU, NewestIMU, OldestCheckpoint, NewestCheckpoint             float64
}

// FusionLooseMeasurement is one detached GNSS position/velocity update.
type FusionLooseMeasurement struct {
	// EpochJ2000S is seconds since J2000; positions, velocities, and covariance use ECEF metre units.
	EpochJ2000S                      float64
	PositionECEFM, VelocityECEFMPerS [3]float64
	HasVelocity                      bool
	Covariance                       []float64
	SatellitesUsed                   int
	SolutionValid                    bool
	FixStatus                        FusionGNSSFixStatus
}

// JointInnovationGateReport describes a complete measurement-block chi-square test.
type JointInnovationGateReport struct {
	// Statistic is the joint normalized innovation squared.
	Statistic float64
	// DOF is the measurement-block degrees of freedom.
	DOF uint64
	// Threshold is the chi-square decision threshold.
	Threshold float64
	// Probability is the configured false-alarm probability.
	Probability float64
	// Accepted is the gate verdict.
	Accepted bool
}

// InnovationGateReport describes per-row screening, including upstream row removals.
type InnovationGateReport struct {
	// Coasted means no measurement correction was applied.
	Coasted bool
	// InputRows, AcceptedRows, and RejectedRows count the measurement rows.
	InputRows, AcceptedRows, RejectedRows int
}

// FusionUpdate reports native update application and residual row counts.
type FusionUpdate struct {
	// InnovationGate is nil when per-row diagnostics are absent.
	InnovationGate *InnovationGateReport
	// JointInnovationGate is nil when the joint test did not run.
	JointInnovationGate *JointInnovationGateReport
	// Rows, AcceptedRows, and RejectedRows are native measurement counts.
	Applied                          bool
	NIS                              float64
	Rows, AcceptedRows, RejectedRows int
}

// FusionTimeSyncUpdate reports a possibly replayed time-synchronized update.
type FusionTimeSyncUpdate struct {
	// ReplayedIMUSegments is a count; checkpoint and current epochs are J2000 seconds.
	Update                                            FusionUpdate
	LateMeasurement                                   bool
	ReplayedIMUSegments                               int
	RestoredCheckpointEpochJ2000S, CurrentEpochJ2000S float64
}

// FusionTightUpdateMode selects the native direct, recorded-history, or
// time-synchronizing tight update route.
type FusionTightUpdateMode uint32

const (
	// FusionTightDirect applies a direct tight update.
	FusionTightDirect FusionTightUpdateMode = 0
	// FusionTightRecorded applies a recorded-history update.
	FusionTightRecorded FusionTightUpdateMode = 1
	// FusionTightTimeSync applies a time-synchronizing update.
	FusionTightTimeSync FusionTightUpdateMode = 2
)

// FusionTightRangeRate contains a satellite range-rate measurement in m/s.
type FusionTightRangeRate struct {
	// All fields are metre-per-second measurements or uncertainties.
	MeasuredMPerS, SigmaMPerS, SatelliteClockDriftMPerS float64
}

// FusionTightCarrierPhase contains carrier phase range and ambiguity in metres.
type FusionTightCarrierPhase struct {
	// All fields are metre-valued ranges, uncertainties, or ambiguities.
	PhaseRangeM, SigmaM, FloatAmbiguityM float64
}

// FusionTightObservation contains one satellite's optional tight observables.
type FusionTightObservation struct {
	// SatelliteID identifies the row; HasRangeRate and HasCarrierPhase guard their payloads.
	SatelliteID          string
	PseudorangeM, SigmaM float64
	HasRangeRate         bool
	RangeRate            FusionTightRangeRate
	HasCarrierPhase      bool
	CarrierPhase         FusionTightCarrierPhase
	IonosphereDelayM     float64
	TroposphereDelayM    float64
}

// FusionTightEpoch groups tight observations at one J2000 epoch.
type FusionTightEpoch struct {
	// EpochJ2000S is seconds since J2000; Observations are copied at the native call.
	EpochJ2000S  float64
	Observations []FusionTightObservation
}

// FusionRTSEpoch describes one recorded Rauch-Tung-Striebel history epoch.
type FusionRTSEpoch struct {
	// Dimensions are native counts and HasTransitionFromPrevious controls transition availability.
	EpochJ2000S                             float64
	CovarianceDimension, AugmentedDimension int
	HasTransitionFromPrevious               bool
}

// FusionFilter owns a native fusion filter and must not be copied.
type FusionFilter struct {
	_      noCopy
	handle *native.FusionFilter
}

// FusionRTSHistoryBuilder owns a native mutable RTS history.
type FusionRTSHistoryBuilder struct {
	_      noCopy
	handle *native.FusionRTSHistoryBuilder
}

// FusionRTSHistory owns a finished native RTS history.
type FusionRTSHistory struct {
	_      noCopy
	handle *native.FusionRTSHistory
}

// DefaultFusionFilterConfig returns native fusion configuration defaults.
func DefaultFusionFilterConfig() (FusionFilterConfig, error) {
	v, e := native.FusionConfigDefault()
	imuCapacity, conversionErr := nativeCountToInt(v.TimeSyncIMUCapacity, "fusion IMU capacity")
	if e == nil && conversionErr != nil {
		return FusionFilterConfig{}, conversionErr
	}
	checkpointCapacity, conversionErr := nativeCountToInt(v.TimeSyncCheckpointCapacity, "fusion checkpoint capacity")
	if e == nil && conversionErr != nil {
		return FusionFilterConfig{}, conversionErr
	}
	return FusionFilterConfig{FilterKind: FusionFilterKind(v.FilterKind), Layout: FusionErrorStateLayout(v.Layout), IMUSpec: FusionIMUSpec{v.IMUSpec.AccelVRW, v.IMUSpec.GyroARW, v.IMUSpec.AccelBiasInstability, v.IMUSpec.GyroBiasInstability, v.IMUSpec.AccelBiasTau, v.IMUSpec.GyroBiasTau, v.IMUSpec.HasAccelScale, v.IMUSpec.HasGyroScale, v.IMUSpec.AccelScalePPM, v.IMUSpec.GyroScalePPM}, TimeSyncIMUCapacity: imuCapacity, TimeSyncCheckpointCapacity: checkpointCapacity, HasLooseJointInnovationGateProbability: v.HasLooseJointGate, LooseJointInnovationGateProbability: v.LooseJointGateProbability, HasTightJointInnovationGateProbability: v.HasTightJointGate, TightJointInnovationGateProbability: v.TightJointGateProbability, HasUKFJointInnovationGateProbability: v.HasUKFJointGate, UKFJointInnovationGateProbability: v.UKFJointGateProbability}, publicError(e)
}
func nativeFusionConfig(v FusionFilterConfig) (native.NativeFusionConfig, error) {
	out := native.NativeFusionConfig{HasLooseJointGate: v.HasLooseJointInnovationGateProbability, LooseJointGateProbability: v.LooseJointInnovationGateProbability, HasTightJointGate: v.HasTightJointInnovationGateProbability, TightJointGateProbability: v.TightJointInnovationGateProbability, HasUKFJointGate: v.HasUKFJointInnovationGateProbability, UKFJointGateProbability: v.UKFJointInnovationGateProbability, FilterKind: uint32(v.FilterKind), Layout: uint32(v.Layout), IMUSpec: nativeFusionSpec(v.IMUSpec), TimeSyncIMUCapacity: uint64(v.TimeSyncIMUCapacity), TimeSyncCheckpointCapacity: uint64(v.TimeSyncCheckpointCapacity), LooseLeverArmBodyM: v.LooseLeverArmBodyM, TightLeverArmBodyM: v.TightLeverArmBodyM}
	gate := func(v *FusionInnovationGate) *native.NativeFusionInnovationGate {
		if v == nil {
			return nil
		}
		return &native.NativeFusionInnovationGate{ThresholdSigma: v.ThresholdSigma, MinRows: v.MinRows}
	}
	out.LooseGate, out.TightGate, out.UKFGate = gate(v.LooseInnovationGate), gate(v.TightInnovationGate), gate(v.UKFInnovationGate)
	if v.LooseMeasurementReweighting != nil {
		out.Reweighting = &native.NativeFusionReweighting{K0: v.LooseMeasurementReweighting.K0Sigma, K1: v.LooseMeasurementReweighting.K1Sigma}
	}
	if v.TightModel != nil {
		x := v.TightModel
		out.TightModel = &native.NativeFusionTightModel{LightTime: x.LightTime, Sagnac: x.Sagnac, BiasVariance: x.InitialClockBiasVarianceM2, DriftVariance: x.InitialClockDriftVarianceM2PerS2, BiasWalk: x.ClockBiasRandomWalkM2PerS, DriftWalk: x.ClockDriftRandomWalkM2PerS3}
	}
	if v.IMUModel != nil {
		m := *v.IMUModel
		out.IMUModel = &native.NativeFusionIMUModel{BiasAccel: m.BiasAccelMPerS2, BiasGyro: m.BiasGyroRadPerS, AccelScaleMisalignment: m.AccelScaleMisalignment, GyroScaleMisalignment: m.GyroScaleMisalignment}
	}
	if v.IMUToBodyDCM != nil {
		dcm := *v.IMUToBodyDCM
		out.IMUToBodyDCM = &dcm
	}
	if v.Mechanization != nil {
		out.Mechanization = &native.NativeFusionMechanizationConfig{ConingCorrection: uint32(v.Mechanization.ConingCorrection)}
	}
	if v.LooseFixStatusWeighting != nil {
		w := *v.LooseFixStatusWeighting
		out.LooseFixStatusWeighting = &native.NativeFusionFixStatusWeighting{Single: w.SingleSigmaMultiplier, Float: w.FloatSigmaMultiplier, Fixed: w.FixedSigmaMultiplier}
	}
	if v.LoosePredictionAdaptation != nil {
		a := *v.LoosePredictionAdaptation
		out.LoosePredictionAdaptation = &native.NativeFusionYangPredictionAdaptiveFactor{Threshold: a.Threshold, OutlierGateProbability: a.OutlierGateProbability}
	}
	if v.LooseStationaryUpdates != nil {
		s := *v.LooseStationaryUpdates
		if s.Detector.WindowLen < 0 {
			return native.NativeFusionConfig{}, refusedArgument("FusionStationaryDetectorConfig.WindowLen must not be negative")
		}
		out.LooseStationaryUpdates = &native.NativeFusionStationaryUpdateConfig{
			WindowLen:                       uint64(s.Detector.WindowLen),
			MaxSpecificForceNormErrorMPerS2: s.Detector.MaxSpecificForceNormErrorMPerS2,
			MaxBodyRateWrtECEFNormRadPerS:   s.Detector.MaxBodyRateWrtECEFNormRadPerS,
			ZeroVelocitySigmaMPerS:          s.ZeroVelocitySigmaMPerS,
			ZeroAngularRateSigmaRadPerS:     s.ZeroAngularRateSigmaRadPerS,
		}
	}
	if v.LooseNonHolonomic != nil {
		nh := *v.LooseNonHolonomic
		out.LooseNonHolonomic = &native.NativeFusionNonHolonomicConstraintConfig{
			LateralVelocitySigmaMPerS:     nh.LateralVelocitySigmaMPerS,
			VerticalVelocitySigmaMPerS:    nh.VerticalVelocitySigmaMPerS,
			MinSpeedMPerS:                 nh.MinSpeedMPerS,
			MaxBodyRateWrtECEFNormRadPerS: nh.MaxBodyRateWrtECEFNormRadPerS,
		}
	}
	if v.UKFTransform != nil {
		t := *v.UKFTransform
		out.UKFTransform = &native.NativeFusionUKFTransform{Alpha: t.Alpha, Beta: t.Beta, Kappa: t.Kappa}
	}
	return out, nil
}
func nativeFusionSpec(v FusionIMUSpec) native.NativeFusionIMUSpec {
	return native.NativeFusionIMUSpec{AccelVRW: v.AccelVRWMPerSqrtS, GyroARW: v.GyroARRadPerSqrtS, AccelBiasInstability: v.AccelBiasInstabilityMPerS2, GyroBiasInstability: v.GyroBiasInstabilityRadPerS, AccelBiasTau: v.AccelBiasTauS, GyroBiasTau: v.GyroBiasTauS, HasAccelScale: v.HasAccelScaleInstability, HasGyroScale: v.HasGyroScaleInstability, AccelScalePPM: v.AccelScaleInstabilityPPM, GyroScalePPM: v.GyroScaleInstabilityPPM}
}
func nativeFusionNav(v FusionNavState) native.NativeFusionNavState {
	return native.NativeFusionNavState{Epoch: v.EpochJ2000S, Position: v.PositionECEFM, Velocity: v.VelocityECEFMPerS, Attitude: v.AttitudeBodyToECEF, AccelBias: v.AccelBiasMPerS2, GyroBias: v.GyroBiasRadPerS, AccelScale: v.AccelScaleFactor, GyroScale: v.GyroScaleFactor}
}

// NewFusionFilter constructs a native filter from an initial ECEF state.
func NewFusionFilter(initial FusionNavState, covarianceDiagonal []float64, config FusionFilterConfig) (*FusionFilter, error) {
	config = fusionFilterConfigDefaults.complete(config)
	if config.TimeSyncIMUCapacity < 0 || config.TimeSyncCheckpointCapacity < 0 {
		return nil, errors.New("sidereon: fusion capacities must not be negative")
	}
	if expected, ok := fusionCovarianceDimension(config.Layout); ok && len(covarianceDiagonal) != expected {
		return nil, errors.New("sidereon: fusion covariance diagonal shape does not match error-state layout")
	}
	nativeConfig, err := nativeFusionConfig(config)
	if err != nil {
		return nil, err
	}
	h, e := native.NewFusionFilter(nativeFusionNav(initial), append([]float64(nil), covarianceDiagonal...), nativeConfig)
	if e != nil {
		return nil, publicError(e)
	}
	return &FusionFilter{handle: h}, nil
}

func fusionCovarianceDimension(layout FusionErrorStateLayout) (int, bool) {
	switch layout {
	case FusionFifteenState:
		return 15, true
	case FusionTwentyOneState:
		return 21, true
	default:
		return 0, false
	}
}

// FusionLayoutDimension returns the native dimension for an error-state layout.
func FusionLayoutDimension(layout FusionErrorStateLayout) (int, error) {
	v, e := native.FusionLayoutDimension(uint32(layout))
	return v, publicError(e)
}

// FusionIMUPreset returns native IMU noise values for a grade.
func FusionIMUPreset(grade FusionIMUGrade) (FusionIMUSpec, error) {
	v, e := native.FusionIMUPreset(uint32(grade))
	return FusionIMUSpec{v.AccelVRW, v.GyroARW, v.AccelBiasInstability, v.GyroBiasInstability, v.AccelBiasTau, v.GyroBiasTau, v.HasAccelScale, v.HasGyroScale, v.AccelScalePPM, v.GyroScalePPM}, publicError(e)
}

// FusionLabels returns the C labels for a filter kind, error-state layout, and
// GNSS fix status. The returned strings are copied from the native boundary.
func FusionLabels(kind FusionFilterKind, layout FusionErrorStateLayout, fix FusionGNSSFixStatus) (filterLabel, layoutLabel, fixLabel string, err error) {
	filterLabel, layoutLabel, fixLabel, err = native.FusionLabels(uint32(kind), uint32(layout), uint32(fix))
	return filterLabel, layoutLabel, fixLabel, publicError(err)
}

// Close releases the fusion filter and is idempotent.
func (f *FusionFilter) Close() error {
	if f == nil || f.handle == nil {
		return nil
	}
	return publicError(f.handle.Close())
}
func checkedFusionState(v native.NativeFusionState) (FusionState, error) {
	dimension, err := nativeCountToInt(v.CovarianceDimension, "fusion covariance dimension")
	if err != nil {
		return FusionState{}, err
	}
	return FusionState{v.Epoch, v.Position, v.Velocity, v.Attitude, v.AccelBias, v.GyroBias, v.AccelScale, v.GyroScale, dimension, v.LastBodyRate, v.ClockBias, v.ClockDrift, v.ClockCovariance}, nil
}
func checkedFusionUpdate(v native.NativeFusionUpdate) (FusionUpdate, error) {
	rows, err := nativeCountToInt(v.Rows, "fusion update rows")
	if err != nil {
		return FusionUpdate{}, err
	}
	accepted, err := nativeCountToInt(v.AcceptedRows, "fusion accepted rows")
	if err != nil {
		return FusionUpdate{}, err
	}
	rejected, err := nativeCountToInt(v.RejectedRows, "fusion rejected rows")
	if err != nil {
		return FusionUpdate{}, err
	}
	out := FusionUpdate{Applied: v.Applied, NIS: v.NIS, Rows: rows, AcceptedRows: accepted, RejectedRows: rejected}
	if v.HasGate {
		input, err := nativeCountToInt(v.GateInputRows, "fusion gate input rows")
		if err != nil {
			return FusionUpdate{}, err
		}
		accepted, err := nativeCountToInt(v.GateAcceptedRows, "fusion gate accepted rows")
		if err != nil {
			return FusionUpdate{}, err
		}
		rejected, err := nativeCountToInt(v.GateRejectedRows, "fusion gate rejected rows")
		if err != nil {
			return FusionUpdate{}, err
		}
		out.InnovationGate = &InnovationGateReport{Coasted: v.GateCoasted, InputRows: input, AcceptedRows: accepted, RejectedRows: rejected}
	}
	if v.HasJointGate {
		out.JointInnovationGate = &JointInnovationGateReport{Statistic: v.JointGateStatistic, DOF: v.JointGateDOF, Threshold: v.JointGateThreshold, Probability: v.JointGateProbability, Accepted: v.JointGateAccepted}
	}
	return out, nil
}
func checkedFusionTimeSyncUpdate(v native.NativeFusionTimeSyncUpdate) (FusionTimeSyncUpdate, error) {
	update, err := checkedFusionUpdate(v.Update)
	if err != nil {
		return FusionTimeSyncUpdate{}, err
	}
	replayed, err := nativeCountToInt(v.Replayed, "fusion replayed IMU segments")
	if err != nil {
		return FusionTimeSyncUpdate{}, err
	}
	return FusionTimeSyncUpdate{update, v.Late, replayed, v.RestoredEpoch, v.CurrentEpoch}, nil
}

// State returns a detached current fusion state.
func (f *FusionFilter) State() (FusionState, error) {
	if f == nil || f.handle == nil {
		return FusionState{}, ErrClosed
	}
	v, e := f.handle.State()
	state, conversionErr := checkedFusionState(v)
	if e != nil {
		return FusionState{}, publicError(e)
	}
	return state, conversionErr
}

// TimeSyncStatus returns detached time-sync buffer status.
func (f *FusionFilter) TimeSyncStatus() (FusionTimeSyncStatus, error) {
	if f == nil || f.handle == nil {
		return FusionTimeSyncStatus{}, ErrClosed
	}
	v, e := f.handle.TimeSync()
	imuCapacity, conversionErr := nativeCountToInt(v.IMUCapacity, "fusion IMU capacity")
	if e == nil && conversionErr != nil {
		return FusionTimeSyncStatus{}, conversionErr
	}
	imuLength, conversionErr := nativeCountToInt(v.IMULength, "fusion IMU length")
	if e == nil && conversionErr != nil {
		return FusionTimeSyncStatus{}, conversionErr
	}
	checkpointCapacity, conversionErr := nativeCountToInt(v.CheckpointCapacity, "fusion checkpoint capacity")
	if e == nil && conversionErr != nil {
		return FusionTimeSyncStatus{}, conversionErr
	}
	checkpointLength, conversionErr := nativeCountToInt(v.CheckpointLength, "fusion checkpoint length")
	if e == nil && conversionErr != nil {
		return FusionTimeSyncStatus{}, conversionErr
	}
	return FusionTimeSyncStatus{imuCapacity, imuLength, checkpointCapacity, checkpointLength, v.HasOldestIMU, v.HasNewestIMU, v.HasOldestCheckpoint, v.HasNewestCheckpoint, v.OldestIMU, v.NewestIMU, v.OldestCheckpoint, v.NewestCheckpoint}, publicError(e)
}

// Covariance returns the detached row-major filter covariance.
func (f *FusionFilter) Covariance() ([]float64, error) {
	if f == nil || f.handle == nil {
		return nil, ErrClosed
	}
	v, e := f.handle.Covariance()
	return append([]float64(nil), v...), publicError(e)
}

// Propagate applies one IMU sample to the native filter.
func (f *FusionFilter) Propagate(s FusionIMUSample) error {
	if f == nil || f.handle == nil {
		return ErrClosed
	}
	v := native.NativeFusionIMUSample{Epoch: s.EpochJ2000S, Kind: uint32(s.Kind), SpecificForce: s.SpecificForceMPerS2, AngularRate: s.AngularRateRadPerS, DeltaVelocity: s.DeltaVelocityMPerS, DeltaTheta: s.DeltaThetaRad, DTS: s.DTS}
	return publicError(f.handle.Propagate(v))
}

// Encode returns a detached serialized filter state.
func (f *FusionFilter) Encode() ([]byte, error) {
	if f == nil || f.handle == nil {
		return nil, ErrClosed
	}
	v, e := f.handle.Encode()
	return append([]byte(nil), v...), publicError(e)
}

// Restore loads a previously encoded native filter state. Data that is refused leaves the
// filter as it was.
func (f *FusionFilter) Restore(data []byte) error {
	if f == nil || f.handle == nil {
		return ErrClosed
	}
	return publicError(f.handle.Restore(append([]byte(nil), data...)))
}
func nativeFusionLoose(v FusionLooseMeasurement) native.NativeFusionLooseMeasurement {
	v = stated(v)
	return native.NativeFusionLooseMeasurement{Epoch: v.EpochJ2000S, Position: v.PositionECEFM, Velocity: v.VelocityECEFMPerS, HasVelocity: v.HasVelocity, Covariance: append([]float64(nil), v.Covariance...), SatellitesUsed: uint64(v.SatellitesUsed), SolutionValid: v.SolutionValid, FixStatus: uint32(v.FixStatus)}
}

func validateFusionLoose(v FusionLooseMeasurement) error {
	if v.SatellitesUsed < 0 {
		return errors.New("sidereon: fusion satellite count must not be negative")
	}
	return nil
}

// UpdateLoose applies a loose GNSS update and returns row diagnostics.
func (f *FusionFilter) UpdateLoose(m FusionLooseMeasurement) (FusionUpdate, error) {
	if f == nil || f.handle == nil {
		return FusionUpdate{}, ErrClosed
	}
	if err := validateFusionLoose(m); err != nil {
		return FusionUpdate{}, err
	}
	v, e := f.handle.UpdateLoose(nativeFusionLoose(m))
	update, conversionErr := checkedFusionUpdate(v)
	if e != nil {
		return FusionUpdate{}, publicError(e)
	}
	return update, conversionErr
}

// UpdateStationary applies a stationary-vehicle update.
func (f *FusionFilter) UpdateStationary() (FusionUpdate, bool, error) {
	if f == nil || f.handle == nil {
		return FusionUpdate{}, false, ErrClosed
	}
	v, p, e := f.handle.UpdateStationary()
	update, conversionErr := checkedFusionUpdate(v)
	if e != nil {
		return FusionUpdate{}, p, publicError(e)
	}
	return update, p, conversionErr
}

// UpdateNonHolonomic applies a non-holonomic vehicle update.
func (f *FusionFilter) UpdateNonHolonomic() (FusionUpdate, bool, error) {
	if f == nil || f.handle == nil {
		return FusionUpdate{}, false, ErrClosed
	}
	v, p, e := f.handle.UpdateNonHolonomic()
	update, conversionErr := checkedFusionUpdate(v)
	if e != nil {
		return FusionUpdate{}, p, publicError(e)
	}
	return update, p, conversionErr
}

// ConfigureTimeSync sizes the native IMU and checkpoint buffers.
func (f *FusionFilter) ConfigureTimeSync(imuCapacity, checkpointCapacity int) error {
	if f == nil || f.handle == nil {
		return ErrClosed
	}
	if imuCapacity < 0 || checkpointCapacity < 0 {
		return errors.New("sidereon: fusion capacities must not be negative")
	}
	return publicError(f.handle.ConfigureTimeSync(uint64(imuCapacity), uint64(checkpointCapacity)))
}

func nativeFusionTight(v FusionTightEpoch) native.NativeFusionTightEpoch {
	out := native.NativeFusionTightEpoch{Epoch: v.EpochJ2000S, Observations: make([]native.NativeFusionTightObservation, len(v.Observations))}
	for i, observation := range v.Observations {
		observation = stated(observation)
		out.Observations[i] = native.NativeFusionTightObservation{
			SatelliteID: observation.SatelliteID, Pseudorange: observation.PseudorangeM, Sigma: observation.SigmaM,
			HasRangeRate:    observation.HasRangeRate,
			RangeRate:       native.NativeFusionTightRangeRate{Measured: observation.RangeRate.MeasuredMPerS, Sigma: observation.RangeRate.SigmaMPerS, ClockDrift: observation.RangeRate.SatelliteClockDriftMPerS},
			HasCarrierPhase: observation.HasCarrierPhase,
			CarrierPhase:    native.NativeFusionTightCarrierPhase{PhaseRange: observation.CarrierPhase.PhaseRangeM, Sigma: observation.CarrierPhase.SigmaM, FloatAmbiguity: observation.CarrierPhase.FloatAmbiguityM},
			Ionosphere:      observation.IonosphereDelayM, Troposphere: observation.TroposphereDelayM,
		}
	}
	return out
}

// PropagateRecorded propagates and appends one sample to RTS history.
func (f *FusionFilter) PropagateRecorded(sample FusionIMUSample, history *FusionRTSHistoryBuilder) error {
	if f == nil || f.handle == nil || history == nil || history.handle == nil {
		return ErrClosed
	}
	return publicError(f.handle.PropagateRecorded(native.NativeFusionIMUSample{Epoch: sample.EpochJ2000S, Kind: uint32(sample.Kind), SpecificForce: sample.SpecificForceMPerS2, AngularRate: sample.AngularRateRadPerS, DeltaVelocity: sample.DeltaVelocityMPerS, DeltaTheta: sample.DeltaThetaRad, DTS: sample.DTS}, history.handle))
}

// UpdateLooseRecorded applies a loose update and appends RTS history.
func (f *FusionFilter) UpdateLooseRecorded(m FusionLooseMeasurement, history *FusionRTSHistoryBuilder) (FusionUpdate, error) {
	if f == nil || f.handle == nil || history == nil || history.handle == nil {
		return FusionUpdate{}, ErrClosed
	}
	if err := validateFusionLoose(m); err != nil {
		return FusionUpdate{}, err
	}
	v, err := f.handle.UpdateLooseRecorded(nativeFusionLoose(m), history.handle)
	update, conversionErr := checkedFusionUpdate(v)
	if err != nil {
		return FusionUpdate{}, publicError(err)
	}
	return update, conversionErr
}

// UpdateLooseTimeSync applies a time-synchronized loose update.
func (f *FusionFilter) UpdateLooseTimeSync(m FusionLooseMeasurement) (FusionTimeSyncUpdate, error) {
	if f == nil || f.handle == nil {
		return FusionTimeSyncUpdate{}, ErrClosed
	}
	if err := validateFusionLoose(m); err != nil {
		return FusionTimeSyncUpdate{}, err
	}
	v, err := f.handle.UpdateLooseTimeSync(nativeFusionLoose(m))
	update, conversionErr := checkedFusionTimeSyncUpdate(v)
	if err != nil {
		return FusionTimeSyncUpdate{}, publicError(err)
	}
	return update, conversionErr
}

// UpdateStationaryRecorded applies a stationary update with RTS history.
func (f *FusionFilter) UpdateStationaryRecorded(history *FusionRTSHistoryBuilder) (FusionUpdate, bool, error) {
	if f == nil || f.handle == nil || history == nil || history.handle == nil {
		return FusionUpdate{}, false, ErrClosed
	}
	v, propagated, err := f.handle.UpdateStationaryRecorded(history.handle)
	update, conversionErr := checkedFusionUpdate(v)
	if err != nil {
		return FusionUpdate{}, propagated, publicError(err)
	}
	return update, propagated, conversionErr
}

// UpdateNonHolonomicRecorded applies a non-holonomic update with RTS history.
func (f *FusionFilter) UpdateNonHolonomicRecorded(history *FusionRTSHistoryBuilder) (FusionUpdate, bool, error) {
	if f == nil || f.handle == nil || history == nil || history.handle == nil {
		return FusionUpdate{}, false, ErrClosed
	}
	v, propagated, err := f.handle.UpdateNonHolonomicRecorded(history.handle)
	update, conversionErr := checkedFusionUpdate(v)
	if err != nil {
		return FusionUpdate{}, propagated, publicError(err)
	}
	return update, propagated, conversionErr
}

// UpdateTight updates the filter with the raw observations of an epoch, over any ephemeris
// source. The mode says whether history records the update for the smoother, or whether the
// epoch may lie before that of the filter; the result is then in the FusionTimeSyncUpdate.
// A history in another mode than FusionTightRecorded is refused. A call that fails leaves
// the filter as it was. A function of EphemerisFunctions cannot use the filter during the
// call; take the state before it. It waits for a call on another goroutine that changes
// another filter which it reads, so the functions of two updates must not read each
// other's filters: both would wait without end.
func (f *FusionFilter) UpdateTight(epoch FusionTightEpoch, source EphemerisSource, history *FusionRTSHistoryBuilder, mode FusionTightUpdateMode) (FusionUpdate, FusionTimeSyncUpdate, error) {
	if f == nil || f.handle == nil {
		return FusionUpdate{}, FusionTimeSyncUpdate{}, ErrClosed
	}
	src, err := nativeSource(source)
	if err != nil {
		return FusionUpdate{}, FusionTimeSyncUpdate{}, err
	}
	if mode > FusionTightTimeSync {
		return FusionUpdate{}, FusionTimeSyncUpdate{}, errors.New("sidereon: unknown tight-update mode")
	}
	var nativeHistory *native.FusionRTSHistoryBuilder
	if mode == FusionTightRecorded {
		if history == nil || history.handle == nil {
			return FusionUpdate{}, FusionTimeSyncUpdate{}, ErrClosed
		}
		nativeHistory = history.handle
	} else if history != nil {
		return FusionUpdate{}, FusionTimeSyncUpdate{}, refusedArgument("a history records an update only with FusionTightRecorded")
	}
	update, syncUpdate, err := f.handle.UpdateTight(src, nativeFusionTight(epoch), nativeHistory, uint32(mode))
	if err != nil {
		return FusionUpdate{}, FusionTimeSyncUpdate{}, publicError(err)
	}
	convertedUpdate, err := checkedFusionUpdate(update)
	if err != nil {
		return FusionUpdate{}, FusionTimeSyncUpdate{}, err
	}
	convertedSync, err := checkedFusionTimeSyncUpdate(syncUpdate)
	if err != nil {
		return FusionUpdate{}, FusionTimeSyncUpdate{}, err
	}
	return convertedUpdate, convertedSync, nil
}

// UpdateTightSP3 is UpdateTight over an SP3 product.
func (f *FusionFilter) UpdateTightSP3(epoch FusionTightEpoch, sp3 *SP3, history *FusionRTSHistoryBuilder, mode FusionTightUpdateMode) (FusionUpdate, FusionTimeSyncUpdate, error) {
	return f.UpdateTight(epoch, sp3, history, mode)
}

// UpdateTightBroadcast is UpdateTight over broadcast ephemerides.
func (f *FusionFilter) UpdateTightBroadcast(epoch FusionTightEpoch, broadcast *BroadcastEphemeris, history *FusionRTSHistoryBuilder, mode FusionTightUpdateMode) (FusionUpdate, FusionTimeSyncUpdate, error) {
	return f.UpdateTight(epoch, broadcast, history, mode)
}

// NewFusionRTSHistoryBuilder creates an empty native RTS history builder.
func NewFusionRTSHistoryBuilder() (*FusionRTSHistoryBuilder, error) {
	h, e := native.NewFusionRTSHistoryBuilder()
	if e != nil {
		return nil, publicError(e)
	}
	return &FusionRTSHistoryBuilder{handle: h}, nil
}

// NewFusionRTSHistoryBuilderFromFilter snapshots a filter into an RTS builder.
func NewFusionRTSHistoryBuilderFromFilter(f *FusionFilter) (*FusionRTSHistoryBuilder, error) {
	if f == nil || f.handle == nil {
		return nil, ErrClosed
	}
	h, e := native.NewFusionRTSHistoryBuilderFromFilter(f.handle)
	if e != nil {
		return nil, publicError(e)
	}
	return &FusionRTSHistoryBuilder{handle: h}, nil
}

// Close releases the RTS history builder and is idempotent.
func (b *FusionRTSHistoryBuilder) Close() error {
	if b == nil || b.handle == nil {
		return nil
	}
	return publicError(b.handle.Close())
}

// Finish seals the builder and returns an owning RTS history.
func (b *FusionRTSHistoryBuilder) Finish() (*FusionRTSHistory, error) {
	if b == nil || b.handle == nil {
		return nil, ErrClosed
	}
	h, e := b.handle.Finish()
	if e != nil {
		return nil, publicError(e)
	}
	return &FusionRTSHistory{handle: h}, nil
}

// Close releases the finished RTS history and is idempotent.
func (h *FusionRTSHistory) Close() error {
	if h == nil || h.handle == nil {
		return nil
	}
	return publicError(h.handle.Close())
}

// EpochCount returns the number of recorded RTS epochs.
func (h *FusionRTSHistory) EpochCount() (int, error) {
	if h == nil || h.handle == nil {
		return 0, ErrClosed
	}
	v, e := h.handle.EpochCount()
	return v, publicError(e)
}

// Epoch returns detached metadata for one RTS epoch.
func (h *FusionRTSHistory) Epoch(index int) (FusionRTSEpoch, error) {
	if h == nil || h.handle == nil {
		return FusionRTSEpoch{}, ErrClosed
	}
	v, e := h.handle.Epoch(index)
	covarianceDimension, conversionErr := nativeCountToInt(v.CovarianceDimension, "fusion history covariance dimension")
	if e == nil && conversionErr != nil {
		return FusionRTSEpoch{}, conversionErr
	}
	augmentedDimension, conversionErr := nativeCountToInt(v.AugmentedDimension, "fusion history augmented dimension")
	if e == nil && conversionErr != nil {
		return FusionRTSEpoch{}, conversionErr
	}
	return FusionRTSEpoch{v.Epoch, covarianceDimension, augmentedDimension, v.HasTransition}, publicError(e)
}

// PredictedPosition returns the detached predicted ECEF position in metres.
func (h *FusionRTSHistory) PredictedPosition(index int) ([]float64, error) {
	if h == nil || h.handle == nil {
		return nil, ErrClosed
	}
	v, e := h.handle.Values(index, 0)
	return append([]float64(nil), v...), publicError(e)
}

// UpdatedPosition returns the detached updated ECEF position in metres.
func (h *FusionRTSHistory) UpdatedPosition(index int) ([]float64, error) {
	if h == nil || h.handle == nil {
		return nil, ErrClosed
	}
	v, e := h.handle.Values(index, 1)
	return append([]float64(nil), v...), publicError(e)
}

// Transition returns the detached row-major state transition matrix.
func (h *FusionRTSHistory) Transition(index int) ([]float64, error) {
	if h == nil || h.handle == nil {
		return nil, ErrClosed
	}
	v, e := h.handle.Values(index, 2)
	return append([]float64(nil), v...), publicError(e)
}

// FusionVelocityMatchState is an ECEF state in metres, metres per second, and
// seconds since J2000. It is used to repair a short GNSS outage.
type FusionVelocityMatchState struct {
	EpochJ2000S       float64
	PositionECEFM     [3]float64
	VelocityECEFMPerS [3]float64
}

// FusionVelocityMatchingConfig limits the outage duration eligible for
// matching, in seconds.
type FusionVelocityMatchingConfig struct{ MaxOutageDurationS float64 }

// FusionVelocityMatchedTrajectory contains the native matched-state count and
// endpoint corrections in ECEF metres and metres per second.
type FusionVelocityMatchedTrajectory struct {
	StateCount                          int
	EndpointPositionCorrectionECEFM     [3]float64
	EndpointVelocityCorrectionECEFMPerS [3]float64
}

// FusionVelocityMatchOutage delegates outage repair and all interpolation to
// the C engine. Inputs and returned state rows are copied at the boundary.
func FusionVelocityMatchOutage(states []FusionVelocityMatchState, firstGoodFix FusionLooseMeasurement, config FusionVelocityMatchingConfig) ([]FusionVelocityMatchState, FusionVelocityMatchedTrajectory, error) {
	if err := validateFusionLoose(firstGoodFix); err != nil {
		return nil, FusionVelocityMatchedTrajectory{}, err
	}
	nativeStates := make([]native.NativeFusionVelocityMatchState, len(states))
	for i, state := range states {
		nativeStates[i] = native.NativeFusionVelocityMatchState{Epoch: state.EpochJ2000S, Position: state.PositionECEFM, Velocity: state.VelocityECEFMPerS}
	}
	matched, trajectory, err := native.FusionVelocityMatchOutage(nativeStates, nativeFusionLoose(firstGoodFix), native.NativeFusionVelocityMatchingConfig{MaxOutageDuration: config.MaxOutageDurationS})
	if err != nil {
		return nil, FusionVelocityMatchedTrajectory{}, publicError(err)
	}
	out := make([]FusionVelocityMatchState, len(matched))
	for i, state := range matched {
		out[i] = FusionVelocityMatchState{state.Epoch, state.Position, state.Velocity}
	}
	stateCount, err := nativeCountToInt(trajectory.StateCount, "fusion velocity-match state count")
	if err != nil {
		return nil, FusionVelocityMatchedTrajectory{}, err
	}
	return out, FusionVelocityMatchedTrajectory{stateCount, trajectory.EndpointPositionCorrection, trajectory.EndpointVelocityCorrection}, nil
}

// SmoothedFusionEpoch describes one fixed-interval RTS-smoothed epoch. The
// covariance and correction vectors are copied by the corresponding methods;
// the RTS gain is absent on the final epoch.
type SmoothedFusionEpoch struct {
	EpochJ2000S                        float64
	CovarianceDimension, CorrectionLen int
	HasRTSGainToNext                   bool
}

// SmoothedFusionTrajectory owns a C-backed fixed-interval RTS result.
type SmoothedFusionTrajectory struct {
	_      noCopy
	handle *native.SmoothedFusionTrajectory
}

// Smooth applies the C-backed fixed-interval RTS smoother to a finished fusion
// history. The history remains independently owned.
func (h *FusionRTSHistory) Smooth() (*SmoothedFusionTrajectory, error) {
	if h == nil || h.handle == nil {
		return nil, ErrClosed
	}
	v, err := h.handle.Smooth()
	if err != nil {
		return nil, publicError(err)
	}
	return &SmoothedFusionTrajectory{handle: v}, nil
}

// Close releases the smoothed trajectory and is idempotent.
func (s *SmoothedFusionTrajectory) Close() error {
	if s == nil || s.handle == nil {
		return nil
	}
	return publicError(s.handle.Close())
}

// EpochCount returns the number of smoothed epochs.
func (s *SmoothedFusionTrajectory) EpochCount() (int, error) {
	if s == nil || s.handle == nil {
		return 0, ErrClosed
	}
	v, err := s.handle.EpochCount()
	return v, publicError(err)
}

// Epoch returns detached metadata for one smoothed epoch.
func (s *SmoothedFusionTrajectory) Epoch(index int) (SmoothedFusionEpoch, error) {
	if s == nil || s.handle == nil {
		return SmoothedFusionEpoch{}, ErrClosed
	}
	v, err := s.handle.Epoch(index)
	covarianceDimension, conversionErr := nativeCountToInt(v.CovarianceDimension, "smoothed fusion covariance dimension")
	if err == nil && conversionErr != nil {
		return SmoothedFusionEpoch{}, conversionErr
	}
	correctionDimension, conversionErr := nativeCountToInt(v.AugmentedDimension, "smoothed fusion correction dimension")
	if err == nil && conversionErr != nil {
		return SmoothedFusionEpoch{}, conversionErr
	}
	return SmoothedFusionEpoch{v.Epoch, covarianceDimension, correctionDimension, v.HasTransition}, publicError(err)
}

// Covariance returns the row-major smoothed covariance for an epoch.
func (s *SmoothedFusionTrajectory) Covariance(index int) ([]float64, error) {
	return s.values(index, 0)
}

// ErrorStateCorrection returns the smoothed error-state correction vector.
func (s *SmoothedFusionTrajectory) ErrorStateCorrection(index int) ([]float64, error) {
	return s.values(index, 1)
}

// PositionECEF returns the smoothed ECEF position in metres.
func (s *SmoothedFusionTrajectory) PositionECEF(index int) ([]float64, error) {
	return s.values(index, 2)
}

// RTSGainToNext returns the row-major gain to the next epoch, or an empty
// slice when the native epoch reports that no gain is present.
func (s *SmoothedFusionTrajectory) RTSGainToNext(index int) ([]float64, error) {
	return s.values(index, 3)
}

func (s *SmoothedFusionTrajectory) values(index, kind int) ([]float64, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	v, err := s.handle.Values(index, uint32(kind))
	return append([]float64(nil), v...), publicError(err)
}
