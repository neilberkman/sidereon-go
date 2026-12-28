package sidereon

import "sidereon.dev/go/v4/internal/native"

// RINEXObservationEpochDetails is one epoch of an observation file with everything that
// its first line states, its event records and its cycle slips.
type RINEXObservationEpochDetails struct {
	// Epoch is in the time scale of the file. An event may leave it blank, and HasEpoch is
	// then false.
	HasEpoch bool
	Epoch    CivilDateTime
	// Flag is 0 for a good epoch, 1 after a power failure, 6 for cycle slips and any other
	// number for an event.
	Flag uint8
	// SatelliteCount is the number of satellites with observations.
	SatelliteCount         int
	HasReceiverClockOffset bool
	ReceiverClockOffsetS   float64
	// Picoseconds follow the last digit of the seconds.
	HasPicoseconds bool
	Picoseconds    uint32
	// DeclaredRecordCount is the number of satellites or records that the line states.
	DeclaredRecordCount int
	// EventRecords are the lines after the first line of an event.
	EventRecords []string
	// CycleSlips are the values of an epoch with flag 6. They are no observations, and
	// Values does not return them.
	CycleSlips []RINEXObservationValue
}

// RINEXObservationCodeSelection selects observation codes of one system. Nil Codes are
// every code of the system; an empty list that is not nil is refused.
type RINEXObservationCodeSelection struct {
	System GNSSSystem
	Codes  []string
}

func nativeCodeSelections(selections []RINEXObservationCodeSelection) ([]native.RINEXObsCodeSelection, error) {
	if err := refuseEmpty("selections", selections); err != nil || selections == nil {
		return nil, err
	}
	out := make([]native.RINEXObsCodeSelection, len(selections))
	for i, v := range selections {
		if err := refuseEmpty("RINEXObservationCodeSelection.Codes", v.Codes); err != nil {
			return nil, err
		}
		out[i] = native.RINEXObsCodeSelection{System: uint32(v.System), Codes: v.Codes}
	}
	return out, nil
}

func observationValues(values []native.NativeRinexObsValue) []RINEXObservationValue {
	out := make([]RINEXObservationValue, len(values))
	for i, v := range values {
		out[i] = RINEXObservationValue{SatelliteID: v.SatelliteID, Code: v.Code, Kind: RINEXObservationKind(v.Kind), HasValue: v.HasValue, Value: v.Value, LLI: v.LLI, SSI: v.SSI}
	}
	return out
}

// EpochDetails returns everything that the file states for an epoch index.
func (obs *RINEXObservation) EpochDetails(epoch int) (RINEXObservationEpochDetails, error) {
	if obs == nil || obs.handle == nil {
		return RINEXObservationEpochDetails{}, ErrClosed
	}
	v, err := obs.handle.EpochDetails(epoch)
	if err != nil {
		return RINEXObservationEpochDetails{}, publicError(err)
	}
	details := RINEXObservationEpochDetails{
		HasEpoch: v.HasEpoch, Epoch: civilFromNative(v.Epoch), Flag: v.Flag, SatelliteCount: v.SatelliteCount,
		HasReceiverClockOffset: v.HasReceiverClockOffset, ReceiverClockOffsetS: v.ReceiverClockOffsetS,
		HasPicoseconds: v.HasPicoseconds, Picoseconds: v.Picoseconds,
		DeclaredRecordCount: v.DeclaredRecordCount, EventRecords: v.EventRecords,
	}
	if len(v.CycleSlips) > 0 {
		details.CycleSlips = observationValues(v.CycleSlips)
	}
	return details, nil
}

// ValuesWithFilter is Values for the stated systems and codes, in the order of the header.
// A system that no selection names is left out. Nil selections keep everything; an empty
// list that is not nil is refused.
func (obs *RINEXObservation) ValuesWithFilter(epoch int, selections []RINEXObservationCodeSelection) ([]RINEXObservationValue, error) {
	if obs == nil || obs.handle == nil {
		return nil, ErrClosed
	}
	rows, err := nativeCodeSelections(selections)
	if err != nil {
		return nil, err
	}
	values, err := obs.handle.ValuesWithFilter(epoch, rows)
	if err != nil {
		return nil, publicError(err)
	}
	return observationValues(values), nil
}

// RINEXPseudorangePolicy states the codes from which RINEXObservation.PseudorangesWithPolicy
// takes the pseudorange of a satellite.
type RINEXPseudorangePolicy struct {
	// Selections name codes for a system. They are tried in their order, and a satellite
	// takes the first one with a value at the epoch. A selection without a code, a code
	// twice and what is no pseudorange code of the system are refused.
	Selections []RINEXObservationCodeSelection
	// KeepDefaults keeps the codes of Pseudoranges for a system that no selection names.
	// Without it such a system is left out, and at least one selection is required.
	KeepDefaults bool
}

