//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type NativeRinexSPPOptions struct {
	Ionosphere, Troposphere, InitialGuessEnabled bool
	InitialGuess                                 [4]float64
	PressureHPA, TemperatureK, RelativeHumidity  float64
	RobustEnabled                                bool
	Robust                                       NativeSPPRobustConfig
	Models                                       NativeSPPModelOptions
}

type NativeRinexSPPEpoch struct {
	Index, ObservationCount int
	Epoch                   NativeCalendarEpoch
}

type NativeSPPRejectedSatellite struct {
	SatelliteID string
	Reason      uint32
}

type NativeSPPSystemClock struct {
	System    uint32
	ReceiverS float64
}

type NativeSPPSystemTDOP struct {
	System uint32
	TDOP   float64
}

type RinexSPPInputs struct{}

type RinexSPPSolutions struct{}

type SPPBatch struct{}

func RINEXSPPOptionsInit() (NativeRinexSPPOptions, error) {
	return NativeRinexSPPOptions{}, unavailable()
}
func SPPInputsV2Init() (SppInputsV2, error) {
	return SppInputsV2{}, unavailable()
}
func SolveSPPV2(*SP3, SppInputsV2) (*SppSolutionHandle, error) {
	return nil, unavailable()
}
func SolveSPPV2AtExactEpoch(*SP3, SppInputsV2, *ExactEpoch) (*SppSolutionHandle, error) {
	return nil, unavailable()
}
func SolveSPPBatchSerial(*SP3, []SppInputsV2, bool, NativeSPPSolvePolicy) (*SPPBatch, error) {
	return nil, unavailable()
}
func SolveSPPBatchParallel(*SP3, []SppInputsV2, bool, NativeSPPSolvePolicy) (*SPPBatch, error) {
	return nil, unavailable()
}
func SolveSPPBatchV2Serial(*SP3, []SppInputsV2) (*SPPBatch, error) {
	return nil, unavailable()
}
func SolveSPPWithDoppler(*SP3, SppInputsV2, []NativeSppDopplerObservation) (NativeSppDopplerResult, error) {
	return NativeSppDopplerResult{}, unavailable()
}
func SolveSPPFromRINEXObs(*BroadcastEphemeris, *RinexObs, *NativeRinexSPPOptions, bool, *NativeSPPSolvePolicy) (*RinexSPPSolutions, error) {
	return nil, unavailable()
}
func SPPInputsFromRINEXObs(*RinexObs, *BroadcastEphemeris, *NativeRinexSPPOptions) (*RinexSPPInputs, error) {
	return nil, unavailable()
}
func FallbackOptionsInit() (FallbackOptions, error) {
	return FallbackOptions{}, unavailable()
}
func SolveWithFallbackV2([]*SP3, *BroadcastEphemeris, SppInputsV3, *FallbackOptions) (*SourcedSolution, error) {
	return nil, unavailable()
}
func SolveWithFallback([]*SP3, *BroadcastEphemeris, SPPConfig, StalenessPolicy) (*SourcedSolution, error) {
	return nil, unavailable()
}
func (*RinexSPPInputs) Close() error {
	return nil
}
func (*RinexSPPInputs) Count() (int, error) {
	return 0, unavailable()
}
func (*RinexSPPInputs) Epoch(int) (NativeRinexSPPEpoch, error) {
	return NativeRinexSPPEpoch{}, unavailable()
}
func (*RinexSPPInputs) EpochInputs(int) (SppInputsV2, error) {
	return SppInputsV2{}, unavailable()
}
func (*RinexSPPInputs) EpochInputsV3(int) (SppInputsV3, error) {
	return SppInputsV3{}, unavailable()
}
func (*RinexSPPSolutions) Close() error {
	return nil
}
func (*RinexSPPSolutions) Count() (int, error) {
	return 0, unavailable()
}
func (*RinexSPPSolutions) EngineError(int) (*EngineError, error) {
	return nil, unavailable()
}
func (*RinexSPPSolutions) Epoch(int) (NativeRinexSPPEpoch, error) {
	return NativeRinexSPPEpoch{}, unavailable()
}
func (*RinexSPPSolutions) Solution(int) (*SppSolutionHandle, error) {
	return nil, unavailable()
}
func (*RinexSPPSolutions) SolutionError(int) (string, error) {
	return "", unavailable()
}
func (*RinexSPPSolutions) SolutionOK(int) (bool, error) {
	return false, unavailable()
}
func (*SPPBatch) Close() error {
	return nil
}
func (*SPPBatch) Count() (int, error) {
	return 0, unavailable()
}
func (*SPPBatch) EngineError(int) (*EngineError, error) {
	return nil, unavailable()
}
func (*SPPBatch) EpochOK(int) (bool, error) {
	return false, unavailable()
}
func (*SPPBatch) Error(int) (string, error) {
	return "", unavailable()
}
func (*SPPBatch) Solution(int) (*SppSolutionHandle, error) {
	return nil, unavailable()
}
func (*SppSolutionHandle) Close() error {
	return nil
}
func (*SppSolutionHandle) CovarianceECEFM2() ([9]float64, error) {
	return [9]float64{}, unavailable()
}
func (*SppSolutionHandle) CovarianceENUM2() ([9]float64, error) {
	return [9]float64{}, unavailable()
}
func (*SppSolutionHandle) ReceiverClockDrift() (float64, bool, error) {
	return 0, false, unavailable()
}
func (*SppSolutionHandle) RejectedSatellites() ([]NativeSPPRejectedSatellite, error) {
	return nil, unavailable()
}
func (*SppSolutionHandle) RejectedSatellitesV2() ([]NativeSPPRejectedSatelliteV2, error) {
	return nil, unavailable()
}
func (*SppSolutionHandle) Solution() (SPPSolution, error) {
	return SPPSolution{}, unavailable()
}
func (*SppSolutionHandle) SystemClocks() ([]NativeSPPSystemClock, error) {
	return nil, unavailable()
}
func (*SppSolutionHandle) SystemTDOPs() ([]NativeSPPSystemTDOP, error) {
	return nil, unavailable()
}
