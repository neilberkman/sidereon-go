package sidereon

import (
	"runtime"

	"sidereon.dev/go/v4/internal/native"
)

const (
	// BeiDouSPPSignalB1CData selects the BeiDou B1C data component (B-CNAV1 delays).
	BeiDouSPPSignalB1CData BeiDouSPPSignal = BeiDouSPPSignal(native.BeiDouSPPSignalB1CDataValue)
	// BeiDouSPPSignalB1CPilot selects the BeiDou B1C pilot component (B-CNAV1 delays).
	BeiDouSPPSignalB1CPilot BeiDouSPPSignal = BeiDouSPPSignal(native.BeiDouSPPSignalB1CPilotValue)
	// BeiDouSPPSignalB2AData selects the BeiDou B2a data component (B-CNAV1 or B-CNAV2 delays).
	BeiDouSPPSignalB2AData BeiDouSPPSignal = BeiDouSPPSignal(native.BeiDouSPPSignalB2ADataValue)
	// BeiDouSPPSignalB2APilot selects the BeiDou B2a pilot component (B-CNAV1 or B-CNAV2 delays).
	BeiDouSPPSignalB2APilot BeiDouSPPSignal = BeiDouSPPSignal(native.BeiDouSPPSignalB2APilotValue)
	// BeiDouSPPSignalB2BI selects the BeiDou B2b I component (B-CNAV3 delays).
	BeiDouSPPSignalB2BI BeiDouSPPSignal = BeiDouSPPSignal(native.BeiDouSPPSignalB2BIValue)
)

const (
	// NavMessagePreferLegacy is the SetNavMessagePreference value that selects
	// legacy records first and CNAV-family records only as fallback (the default).
	NavMessagePreferLegacy uint32 = native.NavMessagePreferLegacyValue
	// NavMessagePreferModern is the SetNavMessagePreference value that selects
	// CNAV-family records first and legacy records as fallback.
	NavMessagePreferModern uint32 = native.NavMessagePreferModernValue
)

// ModernNavMessage identifies a RINEX 4 BeiDou civilian or NavIC L1 ephemeris message.
type ModernNavMessage uint32

const (
	// ModernNavMessageBeiDouCNAV1 is BeiDou B-CNAV1 on B1C (CNV1).
	ModernNavMessageBeiDouCNAV1 ModernNavMessage = ModernNavMessage(native.ModernNavMessageBeiDouCNAV1Value)
	// ModernNavMessageBeiDouCNAV2 is BeiDou B-CNAV2 on B2a (CNV2).
	ModernNavMessageBeiDouCNAV2 ModernNavMessage = ModernNavMessage(native.ModernNavMessageBeiDouCNAV2Value)
	// ModernNavMessageBeiDouCNAV3 is BeiDou B-CNAV3 on B2b (CNV3).
	ModernNavMessageBeiDouCNAV3 ModernNavMessage = ModernNavMessage(native.ModernNavMessageBeiDouCNAV3Value)
	// ModernNavMessageNavICL1 is NavIC L1 SPS (L1NV).
	ModernNavMessageNavICL1 ModernNavMessage = ModernNavMessage(native.ModernNavMessageNavICL1Value)
)

// BeiDouSatelliteType is the broadcast BeiDou orbit type.
type BeiDouSatelliteType uint8

const (
	// BeiDouSatelliteTypeGEO is a geostationary satellite.
	BeiDouSatelliteTypeGEO BeiDouSatelliteType = BeiDouSatelliteType(native.BeiDouSatelliteTypeGEOValue)
	// BeiDouSatelliteTypeIGSO is an inclined geosynchronous satellite.
	BeiDouSatelliteTypeIGSO BeiDouSatelliteType = BeiDouSatelliteType(native.BeiDouSatelliteTypeIGSOValue)
	// BeiDouSatelliteTypeMEO is a medium Earth orbit satellite.
	BeiDouSatelliteTypeMEO BeiDouSatelliteType = BeiDouSatelliteType(native.BeiDouSatelliteTypeMEOValue)
)

// ModernNavParametersKind selects which message-specific fields a ModernBroadcastRecord carries.
type ModernNavParametersKind uint32

