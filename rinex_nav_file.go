package sidereon

import (
	"sidereon.dev/go/v4/internal/native"
)

// RINEXNavFile is a whole navigation file of RINEX 2, 3 or 4: its header, and its records
// and frames in the order of the file, also those that are kept as text. It is read with
// ParseRINEXNavFile or made with NewRINEXNavFile, changed, and written with Encode.
//
// Several goroutines can use a file; a call that changes it runs alone. Close releases
// it.
type RINEXNavFile struct {
	_      noCopy
	handle *native.RINEXNavFile
}

// ParseRINEXNavFile reads a navigation file. A block that does not read does not end the
// call: it is an entry whose Item is RINEXNavItemMalformed, and Departures lists what was
// read through. Only a file without a version record or without the end of its header is
// refused.
func ParseRINEXNavFile(data []byte) (*RINEXNavFile, error) {
	return publicNavFile(native.ParseRINEXNavFile(data))
}

// NewRINEXNavFile makes a navigation file without entries: file type N, mixed satellite
// system, lines that end in a line feed. The version is stated as its number and the two
// digits after the point, 4 and 2 for 4.02.
func NewRINEXNavFile(versionMajor, versionMinor uint8) (*RINEXNavFile, error) {
	return publicNavFile(native.NewRINEXNavFile(versionMajor, versionMinor))
}

func publicNavFile(handle *native.RINEXNavFile, err error) (*RINEXNavFile, error) {
	if err != nil {
		return nil, publicError(err)
	}
	return &RINEXNavFile{handle: handle}, nil
}

// native returns the handle; a nil handle gives ErrClosed in each call.
func (f *RINEXNavFile) native() *native.RINEXNavFile {
	if f == nil {
		return nil
	}
	return f.handle
}

// Close releases the file.
func (f *RINEXNavFile) Close() error { return publicError(f.native().Close()) }

// RINEXNavLeapSeconds is the record LEAP SECONDS of a navigation header.
type RINEXNavLeapSeconds struct {
	// Current is the number of leap seconds now.
	Current int64
	// HasDeltaFuture says that DeltaFuture, the leap seconds after the next or last change,
	// is stated.
	HasDeltaFuture bool
	DeltaFuture    int64
	// HasWeek says that Week, the week of the change, is stated.
	HasWeek bool
	Week    int64
	// HasDay says that Day, the day of the week of the change, is stated.
	HasDay bool
	Day    int64
	// TimeSystem is the time system, as GPS or BDT; empty where the record states none.
	TimeSystem string
}

// RINEXNavHeader holds the values of the header of a navigation file. The other records
// have methods of their own: Program, Comments, OtherHeaderRecords, IonosphereRows and
// TimeSystemCorrections.
type RINEXNavHeader struct {
	// VersionMajor is 2 to 4, and VersionMinor the two digits after the point: 4 for 3.04.
	VersionMajor, VersionMinor uint8
	// FileType is N, or G, H, J and L of RINEX 2.
	FileType rune
	// SatelliteSystem is the letter of the system, as M for a mixed file; 0 where the header
	// states none.
	SatelliteSystem rune
	// HasLeapSeconds says that the header has the record of LeapSeconds.
	HasLeapSeconds bool
	LeapSeconds    RINEXNavLeapSeconds
	// Ionosphere holds the coefficients of the header records. A set of zeros is present
	// here. The header has no set of the BeiDou global model.
	Ionosphere IONOCorrections
	// CRLF says that the lines end in a carriage return and a line feed.
	CRLF bool
	// FinalNewline says that the last line ends with a line end.
	FinalNewline bool
}

// Header returns the values of the header.
func (f *RINEXNavFile) Header() (RINEXNavHeader, error) {
	header, err := f.native().Header()
	if err != nil {
		return RINEXNavHeader{}, publicError(err)
	}
	return RINEXNavHeader{
		VersionMajor: header.VersionMajor, VersionMinor: header.VersionMinor, FileType: rune(header.FileType), SatelliteSystem: rune(header.SatelliteSystem),
		HasLeapSeconds: header.HasLeapSeconds, LeapSeconds: RINEXNavLeapSeconds(header.LeapSeconds), Ionosphere: IONOCorrections(header.Ionosphere),
		CRLF: header.CRLF, FinalNewline: header.FinalNewline,
	}, nil
}

