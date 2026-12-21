//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type ExactSp3Request struct{}

type Sp3MergeInputIdentity struct{}

type NativeSp3MergeOptions struct {
	PositionToleranceM             float64
	ClockToleranceS                float64
	MinAgree                       int
	ClockMinCommon                 int
	Combine                        uint32
	PrecedenceScope                uint32
	OutlierRejectEnabled           bool
	OutlierRejectPositionTolerance float64
	OutlierRejectClockTolerance    float64
	TargetEpochIntervalEnabled     bool
	TargetEpochIntervalS           float64
	Systems                        []uint32
	AssertedFrameLabelSets         [][]string
	HelmertFrameReconciliation     bool
	ProvenanceMode                 uint32
	VerifyContinuity               *Sp3ContinuityOptions
}

type NativeSp3ArtifactIdentity struct {
	RequestedIdentity ProductIdentity
	ResolvedIdentity  ProductIdentity
	Distribution      uint32
	OfficialFilename  string
	ProductSHA256     string
	ProductByteLength uint64
	ArchiveSHA256     string
	ArchiveByteLength uint64
	Compression       uint32
}

type NativeSp3AgreementSummary struct {
	PositionRMSPresent bool
	PositionRMSM       float64
	PositionMaxPresent bool
	PositionMaxM       float64
	ClockRMSPresent    bool
	ClockRMSS          float64
	ClockMaxPresent    bool
	ClockMaxS          float64
}

type NativeSp3EpochAgreement struct {
	EpochJ2000S     float64
	Satellites      int
	PositionRMSM    float64
	PositionMaxM    float64
	ClockRMSPresent bool
	ClockRMSS       float64
	ClockMaxPresent bool
	ClockMaxS       float64
}

type NativeSp3MergeFlag struct {
	EpochJ2000S float64
	Satellite   string
	SourceCount int
}

type NativeSp3FrameReconciliation struct {
	SourceIndex               int
	SourceLabelLen            int
	TargetLabelLen            int
	Method                    uint32
	AssertedLabelCount        int
	SourceFramePresent        bool
	SourceFrame               uint32
	TargetFramePresent        bool
	TargetFrame               uint32
	CatalogFramePresent       bool
	CatalogSourceFrame        uint32
	CatalogTargetFrame        uint32
	CatalogInverse            bool
	ReferenceEpochYearPresent bool
	ReferenceEpochYear        float64
	ParametersPresent         bool
	TranslationMM             [3]float64
	ScalePPB                  float64
	RotationMAS               [3]float64
	RatesPresent              bool
	TranslationMMPerYear      [3]float64
	ScalePPBPerYear           float64
	RotationMASPerYear        [3]float64
	ProvenanceLen             int
	EpochYearSpanPresent      bool
	EpochYearStart            float64
	EpochYearEnd              float64
	RecordsAffected           int
	Identity                  bool
}

type NativeVisibilityPass struct {
	Satellite     string
	RiseStepIndex int
	SetStepIndex  int
	PeakElevation float64
	PeakStepIndex int
}

type NativeVisibilitySeriesPoint struct {
	StepIndex int
	Visible   int
}

type NativeGeometryVisible struct {
	Satellite    string
	ElevationDeg float64
	AzimuthDeg   float64
}

const (
	ExactSp3CoverageHalfOpen                  = uint32(0)
	ExactSp3CoverageInclusive                 = uint32(1)
	Sp3FrameReconciliationAssertedEquivalence = uint32(0)
	Sp3FrameReconciliationHelmert             = uint32(1)
	Sp3MergeCombineMean                       = uint32(0)
	Sp3MergeCombineMedian                     = uint32(1)
	Sp3MergeCombinePrecedence                 = uint32(2)
	Sp3MergePrecedenceCell                    = uint32(0)
	Sp3MergePrecedenceSatelliteArc            = uint32(1)
	Sp3MergeFlagQuarantined                   = uint32(0)
	Sp3MergeFlagSingleSource                  = uint32(1)
	Sp3MergeFlagPositionOutlier               = uint32(2)
	Sp3MergeFlagClockOutlier                  = uint32(3)
)

