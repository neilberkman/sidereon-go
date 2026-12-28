package native

// Item codes of an entry of a navigation file.
const (
	RINEXNavItemBroadcastRecordValue  uint32 = 0
	RINEXNavItemGlonassRecordValue    uint32 = 1
	RINEXNavItemSBASRecordValue       uint32 = 2
	RINEXNavItemModernRecordValue     uint32 = 3
	RINEXNavItemSystemTimeOffsetValue uint32 = 4
	RINEXNavItemEarthOrientationValue uint32 = 5
	RINEXNavItemIonosphereFrameValue  uint32 = 6
	RINEXNavItemNotDecodedValue       uint32 = 7
	RINEXNavItemMalformedValue        uint32 = 8
	RINEXNavItemStrayValue            uint32 = 9
	RINEXNavItemNavICNeQuickValue     uint32 = 10
)

// Kinds of an entry of a navigation file.
const (
	RINEXNavEntryKindEphemerisValue        uint32 = 0
	RINEXNavEntryKindSystemTimeOffsetValue uint32 = 1
	RINEXNavEntryKindEarthOrientationValue uint32 = 2
	RINEXNavEntryKindIonosphereValue       uint32 = 3
	RINEXNavEntryKindStrayValue            uint32 = 4
)

// Codes of what does not read in a navigation file.
const (
	NavParseErrorUnsupportedHeaderValue uint32 = 0
	NavParseErrorMissingHeaderEndValue  uint32 = 1
	NavParseErrorTruncatedRecordValue   uint32 = 2
	NavParseErrorBadFieldValue          uint32 = 3
	NavParseErrorBadHeaderFieldValue    uint32 = 4
	NavParseErrorUnexpectedLineValue    uint32 = 5
	NavParseErrorExtraRecordLinesValue  uint32 = 6
)

// Ionosphere models of a frame.
const (
	RINEXNavIonosphereKlobucharValue uint32 = 0
	RINEXNavIonosphereNeQuickGValue  uint32 = 1
	RINEXNavIonosphereBDGIMValue     uint32 = 2
)

// Texts of a header that are lists.
const (
	RINEXNavHeaderCommentsValue     uint32 = 3
	RINEXNavHeaderOtherRecordsValue uint32 = 4
	RINEXNavHeaderLinesValue        uint32 = 5
)

// RINEXNavLeapSeconds is the record of the leap seconds of a header.
type RINEXNavLeapSeconds struct {
	Current        int64
	HasDeltaFuture bool
	DeltaFuture    int64
	HasWeek        bool
	Week           int64
	HasDay         bool
	Day            int64
	TimeSystem     string
}

// RINEXNavHeader holds the values of a header.
type RINEXNavHeader struct {
	VersionMajor, VersionMinor uint8
	FileType, SatelliteSystem  uint32
	HasLeapSeconds             bool
	LeapSeconds                RINEXNavLeapSeconds
	Ionosphere                 NativeIonoCorrections
	CRLF, FinalNewline         bool
}

// RINEXNavProgram is the record of the program that wrote a file.
type RINEXNavProgram struct{ Program, RunBy, Date string }

// RINEXNavIonosphereRow is one ionosphere record of a header.
type RINEXNavIonosphereRow struct {
	Label     string
	HasValue  [4]bool
	Values    [4]float64
	TimeMark  uint32
	Satellite string
}

// RINEXNavTimeSystemCorrection is one time system correction of a header.
type RINEXNavTimeSystemCorrection struct {
	Code              string
	A0S               float64
	HasA1SPerS        bool
	A1SPerS           float64
	HasReferenceTimeS bool
	ReferenceTimeS    float64
	HasReferenceWeek  bool
	ReferenceWeek     float64
	Source, UTCID     string
}

// RINEXNavEntry describes one entry of a file. The item says which of the
// values is set.
type RINEXNavEntry struct {
	Line            int
	Kind, Item      uint32
	Satellite       string
	HasSystem       bool
	System          uint32
	HasMessageToken bool
	MessageToken    string
	HasLines        bool
	Lines           string
	HasError        bool
	ErrorKind       uint32
	Error           string
	DepartureCount  int

	Broadcast        NativeBroadcastRecord
	Glonass          NativeGlonassRecord
	SBAS             NativeSbasRecord
	Modern           NativeModernBroadcastRecord
	SystemTimeOffset RINEXNavSystemTimeOffset
	EarthOrientation RINEXNavEarthOrientation
	Ionosphere       RINEXNavIonosphereFrame
	NavICNeQuick     RINEXNavNavICNeQuick
}

// RINEXNavSystemTimeOffset is a system time offset frame.
type RINEXNavSystemTimeOffset struct {
	Satellite, MessageToken   string
	System                    uint32
	ReferenceEpoch            NativeNavEpoch
	OffsetCode, SBASID, UTCID string
	TransmissionTimeSOW, A0S  float64
	HasA1SPerS                bool
	A1SPerS                   float64
	HasA2SPerS2               bool
	A2SPerS2                  float64
}

// RINEXNavEarthOrientation is an Earth orientation frame.
type RINEXNavEarthOrientation struct {
	Satellite, MessageToken string
	System                  uint32
	ReferenceEpoch          NativeNavEpoch
	HasXP                   [3]bool
	XPArcsec                [3]float64
	HasYP                   [3]bool
	YPArcsec                [3]float64
	HasDUT1                 [3]bool
	DUT1S                   [3]float64
	TransmissionTimeSOW     float64
}

// RINEXNavIonosphereFrame is an ionosphere frame.
type RINEXNavIonosphereFrame struct {
	Satellite, MessageToken string
	System                  uint32
	TransmissionEpoch       NativeNavEpoch
	Model                   uint32
	HasValue                [15]bool
	Values                  [15]float64
	HasRegionCode           bool
	RegionCode              float64
}

// RINEXNavIonosphereArea is what a NavIC L1 frame states beside its coefficients.
type RINEXNavIonosphereArea struct {
	HasIssueOfData bool
	IssueOfData    float64
	HasArea        bool
	Area           KlobucharArea
}

// RINEXNavNavICNeQuick is a NavIC NeQuick-N ionosphere frame.
type RINEXNavNavICNeQuick struct {
	Satellite         string
	TransmissionEpoch NativeNavEpoch
	HasIssueOfData    bool
	IssueOfData       float64
	Regions           [3]RINEXNavNeQuickRegion
}

// RINEXNavNeQuickRegion is one region of a NavIC NeQuick-N frame.
type RINEXNavNeQuickRegion struct {
	Coefficients       [3]float64
	HasDisturbanceFlag bool
	DisturbanceFlag    float64
	LongitudeDeg       [2]float64
	ModipDeg           [2]float64
}
