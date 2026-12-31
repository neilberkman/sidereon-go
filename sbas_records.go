package sidereon

import "sidereon.dev/go/v4/internal/native"

// SBASPolicy says what an SBAS reader or writer does with a departure from the format.
type SBASPolicy uint32

const (
	// SBASPolicyStrict refuses the first departure.
	SBASPolicyStrict SBASPolicy = 0
	// SBASPolicyLenient reads or writes through it and records it.
	SBASPolicyLenient SBASPolicy = 1
)

// SBASDepartureKind is the kind of a departure from the SBAS format.
type SBASDepartureKind uint32

const (
	// SBASDepartureUnrecognizedPreamble means that the first eight bits are no SBAS
	// preamble.
	SBASDepartureUnrecognizedPreamble SBASDepartureKind = 0
	// SBASDepartureDeclaredMessageType means that the type that a log states differs from
	// the type in the message.
	SBASDepartureDeclaredMessageType SBASDepartureKind = 1
	// SBASDepartureUnknown is a departure that a later engine adds.
	SBASDepartureUnknown SBASDepartureKind = 999
)

// SBASDeparture is a departure that was read or written through. Values that do not
// belong to Kind are zero.
type SBASDeparture struct {
	Kind SBASDepartureKind
	// Line is the line of the log, from 1; zero for a single block.
	Line int
	// Preamble holds the first eight bits of the message.
	Preamble uint8
	// DeclaredMessageType is the type that the log states and CarriedMessageType that in
	// the message.
	DeclaredMessageType, CarriedMessageType uint8
}

func publicSBASDepartures(values []native.SBASDeparture) []SBASDeparture {
	out := make([]SBASDeparture, len(values))
	for i, value := range values {
		out[i] = SBASDeparture{Kind: SBASDepartureKind(value.Kind), Line: value.Line, Preamble: value.Preamble, DeclaredMessageType: value.DeclaredMessageType, CarriedMessageType: value.CarriedMessageType}
	}
	return out
}

// DecodeSBASBlockWithPolicy is DecodeSBASBlock under a policy. SBASPolicyLenient reads a
// block with an unknown preamble, which SBASBlock.Departures lists. A wrong length or CRC
// is refused under both.
func DecodeSBASBlockWithPolicy(data []byte, form SBASWireForm, policy SBASPolicy) (*SBASBlock, error) {
	handle, err := native.DecodeSbasBlockWithPolicy(data, uint32(form), uint32(policy))
	if err != nil {
		return nil, publicError(err)
	}
	return &SBASBlock{handle: handle}, nil
}

// Departures returns the departures that the block was read through; none for one read
// under the strict policy.
func (block *SBASBlock) Departures() ([]SBASDeparture, error) {
	if block == nil {
		return nil, ErrClosed
	}
	values, err := block.handle.Departures()
	if err != nil {
		return nil, publicError(err)
	}
	return publicSBASDepartures(values), nil
}

// EncodeWithPolicy is Encode under a policy. SBASPolicyLenient writes a block that was
// read through a departure back as it was.
func (block *SBASBlock) EncodeWithPolicy(policy SBASPolicy) ([]byte, error) {
	if block == nil {
		return nil, ErrClosed
	}
	data, err := block.handle.EncodeWithPolicy(uint32(policy))
	return data, publicError(err)
}

// At returns the Earth-fixed position in metres and the clock offset in seconds of the
// satellite at an instant, seconds past J2000 of GPS time.
func (state SBASGeoState) At(tJ2000S float64) (positionECEFM [3]float64, clockS float64, err error) {
	positionECEFM, clockS, err = native.SbasGeoStateAt(native.NativeSBASGeoState{
		Position: state.PositionECEFM, Velocity: state.VelocityECEFMPerS, Acceleration: state.AccelerationECEFMPerS2,
		ClockOffsetS: state.ClockOffsetS, ClockDriftSS: state.ClockDriftSS, T0J2000S: state.T0J2000S,
	}, tJ2000S)
	return positionECEFM, clockS, publicError(err)
}

// SBASLogOptions states how an SBAS log is read. The zero value is the strict policy
// without a reference week.
type SBASLogOptions struct {
	Policy SBASPolicy
	// HasReferenceWeek states ReferenceWeek when it is zero.
	HasReferenceWeek bool
	// ReferenceWeek is a whole GPS week near the time of the log. It gives the whole week
	// of a NovAtel OEM3 line, which writes ten bits of it.
	ReferenceWeek uint32
}

