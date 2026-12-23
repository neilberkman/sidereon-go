package sidereon

import "sidereon.dev/go/v4/internal/native"

// BroadcastSelectionPolicy selects how a BroadcastEphemeris ranks candidate records at a query epoch.
type BroadcastSelectionPolicy uint32

const (
	// BroadcastSelectionRTKLIBNearestReference selects the default RTKLIB nearest-toe ranking.
	BroadcastSelectionRTKLIBNearestReference BroadcastSelectionPolicy = BroadcastSelectionPolicy(native.BroadcastSelectionPolicyRTKLIBNearestReferenceValue)
	// BroadcastSelectionLatestUsable skips unusable records and prefers the latest known transmission time at or before the epoch.
	BroadcastSelectionLatestUsable BroadcastSelectionPolicy = BroadcastSelectionPolicy(native.BroadcastSelectionPolicyLatestUsableValue)
)

// BeiDouSPPSignal selects one BeiDou carrier signal for code-delay and ionosphere-free SPP evaluation.
type BeiDouSPPSignal uint32

const (
	// BeiDouSPPSignalB1I selects the BeiDou B1I signal.
	BeiDouSPPSignalB1I BeiDouSPPSignal = BeiDouSPPSignal(native.BeiDouSPPSignalB1IValue)
	// BeiDouSPPSignalB2I selects the BeiDou B2I signal.
	BeiDouSPPSignalB2I BeiDouSPPSignal = BeiDouSPPSignal(native.BeiDouSPPSignalB2IValue)
	// BeiDouSPPSignalB3I selects the BeiDou B3I signal.
	BeiDouSPPSignalB3I BeiDouSPPSignal = BeiDouSPPSignal(native.BeiDouSPPSignalB3IValue)
	// BeiDouSPPSignalB1C selects the BeiDou B1C signal.
	BeiDouSPPSignalB1C BeiDouSPPSignal = BeiDouSPPSignal(native.BeiDouSPPSignalB1CValue)
)

// BroadcastOptions configures record selection policy and dual-frequency BeiDou carriers on a BroadcastEphemeris.
type BroadcastOptions struct {
	// SelectionPolicy selects RTKLIB nearest-reference or latest-usable record ranking.
	SelectionPolicy BroadcastSelectionPolicy
	// BeiDouFirst selects the primary BeiDou carrier signal.
	BeiDouFirst BeiDouSPPSignal
	// BeiDouSecond selects the secondary BeiDou carrier signal for ionosphere-free combinations.
	BeiDouSecond BeiDouSPPSignal
}

// DefaultBroadcastOptions returns the engine default BroadcastOptions.
func DefaultBroadcastOptions() (BroadcastOptions, error) {
	v, err := native.DefaultBroadcastOptions()
	if err != nil {
		return BroadcastOptions{}, publicError(err)
	}
	return BroadcastOptions{
		SelectionPolicy: BroadcastSelectionPolicy(v.SelectionPolicy),
		BeiDouFirst:     BeiDouSPPSignal(v.BeiDouFirst),
		BeiDouSecond:    BeiDouSPPSignal(v.BeiDouSecond),
	}, nil
}

// SetOptions applies a record selection policy and BeiDou carrier pair to this broadcast store.
// Existing source handles sharing the prior store retain their original configuration.
func (b *BroadcastEphemeris) SetOptions(options BroadcastOptions) error {
	options = broadcastOptionsDefaults.complete(options)
	if b == nil || b.handle == nil {
		return ErrClosed
	}
	return publicError(b.handle.SetOptions(native.BroadcastOptions{
		SelectionPolicy: uint32(options.SelectionPolicy),
		BeiDouFirst:     uint32(options.BeiDouFirst),
		BeiDouSecond:    uint32(options.BeiDouSecond),
	}))
}

// BeiDouGroupDelay holds single-carrier code delays, carrier frequencies, and optional ionosphere-free delay in metres.
type BeiDouGroupDelay struct {
	// FirstDelayM is the broadcast code group delay for the first selected signal in metres.
	FirstDelayM float64
	// SecondDelayM is the broadcast code group delay for the second selected signal in metres.
	SecondDelayM float64
	// FirstFrequencyHz is the nominal carrier frequency of the first signal in hertz.
	FirstFrequencyHz float64
	// SecondFrequencyHz is the nominal carrier frequency of the second signal in hertz.
	SecondFrequencyHz float64
	// HasIonosphereFreeDelay reports whether IonosphereFreeDelayM is defined for the pair.
	HasIonosphereFreeDelay bool
	// IonosphereFreeDelayM is the combined ionosphere-free group delay in metres when HasIonosphereFreeDelay is true.
	IonosphereFreeDelayM float64
}

