package sidereon

import "sidereon.dev/go/v4/internal/native"

// SatMetadataTechnique identifies the SINEX tracking technique in a satellite
// eccentricity record.
type SatMetadataTechnique uint32

const (
	// SatMetadataTechniqueDORIS selects DORIS ('D').
	SatMetadataTechniqueDORIS SatMetadataTechnique = SatMetadataTechnique(native.SatMetadataTechniqueDORISValue)
	// SatMetadataTechniqueSLR selects satellite laser ranging ('L').
	SatMetadataTechniqueSLR SatMetadataTechnique = SatMetadataTechnique(native.SatMetadataTechniqueSLRValue)
	// SatMetadataTechniqueGNSS selects GNSS ('P').
	SatMetadataTechniqueGNSS SatMetadataTechnique = SatMetadataTechnique(native.SatMetadataTechniqueGNSSValue)
)

// SVN identifies a GNSS spacecraft by constellation and three-digit Space
// Vehicle Number (0..999).
type SVN struct {
	// System selects the GNSS constellation.
	System GNSSSystem
	// Number is the three-digit spacecraft number in [0, 999].
	Number uint16
}

func nativeSVN(v SVN) native.Svn {
	return native.Svn{System: uint32(v.System), Number: v.Number}
}

func publicSVN(v native.Svn) SVN {
	return SVN{System: GNSSSystem(v.System), Number: v.Number}
}

// NewSVN validates and constructs a Space Vehicle Number.
func NewSVN(system GNSSSystem, number uint16) (SVN, error) {
	v, err := native.SvnNew(uint32(system), number)
	return publicSVN(v), publicError(err)
}

// ParseSVN parses a four-character SINEX SVN token such as "G074" or "R802".
func ParseSVN(text string) (SVN, error) {
	v, err := native.SvnParse([]byte(text))
	return publicSVN(v), publicError(err)
}

// Format formats the SVN in canonical four-character SINEX form.
func (s SVN) Format() (string, error) {
	v, err := native.SvnFormat(nativeSVN(s))
	return v, publicError(err)
}

// MetadataEpoch represents a UTC metadata epoch as year, one-based day of year,
// and second of day in [0, 86399].
type MetadataEpoch struct {
	// Year is the four-digit UTC year in [1, 9999].
	Year uint16
	// DayOfYear is the one-based UTC day of year in [1, 366].
	DayOfYear uint16
	// SecondOfDay is the UTC second of day in [0, 86399].
	SecondOfDay uint32
}

func nativeMetadataEpoch(v MetadataEpoch) native.MetadataEpoch {
	return native.MetadataEpoch{Year: v.Year, DayOfYear: v.DayOfYear, SecondOfDay: v.SecondOfDay}
}

func publicMetadataEpoch(v native.MetadataEpoch) MetadataEpoch {
	return MetadataEpoch{Year: v.Year, DayOfYear: v.DayOfYear, SecondOfDay: v.SecondOfDay}
}

// NewMetadataEpoch validates and constructs a MetadataEpoch. Second 86400
// normalizes to midnight of the following day.
func NewMetadataEpoch(year, dayOfYear uint16, secondOfDay uint32) (MetadataEpoch, error) {
	v, err := native.MetadataEpochNew(year, dayOfYear, secondOfDay)
	return publicMetadataEpoch(v), publicError(err)
}

// MetadataEpochFromCalendar constructs a MetadataEpoch from a UTC calendar date
// and second of day.
func MetadataEpochFromCalendar(year uint16, month, day uint8, secondOfDay uint32) (MetadataEpoch, error) {
	v, err := native.MetadataEpochFromCalendar(year, month, day, secondOfDay)
	return publicMetadataEpoch(v), publicError(err)
}

// MetadataEpochFromUTCUnixMicros constructs a MetadataEpoch from Unix UTC
// microseconds.
func MetadataEpochFromUTCUnixMicros(unixMicros int64) (MetadataEpoch, error) {
	v, err := native.MetadataEpochFromUTCUnixUS(unixMicros)
	return publicMetadataEpoch(v), publicError(err)
}

// ToUTCUnixMicros converts the metadata epoch to Unix UTC microseconds.
func (e MetadataEpoch) ToUTCUnixMicros() (int64, error) {
	v, err := native.MetadataEpochToUTCUnixUS(nativeMetadataEpoch(e))
	return v, publicError(err)
}

// CalendarDate converts the metadata epoch to UTC (year, month, day).
func (e MetadataEpoch) CalendarDate() (year uint16, month, day uint8, err error) {
	y, m, d, err := native.MetadataEpochCalendarDate(nativeMetadataEpoch(e))
	return y, m, d, publicError(err)
}

// ParseMetadataEpoch parses a YYYY:DDD:SSSSS SINEX metadata epoch token.
func ParseMetadataEpoch(text string) (MetadataEpoch, error) {
	v, err := native.MetadataEpochParse([]byte(text))
	return publicMetadataEpoch(v), publicError(err)
}

