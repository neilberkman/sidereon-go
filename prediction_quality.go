package sidereon

import "sidereon.dev/go/v4/internal/native"

const (
	// PredictionMaxSpanEpochs is the largest number of epochs a PredictionSpan
	// may hold.
	PredictionMaxSpanEpochs = native.PredictionMaxSpanEpochsValue
	// PredictionDefaultGridLatitudeBands is the latitude band count of the
	// default equal-area ReceiverGrid.
	PredictionDefaultGridLatitudeBands = native.PredictionDefaultGridLatitudeBandsValue
	// PredictionDefaultGridLongitudes is the longitudes-per-band count of the
	// default equal-area ReceiverGrid.
	PredictionDefaultGridLongitudes = native.PredictionDefaultGridLongitudesValue
	// PredictionMaxGridReceivers is the largest number of receivers a
	// ReceiverGrid may hold.
	PredictionMaxGridReceivers = native.PredictionMaxGridReceiversValue
)

// PredictionSpan represents a regularly sampled J2000 time span for prediction
// quality and continuity evaluations.
type PredictionSpan struct {
	StartJ2000S float64
	EndJ2000S   float64
	StepS       float64
}

// ReceiverGrid owns an Earth-fixed receiver grid used for line-of-sight
// prediction quality statistics. Call Close when finished.
type ReceiverGrid struct {
	_      noCopy
	handle *native.ReceiverGrid
}

// PredictionQualityOptions configures AssessPrediction and
// AssessPredictionContinuity.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type PredictionQualityOptions struct {
	// Triad selects inertial or Earth-fixed velocity for the RTN triad.
	Triad TriadVelocity
	// VelocityHalfStepS is the half step in seconds for velocity and clock-rate differences.
	VelocityHalfStepS float64
	// UseCustomSISREWeights switches from Montenbruck 2018 weights to SISREWeights.
	UseCustomSISREWeights bool
	// SISREWeights supplies custom radial and transverse/normal weights;
	// UseCustomSISREWeights states it when it is zero.
	SISREWeights SISREWeights
	// ClockDatum selects per-epoch system median alignment or unadjusted clock errors.
	ClockDatum ClockDatum
	// Grid optionally borrows a ReceiverGrid; nil selects the default 36x72 equal-area grid.
	Grid *ReceiverGrid
	// ElevationMaskDeg sets the elevation mask in degrees within [-90, 90].
	ElevationMaskDeg float64
	// ChipRateHz is the code chip rate in chips/s.
	ChipRateHz float64
	// CarrierHz is the carrier frequency in Hz.
	CarrierHz float64
}

// LineOfSightErrorStats reports line-of-sight range, range-rate, code-phase,
// and Doppler error statistics across visible grid receivers.
type LineOfSightErrorStats struct {
	Present              bool
	Count                int
	RangeMaxAbsM         float64
	RangeRMSM            float64
	RangeRateMaxAbsMS    float64
	RangeRateRMSMS       float64
	CodePhaseMaxAbsChips float64
	CodePhaseRMSChips    float64
	DopplerMaxAbsHz      float64
	DopplerRMSHz         float64
}

// PredictionEpochQuality reports per-epoch orbit, clock, SISRE, and
// line-of-sight errors for one satellite.
type PredictionEpochQuality struct {
	EpochIndex       int
	TJ2000S          float64
	Components       RTNComponents
	Orbit3DM         float64
	HasClockM        bool
	ClockM           float64
	HasClockRateMS   bool
	ClockRateMS      float64
	SISREOrbitM      float64
	HasSISREM        bool
	SISREM           float64
	LineOfSightOrbit LineOfSightErrorStats
	LineOfSight      LineOfSightErrorStats
}

// PredictionCoverage reports epoch availability and scoring counts for one
// satellite over a prediction span.
type PredictionCoverage struct {
	Epochs           int
	Scored           int
	Clocked          int
	TruthMissing     int
	PredictedMissing int
}

// SatellitePredictionSummary reports summary error statistics and coverage for
// one satellite in a PredictionQualityReport.
type SatellitePredictionSummary struct {
	Satellite        string
	HasOrbitRegime   bool
	OrbitRegime      OrbitRegime
	HasSISREWeights  bool
	SISREWeights     SISREWeights
	EpochCount       int
	Radial           ErrorStats
	Transverse       ErrorStats
	Normal           ErrorStats
	Orbit3D          ErrorStats
	SISREOrbit       ErrorStats
	Clock            ErrorStats
	SISRE            ErrorStats
	LineOfSightOrbit LineOfSightErrorStats
	LineOfSight      LineOfSightErrorStats
	Coverage         PredictionCoverage
}

