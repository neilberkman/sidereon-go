package native

// NativeIonoCorrections holds the broadcast ionosphere coefficients of a file.
type NativeIonoCorrections struct {
	GPSPresent     bool
	GPSAlpha       [4]float64
	GPSBeta        [4]float64
	BeiDouPresent  bool
	BeiDouAlpha    [4]float64
	BeiDouBeta     [4]float64
	GalileoPresent bool
	GalileoAI0     float64
	GalileoAI1     float64
	GalileoAI2     float64

	HasGalileoDisturbanceFlags bool
	GalileoDisturbanceFlags    float64
	QZSSPresent                bool
	QZSSAlpha                  [4]float64
	QZSSBeta                   [4]float64
	NavICPresent               bool
	NavICAlpha                 [4]float64
	NavICBeta                  [4]float64
	BeiDouBDGIMPresent         bool
	BeiDouBDGIM                [9]float64
}

// NavDeparture is a departure from the format, or a block that was left out.
type NavDeparture struct {
	Line      int
	Satellite string
	Kind      uint32
	Message   string
}

// NativeSbasRecord is an SBAS navigation record.
type NativeSbasRecord struct {
	SatelliteID          string
	Epoch                NativeNavEpoch
	AF0S, AF1SPerS       float64
	HasMessageFrameTimeS bool
	MessageFrameTimeS    float64
	PositionM            [3]float64
	VelocityMPerS        [3]float64
	AccelerationMPerS2   [3]float64
	Health               float64
	HasURAM              bool
	URAM                 float64
	HasIODN              bool
	IODN                 float64
}

// GlonassRecordValues follow from the fields of a GLONASS record.
type GlonassRecordValues struct {
	IsHealthy                     bool
	ToeGPSTJ2000S                 float64
	HasSingleFrequencyGroupDelayS bool
	SingleFrequencyGroupDelayS    float64
	HasL1L2GroupDelayS            bool
	L1L2GroupDelayS               float64
	HasMessageFrameTimeS          bool
	MessageFrameTimeS             float64
	HasStatusFlags                bool
	StatusFlags                   uint32
	HasHealthFlags                bool
	HealthFlags                   uint32
}
