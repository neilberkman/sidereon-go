//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func ParseRINEXNavFile([]byte) (*RINEXNavFile, error) {
	return nil, unavailable()
}

func NewRINEXNavFile(uint8, uint8) (*RINEXNavFile, error) {
	return nil, unavailable()
}

func (*RINEXNavFile) Close() error {
	return nil
}

func (*RINEXNavFile) Header() (RINEXNavHeader, error) {
	return RINEXNavHeader{}, unavailable()
}

func (*RINEXNavFile) SetHeader(RINEXNavHeader) error {
	return unavailable()
}

func (*RINEXNavFile) HeaderTexts(uint32) ([]string, error) {
	return nil, unavailable()
}

func (*RINEXNavFile) SetHeaderTexts(uint32, []string) error {
	return unavailable()
}

func (*RINEXNavFile) Program() (RINEXNavProgram, bool, error) {
	return RINEXNavProgram{}, false, unavailable()
}

func (*RINEXNavFile) SetProgram(*RINEXNavProgram) error {
	return unavailable()
}

func (*RINEXNavFile) IonosphereRows() ([]RINEXNavIonosphereRow, error) {
	return nil, unavailable()
}

func (*RINEXNavFile) SetIonosphereRows([]RINEXNavIonosphereRow) error {
	return unavailable()
}

func (*RINEXNavFile) TimeSystemCorrections() ([]RINEXNavTimeSystemCorrection, error) {
	return nil, unavailable()
}

func (*RINEXNavFile) SetTimeSystemCorrections([]RINEXNavTimeSystemCorrection) error {
	return unavailable()
}

func (*RINEXNavFile) EntryCount() (int, error) {
	return 0, unavailable()
}

func (*RINEXNavFile) Entry(int) (RINEXNavEntry, error) {
	return RINEXNavEntry{}, unavailable()
}

func (*RINEXNavFile) Entries() ([]RINEXNavEntry, error) {
	return nil, unavailable()
}

func (*RINEXNavFile) AppendBroadcastRecord(NativeBroadcastRecord) error {
	return unavailable()
}

func (*RINEXNavFile) AppendGlonassRecord(NativeGlonassRecord) error {
	return unavailable()
}

func (*RINEXNavFile) AppendSBASRecord(NativeSbasRecord) error {
	return unavailable()
}

func (*RINEXNavFile) AppendModernRecord(NativeModernBroadcastRecord) error {
	return unavailable()
}

func (*RINEXNavFile) AppendSystemTimeOffset(RINEXNavSystemTimeOffset) error {
	return unavailable()
}

func (*RINEXNavFile) AppendEarthOrientation(RINEXNavEarthOrientation) error {
	return unavailable()
}

func (*RINEXNavFile) AppendIonosphereFrame(RINEXNavIonosphereFrame) error {
	return unavailable()
}

func (*RINEXNavFile) AppendNavICNeQuick(RINEXNavNavICNeQuick) error {
	return unavailable()
}

func (*RINEXNavFile) IonosphereArea(int) (RINEXNavIonosphereArea, error) {
	return RINEXNavIonosphereArea{}, unavailable()
}

func (*RINEXNavFile) AppendCopy(*RINEXNavFile, int) error {
	return unavailable()
}

func (*RINEXNavFile) RemoveEntry(int) error {
	return unavailable()
}

func (*RINEXNavFile) Departures() ([]NavDeparture, error) {
	return nil, unavailable()
}

func (*RINEXNavFile) Encode() ([]byte, error) {
	return nil, unavailable()
}

// RINEXNavFile owns a navigation file of C.
type RINEXNavFile struct{}