// Format formats the metadata epoch as YYYY:DDD:SSSSS.
func (e MetadataEpoch) Format() (string, error) {
	v, err := native.MetadataEpochFormat(nativeMetadataEpoch(e))
	return v, publicError(err)
}

// MetadataValidity represents a half-open [Start, End) validity interval where
// unset bounds represent open ends (SINEX 0000:000:00000).
type MetadataValidity struct {
	// HasStart reports whether Start bounds the lower end of the interval.
	HasStart bool
	// Start is the inclusive lower bound when HasStart is true.
	Start MetadataEpoch
	// HasEnd reports whether End bounds the upper end of the interval.
	HasEnd bool
	// End is the exclusive upper bound when HasEnd is true.
	End MetadataEpoch
}

func nativeMetadataValidity(v MetadataValidity) native.MetadataValidity {
	v = stated(v)
	return native.MetadataValidity{
		HasStart: v.HasStart,
		Start:    nativeMetadataEpoch(v.Start),
		HasEnd:   v.HasEnd,
		End:      nativeMetadataEpoch(v.End),
	}
}

func publicMetadataValidity(v native.MetadataValidity) MetadataValidity {
	return MetadataValidity{
		HasStart: v.HasStart,
		Start:    publicMetadataEpoch(v.Start),
		HasEnd:   v.HasEnd,
		End:      publicMetadataEpoch(v.End),
	}
}

// Contains reports whether epoch falls within the half-open validity interval.
func (v MetadataValidity) Contains(epoch MetadataEpoch) (bool, error) {
	ok, err := native.MetadataValidityContains(nativeMetadataValidity(v), nativeMetadataEpoch(epoch))
	return ok, publicError(err)
}

// SinexHeader holds header metadata from a parsed IGS satellite metadata file.
type SinexHeader struct {
	// Version is the SINEX format version token.
	Version string
	// FileAgency is the file-creating agency code.
	FileAgency string
	// DataAgency is the data-providing agency code.
	DataAgency string
	// Line is the verbatim SINEX header line.
	Line string
	// HasCreated reports whether Created is populated.
	HasCreated bool
	// Created is the file creation UTC epoch when HasCreated is true.
	Created MetadataEpoch
	// HasDataStart reports whether DataStart is populated.
	HasDataStart bool
	// DataStart is the data-span start UTC epoch when HasDataStart is true.
	DataStart MetadataEpoch
	// HasDataEnd reports whether DataEnd is populated.
	HasDataEnd bool
	// DataEnd is the data-span end UTC epoch when HasDataEnd is true.
	DataEnd MetadataEpoch
}

// SatelliteIdentifier holds one SATELLITE/IDENTIFIER row.
type SatelliteIdentifier struct {
	// SVN identifies the spacecraft.
	SVN SVN
	// HasCOSPARID reports whether COSPARID is populated.
	HasCOSPARID bool
	// COSPARID is the COSPAR international designator when HasCOSPARID is true.
	COSPARID string
	// HasNORADID reports whether NORADID is populated.
	HasNORADID bool
	// NORADID is the NORAD catalog number when HasNORADID is true.
	NORADID uint32
	// HasBlock reports whether Block is populated.
	HasBlock bool
	// Block is the spacecraft block designation when HasBlock is true.
	Block string
	// Comment holds the trailing SINEX comment text.
	Comment string
	// Line is the one-based source line number.
	Line int
}

// PRNAssignment holds one SATELLITE/PRN row.
type PRNAssignment struct {
	// SVN identifies the spacecraft.
	SVN SVN
	// Validity is the half-open interval over which PRN is assigned to SVN.
	Validity MetadataValidity
	// PRN is the GNSS satellite token (for example, "G04").
	PRN string
	// Comment holds the trailing SINEX comment text.
	Comment string
	// Line is the one-based source line number.
	Line int
}

// OrbitalSlot holds one SATELLITE/PLANE row.
type OrbitalSlot struct {
	// SVN identifies the spacecraft.
	SVN SVN
	// Validity is the half-open interval for this slot assignment.
	Validity MetadataValidity
	// Plane is the ASCII orbital plane identifier byte.
	Plane byte
	// Slot is the orbital slot label.
	Slot string
	// Comment holds the trailing SINEX comment text.
	Comment string
	// Line is the one-based source line number.
	Line int
}

// SatMetadataFrequencyChannel holds one SATELLITE/FREQUENCY_CHANNEL row.
type SatMetadataFrequencyChannel struct {
	// SVN identifies the GLONASS spacecraft.
	SVN SVN
	// Validity is the half-open interval for this FDMA channel assignment.
	Validity MetadataValidity
	// Channel is the signed GLONASS FDMA frequency channel number.
	Channel int8
	// Line is the one-based source line number.
	Line int
}

