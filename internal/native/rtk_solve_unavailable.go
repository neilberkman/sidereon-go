//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type RtkSatMeasurement struct {
	SatelliteID, SDAmbiguityID                     string
	BaseCodeM, BasePhaseM, RoverCodeM, RoverPhaseM float64
	BaseTXPos, RoverTXPos, Pos                     [3]float64
}

type RtkEpoch struct {
	References, NonReference []RtkSatMeasurement
	HasVelocityMPS           bool
	VelocityMPS              [3]float64
	DTS                      float64
}

type RtkAmbiguitySatellite struct {
	ID, SatelliteID string
}

type RtkFloatMapEntry struct {
	ID    string
	Value float64
}

type RtkFloatConfig struct {
	Epochs           []RtkEpoch
	BaseECEFM        [3]float64
	AmbiguityIDs     []string
	Model            RtkMeasurementModel
	InitialBaselineM [3]float64
	Options          RtkFloatOptions
}

type RtkFloatMetadata struct {
	Iterations, NObservations, AmbiguityCount, ResidualCount, UsedSatCount int
	Converged                                                              bool
	Status                                                                 uint32
	CodeRMSM, PhaseRMSM, WeightedRMSM                                      float64
	GeometryQuality                                                        GeometryQuality
}

type RtkAmbiguity struct {
	ID     string
	ValueM float64
}

type RtkFloatSolution struct{}

func SolveRtkFloat(RtkFloatConfig) (*RtkFloatSolution, error) {
	return nil, unavailable()
}
func (*RtkFloatSolution) Ambiguities() ([]RtkAmbiguity, error) {
	return nil, unavailable()
}
func (*RtkFloatSolution) BaselineECEF() ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func (*RtkFloatSolution) BaselineENU() ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func (*RtkFloatSolution) Close() error {
	return nil
}
func (*RtkFloatSolution) Metadata() (RtkFloatMetadata, error) {
	return RtkFloatMetadata{}, unavailable()
}
func (*RtkFloatSolution) UsedSatelliteIDs() ([]string, error) {
	return nil, unavailable()
}
