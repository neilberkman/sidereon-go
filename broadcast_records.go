package sidereon

import "sidereon.dev/go/v4/internal/native"

// NavParseErrorKind says what does not read in a navigation file.
type NavParseErrorKind uint32

const (
	// NavParseErrorUnsupportedHeader is a missing or unsupported RINEX VERSION / TYPE record.
	NavParseErrorUnsupportedHeader NavParseErrorKind = NavParseErrorKind(native.NavParseErrorUnsupportedHeaderValue)
	// NavParseErrorMissingHeaderEnd is a missing END OF HEADER record.
	NavParseErrorMissingHeaderEnd NavParseErrorKind = NavParseErrorKind(native.NavParseErrorMissingHeaderEndValue)
	// NavParseErrorTruncatedRecord is a record with fewer lines than its message has.
	NavParseErrorTruncatedRecord NavParseErrorKind = NavParseErrorKind(native.NavParseErrorTruncatedRecordValue)
	// NavParseErrorBadField is a field of a record that does not read.
	NavParseErrorBadField NavParseErrorKind = NavParseErrorKind(native.NavParseErrorBadFieldValue)
	// NavParseErrorBadHeaderField is a value of a header record that does not read.
	NavParseErrorBadHeaderField NavParseErrorKind = NavParseErrorKind(native.NavParseErrorBadHeaderFieldValue)
	// NavParseErrorUnexpectedLine is a line that belongs to no record.
	NavParseErrorUnexpectedLine NavParseErrorKind = NavParseErrorKind(native.NavParseErrorUnexpectedLineValue)
	// NavParseErrorExtraRecordLines is a record with more lines than its message has.
	NavParseErrorExtraRecordLines NavParseErrorKind = NavParseErrorKind(native.NavParseErrorExtraRecordLinesValue)
)

// NavDeparture is a departure from the format of a navigation file that the reader
// read through.
type NavDeparture struct {
	// Line is the line of the file, from 1.
	Line int
	// SatelliteID is the satellite of the block; empty for a record of the header.
	SatelliteID string
	// Kind says what departs from the format, and Message describes it.
	Kind    NavParseErrorKind
	Message string
}

// SkippedNavRecord is a block of a navigation file that the reader left out.
type SkippedNavRecord struct {
	// Line is the line of the file, from 1.
	Line int
	// SatelliteID is the satellite of the block; empty for lines that belong to no record.
	SatelliteID string
	// Message says why the block does not read.
	Message string
}

func publicNavDepartures(rows []native.NavDeparture) []NavDeparture {
	out := make([]NavDeparture, len(rows))
	for i, row := range rows {
		out[i] = NavDeparture{Line: row.Line, SatelliteID: row.Satellite, Kind: NavParseErrorKind(row.Kind), Message: row.Message}
	}
	return out
}

// ReadReport returns the blocks of the navigation file that could not be read and are
// missing from the product, and the departures from the format that were read through,
// each in the order of the file.
func (b *BroadcastEphemeris) ReadReport() ([]SkippedNavRecord, []NavDeparture, error) {
	if b == nil || b.handle == nil {
		return nil, nil, ErrClosed
	}
	blocks, departures, err := b.handle.Report()
	if err != nil {
		return nil, nil, publicError(err)
	}
	skipped := make([]SkippedNavRecord, len(blocks))
	for i, block := range blocks {
		skipped[i] = SkippedNavRecord{Line: block.Line, SatelliteID: block.Satellite, Message: block.Message}
	}
	return skipped, publicNavDepartures(departures), nil
}

// SBASRecord is the navigation record of a geostationary SBAS satellite: a position,
// velocity and acceleration in the Earth-fixed frame, and a clock.
type SBASRecord struct {
	// SatelliteID is the satellite; S20 is PRN 120.
	SatelliteID string
	// Epoch is the reference epoch in GPS time.
	Epoch NavEpoch
	// AF0S is the clock bias in seconds and AF1SPerS its drift in seconds per second.
	AF0S, AF1SPerS float64
	// HasMessageFrameTimeS says that MessageFrameTimeS is stated: the transmission time in
	// seconds of the GPS week, as written. BroadcastEphemeris.TransmissionTimes tells a
	// stated time from a known one.
	HasMessageFrameTimeS bool
	MessageFrameTimeS    float64
	// PositionM, VelocityMPerS and AccelerationMPerS2 hold at the reference epoch.
	PositionM          [3]float64
	VelocityMPerS      [3]float64
	AccelerationMPerS2 [3]float64
	// Health is the health word; 0 is healthy.
	Health float64
	// HasURAM says that URAM, the accuracy in metres as written, is stated.
	HasURAM bool
	URAM    float64
	// HasIODN says that IODN, the issue of the navigation data, is stated.
	HasIODN bool
	IODN    float64
}

