package native

const (
	// BroadcastFitMessageGPSLNAVValue matches SIDEREON_BROADCAST_FIT_MESSAGE_GPS_LNAV.
	BroadcastFitMessageGPSLNAVValue uint32 = 0
	// BroadcastFitMessageGPSCNAVValue matches SIDEREON_BROADCAST_FIT_MESSAGE_GPS_CNAV.
	BroadcastFitMessageGPSCNAVValue uint32 = 1

	// GPSCNAVARefMValue matches SIDEREON_GPS_CNAV_A_REF_M.
	GPSCNAVARefMValue float64 = 26559710.0
	// GPSCNAVOmegaDotRefSemicirclesPerSValue matches SIDEREON_GPS_CNAV_OMEGA_DOT_REF_SEMICIRCLES_S.
	GPSCNAVOmegaDotRefSemicirclesPerSValue float64 = -2.6e-9
)

// BroadcastFitOptions mirrors SidereonBroadcastFitOptions.
type BroadcastFitOptions struct {
	Message      uint32
	FitIntervalS float64
	SampleStepS  float64
	FTol         float64
	XTol         float64
	GTol         float64
	MaxNFEV      int
	// Subproblem is the native number of the trust-region step.
	Subproblem uint32
}

// BroadcastFitAccuracy mirrors SidereonBroadcastFitAccuracy.
type BroadcastFitAccuracy struct {
	PositionMaxM float64
	PositionRMSM float64
	OrbitUREMaxM float64
	OrbitURERMSM float64
	ClockMaxM    float64
	ClockRMSM    float64
	UREMaxM      float64
	URERMSM      float64
}

// BroadcastFitSolution mirrors SidereonBroadcastFitSolution.
type BroadcastFitSolution struct {
	Record   NativeBroadcastRecord
	Accuracy BroadcastFitAccuracy
}

// BroadcastFit mirrors SidereonBroadcastFit.
type BroadcastFit struct {
	FloatSolution BroadcastFitSolution
	Quantized     BroadcastFitSolution
	SampleCount   int
	Status        int32
	NFEV          int
	NJEV          int
	Cost          float64
	Optimality    float64
}
