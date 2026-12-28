package sidereon

import "sidereon.dev/go/v4/internal/native"

// SP3Version is the format version of an SP3 file.
type SP3Version uint32

const (
	// SP3VersionA is SP3-a.
	SP3VersionA SP3Version = 0
	// SP3VersionB is SP3-b.
	SP3VersionB SP3Version = 1
	// SP3VersionC is SP3-c.
	SP3VersionC SP3Version = 2
	// SP3VersionD is SP3-d.
	SP3VersionD SP3Version = 3
)

// SP3DataType says which records an SP3 file has.
type SP3DataType uint32

const (
	// SP3DataPosition has positions and clocks.
	SP3DataPosition SP3DataType = 0
	// SP3DataVelocity has velocities and clock rates as well.
	SP3DataVelocity SP3DataType = 1
)

// SP3Header is the header of an SP3 file.
type SP3Header struct {
	// Version is the format version, and DataType the kind of records.
	Version  SP3Version
	DataType SP3DataType
	// EpochCount is the number of epochs read.
	EpochCount uint64
	// Week and SecondsOfWeek give the first epoch in the time system of the file.
	Week          uint32
	SecondsOfWeek float64
	// EpochIntervalS is the nominal spacing of the epochs in seconds.
	EpochIntervalS float64
	// MJD and MJDFraction give the first epoch as a modified Julian date.
	MJD         uint32
	MJDFraction float64
	// TimeScale is that of the epochs, and TimeSystem the name that the file has
	// for it, as GPS.
	TimeScale  TimeScale
	TimeSystem string
	// DataUsed, as ORBIT, and FileType, as M, are nil where the file leaves them blank.
	DataUsed, FileType *string
	// CoordinateSystem, as IGS14, OrbitType, as FIT, and Agency are texts of the file.
	CoordinateSystem, OrbitType, Agency string
	// HasPosVelBase says that PosVelBase is stated: the base of the position and
	// velocity accuracies, in millimetres and 0.0001 mm/s.
	HasPosVelBase bool
	PosVelBase    float64
	// HasClockRateBase says that ClockRateBase is stated: the base of the clock and
	// clock rate accuracies, in picoseconds and 0.0001 ps/s.
	HasClockRateBase bool
	ClockRateBase    float64
	// Satellites has the satellites that the header lists, in its order.
	Satellites []SP3HeaderSatellite
}

// SP3HeaderSatellite is a satellite in the header of an SP3 file.
type SP3HeaderSatellite struct {
	// SatelliteID is the satellite identifier.
	SatelliteID string
	// HasAccuracyCode says that the header states an accuracy exponent for it.
	HasAccuracyCode bool
	// AccuracyCode is the accuracy exponent as the header has it; 0 is unknown.
	AccuracyCode uint16
}

// SP3ClockRecord is the clock of a satellite at an epoch where the file has no
// position of it.
type SP3ClockRecord struct {
	// SatelliteID is the satellite identifier.
	SatelliteID string
	// ClockS is the clock offset in seconds, and ClockUS the one of the file in microseconds.
	ClockS, ClockUS float64
	// HasVelocity says that VelocityMPerS, Earth-fixed in metres per second, is present.
	HasVelocity   bool
	VelocityMPerS [3]float64
	// HasClockRate says that ClockRateSPerS, in seconds per second, is present.
	HasClockRate   bool
	ClockRateSPerS float64
	// HasClockRateRaw says that ClockRateRaw, the one of the file in 0.0001
	// microseconds per second, is present.
	HasClockRateRaw bool
	ClockRateRaw    float64
	// ClockEvent, ClockPredicted, Maneuver and OrbitPredicted are the marks of the record.
	ClockEvent, ClockPredicted, Maneuver, OrbitPredicted bool
}

// ReferenceState is one state of a series that ComparePositionSeries compares with
// a source.
type ReferenceState struct {
	// EpochJ2000S is the epoch in seconds since J2000 in the time scale of the source.
	EpochJ2000S float64
	// PositionECEFM is the Earth-fixed position in metres.
	PositionECEFM [3]float64
	// HasClock says that ClockS, in seconds, is stated.
	HasClock bool
	ClockS   float64
}

