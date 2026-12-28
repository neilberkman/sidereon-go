package sidereon

import (
	"fmt"
	"runtime"

	"sidereon.dev/go/v4/internal/native"
)

// SSRPhaseContinuity is the arc that a phase bias of an SSR stream belongs to.
// Take it from the report of one call and state it in the next, so that a break
// of the arc is noticed. Close releases it.
type SSRPhaseContinuity struct {
	_      noCopy
	handle *native.SsrPhaseContinuityToken
}

// Close releases the arc; repeated calls are safe.
func (c *SSRPhaseContinuity) Close() error {
	if c == nil || c.handle == nil {
		return nil
	}
	return publicError(c.handle.Close())
}

// PPPPhaseContinuity states the arc on which the ambiguity of one satellite was
// estimated.
type PPPPhaseContinuity struct {
	// AmbiguityID is the ambiguity of the observations.
	AmbiguityID string
	// Signal is the RINEX 3 band and attribute of the phase, for example 1C.
	Signal string
	Arc    *SSRPhaseContinuity
}

// PPPSSRBiasOptions states which biases of an SSR stream a precise point position
// takes. By default every observation needs its code and its phase biases.
type PPPSSRBiasOptions struct {
	// HasApplyCodeBiases reports that ApplyCodeBiases is stated, also when it is
	// false. Otherwise the engine's default applies unless it is true.
	HasApplyCodeBiases bool
	ApplyCodeBiases    bool
	// HasApplyPhaseBiases reports that ApplyPhaseBiases is stated, also when it is
	// false. Otherwise the engine's default applies unless it is true.
	HasApplyPhaseBiases bool
	ApplyPhaseBiases    bool
	// Continuity names the arcs on which the ambiguities were estimated. It applies
	// only with ApplyPhaseBiases.
	Continuity []PPPPhaseContinuity
}

// DefaultPPPSSRBiasOptions returns the engine's defaults.
func DefaultPPPSSRBiasOptions() (PPPSSRBiasOptions, error) {
	value, err := native.PppSsrBiasOptionsInit()
	return PPPSSRBiasOptions{HasApplyCodeBiases: true, ApplyCodeBiases: value.ApplyCodeBiases, HasApplyPhaseBiases: true, ApplyPhaseBiases: value.ApplyPhaseBiases}, publicError(err)
}

func nativePPPSSRBiasOptions(value PPPSSRBiasOptions) (native.PppSsrBiasOptions, error) {
	if err := checkModes(anyUse, value); err != nil {
		return native.PppSsrBiasOptions{}, err
	}
	if err := refuseEmpty("PPPSSRBiasOptions.Continuity", value.Continuity); err != nil {
		return native.PppSsrBiasOptions{}, err
	}
	value = pppSSRBiasOptionsDefaults.complete(value)
	result := native.PppSsrBiasOptions{ApplyCodeBiases: value.ApplyCodeBiases, ApplyPhaseBiases: value.ApplyPhaseBiases, Continuity: make([]native.PppPhaseContinuity, len(value.Continuity))}
	for i, arc := range value.Continuity {
		if arc.Arc.closed() {
			return native.PppSsrBiasOptions{}, fmt.Errorf("options.Continuity[%d].Arc: %w", i, ErrClosed)
		}
		result.Continuity[i] = native.PppPhaseContinuity{AmbiguityID: arc.AmbiguityID, Signal: arc.Signal, Token: arc.Arc.handle}
	}
	return result, nil
}

// PPPSSRBiasReport tells for every observation which biases of an SSR stream were
// applied and why others are missing. Close releases it.
type PPPSSRBiasReport struct {
	_      noCopy
	handle *native.PppSsrBiasReport
}

// PPPSSRBiasStatus tells how many of the asked biases were applied.
type PPPSSRBiasStatus uint32

const (
	// PPPSSRBiasEmptyOrOptedOut means that none was asked for.
	PPPSSRBiasEmptyOrOptedOut PPPSSRBiasStatus = 0
	// PPPSSRBiasAllApplied means that all of them were applied.
	PPPSSRBiasAllApplied PPPSSRBiasStatus = 1
	// PPPSSRBiasPartiallyApplied means that some of them were applied.
	PPPSSRBiasPartiallyApplied PPPSSRBiasStatus = 2
	// PPPSSRBiasNoneApplied means that none of them was applied.
	PPPSSRBiasNoneApplied PPPSSRBiasStatus = 3
	// PPPSSRBiasStatusUnknown is a status that a later engine adds.
	PPPSSRBiasStatusUnknown PPPSSRBiasStatus = 999
)

