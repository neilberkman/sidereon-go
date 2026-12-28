package native

// RTCMGLONASSCodePhaseBiasesM holds the biases of a 1230 message in metres.
type RTCMGLONASSCodePhaseBiasesM struct {
	HasL1CAM bool
	L1CAM    float64
	HasL1PM  bool
	L1PM     float64
	HasL2CAM bool
	L2CAM    float64
	HasL2PM  bool
	L2PM     float64
}

// RTCMSSRVTECEvaluation is the ionosphere of a VTEC message along a line of sight.
type RTCMSSRVTECEvaluation struct {
	STECTECU, PseudorangeDelayM, PhaseRangeAdvanceM float64
	Layers                                          []SSRVTECMessageLayer
}

// SSRVTECMessageLayer is what one layer adds.
type SSRVTECMessageLayer struct {
	PierceLatitudeRad, PierceLongitudeRad, SunFixedLongitudeRad, VTECTECU, MappingFactor, STECTECU float64
}
