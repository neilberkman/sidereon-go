package sidereon

import (
	"errors"
	"os"

	"sidereon.dev/go/v4/internal/native"
)

// BroadcastEphemeris owns a C-backed RINEX navigation source. The byte parser
// and all ephemeris selection/correction behavior remain in the native engine.
type BroadcastEphemeris struct {
	_      noCopy
	handle *native.BroadcastEphemeris
}

// AirborneModel contains the airborne-model noise-divergence standard
// deviation in metres.
type AirborneModel struct {
	// SigmaNoiseDivergenceM is the sigma noise divergence m in metres.
	SigmaNoiseDivergenceM float64
}

// DegradationParams contains the degradation terms of DO-229 for the SBAS error model,
// which the caller supplies. They are not derived from the correction store.
//
// EpsFCM follows from message type 7, the other Eps terms from type 10, DeltaUDRE from type
// 27 or 28, and RSSUDRE from type 10. The sigma of the fast and long-term corrections is
// DeltaUDRE * sigma_UDRE + EpsFCM + EpsRRCM + EpsLTCM + EpsERM with RSSUDRE false, and the
// root sum square of the same five terms with it true.
//
// [NewSBASDegradationParams] is the case without degradation parameters, 8 m on the UDRE
// sigma; [NewSBASDegradationParamsNone] states that every term is zero. The zero value is
// refused, since DeltaUDRE has to be positive.
type DegradationParams struct {
	// DeltaUDRE is the factor of the UDRE sigma from message type 27 or 28, 1 without either
	// message; EpsFCM, EpsRRCM, EpsLTCM and EpsERM are the fast, range-rate, long-term and
	// en-route degradation terms in metres. EpsIonoM is the ionospheric degradation term in
	// metres. It is added to the GIVE sigma of each grid point before the interpolation and
	// the obliquity factor, as DO-229 does with RSS_iono 0; with RSS_iono 1 the result is an
	// upper bound.
	DeltaUDRE, EpsFCM, EpsRRCM, EpsLTCM, EpsERM, EpsIonoM float64
	// RSSUDRE is true when the UDRE sigma and its degradation terms are combined by root sum
	// square, false when they are added.
	RSSUDRE bool
}

// SBASKMultipliers contains horizontal and vertical protection-level factors.
type SBASKMultipliers struct {
	// KH is the horizontal protection-level multiplier applied to the horizontal semi-major axis.
	KH float64
	// KV is the vertical protection-level multiplier applied to the vertical one-sigma standard deviation.
	KV float64
}

// SBASProtectionRow is one satellite geometry row with an ECEF line-of-sight vector.
type SBASProtectionRow struct {
	// SatelliteID is the GNSS satellite token for this protection row.
	SatelliteID string
	// LineOfSight is the receiver-to-satellite ECEF unit vector.
	LineOfSight LineOfSight
	// System is the GNSS system identifier.
	System GNSSSystem
	// ElevationRad is the elevation rad in radians.
	ElevationRad float64
}

// SBASSISError contains one satellite-in-space error model in metres.
type SBASSISError struct {
	// SatelliteID is the GNSS satellite token for this SIS error.
	SatelliteID string
	// SigmaFLTM is the sigma fltm in metres; SigmaUIREM is the sigma uirem in metres; SigmaAirM is the sigma air m in metres; SigmaTropoM is the sigma tropo m in metres.
	SigmaFLTM, SigmaUIREM, SigmaAirM, SigmaTropoM float64
}

// SBASProtection contains horizontal and vertical protection levels in metres
// and the associated covariance ellipse terms in metres or square metres.
type SBASProtection struct {
	// HPLM is the hplm in metres; VPLM is the vplm in metres; DMajorM is the d major m in metres; SigmaUM is the sigma um in metres; DEastM is the d east m in metres; DNorthM is the d north m in metres; DENM2 is the denm2 in square metres.
	HPLM, VPLM, DMajorM, SigmaUM, DEastM, DNorthM, DENM2 float64
}

// SBASProtectionError is the C protection-level outcome.
type SBASProtectionError uint32

const (
	// SBASProtectionNoError identifies the sbas protection no error case.
	SBASProtectionNoError SBASProtectionError = SBASProtectionError(native.SBASPLNoErrorValue)
	// SBASProtectionInsufficientGeometry identifies the sbas protection insufficient geometry case.
	SBASProtectionInsufficientGeometry SBASProtectionError = SBASProtectionError(native.SBASPLInsufficientGeometryValue)
	// SBASProtectionNumericalFailure identifies the sbas protection numerical failure case.
	SBASProtectionNumericalFailure SBASProtectionError = SBASProtectionError(native.SBASPLNumericalFailureValue)
	// SBASProtectionInvalidErrorModel identifies the sbas protection invalid error model case.
	SBASProtectionInvalidErrorModel SBASProtectionError = SBASProtectionError(native.SBASPLInvalidErrorModelValue)
	// SBASProtectionUT1OutsideCoverage means that the geometry read UT1 outside the UT1
	// table and the UT1 policy refused it.
	SBASProtectionUT1OutsideCoverage SBASProtectionError = 4
)

// NewAirborneModelAADA returns the native AADA airborne model.
func NewAirborneModelAADA() (AirborneModel, error) {
	v, err := native.SbasAirborneModelAADA()
	return AirborneModel{SigmaNoiseDivergenceM: v.SigmaNoiseDivergenceM}, publicError(err)
}

// AirborneSigma returns airborne sigma in metres at an elevation in radians.
func AirborneSigma(model AirborneModel, elevationRad float64) (float64, error) {
	v, err := native.SbasAirborneSigma(native.NativeAirborneModel{SigmaNoiseDivergenceM: model.SigmaNoiseDivergenceM}, elevationRad)
	return v, publicError(err)
}

// NewSBASDegradationParams returns the default degradation terms, the case in which the
// degradation parameters are not applied: 8 m are added to the UDRE sigma, as ICAO Annex 10
// (Volume I, Appendix B, 3.5.5.6.2) does for a receiver that applies the corrections
// without them. EpsFCM is 8, the other terms are zero, DeltaUDRE is 1 and RSSUDRE false.
//
// A caller who computes the terms sets all of them, EpsFCM too. The 8 m stand in EpsFCM and
// are used with RSSUDRE true as well, as one term of the root sum square, which the Annex
// does not provide for. If you set RSSUDRE or any term, start from
// [NewSBASDegradationParamsNone].
func NewSBASDegradationParams() (DegradationParams, error) {
	v, err := native.SbasDegradationParamsDefault()
	return degradationParams(v), publicError(err)
}