// SetHeader sets the values of the header. Take them from Header and change some; the
// comments and the other records stay.
//
// The ionosphere records are written from Ionosphere when it differs from what the records
// state, and their times of transmission and satellites are lost then; SetIonosphereRows
// sets the records themselves. A value that the version has no room for is refused, and the
// file stays as it is. The entries are written in the new version, and Encode refuses one
// that it cannot hold.
func (f *RINEXNavFile) SetHeader(header RINEXNavHeader) error {
	header = stated(header)
	if header.FileType < 0 || header.SatelliteSystem < 0 {
		return refusedArgument("the file type and the satellite system of a navigation header are letters")
	}
	return publicError(f.native().SetHeader(native.RINEXNavHeader{
		VersionMajor: header.VersionMajor, VersionMinor: header.VersionMinor, FileType: uint32(header.FileType), SatelliteSystem: uint32(header.SatelliteSystem),
		HasLeapSeconds: header.HasLeapSeconds, LeapSeconds: native.RINEXNavLeapSeconds(header.LeapSeconds), Ionosphere: native.NativeIonoCorrections(header.Ionosphere),
		CRLF: header.CRLF, FinalNewline: header.FinalNewline,
	}))
}

// RINEXNavProgram is the record PGM / RUN BY / DATE of a navigation header. Each text has
// at most 20 characters.
type RINEXNavProgram struct{ Program, RunBy, Date string }

// Program returns the record PGM / RUN BY / DATE, or nil when the header has none.
func (f *RINEXNavFile) Program() (*RINEXNavProgram, error) {
	program, present, err := f.native().Program()
	if err != nil || !present {
		return nil, publicError(err)
	}
	return (*RINEXNavProgram)(&program), nil
}

// SetProgram sets the record PGM / RUN BY / DATE. Nil takes it out.
func (f *RINEXNavFile) SetProgram(program *RINEXNavProgram) error {
	return publicError(f.native().SetProgram((*native.RINEXNavProgram)(program)))
}

func (f *RINEXNavFile) headerTexts(kind uint32) ([]string, error) {
	texts, err := f.native().HeaderTexts(kind)
	return texts, publicError(err)
}

// Comments returns the comments of the header in order.
func (f *RINEXNavFile) Comments() ([]string, error) {
	return f.headerTexts(native.RINEXNavHeaderCommentsValue)
}

// SetComments sets the comments of the header in the place of those it has. Each has at
// most 60 characters. Nil takes them all out, and an empty list is refused.
func (f *RINEXNavFile) SetComments(comments []string) error {
	return publicError(f.native().SetHeaderTexts(native.RINEXNavHeaderCommentsValue, comments))
}

// OtherHeaderRecords returns the whole lines of the header records that have no field of
// their own, such as DOI, and of those whose values do not read, in order.
func (f *RINEXNavFile) OtherHeaderRecords() ([]string, error) {
	return f.headerTexts(native.RINEXNavHeaderOtherRecordsValue)
}

// SetOtherHeaderRecords sets the records of OtherHeaderRecords in the place of those the
// header has. Each is a whole line with its label from column 61; a record that the header
// has a field of its own for is refused. Nil takes them all out, and an empty list is
// refused.
func (f *RINEXNavFile) SetOtherHeaderRecords(lines []string) error {
	return publicError(f.native().SetHeaderTexts(native.RINEXNavHeaderOtherRecordsValue, lines))
}

// HeaderLines returns the lines of the header as read; none for a file made in code.
func (f *RINEXNavFile) HeaderLines() ([]string, error) {
	return f.headerTexts(native.RINEXNavHeaderLinesValue)
}

// RINEXNavIonosphereRow is one ionosphere record of a navigation header.
type RINEXNavIonosphereRow struct {
	// Label is GPSA, GPSB, GAL, QZSA, QZSB, BDSA, BDSB, IRNA or IRNB. The RINEX 2 records ION
	// ALPHA and ION BETA are GPSA and GPSB.
	Label string
	// HasValue says for each of Values, the coefficients, whether it is stated.
	HasValue [4]bool
	Values   [4]float64
	// TimeMark is the letter of the time of transmission, as A; 0 where there is none.
	TimeMark rune
	// SatelliteID is the satellite that sent the coefficients; empty where there is none.
	SatelliteID string
}

// IonosphereRows returns the ionosphere records of the header in order, with every
// repeated label.
func (f *RINEXNavFile) IonosphereRows() ([]RINEXNavIonosphereRow, error) {
	values, err := f.native().IonosphereRows()
	if err != nil {
		return nil, publicError(err)
	}
	rows := make([]RINEXNavIonosphereRow, len(values))
	for i, value := range values {
		rows[i] = RINEXNavIonosphereRow{Label: value.Label, HasValue: value.HasValue, Values: value.Values, TimeMark: rune(value.TimeMark), SatelliteID: value.Satellite}
	}
	return rows, nil
}

