package sidereon

import "sidereon.dev/go/v4/internal/native"

func nativeSppV3s(inputs []SPPInputsV3) ([]native.SppInputsV3, error) {
	values := make([]native.SppInputsV3, len(inputs))
	for i, x := range inputs {
		value, err := nativeSppV3(x)
		if err != nil {
			return nil, publicError(err)
		}
		values[i] = value
	}
	return values, nil
}

func solveSPPBatchV3(sp3 *SP3, inputs []SPPInputsV3, withGeodetic, parallel bool, policy SPPSolvePolicy, nequickGArithmetic NequickGArithmetic) (*SPPBatch, error) {
	if sp3 == nil || sp3.handle == nil {
		return nil, ErrClosed
	}
	values, err := nativeSppV3s(inputs)
	if err != nil {
		return nil, err
	}
	if err := checkArithmetic(nequickGArithmetic, inputs...); err != nil {
		return nil, err
	}
	npolicy, err := nativeSolvePolicy(policy)
	if err != nil {
		return nil, publicError(err)
	}
	v, err := native.SolveSPPBatchV3(sp3.handle, values, withGeodetic, parallel, npolicy, uint32(nequickGArithmetic))
	if err != nil {
		return nil, publicError(err)
	}
	return &SPPBatch{handle: v}, nil
}

// SolveSPPBatchSerialV3 solves independent epochs serially with the complete
// SPPInputsV3 of each epoch: Galileo NeQuick-G, an SBAS ionospheric grid, and
// the QZSS clock and troposphere models reach every epoch. An
// epoch that states limits or a coarse search, in Base.Policy or
// Base.Base.Validation, is solved with them. policy applies to the epochs that
// state none; two different policies for an epoch return StatusInvalidArgument.
func SolveSPPBatchSerialV3(sp3 *SP3, inputs []SPPInputsV3, withGeodetic bool, policy SPPSolvePolicy) (*SPPBatch, error) {
	return SolveSPPBatchSerialV3WithNequickGArithmetic(sp3, inputs, withGeodetic, policy, NequickGArithmeticExact)
}

// SolveSPPBatchSerialV3WithNequickGArithmetic is SolveSPPBatchSerialV3 with the
// NeQuick-G arithmetic given by nequickGArithmetic. One choice holds for the
// whole batch. It applies where an epoch evaluates NeQuick-G: with
// GalileoNeQuickEnabled and Base.Base.Ionosphere set and SBASIono nil.
// Otherwise NequickGArithmeticFast is refused. An unknown value returns
// StatusInvalidArgument.
func SolveSPPBatchSerialV3WithNequickGArithmetic(sp3 *SP3, inputs []SPPInputsV3, withGeodetic bool, policy SPPSolvePolicy, nequickGArithmetic NequickGArithmetic) (*SPPBatch, error) {
	return solveSPPBatchV3(sp3, inputs, withGeodetic, false, policy, nequickGArithmetic)
}

// SolveSPPBatchV3Serial solves independent epochs serially, each with its own
// complete SPPInputsV3: the Galileo NeQuick-G coefficients, SBAS ionospheric
// grid, QZSS clock and troposphere models, and Base.Policy (validation limits and coarse search) of an epoch apply to that
// epoch alone. An invalid row fails the call before any epoch is solved, and
// the error of a row refused by the native solver names its epoch; a solve
// failure of one epoch is recorded in the batch and does not fail the others.
// A closed SP3 or SBASIono handle returns ErrClosed.
func SolveSPPBatchV3Serial(sp3 *SP3, inputs []SPPInputsV3) (*SPPBatch, error) {
	return SolveSPPBatchV3SerialWithNequickGArithmetic(sp3, inputs, NequickGArithmeticExact)
}

