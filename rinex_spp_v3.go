package sidereon

import (
	"fmt"

	"sidereon.dev/go/v4/internal/native"
)

// SignalPolicyEntry gives the ordered RINEX observation-code priority list
// for one GNSS constellation in RINEXSPPOptionsV3.
type SignalPolicyEntry struct {
	// System identifies the GNSS constellation for Codes.
	System GNSSSystem
	// Codes lists RINEX observation codes in priority order, such as "C1W" or "C1C".
	// An empty list and a code that is there twice are refused. A system without an
	// entry keeps its default codes.
	Codes []string
}

// RINEXSPPOptionsV3 extends RINEXSPPOptionsV2 with per-constellation signal
// priority overrides and an optional satellite allow-list.
type RINEXSPPOptionsV3 struct {
	_ struct{}

	// Base carries V2 RINEX SPP assembly, meteorology, robust, model, and Galileo ionosphere options.
	Base RINEXSPPOptionsV2
	// ReplaceDefaultSignalPolicy clears the default RINEX version signal table
	// before applying SignalPolicy when true; when false, SignalPolicy overrides
	// only the listed constellations.
	ReplaceDefaultSignalPolicy bool
	// SignalPolicy lists per-constellation observation-code priority lists.
	SignalPolicy []SignalPolicyEntry
	// SatellitesEnabled restricts assembly to Satellites, which must then name at
	// least one satellite. A Satellites that is not empty applies without it.
	SatellitesEnabled bool
	// Satellites lists allowed satellite tokens (such as "G01", "E05"). With nil and
	// SatellitesEnabled false all satellites participate. An empty list that is not
	// nil is refused.
	Satellites []string
}

// RINEXSPPOptionsV3Init returns native defaults for RINEXSPPOptionsV3.
func RINEXSPPOptionsV3Init() (RINEXSPPOptionsV3, error) {
	v, err := native.RINEXSPPOptionsV3Init()
	if err != nil {
		return RINEXSPPOptionsV3{}, publicError(err)
	}
	maxOuter, err := nativeCountToInt(v.Base.Robust.MaxOuter, "RINEX SPP robust max outer")
	if err != nil {
		return RINEXSPPOptionsV3{}, err
	}
	return RINEXSPPOptionsV3{
		Base: RINEXSPPOptionsV2{
			RINEXSPPOptions: RINEXSPPOptions{
				HasIonosphere: true, Ionosphere: v.Base.Ionosphere,
				HasTroposphere: true, Troposphere: v.Base.Troposphere,
				InitialGuessEnabled: v.Base.InitialGuessEnabled,
				InitialGuess:        v.Base.InitialGuess,
				PressureHPA:         v.Base.PressureHPA,
				TemperatureK:        v.Base.TemperatureK,
				RelativeHumidity:    v.Base.RelativeHumidity,
				RobustEnabled:       v.Base.RobustEnabled,
				Robust: SPPRobustConfig{
					HuberK:          v.Base.Robust.HuberK,
					HasHuberK:       true,
					ScaleFloorM:     v.Base.Robust.ScaleFloorM,
					MaxOuter:        maxOuter,
					OuterToleranceM: v.Base.Robust.OuterToleranceM,
				},
				Models: SPPModelOptions{
					QZSSClock:        QZSSClock(v.Base.Models.QZSSClock),
					TroposphereModel: TroposphereModel(v.Base.Models.TroposphereModel),
				},
			},
			GalileoIonosphere: GalileoIonosphereModel(v.GalileoIonosphere), HasGalileoIonosphere: true,
		},
		ReplaceDefaultSignalPolicy: v.ReplaceDefaultSignalPolicy,
		SatellitesEnabled:          v.SatellitesEnabled,
	}, nil
}

