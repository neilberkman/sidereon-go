//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type RtkArcObservationInput struct {
	SatelliteID, AmbiguityID string
	CodeM, PhaseM            float64
	HasLLI                   bool
	LLI                      int64
}

type RtkArcPositionEntry struct {
	ID        string
	PositionM [3]float64
}

type RtkArcEpochInput struct {
	Base, Rover             []RtkArcObservationInput
	SatellitePositions      []RtkArcPositionEntry
	BaseSatellitePositions  []RtkArcPositionEntry
	RoverSatellitePositions []RtkArcPositionEntry
	HasVelocityMPS          bool
	VelocityMPS             [3]float64
	HasPredictionTime       bool
	PredictionTimeS         float64
	PredictionEpoch         *ExactEpoch
}

type RtkArcReferenceEntry struct {
	System      uint32
	SatelliteID string
}

type RtkArcPreprocessing struct {
	HasCycleSlip        bool
	CycleSlip           uint32
	HasHatchWindowCap   bool
	HatchWindowCap      int
	HasElevationMaskDeg bool
	ElevationMaskDeg    float64
}

type RtkArcEpochMetadata struct {
	ElevationMaskConverged                                                    bool
	ReleasedHoldCount, ReferenceSatelliteCount, ElevationMaskedSatelliteCount int
	ReportedBaselineM, FloatBaselineM                                         [3]float64
	IntegerFixed                                                              bool
	IntegerRatio                                                              float64
	NewlyFixedCount, FixedIDCount                                             int
	FixedDoubleDifferenceCount, UsedSatelliteCount                            int
	SDAmbiguityCount, ResidualCount                                           int
	HasSearch                                                                 bool
}

type RtkArcReference struct {
	System, ReferenceID string
}

type RtkArcSplitArc struct {
	Receiver                       uint32
	SatelliteID, AmbiguityID       string
	StartEpochIndex, EndEpochIndex int
	EpochCount                     int
}

type RtkArcConfigInput struct {
	BaseM                [3]float64
	ReferenceMode        uint32
	ReferenceSatellite   string
	ReferencePerSystem   []RtkArcReferenceEntry
	Model                RtkMeasurementModel
	BaselinePriorSigmaM  float64
	AmbiguityPriorSigmaM float64
	InitialBaselineM     [3]float64
	Wavelengths          []RtkFloatMapEntry
	Offsets              []RtkFloatMapEntry
	UpdateOptions        RtkArcUpdateOptions
	ReceiverAntenna      *RtkReceiverAntennaCorrections
	Preprocessing        RtkArcPreprocessing
	MinAmbiguityEpochs   int
}

type RtkDualFrequencyObservationInput struct {
	AmbiguityID                      string
	P1M, P2M, Phi1Cycles, Phi2Cycles float64
	F1Hz, F2Hz                       float64
	HasLLI1, HasLLI2                 bool
	LLI1, LLI2                       int64
}

type RtkDualFrequencySatelliteObservationInput struct {
	SatelliteID string
	Base, Rover RtkDualFrequencyObservationInput
}

type RtkDualFrequencyArcEpochInput struct {
	JDWhole, JDFraction     float64
	HasEpochSortKey         bool
	EpochSortKey            string
	HasGapTimeS             bool
	GapTimeS                float64
	Observations            []RtkDualFrequencySatelliteObservationInput
	SatellitePositions      []RtkArcPositionEntry
	BaseSatellitePositions  []RtkArcPositionEntry
	RoverSatellitePositions []RtkArcPositionEntry
	HasVelocityMPS          bool
	VelocityMPS             [3]float64
	HasPredictionTime       bool
	PredictionTimeS         float64
	GapEpoch                *ExactEpoch
	PredictionEpoch         *ExactEpoch
}

type RtkWideLaneCycleInput struct {
	ID     string
	Cycles int64
}

type RtkWideLaneOptions struct {
	MinEpochs       int
	ToleranceCycles float64
	SkipShort       bool
}

type RtkWideLaneConfigInput struct {
	BaseM              [3]float64
	ReferenceMode      uint32
	ReferenceSatellite string
	ReferencePerSystem []RtkArcReferenceEntry
	Options            RtkWideLaneOptions
	HasCycleSlip       bool
	CycleSlipPolicy    uint32
	CycleSlipOptions   CycleSlipOptions
}

type RtkIonosphereFreeConfigInput struct {
	BaseM              [3]float64
	InitialBaselineM   [3]float64
	ReferenceMode      uint32
	ReferenceSatellite string
	ReferencePerSystem []RtkArcReferenceEntry
	ApplyTroposphere   bool
}