// InterpolationComparison sums up a comparison with a reference series.
type InterpolationComparison struct {
	// MaxPositionDifferenceM is the largest distance in metres, and
	// RMSPositionDifferenceM the root mean square of the distances.
	MaxPositionDifferenceM, RMSPositionDifferenceM float64
	// HasMaxClockDifference says that some epoch has both clocks, and
	// MaxClockDifferenceS is the largest difference of them in seconds.
	HasMaxClockDifference bool
	MaxClockDifferenceS   float64
	// Divergences has the differences at each reference state, in their order.
	Divergences []InterpolationDivergence
}

// InterpolationDivergence is the difference of a source from one reference state.
type InterpolationDivergence struct {
	// EpochJ2000S is the epoch in seconds since J2000 in the time scale of the source.
	EpochJ2000S float64
	// InterpolatedPositionM is the position of the source and ReferencePositionM that
	// of the reference, in metres.
	InterpolatedPositionM, ReferencePositionM [3]float64
	// PositionDifferenceM is the source less the reference in metres, and
	// PositionDistanceM the length of it.
	PositionDifferenceM [3]float64
	PositionDistanceM   float64
	// HasInterpolatedClock says that the source has a clock, InterpolatedClockS in seconds.
	HasInterpolatedClock bool
	InterpolatedClockS   float64
	// HasReferenceClock says that the reference has a clock, ReferenceClockS in seconds.
	HasReferenceClock bool
	ReferenceClockS   float64
	// HasClockDifference says that both have a clock; ClockDifferenceS is that of the
	// source less that of the reference in seconds.
	HasClockDifference bool
	ClockDifferenceS   float64
}

// PreciseStoreRecord is what an interpolation store holds of a satellite at an
// epoch of the product.
type PreciseStoreRecord struct {
	// EpochIndex is the place of the epoch in PreciseInterpolantArtifact.ProductEpochs.
	EpochIndex int
	// HasPosition says that PositionECEFM, Earth-fixed in metres, is present.
	HasPosition   bool
	PositionECEFM [3]float64
	// HasClock says that ClockS, in seconds, is present.
	HasClock bool
	ClockS   float64
	// ClockEvent says that the product marks a clock event at the epoch.
	ClockEvent bool
}

// Header returns the header of the product.
func (s *SP3) Header() (SP3Header, error) {
	if s == nil {
		return SP3Header{}, ErrClosed
	}
	value, err := s.handle.Header()
	if err != nil {
		return SP3Header{}, publicError(err)
	}
	optional := func(field int) *string {
		if !value.HasText[field] {
			return nil
		}
		return &value.Texts[field]
	}
	header := SP3Header{
		Version: SP3Version(value.Version), DataType: SP3DataType(value.DataType), EpochCount: value.EpochCount, Week: value.Week, SecondsOfWeek: value.SecondsOfWeek,
		EpochIntervalS: value.EpochIntervalS, MJD: value.MJD, MJDFraction: value.MJDFraction, TimeScale: TimeScale(value.TimeScale), TimeSystem: value.Texts[native.SP3HeaderTimeSystem],
		DataUsed: optional(native.SP3HeaderDataUsed), FileType: optional(native.SP3HeaderFileType),
		CoordinateSystem: value.Texts[native.SP3HeaderCoordinateSystem], OrbitType: value.Texts[native.SP3HeaderOrbitType], Agency: value.Texts[native.SP3HeaderAgency],
		HasPosVelBase: value.HasPosVelBase, PosVelBase: value.PosVelBase, HasClockRateBase: value.HasClockRateBase, ClockRateBase: value.ClockRateBase,
		Satellites: make([]SP3HeaderSatellite, len(value.Satellites)),
	}
	for i, satellite := range value.Satellites {
		header.Satellites[i] = SP3HeaderSatellite{SatelliteID: satellite.Satellite, HasAccuracyCode: satellite.HasAccuracyCode, AccuracyCode: satellite.AccuracyCode}
	}
	return header, nil
}

