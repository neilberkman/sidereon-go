package sidereon

import (
	"encoding/json"

	"sidereon.dev/go/v4/internal/native"
)

// The functions here search the closest approaches of satellites that are
// already prepared, from TLE lines, an OMM or elements. The functions that take
// TLE lines give the same results for the same elements.

func nativeSatellites(satellites ...*SGP4Satellite) []*native.Sgp4Satellite {
	return orbitMap(satellites, func(satellite *SGP4Satellite) *native.Sgp4Satellite {
		if satellite == nil {
			return nil
		}
		return satellite.handle
	})
}

func tcaWindow(start, end JulianDate) native.TCAWindow {
	return native.TCAWindow{StartWhole: start.Whole, StartFraction: start.Fraction, EndWhole: end.Whole, EndFraction: end.Fraction}
}

func nativeTCACandidate(value TCACandidate) native.TCACandidate {
	return native.TCACandidate(value)
}

func publicTCAConjunctionHit(value native.TCAScreeningConjunctionHit) TCAScreeningConjunctionHit {
	return TCAScreeningConjunctionHit{SecondaryIndex: value.SecondaryIndex, Conjunction: publicTCAConjunction(value.Conjunction)}
}

// nativeTCAPropagatedOptions checks and completes the options.
func nativeTCAPropagatedOptions(options TCAPropagatedCovariancePCOptions) (native.TCAPropagatedCovariancePCOptions, error) {
	if err := checkModes(anyUse, options); err != nil {
		return native.TCAPropagatedCovariancePCOptions{}, err
	}
	options = tcaPropagatedCovariancePCOptionsDefaults.complete(options)
	return native.TCAPropagatedCovariancePCOptions{
		ForceOptions:         orbitOptional(options.ForceOptions, nativeTCAForceOptions),
		ProcessNoise:         orbitOptional(options.ProcessNoise, nativeProcessNoise),
		HardBodyRadiusKm:     options.HardBodyRadiusKm,
		Method:               nativePCMethod(options.Method),
		PrimaryCovariance0:   options.PrimaryCovariance0,
		SecondaryCovariance0: options.SecondaryCovariance0,
		ForceModel:           nativePropagationForceModel(options.ForceModel),
		Integrator:           nativePropagationIntegrator(options.Integrator),
		AbsTol:               options.AbsTol,
		RelTol:               options.RelTol,
		InitialStepSeconds:   options.InitialStepSeconds,
		MinStepSeconds:       options.MinStepSeconds,
		MaxStepSeconds:       options.MaxStepSeconds,
		MaxSteps:             options.MaxSteps,
		MuKm3PerS2Enabled:    options.MuKm3PerS2Enabled,
		MuKm3PerS2:           options.MuKm3PerS2,
	}, nil
}

// FindSatelliteTCACandidates finds the closest approaches of two satellites in a
// window, as FindTCACandidates. Nil options take the defaults.
func FindSatelliteTCACandidates(primary, secondary *SGP4Satellite, start, end JulianDate, options *TCAFinderOptions) ([]TCACandidate, error) {
	pair := nativeSatellites(primary, secondary)
	values, err := native.FindSatelliteTCACandidates(pair[0], pair[1], tcaWindow(start, end), nativeOptions(options))
	return orbitMap(values, publicTCACandidate), publicError(err)
}

// FindSatelliteTCAConjunctions finds the closest approaches of two satellites
// with their collision probabilities, as FindTCAConjunctionsV2.
func FindSatelliteTCAConjunctions(primary, secondary *SGP4Satellite, start, end JulianDate, options *TCAFinderOptions, pcOptions TCAPCOptionsV2) ([]TCAConjunction, error) {
	if err := checkModes(anyUse, pcOptions); err != nil {
		return nil, err
	}
	pair := nativeSatellites(primary, secondary)
	values, err := native.FindSatelliteTCAConjunctions(pair[0], pair[1], tcaWindow(start, end), nativeOptions(options), nativeTCAPCOptionsV2(pcOptions))
	return orbitMap(values, publicTCAConjunction), publicError(err)
}

// FindSatelliteTCAConjunctionsWithPropagatedCovariance is
// FindSatelliteTCAConjunctions with state covariances that are propagated from
// the epochs of the elements.
func FindSatelliteTCAConjunctionsWithPropagatedCovariance(primary, secondary *SGP4Satellite, start, end JulianDate, options *TCAFinderOptions, pcOptions TCAPropagatedCovariancePCOptions) ([]TCAConjunction, error) {
	pc, err := nativeTCAPropagatedOptions(pcOptions)
	if err != nil {
		return nil, err
	}
	pair := nativeSatellites(primary, secondary)
	values, err := native.FindSatelliteTCAConjunctionsWithPropagatedCovariance(pair[0], pair[1], tcaWindow(start, end), nativeOptions(options), pc)
	return orbitMap(values, publicTCAConjunction), publicError(err)
}