// SetIonosphereRows sets the ionosphere records of the header in the place of those it
// has, and with them the sets of Header; a later row of a label takes the place of an
// earlier one. A row without a coefficient that its set needs, and one that the record or
// the version of the file cannot hold, is refused with its number from 1, and the file
// stays as it is. Nil takes them all out, and an empty list is refused.
func (f *RINEXNavFile) SetIonosphereRows(rows []RINEXNavIonosphereRow) error {
	var values []native.RINEXNavIonosphereRow
	if rows != nil {
		values = make([]native.RINEXNavIonosphereRow, len(rows))
	}
	for i, row := range rows {
		if row.TimeMark < 0 {
			return refusedArgument("the time mark of an ionosphere record is a letter")
		}
		stateValues(row.HasValue[:], row.Values[:])
		values[i] = native.RINEXNavIonosphereRow{Label: row.Label, HasValue: row.HasValue, Values: row.Values, TimeMark: uint32(row.TimeMark), Satellite: row.SatelliteID}
	}
	return publicError(f.native().SetIonosphereRows(values))
}

// stateValues marks every value that is not zero as stated.
func stateValues(has []bool, values []float64) {
	for i, value := range values {
		has[i] = has[i] || value != 0
	}
}

// RINEXNavTimeSystemCorrection is one time system correction of a navigation header.
type RINEXNavTimeSystemCorrection struct {
	// Code is the type, as GPUT or GAGP. The RINEX 2 record DELTA-UTC is GPUT.
	Code string
	// A0S is the offset in seconds.
	A0S float64
	// HasA1SPerS says that A1SPerS, the drift in seconds per second, is stated.
	HasA1SPerS bool
	A1SPerS    float64
	// HasReferenceTimeS says that ReferenceTimeS, in seconds of the week, is stated.
	HasReferenceTimeS bool
	ReferenceTimeS    float64
	// HasReferenceWeek says that ReferenceWeek is stated.
	HasReferenceWeek bool
	ReferenceWeek    float64
	// Source is the source, as G10 or EGNOS, and UTCID the UTC identifier; each is empty
	// where there is none.
	Source, UTCID string
}

// TimeSystemCorrections returns the time system corrections of the header in order.
func (f *RINEXNavFile) TimeSystemCorrections() ([]RINEXNavTimeSystemCorrection, error) {
	values, err := f.native().TimeSystemCorrections()
	if err != nil {
		return nil, publicError(err)
	}
	rows := make([]RINEXNavTimeSystemCorrection, len(values))
	for i, value := range values {
		rows[i] = RINEXNavTimeSystemCorrection(value)
	}
	return rows, nil
}

// SetTimeSystemCorrections sets the time system corrections of the header in the place of
// those it has. Nil takes them all out, and an empty list is refused.
func (f *RINEXNavFile) SetTimeSystemCorrections(corrections []RINEXNavTimeSystemCorrection) error {
	var values []native.RINEXNavTimeSystemCorrection
	if corrections != nil {
		values = make([]native.RINEXNavTimeSystemCorrection, len(corrections))
	}
	for i, correction := range corrections {
		values[i] = native.RINEXNavTimeSystemCorrection(stated(correction))
	}
	return publicError(f.native().SetTimeSystemCorrections(values))
}

// RINEXNavEntryKind says what a block of a navigation file is.
type RINEXNavEntryKind uint32

const (
	// RINEXNavEntryKindEphemeris is a navigation record.
	RINEXNavEntryKindEphemeris RINEXNavEntryKind = RINEXNavEntryKind(native.RINEXNavEntryKindEphemerisValue)
	// RINEXNavEntryKindSystemTimeOffset is a system time offset frame of RINEX 4.
	RINEXNavEntryKindSystemTimeOffset RINEXNavEntryKind = RINEXNavEntryKind(native.RINEXNavEntryKindSystemTimeOffsetValue)
	// RINEXNavEntryKindEarthOrientation is an Earth orientation frame of RINEX 4.
	RINEXNavEntryKindEarthOrientation RINEXNavEntryKind = RINEXNavEntryKind(native.RINEXNavEntryKindEarthOrientationValue)
	// RINEXNavEntryKindIonosphere is an ionosphere frame of RINEX 4.
	RINEXNavEntryKindIonosphere RINEXNavEntryKind = RINEXNavEntryKind(native.RINEXNavEntryKindIonosphereValue)
	// RINEXNavEntryKindStray marks lines that belong to no record or frame.
	RINEXNavEntryKindStray RINEXNavEntryKind = RINEXNavEntryKind(native.RINEXNavEntryKindStrayValue)
)

