//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
*/
import "C"

import (
	"runtime"
	"unsafe"
)

func cTimeScalesToGo(value C.SidereonTimeScales) TimeScales {
	return TimeScales{
		JDWhole:     float64(value.jd_whole),
		UT1Fraction: float64(value.ut1_fraction),
		TTFraction:  float64(value.tt_fraction),
		TDBFraction: float64(value.tdb_fraction),
		JDUT1:       float64(value.jd_ut1),
		JDTT:        float64(value.jd_tt),
		JDTDB:       float64(value.jd_tdb),
		UT1Degraded: uint32(value.ut1_degraded),
	}
}

func TimeScalesFromTTSplit(jdWhole, ttFraction float64) (TimeScales, error) {
	var out C.SidereonTimeScales
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_timescales_from_tt_split(C.double(jdWhole), C.double(ttFraction), &out))
	})
	if err != nil {
		return TimeScales{}, err
	}
	return cTimeScalesToGo(out), nil
}

func TimeScalesFromTTSplitValidated(jdWhole, ttFraction float64, permissiveUT1 bool) (TimeScales, uint32, error) {
	var out C.SidereonTimeScales
	var degraded C.uint32_t
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_timescales_from_tt_split_validated(
			C.double(jdWhole), C.double(ttFraction), C.bool(permissiveUT1), &out, &degraded,
		))
	})
	if err != nil {
		return TimeScales{}, 0, err
	}
	return cTimeScalesToGo(out), uint32(degraded), nil
}

func cISO8601ParseOptions(value ISO8601ParseOptions) C.SidereonIso8601ParseOptionsV1 {
	return C.SidereonIso8601ParseOptionsV1{
		abi_version:            C.SIDEREON_ISO8601_PARSE_OPTIONS_V1_ABI,
		allow_24_hour:          C.bool(value.Allow24Hour),
		require_utc_designator: C.bool(value.RequireUTCDesignator),
		allow_space_separator:  C.bool(value.AllowSpaceSeparator),
		allow_ordinal_date:     C.bool(value.AllowOrdinalDate),
		allow_lowercase:        C.bool(value.AllowLowercase),
	}
}

func iso8601ParseOptionsFromC(value C.SidereonIso8601ParseOptionsV1) ISO8601ParseOptions {
	return ISO8601ParseOptions{
		Allow24Hour:          bool(value.allow_24_hour),
		RequireUTCDesignator: bool(value.require_utc_designator),
		AllowSpaceSeparator:  bool(value.allow_space_separator),
		AllowOrdinalDate:     bool(value.allow_ordinal_date),
		AllowLowercase:       bool(value.allow_lowercase),
	}
}

func cISO8601FormatOptions(value ISO8601FormatOptions) C.SidereonIso8601FormatOptionsV1 {
	return C.SidereonIso8601FormatOptionsV1{
		abi_version:       C.SIDEREON_ISO8601_FORMAT_OPTIONS_V1_ABI,
		date_format:       C.uint32_t(value.DateFormat),
		separator:         C.uint32_t(value.Separator),
		precision_mode:    C.uint32_t(value.PrecisionMode),
		fractional_digits: C.uint8_t(value.FractionalDigits),
		utc_suffix:        C.uint32_t(value.UTCSuffix),
	}
}

func iso8601FormatOptionsFromC(value C.SidereonIso8601FormatOptionsV1) ISO8601FormatOptions {
	return ISO8601FormatOptions{
		DateFormat:       uint32(value.date_format),
		Separator:        uint32(value.separator),
		PrecisionMode:    uint32(value.precision_mode),
		FractionalDigits: uint8(value.fractional_digits),
		UTCSuffix:        uint32(value.utc_suffix),
	}
}

func DefaultISO8601ParseOptions() (ISO8601ParseOptions, error) {
	var out C.SidereonIso8601ParseOptionsV1
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_iso8601_parse_options_v1_default(&out))
	})
	return iso8601ParseOptionsFromC(out), err
}

