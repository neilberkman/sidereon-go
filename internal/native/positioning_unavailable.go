//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

import "time"

type SP3State struct {
	PositionM      [3]float64
	HasClock       bool
	ClockS         float64
	HasVelocity    bool
	VelocityMPerS  [3]float64
	HasClockRate   bool
	ClockRateSPerS float64
	ClockEvent     bool
	ClockPredicted bool
	Maneuver       bool
	OrbitPredicted bool
}

type SP3PredictionSummary struct {
	EpochCount             int
	ObservedThroughPresent bool
	ObservedThroughJ2000S  float64
}

type SP3 struct{}

func LoadSP3([]byte) (*SP3, error)                                { return nil, unavailable() }
func LoadSP3WithGapThresholdFactor([]byte, float64) (*SP3, error) { return nil, unavailable() }
func (*SP3) Close() error                                         { return nil }
func (*SP3) EpochCount() (int, error) {
	return 0, unavailable()
}
func (*SP3) Epochs() ([]float64, error)          { return nil, unavailable() }
func (*SP3) Satellites() ([]string, error)       { return nil, unavailable() }
func (*SP3) State(string, int) (SP3State, error) { return SP3State{}, unavailable() }
func (*SP3) PredictionSummary() (SP3PredictionSummary, error) {
	return SP3PredictionSummary{}, unavailable()
}
func (*SP3) GapThresholdFactor() (float64, error) { return 0, unavailable() }

type SPPObservation struct {
	SatelliteID  string
	PseudorangeM float64
}

type SPPConfig struct {
	Observations     []SPPObservation
	TRxJ2000S        float64
	TRxSecondOfDayS  float64
	DayOfYear        float64
	InitialGuess     [4]float64
	Ionosphere       bool
	Troposphere      bool
	WithGeodetic     bool
	KlobucharAlpha   [4]float64
	KlobucharBeta    [4]float64
	PressureHPA      float64
	TemperatureK     float64
	RelativeHumidity float64
	Models           NativeSPPModelOptions
	Validation       *NativeSolutionValidationOptions
	// PseudorangeCode is a SidereonPseudorangeCode value; C refuses unknown values.
	PseudorangeCode uint32
}

type NativeSPPModelOptions struct {
	QZSSClock, TroposphereModel uint32
}

type SPPGeometryQuality struct {
	Tier                uint32
	Redundancy          int32
	Rank                int
	ConditionNumber     float64
	GDOP                float64
	RAIMCheckable       bool
	CovarianceValidated bool
}
type SPPMetadata struct {
	Iterations          int
	Converged           bool
	Status              uint32
	IonosphereApplied   bool
	TroposphereApplied  bool
	OuterIterations     int
	HasFinalRobustScale bool
	FinalRobustScaleM   float64
	UsedCount           int
	SystemCount         int
	Redundancy          int64
	RAIMCheckable       bool
	GeometryQuality     SPPGeometryQuality
}
type SPPSolution struct {
	RTKLIBSingleClockDOP     *Dop
	PositionM                [3]float64
	ReceiverClockS           float64
	UsedSatelliteCount       int
	UsedSatelliteIDs         []string
	ExtrapolatedSatelliteIDs []string
	ResidualsM               []float64
	ResidualRMSM             float64
	IonosphereModels         []SystemIonosphere
	PseudorangeVariancesM2   []float64
	Weights                  []float64
	DOP                      *Dop
	Geodetic                 *Geodetic
	Metadata                 SPPMetadata
}
type SppSolutionHandle struct{}

