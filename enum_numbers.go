package sidereon

import "sidereon.dev/go/v4/internal/native"

// The zero value of a constant type is the engine's default. The native
// library numbers some of these choices in another order, because the numbers
// of a released C enumeration stay. Each table holds the native number of the
// constant with that index.
type nativeNumbers []uint32

func (numbers nativeNumbers) native(value uint32) uint32 {
	if uint64(value) < uint64(len(numbers)) {
		return numbers[value]
	}
	return value
}

func (numbers nativeNumbers) public(value uint32) uint32 {
	for i, number := range numbers {
		if number == value {
			return uint32(i)
		}
	}
	return value
}

var (
	opsModeNumbers               = nativeNumbers{1, 0}
	propagationIntegratorNumbers = nativeNumbers{2, 0, 1}
	// The first entry stands for the default of the call, which the option
	// types resolve before the number is passed on.
	propagationForceModelNumbers    = nativeNumbers{0, 0, 1, 2, 3, 4}
	ionexMappingPolicyNumbers       = nativeNumbers{1, 0}
	earthShadowModelNumbers         = nativeNumbers{1, 0}
	dtedInterpolationNumbers        = nativeNumbers{1, 0}
	relposAmbiguityModeNumbers      = nativeNumbers{3, 0, 1, 2}
	inertialSimulationOutputNumbers = nativeNumbers{1, 0}
	sp3SpeedBoundNumbers            = nativeNumbers{1, 0, 2}
	dopplerEarthRotationNumbers     = nativeNumbers{1, 0}
	sbasIonoVarianceModelNumbers    = nativeNumbers{1, 0}
	broadcastSelectionPolicyNumbers = nativeNumbers{1, 0}
	ecksteinHechlerTermsNumbers     = nativeNumbers{1, 0}
	trustRegionSubproblemNumbers    = nativeNumbers{1, 0}
	trustRegionSolveNumbers         = nativeNumbers{1, 0}
	pcMethodNumbers                 = nativeNumbers{2, 0, 1}
	cycleSlipPolicyNumbers          = nativeNumbers{2, 0, 1}
)

func nativeOpsMode(value OpsMode) uint32 { return opsModeNumbers.native(uint32(value)) }

func publicOpsMode(value uint32) OpsMode { return OpsMode(opsModeNumbers.public(value)) }

func nativePropagationIntegrator(value PropagationIntegrator) uint32 {
	return propagationIntegratorNumbers.native(uint32(value))
}

func publicPropagationIntegrator(value uint32) PropagationIntegrator {
	return PropagationIntegrator(propagationIntegratorNumbers.public(value))
}

func nativePropagationForceModel(value PropagationForceModel) uint32 {
	return propagationForceModelNumbers.native(uint32(value))
}

func publicPropagationForceModel(value uint32) PropagationForceModel {
	return PropagationForceModel(propagationForceModelNumbers[1:].public(value) + 1)
}

func nativeIONEXMappingPolicy(value IONEXMappingPolicy) uint32 {
	return ionexMappingPolicyNumbers.native(uint32(value))
}

func publicIONEXMappingPolicy(value uint32) IONEXMappingPolicy {
	return IONEXMappingPolicy(ionexMappingPolicyNumbers.public(value))
}

func nativeEarthShadowModel(value EarthShadowModel) uint32 {
	return earthShadowModelNumbers.native(uint32(value))
}

func publicEarthShadowModel(value uint32) EarthShadowModel {
	return EarthShadowModel(earthShadowModelNumbers.public(value))
}

func nativeDTEDInterpolation(value DTEDInterpolation) uint32 {
	return dtedInterpolationNumbers.native(uint32(value))
}

func publicDTEDInterpolation(value uint32) DTEDInterpolation {
	return DTEDInterpolation(dtedInterpolationNumbers.public(value))
}

func nativeDopplerEarthRotation(value DopplerEarthRotation) uint32 {
	return dopplerEarthRotationNumbers.native(uint32(value))
}

func nativeSBASIonoVarianceModel(value SBASIonoVarianceModel) uint32 {
	return sbasIonoVarianceModelNumbers.native(uint32(value))
}

func nativeBroadcastSelectionPolicy(value BroadcastSelectionPolicy) uint32 {
	return broadcastSelectionPolicyNumbers.native(uint32(value))
}

func publicBroadcastSelectionPolicy(value uint32) BroadcastSelectionPolicy {
	return BroadcastSelectionPolicy(broadcastSelectionPolicyNumbers.public(value))
}

func nativeEcksteinHechlerTerms(value EcksteinHechlerTerms) native.EcksteinHechlerTerms {
	return native.EcksteinHechlerTerms(ecksteinHechlerTermsNumbers.native(uint32(value)))
}

func nativeTrustRegionSolve(value TrustRegionSolve) uint32 {
	return trustRegionSolveNumbers.native(uint32(value))
}

func publicTrustRegionSolve(value uint32) TrustRegionSolve {
	return TrustRegionSolve(trustRegionSolveNumbers.public(value))
}

func nativePCMethod(value PCMethod) uint32 { return pcMethodNumbers.native(uint32(value)) }

func publicPCMethod(value uint32) PCMethod { return PCMethod(pcMethodNumbers.public(value)) }

func nativeRTKCycleSlipPolicy(value RTKCycleSlipPolicy) uint32 {
	return cycleSlipPolicyNumbers.native(uint32(value))
}

func nativePPPPrepCycleSlipPolicy(value PPPPrepCycleSlipPolicy) uint32 {
	return cycleSlipPolicyNumbers.native(uint32(value))
}

func publicRTKCycleSlipPolicy(value uint32) RTKCycleSlipPolicy {
	return RTKCycleSlipPolicy(cycleSlipPolicyNumbers.public(value))
}

func nativeTrustRegionSubproblem(value TrustRegionSubproblem) uint32 {
	return trustRegionSubproblemNumbers.native(uint32(value))
}

func publicTrustRegionSubproblem(value uint32) TrustRegionSubproblem {
	return TrustRegionSubproblem(trustRegionSubproblemNumbers.public(value))
}

func nativeInertialSimulationOutput(value InertialSimulationOutput) uint32 {
	return inertialSimulationOutputNumbers.native(uint32(value))
}

func publicInertialSimulationOutput(value uint32) InertialSimulationOutput {
	return InertialSimulationOutput(inertialSimulationOutputNumbers.public(value))
}

func nativeSP3SpeedBoundKind(value SP3SpeedBoundKind) uint32 {
	return sp3SpeedBoundNumbers.native(uint32(value))
}

func publicSP3SpeedBoundKind(value uint32) SP3SpeedBoundKind {
	return SP3SpeedBoundKind(sp3SpeedBoundNumbers.public(value))
}

func nativeRelposAmbiguityMode(value RelposAmbiguityMode) uint32 {
	return relposAmbiguityModeNumbers.native(uint32(value))
}

func publicRelposAmbiguityMode(value uint32) RelposAmbiguityMode {
	return RelposAmbiguityMode(relposAmbiguityModeNumbers.public(value))
}

func publicEcksteinHechlerTerms(value uint32) EcksteinHechlerTerms {
	return EcksteinHechlerTerms(ecksteinHechlerTermsNumbers.public(value))
}
