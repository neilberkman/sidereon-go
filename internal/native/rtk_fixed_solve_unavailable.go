//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type RtkReceiverAntennaNoAzimuthPCV struct {
	ZenithDeg, ValueM float64
}

type RtkReceiverAntennaAzimuthPCV struct {
	AzimuthDeg, ZenithDeg, ValueM float64
}

type RtkReceiverAntennaCalibration struct {
	PCONEUM      [3]float64
	NoAzimuthPCV []RtkReceiverAntennaNoAzimuthPCV
	AzimuthPCV   []RtkReceiverAntennaAzimuthPCV
}

type RtkReceiverAntennaCorrections struct {
	Base, Rover RtkReceiverAntennaCalibration
}

type RtkFixedConfig struct {
	Epochs              []RtkEpoch
	BaseECEFM           [3]float64
	AmbiguityIDs        []string
	AmbiguitySatellites []RtkAmbiguitySatellite
	Wavelengths         []RtkFloatMapEntry
	Offsets             []RtkFloatMapEntry
	Model               RtkMeasurementModel
	ReceiverAntenna     *RtkReceiverAntennaCorrections
	FloatOptions        RtkFloatOptions
	FixedOptions        RtkFixedOptions
	ResidualOptions     RtkResidualValidationOptions
	FloatOnlySystems    []uint32
	InitialBaselineM    [3]float64
}

type RtkFixedAmbiguity struct {
	ID     string
	Cycles int64
	ValueM float64
}

type RtkFixedMetadata struct {
	Iterations, NObservations, FreeAmbiguityCount, FixedAmbiguityCount int
	ResidualCount, UsedSatCount                                        int
	Converged                                                          bool
	Status, IntegerStatus                                              uint32
	CodeRMSM, PhaseRMSM, WeightedRMSM                                  float64
	HasIntegerRatio                                                    bool
	IntegerRatio                                                       float64
	HasIntegerBestScore                                                bool
	IntegerBestScore                                                   float64
	HasIntegerSecondBestScore                                          bool
	IntegerSecondBestScore                                             float64
	IntegerCandidates                                                  int
	GeometryQuality                                                    GeometryQuality
}

type RtkFixedSolution struct{}

func SolveRtkFixed(RtkFixedConfig) (*RtkFixedSolution, error) {
	return nil, unavailable()
}
func (*RtkFixedSolution) Close() error {
	return nil
}
func (*RtkFixedSolution) FixedAmbiguities() ([]RtkFixedAmbiguity, error) {
	return nil, unavailable()
}
func (*RtkFixedSolution) FixedBaselineECEF() ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func (*RtkFixedSolution) FixedBaselineENU() ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func (*RtkFixedSolution) FloatBaselineECEF() ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func (*RtkFixedSolution) FreeAmbiguities() ([]RtkAmbiguity, error) {
	return nil, unavailable()
}
func (*RtkFixedSolution) Metadata() (RtkFixedMetadata, error) {
	return RtkFixedMetadata{}, unavailable()
}
func (*RtkFixedSolution) UsedSatelliteIDs() ([]string, error) {
	return nil, unavailable()
}
