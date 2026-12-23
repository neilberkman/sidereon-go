package sidereon

import "sidereon.dev/go/v4/internal/native"

const (
	// ISO8601GuaranteedFractionalDigits is the fractional-second digit count
	// guaranteed to survive a round-trip across a full 86,400-second day in a
	// split Julian date (11).
	ISO8601GuaranteedFractionalDigits uint8 = native.ISO8601GuaranteedFractionalDigitsValue
	// ISO8601LeapSecondGuaranteedFractionalDigits is the fractional-second digit
	// count guaranteed to survive a round-trip inside a UTC or GLONASST :60 leap
	// second (14).
	ISO8601LeapSecondGuaranteedFractionalDigits uint8 = native.ISO8601LeapSecondGuaranteedFractionalDigitsValue
	// ISO8601MaxFixedFractionalDigits is the maximum fixed fractional digit width
	// accepted by ISO 8601 formatting (18).
	ISO8601MaxFixedFractionalDigits uint8 = native.ISO8601MaxFixedFractionalDigitsValue

	// GPSEpochJD is the Julian Date of the GPS epoch (1980-01-06T00:00:00, 2444244.5).
	GPSEpochJD float64 = native.GPSEpochJDValue
	// GPSEpochMJD is the integer Modified Julian Date of the GPS epoch (44244).
	GPSEpochMJD int64 = native.GPSEpochMJDValue
	// GPSEpochJDN is the integer Julian Day Number of the GPS epoch calendar day (2444245).
	GPSEpochJDN int64 = native.GPSEpochJDNValue

	// CCSDSEpochMJD is the Modified Julian Date of the CCSDS standard Level 1 epoch (1958-01-01, 36204).
	CCSDSEpochMJD int32 = native.CCSDSEpochMJDValue
	// CCSDSEpochJD is the Julian Date of the CCSDS standard Level 1 epoch (1958-01-01, 2436204.5).
	CCSDSEpochJD float64 = native.CCSDSEpochJDValue
	// CCSDSAgency1950EpochMJD is the Modified Julian Date of the 1950-01-01 agency epoch (33282).
	CCSDSAgency1950EpochMJD int32 = native.CCSDSAgency1950EpochMJDValue
)

// ISO8601DateFormat selects the date layout emitted by ISO 8601 formatting.
type ISO8601DateFormat uint32

const (
	// ISO8601DateFormatCalendar emits extended calendar dates (YYYY-MM-DD).
	ISO8601DateFormatCalendar ISO8601DateFormat = ISO8601DateFormat(native.ISO8601DateFormatCalendarValue)
	// ISO8601DateFormatOrdinal emits extended ordinal dates (YYYY-DDD).
	ISO8601DateFormatOrdinal ISO8601DateFormat = ISO8601DateFormat(native.ISO8601DateFormatOrdinalValue)
)

// ISO8601Separator selects the date-time separator emitted by ISO 8601 formatting.
type ISO8601Separator uint32

const (
	// ISO8601SeparatorT emits the ISO 8601 'T' separator.
	ISO8601SeparatorT ISO8601Separator = ISO8601Separator(native.ISO8601SeparatorTValue)
	// ISO8601SeparatorSpace emits the RFC 3339 ASCII space ' ' separator.
	ISO8601SeparatorSpace ISO8601Separator = ISO8601Separator(native.ISO8601SeparatorSpaceValue)
)

// ISO8601PrecisionMode selects fixed or shortest full-precision fractional seconds.
type ISO8601PrecisionMode uint32

const (
	// ISO8601PrecisionModeFixed emits a fixed number of fractional digits (0..=18).
	ISO8601PrecisionModeFixed ISO8601PrecisionMode = ISO8601PrecisionMode(native.ISO8601PrecisionModeFixedValue)
	// ISO8601PrecisionModeFull emits the shortest decimal that parses back to exact split bits.
	ISO8601PrecisionModeFull ISO8601PrecisionMode = ISO8601PrecisionMode(native.ISO8601PrecisionModeFullValue)
)

// ISO8601UTCSuffix selects whether 'Z' is appended for UTC instants.
type ISO8601UTCSuffix uint32

const (
	// ISO8601UTCSuffixAuto appends 'Z' for UTC instants only.
	ISO8601UTCSuffixAuto ISO8601UTCSuffix = ISO8601UTCSuffix(native.ISO8601UTCSuffixAutoValue)
	// ISO8601UTCSuffixNone omits 'Z' even for UTC instants.
	ISO8601UTCSuffixNone ISO8601UTCSuffix = ISO8601UTCSuffix(native.ISO8601UTCSuffixNoneValue)
)

// ISO8601ParseOptions configures ISO 8601 and RFC 3339 timestamp parsing.
type ISO8601ParseOptions struct {
	// Allow24Hour accepts 24:00:00 end-of-day notation when true.
	Allow24Hour bool
	// HasAllow24Hour reports that Allow24Hour is stated, also when it is false.
	// Otherwise the engine's default applies unless it is true.
	HasAllow24Hour bool
	// RequireUTCDesignator requires Z/z or a numeric offset when true.
	RequireUTCDesignator bool
	// AllowSpaceSeparator accepts an ASCII space separator in addition to 'T'.
	AllowSpaceSeparator bool
	// HasAllowSpaceSeparator reports that AllowSpaceSeparator is stated, also when it is false.
	// Otherwise the engine's default applies unless it is true.
	HasAllowSpaceSeparator bool
	// AllowOrdinalDate accepts ordinal dates (YYYY-DDD).
	AllowOrdinalDate bool
	// HasAllowOrdinalDate reports that AllowOrdinalDate is stated, also when it is false.
	// Otherwise the engine's default applies unless it is true.
	HasAllowOrdinalDate bool
	// AllowLowercase accepts lowercase 't' and 'z' (RFC 3339).
	AllowLowercase bool
	// HasAllowLowercase reports that AllowLowercase is stated, also when it is false.
	// Otherwise the engine's default applies unless it is true.
	HasAllowLowercase bool
}

