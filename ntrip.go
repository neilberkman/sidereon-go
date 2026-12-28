package sidereon

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"runtime"
	"strings"
	"sync"
	"time"
	"unsafe"

	"sidereon.dev/go/v4/internal/native"
)

// NTRIPVersion selects the C-generated request wire version.
type NTRIPVersion uint32

const (
	// NTRIPVersionAuto leaves the revision open. An NTRIPClient sends revision 2
	// and repeats the request with revision 1 if the caster answers with neither
	// an NTRIP nor an HTTP response; NTRIPRequestBytes and NewNTRIPMachine, which
	// see no answer, use revision 2.
	NTRIPVersionAuto NTRIPVersion = 0
	// NTRIPVersionRev1 selects NTRIP protocol revision 1.
	NTRIPVersionRev1 NTRIPVersion = NTRIPVersion(native.NTRIPVersionRev1)
	// NTRIPVersionRev2 selects NTRIP protocol revision 2.
	NTRIPVersionRev2 NTRIPVersion = NTRIPVersion(native.NTRIPVersionRev2)
)

// NTRIPState is the C sans-I/O machine state.
type NTRIPState uint32

const (
	// NTRIPStateIdle selects the idle parser state.
	NTRIPStateIdle NTRIPState = NTRIPState(native.NTRIPStateIdle)
	// NTRIPStateAwaitingStatus selects the state waiting for the HTTP status line.
	NTRIPStateAwaitingStatus NTRIPState = NTRIPState(native.NTRIPStateAwaitingStatus)
	// NTRIPStateAwaitingHeaders selects the state waiting for HTTP headers.
	NTRIPStateAwaitingHeaders NTRIPState = NTRIPState(native.NTRIPStateAwaitingHeaders)
	// NTRIPStateStreaming selects the state delivering RTCM payload bytes.
	NTRIPStateStreaming NTRIPState = NTRIPState(native.NTRIPStateStreaming)
	// NTRIPStateSourcetable selects the state parsing an NTRIP sourcetable.
	NTRIPStateSourcetable NTRIPState = NTRIPState(native.NTRIPStateSourcetable)
	// NTRIPStateClosed selects the terminal closed state.
	NTRIPStateClosed NTRIPState = NTRIPState(native.NTRIPStateClosed)
)

// NTRIPEventKind identifies an event emitted by the C machine.
type NTRIPEventKind uint32

const (
	// NTRIPEventConnected identifies a completed caster connection.
	NTRIPEventConnected NTRIPEventKind = NTRIPEventKind(native.NTRIPEventConnected)
	// NTRIPEventPayload identifies a received RTCM payload event.
	NTRIPEventPayload NTRIPEventKind = NTRIPEventKind(native.NTRIPEventPayload)
	// NTRIPEventSourcetable identifies a parsed sourcetable event.
	NTRIPEventSourcetable NTRIPEventKind = NTRIPEventKind(native.NTRIPEventSourcetable)
	// NTRIPEventRejected identifies a caster rejection event.
	NTRIPEventRejected NTRIPEventKind = NTRIPEventKind(native.NTRIPEventRejected)
	// NTRIPEventStreamCorrupted identifies malformed stream content.
	NTRIPEventStreamCorrupted NTRIPEventKind = NTRIPEventKind(native.NTRIPEventStreamCorrupted)
	// NTRIPEventStreamEnded identifies an orderly end-of-stream event.
	NTRIPEventStreamEnded NTRIPEventKind = NTRIPEventKind(native.NTRIPEventStreamEnded)
)

// NTRIPRejectionKind identifies a protocol rejection emitted by C.
type NTRIPRejectionKind uint32

const (
	// NTRIPRejectionNone identifies the absence of a rejection.
	NTRIPRejectionNone NTRIPRejectionKind = NTRIPRejectionKind(native.NTRIPRejectionNone)
	// NTRIPRejectionUnauthorized identifies an HTTP authorization failure.
	NTRIPRejectionUnauthorized NTRIPRejectionKind = NTRIPRejectionKind(native.NTRIPRejectionUnauthorized)
	// NTRIPRejectionMountpointNotFound identifies an unknown caster mountpoint.
	NTRIPRejectionMountpointNotFound NTRIPRejectionKind = NTRIPRejectionKind(native.NTRIPRejectionMountpointNotFound)
	// NTRIPRejectionDigestRequired identifies a caster request for digest authentication.
	NTRIPRejectionDigestRequired NTRIPRejectionKind = NTRIPRejectionKind(native.NTRIPRejectionDigestRequired)
	// NTRIPRejectionCasterError identifies a caster-side protocol error.
	NTRIPRejectionCasterError NTRIPRejectionKind = NTRIPRejectionKind(native.NTRIPRejectionCasterError)
	// NTRIPRejectionUnexpectedContentType identifies an unexpected HTTP content type.
	NTRIPRejectionUnexpectedContentType NTRIPRejectionKind = NTRIPRejectionKind(native.NTRIPRejectionUnexpectedContentType)
	// NTRIPRejectionHTTPError identifies a non-success HTTP response.
	NTRIPRejectionHTTPError NTRIPRejectionKind = NTRIPRejectionKind(native.NTRIPRejectionHTTPError)
	// NTRIPRejectionMalformedHandshake identifies malformed response headers or handshake text.
	NTRIPRejectionMalformedHandshake NTRIPRejectionKind = NTRIPRejectionKind(native.NTRIPRejectionMalformedHandshake)
)

// NTRIPSourcetableAuth identifies an STR authentication field.
type NTRIPSourcetableAuth uint32

const (
	// NTRIPSourcetableAuthNone identifies an STR record with no authentication.
	NTRIPSourcetableAuthNone NTRIPSourcetableAuth = NTRIPSourcetableAuth(native.NTRIPSourcetableAuthNone)
	// NTRIPSourcetableAuthBasic identifies HTTP Basic authentication in an STR record.
	NTRIPSourcetableAuthBasic NTRIPSourcetableAuth = NTRIPSourcetableAuth(native.NTRIPSourcetableAuthBasic)
	// NTRIPSourcetableAuthDigest identifies HTTP Digest authentication in an STR record.
	NTRIPSourcetableAuthDigest NTRIPSourcetableAuth = NTRIPSourcetableAuth(native.NTRIPSourcetableAuthDigest)
	// NTRIPSourcetableAuthOther identifies an authentication scheme outside the standard choices.
	NTRIPSourcetableAuthOther NTRIPSourcetableAuth = NTRIPSourcetableAuth(native.NTRIPSourcetableAuthOther)
)

