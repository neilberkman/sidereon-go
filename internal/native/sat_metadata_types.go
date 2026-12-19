package native

const (
	SatMetadataTechniqueDORISValue uint32 = 0
	SatMetadataTechniqueSLRValue   uint32 = 1
	SatMetadataTechniqueGNSSValue  uint32 = 2
)

// Svn identifies a GNSS spacecraft by constellation and three-digit number.
type Svn struct {
	System uint32
	Number uint16
}

// MetadataEpoch is a UTC year, day-of-year, and second-of-day timestamp.
type MetadataEpoch struct {
	Year        uint16
	DayOfYear   uint16
	SecondOfDay uint32
}

// MetadataValidity is a half-open [Start, End) validity interval.
type MetadataValidity struct {
	HasStart bool
	Start    MetadataEpoch
	HasEnd   bool
	End      MetadataEpoch
}

// SinexHeader carries SINEX satellite metadata header fields.
type SinexHeader struct {
	Version      string
	FileAgency   string
	DataAgency   string
	Line         string
	HasCreated   bool
	Created      MetadataEpoch
	HasDataStart bool
	DataStart    MetadataEpoch
	HasDataEnd   bool
	DataEnd      MetadataEpoch
}

// SatelliteIdentifier is one SATELLITE/IDENTIFIER row.
type SatelliteIdentifier struct {
	SVN         Svn
	HasCOSPARID bool
	COSPARID    string
	HasNORADID  bool
	NORADID     uint32
	HasBlock    bool
	Block       string
	Comment     string
	Line        int
}

// PrnAssignment is one SATELLITE/PRN row.
type PrnAssignment struct {
	SVN      Svn
	Validity MetadataValidity
	PRN      string
	Comment  string
	Line     int
}

// OrbitalSlot is one SATELLITE/PLANE row.
type OrbitalSlot struct {
	SVN      Svn
	Validity MetadataValidity
	Plane    byte
	Slot     string
	Comment  string
	Line     int
}

// SatMetadataFrequencyChannel is one SATELLITE/FREQUENCY_CHANNEL row.
type SatMetadataFrequencyChannel struct {
	SVN      Svn
	Validity MetadataValidity
	Channel  int8
	Line     int
}

// SatelliteMass is one SATELLITE/MASS row.
type SatelliteMass struct {
	SVN      Svn
	Validity MetadataValidity
	MassKg   float64
	Line     int
}

// CenterOfMass is one SATELLITE/COM row.
type CenterOfMass struct {
	SVN       Svn
	Validity  MetadataValidity
	PositionM [3]float64
	Line      int
}

// SatMetadataEccentricity is one SATELLITE/ECCENTRICITY row.
type SatMetadataEccentricity struct {
	SVN       Svn
	Technique uint32
	PositionM [3]float64
	Equipment string
	Comment   string
	Line      int
}

// TransmitPower is one SATELLITE/TX_POWER row.
type TransmitPower struct {
	SVN      Svn
	Validity MetadataValidity
	PowerW   uint16
	Line     int
}

// SatMetadataOtherBlock holds an unmodelled SINEX block verbatim.
type SatMetadataOtherBlock struct {
	Name  string
	Title string
	Line  int
	Lines []string
}

// PrnReassignment describes one PRN reassignment event.
type PrnReassignment struct {
	PRN     string
	Epoch   MetadataEpoch
	FromSVN Svn
	FromEnd MetadataEpoch
	ToSVN   Svn
}

// SatelliteIdentity summarizes a satellite's identity and properties at an epoch.
type SatelliteIdentity struct {
	SVN                  Svn
	HasPRN               bool
	PRN                  string
	HasCOSPARID          bool
	COSPARID             string
	HasNORADID           bool
	NORADID              uint32
	HasBlock             bool
	Block                string
	HasLaunchDate        bool
	LaunchDate           MetadataEpoch
	HasDecommissionEpoch bool
	DecommissionEpoch    MetadataEpoch
	HasMassKg            bool
	MassKg               float64
	HasTxPowerW          bool
	TxPowerW             uint16
	HasFrequencyChannel  bool
	FrequencyChannel     int8
}

// SatMetadataSource holds metadata provenance attached to a dated constellation record.
type SatMetadataSource struct {
	SVN                 Svn
	HasNORADID          bool
	NORADID             uint32
	HasCOSPARID         bool
	COSPARID            string
	HasBlock            bool
	Block               string
	HasFrequencyChannel bool
	FrequencyChannel    int8
}

// DatedConstellationRecord pairs a constellation record with optional metadata sources.
type DatedConstellationRecord struct {
	Record   ConstellationRecord
	Metadata *SatMetadataSource
	Conflict *SatMetadataSource
}