// RINEXNavItem says what an entry of a navigation file holds.
type RINEXNavItem uint32

const (
	// RINEXNavItemBroadcastRecord is a BroadcastRecord.
	RINEXNavItemBroadcastRecord RINEXNavItem = RINEXNavItem(native.RINEXNavItemBroadcastRecordValue)
	// RINEXNavItemGLONASSRecord is a GLONASSRecord.
	RINEXNavItemGLONASSRecord RINEXNavItem = RINEXNavItem(native.RINEXNavItemGlonassRecordValue)
	// RINEXNavItemSBASRecord is an SBASRecord.
	RINEXNavItemSBASRecord RINEXNavItem = RINEXNavItem(native.RINEXNavItemSBASRecordValue)
	// RINEXNavItemModernRecord is a ModernBroadcastRecord, BeiDou CNAV or NavIC L1.
	RINEXNavItemModernRecord RINEXNavItem = RINEXNavItem(native.RINEXNavItemModernRecordValue)
	// RINEXNavItemSystemTimeOffset is a RINEXNavSystemTimeOffset.
	RINEXNavItemSystemTimeOffset RINEXNavItem = RINEXNavItem(native.RINEXNavItemSystemTimeOffsetValue)
	// RINEXNavItemEarthOrientation is a RINEXNavEarthOrientation.
	RINEXNavItemEarthOrientation RINEXNavItem = RINEXNavItem(native.RINEXNavItemEarthOrientationValue)
	// RINEXNavItemIonosphereFrame is a RINEXNavIonosphereFrame.
	RINEXNavItemIonosphereFrame RINEXNavItem = RINEXNavItem(native.RINEXNavItemIonosphereFrameValue)
	// RINEXNavItemNotDecoded is a message of the format that is kept as text only.
	RINEXNavItemNotDecoded RINEXNavItem = RINEXNavItem(native.RINEXNavItemNotDecodedValue)
	// RINEXNavItemMalformed is a block that does not read, kept as text.
	RINEXNavItemMalformed RINEXNavItem = RINEXNavItem(native.RINEXNavItemMalformedValue)
	// RINEXNavItemStray marks lines that belong to no record, kept as text.
	RINEXNavItemStray RINEXNavItem = RINEXNavItem(native.RINEXNavItemStrayValue)
	// RINEXNavItemNavICNeQuick is a RINEXNavNavICNeQuick.
	RINEXNavItemNavICNeQuick RINEXNavItem = RINEXNavItem(native.RINEXNavItemNavICNeQuickValue)
)

// RINEXNavValue is what an entry of a navigation file states. It is one of
// BroadcastRecord, GLONASSRecord, SBASRecord, ModernBroadcastRecord,
// RINEXNavSystemTimeOffset, RINEXNavEarthOrientation, RINEXNavIonosphereFrame and
// RINEXNavNavICNeQuick.
type RINEXNavValue interface {
	appendTo(file *native.RINEXNavFile) error
}

func (r BroadcastRecord) appendTo(file *native.RINEXNavFile) error {
	return file.AppendBroadcastRecord(broadcastRecordToNative(r))
}

func (r GLONASSRecord) appendTo(file *native.RINEXNavFile) error {
	return file.AppendGlonassRecord(nativeGLONASSRecord(r))
}

func (r SBASRecord) appendTo(file *native.RINEXNavFile) error {
	return file.AppendSBASRecord(nativeSBASRecord(r))
}

func (r ModernBroadcastRecord) appendTo(file *native.RINEXNavFile) error {
	return file.AppendModernRecord(nativeModernRecord(r))
}

// RINEXNavSystemTimeOffset is a system time offset frame of RINEX 4.
type RINEXNavSystemTimeOffset struct {
	// SatelliteID is the satellite that sent the parameters, empty where the marker of the
	// frame states the system alone, and MessageToken the message of the frame, as LNAV.
	SatelliteID, MessageToken string
	// System is the satellite system of the marker. A frame to be written takes it from
	// SatelliteID where that is stated, and is refused if System is another system then
	// and not left at zero.
	System GNSSSystem
	// ReferenceEpoch is the reference epoch of the polynomial.
	ReferenceEpoch NavEpoch
	// OffsetCode is the type, as GPUT. SBASID is the SBAS identifier and UTCID the UTC
	// identifier, as UTC(USNO); each is empty where there is none.
	OffsetCode, SBASID, UTCID string
	// TransmissionTimeSOW is the transmission time as written, seconds of the week.
	// RINEXNavFrameTransmissionTimes tells a stated time from a known one.
	TransmissionTimeSOW float64
	// A0S is the offset in seconds.
	A0S float64
	// HasA1SPerS says that A1SPerS, the drift in seconds per second, is stated.
	HasA1SPerS bool
	A1SPerS    float64
	// HasA2SPerS2 says that A2SPerS2, the change of the drift in seconds per second squared,
	// is stated.
	HasA2SPerS2 bool
	A2SPerS2    float64
}

