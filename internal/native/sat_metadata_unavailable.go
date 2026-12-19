//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

// SatelliteMetadata is unavailable when built without native support.
type SatelliteMetadata struct{}

// SatelliteIdentityList is unavailable when built without native support.
type SatelliteIdentityList struct{}

// DatedCatalog is unavailable when built without native support.
type DatedCatalog struct{}

func SvnNew(uint32, uint16) (Svn, error) { return Svn{}, ErrUnavailable }
func SvnParse([]byte) (Svn, error)       { return Svn{}, ErrUnavailable }
func SvnFormat(Svn) (string, error)      { return "", ErrUnavailable }
func MetadataEpochNew(uint16, uint16, uint32) (MetadataEpoch, error) {
	return MetadataEpoch{}, ErrUnavailable
}
func MetadataEpochFromCalendar(uint16, uint8, uint8, uint32) (MetadataEpoch, error) {
	return MetadataEpoch{}, ErrUnavailable
}
func MetadataEpochFromUTCUnixUS(int64) (MetadataEpoch, error) {
	return MetadataEpoch{}, ErrUnavailable
}
func MetadataEpochToUTCUnixUS(MetadataEpoch) (int64, error) { return 0, ErrUnavailable }
func MetadataEpochCalendarDate(MetadataEpoch) (uint16, uint8, uint8, error) {
	return 0, 0, 0, ErrUnavailable
}
func MetadataEpochParse([]byte) (MetadataEpoch, error)  { return MetadataEpoch{}, ErrUnavailable }
func MetadataEpochFormat(MetadataEpoch) (string, error) { return "", ErrUnavailable }
func MetadataValidityContains(MetadataValidity, MetadataEpoch) (bool, error) {
	return false, ErrUnavailable
}

