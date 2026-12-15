//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type VelocityObservation struct {
	SatelliteID         string
	Value               float64
	CarrierHz           float64
	SatelliteClockDrift float64
}

type VelocityOptions struct {
	Observable uint32
	LightTime  bool
	Sagnac     bool
}

type VelocitySolution struct{}

type MovingBaselineStatus uint32

type MovingBaselineEpochSummary struct {
	BasePositionM   [3]float64
	BaselineM       [3]float64
	BaselineLengthM float64
	Status          MovingBaselineStatus
	Float           RtkFloatMetadata
	Fixed           RtkFixedMetadata
}

type MovingBaselineSolution struct{}

type MovingBaselineEpoch struct {
	BasePositionM       [3]float64
	Epoch               RtkEpoch
	AmbiguityIDs        []string
	AmbiguitySatellites []RtkAmbiguitySatellite
	WavelengthsM        []RtkFloatMapEntry
	OffsetsM            []RtkFloatMapEntry
	FloatOnlySystems    []uint32
}

type MovingBaselineConfig struct {
	Epochs           []MovingBaselineEpoch
	Model            RtkMeasurementModel
	FloatOptions     RtkFloatOptions
	FixedOptions     RtkFixedOptions
	InitialBaselineM [3]float64
	WarmStart        bool
	ReceiverAntenna  *RtkReceiverAntennaCorrections
}

const (
	VelocityObservableRangeRateValue = uint32(0)
	VelocityObservableDopplerValue   = uint32(1)
	MovingBaselineStatusFixedValue   = uint32(0)
	MovingBaselineStatusFloatValue   = uint32(1)
)

func VelocityOptionsDefaults() (VelocityOptions, error) {
	return VelocityOptions{}, unavailable()
}
func SolveVelocity(*SP3, []VelocityObservation, [3]float64, float64, *VelocityOptions) (*VelocitySolution, error) {
	return nil, unavailable()
}
func SolveVelocityBroadcast(*BroadcastEphemeris, []VelocityObservation, [3]float64, float64, *VelocityOptions) (*VelocitySolution, error) {
	return nil, unavailable()
}
func SolveMovingBaseline(MovingBaselineConfig) (*MovingBaselineSolution, error) {
	return nil, unavailable()
}
func (*MovingBaselineSolution) Close() error {
	return nil
}
func (*MovingBaselineSolution) Epoch(int) (MovingBaselineEpochSummary, error) {
	return MovingBaselineEpochSummary{}, unavailable()
}
func (*MovingBaselineSolution) EpochCount() (int, error) {
	return 0, unavailable()
}
func (*VelocitySolution) ClockDrift() (float64, error) {
	return 0, unavailable()
}
func (*VelocitySolution) Close() error {
	return nil
}
func (*VelocitySolution) Residuals() ([]float64, error) {
	return nil, unavailable()
}
func (*VelocitySolution) Speed() (float64, error) {
	return 0, unavailable()
}
func (*VelocitySolution) StateCovariance() ([16]float64, error) {
	return [16]float64{}, unavailable()
}
func (*VelocitySolution) UsedSatelliteCount() (int, error) {
	return 0, unavailable()
}
func (*VelocitySolution) UsedSatelliteIDs() ([]string, error) {
	return nil, unavailable()
}
func (*VelocitySolution) Velocity() ([3]float64, error) {
	return [3]float64{}, unavailable()
}