func nativeSBASRecord(record SBASRecord) native.NativeSbasRecord {
	record = stated(record)
	return native.NativeSbasRecord{
		SatelliteID: record.SatelliteID, Epoch: native.NativeNavEpoch(record.Epoch), AF0S: record.AF0S, AF1SPerS: record.AF1SPerS,
		HasMessageFrameTimeS: record.HasMessageFrameTimeS, MessageFrameTimeS: record.MessageFrameTimeS,
		PositionM: record.PositionM, VelocityMPerS: record.VelocityMPerS, AccelerationMPerS2: record.AccelerationMPerS2,
		Health: record.Health, HasURAM: record.HasURAM, URAM: record.URAM, HasIODN: record.HasIODN, IODN: record.IODN,
	}
}

func publicSBASRecord(record native.NativeSbasRecord) SBASRecord {
	return SBASRecord{
		SatelliteID: record.SatelliteID, Epoch: NavEpoch(record.Epoch), AF0S: record.AF0S, AF1SPerS: record.AF1SPerS,
		HasMessageFrameTimeS: record.HasMessageFrameTimeS, MessageFrameTimeS: record.MessageFrameTimeS,
		PositionM: record.PositionM, VelocityMPerS: record.VelocityMPerS, AccelerationMPerS2: record.AccelerationMPerS2,
		Health: record.Health, HasURAM: record.HasURAM, URAM: record.URAM, HasIODN: record.HasIODN, IODN: record.IODN,
	}
}

// StateAt returns the Earth-fixed position in metres and the clock bias in seconds that
// the record gives at an instant, GPS time in seconds past J2000. The record is evaluated
// at any distance from its reference epoch; a BroadcastEphemeris uses it only near that
// epoch.
func (r SBASRecord) StateAt(tJ2000S float64) ([3]float64, float64, error) {
	position, clock, err := native.SBASRecordPositionClock(nativeSBASRecord(r), tJ2000S)
	return position, clock, publicError(err)
}

// SBASRecords returns the SBAS records of the product.
func (b *BroadcastEphemeris) SBASRecords() ([]SBASRecord, error) {
	if b == nil || b.handle == nil {
		return nil, ErrClosed
	}
	rows, err := b.handle.SBASRecords()
	if err != nil {
		return nil, publicError(err)
	}
	records := make([]SBASRecord, len(rows))
	for i, row := range rows {
		records[i] = publicSBASRecord(row)
	}
	return records, nil
}

// GLONASSRecordValues follow from the fields of a GLONASSRecord.
type GLONASSRecordValues struct {
	// IsHealthy says that the record states a healthy satellite.
	IsHealthy bool
	// ToeGPSTJ2000S is the reference epoch in GPS time, seconds past J2000.
	ToeGPSTJ2000S float64
	// HasSingleFrequencyGroupDelayS says that SingleFrequencyGroupDelayS is known: the
	// group delay in seconds that a single-frequency pseudorange subtracts from the clock.
	HasSingleFrequencyGroupDelayS bool
	SingleFrequencyGroupDelayS    float64
	// HasL1L2GroupDelayS says that L1L2GroupDelayS, the difference of the group delays of
	// L1 and L2 in seconds, is known. A blank field and the value for an unknown delay
	// leave it out.
	HasL1L2GroupDelayS bool
	L1L2GroupDelayS    float64
	// HasMessageFrameTimeS says that MessageFrameTimeS is known, in seconds.
	HasMessageFrameTimeS bool
	MessageFrameTimeS    float64
	// HasStatusFlags says that StatusFlags, the status flags as bits, are stated.
	HasStatusFlags bool
	StatusFlags    uint32
	// HasHealthFlags says that HealthFlags, the health flags as bits, are stated.
	HasHealthFlags bool
	HealthFlags    uint32
}

