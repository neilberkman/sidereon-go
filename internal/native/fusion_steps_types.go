package native

// FusionFilterState is a navigation state with the covariance of its errors.
type FusionFilterState struct {
	Nav        NativeFusionNavState
	Layout     uint32
	Covariance []float64
}

// FusionCorrection is a linear measurement of the error state.
type FusionCorrection struct {
	Innovation, Design, MeasurementCovariance []float64
}

// FusionCorrectionOptions are the tests before a correction. A nil UKF is the default.
type FusionCorrectionOptions struct {
	Gate                *NativeFusionInnovationGate
	HasJointProbability bool
	JointProbability    float64
	UKF                 *NativeFusionUKFTransform
}

// FusionCorrectionReport is the report of a correction with its matrices.
type FusionCorrectionReport struct {
	Applied                                       bool
	NIS                                           float64
	AcceptedRows, RejectedRows                    int
	StateDimension, InnovationDimension           int
	HasGate                                       bool
	GateThresholdSigma                            float64
	GateMinRows                                   uint64
	GateInputRows                                 int
	HasMaxInnovation, HasMaxRejectedInnovation    bool
	MaxInnovation, MaxRejectedInnovation          float64
	Coasted                                       bool
	HasJointGate, JointAccepted                   bool
	JointStatistic, JointThreshold                float64
	JointProbability                              float64
	JointDOF                                      uint64
	UT1Departure                                  uint32
	InnovationCovariance, KalmanGain, ErrorStates []float64
}
