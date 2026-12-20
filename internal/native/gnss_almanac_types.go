package native

const (
	GNSSAlmanacFormatSEMValue  uint32 = 0
	GNSSAlmanacFormatYUMAValue uint32 = 1
)

type GNSSAlmanacParseOptions struct {
	DefaultSystem      uint32
	AutoDetectQZSSPRNs bool
	RolloverModulus    uint32
}

type GNSSAlmanacRecord struct {
	System               uint32
	SatellitePRN         uint8
	FilePRN              uint16
	SVN                  int32
	URA                  int32
	SatelliteConfig      int32
	Health               uint8
	Week                 uint32
	RawWeek              uint32
	TOAS                 float64
	Eccentricity         float64
	InclinationRad       float64
	OmegaDotRadS         float64
	SqrtAMSqrt           float64
	Omega0Rad            float64
	ArgumentOfPerigeeRad float64
	MeanAnomalyRad       float64
	Af0S                 float64
	Af1SS                float64
}

type GNSSAlmanacState struct {
	PositionECEFM [3]float64
	ClockBiasS    float64
	TkS           float64
}
