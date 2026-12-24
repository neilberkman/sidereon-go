package sidereon

import "sidereon.dev/go/v4/internal/native"

// EncounterFrame is the C B-plane frame. Unit vectors are dimensionless;
// relative position and miss distance are km; relative velocity and speed are
// km/s.
type EncounterFrame struct {
	// XHat is the dimensionless encounter-frame x unit vector.
	XHat [3]float64
	// YHat is the dimensionless encounter-frame y unit vector.
	YHat [3]float64
	// ZHat is the dimensionless encounter-frame z unit vector.
	ZHat [3]float64
	// RelativePositionKm is the relative position km in kilometres.
	RelativePositionKm [3]float64
	// RelativeVelocityKmPerS is the relative velocity km per s in kilometres per second.
	RelativeVelocityKmPerS [3]float64
	// MissKm is the miss km in kilometres.
	MissKm float64
	// RelativeSpeedKmPerS is the relative speed km per s in kilometres per second.
	RelativeSpeedKmPerS float64
}

// ConjunctionState contains an ECI position/velocity and a 3x3 position
// covariance. Position is km, velocity is km/s, and covariance is km^2.
type ConjunctionState struct {
	// PositionKm is the position km in kilometres.
	PositionKm [3]float64
	// VelocityKmPerS is the velocity km per s in kilometres per second.
	VelocityKmPerS [3]float64
	// CovarianceKm2 is the position covariance matrix in square kilometres.
	CovarianceKm2 [3][3]float64
}

// CollisionPC contains collision probability and encounter-plane diagnostics.
// Miss distance and sigmas are km; relative speed is km/s; PC is a probability.
type CollisionPC struct {
	// PC is the collision probability computed for this encounter.
	PC float64
	// MissKm is the miss km in kilometres.
	MissKm float64
	// RelativeSpeedKmPerS is the relative speed km per s in kilometres per second.
	RelativeSpeedKmPerS float64
	// SigmaXKm is the sigma x km in kilometres.
	SigmaXKm float64
	// SigmaZKm is the sigma z km in kilometres.
	SigmaZKm float64
}

// PCMethod selects the C collision-probability model.
type PCMethod uint32

const (
	// PCMethodAlfano2005 selects the Alfano 2005 PC method. It is the default.
	PCMethodAlfano2005 PCMethod = iota
	// PCMethodFosterEqualArea selects the Foster equal-area PC method.
	PCMethodFosterEqualArea
	// PCMethodFosterNumerical selects the Foster numerical PC method.
	PCMethodFosterNumerical
)

// PropagationForceModel selects the gravity and force model of a propagation.
type PropagationForceModel uint32

const (
	// PropagationForceModelDefault selects the engine's default for the call it
	// is given to. The Default function of the option type returns that model.
	PropagationForceModelDefault PropagationForceModel = iota
	// PropagationForceModelTwoBody selects the two-body force model.
	PropagationForceModelTwoBody
	// PropagationForceModelTwoBodyJ2 selects the two-body plus J2 force model.
	PropagationForceModelTwoBodyJ2
	// PropagationForceModelComposite selects the composite force model.
	PropagationForceModelComposite
	// PropagationForceModelEarthPhaseA selects the Earth Phase A force model.
	PropagationForceModelEarthPhaseA
	// PropagationForceModelEarthPhaseB selects the Earth Phase B force model.
	PropagationForceModelEarthPhaseB
)

// PropagationIntegrator selects the integrator of a propagation. The zero value
// is the engine's default.
type PropagationIntegrator uint32

const (
	// PropagationIntegratorAutomatic selects the default adaptive integrator
	// for a propagation configuration. Continuous output uses DP54.
	PropagationIntegratorAutomatic PropagationIntegrator = iota
	// PropagationIntegratorDP54 selects Dormand–Prince 5(4) for state propagation.
	PropagationIntegratorDP54
	// PropagationIntegratorRK4 selects the classical fourth-order RK4 integrator.
	PropagationIntegratorRK4
)

func nativeConjunctionState(value ConjunctionState) native.ConjunctionState {
	return native.ConjunctionState{PositionKm: value.PositionKm, VelocityKmPerS: value.VelocityKmPerS, CovarianceKm2: value.CovarianceKm2}
}

