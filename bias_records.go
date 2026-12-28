package sidereon

import "sidereon.dev/go/v4/internal/native"

// BiasClockReference holds the observables that the satellite clocks of a bias product
// refer to, for one system.
type BiasClockReference struct {
	// System is the system.
	System GNSSSystem
	// Obs1 and Obs2 are observable codes, as C1W and C2W; empty where the product leaves
	// them blank.
	Obs1, Obs2 string
}

// ClockReferences returns the observables that the satellite clocks refer to, one entry
// for each system that the product declares without a contradiction. A CODE DCB set has
// none.
func (s *BiasSet) ClockReferences() ([]BiasClockReference, error) {
	if s == nil {
		return nil, ErrClosed
	}
	values, err := s.native.ClockReferences()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]BiasClockReference, len(values))
	for i, value := range values {
		out[i] = BiasClockReference{System: GNSSSystem(value.System), Obs1: value.Obs1, Obs2: value.Obs2}
	}
	return out, nil
}

// BiasIonosphereFreeCoefficients returns the factors of the ionosphere-free combination
// of two carriers, alpha for the first and beta for the second. Their sum is one.
// Frequencies that are not positive or that are equal are refused.
func BiasIonosphereFreeCoefficients(f1Hz, f2Hz float64) (alpha, beta float64, err error) {
	alpha, beta, err = native.BiasIonosphereFreeCoefficients(f1Hz, f2Hz)
	return alpha, beta, publicError(err)
}

// BiasCodeModelQuery asks for the code bias of an ionosphere-free pair against the pair
// that the satellite clocks refer to.
type BiasCodeModelQuery struct {
	// SatelliteID is the satellite.
	SatelliteID string
	// Obs1 and Obs2 are the observables of the pair used, as C1C and C2L.
	Obs1, Obs2 string
	// F1Hz and F2Hz are the carrier frequencies of Obs1 and Obs2 in hertz.
	F1Hz, F2Hz float64
	// ReferenceObs1 and ReferenceObs2 are the observables of the clock reference, see
	// BiasSet.ClockReferences.
	ReferenceObs1, ReferenceObs2 string
	// HasGLONASSChannel states GLONASSChannel when it is zero.
	HasGLONASSChannel bool
	// GLONASSChannel is the frequency channel of a GLONASS satellite. It is refused for a
	// satellite of another system.
	GLONASSChannel int8
	// Epoch is the epoch of the bias.
	Epoch BiasEpoch
	// HasTimeScale states TimeScale when it is UTC.
	HasTimeScale bool
	// TimeScale is the time scale of Epoch. Without it Epoch is on the scale of the
	// product.
	TimeScale TimeScale
}

// CodeBiasModelM returns the code bias in metres of an ionosphere-free pair relative to
// that of the clock reference pair. A pair that is the reference has zero. The absolute
// biases of the four observables are used where the product has them all, and otherwise
// its differential biases.
func (s *BiasSet) CodeBiasModelM(query BiasCodeModelQuery) (BiasLookup, error) {
	if s == nil {
		return BiasLookup{}, ErrClosed
	}
	query = stated(query)
	value, err := s.native.CodeBiasModelM(native.BiasCodeModelQuery{
		SatelliteID: query.SatelliteID, Obs1: query.Obs1, Obs2: query.Obs2, F1Hz: query.F1Hz, F2Hz: query.F2Hz,
		ReferenceObs1: query.ReferenceObs1, ReferenceObs2: query.ReferenceObs2,
		HasGLONASSChannel: query.HasGLONASSChannel, GLONASSChannel: query.GLONASSChannel,
		Epoch: nativeBiasEpoch(query.Epoch), HasTimeScale: query.HasTimeScale, TimeScale: uint32(query.TimeScale),
	})
	return publicBiasLookup(value), publicError(err)
}