// ISO8601FormatOptions configures ISO 8601 and RFC 3339 timestamp formatting.
// FractionalDigits is read only when PrecisionMode is ISO8601PrecisionModeFixed.
type ISO8601FormatOptions struct {
	// DateFormat selects calendar or ordinal date output.
	DateFormat ISO8601DateFormat
	// Separator selects 'T' or space between date and time.
	Separator ISO8601Separator
	// PrecisionMode selects fixed-width or full-precision fractional seconds.
	PrecisionMode ISO8601PrecisionMode
	// FractionalDigits sets the fixed fractional digit width (0..=18).
	FractionalDigits uint8
	// UTCSuffix controls appending 'Z' for UTC instants.
	UTCSuffix ISO8601UTCSuffix
}

// ISO8601DateTime holds the validated civil components, offset metadata, and
// full-precision ClockEpoch parsed from an ISO 8601 or RFC 3339 string.
type ISO8601DateTime struct {
	// Scale is the explicit TimeScale supplied by the caller.
	Scale TimeScale
	// Year is the proleptic Gregorian year (0..=9999) after offset and 24:00:00 normalization.
	Year int32
	// Month is the calendar month (1..=12).
	Month uint8
	// Day is the day of month (1..=31).
	Day uint8
	// Hour is the hour of day (0..=23).
	Hour uint8
	// Minute is the minute of hour (0..=59).
	Minute uint8
	// Second is the whole second of minute (0..=60).
	Second uint8
	// Attosecond is the fractional second in attoseconds (0..10^18).
	Attosecond uint64
	// HasOffset reports whether the input carried a UTC designator (Z or numeric offset).
	HasOffset bool
	// OffsetMinutes is the signed UTC offset in minutes when HasOffset is true.
	OffsetMinutes int16
	// WasOrdinal reports whether the input used an ordinal date (YYYY-DDD).
	WasOrdinal bool
	// WasEndOfDay reports whether the input used end-of-day 24:00:00 notation.
	WasEndOfDay bool
	// DayOfYear is the day of year (1..=366) for the normalized civil date.
	DayOfYear uint16
	// Instant is the scale-tagged full-precision ClockEpoch.
	Instant ClockEpoch
}

// GPSCoordSeconds holds scale-dependent continuous seconds elapsed since
// 1980-01-06T00:00:00, split into whole seconds and sub-second fraction in [0, 1).
type GPSCoordSeconds struct {
	// Scale is the TimeScale of the coordinate.
	Scale TimeScale
	// WholeS is the whole continuous seconds elapsed since 1980-01-06T00:00:00.
	WholeS int64
	// FracS is the sub-second residual in [0.0, 1.0).
	FracS float64
}

// GPSCoordDays holds scale-dependent continuous days elapsed since
// 1980-01-06T00:00:00, split into whole days and day fraction in [0, 1).
type GPSCoordDays struct {
	// Scale is the TimeScale of the coordinate.
	Scale TimeScale
	// Days is the whole days elapsed since 1980-01-06T00:00:00.
	Days int64
	// Fraction is the within-day fraction in [0.0, 1.0).
	Fraction float64
}

// ModifiedJulianDateSplit holds a scale-dependent two-part Modified Julian Date
// (MJD = JD - 2400000.5).
type ModifiedJulianDateSplit struct {
	// Scale is the TimeScale of the Modified Julian Date.
	Scale TimeScale
	// MJDWhole is the whole Modified Julian Day (0.0 is 1858-11-17T00:00:00).
	MJDWhole float64
	// Fraction is the residual day fraction relative to MJDWhole in [-1.0, 1.0].
	Fraction float64
}

// CCSDSCDSEpochKind identifies the reference epoch of a CCSDS CDS time code.
type CCSDSCDSEpochKind uint32

const (
	// CCSDSCDSEpochStandard1958 selects the Level 1 standard epoch 1958-01-01T00:00:00 UTC (MJD 36204).
	CCSDSCDSEpochStandard1958 CCSDSCDSEpochKind = CCSDSCDSEpochKind(native.CCSDSCDSEpochKindStandard1958Value)
	// CCSDSCDSEpochAgency selects a Level 2 agency-defined epoch at 00:00:00 UTC of AgencyMJD.
	CCSDSCDSEpochAgency CCSDSCDSEpochKind = CCSDSCDSEpochKind(native.CCSDSCDSEpochKindAgencyValue)
)

// CCSDSCDSDayWidth selects the day-counter width in a CCSDS CDS T-field.
type CCSDSCDSDayWidth uint32

const (
	// CCSDSCDSDayWidthBits16 selects a 16-bit unsigned big-endian day counter (0..=65535).
	CCSDSCDSDayWidthBits16 CCSDSCDSDayWidth = CCSDSCDSDayWidth(native.CCSDSCDSDayWidthBits16Value)
	// CCSDSCDSDayWidthBits24 selects a 24-bit unsigned big-endian day counter (0..=16777215).
	CCSDSCDSDayWidthBits24 CCSDSCDSDayWidth = CCSDSCDSDayWidth(native.CCSDSCDSDayWidthBits24Value)
)

// CCSDSCDSSubmillisResolution selects the sub-millisecond segment of a CCSDS CDS time code.
type CCSDSCDSSubmillisResolution uint32

