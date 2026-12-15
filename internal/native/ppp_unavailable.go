//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

import "fmt"

type PppAutoInitOptions struct {
	HasInitialGuess      bool
	InitialGuessPosition [3]float64
	InitialGuessClockM   float64
	SPPInitialGuess      [4]float64
	SPPTroposphere       bool
	SPPPressureHPA       float64
	SPPTemperatureK      float64
	SPPRelativeHumidity  float64
}

type PppCorrectionObservation struct {
	SatelliteID       string
	Frequency1Hz      float64
	Frequency2Hz      float64
	HasGLONASSChannel bool
	GLONASSChannel    int8
}

type PppCorrectionEpoch struct {
	Epoch        CivilDateTime
	TRxJ2000S    float64
	Observations []PppCorrectionObservation
}

type PppPoleTideOptions struct {
	XPArcsec float64
	YPArcsec float64
}

type PppCodeBiasSystemPair struct {
	System uint32
	Obs1   string
	Obs2   string
}

type PppCodeBiasSatellitePair struct {
	SatelliteID string
	Obs1        string
	Obs2        string
}

type PppNoaziPcvSample struct {
	A float64
	B float64
}

type PppSatelliteAntennaFrequency struct {
	Label    string
	PCOM     [3]float64
	NoaziPCV []PppNoaziPcvSample
}

type PppSatelliteAntenna struct {
	SatelliteID   string
	HasValidFrom  bool
	ValidFrom     CivilDateTime
	HasValidUntil bool
	ValidUntil    CivilDateTime
	Frequencies   []PppSatelliteAntennaFrequency
}

type PppSatelliteAntennaOptions struct {
	Frequency1Label string
	Frequency1Hz    float64
	Frequency2Label string
	Frequency2Hz    float64
	Antennas        []PppSatelliteAntenna
}

type PppCorrectionsOptions struct {
	SolidEarthTide            bool
	PoleTide                  *PppPoleTideOptions
	OceanLoading              *OceanLoadingBLQ
	PhaseWindup               bool
	SatelliteAntenna          *PppSatelliteAntennaOptions
	CodeBias                  *BiasSet
	CodeBiasSystemPairs       []PppCodeBiasSystemPair
	CodeBiasSatellitePairs    []PppCodeBiasSatellitePair
	CodeBiasClockReference    []PppCodeBiasSystemPair
	HasCodeBiasClockReference bool
}

type PppCorrectionsBuildError struct {
	Kind  uint32
	Cause error
}

type PppObservation struct {
	SatelliteID  string
	AmbiguityID  string
	CodeM        float64
	PhaseM       float64
	Frequency1Hz float64
	Frequency2Hz float64
}

type PppEpoch struct {
	Civil        CivilDateTime
	JDWhole      float64
	JDFraction   float64
	TRxJ2000S    float64
	Observations []PppObservation
}

type PppFloatMapEntry struct {
	ID    string
	Value float64
}

type PppFloatState struct {
	PositionM          [3]float64
	ClocksM            []float64
	AmbiguitiesM       []PppFloatMapEntry
	ZTDm               float64
	TropoGradientNorth float64
	TropoGradientEast  float64
}

type PppMeasurementWeights struct {
	Code               float64
	Phase              float64
	ElevationWeighting bool
}

type PppVmfSiteSample struct {
	MJD float64
	AH  float64
	AW  float64
}

type PppTroposphereOptions struct {
	Enabled               bool
	EstimateZTD           bool
	EstimateTropoGradient bool
	PressureHPA           float64
	TemperatureK          float64
	RelativeHumidity      float64
	Mapping               uint32
	VMFSamples            []PppVmfSiteSample
}

type PppReceiverAntennaNoaziPcvSample struct {
	ZenithDeg float64
	ValueM    float64
}

type PppReceiverAntennaAzimuthPcvSample struct {
	AzimuthDeg float64
	ZenithDeg  float64
	ValueM     float64
}

type PppReceiverAntennaCalibration struct {
	PCONEUM     [3]float64
	NoaziPCVM   []PppReceiverAntennaNoaziPcvSample
	AzimuthPCVM []PppReceiverAntennaAzimuthPcvSample
}

type PppReceiverAntennaOptions struct {
	Frequency1Label string
	Frequency1Hz    float64
	Frequency1      PppReceiverAntennaCalibration
	Frequency2Label string
	Frequency2Hz    float64
	Frequency2      PppReceiverAntennaCalibration
}

type PppSatelliteClockRecord struct {
	SatelliteID string
	GPSSeconds  float64
	ClockS      float64
}

type PppRangeCorrections struct {
	ReceiverAntenna       *PppReceiverAntennaOptions
	SatClockRelativity    bool
	SatelliteClockRecords []PppSatelliteClockRecord
	SolidEarthTide        bool
	PhaseWindup           bool
	SatelliteAntenna      bool
}

type PppFloatOptions struct {
	MaxIterations       int
	PositionToleranceM  float64
	ClockToleranceM     float64
	AmbiguityToleranceM float64
	ZTDToleranceM       float64
}