const (
	// ModernNavParametersBeiDou selects the BeiDou fields; the NavIC fields must stay empty.
	ModernNavParametersBeiDou ModernNavParametersKind = ModernNavParametersKind(native.ModernNavParametersBeiDouValue)
	// ModernNavParametersNavIC selects the NavIC fields; the BeiDou fields must stay empty.
	ModernNavParametersNavIC ModernNavParametersKind = ModernNavParametersKind(native.ModernNavParametersNavICValue)
)

// NavEpoch is a calendar date and time as written in a RINEX navigation record body.
type NavEpoch struct {
	// Year is the four-digit year.
	Year int32
	// Month is the month in 1 through 12.
	Month uint8
	// Day is the day of month in 1 through 31.
	Day uint8
	// Hour is the hour in 0 through 23.
	Hour uint8
	// Minute is the minute in 0 through 59.
	Minute uint8
	// Second is the second in [0, 60).
	Second float64
}

// BeiDouCNAVFields holds the fields specific to BeiDou CNAV-1/2/3 ephemerides.
// Each Has flag distinguishes an absent value from a present zero.
type BeiDouCNAVFields struct {
	// HasSatelliteType reports whether SatelliteType is present.
	HasSatelliteType bool
	// SatelliteType is the broadcast orbit type.
	SatelliteType BeiDouSatelliteType
	// HasTopSOW reports whether TopSOW is present.
	HasTopSOW bool
	// TopSOW is the prediction reference time in seconds of BDT week.
	TopSOW float64
	// HasSISAI reports, per element in the order OE, OCB, OC1, OC2, whether SISAI is present.
	HasSISAI [4]bool
	// SISAI holds the SIS accuracy indices in the order OE, OCB, OC1, OC2.
	SISAI [4]int8
	// HasSISMAI reports whether SISMAI is present.
	HasSISMAI bool
	// SISMAI is the signal-in-space monitoring accuracy index (-1 when RINEX 4 marks it unavailable).
	SISMAI int8
	// HasIntegrity reports whether Integrity is present.
	HasIntegrity bool
	// Integrity is the DIF/SIF/AIF integrity word, with B2a in the high three bits for CNV2.
	Integrity uint8
	// HasISCB1CDS reports whether ISCB1CDS is present.
	HasISCB1CDS bool
	// ISCB1CDS is the B1C data-to-pilot inter-signal correction in seconds.
	ISCB1CDS float64
	// HasISCB2ADS reports whether ISCB2ADS is present.
	HasISCB2ADS bool
	// ISCB2ADS is the B2a data-to-pilot inter-signal correction in seconds.
	ISCB2ADS float64
	// HasTGDB1CPS reports whether TGDB1CPS is present.
	HasTGDB1CPS bool
	// TGDB1CPS is the B1C pilot group delay relative to B3I in seconds.
	TGDB1CPS float64
	// HasTGDB2APS reports whether TGDB2APS is present.
	HasTGDB2APS bool
	// TGDB2APS is the B2a pilot group delay relative to B3I in seconds.
	TGDB2APS float64
	// HasTGDB2BIS reports whether TGDB2BIS is present.
	HasTGDB2BIS bool
	// TGDB2BIS is the B2b I group delay relative to B3I in seconds.
	TGDB2BIS float64
	// HasIODE reports whether IODE is present.
	HasIODE bool
	// IODE is the ephemeris issue carried by CNV1 and CNV2.
	IODE uint8
	// HasIODC reports whether IODC is present.
	HasIODC bool
	// IODC is the clock issue carried by CNV1 and CNV2.
	IODC uint16
}

