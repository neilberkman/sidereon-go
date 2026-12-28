package sidereon

import (
	"encoding/json"

	"sidereon.dev/go/v4/internal/native"
)

// StateDerivative is the rate of change of a Cartesian state.
type StateDerivative struct {
	// PositionRateKmPerS is the rate of the position in kilometres per second.
	PositionRateKmPerS [3]float64
	// VelocityRateKmPerS2 is the rate of the velocity in kilometres per second squared.
	VelocityRateKmPerS2 [3]float64
}

// Derivative evaluates the equations of motion that the integrators solve: the
// rate of change of a state under the force model. A nil context has the
// defaults.
func (model *ForceModel) Derivative(state CartesianState, context *PropagationContext) (StateDerivative, error) {
	value, err := native.PropagationDerivative(nativeForceModelValue(model), nativeCartesian(state), nativePropagationContext(context))
	return StateDerivative(value), publicError(err)
}

// PropagationUT1Degraded runs propagate and reports whether the last propagation
// in it used a force at an instant outside the UT1 table, with the reason of the
// first such instant. It covers the calls with a PropagationContext, a
// PropagationEnvironment or a PropagationConfig. Only an
// IERS2010EarthOrientationProvider with the permissive mode of WithValidity lets a
// propagation use such instants; otherwise the call is refused.
//
// The propagation has to run in propagate itself and not in a goroutine that it
// starts. An error of propagate is returned as it is. The call holds no handle while
// propagate runs.
func PropagationUT1Degraded(propagate func() error) (UT1DegradeReason, error) {
	if propagate == nil {
		return UT1NotDegraded, refusedArgument("propagate is nil")
	}
	reason, err := native.PropagationUT1Degraded(propagate)
	return UT1DegradeReason(reason), publicError(err)
}

// DenseSegment is one accepted step of the integration behind a DenseOutput.
type DenseSegment struct {
	// StartTDBSeconds is the start of the step in TDB seconds past J2000.
	StartTDBSeconds float64
	// StepSeconds is the length of the step; negative in a propagation backwards.
	StepSeconds float64
	// Start and End are the states at the ends of the step.
	Start, End CartesianState
	// Stages are the derivatives at the seven stages of the Dormand-Prince 5(4)
	// step. The integration counts the seconds since the start, so they differ from
	// the derivatives there by the rounding of the epochs.
	Stages [7]StateDerivative
}

// State returns the state at an instant in TDB seconds past J2000. An instant
// outside the coverage is refused.
func (output *DenseOutput) State(tdbSeconds float64) (CartesianState, error) {
	value, err := output.nativeHandle().State(tdbSeconds)
	return publicCartesian(value), publicError(err)
}

// Segments returns the integration steps in the order of the propagation.
func (output *DenseOutput) Segments() ([]DenseSegment, error) {
	values, err := output.nativeHandle().Segments()
	return orbitMap(values, func(value native.DenseSegment) DenseSegment {
		segment := DenseSegment{StartTDBSeconds: value.StartTDBSeconds, StepSeconds: value.StepSeconds, Start: publicCartesian(value.Start), End: publicCartesian(value.End)}
		for i, stage := range value.Stages {
			segment.Stages[i] = StateDerivative(stage)
		}
		return segment
	}), publicError(err)
}

// ReducedOrbitSource is the satellite that a fit or a drift of a reduced orbit
// samples: either SP3 with Satellite, or TLE. Another choice is refused.
type ReducedOrbitSource struct {
	// SP3 is a precise product. It is sampled in the time scale of its header.
	SP3 *SP3
	// Satellite is the satellite of the SP3 product.
	Satellite string
	// TLE is an SGP4 satellite. It is sampled in UTC. SGP4Satellite.TLE makes one
	// from an OMM or from elements.
	TLE *TLE
}

func nativeReducedOrbitSource(source ReducedOrbitSource) (native.ReducedOrbitSource, error) {
	out := native.ReducedOrbitSource{Satellite: source.Satellite}
	if source.SP3 != nil {
		if source.SP3.handle == nil {
			return out, ErrClosed
		}
		out.SP3 = source.SP3.handle
	}
	if source.TLE != nil {
		if source.TLE.handle == nil {
			return out, ErrClosed
		}
		out.TLE = source.TLE.handle
	}
	return out, nil
}

