package sidereon

import "sidereon.dev/go/v4/internal/native"

// EphemerisSourceKind identifies which ephemeris source handle an
// EphemerisSourceRef borrows.
type EphemerisSourceKind uint32

const (
	// EphemerisSourceSP3 selects a parsed SP3 precise ephemeris.
	EphemerisSourceSP3 EphemerisSourceKind = EphemerisSourceKind(native.EphemerisSourceKindSP3Value)
	// EphemerisSourceBroadcast selects a broadcast navigation ephemeris.
	EphemerisSourceBroadcast EphemerisSourceKind = EphemerisSourceKind(native.EphemerisSourceKindBroadcastValue)
	// EphemerisSourcePreciseInterpolant selects a cached precise-ephemeris interpolant.
	EphemerisSourcePreciseInterpolant EphemerisSourceKind = EphemerisSourceKind(native.EphemerisSourceKindPreciseInterpolantValue)
	// EphemerisSourcePreciseArtifact selects a memory-mapped precise-ephemeris artifact.
	EphemerisSourcePreciseArtifact EphemerisSourceKind = EphemerisSourceKind(native.EphemerisSourceKindPreciseArtifactValue)
	// EphemerisSourceSBASCorrected selects an SBAS-corrected broadcast ephemeris.
	EphemerisSourceSBASCorrected EphemerisSourceKind = EphemerisSourceKind(native.EphemerisSourceKindSBASCorrectedValue)
	// EphemerisSourceSSRCorrected selects an SSR-corrected broadcast ephemeris.
	EphemerisSourceSSRCorrected EphemerisSourceKind = EphemerisSourceKind(native.EphemerisSourceKindSSRCorrectedValue)
	// EphemerisSourceFunctions selects a function of the caller.
	EphemerisSourceFunctions EphemerisSourceKind = EphemerisSourceKind(native.EphemerisSourceKindFunctionsValue)
)

// EphemerisSourceRef describes a borrowed ephemeris source handle and any
// source-specific correction parameters. Referenced handles must remain open
// for the duration of any call that accepts this descriptor.
type EphemerisSourceRef struct {
	// Kind selects which source handle fields are active.
	Kind EphemerisSourceKind
	// SP3 is the live SP3 handle when Kind is EphemerisSourceSP3.
	SP3 *SP3
	// Broadcast is the live broadcast handle when Kind is Broadcast, SBASCorrected, or SSRCorrected.
	Broadcast *BroadcastEphemeris
	// PreciseInterpolant is the live interpolant handle when Kind is EphemerisSourcePreciseInterpolant.
	PreciseInterpolant *PreciseEphemerisInterpolant
	// PreciseArtifact is the live artifact handle when Kind is EphemerisSourcePreciseArtifact.
	PreciseArtifact *PreciseInterpolantArtifact
	// SBASStore is the live SBAS correction store when Kind is EphemerisSourceSBASCorrected.
	SBASStore *SBASCorrectionStore
	// SBASGeoSatellite is the geostationary SBAS satellite token when Kind is EphemerisSourceSBASCorrected.
	SBASGeoSatellite string
	// SBASMode selects mixed or SBAS-only augmentation when Kind is EphemerisSourceSBASCorrected.
	SBASMode SBASSolveMode
	// SSRStore is the live SSR correction store when Kind is EphemerisSourceSSRCorrected.
	SSRStore *SSRCorrectionStore
	// SSRStalenessS is the largest age of an SSR correction in seconds when Kind is
	// EphemerisSourceSSRCorrected. A zero without HasSSRStaleness takes the one of
	// SSRStore, see SSRCorrectionStore.StalenessS.
	SSRStalenessS float64
	// HasSSRStaleness states SSRStalenessS when it is zero.
	HasSSRStaleness bool
	// SSRMissingAction controls missing SSR correction handling when Kind is EphemerisSourceSSRCorrected.
	SSRMissingAction SSRMissingCorrectionAction
	// SSRAllowRegionalProvider enables regional SSR fallback when Kind is EphemerisSourceSSRCorrected.
	SSRAllowRegionalProvider bool
	// SSRRegionalProviderID identifies the fallback regional SSR provider.
	SSRRegionalProviderID uint16
	// SSRSizePolicy selects strict or lenient SSR correction magnitude checks.
	SSRSizePolicy SSRCorrectionSizePolicy
	// SSRRegionalProviders are providers whose corrections in a regional reference frame
	// are used, besides SSRRegionalProviderID. Nil states none, and an empty list is
	// refused.
	SSRRegionalProviders []uint16
	// SSRSatelliteAntennas are the antennas for corrections that refer to the centre of
	// mass, to go from it to the phase centre. They go together with
	// SSRSatelliteAttitude; one without the other is refused.
	SSRSatelliteAntennas *ANTEX
	// SSRSatelliteAttitude is the attitude of the satellites for the same corrections.
	SSRSatelliteAttitude SSRSatelliteAttitude
	// SSRPermissiveUT1 lets the direction of the Sun for the attitude use the long-term
	// UT1 at an instant outside the UT1 table. Without it such an instant is refused.
	SSRPermissiveUT1 bool
	// SSRUT1Departure receives the side of the UT1 table on which a call first used the
	// long-term UT1. A call that used none leaves it as it is, so set it to
	// UT1NotDegraded before. Calls that run at the same time need one each.
	SSRUT1Departure *UT1DegradeReason
	// RINEXBroadcastContext optionally supplies broadcast ionosphere and GLONASS channel metadata for RINEX SPP assembly.
	RINEXBroadcastContext *BroadcastEphemeris
	// Functions holds the function of the caller when Kind is EphemerisSourceFunctions.
	Functions *EphemerisFunctions
	// Ionosphere holds broadcast ionosphere coefficients for the position solves over the
	// source. They take the place of all sets of its navigation product, at every epoch;
	// coefficients in the inputs of a solve come first. Nil keeps those of the product.
	Ionosphere *BroadcastIonosphere
}

// EphemerisSourceFromSP3 returns an EphemerisSourceRef borrowing an SP3 handle.
func EphemerisSourceFromSP3(sp3 *SP3) EphemerisSourceRef {
	return EphemerisSourceRef{Kind: EphemerisSourceSP3, SP3: sp3}
}

// EphemerisSourceFromBroadcast returns an EphemerisSourceRef borrowing a broadcast ephemeris.
func EphemerisSourceFromBroadcast(broadcast *BroadcastEphemeris) EphemerisSourceRef {
	return EphemerisSourceRef{Kind: EphemerisSourceBroadcast, Broadcast: broadcast}
}

// EphemerisSourceFromPreciseInterpolant returns an EphemerisSourceRef borrowing a precise interpolant.
func EphemerisSourceFromPreciseInterpolant(interpolant *PreciseEphemerisInterpolant) EphemerisSourceRef {
	return EphemerisSourceRef{Kind: EphemerisSourcePreciseInterpolant, PreciseInterpolant: interpolant}
}

// EphemerisSourceFromPreciseArtifact returns an EphemerisSourceRef borrowing a mapped precise artifact.
func EphemerisSourceFromPreciseArtifact(artifact *PreciseInterpolantArtifact) EphemerisSourceRef {
	return EphemerisSourceRef{Kind: EphemerisSourcePreciseArtifact, PreciseArtifact: artifact}
}

// EphemerisSourceFromSBAS returns an EphemerisSourceRef borrowing an SBAS-corrected broadcast ephemeris.
// A position solve over it corrects the ionosphere with the grid of the GEO too, see
// SPPInputsV3.SBASIono. The epochs of SolveSPPFromRINEXObs and of RTCM messages take the
// grid before the coefficients of the navigation product. SolveRTKLIB does not take it.
func EphemerisSourceFromSBAS(broadcast *BroadcastEphemeris, store *SBASCorrectionStore, geoSatellite string, mode SBASSolveMode) EphemerisSourceRef {
	return EphemerisSourceRef{
		Kind:             EphemerisSourceSBASCorrected,
		Broadcast:        broadcast,
		SBASStore:        store,
		SBASGeoSatellite: geoSatellite,
		SBASMode:         mode,
	}
}

// EphemerisSourceFromSSR returns an EphemerisSourceRef borrowing an SSR-corrected broadcast ephemeris.
func EphemerisSourceFromSSR(broadcast *BroadcastEphemeris, store *SSRCorrectionStore, stalenessS float64, missing SSRMissingCorrectionAction, allowRegionalProvider bool, regionalProviderID uint16, sizePolicy SSRCorrectionSizePolicy) EphemerisSourceRef {
	return EphemerisSourceRef{
		Kind:                     EphemerisSourceSSRCorrected,
		Broadcast:                broadcast,
		SSRStore:                 store,
		SSRStalenessS:            stalenessS,
		HasSSRStaleness:          true,
		SSRMissingAction:         missing,
		SSRAllowRegionalProvider: allowRegionalProvider,
		SSRRegionalProviderID:    regionalProviderID,
		SSRSizePolicy:            sizePolicy,
	}
}