// NewSBASDegradationParamsNone returns degradation terms of zero, with DeltaUDRE 1: the
// explicit statement that the caller knows the terms, and that they are zero. Without any
// knowledge of the terms take [NewSBASDegradationParams], which adds 8 m.
func NewSBASDegradationParamsNone() (DegradationParams, error) {
	v, err := native.SbasDegradationParamsNone()
	return degradationParams(v), publicError(err)
}

func degradationParams(v native.NativeDegradationParams) DegradationParams {
	return DegradationParams{DeltaUDRE: v.DeltaUDRE, EpsFCM: v.EpsFCM, EpsRRCM: v.EpsRRCM, EpsLTCM: v.EpsLTCM, EpsERM: v.EpsERM, EpsIonoM: v.EpsIonoM, RSSUDRE: v.RSSUDRE}
}

// NewSBASKMultipliersEnRouteNPA returns en-route/non-precision factors.
func NewSBASKMultipliersEnRouteNPA() (SBASKMultipliers, error) {
	v, err := native.SbasKMultipliersEnRouteNPA()
	return SBASKMultipliers{KH: v.KH, KV: v.KV}, publicError(err)
}

// NewSBASKMultipliersPrecisionApproach returns precision-approach factors.
func NewSBASKMultipliersPrecisionApproach() (SBASKMultipliers, error) {
	v, err := native.SbasKMultipliersPrecisionApproach()
	return SBASKMultipliers{KH: v.KH, KV: v.KV}, publicError(err)
}

// SBASSigmaFLTMForUDREI returns the sigma of the fast and long-term corrections in metres
// for a UDREI, with the degradation terms combined as [DegradationParams] says.
//
// Refused with [StatusInvalidArgument] are a UDREI without a variance (14, not monitored, 15,
// do not use, and greater values), invalid terms, and a sigma beyond the range of float64.
// DeltaUDRE has to be positive, the other terms non-negative, all finite. The status is the
// same for all of them. To tell a satellite that is not monitored from invalid terms, call
// [SBASUDREVarianceM2] first: it has no variance for 14 and 15, and where it has one only the
// terms can be the reason. The text of the error names the reason too.
func SBASSigmaFLTMForUDREI(udrei uint8, params DegradationParams) (float64, error) {
	v, err := native.SbasSigmaFLTM(udrei, native.NativeDegradationParams{DeltaUDRE: params.DeltaUDRE, EpsFCM: params.EpsFCM, EpsRRCM: params.EpsRRCM, EpsLTCM: params.EpsLTCM, EpsERM: params.EpsERM, EpsIonoM: params.EpsIonoM, RSSUDRE: params.RSSUDRE})
	return v, publicError(err)
}

// SBASSigmaTropoM returns tropospheric sigma in metres at an elevation in
// radians. The mapping function is stated for elevations of 5 degrees and more;
// a lower one is not refused, but its sigma is outside the range of the model.
func SBASSigmaTropoM(elevationRad float64) (float64, error) {
	v, err := native.SbasSigmaTropo(elevationRad)
	return v, publicError(err)
}

// SBASSISErrorSigmaM returns the combined satellite-in-space sigma in metres.
func SBASSISErrorSigmaM(value SBASSISError) (float64, error) {
	v, err := native.SbasSISErrorSigma(native.NativeSbasSISError{SatelliteID: value.SatelliteID, SigmaFLTM: value.SigmaFLTM, SigmaUIREM: value.SigmaUIREM, SigmaAirM: value.SigmaAirM, SigmaTropoM: value.SigmaTropoM})
	return v, publicError(err)
}

// SBASProtectionLevels computes ECEF-to-local protection levels from rows,
// receiver geodetic coordinates, and the selected system error model.
func SBASProtectionLevels(rows []SBASProtectionRow, receiver Geodetic, clockSystems []GNSSSystem, model []SBASSISError, multipliers SBASKMultipliers) (SBASProtection, SBASProtectionError, error) {
	nativeRows, nativeSystems, err := nativeSBASProtectionRows(rows, clockSystems)
	if err != nil {
		return SBASProtection{}, 0, err
	}
	nativeModel := make([]native.NativeSbasSISError, len(model))
	for i, value := range model {
		nativeModel[i] = native.NativeSbasSISError{SatelliteID: value.SatelliteID, SigmaFLTM: value.SigmaFLTM, SigmaUIREM: value.SigmaUIREM, SigmaAirM: value.SigmaAirM, SigmaTropoM: value.SigmaTropoM}
	}
	v, outcome, err := native.SbasProtectionLevels(nativeRows, [3]float64{receiver.LatitudeRad, receiver.LongitudeRad, receiver.HeightM}, nativeSystems, nativeModel, native.NativeSbasKMultipliers{KH: multipliers.KH, KV: multipliers.KV})
	return SBASProtection{HPLM: v.HPLM, VPLM: v.VPLM, DMajorM: v.DMajorM, SigmaUM: v.SigmaUM, DEastM: v.DEastM, DNorthM: v.DNorthM, DENM2: v.DENM2}, SBASProtectionError(outcome), publicError(err)
}

// SBASSolveMode selects how the native SBAS correction store participates in a
// broadcast SPP solve.
type SBASSolveMode uint32

const (
	// SBASMixedAugmentation combines broadcast and SBAS corrections.
	SBASMixedAugmentation SBASSolveMode = SBASSolveMode(native.SBASSolveMixedValue)
	// SBASOnly uses SBAS corrections without the mixed fallback mode.
	SBASOnly SBASSolveMode = SBASSolveMode(native.SBASSolveSBASOnlyValue)
)

// ParseBroadcastEphemeris parses a RINEX navigation byte slice in C-owned
// storage and returns an owning broadcast handle.
func ParseBroadcastEphemeris(data []byte) (*BroadcastEphemeris, error) {
	h, e := native.ParseBroadcast(data)
	if e != nil {
		return nil, publicError(e)
	}
	return &BroadcastEphemeris{handle: h}, nil
}

// LoadBroadcastEphemeris reads a navigation file with Go and passes only its
// bytes to the native parser.
func LoadBroadcastEphemeris(path string) (*BroadcastEphemeris, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseBroadcastEphemeris(data)
}

