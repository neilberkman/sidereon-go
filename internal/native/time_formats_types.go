package native

const (
	ISO8601GuaranteedFractionalDigitsValue           uint8 = 11
	ISO8601LeapSecondGuaranteedFractionalDigitsValue uint8 = 14
	ISO8601MaxFixedFractionalDigitsValue             uint8 = 18

	ISO8601DateFormatCalendarValue uint32 = 0
	ISO8601DateFormatOrdinalValue  uint32 = 1

	ISO8601SeparatorTValue     uint32 = 0
	ISO8601SeparatorSpaceValue uint32 = 1

	ISO8601PrecisionModeFixedValue uint32 = 0
	ISO8601PrecisionModeFullValue  uint32 = 1

	ISO8601UTCSuffixAutoValue uint32 = 0
	ISO8601UTCSuffixNoneValue uint32 = 1

	GPSEpochJDValue  float64 = 2444244.5
	GPSEpochMJDValue int64   = 44244
	GPSEpochJDNValue int64   = 2444245

	CCSDSEpochMJDValue           int32   = 36204
	CCSDSEpochJDValue            float64 = 2436204.5
	CCSDSAgency1950EpochMJDValue int32   = 33282

	CCSDSCDSEpochKindStandard1958Value uint32 = 0
	CCSDSCDSEpochKindAgencyValue       uint32 = 1

	CCSDSCDSDayWidthBits16Value uint32 = 0
	CCSDSCDSDayWidthBits24Value uint32 = 1

	CCSDSCDSSubmillisNoneValue         uint32 = 0
	CCSDSCDSSubmillisMicrosecondsValue uint32 = 1
	CCSDSCDSSubmillisPicosecondsValue  uint32 = 2

	CCSDSCUCEpochKindStandard1958TAIValue uint32 = 0
	CCSDSCUCEpochKindAgencyValue          uint32 = 1
)

type ISO8601ParseOptions struct {
	Allow24Hour          bool
	RequireUTCDesignator bool
	AllowSpaceSeparator  bool
	AllowOrdinalDate     bool
	AllowLowercase       bool
}

type ISO8601FormatOptions struct {
	DateFormat       uint32
	Separator        uint32
	PrecisionMode    uint32
	FractionalDigits uint8
	UTCSuffix        uint32
}

type ISO8601DateTime struct {
	Scale         uint32
	Year          int32
	Month         uint8
	Day           uint8
	Hour          uint8
	Minute        uint8
	Second        uint8
	Attosecond    uint64
	HasOffset     bool
	OffsetMinutes int16
	WasOrdinal    bool
	WasEndOfDay   bool
	DayOfYear     uint16
	Instant       NativeClockEpoch
}

type GPSCoordSeconds struct {
	Scale  uint32
	WholeS int64
	FracS  float64
}

type GPSCoordDays struct {
	Scale    uint32
	Days     int64
	Fraction float64
}

type ModifiedJulianDateSplit struct {
	Scale    uint32
	MJDWhole float64
	Fraction float64
}

type CCSDSCDSEpoch struct {
	Kind      uint32
	AgencyMJD int32
}

type CCSDSCDSPField struct {
	AgencyEpoch         bool
	DayWidth            uint32
	SubmillisResolution uint32
}

type CCSDSCDSTime struct {
	Epoch               CCSDSCDSEpoch
	DayWidth            uint32
	Days                uint32
	MillisOfDay         uint32
	SubmillisResolution uint32
	Microseconds        uint16
	Picoseconds         uint32
}

type CCSDSCDSDecodeOptions struct {
	HasImplicitPField bool
	ImplicitPField    uint8
	HasAgencyEpochMJD bool
	AgencyEpochMJD    int32
}

type CCSDSCUCEpoch struct {
	Kind           uint32
	AgencyScale    uint32
	AgencyEpochMJD int32
}

type CCSDSCUCPField struct {
	AgencyEpoch        bool
	CoarseOctets       uint8
	FineOctets         uint8
	AgencyReservedBits uint8
}

type CCSDSCUCTime struct {
	Epoch            CCSDSCUCEpoch
	CoarseOctets     uint8
	FineOctets       uint8
	CoarseSeconds    uint64
	FineFractionHigh uint64
	FineFractionLow  uint64
}

type CCSDSCUCDecodeOptions struct {
	HasImplicitPField bool
	ImplicitPField    CCSDSCUCPField
	HasAgencyEpoch    bool
	AgencyScale       uint32
	AgencyEpochMJD    int32
}