// NTRIPConfig is the C configuration for a caster. GGAIntervalS is in
// seconds; set HasGGAInterval when a zero interval is intentionally supplied.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type NTRIPConfig struct {
	// Host is the caster hostname or address.
	Host string
	// Port is the caster TCP port; zero selects the native default.
	Port uint16
	// Mountpoint is the caster mountpoint requested by the client.
	Mountpoint string
	// Version selects the NTRIP protocol revision; zero is NTRIPVersionAuto.
	Version NTRIPVersion
	// Username is the username of the login. A Username or Password that is not
	// empty is sent also when HasCredentials is false.
	Username string
	// Password is the password of the login.
	Password string
	// HasCredentials states a login with an empty Username and Password. For a
	// request without a login leave all three at their zero values.
	HasCredentials bool
	// UserAgent is the optional product token sent in the NTRIP request. The
	// default, which applies when it is empty, contains the engine version.
	UserAgent string
	// GGAIntervalS is the interval of the NMEA GGA sentences in seconds.
	GGAIntervalS float64
	// HasGGAInterval states GGAIntervalS when it is zero.
	HasGGAInterval bool
}

func (c NTRIPConfig) native() native.NTRIPConfig {
	c = ntripConfigDefaults.complete(c)
	return native.NTRIPConfig{Host: c.Host, Port: c.Port, Mountpoint: c.Mountpoint, Version: native.NTRIPVersion(c.Version), Username: c.Username, Password: c.Password, HasCredentials: c.HasCredentials, UserAgent: c.UserAgent, GGAIntervalS: c.GGAIntervalS, HasGGAInterval: c.HasGGAInterval}
}

func validateNTRIPConfig(config NTRIPConfig) error {
	for _, field := range []struct {
		name  string
		value string
	}{
		{name: "NTRIP host", value: config.Host},
		{name: "NTRIP mountpoint", value: config.Mountpoint},
		{name: "NTRIP username", value: config.Username},
		{name: "NTRIP password", value: config.Password},
		{name: "NTRIP user agent", value: config.UserAgent},
	} {
		if strings.IndexByte(field.value, 0) >= 0 {
			return fmt.Errorf("sidereon: %s contains an embedded NUL byte", field.name)
		}
	}
	return nil
}

// NTRIPGGAPosition contains decimal-degree coordinates, height in metres, and
// the fix metadata forwarded to C's GGA formatter. Every field is sent as it is:
// a quality of 0 says that there is no fix, and a caster may then send nothing.
// Start with DefaultNTRIPGGAPosition to state the place alone.
type NTRIPGGAPosition struct {
	// LatitudeDeg is the latitude deg in degrees.
	LatitudeDeg float64
	// LongitudeDeg is the longitude deg in degrees.
	LongitudeDeg float64
	// HeightM is the height m in metres.
	HeightM float64
	// FixQuality is the NMEA GGA fix-quality code.
	FixQuality uint8
	// Satellites is the number of satellites used for the GGA position.
	Satellites uint8
	// HDOP is the dimensionless horizontal dilution of precision.
	HDOP float64
}

// NTRIPEvent is a detached C event. Payload and Detail never alias C or a
// network read buffer. Sourcetable is independently owned when present.
type NTRIPEvent struct {
	// Kind is the event or record kind.
	Kind NTRIPEventKind
	// Version is the NTRIP revision associated with the event.
	Version NTRIPVersion
	// Chunked reports whether the HTTP response uses chunked transfer coding.
	Chunked bool
	// HeaderCount is the number of response headers parsed for the event.
	HeaderCount int
	// Payload contains a detached copy; nil means this field is absent.
	Payload []byte
	// SourcetableRecords is the number of STR records in the sourcetable event.
	SourcetableRecords int
	// Rejection identifies why the caster rejected the request.
	Rejection NTRIPRejectionKind
	// HTTPStatus is the HTTP response status code when one was received.
	HTTPStatus uint16
	// Detail contains a detached copy; nil means this field is absent.
	Detail []byte
	// Sourcetable is independently owned by the recipient and must be closed
	// when no longer needed. This obligation also applies to events delivered
	// to an NTRIPClient.Run callback.
	Sourcetable *NTRIPSourcetable
}

// NTRIPStream is a detached typed STR record from a sourcetable.
type NTRIPStream struct {
	// Mountpoint is the STR record's mountpoint name.
	Mountpoint string
	// Identifier is the STR record's station or stream identifier.
	Identifier string
	// Format is the product format.
	Format string
	// FormatDetails describes the RTCM or other payload format.
	FormatDetails string
	// HasCarrier reports whether Carrier identifies the stream's carrier solution.
	HasCarrier bool
	// Carrier is the native STR carrier indicator when HasCarrier is true.
	Carrier uint8
	// NavSystem names the navigation system advertised by the stream.
	NavSystem string
	// Network is the network or operator name from the STR record.
	Network string
	// Country is the country code from the STR record.
	Country string
	// HasLatitudeDeg reports whether LatitudeDeg is populated for the station.
	HasLatitudeDeg bool
	// LatitudeDeg is the latitude deg in degrees.
	LatitudeDeg float64
	// HasLongitudeDeg reports whether LongitudeDeg is populated for the station.
	HasLongitudeDeg bool
	// LongitudeDeg is the longitude deg in degrees.
	LongitudeDeg float64
	// HasNMEARequired reports whether the caster requires NMEA position sentences.
	HasNMEARequired bool
	// NMEARequired reports whether the stream requires periodic GGA sentences.
	NMEARequired bool
	// HasNetworkSolution reports whether NetworkSolution names the network solution.
	HasNetworkSolution bool
	// NetworkSolution reports whether the stream provides a network solution.
	NetworkSolution bool
	// Generator identifies the software or service generating the stream.
	Generator string
	// Compression is the archive compression.
	Compression string
	// Authentication identifies the STR authentication scheme.
	Authentication NTRIPSourcetableAuth
	// HasFee reports whether Fee describes a paid stream.
	HasFee bool
	// Fee reports whether the stream is fee-based when HasFee is true.
	Fee bool
	// HasBitrate reports whether BitrateBPS contains the advertised stream bitrate.
	HasBitrate bool
	// Bitrate is the advertised stream bitrate in bits per second when HasBitrate is true.
	Bitrate uint32
	// Misc contains the free-form miscellaneous STR field.
	Misc string
}