func publicEncounterFrame(value native.EncounterFrame) EncounterFrame {
	return EncounterFrame{XHat: value.XHat, YHat: value.YHat, ZHat: value.ZHat, RelativePositionKm: value.RelativePositionKm, RelativeVelocityKmPerS: value.RelativeVelocityKmPerS, MissKm: value.MissKm, RelativeSpeedKmPerS: value.RelativeSpeedKmPerS}
}

func publicCollisionPC(value native.CollisionPC) CollisionPC {
	return CollisionPC{PC: value.PC, MissKm: value.MissKm, RelativeSpeedKmPerS: value.RelativeSpeedKmPerS, SigmaXKm: value.SigmaXKm, SigmaZKm: value.SigmaZKm}
}

// BuildEncounterFrame computes the B-plane frame and relative geometry from
// two ECI states. Vectors use km and km/s.
func BuildEncounterFrame(position1Km, velocity1KmPerS, position2Km, velocity2KmPerS [3]float64) (EncounterFrame, error) {
	value, err := native.BuildEncounterFrame(position1Km, velocity1KmPerS, position2Km, velocity2KmPerS)
	return publicEncounterFrame(value), publicError(err)
}

// EncounterPlaneCovariance projects a position covariance in km^2 onto the
// frame's x/z encounter plane and returns a row-major 2x2 covariance.
func EncounterPlaneCovariance(frame EncounterFrame, covarianceKm2 [3][3]float64) ([2][2]float64, error) {
	value, err := native.EncounterPlaneCovariance(native.EncounterFrame{XHat: frame.XHat, YHat: frame.YHat, ZHat: frame.ZHat, RelativePositionKm: frame.RelativePositionKm, RelativeVelocityKmPerS: frame.RelativeVelocityKmPerS, MissKm: frame.MissKm, RelativeSpeedKmPerS: frame.RelativeSpeedKmPerS}, covarianceKm2)
	return value, publicError(err)
}

// CollisionProbability computes Pc from two ECI states, their 3x3 position
// covariances in km^2, a hard-body radius in km, and a C PCMethod.
func CollisionProbability(object1, object2 ConjunctionState, hardBodyRadiusKm float64, method PCMethod) (CollisionPC, error) {
	value, err := native.CollisionProbability(nativeConjunctionState(object1), nativeConjunctionState(object2), hardBodyRadiusKm, nativePCMethod(method))
	return publicCollisionPC(value), publicError(err)
}

// TCAFinderOptions controls the C coarse bracketing and time refinement.
// Both fields are seconds.
type TCAFinderOptions struct {
	// CoarseStepSeconds is the coarse step seconds in seconds.
	CoarseStepSeconds float64
	// TimeToleranceSeconds is the time tolerance seconds in seconds.
	TimeToleranceSeconds float64
}

// DefaultTCAFinderOptions returns the C engine defaults.
func DefaultTCAFinderOptions() (TCAFinderOptions, error) {
	value, err := native.TCAFinderDefaults()
	return TCAFinderOptions{CoarseStepSeconds: value.CoarseStepSeconds, TimeToleranceSeconds: value.TimeToleranceSeconds}, publicError(err)
}

// TCACandidate is a local time-of-closest-approach result. The absolute time
// is a split Julian date, while the relative time is seconds from the search
// window start. Relative position is primary minus secondary in the C TEME
// convention; geometry uses km and km/s.
type TCACandidate struct {
	// TCATimeJDWhole is the whole-number part of the candidate's Julian date.
	TCATimeJDWhole float64
	// TCATimeJDFraction is the fractional part of the candidate's Julian date.
	TCATimeJDFraction float64
	// TCASecondsSinceWindowStart is the candidate time from the search-window start, in seconds.
	TCASecondsSinceWindowStart float64
	// MissDistanceKm is the miss distance km in kilometres.
	MissDistanceKm float64
	// RelativePositionKm is the relative position km in kilometres.
	RelativePositionKm [3]float64
	// RelativeVelocityKmPerS is the relative velocity km per s in kilometres per second.
	RelativeVelocityKmPerS [3]float64
}

// TCA is the absolute split Julian date represented by a candidate.
func (c TCACandidate) TCA() JulianDate {
	return JulianDate{Whole: c.TCATimeJDWhole, Fraction: c.TCATimeJDFraction}
}

