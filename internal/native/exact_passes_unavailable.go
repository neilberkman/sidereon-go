//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

import "time"

type ExactPassList struct{}
type TLEBatchExactPasses struct{}
type ConstellationExactPasses struct{}

func DefaultExactPassOptions() (ExactPassOptions, error) {
	return ExactPassOptions{}, unavailable()
}
func DefaultLookAngleOptions() (LookAngleOptions, error) {
	return LookAngleOptions{}, unavailable()
}
func (*TLE) FindExactPasses(GroundStation, time.Time, time.Time, *PassFinderOptions) (*ExactPassList, error) {
	return nil, unavailable()
}
func (*TLE) FindExactPassesWithValidity(GroundStation, time.Time, time.Time, *ExactPassOptions) (*ExactPassList, error) {
	return nil, unavailable()
}
func (*ExactPassList) Close() error                          { return nil }
func (*ExactPassList) Count() (int, error)                   { return 0, unavailable() }
func (*ExactPassList) Values() ([]ExactSatellitePass, error) { return nil, unavailable() }
func (*ExactPassList) ToUTCPasses() ([]SatellitePass, error) { return nil, unavailable() }
func (*ExactPassList) UT1Degraded() (uint32, error)          { return 0, unavailable() }
func BatchTLEFindExactPasses([]TLEPair, GroundStation, time.Time, time.Time, uint32, bool, *ExactPassOptions) (*TLEBatchExactPasses, error) {
	return nil, unavailable()
}
func (*TLEBatchExactPasses) Close() error                 { return nil }
func (*TLEBatchExactPasses) SatelliteCount() (int, error) { return 0, unavailable() }
func (*TLEBatchExactPasses) PassCount(int) (int, error)   { return 0, unavailable() }
func (*TLEBatchExactPasses) Values(int) ([]ExactSatellitePass, error) {
	return nil, unavailable()
}
func (*TLEBatchExactPasses) ToUTCPasses(int) ([]SatellitePass, error) {
	return nil, unavailable()
}
func (*TLEBatchExactPasses) UT1Degraded(int) (uint32, error)  { return 0, unavailable() }
func (*TLEBatchExactPasses) ErrorPayload(int) ([]byte, error) { return nil, unavailable() }
func (*SatelliteConstellation) ExactPasses(GroundStation, int64, int64, *ExactPassOptions) (*ConstellationExactPasses, error) {
	return nil, unavailable()
}
func (*ConstellationExactPasses) Close() error        { return nil }
func (*ConstellationExactPasses) Count() (int, error) { return 0, unavailable() }
func (*ConstellationExactPasses) Values() ([]FleetExactPass, error) {
	return nil, unavailable()
}
func (*ConstellationExactPasses) ToUTCPasses() ([]FleetPass, error) {
	return nil, unavailable()
}
func (*ConstellationExactPasses) UT1Degraded(int) (uint32, error)  { return 0, unavailable() }
func (*ConstellationExactPasses) ErrorPayload(int) ([]byte, error) { return nil, unavailable() }
func (*SatelliteConstellation) LookAnglesAtInstants(GroundStation, []NativeClockEpoch, bool, *LookAngleOptions) (*ConstellationLookAngleArcs, error) {
	return nil, unavailable()
}
func (*ConstellationLookAngleArcs) UT1Degraded(int) (uint32, error) { return 0, unavailable() }
func (*TLE) LookAngleAtInstant(GroundStation, NativeClockEpoch) (LookAngle, error) {
	return LookAngle{}, unavailable()
}
func (*TLE) LookAngleAtInstantWithValidity(GroundStation, NativeClockEpoch, *LookAngleOptions) (LookAngle, uint32, error) {
	return LookAngle{}, 0, unavailable()
}
func (*TLE) LookAnglesAtInstants(GroundStation, []NativeClockEpoch) (*LookAngles, error) {
	return nil, unavailable()
}
func (*TLE) LookAnglesAtInstantsWithValidity(GroundStation, []NativeClockEpoch, *LookAngleOptions) (*LookAngles, uint32, error) {
	return nil, 0, unavailable()
}
func BatchTLELookAnglesAtInstants([]TLEPair, GroundStation, []NativeClockEpoch, uint32, bool) (*TLEBatchLookAngles, error) {
	return nil, unavailable()
}
func BatchTLELookAnglesAtInstantsWithValidity([]TLEPair, GroundStation, []NativeClockEpoch, uint32, bool, *LookAngleOptions) (*TLEBatchLookAngles, uint32, error) {
	return nil, 0, unavailable()
}
func PassInstantToUTCEpoch(NativeClockEpoch) (RTKLIBEpoch, error) {
	return RTKLIBEpoch{}, unavailable()
}
func DefaultTropoMappingOptions() (TropoMappingOptions, error) {
	return TropoMappingOptions{}, unavailable()
}
func TropoMappingFactorsAtRTKLIBEpoch(float64, Geodetic, RTKLIBEpoch, *TropoMappingOptions) (MappingFactors, error) {
	return MappingFactors{}, unavailable()
}
func TropoMappingFactorsCheckedAtRTKLIBEpoch(float64, Geodetic, RTKLIBEpoch, *TropoMappingOptions) (MappingFactors, TropoMappingError, error) {
	return MappingFactors{}, TropoMappingError{}, unavailable()
}
func TropoSlantDelayAtRTKLIBEpoch(float64, Geodetic, Met, RTKLIBEpoch) (float64, error) {
	return 0, unavailable()
}
func (*Ionex) SlantDelayAtRTKLIBEpoch(Geodetic, float64, float64, RTKLIBEpoch, float64) (float64, IonexEpochError, error) {
	return 0, IonexEpochError{}, unavailable()
}
func (*Ionex) SlantDelayWithPolicyAtRTKLIBEpoch(Geodetic, float64, float64, RTKLIBEpoch, float64, IonexSlantPolicy) (IonexSlantDelayEvaluation, IonexSlantError, IonexEpochError, error) {
	return IonexSlantDelayEvaluation{}, IonexSlantError{}, IonexEpochError{}, unavailable()
}