const (
	// CCSDSCDSSubmillisNone selects millisecond resolution with no sub-millisecond field.
	CCSDSCDSSubmillisNone CCSDSCDSSubmillisResolution = CCSDSCDSSubmillisResolution(native.CCSDSCDSSubmillisNoneValue)
	// CCSDSCDSSubmillisMicroseconds selects a 16-bit microsecond-of-millisecond segment (0..=999).
	CCSDSCDSSubmillisMicroseconds CCSDSCDSSubmillisResolution = CCSDSCDSSubmillisResolution(native.CCSDSCDSSubmillisMicrosecondsValue)
	// CCSDSCDSSubmillisPicoseconds selects a 32-bit picosecond-of-millisecond segment (0..=999999999).
	CCSDSCDSSubmillisPicoseconds CCSDSCDSSubmillisResolution = CCSDSCDSSubmillisResolution(native.CCSDSCDSSubmillisPicosecondsValue)
)

// CCSDSCDSEpoch identifies the reference epoch for a CCSDS CDS timestamp.
type CCSDSCDSEpoch struct {
	// Kind selects Standard1958 or Agency.
	Kind CCSDSCDSEpochKind
	// AgencyMJD is the integer MJD of the agency epoch when Kind is CCSDSCDSEpochAgency.
	AgencyMJD int32
}

// CCSDSCDSPField represents a decoded 1-octet CCSDS Day Segmented P-field.
type CCSDSCDSPField struct {
	// AgencyEpoch is false for the Level 1 1958 epoch and true for a Level 2 agency epoch.
	AgencyEpoch bool
	// DayWidth selects 16-bit or 24-bit days.
	DayWidth CCSDSCDSDayWidth
	// SubmillisResolution selects None, Microseconds, or Picoseconds.
	SubmillisResolution CCSDSCDSSubmillisResolution
}

// CCSDSCDSTime holds a CCSDS 301.0-B-4 Day Segmented (CDS) UTC timestamp.
type CCSDSCDSTime struct {
	// Epoch is the reference epoch.
	Epoch CCSDSCDSEpoch
	// DayWidth is the day-counter width.
	DayWidth CCSDSCDSDayWidth
	// Days is the whole UTC days elapsed since Epoch.
	Days uint32
	// MillisOfDay is milliseconds elapsed within the UTC day (up to 86400999 on a leap-second day).
	MillisOfDay uint32
	// SubmillisResolution selects the active sub-millisecond field.
	SubmillisResolution CCSDSCDSSubmillisResolution
	// Microseconds is microseconds within the millisecond (0..=999) when SubmillisResolution is Microseconds.
	Microseconds uint16
	// Picoseconds is picoseconds within the millisecond (0..=999999999) when SubmillisResolution is Picoseconds.
	Picoseconds uint32
}

// CCSDSCDSDecodeOptions configures decoding of CCSDS CDS binary time codes.
type CCSDSCDSDecodeOptions struct {
	// HasImplicitPField supplies ImplicitPField when true so the T-field starts at byte 0.
	HasImplicitPField bool
	// ImplicitPField is the 1-octet CDS P-field used when HasImplicitPField is true.
	ImplicitPField uint8
	// HasAgencyEpochMJD supplies AgencyEpochMJD for Level 2 agency epochs when true.
	HasAgencyEpochMJD bool
	// AgencyEpochMJD is the integer MJD of the Level 2 agency epoch.
	AgencyEpochMJD int32
}

// CCSDSCUCEpochKind identifies the reference epoch of a CCSDS CUC time code.
type CCSDSCUCEpochKind uint32

const (
	// CCSDSCUCEpochStandard1958TAI selects the Level 1 standard epoch 1958-01-01T00:00:00 TAI (MJD 36204).
	CCSDSCUCEpochStandard1958TAI CCSDSCUCEpochKind = CCSDSCUCEpochKind(native.CCSDSCUCEpochKindStandard1958TAIValue)
	// CCSDSCUCEpochAgency selects a Level 2 agency-defined epoch in a continuous time scale.
	CCSDSCUCEpochAgency CCSDSCUCEpochKind = CCSDSCUCEpochKind(native.CCSDSCUCEpochKindAgencyValue)
)

// CCSDSCUCEpoch identifies the reference epoch and continuous scale for a CCSDS CUC timestamp.
type CCSDSCUCEpoch struct {
	// Kind selects Standard1958TAI or Agency.
	Kind CCSDSCUCEpochKind
	// AgencyScale is the continuous TimeScale when Kind is CCSDSCUCEpochAgency.
	AgencyScale TimeScale
	// AgencyEpochMJD is the integer MJD of the agency epoch when Kind is CCSDSCUCEpochAgency.
	AgencyEpochMJD int32
}

// CCSDSCUCPField represents a decoded 1- or 2-octet CCSDS Unsegmented P-field.
type CCSDSCUCPField struct {
	// AgencyEpoch is false for Level 1 1958 TAI and true for a Level 2 agency epoch.
	AgencyEpoch bool
	// CoarseOctets is the number of coarse whole-second octets (1..=7).
	CoarseOctets uint8
	// FineOctets is the number of fine fractional-second octets (0..=10).
	FineOctets uint8
	// AgencyReservedBits holds mission-reserved bits 6-7 of the optional second P-field octet (0..=3).
	AgencyReservedBits uint8
}

// CCSDSCUCTime holds a CCSDS 301.0-B-4 Unsegmented (CUC) continuous binary timestamp.
// The unsigned 128-bit binary fractional second is preserved losslessly in
// FineFractionHigh (upper 64 bits) and FineFractionLow (lower 64 bits).
type CCSDSCUCTime struct {
	// Epoch is the reference epoch and continuous scale.
	Epoch CCSDSCUCEpoch
	// CoarseOctets is the number of coarse whole-second octets (1..=7).
	CoarseOctets uint8
	// FineOctets is the number of fine fractional-second octets (0..=10).
	FineOctets uint8
	// CoarseSeconds is elapsed whole seconds since Epoch.
	CoarseSeconds uint64
	// FineFractionHigh is the high 64 bits of the unsigned 128-bit fractional second.
	FineFractionHigh uint64
	// FineFractionLow is the low 64 bits of the unsigned 128-bit fractional second.
	FineFractionLow uint64
}

