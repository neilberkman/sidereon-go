package sidereon

import "sidereon.dev/go/v4/internal/native"

// TCAPCOptionsV2 supplies TCA collision-probability options with independent
// per-side default-covariance flags. When UseDefaultPrimaryCovariance is true,
// the engine uses I_3 km^2 for the primary object and a stated
// PrimaryCovarianceKm2 is refused; likewise for UseDefaultSecondaryCovariance. Caller-supplied
// covariances are read in GCRS (km^2).
type TCAPCOptionsV2 struct {
	// HardBodyRadiusKm is the combined hard-body radius in kilometres.
	HardBodyRadiusKm float64
	// Method selects the collision-probability algorithm.
	Method PCMethod
	// UseDefaultPrimaryCovariance selects the engine default I_3 km^2 covariance for the primary object.
	UseDefaultPrimaryCovariance bool
	// PrimaryCovarianceKm2 is the primary GCRS position covariance in square kilometres.
	PrimaryCovarianceKm2 [3][3]float64
	// UseDefaultSecondaryCovariance selects the engine default I_3 km^2 covariance for the secondary object.
	UseDefaultSecondaryCovariance bool
	// SecondaryCovarianceKm2 is the secondary GCRS position covariance in square kilometres.
	SecondaryCovarianceKm2 [3][3]float64
}

// DefaultTCAPCOptionsV2 returns the engine defaults for TCAPCOptionsV2
// (PCMethodAlfano2005 with both default covariance flags enabled).
func DefaultTCAPCOptionsV2() (TCAPCOptionsV2, error) {
	v, err := native.DefaultTCAPCOptionsV2()
	return TCAPCOptionsV2{
		HardBodyRadiusKm:              v.HardBodyRadiusKm,
		Method:                        publicPCMethod(v.Method),
		UseDefaultPrimaryCovariance:   v.UseDefaultPrimaryCovariance,
		PrimaryCovarianceKm2:          v.PrimaryCovarianceKm2,
		UseDefaultSecondaryCovariance: v.UseDefaultSecondaryCovariance,
		SecondaryCovarianceKm2:        v.SecondaryCovarianceKm2,
	}, publicError(err)
}

func nativeTCAPCOptionsV2(v TCAPCOptionsV2) native.TCAPCOptionsV2 {
	// A side without a covariance has the engine's default.
	v.UseDefaultPrimaryCovariance = v.UseDefaultPrimaryCovariance || v.PrimaryCovarianceKm2 == [3][3]float64{}
	v.UseDefaultSecondaryCovariance = v.UseDefaultSecondaryCovariance || v.SecondaryCovarianceKm2 == [3][3]float64{}
	return native.TCAPCOptionsV2{
		HardBodyRadiusKm:              v.HardBodyRadiusKm,
		Method:                        nativePCMethod(v.Method),
		UseDefaultPrimaryCovariance:   v.UseDefaultPrimaryCovariance,
		PrimaryCovarianceKm2:          v.PrimaryCovarianceKm2,
		UseDefaultSecondaryCovariance: v.UseDefaultSecondaryCovariance,
		SecondaryCovarianceKm2:        v.SecondaryCovarianceKm2,
	}
}

// DefaultTCAPropagatedCovariancePCOptionsV2 returns the engine defaults for
// propagated-covariance TCA conjunctions with ProcessNoise initialized to
// ProcessNoiseNone.
func DefaultTCAPropagatedCovariancePCOptionsV2() (TCAPropagatedCovariancePCOptions, error) {
	v, err := native.DefaultTCAPropagatedCovariancePCOptionsV2()
	if err != nil {
		return TCAPropagatedCovariancePCOptions{}, publicError(err)
	}
	var noise *ProcessNoise
	if v.ProcessNoise != nil {
		n := ProcessNoise{
			Kind:            ProcessNoiseKind(v.ProcessNoise.Kind),
			RadialKm2S3:     v.ProcessNoise.RadialKm2S3,
			TransverseKm2S3: v.ProcessNoise.TransverseKm2S3,
			NormalKm2S3:     v.ProcessNoise.NormalKm2S3,
		}
		noise = &n
	}
	return TCAPropagatedCovariancePCOptions{
		HardBodyRadiusKm:     v.HardBodyRadiusKm,
		Method:               publicPCMethod(v.Method),
		PrimaryCovariance0:   v.PrimaryCovariance0,
		SecondaryCovariance0: v.SecondaryCovariance0,
		ForceModel:           publicPropagationForceModel(v.ForceModel),
		Integrator:           publicPropagationIntegrator(v.Integrator),
		AbsTol:               v.AbsTol,
		RelTol:               v.RelTol,
		InitialStepSeconds:   v.InitialStepSeconds,
		HasMinStepSeconds:    true, MinStepSeconds: v.MinStepSeconds,
		MaxStepSeconds:    v.MaxStepSeconds,
		MaxSteps:          v.MaxSteps,
		MuKm3PerS2Enabled: v.MuKm3PerS2Enabled,
		MuKm3PerS2:        v.MuKm3PerS2,
		ProcessNoise:      noise,
	}, nil
}