// NavICL1Fields holds the fields specific to NavIC L1 ephemerides (RINEX 4.02 Table A31).
// Each Has flag distinguishes an absent value from a present zero.
type NavICL1Fields struct {
	// HasIODEC reports whether IODEC is present.
	HasIODEC bool
	// IODEC is the combined ephemeris and clock issue.
	IODEC uint8
	// HasURAI reports whether URAI is present.
	HasURAI bool
	// URAI is the user range accuracy index.
	URAI int8
	// HasRSF reports whether RSF is present.
	HasRSF bool
	// RSF is the reference signal flag: 0 for L1 pilot, 1 for S.
	RSF uint8
	// HasTGDL1PL5S reports whether TGDL1PL5S is present.
	HasTGDL1PL5S bool
	// TGDL1PL5S is the L1 pilot to L5 group delay for RSF 0 in seconds.
	TGDL1PL5S float64
	// HasTGDSL5S reports whether TGDSL5S is present.
	HasTGDSL5S bool
	// TGDSL5S is the S to L5 group delay for RSF 1 in seconds.
	TGDSL5S float64
	// HasISCSL1PS reports whether ISCSL1PS is present.
	HasISCSL1PS bool
	// ISCSL1PS is the inter-signal correction for S when RSF is 0, in seconds.
	ISCSL1PS float64
	// HasISCL1DL1PS reports whether ISCL1DL1PS is present.
	HasISCL1DL1PS bool
	// ISCL1DL1PS is the inter-signal correction for L1 data when RSF is 0, in seconds.
	ISCL1DL1PS float64
	// HasISCL1PSS reports whether ISCL1PSS is present.
	HasISCL1PSS bool
	// ISCL1PSS is the inter-signal correction for L1 pilot when RSF is 1, in seconds.
	ISCL1PSS float64
	// HasISCL1DSS reports whether ISCL1DSS is present.
	HasISCL1DSS bool
	// ISCL1DSS is the inter-signal correction for L1 data when RSF is 1, in seconds.
	ISCL1DSS float64
}

// ModernBroadcastRecord is one BeiDou CNAV-1/2/3 or NavIC L1 ephemeris and clock record.
// The engine refuses fields of the inactive ParametersKind and any record that breaks its invariants.
type ModernBroadcastRecord struct {
	// SatelliteID is the transmitting satellite token, for example "C19" or "I10".
	SatelliteID string
	// Message is the navigation message of the record.
	Message ModernNavMessage
	// ClockEpoch is the clock reference epoch as written in the first body line.
	ClockEpoch NavEpoch
	// Toc is the clock reference time, in BDT for BeiDou and on the GPST axis for NavIC.
	Toc GNSSWeekTow
	// Toe is the orbit reference time.
	Toe GNSSWeekTow
	// Elements holds the common Keplerian elements.
	Elements KeplerianElements
	// Clock is the clock polynomial in seconds and powers of seconds.
	Clock ClockPolynomial
	// HasADotMPerS reports whether ADotMPerS is present.
	HasADotMPerS bool
	// ADotMPerS is the rate of semi-major axis change in metres per second.
	ADotMPerS float64
	// HasDeltaNDotRadPerS2 reports whether DeltaNDotRadPerS2 is present.
	HasDeltaNDotRadPerS2 bool
	// DeltaNDotRadPerS2 is the rate of mean motion difference in radians per second squared.
	DeltaNDotRadPerS2 float64
	// HasHealth reports whether Health is present.
	HasHealth bool
	// Health is the native health word; 0 means healthy for both systems.
	Health uint8
	// HasStatedTransmissionTimeSOW reports whether StatedTransmissionTimeSOW is present.
	HasStatedTransmissionTimeSOW bool
	// StatedTransmissionTimeSOW is the transmission time in seconds of the week of the clock epoch, as written.
	StatedTransmissionTimeSOW float64
	// ParametersKind selects whether BeiDou or NavIC carries the message-specific fields.
	ParametersKind ModernNavParametersKind
	// BeiDou holds the BeiDou fields when ParametersKind is ModernNavParametersBeiDou.
	BeiDou BeiDouCNAVFields
	// NavIC holds the NavIC fields when ParametersKind is ModernNavParametersNavIC.
	NavIC NavICL1Fields
}

// ModernBroadcastEvaluation is the Earth-fixed orbit, code-independent clock, and velocity of a modern record.
type ModernBroadcastEvaluation struct {
	// State holds the orbit evaluation and the code-independent clock offset.
	State SatelliteState
	// VelocityMPerS is the Earth-fixed velocity in metres per second.
	VelocityMPerS [3]float64
}