// CCSDSCUCDecodeOptions configures decoding of CCSDS CUC binary time codes.
type CCSDSCUCDecodeOptions struct {
	// HasImplicitPField supplies ImplicitPField when true so the T-field starts at byte 0.
	HasImplicitPField bool
	// ImplicitPField is the CUC P-field;
	// HasImplicitPField states it when it is zero.
	ImplicitPField CCSDSCUCPField
	// HasAgencyEpoch supplies AgencyScale and AgencyEpochMJD for Level 2 agency epochs when true.
	HasAgencyEpoch bool
	// AgencyScale is the continuous TimeScale;
	// HasAgencyEpoch states it when it is zero.
	AgencyScale TimeScale
	// AgencyEpochMJD is the integer MJD of the Level 2 agency epoch.
	AgencyEpochMJD int32
}

func nativeISO8601ParseOptions(options *ISO8601ParseOptions) *native.ISO8601ParseOptions {
	options = iso8601ParseOptionsDefaults.completePointer(options)
	if options == nil {
		return nil
	}
	return &native.ISO8601ParseOptions{
		Allow24Hour:          options.Allow24Hour,
		RequireUTCDesignator: options.RequireUTCDesignator,
		AllowSpaceSeparator:  options.AllowSpaceSeparator,
		AllowOrdinalDate:     options.AllowOrdinalDate,
		AllowLowercase:       options.AllowLowercase,
	}
}

func publicISO8601ParseOptions(value native.ISO8601ParseOptions) ISO8601ParseOptions {
	return ISO8601ParseOptions{
		Allow24Hour: value.Allow24Hour, HasAllow24Hour: true,
		RequireUTCDesignator: value.RequireUTCDesignator,
		AllowSpaceSeparator:  value.AllowSpaceSeparator, HasAllowSpaceSeparator: true,
		AllowOrdinalDate: value.AllowOrdinalDate, HasAllowOrdinalDate: true,
		AllowLowercase: value.AllowLowercase, HasAllowLowercase: true,
	}
}

func nativeISO8601FormatOptions(options *ISO8601FormatOptions) *native.ISO8601FormatOptions {
	if options == nil {
		return nil
	}
	return &native.ISO8601FormatOptions{
		DateFormat:       uint32(options.DateFormat),
		Separator:        uint32(options.Separator),
		PrecisionMode:    uint32(options.PrecisionMode),
		FractionalDigits: options.FractionalDigits,
		UTCSuffix:        uint32(options.UTCSuffix),
	}
}

// TimeScalesFromTTSplit resolves the split-Julian-date time scales directly
// from a split Terrestrial Time Julian date (jdWhole, ttFraction).
func TimeScalesFromTTSplit(jdWhole, ttFraction float64) (TimeScales, error) {
	v, err := native.TimeScalesFromTTSplit(jdWhole, ttFraction)
	return publicTimeScales(v), publicError(err)
}

// TimeScalesFromTTSplitValidated resolves the split-Julian-date time scales
// directly from a split Terrestrial Time Julian date under an explicit UT1
// validity mode. When permissiveUT1 is false, instants outside UT1 coverage
// return StatusUT1OutsideCoverage.
func TimeScalesFromTTSplitValidated(jdWhole, ttFraction float64, permissiveUT1 bool) (TimeScales, UT1DegradeReason, error) {
	v, deg, err := native.TimeScalesFromTTSplitValidated(jdWhole, ttFraction, permissiveUT1)
	return publicTimeScales(v), UT1DegradeReason(deg), publicError(err)
}

// DefaultISO8601ParseOptions returns the engine default ISO 8601 / RFC 3339 parse options.
func DefaultISO8601ParseOptions() (ISO8601ParseOptions, error) {
	v, err := native.DefaultISO8601ParseOptions()
	return publicISO8601ParseOptions(v), publicError(err)
}

// RFC3339ParseOptions returns the strict RFC 3339 parse options.
func RFC3339ParseOptions() (ISO8601ParseOptions, error) {
	v, err := native.RFC3339ParseOptions()
	return publicISO8601ParseOptions(v), publicError(err)
}

// FullPrecisionISO8601FormatOptions returns ISO 8601 format options that emit
// the shortest bit-exact decimal representation.
func FullPrecisionISO8601FormatOptions() (ISO8601FormatOptions, error) {
	v, err := native.FullPrecisionISO8601FormatOptions()
	return ISO8601FormatOptions{
		DateFormat:       ISO8601DateFormat(v.DateFormat),
		Separator:        ISO8601Separator(v.Separator),
		PrecisionMode:    ISO8601PrecisionMode(v.PrecisionMode),
		FractionalDigits: v.FractionalDigits,
		UTCSuffix:        ISO8601UTCSuffix(v.UTCSuffix),
	}, publicError(err)
}

// FixedPrecisionISO8601FormatOptions returns ISO 8601 format options with a
// fixed fractional digit width (0..=18).
func FixedPrecisionISO8601FormatOptions(fractionalDigits uint8) (ISO8601FormatOptions, error) {
	v, err := native.FixedPrecisionISO8601FormatOptions(fractionalDigits)
	return ISO8601FormatOptions{
		DateFormat:       ISO8601DateFormat(v.DateFormat),
		Separator:        ISO8601Separator(v.Separator),
		PrecisionMode:    ISO8601PrecisionMode(v.PrecisionMode),
		FractionalDigits: v.FractionalDigits,
		UTCSuffix:        ISO8601UTCSuffix(v.UTCSuffix),
	}, publicError(err)
}

