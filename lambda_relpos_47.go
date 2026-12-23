package sidereon

import "sidereon.dev/go/v4/internal/native"

// MaxLambdaSearchIterations is the largest supported iteration limit for LAMBDA integer least-squares search.
const MaxLambdaSearchIterations uint64 = native.MaxLambdaSearchIterationsValue

// LambdaSearchOptions configures a bounded iteration budget for LambdaILSWithOptions.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type LambdaSearchOptions struct {
	// IterationLimit sets the total LAMBDA search iteration budget including recovery (defaults to 1,000,000).
	IterationLimit uint64
}

// DefaultLambdaSearchOptions returns the engine default LAMBDA search options.
func DefaultLambdaSearchOptions() (LambdaSearchOptions, error) {
	v, err := native.DefaultLambdaSearchOptions()
	return LambdaSearchOptions{IterationLimit: v.IterationLimit}, publicError(err)
}

// LambdaILSWithOptions performs integer least-squares ambiguity resolution with an explicit iteration budget.
// Passing nil options uses the engine default iteration budget. Exhausting the budget returns a StatusError
// whose EngineError reports family "ils" and kind "iteration_limit_exceeded".
func LambdaILSWithOptions(floatCycles, covariance []float64, ratioThreshold float64, options *LambdaSearchOptions) (ILSResult, error) {
	options = lambdaSearchOptionsDefaults.completePointer(options)
	var nOpts *native.LambdaSearchOptions
	if options != nil {
		nOpts = &native.LambdaSearchOptions{IterationLimit: options.IterationLimit}
	}
	fixed, value, err := native.LambdaILSWithOptions(append([]float64(nil), floatCycles...), append([]float64(nil), covariance...), len(floatCycles), ratioThreshold, nOpts)
	return ILSResult{
		Fixed:               append([]int64(nil), fixed...),
		FixedStatus:         value.FixedStatus,
		Ratio:               value.Ratio,
		BestScore:           value.BestScore,
		SecondBestPresent:   value.SecondBestPresent,
		SecondBestScore:     value.SecondBestScore,
		CandidatesEvaluated: value.CandidatesEvaluated,
	}, publicError(err)
}

// RelposOptionsV2 extends RelposOptions with an explicit switch for the hydrostatic troposphere delay.
type RelposOptionsV2 struct {
	// Base carries the standard RTKLIB relative positioning configuration.
	Base RelposOptions
	// HydrostaticTroposphere applies the hydrostatic troposphere term when true (default) or disables it when false.
	HydrostaticTroposphere bool
	// HasHydrostaticTroposphere reports that HydrostaticTroposphere is stated, also when it is false.
	// Otherwise the engine's default applies unless it is true.
	HasHydrostaticTroposphere bool
}

// DefaultRelposOptionsV2 returns the engine default V2 relative positioning options with hydrostatic delay enabled.
func DefaultRelposOptionsV2() (RelposOptionsV2, error) {
	v, err := native.DefaultRelposOptionsV2()
	if err != nil {
		return RelposOptionsV2{}, publicError(err)
	}
	return RelposOptionsV2{
		Base:                      relposOptionsFromNative(v.Base),
		HasHydrostaticTroposphere: true, HydrostaticTroposphere: v.HydrostaticTroposphere,
	}, nil
}

// NewRTKLIBRelposV2 creates a relative positioning filter supporting the explicit hydrostatic troposphere switch.
func NewRTKLIBRelposV2(options RelposOptionsV2) (*RTKLIBRelpos, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	options = relposOptionsV2Defaults.complete(options)
	h, err := native.NewRTKLIBRelposV2(native.RelposOptionsV2{
		Base:                   relposOptionsToNative(options.Base),
		HydrostaticTroposphere: options.HydrostaticTroposphere,
	})
	if err != nil {
		return nil, publicError(err)
	}
	return &RTKLIBRelpos{handle: h}, nil
}