// ReceiverBiasQuery asks for the bias of a receiver.
type ReceiverBiasQuery struct {
	// Station is the station as the product names it. A bare four-character code also
	// finds the longer names that carry it, and the reverse.
	Station string
	// System is the system of the signals.
	System GNSSSystem
	// SatelliteID is a satellite of System for the bias of this satellite and the
	// receiver together. Empty asks for the bias of the receiver alone.
	SatelliteID string
	// Epoch is the epoch of the bias.
	Epoch BiasEpoch
	// HasTimeScale states TimeScale when it is UTC.
	HasTimeScale bool
	// TimeScale is the time scale of Epoch. Without it Epoch is on the scale of the
	// product.
	TimeScale TimeScale
}

func (s *BiasSet) receiverCodeBias(query ReceiverBiasQuery, observation1 string, observation2 *string) (BiasLookup, error) {
	if s == nil {
		return BiasLookup{}, ErrClosed
	}
	query = stated(query)
	value, err := s.native.ReceiverCodeBiasSeconds(native.ReceiverBiasQuery{
		Station: query.Station, System: uint32(query.System), SatelliteID: query.SatelliteID,
		Epoch: nativeBiasEpoch(query.Epoch), HasTimeScale: query.HasTimeScale, TimeScale: uint32(query.TimeScale),
	}, observation1, observation2)
	return publicBiasLookup(value), publicError(err)
}

// ReceiverCodeOSBLookup returns the absolute code bias of a receiver in seconds. Stations
// that answer for one another with different values give BiasLookupAmbiguous.
func (s *BiasSet) ReceiverCodeOSBLookup(query ReceiverBiasQuery, observation string) (BiasLookup, error) {
	return s.receiverCodeBias(query, observation, nil)
}

// ReceiverCodeDSBLookup returns the differential code bias of a receiver in seconds, that
// of observation1 minus that of observation2. See ReceiverCodeOSBLookup.
func (s *BiasSet) ReceiverCodeDSBLookup(query ReceiverBiasQuery, observation1, observation2 string) (BiasLookup, error) {
	return s.receiverCodeBias(query, observation1, &observation2)
}

// BiasSlopeReferenceKind says which epoch a value with a slope refers to.
type BiasSlopeReferenceKind uint32

const (
	// BiasSlopeReferenceMidpoint is the middle between the start and the end.
	BiasSlopeReferenceMidpoint BiasSlopeReferenceKind = 0
	// BiasSlopeReferenceStart is the start; the product states no end.
	BiasSlopeReferenceStart BiasSlopeReferenceKind = 1
	// BiasSlopeReferenceEnd is the end; the product states no start.
	BiasSlopeReferenceEnd BiasSlopeReferenceKind = 2
	// BiasSlopeReferenceUndefined means that the product states neither.
	BiasSlopeReferenceUndefined BiasSlopeReferenceKind = 3
)

// BiasSlopeReference is the epoch that the value of a record and its slope refer to. An
// epoch that Kind does not name is zero.
type BiasSlopeReference struct {
	Kind BiasSlopeReferenceKind
	// Start is the start of the interval, for the midpoint and the start.
	Start BiasEpoch
	// End is the end of the interval, for the midpoint and the end.
	End BiasEpoch
}

func publicBiasEpoch(value native.BiasEpoch) BiasEpoch {
	return BiasEpoch{Year: value.Year, DayOfYear: value.DayOfYear, SecondOfDay: value.SecondOfDay}
}

// RecordSlopeReference returns the epoch that the value of the record at index refers to.
func (s *BiasSet) RecordSlopeReference(index int) (BiasSlopeReference, error) {
	if s == nil {
		return BiasSlopeReference{}, ErrClosed
	}
	value, err := s.native.RecordSlopeReference(index)
	return BiasSlopeReference{Kind: BiasSlopeReferenceKind(value.Kind), Start: publicBiasEpoch(value.Start), End: publicBiasEpoch(value.End)}, publicError(err)
}

// BiasHeaderRow is a row of FILE/REFERENCE or BIAS/DESCRIPTION.
type BiasHeaderRow struct {
	Keyword, Value string
	// Line is the line of the file, from 1.
	Line int
}