// Comments returns the comments of the product without their line marker. Blank
// comment lines are left out.
func (s *SP3) Comments() ([]string, error) {
	if s == nil {
		return nil, ErrClosed
	}
	comments, err := s.handle.Comments()
	return comments, publicError(err)
}

// SkippedRecords returns how many records of the file were left out because their
// satellite is not known.
func (s *SP3) SkippedRecords() (int, error) {
	if s == nil {
		return 0, ErrClosed
	}
	count, err := s.handle.SkippedRecords()
	return count, publicError(err)
}

func publicSP3ClockRecord(value native.SP3ClockRecord) SP3ClockRecord {
	return SP3ClockRecord{
		SatelliteID: value.Satellite, ClockS: value.ClockS, ClockUS: value.ClockUS, HasVelocity: value.HasVelocity, VelocityMPerS: value.VelocityMPerS,
		HasClockRate: value.HasClockRate, ClockRateSPerS: value.ClockRateSPerS, HasClockRateRaw: value.HasClockRateRaw, ClockRateRaw: value.ClockRateRaw,
		ClockEvent: value.ClockEvent, ClockPredicted: value.ClockPredicted, Maneuver: value.Maneuver, OrbitPredicted: value.OrbitPredicted,
	}
}

// ClockRecord returns the clock of a satellite at an epoch where the product has no
// position of it. A satellite that has a position there, or no record at all, is
// refused; State returns the clock of the first.
func (s *SP3) ClockRecord(satellite string, epochIndex int) (SP3ClockRecord, error) {
	if s == nil {
		return SP3ClockRecord{}, ErrClosed
	}
	value, err := s.handle.ClockRecord(satellite, epochIndex)
	if err != nil {
		return SP3ClockRecord{}, publicError(err)
	}
	return publicSP3ClockRecord(value), nil
}

// ClockRecordsAt returns the clocks of all satellites that have one but no position
// at an epoch, in the order of the satellites.
func (s *SP3) ClockRecordsAt(epochIndex int) ([]SP3ClockRecord, error) {
	if s == nil {
		return nil, ErrClosed
	}
	values, err := s.handle.ClockRecordsAt(epochIndex)
	if err != nil {
		return nil, publicError(err)
	}
	records := make([]SP3ClockRecord, len(values))
	for i, value := range values {
		records[i] = publicSP3ClockRecord(value)
	}
	return records, nil
}

// StateSamples returns the positions and velocities of the product, which the orbit
// fits take. A product without velocity records has none.
func (s *SP3) StateSamples() ([]PreciseEphemerisStateSample, error) {
	if s == nil {
		return nil, ErrClosed
	}
	values, err := s.handle.StateSamples()
	if err != nil {
		return nil, publicError(err)
	}
	samples := make([]PreciseEphemerisStateSample, len(values))
	for i, value := range values {
		samples[i] = PreciseEphemerisStateSample{
			Satellite: value.Satellite, TimeScale: TimeScale(value.TimeScale), EpochJ2000S: value.EpochJ2000S, PositionECEFM: value.PositionECEFM, VelocityECEFMS: value.VelocityECEFMS,
			HasClock: value.HasClock, ClockS: value.ClockS, HasClockRate: value.HasClockRate, ClockRateSS: value.ClockRateSS, ClockEvent: value.ClockEvent,
		}
	}
	return samples, nil
}

// PositioningAccuracySamples returns the accuracies of the product for a position
// solve: the variances that a solve over the product takes, at the places of
// PreciseSamplesV2. An accuracy that the file leaves blank is unknown, and an
// exponent of zero or less gives zero.
func (s *SP3) PositioningAccuracySamples() ([]PreciseEphemerisAccuracySampleV2, error) {
	if s == nil {
		return nil, ErrClosed
	}
	values, err := s.handle.PositioningAccuracySamples()
	if err != nil {
		return nil, publicError(err)
	}
	samples := make([]PreciseEphemerisAccuracySampleV2, len(values))
	for i, value := range values {
		samples[i] = publicPreciseAccuracySampleV2(value)
	}
	return samples, nil
}

