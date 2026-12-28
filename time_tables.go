package sidereon

import (
	"time"

	"sidereon.dev/go/v4/internal/native"
)

// LeapSecondEntry is TAI minus UTC from the start of a UTC date on.
type LeapSecondEntry struct {
	// MJDUTC is the Modified Julian Date.
	MJDUTC int32
	// TAIMinusUTCS is TAI minus UTC in seconds.
	TAIMinusUTCS float64
}

// UT1Entry is UT1 minus UTC at the start of a UTC date.
type UT1Entry struct {
	// MJDUTC is the Modified Julian Date.
	MJDUTC int32
	// UT1MinusUTCS is UT1 minus UTC in seconds.
	UT1MinusUTCS float64
}

// TimeTables is a table of leap seconds and one of UT1, which take the place of the
// built-in ones. Methods may run concurrently. Close is idempotent. The value must not
// be copied after first use.
type TimeTables struct {
	_      noCopy
	native *native.TimeTables
}

// NewTimeTables makes tables from entries in the order of their dates. A nil list takes
// the built-in table.
func NewTimeTables(leapSeconds []LeapSecondEntry, ut1 []UT1Entry) (*TimeTables, error) {
	if err := refuseEmpty("leapSeconds", leapSeconds); err != nil {
		return nil, err
	}
	if err := refuseEmpty("ut1", ut1); err != nil {
		return nil, err
	}
	return publicTimeTables(native.NewTimeTables(
		orbitMap(leapSeconds, func(entry LeapSecondEntry) native.LeapSecondEntry { return native.LeapSecondEntry(entry) }),
		orbitMap(ut1, func(entry UT1Entry) native.UT1Entry { return native.UT1Entry(entry) }),
	))
}

func publicTimeTables(tables *native.TimeTables, err error) (*TimeTables, error) {
	if err != nil {
		return nil, publicError(err)
	}
	return &TimeTables{native: tables}, nil
}

// TimeTables makes tables from this C04 or finals file and a file of leap seconds. A nil
// leapFile takes the built-in leap seconds, and nil options take the defaults.
func (f *EOPFile) TimeTables(leapFile *EOPFile, options *EOPConversionOptions) (*TimeTables, error) {
	file, leap, conversion, err := nativeEOPInput(f, leapFile, options)
	if err != nil {
		return nil, err
	}
	return publicTimeTables(file.TimeTables(leap, conversion))
}

// nativeEOPInput checks what every conversion of a file takes.
func nativeEOPInput(file, leapFile *EOPFile, options *EOPConversionOptions) (*native.EOPFile, *native.EOPFile, *native.EOPConversionOptions, error) {
	if file == nil || file.native == nil || (leapFile != nil && leapFile.native == nil) {
		return nil, nil, nil, ErrClosed
	}
	var leap *native.EOPFile
	if leapFile != nil {
		leap = leapFile.native
	}
	conversion, err := nativeEOPConversionOptions(options)
	return file.native, leap, conversion, err
}

// nativeOptionalTables gives nil for the built-in tables.
func nativeOptionalTables(tables *TimeTables) (*native.TimeTables, error) {
	if tables == nil {
		return nil, nil
	}
	if tables.native == nil {
		return nil, ErrClosed
	}
	return tables.native, nil
}

// Close releases the tables and is idempotent. Providers and time scales that were made
// with them stay valid.
func (tables *TimeTables) Close() error {
	if tables == nil || tables.native == nil {
		return nil
	}
	return publicError(tables.native.Close())
}

func (tables *TimeTables) handle() *native.TimeTables {
	if tables == nil {
		return nil
	}
	return tables.native
}

// LeapSecondInfo describes the table of leap seconds, as LeapSecondTableInfo the
// built-in one.
func (tables *TimeTables) LeapSecondInfo() (LeapSecondTableMetadata, error) {
	value, err := tables.handle().LeapSecondInfo()
	return LeapSecondTableMetadata(value), publicError(err)
}

// UT1Coverage describes the table of UT1, as UT1CoverageInfo the built-in one.
func (tables *TimeTables) UT1Coverage() (UT1CoverageMetadata, error) {
	value, err := tables.handle().UT1Coverage()
	return UT1CoverageMetadata(value), publicError(err)
}

// LeapSeconds returns the entries of the table of leap seconds.
func (tables *TimeTables) LeapSeconds() ([]LeapSecondEntry, error) {
	values, err := tables.handle().LeapSeconds()
	return orbitMap(values, func(entry native.LeapSecondEntry) LeapSecondEntry { return LeapSecondEntry(entry) }), publicError(err)
}

func publicUT1Entry(entry native.UT1Entry) UT1Entry { return UT1Entry(entry) }

// UT1Entries returns the entries of the table of UT1.
func (tables *TimeTables) UT1Entries() ([]UT1Entry, error) {
	values, err := tables.handle().UT1Entries()
	return orbitMap(values, publicUT1Entry), publicError(err)
}