func (r RINEXNavSystemTimeOffset) appendTo(file *native.RINEXNavFile) error {
	r = stated(r)
	system, err := frameSystem(r.SatelliteID, r.System)
	if err != nil {
		return err
	}
	return file.AppendSystemTimeOffset(native.RINEXNavSystemTimeOffset{
		Satellite: r.SatelliteID, System: system, MessageToken: r.MessageToken, ReferenceEpoch: native.NativeNavEpoch(r.ReferenceEpoch), OffsetCode: r.OffsetCode, SBASID: r.SBASID, UTCID: r.UTCID,
		TransmissionTimeSOW: r.TransmissionTimeSOW, A0S: r.A0S, HasA1SPerS: r.HasA1SPerS, A1SPerS: r.A1SPerS, HasA2SPerS2: r.HasA2SPerS2, A2SPerS2: r.A2SPerS2,
	})
}

// RINEXNavEarthOrientation is an Earth orientation frame of RINEX 4. Each quantity has a
// value, its rate per day and its change of the rate per day squared.
type RINEXNavEarthOrientation struct {
	// SatelliteID is the satellite that sent the parameters, empty where the marker of the
	// frame states the system alone, and MessageToken the message of the frame, as CNVX.
	SatelliteID, MessageToken string
	// System is the satellite system of the marker. A frame to be written takes it from
	// SatelliteID where that is stated, and is refused if System is another system then
	// and not left at zero.
	System GNSSSystem
	// ReferenceEpoch is the reference epoch.
	ReferenceEpoch NavEpoch
	// HasXP says for each of XPArcsec, the pole x in arcseconds, whether it is stated.
	HasXP    [3]bool
	XPArcsec [3]float64
	// HasYP says for each of YPArcsec, the pole y in arcseconds, whether it is stated.
	HasYP    [3]bool
	YPArcsec [3]float64
	// HasDUT1 says for each of DUT1S, UT1 minus UTC in seconds, whether it is stated.
	HasDUT1 [3]bool
	DUT1S   [3]float64
	// TransmissionTimeSOW is the transmission time as written, seconds of the week.
	TransmissionTimeSOW float64
}

func (r RINEXNavEarthOrientation) appendTo(file *native.RINEXNavFile) error {
	stateValues(r.HasXP[:], r.XPArcsec[:])
	stateValues(r.HasYP[:], r.YPArcsec[:])
	stateValues(r.HasDUT1[:], r.DUT1S[:])
	system, err := frameSystem(r.SatelliteID, r.System)
	if err != nil {
		return err
	}
	return file.AppendEarthOrientation(native.RINEXNavEarthOrientation{
		Satellite: r.SatelliteID, System: system, MessageToken: r.MessageToken, ReferenceEpoch: native.NativeNavEpoch(r.ReferenceEpoch),
		HasXP: r.HasXP, XPArcsec: r.XPArcsec, HasYP: r.HasYP, YPArcsec: r.YPArcsec, HasDUT1: r.HasDUT1, DUT1S: r.DUT1S, TransmissionTimeSOW: r.TransmissionTimeSOW,
	})
}

// RINEXNavIonosphereModel is the model of an ionosphere frame.
type RINEXNavIonosphereModel uint32

const (
	// RINEXNavIonosphereKlobuchar has four alpha, four beta, and the region code of QZSS where
	// the frame states it as a value. In the message L1NV of NavIC it has the issue of data,
	// two that are blank, four alpha, four beta, and the least and the greatest longitude and
	// the least and the greatest latitude of the area of the set in degrees.
	RINEXNavIonosphereKlobuchar RINEXNavIonosphereModel = RINEXNavIonosphereModel(native.RINEXNavIonosphereKlobucharValue)
	// RINEXNavIonosphereNeQuickG has ai0, ai1, ai2, and the disturbance flags where they are
	// stated.
	RINEXNavIonosphereNeQuickG RINEXNavIonosphereModel = RINEXNavIonosphereModel(native.RINEXNavIonosphereNeQuickGValue)
	// RINEXNavIonosphereBDGIM has alpha1 to alpha9 of the BeiDou global ionosphere model.
	RINEXNavIonosphereBDGIM RINEXNavIonosphereModel = RINEXNavIonosphereModel(native.RINEXNavIonosphereBDGIMValue)
)