// PredictionContinuity reports inter-prediction overlap and maximum orbit,
// clock, and line-of-sight discontinuities for one satellite.
type PredictionContinuity struct {
	Satellite          string
	OverlapEpochs      int
	HasOverlapStart    bool
	OverlapStartJ2000S float64
	HasOverlapEnd      bool
	OverlapEndJ2000S   float64
	HasOrbit3DMaxM     bool
	Orbit3DMaxM        float64
	HasClockMaxAbsM    bool
	ClockMaxAbsM       float64
	LineOfSightOrbit   LineOfSightErrorStats
	LineOfSight        LineOfSightErrorStats
}

// PredictionQualityReport owns the output of AssessPrediction. Call Close when
// finished.
type PredictionQualityReport struct {
	_      noCopy
	handle *native.PredictionQualityReport
}

// PredictionContinuityReport owns the output of AssessPredictionContinuity.
// Call Close when finished.
type PredictionContinuityReport struct {
	_      noCopy
	handle *native.PredictionContinuityReport
}

func losErrorStatsFromNative(v native.LineOfSightErrorStats) LineOfSightErrorStats {
	return LineOfSightErrorStats(v)
}

func predictionEpochQualityFromNative(v native.PredictionEpochQuality) PredictionEpochQuality {
	return PredictionEpochQuality{
		EpochIndex:       v.EpochIndex,
		TJ2000S:          v.TJ2000S,
		Components:       publicRTNComponents(v.Components),
		Orbit3DM:         v.Orbit3DM,
		HasClockM:        v.HasClockM,
		ClockM:           v.ClockM,
		HasClockRateMS:   v.HasClockRateMS,
		ClockRateMS:      v.ClockRateMS,
		SISREOrbitM:      v.SISREOrbitM,
		HasSISREM:        v.HasSISREM,
		SISREM:           v.SISREM,
		LineOfSightOrbit: losErrorStatsFromNative(v.LineOfSightOrbit),
		LineOfSight:      losErrorStatsFromNative(v.LineOfSight),
	}
}

func satellitePredictionSummaryFromNative(v native.SatellitePredictionSummary) SatellitePredictionSummary {
	return SatellitePredictionSummary{
		Satellite:        v.Satellite,
		HasOrbitRegime:   v.HasOrbitRegime,
		OrbitRegime:      OrbitRegime(v.OrbitRegime),
		HasSISREWeights:  v.HasSISREWeights,
		SISREWeights:     publicSISREWeights(v.SISREWeights),
		EpochCount:       v.EpochCount,
		Radial:           publicErrorStats(v.Radial),
		Transverse:       publicErrorStats(v.Transverse),
		Normal:           publicErrorStats(v.Normal),
		Orbit3D:          publicErrorStats(v.Orbit3D),
		SISREOrbit:       publicErrorStats(v.SISREOrbit),
		Clock:            publicErrorStats(v.Clock),
		SISRE:            publicErrorStats(v.SISRE),
		LineOfSightOrbit: losErrorStatsFromNative(v.LineOfSightOrbit),
		LineOfSight:      losErrorStatsFromNative(v.LineOfSight),
		Coverage:         PredictionCoverage(v.Coverage),
	}
}

func predictionContinuityFromNative(v native.PredictionContinuity) PredictionContinuity {
	return PredictionContinuity{
		Satellite:          v.Satellite,
		OverlapEpochs:      v.OverlapEpochs,
		HasOverlapStart:    v.HasOverlapStart,
		OverlapStartJ2000S: v.OverlapStartJ2000S,
		HasOverlapEnd:      v.HasOverlapEnd,
		OverlapEndJ2000S:   v.OverlapEndJ2000S,
		HasOrbit3DMaxM:     v.HasOrbit3DMaxM,
		Orbit3DMaxM:        v.Orbit3DMaxM,
		HasClockMaxAbsM:    v.HasClockMaxAbsM,
		ClockMaxAbsM:       v.ClockMaxAbsM,
		LineOfSightOrbit:   losErrorStatsFromNative(v.LineOfSightOrbit),
		LineOfSight:        losErrorStatsFromNative(v.LineOfSight),
	}
}