func nativeModernRecord(r ModernBroadcastRecord) native.NativeModernBroadcastRecord {
	r = stated(r)
	return native.NativeModernBroadcastRecord{
		SatelliteID: r.SatelliteID, Message: uint32(r.Message),
		ClockEpoch:   native.NativeNavEpoch(r.ClockEpoch),
		Toc:          native.NativeGnssWeekTow{System: uint32(r.Toc.System), Week: r.Toc.Week, TOWSeconds: r.Toc.TOWSeconds},
		Toe:          native.NativeGnssWeekTow{System: uint32(r.Toe.System), Week: r.Toe.Week, TOWSeconds: r.Toe.TOWSeconds},
		Elements:     nativeBroadcastElements(r.Elements),
		Clock:        native.NativeClockPolynomial{AF0: r.Clock.AF0, AF1: r.Clock.AF1, AF2: r.Clock.AF2, TocSOW: r.Clock.TocSOW},
		HasADotMPerS: r.HasADotMPerS, ADotMPerS: r.ADotMPerS,
		HasDeltaNDotRadPerS2: r.HasDeltaNDotRadPerS2, DeltaNDotRadPerS2: r.DeltaNDotRadPerS2,
		HasHealth: r.HasHealth, Health: r.Health,
		HasStatedTransmissionTimeSOW: r.HasStatedTransmissionTimeSOW, StatedTransmissionTimeSOW: r.StatedTransmissionTimeSOW,
		ParametersKind: uint32(r.ParametersKind),
		BeiDou:         nativeBeiDouCNAVFields(r.BeiDou),
		NavIC:          native.NativeNavICL1Fields(r.NavIC),
	}
}

func nativeBeiDouCNAVFields(f BeiDouCNAVFields) native.NativeBeiDouCNAVFields {
	return native.NativeBeiDouCNAVFields{
		HasSatelliteType: f.HasSatelliteType, SatelliteType: uint8(f.SatelliteType),
		HasTopSOW: f.HasTopSOW, TopSOW: f.TopSOW, HasSISAI: f.HasSISAI, SISAI: f.SISAI,
		HasSISMAI: f.HasSISMAI, SISMAI: f.SISMAI, HasIntegrity: f.HasIntegrity, Integrity: f.Integrity,
		HasISCB1CDS: f.HasISCB1CDS, ISCB1CDS: f.ISCB1CDS, HasISCB2ADS: f.HasISCB2ADS, ISCB2ADS: f.ISCB2ADS,
		HasTGDB1CPS: f.HasTGDB1CPS, TGDB1CPS: f.TGDB1CPS, HasTGDB2APS: f.HasTGDB2APS, TGDB2APS: f.TGDB2APS,
		HasTGDB2BIS: f.HasTGDB2BIS, TGDB2BIS: f.TGDB2BIS, HasIODE: f.HasIODE, IODE: f.IODE, HasIODC: f.HasIODC, IODC: f.IODC,
	}
}

func publicBeiDouCNAVFields(f native.NativeBeiDouCNAVFields) BeiDouCNAVFields {
	return BeiDouCNAVFields{
		HasSatelliteType: f.HasSatelliteType, SatelliteType: BeiDouSatelliteType(f.SatelliteType),
		HasTopSOW: f.HasTopSOW, TopSOW: f.TopSOW, HasSISAI: f.HasSISAI, SISAI: f.SISAI,
		HasSISMAI: f.HasSISMAI, SISMAI: f.SISMAI, HasIntegrity: f.HasIntegrity, Integrity: f.Integrity,
		HasISCB1CDS: f.HasISCB1CDS, ISCB1CDS: f.ISCB1CDS, HasISCB2ADS: f.HasISCB2ADS, ISCB2ADS: f.ISCB2ADS,
		HasTGDB1CPS: f.HasTGDB1CPS, TGDB1CPS: f.TGDB1CPS, HasTGDB2APS: f.HasTGDB2APS, TGDB2APS: f.TGDB2APS,
		HasTGDB2BIS: f.HasTGDB2BIS, TGDB2BIS: f.TGDB2BIS, HasIODE: f.HasIODE, IODE: f.IODE, HasIODC: f.HasIODC, IODC: f.IODC,
	}
}

func publicModernRecord(r native.NativeModernBroadcastRecord) ModernBroadcastRecord {
	return ModernBroadcastRecord{
		SatelliteID: r.SatelliteID, Message: ModernNavMessage(r.Message),
		ClockEpoch:   NavEpoch(r.ClockEpoch),
		Toc:          GNSSWeekTow{System: TimeScale(r.Toc.System), Week: r.Toc.Week, TOWSeconds: r.Toc.TOWSeconds},
		Toe:          GNSSWeekTow{System: TimeScale(r.Toe.System), Week: r.Toe.Week, TOWSeconds: r.Toe.TOWSeconds},
		Elements:     KeplerianElements(r.Elements),
		Clock:        ClockPolynomial(r.Clock),
		HasADotMPerS: r.HasADotMPerS, ADotMPerS: r.ADotMPerS,
		HasDeltaNDotRadPerS2: r.HasDeltaNDotRadPerS2, DeltaNDotRadPerS2: r.DeltaNDotRadPerS2,
		HasHealth: r.HasHealth, Health: r.Health,
		HasStatedTransmissionTimeSOW: r.HasStatedTransmissionTimeSOW, StatedTransmissionTimeSOW: r.StatedTransmissionTimeSOW,
		ParametersKind: ModernNavParametersKind(r.ParametersKind),
		BeiDou:         publicBeiDouCNAVFields(r.BeiDou),
		NavIC:          NavICL1Fields(r.NavIC),
	}
}