// WithRINEXBroadcastContext returns a copy of the descriptor with an attached
// broadcast navigation context (or nil to clear it) for RINEX SPP assembly.
func (r EphemerisSourceRef) WithRINEXBroadcastContext(broadcast *BroadcastEphemeris) EphemerisSourceRef {
	r.RINEXBroadcastContext = broadcast
	return r
}

func nativeEphemerisSourceRef(src EphemerisSourceRef) (native.EphemerisSourceRef, error) {
	if err := checkModes(anyUse, src); err != nil {
		return native.EphemerisSourceRef{}, err
	}
	out := native.EphemerisSourceRef{
		Kind:                     uint32(src.Kind),
		SBASGeoSat:               src.SBASGeoSatellite,
		SBASMode:                 uint32(src.SBASMode),
		SSRStalenessS:            src.SSRStalenessS,
		HasSSRStaleness:          src.HasSSRStaleness || src.SSRStalenessS != 0,
		SSRMissingAction:         uint32(src.SSRMissingAction),
		SSRAllowRegionalProvider: src.SSRAllowRegionalProvider,
		SSRRegionalProviderID:    src.SSRRegionalProviderID,
		SSRSizePolicy:            uint32(src.SSRSizePolicy),
	}
	switch src.Kind {
	case EphemerisSourceSP3:
		if src.SP3 == nil || src.SP3.handle == nil {
			return native.EphemerisSourceRef{}, ErrClosed
		}
		out.SP3 = src.SP3.handle
	case EphemerisSourceBroadcast:
		if src.Broadcast == nil || src.Broadcast.handle == nil {
			return native.EphemerisSourceRef{}, ErrClosed
		}
		out.Broadcast = src.Broadcast.handle
	case EphemerisSourcePreciseInterpolant:
		if src.PreciseInterpolant == nil || src.PreciseInterpolant.handle == nil {
			return native.EphemerisSourceRef{}, ErrClosed
		}
		out.PreciseInterpolant = src.PreciseInterpolant.handle
	case EphemerisSourcePreciseArtifact:
		if src.PreciseArtifact == nil || src.PreciseArtifact.handle == nil {
			return native.EphemerisSourceRef{}, ErrClosed
		}
		out.PreciseArtifact = src.PreciseArtifact.handle
	case EphemerisSourceSBASCorrected:
		if src.Broadcast == nil || src.Broadcast.handle == nil || src.SBASStore == nil || src.SBASStore.handle == nil {
			return native.EphemerisSourceRef{}, ErrClosed
		}
		if err := validateSBASSolveMode(src.SBASMode); err != nil {
			return native.EphemerisSourceRef{}, err
		}
		out.Broadcast = src.Broadcast.handle
		out.SBASStore = src.SBASStore.handle
	case EphemerisSourceSSRCorrected:
		if src.Broadcast == nil || src.Broadcast.handle == nil || src.SSRStore == nil || src.SSRStore.handle == nil {
			return native.EphemerisSourceRef{}, ErrClosed
		}
		if err := validateSSRMissingAction(src.SSRMissingAction); err != nil {
			return native.EphemerisSourceRef{}, err
		}
		if src.SSRSizePolicy != SSRCorrectionSizeStrict && src.SSRSizePolicy != SSRCorrectionSizeLenient {
			return native.EphemerisSourceRef{}, invalidArgument("invalid SSR correction size policy")
		}
		out.Broadcast = src.Broadcast.handle
		out.SSRStore = src.SSRStore.handle
		options, err := nativeSSRSourceOptions(src)
		if err != nil {
			return native.EphemerisSourceRef{}, err
		}
		out.SSROptions = options
	case EphemerisSourceFunctions:
		if src.Functions == nil {
			return native.EphemerisSourceRef{}, ErrClosed
		}
		functions, err := nativeEphemerisFunctions(src.Functions)
		if err != nil {
			return native.EphemerisSourceRef{}, err
		}
		out.Functions = functions
	default:
		return native.EphemerisSourceRef{}, invalidArgument("invalid ephemeris source kind")
	}
	out.Ionosphere = nativeBroadcastIonosphere(src.Ionosphere)
	if src.RINEXBroadcastContext != nil {
		if src.RINEXBroadcastContext.handle == nil {
			return native.EphemerisSourceRef{}, ErrClosed
		}
		out.RINEXBroadcastContext = src.RINEXBroadcastContext.handle
	}
	return out, nil
}

// EphemerisPositionOptionalClock carries a satellite's ECEF position in metres
// and optional clock offset in seconds.
type EphemerisPositionOptionalClock struct {
	// HasState reports whether the source returned a position at the requested epoch.
	HasState bool
	// PositionECEFM holds the satellite ECEF position [x, y, z] in metres when HasState is true.
	PositionECEFM [3]float64
	// HasClock reports whether ClockS is present at the requested epoch.
	HasClock bool
	// ClockS holds the satellite clock offset in seconds when HasClock is true.
	ClockS float64
	// Degraded reports whether Earth-orientation UT1 coverage degraded during the query.
	Degraded bool
}

func publicEphemerisPositionOptionalClock(v native.EphemerisPositionOptionalClock) EphemerisPositionOptionalClock {
	return EphemerisPositionOptionalClock{
		HasState:      v.HasState,
		PositionECEFM: v.PositionECEFM,
		HasClock:      v.HasClock,
		ClockS:        v.ClockS,
		Degraded:      v.Degraded,
	}
}

// PositionOptionalClockSelectedAtJ2000S evaluates satellite ECEF position and
// optional clock at tJ2000S using selectionJ2000S for record selection.
func (r EphemerisSourceRef) PositionOptionalClockSelectedAtJ2000S(satellite string, tJ2000S, selectionJ2000S float64) (EphemerisPositionOptionalClock, error) {
	src, err := nativeEphemerisSourceRef(r)
	if err != nil {
		return EphemerisPositionOptionalClock{}, err
	}
	v, err := native.EphemerisSourcePositionOptionalClockSelectedAtJ2000S(src, satellite, tJ2000S, selectionJ2000S)
	return publicEphemerisPositionOptionalClock(v), publicError(err)
}

// PositionOptionalClockSelectedAtJ2000S evaluates satellite ECEF position and
// optional clock at tJ2000S from this SP3 product.
func (s *SP3) PositionOptionalClockSelectedAtJ2000S(satellite string, tJ2000S, selectionJ2000S float64) (EphemerisPositionOptionalClock, error) {
	if s == nil || s.handle == nil {
		return EphemerisPositionOptionalClock{}, ErrClosed
	}
	v, err := s.handle.PositionOptionalClockSelectedAtJ2000S(satellite, tJ2000S, selectionJ2000S)
	return publicEphemerisPositionOptionalClock(v), publicError(err)
}

// PositionOptionalClockSelectedAtJ2000S evaluates satellite ECEF position and
// optional clock at tJ2000S from this broadcast ephemeris.
func (b *BroadcastEphemeris) PositionOptionalClockSelectedAtJ2000S(satellite string, tJ2000S, selectionJ2000S float64) (EphemerisPositionOptionalClock, error) {
	if b == nil || b.handle == nil {
		return EphemerisPositionOptionalClock{}, ErrClosed
	}
	v, err := b.handle.PositionOptionalClockSelectedAtJ2000S(satellite, tJ2000S, selectionJ2000S)
	return publicEphemerisPositionOptionalClock(v), publicError(err)
}

// PositionOptionalClockSelectedAtJ2000S evaluates satellite ECEF position and
// optional clock at tJ2000S from this cached precise interpolant.
func (i *PreciseEphemerisInterpolant) PositionOptionalClockSelectedAtJ2000S(satellite string, tJ2000S, selectionJ2000S float64) (EphemerisPositionOptionalClock, error) {
	if i == nil || i.handle == nil {
		return EphemerisPositionOptionalClock{}, ErrClosed
	}
	v, err := i.handle.PositionOptionalClockSelectedAtJ2000S(satellite, tJ2000S, selectionJ2000S)
	return publicEphemerisPositionOptionalClock(v), publicError(err)
}