// TCACollisionProbabilityWithPropagatedCovariance returns the collision
// probability of a closest approach that is already known, from state covariances
// that are propagated from the epochs of the elements.
func TCACollisionProbabilityWithPropagatedCovariance(primary, secondary *SGP4Satellite, candidate TCACandidate, pcOptions TCAPropagatedCovariancePCOptions) (TCAConjunction, error) {
	pc, err := nativeTCAPropagatedOptions(pcOptions)
	if err != nil {
		return TCAConjunction{}, err
	}
	pair := nativeSatellites(primary, secondary)
	value, err := native.TCACollisionProbabilityWithPropagatedCovariance(pair[0], pair[1], nativeTCACandidate(candidate), pc)
	return publicTCAConjunction(value), publicError(err)
}

// ScreenSatelliteTCACandidates screens a satellite against a list for approaches
// within a distance, as ScreenTCACandidatesFromTLECatalog. With parallel it uses
// several threads; the result is the same.
func ScreenSatelliteTCACandidates(primary *SGP4Satellite, secondaries []*SGP4Satellite, start, end JulianDate, missDistanceThresholdKm float64, options *TCAFinderOptions, parallel bool) ([]TCAScreeningHit, error) {
	if err := refuseClosed("secondaries", secondaries); err != nil {
		return nil, err
	}
	values, err := native.ScreenSatelliteTCACandidates(nativeSatellites(primary)[0], nativeSatellites(secondaries...), tcaWindow(start, end), missDistanceThresholdKm, nativeOptions(options), parallel)
	return orbitMap(values, func(value native.TCAScreeningHit) TCAScreeningHit {
		return TCAScreeningHit{SecondaryIndex: value.SecondaryIndex, Candidate: publicTCACandidate(value.Candidate)}
	}), publicError(err)
}

// ScreenSatelliteTCAConjunctions screens a satellite against a list and computes
// the collision probability of each approach within a distance, as
// ScreenTCAConjunctionsFromTLECatalogV2. With parallel it uses several threads;
// the result is the same.
func ScreenSatelliteTCAConjunctions(primary *SGP4Satellite, secondaries []*SGP4Satellite, start, end JulianDate, missDistanceThresholdKm float64, options *TCAFinderOptions, pcOptions TCAPCOptionsV2, parallel bool) ([]TCAScreeningConjunctionHit, error) {
	if err := checkModes(anyUse, pcOptions); err != nil {
		return nil, err
	}
	if err := refuseClosed("secondaries", secondaries); err != nil {
		return nil, err
	}
	values, err := native.ScreenSatelliteTCAConjunctions(nativeSatellites(primary)[0], nativeSatellites(secondaries...), tcaWindow(start, end), missDistanceThresholdKm, nativeOptions(options), nativeTCAPCOptionsV2(pcOptions), parallel)
	return orbitMap(values, publicTCAConjunctionHit), publicError(err)
}

// TCASatelliteWithCovariance is a satellite with the covariance of its state at
// the epoch of its elements.
type TCASatelliteWithCovariance struct {
	// Satellite is the satellite, which stays with the caller.
	Satellite *SGP4Satellite
	// Covariance0 is the covariance of the TEME state in km², km²/s and km²/s².
	Covariance0 [6][6]float64
}

// ScreenSatelliteTCAConjunctionsWithPropagatedCovariance screens a satellite
// against a list as ScreenSatelliteTCAConjunctions, with state covariances that
// are propagated from the epochs of the elements. Each satellite states its own:
// PrimaryCovariance0 and SecondaryCovariance0 of the options have to be zero.
func ScreenSatelliteTCAConjunctionsWithPropagatedCovariance(primary TCASatelliteWithCovariance, secondaries []TCASatelliteWithCovariance, start, end JulianDate, missDistanceThresholdKm float64, options *TCAFinderOptions, pcOptions TCAPropagatedCovariancePCOptions, parallel bool) ([]TCAScreeningConjunctionHit, error) {
	pc, err := nativeTCAPropagatedOptions(pcOptions)
	if err != nil {
		return nil, err
	}
	if err := refuseClosedField("secondaries", ".Satellite", secondaries, func(each *TCASatelliteWithCovariance) *SGP4Satellite { return needed(each.Satellite) }); err != nil {
		return nil, err
	}
	satellites, covariances := make([]*SGP4Satellite, 0, len(secondaries)+1), make([][6][6]float64, 0, len(secondaries)+1)
	for _, each := range append([]TCASatelliteWithCovariance{primary}, secondaries...) {
		satellites, covariances = append(satellites, each.Satellite), append(covariances, each.Covariance0)
	}
	values, err := native.ScreenSatelliteTCAConjunctionsWithPropagatedCovariance(nativeSatellites(satellites...), covariances, tcaWindow(start, end), missDistanceThresholdKm, nativeOptions(options), pc, parallel)
	return orbitMap(values, publicTCAConjunctionHit), publicError(err)
}

// TCACatalogSatellite is a named satellite of a catalog.
type TCACatalogSatellite struct {
	// Name identifies the satellite in the hits and the errors of the report.
	Name string
	// Satellite is the satellite, which stays with the caller.
	Satellite *SGP4Satellite
}

