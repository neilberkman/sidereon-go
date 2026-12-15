//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type ScenarioObservation struct {
	EpochIndex         int
	SatelliteID        string
	CodeObservable     string
	PhaseObservable    string
	DopplerObservable  string
	CarrierHz          float64
	PseudorangeM       float64
	CarrierPhaseCycles float64
	DopplerHz          float64
}

type ScenarioReceiverTruth struct {
	TRxJ2000S       float64
	PositionECEFM   [3]float64
	VelocityECEFMPS [3]float64
	ClockM          float64
	ClockRateMPS    float64
}

type ScenarioSummary struct {
	SchemaVersion          uint32
	Seed                   uint64
	ReceiverTruthCount     int
	ObservationCount       int
	EpochOffsetCount       int
	DeterminismFingerprint uint64
	JSONLength             int
}

type ScenarioTerms struct {
	GeometricRangeM                       float64
	SatelliteClockM                       float64
	ReceiverClockM                        float64
	SatelliteClockErrorM                  float64
	IonosphereM                           float64
	TroposphereM                          float64
	ThermalNoiseM                         float64
	MultipathM                            float64
	QuantizationM                         float64
	CarrierPhaseGeometricCycles           float64
	CarrierPhaseReceiverClockCycles       float64
	CarrierPhaseSatelliteClockCycles      float64
	CarrierPhaseSatelliteClockErrorCycles float64
	CarrierPhaseIonosphereCycles          float64
	CarrierPhaseTroposphereCycles         float64
	CarrierPhaseThermalNoiseCycles        float64
	CarrierPhaseBiasCycles                float64
	CarrierPhaseQuantizationCycles        float64
	DopplerSatelliteMotionHz              float64
	DopplerReceiverMotionHz               float64
	DopplerSatelliteClockHz               float64
	DopplerReceiverClockHz                float64
	DopplerSatelliteClockErrorHz          float64
	DopplerThermalNoiseHz                 float64
	DopplerQuantizationHz                 float64
}

type ScenarioSimulation struct{}

func ScenarioSimulateJSON([]byte) (*ScenarioSimulation, error) {
	return nil, unavailable()
}
func ScenarioSimulateJSONWithBroadcast([]byte, *BroadcastEphemeris) (*ScenarioSimulation, error) {
	return nil, unavailable()
}
func ScenarioSimulateJSONWithBroadcastAndIonex([]byte, *BroadcastEphemeris, *Ionex) (*ScenarioSimulation, error) {
	return nil, unavailable()
}
func ScenarioSimulateJSONWithIonex([]byte, *Ionex) (*ScenarioSimulation, error) {
	return nil, unavailable()
}
func ScenarioSimulateJSONWithSP3([]byte, *SP3) (*ScenarioSimulation, error) {
	return nil, unavailable()
}
func ScenarioSimulateJSONWithSP3AndIonex([]byte, *SP3, *Ionex) (*ScenarioSimulation, error) {
	return nil, unavailable()
}
func (*ScenarioSimulation) Close() error {
	return nil
}
func (*ScenarioSimulation) EpochOffsets() ([]int, error) {
	return nil, unavailable()
}
func (*ScenarioSimulation) JSON() ([]byte, error) {
	return nil, unavailable()
}
func (*ScenarioSimulation) Observations() ([]ScenarioObservation, error) {
	return nil, unavailable()
}
func (*ScenarioSimulation) ReceiverTruth() ([]ScenarioReceiverTruth, error) {
	return nil, unavailable()
}
func (*ScenarioSimulation) Summary() (ScenarioSummary, error) {
	return ScenarioSummary{}, unavailable()
}
func (*ScenarioSimulation) Terms() ([]ScenarioTerms, error) {
	return nil, unavailable()
}