type PppFloatConfig struct {
	Epochs                     []PppEpoch
	InitialState               PppFloatState
	Weights                    PppMeasurementWeights
	Troposphere                PppTroposphereOptions
	Corrections                PppRangeCorrections
	Options                    PppFloatOptions
	HasElevationCutoff         bool
	ElevationCutoffDeg         float64
	ResidualScreen             bool
	EstimateResidualIonosphere bool
}

type PppFixedAmbiguityOptions struct {
	WavelengthsM   []PppFloatMapEntry
	OffsetsM       []PppFloatMapEntry
	RatioThreshold float64
}

type PppFixedConfig struct {
	Epochs                     []PppEpoch
	Weights                    PppMeasurementWeights
	Troposphere                PppTroposphereOptions
	Corrections                PppRangeCorrections
	Options                    PppFloatOptions
	HasElevationCutoff         bool
	ElevationCutoffDeg         float64
	Ambiguity                  PppFixedAmbiguityOptions
	EstimateResidualIonosphere bool
}

type PppSatScalarCorrection struct {
	SatelliteID string
	EpochIndex  int
	Value       float64
}

type PppSatVectorCorrection struct {
	SatelliteID string
	EpochIndex  int
	ValueM      [3]float64
}

type PppEpochVectorCorrection struct {
	EpochIndex int
	ValueM     [3]float64
}

type PppFloatAmbiguity struct {
	ID     string
	ValueM float64
}

type PppFixedAmbiguity struct {
	ID     string
	Cycles int64
	ValueM float64
}

type PppPositionCovariance struct {
	ECEFM2 [3][3]float64
	ENUM2  [3][3]float64
}

type PppPositionCovariances struct {
	Posterior      PppPositionCovariance
	Formal         PppPositionCovariance
	Temporal       PppPositionCovariance
	PosteriorScale float64
	TemporalScale  float64
}

type PppTemporalCorrelation struct {
	HasLag1            bool
	Lag1               float64
	HasDecorrelation   bool
	DecorrelationTimeS float64
	NominalSamples     int
	EffectiveSamples   float64
	VarianceInflation  float64
	ArcsUsed           int
}

type PppTropoGradient struct {
	HasGradient         bool
	NorthM              float64
	EastM               float64
	HasCovariance       bool
	CovarianceM2        [2][2]float64
	HasFormalCovariance bool
	FormalCovarianceM2  [2][2]float64
}

type PppFloatMetadata struct {
	Iterations     int
	Converged      bool
	Status         uint32
	HasZTDResidual bool
	ZTDResidualM   float64
	CodeRMSM       float64
	PhaseRMSM      float64
	WeightedRMSM   float64
	AmbiguityCount int
	ResidualCount  int
	UsedSatCount   int
}

type PppFixedMetadata struct {
	Iterations             int
	Converged              bool
	Status                 uint32
	HasZTDResidual         bool
	ZTDResidualM           float64
	CodeRMSM               float64
	PhaseRMSM              float64
	WeightedRMSM           float64
	FixedAmbiguityCount    int
	ResidualCount          int
	UsedSatCount           int
	IntegerStatus          uint32
	IntegerRatio           float64
	IntegerBestScore       float64
	HasIntegerSecondBest   bool
	IntegerSecondBestScore float64
	IntegerCandidates      int
}

type PppCorrections struct{}

const (
	PppTropoMappingNiellValue   = uint32(0)
	PppTropoMappingVMF1Value    = uint32(1)
	PppSolveStateToleranceValue = uint32(0)
	PppSolveMaxIterationsValue  = uint32(1)
	PppIntegerFixedValue        = uint32(0)
	PppIntegerNotFixedValue     = uint32(1)
	PppAutoInitReferenceValue   = uint32(0)
	PppAutoInitCanonicalValue   = uint32(1)
	PppVmfSiteMaxSamples        = int(8)
	PppVmfSiteClampDays         = float64(0.25)
)