func RFC3339ParseOptions() (ISO8601ParseOptions, error) {
	var out C.SidereonIso8601ParseOptionsV1
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_iso8601_parse_options_v1_rfc3339(&out))
	})
	return iso8601ParseOptionsFromC(out), err
}

func FullPrecisionISO8601FormatOptions() (ISO8601FormatOptions, error) {
	var out C.SidereonIso8601FormatOptionsV1
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_iso8601_format_options_v1_full(&out))
	})
	return iso8601FormatOptionsFromC(out), err
}

func FixedPrecisionISO8601FormatOptions(fractionalDigits uint8) (ISO8601FormatOptions, error) {
	var out C.SidereonIso8601FormatOptionsV1
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_iso8601_format_options_v1_fixed(C.uint8_t(fractionalDigits), &out))
	})
	return iso8601FormatOptionsFromC(out), err
}

func ParseISO8601DateTime(text []byte, scale uint32, options *ISO8601ParseOptions) (ISO8601DateTime, error) {
	var ptr *C.uint8_t
	if len(text) > 0 {
		ptr = (*C.uint8_t)(unsafe.Pointer(&text[0]))
	}
	var optC C.SidereonIso8601ParseOptionsV1
	var optPtr *C.SidereonIso8601ParseOptionsV1
	if options != nil {
		optC = cISO8601ParseOptions(*options)
		optPtr = &optC
	}
	var out C.SidereonIso8601DateTime
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_iso8601_parse_datetime(ptr, C.size_t(len(text)), C.uint32_t(scale), optPtr, &out))
	})
	runtime.KeepAlive(text)
	if err != nil {
		return ISO8601DateTime{}, err
	}
	return ISO8601DateTime{
		Scale:         uint32(out.scale),
		Year:          int32(out.year),
		Month:         uint8(out.month),
		Day:           uint8(out.day),
		Hour:          uint8(out.hour),
		Minute:        uint8(out.minute),
		Second:        uint8(out.second),
		Attosecond:    uint64(out.attosecond),
		HasOffset:     bool(out.has_offset),
		OffsetMinutes: int16(out.offset_minutes),
		WasOrdinal:    bool(out.was_ordinal),
		WasEndOfDay:   bool(out.was_end_of_day),
		DayOfYear:     uint16(out.day_of_year),
		Instant:       clockEpochFromC(out.instant),
	}, nil
}

func ParseISO8601TimeScales(text []byte, scale uint32, options *ISO8601ParseOptions) (TimeScales, error) {
	var ptr *C.uint8_t
	if len(text) > 0 {
		ptr = (*C.uint8_t)(unsafe.Pointer(&text[0]))
	}
	var optC C.SidereonIso8601ParseOptionsV1
	var optPtr *C.SidereonIso8601ParseOptionsV1
	if options != nil {
		optC = cISO8601ParseOptions(*options)
		optPtr = &optC
	}
	var out C.SidereonTimeScales
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_iso8601_parse_time_scales(ptr, C.size_t(len(text)), C.uint32_t(scale), optPtr, &out))
	})
	runtime.KeepAlive(text)
	if err != nil {
		return TimeScales{}, err
	}
	return cTimeScalesToGo(out), nil
}

func InstantParseISO8601(text []byte, scale uint32, options *ISO8601ParseOptions) (NativeClockEpoch, error) {
	var ptr *C.uint8_t
	if len(text) > 0 {
		ptr = (*C.uint8_t)(unsafe.Pointer(&text[0]))
	}
	var optC C.SidereonIso8601ParseOptionsV1
	var optPtr *C.SidereonIso8601ParseOptionsV1
	if options != nil {
		optC = cISO8601ParseOptions(*options)
		optPtr = &optC
	}
	var out C.SidereonClockEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_parse_iso8601(ptr, C.size_t(len(text)), C.uint32_t(scale), optPtr, &out))
	})
	runtime.KeepAlive(text)
	if err != nil {
		return NativeClockEpoch{}, err
	}
	return clockEpochFromC(out), nil
}

func InstantToISO8601(instant NativeClockEpoch, fractionalDigits uint8) (string, error) {
	epochC := clockEpochToC(instant)
	raw, err := copyNativeBytes("ISO 8601 text", func(out *C.uint8_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_instant_to_iso8601(&epochC, C.uint8_t(fractionalDigits), out, length, written, required)
	})
	return string(raw), err
}