// BroadcastBeiDouGroupDelays evaluates BeiDou single-frequency and ionosphere-free code group delays in metres.
func BroadcastBeiDouGroupDelays(delays BroadcastGroupDelays, first, second BeiDouSPPSignal) (BeiDouGroupDelay, error) {
	v, err := native.BroadcastBeiDouGroupDelays(native.NativeBroadcastGroupDelays{
		HasGPSTGD:          delays.HasGPSTGD,
		GPSTGD:             delays.GPSTGD,
		HasGalileoBGDE5AE1: delays.HasGalileoBGDE5AE1,
		GalileoBGDE5AE1:    delays.GalileoBGDE5AE1,
		HasGalileoBGDE5BE1: delays.HasGalileoBGDE5BE1,
		GalileoBGDE5BE1:    delays.GalileoBGDE5BE1,
		HasBeiDouTGD1:      delays.HasBeiDouTGD1,
		BeiDouTGD1:         delays.BeiDouTGD1,
		HasBeiDouTGD2:      delays.HasBeiDouTGD2,
		BeiDouTGD2:         delays.BeiDouTGD2,
		HasCNAVISCL1CA:     delays.HasCNAVISCL1CA,
		CNAVISCL1CA:        delays.CNAVISCL1CA,
		HasCNAVISCL2C:      delays.HasCNAVISCL2C,
		CNAVISCL2C:         delays.CNAVISCL2C,
		HasCNAVISCL5I5:     delays.HasCNAVISCL5I5,
		CNAVISCL5I5:        delays.CNAVISCL5I5,
		HasCNAVISCL5Q5:     delays.HasCNAVISCL5Q5,
		CNAVISCL5Q5:        delays.CNAVISCL5Q5,
		HasCNAVISCL1CD:     delays.HasCNAVISCL1CD,
		CNAVISCL1CD:        delays.CNAVISCL1CD,
		HasCNAVISCL1CP:     delays.HasCNAVISCL1CP,
		CNAVISCL1CP:        delays.CNAVISCL1CP,
	}, uint32(first), uint32(second))
	return BeiDouGroupDelay{
		FirstDelayM:            v.FirstDelayM,
		SecondDelayM:           v.SecondDelayM,
		FirstFrequencyHz:       v.FirstFrequencyHz,
		SecondFrequencyHz:      v.SecondFrequencyHz,
		HasIonosphereFreeDelay: v.HasIonosphereFreeDelay,
		IonosphereFreeDelayM:   v.IonosphereFreeDelayM,
	}, publicError(err)
}

// BeiDouIonosphereFreeCodeAt combines and bias-corrects two raw BeiDou pseudorange observations in metres
// using the navigation record selected at the split GPST receiveEpoch.
func (b *BroadcastEphemeris) BeiDouIonosphereFreeCodeAt(satellite string, receiveEpoch RTKLIBEpoch, firstM, secondM float64) (float64, error) {
	if b == nil || b.handle == nil {
		return 0, ErrClosed
	}
	v, err := b.handle.BeiDouIonosphereFreeCodeAt(satellite, receiveEpoch.WholeJ2000S, receiveEpoch.FractionS, firstM, secondM)
	return v, publicError(err)
}

// BroadcastTransmissionRecordKind identifies the RINEX navigation record family for BroadcastTransmissionTime.
type BroadcastTransmissionRecordKind uint32

const (
	// BroadcastTransmissionKeplerian identifies a Keplerian broadcast ephemeris record.
	BroadcastTransmissionKeplerian BroadcastTransmissionRecordKind = BroadcastTransmissionRecordKind(native.BroadcastTransmissionKindKeplerianValue)
	// BroadcastTransmissionGLONASS identifies a GLONASS navigation record.
	BroadcastTransmissionGLONASS BroadcastTransmissionRecordKind = BroadcastTransmissionRecordKind(native.BroadcastTransmissionKindGLONASSValue)
	// BroadcastTransmissionSBAS identifies an SBAS navigation record.
	BroadcastTransmissionSBAS BroadcastTransmissionRecordKind = BroadcastTransmissionRecordKind(native.BroadcastTransmissionKindSBASValue)
	// BroadcastTransmissionSystemTimeOffset identifies a RINEX 4 system time offset frame.
	BroadcastTransmissionSystemTimeOffset BroadcastTransmissionRecordKind = BroadcastTransmissionRecordKind(native.BroadcastTransmissionKindSystemTimeOffsetValue)
	// BroadcastTransmissionEarthOrientation identifies a RINEX 4 Earth orientation frame.
	BroadcastTransmissionEarthOrientation BroadcastTransmissionRecordKind = BroadcastTransmissionRecordKind(native.BroadcastTransmissionKindEarthOrientationValue)
)