// OrbitSourceStepKind tells whether a source has a position at a step, or why not.
type OrbitSourceStepKind uint32

const (
	// OrbitSourceStepPosition is a step with a position.
	OrbitSourceStepPosition OrbitSourceStepKind = OrbitSourceStepKind(native.OrbitSourceStepPositionValue)
	// OrbitSourceStepNoInstant is a label that names no instant of UTC.
	OrbitSourceStepNoInstant OrbitSourceStepKind = OrbitSourceStepKind(native.OrbitSourceStepNoInstantValue)
	// OrbitSourceStepSP3 is a step at which the SP3 product has no position.
	OrbitSourceStepSP3 OrbitSourceStepKind = OrbitSourceStepKind(native.OrbitSourceStepSP3Value)
	// OrbitSourceStepSGP4 is a step that SGP4 refused.
	OrbitSourceStepSGP4 OrbitSourceStepKind = OrbitSourceStepKind(native.OrbitSourceStepSGP4Value)
	// OrbitSourceStepFrame is a state without a conversion to the Earth-fixed frame.
	OrbitSourceStepFrame OrbitSourceStepKind = OrbitSourceStepKind(native.OrbitSourceStepFrameValue)
)

// OrbitSourceStep is one step of a source.
type OrbitSourceStep struct {
	// Epoch is in the time scale of the source: that of the SP3 header, or UTC.
	Epoch CalendarEpoch
	// Kind tells whether the position is there.
	Kind OrbitSourceStepKind
	// PositionECEFM is the Earth-fixed position in metres, zero without one.
	PositionECEFM [3]float64
	// Error is the reason why there is no position, with kind, message and, for
	// SGP4, error. It is empty with a position.
	Error json.RawMessage
}

// SampleReducedOrbitSource samples a source at the steps of a window, as the fits
// and the drifts over a source do. A step without a position does not end the
// call; it has its reason instead. A window of more than maxSteps steps is
// refused; 0 takes the limit of the engine. An instant outside the UT1 table has
// no position unless permissiveUT1 allows the long-term UT1; the reason tells
// whether one was used.
func SampleReducedOrbitSource(source ReducedOrbitSource, sampling ReducedOrbitSourceSampling, maxSteps uint64, permissiveUT1 bool) ([]OrbitSourceStep, UT1DegradeReason, error) {
	input, err := checkedReducedOrbitSource(source, sampling)
	if err != nil {
		return nil, UT1NotDegraded, err
	}
	values, reason, err := native.SampleOrbitSource(input, nativeReducedSampling(sampling), maxSteps, permissiveUT1)
	if err != nil {
		return nil, UT1NotDegraded, publicError(err)
	}
	steps := orbitMap(values, func(value native.OrbitSourceStep) OrbitSourceStep {
		return OrbitSourceStep{Epoch: calendarEpoch(value.Epoch), Kind: OrbitSourceStepKind(value.Kind), PositionECEFM: value.PositionECEFM, Error: value.Error}
	})
	return steps, UT1DegradeReason(reason), nil
}

func checkedReducedOrbitSource(source ReducedOrbitSource, sampling ReducedOrbitSourceSampling) (native.ReducedOrbitSource, error) {
	if err := validateReducedSampling(sampling); err != nil {
		return native.ReducedOrbitSource{}, err
	}
	return nativeReducedOrbitSource(source)
}

func publicReducedFitStats(value native.NativeReducedFitStats) (ReducedOrbitFitStats, error) {
	count, err := nativeCountToInt(value.NSamples, "reduced fit sample count")
	return ReducedOrbitFitStats{RMSM: value.RMS, MaxM: value.Max, SampleCount: count}, err
}

func reducedDriftReport(handle *native.ReducedDriftReport, reason uint32, err error) (*ReducedOrbitDriftReport, UT1DegradeReason, error) {
	if err != nil {
		return nil, UT1NotDegraded, publicError(err)
	}
	return &ReducedOrbitDriftReport{handle: handle}, UT1DegradeReason(reason), nil
}