func InstantToISO8601FullPrecision(instant NativeClockEpoch) (string, error) {
	epochC := clockEpochToC(instant)
	raw, err := copyNativeBytes("ISO 8601 full-precision text", func(out *C.uint8_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_instant_to_iso8601_full_precision(&epochC, out, length, written, required)
	})
	return string(raw), err
}

func InstantToISO8601WithOptions(instant NativeClockEpoch, options *ISO8601FormatOptions) (string, error) {
	epochC := clockEpochToC(instant)
	var optC C.SidereonIso8601FormatOptionsV1
	var optPtr *C.SidereonIso8601FormatOptionsV1
	if options != nil {
		optC = cISO8601FormatOptions(*options)
		optPtr = &optC
	}
	raw, err := copyNativeBytes("ISO 8601 text", func(out *C.uint8_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_instant_to_iso8601_with_options(&epochC, optPtr, out, length, written, required)
	})
	return string(raw), err
}

func gpsCoordSecondsToC(value GPSCoordSeconds) C.SidereonGpsCoordSeconds {
	return C.SidereonGpsCoordSeconds{
		scale:   C.uint32_t(value.Scale),
		whole_s: C.int64_t(value.WholeS),
		frac_s:  C.double(value.FracS),
	}
}

func gpsCoordSecondsFromC(value C.SidereonGpsCoordSeconds) GPSCoordSeconds {
	return GPSCoordSeconds{
		Scale:  uint32(value.scale),
		WholeS: int64(value.whole_s),
		FracS:  float64(value.frac_s),
	}
}

func gpsCoordDaysToC(value GPSCoordDays) C.SidereonGpsCoordDays {
	return C.SidereonGpsCoordDays{
		scale:    C.uint32_t(value.Scale),
		days:     C.int64_t(value.Days),
		fraction: C.double(value.Fraction),
	}
}

func gpsCoordDaysFromC(value C.SidereonGpsCoordDays) GPSCoordDays {
	return GPSCoordDays{
		Scale:    uint32(value.scale),
		Days:     int64(value.days),
		Fraction: float64(value.fraction),
	}
}

func mjdSplitToC(value ModifiedJulianDateSplit) C.SidereonModifiedJulianDateSplit {
	return C.SidereonModifiedJulianDateSplit{
		scale:     C.uint32_t(value.Scale),
		mjd_whole: C.double(value.MJDWhole),
		fraction:  C.double(value.Fraction),
	}
}

func mjdSplitFromC(value C.SidereonModifiedJulianDateSplit) ModifiedJulianDateSplit {
	return ModifiedJulianDateSplit{
		Scale:    uint32(value.scale),
		MJDWhole: float64(value.mjd_whole),
		Fraction: float64(value.fraction),
	}
}

func NewGPSCoordSeconds(scale uint32, wholeS int64, fracS float64) (GPSCoordSeconds, error) {
	var out C.SidereonGpsCoordSeconds
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_gps_coord_seconds_new(C.uint32_t(scale), C.int64_t(wholeS), C.double(fracS), &out))
	})
	return gpsCoordSecondsFromC(out), err
}

func GPSCoordSecondsFromSeconds(scale uint32, seconds float64) (GPSCoordSeconds, error) {
	var out C.SidereonGpsCoordSeconds
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_gps_coord_seconds_from_seconds(C.uint32_t(scale), C.double(seconds), &out))
	})
	return gpsCoordSecondsFromC(out), err
}

func GPSCoordSecondsToSeconds(coord GPSCoordSeconds) (float64, error) {
	c := gpsCoordSecondsToC(coord)
	var out C.double
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_gps_coord_seconds_to_seconds(&c, &out))
	})
	return float64(out), err
}

func InstantFromGPSCoordSeconds(scale uint32, seconds float64) (NativeClockEpoch, error) {
	var out C.SidereonClockEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_from_gps_coord_seconds(C.uint32_t(scale), C.double(seconds), &out))
	})
	return clockEpochFromC(out), err
}