// Close releases the broadcast handle; repeated calls are safe.
func (b *BroadcastEphemeris) Close() error {
	if b == nil || b.handle == nil {
		return nil
	}
	return publicError(b.handle.Close())
}

// RecordCount returns the number of copied broadcast records.
func (b *BroadcastEphemeris) RecordCount() (int, error) {
	if b == nil || b.handle == nil {
		return 0, ErrClosed
	}
	v, e := b.handle.RecordCount()
	return v, publicError(e)
}

// Records returns detached broadcast records with native optional fields
// represented by their corresponding presence flags.
func (b *BroadcastEphemeris) Records() ([]BroadcastRecord, error) {
	if b == nil || b.handle == nil {
		return nil, ErrClosed
	}
	v, e := b.handle.Records()
	if e != nil {
		return nil, publicError(e)
	}
	out := make([]BroadcastRecord, len(v))
	for i, x := range v {
		out[i] = broadcastRecordFromNative(x)
	}
	return out, nil
}

// RINEXText returns a detached copy of the native RINEX navigation text.
func (b *BroadcastEphemeris) RINEXText() ([]byte, error) {
	if b == nil || b.handle == nil {
		return nil, ErrClosed
	}
	v, e := b.handle.Text()
	return v, publicError(e)
}

// IonosphereCorrections returns the ionosphere coefficients of the navigation file
// as IONOCorrections describes them.
func (b *BroadcastEphemeris) IonosphereCorrections() (IONOCorrections, error) {
	if b == nil || b.handle == nil {
		return IONOCorrections{}, ErrClosed
	}
	v, e := b.handle.IonoCorrections()
	return IONOCorrections(v), publicError(e)
}

// LeapSeconds returns the UTC leap-second value and its presence flag.
func (b *BroadcastEphemeris) LeapSeconds() (float64, bool, error) {
	if b == nil || b.handle == nil {
		return 0, false, ErrClosed
	}
	v, p, e := b.handle.LeapSeconds()
	return v, p, publicError(e)
}

// SBASFastCorrection contains fast corrections in metres and metres per
// second, with TOfJ2000S in J2000 seconds.
type SBASFastCorrection struct {
	// PRCM is the prcm in metres; RRCMPerS is the rrcm per s in metres per second.
	PRCM, RRCMPerS float64
	// UDREI is the broadcast user differential range error indicator.
	UDREI uint8
	// TOfJ2000S is the fast-correction time of applicability in seconds from J2000.
	TOfJ2000S float64
	// IODF is the SBAS fast-correction issue-of-data flag.
	IODF uint8
}

// SBASLongTermCorrection contains ECEF metre corrections and rates in metres
// per second; T0J2000S is the J2000 reference epoch.
type SBASLongTermCorrection struct {
	// IODE is the issue-of-data ephemeris identifier.
	IODE uint8
	// DeltaECEFM contains ECEF [X, Y, Z] position corrections in metres; DeltaECEFRateMPerS contains the corresponding ECEF rates in metres per second.
	DeltaECEFM, DeltaECEFRateMPerS [3]float64
	// DeltaAF0S is the clock-bias correction in seconds; DeltaAF1SPerS is the clock-drift correction in seconds per second; T0J2000S is the correction reference epoch in J2000 seconds.
	DeltaAF0S, DeltaAF1SPerS, T0J2000S float64
}

// SBASGeoState contains a GEO ECEF state in metres, metres per second, and
// metres per second squared; clock fields are seconds-based.
type SBASGeoState struct {
	// PositionECEFM, VelocityECEFMPerS, and AccelerationECEFMPerS2 contain ECEF [X, Y, Z] position in metres, velocity in metres per second, and acceleration in metres per second squared.
	PositionECEFM, VelocityECEFMPerS, AccelerationECEFMPerS2 [3]float64
	// ClockOffsetS is the GEO clock offset in seconds; ClockDriftSS is its drift in seconds per second; T0J2000S is the GEO navigation reference epoch in seconds from J2000.
	ClockOffsetS, ClockDriftSS, T0J2000S float64
}

// SBASIGP contains an ionospheric grid point in degrees and metres. GIVE
// variance is optional and is present only when HasGIVEVariance is true.
type SBASIGP struct {
	// LatitudeDeg is the latitude deg in degrees; LongitudeDeg is the longitude deg in degrees; VerticalDelayM is the vertical delay m in metres.
	LatitudeDeg, LongitudeDeg, VerticalDelayM float64
	// HasGIVEVariance reports whether the has give variance field is present.
	HasGIVEVariance bool
	// GIVEVarianceM2 is the give variance m2 in square metres.
	GIVEVarianceM2 float64
}

// SBASUnassignedMaskCorrection retains corrections addressed to an active
// PRN-mask bit that does not identify a satellite present in the store.
type SBASUnassignedMaskCorrection struct {
	// MaskNumber is the one-based DO-229 mask number.
	MaskNumber uint8
	// Count is the number of correction records addressed to the mask bit.
	Count uint64
}

// SBASCorrectionStore owns a C-backed SBAS correction state machine.
type SBASCorrectionStore struct {
	_      noCopy
	handle *native.SBASCorrectionStore
}

// NewSBASCorrectionStore creates an empty SBAS correction store.
func NewSBASCorrectionStore() (*SBASCorrectionStore, error) {
	h, e := native.NewSBASStore()
	if e != nil {
		return nil, publicError(e)
	}
	return &SBASCorrectionStore{handle: h}, nil
}

// Close releases the SBAS store; repeated calls are safe.
func (s *SBASCorrectionStore) Close() error {
	if s == nil || s.handle == nil {
		return nil
	}
	return publicError(s.handle.Close())
}
func nativeWeek(v GNSSWeekTow) (native.NativeGnssWeekTow, error) {
	if err := validateTimeScale(v.System); err != nil {
		return native.NativeGnssWeekTow{}, err
	}
	return native.NativeGnssWeekTow{System: uint32(v.System), Week: v.Week, TOWSeconds: v.TOWSeconds}, nil
}

// Ingest adds one SBAS block at the supplied GNSS week/TOW epoch.
func (s *SBASCorrectionStore) Ingest(block *SBASBlock, geo string, epoch GNSSWeekTow) error {
	if s == nil || s.handle == nil || block == nil || block.handle == nil {
		return ErrClosed
	}
	week, err := nativeWeek(epoch)
	if err != nil {
		return err
	}
	return publicError(s.handle.Ingest(block.handle, geo, week))
}