// PseudorangesWithPolicy is Pseudoranges with stated codes.
func (obs *RINEXObservation) PseudorangesWithPolicy(epoch int, policy RINEXPseudorangePolicy) ([]RINEXPseudorange, error) {
	if obs == nil || obs.handle == nil {
		return nil, ErrClosed
	}
	rows, err := nativeCodeSelections(policy.Selections)
	if err != nil {
		return nil, err
	}
	values, err := obs.handle.PseudorangesWithPolicy(epoch, rows, policy.KeepDefaults)
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]RINEXPseudorange, len(values))
	for i, v := range values {
		out[i] = RINEXPseudorange{SatelliteID: v.SatelliteID, PseudorangeM: v.PseudorangeM}
	}
	return out, nil
}

// RINEXObservationHeaderEdit holds changes of the header of an observation file. Nil
// leaves a field as it is.
type RINEXObservationHeaderEdit struct {
	MarkerName, MarkerNumber *string
	// ClearMarkerNumber removes the marker number; not together with MarkerNumber.
	ClearMarkerNumber            bool
	MarkerType, Observer, Agency *string
	// The three receiver fields are one record and are replaced together: with a type, a
	// nil number or version is written blank, and without one they are refused.
	ReceiverType, ReceiverNumber, ReceiverVersion *string
	// With an antenna type, a nil number is written blank; a number alone is refused.
	AntennaType, AntennaNumber *string
	// AntennaHeightM is the height of the antenna above the marker, and
	// AntennaEccentricityENM its east and north offset, in metres.
	AntennaHeightM         *float64
	AntennaEccentricityENM *[2]float64
	// ApproxPositionM is the approximate Earth-fixed position in metres.
	ApproxPositionM *[3]float64
}

// RINEXObservationHeaderChange is one field that EditHeader changed.
type RINEXObservationHeaderChange struct {
	Field, NewValue string
	// OldValue is the value before; HasOldValue is false when the file stated none.
	HasOldValue bool
	OldValue    string
	// Warning says what to look at after the change, if anything.
	HasWarning bool
	Warning    string
}

// EditHeader changes the header and returns the fields that are different now, none when
// every value was the same before. Every value is checked first: one that the format
// cannot hold refuses the call, and nothing changes. An edit that states nothing is
// refused. RINEXText writes the file.
func (obs *RINEXObservation) EditHeader(edit RINEXObservationHeaderEdit) ([]RINEXObservationHeaderChange, error) {
	if obs == nil || obs.handle == nil {
		return nil, ErrClosed
	}
	values, err := obs.handle.EditHeader(native.RINEXObsHeaderEdit(edit))
	if err != nil {
		return nil, publicError(err)
	}
	changes := make([]RINEXObservationHeaderChange, len(values))
	for i, v := range values {
		changes[i] = RINEXObservationHeaderChange(v)
	}
	return changes, nil
}

// RINEXBandFrequency returns the carrier frequency in hertz of a RINEX band, the digit of
// an observation code. The bands 1 and 2 of GLONASS need the frequency channel.
func RINEXBandFrequency(system GNSSSystem, band string, glonassChannel *int8) (float64, error) {
	has, channel := optionalInt8(glonassChannel)
	v, err := native.RinexBandFrequency(uint32(system), band, has, channel)
	return v, publicError(err)
}

// RINEXBandWavelength is RINEXBandFrequency as a wavelength in metres.
func RINEXBandWavelength(system GNSSSystem, band string, glonassChannel *int8) (float64, error) {
	has, channel := optionalInt8(glonassChannel)
	v, err := native.RinexBandWavelength(uint32(system), band, has, channel)
	return v, publicError(err)
}

func optionalInt8(value *int8) (bool, int8) {
	if value == nil {
		return false, 0
	}
	return true, *value
}

// MultipathCombinationM returns the multipath combination of one band in metres, from its
// pseudorange and phase and the phase of a second band, all in metres, and the frequencies
// of the two bands in hertz. It contains the bias of the ambiguities, which
// MultipathArcRMSM takes out with the mean of an arc.
func MultipathCombinationM(pseudorangeM, phaseM, otherPhaseM, frequencyHz, otherFrequencyHz float64) (float64, error) {
	v, err := native.MultipathCombination(pseudorangeM, phaseM, otherPhaseM, frequencyHz, otherFrequencyHz)
	return v, publicError(err)
}

// MultipathArcRMSM returns the root mean square in metres of the multipath combinations of
// one arc after their mean is taken out. The phase of the arc must be without a cycle slip.
func MultipathArcRMSM(multipathM []float64) (float64, error) {
	v, err := native.MultipathArcRMS(multipathM)
	return v, publicError(err)
}