type StaticPositionEpochInput struct {
	Inputs  SppInputsV2
	Weights []float64
}
type NativeSolutionValidationOptions struct {
	HasMaxGDOP                                                                  bool
	MaxGDOP                                                                     float64
	HasMaxPDOP                                                                  bool
	MaxPDOP, MinPlausibleRadiusM, MaxPlausibleRadiusM, MaxConvergedResidualRMSM float64
}
type NativeGlonassChannel struct {
	Slot    uint8
	Channel int8
}
type NativeSPPValidationOptions struct {
	MaxGDOPEnabled                                                              bool
	MaxGDOP                                                                     float64
	MaxPDOPEnabled                                                              bool
	MaxPDOP, MinPlausibleRadiusM, MaxPlausibleRadiusM, MaxConvergedResidualRMSM float64
}
type NativeSPPSolvePolicy struct {
	UseValidationOptions bool
	Validation           NativeSPPValidationOptions
	CoarseSearchEnabled  bool
	CoarseSearchSeeds    int
}
type SppInputsV2 struct {
	Base                    SPPConfig
	Models                  NativeSPPModelOptions
	BeidouEnabled           bool
	BeidouAlpha, BeidouBeta [4]float64
	RobustEnabled           bool
	Robust                  NativeSPPRobustConfig
	Policy                  NativeSPPSolvePolicy
	GlonassChannels         []NativeGlonassChannel
}
type NativeSPPRobustConfig struct {
	HuberK, ScaleFloorM float64
	MaxOuter            uint64
	OuterToleranceM     float64
}
type StaticPositionOptionsInput struct {
	InitialPositionM [3]float64
	WithGeodetic     bool
	RobustEnabled    bool
	Robust           NativeSPPRobustConfig
	Models           NativeSPPModelOptions
	// Subproblem is the native number of the trust-region step.
	Subproblem uint32
}
type RtkRinexStaticBaselineConfig struct {
	BaseM                [3]float64
	ArcOptions           RtkRinexArcOptions
	ReferenceMode        uint32
	ReferenceSatellite   string
	ReferencePerSystem   []RtkArcReferenceEntry
	Model                RtkMeasurementModel
	BaselinePriorSigmaM  float64
	AmbiguityPriorSigmaM float64
	InitialBaselineM     [3]float64
	UpdateOptions        RtkArcUpdateOptions
	Preprocessing        RtkArcPreprocessing
	FloatOptions         RtkFloatOptions
	FixedOptions         RtkFixedOptions
	ResidualOptions      RtkResidualValidationOptions
}
type StaticReferenceStationRinexConfigInput struct {
	ReferencePositionM [3]float64
	EnableCodeDGNSS    bool
	EnableCarrierRTK   bool
	WithGeodetic       bool
	Carrier            RtkRinexStaticBaselineConfig
	CodePolicy         *NativeSPPSolvePolicy
}
type StaticPositionClockBias struct {
	EpochIndex int
	System     uint32
	ClockS     float64
}
type StaticPositionEpochInfluence struct {
	EpochIndex           int
	OmittedMeasurements  int
	Status               uint32
	HasPositionDelta     bool
	PositionDeltaM       [3]float64
	PositionDeltaNormM   float64
	HasResidualRMS       bool
	ResidualRMSM         float64
	MinRobustWeightRatio float64
}
type StaticPositionMetadata struct {
	Iterations          int
	OuterIterations     int
	UsedMeasurements    int
	Parameters          int
	Converged           bool
	HasFinalRobustScale bool
	Status              uint32
	FinalRobustScaleM   float64
	Redundancy          int64
	GeometryQuality     SPPGeometryQuality
}
type StaticPositionResidual struct {
	EpochIndex        int
	SatelliteID       string
	ResidualM         float64
	BaseWeight        float64
	EffectiveWeight   float64
	RobustWeightRatio float64
}
type StaticPositionRejectedSat struct {
	SatelliteID string
	Reason      uint32
}
type StaticPositionSatelliteBatchInfluence struct {
	SatelliteID          string
	OmittedMeasurements  int
	Status               uint32
	HasPositionDelta     bool
	PositionDeltaM       [3]float64
	PositionDeltaNormM   float64
	HasResidualRMS       bool
	ResidualRMSM         float64
	MinRobustWeightRatio float64
}
type StaticPositionSatelliteInfluence struct {
	EpochIndex         int
	SatelliteID        string
	Status             uint32
	HasPositionDelta   bool
	PositionDeltaM     [3]float64
	PositionDeltaNormM float64
	HasResidualRMS     bool
	ResidualRMSM       float64
	ResidualM          float64
	BaseWeight         float64
	EffectiveWeight    float64
	RobustWeightRatio  float64
}
type StaticReferenceEpochDiagnostic struct {
	Mode                   int
	EpochIndex             int
	UsedSatelliteCount     int
	RejectedSatelliteCount int
	HasCodeResidualRMS     bool
	HasPhaseResidualRMS    bool
	HasResidualRMS         bool
	CodeResidualRMSM       float64
	PhaseResidualRMSM      float64
	ResidualRMSM           float64
}
type StaticReferenceStationMetadata struct {
	Mode                   uint32
	FixStatus              uint32
	HasGeodetic            bool
	Geodetic               Geodetic
	BaselineM              float64
	HasCodeSolution        bool
	HasCarrierSolution     bool
	DiagnosticCount        int
	ModeReportCount        int
	CarrierIntegerStatus   uint32
	HasCarrierIntegerRatio bool
	CarrierIntegerRatio    float64
	CodeDiagnosticCount    int
	CarrierDiagnosticCount int
}
type StaticReferenceModeReport struct {
	Mode             uint32
	Status           uint32
	UsedEpochs       int
	SkippedEpochs    int
	UsedMeasurements int
	HasError         bool
}
type StaticPositionSolution struct{}
type NativeSPPRejectedSatelliteV2 struct {
	SatelliteID    string
	Reason         uint32
	HasSize        bool
	OrbitM, ClockM float64
}
type StaticReferenceStationSolution struct{}

