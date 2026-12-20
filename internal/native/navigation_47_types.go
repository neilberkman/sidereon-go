package native

const (
	BroadcastSelectionPolicyRTKLIBNearestReferenceValue uint32 = 0
	BroadcastSelectionPolicyLatestUsableValue           uint32 = 1

	BeiDouSPPSignalB1IValue uint32 = 0
	BeiDouSPPSignalB2IValue uint32 = 1
	BeiDouSPPSignalB3IValue uint32 = 2
	BeiDouSPPSignalB1CValue uint32 = 3

	BroadcastTransmissionKindKeplerianValue        uint32 = 0
	BroadcastTransmissionKindGLONASSValue          uint32 = 1
	BroadcastTransmissionKindSBASValue             uint32 = 2
	BroadcastTransmissionKindSystemTimeOffsetValue uint32 = 3
	BroadcastTransmissionKindEarthOrientationValue uint32 = 4

	DopplerEarthRotationRTKLIBResdopValue    uint32 = 0
	DopplerEarthRotationRangeDerivativeValue uint32 = 1

	SBASIonoVarianceModelRTKLIBAgeScaledValue uint32 = 0
	SBASIonoVarianceModelDO229Value           uint32 = 1
)

type BroadcastOptions struct {
	SelectionPolicy uint32
	BeiDouFirst     uint32
	BeiDouSecond    uint32
}

type BeiDouGroupDelay struct {
	FirstDelayM            float64
	SecondDelayM           float64
	FirstFrequencyHz       float64
	SecondFrequencyHz      float64
	HasIonosphereFreeDelay bool
	IonosphereFreeDelayM   float64
}

type BroadcastTransmissionTime struct {
	Satellite   string
	RecordKind  uint32
	RecordIndex uint64
	HasStated   bool
	HasKnown    bool
	StatedS     float64
	KnownS      float64
}

type DopplerVelocityOptions struct {
	EarthRotation uint32
}

type SPPPlacementPseudorange struct {
	Satellite    string
	PseudorangeM float64
}

type SPPPlacementOptions struct {
	Pseudoranges          []SPPPlacementPseudorange
	BeiDouIFBiasCorrected bool
}