// TCACollisionProbabilityV2 computes Pc in GCRS for a refined TEME candidate
// using independent per-side default-covariance flags.
func TCACollisionProbabilityV2(candidate TCACandidate, options TCAPCOptionsV2) (TCAConjunction, error) {
	if err := checkModes(anyUse, options); err != nil {
		return TCAConjunction{}, err
	}
	value, err := native.TCACollisionProbabilityV2(
		native.TCACandidate{
			TCATimeJDWhole:             candidate.TCATimeJDWhole,
			TCATimeJDFraction:          candidate.TCATimeJDFraction,
			TCASecondsSinceWindowStart: candidate.TCASecondsSinceWindowStart,
			MissDistanceKm:             candidate.MissDistanceKm,
			RelativePositionKm:         candidate.RelativePositionKm,
			RelativeVelocityKmPerS:     candidate.RelativeVelocityKmPerS,
		},
		nativeTCAPCOptionsV2(options),
	)
	return publicTCAConjunction(value), publicError(err)
}

// FindTCAConjunctionsV2 combines TCA refinement and GCRS collision-probability
// evaluation with independent per-side default-covariance flags.
func FindTCAConjunctionsV2(primaryLine1, primaryLine2, secondaryLine1, secondaryLine2 string, start, end JulianDate, tcaOptions *TCAFinderOptions, pcOptions TCAPCOptionsV2) ([]TCAConjunction, error) {
	if err := checkModes(anyUse, pcOptions); err != nil {
		return nil, err
	}
	var nativeOptions *native.TCAFinderOptions
	if tcaOptions != nil {
		nativeOptions = &native.TCAFinderOptions{CoarseStepSeconds: tcaOptions.CoarseStepSeconds, TimeToleranceSeconds: tcaOptions.TimeToleranceSeconds}
	}
	values, err := native.FindTCAConjunctionsV2(
		[4]string{primaryLine1, primaryLine2, secondaryLine1, secondaryLine2},
		start.Whole, start.Fraction, end.Whole, end.Fraction,
		nativeOptions,
		nativeTCAPCOptionsV2(pcOptions),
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

// ScreenTCAConjunctionsFromTLECatalogV2 serially screens a primary TLE against
// a secondary TLE catalog and computes Pc in GCRS using independent per-side
// default-covariance flags.
func ScreenTCAConjunctionsFromTLECatalogV2(primaryLine1, primaryLine2 string, secondaries []TCATLEPair, start, end JulianDate, missDistanceThresholdKm float64, tcaOptions *TCAFinderOptions, pcOptions TCAPCOptionsV2) ([]TCAScreeningConjunctionHit, error) {
	if err := checkModes(anyUse, pcOptions); err != nil {
		return nil, err
	}
	nativeSecondaries := make([]native.TCATLEPair, len(secondaries))
	for i, pair := range secondaries {
		nativeSecondaries[i] = native.TCATLEPair{Line1: pair.Line1, Line2: pair.Line2}
	}
	values, err := native.ScreenTCAConjunctionsFromTLECatalogV2(
		primaryLine1, primaryLine2, nativeSecondaries,
		start.Whole, start.Fraction, end.Whole, end.Fraction,
		missDistanceThresholdKm,
		nativeOptions(tcaOptions),
		nativeTCAPCOptionsV2(pcOptions),
	)
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]TCAScreeningConjunctionHit, len(values))
	for i, value := range values {
		out[i] = TCAScreeningConjunctionHit{SecondaryIndex: value.SecondaryIndex, Conjunction: publicTCAConjunction(value.Conjunction)}
	}
	return out, nil
}