// SolveSPPBatchV3SerialWithNequickGArithmetic is SolveSPPBatchV3Serial with the
// NeQuick-G arithmetic given by nequickGArithmetic. One choice holds for the
// whole batch. It applies where an epoch evaluates NeQuick-G: with
// GalileoNeQuickEnabled and Base.Base.Ionosphere set and SBASIono nil.
// Otherwise NequickGArithmeticFast is refused. An unknown value returns
// StatusInvalidArgument.
func SolveSPPBatchV3SerialWithNequickGArithmetic(sp3 *SP3, inputs []SPPInputsV3, nequickGArithmetic NequickGArithmetic) (*SPPBatch, error) {
	if sp3 == nil || sp3.handle == nil {
		return nil, ErrClosed
	}
	values, err := nativeSppV3s(inputs)
	if err != nil {
		return nil, err
	}
	if err := checkArithmetic(nequickGArithmetic, inputs...); err != nil {
		return nil, err
	}
	v, err := native.SolveSPPBatchV3Serial(sp3.handle, values, uint32(nequickGArithmetic))
	if err != nil {
		return nil, publicError(err)
	}
	return &SPPBatch{handle: v}, nil
}

// SolveSPPBatchParallelV3 is SolveSPPBatchSerialV3 solved in parallel.
func SolveSPPBatchParallelV3(sp3 *SP3, inputs []SPPInputsV3, withGeodetic bool, policy SPPSolvePolicy) (*SPPBatch, error) {
	return SolveSPPBatchParallelV3WithNequickGArithmetic(sp3, inputs, withGeodetic, policy, NequickGArithmeticExact)
}

// SolveSPPBatchParallelV3WithNequickGArithmetic is SolveSPPBatchParallelV3 with
// the NeQuick-G arithmetic given by nequickGArithmetic. One choice holds for
// the whole batch. It applies where an epoch evaluates NeQuick-G: with
// GalileoNeQuickEnabled and Base.Base.Ionosphere set and SBASIono nil.
// Otherwise NequickGArithmeticFast is refused. An unknown value returns
// StatusInvalidArgument.
func SolveSPPBatchParallelV3WithNequickGArithmetic(sp3 *SP3, inputs []SPPInputsV3, withGeodetic bool, policy SPPSolvePolicy, nequickGArithmetic NequickGArithmetic) (*SPPBatch, error) {
	return solveSPPBatchV3(sp3, inputs, withGeodetic, true, policy, nequickGArithmetic)
}

// SolveSPPV3AtExactEpoch solves one epoch at an exact receive epoch against
// any ephemeris source with the complete SPPInputsV3.
func SolveSPPV3AtExactEpoch(source EphemerisSourceRef, input SPPInputsV3, receiveEpoch *ExactEpoch) (*SPPSolutionHandle, error) {
	return SolveSPPV3AtExactEpochWithNequickGArithmetic(source, input, receiveEpoch, NequickGArithmeticExact)
}

// SolveSPPV3AtExactEpochWithNequickGArithmetic is SolveSPPV3AtExactEpoch with
// the NeQuick-G arithmetic given by nequickGArithmetic. The choice applies
// where the solve evaluates NeQuick-G: with GalileoNeQuickEnabled and
// Base.Base.Ionosphere set and SBASIono nil. Otherwise NequickGArithmeticFast
// is refused. An unknown value returns StatusInvalidArgument.
func SolveSPPV3AtExactEpochWithNequickGArithmetic(source EphemerisSourceRef, input SPPInputsV3, receiveEpoch *ExactEpoch, nequickGArithmetic NequickGArithmetic) (*SPPSolutionHandle, error) {
	if receiveEpoch == nil || receiveEpoch.handle == nil {
		return nil, ErrClosed
	}
	src, err := nativeEphemerisSourceRef(source)
	if err != nil {
		return nil, err
	}
	ni, err := nativeSppV3(input)
	if err != nil {
		return nil, publicError(err)
	}
	if err := checkArithmetic(nequickGArithmetic, input); err != nil {
		return nil, err
	}
	h, err := native.SolveSPPV3AtExactEpoch(src, ni, receiveEpoch.handle, uint32(nequickGArithmetic))
	if err != nil {
		return nil, publicError(err)
	}
	return &SPPSolutionHandle{handle: h}, nil
}

func nativeDopplerRows(rows []SPPDopplerObservation) []native.NativeSppDopplerObservation {
	values := make([]native.NativeSppDopplerObservation, len(rows))
	for i, x := range rows {
		values[i] = native.NativeSppDopplerObservation{SatelliteID: x.SatelliteID, DopplerHz: x.DopplerHz, CarrierHz: x.CarrierHz, SatelliteClockDriftSS: x.SatelliteClockDriftSPerS}
	}
	return values
}