// TCAConjunction pairs a refined candidate with C collision-probability
// diagnostics.
type TCAConjunction struct {
	// Candidate is the candidate record.
	Candidate TCACandidate
	// CollisionProbability is the collision probability.
	CollisionProbability CollisionPC
}

func publicTCACandidate(value native.TCACandidate) TCACandidate {
	return TCACandidate{TCATimeJDWhole: value.TCATimeJDWhole, TCATimeJDFraction: value.TCATimeJDFraction, TCASecondsSinceWindowStart: value.TCASecondsSinceWindowStart, MissDistanceKm: value.MissDistanceKm, RelativePositionKm: value.RelativePositionKm, RelativeVelocityKmPerS: value.RelativeVelocityKmPerS}
}

func publicTCAConjunction(value native.TCAConjunction) TCAConjunction {
	return TCAConjunction{Candidate: publicTCACandidate(value.Candidate), CollisionProbability: publicCollisionPC(value.CollisionProbability)}
}

// FindTCACandidates searches two TLEs over a split-Julian-date window. TLE
// parsing, propagation, bracketing, and refinement all occur in C. A nil
// options pointer requests the C defaults.
func FindTCACandidates(primaryLine1, primaryLine2, secondaryLine1, secondaryLine2 string, start, end JulianDate, options *TCAFinderOptions) ([]TCACandidate, error) {
	var nativeOptions *native.TCAFinderOptions
	if options != nil {
		nativeOptions = &native.TCAFinderOptions{CoarseStepSeconds: options.CoarseStepSeconds, TimeToleranceSeconds: options.TimeToleranceSeconds}
	}
	values, err := native.FindTCACandidates([4]string{primaryLine1, primaryLine2, secondaryLine1, secondaryLine2}, start.Whole, start.Fraction, end.Whole, end.Fraction, nativeOptions)
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]TCACandidate, len(values))
	for i := range out {
		out[i] = publicTCACandidate(values[i])
	}
	return out, nil
}

// TCAPCOptions supplies the C TCA collision-probability inputs. When
// UseDefaultCovariance is true, a stated covariance matrix is refused.
// Caller-supplied PrimaryCovarianceKm2 and SecondaryCovarianceKm2 are read in
// GCRS (km^2), matching the frame into which TCACollisionProbability rotates
// the TEME relative state; rotate TEME position covariances at the TCA epoch
// with TCATEMEToGCRSPositionCovariance first.
type TCAPCOptions struct {
	// HardBodyRadiusKm is the hard body radius km in kilometres.
	HardBodyRadiusKm float64
	// Method is the selected method.
	Method PCMethod
	// UseDefaultCovariance selects the engine's default covariance. It also
	// applies when neither covariance is given.
	UseDefaultCovariance bool
	// PrimaryCovarianceKm2 is the primary GCRS position covariance in square kilometres (not TEME).
	PrimaryCovarianceKm2 [3][3]float64
	// SecondaryCovarianceKm2 is the secondary GCRS position covariance in square kilometres (not TEME).
	SecondaryCovarianceKm2 [3][3]float64
}