// NTRIPSourcetableSummary contains C's record and STR-stream counts.
type NTRIPSourcetableSummary struct {
	// RecordCount is the number of sourcetable records parsed.
	RecordCount int
	// StreamCount is the number of STR stream records parsed.
	StreamCount int
}

// NTRIPSourcetable owns a read-only C-parsed sourcetable. It is independently
// owned from the event batch that produced it and must be closed by its
// recipient. Summary, Streams, and Text may run concurrently; Close waits for
// active reads, clears the native resource, and is idempotent. Values must not
// be copied after first use.
type NTRIPSourcetable struct {
	_      noCopy
	handle *native.NTRIPSourcetable
}

// NTRIPMachine is a mutable deterministic sans-I/O C protocol state machine.
// Its operations are serialized. Close waits for an active operation, clears
// the native resource, and is idempotent. Values must not be copied after first
// use.
type NTRIPMachine struct {
	_      noCopy
	handle *native.NTRIPMachine
}

// NTRIPRequestBytes returns the exact C-generated request bytes without opening
// a connection.
func NTRIPRequestBytes(config NTRIPConfig) ([]byte, error) {
	if err := validateNTRIPConfig(config); err != nil {
		return nil, err
	}
	data, err := native.NTRIPRequestBytes(config.native())
	return data, publicError(err)
}

// NewNTRIPMachine creates a mutable C protocol machine.
func NewNTRIPMachine(config NTRIPConfig) (*NTRIPMachine, error) {
	if err := validateNTRIPConfig(config); err != nil {
		return nil, err
	}
	handle, err := native.NewNTRIPMachine(config.native())
	if err != nil {
		return nil, publicError(err)
	}
	return &NTRIPMachine{handle: handle}, nil
}

// ParseNTRIPSourcetable parses bytes through the C parser. The input is copied
// into C-owned memory for the duration of the call only; the resulting Go and
// native objects do not retain caller memory.
func ParseNTRIPSourcetable(data []byte) (*NTRIPSourcetable, error) {
	handle, err := native.ParseNTRIPSourcetable(data)
	if err != nil {
		return nil, publicError(err)
	}
	return &NTRIPSourcetable{handle: handle}, nil
}

// Close releases the C machine and is idempotent.
func (m *NTRIPMachine) Close() error {
	if m == nil || m.handle == nil {
		return nil
	}
	m.handle.Close()
	return nil
}

// ConnectionRequest returns the exact C-generated request bytes.
func (m *NTRIPMachine) ConnectionRequest() ([]byte, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	bytes, err := m.handle.ConnectionRequest()
	if err != nil {
		return nil, publicError(err)
	}
	defer bytes.Close()
	data, err := bytes.Bytes()
	return data, publicError(err)
}

// Push feeds one arbitrary network chunk to C and returns detached parser events. The
// input is copied into C-owned memory for the duration of the call only; the
// resulting Go and native objects do not retain caller memory.
func (m *NTRIPMachine) Push(data []byte) ([]NTRIPEvent, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	events, err := m.handle.Push(data)
	if err != nil {
		return nil, publicError(err)
	}
	defer events.Close()
	return copyNTRIPEvents(events)
}

// Finish tells C that the byte stream has ended and returns detached terminal
// events.
func (m *NTRIPMachine) Finish() ([]NTRIPEvent, error) {
	if m == nil || m.handle == nil {
		return nil, ErrClosed
	}
	events, err := m.handle.Finish()
	if err != nil {
		return nil, publicError(err)
	}
	defer events.Close()
	return copyNTRIPEvents(events)
}

// Reset resets the C machine for another connection.
func (m *NTRIPMachine) Reset() error {
	if m == nil || m.handle == nil {
		return ErrClosed
	}
	return publicError(m.handle.Reset())
}

// State returns the current C machine state.
func (m *NTRIPMachine) State() (NTRIPState, error) {
	if m == nil || m.handle == nil {
		return 0, ErrClosed
	}
	state, err := m.handle.State()
	return NTRIPState(state), publicError(err)
}

// TryGGAMessage asks C whether an interval-eligible exact GGA sentence should
// be sent. nowS and utcSecondsOfDay are seconds, with the latter in [0,86400).
func (m *NTRIPMachine) TryGGAMessage(nowS, utcSecondsOfDay float64, position NTRIPGGAPosition) ([]byte, bool, error) {
	if m == nil || m.handle == nil {
		return nil, false, ErrClosed
	}
	bytes, present, err := m.handle.TryGGAMessage(nowS, native.NTRIPGGAPosition{LatitudeDeg: position.LatitudeDeg, LongitudeDeg: position.LongitudeDeg, HeightM: position.HeightM, FixQuality: position.FixQuality, Satellites: position.Satellites, HDOP: position.HDOP}, utcSecondsOfDay)
	if err != nil {
		return nil, false, publicError(err)
	}
	if !present {
		return nil, false, nil
	}
	defer bytes.Close()
	data, err := bytes.Bytes()
	return data, true, publicError(err)
}