// RINEXNavIonosphereFrame is an ionosphere frame of RINEX 4. The satellite and the message
// must be those that carry the model: Klobuchar in LNAV and CNVX of GPS and QZSS, D1D2 of
// BeiDou and LNAV and L1NV of NavIC, NeQuick-G in IFNV of Galileo, and the BeiDou global
// model in CNVX of BeiDou.
type RINEXNavIonosphereFrame struct {
	// SatelliteID is the satellite that sent the coefficients, empty where the marker of the
	// frame states the system alone, and MessageToken the message of the frame, as LNAV,
	// D1D2, IFNV, CNVX or L1NV.
	SatelliteID, MessageToken string
	// System is the satellite system of the marker. A frame to be written takes it from
	// SatelliteID where that is stated, and is refused if System is another system then
	// and not left at zero.
	System GNSSSystem
	// TransmissionEpoch is the transmission epoch in the time scale of the system.
	TransmissionEpoch NavEpoch
	// Model says what Values are, in which order.
	Model RINEXNavIonosphereModel
	// HasValue says for each of Values whether it is stated.
	HasValue [15]bool
	Values   [15]float64
	// HasRegionCode says that RegionCode, the area that a Klobuchar set of QZSS is for, is
	// stated: 0 for the wide area and 1 for the area around Japan. Up to RINEX 4.01 it is
	// the ninth of Values, and a frame without it is for the wide area. From RINEX 4.02 it
	// is the subtype WIDE or JAPN of the marker, and a frame without it, as every LNAV
	// frame is, states no area.
	HasRegionCode bool
	RegionCode    float64
}

func (r RINEXNavIonosphereFrame) appendTo(file *native.RINEXNavFile) error {
	stateValues(r.HasValue[:], r.Values[:])
	system, err := frameSystem(r.SatelliteID, r.System)
	if err != nil {
		return err
	}
	return file.AppendIonosphereFrame(native.RINEXNavIonosphereFrame{
		Satellite: r.SatelliteID, System: system, MessageToken: r.MessageToken, TransmissionEpoch: native.NativeNavEpoch(r.TransmissionEpoch), Model: uint32(r.Model), HasValue: r.HasValue, Values: r.Values,
		HasRegionCode: r.HasRegionCode || r.RegionCode != 0, RegionCode: r.RegionCode,
	})
}

// frameSystem returns the system of a frame: that of its satellite where one is stated.
func frameSystem(satellite string, system GNSSSystem) (uint32, error) {
	if satellite == "" {
		return uint32(system), nil
	}
	of := system
	switch satellite[0] {
	case 'G':
		of = GNSSSystemGPS
	case 'R':
		of = GNSSSystemGLONASS
	case 'E':
		of = GNSSSystemGalileo
	case 'C':
		of = GNSSSystemBeiDou
	case 'J':
		of = GNSSSystemQZSS
	case 'I':
		of = GNSSSystemNavIC
	case 'S':
		of = GNSSSystemSBAS
	}
	if system != 0 && system != of {
		return 0, refusedArgument("the System of the frame is not that of its satellite " + satellite)
	}
	return uint32(of), nil
}

// RINEXNavNavICNeQuick is a NavIC NeQuick-N ionosphere frame, the subtype NEQN of the
// message L1NV. No solve uses its model.
type RINEXNavNavICNeQuick struct {
	// SatelliteID is the satellite that sent the parameters; empty where the marker of the
	// frame states the system alone.
	SatelliteID string
	// TransmissionEpoch is the transmission epoch in NavIC time.
	TransmissionEpoch NavEpoch
	// HasIssueOfData says that IssueOfData is stated.
	HasIssueOfData bool
	IssueOfData    float64
	// Regions holds the three regions in the order of the frame.
	Regions [3]RINEXNavNeQuickRegion
}

// RINEXNavNeQuickRegion is one region of a RINEXNavNavICNeQuick.
type RINEXNavNeQuickRegion struct {
	// Coefficients holds a0 in sfu, a1 in sfu per degree and a2 in sfu per degree squared of
	// the effective ionisation level a0 + a1 m + a2 m^2 at the modified dip latitude m in
	// degrees.
	Coefficients [3]float64
	// HasDisturbanceFlag says that DisturbanceFlag is stated. A flag of 0 warns of a large
	// error of the coefficients.
	HasDisturbanceFlag bool
	DisturbanceFlag    float64
	// LongitudeDeg holds the least and the greatest longitude of the region, and ModipDeg
	// the least and the greatest modified dip latitude, degrees.
	LongitudeDeg, ModipDeg [2]float64
}