type RtkArcSolution struct{}

type RtkIonosphereFreeArcSolution struct{}

type RtkWideLaneArcSolution struct{}

type ReleasedRtkHold struct {
	AmbiguityID string
	Reason      uint32
}

func SolveRtkArc([]RtkArcEpochInput, RtkArcConfigInput) (*RtkArcSolution, error) {
	return nil, unavailable()
}
func FixWideLaneRtkArc([]RtkDualFrequencyArcEpochInput, RtkWideLaneConfigInput) (*RtkWideLaneArcSolution, error) {
	return nil, unavailable()
}
func PrepareIonosphereFreeRtkArc([]RtkDualFrequencyArcEpochInput, []RtkWideLaneCycleInput, RtkIonosphereFreeConfigInput) (*RtkIonosphereFreeArcSolution, error) {
	return nil, unavailable()
}
func (*RtkArcSolution) Close() error {
	return nil
}
func (*RtkArcSolution) DroppedSatellites() ([]string, error) {
	return nil, unavailable()
}
func (*RtkArcSolution) ElevationMaskedSatellites() ([]string, error) {
	return nil, unavailable()
}
func (*RtkArcSolution) EpochCount() (int, error) {
	return 0, unavailable()
}
func (*RtkArcSolution) EpochElevationMaskedSatellites(int) ([]string, error) {
	return nil, unavailable()
}
func (*RtkArcSolution) EpochMetadata(int) (RtkArcEpochMetadata, error) {
	return RtkArcEpochMetadata{}, unavailable()
}
func (*RtkArcSolution) EpochReferenceSatellites(int) ([]string, error) {
	return nil, unavailable()
}
func (*RtkArcSolution) EpochReleasedHolds(int) ([]ReleasedRtkHold, error) {
	return nil, unavailable()
}
func (*RtkArcSolution) EpochSDAmbiguities(int) ([]RtkAmbiguity, error) {
	return nil, unavailable()
}
func (*RtkArcSolution) EpochStringIDs(int, uint32) ([]string, error) {
	return nil, unavailable()
}
func (*RtkArcSolution) EpochUsedSatellites(int) ([]string, error) {
	return nil, unavailable()
}
func (*RtkArcSolution) FinalBaseline() ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func (*RtkArcSolution) FinalEpochCount() (int, error) {
	return 0, unavailable()
}
func (*RtkArcSolution) MeasurementCovariance() ([]float64, error) {
	return nil, unavailable()
}
func (*RtkArcSolution) References() ([]RtkArcReference, error) {
	return nil, unavailable()
}
func (*RtkArcSolution) SplitCycleSlipArcs() ([]RtkArcSplitArc, error) {
	return nil, unavailable()
}
func (*RtkIonosphereFreeArcSolution) Close() error {
	return nil
}
func (*RtkIonosphereFreeArcSolution) EpochBaseObservations(int) ([]RtkRinexArcObservation, error) {
	return nil, unavailable()
}
func (*RtkIonosphereFreeArcSolution) EpochBaseSatellitePositions(int) ([]RtkRinexArcPosition, error) {
	return nil, unavailable()
}
func (*RtkIonosphereFreeArcSolution) EpochCount() (int, error) {
	return 0, unavailable()
}
func (*RtkIonosphereFreeArcSolution) EpochMetadata(int) (RtkRinexArcEpochMetadata, error) {
	return RtkRinexArcEpochMetadata{}, unavailable()
}
func (*RtkIonosphereFreeArcSolution) EpochRoverObservations(int) ([]RtkRinexArcObservation, error) {
	return nil, unavailable()
}
func (*RtkIonosphereFreeArcSolution) EpochRoverSatellitePositions(int) ([]RtkRinexArcPosition, error) {
	return nil, unavailable()
}
func (*RtkIonosphereFreeArcSolution) EpochSatellitePositions(int) ([]RtkRinexArcPosition, error) {
	return nil, unavailable()
}
func (*RtkIonosphereFreeArcSolution) OffsetsM() ([]RtkRinexMapValue, error) {
	return nil, unavailable()
}
func (*RtkIonosphereFreeArcSolution) References() ([]RtkArcReference, error) {
	return nil, unavailable()
}
func (*RtkIonosphereFreeArcSolution) WavelengthsM() ([]RtkRinexMapValue, error) {
	return nil, unavailable()
}
func (*RtkWideLaneArcSolution) Close() error {
	return nil
}
