//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type NativeARAIMRow struct {
	SatelliteID  string
	LineOfSight  LineOfSight
	System       uint32
	ElevationRad float64
}

type NativeARAIMGeometry struct {
	Rows         []NativeARAIMRow
	Receiver     Geodetic
	ClockSystems []uint32
}

type NativeARAIMSatelliteModel struct {
	SigmaURA, SigmaURE float64
	HasEffectiveInt    bool
	EffectiveInt       float64
	HasEffectiveAcc    bool
	EffectiveAcc       float64
	BNom, PSat         float64
}

type NativeARAIMConstellation struct {
	System  uint32
	PConst  float64
	Default NativeARAIMSatelliteModel
}

type NativeARAIMSatellite struct {
	SatelliteID string
	Model       NativeARAIMSatelliteModel
}

type NativeARAIMISM struct {
	Constellations []NativeARAIMConstellation
	Satellites     []NativeARAIMSatellite
}

type NativeARAIMAllocation struct {
	PHMITotal, PHMIVert, PHMIHor, PFAVert, PFAHor, PThresholdUnmonitored, PEMT float64
	MaxFaultOrder                                                              uint64
}

type NativeARAIMFaultMode struct {
	ExcludedCount                      uint64
	HasExcludedConstellation           bool
	ExcludedConstellation              uint32
	Prior                              float64
	SigmaIntENU, BiasENU, ThresholdENU [3]float64
	Monitorable                        bool
}

type NativeARAIMSummary struct {
	HPLM, VPLM, SigmaAccHM, SigmaAccVM, EMTM, PUnmonitored float64
	Available, Availability                                bool
	FaultModeCount                                         uint64
}

type ARAIMResult struct{}

type NativeReliabilityOptions struct {
	Alpha, Beta            float64
	HasLambda0             bool
	Lambda0, MinRedundancy float64
}

type NativeReliabilityRow struct {
	ID     string
	Design []float64
	Sigma  float64
}

type NativeReliabilityObservation struct {
	ID             string
	Redundancy     float64
	HasMDB         bool
	MDB            float64
	HasExternal    bool
	External       [3]float64
	HasBiasToNoise bool
	BiasToNoise    float64
	Uncheckable    bool
}

type NativeReliabilitySummary struct {
	NObs, NParams, DOF     uint64
	SumRedundancy, Lambda0 float64
	HasMaxMDB              bool
	MaxMDBID               string
	MaxMDB                 float64
	MinRedundancyID        string
	MinRedundancy          float64
	NUncheckable           uint64
}

type ReliabilityReport struct{}

type RangeFDEResult struct{}

type NativeRangeFDEOptions struct {
	PFA              float64
	HasPFA           bool
	MaxExclusions    *uint64
	MinRedundancy    *uint64
	MaxExclusionRMSM *float64
}

type NativeRangeFDERow struct {
	ID       string
	Residual float64
	Design   []float64
	Weight   float64
}

type NativeRangeFDEGlobalTest struct {
	WeightedSumSquares float64
	DOF                int64
	HasThreshold       bool
	Threshold          float64
	Testable           bool
	FaultDetected      bool
}

type NativeRangeFDEDiagnostic struct {
	ID                                  string
	Excluded                            bool
	PostFitResidual, NormalizedResidual float64
}

type NativeRangeFDEOutput struct {
	StateDimension         uint64
	Correction, Covariance []float64
	Global                 NativeRangeFDEGlobalTest
	Iterations             uint64
	Excluded               []string
	Diagnostics            []NativeRangeFDEDiagnostic
}

type ARAIMDetailedResult struct{}