func InstantGPSCoordSeconds(instant NativeClockEpoch) (float64, error) {
	epochC := clockEpochToC(instant)
	var out C.double
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_gps_coord_seconds(&epochC, &out))
	})
	return float64(out), err
}

func InstantFromGPSCoordSecondsSplit(coord GPSCoordSeconds) (NativeClockEpoch, error) {
	c := gpsCoordSecondsToC(coord)
	var out C.SidereonClockEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_from_gps_coord_seconds_split(&c, &out))
	})
	return clockEpochFromC(out), err
}

func InstantGPSCoordSecondsSplit(instant NativeClockEpoch) (GPSCoordSeconds, error) {
	epochC := clockEpochToC(instant)
	var out C.SidereonGpsCoordSeconds
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_gps_coord_seconds_split(&epochC, &out))
	})
	return gpsCoordSecondsFromC(out), err
}

func NewGPSCoordDays(scale uint32, days int64, fraction float64) (GPSCoordDays, error) {
	var out C.SidereonGpsCoordDays
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_gps_coord_days_new(C.uint32_t(scale), C.int64_t(days), C.double(fraction), &out))
	})
	return gpsCoordDaysFromC(out), err
}

func GPSCoordDaysToDays(days GPSCoordDays) (float64, error) {
	c := gpsCoordDaysToC(days)
	var out C.double
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_gps_coord_days_to_days(&c, &out))
	})
	return float64(out), err
}

func InstantFromGPSCoordDays(days GPSCoordDays) (NativeClockEpoch, error) {
	c := gpsCoordDaysToC(days)
	var out C.SidereonClockEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_from_gps_coord_days(&c, &out))
	})
	return clockEpochFromC(out), err
}

func InstantGPSCoordDays(instant NativeClockEpoch) (GPSCoordDays, error) {
	epochC := clockEpochToC(instant)
	var out C.SidereonGpsCoordDays
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_gps_coord_days(&epochC, &out))
	})
	return gpsCoordDaysFromC(out), err
}

func NewModifiedJulianDateSplit(scale uint32, mjdWhole, fraction float64) (ModifiedJulianDateSplit, error) {
	var out C.SidereonModifiedJulianDateSplit
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_mjd_split_new(C.uint32_t(scale), C.double(mjdWhole), C.double(fraction), &out))
	})
	return mjdSplitFromC(out), err
}

func ModifiedJulianDateSplitToMJD(mjd ModifiedJulianDateSplit) (float64, error) {
	c := mjdSplitToC(mjd)
	var out C.double
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_mjd_split_to_mjd(&c, &out))
	})
	return float64(out), err
}

func InstantFromModifiedJulianDateSplit(mjd ModifiedJulianDateSplit) (NativeClockEpoch, error) {
	c := mjdSplitToC(mjd)
	var out C.SidereonClockEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_from_mjd_split(&c, &out))
	})
	return clockEpochFromC(out), err
}

func InstantModifiedJulianDateSplit(instant NativeClockEpoch) (ModifiedJulianDateSplit, error) {
	epochC := clockEpochToC(instant)
	var out C.SidereonModifiedJulianDateSplit
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_mjd_split(&epochC, &out))
	})
	return mjdSplitFromC(out), err
}

func ccsdsCDSEpochToC(value CCSDSCDSEpoch) C.SidereonCcsdsCdsEpoch {
	return C.SidereonCcsdsCdsEpoch{
		kind:       C.uint32_t(value.Kind),
		agency_mjd: C.int32_t(value.AgencyMJD),
	}
}

func ccsdsCDSEpochFromC(value C.SidereonCcsdsCdsEpoch) CCSDSCDSEpoch {
	return CCSDSCDSEpoch{
		Kind:      uint32(value.kind),
		AgencyMJD: int32(value.agency_mjd),
	}
}

func ccsdsCDSPFieldToC(value CCSDSCDSPField) C.SidereonCcsdsCdsPField {
	return C.SidereonCcsdsCdsPField{
		agency_epoch:         C.bool(value.AgencyEpoch),
		day_width:            C.uint32_t(value.DayWidth),
		submillis_resolution: C.uint32_t(value.SubmillisResolution),
	}
}

