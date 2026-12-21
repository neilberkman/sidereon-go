//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func ModernNavConstantsMatchHeader() bool { return true }

func DefaultBeiDouCNAVFields() (NativeBeiDouCNAVFields, error) {
	return NativeBeiDouCNAVFields{}, unavailable()
}
func DefaultNavICL1Fields() (NativeNavICL1Fields, error) { return NativeNavICL1Fields{}, unavailable() }
func ModernNavMessageFromRINEX(uint32, string) (uint32, bool, error) {
	return 0, false, unavailable()
}
func ModernNavMessageRINEXToken(uint32) (string, error)               { return "", unavailable() }
func BeiDouSatelliteTypeFromCode(uint8) (uint8, bool, error)          { return 0, false, unavailable() }
func BeiDouSatelliteTypeReferenceAxisM(uint8) (float64, error)        { return 0, unavailable() }
func ModernBroadcastRecordValidate(NativeModernBroadcastRecord) error { return unavailable() }
func ModernBroadcastRecordFromRINEX([]byte) (NativeModernBroadcastRecord, error) {
	return NativeModernBroadcastRecord{}, unavailable()
}
func ModernBroadcastRecordToRINEX(NativeModernBroadcastRecord) ([]byte, error) {
	return nil, unavailable()
}
func EncodeRINEXNavV4Modern([]NativeModernBroadcastRecord) ([]byte, error) {
	return nil, unavailable()
}
func ParseRINEXNavModernRecords([]byte) ([]NativeModernBroadcastRecord, error) {
	return nil, unavailable()
}
func ModernBroadcastRecordBeiDouCodeDelayS(NativeModernBroadcastRecord, uint32) (float64, error) {
	return 0, unavailable()
}
func ModernBroadcastRecordBeiDouIonosphereFreeDelayS(NativeModernBroadcastRecord, uint32, uint32) (float64, error) {
	return 0, unavailable()
}
func ModernBroadcastRecordNavICL1CodeDelayS(NativeModernBroadcastRecord, bool) (float64, error) {
	return 0, unavailable()
}
func ModernBroadcastRecordNavICL5CodeDelayS(NativeModernBroadcastRecord) (float64, error) {
	return 0, unavailable()
}
func ModernBroadcastRecordIssue(NativeModernBroadcastRecord) (uint8, bool, error) {
	return 0, false, unavailable()
}
func ModernBroadcastRecordValidityLimitS(NativeModernBroadcastRecord) (float64, bool, error) {
	return 0, false, unavailable()
}
func ModernBroadcastRecordDeltaAM(NativeModernBroadcastRecord) (float64, bool, error) {
	return 0, false, unavailable()
}
func ModernBroadcastRecordTransmissionTimeSOW(NativeModernBroadcastRecord) (float64, bool, error) {
	return 0, false, unavailable()
}
func ModernBroadcastRecordIsUsable(NativeModernBroadcastRecord) (bool, error) {
	return false, unavailable()
}
func ModernBroadcastRecordEvaluate(NativeModernBroadcastRecord, float64, float64) (NativeModernBroadcastEvaluation, error) {
	return NativeModernBroadcastEvaluation{}, unavailable()
}
func BroadcastGroupDelaysTryBeiDouCodeDelayM(NativeBroadcastGroupDelays, uint32) (float64, error) {
	return 0, unavailable()
}
func BroadcastEphemerisFromModernRecords([]NativeModernBroadcastRecord) (*BroadcastEphemeris, error) {
	return nil, unavailable()
}
func (*BroadcastEphemeris) ExtendModernRecords([]NativeModernBroadcastRecord) error {
	return unavailable()
}
func (*BroadcastEphemeris) ModernRecords() ([]NativeModernBroadcastRecord, error) {
	return nil, unavailable()
}
func (*BroadcastEphemeris) ModernRecordCount() (int, error) { return 0, unavailable() }
func (*BroadcastEphemeris) SelectModernRecordAt(string, float64) (NativeModernBroadcastRecord, bool, error) {
	return NativeModernBroadcastRecord{}, false, unavailable()
}
func (*BroadcastEphemeris) SelectModernByIssueAt(string, uint32, uint8, float64) (NativeModernBroadcastRecord, bool, error) {
	return NativeModernBroadcastRecord{}, false, unavailable()
}
