package sidereon

import "sidereon.dev/go/v4/internal/native"

// FallbackOptions configures SolveWithFallbackV2.
type FallbackOptions struct {
	// Staleness limits the age of a precise product.
	Staleness StalenessPolicy
	// NequickGArithmetic is the NeQuick-G arithmetic on both sources. It applies
	// where a solve corrects Galileo satellites with stated coefficients or with those of
	// the fallback source, which the precise solve takes too. Where neither solve does,
	// NequickGArithmeticFast is refused.
	NequickGArithmetic NequickGArithmetic
	// Policy holds the limits and the coarse search of the solve on either
	// source. Nil and a policy without limits have the engine's default limits;
	// SolutionValidationOptionsNone switches them off.
	Policy *SPPSolvePolicy
	// BroadcastInputs replaces the inputs for the solve on broadcast, for models
	// that depend on the source such as ionosphere coefficients. Observations,
	// pseudorange code and times must equal those of the precise inputs. Nil uses the precise inputs for both.
	// Over an SBAS-corrected source, inputs without coefficients or a grid take the
	// ionosphere grid of the GEO.
	BroadcastInputs *SPPInputsV3
}

// DefaultFallbackOptions returns the native defaults: the default staleness
// limit, exact NeQuick-G, no policy and no separate broadcast inputs.
func DefaultFallbackOptions() (FallbackOptions, error) {
	value, err := native.FallbackOptionsInit()
	if err != nil {
		return FallbackOptions{}, publicError(err)
	}
	return FallbackOptions{Staleness: StalenessPolicy{HasMaxStalenessS: true, MaxStalenessS: value.Staleness.MaxStalenessS}, NequickGArithmetic: NequickGArithmetic(value.NequickGArithmetic)}, nil
}

func nativeFallbackProducts(precise []*SP3) ([]*native.SP3, error) {
	if err := refuseClosed("precise", precise); err != nil {
		return nil, err
	}
	products := make([]*native.SP3, len(precise))
	for i, x := range precise {
		products[i] = x.handle
	}
	return products, nil
}

// SolveWithFallback solves with the best precise product and, if none gives a
// fix, with the fallback source, which is a broadcast ephemeris or any other source.
// input.Models applies on either source. With
// input.Validation set, its limits apply to the fix of either source; a fix
// they refuse returns a FallbackError and broadcast is not tried in place of a
// refused precise fix. With input.Validation nil the engine's default limits apply.
func SolveWithFallback(precise []*SP3, fallback EphemerisSource, input SPPConfig, policy StalenessPolicy) (*SourcedSolution, error) {
	if err := checkModes(anyUse, input); err != nil {
		return nil, err
	}
	policy = stalenessPolicyDefaults.complete(policy)
	options, err := DefaultFallbackOptions()
	if err != nil {
		return nil, err
	}
	options.Staleness = policy
	if input.Validation != nil {
		options.Policy = &SPPSolvePolicy{UseValidationOptions: true, Validation: *input.Validation}
		input.Validation = nil
	}
	return SolveWithFallbackV2(precise, fallback, SPPInputsV3{Base: SPPInputsV2{Base: input}}, &options)
}

// SolveWithFallbackV2 is SolveWithFallback with the complete SPPInputsV3 and
// with options: limits and a coarse search for the solve on either source, and
// separate inputs for the solve on broadcast. Nil options are the defaults.
//
// The source is chosen by whether a product can give a fix, not by whether the
// policy accepts it. A policy or limits inside the inputs return a
// FallbackError with FallbackInvalidArgument: state them in options.Policy.
//
// A stated SBASIono corrects the solve on either source. The inputs that
// RINEXSPPInputs.EpochInputsV3 gives for an epoch over an SBAS-corrected source state the
// grid. To solve on precise products without it, give a copy of them with a nil SBASIono as
// input, and the inputs themselves as options.BroadcastInputs.
func SolveWithFallbackV2(precise []*SP3, fallback EphemerisSource, input SPPInputsV3, options *FallbackOptions) (*SourcedSolution, error) {
	src, err := nativeSource(fallback)
	if err != nil {
		return nil, err
	}
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	products, err := nativeFallbackProducts(precise)
	if err != nil {
		return nil, err
	}
	ninput, err := nativeSppV3(input)
	if err != nil {
		return nil, publicError(err)
	}
	if options == nil {
		defaults, err := DefaultFallbackOptions()
		if err != nil {
			return nil, err
		}
		options = &defaults
	}
	inputs := []SPPInputsV3{input}
	if options.BroadcastInputs != nil {
		inputs = append(inputs, *options.BroadcastInputs)
	}
	if err := checkArithmetic(options.NequickGArithmetic, inputs...); err != nil {
		return nil, err
	}
	noptions := &native.FallbackOptions{Staleness: native.StalenessPolicy{MaxStalenessS: stalenessPolicyDefaults.complete(options.Staleness).MaxStalenessS}, NequickGArithmetic: uint32(options.NequickGArithmetic)}
	if options.Policy != nil {
		npolicy, err := nativeSolvePolicy(*options.Policy)
		if err != nil {
			return nil, publicError(err)
		}
		noptions.Policy = &npolicy
	}
	if options.BroadcastInputs != nil {
		nbroadcast, err := nativeSppV3(*options.BroadcastInputs)
		if err != nil {
			return nil, publicError(err)
		}
		noptions.BroadcastInputs = &nbroadcast
	}
	v, err := native.SolveWithFallback(products, src, ninput, noptions)
	if err != nil {
		return nil, publicError(err)
	}
	return &SourcedSolution{handle: v}, nil
}