func copyNTRIPEvents(events *native.NTRIPEvents) (result []NTRIPEvent, err error) {
	count, err := events.Count()
	if err != nil {
		return nil, publicError(err)
	}
	if count < 0 || uint64(count) > uint64(^uint(0)>>1)/uint64(unsafe.Sizeof(NTRIPEvent{})) {
		return nil, errors.New("sidereon: NTRIP event count is too large to allocate")
	}
	result = make([]NTRIPEvent, count)
	ownedTables := make([]*NTRIPSourcetable, 0)
	defer func() {
		if err == nil {
			return
		}
		for _, table := range ownedTables {
			if table != nil {
				err = errors.Join(err, table.Close())
			}
		}
		for i := range result {
			if result[i].Sourcetable != nil {
				result[i].Sourcetable = nil
			}
		}
		result = nil
	}()
	for i := range result {
		info, infoErr := events.Event(i)
		if infoErr != nil {
			return result, publicError(infoErr)
		}
		result[i] = NTRIPEvent{Kind: NTRIPEventKind(info.Kind), Version: NTRIPVersion(info.Version), Chunked: info.Chunked, HeaderCount: info.HeaderCount, SourcetableRecords: info.SourcetableRecords, Rejection: NTRIPRejectionKind(info.Rejection), HTTPStatus: info.HTTPStatus}
		if info.Kind == native.NTRIPEventPayload {
			result[i].Payload, err = events.Payload(i)
			if err != nil {
				return result, publicError(err)
			}
			if len(result[i].Payload) != info.PayloadLength {
				return result, fmt.Errorf("sidereon: NTRIP payload length changed from %d to %d", info.PayloadLength, len(result[i].Payload))
			}
		}
		result[i].Detail, err = events.Detail(i)
		if err != nil {
			return result, publicError(err)
		}
		if info.Kind == native.NTRIPEventSourcetable {
			table, tableErr := events.Sourcetable(i)
			if tableErr != nil {
				return result, publicError(tableErr)
			}
			result[i].Sourcetable = &NTRIPSourcetable{handle: table}
			ownedTables = append(ownedTables, result[i].Sourcetable)
		}
	}
	return result, nil
}

// Close releases the C sourcetable and is idempotent.
func (t *NTRIPSourcetable) Close() error {
	if t == nil || t.handle == nil {
		return nil
	}
	t.handle.Close()
	return nil
}

// Summary returns C's sourcetable counts and may run concurrently with
// Streams, Text, and other Summary calls.
func (t *NTRIPSourcetable) Summary() (NTRIPSourcetableSummary, error) {
	if t == nil || t.handle == nil {
		return NTRIPSourcetableSummary{}, ErrClosed
	}
	records, streams, err := t.handle.Summary()
	return NTRIPSourcetableSummary{RecordCount: records, StreamCount: streams}, publicError(err)
}

// Streams returns the C-parsed STR records and may run concurrently with
// Summary, Text, and other Streams calls.
func (t *NTRIPSourcetable) Streams() ([]NTRIPStream, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	values, err := t.handle.Streams()
	if err != nil {
		return nil, publicError(err)
	}
	result := make([]NTRIPStream, len(values))
	for i, value := range values {
		result[i] = NTRIPStream{Mountpoint: value.Mountpoint, Identifier: value.Identifier, Format: value.Format, FormatDetails: value.FormatDetails, HasCarrier: value.HasCarrier, Carrier: value.Carrier, NavSystem: value.NavSystem, Network: value.Network, Country: value.Country, HasLatitudeDeg: value.HasLatitudeDeg, LatitudeDeg: value.LatitudeDeg, HasLongitudeDeg: value.HasLongitudeDeg, LongitudeDeg: value.LongitudeDeg, HasNMEARequired: value.HasNMEARequired, NMEARequired: value.NMEARequired, HasNetworkSolution: value.HasNetworkSolution, NetworkSolution: value.NetworkSolution, Generator: value.Generator, Compression: value.Compression, Authentication: NTRIPSourcetableAuth(value.Authentication), HasFee: value.HasFee, Fee: value.Fee, HasBitrate: value.HasBitrate, Bitrate: value.Bitrate, Misc: value.Misc}
	}
	return result, nil
}

// Text serializes the sourcetable through C and may run concurrently with
// Summary, Streams, and other Text calls.
func (t *NTRIPSourcetable) Text() ([]byte, error) {
	if t == nil || t.handle == nil {
		return nil, ErrClosed
	}
	data, err := t.handle.Text()
	return data, publicError(err)
}

// NTRIPDialer is injectable for deterministic transport tests.
type NTRIPDialer func(context.Context, string, string) (net.Conn, error)

// NTRIPClient owns socket/TLS setup and forwards all received bytes to C.
// Dialer, TLSConfig, Timeout, and ReadSize are transport policy; protocol
// bytes and state transitions remain in NTRIPMachine. Timeout must not be
// negative. Negative ReadSize values and
// values above maxNTRIPReadSize (16 MiB) are invalid; zero selects the safe
// defaultNTRIPReadSize value, and positive values up to the maximum are accepted.
type NTRIPClient struct {
	// Config is the copied caster and mountpoint configuration used by the client.
	Config NTRIPConfig
	// TLS selects a TLS connection to the caster.
	TLS bool
	// TLSConfig is the configuration of a TLS connection; nil uses the default
	// one. With TLS false a configuration is refused with StatusInvalidArgument.
	TLSConfig *tls.Config
	// Dialer is the optional network dial function; nil uses the standard dialer.
	Dialer NTRIPDialer
	// Timeout is the longest time for the connection and for each read and write:
	// a stream from which nothing arrives for this time ends with a timeout. Zero
	// selects 30 s unless HasTimeout is set.
	Timeout time.Duration
	// HasTimeout states Timeout when it is zero, for no limit.
	HasTimeout bool
	// Reconnect says how Run connects again after a lost connection. The zero
	// value waits 1 s, then twice as long each time and at most 60 s, without a
	// limit of the number of connections. Connect and Read do not connect again.
	Reconnect NTRIPReconnectPolicy
	// ReadSize is the network read-buffer size in bytes; zero uses the default.
	ReadSize int
}

// NTRIPReconnectPolicy says when NTRIPClient.Run connects again. A field left at
// zero has its default.
type NTRIPReconnectPolicy struct {
	// Disabled makes Run return with the end of its first connection.
	Disabled bool
	// Initial is the wait before the first further connection; zero selects 1 s.
	Initial time.Duration
	// Factor multiplies the wait after each further connection; zero selects 2.
	// Values under 1 are refused.
	Factor float64
	// Max is the longest wait; zero selects 60 s, or Initial if that is longer. It must
	// not be shorter than Initial.
	Max time.Duration
	// MaxReconnects is the largest number of further connections over the whole
	// run; zero sets no limit. Disabled states that there is none.
	MaxReconnects int
}

