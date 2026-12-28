package sidereon

import (
	"fmt"

	"sidereon.dev/go/v4/internal/native"
)

func galileoModelCode(model *GalileoIonosphereModel) uint32 {
	if model == nil {
		return uint32(GalileoBroadcast)
	}
	return uint32(*model)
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
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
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

// GalileoUsesGPSKlobuchar returns the value for SPPInputsV3.GalileoNeQuick that
// states the GPS Klobuchar set for Galileo, whatever the navigation product has. It is
// a mark and no set of coefficients: set GalileoNeQuickEnabled beside it and pass it
// on as it is.
func GalileoUsesGPSKlobuchar() (GalileoNeQuickCoeffs, error) {
	ai0, ai1, ai2, err := native.GalileoUsesGPSKlobuchar()
	return GalileoNeQuickCoeffs{AI0: ai0, AI1: ai1, AI2: ai2}, publicError(err)
}

// GalileoNeQuick returns the coefficients retained for a zero-based epoch
// and whether that epoch uses NeQuick-G. An epoch that was assembled without the
// ionosphere correction uses none.
func (inputs *RINEXSPPInputs) GalileoNeQuick(index int) (GalileoNeQuickCoeffs, bool, error) {
	if inputs == nil || inputs.handle == nil {
		return GalileoNeQuickCoeffs{}, false, ErrClosed
	}
	v, ok, err := inputs.handle.GalileoNeQuick(index)
	if err != nil || !ok {
		return GalileoNeQuickCoeffs{}, false, publicError(err)
	}
	epoch, err := inputs.handle.EpochInputs(index)
	if err != nil || !epoch.Base.Ionosphere {
		return GalileoNeQuickCoeffs{}, false, publicError(err)
	}
	return GalileoNeQuickCoeffs{AI0: v[0], AI1: v[1], AI2: v[2]}, true, nil
}

// Solve evaluates all assembled epochs with their retained corrections.
// NeQuick-G is exact, see SolveWithNequickGArithmetic.
// Close the returned solutions after use.
func (inputs *RINEXSPPInputs) Solve(broadcast *BroadcastEphemeris, withGeodetic bool, policy *SPPSolvePolicy) (*RINEXSPPSolutions, error) {
	return inputs.SolveWithNequickGArithmetic(broadcast, withGeodetic, policy, NequickGArithmeticExact)
}

// SolveWithNequickGArithmetic is Solve with a choice of the NeQuick-G
// arithmetic, which assembled inputs do not carry. The choice changes nothing
// unless the epochs were assembled with GalileoNeQuickG and the ionosphere
// correction. An unknown one returns StatusInvalidArgument.
// Close the returned solutions after use.
func (inputs *RINEXSPPInputs) SolveWithNequickGArithmetic(broadcast *BroadcastEphemeris, withGeodetic bool, policy *SPPSolvePolicy, nequickGArithmetic NequickGArithmetic) (*RINEXSPPSolutions, error) {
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
	h, err := inputs.handle.Solve(broadcast.handle, withGeodetic, np, uint32(nequickGArithmetic))
	if err != nil {
		return nil, publicError(err)
	}
	return &RINEXSPPSolutions{handle: h}, nil
}