// ToECI converts the Earth-fixed state to the inertial frame GCRF with the Earth
// orientation of its time scales and polar motion. The velocity takes the rotation
// of the Earth into account, and the epoch of the state is TDB.
func (s OrientedPreciseEphemerisStateSample) ToECI() (CartesianState, error) {
	state, err := native.SP3StateToECI(nativeOrientedStateSample(s))
	if err != nil {
		return CartesianState{}, publicError(err)
	}
	return CartesianState(state), nil
}

// SplicesInfluencingJSON returns the changes of source in the merged product that
// the interpolations of an evaluation window rest on: a JSON array of the splice
// objects of ContinuityVerdictJSON, or null when the merge did not check
// continuity. A window that ends before it starts is refused.
func (r *SP3MergeReport) SplicesInfluencingJSON(fromJ2000S, throughJ2000S float64) ([]byte, error) {
	if r == nil {
		return nil, ErrClosed
	}
	value, err := r.handle.SplicesInfluencingJSON(fromJ2000S, throughJ2000S)
	return value, publicError(err)
}

// ViolationsInfluencingJSON returns every violation of continuity in the product of
// the merge, changes of source and faults within one source alike, that the
// interpolations of an evaluation window rest on, in the form of
// SplicesInfluencingJSON.
func (r *SP3MergeReport) ViolationsInfluencingJSON(fromJ2000S, throughJ2000S float64) ([]byte, error) {
	if r == nil {
		return nil, ErrClosed
	}
	value, err := r.handle.ViolationsInfluencingJSON(fromJ2000S, throughJ2000S)
	return value, publicError(err)
}

func nativePreciseSamplesV2(samples []PreciseEphemerisSampleV2) []native.PreciseEphemerisSampleV2 {
	values := make([]native.PreciseEphemerisSampleV2, len(samples))
	for i, sample := range samples {
		values[i] = nativePreciseSampleV2(sample)
	}
	return values
}

// CheckSampleContinuityJSON checks samples that are not in an SP3 product for
// jumps, gaps and wrong epochs. The report is that of SP3.ContinuityReportJSON, by
// the same rules. The samples may be in any order; an empty list is refused.
func CheckSampleContinuityJSON(samples []PreciseEphemerisSampleV2, policy SP3ContinuityPolicy) ([]byte, error) {
	if err := checkModes(anyUse, policy); err != nil {
		return nil, err
	}
	value, err := native.CheckSampleContinuityJSON(nativePreciseSamplesV2(samples), nativeSP3ContinuityPolicy(policy))
	return value, publicError(err)
}

// BuildPreciseEphemerisSamplesCubicClock builds a source whose clocks are
// interpolated with cubic splines, one per arc between clock events, instead of
// straight lines. Positions are interpolated as in the other sample sources. Nil
// accuracies give a source without them; otherwise they belong to the samples at
// the same places. Close releases the source.
func BuildPreciseEphemerisSamplesCubicClock(samples []PreciseEphemerisSampleV2, accuracies []PreciseEphemerisAccuracySampleV2, opts ...SP3Option) (*PreciseEphemerisSamples, error) {
	var variances []native.PreciseEphemerisAccuracySampleV2
	if accuracies != nil {
		variances = make([]native.PreciseEphemerisAccuracySampleV2, len(accuracies))
		for i, accuracy := range accuracies {
			variances[i] = nativePreciseAccuracySampleV2(accuracy)
		}
	}
	handle, refused, err := native.PreciseEphemerisSamplesFromCubicClockSamples(nativePreciseSamplesV2(samples), variances, resolveSP3Options(opts).GapThresholdFactor)
	if err != nil {
		if refused.Kind == native.PreciseSamplesErrorNone {
			return nil, publicError(err)
		}
		return nil, &PreciseSamplesValidationError{Kind: PreciseSamplesErrorKind(refused.Kind), HasSatellite: refused.HasSatellite, Satellite: refused.Satellite, Cause: publicError(err)}
	}
	return &PreciseEphemerisSamples{handle: handle}, nil
}

