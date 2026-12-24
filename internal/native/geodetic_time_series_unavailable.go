//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type GeodeticPositionSample struct {
	EpochYear         float64
	PositionM         [3]float64
	CovariancePresent bool
	CovarianceM2      [9]float64
}

type GeodeticPositionSeries struct {
	Frame     uint32
	Reference Geodetic
	Samples   []GeodeticPositionSample
}

type MidasOptions struct {
	DominantPeriodYears, PeriodToleranceYears float64
	MinPairs                                  int
}

type MidasComponentStats struct {
	PairCount, RetainedPairCount         int
	SlopeSigmaMPerYr, EffectivePairCount float64
}

type MidasVelocity struct {
	RateENU, SigmaENU     [3]float64
	CovarianceENUM2PerYr2 [9]float64
	ComponentStats        [3]MidasComponentStats
	SampleCount           int
	SpanYears             float64
	Quality               uint32
}

type StepDetectionOptions struct {
	WindowYears, ScoreThreshold, MinOffsetM float64
	MinSamplesEachSide                      int
	MinSeparationYears                      float64
	Midas                                   MidasOptions
}

type StepCandidate struct {
	EpochYear               float64
	OffsetENU               [3]float64
	Score                   float64
	BeforeCount, AfterCount int
	Heuristic               uint32
}

type TrajectoryModel struct {
	ReferenceEpochPresent            bool
	ReferenceEpochYear               float64
	IncludeAnnual, IncludeSemiannual bool
	OffsetEpochsYear                 []float64
}

type TrajectoryFitOptions struct {
	Loss           uint32
	FScaleM        float64
	MaxNFEVPresent bool
	MaxNFEV        int
	// Subproblem is the native number of the trust-region step.
	Subproblem uint32
}

type TrajectoryComponent struct {
	PositionM, VelocityMPerYr float64
	AnnualSinPresent          bool
	AnnualSinM                float64
	AnnualCosPresent          bool
	AnnualCosM                float64
	SemiannualSinPresent      bool
	SemiannualSinM            float64
	SemiannualCosPresent      bool
	SemiannualCosM            float64
	OffsetCount               int
}

type TrajectorySummary struct {
	ReferenceEpochYear       float64
	TermCount, CovarianceDim int
	ResidualRMSENU           [3]float64
	GeometryQuality          GeometryQuality
	Status                   int32
	NFEV, NJEV               int
	Cost, Optimality         float64
}

type TrajectoryTerm struct {
	Kind        uint32
	OffsetIndex int
	EpochYear   float64
}

type GeodeticTrajectory struct{}

type GeodeticStationMotion struct {
	ID                            string
	RateENU, RawRateENU, SigmaENU [3]float64
	LocalVelocity                 MidasVelocity
}

type GeodeticNetworkStation struct {
	ID        string
	Reference Geodetic
	Series    GeodeticPositionSeries
}

type GeodeticNetworkFrame struct {
	Origin           Geodetic
	RemoveCommonMode bool
}

type GeodeticMotionField struct{}

const (
	GeodeticTimeSeriesFrameENUValue                           = uint32(0)
	GeodeticTimeSeriesFrameECEFValue                          = uint32(1)
	GeodeticTimeSeriesQualityNominalValue                     = uint32(0)
	GeodeticTimeSeriesQualityShortSpanValue                   = uint32(1)
	GeodeticTrajectoryLossLinearValue                         = uint32(0)
	GeodeticTrajectoryLossSoftL1Value                         = uint32(1)
	GeodeticTrajectoryLossHuberValue                          = uint32(2)
	GeodeticTrajectoryLossCauchyValue                         = uint32(3)
	GeodeticTrajectoryLossArctanValue                         = uint32(4)
	GeodeticTrajectoryTermPositionValue                       = uint32(0)
	GeodeticTrajectoryTermVelocityValue                       = uint32(1)
	GeodeticTrajectoryTermAnnualSinValue                      = uint32(2)
	GeodeticTrajectoryTermAnnualCosValue                      = uint32(3)
	GeodeticTrajectoryTermSemiannualSinValue                  = uint32(4)
	GeodeticTrajectoryTermSemiannualCosValue                  = uint32(5)
	GeodeticTrajectoryTermOffsetValue                         = uint32(6)
	GeodeticStepDetectionHeuristicDetrendedSlidingMedianValue = uint32(0)
)

func MidasDefaults() (MidasOptions, error) {
	return MidasOptions{}, unavailable()
}
func StepDetectionDefaults() (StepDetectionOptions, error) {
	return StepDetectionOptions{}, unavailable()
}
func TrajectoryFitDefaults() (TrajectoryFitOptions, error) {
	return TrajectoryFitOptions{}, unavailable()
}
func VelocityMIDAS(GeodeticPositionSeries, *MidasOptions) (MidasVelocity, error) {
	return MidasVelocity{}, unavailable()
}
func DetectGeodeticSteps(GeodeticPositionSeries, *StepDetectionOptions) ([]StepCandidate, error) {
	return nil, unavailable()
}
func FitGeodeticTrajectory(GeodeticPositionSeries, TrajectoryModel, *TrajectoryFitOptions) (*GeodeticTrajectory, error) {
	return nil, unavailable()
}
func NetworkField([]GeodeticNetworkStation, GeodeticNetworkFrame) (*GeodeticMotionField, error) {
	return nil, unavailable()
}
func (*GeodeticMotionField) Close() error {
	return nil
}
func (*GeodeticMotionField) CommonMode() ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func (*GeodeticMotionField) Stations() ([]GeodeticStationMotion, error) {
	return nil, unavailable()
}
func (*GeodeticTrajectory) Close() error {
	return nil
}
func (*GeodeticTrajectory) Components() ([3]TrajectoryComponent, error) {
	return [3]TrajectoryComponent{}, unavailable()
}
func (*GeodeticTrajectory) Offsets(int) ([]float64, error) {
	return nil, unavailable()
}
func (*GeodeticTrajectory) ParameterCovariance() ([]float64, error) {
	return nil, unavailable()
}
func (*GeodeticTrajectory) Summary() (TrajectorySummary, error) {
	return TrajectorySummary{}, unavailable()
}
func (*GeodeticTrajectory) Terms() ([]TrajectoryTerm, error) {
	return nil, unavailable()
}