// PositionOptionalClockSelectedAtJ2000S evaluates satellite ECEF position and
// optional clock at tJ2000S from this memory-mapped precise artifact.
func (a *PreciseInterpolantArtifact) PositionOptionalClockSelectedAtJ2000S(satellite string, tJ2000S, selectionJ2000S float64) (EphemerisPositionOptionalClock, error) {
	if a == nil || a.handle == nil {
		return EphemerisPositionOptionalClock{}, ErrClosed
	}
	v, err := a.handle.PositionOptionalClockSelectedAtJ2000S(satellite, tJ2000S, selectionJ2000S)
	return publicEphemerisPositionOptionalClock(v), publicError(err)
}

// PositionOptionalClockSelectedAtJ2000S evaluates satellite ECEF position and
// optional clock at tJ2000S from this SBAS-corrected broadcast source.
func (s *SBASCorrectionStore) PositionOptionalClockSelectedAtJ2000S(broadcast *BroadcastEphemeris, geo string, mode SBASSolveMode, satellite string, tJ2000S, selectionJ2000S float64) (EphemerisPositionOptionalClock, error) {
	if s == nil || s.handle == nil || broadcast == nil || broadcast.handle == nil {
		return EphemerisPositionOptionalClock{}, ErrClosed
	}
	if err := validateSBASSolveMode(mode); err != nil {
		return EphemerisPositionOptionalClock{}, err
	}
	v, err := s.handle.PositionOptionalClockSelectedAtJ2000S(broadcast.handle, geo, uint32(mode), satellite, tJ2000S, selectionJ2000S)
	return publicEphemerisPositionOptionalClock(v), publicError(err)
}

// PositionOptionalClockSelectedAtJ2000S evaluates satellite ECEF position and
// optional clock at tJ2000S from this SSR-corrected broadcast source.
func (s *SSRCorrectionStore) PositionOptionalClockSelectedAtJ2000S(broadcast *BroadcastEphemeris, satellite string, tJ2000S, selectionJ2000S, stalenessSeconds float64, missing SSRMissingCorrectionAction, allowRegionalProvider bool, regionalProviderID uint16, sizePolicy SSRCorrectionSizePolicy) (EphemerisPositionOptionalClock, error) {
	if s == nil || s.handle == nil || broadcast == nil || broadcast.handle == nil {
		return EphemerisPositionOptionalClock{}, ErrClosed
	}
	if err := validateSSRMissingAction(missing); err != nil {
		return EphemerisPositionOptionalClock{}, err
	}
	if sizePolicy != SSRCorrectionSizeStrict && sizePolicy != SSRCorrectionSizeLenient {
		return EphemerisPositionOptionalClock{}, invalidArgument("invalid SSR correction size policy")
	}
	v, err := s.handle.PositionOptionalClockSelectedAtJ2000S(broadcast.handle, satellite, tJ2000S, selectionJ2000S, stalenessSeconds, uint32(missing), allowRegionalProvider, regionalProviderID, uint32(sizePolicy))
	return publicEphemerisPositionOptionalClock(v), publicError(err)
}

// SBASIGPV2 contains an SBAS ionospheric grid point together with its
// reference epoch T0J2000S in seconds since J2000.
type SBASIGPV2 struct {
	// Base carries grid latitude, longitude, vertical delay, and optional GIVE variance.
	Base SBASIGP
	// T0J2000S is the reference epoch of this grid point in seconds since J2000.
	T0J2000S float64
}

// SBASIonoGrid owns a native SBAS ionospheric grid handle and must not be
// copied after first use.
type SBASIonoGrid struct {
	_      noCopy
	handle *native.SBASIonoGrid
}

// NewSBASIonoGrid constructs an owned SBAS ionospheric grid from IGP entries
// with per-IGP reference epochs and an issue-of-data ionosphere (IODI) byte.
//
// For the interpolation the entries are the points of the IGP mask. A grid made from the
// points of another one does not know that grid's points that are not monitored or "do not
// use", so it can give a delay and a variance where the other gives none. Of several entries
// for one point the first is taken.
func NewSBASIonoGrid(iodi uint8, igps []SBASIGPV2) (*SBASIonoGrid, error) {
	rows := make([]native.NativeSBASIGPV2, len(igps))
	for i, row := range igps {
		row = stated(row)
		rows[i] = native.NativeSBASIGPV2{
			Base: native.NativeSBASIGP{
				LatDeg:          row.Base.LatitudeDeg,
				LonDeg:          row.Base.LongitudeDeg,
				VerticalDelayM:  row.Base.VerticalDelayM,
				HasGIVEVariance: row.Base.HasGIVEVariance,
				GIVEVarianceM2:  row.Base.GIVEVarianceM2,
			},
			T0J2000S: row.T0J2000S,
		}
	}
	h, err := native.NewSBASIonoGrid(iodi, rows)
	if err != nil {
		return nil, publicError(err)
	}
	return &SBASIonoGrid{handle: h}, nil
}

// IonoGrid clones the SBAS ionospheric grid currently assembled for geoSatID
// out of the store as an owned SBASIonoGrid handle.
func (s *SBASCorrectionStore) IonoGrid(geoSatID string) (*SBASIonoGrid, bool, error) {
	if s == nil || s.handle == nil {
		return nil, false, ErrClosed
	}
	h, ok, err := s.handle.IonoGrid(geoSatID)
	if err != nil {
		return nil, false, publicError(err)
	}
	if !ok {
		return nil, false, nil
	}
	return &SBASIonoGrid{handle: h}, true, nil
}

// Close releases the SBAS ionospheric grid handle; repeated calls are safe.
func (g *SBASIonoGrid) Close() error {
	if g == nil || g.handle == nil {
		return nil
	}
	return publicError(g.handle.Close())
}

// IODI returns the issue-of-data ionosphere byte of the grid.
func (g *SBASIonoGrid) IODI() (uint8, error) {
	if g == nil || g.handle == nil {
		return 0, ErrClosed
	}
	v, err := g.handle.IODI()
	return v, publicError(err)
}

// IGPs returns detached copies of the grid's ionospheric grid points including
// each point's reference epoch T0J2000S.
func (g *SBASIonoGrid) IGPs() ([]SBASIGPV2, error) {
	if g == nil || g.handle == nil {
		return nil, ErrClosed
	}
	rows, err := g.handle.IGPs()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]SBASIGPV2, len(rows))
	for i, row := range rows {
		out[i] = SBASIGPV2{
			Base: SBASIGP{
				LatitudeDeg:     row.Base.LatDeg,
				LongitudeDeg:    row.Base.LonDeg,
				VerticalDelayM:  row.Base.VerticalDelayM,
				HasGIVEVariance: row.Base.HasGIVEVariance,
				GIVEVarianceM2:  row.Base.GIVEVarianceM2,
			},
			T0J2000S: row.T0J2000S,
		}
	}
	return out, nil
}

// SlantDelayM evaluates the SBAS slant ionospheric delay in metres at the given
// receiver geodetic coordinates, elevation and azimuth in radians, and carrier
// frequency in hertz.
//
// The grid points are those that ICAO Annex 10 (Volume I, Appendix B, 3.5.5.5.4) and DO-229
// select from the IGP mask, and not always those of RTKLIB sbsioncorr. The variances of the
// grid and [SBASCorrectionStore.ErrorModel] take the same points and weights.
//
// The boolean is false where no points are selected, where a selected point is "do not use"
// or had no delay so far, where a selected point is not monitored and the other three cannot
// be used, for a receiver at or above the shell, for a frequency that is not positive and
// finite, and where the delay is beyond the range of binary64.
func (g *SBASIonoGrid) SlantDelayM(receiver Geodetic, elevationRad, azimuthRad, frequencyHz float64) (float64, bool, error) {
	if g == nil || g.handle == nil {
		return 0, false, ErrClosed
	}
	v, ok, err := g.handle.SlantDelayM(native.Geodetic{LatitudeRad: receiver.LatitudeRad, LongitudeRad: receiver.LongitudeRad, HeightM: receiver.HeightM}, elevationRad, azimuthRad, frequencyHz)
	return v, ok, publicError(err)
}