const (
	defaultNTRIPTimeout          = 30 * time.Second
	defaultNTRIPReconnectInitial = time.Second
	defaultNTRIPReconnectFactor  = 2
	defaultNTRIPReconnectMax     = 60 * time.Second
)

// completed returns the policy with its defaults.
func (p NTRIPReconnectPolicy) completed() (NTRIPReconnectPolicy, error) {
	if p.Disabled {
		if p != (NTRIPReconnectPolicy{Disabled: true}) {
			return p, refusedArgument("NTRIPReconnectPolicy.Disabled conflicts with the other fields")
		}
		return p, nil
	}
	if p.Initial == 0 {
		p.Initial = defaultNTRIPReconnectInitial
	}
	if p.Factor == 0 {
		p.Factor = defaultNTRIPReconnectFactor
	}
	if p.Max == 0 {
		p.Max = max(defaultNTRIPReconnectMax, p.Initial)
	}
	switch {
	case p.Initial < 0:
		return p, refusedArgument("NTRIPReconnectPolicy.Initial must not be negative")
	case !(p.Factor >= 1) || math.IsInf(p.Factor, 0):
		return p, refusedArgument("NTRIPReconnectPolicy.Factor must be a finite number of at least 1")
	case p.Max < p.Initial:
		return p, refusedArgument("NTRIPReconnectPolicy.Max must not be shorter than Initial")
	case p.MaxReconnects < 0:
		return p, refusedArgument("NTRIPReconnectPolicy.MaxReconnects must not be negative")
	}
	return p, nil
}

// wait returns the time before a further connection; before is their number so far.
func (p NTRIPReconnectPolicy) wait(before int) time.Duration {
	wait := float64(p.Initial) * math.Pow(p.Factor, float64(before))
	if !(wait < float64(p.Max)) {
		return p.Max
	}
	return time.Duration(wait)
}

const (
	defaultNTRIPReadSize = 32 << 10

	// maxNTRIPReadSize prevents an option typo from causing a single enormous
	// allocation for every network read.
	maxNTRIPReadSize = 16 << 20
)

type ntripConnectionState struct {
	mu        sync.Mutex
	opMu      sync.Mutex
	conn      net.Conn
	machine   ntripMachine
	closed    bool
	closeErr  error
	closeDone chan struct{}
	timeout   time.Duration
	readSize  int
	// revision1 opens the connection again with revision 1. It is nil when the
	// revision is stated and after the caster has answered.
	revision1 func(context.Context) (net.Conn, ntripMachine, error)
	// cancelOpen ends a running revision1.
	cancelOpen context.CancelFunc
}

// NTRIPConnection owns a network connection and mutable C machine. Read and
// SendGGAMessage are serialized because they mutate the machine. Close first
// interrupts socket I/O, then waits for active operations and releases the C
// machine. Values must not be copied after first use.
type NTRIPConnection struct {
	_       noCopy
	state   *ntripConnectionState
	cleanup runtime.Cleanup
}

type ntripMachine interface {
	Push([]byte) ([]NTRIPEvent, error)
	Finish() ([]NTRIPEvent, error)
	TryGGAMessage(float64, float64, NTRIPGGAPosition) ([]byte, bool, error)
	Close() error
}

func newNTRIPConnection(conn net.Conn, machine ntripMachine, timeout time.Duration, readSize int) *NTRIPConnection {
	state := &ntripConnectionState{conn: conn, machine: machine, timeout: timeout, readSize: readSize, closeDone: make(chan struct{})}
	owner := &NTRIPConnection{state: state}
	owner.cleanup = runtime.AddCleanup(owner, cleanupNTRIPConnection, state)
	return owner
}

func cleanupNTRIPConnection(state *ntripConnectionState) {
	_ = state.close()
}

func (c *NTRIPClient) validate() (int, error) {
	if c == nil {
		return 0, errors.New("sidereon: nil NTRIP client")
	}
	if c.TLSConfig != nil && !c.TLS {
		return 0, refusedArgument("NTRIPClient.TLSConfig applies only with TLS")
	}
	if c.Timeout < 0 {
		return 0, errors.New("sidereon: NTRIP timeout must not be negative")
	}
	readSize := c.ReadSize
	if readSize == 0 {
		readSize = defaultNTRIPReadSize
	}
	if readSize < 0 {
		return 0, errors.New("sidereon: NTRIP read size must not be negative")
	}
	if readSize > maxNTRIPReadSize {
		return 0, fmt.Errorf("sidereon: NTRIP read size must not exceed %d", maxNTRIPReadSize)
	}
	return readSize, nil
}

// Connect dials, optionally performs TLS, creates the C machine, and writes
// its exact connection request before returning. With NTRIPVersionAuto the first
// Read may connect a second time to repeat the request with revision 1.
func (c *NTRIPClient) Connect(ctx context.Context) (*NTRIPConnection, error) {
	if ctx == nil {
		return nil, errors.New("sidereon: nil context")
	}
	readSize, err := c.validate()
	if err != nil {
		return nil, err
	}
	if err := validateNTRIPConfig(c.Config); err != nil {
		return nil, err
	}
	conn, machine, err := c.open(ctx)
	if err != nil {
		return nil, err
	}
	connection := newNTRIPConnection(conn, machine, c.limit(), readSize)
	if c.Config.Version == NTRIPVersionAuto {
		again := *c
		again.Config.Version = NTRIPVersionRev1
		if again.TLSConfig != nil {
			again.TLSConfig = again.TLSConfig.Clone()
		}
		connection.state.revision1 = func(ctx context.Context) (net.Conn, ntripMachine, error) {
			conn, machine, err := again.open(ctx)
			if err != nil {
				return nil, nil, err
			}
			return conn, machine, nil
		}
	}
	return connection, nil
}

// limit returns the timeout of the connection, zero for none.
func (c *NTRIPClient) limit() time.Duration {
	if c.Timeout == 0 && !c.HasTimeout {
		return defaultNTRIPTimeout
	}
	return c.Timeout
}