func (r RINEXNavNavICNeQuick) appendTo(file *native.RINEXNavFile) error {
	frame := native.RINEXNavNavICNeQuick{Satellite: r.SatelliteID, TransmissionEpoch: native.NativeNavEpoch(r.TransmissionEpoch), HasIssueOfData: r.HasIssueOfData || r.IssueOfData != 0, IssueOfData: r.IssueOfData}
	for i, region := range r.Regions {
		region.HasDisturbanceFlag = region.HasDisturbanceFlag || region.DisturbanceFlag != 0
		frame.Regions[i] = native.RINEXNavNeQuickRegion(region)
	}
	return file.AppendNavICNeQuick(frame)
}

// RINEXNavIonosphereArea is what an ionosphere frame of the NavIC message L1NV states
// beside its coefficients.
type RINEXNavIonosphereArea struct {
	// HasIssueOfData says that the frame states IssueOfData.
	HasIssueOfData bool
	IssueOfData    float64
	// HasArea says that the frame states all limits of Area, which the set is for.
	HasArea bool
	Area    KlobucharArea
}

// IonosphereArea returns the issue of data and the area of the ionosphere frame at a place
// of the file, from 0. Only a Klobuchar frame of the NavIC message L1NV has them; both are
// absent for the other ionosphere frames, and an entry of another kind is refused.
func (f *RINEXNavFile) IonosphereArea(index int) (RINEXNavIonosphereArea, error) {
	area, err := f.native().IonosphereArea(index)
	if err != nil {
		return RINEXNavIonosphereArea{}, publicError(err)
	}
	return RINEXNavIonosphereArea{HasIssueOfData: area.HasIssueOfData, IssueOfData: area.IssueOfData, HasArea: area.HasArea, Area: KlobucharArea(area.Area)}, nil
}

// RINEXNavEntry is one entry of a navigation file: a record, a frame, or a block that is
// kept as text.
type RINEXNavEntry struct {
	// Line is the line of the file, from 1; 0 for an entry made in code.
	Line int
	// Kind says what the block is, and Item what the entry holds.
	Kind RINEXNavEntryKind
	Item RINEXNavItem
	// SatelliteID is the satellite as written, or the letter of the system alone where the
	// marker of a system frame states no satellite; empty for lines that belong to no record.
	SatelliteID string
	// HasSystem says that System, the system of the satellite, is known.
	HasSystem bool
	System    GNSSSystem
	// MessageToken is the message of a system frame of RINEX 4 or of a block kept as text;
	// empty for the other entries, whose record states its message itself.
	MessageToken string
	// Lines holds the lines as read, each with a line feed at its end; empty for an entry
	// made in code.
	Lines string
	// ErrorKind and Error say why a block does not read when Item is RINEXNavItemMalformed.
	ErrorKind NavParseErrorKind
	Error     string
	// DepartureCount is the number of departures from the format in the entry.
	// RINEXNavFile.Departures lists those of the file.
	DepartureCount int
	// Value is the record or frame; nil for a block that is kept as text.
	Value RINEXNavValue
}

