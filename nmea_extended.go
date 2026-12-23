package sidereon

import (
	"bytes"
	"encoding/json"

	"sidereon.dev/go/v4/internal/native"
)

// NMEAParseOptions controls proprietary sentence acceptance and checksum requirements for extended NMEA parsing.
type NMEAParseOptions struct {
	// AllowProprietary permits $P proprietary sentences when true.
	AllowProprietary bool
	// HasAllowProprietary reports that AllowProprietary is stated, also when it
	// is false. Otherwise the engine's default applies unless it is true.
	HasAllowProprietary bool
	// RequireChecksum rejects sentences without a *HH checksum when true.
	RequireChecksum bool
}

// NMEAGNS contains all typed fields of an NMEA GNS fix sentence.
type NMEAGNS struct {
	Kind                  string          `json:"kind"`
	Time                  *NMEATime       `json:"time"`
	Latitude              *NMEACoordinate `json:"latitude"`
	Longitude             *NMEACoordinate `json:"longitude"`
	ModeIndicator         string          `json:"mode_indicator"`
	SatellitesUsed        *uint8          `json:"satellites_used"`
	HDOP                  *json.Number    `json:"hdop"`
	AltitudeMSLM          *json.Number    `json:"altitude_msl_m"`
	GeoidSeparationM      *json.Number    `json:"geoid_separation_m"`
	DifferentialAgeS      *json.Number    `json:"differential_age_s"`
	DifferentialStationID *string         `json:"differential_station_id"`
	NavigationalStatus    *string         `json:"navigational_status"`
}

// NMEAHDT contains the true heading field of an NMEA HDT sentence.
type NMEAHDT struct {
	Kind           string       `json:"kind"`
	HeadingTrueDeg *json.Number `json:"heading_true_deg"`
}

// NMEATHS contains the true heading and mode indicator of an NMEA THS sentence.
type NMEATHS struct {
	Kind           string       `json:"kind"`
	HeadingTrueDeg *json.Number `json:"heading_true_deg"`
	Mode           *string      `json:"mode"`
}

// NMEAROT contains the rate of turn and validity status of an NMEA ROT sentence.
type NMEAROT struct {
	Kind             string       `json:"kind"`
	RateOfTurnDegMin *json.Number `json:"rate_of_turn_deg_min"`
	Status           *NMEAStatus  `json:"status"`
}

// NMEAProprietary preserves the manufacturer address and raw comma-separated payload fields of a $P sentence.
type NMEAProprietary struct {
	Kind    string   `json:"kind"`
	Address string   `json:"address"`
	Fields  []string `json:"fields"`
}

// NMEAMessageBody is a tagged union holding one parsed NMEA message body, including GNS, HDT, THS, ROT, and proprietary sentences.
type NMEAMessageBody struct {
	Kind        string           `json:"kind"`
	GGA         *NMEAGGA         `json:"-"`
	RMC         *NMEARMC         `json:"-"`
	GSA         *NMEAGSA         `json:"-"`
	GSV         *NMEAGSV         `json:"-"`
	GST         *NMEAGST         `json:"-"`
	VTG         *NMEAVTG         `json:"-"`
	GLL         *NMEAGLL         `json:"-"`
	ZDA         *NMEAZDA         `json:"-"`
	GNS         *NMEAGNS         `json:"-"`
	HDT         *NMEAHDT         `json:"-"`
	THS         *NMEATHS         `json:"-"`
	ROT         *NMEAROT         `json:"-"`
	Proprietary *NMEAProprietary `json:"-"`
	Raw         json.RawMessage  `json:"-"`
}