func PppAutoInitOptionsInit() (PppAutoInitOptions, error) {
	return PppAutoInitOptions{}, unavailable()
}
func PppAutoInitStrategyDefault() (uint32, error) {
	return 0, unavailable()
}
func PppFloatOptionsInit() (PppFloatOptions, error) {
	return PppFloatOptions{}, unavailable()
}
func PppFixedAmbiguityOptionsInit() (PppFixedAmbiguityOptions, error) {
	return PppFixedAmbiguityOptions{}, unavailable()
}
func PppMeasurementWeightsInit() (PppMeasurementWeights, error) {
	return PppMeasurementWeights{}, unavailable()
}
func PppRangeCorrectionsInit() (PppRangeCorrections, error) {
	return PppRangeCorrections{}, unavailable()
}
func PppTroposphereOptionsInit() (PppTroposphereOptions, error) {
	return PppTroposphereOptions{}, unavailable()
}
func PppCorrectionsBuild(*SP3, []PppCorrectionEpoch, [3]float64, PppCorrectionsOptions) (*PppCorrections, error) {
	return nil, unavailable()
}
func PppCorrectionsBuildWithValidityAndTideConstants(*SP3, []PppCorrectionEpoch, [3]float64, PppCorrectionsOptions, uint32, uint32) (*PppCorrections, error) {
	return nil, unavailable()
}
func SolvePppFloat(*SP3, PppFloatConfig) (*PppFloatSolution, error) {
	return nil, unavailable()
}
func SolvePppFloatEpoch(*SP3, PppFloatConfig) (*PppFloatSolution, error) {
	return nil, unavailable()
}
func SolvePppAutoInitFloat(*SP3, PppFloatConfig, PppAutoInitOptions) (*PppFloatSolution, error) {
	return nil, unavailable()
}
func SolvePppAutoInitFloatWithStrategy(*SP3, PppFloatConfig, PppAutoInitOptions, uint32) (*PppFloatSolution, error) {
	return nil, unavailable()
}
func SolvePppAutoInitFixed(*SP3, PppFloatConfig, PppFixedConfig, PppAutoInitOptions) (*PppFixedSolution, error) {
	return nil, unavailable()
}
func SolvePppAutoInitFixedWithStrategy(*SP3, PppFloatConfig, PppFixedConfig, PppAutoInitOptions, uint32) (*PppFixedSolution, error) {
	return nil, unavailable()
}
func SolvePppFixed(*SP3, *PppFloatSolution, PppFixedConfig) (*PppFixedSolution, error) {
	return nil, unavailable()
}
func (*PppCorrections) Close() error {
	return nil
}
func (*PppCorrections) CodeBias() ([]PppSatScalarCorrection, error) {
	return nil, unavailable()
}
func (*PppCorrections) DegradedReason() (uint32, error) {
	return 0, unavailable()
}
func (*PppCorrections) OceanLoading() ([]PppEpochVectorCorrection, error) {
	return nil, unavailable()
}
func (*PppCorrections) PoleTide() ([]PppEpochVectorCorrection, error) {
	return nil, unavailable()
}
func (*PppCorrections) SatPCOECEF() ([]PppSatVectorCorrection, error) {
	return nil, unavailable()
}
func (*PppCorrections) SatPCV() ([]PppSatScalarCorrection, error) {
	return nil, unavailable()
}
func (*PppCorrections) Tide() ([]PppEpochVectorCorrection, error) {
	return nil, unavailable()
}
func (*PppCorrections) Windup() ([]PppSatScalarCorrection, error) {
	return nil, unavailable()
}
func (err *PppCorrectionsBuildError) Error() string {
	if err == nil {
		return "sidereon: PPP corrections build failed"
	}
	if err.Cause != nil {
		return fmt.Sprintf("sidereon: PPP corrections build failed (kind %d): %v", err.Kind, err.Cause)
	}
	return fmt.Sprintf("sidereon: PPP corrections build failed (kind %d)", err.Kind)
}
func (err *PppCorrectionsBuildError) Unwrap() error {
	if err == nil {
		return nil
	}
	return err.Cause
}
func (*PppFixedSolution) Close() error {
	return nil
}
func (*PppFixedSolution) FixedAmbiguities() ([]PppFixedAmbiguity, error) {
	return nil, unavailable()
}
func (*PppFixedSolution) FloatPosition() ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func (*PppFixedSolution) Metadata() (PppFixedMetadata, error) {
	return PppFixedMetadata{}, unavailable()
}
func (*PppFixedSolution) Position() ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func (*PppFixedSolution) PositionCovariances() (PppPositionCovariances, error) {
	return PppPositionCovariances{}, unavailable()
}
func (*PppFixedSolution) TemporalCorrelation() (PppTemporalCorrelation, error) {
	return PppTemporalCorrelation{}, unavailable()
}
func (*PppFixedSolution) TropoGradient() (PppTropoGradient, error) {
	return PppTropoGradient{}, unavailable()
}
func (*PppFixedSolution) UsedIDs() ([]string, error) {
	return nil, unavailable()
}
func (*PppFixedSolution) UsedSatelliteIDs() ([]string, error) {
	return nil, unavailable()
}
func (*PppFloatSolution) Ambiguities() ([]PppFloatAmbiguity, error) {
	return nil, unavailable()
}
func (*PppFloatSolution) Close() error {
	return nil
}
func (*PppFloatSolution) Metadata() (PppFloatMetadata, error) {
	return PppFloatMetadata{}, unavailable()
}
func (*PppFloatSolution) Position() ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func (*PppFloatSolution) PositionCovariances() (PppPositionCovariances, error) {
	return PppPositionCovariances{}, unavailable()
}
func (*PppFloatSolution) TemporalCorrelation() (PppTemporalCorrelation, error) {
	return PppTemporalCorrelation{}, unavailable()
}
func (*PppFloatSolution) TropoGradient() (PppTropoGradient, error) {
	return PppTropoGradient{}, unavailable()
}
func (*PppFloatSolution) UsedIDs() ([]string, error) {
	return nil, unavailable()
}
func (*PppFloatSolution) UsedSatelliteIDs() ([]string, error) {
	return nil, unavailable()
}