func nativeGLONASSRecord(record GLONASSRecord) native.NativeGlonassRecord {
	record = stated(record)
	return native.NativeGlonassRecord{
		SatelliteID: record.SatelliteID, ToeUTCJ2000S: record.ToeUTCJ2000S, EpochUTCJ2000S: record.EpochUTCJ2000S,
		PositionM: record.PositionM, VelocityMPerS: record.VelocityMPerS, AccelerationMPerS2: record.AccelerationMPerS2,
		ClockBiasS: record.ClockBiasS, GammaN: record.GammaN, SVHealth: record.SVHealth,
		FrequencyChannel: record.FrequencyChannel, StatedFrequencyChannel: record.StatedFrequencyChannel,
		HasMessageFrameTime: record.HasMessageFrameTime, MessageFrameTimeS: record.MessageFrameTimeS,
		HasAgeDays: record.HasAgeDays, AgeDays: record.AgeDays, HasStatusFlags: record.HasStatusFlags, StatusFlags: record.StatusFlags,
		HasL1L2GroupDelayFieldS: record.HasL1L2GroupDelayFieldS, L1L2GroupDelayFieldS: record.L1L2GroupDelayFieldS,
		HasURAI: record.HasURAI, URAI: record.URAI, HasHealthFlags: record.HasHealthFlags, HealthFlags: record.HealthFlags,
	}
}

// Values returns what follows from the fields of the record: its health, its reference
// epoch in GPS time, its group delays and its flags as bits.
func (r GLONASSRecord) Values() (GLONASSRecordValues, error) {
	values, err := native.GlonassRecordValuesOf(nativeGLONASSRecord(r))
	return GLONASSRecordValues(values), publicError(err)
}

// ClockBiasAtS returns the clock bias in seconds at a time of the satellite clock, GPS
// time in seconds past J2000.
func (r GLONASSRecord) ClockBiasAtS(tJ2000S float64) (float64, error) {
	bias, err := native.GlonassRecordClockBiasS(nativeGLONASSRecord(r), tJ2000S)
	return bias, publicError(err)
}

// ForMessage returns the group delay in seconds that a single-frequency user of a
// message applies, and whether the delays have it: TGD of GPS, QZSS and NavIC LNAV, BGD
// E5b/E1 of Galileo I/NAV, BGD E5a/E1 of Galileo F/NAV, TGD1 of BeiDou, and TGD less the
// L1 C/A correction of a CNAV message. The message is that of the BroadcastRecord.
func (d BroadcastGroupDelays) ForMessage(system GNSSSystem, message uint32) (float64, bool, error) {
	delay, present, err := native.GroupDelayForMessage(nativeBroadcastGroupDelays(d), uint32(system), message)
	return delay, present, publicError(err)
}

// IsBeiDouGEO says whether a satellite is a BeiDou satellite in a geostationary orbit,
// whose broadcast orbit is evaluated in a rotated frame. It is false for a satellite of
// another system.
func IsBeiDouGEO(satelliteID string) (bool, error) {
	geostationary, err := native.IsBeiDouGEO(satelliteID)
	return geostationary, publicError(err)
}

// BroadcastSatelliteStateCNAV evaluates the orbit and clock of a GPS or QZSS CNAV message
// at one instant. aDotMPerS and deltaN0DotRadPerS2 are the rates of the semi-major axis
// and of the mean motion difference, as in BroadcastCNAV. tGDS is subtracted from the
// clock; 0 gives a clock without a group delay. BroadcastSatelliteState is the function
// for the other messages, and the only one for a geostationary BeiDou satellite: this one
// does not rotate the frame of its orbit.
func BroadcastSatelliteStateCNAV(elements KeplerianElements, aDotMPerS, deltaN0DotRadPerS2 float64, clock ClockPolynomial, constants ConstellationConstants, tSOWS, tGDS float64) (SatelliteState, error) {
	value, err := native.BroadcastSatelliteStateCNAV(nativeBroadcastElements(elements), aDotMPerS, deltaN0DotRadPerS2, native.NativeClockPolynomial(clock), native.NativeConstellationConstants(constants), tSOWS, tGDS)
	return publicSatelliteState(value), publicError(err)
}

func publicSatelliteState(value native.NativeSatelliteState) SatelliteState {
	return SatelliteState{Orbit: publicOrbitState(value.Orbit), Clock: ClockOffset(value.Clock)}
}