// PreferredGEO returns the preferred GEO at a J2000 epoch and its presence.
func (s *SBASCorrectionStore) PreferredGEO(tJ2000S float64) (string, bool, error) {
	if s == nil || s.handle == nil {
		return "", false, ErrClosed
	}
	v, p, e := s.handle.PreferredGeo(tJ2000S)
	return v, p, publicError(e)
}

// HasUsableIonosphereGrid reports whether the store has an ionospheric grid of
// the GEO that a solve at an epoch in seconds after J2000 can use: one with grid
// points that is neither expired nor withdrawn.
func (s *SBASCorrectionStore) HasUsableIonosphereGrid(geo string, tJ2000S float64) (bool, error) {
	if s == nil || s.handle == nil {
		return false, ErrClosed
	}
	value, err := s.handle.HasUsableIonoGrid(geo, tJ2000S)
	return value, publicError(err)
}

// DefaultSPPConfig returns the engine's defaults for a solve with the
// corrections of the GEO at an epoch in seconds after J2000. TRxJ2000S is that
// epoch. Both corrections are on: the ionosphere with the grid of the GEO where the
// store has a usable one, otherwise with the coefficients of the
// navigation product. HasUsableIonosphereGrid tells whether the store has a usable
// grid at that epoch. A value set afterwards applies as it is. The caller sets the
// observations and the time of day.
func (s *SBASCorrectionStore) DefaultSPPConfig(geo string, tJ2000S float64) (SPPConfig, error) {
	if s == nil || s.handle == nil {
		return SPPConfig{}, ErrClosed
	}
	defaults, err := SPPInputsV2Init()
	if err != nil {
		return SPPConfig{}, err
	}
	config := defaults.Base
	config.TRxJ2000S, config.Ionosphere, err = s.handle.SPPInputsInit(geo, tJ2000S)
	if err != nil {
		return SPPConfig{}, publicError(err)
	}
	return config, nil
}

// ReadyGEOs returns detached GEO identifiers ready at a J2000 epoch.
func (s *SBASCorrectionStore) ReadyGEOs(tJ2000S float64) ([]string, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	v, e := s.handle.ReadyGeos(tJ2000S)
	return append([]string(nil), v...), publicError(e)
}

// UnassignedMaskCorrections returns per-mask correction counts for a GEO.
// present is false when the store has no partition for that GEO.
func (s *SBASCorrectionStore) UnassignedMaskCorrections(geo string) ([]SBASUnassignedMaskCorrection, bool, error) {
	if s == nil || s.handle == nil {
		return nil, false, ErrClosed
	}
	values, present, err := s.handle.UnassignedMaskCorrections(geo)
	if err != nil {
		return nil, present, publicError(err)
	}
	out := make([]SBASUnassignedMaskCorrection, len(values))
	for i, value := range values {
		out[i] = SBASUnassignedMaskCorrection{MaskNumber: value.MaskNumber, Count: value.Count}
	}
	return out, present, nil
}

// FastCorrection returns a copied optional fast correction.
func (s *SBASCorrectionStore) FastCorrection(geo, satellite string) (SBASFastCorrection, bool, error) {
	if s == nil || s.handle == nil {
		return SBASFastCorrection{}, false, ErrClosed
	}
	v, p, e := s.handle.Fast(geo, satellite)
	return SBASFastCorrection{PRCM: v.PRCM, RRCMPerS: v.RRCMPerS, UDREI: v.UDREI, TOfJ2000S: v.TOfJ2000S, IODF: v.IODF}, p, publicError(e)
}

// LongTermCorrection returns a copied optional long-term ECEF correction.
func (s *SBASCorrectionStore) LongTermCorrection(geo, satellite string) (SBASLongTermCorrection, bool, error) {
	if s == nil || s.handle == nil {
		return SBASLongTermCorrection{}, false, ErrClosed
	}
	v, p, e := s.handle.LongTerm(geo, satellite)
	return SBASLongTermCorrection{IODE: v.IODE, DeltaECEFM: v.DeltaECEFM, DeltaECEFRateMPerS: v.DeltaECEFRateMPerS, DeltaAF0S: v.DeltaAF0S, DeltaAF1SPerS: v.DeltaAF1SPerS, T0J2000S: v.T0J2000S}, p, publicError(e)
}

// GeoNavigation returns a copied optional GEO navigation state.
func (s *SBASCorrectionStore) GeoNavigation(geo string) (SBASGeoState, bool, error) {
	if s == nil || s.handle == nil {
		return SBASGeoState{}, false, ErrClosed
	}
	v, p, e := s.handle.GeoNav(geo)
	return SBASGeoState{PositionECEFM: v.Position, VelocityECEFMPerS: v.Velocity, AccelerationECEFMPerS2: v.Acceleration, ClockOffsetS: v.ClockOffsetS, ClockDriftSS: v.ClockDriftSS, T0J2000S: v.T0J2000S}, p, publicError(e)
}

// IonosphereGrid returns detached IGP rows with optional GIVE variance.
func (s *SBASCorrectionStore) IonosphereGrid(geo string) ([]SBASIGP, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	v, e := s.handle.IGPs(geo)
	if e != nil {
		return nil, publicError(e)
	}
	out := make([]SBASIGP, len(v))
	for i, x := range v {
		out[i] = SBASIGP{LatitudeDeg: x.LatDeg, LongitudeDeg: x.LonDeg, VerticalDelayM: x.VerticalDelayM, HasGIVEVariance: x.HasGIVEVariance, GIVEVarianceM2: x.GIVEVarianceM2}
	}
	return out, nil
}

// IonosphereSlantDelay returns an optional slant delay in metres. Angles are
// radians, frequency is hertz, and receiver coordinates are geodetic. The
// boolean is false where [SBASIonoGrid.SlantDelayM] gives no delay, and without a
// grid.
func (s *SBASCorrectionStore) IonosphereSlantDelay(geo string, receiver Geodetic, elevationRad, azimuthRad, frequencyHz float64) (float64, bool, error) {
	if s == nil || s.handle == nil {
		return 0, false, ErrClosed
	}
	v, p, e := s.handle.SlantDelay(geo, native.Geodetic{LatitudeRad: receiver.LatitudeRad, LongitudeRad: receiver.LongitudeRad, HeightM: receiver.HeightM}, elevationRad, azimuthRad, frequencyHz)
	return v, p, publicError(e)
}