// SPPInputsV3 exposes the complete SPP solve inputs, including BeiDou
// Klobuchar, Galileo NeQuick-G, an optional SBAS ionospheric grid, GLONASS FDMA
// channels, pseudorange-code selection, robust controls, solve policy, and
// optional QZSS/troposphere model overrides.
type SPPInputsV3 struct {
	// Base carries V2 SPP observations, atmospheric inputs, BeiDou Klobuchar, robust controls, policy, and GLONASS channels.
	Base SPPInputsV2
	// PseudorangeCode selects single-frequency or ionosphere-free pseudorange
	// handling. When it is PseudorangeCodeSingleFrequency (the zero value),
	// Base.Base.PseudorangeCode applies; two different non-zero codes return
	// StatusInvalidArgument.
	PseudorangeCode PseudorangeCode
	// GalileoNeQuickEnabled states GalileoNeQuick. Without it Galileo takes the
	// coefficients of the navigation product, and the GPS Klobuchar set where the
	// product has none.
	GalileoNeQuickEnabled bool
	// GalileoNeQuick holds broadcast Galileo NeQuick-G coefficients;
	// GalileoNeQuickEnabled states it when it is zero. GalileoUsesGPSKlobuchar gives
	// the value that takes the GPS Klobuchar set for Galileo.
	GalileoNeQuick GalileoNeQuickCoeffs
	// SBASIono optionally supplies an owned SBAS ionospheric grid for the solve.
	// It corrects every satellite: with Ionosphere on, coefficients beside it are
	// refused.
	// Nil over an SBAS-corrected EphemerisSourceRef takes the grid of the GEO where its
	// store has a usable one at the receive time, Ionosphere is on, and neither the inputs
	// nor the source state coefficients. Coefficients of zeros alone state none. Satellites
	// outside of the grid are left out (SPPRejectionSBASIONOUncovered), so a solve can have
	// fewer satellites or too few. SPPSolution.IonosphereModels shows what was taken.
	SBASIono *SBASIonoGrid
	// Models optionally overrides Base.Models when non-nil; nil uses Base.Models.
	Models *SPPModelOptions
}

// SPPInputsV3Init returns native defaults for SPPInputsV3.
func SPPInputsV3Init() (SPPInputsV3, error) {
	v, err := native.SPPInputsV3Init()
	if err != nil {
		return SPPInputsV3{}, publicError(err)
	}
	return publicSppV3(v)
}

// publicSppV3 copies native V3 inputs. The QZSS clock and troposphere model
// are returned in Base.Models with Models nil, and SBASIono is nil.
func publicSppV3(v native.SppInputsV3) (SPPInputsV3, error) {
	base, err := publicSppV2(v.Base)
	if err != nil {
		return SPPInputsV3{}, err
	}
	var grid *SBASIonoGrid
	if v.SBASIono != nil {
		grid = &SBASIonoGrid{handle: v.SBASIono}
	}
	return SPPInputsV3{
		Base:                  base,
		SBASIono:              grid,
		PseudorangeCode:       PseudorangeCode(v.PseudorangeCode),
		GalileoNeQuickEnabled: v.GalileoNeQuickPresent,
		GalileoNeQuick:        GalileoNeQuickCoeffs{AI0: v.GalileoNeQuickAI0, AI1: v.GalileoNeQuickAI1, AI2: v.GalileoNeQuickAI2},
	}, nil
}

func nativeSppV3(v SPPInputsV3) (native.SppInputsV3, error) { return nativeSppV3For(anyUse, v) }

func nativeSppV3For(use string, v SPPInputsV3) (native.SppInputsV3, error) {
	if err := checkModes(use, v); err != nil {
		return native.SppInputsV3{}, err
	}
	v = sppInputsV3Defaults.state(v)
	code := v.PseudorangeCode
	if inner := v.Base.Base.PseudorangeCode; inner != PseudorangeCodeSingleFrequency {
		if code != PseudorangeCodeSingleFrequency && code != inner {
			return native.SppInputsV3{}, &StatusError{Code: StatusInvalidArgument, Text: "invalid argument", Detail: "conflicting pseudorange codes in SPPInputsV3.PseudorangeCode and Base.Base.PseudorangeCode"}
		}
		code = inner
	}
	base, err := nativeSppV2For(use, v.Base)
	if err != nil {
		return native.SppInputsV3{}, err
	}
	var grid *native.SBASIonoGrid
	if v.SBASIono != nil {
		if v.SBASIono.handle == nil {
			return native.SppInputsV3{}, ErrClosed
		}
		grid = v.SBASIono.handle
	}
	var models *native.NativeSPPModelOptions
	if v.Models != nil {
		m := native.NativeSPPModelOptions{
			QZSSClock:        uint32(v.Models.QZSSClock),
			TroposphereModel: uint32(v.Models.TroposphereModel),
		}
		models = &m
	}
	return native.SppInputsV3{
		Base:                  base,
		PseudorangeCode:       uint32(code),
		GalileoNeQuickPresent: v.GalileoNeQuickEnabled,
		GalileoNeQuickAI0:     v.GalileoNeQuick.AI0,
		GalileoNeQuickAI1:     v.GalileoNeQuick.AI1,
		GalileoNeQuickAI2:     v.GalileoNeQuick.AI2,
		SBASIono:              grid,
		Models:                models,
	}, nil
}

// SolveSPPV3 solves one single-point positioning epoch against any ephemeris
// source described by EphemerisSourceRef using full SPPInputsV3 controls.
func SolveSPPV3(source EphemerisSource, input SPPInputsV3) (*SPPSolutionHandle, error) {
	return SolveSPPV3WithNequickGArithmetic(source, input, NequickGArithmeticExact)
}

// SolveSPPV3WithNequickGArithmetic is SolveSPPV3 with the NeQuick-G arithmetic given
// by nequickGArithmetic. The choice applies where the solve evaluates NeQuick-G: where
// Base.Base.Ionosphere corrects Galileo satellites with GalileoNeQuick or with the
// coefficients of the navigation product, and not with an SBAS grid. Otherwise
// NequickGArithmeticFast is refused. An unknown value returns StatusInvalidArgument.
func SolveSPPV3WithNequickGArithmetic(source EphemerisSource, input SPPInputsV3, nequickGArithmetic NequickGArithmetic) (*SPPSolutionHandle, error) {
	src, err := nativeSource(source)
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
	h, err := native.SolveSPPV3(src, ni, uint32(nequickGArithmetic))
	if err != nil {
		return nil, publicError(err)
	}
	return &SPPSolutionHandle{handle: h}, nil
}

// SolveFDEV2 runs fault detection and exclusion against an SP3 product using
// full SPPInputsV3 inputs. The limits of Base.Policy and Base.Base.Validation
// apply to the accepted position; a coarse search returns
// StatusInvalidArgument.
func SolveFDEV2(source EphemerisSource, input SPPInputsV3, options FDEOptions) (*FDEResult, error) {
	return SolveFDEV2WithNequickGArithmetic(source, input, options, NequickGArithmeticExact)
}

// SolveFDEV2WithNequickGArithmetic is SolveFDEV2 with the NeQuick-G arithmetic given
// by nequickGArithmetic. The choice applies where the solve evaluates NeQuick-G: where
// Base.Base.Ionosphere corrects Galileo satellites with GalileoNeQuick or with the
// coefficients of the navigation product, and not with an SBAS grid. Otherwise
// NequickGArithmeticFast is refused. An unknown value returns StatusInvalidArgument.
func SolveFDEV2WithNequickGArithmetic(source EphemerisSource, input SPPInputsV3, options FDEOptions, nequickGArithmetic NequickGArithmetic) (*FDEResult, error) {
	return SolveFDEWithSourceWithNequickGArithmetic(source, input, options, nequickGArithmetic)
}

// SolveFDEBroadcastV2 runs fault detection and exclusion against a broadcast
// ephemeris using full SPPInputsV3 inputs.
func SolveFDEBroadcastV2(b *BroadcastEphemeris, input SPPInputsV3, options FDEOptions) (*FDEResult, error) {
	return SolveFDEBroadcastV2WithNequickGArithmetic(b, input, options, NequickGArithmeticExact)
}

// SolveFDEBroadcastV2WithNequickGArithmetic is SolveFDEBroadcastV2 with the NeQuick-G
// arithmetic given by nequickGArithmetic. The choice applies where the solve evaluates
// NeQuick-G: where Base.Base.Ionosphere corrects Galileo satellites with
// GalileoNeQuick or with the coefficients of the navigation product, and not with an
// SBAS grid. Otherwise NequickGArithmeticFast is refused. An unknown value returns
// StatusInvalidArgument.
func SolveFDEBroadcastV2WithNequickGArithmetic(b *BroadcastEphemeris, input SPPInputsV3, options FDEOptions, nequickGArithmetic NequickGArithmetic) (*FDEResult, error) {
	return SolveFDEWithSourceWithNequickGArithmetic(b, input, options, nequickGArithmetic)
}

// SolveFDEWithSource runs fault detection and exclusion against any ephemeris
// source described by EphemerisSourceRef using full SPPInputsV3 inputs. Limits
// and a coarse search are treated as in SolveFDEV2.
func SolveFDEWithSource(source EphemerisSource, input SPPInputsV3, options FDEOptions) (*FDEResult, error) {
	return SolveFDEWithSourceWithNequickGArithmetic(source, input, options, NequickGArithmeticExact)
}