func Sp3MergeOptionsInit() (NativeSp3MergeOptions, error) {
	return NativeSp3MergeOptions{}, unavailable()
}
func ExactSp3RequestNew(int, uint8, uint8, string, string, string, string) (*ExactSp3Request, error) {
	return nil, unavailable()
}
func ExactSp3RequestFromIdentity(ProductIdentity) (*ExactSp3Request, error) {
	return nil, unavailable()
}
func LoadExactSP3([]byte, *ExactSp3Request) (*SP3, uint32, error) {
	return nil, 0, unavailable()
}
func LoadExactSP3WithGapThresholdFactor([]byte, *ExactSp3Request, float64) (*SP3, uint32, error) {
	return nil, 0, unavailable()
}
func ValidateExactSP3(*SP3, *ExactSp3Request) (uint32, error) {
	return 0, unavailable()
}
func MergeSP3([]*SP3, *NativeSp3MergeOptions) (*SP3, *Sp3MergeReport, error) {
	return nil, nil, unavailable()
}
func MergeInputIdentity([]NativeSp3ArtifactIdentity, *NativeSp3MergeOptions) (*Sp3MergeInputIdentity, error) {
	return nil, unavailable()
}
func (*ExactSp3Request) Close() error {
	return nil
}
func (*SP3) GeometryPasses([3]float64, float64, float64, uint64, float64, []uint32) ([]NativeVisibilityPass, error) {
	return nil, unavailable()
}
func (*SP3) GeometryVisibilitySeries([3]float64, float64, float64, uint64, float64, []uint32) ([]NativeVisibilitySeriesPoint, error) {
	return nil, unavailable()
}
func (*SP3) GeometryVisible([3]float64, float64, float64, []uint32) ([]NativeGeometryVisible, error) {
	return nil, unavailable()
}
func (*SP3) ObservableState(string, float64) ([3]float64, float64, bool, error) {
	return [3]float64{}, 0, false, unavailable()
}
func (*SP3) ObservableStates([]string, []float64) ([]NativeObservableStateRow, error) {
	return nil, unavailable()
}
func (*SP3) ObservableStatesShared([]string, float64) ([]NativeObservableStateRow, error) {
	return nil, unavailable()
}
func (*SP3) PredictObservables(string, [3]float64, float64, *NativeObservablesOptions) (NativePredictedObservables, error) {
	return NativePredictedObservables{}, unavailable()
}
func (*SP3) PredictObservablesBatch([]NativePredictRequest, *NativeObservablesOptions) ([]NativePredictedObservables, []bool, error) {
	return nil, nil, unavailable()
}
func (*SP3) PredictRanges([]NativePredictRequest, *NativeObservablesOptions) ([]NativeRangePrediction, error) {
	return nil, unavailable()
}
func (*SP3) StencilExtent() (float64, float64, error) {
	return 0, 0, unavailable()
}
func (*Sp3MergeInputIdentity) Close() error {
	return nil
}
func (*Sp3MergeInputIdentity) Contributor(int) (NativeSp3ArtifactIdentity, error) {
	return NativeSp3ArtifactIdentity{}, unavailable()
}
func (*Sp3MergeInputIdentity) ContributorCount() (int, error) {
	return 0, unavailable()
}
func (*Sp3MergeInputIdentity) PrecedenceContributor(int) (NativeSp3ArtifactIdentity, error) {
	return NativeSp3ArtifactIdentity{}, unavailable()
}
func (*Sp3MergeInputIdentity) PrecedenceContributorCount() (bool, int, error) {
	return false, 0, unavailable()
}
func (*Sp3MergeInputIdentity) SchemaVersion() (uint8, error) {
	return 0, unavailable()
}
func (*Sp3MergeInputIdentity) StableID() ([]byte, error) {
	return nil, unavailable()
}
func (*Sp3MergeReport) AgreementSummary() (NativeSp3AgreementSummary, error) {
	return NativeSp3AgreementSummary{}, unavailable()
}
func (*Sp3MergeReport) AssertedLabel(int, int) ([]byte, error) {
	return nil, unavailable()
}
func (*Sp3MergeReport) Close() error {
	return nil
}
func (*Sp3MergeReport) ContinuityVerdictJSON(*SP3, float64, float64) ([]byte, error) {
	return nil, unavailable()
}
func (*Sp3MergeReport) EpochAgreement(int) (NativeSp3EpochAgreement, error) {
	return NativeSp3EpochAgreement{}, unavailable()
}
func (*Sp3MergeReport) EpochAgreementCount() (int, error) {
	return 0, unavailable()
}
func (*Sp3MergeReport) Flag(uint32, int) (NativeSp3MergeFlag, error) {
	return NativeSp3MergeFlag{}, unavailable()
}
func (*Sp3MergeReport) FlagCount(uint32) (int, error) {
	return 0, unavailable()
}
func (*Sp3MergeReport) FlagSources(uint32, int) ([]int, error) {
	return nil, unavailable()
}
func (*Sp3MergeReport) FrameReconciliation(int) (NativeSp3FrameReconciliation, error) {
	return NativeSp3FrameReconciliation{}, unavailable()
}
func (*Sp3MergeReport) FrameReconciliationCount() (int, error) {
	return 0, unavailable()
}
func (*Sp3MergeReport) Provenance(int) ([]byte, error) {
	return nil, unavailable()
}
func (*Sp3MergeReport) SourceLabel(int) ([]byte, error) {
	return nil, unavailable()
}
func (*Sp3MergeReport) TargetLabel(int) ([]byte, error) {
	return nil, unavailable()
}
