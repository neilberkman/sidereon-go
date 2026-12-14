//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"fmt"

	"sidereon.dev/go/v4/internal/native"
)

func galileoModelCode(model *GalileoIonosphereModel) uint32 {
	if model == nil {
		return uint32(GalileoGPSKlobuchar)
	}
	return uint32(*model)
}

func solveRINEXSPP(b *native.BroadcastEphemeris, obs *native.RinexObs, options *native.NativeRinexSPPOptions, model *GalileoIonosphereModel, geodetic bool, policy *native.NativeSPPSolvePolicy) (*native.RinexSPPSolutions, error) {
	return native.SolveSPPFromRINEXObsV2(b, obs, options, galileoModelCode(model), geodetic, policy)
}

func assembleRINEXSPP(obs *native.RinexObs, b *native.BroadcastEphemeris, options *native.NativeRinexSPPOptions, model *GalileoIonosphereModel) (*native.RinexSPPInputs, error) {
	return native.SPPInputsFromRINEXObsV2(obs, b, options, galileoModelCode(model))
}

// RTCMSPPEpochTime associates an MSM group with a receive epoch.
type RTCMSPPEpochTime struct {
	// System and EpochTime identify a constellation and raw MSM epoch tag.
	System    GNSSSystem
	EpochTime uint32
	// TRxJ2000S must equal CivilToJ2000Seconds for the receive label Epoch.
	TRxJ2000S float64
	Epoch     CalendarEpoch
}

// SPPInputsFromRTCMMSM assembles mapped MSM epochs using RINEX 3.05 signal
// priorities. Different reference stations produce separate epochs even when
// their raw epoch tags match. UTC receive labels can include valid positive
// leap seconds. Skipped labels return a RINEXSPPError.
// Close the returned inputs after use.
func SPPInputsFromRTCMMSM(messages *RTCMMessages, broadcast *BroadcastEphemeris, options *RINEXSPPOptionsV2, times []RTCMSPPEpochTime) (*RINEXSPPInputs, error) {
	if messages == nil || messages.handle == nil || broadcast == nil || broadcast.handle == nil {
		return nil, ErrClosed
	}
	base, model := options.split()
	opts, err := base.nativeOptions()
	if err != nil {
		return nil, err
	}
	rows := make([]native.RTCMSPPEpochTime, len(times))
	for i, t := range times {
		seconds, err := CivilToJ2000Seconds(CivilDateTime(t.Epoch))
		if err != nil || seconds != t.TRxJ2000S {
			return nil, &StatusError{Code: StatusInvalidArgument, Text: "invalid RTCM receive time",
				Detail: fmt.Sprintf("epoch mapping %d requires a valid civil label and matching J2000 seconds", i)}
		}
		rows[i] = native.RTCMSPPEpochTime{System: uint32(t.System), EpochTime: t.EpochTime, TRxJ2000S: t.TRxJ2000S, Epoch: nativeEpoch(t.Epoch)}
	}
	h, err := native.SPPInputsFromRTCMMSM(messages.handle, broadcast.handle, opts, galileoModelCode(model), rows)
	if err != nil {
		return nil, publicError(err)
	}
	return &RINEXSPPInputs{handle: h}, nil
}

// GalileoNeQuickCoeffs contains the broadcast Galileo ionosphere coefficients.
type GalileoNeQuickCoeffs struct {
	// AI0, AI1 and AI2 are the constant, linear and quadratic terms.
	AI0, AI1, AI2 float64
}

// GalileoNeQuick returns the coefficients retained for a zero-based epoch
// and whether that epoch uses NeQuick-G.
func (inputs *RINEXSPPInputs) GalileoNeQuick(index int) (GalileoNeQuickCoeffs, bool, error) {
	if inputs == nil || inputs.handle == nil {
		return GalileoNeQuickCoeffs{}, false, ErrClosed
	}
	v, ok, err := inputs.handle.GalileoNeQuick(index)
	return GalileoNeQuickCoeffs{AI0: v[0], AI1: v[1], AI2: v[2]}, ok, publicError(err)
}

// Solve evaluates all assembled epochs with their retained corrections.
// Close the returned solutions after use.
func (inputs *RINEXSPPInputs) Solve(broadcast *BroadcastEphemeris, withGeodetic bool, policy *SPPSolvePolicy) (*RINEXSPPSolutions, error) {
	if inputs == nil || inputs.handle == nil || broadcast == nil || broadcast.handle == nil {
		return nil, ErrClosed
	}
	var np *native.NativeSPPSolvePolicy
	if policy != nil {
		p, err := nativeSolvePolicy(*policy)
		if err != nil {
			return nil, publicError(err)
		}
		np = &p
	}
	h, err := inputs.handle.Solve(broadcast.handle, withGeodetic, np)
	if err != nil {
		return nil, publicError(err)
	}
	return &RINEXSPPSolutions{handle: h}, nil
}