// SatelliteMass holds one SATELLITE/MASS row.
type SatelliteMass struct {
	// SVN identifies the spacecraft.
	SVN SVN
	// Validity is the half-open interval for this mass entry.
	Validity MetadataValidity
	// MassKg is the spacecraft mass in kilograms.
	MassKg float64
	// Line is the one-based source line number.
	Line int
}

// CenterOfMass holds one SATELLITE/COM row.
type CenterOfMass struct {
	// SVN identifies the spacecraft.
	SVN SVN
	// Validity is the half-open interval for this center-of-mass entry.
	Validity MetadataValidity
	// PositionM is the spacecraft center-of-mass vector [x, y, z] in metres in the body frame.
	PositionM [3]float64
	// Line is the one-based source line number.
	Line int
}

// SatMetadataEccentricity holds one SATELLITE/ECCENTRICITY row.
type SatMetadataEccentricity struct {
	// SVN identifies the spacecraft.
	SVN SVN
	// Technique identifies the tracking technique (DORIS, SLR, or GNSS).
	Technique SatMetadataTechnique
	// PositionM is the eccentricity offset [x, y, z] in metres in the body frame.
	PositionM [3]float64
	// Equipment is the equipment label.
	Equipment string
	// Comment holds the trailing SINEX comment text.
	Comment string
	// Line is the one-based source line number.
	Line int
}

// TransmitPower holds one SATELLITE/TX_POWER row.
type TransmitPower struct {
	// SVN identifies the spacecraft.
	SVN SVN
	// Validity is the half-open interval for this transmit-power entry.
	Validity MetadataValidity
	// PowerW is the total transmit power in watts.
	PowerW uint16
	// Line is the one-based source line number.
	Line int
}

// SatMetadataOtherBlock holds an unmodelled SINEX block retained verbatim.
type SatMetadataOtherBlock struct {
	// Name is the SINEX block name.
	Name string
	// Title is the SINEX block header line.
	Title string
	// Line is the one-based starting source line number.
	Line int
	// Lines holds the verbatim body lines of the block.
	Lines []string
}

// PRNReassignment describes a PRN moving from one SVN to another.
type PRNReassignment struct {
	// PRN is the reassigned GNSS satellite token.
	PRN string
	// Epoch is the UTC epoch when ToSVN took over the PRN.
	Epoch MetadataEpoch
	// FromSVN is the previous spacecraft holding PRN.
	FromSVN SVN
	// FromEnd is the UTC epoch when FromSVN's assignment ended.
	FromEnd MetadataEpoch
	// ToSVN is the new spacecraft holding PRN.
	ToSVN SVN
}

// SatelliteIdentity summarizes a spacecraft's identity and dated physical
// attributes at a specific epoch.
type SatelliteIdentity struct {
	// SVN identifies the spacecraft.
	SVN SVN
	// HasPRN reports whether PRN is assigned at the queried epoch.
	HasPRN bool
	// PRN is the active GNSS satellite token when HasPRN is true.
	PRN string
	// HasCOSPARID reports whether COSPARID is populated.
	HasCOSPARID bool
	// COSPARID is the COSPAR international designator when HasCOSPARID is true.
	COSPARID string
	// HasNORADID reports whether NORADID is populated.
	HasNORADID bool
	// NORADID is the NORAD catalog number when HasNORADID is true.
	NORADID uint32
	// HasBlock reports whether Block is populated.
	HasBlock bool
	// Block is the spacecraft block designation when HasBlock is true.
	Block string
	// HasLaunchDate reports whether LaunchDate is populated.
	HasLaunchDate bool
	// LaunchDate is the launch UTC epoch when HasLaunchDate is true.
	LaunchDate MetadataEpoch
	// HasDecommissionEpoch reports whether DecommissionEpoch is populated.
	HasDecommissionEpoch bool
	// DecommissionEpoch is the end of the last PRN assignment when HasDecommissionEpoch is true.
	DecommissionEpoch MetadataEpoch
	// HasMassKg reports whether MassKg is populated.
	HasMassKg bool
	// MassKg is the spacecraft mass in kilograms when HasMassKg is true.
	MassKg float64
	// HasTxPowerW reports whether TxPowerW is populated.
	HasTxPowerW bool
	// TxPowerW is the total transmit power in watts when HasTxPowerW is true.
	TxPowerW uint16
	// HasFrequencyChannel reports whether FrequencyChannel is populated.
	HasFrequencyChannel bool
	// FrequencyChannel is the signed GLONASS FDMA channel when HasFrequencyChannel is true.
	FrequencyChannel int8
}