func nativeModernRecords(records []ModernBroadcastRecord) []native.NativeModernBroadcastRecord {
	out := make([]native.NativeModernBroadcastRecord, len(records))
	for i, record := range records {
		out[i] = nativeModernRecord(record)
	}
	return out
}

func publicModernRecords(records []native.NativeModernBroadcastRecord) []ModernBroadcastRecord {
	out := make([]ModernBroadcastRecord, len(records))
	for i, record := range records {
		out[i] = publicModernRecord(record)
	}
	return out
}

// DefaultBeiDouCNAVFields returns empty BeiDou fields, as the engine's BeidouCnavFields::new builds them.
func DefaultBeiDouCNAVFields() (BeiDouCNAVFields, error) {
	v, err := native.DefaultBeiDouCNAVFields()
	return publicBeiDouCNAVFields(v), publicError(err)
}

// DefaultNavICL1Fields returns empty NavIC fields, as the engine's NavicL1Fields::new builds them.
func DefaultNavICL1Fields() (NavICL1Fields, error) {
	v, err := native.DefaultNavICL1Fields()
	return NavICL1Fields(v), publicError(err)
}

// ModernNavMessageFromRINEX recognizes a RINEX 4 EPH message token ("CNV1",
// "CNV2", "CNV3", or "L1NV") for a constellation; found is false for any other pair.
func ModernNavMessageFromRINEX(system GNSSSystem, token string) (message ModernNavMessage, found bool, err error) {
	v, found, err := native.ModernNavMessageFromRINEX(uint32(system), token)
	return ModernNavMessage(v), found, publicError(err)
}

// RINEXToken returns the RINEX 4 EPH message token of the message.
func (m ModernNavMessage) RINEXToken() (string, error) {
	v, err := native.ModernNavMessageRINEXToken(uint32(m))
	return v, publicError(err)
}

// BeiDouSatelliteTypeFromCode decodes a broadcast BeiDou SatType code (1 GEO, 2 IGSO, 3 MEO); found is false for any other code.
func BeiDouSatelliteTypeFromCode(code uint8) (satelliteType BeiDouSatelliteType, found bool, err error) {
	v, found, err := native.BeiDouSatelliteTypeFromCode(code)
	return BeiDouSatelliteType(v), found, publicError(err)
}

// ReferenceAxisM returns the ICD reference semi-major axis of the orbit type in metres.
func (t BeiDouSatelliteType) ReferenceAxisM() (float64, error) {
	v, err := native.BeiDouSatelliteTypeReferenceAxisM(uint8(t))
	return v, publicError(err)
}

// ModernBroadcastRecordFromRINEX parses one RINEX 4 CNV1, CNV2, CNV3, or L1NV
// ephemeris frame that starts with its "> EPH" marker.
func ModernBroadcastRecordFromRINEX(frame []byte) (ModernBroadcastRecord, error) {
	v, err := native.ModernBroadcastRecordFromRINEX(frame)
	if err != nil {
		return ModernBroadcastRecord{}, publicError(err)
	}
	return publicModernRecord(v), nil
}

// ParseRINEXNavModernRecords returns every BeiDou CNAV and NavIC L1 record of a RINEX 4 navigation file in file order.
func ParseRINEXNavModernRecords(data []byte) ([]ModernBroadcastRecord, error) {
	v, err := native.ParseRINEXNavModernRecords(data)
	if err != nil {
		return nil, publicError(err)
	}
	return publicModernRecords(v), nil
}

// EncodeRINEXNavV4Modern writes records as a complete RINEX 4.02 navigation file.
func EncodeRINEXNavV4Modern(records []ModernBroadcastRecord) ([]byte, error) {
	v, err := native.EncodeRINEXNavV4Modern(nativeModernRecords(records))
	if err != nil {
		return nil, publicError(err)
	}
	return v, nil
}