func ParseSatelliteMetadata([]byte) (*SatelliteMetadata, error) { return nil, ErrUnavailable }
func (*SatelliteMetadata) Close() error                         { return nil }
func (*SatelliteMetadata) Header() (SinexHeader, error)         { return SinexHeader{}, ErrUnavailable }
func (*SatelliteMetadata) IdentifierCount() (int, error)        { return 0, ErrUnavailable }
func (*SatelliteMetadata) IdentifierAt(int) (SatelliteIdentifier, error) {
	return SatelliteIdentifier{}, ErrUnavailable
}
func (*SatelliteMetadata) IdentifierIndex(Svn) (int, bool, error) { return 0, false, ErrUnavailable }
func (*SatelliteMetadata) PRNAssignments() ([]PrnAssignment, error) {
	return nil, ErrUnavailable
}
func (*SatelliteMetadata) OrbitalSlots() ([]OrbitalSlot, error) { return nil, ErrUnavailable }
func (*SatelliteMetadata) OrbitalSlotAt(Svn, MetadataEpoch) (int, bool, error) {
	return 0, false, ErrUnavailable
}
func (*SatelliteMetadata) FrequencyChannels() ([]SatMetadataFrequencyChannel, error) {
	return nil, ErrUnavailable
}
func (*SatelliteMetadata) FrequencyChannelAt(Svn, MetadataEpoch) (int8, bool, error) {
	return 0, false, ErrUnavailable
}
func (*SatelliteMetadata) Masses() ([]SatelliteMass, error) { return nil, ErrUnavailable }
func (*SatelliteMetadata) MassKgAt(Svn, MetadataEpoch) (float64, bool, error) {
	return 0, false, ErrUnavailable
}
func (*SatelliteMetadata) CentersOfMass() ([]CenterOfMass, error) { return nil, ErrUnavailable }
func (*SatelliteMetadata) CenterOfMassAt(Svn, MetadataEpoch) ([3]float64, bool, error) {
	return [3]float64{}, false, ErrUnavailable
}
func (*SatelliteMetadata) Eccentricities() ([]SatMetadataEccentricity, error) {
	return nil, ErrUnavailable
}
func (*SatelliteMetadata) EccentricitiesOf(Svn) ([]int, error)      { return nil, ErrUnavailable }
func (*SatelliteMetadata) TransmitPowers() ([]TransmitPower, error) { return nil, ErrUnavailable }
func (*SatelliteMetadata) TxPowerWAt(Svn, MetadataEpoch) (uint16, bool, error) {
	return 0, false, ErrUnavailable
}
func (*SatelliteMetadata) OtherBlockCount() (int, error) { return 0, ErrUnavailable }
func (*SatelliteMetadata) OtherBlock(int) (SatMetadataOtherBlock, error) {
	return SatMetadataOtherBlock{}, ErrUnavailable
}
func (*SatelliteMetadata) PRNAt(Svn, MetadataEpoch) (string, bool, error) {
	return "", false, ErrUnavailable
}
func (*SatelliteMetadata) SVNAt(string, MetadataEpoch) (Svn, bool, error) {
	return Svn{}, false, ErrUnavailable
}
func (*SatelliteMetadata) PRNHistory(string) ([]PrnAssignment, error) {
	return nil, ErrUnavailable
}
func (*SatelliteMetadata) PRNReassignments(MetadataEpoch, MetadataEpoch) ([]PrnReassignment, error) {
	return nil, ErrUnavailable
}
func (*SatelliteMetadata) COSPARID(Svn) (string, bool, error) { return "", false, ErrUnavailable }
func (*SatelliteMetadata) NORADID(Svn) (uint32, bool, error)  { return 0, false, ErrUnavailable }
func (*SatelliteMetadata) Block(Svn) (string, bool, error)    { return "", false, ErrUnavailable }
func (*SatelliteMetadata) LaunchDate(Svn) (MetadataEpoch, bool, error) {
	return MetadataEpoch{}, false, ErrUnavailable
}
func (*SatelliteMetadata) DecommissionEpoch(Svn) (MetadataEpoch, bool, error) {
	return MetadataEpoch{}, false, ErrUnavailable
}
func (*SatelliteMetadata) SVNForCOSPARID([]byte) (Svn, bool, error) {
	return Svn{}, false, ErrUnavailable
}
func (*SatelliteMetadata) SVNForNORADID(uint32) (Svn, bool, error) {
	return Svn{}, false, ErrUnavailable
}
func (*SatelliteMetadata) IdentityAt(Svn, MetadataEpoch) (SatelliteIdentity, bool, error) {
	return SatelliteIdentity{}, false, ErrUnavailable
}
func (*SatelliteMetadata) IdentityForPRNAt(string, MetadataEpoch) (SatelliteIdentity, bool, error) {
	return SatelliteIdentity{}, false, ErrUnavailable
}
func (*SatelliteMetadata) SatellitesAt(MetadataEpoch) (*SatelliteIdentityList, error) {
	return nil, ErrUnavailable
}

func (*SatelliteIdentityList) Close() error        { return nil }
func (*SatelliteIdentityList) Count() (int, error) { return 0, ErrUnavailable }
func (*SatelliteIdentityList) At(int) (SatelliteIdentity, error) {
	return SatelliteIdentity{}, ErrUnavailable
}

func ConstellationFromSatMetadataAt(uint32, *SatelliteMetadata, MetadataEpoch) (*DatedCatalog, error) {
	return nil, ErrUnavailable
}
func (*Constellation) MergeSatMetadataAt(*SatelliteMetadata, MetadataEpoch) (*DatedCatalog, error) {
	return nil, ErrUnavailable
}
func (*DatedCatalog) Close() error { return nil }
func (*DatedCatalog) Epoch() (MetadataEpoch, bool, error) {
	return MetadataEpoch{}, false, ErrUnavailable
}
func (*DatedCatalog) RecordCount() (int, error) { return 0, ErrUnavailable }
func (*DatedCatalog) RecordAt(int) (DatedConstellationRecord, error) {
	return DatedConstellationRecord{}, ErrUnavailable
}
func (*DatedCatalog) WithoutNORADID() ([]Svn, error)           { return nil, ErrUnavailable }
func (*DatedCatalog) ToConstellation() (*Constellation, error) { return nil, ErrUnavailable }
