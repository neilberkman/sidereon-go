//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type PppRaimConfig struct {
	FalseAlarmProbability      float64
	MissedDetectionProbability float64
	MeasurementSigmaM          float64
	HasChiSquareThreshold      bool
	ChiSquareThreshold         float64
}

type PppRaimGeometryRow struct {
	SatelliteID string
	LineOfSight LineOfSight
}

type PppRaimProtectionLevels struct {
	HPLM, VPLM float64
}

type PppRaimSatelliteStatistic struct {
	SatelliteID                 string
	Code, Phase, Statistic      float64
	CodeTestable, PhaseTestable bool
}

type PppRaimResultValues struct {
	Status              uint32
	Detected            bool
	TestStatistic       float64
	HasThreshold        bool
	Threshold           float64
	Redundancy          int
	SatelliteStatistics []PppRaimSatelliteStatistic
	HasMostLikelyFault  bool
	MostLikelyFault     string
	HasHPLM             bool
	HPLM                float64
	HasVPLM             bool
	VPLM                float64
}

type PppRaimIdentificationValues struct {
	Statistics         []PppRaimSatelliteStatistic
	HasMostLikelyFault bool
	MostLikelyFault    string
}

type PppRaimFdeInfo struct {
	Status             uint32
	ExcludedSatellites []string
}

type PppRaimResult struct{}

type PppRaimIdentification struct{}

type PppRaimFdeResult struct{}

const (
	PppRaimStatusPassedValue                  = uint32(0)
	PppRaimStatusFaultDetectedValue           = uint32(1)
	PppRaimStatusNotEnoughRedundancyValue     = uint32(2)
	PppRaimFdeStatusCleanValue                = uint32(0)
	PppRaimFdeStatusRestoredValue             = uint32(1)
	PppRaimFdeStatusCannotExcludeValue        = uint32(2)
	PppRaimFdeStatusIntegrityNotRestoredValue = uint32(3)
	PppRaimFdeStatusUntestedValue             = uint32(4)
	PppRaimErrorInvalidConfigValue            = uint32(0)
	PppRaimErrorInvalidResidualValue          = uint32(1)
	PppRaimErrorInvalidGeometryValue          = uint32(2)
	PppRaimErrorDOPValue                      = uint32(3)
	PppRaimErrorSingularGeometryValue         = uint32(4)
	PppRaimErrorNumericalProtectionLevelValue = uint32(5)
	PppRaimErrorUnsupportedNoncentralityValue = uint32(6)
	PppRaimErrorUnsupportedDOFValue           = uint32(7)
	PppRaimFdeErrorSolveValue                 = uint32(0)
	PppRaimFdeErrorRaimValue                  = uint32(1)
)

func PppRaimConfigDefault() (PppRaimConfig, error) {
	return PppRaimConfig{}, unavailable()
}
func PppRaimErrorText(uint32) (string, error) {
	return "", unavailable()
}
func PppRaimFdeErrorText(uint32) (string, error) {
	return "", unavailable()
}
func PppRaimGeometryRowEqual(PppRaimGeometryRow, PppRaimGeometryRow) (bool, error) {
	return false, unavailable()
}
func PppRaimGlobalTest([]PppFloatResidual, int, PppRaimConfig) (*PppRaimResult, error) {
	return nil, unavailable()
}
func PppRaimGlobalTestWithGeometry([]PppFloatResidual, []PppRaimGeometryRow, PppRaimConfig) (*PppRaimResult, error) {
	return nil, unavailable()
}
func PppRaimPerSatelliteStatistics([]PppFloatResidual, []PppRaimGeometryRow, PppRaimConfig) (*PppRaimIdentification, error) {
	return nil, unavailable()
}
func PppRaimProtectionLevelsCompute([]PppRaimGeometryRow, Geodetic, PppRaimConfig) (PppRaimProtectionLevels, error) {
	return PppRaimProtectionLevels{}, unavailable()
}
func PppRaimProtectionLevelsWithWeights([]PppRaimGeometryRow, []float64, Geodetic, PppRaimConfig) (PppRaimProtectionLevels, error) {
	return PppRaimProtectionLevels{}, unavailable()
}
func PppRaimFaultFreeAccuracyBounds([]PppRaimGeometryRow, []float64, Geodetic, PppRaimConfig) (PppRaimProtectionLevels, error) {
	return PppRaimProtectionLevels{}, unavailable()
}
func PppRaimFdeFloatEpoch(EphemerisSourceRef, PppFloatConfig, PppRaimConfig) (*PppRaimFdeResult, error) {
	return nil, unavailable()
}
func PppSolveFloatEpochWithRaim(EphemerisSourceRef, PppFloatConfig, PppRaimConfig) (*PppRaimFdeResult, error) {
	return nil, unavailable()
}
func (*PppRaimFdeResult) Close() error {
	return nil
}
func (*PppRaimFdeResult) Equal(*PppRaimFdeResult) (bool, error) {
	return false, unavailable()
}
func (*PppRaimFdeResult) Info() (PppRaimFdeInfo, error) {
	return PppRaimFdeInfo{}, unavailable()
}
func (*PppRaimFdeResult) Raim() (*PppRaimResult, error) {
	return nil, unavailable()
}
func (*PppRaimFdeResult) Solution() (*PppFloatSolution, error) {
	return nil, unavailable()
}
func (*PppRaimIdentification) Close() error {
	return nil
}
func (*PppRaimIdentification) Equal(*PppRaimIdentification) (bool, error) {
	return false, unavailable()
}
func (*PppRaimIdentification) Values() (PppRaimIdentificationValues, error) {
	return PppRaimIdentificationValues{}, unavailable()
}
func (*PppRaimResult) Close() error {
	return nil
}
func (*PppRaimResult) Equal(*PppRaimResult) (bool, error) {
	return false, unavailable()
}
func (*PppRaimResult) Values() (PppRaimResultValues, error) {
	return PppRaimResultValues{}, unavailable()
}