// ReducedOrbitFitWithValidity is ReducedOrbitFit with a rule for samples outside
// the UT1 table: they are refused, or with permissiveUT1 used with the long-term
// UT1. The reason is that of the first such sample.
func ReducedOrbitFitWithValidity(samples []ECEFSample, scale TimeScale, model ReducedOrbitModel, permissiveUT1 bool) (ReducedOrbitElements, ReducedOrbitFitStats, UT1DegradeReason, error) {
	if err := validateReducedSamples(samples); err != nil {
		return ReducedOrbitElements{}, ReducedOrbitFitStats{}, UT1NotDegraded, err
	}
	elements, raw, reason, err := native.ReducedOrbitFitWithValidity(nativeSamples(samples), uint32(scale), uint32(model), permissiveUT1)
	if err != nil {
		return ReducedOrbitElements{}, ReducedOrbitFitStats{}, UT1NotDegraded, publicError(err)
	}
	stats, err := publicReducedFitStats(raw)
	return reducedElements(elements), stats, UT1DegradeReason(reason), err
}

// ReducedOrbitFitSource fits a reduced orbit to samples of a source, with the
// rule of ReducedOrbitFitWithValidity. A step of the window at which the source
// has no position is an error, as is a window of more than maxSteps steps; 0
// takes the limit of the engine. The epoch of the elements is in the time scale
// of the source.
func ReducedOrbitFitSource(source ReducedOrbitSource, options ReducedOrbitSourceFitOptions, maxSteps uint64, permissiveUT1 bool) (ReducedOrbitElements, ReducedOrbitSourceFitStats, UT1DegradeReason, error) {
	input, err := checkedReducedOrbitSource(source, options.Sampling)
	if err != nil {
		return ReducedOrbitElements{}, ReducedOrbitSourceFitStats{}, UT1NotDegraded, err
	}
	elements, raw, reason, err := native.ReducedOrbitFitSource(input, nativeReducedFitOptions(options), maxSteps, permissiveUT1)
	if err != nil {
		return ReducedOrbitElements{}, ReducedOrbitSourceFitStats{}, UT1NotDegraded, publicError(err)
	}
	stats, err := publicReducedFitStats(raw.Fit)
	if err != nil {
		return ReducedOrbitElements{}, ReducedOrbitSourceFitStats{}, UT1NotDegraded, err
	}
	requested, err := nativeCountToInt(raw.Requested, "reduced source requested sample count")
	return reducedElements(elements), ReducedOrbitSourceFitStats{Fit: stats, RequestedSamples: requested}, UT1DegradeReason(reason), err
}

// PositionWithValidity is Position with a rule for an epoch outside the UT1
// table. Only the Earth-fixed frame reads UT1: such an epoch is refused there, or
// with permissiveUT1 used with the long-term UT1.
func (e ReducedOrbitElements) PositionWithValidity(epoch CalendarEpoch, scale TimeScale, frame ReducedOrbitFrame, permissiveUT1 bool) ([3]float64, UT1DegradeReason, error) {
	if err := validateReducedEpochs(e.Epoch, epoch); err != nil {
		return [3]float64{}, UT1NotDegraded, err
	}
	position, reason, err := native.ReducedOrbitPositionWithValidity(nativeElements(e), nativeEpoch(epoch), uint32(scale), uint32(frame), permissiveUT1)
	return position, UT1DegradeReason(reason), publicError(err)
}

// PositionVelocityWithValidity is PositionVelocity with the rule of
// PositionWithValidity.
func (e ReducedOrbitElements) PositionVelocityWithValidity(epoch CalendarEpoch, scale TimeScale, frame ReducedOrbitFrame, permissiveUT1 bool) (positionM, velocityMPerS [3]float64, reason UT1DegradeReason, err error) {
	if err := validateReducedEpochs(e.Epoch, epoch); err != nil {
		return [3]float64{}, [3]float64{}, UT1NotDegraded, err
	}
	position, velocity, degraded, err := native.ReducedOrbitPositionVelocityWithValidity(nativeElements(e), nativeEpoch(epoch), uint32(scale), uint32(frame), permissiveUT1)
	return position, velocity, UT1DegradeReason(degraded), publicError(err)
}