// TCAPropagatedCovariancePCOptions supplies initial state covariances and C
// propagation controls for covariance-aware TCA conjunctions. Covariances are
// row-major position/velocity state covariances in the C km-based convention;
// tolerances are dimensionless, integration steps are seconds, and MaxSteps
// is a count. When MuKm3PerS2Enabled is false, C uses its Earth default.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type TCAPropagatedCovariancePCOptions struct {
	// HardBodyRadiusKm is the hard body radius km in kilometres.
	HardBodyRadiusKm float64
	// Method is the selected method.
	Method PCMethod
	// PrimaryCovariance0 is the primary six-state covariance in the header's units.
	PrimaryCovariance0 [6][6]float64
	// SecondaryCovariance0 is the secondary six-state covariance in the header's units.
	SecondaryCovariance0 [6][6]float64
	// ForceModel is the propagation force model.
	ForceModel PropagationForceModel
	// Integrator is the propagation integrator.
	Integrator PropagationIntegrator
	// AbsTol is the absolute solver tolerance.
	// RK4 refuses a value that is not the default.
	AbsTol float64
	// RelTol is the relative solver tolerance.
	// Only Dormand-Prince 5(4) reads it. The other methods refuse a value that
	// is not the default; the automatic choice runs 8(5,3).
	RelTol float64
	// InitialStepSeconds is the initial step in seconds.
	// Dormand-Prince 8(5,3), which the automatic choice runs, refuses a value
	// that is not the default.
	InitialStepSeconds float64
	// MinStepSeconds is the min step seconds in seconds.
	MinStepSeconds float64
	// HasMinStepSeconds reports that MinStepSeconds is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero MinStepSeconds.
	HasMinStepSeconds bool
	// MaxStepSeconds is the max step seconds in seconds.
	MaxStepSeconds float64
	// MaxSteps is the maximum solver step count.
	MaxSteps uint32
	// MuKm3PerS2Enabled selects the caller-supplied gravitational parameter when true.
	MuKm3PerS2Enabled bool
	// MuKm3PerS2 is the gravitational parameter in km³/s² used when
	// MuKm3PerS2Enabled is true. PropagationForceModelEarthPhaseA and
	// PropagationForceModelEarthPhaseB have their own gravitational parameter;
	// a value given here is refused with them. In a
	// PropagationForceModelComposite it applies to two-body and zonal gravity;
	// the other components keep their own values.
	MuKm3PerS2 float64
	// ForceOptions configures additional forces used for covariance propagation.
	ForceOptions *TCAForceOptions
	// ProcessNoise configures additive RTN acceleration process noise applied
	// during covariance transport; nil disables process noise.
	ProcessNoise *ProcessNoise
}

// TCATLEPair is one caller-owned TLE pair in a serial screening catalog. C
// copies the lines during each screening call; the Go strings are not retained.
type TCATLEPair struct {
	// Line1 is the primary object's first TLE line.
	Line1 string
	// Line2 is the primary object's second TLE line.
	Line2 string
}

// TCAScreeningHit identifies a threshold TCA candidate by its original
// secondary catalog index. Results retain C's screening order.
type TCAScreeningHit struct {
	// SecondaryIndex is the zero-based index of the secondary TLE in the input catalog.
	SecondaryIndex int
	// Candidate is the candidate record.
	Candidate TCACandidate
}

// TCAScreeningConjunctionHit identifies a threshold TCA conjunction by its
// original secondary catalog index. Results retain C's screening order.
type TCAScreeningConjunctionHit struct {
	// SecondaryIndex is the zero-based index of the secondary TLE in the input catalog.
	SecondaryIndex int
	// Conjunction is the conjunction record.
	Conjunction TCAConjunction
}

// TCATEMEToGCRSPositionCovariance rotates a 3x3 Cartesian TEME position
// covariance matrix (km^2, row-major) into GCRS at the split Julian date
// epoch (P_gcrs = R * P_teme * R^T). It uses the same TEME-to-GCRS rotation
// matrix that TCACollisionProbability applies to the candidate relative state.
func TCATEMEToGCRSPositionCovariance(covarianceTEMEKm2 [3][3]float64, epoch JulianDate) ([3][3]float64, error) {
	value, err := native.TCATEMEToGCRSPositionCovariance(covarianceTEMEKm2, epoch.Whole, epoch.Fraction)
	return value, publicError(err)
}

func nativeTCAPCOptions(value TCAPCOptions) native.TCAPCOptions {
	stated := value.PrimaryCovarianceKm2 != [3][3]float64{} || value.SecondaryCovarianceKm2 != [3][3]float64{}
	return native.TCAPCOptions{HardBodyRadiusKm: value.HardBodyRadiusKm, Method: nativePCMethod(value.Method), UseDefaultCovariance: value.UseDefaultCovariance || !stated, PrimaryCovarianceKm2: value.PrimaryCovarianceKm2, SecondaryCovarianceKm2: value.SecondaryCovarianceKm2}
}

