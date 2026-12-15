//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type TDMPolicy struct {
	NonPrintable, MissingKeywords, LongLines, EmptyDataSections, RecordOrder, DuplicateRecords, KeywordOrder, FinalTerminator uint32
}

type TDMWritePolicy struct {
	NonPrintable, MissingKeywords, LongLines, EmptyDataSections, RecordOrder, DuplicateRecords, KeywordOrder, FinalTerminator, RepeatedKeywords uint32
}

type TDMComment struct {
	SegmentIndex int
	Section      uint32
	BeforeRecord int
	Text         string
}

type TDMField struct {
	SegmentIndex int
	Section      uint32
	Key, Value   string
}

type TDMHeader struct {
	Version                             string
	CreationDate, Originator, MessageID *string
	Comments                            []TDMComment
	Fields                              []TDMField
	SegmentCount                        int
}

type TDMParticipantFull struct {
	SegmentIndex int
	Index        uint8
	Name         string
}

type TDMPathFull struct {
	SegmentIndex int
	Key          string
	HasIndex     bool
	Index        uint8
	Participants []uint8
}

type TDMRecord struct {
	SegmentIndex                         int
	Observable                           uint32
	HasObservableParticipant             bool
	ObservableParticipant                uint8
	ObservableName                       string
	Unit                                 uint32
	UnitLabel, Keyword, Epoch, ValueText string
	Value                                float64
}

type TDMSegment struct {
	SegmentIndex                             int
	Mode, TimetagRef, TimeSystem             *string
	RangeUnit                                uint32
	ParticipantCount, PathCount, RecordCount int
}

type TDMNotice struct {
	Kind    string
	Fields  map[string]EngineJSONValue
	Message string
}

type TDMFull struct{}

const (
	TDMObservableRange                = uint32(0)
	TDMObservableDopplerInstantaneous = uint32(1)
	TDMObservableDopplerIntegrated    = uint32(2)
	TDMObservableReceiveFreq          = uint32(3)
	TDMObservableTransmitFreq         = uint32(4)
	TDMObservableTransmitFreqRate     = uint32(5)
	TDMObservableAngle1               = uint32(6)
	TDMObservableAngle2               = uint32(7)
	TDMObservableOther                = uint32(255)
	TDMLeniencyStrict                 = uint32(0)
	TDMLeniencyForgive                = uint32(1)
)

func TDMPolicyDefault() TDMPolicy           { panic(unavailable()) }
func TDMPolicyStrict() TDMPolicy            { panic(unavailable()) }
func TDMPolicyLenient() TDMPolicy           { panic(unavailable()) }
func TDMWritePolicyDefault() TDMWritePolicy { panic(unavailable()) }
func TDMWritePolicyStrict() TDMWritePolicy  { panic(unavailable()) }
func TDMWritePolicyLenient() TDMWritePolicy { panic(unavailable()) }
func CreateTDMFull(string) (*TDMFull, error) {
	return nil, unavailable()
}
func ParseTDMFull([]byte) (*TDMFull, error) {
	return nil, unavailable()
}
func ParseTDMFullWithPolicy([]byte, TDMPolicy) (*TDMFull, []TDMNotice, error) {
	return nil, nil, unavailable()
}
func (*TDMFull) AppendSegment([]TDMField, []TDMComment, []TDMComment, []TDMRecord, TDMWritePolicy) ([]TDMNotice, error) {
	return nil, unavailable()
}
func (*TDMFull) Close() error {
	return nil
}
func (*TDMFull) Comments() ([]TDMComment, error) {
	return nil, unavailable()
}
func (*TDMFull) Equal(*TDMFull) (bool, error) {
	return false, unavailable()
}
func (*TDMFull) Fields() ([]TDMField, error) {
	return nil, unavailable()
}
func (*TDMFull) Header() (TDMHeader, error) {
	return TDMHeader{}, unavailable()
}
func (*TDMFull) InsertRecord(int, int, TDMRecord) error {
	return unavailable()
}
func (*TDMFull) KVN() ([]byte, error) {
	return nil, unavailable()
}
func (*TDMFull) KVNWithPolicy(TDMWritePolicy) ([]byte, []TDMNotice, error) {
	return nil, nil, unavailable()
}
func (*TDMFull) Participants() ([]TDMParticipantFull, error) {
	return nil, unavailable()
}
func (*TDMFull) Paths() ([]TDMPathFull, error) {
	return nil, unavailable()
}
func (*TDMFull) RecordCount() (int, error) {
	return 0, unavailable()
}
func (*TDMFull) Records() ([]TDMRecord, error) {
	return nil, unavailable()
}
func (*TDMFull) RemoveRecord(int, int) error {
	return unavailable()
}
func (*TDMFull) RemoveSegment(int) error {
	return unavailable()
}
func (*TDMFull) ReplaceData(int, []TDMComment, []TDMRecord) error {
	return unavailable()
}
func (*TDMFull) ReplaceHeaderRaw([]TDMComment, []TDMField) error {
	return unavailable()
}
func (*TDMFull) ReplaceMetadata(int, []TDMField, []TDMComment, TDMWritePolicy) ([]TDMNotice, error) {
	return nil, unavailable()
}
func (*TDMFull) SegmentCount() (int, error) {
	return 0, unavailable()
}
func (*TDMFull) Segments() ([]TDMSegment, error) {
	return nil, unavailable()
}
func (*TDMFull) SetHeader(TDMHeader) error {
	return unavailable()
}
func (TDMWritePolicy) AsRead() (TDMPolicy, error) {
	return TDMPolicy{}, unavailable()
}