// BiasHeader is the header of a bias product. A text that the product does not state is
// empty.
type BiasHeader struct {
	// HasSINEXHeader says that the set has a header line of Bias-SINEX, read or given by
	// SetSINEXHeader. The texts to EstimateCountText are those of this line.
	HasSINEXHeader bool
	// Version is the version of the format.
	Version string
	// FileAgency made the file and DataAgency provides the data.
	FileAgency, DataAgency string
	// CreationTime, Start and End are as the line writes them.
	CreationTime, Start, End string
	// Mode is A for absolute and R for relative biases.
	Mode string
	// EstimateCountText is the number of estimates as the line writes it.
	EstimateCountText string
	// TimeSystem is the value of the first TIME_SYSTEM row of the description.
	TimeSystem string
	// HasCreationEpoch says that CreationTime is an epoch, which CreationEpoch holds.
	HasCreationEpoch bool
	CreationEpoch    BiasEpoch
	// HasEstimateCount says that EstimateCountText is a number, which EstimateCount holds.
	HasEstimateCount bool
	EstimateCount    uint64
	// FileReference and Description are the rows of the two blocks.
	FileReference, Description []BiasHeaderRow
	// HasDCBMeta says that the set has the metadata of a CODE DCB product, see DCBMeta.
	HasDCBMeta bool
}

// Header returns the header of the product.
func (s *BiasSet) Header() (BiasHeader, error) {
	if s == nil {
		return BiasHeader{}, ErrClosed
	}
	value, err := s.native.Header()
	if err != nil {
		return BiasHeader{}, publicError(err)
	}
	rows := func(values []native.BiasHeaderRow) []BiasHeaderRow {
		out := make([]BiasHeaderRow, len(values))
		for i, row := range values {
			out[i] = BiasHeaderRow(row)
		}
		return out
	}
	return BiasHeader{
		HasSINEXHeader: value.HasSINEXHeader, Version: value.Texts[0], FileAgency: value.Texts[1], CreationTime: value.Texts[2], DataAgency: value.Texts[3],
		Start: value.Texts[4], End: value.Texts[5], Mode: value.Texts[6], EstimateCountText: value.Texts[7], TimeSystem: value.Texts[8],
		HasCreationEpoch: value.HasCreationEpoch, CreationEpoch: publicBiasEpoch(value.CreationEpoch), HasEstimateCount: value.HasEstimateCount, EstimateCount: value.EstimateCount,
		FileReference: rows(value.FileReference), Description: rows(value.Description), HasDCBMeta: value.HasDCBMeta,
	}, nil
}

// BiasDCBMeta is what a CODE DCB product states about all its records.
type BiasDCBMeta struct {
	// Obs1 and Obs2 are the codes of the pair, as P1 and C1.
	Obs1, Obs2 string
	// Year and Month are those of the product.
	Year  int32
	Month uint8
	// TimeScale is the time scale of the validity.
	TimeScale TimeScale
	// HasReceiverSystem says that ReceiverSystem, the system of the receiver rows that
	// name none, is stated.
	HasReceiverSystem bool
	ReceiverSystem    GNSSSystem
}

// DCBMeta returns the metadata of a CODE DCB product, read with it or given by
// SetDCBMeta. A set without it is refused; BiasHeader.HasDCBMeta tells.
func (s *BiasSet) DCBMeta() (BiasDCBMeta, error) {
	if s == nil {
		return BiasDCBMeta{}, ErrClosed
	}
	value, err := s.native.DCBMeta()
	return BiasDCBMeta{
		Obs1: value.Obs1, Obs2: value.Obs2, Year: value.Year, Month: value.Month, TimeScale: TimeScale(value.TimeScale),
		HasReceiverSystem: value.HasReceiverSystem, ReceiverSystem: GNSSSystem(value.ReceiverSystem),
	}, publicError(err)
}