// UnmarshalJSON decodes a tagged extended NMEA message body while retaining Raw JSON bytes.
func (body *NMEAMessageBody) UnmarshalJSON(data []byte) error {
	var head struct {
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return err
	}
	*body = NMEAMessageBody{Kind: head.Kind, Raw: append(json.RawMessage(nil), data...)}
	decode := func(target any) error {
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.UseNumber()
		return dec.Decode(target)
	}
	switch head.Kind {
	case "gga":
		body.GGA = new(NMEAGGA)
		return decode(body.GGA)
	case "rmc":
		body.RMC = new(NMEARMC)
		return decode(body.RMC)
	case "gsa":
		body.GSA = new(NMEAGSA)
		return decode(body.GSA)
	case "gsv":
		body.GSV = new(NMEAGSV)
		return decode(body.GSV)
	case "gst":
		body.GST = new(NMEAGST)
		return decode(body.GST)
	case "vtg":
		body.VTG = new(NMEAVTG)
		return decode(body.VTG)
	case "gll":
		body.GLL = new(NMEAGLL)
		return decode(body.GLL)
	case "zda":
		body.ZDA = new(NMEAZDA)
		return decode(body.ZDA)
	case "gns":
		body.GNS = new(NMEAGNS)
		return decode(body.GNS)
	case "hdt":
		body.HDT = new(NMEAHDT)
		return decode(body.HDT)
	case "ths":
		body.THS = new(NMEATHS)
		return decode(body.THS)
	case "rot":
		body.ROT = new(NMEAROT)
		return decode(body.ROT)
	case "proprietary":
		body.Proprietary = new(NMEAProprietary)
		return decode(body.Proprietary)
	default:
		return nil
	}
}

// NMEAMessage holds one parsed NMEA message, its talker, checksum state, and diagnostics.
type NMEAMessage struct {
	// Talker is the two-letter talker identifier when present (nil for proprietary sentences).
	Talker *NMEATalker `json:"talker"`
	// Body holds the typed sentence payload.
	Body NMEAMessageBody `json:"body"`
	// ChecksumPresent reports whether the input sentence included a *HH checksum.
	ChecksumPresent bool `json:"checksum_present"`
	// ChecksumByte holds the decoded checksum byte when ChecksumPresent is true.
	ChecksumByte *uint8 `json:"checksum_byte"`
	// Warnings contains parser warnings recorded while reading the message.
	Warnings []NMEAWarningDiagnostic `json:"warnings"`
	// Skips contains skip diagnostics recorded while reading the message.
	Skips []NMEASkipDiagnostic `json:"skips"`
	// Raw preserves the exact UTF-8 JSON bytes returned by the native parser.
	Raw json.RawMessage `json:"-"`
}

// NMEAVTGWriteOptions supplies fields for WriteNMEAVTG. Nil numeric pointers emit blank fields.
type NMEAVTGWriteOptions struct {
	// Talker is the two-character NMEA talker identifier (for example "GN" or "GP").
	Talker string
	// CourseTrueDeg optionally supplies course over ground in true degrees.
	CourseTrueDeg *float64
	// CourseMagneticDeg optionally supplies course over ground in magnetic degrees.
	CourseMagneticDeg *float64
	// SpeedKn optionally supplies speed over ground in knots.
	SpeedKn *float64
	// SpeedKMH optionally supplies speed over ground in kilometres per hour.
	SpeedKMH *float64
	// FAAMode is an ASCII mode indicator character, or 0 to omit the FAA mode field.
	FAAMode byte
}

// NMEAGSTWriteOptions supplies fields for WriteNMEAGST. Nil pointers emit blank fields.
type NMEAGSTWriteOptions struct {
	// Talker is the two-character NMEA talker identifier (for example "GN" or "GP").
	Talker string
	// Time optionally supplies an HHMMSS[.fraction] UTC time string.
	Time *string
	// RMSRangeResidualM optionally supplies the RMS value of pseudorange residuals in metres.
	RMSRangeResidualM *float64
	// SemiMajorErrorM optionally supplies the error ellipse semi-major axis standard deviation in metres.
	SemiMajorErrorM *float64
	// SemiMinorErrorM optionally supplies the error ellipse semi-minor axis standard deviation in metres.
	SemiMinorErrorM *float64
	// OrientationDeg optionally supplies the semi-major axis orientation in degrees from true north.
	OrientationDeg *float64
	// LatitudeSigmaM optionally supplies the latitude error standard deviation in metres.
	LatitudeSigmaM *float64
	// LongitudeSigmaM optionally supplies the longitude error standard deviation in metres.
	LongitudeSigmaM *float64
	// AltitudeSigmaM optionally supplies the altitude error standard deviation in metres.
	AltitudeSigmaM *float64
}