// ParseISO8601DateTime parses a complete ISO 8601 or RFC 3339 timestamp in the
// explicitly named time scale into civil components, offset metadata, and a
// full-precision ClockEpoch. Passing nil options uses engine defaults. Parse
// errors carry EngineErrorFamilyISO8601 and their zero-based byte position.
func ParseISO8601DateTime(text string, scale TimeScale, options *ISO8601ParseOptions) (ISO8601DateTime, error) {
	v, err := native.ParseISO8601DateTime([]byte(text), uint32(scale), nativeISO8601ParseOptions(options))
	if err != nil {
		return ISO8601DateTime{}, publicError(err)
	}
	return ISO8601DateTime{
		Scale:         TimeScale(v.Scale),
		Year:          v.Year,
		Month:         v.Month,
		Day:           v.Day,
		Hour:          v.Hour,
		Minute:        v.Minute,
		Second:        v.Second,
		Attosecond:    v.Attosecond,
		HasOffset:     v.HasOffset,
		OffsetMinutes: v.OffsetMinutes,
		WasOrdinal:    v.WasOrdinal,
		WasEndOfDay:   v.WasEndOfDay,
		DayOfYear:     v.DayOfYear,
		Instant:       publicClockEpoch(v.Instant),
	}, nil
}

// ParseISO8601TimeScales parses an ISO 8601 or RFC 3339 timestamp and resolves
// its TimeScales directly. Passing nil options uses engine defaults.
func ParseISO8601TimeScales(text string, scale TimeScale, options *ISO8601ParseOptions) (TimeScales, error) {
	v, err := native.ParseISO8601TimeScales([]byte(text), uint32(scale), nativeISO8601ParseOptions(options))
	return publicTimeScales(v), publicError(err)
}

// ParseISO8601Instant parses a complete ISO 8601 or RFC 3339 timestamp directly
// into a scale-tagged full-precision ClockEpoch. Passing nil options uses
// engine defaults.
func ParseISO8601Instant(text string, scale TimeScale, options *ISO8601ParseOptions) (ClockEpoch, error) {
	v, err := native.InstantParseISO8601([]byte(text), uint32(scale), nativeISO8601ParseOptions(options))
	return publicClockEpoch(v), publicError(err)
}

// ToISO8601 formats this ClockEpoch as calendar ISO 8601 with fractionalDigits
// (0..=18) fractional-second digits.
func (e ClockEpoch) ToISO8601(fractionalDigits uint8) (string, error) {
	v, err := native.InstantToISO8601(nativeClockEpoch(e), fractionalDigits)
	return v, publicError(err)
}

// ToISO8601FullPrecision formats this ClockEpoch using the shortest decimal
// representation that parses back to exact split bits.
func (e ClockEpoch) ToISO8601FullPrecision() (string, error) {
	v, err := native.InstantToISO8601FullPrecision(nativeClockEpoch(e))
	return v, publicError(err)
}

// ToISO8601WithOptions formats this ClockEpoch as ISO 8601 or RFC 3339 using
// explicit layout, separator, precision, and UTC suffix options. Passing nil
// options uses full-precision defaults.
func (e ClockEpoch) ToISO8601WithOptions(options *ISO8601FormatOptions) (string, error) {
	if err := checkModes(anyUse, options); err != nil {
		return "", err
	}
	v, err := native.InstantToISO8601WithOptions(nativeClockEpoch(e), nativeISO8601FormatOptions(options))
	return v, publicError(err)
}

func nativeGPSCoordSeconds(value GPSCoordSeconds) native.GPSCoordSeconds {
	return native.GPSCoordSeconds{Scale: uint32(value.Scale), WholeS: value.WholeS, FracS: value.FracS}
}

func publicGPSCoordSeconds(value native.GPSCoordSeconds) GPSCoordSeconds {
	return GPSCoordSeconds{Scale: TimeScale(value.Scale), WholeS: value.WholeS, FracS: value.FracS}
}

func nativeGPSCoordDays(value GPSCoordDays) native.GPSCoordDays {
	return native.GPSCoordDays{Scale: uint32(value.Scale), Days: value.Days, Fraction: value.Fraction}
}

func publicGPSCoordDays(value native.GPSCoordDays) GPSCoordDays {
	return GPSCoordDays{Scale: TimeScale(value.Scale), Days: value.Days, Fraction: value.Fraction}
}

func nativeMJDSplit(value ModifiedJulianDateSplit) native.ModifiedJulianDateSplit {
	return native.ModifiedJulianDateSplit{Scale: uint32(value.Scale), MJDWhole: value.MJDWhole, Fraction: value.Fraction}
}

func publicMJDSplit(value native.ModifiedJulianDateSplit) ModifiedJulianDateSplit {
	return ModifiedJulianDateSplit{Scale: TimeScale(value.Scale), MJDWhole: value.MJDWhole, Fraction: value.Fraction}
}

// NewGPSCoordSeconds validates and constructs a split GPSCoordSeconds value.
func NewGPSCoordSeconds(scale TimeScale, wholeS int64, fracS float64) (GPSCoordSeconds, error) {
	v, err := native.NewGPSCoordSeconds(uint32(scale), wholeS, fracS)
	return publicGPSCoordSeconds(v), publicError(err)
}