func StaticPositionOptionsInit() (StaticPositionOptionsInput, error) {
	return StaticPositionOptionsInput{}, unavailable()
}
func SolveStaticPositionBroadcast(*BroadcastEphemeris, []StaticPositionEpochInput, *StaticPositionOptionsInput) (*StaticPositionSolution, uint32, error) {
	return nil, 0, unavailable()
}
func SolveStaticPositionSP3(*SP3, []StaticPositionEpochInput, *StaticPositionOptionsInput) (*StaticPositionSolution, uint32, error) {
	return nil, 0, unavailable()
}
func SolveBroadcastV2AtExactEpoch(*BroadcastEphemeris, SppInputsV2, *ExactEpoch) (*SppSolutionHandle, error) {
	return nil, unavailable()
}
func SolveBroadcastV2(*BroadcastEphemeris, SppInputsV2) (*SppSolutionHandle, error) {
	return nil, unavailable()
}
func (s *StaticPositionSolution) Close() error                  { return nil }
func (s *StaticPositionSolution) Position() ([3]float64, error) { return [3]float64{}, unavailable() }
func (s *StaticPositionSolution) PositionCovarianceECEFM2() ([9]float64, error) {
	return [9]float64{}, unavailable()
}
func (s *StaticPositionSolution) PositionCovarianceENUM2() ([9]float64, error) {
	return [9]float64{}, unavailable()
}
func (s *StaticPositionSolution) ClockBiases() ([]StaticPositionClockBias, error) {
	return nil, unavailable()
}
func (s *StaticPositionSolution) EpochInfluence() ([]StaticPositionEpochInfluence, error) {
	return nil, unavailable()
}
func (s *StaticPositionSolution) Geodetic() (Geodetic, bool, error) {
	return Geodetic{}, false, unavailable()
}
func (s *StaticPositionSolution) Metadata() (StaticPositionMetadata, error) {
	return StaticPositionMetadata{}, unavailable()
}
func (s *StaticPositionSolution) RejectedSats(int) ([]StaticPositionRejectedSat, error) {
	return nil, unavailable()
}
func (s *StaticPositionSolution) RejectedSatsV2(int) ([]NativeSPPRejectedSatelliteV2, error) {
	return nil, unavailable()
}
func (s *StaticPositionSolution) Residuals() ([]StaticPositionResidual, error) {
	return nil, unavailable()
}
func (s *StaticPositionSolution) SatelliteBatchInfluence() ([]StaticPositionSatelliteBatchInfluence, error) {
	return nil, unavailable()
}
func (s *StaticPositionSolution) SatelliteInfluence() ([]StaticPositionSatelliteInfluence, error) {
	return nil, unavailable()
}
func (s *StaticPositionSolution) StateCovarianceM2() ([]float64, error) { return nil, unavailable() }
func StaticReferenceStationRinexConfigInit() (StaticReferenceStationRinexConfigInput, error) {
	return StaticReferenceStationRinexConfigInput{}, unavailable()
}
func SolveStaticReferenceStationRinex(*SP3, *RinexObs, *RinexObs, StaticReferenceStationRinexConfigInput) (*StaticReferenceStationSolution, error) {
	return nil, unavailable()
}
func (s *StaticReferenceStationSolution) Close() error { return nil }
func (s *StaticReferenceStationSolution) BaselineECEF() ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func (s *StaticReferenceStationSolution) PositionECEF() ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func (s *StaticReferenceStationSolution) CovarianceECEF() ([9]float64, error) {
	return [9]float64{}, unavailable()
}
func (s *StaticReferenceStationSolution) CovarianceENU() ([9]float64, error) {
	return [9]float64{}, unavailable()
}
func (s *StaticReferenceStationSolution) Diagnostics() ([]StaticReferenceEpochDiagnostic, error) {
	return nil, unavailable()
}
func (s *StaticReferenceStationSolution) Metadata() (StaticReferenceStationMetadata, error) {
	return StaticReferenceStationMetadata{}, unavailable()
}
func (s *StaticReferenceStationSolution) ModeReports() ([]StaticReferenceModeReport, error) {
	return nil, unavailable()
}