func ccsdsCDSPFieldFromC(value C.SidereonCcsdsCdsPField) CCSDSCDSPField {
	return CCSDSCDSPField{
		AgencyEpoch:         bool(value.agency_epoch),
		DayWidth:            uint32(value.day_width),
		SubmillisResolution: uint32(value.submillis_resolution),
	}
}

func ccsdsCDSTimeToC(value CCSDSCDSTime) C.SidereonCcsdsCdsTime {
	return C.SidereonCcsdsCdsTime{
		epoch:                ccsdsCDSEpochToC(value.Epoch),
		day_width:            C.uint32_t(value.DayWidth),
		days:                 C.uint32_t(value.Days),
		millis_of_day:        C.uint32_t(value.MillisOfDay),
		submillis_resolution: C.uint32_t(value.SubmillisResolution),
		microseconds:         C.uint16_t(value.Microseconds),
		picoseconds:          C.uint32_t(value.Picoseconds),
	}
}

func ccsdsCDSTimeFromC(value C.SidereonCcsdsCdsTime) CCSDSCDSTime {
	return CCSDSCDSTime{
		Epoch:               ccsdsCDSEpochFromC(value.epoch),
		DayWidth:            uint32(value.day_width),
		Days:                uint32(value.days),
		MillisOfDay:         uint32(value.millis_of_day),
		SubmillisResolution: uint32(value.submillis_resolution),
		Microseconds:        uint16(value.microseconds),
		Picoseconds:         uint32(value.picoseconds),
	}
}

func ccsdsCUCEpochToC(value CCSDSCUCEpoch) C.SidereonCcsdsCucEpoch {
	return C.SidereonCcsdsCucEpoch{
		kind:             C.uint32_t(value.Kind),
		agency_scale:     C.uint32_t(value.AgencyScale),
		agency_epoch_mjd: C.int32_t(value.AgencyEpochMJD),
	}
}

func ccsdsCUCEpochFromC(value C.SidereonCcsdsCucEpoch) CCSDSCUCEpoch {
	return CCSDSCUCEpoch{
		Kind:           uint32(value.kind),
		AgencyScale:    uint32(value.agency_scale),
		AgencyEpochMJD: int32(value.agency_epoch_mjd),
	}
}

func ccsdsCUCPFieldToC(value CCSDSCUCPField) C.SidereonCcsdsCucPField {
	return C.SidereonCcsdsCucPField{
		agency_epoch:         C.bool(value.AgencyEpoch),
		coarse_octets:        C.uint8_t(value.CoarseOctets),
		fine_octets:          C.uint8_t(value.FineOctets),
		agency_reserved_bits: C.uint8_t(value.AgencyReservedBits),
	}
}

func ccsdsCUCPFieldFromC(value C.SidereonCcsdsCucPField) CCSDSCUCPField {
	return CCSDSCUCPField{
		AgencyEpoch:        bool(value.agency_epoch),
		CoarseOctets:       uint8(value.coarse_octets),
		FineOctets:         uint8(value.fine_octets),
		AgencyReservedBits: uint8(value.agency_reserved_bits),
	}
}

func ccsdsCUCTimeToC(value CCSDSCUCTime) C.SidereonCcsdsCucTime {
	return C.SidereonCcsdsCucTime{
		epoch:              ccsdsCUCEpochToC(value.Epoch),
		coarse_octets:      C.uint8_t(value.CoarseOctets),
		fine_octets:        C.uint8_t(value.FineOctets),
		coarse_seconds:     C.uint64_t(value.CoarseSeconds),
		fine_fraction_high: C.uint64_t(value.FineFractionHigh),
		fine_fraction_low:  C.uint64_t(value.FineFractionLow),
	}
}