func readSBASLog(data []byte, rtklib bool, options SBASLogOptions) (*SBASLogBlocks, error) {
	options = stated(options)
	handle, err := native.ReadSbasLog(data, rtklib, native.SBASLogOptions{Policy: uint32(options.Policy), HasReferenceWeek: options.HasReferenceWeek, ReferenceWeek: options.ReferenceWeek})
	if err != nil {
		return nil, publicError(err)
	}
	return &SBASLogBlocks{handle: handle}, nil
}

// ReadSBASEMSLog reads an EMS log. Every line is a record of SBASLogBlocks.Items, a line
// without one in SkippedLines, or a record that was not read in RefusedLines. Departures
// holds what the lenient policy read through. A record whose fields do not read fails the
// call. ParseSBASEMSLines keeps no lines.
func ReadSBASEMSLog(data []byte, options SBASLogOptions) (*SBASLogBlocks, error) {
	return readSBASLog(data, false, options)
}

// ReadSBASRTKLIBLog reads an RTKLIB SBAS log. See ReadSBASEMSLog for the options and the
// result.
func ReadSBASRTKLIBLog(data []byte, options SBASLogOptions) (*SBASLogBlocks, error) {
	return readSBASLog(data, true, options)
}

// SBASSkippedLineKind says why a line of an SBAS log holds no record.
type SBASSkippedLineKind uint32

const (
	// SBASSkippedLineBlank has only blanks.
	SBASSkippedLineBlank SBASSkippedLineKind = 0
	// SBASSkippedLineComment is a comment.
	SBASSkippedLineComment SBASSkippedLineKind = 1
	// SBASSkippedLineNonRecord is text such as a heading.
	SBASSkippedLineNonRecord SBASSkippedLineKind = 2
)

// SBASSkippedLine is a line of an SBAS log that holds no record.
type SBASSkippedLine struct {
	// Line is the line of the log, from 1.
	Line int
	Kind SBASSkippedLineKind
}

// SBASLineRefusalKind says why a record line of an SBAS log was not read.
type SBASLineRefusalKind uint32

const (
	// SBASLineAmbiguousWeek means that the line has ten bits of the week and
	// SBASLogOptions.ReferenceWeek is not stated.
	SBASLineAmbiguousWeek SBASLineRefusalKind = 0
	// SBASLineChecksumMismatch means that the checksum is not that of the line.
	SBASLineChecksumMismatch SBASLineRefusalKind = 1
	// SBASLineRefusalUnknown is a reason that a later engine adds.
	SBASLineRefusalUnknown SBASLineRefusalKind = 999
)

// SBASRefusedLine is a record line of an SBAS log that was not read. Values that do not
// belong to Kind are zero.
type SBASRefusedLine struct {
	// Line is the line of the log, from 1.
	Line int
	Kind SBASLineRefusalKind
	// Week is the week as written.
	Week uint32
	// HasWrittenChecksum says that the checksum of the line reads as a number, which
	// WrittenChecksum holds.
	HasWrittenChecksum bool
	WrittenChecksum    uint32
	// ComputedChecksum is that of the text of the line.
	ComputedChecksum uint32
}

// SkippedLines returns the lines of the log that hold no record. Records from
// ParseSBASEMSLines and ParseSBASRTKLIBLines, which keep no lines, are refused.
func (blocks *SBASLogBlocks) SkippedLines() ([]SBASSkippedLine, error) {
	if blocks == nil {
		return nil, ErrClosed
	}
	values, err := blocks.handle.SkippedLines()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]SBASSkippedLine, len(values))
	for i, value := range values {
		out[i] = SBASSkippedLine{Line: value.Line, Kind: SBASSkippedLineKind(value.Kind)}
	}
	return out, nil
}

// RefusedLines returns the record lines of the log that were not read. See SkippedLines
// for the records that are refused.
func (blocks *SBASLogBlocks) RefusedLines() ([]SBASRefusedLine, error) {
	if blocks == nil {
		return nil, ErrClosed
	}
	values, err := blocks.handle.RefusedLines()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]SBASRefusedLine, len(values))
	for i, value := range values {
		out[i] = SBASRefusedLine{Line: value.Line, Kind: SBASLineRefusalKind(value.Kind), Week: value.Week, HasWrittenChecksum: value.HasWrittenChecksum, WrittenChecksum: value.WrittenChecksum, ComputedChecksum: value.ComputedChecksum}
	}
	return out, nil
}

// Departures returns what the lenient policy read through, with the lines. See
// SkippedLines for the records that are refused.
func (blocks *SBASLogBlocks) Departures() ([]SBASDeparture, error) {
	if blocks == nil {
		return nil, ErrClosed
	}
	values, err := blocks.handle.Departures()
	if err != nil {
		return nil, publicError(err)
	}
	return publicSBASDepartures(values), nil
}