func publicNavEntry(entry native.RINEXNavEntry) RINEXNavEntry {
	out := RINEXNavEntry{
		Line: entry.Line, Kind: RINEXNavEntryKind(entry.Kind), Item: RINEXNavItem(entry.Item), SatelliteID: entry.Satellite, HasSystem: entry.HasSystem, System: GNSSSystem(entry.System),
		MessageToken: entry.MessageToken, Lines: entry.Lines, ErrorKind: NavParseErrorKind(entry.ErrorKind), Error: entry.Error, DepartureCount: entry.DepartureCount,
	}
	switch out.Item {
	case RINEXNavItemBroadcastRecord:
		out.Value = broadcastRecordFromNative(entry.Broadcast)
	case RINEXNavItemGLONASSRecord:
		out.Value = glonassRecordFromNative(entry.Glonass)
	case RINEXNavItemSBASRecord:
		out.Value = publicSBASRecord(entry.SBAS)
	case RINEXNavItemModernRecord:
		out.Value = publicModernRecord(entry.Modern)
	case RINEXNavItemSystemTimeOffset:
		frame := entry.SystemTimeOffset
		out.Value = RINEXNavSystemTimeOffset{
			SatelliteID: frame.Satellite, System: GNSSSystem(frame.System), MessageToken: frame.MessageToken, ReferenceEpoch: NavEpoch(frame.ReferenceEpoch), OffsetCode: frame.OffsetCode, SBASID: frame.SBASID, UTCID: frame.UTCID,
			TransmissionTimeSOW: frame.TransmissionTimeSOW, A0S: frame.A0S, HasA1SPerS: frame.HasA1SPerS, A1SPerS: frame.A1SPerS, HasA2SPerS2: frame.HasA2SPerS2, A2SPerS2: frame.A2SPerS2,
		}
	case RINEXNavItemEarthOrientation:
		frame := entry.EarthOrientation
		out.Value = RINEXNavEarthOrientation{
			SatelliteID: frame.Satellite, System: GNSSSystem(frame.System), MessageToken: frame.MessageToken, ReferenceEpoch: NavEpoch(frame.ReferenceEpoch),
			HasXP: frame.HasXP, XPArcsec: frame.XPArcsec, HasYP: frame.HasYP, YPArcsec: frame.YPArcsec, HasDUT1: frame.HasDUT1, DUT1S: frame.DUT1S, TransmissionTimeSOW: frame.TransmissionTimeSOW,
		}
	case RINEXNavItemIonosphereFrame:
		frame := entry.Ionosphere
		out.Value = RINEXNavIonosphereFrame{
			SatelliteID: frame.Satellite, System: GNSSSystem(frame.System), MessageToken: frame.MessageToken, TransmissionEpoch: NavEpoch(frame.TransmissionEpoch), Model: RINEXNavIonosphereModel(frame.Model), HasValue: frame.HasValue, Values: frame.Values,
			HasRegionCode: frame.HasRegionCode, RegionCode: frame.RegionCode,
		}
	case RINEXNavItemNavICNeQuick:
		frame := entry.NavICNeQuick
		value := RINEXNavNavICNeQuick{SatelliteID: frame.Satellite, TransmissionEpoch: NavEpoch(frame.TransmissionEpoch), HasIssueOfData: frame.HasIssueOfData, IssueOfData: frame.IssueOfData}
		for i, region := range frame.Regions {
			value.Regions[i] = RINEXNavNeQuickRegion(region)
		}
		out.Value = value
	}
	return out
}

// EntryCount returns the number of entries of the file.
func (f *RINEXNavFile) EntryCount() (int, error) {
	count, err := f.native().EntryCount()
	return count, publicError(err)
}

// Entry returns the entry at a place of the file, from 0.
func (f *RINEXNavFile) Entry(index int) (RINEXNavEntry, error) {
	entry, err := f.native().Entry(index)
	if err != nil {
		return RINEXNavEntry{}, publicError(err)
	}
	return publicNavEntry(entry), nil
}

// Entries returns all entries in the order of the file.
func (f *RINEXNavFile) Entries() ([]RINEXNavEntry, error) {
	rows, err := f.native().Entries()
	if err != nil {
		return nil, publicError(err)
	}
	entries := make([]RINEXNavEntry, len(rows))
	for i, row := range rows {
		entries[i] = publicNavEntry(row)
	}
	return entries, nil
}

// Append adds a record or a frame at the end of the file. The version of the file must
// have it: system frames, BeiDou CNAV, NavIC L1, and CNAV and CNAV-2 of GPS and QZSS need
// RINEX 4.
//
// A field that states a value which the version of the file has no place for, or would
// state differently, is refused with the name of the field, and nothing is added: the
// health flags of a GLONASS record before RINEX 3.05, or a clock epoch with a fraction of a
// second. Clear the field to write the record without it. Coefficients are rounded to the
// digits of their column.
func (f *RINEXNavFile) Append(value RINEXNavValue) error {
	if value == nil {
		return refusedArgument("Append needs a record or a frame")
	}
	return publicError(value.appendTo(f.native()))
}

// AppendCopy adds a copy of an entry of a file, which can be the file itself, with its
// text. This is how a block that is kept as text gets into a file: read the text with
// ParseRINEXNavFile and copy its entry. The version of the file must hold it.
func (f *RINEXNavFile) AppendCopy(source *RINEXNavFile, index int) error {
	return publicError(f.native().AppendCopy(source.native(), index))
}

// RemoveEntry takes the entry at a place out of the file. The entries after it move one
// place forward.
func (f *RINEXNavFile) RemoveEntry(index int) error {
	return publicError(f.native().RemoveEntry(index))
}

// Departures returns the departures from the format that the reader read through, those of
// the header first.
func (f *RINEXNavFile) Departures() ([]NavDeparture, error) {
	rows, err := f.native().Departures()
	if err != nil {
		return nil, publicError(err)
	}
	return publicNavDepartures(rows), nil
}

// Encode writes the file as text. The header and every entry that were read and not
// changed come back byte for byte; the others are formatted from their values. An entry
// that the version of the file cannot hold is refused.
func (f *RINEXNavFile) Encode() ([]byte, error) {
	text, err := f.native().Encode()
	return text, publicError(err)
}