// IonosphereCorrectionsAt returns the ionosphere coefficients in effect at an instant,
// GPS time in seconds past J2000: those of the header, each set replaced by the RINEX 4
// ionosphere frame of its system that was transmitted latest at or before the instant.
// IonosphereCorrections takes the latest of all frames.
func (b *BroadcastEphemeris) IonosphereCorrectionsAt(tJ2000S float64) (IONOCorrections, error) {
	if b == nil || b.handle == nil {
		return IONOCorrections{}, ErrClosed
	}
	sets, err := b.handle.IonoCorrectionsAt(tJ2000S)
	return IONOCorrections(sets), publicError(err)
}

// SelectRecordAt returns the record that the product uses for a satellite at an instant,
// GPS time in seconds past J2000, and whether one holds then. There is none for GLONASS
// and SBAS, whose records have no Keplerian elements; SelectModernRecordAt selects BeiDou
// CNAV and NavIC L1 records.
func (b *BroadcastEphemeris) SelectRecordAt(satelliteID string, tJ2000S float64) (BroadcastRecord, bool, error) {
	if b == nil || b.handle == nil {
		return BroadcastRecord{}, false, ErrClosed
	}
	return selectedRecord(b.handle.SelectRecordAt(satelliteID, tJ2000S))
}

// SelectByIODEAt returns the GPS LNAV record with an issue of data ephemeris that holds
// at an instant, GPS time in seconds past J2000, and whether there is one.
func (b *BroadcastEphemeris) SelectByIODEAt(satelliteID string, iode uint8, tJ2000S float64) (BroadcastRecord, bool, error) {
	if b == nil || b.handle == nil {
		return BroadcastRecord{}, false, ErrClosed
	}
	return selectedRecord(b.handle.SelectByIODEAt(satelliteID, iode, tJ2000S))
}

func selectedRecord(record native.NativeBroadcastRecord, found bool, err error) (BroadcastRecord, bool, error) {
	if err != nil || !found {
		return BroadcastRecord{}, false, publicError(err)
	}
	return broadcastRecordFromNative(record), true, nil
}

// StateByIODEAt returns the Earth-fixed position in metres and the clock in seconds of a
// GPS satellite from the LNAV record with an issue of data ephemeris, at an instant in GPS
// time, seconds past J2000, and whether a record with the issue holds then. The clock
// leaves out the group delay, as ObservableState does.
func (b *BroadcastEphemeris) StateByIODEAt(satelliteID string, iode uint8, tJ2000S float64) ([3]float64, float64, bool, error) {
	if b == nil || b.handle == nil {
		return [3]float64{}, 0, false, ErrClosed
	}
	position, clock, found, err := b.handle.StateByIODEAt(satelliteID, iode, tJ2000S)
	return position, clock, found, publicError(err)
}

// SingleFrequencyGroupDelayS returns the group delay in seconds that a single-frequency
// solve applies to a satellite at an instant, GPS time in seconds past J2000, and whether
// there is one. The clock of the product does not include it: a single-frequency
// pseudorange subtracts it from that clock. There is none where no record holds, where a
// GLONASS record states no delay, and for SBAS.
func (b *BroadcastEphemeris) SingleFrequencyGroupDelayS(satelliteID string, tJ2000S float64) (float64, bool, error) {
	if b == nil || b.handle == nil {
		return 0, false, ErrClosed
	}
	delay, present, err := b.handle.SingleFrequencyGroupDelayS(satelliteID, tJ2000S)
	return delay, present, publicError(err)
}

// Retain keeps only the records of the product that keep accepts. It sees the records of
// Records, and the Galileo F/NAV records that the product holds for the choice of a group
// delay. GLONASS, SBAS, BeiDou CNAV and NavIC L1 records stay. The selection policy still
// applies to the records kept, so an unhealthy record that keep accepts is left out where
// the policy leaves it out.
//
// An error of keep ends the call, is returned as it is, and the product keeps all of its
// records. So does a panic, which is raised again. A use of the product in keep returns
// an error with ErrHandleInUse. This is seen on the goroutine of the call only: a goroutine
// that keep starts and waits for must not use the product, or both wait without end.
func (b *BroadcastEphemeris) Retain(keep func(record BroadcastRecord) (bool, error)) error {
	if b == nil || b.handle == nil {
		return ErrClosed
	}
	if keep == nil {
		return refusedArgument("Retain needs a function that chooses the records")
	}
	return publicError(b.handle.Retain(func(record native.NativeBroadcastRecord) (bool, error) {
		return keep(broadcastRecordFromNative(record))
	}))
}