// GPSCoordSecondsFromSeconds splits a finite floating-point GPS coordinate
// seconds value into whole and fractional seconds without intermediate cancellation.
func GPSCoordSecondsFromSeconds(scale TimeScale, seconds float64) (GPSCoordSeconds, error) {
	v, err := native.GPSCoordSecondsFromSeconds(uint32(scale), seconds)
	return publicGPSCoordSeconds(v), publicError(err)
}

// ToSeconds recombines a validated GPSCoordSeconds into a single float64,
// rounded once to nearest (ties to even).
func (c GPSCoordSeconds) ToSeconds() (float64, error) {
	v, err := native.GPSCoordSecondsToSeconds(nativeGPSCoordSeconds(c))
	return v, publicError(err)
}

// InstantFromGPSCoordSeconds constructs a ClockEpoch in scale from continuous
// coordinate seconds elapsed since 1980-01-06T00:00:00 in scale.
func InstantFromGPSCoordSeconds(scale TimeScale, seconds float64) (ClockEpoch, error) {
	v, err := native.InstantFromGPSCoordSeconds(uint32(scale), seconds)
	return publicClockEpoch(v), publicError(err)
}

// GPSCoordSeconds returns this ClockEpoch's continuous GPS coordinate seconds
// rounded once to nearest float64.
func (e ClockEpoch) GPSCoordSeconds() (float64, error) {
	v, err := native.InstantGPSCoordSeconds(nativeClockEpoch(e))
	return v, publicError(err)
}

// InstantFromGPSCoordSecondsSplit constructs a ClockEpoch from split
// GPSCoordSeconds at full split-Julian-date precision.
func InstantFromGPSCoordSecondsSplit(coord GPSCoordSeconds) (ClockEpoch, error) {
	v, err := native.InstantFromGPSCoordSecondsSplit(nativeGPSCoordSeconds(coord))
	return publicClockEpoch(v), publicError(err)
}

// GPSCoordSecondsSplit extracts split GPSCoordSeconds from this ClockEpoch.
func (e ClockEpoch) GPSCoordSecondsSplit() (GPSCoordSeconds, error) {
	v, err := native.InstantGPSCoordSecondsSplit(nativeClockEpoch(e))
	return publicGPSCoordSeconds(v), publicError(err)
}

// NewGPSCoordDays validates and constructs a split GPSCoordDays value.
func NewGPSCoordDays(scale TimeScale, days int64, fraction float64) (GPSCoordDays, error) {
	v, err := native.NewGPSCoordDays(uint32(scale), days, fraction)
	return publicGPSCoordDays(v), publicError(err)
}

// ToDays recombines a validated GPSCoordDays into a single float64 day count,
// rounded once to nearest (ties to even).
func (d GPSCoordDays) ToDays() (float64, error) {
	v, err := native.GPSCoordDaysToDays(nativeGPSCoordDays(d))
	return v, publicError(err)
}

// InstantFromGPSCoordDays constructs a ClockEpoch from split GPSCoordDays.
func InstantFromGPSCoordDays(days GPSCoordDays) (ClockEpoch, error) {
	v, err := native.InstantFromGPSCoordDays(nativeGPSCoordDays(days))
	return publicClockEpoch(v), publicError(err)
}

// GPSCoordDays extracts split GPSCoordDays from this ClockEpoch.
func (e ClockEpoch) GPSCoordDays() (GPSCoordDays, error) {
	v, err := native.InstantGPSCoordDays(nativeClockEpoch(e))
	return publicGPSCoordDays(v), publicError(err)
}

// NewModifiedJulianDateSplit validates and constructs a ModifiedJulianDateSplit.
func NewModifiedJulianDateSplit(scale TimeScale, mjdWhole, fraction float64) (ModifiedJulianDateSplit, error) {
	v, err := native.NewModifiedJulianDateSplit(uint32(scale), mjdWhole, fraction)
	return publicMJDSplit(v), publicError(err)
}

// ToMJD recombines a validated ModifiedJulianDateSplit into a single float64 MJD.
func (m ModifiedJulianDateSplit) ToMJD() (float64, error) {
	v, err := native.ModifiedJulianDateSplitToMJD(nativeMJDSplit(m))
	return v, publicError(err)
}

// InstantFromModifiedJulianDateSplit constructs a ClockEpoch from a
// ModifiedJulianDateSplit.
func InstantFromModifiedJulianDateSplit(mjd ModifiedJulianDateSplit) (ClockEpoch, error) {
	v, err := native.InstantFromModifiedJulianDateSplit(nativeMJDSplit(mjd))
	return publicClockEpoch(v), publicError(err)
}

// ModifiedJulianDateSplit extracts a ModifiedJulianDateSplit from this ClockEpoch.
func (e ClockEpoch) ModifiedJulianDateSplit() (ModifiedJulianDateSplit, error) {
	v, err := native.InstantModifiedJulianDateSplit(nativeClockEpoch(e))
	return publicMJDSplit(v), publicError(err)
}

func nativeCCSDSCDSEpoch(value CCSDSCDSEpoch) native.CCSDSCDSEpoch {
	return native.CCSDSCDSEpoch{Kind: uint32(value.Kind), AgencyMJD: value.AgencyMJD}
}

func publicCCSDSCDSEpoch(value native.CCSDSCDSEpoch) CCSDSCDSEpoch {
	return CCSDSCDSEpoch{Kind: CCSDSCDSEpochKind(value.Kind), AgencyMJD: value.AgencyMJD}
}

func nativeCCSDSCDSPField(value CCSDSCDSPField) native.CCSDSCDSPField {
	return native.CCSDSCDSPField{
		AgencyEpoch:         value.AgencyEpoch,
		DayWidth:            uint32(value.DayWidth),
		SubmillisResolution: uint32(value.SubmillisResolution),
	}
}