// SolveSPPWithDopplerVelocityV3 solves SPP and Doppler velocity against an
// SP3 product with the complete SPPInputsV3. Passing nil options selects
// the derivative of the range. The limits and coarse search of Base.Policy apply to the
// position; a position they refuse returns StatusSolve.
func SolveSPPWithDopplerVelocityV3(sp3 *SP3, input SPPInputsV3, rows []SPPDopplerObservation, options *DopplerVelocityOptions) (SPPDopplerSolution, error) {
	return SolveSPPWithDopplerVelocityV3WithNequickGArithmetic(sp3, input, rows, options, NequickGArithmeticExact)
}

// SolveSPPWithDopplerVelocityV3WithNequickGArithmetic is
// SolveSPPWithDopplerVelocityV3 with the NeQuick-G arithmetic given by
// nequickGArithmetic. The choice applies where the solve evaluates NeQuick-G:
// with GalileoNeQuickEnabled and Base.Base.Ionosphere set and SBASIono nil.
// Otherwise NequickGArithmeticFast is refused. An unknown value returns
// StatusInvalidArgument.
func SolveSPPWithDopplerVelocityV3WithNequickGArithmetic(sp3 *SP3, input SPPInputsV3, rows []SPPDopplerObservation, options *DopplerVelocityOptions, nequickGArithmetic NequickGArithmetic) (SPPDopplerSolution, error) {
	if sp3 == nil || sp3.handle == nil {
		return SPPDopplerSolution{}, ErrClosed
	}
	ninput, err := nativeSppV3(input)
	if err != nil {
		return SPPDopplerSolution{}, publicError(err)
	}
	if err := checkArithmetic(nequickGArithmetic, input); err != nil {
		return SPPDopplerSolution{}, err
	}
	v, err := native.SolveSPPWithDopplerV3(sp3.handle, ninput, nativeDopplerRows(rows), nativeDopplerVelocityOptions(options), uint32(nequickGArithmetic))
	if err != nil {
		return SPPDopplerSolution{}, publicError(err)
	}
	return publicSPPDopplerSolution(v), nil
}

// SolveBroadcastWithDopplerVelocityV3 solves SPP and Doppler velocity against
// broadcast ephemerides with the complete SPPInputsV3. Passing nil options
// selects the derivative of the range. The limits and coarse search of Base.Policy apply to the
// position; a position they refuse returns StatusSolve.
func SolveBroadcastWithDopplerVelocityV3(broadcast *BroadcastEphemeris, input SPPInputsV3, rows []SPPDopplerObservation, options *DopplerVelocityOptions) (SPPDopplerSolution, error) {
	return SolveBroadcastWithDopplerVelocityV3WithNequickGArithmetic(broadcast, input, rows, options, NequickGArithmeticExact)
}

// SolveBroadcastWithDopplerVelocityV3WithNequickGArithmetic is
// SolveBroadcastWithDopplerVelocityV3 with the NeQuick-G arithmetic given by
// nequickGArithmetic. The choice applies where the solve evaluates NeQuick-G:
// with GalileoNeQuickEnabled and Base.Base.Ionosphere set and SBASIono nil.
// Otherwise NequickGArithmeticFast is refused. An unknown value returns
// StatusInvalidArgument.
func SolveBroadcastWithDopplerVelocityV3WithNequickGArithmetic(broadcast *BroadcastEphemeris, input SPPInputsV3, rows []SPPDopplerObservation, options *DopplerVelocityOptions, nequickGArithmetic NequickGArithmetic) (SPPDopplerSolution, error) {
	if broadcast == nil || broadcast.handle == nil {
		return SPPDopplerSolution{}, ErrClosed
	}
	ninput, err := nativeSppV3(input)
	if err != nil {
		return SPPDopplerSolution{}, publicError(err)
	}
	if err := checkArithmetic(nequickGArithmetic, input); err != nil {
		return SPPDopplerSolution{}, err
	}
	v, err := native.SolveBroadcastWithDopplerV3(broadcast.handle, ninput, nativeDopplerRows(rows), nativeDopplerVelocityOptions(options), uint32(nequickGArithmetic))
	if err != nil {
		return SPPDopplerSolution{}, publicError(err)
	}
	return publicSPPDopplerSolution(v), nil
}

