//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type RtkRinexArcObservation struct {
	SatelliteID, AmbiguityID string
	CodeM, PhaseM            float64
	HasLLI                   bool
	LLI                      int64
}

type RtkRinexArcPosition struct {
	SatelliteID string
	PositionM   [3]float64
}

type RtkRinexUnresolvedCarrier struct {
	Receiver       uint32
	EpochIndex     int
	SatelliteID    string
	ObservableCode string
}

type RtkRinexArcEpochMetadata struct {
	BaseCount, RoverCount, SatellitePositionCount           int
	BaseSatellitePositionCount, RoverSatellitePositionCount int
	HasVelocityMPS                                          bool
	VelocityMPS                                             [3]float64
	HasPredictionTime                                       bool
	PredictionTimeS                                         float64
}

type RtkRinexMapValue struct {
	ID    string
	Value float64
}

type RtkRinexDualFrequencyObservation struct {
	AmbiguityID                                  string
	P1M, P2M, Phi1Cycles, Phi2Cycles, F1Hz, F2Hz float64
	HasLLI1, HasLLI2                             bool
	LLI1, LLI2                                   int64
}

type RtkRinexDualFrequencySatelliteObservation struct {
	SatelliteID string
	Base, Rover RtkRinexDualFrequencyObservation
}

type RtkRinexDualFrequencyArcEpochMetadata struct {
	JDWhole, JDFraction, GapTimeS, PredictionTimeS float64
	HasGapTimeS, HasVelocityMPS, HasPredictionTime bool
	ObservationCount, SatellitePositionCount       int
	BaseSatellitePositionCount                     int
	RoverSatellitePositionCount                    int
	VelocityMPS                                    [3]float64
}

type RtkRinexArc struct{}

type RtkRinexDualFrequencyArc struct{}

func BuildRtkRinexArc(EphemerisSourceRef, *RinexObs, *RinexObs, *RtkRinexArcOptions) (*RtkRinexArc, error) {
	return nil, unavailable()
}
func BuildRtkRinexDualFrequencyArc(EphemerisSourceRef, *RinexObs, *RinexObs, *RtkRinexDualArcOptions) (*RtkRinexDualFrequencyArc, error) {
	return nil, unavailable()
}
func (*RtkRinexArc) Close() error {
	return nil
}
func (*RtkRinexArc) EpochBaseObservations(int) ([]RtkRinexArcObservation, error) {
	return nil, unavailable()
}
func (*RtkRinexArc) EpochBaseSatellitePositions(int) ([]RtkRinexArcPosition, error) {
	return nil, unavailable()
}
func (*RtkRinexArc) EpochCount() (int, error) {
	return 0, unavailable()
}
func (*RtkRinexArc) EpochMetadata(int) (RtkRinexArcEpochMetadata, error) {
	return RtkRinexArcEpochMetadata{}, unavailable()
}
func (*RtkRinexArc) EpochRoverObservations(int) ([]RtkRinexArcObservation, error) {
	return nil, unavailable()
}
func (*RtkRinexArc) EpochRoverSatellitePositions(int) ([]RtkRinexArcPosition, error) {
	return nil, unavailable()
}
func (*RtkRinexArc) EpochSatellitePositions(int) ([]RtkRinexArcPosition, error) {
	return nil, unavailable()
}
func (*RtkRinexArc) OffsetsM() ([]RtkRinexMapValue, error) {
	return nil, unavailable()
}
func (*RtkRinexArc) SkippedEpochCount() (int, error) {
	return 0, unavailable()
}
func (*RtkRinexArc) UnresolvedCarriers() ([]RtkRinexUnresolvedCarrier, error) {
	return nil, unavailable()
}
func (*RtkRinexArc) WavelengthsM() ([]RtkRinexMapValue, error) {
	return nil, unavailable()
}
func (*RtkRinexDualFrequencyArc) Close() error {
	return nil
}
func (*RtkRinexDualFrequencyArc) EpochBaseSatellitePositions(int) ([]RtkRinexArcPosition, error) {
	return nil, unavailable()
}
func (*RtkRinexDualFrequencyArc) EpochCount() (int, error) {
	return 0, unavailable()
}
func (*RtkRinexDualFrequencyArc) EpochMetadata(int) (RtkRinexDualFrequencyArcEpochMetadata, error) {
	return RtkRinexDualFrequencyArcEpochMetadata{}, unavailable()
}
func (*RtkRinexDualFrequencyArc) EpochObservations(int) ([]RtkRinexDualFrequencySatelliteObservation, error) {
	return nil, unavailable()
}
func (*RtkRinexDualFrequencyArc) EpochRoverSatellitePositions(int) ([]RtkRinexArcPosition, error) {
	return nil, unavailable()
}
func (*RtkRinexDualFrequencyArc) EpochSatellitePositions(int) ([]RtkRinexArcPosition, error) {
	return nil, unavailable()
}
func (*RtkRinexDualFrequencyArc) EpochSortKey(int) (string, error) {
	return "", unavailable()
}
func (*RtkRinexDualFrequencyArc) SkippedEpochCount() (int, error) {
	return 0, unavailable()
}
func (*RtkRinexDualFrequencyArc) UnresolvedCarriers() ([]RtkRinexUnresolvedCarrier, error) {
	return nil, unavailable()
}