func (c *NTRIPClient) open(ctx context.Context) (net.Conn, *NTRIPMachine, error) {
	dialer := c.Dialer
	if dialer == nil {
		d := &net.Dialer{}
		dialer = d.DialContext
	}
	port := ntripConfigDefaults.complete(c.Config).Port
	dialCtx := ctx
	var cancel context.CancelFunc
	timeout := c.limit()
	if timeout > 0 {
		dialCtx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}
	conn, err := dialer(dialCtx, "tcp", net.JoinHostPort(c.Config.Host, fmt.Sprint(port)))
	if err != nil {
		if ctx.Err() != nil {
			return nil, nil, errors.Join(ctx.Err(), err, closeConn(conn))
		}
		return nil, nil, errors.Join(err, closeConn(conn))
	}
	if conn == nil {
		return nil, nil, errors.New("sidereon: NTRIP dialer returned a nil connection")
	}
	if c.TLS {
		config := c.TLSConfig
		if config == nil {
			config = &tls.Config{}
		} else {
			config = config.Clone()
		}
		if config.MinVersion < tls.VersionTLS12 {
			config.MinVersion = tls.VersionTLS12
		}
		if config.ServerName == "" {
			config.ServerName = c.Config.Host
		}
		tlsConn := tls.Client(conn, config)
		if err := tlsConn.HandshakeContext(dialCtx); err != nil {
			closeErr := conn.Close()
			if ctx.Err() != nil {
				return nil, nil, errors.Join(ctx.Err(), closeErr)
			}
			return nil, nil, errors.Join(err, closeErr)
		}
		conn = tlsConn
	}
	machine, err := NewNTRIPMachine(c.Config)
	if err != nil {
		return nil, nil, errors.Join(err, conn.Close())
	}
	request, err := machine.ConnectionRequest()
	if err != nil {
		return nil, nil, errors.Join(err, machine.Close(), conn.Close())
	}
	if err := writeWithContext(ctx, conn, request, timeout); err != nil {
		return nil, nil, errors.Join(err, machine.Close(), conn.Close())
	}
	return conn, machine, nil
}

// Read reads one network chunk, feeds it to C, and returns detached parser events. EOF
// is converted into C Finish events and returned alongside io.EOF.
func (c *NTRIPConnection) Read(ctx context.Context) ([]NTRIPEvent, error) {
	if c == nil {
		return nil, ErrClosed
	}
	state := c.state
	if state == nil {
		return nil, ErrClosed
	}
	if ctx == nil {
		return nil, errors.New("sidereon: nil context")
	}
	state.opMu.Lock()
	defer state.opMu.Unlock()
	state.mu.Lock()
	if state.closed || state.conn == nil {
		state.mu.Unlock()
		return nil, ErrClosed
	}
	conn := state.conn
	machine := state.machine
	timeout := state.timeout
	readSize := state.readSize
	state.mu.Unlock()
	if machine == nil {
		return nil, ErrClosed
	}
	events, err := readNTRIPEvents(ctx, state, conn, machine, timeout, readSize)
	if state.revision1 == nil {
		return events, err
	}
	switch revision2Answer(machine, events, err) {
	case ntripAnswerIncomplete:
		return events, err
	case ntripAnswerUnderstood:
		state.revision1 = nil
		return events, err
	}
	if err := state.openRevision1(ctx); err != nil {
		return nil, err
	}
	state.mu.Lock()
	conn, machine = state.conn, state.machine
	state.mu.Unlock()
	if conn == nil || machine == nil {
		return nil, ErrClosed
	}
	return readNTRIPEvents(ctx, state, conn, machine, timeout, readSize)
}

type ntripAnswer int

const (
	ntripAnswerIncomplete ntripAnswer = iota
	ntripAnswerUnderstood
	ntripAnswerForeign
)

// revision2Answer says whether the caster has answered a revision 2 request with
// a response the machine knows. A connection that ends before a complete response
// and a first line that is no NTRIP or HTTP status are foreign.
func revision2Answer(machine ntripMachine, events []NTRIPEvent, err error) ntripAnswer {
	for _, event := range events {
		if event.Kind == NTRIPEventRejected && event.Rejection == NTRIPRejectionMalformedHandshake {
			return ntripAnswerForeign
		}
	}
	if len(events) != 0 {
		return ntripAnswerUnderstood
	}
	reader, ok := machine.(interface{ State() (NTRIPState, error) })
	if !ok {
		return ntripAnswerUnderstood
	}
	state, stateErr := reader.State()
	if stateErr != nil {
		return ntripAnswerUnderstood
	}
	switch state {
	case NTRIPStateIdle, NTRIPStateAwaitingStatus, NTRIPStateAwaitingHeaders:
		if err == io.EOF {
			return ntripAnswerForeign
		}
		return ntripAnswerIncomplete
	default:
		return ntripAnswerUnderstood
	}
}

// openRevision1 replaces the connection with one that asked with revision 1.
func (c *ntripConnectionState) openRevision1(ctx context.Context) error {
	open := c.revision1
	c.revision1 = nil
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return ErrClosed
	}
	c.cancelOpen = cancel
	c.mu.Unlock()
	conn, machine, err := open(ctx)
	c.mu.Lock()
	c.cancelOpen = nil
	if c.closed {
		c.mu.Unlock()
		if err == nil {
			err = errors.Join(machine.Close(), conn.Close())
		} else {
			err = nil
		}
		return errors.Join(ErrClosed, err)
	}
	if err != nil {
		c.mu.Unlock()
		return err
	}
	oldConn, oldMachine := c.conn, c.machine
	c.conn, c.machine = conn, machine
	c.mu.Unlock()
	// The caster has already ended or left the first connection.
	_ = oldConn.Close()
	return oldMachine.Close()
}

func readNTRIPEvents(ctx context.Context, state *ntripConnectionState, conn net.Conn, machine ntripMachine, timeout time.Duration, readSize int) ([]NTRIPEvent, error) {
	buffer := make([]byte, readSize)
	n, err := readWithContext(ctx, conn, buffer, timeout)
	transportErr := withoutEOF(err)
	if n > 0 {
		events, pushErr := machine.Push(buffer[:n])
		if pushErr != nil {
			return nil, ntripJoinErrors(ntripMachineError("push", pushErr), transportErr, closeUndeliveredNTRIPEvents(events, 0))
		}
		if errors.Is(err, io.EOF) {
			return finishNTRIPRead(machine, events, transportErr)
		}
		return events, transportErr
	}
	if errors.Is(err, io.EOF) {
		return finishNTRIPRead(machine, nil, transportErr)
	}
	state.mu.Lock()
	closed := state.closed
	state.mu.Unlock()
	if closed {
		return nil, ErrClosed
	}
	return nil, transportErr
}