func validateReducedEpochs(epochs ...CalendarEpoch) error {
	for _, epoch := range epochs {
		if err := validateCalendarEpoch(epoch); err != nil {
			return err
		}
	}
	return nil
}

// ReducedOrbitDriftWithValidity is ReducedOrbitDrift with the rule of
// ReducedOrbitFitWithValidity for samples outside the UT1 table.
func ReducedOrbitDriftWithValidity(elements ReducedOrbitElements, truth []ECEFSample, scale TimeScale, thresholdM float64, permissiveUT1 bool) (*ReducedOrbitDriftReport, UT1DegradeReason, error) {
	if err := validateCalendarEpoch(elements.Epoch); err != nil {
		return nil, UT1NotDegraded, err
	}
	if err := validateReducedSamples(truth); err != nil {
		return nil, UT1NotDegraded, err
	}
	return reducedDriftReport(native.ReducedOrbitDriftWithValidity(nativeElements(elements), nativeSamples(truth), uint32(scale), thresholdM, permissiveUT1))
}

// ReducedOrbitDriftSource compares a reduced orbit with a source, with the rules
// of ReducedOrbitFitSource. The scale is that of the epoch of the elements; one
// that is not the scale of the source is refused.
func ReducedOrbitDriftSource(elements ReducedOrbitElements, scale TimeScale, source ReducedOrbitSource, options ReducedOrbitSourceDriftOptions, maxSteps uint64, permissiveUT1 bool) (*ReducedOrbitDriftReport, UT1DegradeReason, error) {
	if err := validateCalendarEpoch(elements.Epoch); err != nil {
		return nil, UT1NotDegraded, err
	}
	input, err := checkedReducedOrbitSource(source, options.Sampling)
	if err != nil {
		return nil, UT1NotDegraded, err
	}
	return reducedDriftReport(native.ReducedOrbitDriftSource(nativeElements(elements), uint32(scale), input, nativeReducedDriftOptions(options), maxSteps, permissiveUT1))
}

// ReducedOrbitFitPiecewiseWithValidity is ReducedOrbitFitPiecewise with the rule
// of ReducedOrbitFitWithValidity for samples outside the UT1 table.
func ReducedOrbitFitPiecewiseWithValidity(samples []ECEFSample, scale TimeScale, model ReducedOrbitModel, start, end CalendarEpoch, segmentSeconds int64, permissiveUT1 bool) (*ReducedOrbitPiecewise, UT1DegradeReason, error) {
	if err := validateReducedSamples(samples); err != nil {
		return nil, UT1NotDegraded, err
	}
	if err := validateReducedEpochs(start, end); err != nil {
		return nil, UT1NotDegraded, err
	}
	handle, reason, err := native.ReducedOrbitFitPiecewiseWithValidity(nativeSamples(samples), uint32(scale), uint32(model), nativeEpoch(start), nativeEpoch(end), segmentSeconds, permissiveUT1)
	if err != nil {
		return nil, UT1NotDegraded, publicError(err)
	}
	return &ReducedOrbitPiecewise{handle: handle}, UT1DegradeReason(reason), nil
}