// SolveDGNSSPositionV3 is SolveDGNSSPosition with the complete SPPInputsV3:
// the QZSS clock model, the robust loss, the pseudorange code, and the
// GLONASS channels reach the DGNSS solve.
//
// The DGNSS solve applies no atmospheric correction, so these inputs return
// StatusInvalidArgument instead of being ignored: Base.Base.Ionosphere,
// Base.Base.Troposphere, BeidouKlobucharEnabled, GalileoNeQuickEnabled, a
// non-nil SBASIono, and a troposphere model other than the default.
// Base.Policy applies to the rover solve: a position its limits refuse returns
// StatusSolve and no solution.
func SolveDGNSSPositionV3(sp3 *SP3, basePosition [3]float64, base, rover []DGNSSObservation, input SPPInputsV3) (*DGNSSSolution, error) {
	if sp3 == nil || sp3.handle == nil {
		return nil, ErrClosed
	}
	nativeInput, err := nativeSppV3(input)
	if err != nil {
		return nil, publicError(err)
	}
	handle, err := native.SolveDgnssPositionV3(sp3.handle, basePosition, nativeDGNSSObservations(base), nativeDGNSSObservations(rover), nativeInput)
	if err != nil {
		return nil, publicError(err)
	}
	return &DGNSSSolution{handle: handle}, nil
}

// StaticPositionEpochV3 is one static-position epoch with the complete
// SPPInputsV3, so Galileo NeQuick-G and an SBAS ionospheric grid apply per
// epoch. The QZSS clock model, the troposphere model and the policy hold for the
// whole solve. A model that StaticPositionOptions leaves out, and Base.Policy, are
// taken from the epochs that state them; epochs that state different ones return
// StatusInvalidArgument. An epoch without the troposphere correction does not
// count for the troposphere model, nor one without a QZSS satellite for the QZSS
// clock. Robust reweighting is stated in StaticPositionOptions; an epoch that
// enables it returns StatusInvalidArgument.
type StaticPositionEpochV3 struct {
	// Inputs holds this epoch's observations, time, and corrections.
	Inputs SPPInputsV3
	// Weights scales each observation. Nil means no scaling; an empty list that is
	// not nil is refused.
	Weights []float64
}

// StaticPositionEpochV3Init returns the default V3 static-position epoch.
func StaticPositionEpochV3Init() (StaticPositionEpochV3, error) {
	v, err := native.StaticPositionEpochV3Init()
	if err != nil {
		return StaticPositionEpochV3{}, publicError(err)
	}
	base, err := publicSppV2(v.Base)
	if err != nil {
		return StaticPositionEpochV3{}, err
	}
	return StaticPositionEpochV3{Inputs: SPPInputsV3{
		Base:                  base,
		PseudorangeCode:       PseudorangeCode(v.PseudorangeCode),
		GalileoNeQuickEnabled: v.GalileoNeQuickPresent,
		GalileoNeQuick:        GalileoNeQuickCoeffs{AI0: v.GalileoNeQuickAI0, AI1: v.GalileoNeQuickAI1, AI2: v.GalileoNeQuickAI2},
	}}, nil
}

func nativeStaticEpochsV3(values []StaticPositionEpochV3, options *StaticPositionOptions, arithmetic NequickGArithmetic) ([]native.StaticPositionEpochV3Input, error) {
	if err := checkStaticModels(options, len(values), func(i int) bool { return values[i].Inputs.Base.Base.Troposphere }); err != nil {
		return nil, err
	}
	inputs := make([]SPPInputsV3, len(values))
	for i := range values {
		inputs[i] = values[i].Inputs
	}
	if err := checkArithmetic(arithmetic, inputs...); err != nil {
		return nil, err
	}
	result := make([]native.StaticPositionEpochV3Input, len(values))
	for i, value := range values {
		if err := refuseEmpty("StaticPositionEpochV3.Weights", value.Weights); err != nil {
			return nil, err
		}
		inputs, err := nativeSppV3For(staticSolve, value.Inputs)
		if err != nil {
			return nil, publicError(err)
		}
		result[i] = native.StaticPositionEpochV3Input{Inputs: inputs, Weights: append([]float64(nil), value.Weights...)}
	}
	return result, nil
}

