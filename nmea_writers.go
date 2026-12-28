package sidereon

import "sidereon.dev/go/v4/internal/native"

// NMEAPosition is a position of a sentence in degrees.
type NMEAPosition struct {
	// LatitudeDeg is the latitude.
	LatitudeDeg float64
	// LongitudeDeg is the longitude, positive east.
	LongitudeDeg float64
}

// NMEAFixFields has the values that GGA and GNS sentences share. The field of a nil value is
// empty in the sentence.
type NMEAFixFields struct {
	// UTCSecondsOfDay is the UTC second of the day, cut to hundredths.
	UTCSecondsOfDay *float64
	// Position is the latitude and the longitude.
	Position *NMEAPosition
	// CoordinateDecimals is the number of digits after the decimal point of the minutes of
	// the coordinates, 0 to 9. Nil takes that of DefaultNMEAGGAOptions.
	CoordinateDecimals *uint8
	// SatellitesUsed is the number of satellites in use, 0 to 99.
	SatellitesUsed *uint8
	// HDOP is the horizontal dilution of precision.
	HDOP *float64
	// AltitudeMSLM is the altitude above mean sea level in metres. The ellipsoidal height is
	// this plus the geoid separation.
	AltitudeMSLM *float64
	// GeoidSeparationM is the height of the geoid above the ellipsoid in metres.
	GeoidSeparationM *float64
	// DifferentialAgeS is the age of the differential corrections in seconds.
	DifferentialAgeS *float64
	// DifferentialStationID is the number of the reference station, 0 to 9999.
	DifferentialStationID *uint16
}

func nativeNMEAFix(fields NMEAFixFields) (native.NMEAFix, error) {
	fix := native.NMEAFix{
		UTCSecondsOfDay: fields.UTCSecondsOfDay, SatellitesUsed: fields.SatellitesUsed, HDOP: fields.HDOP, AltitudeMSLM: fields.AltitudeMSLM,
		GeoidSeparationM: fields.GeoidSeparationM, DifferentialAgeS: fields.DifferentialAgeS, DifferentialStationID: fields.DifferentialStationID,
	}
	if fields.Position != nil {
		fix.PositionDeg = &[2]float64{fields.Position.LatitudeDeg, fields.Position.LongitudeDeg}
	}
	if fields.CoordinateDecimals != nil {
		fix.CoordinateDecimals = *fields.CoordinateDecimals
		return fix, nil
	}
	defaults, err := native.NMEAGGAOptionsInit()
	fix.CoordinateDecimals = defaults.CoordinateDecimals
	return fix, err
}

// NMEAGGAFields has the fields of a GGA sentence.
type NMEAGGAFields struct {
	// Talker is the talker identifier of two characters, such as "GP" or "GN".
	Talker string
	// Fix has the time, the position and the corrections.
	Fix NMEAFixFields
	// Quality is the fix quality: 0 none, 1 autonomous, 2 differential, 4 fixed and 5 float
	// ambiguities, and the others of the standard. Nil leaves the field empty.
	Quality *uint32
}

// WriteNMEAGGAFields writes a GGA sentence with the altitude above mean sea level and the
// geoid separation apart. WriteNMEAGGA puts an ellipsoidal height in the field of the
// altitude and 0 in that of the separation.
func WriteNMEAGGAFields(fields NMEAGGAFields) (string, error) {
	fix, err := nativeNMEAFix(fields.Fix)
	if err != nil {
		return "", publicError(err)
	}
	text, err := native.WriteNMEAGGAFields(fields.Talker, fix, fields.Quality)
	return text, publicError(err)
}

// NMEAGNSFields has the fields of a GNS sentence.
type NMEAGNSFields struct {
	// Talker is the talker identifier of two characters, such as "GN".
	Talker string
	// Fix has the time, the position and the corrections.
	Fix NMEAFixFields
	// ModeIndicator has the modes of GPS, GLONASS, Galileo, BeiDou, QZSS and NavIC, one
	// capital letter each: N none, A autonomous, D differential, P precise, R fixed and F
	// float ambiguities, E estimated, M manual, S simulator.
	ModeIndicator string
	// NavigationalStatus is a letter such as S, C, U or V; 0 leaves it out.
	NavigationalStatus byte
}