// StalenessS returns the largest age of a correction in seconds that the store
// takes. It is infinite for a store that takes corrections of any age.
func (s *SSRCorrectionStore) StalenessS() (float64, error) {
	if s == nil || s.handle == nil {
		return 0, ErrClosed
	}
	value, err := s.handle.StalenessS()
	return value, publicError(err)
}

// SetStalenessS sets the largest age of a correction in seconds that the store
// takes, also for its VTEC models. A value that is negative or no number is refused.
func (s *SSRCorrectionStore) SetStalenessS(value float64) error {
	if s == nil || s.handle == nil {
		return ErrClosed
	}
	return publicError(s.handle.SetStalenessS(value))
}

// CorrectedState returns the SBAS-corrected ECEF position in metres and clock
// correction in seconds. The boolean reports correction presence.
func (s *SBASCorrectionStore) CorrectedState(b *BroadcastEphemeris, geo string, mode SBASSolveMode, satellite string, tJ2000S float64) ([3]float64, float64, bool, error) {
	if s == nil || s.handle == nil || b == nil || b.handle == nil {
		return [3]float64{}, 0, false, ErrClosed
	}
	if err := validateSBASSolveMode(mode); err != nil {
		return [3]float64{}, 0, false, err
	}
	p, c, present, e := s.handle.CorrectedState(b.handle, geo, uint32(mode), satellite, tJ2000S)
	return p, c, present, publicError(e)
}

// solveCorrectedBroadcast solves with the models and limits that the first
// corrected solves do not take.
func solveCorrectedBroadcast(source EphemerisSource, config SPPConfig) (SPPSolution, error) {
	if err := checkModes(anyUse, config); err != nil {
		return SPPSolution{}, err
	}
	handle, err := SolveSPPV3(source, SPPInputsV3{Base: SPPInputsV2{Base: config}})
	if err != nil {
		return SPPSolution{}, err
	}
	solution, solveErr := handle.Solution()
	return solution, errors.Join(solveErr, handle.Close())
}

// SolveBroadcast solves one epoch through the native SBAS-corrected broadcast
// route and returns a detached, value-oriented SPP solution. config.Models and
// the limits of config.Validation apply.
func (s *SBASCorrectionStore) SolveBroadcast(b *BroadcastEphemeris, geo string, mode SBASSolveMode, config SPPConfig) (SPPSolution, error) {
	if s == nil || s.handle == nil || b == nil || b.handle == nil {
		return SPPSolution{}, ErrClosed
	}
	if err := checkModes(anyUse, config); err != nil {
		return SPPSolution{}, err
	}
	if err := validateSBASSolveMode(mode); err != nil {
		return SPPSolution{}, err
	}
	if config.Models != (SPPModelOptions{}) || config.Validation != nil {
		return solveCorrectedBroadcast(EphemerisSourceFromSBAS(b, s, geo, mode), config)
	}
	v, err := s.handle.SolveBroadcast(b.handle, geo, uint32(mode), nativeSPPConfig(config))
	if err != nil {
		return SPPSolution{}, publicError(err)
	}
	return fromNativeSPPSolution(v), nil
}

// SSRSource identifies the correction source defined by the public C API.
type SSRSource uint32

const (
	// SSRSourceRTCM identifies RTCM SSR corrections.
	SSRSourceRTCM SSRSource = SSRSource(native.SSRSourceRTCMValue)
	// SSRSourceGalileoHAS identifies Galileo High Accuracy Service corrections.
	SSRSourceGalileoHAS SSRSource = SSRSource(native.SSRSourceGalileoHASValue)
	// SSRSourceIGSSSR identifies IGS SSR correction records.
	SSRSourceIGSSSR SSRSource = SSRSource(2)
	// SSRSourceIGS is a shorter alias for SSRSourceIGSSSR.
	SSRSourceIGS SSRSource = SSRSourceIGSSSR
)

// SSRReferencePoint selects the datum for orbit corrections.
type SSRReferencePoint uint32

const (
	// SSRReferencePointAntennaPhaseCenter uses the antenna phase center datum.
	SSRReferencePointAntennaPhaseCenter SSRReferencePoint = SSRReferencePoint(native.SSRReferencePointAntennaValue)
	// SSRReferencePointCenterOfMass uses the satellite center-of-mass datum.
	SSRReferencePointCenterOfMass SSRReferencePoint = SSRReferencePoint(native.SSRReferencePointCenterOfMassValue)
)

// SSRClockCorrection contains copied clock-polynomial corrections. Distances
// are metres, rates are metres per second, and epochs are J2000 seconds.
type SSRClockCorrection struct {
	// Source is the source classification.
	Source SSRSource
	// ProviderID identifies the SSR correction provider.
	ProviderID uint16
	// SolutionID identifies the provider solution; IODSSR identifies the SSR issue of data.
	SolutionID, IODSSR uint8
	// NavMessage identifies the RTCM, IGS SSR, or HAS navigation-message convention.
	NavMessage SSRNavigationMessage
	// HasNavigationMessageIndex distinguishes a transmitted HAS index of zero from absence.
	HasNavigationMessageIndex bool
	// NavigationMessageIndex is the transmitted HAS index when present.
	NavigationMessageIndex uint8
	// C0M is the clock-polynomial bias in metres; C1MPerS is its drift in metres per second; C2MPerS2 is its drift rate in metres per second squared; RefEpochJ2000S is the polynomial reference epoch in seconds from J2000.
	C0M, C1MPerS, C2MPerS2, RefEpochJ2000S float64
	// TransmittedEpochJ2000S is the transmitted message epoch in seconds from J2000. For RTCM SSR, update-interval index 0 uses this as the reference epoch; other indices place RefEpochJ2000S half an interval later.
	TransmittedEpochJ2000S float64
	// UpdateIntervalS is the update interval in seconds.
	UpdateIntervalS float64
	// HasHighRate reports whether the has high rate field is present.
	HasHighRate bool
	// HighRateC0M is the high-rate clock bias in metres; HighRateRefEpochJ2000S is its reference epoch in seconds from J2000; HighRateTransmittedEpochJ2000S is the transmitted epoch (equal to the reference epoch because there are no rate terms); HighRateUpdateIntervalS is its update interval in seconds.
	HighRateC0M, HighRateRefEpochJ2000S, HighRateTransmittedEpochJ2000S, HighRateUpdateIntervalS float64
}

// SSRNavigationMessage identifies the broadcast navigation message associated
// with a stored SSR orbit or clock correction.
type SSRNavigationMessage uint32