// SolveStaticPositionSP3V3 solves a shared receiver position from an SP3
// product with V3 epochs.
func SolveStaticPositionSP3V3(source *SP3, epochs []StaticPositionEpochV3, options *StaticPositionOptions) (*StaticPositionSolution, StaticPositionErrorKind, error) {
	return SolveStaticPositionSP3V3WithNequickGArithmetic(source, epochs, options, NequickGArithmeticExact)
}

// SolveStaticPositionSP3V3WithNequickGArithmetic is SolveStaticPositionSP3V3
// with the NeQuick-G arithmetic given by nequickGArithmetic. One choice holds
// for the whole solve. It applies where an epoch evaluates NeQuick-G: with
// GalileoNeQuickEnabled and Base.Base.Ionosphere set and SBASIono nil.
// Otherwise NequickGArithmeticFast is refused. An unknown value returns
// StatusInvalidArgument.
func SolveStaticPositionSP3V3WithNequickGArithmetic(source *SP3, epochs []StaticPositionEpochV3, options *StaticPositionOptions, nequickGArithmetic NequickGArithmetic) (*StaticPositionSolution, StaticPositionErrorKind, error) {
	if source == nil || source.handle == nil {
		return nil, 0, ErrClosed
	}
	if err := checkModes(staticSolve, epochs); err != nil {
		return nil, 0, err
	}
	cOptions, err := nativeStaticOptions(options)
	if err != nil {
		return nil, 0, err
	}
	nativeEpochs, err := nativeStaticEpochsV3(epochs, options, nequickGArithmetic)
	if err != nil {
		return nil, 0, err
	}
	h, kind, err := native.SolveStaticPositionSP3V3(source.handle, nativeEpochs, cOptions, uint32(nequickGArithmetic))
	if err != nil {
		return nil, StaticPositionErrorKind(kind), publicError(err)
	}
	return &StaticPositionSolution{handle: h}, StaticPositionErrorKind(kind), nil
}

// SolveStaticPositionBroadcastV3 solves a shared receiver position from
// broadcast ephemerides with V3 epochs.
func SolveStaticPositionBroadcastV3(source *BroadcastEphemeris, epochs []StaticPositionEpochV3, options *StaticPositionOptions) (*StaticPositionSolution, StaticPositionErrorKind, error) {
	return SolveStaticPositionBroadcastV3WithNequickGArithmetic(source, epochs, options, NequickGArithmeticExact)
}

// SolveStaticPositionBroadcastV3WithNequickGArithmetic is
// SolveStaticPositionBroadcastV3 with the NeQuick-G arithmetic given by
// nequickGArithmetic. One choice holds for the whole solve. It applies where an
// epoch evaluates NeQuick-G: with GalileoNeQuickEnabled and
// Base.Base.Ionosphere set and SBASIono nil. Otherwise NequickGArithmeticFast
// is refused. An unknown value returns StatusInvalidArgument.
func SolveStaticPositionBroadcastV3WithNequickGArithmetic(source *BroadcastEphemeris, epochs []StaticPositionEpochV3, options *StaticPositionOptions, nequickGArithmetic NequickGArithmetic) (*StaticPositionSolution, StaticPositionErrorKind, error) {
	if source == nil || source.handle == nil {
		return nil, 0, ErrClosed
	}
	if err := checkModes(staticSolve, epochs); err != nil {
		return nil, 0, err
	}
	cOptions, err := nativeStaticOptions(options)
	if err != nil {
		return nil, 0, err
	}
	nativeEpochs, err := nativeStaticEpochsV3(epochs, options, nequickGArithmetic)
	if err != nil {
		return nil, 0, err
	}
	h, kind, err := native.SolveStaticPositionBroadcastV3(source.handle, nativeEpochs, cOptions, uint32(nequickGArithmetic))
	if err != nil {
		return nil, StaticPositionErrorKind(kind), publicError(err)
	}
	return &StaticPositionSolution{handle: h}, StaticPositionErrorKind(kind), nil
}