// PPPSSRBiasSummary holds the counts of a report on SSR biases.
type PPPSSRBiasSummary struct {
	Status PPPSSRBiasStatus
	// CodeAppliedCount and PhaseAppliedCount are observations with the bias,
	// CodeFailedCount and PhaseFailedCount those whose bias was asked for and is
	// missing.
	CodeAppliedCount, CodeFailedCount, PhaseAppliedCount, PhaseFailedCount int
	// PhaseDiscontinuityCount are observations whose ambiguity has to be started
	// anew.
	PhaseDiscontinuityCount int
	// ObservationCount is the number of observations of the report.
	ObservationCount int
}

// PPPSSRBiasObservation is what a report on SSR biases says about one
// observation.
type PPPSSRBiasObservation struct {
	EpochIndex               int
	SatelliteID, AmbiguityID string
	// Application has the biases asked for and what came of them.
	Application PPPSSRApplication
}

// PPPStatedBias states the ionosphere-free biases of one observation. At least
// one of the two has to be stated.
type PPPStatedBias struct {
	EpochIndex               int
	SatelliteID, AmbiguityID string
	// HasCodeBiasM reports that CodeBiasM is stated, also when it is zero.
	HasCodeBiasM bool
	// CodeBiasM is added to the modeled code, in metres.
	CodeBiasM float64
	// HasPhaseBiasM reports that PhaseBiasM is stated, also when it is zero.
	HasPhaseBiasM bool
	// PhaseBiasM is added to the residual of the phase, in metres.
	PhaseBiasM float64
}

// PPPSSRBiasRecord is a record of an SSR stream that an applied bias was formed
// from.
type PPPSSRBiasRecord struct {
	Signal   PPPSSRSignalKey
	Solution PPPSSRSolutionID
	// IODSSR is the issue of data of the SSR message.
	IODSSR uint8
	// RefEpochJ2000S is the reference epoch in seconds since J2000.
	RefEpochJ2000S float64
}

// PPPSSRBias holds the ionosphere-free biases of one observation in a correction
// lookup.
type PPPSSRBias struct {
	EpochIndex               int
	SatelliteID, AmbiguityID string
	// HasCodeBiasM and HasPhaseBiasM report which of the biases, in metres, the
	// observation has.
	HasCodeBiasM  bool
	CodeBiasM     float64
	HasPhaseBiasM bool
	PhaseBiasM    float64
	// CodeRecords and PhaseRecords are the records behind the biases; stated biases
	// have none.
	CodeRecords, PhaseRecords []PPPSSRBiasRecord
}

// WithSSRBiases takes the code and phase biases of an SSR stream into a new
// correction lookup. The other corrections are those of lookup, which stays as it
// is; a nil lookup stands for none. Each observation takes the biases of the
// signals it was formed from, at its transmission time and from the solution whose
// orbit and clock corrections the source applies. An observation whose bias is
// missing is left out by the solves, and the report tells why.
//
// source must be broadcast ephemerides with an SSR store, the one the solve takes,
// and epochs the epochs of the solve, with the signals of their observations.
func (lookup *PPPCorrectionLookup) WithSSRBiases(source EphemerisSource, epochs []PPPEpoch, options PPPSSRBiasOptions) (*PPPCorrectionLookup, *PPPSSRBiasReport, error) {
	src, err := nativeSource(source)
	if err != nil {
		return nil, nil, err
	}
	nativeOptions, err := nativePPPSSRBiasOptions(options)
	if err != nil {
		return nil, nil, err
	}
	rows := make([]native.PppEpoch, len(epochs))
	for i, epoch := range epochs {
		rows[i] = nativePPPEpoch(epoch)
	}
	table, report, err := native.PppLookupWithSsrBiases(nativePPPLookup(lookup), src, rows, nativeOptions)
	runtime.KeepAlive(options.Continuity)
	if err != nil {
		return nil, nil, publicError(err)
	}
	return &PPPCorrectionLookup{handle: table}, &PPPSSRBiasReport{handle: report}, nil
}