// BiasSINEXHeader is the header line for a set that was not read from Bias-SINEX. The
// mode and the number of estimates come from the set.
type BiasSINEXHeader struct {
	// FileAgency makes the file and DataAgency provides the data; each has three
	// characters.
	FileAgency, DataAgency string
	// CreationEpoch is the creation time.
	CreationEpoch BiasEpoch
	// HasStart says that Start, the start of the solution, is stated. Without it the
	// start is written as undefined.
	HasStart bool
	Start    BiasEpoch
	// HasEnd says that End, the end of the solution, is stated. Without it the end is
	// written as undefined.
	HasEnd bool
	End    BiasEpoch
}

// SetSINEXHeader gives a set that was not read from Bias-SINEX the header line that
// BiasSINEXText needs. A set that was read from Bias-SINEX keeps its own line and is
// refused, as is a header that the format cannot hold. A refused call changes nothing.
func (s *BiasSet) SetSINEXHeader(header BiasSINEXHeader) error {
	if s == nil {
		return ErrClosed
	}
	header = stated(header)
	return publicError(s.native.SetSINEXHeader(native.BiasSINEXHeader{
		FileAgency: header.FileAgency, CreationEpoch: nativeBiasEpoch(header.CreationEpoch), DataAgency: header.DataAgency,
		HasStart: header.HasStart, Start: nativeBiasEpoch(header.Start), HasEnd: header.HasEnd, End: nativeBiasEpoch(header.End),
	}))
}

// SetDCBMeta gives a set the metadata that CodeDCBText needs. Every record has to be a
// differential code bias of the pair over exactly the month, and the time scale that of
// the set. A set that was read from a CODE DCB file keeps its own metadata. A refused call
// changes nothing.
func (s *BiasSet) SetDCBMeta(options CodeDCBOptions) error {
	if s == nil {
		return ErrClosed
	}
	value, err := nativeCodeDCBOptions(&options)
	if err != nil {
		return err
	}
	return publicError(s.native.SetDCBMeta(*value))
}

// BiasLineRole says what a line of a bias product is to the reader.
type BiasLineRole uint32

const (
	// BiasLineHeader is the first line of Bias-SINEX.
	BiasLineHeader BiasLineRole = 0
	// BiasLineFooter is the last line of Bias-SINEX.
	BiasLineFooter BiasLineRole = 1
	// BiasLineComment is a comment.
	BiasLineComment BiasLineRole = 2
	// BiasLineBlank has only blanks.
	BiasLineBlank BiasLineRole = 3
	// BiasLineBlockStart starts a block.
	BiasLineBlockStart BiasLineRole = 4
	// BiasLineBlockEnd ends a block.
	BiasLineBlockEnd BiasLineRole = 5
	// BiasLineFileReference is a row of FILE/REFERENCE.
	BiasLineFileReference BiasLineRole = 6
	// BiasLineDescription is a row of BIAS/DESCRIPTION.
	BiasLineDescription BiasLineRole = 7
	// BiasLineRecord is a record.
	BiasLineRecord BiasLineRole = 8
	// BiasLineSkipped is a data row that was not read as a record.
	BiasLineSkipped BiasLineRole = 9
	// BiasLineBlockBody is a row of a block that is kept without being read.
	BiasLineBlockBody BiasLineRole = 10
	// BiasLineOutside is outside every block or after the footer.
	BiasLineOutside BiasLineRole = 11
	// BiasLineText is a title, a heading or prose of a CODE DCB file.
	BiasLineText BiasLineRole = 12
)

// BiasLineTerminator says how a line of a bias product ended.
type BiasLineTerminator uint32

const (
	// BiasLineTerminatorLF is a line feed.
	BiasLineTerminatorLF BiasLineTerminator = 0
	// BiasLineTerminatorCRLF is a carriage return and a line feed.
	BiasLineTerminatorCRLF BiasLineTerminator = 1
	// BiasLineTerminatorNone is the end of the input.
	BiasLineTerminatorNone BiasLineTerminator = 2
)

// BiasSourceLine is one line of the input of a bias product.
type BiasSourceLine struct {
	// Number is the line of the file, from 1.
	Number int
	Role   BiasLineRole
	// HasIndex says that Index is stated: the row of FileReference or Description, the
	// record or the skipped line, by Role.
	HasIndex   bool
	Index      int
	Terminator BiasLineTerminator
	// IsUTF8 says that Bytes are UTF-8 text.
	IsUTF8 bool
	// Bytes is the line as it was read, without its terminator.
	Bytes []byte
}