func predictionQualityOptionsToNative(v PredictionQualityOptions) (native.PredictionQualityOptions, error) {
	v = predictionQualityOptionsDefaults.complete(v)
	var nGrid *native.ReceiverGrid
	if v.Grid != nil {
		if v.Grid.handle == nil {
			return native.PredictionQualityOptions{}, ErrClosed
		}
		nGrid = v.Grid.handle
	}
	return native.PredictionQualityOptions{
		Triad:                 native.TriadVelocity(v.Triad),
		VelocityHalfStepS:     v.VelocityHalfStepS,
		UseCustomSISREWeights: v.UseCustomSISREWeights,
		SISREWeights:          nativeSISREWeights(v.SISREWeights),
		ClockDatum:            native.ClockDatum(v.ClockDatum),
		Grid:                  nGrid,
		ElevationMaskDeg:      v.ElevationMaskDeg,
		ChipRateHz:            v.ChipRateHz,
		CarrierHz:             v.CarrierHz,
	}, nil
}

// NewPredictionSpan validates and constructs a PredictionSpan over
// [startJ2000S, endJ2000S] sampled every stepS seconds.
func NewPredictionSpan(startJ2000S, endJ2000S, stepS float64) (PredictionSpan, error) {
	v, err := native.PredictionSpanNew(startJ2000S, endJ2000S, stepS)
	return PredictionSpan(v), publicError(err)
}

// InstantPredictionSpan validates and constructs a single-epoch PredictionSpan
// at tJ2000S.
func InstantPredictionSpan(tJ2000S float64) (PredictionSpan, error) {
	v, err := native.PredictionSpanInstant(tJ2000S)
	return PredictionSpan(v), publicError(err)
}

// Epochs expands the span into its strictly increasing J2000 epoch slice.
func (s PredictionSpan) Epochs() ([]float64, error) {
	epochs, err := native.PredictionSpanEpochs(native.PredictionSpan(s))
	return epochs, publicError(err)
}

// DefaultReceiverGrid builds the default 36x72 equal-area Earth-fixed receiver
// grid.
func DefaultReceiverGrid() (*ReceiverGrid, error) {
	handle, err := native.ReceiverGridDefault()
	if err != nil {
		return nil, publicError(err)
	}
	return &ReceiverGrid{handle: handle}, nil
}

// EqualAreaReceiverGrid builds an equal-area Earth-fixed receiver grid with
// latitudeBands bands and longitudes receivers per band.
func EqualAreaReceiverGrid(latitudeBands, longitudes int) (*ReceiverGrid, error) {
	handle, err := native.ReceiverGridEqualArea(latitudeBands, longitudes)
	if err != nil {
		return nil, publicError(err)
	}
	return &ReceiverGrid{handle: handle}, nil
}

// ReceiverGridFromECEFM builds a ReceiverGrid from caller-supplied Earth-fixed
// [x, y, z] receiver coordinates in meters.
func ReceiverGridFromECEFM(positionsECEFM [][3]float64) (*ReceiverGrid, error) {
	handle, err := native.ReceiverGridFromECEFM(positionsECEFM)
	if err != nil {
		return nil, publicError(err)
	}
	return &ReceiverGrid{handle: handle}, nil
}

// Close releases the native receiver grid handle. Repeated calls are safe.
func (g *ReceiverGrid) Close() error {
	if g == nil || g.handle == nil {
		return nil
	}
	return publicError(g.handle.Close())
}

// ReceiverCount returns the number of receivers in the grid.
func (g *ReceiverGrid) ReceiverCount() (int, error) {
	if g == nil || g.handle == nil {
		return 0, ErrClosed
	}
	n, err := g.handle.ReceiverCount()
	return n, publicError(err)
}

// PositionsECEFM returns all Earth-fixed receiver coordinates in meters.
func (g *ReceiverGrid) PositionsECEFM() ([][3]float64, error) {
	if g == nil || g.handle == nil {
		return nil, ErrClosed
	}
	positions, err := g.handle.PositionsECEFM()
	return positions, publicError(err)
}

// DefaultPredictionQualityOptions returns the engine default prediction quality
// options with Grid set to nil (selecting the default 36x72 equal-area grid).
func DefaultPredictionQualityOptions() (PredictionQualityOptions, error) {
	v, err := native.PredictionQualityOptionsDefault()
	if err != nil {
		return PredictionQualityOptions{}, publicError(err)
	}
	return PredictionQualityOptions{
		Triad:                 TriadVelocity(v.Triad),
		VelocityHalfStepS:     v.VelocityHalfStepS,
		UseCustomSISREWeights: v.UseCustomSISREWeights,
		SISREWeights:          publicSISREWeights(v.SISREWeights),
		ClockDatum:            ClockDatum(v.ClockDatum),
		ElevationMaskDeg:      v.ElevationMaskDeg,
		ChipRateHz:            v.ChipRateHz,
		CarrierHz:             v.CarrierHz,
	}, nil
}