// ScreenTCASatelliteCatalog screens every pair of a list of satellites, as
// ScreenTCACatalog. A satellite that SGP4 cannot propagate in the window is
// listed in the errors of the report. Nil options take the defaults.
func ScreenTCASatelliteCatalog(catalog []TCACatalogSatellite, start, end JulianDate, missDistanceThresholdKm float64, options *TCACatalogScreeningOptions) (*TCACatalogScreeningReport, error) {
	if err := refuseClosedField("catalog", ".Satellite", catalog, func(each *TCACatalogSatellite) *SGP4Satellite { return needed(each.Satellite) }); err != nil {
		return nil, err
	}
	entries := make([]native.TCACatalogSatellite, len(catalog))
	for i, entry := range catalog {
		entries[i] = native.TCACatalogSatellite{Name: entry.Name, Satellite: nativeSatellites(entry.Satellite)[0]}
	}
	handle, err := native.ScreenTCASatelliteCatalog(entries, tcaWindow(start, end), missDistanceThresholdKm, nativeTCACatalogOptions(options))
	if err != nil {
		return nil, publicError(err)
	}
	return &TCACatalogScreeningReport{native: handle}, nil
}

// CatalogPair is a pair of a state vector catalog.
type CatalogPair struct {
	// FirstIndex and SecondIndex are the indices of the objects; SecondIndex is the
	// larger one.
	FirstIndex, SecondIndex int
	// MissKm is the distance in kilometres.
	MissKm float64
}

// ScreenCatalogPairs lists the pairs of positions, in kilometres, that are at
// most a distance apart, ordered by their indices. A number that is not finite is
// refused.
func ScreenCatalogPairs(positionsKm [][3]float64, missThresholdKm float64) ([]CatalogPair, error) {
	values, err := native.ScreenCatalogPairs(positionsKm, missThresholdKm)
	return orbitMap(values, func(value native.CatalogPair) CatalogPair { return CatalogPair(value) }), publicError(err)
}

// CatalogStateVector is an object of a state vector catalog. All objects are in
// one inertial frame at one instant.
type CatalogStateVector struct {
	// PositionKm is the position in kilometres.
	PositionKm [3]float64
	// VelocityKmPerS is the velocity in kilometres per second.
	VelocityKmPerS [3]float64
	// CovarianceKm2 is the covariance of the position in square kilometres.
	CovarianceKm2 [3][3]float64
	// HardBodyRadiusKm is the radius of the object in kilometres. The radii of a pair
	// are added.
	HardBodyRadiusKm float64
}

// CatalogScreeningOptions are the options of ScreenStateVectorCatalog.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type CatalogScreeningOptions struct {
	// MissThresholdKm is the largest distance of a pair in kilometres.
	MissThresholdKm float64
	// HasMissThresholdKm states MissThresholdKm when it is zero.
	HasMissThresholdKm bool
	// PCThreshold is the least collision probability of a row. A pair whose
	// probability cannot be computed stays in the result. The default is zero.
	PCThreshold float64
	// Method selects the collision probability.
	Method PCMethod
}

// DefaultCatalogScreeningOptions returns the defaults of the engine.
func DefaultCatalogScreeningOptions() (CatalogScreeningOptions, error) {
	value, err := native.DefaultCatalogScreeningOptions()
	return CatalogScreeningOptions{
		MissThresholdKm: value.MissThresholdKm, HasMissThresholdKm: true, PCThreshold: value.PCThreshold, Method: publicPCMethod(value.Method),
	}, publicError(err)
}

// CatalogScreeningRow is a pair of ScreenStateVectorCatalog.
type CatalogScreeningRow struct {
	// Pair has the two objects and their distance.
	Pair CatalogPair
	// Probability is the collision probability and its parts, or nil without one.
	Probability *CollisionPC
	// Error is the reason why there is no probability. It is empty with one.
	Error json.RawMessage
}

// ScreenStateVectorCatalog screens the pairs of a catalog of state vectors: those
// within the distance of the options with a collision probability of at least
// PCThreshold, the largest probability first. Nil options take the defaults. A
// number that is not finite in a position is refused.
func ScreenStateVectorCatalog(objects []CatalogStateVector, options *CatalogScreeningOptions) ([]CatalogScreeningRow, error) {
	options = catalogScreeningOptionsDefaults.completePointer(options)
	input := orbitOptional(options, func(value CatalogScreeningOptions) native.CatalogScreeningOptions {
		return native.CatalogScreeningOptions{MissThresholdKm: value.MissThresholdKm, PCThreshold: value.PCThreshold, Method: nativePCMethod(value.Method)}
	})
	values, err := native.ScreenStateVectorCatalog(orbitMap(objects, func(value CatalogStateVector) native.CatalogStateVector { return native.CatalogStateVector(value) }), input)
	return orbitMap(values, func(value native.CatalogScreeningRow) CatalogScreeningRow {
		row := CatalogScreeningRow{Pair: CatalogPair(value.Pair), Error: value.Error}
		if value.HasProbability {
			probability := publicCollisionPC(value.Probability)
			row.Probability = &probability
		}
		return row
	}), publicError(err)
}