const (
	// SSRNavigationRTCM identifies the RTCM broadcast-message convention.
	SSRNavigationRTCM SSRNavigationMessage = iota
	// SSRNavigationIGS identifies the IGS SSR issue convention.
	SSRNavigationIGS
	// SSRNavigationHAS identifies the HAS navigation-message index convention.
	SSRNavigationHAS
)

// SSROrbitBasis identifies the axes used for the stored RAC components.
type SSROrbitBasis uint32

const (
	// SSROrbitBasisVelocityAligned is the velocity-aligned radial/along/cross basis.
	SSROrbitBasisVelocityAligned SSROrbitBasis = 0
)

// SSROrbitCorrection contains copied orbit corrections in the radial,
// along-track, and cross-track frame. Distances are metres and epochs are
// J2000 seconds.
type SSROrbitCorrection struct {
	// Source is the source classification.
	Source SSRSource
	// ProviderID identifies the SSR correction provider.
	ProviderID uint16
	// SolutionID identifies the provider solution.
	SolutionID uint8
	// NavMessage identifies the RTCM, IGS SSR, or HAS navigation-message convention.
	NavMessage SSRNavigationMessage
	// HasNavigationMessageIndex distinguishes a transmitted HAS index of zero from absence.
	HasNavigationMessageIndex bool
	// NavigationMessageIndex is the transmitted HAS index when present.
	NavigationMessageIndex uint8
	// IODE identifies the orbit ephemeris issue of data.
	IODE uint32
	// HasIODCRC distinguishes a transmitted zero CRC from absence.
	HasIODCRC bool
	// IODCRC is the native RTCM SBAS issue-of-data CRC when present.
	IODCRC uint32
	// Basis identifies the axes used by the RAC components.
	Basis SSROrbitBasis
	// IODSSR identifies the SSR issue of data.
	IODSSR uint8
	// CRSRegional reports whether the correction uses a regional coordinate reference system.
	CRSRegional bool
	// ReferencePoint identifies whether orbit corrections reference the antenna phase centre or centre of mass.
	ReferencePoint SSRReferencePoint
	// RadialM, AlongM, and CrossM are orbit corrections in the radial, along-track, and cross-track frame, in metres; RadialRateMPerS, AlongRateMPerS, and CrossRateMPerS are their rates in metres per second; RefEpochJ2000S is the correction reference epoch in seconds from J2000.
	RadialM, AlongM, CrossM, RadialRateMPerS, AlongRateMPerS, CrossRateMPerS, RefEpochJ2000S float64
	// TransmittedEpochJ2000S is the transmitted message epoch in seconds from J2000. For RTCM SSR, update-interval index 0 uses this as the reference epoch; other indices place RefEpochJ2000S half an interval later.
	TransmittedEpochJ2000S float64
	// UpdateIntervalS is the update interval in seconds.
	UpdateIntervalS float64
}

// SSRIngestRefusal is a detached description of a decoded RTCM message refused by the store.
type SSRIngestRefusal struct {
	// MessageNumber identifies the RTCM message type.
	MessageNumber uint16
	// Text is the native refusal reason.
	Text string
}

// SSRIngestRefusals owns the native per-message refusal list returned by lenient ingestion.
type SSRIngestRefusals struct {
	_      noCopy
	handle *native.SSRIngestRefusals
}

// Close releases the refusal list and is safe to call repeatedly.
func (r *SSRIngestRefusals) Close() error {
	if r == nil || r.handle == nil {
		return nil
	}
	return publicError(r.handle.Close())
}

// Count returns the number of decoded messages refused by the SSR store.
func (r *SSRIngestRefusals) Count() (int, error) {
	if r == nil || r.handle == nil {
		return 0, ErrClosed
	}
	n, err := r.handle.Count()
	return n, publicError(err)
}

// Refusal copies one message number and its refusal text.
func (r *SSRIngestRefusals) Refusal(index int) (SSRIngestRefusal, error) {
	if r == nil || r.handle == nil {
		return SSRIngestRefusal{}, ErrClosed
	}
	value, err := r.handle.Refusal(index)
	return SSRIngestRefusal{MessageNumber: value.MessageNumber, Text: value.Text}, publicError(err)
}

// SSRVTECQueryKind identifies the result of an SSR VTEC evaluation.
type SSRVTECQueryKind uint32

const (
	// SSRVTECQueryNoModel means no SSR VTEC model is stored.
	SSRVTECQueryNoModel SSRVTECQueryKind = 0
	// SSRVTECQueryBeforeModel means the query time precedes the model epoch.
	SSRVTECQueryBeforeModel SSRVTECQueryKind = 1
	// SSRVTECQueryStale means the model exceeds the configured maximum age.
	SSRVTECQueryStale SSRVTECQueryKind = 2
	// SSRVTECQueryEvaluated means the model produced a correction.
	SSRVTECQueryEvaluated SSRVTECQueryKind = 3
)

// SSRVTECQueryResult is the detached aggregate from one VTEC model query.
type SSRVTECQueryResult struct {
	// Kind is the query disposition; unrecognized future tags are retained.
	Kind SSRVTECQueryKind
	// AgeS is the elapsed model age in seconds.
	AgeS float64
	// SecondsBeforeModel is positive when the query predates the model epoch.
	SecondsBeforeModel float64
	// MaxAgeS is the store's configured maximum model age.
	MaxAgeS float64
	// LayerCount is the number of evaluated model layers.
	LayerCount int
	// STECTECU is slant total electron content in TEC units.
	STECTECU float64
	// PseudorangeDelayM is the pseudorange delay in metres.
	PseudorangeDelayM float64
	// PhaseRangeAdvanceM is the phase-range advance in metres.
	PhaseRangeAdvanceM float64
}

// SSRVTECLayerEvaluation contains copied pierce-point and layer values.
type SSRVTECLayerEvaluation struct {
	// PierceLatitudeRad and PierceLongitudeRad are the layer pierce point in radians.
	PierceLatitudeRad, PierceLongitudeRad float64
	// SunFixedLongitudeRad is the pierce-point longitude in the Sun-fixed frame.
	SunFixedLongitudeRad float64
	// VTECTECU is vertical TEC in TEC units.
	VTECTECU float64
	// MappingFactor maps vertical TEC to the slant path.
	MappingFactor float64
	// STECTECU is the layer slant TEC in TEC units.
	STECTECU float64
}

// SSRCorrectionStore owns a C-backed SSR correction state machine.
type SSRCorrectionStore struct {
	_      noCopy
	handle *native.SSRCorrectionStore
}

