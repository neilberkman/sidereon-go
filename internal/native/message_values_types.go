package native

// NMEAFix has the values that GGA and GNS sentences share; nil is not stated.
type NMEAFix struct {
	UTCSecondsOfDay       *float64
	PositionDeg           *[2]float64
	CoordinateDecimals    uint8
	SatellitesUsed        *uint8
	HDOP                  *float64
	AltitudeMSLM          *float64
	GeoidSeparationM      *float64
	DifferentialAgeS      *float64
	DifferentialStationID *uint16
}

// NMEAAccumulatorOptions has a start date and a limit of sentences.
type NMEAAccumulatorOptions struct {
	HasDate              bool
	Year                 uint16
	Month, Day           uint8
	MaxSentencesPerEpoch int
}

// NTRIPCasterInfo is a CAS record.
type NTRIPCasterInfo struct {
	RecordIndex                   int
	Host                          string
	HasPort                       bool
	Port                          uint16
	Identifier, Operator          string
	HasNMEARequired, NMEARequired bool
	Country                       string
	HasLatitudeDeg                bool
	LatitudeDeg                   float64
	HasLongitudeDeg               bool
	LongitudeDeg                  float64
	FallbackHost                  string
	HasFallbackPort               bool
	FallbackPort                  uint16
	Misc                          string
}

// NTRIPNetworkInfo is a NET record.
type NTRIPNetworkInfo struct {
	RecordIndex                             int
	Identifier, Operator                    string
	Authentication                          uint32
	HasFee, Fee                             bool
	WebNetwork, WebStreams, WebRegistration string
	Misc                                    string
}

// NTRIPRecord is a record of a sourcetable with its texts.
type NTRIPRecord struct {
	Kind   uint32
	Fields []string
}