func publicSatelliteIdentity(v native.SatelliteIdentity) SatelliteIdentity {
	return SatelliteIdentity{
		SVN:                  publicSVN(v.SVN),
		HasPRN:               v.HasPRN,
		PRN:                  v.PRN,
		HasCOSPARID:          v.HasCOSPARID,
		COSPARID:             v.COSPARID,
		HasNORADID:           v.HasNORADID,
		NORADID:              v.NORADID,
		HasBlock:             v.HasBlock,
		Block:                v.Block,
		HasLaunchDate:        v.HasLaunchDate,
		LaunchDate:           publicMetadataEpoch(v.LaunchDate),
		HasDecommissionEpoch: v.HasDecommissionEpoch,
		DecommissionEpoch:    publicMetadataEpoch(v.DecommissionEpoch),
		HasMassKg:            v.HasMassKg,
		MassKg:               v.MassKg,
		HasTxPowerW:          v.HasTxPowerW,
		TxPowerW:             v.TxPowerW,
		HasFrequencyChannel:  v.HasFrequencyChannel,
		FrequencyChannel:     v.FrequencyChannel,
	}
}

// SatelliteMetadata owns a parsed IGS satellite metadata SINEX document and
// must not be copied after first use.
type SatelliteMetadata struct {
	_      noCopy
	handle *native.SatelliteMetadata
}

// SatelliteIdentityList owns a snapshot of SatelliteIdentity entries returned
// by SatellitesAt and must not be copied after first use.
type SatelliteIdentityList struct {
	_      noCopy
	handle *native.SatelliteIdentityList
}

// ParseSatelliteMetadata parses an IGS satellite metadata SINEX byte slice.
func ParseSatelliteMetadata(data []byte) (*SatelliteMetadata, error) {
	h, err := native.ParseSatelliteMetadata(data)
	if err != nil {
		return nil, publicError(err)
	}
	return &SatelliteMetadata{handle: h}, nil
}

// Close releases the parsed satellite metadata handle; repeated calls are safe.
func (m *SatelliteMetadata) Close() error {
	if m == nil || m.handle == nil {
		return nil
	}
	return publicError(m.handle.Close())
}

// Header returns the SINEX header metadata.
func (m *SatelliteMetadata) Header() (SinexHeader, error) {
	if m == nil || m.handle == nil {
		return SinexHeader{}, ErrClosed
	}
	v, err := m.handle.Header()
	return SinexHeader{
		Version:      v.Version,
		FileAgency:   v.FileAgency,
		DataAgency:   v.DataAgency,
		Line:         v.Line,
		HasCreated:   v.HasCreated,
		Created:      publicMetadataEpoch(v.Created),
		HasDataStart: v.HasDataStart,
		DataStart:    publicMetadataEpoch(v.DataStart),
		HasDataEnd:   v.HasDataEnd,
		DataEnd:      publicMetadataEpoch(v.DataEnd),
	}, publicError(err)
}

// IdentifierCount returns the number of SATELLITE/IDENTIFIER rows.
func (m *SatelliteMetadata) IdentifierCount() (int, error) {
	if m == nil || m.handle == nil {
		return 0, ErrClosed
	}
	v, err := m.handle.IdentifierCount()
	return v, publicError(err)
}

// IdentifierAt returns the SATELLITE/IDENTIFIER row at index.
func (m *SatelliteMetadata) IdentifierAt(index int) (SatelliteIdentifier, error) {
	if m == nil || m.handle == nil {
		return SatelliteIdentifier{}, ErrClosed
	}
	v, err := m.handle.IdentifierAt(index)
	return SatelliteIdentifier{
		SVN:         publicSVN(v.SVN),
		HasCOSPARID: v.HasCOSPARID,
		COSPARID:    v.COSPARID,
		HasNORADID:  v.HasNORADID,
		NORADID:     v.NORADID,
		HasBlock:    v.HasBlock,
		Block:       v.Block,
		Comment:     v.Comment,
		Line:        v.Line,
	}, publicError(err)
}

// IdentifierIndex returns the index of svn in the identifier rows, if present.
func (m *SatelliteMetadata) IdentifierIndex(svn SVN) (int, bool, error) {
	if m == nil || m.handle == nil {
		return 0, false, ErrClosed
	}
	idx, ok, err := m.handle.IdentifierIndex(nativeSVN(svn))
	return idx, ok, publicError(err)
}

// PRNAssignments returns detached copies of all SATELLITE/PRN rows.
func (m *SatelliteMetadata) PRNAssignments() ([]PRNAssignment, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	rows, err := m.handle.PRNAssignments()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]PRNAssignment, len(rows))
	for i, row := range rows {
		out[i] = PRNAssignment{SVN: publicSVN(row.SVN), Validity: publicMetadataValidity(row.Validity), PRN: row.PRN, Comment: row.Comment, Line: row.Line}
	}
	return out, nil
}

// OrbitalSlots returns detached copies of all SATELLITE/PLANE rows.
func (m *SatelliteMetadata) OrbitalSlots() ([]OrbitalSlot, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	rows, err := m.handle.OrbitalSlots()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]OrbitalSlot, len(rows))
	for i, row := range rows {
		out[i] = OrbitalSlot{SVN: publicSVN(row.SVN), Validity: publicMetadataValidity(row.Validity), Plane: row.Plane, Slot: row.Slot, Comment: row.Comment, Line: row.Line}
	}
	return out, nil
}