// SolveFDEWithSourceWithNequickGArithmetic is SolveFDEWithSource with the NeQuick-G
// arithmetic given by nequickGArithmetic. The choice applies where the solve evaluates
// NeQuick-G: where Base.Base.Ionosphere corrects Galileo satellites with
// GalileoNeQuick or with the coefficients of the navigation product, and not with an
// SBAS grid. Otherwise NequickGArithmeticFast is refused. An unknown value returns
// StatusInvalidArgument.
func SolveFDEWithSourceWithNequickGArithmetic(source EphemerisSource, input SPPInputsV3, options FDEOptions, nequickGArithmetic NequickGArithmetic) (*FDEResult, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	src, err := nativeSource(source)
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
	h, err := native.SolveFDEWithSource(src, ni, nativeFDEOptions(options), uint32(nequickGArithmetic))
	if err != nil {
		return nil, publicError(err)
	}
	return newFDEResult(h)
}

// SolveRobustFDEV2 runs robust fault detection and exclusion against an SP3
// product using full SPPInputsV3 inputs.
func SolveRobustFDEV2(source EphemerisSource, input SPPInputsV3, robust SPPRobustConfig, options FDEOptions) (*FDEResult, error) {
	return SolveRobustFDEV2WithNequickGArithmetic(source, input, robust, options, NequickGArithmeticExact)
}

// SolveRobustFDEV2WithNequickGArithmetic is SolveRobustFDEV2 with the NeQuick-G
// arithmetic given by nequickGArithmetic. The choice applies where the solve evaluates
// NeQuick-G: where Base.Base.Ionosphere corrects Galileo satellites with
// GalileoNeQuick or with the coefficients of the navigation product, and not with an
// SBAS grid. Otherwise NequickGArithmeticFast is refused. An unknown value returns
// StatusInvalidArgument.
func SolveRobustFDEV2WithNequickGArithmetic(source EphemerisSource, input SPPInputsV3, robust SPPRobustConfig, options FDEOptions, nequickGArithmetic NequickGArithmetic) (*FDEResult, error) {
	return SolveRobustFDEWithSourceWithNequickGArithmetic(source, input, robust, options, nequickGArithmetic)
}

// SolveRobustFDEBroadcastV2 runs robust fault detection and exclusion against a
// broadcast ephemeris using full SPPInputsV3 inputs.
func SolveRobustFDEBroadcastV2(b *BroadcastEphemeris, input SPPInputsV3, robust SPPRobustConfig, options FDEOptions) (*FDEResult, error) {
	return SolveRobustFDEBroadcastV2WithNequickGArithmetic(b, input, robust, options, NequickGArithmeticExact)
}

// SolveRobustFDEBroadcastV2WithNequickGArithmetic is SolveRobustFDEBroadcastV2 with
// the NeQuick-G arithmetic given by nequickGArithmetic. The choice applies where the
// solve evaluates NeQuick-G: where Base.Base.Ionosphere corrects Galileo satellites
// with GalileoNeQuick or with the coefficients of the navigation product, and not with
// an SBAS grid. Otherwise NequickGArithmeticFast is refused. An unknown value returns
// StatusInvalidArgument.
func SolveRobustFDEBroadcastV2WithNequickGArithmetic(b *BroadcastEphemeris, input SPPInputsV3, robust SPPRobustConfig, options FDEOptions, nequickGArithmetic NequickGArithmetic) (*FDEResult, error) {
	return SolveRobustFDEWithSourceWithNequickGArithmetic(b, input, robust, options, nequickGArithmetic)
}

// SolveRobustFDEWithSource runs robust fault detection and exclusion against
// any ephemeris source described by EphemerisSourceRef using full SPPInputsV3
// inputs.
func SolveRobustFDEWithSource(source EphemerisSource, input SPPInputsV3, robust SPPRobustConfig, options FDEOptions) (*FDEResult, error) {
	return SolveRobustFDEWithSourceWithNequickGArithmetic(source, input, robust, options, NequickGArithmeticExact)
}

// SolveRobustFDEWithSourceWithNequickGArithmetic is SolveRobustFDEWithSource with the
// NeQuick-G arithmetic given by nequickGArithmetic. The choice applies where the solve
// evaluates NeQuick-G: where Base.Base.Ionosphere corrects Galileo satellites with
// GalileoNeQuick or with the coefficients of the navigation product, and not with an
// SBAS grid. Otherwise NequickGArithmeticFast is refused. An unknown value returns
// StatusInvalidArgument.
func SolveRobustFDEWithSourceWithNequickGArithmetic(source EphemerisSource, input SPPInputsV3, robust SPPRobustConfig, options FDEOptions, nequickGArithmetic NequickGArithmetic) (*FDEResult, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	src, err := nativeSource(source)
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
	r, err := nativeRobustConfig(robust)
	if err != nil {
		return nil, err
	}
	h, err := native.SolveRobustFDEWithSource(src, ni, r, nativeFDEOptions(options), uint32(nequickGArithmetic))
	if err != nil {
		return nil, publicError(err)
	}
	return newFDEResult(h)
}

// RAIM evaluates RAIM over this SPP solution handle using the supplied options.
// It excludes nothing: MaxExclusions, MaxExclusionRMSM and UseValidationOptions
// are refused when they state something other than the defaults.
func (s *SPPSolutionHandle) RAIM(options FDEOptions) (RAIMResult, error) {
	if s == nil || s.handle == nil {
		return RAIMResult{}, ErrClosed
	}
	if err := checkModes(integrityTest, options); err != nil {
		return RAIMResult{}, err
	}
	options = fdeOptionsDefaults.state(options)
	pfa, err := raimPFA(options.PFA, options.HasPFA)
	if err != nil {
		return RAIMResult{}, err
	}
	v, err := s.handle.RAIM(pfa, uint32(options.WeightsMode), nativeFDEOptions(options).Weights, options.SystemsEnabled, options.Systems)
	if err != nil {
		return RAIMResult{}, publicError(err)
	}
	return publicRAIMResult(v)
}

// RAIMForSolution evaluates RAIM over an existing SPP solution handle using the
// supplied options, as SPPSolutionHandle.RAIM does.
func RAIMForSolution(solution *SPPSolutionHandle, options FDEOptions) (RAIMResult, error) {
	if err := checkModes(integrityTest, options); err != nil {
		return RAIMResult{}, err
	}
	return solution.RAIM(options)
}

// GeometryQualityThresholds holds condition-number and GDOP cutoffs for
// ClassifyGeometryQuality.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type GeometryQualityThresholds struct {
	// CondCutoff is the maximum accepted singular-value condition number.
	CondCutoff float64
	// GDOPCutoff is the maximum accepted dimensionless GDOP.
	GDOPCutoff float64
}

// DefaultGeometryQualityThresholds returns the engine's default geometry
// classification thresholds.
func DefaultGeometryQualityThresholds() GeometryQualityThresholds {
	v := native.GeometryQualityThresholdsDefault()
	return GeometryQualityThresholds{CondCutoff: v.CondCutoff, GDOPCutoff: v.GDOPCutoff}
}

// ClassifyGeometryQuality classifies geometry observability and covariance
// validation from scalar rank, parameter count, redundancy, condition number,
// GDOP, and prior availability. Pass nil for thresholds to use engine defaults.
func ClassifyGeometryQuality(rank, nParams int, redundancy int32, conditionNumber, gdop float64, hasValidPrior bool, thresholds *GeometryQualityThresholds) (GeometryQuality, error) {
	thresholds = geometryQualityThresholdsDefaults.completePointer(thresholds)
	var nt *native.GeometryQualityThresholds
	if thresholds != nil {
		v := native.GeometryQualityThresholds{CondCutoff: thresholds.CondCutoff, GDOPCutoff: thresholds.GDOPCutoff}
		nt = &v
	}
	v, err := native.ClassifyGeometryQuality(rank, nParams, redundancy, conditionNumber, gdop, hasValidPrior, nt)
	if err != nil {
		return GeometryQuality{}, publicError(err)
	}
	return GeometryQuality{
		Tier:                ObservabilityTier(v.Tier),
		Redundancy:          v.Redundancy,
		Rank:                v.Rank,
		ConditionNumber:     v.ConditionNumber,
		GDOP:                v.GDOP,
		RAIMCheckable:       v.RAIMCheckable,
		CovarianceValidated: v.CovarianceValidated,
	}, nil
}