// TCACollisionProbability computes Pc in GCRS for a TEME candidate already
// refined by C. options.PrimaryCovarianceKm2 and options.SecondaryCovarianceKm2
// are read in GCRS (km^2), not TEME; rotate TEME covariances at candidate.TCA()
// with TCATEMEToGCRSPositionCovariance (or FrameTEMEToGCRSMatrix) first.
func TCACollisionProbability(candidate TCACandidate, options TCAPCOptions) (TCAConjunction, error) {
	if err := checkModes(anyUse, options); err != nil {
		return TCAConjunction{}, err
	}
	value, err := native.TCACollisionProbability(native.TCACandidate{TCATimeJDWhole: candidate.TCATimeJDWhole, TCATimeJDFraction: candidate.TCATimeJDFraction, TCASecondsSinceWindowStart: candidate.TCASecondsSinceWindowStart, MissDistanceKm: candidate.MissDistanceKm, RelativePositionKm: candidate.RelativePositionKm, RelativeVelocityKmPerS: candidate.RelativeVelocityKmPerS}, nativeTCAPCOptions(options))
	return publicTCAConjunction(value), publicError(err)
}

// FindTCAConjunctions combines C TCA refinement and GCRS collision-probability
// evaluation for every local minimum in a TLE pair's search window.
// pcOptions covariances are read in GCRS (km^2), not TEME.
func FindTCAConjunctions(primaryLine1, primaryLine2, secondaryLine1, secondaryLine2 string, start, end JulianDate, tcaOptions *TCAFinderOptions, pcOptions TCAPCOptions) ([]TCAConjunction, error) {
	if err := checkModes(anyUse, pcOptions); err != nil {
		return nil, err
	}
	var nativeOptions *native.TCAFinderOptions
	if tcaOptions != nil {
		nativeOptions = &native.TCAFinderOptions{CoarseStepSeconds: tcaOptions.CoarseStepSeconds, TimeToleranceSeconds: tcaOptions.TimeToleranceSeconds}
	}
	values, err := native.FindTCAConjunctions([4]string{primaryLine1, primaryLine2, secondaryLine1, secondaryLine2}, start.Whole, start.Fraction, end.Whole, end.Fraction, nativeOptions, nativeTCAPCOptions(pcOptions))
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]TCAConjunction, len(values))
	for i := range out {
		out[i] = publicTCAConjunction(values[i])
	}
	return out, nil
}

// FindTCAConjunctionsWithPropagatedCovarianceFromTLEs combines C TCA
// refinement with covariance propagation to each candidate TCA.
func FindTCAConjunctionsWithPropagatedCovarianceFromTLEs(primaryLine1, primaryLine2, secondaryLine1, secondaryLine2 string, start, end JulianDate, tcaOptions *TCAFinderOptions, pcOptions TCAPropagatedCovariancePCOptions) ([]TCAConjunction, error) {
	if err := checkModes(anyUse, pcOptions); err != nil {
		return nil, err
	}
	pcOptions = tcaPropagatedCovariancePCOptionsDefaults.complete(pcOptions)
	var nativeOptions *native.TCAFinderOptions
	if tcaOptions != nil {
		nativeOptions = &native.TCAFinderOptions{CoarseStepSeconds: tcaOptions.CoarseStepSeconds, TimeToleranceSeconds: tcaOptions.TimeToleranceSeconds}
	}
	var nativeNoise *native.NativeProcessNoise
	if pcOptions.ProcessNoise != nil {
		n := nativeProcessNoise(*pcOptions.ProcessNoise)
		nativeNoise = &n
	}
	values, err := native.FindTCAConjunctionsWithPropagatedCovarianceFromTLEs(
		[4]string{primaryLine1, primaryLine2, secondaryLine1, secondaryLine2},
		start.Whole, start.Fraction, end.Whole, end.Fraction, nativeOptions,
		native.TCAPropagatedCovariancePCOptions{
			ForceOptions:         orbitOptional(pcOptions.ForceOptions, nativeTCAForceOptions),
			ProcessNoise:         nativeNoise,
			HardBodyRadiusKm:     pcOptions.HardBodyRadiusKm,
			Method:               nativePCMethod(pcOptions.Method),
			PrimaryCovariance0:   pcOptions.PrimaryCovariance0,
			SecondaryCovariance0: pcOptions.SecondaryCovariance0,
			ForceModel:           nativePropagationForceModel(pcOptions.ForceModel),
			Integrator:           nativePropagationIntegrator(pcOptions.Integrator),
			AbsTol:               pcOptions.AbsTol,
			RelTol:               pcOptions.RelTol,
			InitialStepSeconds:   pcOptions.InitialStepSeconds,
			MinStepSeconds:       pcOptions.MinStepSeconds,
			MaxStepSeconds:       pcOptions.MaxStepSeconds,
			MaxSteps:             pcOptions.MaxSteps,
			MuKm3PerS2Enabled:    pcOptions.MuKm3PerS2Enabled,
			MuKm3PerS2:           pcOptions.MuKm3PerS2,
		},
	)
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]TCAConjunction, len(values))
	for i := range out {
		out[i] = publicTCAConjunction(values[i])
	}
	return out, nil
}