// OrbitalSlotAt returns the index in OrbitalSlots active for svn at epoch.
func (m *SatelliteMetadata) OrbitalSlotAt(svn SVN, epoch MetadataEpoch) (int, bool, error) {
	if m == nil || m.handle == nil {
		return 0, false, ErrClosed
	}
	idx, ok, err := m.handle.OrbitalSlotAt(nativeSVN(svn), nativeMetadataEpoch(epoch))
	return idx, ok, publicError(err)
}

// FrequencyChannels returns detached copies of all SATELLITE/FREQUENCY_CHANNEL rows.
func (m *SatelliteMetadata) FrequencyChannels() ([]SatMetadataFrequencyChannel, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	rows, err := m.handle.FrequencyChannels()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]SatMetadataFrequencyChannel, len(rows))
	for i, row := range rows {
		out[i] = SatMetadataFrequencyChannel{SVN: publicSVN(row.SVN), Validity: publicMetadataValidity(row.Validity), Channel: row.Channel, Line: row.Line}
	}
	return out, nil
}

// FrequencyChannelAt looks up a GLONASS satellite's FDMA channel at epoch.
func (m *SatelliteMetadata) FrequencyChannelAt(svn SVN, epoch MetadataEpoch) (int8, bool, error) {
	if m == nil || m.handle == nil {
		return 0, false, ErrClosed
	}
	ch, ok, err := m.handle.FrequencyChannelAt(nativeSVN(svn), nativeMetadataEpoch(epoch))
	return ch, ok, publicError(err)
}

// Masses returns detached copies of all SATELLITE/MASS rows.
func (m *SatelliteMetadata) Masses() ([]SatelliteMass, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	rows, err := m.handle.Masses()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]SatelliteMass, len(rows))
	for i, row := range rows {
		out[i] = SatelliteMass{SVN: publicSVN(row.SVN), Validity: publicMetadataValidity(row.Validity), MassKg: row.MassKg, Line: row.Line}
	}
	return out, nil
}

// MassKgAt looks up a satellite's mass in kilograms at epoch.
func (m *SatelliteMetadata) MassKgAt(svn SVN, epoch MetadataEpoch) (float64, bool, error) {
	if m == nil || m.handle == nil {
		return 0, false, ErrClosed
	}
	mass, ok, err := m.handle.MassKgAt(nativeSVN(svn), nativeMetadataEpoch(epoch))
	return mass, ok, publicError(err)
}

// CentersOfMass returns detached copies of all SATELLITE/COM rows.
func (m *SatelliteMetadata) CentersOfMass() ([]CenterOfMass, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	rows, err := m.handle.CentersOfMass()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]CenterOfMass, len(rows))
	for i, row := range rows {
		out[i] = CenterOfMass{SVN: publicSVN(row.SVN), Validity: publicMetadataValidity(row.Validity), PositionM: row.PositionM, Line: row.Line}
	}
	return out, nil
}

// CenterOfMassAt looks up a satellite's body-frame center of mass [x, y, z] in metres at epoch.
func (m *SatelliteMetadata) CenterOfMassAt(svn SVN, epoch MetadataEpoch) ([3]float64, bool, error) {
	if m == nil || m.handle == nil {
		return [3]float64{}, false, ErrClosed
	}
	pos, ok, err := m.handle.CenterOfMassAt(nativeSVN(svn), nativeMetadataEpoch(epoch))
	return pos, ok, publicError(err)
}

// Eccentricities returns detached copies of all SATELLITE/ECCENTRICITY rows.
func (m *SatelliteMetadata) Eccentricities() ([]SatMetadataEccentricity, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	rows, err := m.handle.Eccentricities()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]SatMetadataEccentricity, len(rows))
	for i, row := range rows {
		out[i] = SatMetadataEccentricity{SVN: publicSVN(row.SVN), Technique: SatMetadataTechnique(row.Technique), PositionM: row.PositionM, Equipment: row.Equipment, Comment: row.Comment, Line: row.Line}
	}
	return out, nil
}

// EccentricitiesOf returns indices into Eccentricities belonging to svn.
func (m *SatelliteMetadata) EccentricitiesOf(svn SVN) ([]int, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	v, err := m.handle.EccentricitiesOf(nativeSVN(svn))
	return v, publicError(err)
}

// TransmitPowers returns detached copies of all SATELLITE/TX_POWER rows.
func (m *SatelliteMetadata) TransmitPowers() ([]TransmitPower, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	rows, err := m.handle.TransmitPowers()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]TransmitPower, len(rows))
	for i, row := range rows {
		out[i] = TransmitPower{SVN: publicSVN(row.SVN), Validity: publicMetadataValidity(row.Validity), PowerW: row.PowerW, Line: row.Line}
	}
	return out, nil
}