// SolvePPPAutoInitFloatWithSource solves a float PPP arc using SPP
// auto-initialization against any ephemeris source described by source.
func SolvePPPAutoInitFloatWithSource(source EphemerisSource, config PPPFloatConfig, options PPPAutoInitOptions) (*PPPFloatSolution, error) {
	return solvePPPAutoInitFloat(source, config, options, nil)
}

// SolvePPPAutoInitFloatWithSourceAndStrategy solves a float PPP arc using the
// selected auto-init strategy against any ephemeris source described by source.
func SolvePPPAutoInitFloatWithSourceAndStrategy(source EphemerisSource, config PPPFloatConfig, options PPPAutoInitOptions, strategy PPPAutoInitStrategy) (*PPPFloatSolution, error) {
	return solvePPPAutoInitFloat(source, config, options, &strategy)
}

// autoInitInputs checks and converts the options that both solves have.
func autoInitInputs(source EphemerisSource, options PPPAutoInitOptions, strategy *PPPAutoInitStrategy) (native.EphemerisSourceRef, native.PppAutoInitOptions, *uint32, error) {
	var start native.PppAutoInitOptions
	src, err := nativeSource(source)
	if err != nil {
		return src, start, nil, err
	}
	if err := checkModes(automaticStart, options); err != nil {
		return src, start, nil, err
	}
	start, err = nativePPPAutoInitOptions(options)
	if err != nil || strategy == nil {
		return src, start, nil, err
	}
	if *strategy > PPPAutoInitCanonical {
		return src, start, nil, invalidArgument("invalid PPP auto-init strategy")
	}
	selected := uint32(*strategy)
	return src, start, &selected, nil
}

func solvePPPAutoInitFloat(source EphemerisSource, config PPPFloatConfig, options PPPAutoInitOptions, strategy *PPPAutoInitStrategy) (*PPPFloatSolution, error) {
	src, start, selected, err := autoInitInputs(source, options, strategy)
	if err != nil {
		return nil, err
	}
	if err := checkModes(automaticStart, config); err != nil {
		return nil, err
	}
	h, err := native.SolvePppAutoInitFloatWithSource(src, nativePPPFloatConfig(config), start, selected)
	if err != nil {
		return nil, publicError(err)
	}
	return &PPPFloatSolution{handle: h}, nil
}

// SolvePPPAutoInitFixedWithSource solves an integer-fixed PPP arc using SPP
// auto-initialization against any ephemeris source described by source.
func SolvePPPAutoInitFixedWithSource(source EphemerisSource, floatConfig PPPFloatConfig, fixedConfig PPPFixedConfig, options PPPAutoInitOptions) (*PPPFixedSolution, error) {
	return solvePPPAutoInitFixed(source, floatConfig, fixedConfig, options, nil)
}

// SolvePPPAutoInitFixedWithSourceAndStrategy solves an integer-fixed PPP arc
// using the selected auto-init strategy against any ephemeris source described
// by source.
func SolvePPPAutoInitFixedWithSourceAndStrategy(source EphemerisSource, floatConfig PPPFloatConfig, fixedConfig PPPFixedConfig, options PPPAutoInitOptions, strategy PPPAutoInitStrategy) (*PPPFixedSolution, error) {
	return solvePPPAutoInitFixed(source, floatConfig, fixedConfig, options, &strategy)
}

func solvePPPAutoInitFixed(source EphemerisSource, floatConfig PPPFloatConfig, fixedConfig PPPFixedConfig, options PPPAutoInitOptions, strategy *PPPAutoInitStrategy) (*PPPFixedSolution, error) {
	src, start, selected, err := autoInitInputs(source, options, strategy)
	if err != nil {
		return nil, err
	}
	if err := checkModes(automaticStart, floatConfig, fixedConfig); err != nil {
		return nil, err
	}
	switch {
	case floatConfig.CorrectionLookup == nil:
		floatConfig.CorrectionLookup = fixedConfig.CorrectionLookup
	case fixedConfig.CorrectionLookup != nil && fixedConfig.CorrectionLookup != floatConfig.CorrectionLookup:
		return nil, refusedArgument("PPPFixedConfig.CorrectionLookup differs from PPPFloatConfig.CorrectionLookup; one set of tables applies to both solves")
	}
	h, err := native.SolvePppAutoInitFixedWithSource(src, nativePPPFloatConfig(floatConfig), nativePPPFixedConfig(fixedConfig), start, selected)
	if err != nil {
		return nil, publicError(err)
	}
	return &PPPFixedSolution{handle: h}, nil
}

// SPPInputsFromRINEXObsWithSource assembles SPP inputs from RINEX observations
// against any ephemeris source described by source (including SP3, Broadcast,
// or sources with an attached RINEXBroadcastContext).
func SPPInputsFromRINEXObsWithSource(obs *RINEXObservation, source EphemerisSource, options *RINEXSPPOptions) (*RINEXSPPInputs, error) {
	if obs == nil || obs.handle == nil {
		return nil, ErrClosed
	}
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	src, err := nativeSource(source)
	if err != nil {
		return nil, err
	}
	no, err := options.nativeOptions()
	if err != nil {
		return nil, err
	}
	h, err := native.SPPInputsFromRINEXObsWithSource(obs.handle, src, no)
	if err != nil {
		return nil, publicError(err)
	}
	return &RINEXSPPInputs{handle: h}, nil
}

// SolveSPPFromRINEXObsWithSource assembles and solves RINEX observation epochs
// serially against any ephemeris source described by source.
func SolveSPPFromRINEXObsWithSource(source EphemerisSource, obs *RINEXObservation, options *RINEXSPPOptions, withGeodetic bool, policy *SPPSolvePolicy) (*RINEXSPPSolutions, error) {
	if obs == nil || obs.handle == nil {
		return nil, ErrClosed
	}
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	src, err := nativeSource(source)
	if err != nil {
		return nil, err
	}
	no, err := options.nativeOptions()
	if err != nil {
		return nil, err
	}
	var np *native.NativeSPPSolvePolicy
	if policy != nil {
		p, err := nativeSolvePolicy(*policy)
		if err != nil {
			return nil, publicError(err)
		}
		np = &p
	}
	h, err := native.SolveSPPFromRINEXObsWithSource(src, obs.handle, no, withGeodetic, np)
	if err != nil {
		return nil, publicError(err)
	}
	return &RINEXSPPSolutions{handle: h}, nil
}

// SPPInputsFromRINEXObsWithSourceV2 assembles SPP inputs from RINEX
// observations against any ephemeris source described by source using
// RINEXSPPOptionsV2 (including GalileoIonosphereModel selection such as
// GalileoNeQuickG).
func SPPInputsFromRINEXObsWithSourceV2(obs *RINEXObservation, source EphemerisSource, options *RINEXSPPOptionsV2) (*RINEXSPPInputs, error) {
	if obs == nil || obs.handle == nil {
		return nil, ErrClosed
	}
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	src, err := nativeSource(source)
	if err != nil {
		return nil, err
	}
	base, model := options.split()
	no, err := base.nativeOptions()
	if err != nil {
		return nil, err
	}
	var modelCode *uint32
	if model != nil {
		code := uint32(*model)
		modelCode = &code
	}
	h, err := native.SPPInputsFromRINEXObsWithSourceV2(obs.handle, src, no, modelCode)
	if err != nil {
		return nil, publicError(err)
	}
	return &RINEXSPPInputs{handle: h}, nil
}

// SolveSPPFromRINEXObsWithSourceV2 assembles and solves RINEX observation
// epochs serially against any ephemeris source described by source using
// RINEXSPPOptionsV2 (including GalileoIonosphereModel selection such as
// GalileoNeQuickG).
func SolveSPPFromRINEXObsWithSourceV2(source EphemerisSource, obs *RINEXObservation, options *RINEXSPPOptionsV2, withGeodetic bool, policy *SPPSolvePolicy) (*RINEXSPPSolutions, error) {
	return SolveSPPFromRINEXObsWithSourceV2WithNequickGArithmetic(source, obs, options, withGeodetic, policy, NequickGArithmeticExact)
}