// NewSSRCorrectionStoreFromRTCMReading keeps every readable RTCM frame and returns stream and per-message ingestion diagnostics.
func NewSSRCorrectionStoreFromRTCMReading(data []byte, epoch GNSSWeekTow) (*SSRCorrectionStore, *RTCMStreamDiagnostics, int, *SSRIngestRefusals, error) {
	week, err := nativeWeek(epoch)
	if err != nil {
		return nil, nil, 0, nil, err
	}
	store, diagnostics, trailing, refusals, err := native.NewSSRStoreFromRTCMReading(append([]byte(nil), data...), week)
	if err != nil {
		return nil, nil, 0, nil, publicError(err)
	}
	if store == nil || diagnostics == nil || refusals == nil {
		if store != nil {
			_ = store.Close()
		}
		if diagnostics != nil {
			_ = diagnostics.Close()
		}
		if refusals != nil {
			_ = refusals.Close()
		}
		return nil, nil, 0, nil, errNilNativeHandle
	}
	return &SSRCorrectionStore{handle: store}, &RTCMStreamDiagnostics{handle: diagnostics}, trailing, &SSRIngestRefusals{handle: refusals}, nil
}

// NewSSRCorrectionStore creates an empty C-owned SSR correction store using
// the selected orbit reference datum.
func NewSSRCorrectionStore(referencePoint SSRReferencePoint) (*SSRCorrectionStore, error) {
	if err := validateSSRReferencePoint(referencePoint); err != nil {
		return nil, err
	}
	h, e := native.NewSSRStore(uint32(referencePoint))
	if e != nil {
		return nil, publicError(e)
	}
	return &SSRCorrectionStore{handle: h}, nil
}

// NewSSRCorrectionStoreFromRTCM creates an SSR store by decoding RTCM SSR
// bytes at a GNSS week/TOW epoch.
func NewSSRCorrectionStoreFromRTCM(data []byte, epoch GNSSWeekTow) (*SSRCorrectionStore, error) {
	week, err := nativeWeek(epoch)
	if err != nil {
		return nil, err
	}
	h, e := native.NewSSRStoreFromRTCM(data, week)
	if e != nil {
		return nil, publicError(e)
	}
	return &SSRCorrectionStore{handle: h}, nil
}

// Close releases the SSR store; repeated calls are safe.
func (s *SSRCorrectionStore) Close() error {
	if s == nil || s.handle == nil {
		return nil
	}
	return publicError(s.handle.Close())
}

// Ingest adds RTCM messages to the SSR store at a GNSS week/TOW epoch.
func (s *SSRCorrectionStore) Ingest(messages *RTCMMessages, epoch GNSSWeekTow) error {
	if s == nil || s.handle == nil || messages == nil || messages.handle == nil {
		return ErrClosed
	}
	week, err := nativeWeek(epoch)
	if err != nil {
		return err
	}
	return publicError(s.handle.Ingest(messages.handle, week))
}

// SetVTECMaxAge sets the maximum accepted age for SSR VTEC models.
func (s *SSRCorrectionStore) SetVTECMaxAge(maxAgeS float64) error {
	if s == nil || s.handle == nil {
		return ErrClosed
	}
	return publicError(s.handle.SetVTECMaxAge(maxAgeS))
}

// EvaluateVTEC evaluates the stored RTCM 1264 / IGS SSR 4076 subtype 201 VTEC
// model (IGS SSR Format Version 1.00 Section 4.5.1) for an ECEF
// receiver/satellite pair and GNSS query epoch. Every output is the exact value
// of the published equations for the given inputs, rounded once to the nearest
// double.
func (s *SSRCorrectionStore) EvaluateVTEC(receiverECEFM, satelliteTransmitECEFM [3]float64, epoch GNSSWeekTow, frequencyHz float64) (SSRVTECQueryResult, []SSRVTECLayerEvaluation, error) {
	if s == nil || s.handle == nil {
		return SSRVTECQueryResult{}, nil, ErrClosed
	}
	week, err := nativeWeek(epoch)
	if err != nil {
		return SSRVTECQueryResult{}, nil, err
	}
	value, layers, err := s.handle.EvaluateVTEC(receiverECEFM, satelliteTransmitECEFM, week, frequencyHz)
	out := SSRVTECQueryResult{Kind: SSRVTECQueryKind(value.Kind), AgeS: value.AgeS, SecondsBeforeModel: value.SecondsBeforeModel, MaxAgeS: value.MaxAgeS, LayerCount: value.LayerCount, STECTECU: value.STEC, PseudorangeDelayM: value.PseudorangeDelayM, PhaseRangeAdvanceM: value.PhaseRangeAdvanceM}
	rows := make([]SSRVTECLayerEvaluation, len(layers))
	for i, row := range layers {
		rows[i] = SSRVTECLayerEvaluation{PierceLatitudeRad: row.PierceLatitudeRad, PierceLongitudeRad: row.PierceLongitudeRad, SunFixedLongitudeRad: row.SunFixedLongitudeRad, VTECTECU: row.VTECTECU, MappingFactor: row.MappingFactor, STECTECU: row.STECTECU}
	}
	return out, rows, publicError(err)
}

// Orbit returns a copied optional radial/along-track/cross-track correction.
func (s *SSRCorrectionStore) Orbit(satellite string) (SSROrbitCorrection, bool, error) {
	if s == nil || s.handle == nil {
		return SSROrbitCorrection{}, false, ErrClosed
	}
	v, p, e := s.handle.Orbit(satellite)
	return SSROrbitCorrection{Source: SSRSource(v.Source), ProviderID: v.ProviderID, SolutionID: v.SolutionID, NavMessage: SSRNavigationMessage(v.NavMessage), HasNavigationMessageIndex: v.HasNavigationMessageIndex, NavigationMessageIndex: v.NavigationMessageIndex, IODE: v.IODE, HasIODCRC: v.HasIODCRC, IODCRC: v.IODCRC, IODSSR: v.IODSSR, Basis: SSROrbitBasis(v.Basis), CRSRegional: v.CRSRegional, ReferencePoint: SSRReferencePoint(v.ReferencePoint), RadialM: v.RadialM, AlongM: v.AlongM, CrossM: v.CrossM, RadialRateMPerS: v.RadialRateMPerS, AlongRateMPerS: v.AlongRateMPerS, CrossRateMPerS: v.CrossRateMPerS, RefEpochJ2000S: v.RefEpochJ2000S, TransmittedEpochJ2000S: v.TransmittedEpochJ2000S, UpdateIntervalS: v.UpdateIntervalS}, p, publicError(e)
}