// TxPowerWAt looks up a satellite's total transmit power in watts at epoch.
func (m *SatelliteMetadata) TxPowerWAt(svn SVN, epoch MetadataEpoch) (uint16, bool, error) {
	if m == nil || m.handle == nil {
		return 0, false, ErrClosed
	}
	power, ok, err := m.handle.TxPowerWAt(nativeSVN(svn), nativeMetadataEpoch(epoch))
	return power, ok, publicError(err)
}

// OtherBlockCount returns the number of retained unmodelled SINEX blocks.
func (m *SatelliteMetadata) OtherBlockCount() (int, error) {
	if m == nil || m.handle == nil {
		return 0, ErrClosed
	}
	v, err := m.handle.OtherBlockCount()
	return v, publicError(err)
}

// OtherBlock returns the unmodelled SINEX block at index.
func (m *SatelliteMetadata) OtherBlock(index int) (SatMetadataOtherBlock, error) {
	if m == nil || m.handle == nil {
		return SatMetadataOtherBlock{}, ErrClosed
	}
	v, err := m.handle.OtherBlock(index)
	return SatMetadataOtherBlock{Name: v.Name, Title: v.Title, Line: v.Line, Lines: append([]string(nil), v.Lines...)}, publicError(err)
}

// PRNAt looks up the PRN held by svn at epoch.
func (m *SatelliteMetadata) PRNAt(svn SVN, epoch MetadataEpoch) (string, bool, error) {
	if m == nil || m.handle == nil {
		return "", false, ErrClosed
	}
	v, ok, err := m.handle.PRNAt(nativeSVN(svn), nativeMetadataEpoch(epoch))
	return v, ok, publicError(err)
}

// SVNAt looks up the SVN holding prn at epoch.
func (m *SatelliteMetadata) SVNAt(prn string, epoch MetadataEpoch) (SVN, bool, error) {
	if m == nil || m.handle == nil {
		return SVN{}, false, ErrClosed
	}
	v, ok, err := m.handle.SVNAt(prn, nativeMetadataEpoch(epoch))
	return publicSVN(v), ok, publicError(err)
}

// PRNHistory returns every assignment of prn ordered earliest first.
func (m *SatelliteMetadata) PRNHistory(prn string) ([]PRNAssignment, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	rows, err := m.handle.PRNHistory(prn)
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]PRNAssignment, len(rows))
	for i, row := range rows {
		out[i] = PRNAssignment{SVN: publicSVN(row.SVN), Validity: publicMetadataValidity(row.Validity), PRN: row.PRN, Comment: row.Comment, Line: row.Line}
	}
	return out, nil
}

// PRNReassignments returns every PRN reassignment occurring in [start, end).
func (m *SatelliteMetadata) PRNReassignments(start, end MetadataEpoch) ([]PRNReassignment, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	rows, err := m.handle.PRNReassignments(nativeMetadataEpoch(start), nativeMetadataEpoch(end))
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]PRNReassignment, len(rows))
	for i, row := range rows {
		out[i] = PRNReassignment{PRN: row.PRN, Epoch: publicMetadataEpoch(row.Epoch), FromSVN: publicSVN(row.FromSVN), FromEnd: publicMetadataEpoch(row.FromEnd), ToSVN: publicSVN(row.ToSVN)}
	}
	return out, nil
}

// COSPARID returns the COSPAR international designator of svn, if present.
func (m *SatelliteMetadata) COSPARID(svn SVN) (string, bool, error) {
	if m == nil || m.handle == nil {
		return "", false, ErrClosed
	}
	v, ok, err := m.handle.COSPARID(nativeSVN(svn))
	return v, ok, publicError(err)
}

// NORADID returns the NORAD catalog number of svn, if present.
func (m *SatelliteMetadata) NORADID(svn SVN) (uint32, bool, error) {
	if m == nil || m.handle == nil {
		return 0, false, ErrClosed
	}
	v, ok, err := m.handle.NORADID(nativeSVN(svn))
	return v, ok, publicError(err)
}

// Block returns the spacecraft block string of svn, if present.
func (m *SatelliteMetadata) Block(svn SVN) (string, bool, error) {
	if m == nil || m.handle == nil {
		return "", false, ErrClosed
	}
	v, ok, err := m.handle.Block(nativeSVN(svn))
	return v, ok, publicError(err)
}

// LaunchDate returns the launch epoch of svn, if present.
func (m *SatelliteMetadata) LaunchDate(svn SVN) (MetadataEpoch, bool, error) {
	if m == nil || m.handle == nil {
		return MetadataEpoch{}, false, ErrClosed
	}
	v, ok, err := m.handle.LaunchDate(nativeSVN(svn))
	return publicMetadataEpoch(v), ok, publicError(err)
}

// DecommissionEpoch returns when svn's final PRN assignment ended, if present.
func (m *SatelliteMetadata) DecommissionEpoch(svn SVN) (MetadataEpoch, bool, error) {
	if m == nil || m.handle == nil {
		return MetadataEpoch{}, false, ErrClosed
	}
	v, ok, err := m.handle.DecommissionEpoch(nativeSVN(svn))
	return publicMetadataEpoch(v), ok, publicError(err)
}

