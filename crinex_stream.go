package sidereon

import "sidereon.dev/go/v4/internal/native"

// CRINEXVersion is the version of the compact format of an observation file.
type CRINEXVersion uint32

const (
	// CRINEXVersion1 is the format for RINEX 2.
	CRINEXVersion1 CRINEXVersion = CRINEXVersion(native.CRINEXVersion1Value)
	// CRINEXVersion3 is the format for RINEX 3 and 4.
	CRINEXVersion3 CRINEXVersion = CRINEXVersion(native.CRINEXVersion3Value)
)

// CRINEXEpoch is one epoch or event of a compact observation file. An event has only its
// two kinds of lines.
type CRINEXEpoch struct {
	Event bool
	// EpochLine is the first line of the epoch in the RINEX file, with the satellites
	// after it.
	EpochLine string
	// EventLines are the lines after the first line of an event.
	EventLines []string
	// Clock is the receiver clock offset as the integer that the file has: in units of
	// 1e-12 s for RINEX 3 and 4, and of 1e-9 s for RINEX 2.
	HasClock bool
	Clock    int64
	// Picoseconds are five digits.
	HasPicoseconds bool
	Picoseconds    string
	Satellites     []CRINEXSatellite
}

// CRINEXSatellite holds the observations of one satellite in the order of the header.
type CRINEXSatellite struct {
	// Satellite is as the file writes it. The letter of a RINEX 2 file can be blank.
	Satellite string
	Values    []CRINEXValue
	// Flags are the loss-of-lock and signal-strength digits, two characters for each value.
	Flags string
}

// CRINEXValue is one observation in thousandths of its unit.
type CRINEXValue struct {
	HasValue bool
	Milli    int64
}

// CRINEXStream is a compact (Hatanaka) observation file as a sequence of records. Close
// releases it.
type CRINEXStream struct {
	_      noCopy
	handle *native.CRINEXStream
}

// ParseCRINEXStream reads a compact observation file.
func ParseCRINEXStream(data []byte) (*CRINEXStream, error) {
	handle, err := native.ParseCRINEXStream(data)
	if err != nil {
		return nil, publicError(err)
	}
	return &CRINEXStream{handle: handle}, nil
}

// NewCRINEXStream starts a file without epochs. The last line of the RINEX header is
// END OF HEADER.
func NewCRINEXStream(version CRINEXVersion, header []byte) (*CRINEXStream, error) {
	handle, err := native.NewCRINEXStream(uint32(version), header)
	if err != nil {
		return nil, publicError(err)
	}
	return &CRINEXStream{handle: handle}, nil
}

func (s *CRINEXStream) native() *native.CRINEXStream {
	if s == nil {
		return nil
	}
	return s.handle
}

// Close releases the file. It is safe to call more than once.
func (s *CRINEXStream) Close() error { return publicError(s.native().Close()) }

// Version returns the version of the compact format.
func (s *CRINEXStream) Version() (CRINEXVersion, error) {
	v, err := s.native().Version()
	return CRINEXVersion(v), publicError(err)
}

// EpochCount returns the number of epochs, events included.
func (s *CRINEXStream) EpochCount() (int, error) {
	v, err := s.native().EpochCount()
	return v, publicError(err)
}

// HeaderLines returns the lines of the RINEX header.
func (s *CRINEXStream) HeaderLines() ([]string, error) {
	v, err := s.native().HeaderLines()
	return v, publicError(err)
}

func publicCRINEXEpoch(v native.CRINEXEpoch) CRINEXEpoch {
	epoch := CRINEXEpoch{Event: v.Event, EpochLine: v.EpochLine, EventLines: v.EventLines, HasClock: v.HasClock, Clock: v.Clock, HasPicoseconds: v.HasPicoseconds, Picoseconds: v.Picoseconds}
	for _, satellite := range v.Satellites {
		row := CRINEXSatellite{Satellite: satellite.Satellite, Flags: satellite.Flags, Values: make([]CRINEXValue, len(satellite.Values))}
		for i, value := range satellite.Values {
			row.Values[i] = CRINEXValue(value)
		}
		epoch.Satellites = append(epoch.Satellites, row)
	}
	return epoch
}

// Epoch returns one epoch or event.
func (s *CRINEXStream) Epoch(index int) (CRINEXEpoch, error) {
	v, err := s.native().Epoch(index)
	if err != nil {
		return CRINEXEpoch{}, publicError(err)
	}
	return publicCRINEXEpoch(v), nil
}

// Epochs returns every epoch and event.
func (s *CRINEXStream) Epochs() ([]CRINEXEpoch, error) {
	values, err := s.native().Epochs()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]CRINEXEpoch, len(values))
	for i, v := range values {
		out[i] = publicCRINEXEpoch(v)
	}
	return out, nil
}

// Append adds an epoch or an event at the end. A record that the format cannot hold, or
// that disagrees with its epoch line, is refused and the file stays as it was; so is an
// event with satellites, a clock or picoseconds and an epoch with event lines.
func (s *CRINEXStream) Append(epoch CRINEXEpoch) error {
	if epoch.Event && (epoch.HasClock || epoch.HasPicoseconds || len(epoch.Satellites) > 0) {
		return refusedArgument("CRINEXEpoch: an event has no clock, picoseconds or satellites")
	}
	if !epoch.Event && len(epoch.EventLines) > 0 {
		return refusedArgument("CRINEXEpoch.EventLines: only an event has them")
	}
	v := native.CRINEXEpoch{Event: epoch.Event, EpochLine: epoch.EpochLine, EventLines: epoch.EventLines, HasClock: epoch.HasClock, Clock: epoch.Clock, HasPicoseconds: epoch.HasPicoseconds, Picoseconds: epoch.Picoseconds}
	for _, satellite := range epoch.Satellites {
		row := native.CRINEXSatellite{Satellite: satellite.Satellite, Flags: satellite.Flags, Values: make([]native.CRINEXValue, len(satellite.Values))}
		for i, value := range satellite.Values {
			row.Values[i] = native.CRINEXValue(value)
		}
		v.Satellites = append(v.Satellites, row)
	}
	return publicError(s.native().Append(v))
}

// Encode writes the compact file. EncodeCRINEX makes one from the text of a RINEX file.
func (s *CRINEXStream) Encode() ([]byte, error) {
	v, err := s.native().Encode()
	return v, publicError(err)
}