func finishNTRIPRead(machine ntripMachine, events []NTRIPEvent, transportErr error) ([]NTRIPEvent, error) {
	finished, finishErr := machine.Finish()
	if finishErr != nil {
		return events, ntripJoinErrors(ntripMachineError("finish", finishErr), transportErr, closeUndeliveredNTRIPEvents(finished, 0))
	}
	if transportErr != nil {
		return append(events, finished...), transportErr
	}
	return append(events, finished...), io.EOF
}

func ntripJoinErrors(values ...error) error {
	var nonNil []error
	for _, value := range values {
		if value != nil {
			nonNil = append(nonNil, value)
		}
	}
	switch len(nonNil) {
	case 0:
		return nil
	case 1:
		return nonNil[0]
	default:
		return errors.Join(nonNil...)
	}
}

func withoutEOF(err error) error {
	if err == nil || !errors.Is(err, io.EOF) {
		return err
	}
	return withoutEOFNode(err)
}

func ntripMachineError(operation string, err error) error {
	if cleaned := withoutEOF(err); cleaned != nil {
		return cleaned
	}
	return fmt.Errorf("sidereon: NTRIP machine %s failed", operation)
}

func withoutEOFNode(err error) error {
	if err == nil {
		return nil
	}
	if !errors.Is(err, io.EOF) {
		return err
	}
	if unwrapper, ok := err.(interface{ Unwrap() []error }); ok {
		children := make([]error, 0, len(unwrapper.Unwrap()))
		for _, child := range unwrapper.Unwrap() {
			if child = withoutEOFNode(child); child != nil {
				children = append(children, child)
			}
		}
		return ntripJoinErrors(children...)
	}
	if unwrapper, ok := err.(interface{ Unwrap() error }); ok {
		return withoutEOFNode(unwrapper.Unwrap())
	}
	return nil
}

func closeConn(conn net.Conn) error {
	if conn == nil {
		return nil
	}
	return conn.Close()
}