// SVNForCOSPARID reverse-looks up the SVN matching a COSPAR ID.
func (m *SatelliteMetadata) SVNForCOSPARID(cosparID string) (SVN, bool, error) {
	if m == nil || m.handle == nil {
		return SVN{}, false, ErrClosed
	}
	v, ok, err := m.handle.SVNForCOSPARID([]byte(cosparID))
	return publicSVN(v), ok, publicError(err)
}

// SVNForNORADID reverse-looks up the SVN matching a NORAD catalog number.
func (m *SatelliteMetadata) SVNForNORADID(noradID uint32) (SVN, bool, error) {
	if m == nil || m.handle == nil {
		return SVN{}, false, ErrClosed
	}
	v, ok, err := m.handle.SVNForNORADID(noradID)
	return publicSVN(v), ok, publicError(err)
}

// IdentityAt returns the dated SatelliteIdentity summary for svn at epoch.
func (m *SatelliteMetadata) IdentityAt(svn SVN, epoch MetadataEpoch) (SatelliteIdentity, bool, error) {
	if m == nil || m.handle == nil {
		return SatelliteIdentity{}, false, ErrClosed
	}
	v, ok, err := m.handle.IdentityAt(nativeSVN(svn), nativeMetadataEpoch(epoch))
	return publicSatelliteIdentity(v), ok, publicError(err)
}

// IdentityForPRNAt returns the dated SatelliteIdentity summary for prn at epoch.
func (m *SatelliteMetadata) IdentityForPRNAt(prn string, epoch MetadataEpoch) (SatelliteIdentity, bool, error) {
	if m == nil || m.handle == nil {
		return SatelliteIdentity{}, false, ErrClosed
	}
	v, ok, err := m.handle.IdentityForPRNAt(prn, nativeMetadataEpoch(epoch))
	return publicSatelliteIdentity(v), ok, publicError(err)
}

// SatellitesAt snapshots every satellite holding a PRN at epoch, ordered by PRN.
func (m *SatelliteMetadata) SatellitesAt(epoch MetadataEpoch) (*SatelliteIdentityList, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	h, err := m.handle.SatellitesAt(nativeMetadataEpoch(epoch))
	if err != nil {
		return nil, publicError(err)
	}
	return &SatelliteIdentityList{handle: h}, nil
}

// Close releases the satellite identity list handle; repeated calls are safe.
func (l *SatelliteIdentityList) Close() error {
	if l == nil || l.handle == nil {
		return nil
	}
	return publicError(l.handle.Close())
}

// Count returns the number of entries in the satellite identity list.
func (l *SatelliteIdentityList) Count() (int, error) {
	if l == nil || l.handle == nil {
		return 0, ErrClosed
	}
	v, err := l.handle.Count()
	return v, publicError(err)
}

// At returns the SatelliteIdentity entry at index.
func (l *SatelliteIdentityList) At(index int) (SatelliteIdentity, error) {
	if l == nil || l.handle == nil {
		return SatelliteIdentity{}, ErrClosed
	}
	v, err := l.handle.At(index)
	return publicSatelliteIdentity(v), publicError(err)
}

// All returns detached copies of all SatelliteIdentity entries in the list.
func (l *SatelliteIdentityList) All() ([]SatelliteIdentity, error) {
	count, err := l.Count()
	if err != nil {
		return nil, err
	}
	out := make([]SatelliteIdentity, count)
	for i := 0; i < count; i++ {
		item, err := l.At(i)
		if err != nil {
			return nil, err
		}
		out[i] = item
	}
	return out, nil
}

// SatMetadataSource holds IGS metadata provenance attached to a dated
// constellation record.
type SatMetadataSource struct {
	// SVN identifies the spacecraft.
	SVN SVN
	// HasNORADID reports whether NORADID is populated.
	HasNORADID bool
	// NORADID is the NORAD catalog number when HasNORADID is true.
	NORADID uint32
	// HasCOSPARID reports whether COSPARID is populated.
	HasCOSPARID bool
	// COSPARID is the COSPAR international designator when HasCOSPARID is true.
	COSPARID string
	// HasBlock reports whether Block is populated.
	HasBlock bool
	// Block is the spacecraft block designation when HasBlock is true.
	Block string
	// HasFrequencyChannel reports whether FrequencyChannel is populated.
	HasFrequencyChannel bool
	// FrequencyChannel is the signed GLONASS FDMA channel when HasFrequencyChannel is true.
	FrequencyChannel int8
}

// DatedConstellationRecord pairs a ConstellationRecord with its matching and
// any conflicting IGS metadata source records.
type DatedConstellationRecord struct {
	// Record is the plain constellation identity record.
	Record ConstellationRecord
	// Metadata carries matching satellite metadata provenance when present.
	Metadata *SatMetadataSource
	// Conflict carries conflicting satellite metadata provenance when present.
	Conflict *SatMetadataSource
}