// BroadcastTransmissionTime holds independent stated and usable transmission times for one navigation record.
type BroadcastTransmissionTime struct {
	// Satellite is the satellite identifier token.
	Satellite string
	// RecordKind identifies whether the record is Keplerian, GLONASS, SBAS, system time offset, or Earth orientation.
	RecordKind BroadcastTransmissionRecordKind
	// RecordIndex is the zero-based index within the store's record kind or the RINEX 4 file body entries.
	RecordIndex uint64
	// HasStated reports whether a stated transmission time was present in the record.
	HasStated bool
	// HasKnown reports whether the stated time is usable (false for the RINEX .9999E+09 unknown sentinel).
	HasKnown bool
	// StatedS is the stated transmission or message frame time in seconds when HasStated is true.
	StatedS float64
	// KnownS is the usable transmission or message frame time in seconds when HasKnown is true.
	KnownS float64
}

func publicBroadcastTransmissionTimes(rows []native.BroadcastTransmissionTime) []BroadcastTransmissionTime {
	out := make([]BroadcastTransmissionTime, len(rows))
	for i, r := range rows {
		out[i] = BroadcastTransmissionTime{
			Satellite:   r.Satellite,
			RecordKind:  BroadcastTransmissionRecordKind(r.RecordKind),
			RecordIndex: r.RecordIndex,
			HasStated:   r.HasStated,
			HasKnown:    r.HasKnown,
			StatedS:     r.StatedS,
			KnownS:      r.KnownS,
		}
	}
	return out
}

// TransmissionTimes returns stated and known transmission times in store order within each record kind.
func (b *BroadcastEphemeris) TransmissionTimes() ([]BroadcastTransmissionTime, error) {
	if b == nil || b.handle == nil {
		return nil, ErrClosed
	}
	rows, err := b.handle.TransmissionTimes()
	if err != nil {
		return nil, publicError(err)
	}
	return publicBroadcastTransmissionTimes(rows), nil
}

// RINEXNavFrameTransmissionTimes parses RINEX 4 navigation bytes and returns transmission times
// of system time offset and Earth orientation frames in original file order.
func RINEXNavFrameTransmissionTimes(data []byte) ([]BroadcastTransmissionTime, error) {
	rows, err := native.RINEXNavFrameTransmissionTimes(data)
	if err != nil {
		return nil, publicError(err)
	}
	return publicBroadcastTransmissionTimes(rows), nil
}

// DopplerEarthRotation selects the Earth-rotation range-rate convention for Doppler velocity solves.
type DopplerEarthRotation uint32

const (
	// DopplerEarthRotationRTKLIBResdop selects the default RTKLIB resdop convention.
	DopplerEarthRotationRTKLIBResdop DopplerEarthRotation = DopplerEarthRotation(native.DopplerEarthRotationRTKLIBResdopValue)
	// DopplerEarthRotationRangeDerivative selects the first-order time derivative of the geodist Earth-rotation correction.
	DopplerEarthRotationRangeDerivative DopplerEarthRotation = DopplerEarthRotation(native.DopplerEarthRotationRangeDerivativeValue)
)

// DopplerVelocityOptions configures the Earth-rotation convention for V2 Doppler velocity solves.
type DopplerVelocityOptions struct {
	// EarthRotation selects the Earth-rotation rate model.
	EarthRotation DopplerEarthRotation
}

// SPPPlacementPseudorange associates one satellite identifier with its raw placement pseudorange in metres.
type SPPPlacementPseudorange struct {
	// Satellite identifies the GNSS satellite (for example "C06" or "G03").
	Satellite string
	// PseudorangeM is the raw pseudorange in metres used for satellite transmission-epoch placement.
	PseudorangeM float64
}

// SPPPlacementOptions supplies separate raw placement pseudoranges and BeiDou bias-correction state.
type SPPPlacementOptions struct {
	// Pseudoranges supplies raw placement pseudoranges; duplicate satellite entries are refused.
	Pseudoranges []SPPPlacementPseudorange
	// BeiDouIFBiasCorrected indicates that fitted BeiDou ionosphere-free codes already include broadcast group-delay corrections.
	BeiDouIFBiasCorrected bool
	// HasBeiDouIFBiasCorrected reports that BeiDouIFBiasCorrected is stated, also when it is false.
	// Otherwise the engine's default applies unless it is true.
	HasBeiDouIFBiasCorrected bool
}