// SendGGAMessage asks C to generate and, when due, writes one exact GGA
// sentence. nowS is in seconds on the caller's chosen monotonic scale.
func (c *NTRIPConnection) SendGGAMessage(ctx context.Context, nowS, utcSecondsOfDay float64, position NTRIPGGAPosition) (bool, error) {
	if c == nil {
		return false, ErrClosed
	}
	state := c.state
	if state == nil {
		return false, ErrClosed
	}
	if ctx == nil {
		return false, errors.New("sidereon: nil context")
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	state.opMu.Lock()
	defer state.opMu.Unlock()
	state.mu.Lock()
	if state.closed || state.conn == nil {
		state.mu.Unlock()
		return false, ErrClosed
	}
	conn := state.conn
	machine := state.machine
	timeout := state.timeout
	state.mu.Unlock()
	if machine == nil {
		return false, ErrClosed
	}
	data, present, err := machine.TryGGAMessage(nowS, utcSecondsOfDay, position)
	if err != nil || !present {
		return present, err
	}
	return true, writeWithContext(ctx, conn, data, timeout)
}

// Close closes the socket and machine once. It is safe to call repeatedly.
func (c *NTRIPConnection) Close() error {
	if c == nil {
		return nil
	}
	c.cleanup.Stop()
	if c.state == nil {
		return nil
	}
	return c.state.close()
}

func (c *ntripConnectionState) close() error {
	c.mu.Lock()
	if c.closeDone == nil {
		c.closeDone = make(chan struct{})
	}
	if c.closed {
		done := c.closeDone
		c.mu.Unlock()
		<-done
		c.mu.Lock()
		err := c.closeErr
		c.mu.Unlock()
		return err
	}
	c.closed = true
	conn := c.conn
	c.conn = nil
	if c.cancelOpen != nil {
		c.cancelOpen()
	}
	done := c.closeDone
	c.mu.Unlock()
	var closeErr error
	if conn != nil {
		closeErr = conn.Close()
	}
	c.opMu.Lock()
	c.mu.Lock()
	var machine ntripMachine
	if c.machine != nil {
		machine = c.machine
		c.machine = nil
	}
	c.mu.Unlock()
	if machine != nil {
		closeErr = errors.Join(closeErr, machine.Close())
	}
	c.opMu.Unlock()
	c.mu.Lock()
	c.closeErr = closeErr
	close(done)
	c.mu.Unlock()
	return closeErr
}

// Run connects and delivers detached events. When the connection cannot be made,
// is lost, falls silent for Timeout, ends or carries a corrupted stream, Run
// connects again as Reconnect states; the callback then gets another
// NTRIPEventConnected. Run ends
//
//   - with the error of ctx or of the callback;
//   - with nil after a rejection or a sourcetable, which the callback has received:
//     the caster would answer a repeated request alike;
//   - with an error for a configuration that cannot be used;
//   - after the last connection that Reconnect allows, with its error, or with nil
//     if the caster had ended the stream.
func (c *NTRIPClient) Run(ctx context.Context, callback func(NTRIPEvent) error) (runErr error) {
	if ctx == nil {
		return errors.New("sidereon: nil context")
	}
	if callback == nil {
		return errors.New("sidereon: nil NTRIP event callback")
	}
	if _, err := c.validate(); err != nil {
		return err
	}
	policy, err := c.Reconnect.completed()
	if err != nil {
		return err
	}
	// A configuration that gives no request fails in each connection.
	if _, err := NTRIPRequestBytes(c.Config); err != nil {
		return err
	}
	for reconnects := 0; ; reconnects++ {
		connection, err := c.Connect(ctx)
		if err == nil {
			var final bool
			final, err = c.runConnection(ctx, callback, connection)
			if final {
				return err
			}
		}
		if ended := ctx.Err(); ended != nil {
			if err == nil || errors.Is(err, ended) {
				return ended
			}
			return errors.Join(ended, err)
		}
		if policy.Disabled || policy.MaxReconnects > 0 && reconnects >= policy.MaxReconnects {
			return err
		}
		if err := waitContext(ctx, policy.wait(reconnects), 0); err != nil {
			return err
		}
	}
}

// runConnection delivers the events of one connection. final reports that no
// further connection may follow.
func (c *NTRIPClient) runConnection(ctx context.Context, callback func(NTRIPEvent) error, connection *NTRIPConnection) (final bool, runErr error) {
	defer func() { runErr = errors.Join(runErr, connection.Close()) }()
	for {
		events, readErr := connection.Read(ctx)
		corrupted := false
		for index, event := range events {
			answered := event.Kind == NTRIPEventRejected || event.Kind == NTRIPEventSourcetable
			corrupted = corrupted || event.Kind == NTRIPEventStreamCorrupted
			if callbackErr := callback(event); callbackErr != nil {
				return true, errors.Join(callbackErr, closeUndeliveredNTRIPEvents(events, index+1))
			}
			final = final || answered
		}
		if readErr != nil {
			if readErr == io.EOF {
				return final, nil
			}
			return final, readErr
		}
		if err := ctx.Err(); err != nil {
			return true, err
		}
		if final {
			return true, nil
		}
		if corrupted {
			return false, errors.New("sidereon: the NTRIP stream is corrupted")
		}
	}
}

func closeUndeliveredNTRIPEvents(events []NTRIPEvent, start int) (err error) {
	for i := start; i < len(events); i++ {
		if events[i].Sourcetable != nil {
			err = errors.Join(err, events[i].Sourcetable.Close())
			events[i].Sourcetable = nil
		}
	}
	return err
}

func writeWithContext(ctx context.Context, conn net.Conn, data []byte, timeout time.Duration) (err error) {
	if ctx == nil {
		return errors.New("sidereon: nil context")
	}
	if conn == nil {
		return errors.New("sidereon: nil NTRIP connection")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	deadline := time.Time{}
	if timeout > 0 {
		deadline = time.Now().Add(timeout)
	}
	if ctxDeadline, ok := ctx.Deadline(); ok && (deadline.IsZero() || ctxDeadline.Before(deadline)) {
		deadline = ctxDeadline
	}
	if !deadline.IsZero() {
		if err := conn.SetWriteDeadline(deadline); err != nil {
			return err
		}
	}
	stop := interruptConnOnCancel(ctx, conn, true)
	defer func() {
		cleanupErr := stop()
		if !deadline.IsZero() {
			cleanupErr = errors.Join(cleanupErr, conn.SetWriteDeadline(time.Time{}))
		}
		err = errors.Join(err, cleanupErr)
	}()
	for len(data) != 0 {
		n, writeErr := conn.Write(data)
		if n < 0 || n > len(data) {
			return io.ErrShortWrite
		}
		if writeErr != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return writeErr
		}
		if n == 0 {
			return io.ErrNoProgress
		}
		data = data[n:]
	}
	runtime.KeepAlive(conn)
	return nil
}

// setDeadline sets the deadline of a connection. A pipe whose other end is closed
// refuses it; what it still holds is read then, and the read reports the end.
func setDeadline(set func(time.Time) error, deadline time.Time) error {
	if err := set(deadline); !errors.Is(err, io.ErrClosedPipe) {
		return err
	}
	return nil
}

func readWithContext(ctx context.Context, conn net.Conn, buffer []byte, timeout time.Duration) (n int, err error) {
	if ctx == nil {
		return 0, errors.New("sidereon: nil context")
	}
	if conn == nil {
		return 0, errors.New("sidereon: nil NTRIP connection")
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	deadline := time.Time{}
	if timeout > 0 {
		deadline = time.Now().Add(timeout)
	}
	if ctxDeadline, ok := ctx.Deadline(); ok && (deadline.IsZero() || ctxDeadline.Before(deadline)) {
		deadline = ctxDeadline
	}
	if !deadline.IsZero() {
		if err := setDeadline(conn.SetReadDeadline, deadline); err != nil {
			return 0, err
		}
	}
	stop := interruptConnOnCancel(ctx, conn, false)
	defer func() {
		cleanupErr := stop()
		if !deadline.IsZero() {
			cleanupErr = errors.Join(cleanupErr, setDeadline(conn.SetReadDeadline, time.Time{}))
		}
		err = errors.Join(err, cleanupErr)
	}()
	n, err = conn.Read(buffer)
	if n < 0 || n > len(buffer) {
		return 0, io.ErrShortWrite
	}
	if err != nil && ctx.Err() != nil {
		return n, ctx.Err()
	}
	if n == 0 && err == nil {
		return 0, io.ErrNoProgress
	}
	runtime.KeepAlive(conn)
	return n, err
}

func interruptConnOnCancel(ctx context.Context, conn net.Conn, write bool) func() error {
	if ctx.Done() == nil {
		return func() error { return nil }
	}
	done := make(chan struct{})
	type interruptResult struct {
		err            error
		deadlineForced bool
	}
	stopped := make(chan interruptResult, 1)
	setForcedDeadline := func() interruptResult {
		var err error
		if write {
			err = conn.SetWriteDeadline(time.Now())
		} else {
			err = conn.SetReadDeadline(time.Now())
		}
		return interruptResult{err: err, deadlineForced: err == nil}
	}
	go func() {
		select {
		case <-ctx.Done():
			stopped <- setForcedDeadline()
		case <-done:
			select {
			case <-ctx.Done():
				stopped <- setForcedDeadline()
			default:
				stopped <- interruptResult{}
			}
		}
	}()
	var stopOnce sync.Once
	var stopResult interruptResult
	return func() error {
		stopOnce.Do(func() {
			close(done)
			stopResult = <-stopped
			if stopResult.deadlineForced {
				var clearErr error
				if write {
					clearErr = conn.SetWriteDeadline(time.Time{})
				} else {
					clearErr = conn.SetReadDeadline(time.Time{})
				}
				stopResult.err = errors.Join(stopResult.err, clearErr)
			}
		})
		return stopResult.err
	}
}