func nativeNMEAParseOptions(options *NMEAParseOptions) *native.NMEAParseOptions {
	options = nmeaParseOptionsDefaults.completePointer(options)
	if options == nil {
		return nil
	}
	return &native.NMEAParseOptions{
		AllowProprietary: options.AllowProprietary,
		RequireChecksum:  options.RequireChecksum,
	}
}

// ParseNMEAMessageJSON parses one NMEA sentence (including GNS, HDT, THS, ROT, and proprietary payloads)
// and returns the native UTF-8 JSON bytes. Passing nil options allows proprietary messages and missing checksums.
func ParseNMEAMessageJSON(line []byte, options *NMEAParseOptions) ([]byte, error) {
	raw, err := native.NMEAParseMessage(line, nativeNMEAParseOptions(options))
	return raw, publicError(err)
}

// ParseNMEAMessage parses one NMEA sentence (including GNS, HDT, THS, ROT, and proprietary payloads)
// into a typed NMEAMessage while retaining the raw JSON payload.
func ParseNMEAMessage(line []byte, options *NMEAParseOptions) (NMEAMessage, error) {
	raw, err := ParseNMEAMessageJSON(line, options)
	if err != nil {
		return NMEAMessage{}, err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var msg NMEAMessage
	if err := dec.Decode(&msg); err != nil {
		return NMEAMessage{}, err
	}
	msg.Raw = append(json.RawMessage(nil), raw...)
	return msg, nil
}

// RewriteNMEAMessage parses and serializes a GNS, HDT, THS, ROT, VTG, GST, GGA, or proprietary NMEA sentence.
// Passing nil options allows proprietary messages and missing checksums.
func RewriteNMEAMessage(line []byte, options *NMEAParseOptions) (string, error) {
	raw, err := native.NMEARewriteMessage(line, nativeNMEAParseOptions(options))
	return string(raw), publicError(err)
}

// WriteNMEAVTG formats a checksummed NMEA VTG sentence.
func WriteNMEAVTG(options NMEAVTGWriteOptions) (string, error) {
	raw, err := native.WriteNMEAVTG(native.NMEAVTGWriteOptions{
		Talker:            options.Talker,
		CourseTrueDeg:     options.CourseTrueDeg,
		CourseMagneticDeg: options.CourseMagneticDeg,
		SpeedKn:           options.SpeedKn,
		SpeedKMH:          options.SpeedKMH,
		FAAMode:           options.FAAMode,
	})
	return string(raw), publicError(err)
}

// WriteNMEAGST formats a checksummed NMEA GST sentence.
func WriteNMEAGST(options NMEAGSTWriteOptions) (string, error) {
	raw, err := native.WriteNMEAGST(native.NMEAGSTWriteOptions{
		Talker:            options.Talker,
		Time:              options.Time,
		RMSRangeResidualM: options.RMSRangeResidualM,
		SemiMajorErrorM:   options.SemiMajorErrorM,
		SemiMinorErrorM:   options.SemiMinorErrorM,
		OrientationDeg:    options.OrientationDeg,
		LatitudeSigmaM:    options.LatitudeSigmaM,
		LongitudeSigmaM:   options.LongitudeSigmaM,
		AltitudeSigmaM:    options.AltitudeSigmaM,
	})
	return string(raw), publicError(err)
}