// SolveSPPWithPlacementPseudoranges solves SPP using placement.Pseudoranges for transmit-epoch placement
// and input observations for fitting.
func SolveSPPWithPlacementPseudoranges(source EphemerisSourceRef, input SPPInputsV3, placement SPPPlacementOptions) (*SPPSolutionHandle, error) {
	return SolveSPPWithPlacementPseudorangesWithNequickGArithmetic(source, input, placement, NequickGArithmeticExact)
}

// SolveSPPWithPlacementPseudorangesWithNequickGArithmetic is
// SolveSPPWithPlacementPseudoranges with the NeQuick-G arithmetic given by
// nequickGArithmetic. The choice applies where the solve evaluates NeQuick-G:
// with GalileoNeQuickEnabled and Base.Base.Ionosphere set and SBASIono nil.
// Without Ionosphere NequickGArithmeticFast is refused; otherwise both values
// give the same result. An unknown value returns StatusInvalidArgument.
func SolveSPPWithPlacementPseudorangesWithNequickGArithmetic(source EphemerisSourceRef, input SPPInputsV3, placement SPPPlacementOptions, nequickGArithmetic NequickGArithmetic) (*SPPSolutionHandle, error) {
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
	placement = sppPlacementOptionsDefaults.complete(placement)
	nRows := make([]native.SPPPlacementPseudorange, len(placement.Pseudoranges))
	for i, row := range placement.Pseudoranges {
		nRows[i] = native.SPPPlacementPseudorange{Satellite: row.Satellite, PseudorangeM: row.PseudorangeM}
	}
	h, err := native.SolveSPPWithPlacementPseudoranges(src, ni, native.SPPPlacementOptions{
		Pseudoranges:          nRows,
		BeiDouIFBiasCorrected: placement.BeiDouIFBiasCorrected,
	}, uint32(nequickGArithmetic))
	if err != nil {
		return nil, publicError(err)
	}
	return &SPPSolutionHandle{handle: h}, nil
}

func publicSPPDopplerSolution(v native.NativeSppDopplerResult) SPPDopplerSolution {
	out := SPPDopplerSolution{
		Receiver:          publicSPPSolution(v.Receiver),
		HasVelocity:       v.HasVelocity,
		VelocityErrorKind: SPPDopplerVelocityErrorKind(v.VelocityErrorKind),
		VelocityError:     publicEngineError(v.VelocityError),
	}
	if v.Velocity != nil {
		out.Velocity = &SPPDopplerVelocitySolution{
			VelocityMPerS:      v.Velocity.VelocityMPerS,
			ClockDriftSPerS:    v.Velocity.ClockDriftSPerS,
			SpeedMPerS:         v.Velocity.SpeedMPerS,
			StateCovariance:    v.Velocity.StateCovariance,
			UsedSatelliteCount: v.Velocity.UsedSatelliteCount,
			UsedSatelliteIDs:   append([]string(nil), v.Velocity.UsedSatelliteIDs...),
			ResidualsMPerS:     append([]float64(nil), v.Velocity.ResidualsMPerS...),
		}
	}
	return out
}

func nativeDopplerVelocityOptions(options *DopplerVelocityOptions) *native.DopplerVelocityOptions {
	if options == nil {
		return nil
	}
	return &native.DopplerVelocityOptions{EarthRotation: nativeDopplerEarthRotation(options.EarthRotation)}
}

// SolveSPPWithDopplerVelocityV2 solves SPP and Doppler velocity against an SP3 product with an explicit Earth-rotation convention.
// Passing nil options selects RTKLIB resdop. input.Models and
// the limits and coarse search of input.Policy apply to the position as in
// SolveSPPWithDopplerVelocity.
func SolveSPPWithDopplerVelocityV2(sp3 *SP3, input SPPInputsV2, rows []SPPDopplerObservation, options *DopplerVelocityOptions) (SPPDopplerSolution, error) {
	if sp3 == nil || sp3.handle == nil {
		return SPPDopplerSolution{}, ErrClosed
	}
	values := make([]native.NativeSppDopplerObservation, len(rows))
	for i, x := range rows {
		values[i] = native.NativeSppDopplerObservation{
			SatelliteID:           x.SatelliteID,
			DopplerHz:             x.DopplerHz,
			CarrierHz:             x.CarrierHz,
			SatelliteClockDriftSS: x.SatelliteClockDriftSPerS,
		}
	}
	ninput, err := nativeSppV2(input)
	if err != nil {
		return SPPDopplerSolution{}, publicError(err)
	}
	var v native.NativeSppDopplerResult
	if hasModels(ninput) {
		v, err = native.SolveSPPWithDopplerV3(sp3.handle, nativeSppV3FromV2(ninput), values, nativeDopplerVelocityOptions(options), native.NequickGArithmeticExact)
	} else {
		v, err = native.SolveSPPWithDopplerV2(sp3.handle, ninput, values, nativeDopplerVelocityOptions(options))
	}
	if err != nil {
		return SPPDopplerSolution{}, publicError(err)
	}
	return publicSPPDopplerSolution(v), nil
}