// ScreenTCACandidatesFromTLECatalog serially screens a primary TLE against
// the supplied catalog in C. Secondary indices and result ordering are copied
// exactly from the C screening output.
func ScreenTCACandidatesFromTLECatalog(primaryLine1, primaryLine2 string, secondaries []TCATLEPair, start, end JulianDate, missDistanceThresholdKm float64, options *TCAFinderOptions) ([]TCAScreeningHit, error) {
	nativeSecondaries := make([]native.TCATLEPair, len(secondaries))
	for i, pair := range secondaries {
		nativeSecondaries[i] = native.TCATLEPair{Line1: pair.Line1, Line2: pair.Line2}
	}
	values, err := native.ScreenTCACandidatesFromTLECatalog(primaryLine1, primaryLine2, nativeSecondaries, start.Whole, start.Fraction, end.Whole, end.Fraction, missDistanceThresholdKm, nativeOptions(options))
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]TCAScreeningHit, len(values))
	for i, value := range values {
		out[i] = TCAScreeningHit{SecondaryIndex: value.SecondaryIndex, Candidate: publicTCACandidate(value.Candidate)}
	}
	return out, nil
}

// ScreenTCAConjunctionsFromTLECatalog serially screens a primary TLE against
// the supplied catalog and computes C collision probabilities in GCRS for
// threshold breaches. pcOptions covariances are read in GCRS (km^2), not TEME.
// Secondary indices and result ordering are preserved.
func ScreenTCAConjunctionsFromTLECatalog(primaryLine1, primaryLine2 string, secondaries []TCATLEPair, start, end JulianDate, missDistanceThresholdKm float64, tcaOptions *TCAFinderOptions, pcOptions TCAPCOptions) ([]TCAScreeningConjunctionHit, error) {
	if err := checkModes(anyUse, pcOptions); err != nil {
		return nil, err
	}
	nativeSecondaries := make([]native.TCATLEPair, len(secondaries))
	for i, pair := range secondaries {
		nativeSecondaries[i] = native.TCATLEPair{Line1: pair.Line1, Line2: pair.Line2}
	}
	values, err := native.ScreenTCAConjunctionsFromTLECatalog(primaryLine1, primaryLine2, nativeSecondaries, start.Whole, start.Fraction, end.Whole, end.Fraction, missDistanceThresholdKm, nativeOptions(tcaOptions), nativeTCAPCOptions(pcOptions))
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]TCAScreeningConjunctionHit, len(values))
	for i, value := range values {
		out[i] = TCAScreeningConjunctionHit{SecondaryIndex: value.SecondaryIndex, Conjunction: publicTCAConjunction(value.Conjunction)}
	}
	return out, nil
}

func nativeOptions(value *TCAFinderOptions) *native.TCAFinderOptions {
	if value == nil {
		return nil
	}
	return &native.TCAFinderOptions{CoarseStepSeconds: value.CoarseStepSeconds, TimeToleranceSeconds: value.TimeToleranceSeconds}
}

// TCAForceOptions configures the forces used to transport conjunction covariances.
// Use Equal to compare values.
type TCAForceOptions struct {
	// ForceComponents selects and configures the additive forces.
	ForceComponents ForceModelComponents
	// GravityTideSystem selects the Earth gravity tide convention.
	GravityTideSystem GravityTideSystem
}

// Equal compares the gravity tide convention and enabled force components.
func (value TCAForceOptions) Equal(other TCAForceOptions) bool {
	return value.GravityTideSystem == other.GravityTideSystem && value.ForceComponents.Equal(other.ForceComponents)
}

func nativeTCAForceOptions(value TCAForceOptions) native.TCAForceOptions {
	return native.TCAForceOptions{
		ForceComponents: nativeForceComponents(value.ForceComponents),
		Environment:     nativePropagationEnvironment(value.ForceComponents, PropagationEnvironment{GravityTideSystem: value.GravityTideSystem}),
	}
}