// ComparePositionSeries compares the states of a satellite in any source with a
// reference series. A reference epoch before the first or after the last record of the
// satellite ends the comparison with StatusSolve, unless the source extrapolates. An empty
// series is refused.
func ComparePositionSeries(source EphemerisSource, satellite string, reference []ReferenceState) (InterpolationComparison, error) {
	from, err := nativeSource(source)
	if err != nil {
		return InterpolationComparison{}, err
	}
	states := make([]native.ReferenceState, len(reference))
	for i, state := range reference {
		states[i] = native.ReferenceState(stated(state))
	}
	summary, rows, err := native.ComparePositionSeries(from, satellite, states)
	if err != nil {
		return InterpolationComparison{}, publicError(err)
	}
	comparison := InterpolationComparison{
		MaxPositionDifferenceM: summary.MaxPositionDifferenceM, RMSPositionDifferenceM: summary.RMSPositionDifferenceM,
		HasMaxClockDifference: summary.HasMaxClockDifference, MaxClockDifferenceS: summary.MaxClockDifferenceS, Divergences: make([]InterpolationDivergence, len(rows)),
	}
	for i, row := range rows {
		comparison.Divergences[i] = InterpolationDivergence(row)
	}
	return comparison, nil
}

// SampleEphemeris samples any source at every step of a regular time grid, for each
// satellite. A satellite without a state at an epoch gives a row with the status
// EphemerisSampleGap. More than maxRows rows are refused; 0 takes the engine's
// limit. An empty list of satellites is refused.
func SampleEphemeris(source EphemerisSource, satellites []string, startJ2000S, stopJ2000S, stepS float64, maxRows uint64) ([]EphemerisSampleRow, error) {
	from, err := nativeSource(source)
	if err != nil {
		return nil, err
	}
	rows, err := native.SampleEphemeris(from, satellites, startJ2000S, stopJ2000S, stepS, maxRows)
	if err != nil {
		return nil, publicError(err)
	}
	samples := make([]EphemerisSampleRow, len(rows))
	for i, row := range rows {
		samples[i] = fromNativeSample(row)
	}
	return samples, nil
}

// ProductEpochs returns the epochs of the product that the store holds, ascending,
// as the SP3 file had them. A store of versions 1, 2 and 4, and one of version 3
// for a UTC or GLONASS product, has no list of epochs and is refused.
func (a *PreciseInterpolantArtifact) ProductEpochs() ([]ClockEpoch, error) {
	if a == nil {
		return nil, ErrClosed
	}
	values, err := a.handle.ProductEpochs()
	if err != nil {
		return nil, publicError(err)
	}
	epochs := make([]ClockEpoch, len(values))
	for i, value := range values {
		epochs[i] = publicClockEpoch(value)
	}
	return epochs, nil
}

// ProductRecords returns what the store holds of a satellite, one record per epoch
// at which the product has it. A satellite that the store does not have is refused,
// as is a store without a list of epochs.
func (a *PreciseInterpolantArtifact) ProductRecords(satellite string) ([]PreciseStoreRecord, error) {
	if a == nil {
		return nil, ErrClosed
	}
	values, err := a.handle.ProductRecords(satellite)
	if err != nil {
		return nil, publicError(err)
	}
	records := make([]PreciseStoreRecord, len(values))
	for i, value := range values {
		records[i] = PreciseStoreRecord(value)
	}
	return records, nil
}

// IsMemoryMapped reports whether the store is mapped from its file. One that was
// opened from bytes in memory is not.
func (a *PreciseInterpolantArtifact) IsMemoryMapped() (bool, error) {
	if a == nil {
		return false, ErrClosed
	}
	mapped, err := a.handle.IsMemoryMapped()
	return mapped, publicError(err)
}