// SolveSPPFromRINEXObsWithSourceV2WithNequickGArithmetic is
// SolveSPPFromRINEXObsWithSourceV2 with the NeQuick-G arithmetic given by
// nequickGArithmetic. The choice applies
// where Ionosphere corrects Galileo satellites with
// GalileoNeQuickG or with the coefficients of the navigation product, which the default
// GalileoBroadcast takes. Otherwise NequickGArithmeticFast is refused. An unknown value
// returns StatusInvalidArgument.
func SolveSPPFromRINEXObsWithSourceV2WithNequickGArithmetic(source EphemerisSource, obs *RINEXObservation, options *RINEXSPPOptionsV2, withGeodetic bool, policy *SPPSolvePolicy, nequickGArithmetic NequickGArithmetic) (*RINEXSPPSolutions, error) {
	if obs == nil || obs.handle == nil {
		return nil, ErrClosed
	}
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	src, err := nativeSource(source)
	if err != nil {
		return nil, err
	}
	base, model := options.split()
	no, err := base.nativeOptions()
	if err != nil {
		return nil, err
	}
	var modelCode *uint32
	if model != nil {
		code := uint32(*model)
		modelCode = &code
	}
	var np *native.NativeSPPSolvePolicy
	if policy != nil {
		p, err := nativeSolvePolicy(*policy)
		if err != nil {
			return nil, publicError(err)
		}
		np = &p
	}
	h, err := native.SolveSPPFromRINEXObsWithSourceV2(src, obs.handle, no, modelCode, withGeodetic, np, uint32(nequickGArithmetic))
	if err != nil {
		return nil, publicError(err)
	}
	return &RINEXSPPSolutions{handle: h}, nil
}

// RTKWideLaneFixedArcSolveBranch selects the final solve stage of
// SolveWideLaneFixedRTKArc.
type RTKWideLaneFixedArcSolveBranch uint32

const (
	// RTKWideLaneFixedArcBranchStatic selects the batch static float and LAMBDA fixed solve.
	RTKWideLaneFixedArcBranchStatic RTKWideLaneFixedArcSolveBranch = RTKWideLaneFixedArcSolveBranch(native.RtkWideLaneFixedArcBranchStaticValue)
	// RTKWideLaneFixedArcBranchSequential selects the sequential per-epoch RTK filter solve.
	RTKWideLaneFixedArcBranchSequential RTKWideLaneFixedArcSolveBranch = RTKWideLaneFixedArcSolveBranch(native.RtkWideLaneFixedArcBranchSequentialValue)
)

// RTKWideLaneFixedArcIntegerMethod identifies the integer resolution path
// recorded on an arc-level wide-lane fixed RTK solution.
type RTKWideLaneFixedArcIntegerMethod uint32

const (
	// RTKWideLaneFixedArcMethodWideLaneNarrowLaneLambda identifies the static wide-lane plus narrow-lane LAMBDA path.
	RTKWideLaneFixedArcMethodWideLaneNarrowLaneLambda RTKWideLaneFixedArcIntegerMethod = RTKWideLaneFixedArcIntegerMethod(native.RtkWideLaneFixedArcMethodLambdaValue)
	// RTKWideLaneFixedArcMethodWideLaneNarrowLaneSequential identifies the sequential wide-lane plus narrow-lane path.
	RTKWideLaneFixedArcMethodWideLaneNarrowLaneSequential RTKWideLaneFixedArcIntegerMethod = RTKWideLaneFixedArcIntegerMethod(native.RtkWideLaneFixedArcMethodSequentialValue)
)

// RTKWideLaneFixedArcConfig configures SolveWideLaneFixedRTKArc for either the
// Static or Sequential final solve branch.
type RTKWideLaneFixedArcConfig struct {
	// WideLane configures the Melbourne-Wubbena wide-lane ambiguity stage.
	WideLane RTKWideLaneArcConfig
	// IonosphereFree configures ionosphere-free arc preparation.
	IonosphereFree RTKIonosphereFreeArcConfig
	// SolveBranch selects Static or Sequential final solving.
	SolveBranch RTKWideLaneFixedArcSolveBranch
	// StaticConfig configures the static branch when SolveBranch is RTKWideLaneFixedArcBranchStatic.
	// Values stated for the other branch are refused.
	StaticConfig RTKStaticArcConfig
	// SequentialConfig configures the sequential branch when SolveBranch is RTKWideLaneFixedArcBranchSequential.
	// Values stated for the other branch are refused.
	SequentialConfig RTKArcConfig
}

// RTKWideLaneFixedArcMetadata summarizes the stages and cycle-slip outcomes of
// SolveWideLaneFixedRTKArc.
type RTKWideLaneFixedArcMetadata struct {
	// IntegerMethod identifies the final integer resolution branch.
	IntegerMethod RTKWideLaneFixedArcIntegerMethod
	// WideLaneFixed reports whether wide-lane fixing succeeded.
	WideLaneFixed bool
	// WideLaneAmbiguityCount is the number of filtered wide-lane integer ambiguities.
	WideLaneAmbiguityCount int
	// DroppedCycleSlipSatCount is the number of satellites dropped by cycle-slip preprocessing.
	DroppedCycleSlipSatCount int
	// SplitCycleSlipArcCount is the number of arcs split by cycle-slip preprocessing.
	SplitCycleSlipArcCount int
}

// RTKWideLaneFixedArcSolution owns the combined result of
// SolveWideLaneFixedRTKArc and must not be copied after first use.
type RTKWideLaneFixedArcSolution struct {
	_      noCopy
	handle *native.RtkWideLaneFixedArcSolution
}

func publicRTKArcConfig(value native.RtkArcConfigInput) RTKArcConfig {
	out := RTKArcConfig{
		BaseM:                value.BaseM,
		ReferenceMode:        RTKArcReferenceMode(value.ReferenceMode),
		ReferenceSatellite:   value.ReferenceSatellite,
		Model:                RTKMeasurementModel{CodeSigmaM: value.Model.CodeSigmaM, PhaseSigmaM: value.Model.PhaseSigmaM, HasSagnac: true, Sagnac: value.Model.Sagnac, Stochastic: value.Model.Stochastic, ElevationWeighting: value.Model.ElevationWeighting},
		BaselinePriorSigmaM:  value.BaselinePriorSigmaM,
		AmbiguityPriorSigmaM: value.AmbiguityPriorSigmaM,
		InitialBaselineM:     value.InitialBaselineM,
		UpdateOptions:        publicRTKUpdateOptions(value.UpdateOptions),
		ReceiverAntenna:      publicRTKReceiverAntenna(value.ReceiverAntenna),
		Preprocessing:        publicRTKPreprocessing(value.Preprocessing),
		MinAmbiguityEpochs:   native.RtkMinAmbiguityEpochsDefault,
	}
	for _, r := range value.ReferencePerSystem {
		out.ReferencePerSystem = append(out.ReferencePerSystem, RTKArcReferenceEntry{System: GNSSSystem(r.System), SatelliteID: r.SatelliteID})
	}
	for _, w := range value.Wavelengths {
		out.Wavelengths = append(out.Wavelengths, RTKFloatMapEntry{ID: w.ID, Value: w.Value})
	}
	for _, o := range value.Offsets {
		out.Offsets = append(out.Offsets, RTKFloatMapEntry{ID: o.ID, Value: o.Value})
	}
	return out
}