// Validate checks the record against every engine invariant and returns the typed engine error when one fails.
func (r ModernBroadcastRecord) Validate() error {
	return publicError(native.ModernBroadcastRecordValidate(nativeModernRecord(r)))
}

// ToRINEX writes the record as one RINEX 4 ephemeris frame.
func (r ModernBroadcastRecord) ToRINEX() ([]byte, error) {
	v, err := native.ModernBroadcastRecordToRINEX(nativeModernRecord(r))
	if err != nil {
		return nil, publicError(err)
	}
	return v, nil
}

// BeiDouCodeDelayS returns the code delay in seconds to subtract from the
// record's clock for signal. A record without a delay for the signal returns a
// RINEXNavError of kind "missing_broadcast_group_delay".
func (r ModernBroadcastRecord) BeiDouCodeDelayS(signal BeiDouSPPSignal) (float64, error) {
	v, err := native.ModernBroadcastRecordBeiDouCodeDelayS(nativeModernRecord(r), uint32(signal))
	return v, publicError(err)
}

// BeiDouIonosphereFreeDelayS returns the ionosphere-free code delay in seconds of a signal pair, referenced to the record's clock.
func (r ModernBroadcastRecord) BeiDouIonosphereFreeDelayS(first, second BeiDouSPPSignal) (float64, error) {
	v, err := native.ModernBroadcastRecordBeiDouIonosphereFreeDelayS(nativeModernRecord(r), uint32(first), uint32(second))
	return v, publicError(err)
}

// NavICL1CodeDelayS returns the NavIC L1 pilot (data false) or data (data true) clock correction in seconds.
func (r ModernBroadcastRecord) NavICL1CodeDelayS(data bool) (float64, error) {
	v, err := native.ModernBroadcastRecordNavICL1CodeDelayS(nativeModernRecord(r), data)
	return v, publicError(err)
}

// NavICL5CodeDelayS returns the NavIC L5 clock correction in seconds, converted from the reference signal.
func (r ModernBroadcastRecord) NavICL5CodeDelayS() (float64, error) {
	v, err := native.ModernBroadcastRecordNavICL5CodeDelayS(nativeModernRecord(r))
	return v, publicError(err)
}

// Issue returns the message's ephemeris issue (IODE or IODEC) when the message carries one and it is present.
func (r ModernBroadcastRecord) Issue() (issue uint8, present bool, err error) {
	issue, present, err = native.ModernBroadcastRecordIssue(nativeModernRecord(r))
	return issue, present, publicError(err)
}

// ValidityLimitS returns the ephemeris age limit in seconds from toe when the message defines one.
func (r ModernBroadcastRecord) ValidityLimitS() (limitS float64, present bool, err error) {
	limitS, present, err = native.ModernBroadcastRecordValidityLimitS(nativeModernRecord(r))
	return limitS, present, publicError(err)
}

// IsUsable reports whether the record can be selected for positioning.
func (r ModernBroadcastRecord) IsUsable() (bool, error) {
	v, err := native.ModernBroadcastRecordIsUsable(nativeModernRecord(r))
	return v, publicError(err)
}

// DeltaAM returns the semi-major axis difference from the ICD reference in metres when it applies.
func (r ModernBroadcastRecord) DeltaAM() (deltaAM float64, present bool, err error) {
	deltaAM, present, err = native.ModernBroadcastRecordDeltaAM(nativeModernRecord(r))
	return deltaAM, present, publicError(err)
}

// TransmissionTimeSOW returns the transmission time in seconds of week, absent when the record states the unknown value.
func (r ModernBroadcastRecord) TransmissionTimeSOW() (sow float64, present bool, err error) {
	sow, present, err = native.ModernBroadcastRecordTransmissionTimeSOW(nativeModernRecord(r))
	return sow, present, publicError(err)
}

// Evaluate returns the Earth-fixed orbit, code-independent clock, and velocity
// at toeOffsetS seconds from toe and tocOffsetS seconds from toc.
func (r ModernBroadcastRecord) Evaluate(toeOffsetS, tocOffsetS float64) (ModernBroadcastEvaluation, error) {
	v, err := native.ModernBroadcastRecordEvaluate(nativeModernRecord(r), toeOffsetS, tocOffsetS)
	if err != nil {
		return ModernBroadcastEvaluation{}, publicError(err)
	}
	return ModernBroadcastEvaluation{
		State:         SatelliteState{Orbit: publicOrbitState(v.State.Orbit), Clock: ClockOffset{ClockPolynomialS: v.State.Clock.ClockPolynomialS, RelativisticS: v.State.Clock.RelativisticS, GroupDelayS: v.State.Clock.GroupDelayS, TotalS: v.State.Clock.TotalS}},
		VelocityMPerS: v.VelocityMPerS,
	}, nil
}