func ccsdsCUCTimeFromC(value C.SidereonCcsdsCucTime) CCSDSCUCTime {
	return CCSDSCUCTime{
		Epoch:            ccsdsCUCEpochFromC(value.epoch),
		CoarseOctets:     uint8(value.coarse_octets),
		FineOctets:       uint8(value.fine_octets),
		CoarseSeconds:    uint64(value.coarse_seconds),
		FineFractionHigh: uint64(value.fine_fraction_high),
		FineFractionLow:  uint64(value.fine_fraction_low),
	}
}

func DefaultCCSDSCDSDecodeOptions() (CCSDSCDSDecodeOptions, error) {
	var out C.SidereonCcsdsCdsDecodeOptionsV1
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_ccsds_cds_decode_options_v1_default(&out))
	})
	return CCSDSCDSDecodeOptions{
		HasImplicitPField: bool(out.has_implicit_p_field),
		ImplicitPField:    uint8(out.implicit_p_field),
		HasAgencyEpochMJD: bool(out.has_agency_epoch_mjd),
		AgencyEpochMJD:    int32(out.agency_epoch_mjd),
	}, err
}

func CCSDSCDSPFieldFromByte(b uint8) (CCSDSCDSPField, error) {
	var out C.SidereonCcsdsCdsPField
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_ccsds_cds_p_field_from_byte(C.uint8_t(b), &out))
	})
	return ccsdsCDSPFieldFromC(out), err
}

func CCSDSCDSPFieldToByte(pField CCSDSCDSPField) (uint8, error) {
	c := ccsdsCDSPFieldToC(pField)
	var out C.uint8_t
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_ccsds_cds_p_field_to_byte(&c, &out))
	})
	return uint8(out), err
}

func DecodeCCSDSCDS(data []byte, options *CCSDSCDSDecodeOptions) (CCSDSCDSTime, error) {
	var ptr *C.uint8_t
	if len(data) > 0 {
		ptr = (*C.uint8_t)(unsafe.Pointer(&data[0]))
	}
	var optC C.SidereonCcsdsCdsDecodeOptionsV1
	var optPtr *C.SidereonCcsdsCdsDecodeOptionsV1
	if options != nil {
		optC = C.SidereonCcsdsCdsDecodeOptionsV1{
			abi_version:          C.SIDEREON_CCSDS_CDS_DECODE_OPTIONS_V1_ABI,
			has_implicit_p_field: C.bool(options.HasImplicitPField),
			implicit_p_field:     C.uint8_t(options.ImplicitPField),
			has_agency_epoch_mjd: C.bool(options.HasAgencyEpochMJD),
			agency_epoch_mjd:     C.int32_t(options.AgencyEpochMJD),
		}
		optPtr = &optC
	}
	var out C.SidereonCcsdsCdsTime
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_ccsds_cds_decode(ptr, C.size_t(len(data)), optPtr, &out))
	})
	runtime.KeepAlive(data)
	return ccsdsCDSTimeFromC(out), err
}

func EncodeCCSDSCDS(value CCSDSCDSTime, includePField bool) ([]byte, error) {
	c := ccsdsCDSTimeToC(value)
	return copyNativeBytes("CCSDS CDS bytes", func(out *C.uint8_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_ccsds_cds_encode(&c, C.bool(includePField), out, length, written, required)
	})
}

func InstantFromCCSDSCDS(value CCSDSCDSTime) (NativeClockEpoch, error) {
	c := ccsdsCDSTimeToC(value)
	var out C.SidereonClockEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_from_ccsds_cds(&c, &out))
	})
	return clockEpochFromC(out), err
}

func InstantToCCSDSCDS(instant NativeClockEpoch, epoch CCSDSCDSEpoch, dayWidth, resolution uint32) (CCSDSCDSTime, error) {
	epochC := clockEpochToC(instant)
	var out C.SidereonCcsdsCdsTime
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_to_ccsds_cds(&epochC, ccsdsCDSEpochToC(epoch), C.uint32_t(dayWidth), C.uint32_t(resolution), &out))
	})
	return ccsdsCDSTimeFromC(out), err
}