// ReducedOrbitFitPiecewiseSource fits a piecewise reduced orbit to samples of a
// source, with the rules of ReducedOrbitFitSource.
func ReducedOrbitFitPiecewiseSource(source ReducedOrbitSource, options ReducedOrbitSourceFitOptions, segmentSeconds float64, maxSteps uint64, permissiveUT1 bool) (*ReducedOrbitPiecewise, ReducedOrbitPiecewiseSourceFitStats, UT1DegradeReason, error) {
	input, err := checkedReducedOrbitSource(source, options.Sampling)
	if err != nil {
		return nil, ReducedOrbitPiecewiseSourceFitStats{}, UT1NotDegraded, err
	}
	handle, raw, reason, err := native.ReducedOrbitFitPiecewiseSource(input, nativeReducedFitOptions(options), segmentSeconds, maxSteps, permissiveUT1)
	if err != nil {
		return nil, ReducedOrbitPiecewiseSourceFitStats{}, UT1NotDegraded, publicError(err)
	}
	piecewise := &ReducedOrbitPiecewise{handle: handle}
	stats := ReducedOrbitPiecewiseSourceFitStats{}
	if stats.RequestedSamples, err = nativeCountToInt(raw.Requested, "reduced piecewise requested sample count"); err == nil {
		stats.UsedSamples, err = nativeCountToInt(raw.Used, "reduced piecewise used sample count")
	}
	if err != nil {
		return nil, ReducedOrbitPiecewiseSourceFitStats{}, UT1NotDegraded, joinPublicErrors(err, piecewise.Close())
	}
	return piecewise, stats, UT1DegradeReason(reason), nil
}

// PositionWithValidity is Position with the rule of
// ReducedOrbitElements.PositionWithValidity.
func (p *ReducedOrbitPiecewise) PositionWithValidity(epoch CalendarEpoch, frame ReducedOrbitFrame, permissiveUT1 bool) ([3]float64, UT1DegradeReason, error) {
	if p == nil || p.handle == nil {
		return [3]float64{}, UT1NotDegraded, ErrClosed
	}
	if err := validateCalendarEpoch(epoch); err != nil {
		return [3]float64{}, UT1NotDegraded, err
	}
	position, reason, err := p.handle.PositionWithValidity(nativeEpoch(epoch), uint32(frame), permissiveUT1)
	return position, UT1DegradeReason(reason), publicError(err)
}

// PositionVelocityWithValidity is PositionVelocity with the rule of
// ReducedOrbitElements.PositionWithValidity.
func (p *ReducedOrbitPiecewise) PositionVelocityWithValidity(epoch CalendarEpoch, frame ReducedOrbitFrame, permissiveUT1 bool) (positionM, velocityMPerS [3]float64, reason UT1DegradeReason, err error) {
	if p == nil || p.handle == nil {
		return [3]float64{}, [3]float64{}, UT1NotDegraded, ErrClosed
	}
	if err := validateCalendarEpoch(epoch); err != nil {
		return [3]float64{}, [3]float64{}, UT1NotDegraded, err
	}
	position, velocity, degraded, err := p.handle.PositionVelocityWithValidity(nativeEpoch(epoch), uint32(frame), permissiveUT1)
	return position, velocity, UT1DegradeReason(degraded), publicError(err)
}

// DriftWithValidity is Drift with the rule of ReducedOrbitFitWithValidity for
// samples outside the UT1 table.
func (p *ReducedOrbitPiecewise) DriftWithValidity(truth []ECEFSample, thresholdM float64, permissiveUT1 bool) (*ReducedOrbitDriftReport, UT1DegradeReason, error) {
	if p == nil || p.handle == nil {
		return nil, UT1NotDegraded, ErrClosed
	}
	if err := validateReducedSamples(truth); err != nil {
		return nil, UT1NotDegraded, err
	}
	return reducedDriftReport(p.handle.DriftWithValidity(nativeSamples(truth), thresholdM, permissiveUT1))
}

// DriftSource compares a piecewise reduced orbit with a source, with the rules of
// ReducedOrbitFitSource. An orbit that was fitted in another time scale than that
// of the source is refused.
func (p *ReducedOrbitPiecewise) DriftSource(source ReducedOrbitSource, options ReducedOrbitSourceDriftOptions, maxSteps uint64, permissiveUT1 bool) (*ReducedOrbitDriftReport, UT1DegradeReason, error) {
	if p == nil || p.handle == nil {
		return nil, UT1NotDegraded, ErrClosed
	}
	input, err := checkedReducedOrbitSource(source, options.Sampling)
	if err != nil {
		return nil, UT1NotDegraded, err
	}
	return reducedDriftReport(p.handle.DriftSource(input, nativeReducedDriftOptions(options), maxSteps, permissiveUT1))
}
