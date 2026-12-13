//go:build !cgo || !sidereon_use_system_lib || !sidereon_4_4 || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64)) || (windows && amd64))

package sidereon

import "sidereon.dev/go/v4/internal/native"

func solveRINEXSPP(b *native.BroadcastEphemeris, obs *native.RinexObs, options *native.NativeRinexSPPOptions, model *GalileoIonosphereModel, geodetic bool, policy *native.NativeSPPSolvePolicy) (*native.RinexSPPSolutions, error) {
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