// DatedCatalog owns a dated constellation catalog produced from or overlaid
// with SatelliteMetadata and must not be copied after first use.
type DatedCatalog struct {
	_      noCopy
	handle *native.DatedCatalog
}

func publicSatMetadataSource(v *native.SatMetadataSource) *SatMetadataSource {
	if v == nil {
		return nil
	}
	return &SatMetadataSource{
		SVN:                 publicSVN(v.SVN),
		HasNORADID:          v.HasNORADID,
		NORADID:             v.NORADID,
		HasCOSPARID:         v.HasCOSPARID,
		COSPARID:            v.COSPARID,
		HasBlock:            v.HasBlock,
		Block:               v.Block,
		HasFrequencyChannel: v.HasFrequencyChannel,
		FrequencyChannel:    v.FrequencyChannel,
	}
}

// ConstellationFromSatMetadataAt builds a dated constellation catalog for
// system at epoch from an IGS SatelliteMetadata document.
func ConstellationFromSatMetadataAt(system GNSSSystem, metadata *SatelliteMetadata, epoch MetadataEpoch) (*DatedCatalog, error) {
	if metadata == nil || metadata.handle == nil {
		return nil, ErrClosed
	}
	h, err := native.ConstellationFromSatMetadataAt(uint32(system), metadata.handle, nativeMetadataEpoch(epoch))
	if err != nil {
		return nil, publicError(err)
	}
	return &DatedCatalog{handle: h}, nil
}

// MergeSatMetadataAt overlays an IGS SatelliteMetadata document onto this
// Constellation catalog at epoch.
func (c *Constellation) MergeSatMetadataAt(metadata *SatelliteMetadata, epoch MetadataEpoch) (*DatedCatalog, error) {
	if c == nil || c.handle == nil || metadata == nil || metadata.handle == nil {
		return nil, ErrClosed
	}
	h, err := c.handle.MergeSatMetadataAt(metadata.handle, nativeMetadataEpoch(epoch))
	if err != nil {
		return nil, publicError(err)
	}
	return &DatedCatalog{handle: h}, nil
}

// Close releases the dated catalog handle; repeated calls are safe.
func (d *DatedCatalog) Close() error {
	if d == nil || d.handle == nil {
		return nil
	}
	return publicError(d.handle.Close())
}

// Epoch returns the UTC metadata epoch associated with the dated catalog, if set.
func (d *DatedCatalog) Epoch() (MetadataEpoch, bool, error) {
	if d == nil || d.handle == nil {
		return MetadataEpoch{}, false, ErrClosed
	}
	ep, ok, err := d.handle.Epoch()
	return publicMetadataEpoch(ep), ok, publicError(err)
}

// RecordCount returns the number of records in the dated catalog.
func (d *DatedCatalog) RecordCount() (int, error) {
	if d == nil || d.handle == nil {
		return 0, ErrClosed
	}
	v, err := d.handle.RecordCount()
	return v, publicError(err)
}

// RecordAt returns the DatedConstellationRecord at index.
func (d *DatedCatalog) RecordAt(index int) (DatedConstellationRecord, error) {
	if d == nil || d.handle == nil {
		return DatedConstellationRecord{}, ErrClosed
	}
	v, err := d.handle.RecordAt(index)
	if err != nil {
		return DatedConstellationRecord{}, publicError(err)
	}
	return DatedConstellationRecord{
		Record:   publicConstellationRecord(v.Record),
		Metadata: publicSatMetadataSource(v.Metadata),
		Conflict: publicSatMetadataSource(v.Conflict),
	}, nil
}

// Records returns detached copies of all records in the dated catalog.
func (d *DatedCatalog) Records() ([]DatedConstellationRecord, error) {
	count, err := d.RecordCount()
	if err != nil {
		return nil, err
	}
	out := make([]DatedConstellationRecord, count)
	for i := 0; i < count; i++ {
		row, err := d.RecordAt(i)
		if err != nil {
			return nil, err
		}
		out[i] = row
	}
	return out, nil
}

// WithoutNORADID returns SVNs that held a PRN at the catalog epoch without a
// NORAD catalog number.
func (d *DatedCatalog) WithoutNORADID() ([]SVN, error) {
	if d == nil || d.handle == nil {
		return nil, ErrClosed
	}
	rows, err := d.handle.WithoutNORADID()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]SVN, len(rows))
	for i, row := range rows {
		out[i] = publicSVN(row)
	}
	return out, nil
}

// ToConstellation extracts plain constellation records into an owned
// Constellation handle usable with Diff, Validate, and ToCSV.
func (d *DatedCatalog) ToConstellation() (*Constellation, error) {
	if d == nil || d.handle == nil {
		return nil, ErrClosed
	}
	h, err := d.handle.ToConstellation()
	if err != nil {
		return nil, publicError(err)
	}
	return &Constellation{handle: h}, nil
}
