//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import "sidereon.dev/go/v4/internal/native"

func solveRINEXSPP(b *native.BroadcastEphemeris, obs *native.RinexObs, options *native.NativeRinexSPPOptions, model *GalileoIonosphereModel, geodetic bool, policy *native.NativeSPPSolvePolicy, nequickGArithmetic uint32) (*native.RinexSPPSolutions, error) {
	if model != nil {
		return nil, &UnsupportedGalileoIonosphereError{Model: *model}
	}
	return native.SolveSPPFromRINEXObs(b, obs, options, geodetic, policy)
}

func assembleRINEXSPP(obs *native.RinexObs, b *native.BroadcastEphemeris, options *native.NativeRinexSPPOptions, model *GalileoIonosphereModel) (*native.RinexSPPInputs, error) {
	if model != nil {
		return nil, &UnsupportedGalileoIonosphereError{Model: *model}
	}
	return native.SPPInputsFromRINEXObs(obs, b, options)
}