// SBASStoreOptions states how the corrections of a store are used. They hold for every
// use of the store: corrected states, position solves and ErrorModel. The zero value
// gives the store of NewSBASCorrectionStore.
type SBASStoreOptions struct {
	// AllowPartial corrects a satellite with its fast or its long-term correction alone
	// where the other is missing. Without it such a satellite has no SBAS state.
	AllowPartial bool
	// HasMaxStaleness states MaxStalenessS when it is zero.
	HasMaxStaleness bool
	// MaxStalenessS is the greatest age of every correction in seconds. Without it a
	// corrected state takes fast corrections for 30 s and long-term corrections for
	// 1800 s; ionospheric grids, the navigation of geostationary satellites and the fast
	// corrections of ErrorModel hold for 360 s.
	MaxStalenessS float64
}

// NewSBASCorrectionStoreWithOptions creates an empty SBAS correction store with options.
func NewSBASCorrectionStoreWithOptions(options SBASStoreOptions) (*SBASCorrectionStore, error) {
	options = stated(options)
	handle, err := native.NewSBASStoreWithOptions(native.SBASStoreOptions(options))
	if err != nil {
		return nil, publicError(err)
	}
	return &SBASCorrectionStore{handle: handle}, nil
}

// SBASUDREVarianceM2 returns the variance in square metres behind a UDRE indicator, 0 to
// 13. There is none for 14, not monitored, and 15, do not use. A greater value is refused.
func SBASUDREVarianceM2(udrei uint8) (varianceM2 float64, present bool, err error) {
	varianceM2, present, err = native.SbasUDREVarianceM2(udrei)
	return varianceM2, present, publicError(err)
}

// SBASGIVEVarianceM2 returns the variance in square metres behind a GIVE indicator, 0 to
// 14. There is none for 15, not monitored. A greater value is refused.
func SBASGIVEVarianceM2(givei uint8) (varianceM2 float64, present bool, err error) {
	varianceM2, present, err = native.SbasGIVEVarianceM2(givei)
	return varianceM2, present, publicError(err)
}

// SBASSigmaAirMultipathM returns the one-sigma multipath error in metres of an airborne
// receiver at an elevation in radians. AirborneSigma adds the noise of the receiver.
func SBASSigmaAirMultipathM(elevationRad float64) (float64, error) {
	value, err := native.SbasSigmaAirMultipathM(elevationRad)
	return value, publicError(err)
}

// SBASObliquityFactor returns the factor from the vertical to the slant ionospheric delay
// at an elevation in radians, for the shell of SBAS at 350 km.
func SBASObliquityFactor(elevationRad float64) (float64, error) {
	value, err := native.SbasObliquityFactor(elevationRad)
	return value, publicError(err)
}

// SBASSISErrorVarianceM2 returns the range variance in square metres of one row of an
// error model, the sum of the squares of its four parts. A row with a negative or
// non-finite part, or of zero, is refused.
func SBASSISErrorVarianceM2(value SBASSISError) (float64, error) {
	variance, err := native.SbasSISErrorVarianceM2(native.NativeSbasSISError{SatelliteID: value.SatelliteID, SigmaFLTM: value.SigmaFLTM, SigmaUIREM: value.SigmaUIREM, SigmaAirM: value.SigmaAirM, SigmaTropoM: value.SigmaTropoM})
	return variance, publicError(err)
}

// SBASIGPUnavailableReason says why a grid point cannot be used.
type SBASIGPUnavailableReason uint32

const (
	// SBASIGPDoNotUse means that the delay is 511.
	SBASIGPDoNotUse SBASIGPUnavailableReason = 0
	// SBASIGPNotMonitored means that the GIVE indicator is 15.
	SBASIGPNotMonitored SBASIGPUnavailableReason = 1
)

// SBASUnavailableIGP is a grid point that its latest message makes unusable.
type SBASUnavailableIGP struct {
	LatitudeDeg, LongitudeDeg float64
	// VerticalDelay is the vertical delay as sent, nine bits.
	VerticalDelay uint16
	// GIVEI is the GIVE indicator as sent.
	GIVEI  uint8
	Reason SBASIGPUnavailableReason
}

// UnavailableIGPs returns the grid points that their latest message makes unusable. IGPs
// returns the others.
func (g *SBASIonoGrid) UnavailableIGPs() ([]SBASUnavailableIGP, error) {
	if g == nil {
		return nil, ErrClosed
	}
	values, err := g.handle.UnavailableIGPs()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]SBASUnavailableIGP, len(values))
	for i, value := range values {
		out[i] = SBASUnavailableIGP{LatitudeDeg: value.LatDeg, LongitudeDeg: value.LonDeg, VerticalDelay: value.VerticalDelay, GIVEI: value.GIVEI, Reason: SBASIGPUnavailableReason(value.Reason)}
	}
	return out, nil
}