func (*SP3) Solve(SPPConfig) (SPPSolution, error) { return SPPSolution{}, unavailable() }

type TLEMetadata struct {
	CatalogNumber           string
	Classification          string
	InternationalDesignator string
	EpochYear               int
	EpochDayOfYear          float64
	InclinationDeg          float64
	RAANDeg                 float64
	Eccentricity            float64
	ArgumentOfPerigeeDeg    float64
	MeanAnomalyDeg          float64
	MeanMotionRevPerDay     float64
	MeanMotionDot           float64
	MeanMotionDoubleDot     float64
	BStar                   float64
	HasEphemerisType        bool
	EphemerisType           int
	HasElementSetNumber     bool
	ElementSetNumber        int
	HasRevolutionNumber     bool
	RevolutionNumber        int
}
type TLELines struct{ Line1, Line2 string }
type TEMEState struct {
	EpochJ2000S                float64
	PositionKm, VelocityKmPerS [3]float64
}
type TLE struct{}
type TLEChecksumWarning struct {
	LineNumber uint8
	Kind       uint32
	Found      uint8
	Computed   uint8
	Expected   uint8
}

const (
	TLEOpsModeAFSPCValue    uint32 = 0
	TLEOpsModeImprovedValue uint32 = 1
)

func ParseTLE(string, string) (*TLE, error)                          { return nil, unavailable() }
func LoadTLE(string, string, uint32) (*TLE, error)                   { return nil, unavailable() }
func LoadTLEWithPolicy(string, string, uint32, uint32) (*TLE, error) { return nil, unavailable() }
func (*TLE) Close() error                                            { return nil }
func (*TLE) Metadata() (TLEMetadata, error)                          { return TLEMetadata{}, unavailable() }
func (*TLE) Lines() (TLELines, error)                                { return TLELines{}, unavailable() }
func (*TLE) ChecksumWarnings() ([]TLEChecksumWarning, error)         { return nil, unavailable() }
func (*TLE) Propagate([]time.Time) ([]TEMEState, error) {
	return nil, unavailable()
}

type GroundStation struct {
	LatitudeDeg  float64
	LongitudeDeg float64
	AltitudeM    float64
}

type SatellitePass struct {
	AOS, LOS, Culmination time.Time
	MaxElevationDeg       float64
	DurationS             float64
}

type PassFinderOptions struct {
	ElevationMaskDeg     float64
	StepSeconds          float64
	TimeToleranceSeconds float64
}

type PassList struct{}
type GroundTrack struct{}
type LookAngles struct{}

func PassFinderDefaults() (PassFinderOptions, error) {
	return PassFinderOptions{}, unavailable()
}
func (*TLE) FindPasses(GroundStation, time.Time, time.Time, *PassFinderOptions) (*PassList, error) {
	return nil, unavailable()
}
func (*TLE) GroundTrack([]time.Time) (*GroundTrack, error) {
	return nil, unavailable()
}
func (*TLE) LookAngles(GroundStation, []time.Time) (*LookAngles, error) {
	return nil, unavailable()
}
func (*PassList) Close() error                     { return nil }
func (*PassList) Count() (int, error)              { return 0, unavailable() }
func (*PassList) Values() ([]SatellitePass, error) { return nil, unavailable() }
func (*GroundTrack) Close() error                  { return nil }
func (*GroundTrack) Count() (int, error)           { return 0, unavailable() }
func (*GroundTrack) Values() ([]Geodetic, error)   { return nil, unavailable() }
func (*LookAngles) Close() error                   { return nil }
func (*LookAngles) Count() (int, error)            { return 0, unavailable() }
func (*LookAngles) Values() ([]LookAngle, error)   { return nil, unavailable() }