func RunARAIM(NativeARAIMGeometry, NativeARAIMISM, NativeARAIMAllocation) (*ARAIMResult, error) {
	return nil, unavailable()
}
func ARAIMAllocationLPV200() (NativeARAIMAllocation, error) {
	return NativeARAIMAllocation{}, unavailable()
}
func ReliabilityOptionsDefault() (NativeReliabilityOptions, error) {
	return NativeReliabilityOptions{}, unavailable()
}
func ReliabilityDesign([]NativeReliabilityRow, NativeReliabilityOptions) (*ReliabilityReport, error) {
	return nil, unavailable()
}
func ReliabilityARAIM(NativeARAIMGeometry, NativeARAIMISM, NativeReliabilityOptions) (*ReliabilityReport, error) {
	return nil, unavailable()
}
func RangeFDEOptionsDefault() (NativeRangeFDEOptions, error) {
	return NativeRangeFDEOptions{}, unavailable()
}
func RangeFDE([]NativeRangeFDERow, NativeRangeFDEOptions) (*RangeFDEResult, error) {
	return nil, unavailable()
}
func ARAIMSatelliteModelADDV30(uint32, float64, float64, float64, float64, float64) (NativeARAIMSatelliteModel, error) {
	return NativeARAIMSatelliteModel{}, unavailable()
}
func DefaultARAIMAlgorithm() uint32 { panic(unavailable()) }
func ARAIMWithAlgorithm(NativeARAIMGeometry, NativeARAIMISM, NativeARAIMAllocation, uint32) (*ARAIMResult, error) {
	return nil, unavailable()
}
func ARAIMDetailed(NativeARAIMGeometry, NativeARAIMISM, NativeARAIMAllocation, uint32) (*ARAIMDetailedResult, error) {
	return nil, unavailable()
}
func (*ARAIMDetailedResult) Close() error {
	return nil
}
func (*ARAIMDetailedResult) Equal(*ARAIMDetailedResult) (bool, error) {
	return false, unavailable()
}
func (*ARAIMDetailedResult) ModeStatuses() ([]uint32, error) {
	return nil, unavailable()
}
func (*ARAIMDetailedResult) Result() (*ARAIMResult, error) {
	return nil, unavailable()
}
func (*ARAIMResult) Close() error {
	return nil
}
func (*ARAIMResult) Equal(*ARAIMResult) (bool, error) {
	return false, unavailable()
}
func (*ARAIMResult) Excluded(int) ([]string, error) {
	return nil, unavailable()
}
func (*ARAIMResult) FaultModes() ([]NativeARAIMFaultMode, error) {
	return nil, unavailable()
}
func (*ARAIMResult) Summary() (NativeARAIMSummary, error) {
	return NativeARAIMSummary{}, unavailable()
}
func (*RangeFDEResult) Close() error {
	return nil
}
func (*RangeFDEResult) Output() (NativeRangeFDEOutput, error) {
	return NativeRangeFDEOutput{}, unavailable()
}
func (*RangeFDEResult) Values(uint32) ([]float64, error) {
	return nil, unavailable()
}
func (*ReliabilityReport) Close() error {
	return nil
}
func (*ReliabilityReport) Observations() ([]NativeReliabilityObservation, error) {
	return nil, unavailable()
}
func (*ReliabilityReport) Summary() (NativeReliabilitySummary, error) {
	return NativeReliabilitySummary{}, unavailable()
}
func IntegrityErrorEllipse2x2([4]float64, float64) (ErrorEllipse2, error) {
	return ErrorEllipse2{}, unavailable()
}
func IntegrityErrorEllipse2x2Unit([4]float64) (ErrorEllipse2, error) {
	return ErrorEllipse2{}, unavailable()
}
func IntegrityMetricSigma([]float64, []float64) (float64, error) {
	return 0, unavailable()
}
func IntegrityMetricCross([]float64, []float64, []float64) (float64, error) {
	return 0, unavailable()
}
func IntegrityNormalQ(float64) float64 {
	panic(unavailable())
}
func IntegrityErfcInv(float64) (float64, bool, error) {
	return 0, false, unavailable()
}
func IntegrityNormalQInv(float64) (float64, bool, error) {
	return 0, false, unavailable()
}