// WithStatedBiases states the ionosphere-free biases of observations in a new
// correction lookup, in place of those of an SSR stream. The other corrections are
// those of lookup, which stays as it is; a nil lookup stands for none. Where any
// row states a code bias, the solves leave out an observation without one, and
// likewise for the phase.
func (lookup *PPPCorrectionLookup) WithStatedBiases(biases []PPPStatedBias) (*PPPCorrectionLookup, error) {
	rows := make([]native.PppStatedBias, len(biases))
	for i, bias := range biases {
		rows[i] = native.PppStatedBias(stated(bias))
	}
	table, err := native.PppLookupWithStatedBiases(nativePPPLookup(lookup), rows)
	if err != nil {
		return nil, publicError(err)
	}
	return &PPPCorrectionLookup{handle: table}, nil
}

func publicPPPSSRBiasRecords(values []native.PppSsrBiasRecord) []PPPSSRBiasRecord {
	var result []PPPSSRBiasRecord
	for _, value := range values {
		result = append(result, PPPSSRBiasRecord{Signal: publicPPPSSRSignalKey(value.Signal), Solution: publicPPPSSRSolutionID(value.Solution), IODSSR: value.IODSSR, RefEpochJ2000S: value.RefEpochJ2000S})
	}
	return result
}

// SSRBiases returns the code and phase biases of the lookup, those of an SSR
// stream or the stated ones.
func (lookup *PPPCorrectionLookup) SSRBiases() ([]PPPSSRBias, error) {
	if lookup == nil || lookup.handle == nil {
		return nil, ErrClosed
	}
	values, err := lookup.handle.SSRBiases()
	if err != nil {
		return nil, publicError(err)
	}
	result := make([]PPPSSRBias, len(values))
	for i, value := range values {
		result[i] = PPPSSRBias{
			EpochIndex: value.EpochIndex, SatelliteID: value.SatelliteID, AmbiguityID: value.AmbiguityID,
			HasCodeBiasM: value.HasCodeBiasM, CodeBiasM: value.CodeBiasM, HasPhaseBiasM: value.HasPhaseBiasM, PhaseBiasM: value.PhaseBiasM,
			CodeRecords: publicPPPSSRBiasRecords(value.CodeRecords), PhaseRecords: publicPPPSSRBiasRecords(value.PhaseRecords),
		}
	}
	return result, nil
}

// Close releases the report; repeated calls are safe.
func (r *PPPSSRBiasReport) Close() error {
	if r == nil || r.handle == nil {
		return nil
	}
	return publicError(r.handle.Close())
}

// Summary returns the counts of the report.
func (r *PPPSSRBiasReport) Summary() (PPPSSRBiasSummary, error) {
	if r == nil || r.handle == nil {
		return PPPSSRBiasSummary{}, ErrClosed
	}
	value, err := r.handle.Summary()
	return PPPSSRBiasSummary{
		Status: PPPSSRBiasStatus(value.Status), CodeAppliedCount: value.CodeAppliedCount, CodeFailedCount: value.CodeFailedCount,
		PhaseAppliedCount: value.PhaseAppliedCount, PhaseFailedCount: value.PhaseFailedCount,
		PhaseDiscontinuityCount: value.PhaseDiscontinuityCount, ObservationCount: value.ObservationCount,
	}, publicError(err)
}

// Observations returns what the report says about every observation.
func (r *PPPSSRBiasReport) Observations() ([]PPPSSRBiasObservation, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	values, err := r.handle.Observations()
	if err != nil {
		return nil, publicError(err)
	}
	result := make([]PPPSSRBiasObservation, len(values))
	for i, value := range values {
		result[i] = PPPSSRBiasObservation{EpochIndex: value.EpochIndex, SatelliteID: value.SatelliteID, AmbiguityID: value.AmbiguityID, Application: publicPPPSSRApplication(value.Application)}
	}
	return result, nil
}

// PhaseContinuity returns the arc of the phase bias of an observation, or nil
// where the record names none. signal is 0 for the first and 1 for the second
// phase of the observation. The arc has its own Close and outlives the report.
func (r *PPPSSRBiasReport) PhaseContinuity(observation, signal int) (*SSRPhaseContinuity, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	if signal < 0 || signal > 1 {
		return nil, invalidArgument("signal must be 0 or 1")
	}
	handle, err := r.handle.PhaseContinuity(observation, uint32(signal))
	if err != nil || handle == nil {
		return nil, publicError(err)
	}
	return &SSRPhaseContinuity{handle: handle}, nil
}
