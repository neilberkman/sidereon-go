package native

// BiasClockReference holds the observables that the satellite clocks of one system refer to.
type BiasClockReference struct {
	System     uint32
	Obs1, Obs2 string
}

// BiasCodeModelQuery asks for the code bias of an ionosphere-free pair.
type BiasCodeModelQuery struct {
	SatelliteID, Obs1, Obs2      string
	F1Hz, F2Hz                   float64
	ReferenceObs1, ReferenceObs2 string
	HasGLONASSChannel            bool
	GLONASSChannel               int8
	Epoch                        BiasEpoch
	HasTimeScale                 bool
	TimeScale                    uint32
}

// ReceiverBiasQuery asks for the bias of a receiver, or of a satellite and a receiver.
type ReceiverBiasQuery struct {
	Station      string
	System       uint32
	SatelliteID  string
	Epoch        BiasEpoch
	HasTimeScale bool
	TimeScale    uint32
}

// BiasSlopeReference is the epoch that a value refers to.
type BiasSlopeReference struct {
	Kind       uint32
	Start, End BiasEpoch
}

// BiasHeaderRow is a row of a header block.
type BiasHeaderRow struct {
	Keyword, Value string
	Line           int
}

// BiasHeader is the header of a bias product.
type BiasHeader struct {
	HasSINEXHeader             bool
	Texts                      [9]string
	HasCreationEpoch           bool
	CreationEpoch              BiasEpoch
	HasEstimateCount           bool
	EstimateCount              uint64
	FileReference, Description []BiasHeaderRow
	HasDCBMeta                 bool
}

// BiasDCBMeta is the metadata of a CODE DCB product.
type BiasDCBMeta struct {
	Obs1, Obs2        string
	Year              int32
	Month             uint8
	TimeScale         uint32
	HasReceiverSystem bool
	ReceiverSystem    uint32
}

// BiasSINEXHeader is a header line for a set that was not read from Bias-SINEX.
type BiasSINEXHeader struct {
	FileAgency    string
	CreationEpoch BiasEpoch
	DataAgency    string
	HasStart      bool
	Start         BiasEpoch
	HasEnd        bool
	End           BiasEpoch
}

// BiasSourceLine is one line of the input.
type BiasSourceLine struct {
	Number     int
	Role       uint32
	HasIndex   bool
	Index      int
	Terminator uint32
	IsUTF8     bool
	Bytes      []byte
}

// BiasSkippedLine is a data line that was not read as a record.
type BiasSkippedLine struct {
	SourceLine, Number int
	Reason             uint32
	Detail             string
}

// BiasLineCounts holds the number of lines by what the reader made of them.
type BiasLineCounts struct {
	Lines, HeaderFooter, Comments, Blank, BlockDelimiters, InfoRows, Records, Skipped, BlockBody, Other int
}