// WriteNMEAGNS writes a GNS sentence.
func WriteNMEAGNS(fields NMEAGNSFields) (string, error) {
	fix, err := nativeNMEAFix(fields.Fix)
	if err != nil {
		return "", publicError(err)
	}
	text, err := native.WriteNMEAGNS(fields.Talker, fix, fields.ModeIndicator, fields.NavigationalStatus)
	return text, publicError(err)
}

// WriteNMEAHDT writes an HDT sentence, the true heading in degrees. The field of a nil
// heading is empty.
func WriteNMEAHDT(talker string, headingTrueDeg *float64) (string, error) {
	text, err := native.WriteNMEAHDT(talker, headingTrueDeg)
	return text, publicError(err)
}

// WriteNMEATHS writes a THS sentence, the true heading with its mode: A autonomous, E
// estimated, M manual, S simulator, V not valid; 0 leaves the mode empty.
func WriteNMEATHS(talker string, headingTrueDeg *float64, mode byte) (string, error) {
	text, err := native.WriteNMEATHS(talker, headingTrueDeg, mode)
	return text, publicError(err)
}

// WriteNMEAROT writes a ROT sentence, the rate of turn in degrees per minute, negative to
// port. The status is A for valid and V for not valid; 0 leaves it empty.
func WriteNMEAROT(talker string, rateOfTurnDegMin *float64, status byte) (string, error) {
	text, err := native.WriteNMEAROT(talker, rateOfTurnDegMin, status)
	return text, publicError(err)
}

// WriteNMEAProprietary writes a proprietary sentence. The address is the text after the
// dollar sign, a P with the code of the maker and the type, such as "PUBX". Without
// withChecksum the sentence has none.
func WriteNMEAProprietary(address string, fields []string, withChecksum bool) (string, error) {
	text, err := native.WriteNMEAProprietary(address, fields, withChecksum)
	return text, publicError(err)
}

// NMEAAccumulatorOptions has the options of an accumulator.
//
// A zero in a field without a flag counts as not stated: the engine's default applies.
type NMEAAccumulatorOptions struct {
	// Date is the date of the first epoch. Sentences such as GGA have a time without a
	// date: their epochs take this date until a sentence states one, and the next day after
	// midnight. Nil states none.
	Date *NMEADate
	// MaxSentencesPerEpoch is the number of sentences after which an epoch is closed with a
	// warning, at least 16.
	MaxSentencesPerEpoch int
}

// DefaultNMEAAccumulatorOptions returns the options of NewNMEAAccumulator: no date and the
// limit of the engine.
func DefaultNMEAAccumulatorOptions() (NMEAAccumulatorOptions, error) {
	value, err := native.NMEAAccumulatorOptionsDefault()
	return NMEAAccumulatorOptions{MaxSentencesPerEpoch: value.MaxSentencesPerEpoch}, publicError(err)
}

// NewNMEAAccumulatorWithOptions creates an accumulator with a start date and a limit of
// sentences for an epoch. Nil options are the defaults.
func NewNMEAAccumulatorWithOptions(options *NMEAAccumulatorOptions) (*NMEAAccumulator, error) {
	if options == nil {
		options = &NMEAAccumulatorOptions{}
	}
	options = nmeaAccumulatorOptionsDefaults.completePointer(options)
	input := native.NMEAAccumulatorOptions{MaxSentencesPerEpoch: options.MaxSentencesPerEpoch}
	if options.Date != nil {
		input.HasDate, input.Year, input.Month, input.Day = true, options.Date.Year, options.Date.Month, options.Date.Day
	}
	handle, err := native.NewNMEAAccumulatorWithOptions(input)
	if err != nil {
		return nil, publicError(err)
	}
	return &NMEAAccumulator{handle: handle}, nil
}