// Clock returns a copied optional clock correction in metres and metre-based
// rates; reference epochs are J2000 seconds.
func (s *SSRCorrectionStore) Clock(satellite string) (SSRClockCorrection, bool, error) {
	if s == nil || s.handle == nil {
		return SSRClockCorrection{}, false, ErrClosed
	}
	v, p, e := s.handle.Clock(satellite)
	return SSRClockCorrection{Source: SSRSource(v.Source), ProviderID: v.ProviderID, SolutionID: v.SolutionID, IODSSR: v.IODSSR, NavMessage: SSRNavigationMessage(v.NavMessage), HasNavigationMessageIndex: v.HasNavigationMessageIndex, NavigationMessageIndex: v.NavigationMessageIndex, C0M: v.C0M, C1MPerS: v.C1MPerS, C2MPerS2: v.C2MPerS2, RefEpochJ2000S: v.RefEpochJ2000S, TransmittedEpochJ2000S: v.TransmittedEpochJ2000S, UpdateIntervalS: v.UpdateIntervalS, HasHighRate: v.HasHighRate, HighRateC0M: v.HighRateC0M, HighRateRefEpochJ2000S: v.HighRateRefEpochJ2000S, HighRateTransmittedEpochJ2000S: v.HighRateTransmittedEpochJ2000S, HighRateUpdateIntervalS: v.HighRateUpdateIntervalS}, p, publicError(e)
}

// CodeBias returns an optional code bias in metres for the explicit correction source.
func (s *SSRCorrectionStore) CodeBias(satellite string, source SSRSource, signalID uint8) (float64, bool, error) {
	if s == nil || s.handle == nil {
		return 0, false, ErrClosed
	}
	v, p, e := s.handle.CodeBias(satellite, uint32(source), signalID)
	return v, p, publicError(e)
}

// PhaseBias returns an optional phase bias in metres for the explicit correction source.
func (s *SSRCorrectionStore) PhaseBias(satellite string, source SSRSource, signalID uint8) (float64, bool, error) {
	if s == nil || s.handle == nil {
		return 0, false, ErrClosed
	}
	v, p, e := s.handle.PhaseBias(satellite, uint32(source), signalID)
	return v, p, publicError(e)
}

// URAIndex returns an optional SSR user-range-accuracy index.
func (s *SSRCorrectionStore) URAIndex(satellite string) (uint8, bool, error) {
	if s == nil || s.handle == nil {
		return 0, false, ErrClosed
	}
	v, p, e := s.handle.URA(satellite)
	return v, p, publicError(e)
}

// SSRMissingCorrectionAction selects behavior when an SSR correction is
// absent or stale.
type SSRMissingCorrectionAction uint32

const (
	// SSRDeclineMissingCorrection reports missing correction data.
	SSRDeclineMissingCorrection SSRMissingCorrectionAction = SSRMissingCorrectionAction(native.SSRMissingDeclineValue)
	// SSRFallbackToBroadcast uses the broadcast state when SSR is unavailable.
	SSRFallbackToBroadcast SSRMissingCorrectionAction = SSRMissingCorrectionAction(native.SSRMissingFallbackValue)
)

// CorrectedState returns an optional SSR-corrected ECEF position in metres and
// clock correction in seconds at a J2000 epoch.
func (s *SSRCorrectionStore) CorrectedState(b *BroadcastEphemeris, satellite string, tJ2000S, stalenessS float64, missing SSRMissingCorrectionAction, allowRegionalProvider bool, regionalProviderID uint16) ([3]float64, float64, bool, error) {
	if s == nil || s.handle == nil || b == nil || b.handle == nil {
		return [3]float64{}, 0, false, ErrClosed
	}
	if err := validateSSRMissingAction(missing); err != nil {
		return [3]float64{}, 0, false, err
	}
	p, c, present, e := s.handle.CorrectedState(b.handle, satellite, tJ2000S, stalenessS, uint32(missing), allowRegionalProvider, regionalProviderID)
	return p, c, present, publicError(e)
}

// SolveBroadcast solves one epoch through the native SSR-corrected broadcast
// route and returns a detached, value-oriented SPP solution. config.Models and
// the limits of config.Validation apply.
func (s *SSRCorrectionStore) SolveBroadcast(b *BroadcastEphemeris, config SPPConfig, stalenessS float64, missing SSRMissingCorrectionAction, allowRegionalProvider bool, regionalProviderID uint16) (SPPSolution, error) {
	if s == nil || s.handle == nil || b == nil || b.handle == nil {
		return SPPSolution{}, ErrClosed
	}
	if err := checkModes(anyUse, config); err != nil {
		return SPPSolution{}, err
	}
	if err := validateSSRMissingAction(missing); err != nil {
		return SPPSolution{}, err
	}
	if config.Models != (SPPModelOptions{}) || config.Validation != nil {
		return solveCorrectedBroadcast(EphemerisSourceFromSSR(b, s, stalenessS, missing, allowRegionalProvider, regionalProviderID, SSRCorrectionSizeStrict), config)
	}
	v, err := s.handle.SolveBroadcast(b.handle, nativeSPPConfig(config), stalenessS, uint32(missing), allowRegionalProvider, regionalProviderID)
	if err != nil {
		return SPPSolution{}, publicError(err)
	}
	return fromNativeSPPSolution(v), nil
}

// EphemerisSample samples SSR-corrected broadcast states over J2000 seconds.
func (s *SSRCorrectionStore) EphemerisSample(b *BroadcastEphemeris, satellites []string, stalenessS float64, missing SSRMissingCorrectionAction, allowRegionalProvider bool, regionalProviderID uint16, startJ2000S, stopJ2000S, stepS float64) ([]EphemerisSampleRow, error) {
	if s == nil || s.handle == nil || b == nil || b.handle == nil {
		return nil, ErrClosed
	}
	if err := validateSSRMissingAction(missing); err != nil {
		return nil, err
	}
	values, err := s.handle.EphemerisSample(b.handle, satellites, stalenessS, uint32(missing), allowRegionalProvider, regionalProviderID, startJ2000S, stopJ2000S, stepS)
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]EphemerisSampleRow, len(values))
	for i, value := range values {
		out[i] = fromNativeSample(value)
	}
	return out, nil
}