func nativeRinexSppOptionsV3(options *RINEXSPPOptionsV3) (*native.NativeRinexSPPOptionsV3, error) {
	if options == nil {
		return nil, nil
	}
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	options = rinexSPPOptionsV3Defaults.statePointer(options)
	if options.SatellitesEnabled {
		if err := refuseEmptySelection("RINEXSPPOptionsV3.Satellites", "leave SatellitesEnabled false", options.Satellites); err != nil {
			return nil, err
		}
	}
	if err := refuseEmpty("RINEXSPPOptionsV3.Satellites", options.Satellites); err != nil {
		return nil, err
	}
	base, err := nativeRinexSppOptions(options.Base.RINEXSPPOptions)
	if err != nil {
		return nil, publicError(err)
	}
	entries := make([]native.NativeSignalPolicyEntry, len(options.SignalPolicy))
	for i, entry := range options.SignalPolicy {
		entries[i] = native.NativeSignalPolicyEntry{
			System: uint32(entry.System),
			Codes:  append([]string(nil), entry.Codes...),
		}
	}
	return &native.NativeRinexSPPOptionsV3{
		Base:                       base,
		GalileoIonosphere:          uint32(options.Base.galileoModel()),
		ReplaceDefaultSignalPolicy: options.ReplaceDefaultSignalPolicy,
		SignalPolicy:               entries,
		SatellitesEnabled:          options.SatellitesEnabled,
		Satellites:                 append([]string(nil), options.Satellites...),
	}, nil
}

// SPPInputsFromRINEXObsV3 assembles usable RINEX observation epochs into SPP
// inputs against broadcast ephemerides using RINEXSPPOptionsV3.
func SPPInputsFromRINEXObsV3(obs *RINEXObservation, broadcast *BroadcastEphemeris, options *RINEXSPPOptionsV3) (*RINEXSPPInputs, error) {
	if obs == nil || obs.handle == nil || broadcast == nil || broadcast.handle == nil {
		return nil, ErrClosed
	}
	no, err := nativeRinexSppOptionsV3(options)
	if err != nil {
		return nil, err
	}
	h, err := native.SPPInputsFromRINEXObsV3(obs.handle, broadcast.handle, no)
	if err != nil {
		return nil, publicError(err)
	}
	return &RINEXSPPInputs{handle: h}, nil
}

// SolveSPPFromRINEXObsV3 assembles and solves usable RINEX observation epochs
// against broadcast ephemerides using RINEXSPPOptionsV3.
func SolveSPPFromRINEXObsV3(broadcast *BroadcastEphemeris, obs *RINEXObservation, options *RINEXSPPOptionsV3, withGeodetic bool, policy *SPPSolvePolicy) (*RINEXSPPSolutions, error) {
	return SolveSPPFromRINEXObsV3WithNequickGArithmetic(broadcast, obs, options, withGeodetic, policy, NequickGArithmeticExact)
}

// SolveSPPFromRINEXObsV3WithNequickGArithmetic is SolveSPPFromRINEXObsV3 with
// the NeQuick-G arithmetic given by nequickGArithmetic. The choice applies
// where Base.Ionosphere corrects Galileo satellites with
// GalileoNeQuickG or with the coefficients of the navigation product, which the default
// GalileoBroadcast takes. Otherwise NequickGArithmeticFast is refused. An unknown value
// returns StatusInvalidArgument.
func SolveSPPFromRINEXObsV3WithNequickGArithmetic(broadcast *BroadcastEphemeris, obs *RINEXObservation, options *RINEXSPPOptionsV3, withGeodetic bool, policy *SPPSolvePolicy, nequickGArithmetic NequickGArithmetic) (*RINEXSPPSolutions, error) {
	if broadcast == nil || broadcast.handle == nil || obs == nil || obs.handle == nil {
		return nil, ErrClosed
	}
	no, err := nativeRinexSppOptionsV3(options)
	if err != nil {
		return nil, err
	}
	var np *native.NativeSPPSolvePolicy
	if policy != nil {
		v, err := nativeSolvePolicy(*policy)
		if err != nil {
			return nil, publicError(err)
		}
		np = &v
	}
	h, err := native.SolveSPPFromRINEXObsV3(broadcast.handle, obs.handle, no, withGeodetic, np, uint32(nequickGArithmetic))
	if err != nil {
		return nil, publicError(err)
	}
	return &RINEXSPPSolutions{handle: h}, nil
}

// SPPInputsFromRINEXObsWithSourceV3 assembles usable RINEX observation epochs
// against any ephemeris source described by EphemerisSourceRef using
// RINEXSPPOptionsV3.
func SPPInputsFromRINEXObsWithSourceV3(obs *RINEXObservation, source EphemerisSourceRef, options *RINEXSPPOptionsV3) (*RINEXSPPInputs, error) {
	if obs == nil || obs.handle == nil {
		return nil, ErrClosed
	}
	src, err := nativeEphemerisSourceRef(source)
	if err != nil {
		return nil, err
	}
	no, err := nativeRinexSppOptionsV3(options)
	if err != nil {
		return nil, err
	}
	h, err := native.SPPInputsFromRINEXObsWithSourceV3(obs.handle, src, no)
	if err != nil {
		return nil, publicError(err)
	}
	return &RINEXSPPInputs{handle: h}, nil
}

