//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type ConstellationDiffCounts struct {
	Added, Removed, NORADReassigned, SP3IDChanged, SVNChanged, FDMAChannelChanged, ActivityChanged, UsabilityChanged int
}

type ConstellationPRN struct {
	System uint32
	PRN    uint16
}

type ConstellationBoolChange struct {
	System   uint32
	PRN      uint16
	From, To bool
}

type ConstellationOptionalU16Change struct {
	System      uint32
	PRN         uint16
	FromPresent bool
	From        uint16
	ToPresent   bool
	To          uint16
}

type ConstellationOptionalI8Change struct {
	System      uint32
	PRN         uint16
	FromPresent bool
	From        int8
	ToPresent   bool
	To          int8
}

type ConstellationU32Change struct {
	System   uint32
	PRN      uint16
	From, To uint32
}

type ConstellationStringChangeMeta struct {
	System         uint32
	PRN            uint16
	FromLen, ToLen int
}

type ConstellationStringChange struct {
	Meta     ConstellationStringChangeMeta
	From, To string
}

type Constellation struct{}

type ConstellationDiff struct{}

type ConstellationValidation struct{}

type NavcenAssessment struct {
	System                uint32
	PRN                   uint16
	SVNPresent            bool
	SVN                   uint16
	Usable                bool
	ActiveNANU            bool
	EvaluatedAtUnixUS     int64
	Timing                uint32
	EffectiveStartPresent bool
	EffectiveStartUnixUS  int64
	EffectiveEndPresent   bool
	EffectiveEndUnixUS    int64
}

type NavcenAssessments struct{}

const (
	ConstellationBoolStyleLowerValue = uint32(0)
	ConstellationBoolStyleTitleValue = uint32(1)
)

func BuildConstellation(uint32, []byte, []byte) (*Constellation, error) {
	return nil, unavailable()
}
func BuildConstellationAt(uint32, []byte, []byte, int64) (*Constellation, error) {
	return nil, unavailable()
}
func GNSSSP3ID(uint32, uint16) (string, error) {
	return "", unavailable()
}
func GalileoPRNForGSAT(uint16) (bool, uint16, error) {
	return false, 0, unavailable()
}
func GLONASSSlotForNumber(uint16) (bool, uint16, error) {
	return false, 0, unavailable()
}
func GLONASSFDMAChannel(uint16) (bool, int8, error) {
	return false, 0, unavailable()
}
func ParseNAVCENAt([]byte, int64) (*NavcenAssessments, error) {
	return nil, unavailable()
}
func (*Constellation) Close() error {
	return nil
}
func (*Constellation) Diff(*Constellation) (*ConstellationDiff, error) {
	return nil, unavailable()
}
func (*Constellation) GNSSSP3ID(uint32, uint16) (string, error) {
	return "", unavailable()
}
func (*Constellation) Record(int) (ConstellationRecord, error) {
	return ConstellationRecord{}, unavailable()
}
func (*Constellation) RecordCount() (int, error) {
	return 0, unavailable()
}
func (*Constellation) Records() ([]ConstellationRecord, error) {
	return nil, unavailable()
}
func (*Constellation) ToCSV(uint32) ([]byte, error) {
	return nil, unavailable()
}
func (*Constellation) Validate() (*ConstellationValidation, error) {
	return nil, unavailable()
}
func (*Constellation) ValidateAgainstSP3(*SP3) (*ConstellationValidation, error) {
	return nil, unavailable()
}
func (*Constellation) ValidateAgainstSP3IDs([]string) (*ConstellationValidation, error) {
	return nil, unavailable()
}
func (*Constellation) ValidateAgainstSP3IDsStrict([]string) error {
	return unavailable()
}
func (*ConstellationDiff) ActivityChanged() ([]ConstellationBoolChange, error) {
	return nil, unavailable()
}
func (*ConstellationDiff) Added() ([]ConstellationRecord, error) {
	return nil, unavailable()
}
func (*ConstellationDiff) Changed() (bool, error) {
	return false, unavailable()
}
func (*ConstellationDiff) Close() error {
	return nil
}
func (*ConstellationDiff) Counts() (ConstellationDiffCounts, error) {
	return ConstellationDiffCounts{}, unavailable()
}
func (*ConstellationDiff) FDMAChannelChanged() ([]ConstellationOptionalI8Change, error) {
	return nil, unavailable()
}
func (*ConstellationDiff) NORADReassigned() ([]ConstellationU32Change, error) {
	return nil, unavailable()
}
func (*ConstellationDiff) Removed() ([]ConstellationRecord, error) {
	return nil, unavailable()
}
func (*ConstellationDiff) SP3IDChanged() ([]ConstellationStringChange, error) {
	return nil, unavailable()
}
func (*ConstellationDiff) SVNChanged() ([]ConstellationOptionalU16Change, error) {
	return nil, unavailable()
}
func (*ConstellationDiff) UsabilityChanged() ([]ConstellationBoolChange, error) {
	return nil, unavailable()
}
func (*ConstellationValidation) Close() error {
	return nil
}
func (*ConstellationValidation) DuplicateNORADIDs() ([]uint32, error) {
	return nil, unavailable()
}
func (*ConstellationValidation) DuplicatePRNs() ([]ConstellationPRN, error) {
	return nil, unavailable()
}
func (*ConstellationValidation) ExtraSP3IDs() ([]string, error) {
	return nil, unavailable()
}
func (*ConstellationValidation) InactiveUnusablePRNs() ([]ConstellationPRN, error) {
	return nil, unavailable()
}
func (*ConstellationValidation) IsValid() (bool, error) {
	return false, unavailable()
}
func (*ConstellationValidation) MissingSP3IDs() ([]string, error) {
	return nil, unavailable()
}
func (*NavcenAssessments) Assessment(int) (NavcenAssessment, error) {
	return NavcenAssessment{}, unavailable()
}
func (*NavcenAssessments) Close() error {
	return nil
}
func (*NavcenAssessments) Count() (int, error) {
	return 0, unavailable()
}
func (*NavcenAssessments) NANUSubject(int) (string, error) {
	return "", unavailable()
}
func (*NavcenAssessments) NANUType(int) (string, error) {
	return "", unavailable()
}
func (*NavcenAssessments) OutageStart(int) (string, error) {
	return "", unavailable()
}