// SourceLines returns the lines of the input in order. A set that was not read from text
// has none.
func (s *BiasSet) SourceLines() ([]BiasSourceLine, error) {
	if s == nil {
		return nil, ErrClosed
	}
	values, err := s.native.SourceLines()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]BiasSourceLine, len(values))
	for i, value := range values {
		out[i] = BiasSourceLine{Number: value.Number, Role: BiasLineRole(value.Role), HasIndex: value.HasIndex, Index: value.Index, Terminator: BiasLineTerminator(value.Terminator), IsUTF8: value.IsUTF8, Bytes: value.Bytes}
	}
	return out, nil
}

// BiasSkipReason says why a data line was not read as a record.
type BiasSkipReason uint32

const (
	// BiasSkipUnrepresentableSatellite means that the satellite has no representation.
	BiasSkipUnrepresentableSatellite BiasSkipReason = 0
	// BiasSkipUnsupportedRecordType means that the type of the record is not read.
	BiasSkipUnsupportedRecordType BiasSkipReason = 1
	// BiasSkipMalformedField means that a field does not read.
	BiasSkipMalformedField BiasSkipReason = 2
	// BiasSkipOutOfRangeEpoch means that the epoch has no representation.
	BiasSkipOutOfRangeEpoch BiasSkipReason = 3
	// BiasSkipTruncated means that the record ends before its last field.
	BiasSkipTruncated BiasSkipReason = 4
	// BiasSkipUnsupportedUnit means that the unit is not read.
	BiasSkipUnsupportedUnit BiasSkipReason = 5
	// BiasSkipUnknownBlock means that the block is not read.
	BiasSkipUnknownBlock BiasSkipReason = 6
	// BiasSkipInconsistentRecord means that the parts of the record disagree.
	BiasSkipInconsistentRecord BiasSkipReason = 7
	// BiasSkipNotStated means that the reader stated no reason.
	BiasSkipNotStated BiasSkipReason = 999
)

// BiasSkippedLine is a data line of a bias product that was not read as a record.
type BiasSkippedLine struct {
	// SourceLine is the index of the line in SourceLines.
	SourceLine int
	// Number is the line of the file, from 1.
	Number int
	Reason BiasSkipReason
	// Detail says what Reason leaves open, such as the field that does not read.
	Detail string
}

// SkippedLines returns the data lines that were not read as records.
func (s *BiasSet) SkippedLines() ([]BiasSkippedLine, error) {
	if s == nil {
		return nil, ErrClosed
	}
	values, err := s.native.SkippedLines()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]BiasSkippedLine, len(values))
	for i, value := range values {
		out[i] = BiasSkippedLine{SourceLine: value.SourceLine, Number: value.Number, Reason: BiasSkipReason(value.Reason), Detail: value.Detail}
	}
	return out, nil
}

// BiasLineCounts holds the number of lines of a bias product by what the reader made of
// them. The counts below Lines add up to it.
type BiasLineCounts struct {
	Lines int
	// HeaderFooter counts the header and footer lines.
	HeaderFooter int
	Comments     int
	Blank        int
	// BlockDelimiters counts the starts and ends of blocks.
	BlockDelimiters int
	// InfoRows counts the rows of FILE/REFERENCE and BIAS/DESCRIPTION.
	InfoRows int
	Records  int
	// Skipped counts the data rows that were not read as records.
	Skipped int
	// BlockBody counts the rows of blocks that are kept without being read.
	BlockBody int
	// Other counts the lines outside every block and prose lines.
	Other int
}

// LineCounts counts the lines of the input.
func (s *BiasSet) LineCounts() (BiasLineCounts, error) {
	if s == nil {
		return BiasLineCounts{}, ErrClosed
	}
	value, err := s.native.LineCounts()
	return BiasLineCounts(value), publicError(err)
}
