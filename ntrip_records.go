package sidereon

import "sidereon.dev/go/v4/internal/native"

// FormatNTRIPGGA returns the GGA sentence that a caster takes as the position of a client,
// without a connection. It ends with CR and LF. utcSecondsOfDay is cut to hundredths.
func FormatNTRIPGGA(position NTRIPGGAPosition, utcSecondsOfDay float64) ([]byte, error) {
	value, err := native.FormatNTRIPGGA(native.NTRIPGGAPosition(position), utcSecondsOfDay)
	return value, publicError(err)
}

// NTRIPCaster is a CAS record of a sourcetable. A text of more than 128 bytes is cut, Misc
// at 256; Records gives it in full. A field with a Has flag of false is empty in the table
// or no number.
type NTRIPCaster struct {
	// RecordIndex is the index of the record in Records.
	RecordIndex int
	// Host is the host of the caster.
	Host string
	// HasPort reports whether Port is stated.
	HasPort bool
	// Port is the port of the caster.
	Port uint16
	// Identifier is the name of the caster and Operator the institution that runs it.
	Identifier, Operator string
	// HasNMEARequired reports whether NMEARequired is stated.
	HasNMEARequired bool
	// NMEARequired tells whether the caster takes a GGA message.
	NMEARequired bool
	// Country is the country code.
	Country string
	// HasLatitudeDeg reports whether LatitudeDeg is stated.
	HasLatitudeDeg bool
	// LatitudeDeg is the latitude in degrees.
	LatitudeDeg float64
	// HasLongitudeDeg reports whether LongitudeDeg is stated.
	HasLongitudeDeg bool
	// LongitudeDeg is the longitude in degrees.
	LongitudeDeg float64
	// FallbackHost is the host to use when this one does not answer.
	FallbackHost string
	// HasFallbackPort reports whether FallbackPort is stated.
	HasFallbackPort bool
	// FallbackPort is the port of that host.
	FallbackPort uint16
	// Misc is the rest of the record.
	Misc string
}

// NTRIPNetwork is a NET record of a sourcetable. Texts and flags are as in NTRIPCaster.
type NTRIPNetwork struct {
	// RecordIndex is the index of the record in Records.
	RecordIndex int
	// Identifier is the name of the network and Operator the institution that runs it.
	Identifier, Operator string
	// Authentication is the way in which a client states who it is.
	Authentication NTRIPSourcetableAuth
	// HasFee reports whether Fee is stated.
	HasFee bool
	// Fee tells whether the network costs a fee.
	Fee bool
	// WebNetwork, WebStreams and WebRegistration are the addresses of the pages about the
	// network, its streams and the registration.
	WebNetwork, WebStreams, WebRegistration string
	// Misc is the rest of the record.
	Misc string
}

// NTRIPRecordKind is the type of a record of a sourcetable.
type NTRIPRecordKind uint32

const (
	// NTRIPRecordStream is an STR record.
	NTRIPRecordStream NTRIPRecordKind = NTRIPRecordKind(native.NTRIPRecordStreamValue)
	// NTRIPRecordCaster is a CAS record.
	NTRIPRecordCaster NTRIPRecordKind = NTRIPRecordKind(native.NTRIPRecordCasterValue)
	// NTRIPRecordNetwork is a NET record.
	NTRIPRecordNetwork NTRIPRecordKind = NTRIPRecordKind(native.NTRIPRecordNetworkValue)
	// NTRIPRecordOther is a record of another type.
	NTRIPRecordOther NTRIPRecordKind = NTRIPRecordKind(native.NTRIPRecordOtherValue)
)

// NTRIPRecord is a record of a sourcetable with its texts in full.
type NTRIPRecord struct {
	// Kind is the type of the record.
	Kind NTRIPRecordKind
	// Fields are the texts between the semicolons. The first is the type, such as "STR" or
	// the tag of a record of another type. They are those that Text writes: a number is in
	// its shortest form, 40 for 40.0.
	Fields []string
}

// Casters returns the caster records.
func (t *NTRIPSourcetable) Casters() ([]NTRIPCaster, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	rows, err := t.handle.Casters()
	return orbitMap(rows, func(row native.NTRIPCasterInfo) NTRIPCaster { return NTRIPCaster(row) }), publicError(err)
}

// Networks returns the network records.
func (t *NTRIPSourcetable) Networks() ([]NTRIPNetwork, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	rows, err := t.handle.Networks()
	return orbitMap(rows, func(row native.NTRIPNetworkInfo) NTRIPNetwork {
		return NTRIPNetwork{
			RecordIndex: row.RecordIndex, Identifier: row.Identifier, Operator: row.Operator, Authentication: NTRIPSourcetableAuth(row.Authentication),
			HasFee: row.HasFee, Fee: row.Fee, WebNetwork: row.WebNetwork, WebStreams: row.WebStreams, WebRegistration: row.WebRegistration, Misc: row.Misc,
		}
	}), publicError(err)
}

// Records returns all records in the order of the table.
func (t *NTRIPSourcetable) Records() ([]NTRIPRecord, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	rows, err := t.handle.Records()
	return orbitMap(rows, func(row native.NTRIPRecord) NTRIPRecord {
		return NTRIPRecord{Kind: NTRIPRecordKind(row.Kind), Fields: row.Fields}
	}), publicError(err)
}