// AssessPrediction assesses a predicted ephemeris source against a truth
// ephemeris source over span for satellites. Passing nil for options uses
// DefaultPredictionQualityOptions.
func AssessPrediction(predicted, truth EphemerisSourceRef, satellites []string, span PredictionSpan, options *PredictionQualityOptions) (*PredictionQualityReport, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	nPred, err := nativeEphemerisSourceRef(predicted)
	if err != nil {
		return nil, err
	}
	nTruth, err := nativeEphemerisSourceRef(truth)
	if err != nil {
		return nil, err
	}
	var nOpts *native.PredictionQualityOptions
	if options != nil {
		converted, convErr := predictionQualityOptionsToNative(*options)
		if convErr != nil {
			return nil, convErr
		}
		nOpts = &converted
	}
	handle, err := native.PredictionQualityAssess(nPred, nTruth, satellites, native.PredictionSpan(span), nOpts)
	if err != nil {
		return nil, publicError(err)
	}
	return &PredictionQualityReport{handle: handle}, nil
}

// AssessPredictionContinuity measures continuity between earlier and later
// ephemeris predictions over span for satellites. Passing nil for options uses
// DefaultPredictionQualityOptions; stated SISREWeights are refused.
func AssessPredictionContinuity(earlier, later EphemerisSourceRef, satellites []string, span PredictionSpan, options *PredictionQualityOptions) (*PredictionContinuityReport, error) {
	if err := checkModes(continuityOfOrbits, options); err != nil {
		return nil, err
	}
	nEarlier, err := nativeEphemerisSourceRef(earlier)
	if err != nil {
		return nil, err
	}
	nLater, err := nativeEphemerisSourceRef(later)
	if err != nil {
		return nil, err
	}
	var nOpts *native.PredictionQualityOptions
	if options != nil {
		converted, convErr := predictionQualityOptionsToNative(*options)
		if convErr != nil {
			return nil, convErr
		}
		nOpts = &converted
	}
	handle, err := native.PredictionQualityContinuity(nEarlier, nLater, satellites, native.PredictionSpan(span), nOpts)
	if err != nil {
		return nil, publicError(err)
	}
	return &PredictionContinuityReport{handle: handle}, nil
}

// Close releases the native prediction quality report handle. Repeated calls
// are safe.
func (r *PredictionQualityReport) Close() error {
	if r == nil || r.handle == nil {
		return nil
	}
	return publicError(r.handle.Close())
}

// Epochs returns the evaluated J2000 epochs of the report.
func (r *PredictionQualityReport) Epochs() ([]float64, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	epochs, err := r.handle.Epochs()
	return epochs, publicError(err)
}

// SatelliteCount returns the number of per-satellite summaries in the report.
func (r *PredictionQualityReport) SatelliteCount() (int, error) {
	if r == nil || r.handle == nil {
		return 0, ErrClosed
	}
	n, err := r.handle.SatelliteCount()
	return n, publicError(err)
}

// SatelliteSummary returns summary error statistics and coverage for satellite
// index.
func (r *PredictionQualityReport) SatelliteSummary(index int) (SatellitePredictionSummary, error) {
	if r == nil || r.handle == nil {
		return SatellitePredictionSummary{}, ErrClosed
	}
	v, err := r.handle.SatelliteSummary(index)
	if err != nil {
		return SatellitePredictionSummary{}, publicError(err)
	}
	return satellitePredictionSummaryFromNative(v), nil
}

// SatelliteEpochs returns per-epoch quality differences for satellite index.
func (r *PredictionQualityReport) SatelliteEpochs(index int) ([]PredictionEpochQuality, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	rows, err := r.handle.SatelliteEpochs(index)
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]PredictionEpochQuality, len(rows))
	for i, row := range rows {
		out[i] = predictionEpochQualityFromNative(row)
	}
	return out, nil
}

// Close releases the native prediction continuity report handle. Repeated calls
// are safe.
func (r *PredictionContinuityReport) Close() error {
	if r == nil || r.handle == nil {
		return nil
	}
	return publicError(r.handle.Close())
}

// Epochs returns the evaluated J2000 epochs of the continuity report.
func (r *PredictionContinuityReport) Epochs() ([]float64, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	epochs, err := r.handle.Epochs()
	return epochs, publicError(err)
}

// Satellites returns per-satellite continuity rows from the report.
func (r *PredictionContinuityReport) Satellites() ([]PredictionContinuity, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	rows, err := r.handle.Satellites()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]PredictionContinuity, len(rows))
	for i, row := range rows {
		out[i] = predictionContinuityFromNative(row)
	}
	return out, nil
}
