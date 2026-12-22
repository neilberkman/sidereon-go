//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import "sidereon.dev/go/v4/internal/native"

func solveRINEXSPP(b *native.BroadcastEphemeris, obs *native.RinexObs, options *native.NativeRinexSPPOptions, model *GalileoIonosphereModel, geodetic bool, policy *native.NativeSPPSolvePolicy, nequickGArithmetic uint32) (*native.RinexSPPSolutions, error) {
	return native.SolveSPPFromRINEXObsV2(b, obs, options, galileoModelCode(model), geodetic, policy, nequickGArithmetic)
}

func assembleRINEXSPP(obs *native.RinexObs, b *native.BroadcastEphemeris, options *native.NativeRinexSPPOptions, model *GalileoIonosphereModel) (*native.RinexSPPInputs, error) {
	return native.SPPInputsFromRINEXObsV2(obs, b, options, galileoModelCode(model))
}