func publicCCSDSCDSPField(value native.CCSDSCDSPField) CCSDSCDSPField {
	return CCSDSCDSPField{
		AgencyEpoch:         value.AgencyEpoch,
		DayWidth:            CCSDSCDSDayWidth(value.DayWidth),
		SubmillisResolution: CCSDSCDSSubmillisResolution(value.SubmillisResolution),
	}
}

func nativeCCSDSCDSTime(value CCSDSCDSTime) native.CCSDSCDSTime {
	return native.CCSDSCDSTime{
		Epoch:               nativeCCSDSCDSEpoch(value.Epoch),
		DayWidth:            uint32(value.DayWidth),
		Days:                value.Days,
		MillisOfDay:         value.MillisOfDay,
		SubmillisResolution: uint32(value.SubmillisResolution),
		Microseconds:        value.Microseconds,
		Picoseconds:         value.Picoseconds,
	}
}

func publicCCSDSCDSTime(value native.CCSDSCDSTime) CCSDSCDSTime {
	return CCSDSCDSTime{
		Epoch:               publicCCSDSCDSEpoch(value.Epoch),
		DayWidth:            CCSDSCDSDayWidth(value.DayWidth),
		Days:                value.Days,
		MillisOfDay:         value.MillisOfDay,
		SubmillisResolution: CCSDSCDSSubmillisResolution(value.SubmillisResolution),
		Microseconds:        value.Microseconds,
		Picoseconds:         value.Picoseconds,
	}
}

func nativeCCSDSCUCEpoch(value CCSDSCUCEpoch) native.CCSDSCUCEpoch {
	return native.CCSDSCUCEpoch{
		Kind:           uint32(value.Kind),
		AgencyScale:    uint32(value.AgencyScale),
		AgencyEpochMJD: value.AgencyEpochMJD,
	}
}

func publicCCSDSCUCEpoch(value native.CCSDSCUCEpoch) CCSDSCUCEpoch {
	return CCSDSCUCEpoch{
		Kind:           CCSDSCUCEpochKind(value.Kind),
		AgencyScale:    TimeScale(value.AgencyScale),
		AgencyEpochMJD: value.AgencyEpochMJD,
	}
}

func nativeCCSDSCUCPField(value CCSDSCUCPField) native.CCSDSCUCPField {
	return native.CCSDSCUCPField{
		AgencyEpoch:        value.AgencyEpoch,
		CoarseOctets:       value.CoarseOctets,
		FineOctets:         value.FineOctets,
		AgencyReservedBits: value.AgencyReservedBits,
	}
}

func publicCCSDSCUCPField(value native.CCSDSCUCPField) CCSDSCUCPField {
	return CCSDSCUCPField{
		AgencyEpoch:        value.AgencyEpoch,
		CoarseOctets:       value.CoarseOctets,
		FineOctets:         value.FineOctets,
		AgencyReservedBits: value.AgencyReservedBits,
	}
}

func nativeCCSDSCUCTime(value CCSDSCUCTime) native.CCSDSCUCTime {
	return native.CCSDSCUCTime{
		Epoch:            nativeCCSDSCUCEpoch(value.Epoch),
		CoarseOctets:     value.CoarseOctets,
		FineOctets:       value.FineOctets,
		CoarseSeconds:    value.CoarseSeconds,
		FineFractionHigh: value.FineFractionHigh,
		FineFractionLow:  value.FineFractionLow,
	}
}

func publicCCSDSCUCTime(value native.CCSDSCUCTime) CCSDSCUCTime {
	return CCSDSCUCTime{
		Epoch:            publicCCSDSCUCEpoch(value.Epoch),
		CoarseOctets:     value.CoarseOctets,
		FineOctets:       value.FineOctets,
		CoarseSeconds:    value.CoarseSeconds,
		FineFractionHigh: value.FineFractionHigh,
		FineFractionLow:  value.FineFractionLow,
	}
}

// DefaultCCSDSCDSDecodeOptions returns the engine default CCSDS CDS decode
// options (explicit P-field, Level 1 1958 epoch).
func DefaultCCSDSCDSDecodeOptions() (CCSDSCDSDecodeOptions, error) {
	v, err := native.DefaultCCSDSCDSDecodeOptions()
	return CCSDSCDSDecodeOptions(v), publicError(err)
}

// CCSDSCDSPFieldFromByte decodes a 1-octet CCSDS CDS P-field byte.
func CCSDSCDSPFieldFromByte(b uint8) (CCSDSCDSPField, error) {
	v, err := native.CCSDSCDSPFieldFromByte(b)
	return publicCCSDSCDSPField(v), publicError(err)
}

// ToByte encodes this CCSDSCDSPField descriptor to its 1-octet wire byte.
func (p CCSDSCDSPField) ToByte() (uint8, error) {
	v, err := native.CCSDSCDSPFieldToByte(nativeCCSDSCDSPField(p))
	return v, publicError(err)
}

// DecodeCCSDSCDS decodes a CCSDS 301.0-B-4 Day Segmented (CDS) binary time
// code. Passing nil options expects an explicit P-field with the standard 1958
// epoch. Errors carry EngineErrorFamilyCCSDSTime.
func DecodeCCSDSCDS(data []byte, options *CCSDSCDSDecodeOptions) (CCSDSCDSTime, error) {
	options = statedPointer(options)
	var nOpts *native.CCSDSCDSDecodeOptions
	if options != nil {
		v := native.CCSDSCDSDecodeOptions(*options)
		nOpts = &v
	}
	v, err := native.DecodeCCSDSCDS(data, nOpts)
	return publicCCSDSCDSTime(v), publicError(err)
}