// TimeScalesFromScaleWithTables returns the time scales of a civil date and time in the
// stated scale. Nil tables are the built-in ones. An instant outside the table of UT1 is
// refused with StatusUT1OutsideCoverage; with permissiveUT1 it takes the long-term UT1,
// and the reason tells so.
func TimeScalesFromScaleWithTables(scale TimeScale, civil CivilDateTime, tables *TimeTables, permissiveUT1 bool) (TimeScales, UT1DegradeReason, error) {
	handle, err := nativeOptionalTables(tables)
	if err != nil {
		return TimeScales{}, UT1NotDegraded, err
	}
	value, reason, err := native.TimeScalesFromScaleWithTables(uint32(scale), native.CivilDateTime(civil), handle, permissiveUT1)
	return publicTimeScales(value), UT1DegradeReason(reason), publicError(err)
}

// TimeScalesFromInstantWithTables is TimeScalesFromScaleWithTables for an instant.
func TimeScalesFromInstantWithTables(instant ClockEpoch, tables *TimeTables, permissiveUT1 bool) (TimeScales, UT1DegradeReason, error) {
	handle, err := nativeOptionalTables(tables)
	if err != nil {
		return TimeScales{}, UT1NotDegraded, err
	}
	value, reason, err := native.TimeScalesFromInstantWithTables(nativeClockEpoch(instant), handle, permissiveUT1)
	return publicTimeScales(value), UT1DegradeReason(reason), publicError(err)
}

// TimeScalesFromTimeWithTables is TimeScalesFromScaleWithTables for a Go time.
func TimeScalesFromTimeWithTables(value time.Time, tables *TimeTables, permissiveUT1 bool) (TimeScales, UT1DegradeReason, error) {
	handle, err := nativeOptionalTables(tables)
	if err != nil {
		return TimeScales{}, UT1NotDegraded, err
	}
	scales, reason, err := native.TimeScalesFromUTCUnixTimeWithTables(value.Unix(), uint32(value.Nanosecond()), handle, permissiveUT1)
	return publicTimeScales(scales), UT1DegradeReason(reason), publicError(err)
}

// CoordinateTimes has the coordinate times of an instant.
type CoordinateTimes struct {
	// JDTCG is the Julian date in TCG.
	JDTCG float64
	// TCGFraction is the TCG day fraction from JDWhole of the time scales on.
	TCGFraction float64
	// JDTCB is the Julian date in TCB.
	JDTCB float64
	// TCBFraction is the TCB day fraction from JDWhole of the time scales on.
	TCBFraction float64
}

// CoordinateTimes returns TCG and TCB of the time scales.
func (scales TimeScales) CoordinateTimes() (CoordinateTimes, error) {
	value, err := native.TimeScalesCoordinateTimes(nativeTimeScales(scales))
	return CoordinateTimes(value), publicError(err)
}

// TCGFromTTJulianDate converts a Julian date in TT to TCG.
func TCGFromTTJulianDate(jdTT float64) (float64, error) {
	value, err := native.TCGFromTTJulianDate(jdTT)
	return value, publicError(err)
}

// TTFromTCGJulianDate converts a Julian date in TCG to TT.
func TTFromTCGJulianDate(jdTCG float64) (float64, error) {
	value, err := native.TTFromTCGJulianDate(jdTCG)
	return value, publicError(err)
}

// TCBFromTDBJulianDate converts a Julian date in TDB to TCB.
func TCBFromTDBJulianDate(jdTDB float64) (float64, error) {
	value, err := native.TCBFromTDBJulianDate(jdTDB)
	return value, publicError(err)
}

// TDBFromTCBJulianDate converts a Julian date in TCB to TDB.
func TDBFromTCBJulianDate(jdTCB float64) (float64, error) {
	value, err := native.TDBFromTCBJulianDate(jdTCB)
	return value, publicError(err)
}

// WithUT1Validity runs a computation at time scales with a stated rule for a UT1 from
// outside the table. The functions of the frames refuse time scales whose UT1Degraded is
// set. With permissiveUT1 compute gets a copy that they accept, and the reason tells what
// the scales were. Without it such scales are refused and compute is not called. compute
// runs once, during the call; its error is returned as it is.
//
// The call holds no handle while the function runs: the function may use every handle, also
// from a goroutine that it starts.
func WithUT1Validity(scales TimeScales, permissiveUT1 bool, compute func(TimeScales) error) (UT1DegradeReason, error) {
	if compute == nil {
		return UT1NotDegraded, refusedArgument("compute must be a function")
	}
	reason, err := native.WithUT1Validity(nativeTimeScales(scales), permissiveUT1, func(value native.TimeScales) error {
		return compute(publicTimeScales(value))
	})
	return UT1DegradeReason(reason), publicError(err)
}

// LabelStatesTime reports whether the label of an epoch and a count of seconds since
// J2000 state one instant, within 0.1 ms. labelJ2000S is the label counted in its own
// time scale, as CivilToJ2000Seconds counts it. timeJ2000S counts in scale; the label may
// be that instant in GPS time, UTC, BeiDou time or TAI. With a nil scale timeJ2000S can
// be in any of these or in GLONASS time. Precise point positions refuse an epoch for
// which the answer is false.
func LabelStatesTime(labelJ2000S, timeJ2000S float64, scale *TimeScale) (bool, error) {
	var code uint32
	if scale != nil {
		code = uint32(*scale)
	}
	value, err := native.LabelStatesTime(labelJ2000S, timeJ2000S, scale != nil, code)
	return value, publicError(err)
}