// TryBeiDouCodeDelayM returns the legacy BeiDou D1/D2 code correction in metres.
// A code of a modern message, or an absent B1I or B2I TGD, returns a RINEXNavError
// of kind "missing_broadcast_group_delay".
func (d BroadcastGroupDelays) TryBeiDouCodeDelayM(signal BeiDouSPPSignal) (float64, error) {
	v, err := native.BroadcastGroupDelaysTryBeiDouCodeDelayM(nativeBroadcastGroupDelays(d), uint32(signal))
	return v, publicError(err)
}

func nativeBroadcastGroupDelays(d BroadcastGroupDelays) native.NativeBroadcastGroupDelays {
	d = stated(d)
	return native.NativeBroadcastGroupDelays(d)
}

// BroadcastEphemerisFromModernRecords builds a broadcast store from BeiDou CNAV and NavIC L1 records.
func BroadcastEphemerisFromModernRecords(records []ModernBroadcastRecord) (*BroadcastEphemeris, error) {
	handle, err := native.BroadcastEphemerisFromModernRecords(nativeModernRecords(records))
	if err != nil {
		return nil, publicError(err)
	}
	return &BroadcastEphemeris{handle: handle}, nil
}

// ExtendModernRecords validates every record and then appends them to the store.
// Source handles that share the prior store keep its contents.
func (b *BroadcastEphemeris) ExtendModernRecords(records []ModernBroadcastRecord) error {
	if b == nil || b.handle == nil {
		return ErrClosed
	}
	err := b.handle.ExtendModernRecords(nativeModernRecords(records))
	runtime.KeepAlive(b)
	return publicError(err)
}

// ModernRecordCount returns the number of BeiDou CNAV and NavIC L1 records in the store.
func (b *BroadcastEphemeris) ModernRecordCount() (int, error) {
	if b == nil || b.handle == nil {
		return 0, ErrClosed
	}
	v, err := b.handle.ModernRecordCount()
	runtime.KeepAlive(b)
	return v, publicError(err)
}

// ModernRecords returns the BeiDou CNAV and NavIC L1 records of the store.
func (b *BroadcastEphemeris) ModernRecords() ([]ModernBroadcastRecord, error) {
	if b == nil || b.handle == nil {
		return nil, ErrClosed
	}
	v, err := b.handle.ModernRecords()
	runtime.KeepAlive(b)
	if err != nil {
		return nil, publicError(err)
	}
	return publicModernRecords(v), nil
}

// SelectModernRecordAt returns the modern record the store selects for satellite
// at epochJ2000S, GPST seconds past J2000, honoring the message preference and the
// first BeiDou signal of SetOptions; present is false when the store selects none.
func (b *BroadcastEphemeris) SelectModernRecordAt(satellite string, epochJ2000S float64) (record ModernBroadcastRecord, present bool, err error) {
	if b == nil || b.handle == nil {
		return ModernBroadcastRecord{}, false, ErrClosed
	}
	v, present, err := b.handle.SelectModernRecordAt(satellite, epochJ2000S)
	runtime.KeepAlive(b)
	if err != nil || !present {
		return ModernBroadcastRecord{}, false, publicError(err)
	}
	return publicModernRecord(v), true, nil
}

// SelectModernByIssueAt returns the usable record of message and issue nearest
// to epochJ2000S, GPST seconds past J2000; present is false when none matches.
func (b *BroadcastEphemeris) SelectModernByIssueAt(satellite string, message ModernNavMessage, issue uint8, epochJ2000S float64) (record ModernBroadcastRecord, present bool, err error) {
	if b == nil || b.handle == nil {
		return ModernBroadcastRecord{}, false, ErrClosed
	}
	v, present, err := b.handle.SelectModernByIssueAt(satellite, uint32(message), issue, epochJ2000S)
	runtime.KeepAlive(b)
	if err != nil || !present {
		return ModernBroadcastRecord{}, false, publicError(err)
	}
	return publicModernRecord(v), true, nil
}