// VarianceAtIPPM2 returns the GIVE variance in square metres of the vertical delay at a
// pierce point, interpolated from the grid points that ICAO Annex 10 (Volume I, Appendix B,
// 3.5.5.5.4) and DO-229 select from the IGP mask. [SBASIonoGrid.SlantDelayM] takes the same
// points and weights.
//
// There is none where no points are selected, where a selected point is "do not use" or had
// no delay so far, where a selected point is not monitored and the other three cannot be
// used, and where a point that is used has no GIVE variance.
func (g *SBASIonoGrid) VarianceAtIPPM2(latitudeDeg, longitudeDeg float64) (varianceM2 float64, present bool, err error) {
	if g == nil {
		return 0, false, ErrClosed
	}
	varianceM2, present, err = g.handle.VarianceAtIPPM2(latitudeDeg, longitudeDeg)
	return varianceM2, present, publicError(err)
}

func nativeSBASProtectionRows(rows []SBASProtectionRow, clockSystems []GNSSSystem) ([]native.NativeSbasProtectionRow, []uint32, error) {
	outRows := make([]native.NativeSbasProtectionRow, len(rows))
	for i, value := range rows {
		if err := validateGNSSSystem(value.System); err != nil {
			return nil, nil, err
		}
		outRows[i] = native.NativeSbasProtectionRow{SatelliteID: value.SatelliteID, LineOfSight: [3]float64{value.LineOfSight.EX, value.LineOfSight.EY, value.LineOfSight.EZ}, System: uint32(value.System), ElevationRad: value.ElevationRad}
	}
	systems := make([]uint32, len(clockSystems))
	for i, value := range clockSystems {
		if err := validateGNSSSystem(value); err != nil {
			return nil, nil, err
		}
		systems[i] = uint32(value)
	}
	return outRows, systems, nil
}

// ErrorModel returns the error model of a geometry from the corrections of one
// geostationary satellite at an instant, seconds past J2000 of GPS time. It has one row
// for each row of the geometry in the same order, for SBASProtectionLevels. The call is
// refused with SBASProtectionInvalidErrorModel when a satellite has no fresh fast
// correction, is not monitored or not to be used, or has no GIVE variance at its pierce
// point, for example where a selected grid point is "do not use". The same is returned for
// invalid terms in degradation: DeltaUDRE has to be positive, the other terms non-negative,
// all finite. To tell the two apart, check the terms before the call; those of
// [NewSBASDegradationParams] and [NewSBASDegradationParamsNone] are valid.
//
// The ionospheric sigma comes from the grid points and weights of
// [SBASIonoGrid.SlantDelayM], with EpsIonoM added to the GIVE sigma of each point first,
// times the obliquity factor at the height of the receiver. That of a GLONASS satellite is
// multiplied by 1.0384, the squared ratio of the highest GLONASS L1 carrier, 1605.375 MHz,
// to that of GPS, since the store does not hold the channel.
func (s *SBASCorrectionStore) ErrorModel(geo string, rows []SBASProtectionRow, receiver Geodetic, clockSystems []GNSSSystem, airborne AirborneModel, tJ2000S float64, degradation DegradationParams) ([]SBASSISError, SBASProtectionError, error) {
	if s == nil {
		return nil, 0, ErrClosed
	}
	nativeRows, systems, err := nativeSBASProtectionRows(rows, clockSystems)
	if err != nil {
		return nil, 0, err
	}
	values, outcome, err := s.handle.ErrorModel(geo, nativeRows, [3]float64{receiver.LatitudeRad, receiver.LongitudeRad, receiver.HeightM}, systems,
		native.NativeAirborneModel{SigmaNoiseDivergenceM: airborne.SigmaNoiseDivergenceM}, tJ2000S,
		native.NativeDegradationParams{DeltaUDRE: degradation.DeltaUDRE, EpsFCM: degradation.EpsFCM, EpsRRCM: degradation.EpsRRCM, EpsLTCM: degradation.EpsLTCM, EpsERM: degradation.EpsERM, EpsIonoM: degradation.EpsIonoM, RSSUDRE: degradation.RSSUDRE})
	if err != nil {
		return nil, SBASProtectionError(outcome), publicError(err)
	}
	out := make([]SBASSISError, len(values))
	for i, value := range values {
		out[i] = SBASSISError{SatelliteID: value.SatelliteID, SigmaFLTM: value.SigmaFLTM, SigmaUIREM: value.SigmaUIREM, SigmaAirM: value.SigmaAirM, SigmaTropoM: value.SigmaTropoM}
	}
	return out, SBASProtectionError(outcome), nil
}
