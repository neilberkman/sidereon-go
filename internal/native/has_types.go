package native

const (
	HASOrbitRadialInvalidValue     int16 = -4096
	HASOrbitAlongCrossInvalidValue int16 = -2048
	HASClockInvalidValue           int16 = -4096
	HASClockDoNotUseValue          int16 = 4095
	HASCodeBiasInvalidValue        int16 = -1024
	HASPhaseBiasInvalidValue       int16 = -1024

	HASPhaseBiasConversionAvailableValue              uint32 = 0
	HASPhaseBiasConversionTransmittedUnavailableValue uint32 = 1
	HASPhaseBiasConversionUnknownSignalValue          uint32 = 2
	HASPhaseBiasConversionInvalidInputValue           uint32 = 3

	HASIngestionReasonAcceptedInitialRecordValue                   uint32 = 0
	HASIngestionReasonAcceptedNewerRecordValue                     uint32 = 1
	HASIngestionReasonAcceptedUsableOverUnavailableValue           uint32 = 2
	HASIngestionReasonAcceptedUpdatedRecordValue                   uint32 = 3
	HASIngestionReasonAcceptedFirstUnavailableWithMetadataValue    uint32 = 4
	HASIngestionReasonAcceptedUnavailableClearingOlderHASValue     uint32 = 5
	HASIngestionReasonRetainedActiveRTCMOnHASUnavailableValue      uint32 = 6
	HASIngestionReasonRetainedEquivalentUnavailableValue           uint32 = 7
	HASIngestionReasonRefusedOlderThanWatermarkValue               uint32 = 8
	HASIngestionReasonRefusedEqualEpochUnavailableUnderUsableValue uint32 = 9
	HASIngestionReasonUnknownValue                                 uint32 = 999

	HASActiveProvenanceActiveHASUsableValue      uint32 = 0
	HASActiveProvenanceActiveHASUnavailableValue uint32 = 1
	HASActiveProvenanceActiveRTCMUsableValue     uint32 = 2
	HASActiveProvenanceNoActiveEntryValue        uint32 = 3
)

// HASMT1Header mirrors SidereonHasMt1Header.
type HASMT1Header struct {
	TOHS         uint16
	Mask         bool
	Orbit        bool
	ClockFullSet bool
	ClockSubset  bool
	CodeBias     bool
	PhaseBias    bool
	Reserved     uint8
	MaskID       uint8
	IODSetID     uint8
}

// HASGNSSMaskMeta mirrors SidereonHasGnssMaskMeta.
type HASGNSSMaskMeta struct {
	System         uint32
	SatelliteCount int
	SignalCount    int
	HasCellMask    bool
	CellMaskCount  int
	NavMessage     uint8
}

// HASOrbitCorrection mirrors SidereonHasOrbitCorrection.
type HASOrbitCorrection struct {
	Satellite  string
	NavMessage uint8
	IODE       uint32
	HasRadialM bool
	RadialM    float64
	HasAlongM  bool
	AlongM     float64
	HasCrossM  bool
	CrossM     float64
}

// HASClockSystem mirrors SidereonHasClockSystem.
type HASClockSystem struct {
	System          uint32
	MultiplierIndex uint8
}

// HASClockCorrection mirrors SidereonHasClockCorrection.
type HASClockCorrection struct {
	Satellite      string
	NavMessage     uint8
	HasCorrectionM bool
	CorrectionM    float64
	DoNotUse       bool
}

// HASCodeBias mirrors SidereonHasCodeBias.
type HASCodeBias struct {
	Satellite string
	SignalID  uint8
	HasBiasM  bool
	BiasM     float64
}

// HASPhaseBias mirrors SidereonHasPhaseBias.
type HASPhaseBias struct {
	Satellite              string
	SignalID               uint8
	HasBiasCycles          bool
	BiasCycles             float64
	DiscontinuityIndicator uint8
}

// HASPhaseBiasConversion mirrors SidereonHasPhaseBiasConversion.
type HASPhaseBiasConversion struct {
	Kind        uint32
	BiasM       float64
	FrequencyHz float64
}

// HASCodeBiasIngestionRecord mirrors SidereonHasCodeBiasIngestionRecord.
type HASCodeBiasIngestionRecord struct {
	Satellite          string
	RawSignalID        uint8
	HasPhysicalSignal  bool
	PhysicalSignalCode string
	Source             uint32
	ProviderID         uint16
	SolutionID         uint8
	RefEpochJ2000S     float64
	HasNativeBiasM     bool
	NativeBiasM        float64
	Reason             uint32
	ResultingStatus    uint32
}

// HASPhaseBiasIngestionRecord mirrors SidereonHasPhaseBiasIngestionRecord.
type HASPhaseBiasIngestionRecord struct {
	Satellite            string
	RawSignalID          uint8
	HasPhysicalSignal    bool
	PhysicalSignalCode   string
	Source               uint32
	ProviderID           uint16
	SolutionID           uint8
	RefEpochJ2000S       float64
	HasNativeCycles      bool
	NativeCycles         float64
	PDI                  uint8
	HasContinuityToken   bool
	ContinuityGeneration uint32
	Reason               uint32
	ResultingStatus      uint32
}
