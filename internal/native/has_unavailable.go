//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

// HASMT1Message is unavailable when built without native support.
type HASMT1Message struct{}

// HASMT1Context is unavailable when built without native support.
type HASMT1Context struct{}

// HASIngestionReport is unavailable when built without native support.
type HASIngestionReport struct{}

func HASDCMMultiplier(uint8) float64 { panic(ErrUnavailable) }
func HASMT1ReferenceJ2000S(NativeGnssWeekTow, uint16) (float64, error) {
	return 0, ErrUnavailable
}
func HASValidityIntervalS(uint8) (float64, bool, error) { return 0, false, ErrUnavailable }
func HASPhaseBiasConversionOf(HASPhaseBias) (HASPhaseBiasConversion, error) {
	return HASPhaseBiasConversion{}, ErrUnavailable
}
func HASPhaseBiasMOf(HASPhaseBias) (float64, bool, error)   { return 0, false, ErrUnavailable }
func NewHASMT1Message(HASMT1Header) (*HASMT1Message, error) { return nil, ErrUnavailable }
func DecodeHASMT1Message([]byte) (*HASMT1Message, error)    { return nil, ErrUnavailable }
func DecodeHASMT1MessageWithContext([]byte, *HASMT1Context) (*HASMT1Message, *HASMT1Context, error) {
	return nil, nil, ErrUnavailable
}
func (*HASMT1Message) Close() error                                     { return nil }
func (*HASMT1Message) Encode() ([]byte, error)                          { return nil, ErrUnavailable }
func (*HASMT1Message) EncodeWithContext(*HASMT1Context) ([]byte, error) { return nil, ErrUnavailable }
func (*HASMT1Message) Header() (HASMT1Header, error)                    { return HASMT1Header{}, ErrUnavailable }
func (*HASMT1Message) SetMaskReserved(uint8) error                      { return ErrUnavailable }
func (*HASMT1Message) AddGNSSMask(uint32, []uint8, []uint8, bool, []bool, uint8) error {
	return ErrUnavailable
}
func (*HASMT1Message) ClearMask() error                       { return ErrUnavailable }
func (*HASMT1Message) MaskSummary() (bool, uint8, int, error) { return false, 0, 0, ErrUnavailable }
func (*HASMT1Message) MaskSystemMeta(int) (HASGNSSMaskMeta, error) {
	return HASGNSSMaskMeta{}, ErrUnavailable
}
func (*HASMT1Message) MaskSystemSatellites(int) ([]uint8, error)   { return nil, ErrUnavailable }
func (*HASMT1Message) MaskSystemSignals(int) ([]uint8, error)      { return nil, ErrUnavailable }
func (*HASMT1Message) MaskSystemCellMask(int) ([]bool, error)      { return nil, ErrUnavailable }
func (*HASMT1Message) OrbitMeta() (bool, uint8, int, error)        { return false, 0, 0, ErrUnavailable }
func (*HASMT1Message) OrbitRecords() ([]HASOrbitCorrection, error) { return nil, ErrUnavailable }
func (*HASMT1Message) SetOrbit(uint8, []HASOrbitCorrection) error  { return ErrUnavailable }
func (*HASMT1Message) ClockMeta(bool) (bool, uint8, int, int, error) {
	return false, 0, 0, 0, ErrUnavailable
}
func (*HASMT1Message) ClockSystems(bool) ([]HASClockSystem, error)     { return nil, ErrUnavailable }
func (*HASMT1Message) ClockRecords(bool) ([]HASClockCorrection, error) { return nil, ErrUnavailable }
func (*HASMT1Message) SetClockBlock(bool, uint8, []HASClockSystem, []HASClockCorrection) error {
	return ErrUnavailable
}
func (*HASMT1Message) CodeBiasMeta() (bool, uint8, int, error)   { return false, 0, 0, ErrUnavailable }
func (*HASMT1Message) CodeBiasRecords() ([]HASCodeBias, error)   { return nil, ErrUnavailable }
func (*HASMT1Message) SetCodeBias(uint8, []HASCodeBias) error    { return ErrUnavailable }
func (*HASMT1Message) PhaseBiasMeta() (bool, uint8, int, error)  { return false, 0, 0, ErrUnavailable }
func (*HASMT1Message) PhaseBiasRecords() ([]HASPhaseBias, error) { return nil, ErrUnavailable }
func (*HASMT1Message) SetPhaseBias(uint8, []HASPhaseBias) error  { return ErrUnavailable }
func (*HASMT1Message) PaddingBits() ([]bool, error)              { return nil, ErrUnavailable }
func (*HASMT1Message) SetPaddingBits([]bool) error               { return ErrUnavailable }
func (*HASMT1Context) Close() error                              { return nil }
func (*HASMT1Context) IDs() (uint8, uint8, error)                { return 0, 0, ErrUnavailable }
func (*HASMT1Context) MaskSummary() (uint8, int, error)          { return 0, 0, ErrUnavailable }
func (*HASMT1Context) MaskSystemMeta(int) (HASGNSSMaskMeta, error) {
	return HASGNSSMaskMeta{}, ErrUnavailable
}
func (*HASMT1Context) MaskSystemSatellites(int) ([]uint8, error) { return nil, ErrUnavailable }
func (*HASMT1Context) MaskSystemSignals(int) ([]uint8, error)    { return nil, ErrUnavailable }
func (*HASMT1Context) MaskSystemCellMask(int) ([]bool, error)    { return nil, ErrUnavailable }
func (*SSRCorrectionStore) IngestHASMT1(*HASMT1Message, NativeGnssWeekTow) error {
	return ErrUnavailable
}
func (*SSRCorrectionStore) IngestHASMT1WithReport(*HASMT1Message, NativeGnssWeekTow) (*HASIngestionReport, error) {
	return nil, ErrUnavailable
}
func (*HASIngestionReport) Close() error               { return nil }
func (*HASIngestionReport) HasRefusals() (bool, error) { return false, ErrUnavailable }
func (*HASIngestionReport) CodeRecords() ([]HASCodeBiasIngestionRecord, error) {
	return nil, ErrUnavailable
}
func (*HASIngestionReport) PhaseRecords() ([]HASPhaseBiasIngestionRecord, error) {
	return nil, ErrUnavailable
}