// EncodeCCSDSCDS encodes a CCSDS 301.0-B-4 Day Segmented (CDS) timestamp to
// big-endian wire bytes.
func EncodeCCSDSCDS(value CCSDSCDSTime, includePField bool) ([]byte, error) {
	if err := checkModes(anyUse, value); err != nil {
		return nil, err
	}
	v, err := native.EncodeCCSDSCDS(nativeCCSDSCDSTime(value), includePField)
	return v, publicError(err)
}

// InstantFromCCSDSCDS converts a CCSDS CDS timestamp into a UTC ClockEpoch.
func InstantFromCCSDSCDS(value CCSDSCDSTime) (ClockEpoch, error) {
	if err := checkModes(anyUse, value); err != nil {
		return ClockEpoch{}, err
	}
	v, err := native.InstantFromCCSDSCDS(nativeCCSDSCDSTime(value))
	return publicClockEpoch(v), publicError(err)
}

// ToCCSDSCDS converts this UTC ClockEpoch into a CCSDSCDSTime.
func (e ClockEpoch) ToCCSDSCDS(epoch CCSDSCDSEpoch, dayWidth CCSDSCDSDayWidth, resolution CCSDSCDSSubmillisResolution) (CCSDSCDSTime, error) {
	if err := checkModes(anyUse, epoch); err != nil {
		return CCSDSCDSTime{}, err
	}
	v, err := native.InstantToCCSDSCDS(nativeClockEpoch(e), nativeCCSDSCDSEpoch(epoch), uint32(dayWidth), uint32(resolution))
	return publicCCSDSCDSTime(v), publicError(err)
}

// DefaultCCSDSCUCDecodeOptions returns the engine default CCSDS CUC decode
// options (explicit P-field, Level 1 1958 TAI epoch).
func DefaultCCSDSCUCDecodeOptions() (CCSDSCUCDecodeOptions, error) {
	v, err := native.DefaultCCSDSCUCDecodeOptions()
	return CCSDSCUCDecodeOptions{
		HasImplicitPField: v.HasImplicitPField,
		ImplicitPField:    publicCCSDSCUCPField(v.ImplicitPField),
		HasAgencyEpoch:    v.HasAgencyEpoch,
		AgencyScale:       TimeScale(v.AgencyScale),
		AgencyEpochMJD:    v.AgencyEpochMJD,
	}, publicError(err)
}

// CCSDSCUCPFieldFromBytes decodes a 1- or 2-octet CCSDS CUC P-field from the
// start of data, returning the descriptor and the number of P-field octets consumed.
func CCSDSCUCPFieldFromBytes(data []byte) (CCSDSCUCPField, int, error) {
	v, n, err := native.CCSDSCUCPFieldFromBytes(data)
	return publicCCSDSCUCPField(v), n, publicError(err)
}

// ToBytes encodes this CCSDSCUCPField descriptor to 1 or 2 wire octets.
func (p CCSDSCUCPField) ToBytes() ([]byte, error) {
	v, err := native.CCSDSCUCPFieldToBytes(nativeCCSDSCUCPField(p))
	return v, publicError(err)
}

// DecodeCCSDSCUC decodes a CCSDS 301.0-B-4 Unsegmented (CUC) binary time code.
// Passing nil options expects an explicit P-field with the standard 1958 TAI
// epoch. Errors carry EngineErrorFamilyCCSDSTime.
func DecodeCCSDSCUC(data []byte, options *CCSDSCUCDecodeOptions) (CCSDSCUCTime, error) {
	options = statedPointer(options)
	var nOpts *native.CCSDSCUCDecodeOptions
	if options != nil {
		v := native.CCSDSCUCDecodeOptions{
			HasImplicitPField: options.HasImplicitPField,
			ImplicitPField:    nativeCCSDSCUCPField(options.ImplicitPField),
			HasAgencyEpoch:    options.HasAgencyEpoch,
			AgencyScale:       uint32(options.AgencyScale),
			AgencyEpochMJD:    options.AgencyEpochMJD,
		}
		nOpts = &v
	}
	v, err := native.DecodeCCSDSCUC(data, nOpts)
	return publicCCSDSCUCTime(v), publicError(err)
}

// EncodeCCSDSCUC encodes a CCSDS 301.0-B-4 Unsegmented (CUC) timestamp to
// big-endian wire bytes.
func EncodeCCSDSCUC(value CCSDSCUCTime, includePField bool) ([]byte, error) {
	if err := checkModes(anyUse, value); err != nil {
		return nil, err
	}
	v, err := native.EncodeCCSDSCUC(nativeCCSDSCUCTime(value), includePField)
	return v, publicError(err)
}

// InstantFromCCSDSCUC converts a CCSDS CUC timestamp into a continuous-scale
// ClockEpoch.
func InstantFromCCSDSCUC(value CCSDSCUCTime) (ClockEpoch, error) {
	if err := checkModes(anyUse, value); err != nil {
		return ClockEpoch{}, err
	}
	v, err := native.InstantFromCCSDSCUC(nativeCCSDSCUCTime(value))
	return publicClockEpoch(v), publicError(err)
}

// ToCCSDSCUC converts this continuous-scale ClockEpoch into a CCSDSCUCTime.
// UTC and GLONASST scales are refused with EngineErrorFamilyCCSDSTime.
func (e ClockEpoch) ToCCSDSCUC(epoch CCSDSCUCEpoch, coarseOctets, fineOctets uint8) (CCSDSCUCTime, error) {
	if err := checkModes(anyUse, epoch); err != nil {
		return CCSDSCUCTime{}, err
	}
	v, err := native.InstantToCCSDSCUC(nativeClockEpoch(e), nativeCCSDSCUCEpoch(epoch), coarseOctets, fineOctets)
	return publicCCSDSCUCTime(v), publicError(err)
}