// SolveSPPFromRINEXObsWithSourceV3 assembles and solves usable RINEX
// observation epochs against any ephemeris source described by
// EphemerisSourceRef using RINEXSPPOptionsV3.
func SolveSPPFromRINEXObsWithSourceV3(source EphemerisSourceRef, obs *RINEXObservation, options *RINEXSPPOptionsV3, withGeodetic bool, policy *SPPSolvePolicy) (*RINEXSPPSolutions, error) {
	return SolveSPPFromRINEXObsWithSourceV3WithNequickGArithmetic(source, obs, options, withGeodetic, policy, NequickGArithmeticExact)
}

// SolveSPPFromRINEXObsWithSourceV3WithNequickGArithmetic is
// SolveSPPFromRINEXObsWithSourceV3 with the NeQuick-G arithmetic given by
// nequickGArithmetic. The choice applies
// where Base.Ionosphere corrects Galileo satellites with
// GalileoNeQuickG or with the coefficients of the navigation product, which the default
// GalileoBroadcast takes. Otherwise NequickGArithmeticFast is refused. An unknown value
// returns StatusInvalidArgument.
func SolveSPPFromRINEXObsWithSourceV3WithNequickGArithmetic(source EphemerisSourceRef, obs *RINEXObservation, options *RINEXSPPOptionsV3, withGeodetic bool, policy *SPPSolvePolicy, nequickGArithmetic NequickGArithmetic) (*RINEXSPPSolutions, error) {
	if obs == nil || obs.handle == nil {
		return nil, ErrClosed
	}
	src, err := nativeEphemerisSourceRef(source)
	if err != nil {
		return nil, err
	}
	no, err := nativeRinexSppOptionsV3(options)
	if err != nil {
		return nil, err
	}
	var np *native.NativeSPPSolvePolicy
	if policy != nil {
		v, err := nativeSolvePolicy(*policy)
		if err != nil {
			return nil, publicError(err)
		}
		np = &v
	}
	h, err := native.SolveSPPFromRINEXObsWithSourceV3(src, obs.handle, no, withGeodetic, np, uint32(nequickGArithmetic))
	if err != nil {
		return nil, publicError(err)
	}
	return &RINEXSPPSolutions{handle: h}, nil
}

// SPPInputsFromRTCMMSMV2 assembles mapped RTCM MSM epochs into SPP inputs
// using RINEXSPPOptionsV3 (exposing signal priorities and satellite filtering).
// Close the returned inputs after use.
func SPPInputsFromRTCMMSMV2(messages *RTCMMessages, broadcast *BroadcastEphemeris, options *RINEXSPPOptionsV3, times []RTCMSPPEpochTime) (*RINEXSPPInputs, error) {
	if messages == nil || messages.handle == nil || broadcast == nil || broadcast.handle == nil {
		return nil, ErrClosed
	}
	no, err := nativeRinexSppOptionsV3(options)
	if err != nil {
		return nil, err
	}
	rows := make([]native.RTCMSPPEpochTime, len(times))
	for i, t := range times {
		seconds, err := CivilToJ2000Seconds(CivilDateTime(t.Epoch))
		if err != nil || seconds != t.TRxJ2000S {
			return nil, &StatusError{
				Code:   StatusInvalidArgument,
				Text:   "invalid RTCM receive time",
				Detail: fmt.Sprintf("epoch mapping %d requires a valid civil label and matching J2000 seconds", i),
			}
		}
		rows[i] = native.RTCMSPPEpochTime{System: uint32(t.System), EpochTime: t.EpochTime, TRxJ2000S: t.TRxJ2000S, Epoch: nativeEpoch(t.Epoch)}
	}
	h, err := native.SPPInputsFromRTCMMSMV2(messages.handle, broadcast.handle, no, rows)
	if err != nil {
		return nil, publicError(err)
	}
	return &RINEXSPPInputs{handle: h}, nil
}