// DefaultRTKWideLaneFixedArcConfig returns native defaults for
// RTKWideLaneFixedArcConfig (Static branch selected by default).
func DefaultRTKWideLaneFixedArcConfig() (RTKWideLaneFixedArcConfig, error) {
	v, err := native.RtkWideLaneFixedArcConfigInit()
	if err != nil {
		return RTKWideLaneFixedArcConfig{}, publicError(err)
	}
	wl := RTKWideLaneArcConfig{
		BaseM:              v.WideLane.BaseM,
		ReferenceMode:      RTKArcReferenceMode(v.WideLane.ReferenceMode),
		ReferenceSatellite: v.WideLane.ReferenceSatellite,
		Options:            RTKWideLaneOptions{MinEpochs: v.WideLane.Options.MinEpochs, ToleranceCycles: v.WideLane.Options.ToleranceCycles, HasSkipShort: true, SkipShort: v.WideLane.Options.SkipShort},
		HasCycleSlip:       v.WideLane.HasCycleSlip,
		CycleSlipPolicy:    publicRTKCycleSlipPolicy(v.WideLane.CycleSlipPolicy),
		CycleSlipOptions:   CycleSlipOptions{GFThresholdM: v.WideLane.CycleSlipOptions.GFThresholdM, MWThresholdCycles: v.WideLane.CycleSlipOptions.MWThresholdCycles, MinArcGapS: v.WideLane.CycleSlipOptions.MinArcGapS},
	}
	for _, r := range v.WideLane.ReferencePerSystem {
		wl.ReferencePerSystem = append(wl.ReferencePerSystem, RTKArcReferenceEntry{System: GNSSSystem(r.System), SatelliteID: r.SatelliteID})
	}
	ifCfg := RTKIonosphereFreeArcConfig{
		BaseM:               v.IonosphereFree.BaseM,
		InitialBaselineM:    v.IonosphereFree.InitialBaselineM,
		ReferenceMode:       RTKArcReferenceMode(v.IonosphereFree.ReferenceMode),
		ReferenceSatellite:  v.IonosphereFree.ReferenceSatellite,
		HasApplyTroposphere: true, ApplyTroposphere: v.IonosphereFree.ApplyTroposphere,
	}
	for _, r := range v.IonosphereFree.ReferencePerSystem {
		ifCfg.ReferencePerSystem = append(ifCfg.ReferencePerSystem, RTKArcReferenceEntry{System: GNSSSystem(r.System), SatelliteID: r.SatelliteID})
	}
	return RTKWideLaneFixedArcConfig{
		WideLane:       wl,
		IonosphereFree: ifCfg,
		SolveBranch:    RTKWideLaneFixedArcSolveBranch(v.SolveBranch),
		StaticConfig: RTKStaticArcConfig{
			Arc:             publicRTKArcConfig(v.StaticConfig.Arc),
			FloatOptions:    RTKFloatOptions{PositionTolM: v.StaticConfig.FloatOptions.PositionTolM, AmbiguityTolM: v.StaticConfig.FloatOptions.AmbiguityTolM, MaxIterations: v.StaticConfig.FloatOptions.MaxIterations},
			FixedOptions:    RTKFixedOptions{PositionTolM: v.StaticConfig.FixedOptions.PositionTolM, AmbiguityTolM: v.StaticConfig.FixedOptions.AmbiguityTolM, MaxIterations: v.StaticConfig.FixedOptions.MaxIterations, RatioThreshold: v.StaticConfig.FixedOptions.RatioThreshold, PartialAmbiguityResolution: v.StaticConfig.FixedOptions.PartialAmbiguityResolution, PartialMinAmbiguities: v.StaticConfig.FixedOptions.PartialMinAmbiguities},
			ResidualOptions: RTKResidualValidationOptions{ThresholdSigmaEnabled: v.StaticConfig.ResidualOptions.ThresholdSigmaEnabled, ThresholdSigma: v.StaticConfig.ResidualOptions.ThresholdSigma, MaxExclusions: v.StaticConfig.ResidualOptions.MaxExclusions},
		},
		SequentialConfig: publicRTKArcConfig(v.SequentialConfig),
	}, nil
}

// SolveWideLaneFixedRTKArc runs the combined wide-lane fixing, ionosphere-free
// preparation, and Static or Sequential final RTK solve over caller-built
// dual-frequency epochs.
func SolveWideLaneFixedRTKArc(epochs []RTKDualFrequencyArcEpoch, config RTKWideLaneFixedArcConfig) (*RTKWideLaneFixedArcSolution, error) {
	if err := checkModes(anyUse, config); err != nil {
		return nil, err
	}
	if err := checkDualArcEpochs(epochs); err != nil {
		return nil, err
	}
	nativeEpochs, useExactEpochs := nativeRTKDualEpochsWithExactEpochs(epochs)
	nc := native.RtkWideLaneFixedArcConfigInput{
		WideLane:       nativeRTKWideConfig(config.WideLane),
		IonosphereFree: nativeRTKIonosphereFreeConfig(config.IonosphereFree),
		SolveBranch:    uint32(config.SolveBranch),
	}
	switch config.SolveBranch {
	case RTKWideLaneFixedArcBranchStatic:
		nc.StaticConfig = nativeRTKStaticArcConfig(config.StaticConfig)
	case RTKWideLaneFixedArcBranchSequential:
		nc.SequentialConfig = nativeRTKArcConfig(config.SequentialConfig)
	}
	var h *native.RtkWideLaneFixedArcSolution
	var err error
	if useExactEpochs {
		h, err = native.SolveWideLaneFixedRtkArcV2(nativeEpochs, nc)
	} else {
		h, err = native.SolveWideLaneFixedRtkArc(nativeEpochs, nc)
	}
	if err != nil {
		return nil, publicError(err)
	}
	return &RTKWideLaneFixedArcSolution{handle: h}, nil
}

// Close releases the combined wide-lane fixed RTK arc solution; repeated calls are safe.
func (s *RTKWideLaneFixedArcSolution) Close() error {
	if s == nil || s.handle == nil {
		return nil
	}
	return publicError(s.handle.Close())
}

// Branch returns which final solve branch produced this solution.
func (s *RTKWideLaneFixedArcSolution) Branch() (RTKWideLaneFixedArcSolveBranch, error) {
	if s == nil || s.handle == nil {
		return 0, ErrClosed
	}
	v, err := s.handle.Branch()
	return RTKWideLaneFixedArcSolveBranch(v), publicError(err)
}

// Metadata returns summary counts and integer-method flags for this solution.
func (s *RTKWideLaneFixedArcSolution) Metadata() (RTKWideLaneFixedArcMetadata, error) {
	if s == nil || s.handle == nil {
		return RTKWideLaneFixedArcMetadata{}, ErrClosed
	}
	v, err := s.handle.Metadata()
	return RTKWideLaneFixedArcMetadata{
		IntegerMethod:            RTKWideLaneFixedArcIntegerMethod(v.IntegerMethod),
		WideLaneFixed:            v.WideLaneFixed,
		WideLaneAmbiguityCount:   v.WideLaneAmbiguityCount,
		DroppedCycleSlipSatCount: v.DroppedCycleSlipSatCount,
		SplitCycleSlipArcCount:   v.SplitCycleSlipArcCount,
	}, publicError(err)
}

// WideLane returns an independently owned copy of the wide-lane stage solution.
func (s *RTKWideLaneFixedArcSolution) WideLane() (*RTKWideLaneArcSolution, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	h, err := s.handle.WideLane()
	if err != nil {
		return nil, publicError(err)
	}
	return &RTKWideLaneArcSolution{handle: h}, nil
}

// IonosphereFree returns an independently owned copy of the ionosphere-free
// preparation stage solution.
func (s *RTKWideLaneFixedArcSolution) IonosphereFree() (*RTKIonosphereFreeArcSolution, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	h, err := s.handle.IonosphereFree()
	if err != nil {
		return nil, publicError(err)
	}
	return &RTKIonosphereFreeArcSolution{handle: h}, nil
}

// Static returns an independently owned static RTK arc solution when the Static
// branch was executed, or nil and false on the Sequential branch.
func (s *RTKWideLaneFixedArcSolution) Static() (*RTKStaticArcSolution, bool, error) {
	if s == nil || s.handle == nil {
		return nil, false, ErrClosed
	}
	h, ok, err := s.handle.Static()
	if err != nil {
		return nil, false, publicError(err)
	}
	if !ok {
		return nil, false, nil
	}
	return &RTKStaticArcSolution{handle: h}, true, nil
}

// Sequential returns an independently owned sequential RTK arc solution when
// the Sequential branch was executed, or nil and false on the Static branch.
func (s *RTKWideLaneFixedArcSolution) Sequential() (*RTKArcSolution, bool, error) {
	if s == nil || s.handle == nil {
		return nil, false, ErrClosed
	}
	h, ok, err := s.handle.Sequential()
	if err != nil {
		return nil, false, publicError(err)
	}
	if !ok {
		return nil, false, nil
	}
	return &RTKArcSolution{handle: h}, true, nil
}

// WideLaneCycles returns detached filtered wide-lane integer ambiguities.
func (s *RTKWideLaneFixedArcSolution) WideLaneCycles() ([]RTKWideLaneCycle, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	rows, err := s.handle.WideLaneCycles()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]RTKWideLaneCycle, len(rows))
	for i, row := range rows {
		out[i] = RTKWideLaneCycle{ID: row.ID, Cycles: row.Cycles}
	}
	return out, nil
}

// DroppedCycleSlipSats returns detached satellite tokens dropped by cycle-slip
// preprocessing.
func (s *RTKWideLaneFixedArcSolution) DroppedCycleSlipSats() ([]string, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	v, err := s.handle.DroppedCycleSlipSats()
	return append([]string(nil), v...), publicError(err)
}

// SplitCycleSlipArcs returns detached descriptors for arcs split by cycle-slip
// preprocessing.
func (s *RTKWideLaneFixedArcSolution) SplitCycleSlipArcs() ([]RTKArcSplitArc, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	rows, err := s.handle.SplitCycleSlipArcs()
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]RTKArcSplitArc, len(rows))
	for i, row := range rows {
		out[i] = RTKArcSplitArc{Receiver: RTKCycleSlipReceiver(row.Receiver), SatelliteID: row.SatelliteID, AmbiguityID: row.AmbiguityID, StartEpochIndex: row.StartEpochIndex, EndEpochIndex: row.EndEpochIndex, EpochCount: row.EpochCount}
	}
	return out, nil
}
