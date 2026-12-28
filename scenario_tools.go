package sidereon

import "sidereon.dev/go/v4/internal/native"

func nativeOptionalIONEX(ionex *IONEX) (*native.Ionex, error) {
	if ionex == nil {
		return nil, nil
	}
	if ionex.handle == nil {
		return nil, ErrClosed
	}
	return ionex.handle, nil
}

// ScenarioSimulateJSONWithSource runs a scenario over any ephemeris source.
//
// The scenario declares its product: the kind sp3 takes an SP3 product or an interpolant of
// one, broadcast takes broadcast ephemerides with or without corrections, and
// EphemerisFunctions stand for any kind, tle too. The content_digest in the scenario has
// to be that of ScenarioSourceFingerprint for the same source. A nil source is for a
// scenario with satellites of its own. A nil ionex is for a scenario whose ionosphere
// model declares no product. maxEpochs limits the epochs; 0 is the limit of the engine.
func ScenarioSimulateJSONWithSource(data []byte, source EphemerisSource, ionex *IONEX, maxEpochs uint64) (*ScenarioSimulation, error) {
	product, err := nativeOptionalIONEX(ionex)
	if err != nil {
		return nil, err
	}
	var reference *native.EphemerisSourceRef
	if source != nil {
		value, err := nativeSource(source)
		if err != nil {
			return nil, err
		}
		reference = &value
	}
	value, err := native.ScenarioSimulateJSONWithSource(data, reference, product, maxEpochs)
	return publicScenarioSimulation(value), publicError(err)
}

// ScenarioSourceFingerprint returns the digest of an ephemeris source that a scenario
// declares as content_digest. It covers the states that the simulation reads. The
// content_digest in data may be any text that is not empty. The other arguments are those
// of ScenarioSimulateJSONWithSource.
func ScenarioSourceFingerprint(data []byte, source EphemerisSource, ionex *IONEX, maxEpochs uint64) (string, error) {
	product, err := nativeOptionalIONEX(ionex)
	if err != nil {
		return "", err
	}
	reference, err := nativeSource(source)
	if err != nil {
		return "", err
	}
	text, err := native.ScenarioSourceFingerprint(data, reference, product, maxEpochs)
	return text, publicError(err)
}

// ContentFingerprint returns the digest of the product that a scenario declares as
// content_digest of its ionosphere model.
func (i *IONEX) ContentFingerprint() (string, error) {
	if i == nil || i.handle == nil {
		return "", ErrClosed
	}
	text, err := i.handle.ContentFingerprint()
	return text, publicError(err)
}

// ScenarioValidateJSON checks a scenario without a simulation. The digest of a declared
// product is not checked, because that takes the product.
func ScenarioValidateJSON(data []byte) error { return publicError(native.ScenarioValidateJSON(data)) }

// ScenarioEpochsFromJSON returns the epochs of a scenario in seconds since J2000. maxEpochs
// is that of ScenarioSimulateJSONWithSource.
func ScenarioEpochsFromJSON(data []byte, maxEpochs uint64) ([]float64, error) {
	values, err := native.ScenarioEpochsFromJSON(data, maxEpochs)
	return values, publicError(err)
}

// ScenarioSatellitesFromJSON returns the satellites of a scenario.
func ScenarioSatellitesFromJSON(data []byte) ([]string, error) {
	values, err := native.ScenarioSatellitesFromJSON(data)
	return values, publicError(err)
}

// SPPObservations returns the pseudoranges of one simulated epoch for a position solve, one
// for each satellite: the first signal of the scenario for its system.
func (s *ScenarioSimulation) SPPObservations(epochIndex int) ([]SPPObservation, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	values, err := s.handle.EpochPseudoranges(epochIndex)
	return orbitMap(values, func(value native.NativeRinexObsPseudorange) SPPObservation {
		return SPPObservation{SatelliteID: value.SatelliteID, PseudorangeM: value.PseudorangeM}
	}), publicError(err)
}

// RINEXObservation returns the simulated observations as a RINEX observation file. The
// observations, the epochs and the position of the receiver in the header, which is that of
// the first epoch, are rounded to the digits of the file: 0.1 mm for the position.
// ReceiverTruth has it in full. The header has no interval for a cadence that is no whole
// number of milliseconds or that is wider than the record.
func (s *ScenarioSimulation) RINEXObservation() (*RINEXObservation, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	handle, err := s.handle.RINEXObservation()
	if err != nil {
		return nil, publicError(err)
	}
	return &RINEXObservation{handle: handle}, nil
}