func DefaultCCSDSCUCDecodeOptions() (CCSDSCUCDecodeOptions, error) {
	var out C.SidereonCcsdsCucDecodeOptionsV1
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_ccsds_cuc_decode_options_v1_default(&out))
	})
	return CCSDSCUCDecodeOptions{
		HasImplicitPField: bool(out.has_implicit_p_field),
		ImplicitPField:    ccsdsCUCPFieldFromC(out.implicit_p_field),
		HasAgencyEpoch:    bool(out.has_agency_epoch),
		AgencyScale:       uint32(out.agency_scale),
		AgencyEpochMJD:    int32(out.agency_epoch_mjd),
	}, err
}

func CCSDSCUCPFieldFromBytes(data []byte) (CCSDSCUCPField, int, error) {
	var ptr *C.uint8_t
	if len(data) > 0 {
		ptr = (*C.uint8_t)(unsafe.Pointer(&data[0]))
	}
	var out C.SidereonCcsdsCucPField
	var consumed C.size_t
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_ccsds_cuc_p_field_from_bytes(ptr, C.size_t(len(data)), &out, &consumed))
	})
	runtime.KeepAlive(data)
	if err != nil {
		return CCSDSCUCPField{}, 0, err
	}
	n, err := sizeTToInt(consumed, "CCSDS CUC P-field length")
	return ccsdsCUCPFieldFromC(out), n, err
}

func CCSDSCUCPFieldToBytes(pField CCSDSCUCPField) ([]byte, error) {
	c := ccsdsCUCPFieldToC(pField)
	return copyNativeBytes("CCSDS CUC P-field bytes", func(out *C.uint8_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_ccsds_cuc_p_field_to_bytes(&c, out, length, written, required)
	})
}

func DecodeCCSDSCUC(data []byte, options *CCSDSCUCDecodeOptions) (CCSDSCUCTime, error) {
	var ptr *C.uint8_t
	if len(data) > 0 {
		ptr = (*C.uint8_t)(unsafe.Pointer(&data[0]))
	}
	var optC C.SidereonCcsdsCucDecodeOptionsV1
	var optPtr *C.SidereonCcsdsCucDecodeOptionsV1
	if options != nil {
		optC = C.SidereonCcsdsCucDecodeOptionsV1{
			abi_version:          C.SIDEREON_CCSDS_CUC_DECODE_OPTIONS_V1_ABI,
			has_implicit_p_field: C.bool(options.HasImplicitPField),
			implicit_p_field:     ccsdsCUCPFieldToC(options.ImplicitPField),
			has_agency_epoch:     C.bool(options.HasAgencyEpoch),
			agency_scale:         C.uint32_t(options.AgencyScale),
			agency_epoch_mjd:     C.int32_t(options.AgencyEpochMJD),
		}
		optPtr = &optC
	}
	var out C.SidereonCcsdsCucTime
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_ccsds_cuc_decode(ptr, C.size_t(len(data)), optPtr, &out))
	})
	runtime.KeepAlive(data)
	return ccsdsCUCTimeFromC(out), err
}

func EncodeCCSDSCUC(value CCSDSCUCTime, includePField bool) ([]byte, error) {
	c := ccsdsCUCTimeToC(value)
	return copyNativeBytes("CCSDS CUC bytes", func(out *C.uint8_t, length C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_ccsds_cuc_encode(&c, C.bool(includePField), out, length, written, required)
	})
}

func InstantFromCCSDSCUC(value CCSDSCUCTime) (NativeClockEpoch, error) {
	c := ccsdsCUCTimeToC(value)
	var out C.SidereonClockEpoch
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_from_ccsds_cuc(&c, &out))
	})
	return clockEpochFromC(out), err
}

func InstantToCCSDSCUC(instant NativeClockEpoch, epoch CCSDSCUCEpoch, coarseOctets, fineOctets uint8) (CCSDSCUCTime, error) {
	epochC := clockEpochToC(instant)
	var out C.SidereonCcsdsCucTime
	err := callStatus(func() uint32 {
		return uint32(C.sidereon_instant_to_ccsds_cuc(&epochC, ccsdsCUCEpochToC(epoch), C.uint8_t(coarseOctets), C.uint8_t(fineOctets), &out))
	})
	return ccsdsCUCTimeFromC(out), err
}