// SolveBroadcastWithDopplerVelocityV2 solves SPP and Doppler velocity against a broadcast ephemeris with an explicit Earth-rotation convention.
// Passing nil options selects RTKLIB resdop. input.Models and
// the limits and coarse search of input.Policy apply to the position as in
// SolveSPPWithDopplerVelocity.
func SolveBroadcastWithDopplerVelocityV2(broadcast *BroadcastEphemeris, input SPPInputsV2, rows []SPPDopplerObservation, options *DopplerVelocityOptions) (SPPDopplerSolution, error) {
	if broadcast == nil || broadcast.handle == nil {
		return SPPDopplerSolution{}, ErrClosed
	}
	values := make([]native.NativeSppDopplerObservation, len(rows))
	for i, x := range rows {
		values[i] = native.NativeSppDopplerObservation{
			SatelliteID:           x.SatelliteID,
			DopplerHz:             x.DopplerHz,
			CarrierHz:             x.CarrierHz,
			SatelliteClockDriftSS: x.SatelliteClockDriftSPerS,
		}
	}
	ninput, err := nativeSppV2(input)
	if err != nil {
		return SPPDopplerSolution{}, publicError(err)
	}
	var v native.NativeSppDopplerResult
	if hasModels(ninput) {
		v, err = native.SolveBroadcastWithDopplerV3(broadcast.handle, nativeSppV3FromV2(ninput), values, nativeDopplerVelocityOptions(options), native.NequickGArithmeticExact)
	} else {
		v, err = native.SolveBroadcastWithDopplerV2(broadcast.handle, ninput, values, nativeDopplerVelocityOptions(options))
	}
	if err != nil {
		return SPPDopplerSolution{}, publicError(err)
	}
	return publicSPPDopplerSolution(v), nil
}

// SBASIonoVarianceModel selects how SBASIonoGrid evaluates slant ionospheric delay variance.
type SBASIonoVarianceModel uint32

const (
	// SBASIonoVarianceRTKLIBAgeScaled selects RTKLIB's age-scaled GIVE variance model.
	SBASIonoVarianceRTKLIBAgeScaled SBASIonoVarianceModel = SBASIonoVarianceModel(native.SBASIonoVarianceModelRTKLIBAgeScaledValue)
	// SBASIonoVarianceDO229 selects RTCA DO-229D Appendix A slant variance without RTKLIB's age-scaling factor.
	SBASIonoVarianceDO229 SBASIonoVarianceModel = SBASIonoVarianceModel(native.SBASIonoVarianceModelDO229Value)
)

// SetVarianceModel selects the variance model used when this SBAS ionospheric grid is passed to SPP.
func (g *SBASIonoGrid) SetVarianceModel(model SBASIonoVarianceModel) error {
	if g == nil || g.handle == nil {
		return ErrClosed
	}
	return publicError(g.handle.SetVarianceModel(nativeSBASIonoVarianceModel(model)))
}

// SlantVarianceM2WithModel evaluates the SBAS slant ionospheric delay variance in square metres
// using the selected variance model. The boolean is false when a covering grid point has no GIVE
// variance under SBASIonoVarianceDO229 (under SBASIonoVarianceRTKLIBAgeScaled such a point contributes
// zero), where SlantDelayM gives no delay for another reason than its size, for an epoch that is not
// finite, and where the variance is beyond the range of binary64.
func (g *SBASIonoGrid) SlantVarianceM2WithModel(receiver Geodetic, elevationRad, azimuthRad, frequencyHz, tJ2000S float64, model SBASIonoVarianceModel) (float64, bool, error) {
	if g == nil || g.handle == nil {
		return 0, false, ErrClosed
	}
	v, ok, err := g.handle.SlantVarianceM2WithModel(native.Geodetic{
		LatitudeRad:  receiver.LatitudeRad,
		LongitudeRad: receiver.LongitudeRad,
		HeightM:      receiver.HeightM,
	}, elevationRad, azimuthRad, frequencyHz, tJ2000S, nativeSBASIonoVarianceModel(model))
	return v, ok, publicError(err)
}
