package sidereon

import (
	"errors"
	"fmt"

	"sidereon.dev/go/v4/internal/native"
)

// GLONASSChannel supplies the FDMA channel used by the native ionosphere
// correction for one GLONASS slot.
type GLONASSChannel struct {
	// Slot is the GLONASS satellite slot; Channel is its FDMA channel number.
	Slot    uint8
	Channel int8
}

// SPPSolvePolicy controls native validation and coarse-search behavior.
type SPPSolvePolicy struct {
	// UseValidationOptions states a Validation that is zero. One that is not zero
	// applies without it. With both at zero the engine's default limits apply; for
	// none use SolutionValidationOptionsNone.
	// A CoarseSearchSeeds count that is not zero turns the coarse search on.
	UseValidationOptions bool
	Validation           SolutionValidationOptions
	CoarseSearchEnabled  bool
	CoarseSearchSeeds    uint64
}

// SPPInputsV2 exposes the extended SPP controls without retaining any native
// pointer. All observations and channel rows are copied by the solve call.
type SPPInputsV2 struct {
	// Base carries metre/second SPP observations and atmospheric settings.
	Base SPPConfig
	// Models selects QZSS clock and troposphere variants. Base.Models means the
	// same; two different values return StatusInvalidArgument.
	Models SPPModelOptions
	// BeidouKlobucharEnabled states BeiDou coefficients that are zero; others apply
	// without it. When none are stated, a solve over broadcast ephemeris takes the
	// BeiDou set of the navigation file that is valid at reception. Without such a
	// set, with sets of eight zeros only, and with other ephemeris sources, the GPS
	// coefficients apply to BeiDou.
	BeidouKlobucharEnabled bool
	// BeidouKlobucharAlpha and BeidouKlobucharBeta are optional coefficients.
	BeidouKlobucharAlpha, BeidouKlobucharBeta [4]float64
	// RobustEnabled selects robust weights with the defaults of a zero Robust. A
	// Robust that is not zero applies without it.
	RobustEnabled bool
	// Robust contains native robust-loss parameters in metres and iteration counts.
	Robust SPPRobustConfig
	Policy SPPSolvePolicy
	// GLONASSChannels gives the carriers of the GLONASS satellites. They count for
	// the ionosphere, or without Ionosphere for its share of the variances.
	GLONASSChannels []GLONASSChannel
}

// GalileoIonosphereModel selects the broadcast correction for Galileo pseudoranges.
type GalileoIonosphereModel uint32

const (
	// GalileoGPSKlobuchar applies the GPS Klobuchar set, whatever the navigation
	// product has.
	GalileoGPSKlobuchar GalileoIonosphereModel = iota
	// GalileoNeQuickG uses Galileo NeQuick-G (European Commission OS SIS ICD
	// Issue 1.2) along the slant ray with the epoch's GAL coefficients, and needs
	// them.
	GalileoNeQuickG
	// GalileoBroadcast uses NeQuick-G in an epoch where the navigation product has
	// GAL coefficients, and the GPS Klobuchar set in one without. It is the default.
	GalileoBroadcast
)

// UnsupportedGalileoIonosphereError reports a model selection that requires
// native support.
type UnsupportedGalileoIonosphereError struct {
	// Model is the requested Galileo ionosphere model.
	Model GalileoIonosphereModel
}

// Error returns the unsupported model diagnostic.
func (e *UnsupportedGalileoIonosphereError) Error() string {
	return fmt.Sprintf("sidereon: Galileo ionosphere model %d requires native support", e.Model)
}

// Unwrap returns errors.ErrUnsupported.
func (e *UnsupportedGalileoIonosphereError) Unwrap() error {
	return errors.ErrUnsupported
}

// RINEXSPPOptions controls native assembly and solving of RINEX epochs.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type RINEXSPPOptions struct {
	// Ionosphere, Troposphere, and InitialGuessEnabled select optional corrections.
	Ionosphere, Troposphere, InitialGuessEnabled bool
	// HasTroposphere reports that Troposphere is stated, also when it is false.
	// Otherwise the engine's default applies unless it is true.
	HasTroposphere bool
	// HasIonosphere reports that Ionosphere is stated, also when it is false.
	// Otherwise the engine's default applies unless it is true.
	HasIonosphere bool
	InitialGuess  [4]float64
	// PressureHPA, TemperatureK and RelativeHumidity are the weather at the
	// receiver, stated together; a humidity of 0 beside the other two is dry air.
	// See SPPConfig.PressureHPA.
	PressureHPA, TemperatureK, RelativeHumidity float64
	RobustEnabled                               bool
	Robust                                      SPPRobustConfig
	// Models selects QZSS clock and troposphere variants for RINEX solves.
	Models SPPModelOptions
}

// RINEXSPPOptionsV2 extends RINEXSPPOptions with Galileo model selection.
type RINEXSPPOptionsV2 struct {
	_ struct{}

	RINEXSPPOptions
	// GalileoIonosphere selects the ionosphere model for Galileo.
	GalileoIonosphere GalileoIonosphereModel
	// HasGalileoIonosphere states GalileoIonosphere when it is GalileoGPSKlobuchar,
	// its zero. Otherwise the default GalileoBroadcast applies to a zero.
	HasGalileoIonosphere bool
}

// WithGalileoIonosphere returns extended options with the selected Galileo model.
func (v RINEXSPPOptions) WithGalileoIonosphere(model GalileoIonosphereModel) RINEXSPPOptionsV2 {
	return RINEXSPPOptionsV2{RINEXSPPOptions: v, GalileoIonosphere: model, HasGalileoIonosphere: true}
}

func (options *RINEXSPPOptionsV2) split() (*RINEXSPPOptions, *GalileoIonosphereModel) {
	if options == nil {
		return nil, nil
	}
	model := options.galileoModel()
	return &options.RINEXSPPOptions, &model
}

// galileoModel returns the model that the options state, or the default.
func (options RINEXSPPOptionsV2) galileoModel() GalileoIonosphereModel {
	if options.GalileoIonosphere == GalileoGPSKlobuchar && !options.HasGalileoIonosphere {
		return GalileoBroadcast
	}
	return options.GalileoIonosphere
}

func (options *RINEXSPPOptions) nativeOptions() (*native.NativeRinexSPPOptions, error) {
	if options == nil {
		return nil, nil
	}
	v, err := nativeRinexSppOptions(*options)
	if err != nil {
		return nil, publicError(err)
	}
	return &v, nil
}

// RINEXSPPEpoch is detached RINEX-SPP epoch metadata.
type RINEXSPPEpoch struct {
	// Index and ObservationCount are native counts for the detached epoch.
	Index, ObservationCount int
	Epoch                   CivilDateTime
}

// SPPRejectedSatellite describes one native rejection reason.
type SPPRejectedSatellite struct {
	// SatelliteID identifies the rejected row; Reason is the native reason code.
	SatelliteID string
	Reason      uint32
}

// SPPRejectionReason identifies why a satellite was excluded from an SPP solve.
type SPPRejectionReason uint32

const (
	// SPPRejectionNoEphemeris marks unavailable broadcast state.
	SPPRejectionNoEphemeris SPPRejectionReason = 0
	// SPPRejectionLowElevation marks a row below the elevation mask.
	SPPRejectionLowElevation SPPRejectionReason = 1
	// SPPRejectionSBASWithdrawn marks an SBAS-withdrawn satellite.
	SPPRejectionSBASWithdrawn SPPRejectionReason = 2
	// SPPRejectionSBASIONOUncovered marks an uncovered SBAS ionosphere point.
	SPPRejectionSBASIONOUncovered SPPRejectionReason = 3
	// SPPRejectionIonosphereCarrierUnresolved marks an unavailable carrier.
	SPPRejectionIonosphereCarrierUnresolved SPPRejectionReason = 4
	// SPPRejectionSsrCorrectionExceedsLimit marks strict SSR-size refusal.
	SPPRejectionSsrCorrectionExceedsLimit SPPRejectionReason = 5
	// SPPRejectionNonFinitePseudorange identifies a NaN or infinite pseudorange.
	SPPRejectionNonFinitePseudorange SPPRejectionReason = 6
	// SPPRejectionNonPositivePseudorange identifies a zero or negative pseudorange.
	SPPRejectionNonPositivePseudorange SPPRejectionReason = 7
)

// SPPRejectedSatelliteV2 retains the exact strict-SSR correction magnitudes.
type SPPRejectedSatelliteV2 struct {
	SatelliteID    string
	Reason         SPPRejectionReason
	HasSize        bool
	OrbitM, ClockM float64
}

// SPPSystemClock is one detached per-constellation receiver clock.
type SPPSystemClock struct {
	// System identifies the constellation; ReceiverClockS is in seconds.
	System         GNSSSystem
	ReceiverClockS float64
}

// SPPSystemTDOP is one detached per-constellation time DOP.
type SPPSystemTDOP struct {
	// System identifies the constellation; TDOP is dimensionless.
	System GNSSSystem
	TDOP   float64
}

// SPPSolutionHandle owns a native solution and must not be copied after use.
type SPPSolutionHandle struct {
	_      noCopy
	handle *native.SppSolutionHandle
}

// RINEXSPPInputs owns assembled native epoch inputs.
type RINEXSPPInputs struct {
	_      noCopy
	handle *native.RinexSPPInputs
}

// RINEXSPPSolutions owns per-epoch RINEX-SPP results.
type RINEXSPPSolutions struct {
	_      noCopy
	handle *native.RinexSPPSolutions
}

// SPPBatch owns per-epoch batch results.
type SPPBatch struct {
	_      noCopy
	handle *native.SPPBatch
}

func publicSolvePolicy(v native.NativeSPPSolvePolicy) SPPSolvePolicy {
	limits := v.Validation
	return SPPSolvePolicy{UseValidationOptions: v.UseValidationOptions, Validation: SolutionValidationOptions{HasMaxGDOP: limits.MaxGDOPEnabled, MaxGDOP: limits.MaxGDOP, HasMaxPDOP: limits.MaxPDOPEnabled, MaxPDOP: limits.MaxPDOP, MinPlausibleRadiusM: limits.MinPlausibleRadiusM, MaxPlausibleRadiusM: limits.MaxPlausibleRadiusM, MaxConvergedResidualRMSM: limits.MaxConvergedResidualRMSM}, CoarseSearchEnabled: v.CoarseSearchEnabled, CoarseSearchSeeds: uint64(v.CoarseSearchSeeds)}
}

func nativeSolvePolicy(v SPPSolvePolicy) (native.NativeSPPSolvePolicy, error) {
	v = sppSolvePolicyDefaults.state(v)
	v.Validation = solutionValidationOptionsDefaults.complete(v.Validation)
	seeds, err := nativeCountToInt(v.CoarseSearchSeeds, "SPP coarse-search seeds")
	if err != nil {
		return native.NativeSPPSolvePolicy{}, err
	}
	return native.NativeSPPSolvePolicy{UseValidationOptions: v.UseValidationOptions, Validation: native.NativeSPPValidationOptions{MaxGDOPEnabled: v.Validation.HasMaxGDOP, MaxGDOP: v.Validation.MaxGDOP, MaxPDOPEnabled: v.Validation.HasMaxPDOP, MaxPDOP: v.Validation.MaxPDOP, MinPlausibleRadiusM: v.Validation.MinPlausibleRadiusM, MaxPlausibleRadiusM: v.Validation.MaxPlausibleRadiusM, MaxConvergedResidualRMSM: v.Validation.MaxConvergedResidualRMSM}, CoarseSearchEnabled: v.CoarseSearchEnabled, CoarseSearchSeeds: seeds}, nil
}
func nativeSppV2(v SPPInputsV2) (native.SppInputsV2, error) { return nativeSppV2For(anyUse, v) }

func nativeSppV2For(use string, v SPPInputsV2) (native.SppInputsV2, error) {
	if err := checkModes(use, v); err != nil {
		return native.SppInputsV2{}, err
	}
	v = sppInputsV2Defaults.state(v)
	if v.Base.Validation != nil {
		validation := solutionValidationOptionsDefaults.complete(*v.Base.Validation)
		policy := solutionValidationOptionsDefaults.complete(v.Policy.Validation)
		defaults, _ := sppSolvePolicyDefaults()
		if v.Policy.UseValidationOptions && *v.Base.Validation != (SolutionValidationOptions{}) && policy != validation && policy != solutionValidationOptionsDefaults.complete(defaults.Validation) {
			return native.SppInputsV2{}, refusedArgument("conflicting validation limits in SPPInputsV2.Policy.Validation and Base.Validation")
		}
		if !v.Policy.UseValidationOptions || *v.Base.Validation != (SolutionValidationOptions{}) {
			v.Policy.UseValidationOptions = true
			v.Policy.Validation = validation
		}
		v.Base.Validation = nil
	}
	if inner := v.Base.Models; inner != (SPPModelOptions{}) {
		if v.Models != (SPPModelOptions{}) && v.Models != inner {
			return native.SppInputsV2{}, &StatusError{Code: StatusInvalidArgument, Text: "invalid argument", Detail: "conflicting model options in SPPInputsV2.Models and Base.Models"}
		}
		v.Models = inner
	}
	if err := refuseRepeatedSlots(v.GLONASSChannels); err != nil {
		return native.SppInputsV2{}, err
	}
	channels := make([]native.NativeGlonassChannel, len(v.GLONASSChannels))
	for i, x := range v.GLONASSChannels {
		channels[i] = native.NativeGlonassChannel{Slot: x.Slot, Channel: x.Channel}
	}
	robust, err := nativeRobustConfig(v.Robust)
	if err != nil {
		return native.SppInputsV2{}, err
	}
	policy, err := nativeSolvePolicy(v.Policy)
	if err != nil {
		return native.SppInputsV2{}, err
	}
	return native.SppInputsV2{Base: nativeSPPConfig(v.Base), Models: native.NativeSPPModelOptions{QZSSClock: uint32(v.Models.QZSSClock), TroposphereModel: uint32(v.Models.TroposphereModel)}, BeidouEnabled: v.BeidouKlobucharEnabled, BeidouAlpha: v.BeidouKlobucharAlpha, BeidouBeta: v.BeidouKlobucharBeta, RobustEnabled: v.RobustEnabled, Robust: robust, Policy: policy, GlonassChannels: channels}, nil
}

// SolveSPPV2AtExactEpoch preserves the receive-epoch representation through the native solve.
func SolveSPPV2AtExactEpoch(sp3 *SP3, input SPPInputsV2, receiveEpoch *ExactEpoch) (*SPPSolutionHandle, error) {
	if sp3 == nil || sp3.handle == nil || receiveEpoch == nil || receiveEpoch.handle == nil {
		return nil, ErrClosed
	}
	nativeInput, err := nativeSppV2(input)
	if err != nil {
		return nil, publicError(err)
	}
	result, err := native.SolveSPPV2AtExactEpoch(sp3.handle, nativeInput, receiveEpoch.handle)
	if err != nil {
		return nil, publicError(err)
	}
	return &SPPSolutionHandle{handle: result}, nil
}
func nativeRinexSppOptions(v RINEXSPPOptions) (native.NativeRinexSPPOptions, error) {
	if err := checkModes(anyUse, v); err != nil {
		return native.NativeRinexSPPOptions{}, err
	}
	v = rinexsppOptionsDefaults.complete(v)
	robust, err := nativeRobustConfig(v.Robust)
	if err != nil {
		return native.NativeRinexSPPOptions{}, err
	}
	return native.NativeRinexSPPOptions{Ionosphere: v.Ionosphere, Troposphere: v.Troposphere, InitialGuessEnabled: v.InitialGuessEnabled, InitialGuess: v.InitialGuess, PressureHPA: v.PressureHPA, TemperatureK: v.TemperatureK, RelativeHumidity: v.RelativeHumidity, RobustEnabled: v.RobustEnabled, Robust: robust, Models: native.NativeSPPModelOptions{QZSSClock: uint32(v.Models.QZSSClock), TroposphereModel: uint32(v.Models.TroposphereModel)}}, nil
}
func publicRinexEpoch(v native.NativeRinexSPPEpoch) RINEXSPPEpoch {
	return RINEXSPPEpoch{Index: v.Index, ObservationCount: v.ObservationCount, Epoch: civilFromNative(v.Epoch)}
}
func publicSppV2(v native.SppInputsV2) (SPPInputsV2, error) {
	maxOuter, err := nativeCountToInt(v.Robust.MaxOuter, "SPP robust max outer")
	if err != nil {
		return SPPInputsV2{}, err
	}
	seeds, err := nativeCountToInt(uint64(v.Policy.CoarseSearchSeeds), "SPP coarse-search seeds")
	if err != nil {
		return SPPInputsV2{}, err
	}
	out := SPPInputsV2{Base: SPPConfig{TRxJ2000S: v.Base.TRxJ2000S, TRxSecondOfDayS: v.Base.TRxSecondOfDayS, DayOfYear: v.Base.DayOfYear, InitialGuess: v.Base.InitialGuess, Ionosphere: v.Base.Ionosphere, Troposphere: v.Base.Troposphere, WithGeodetic: v.Base.WithGeodetic, KlobucharAlpha: v.Base.KlobucharAlpha, KlobucharBeta: v.Base.KlobucharBeta, PressureHPA: v.Base.PressureHPA, TemperatureK: v.Base.TemperatureK, RelativeHumidity: v.Base.RelativeHumidity, PseudorangeCode: PseudorangeCode(v.Base.PseudorangeCode)}, Models: SPPModelOptions{QZSSClock: QZSSClock(v.Models.QZSSClock), TroposphereModel: TroposphereModel(v.Models.TroposphereModel)}, BeidouKlobucharEnabled: v.BeidouEnabled, BeidouKlobucharAlpha: v.BeidouAlpha, BeidouKlobucharBeta: v.BeidouBeta, RobustEnabled: v.RobustEnabled, Robust: SPPRobustConfig{HasHuberK: true, HuberK: v.Robust.HuberK, ScaleFloorM: v.Robust.ScaleFloorM, MaxOuter: maxOuter, OuterToleranceM: v.Robust.OuterToleranceM}, Policy: SPPSolvePolicy{UseValidationOptions: v.Policy.UseValidationOptions, CoarseSearchEnabled: v.Policy.CoarseSearchEnabled, CoarseSearchSeeds: uint64(seeds)}}
	out.Base.Observations = make([]SPPObservation, len(v.Base.Observations))
	for i, x := range v.Base.Observations {
		out.Base.Observations[i] = SPPObservation{SatelliteID: x.SatelliteID, PseudorangeM: x.PseudorangeM}
	}
	for _, x := range v.GlonassChannels {
		out.GLONASSChannels = append(out.GLONASSChannels, GLONASSChannel{Slot: x.Slot, Channel: x.Channel})
	}
	out.Policy.Validation = SolutionValidationOptions{HasMaxGDOP: v.Policy.Validation.MaxGDOPEnabled, MaxGDOP: v.Policy.Validation.MaxGDOP, HasMaxPDOP: v.Policy.Validation.MaxPDOPEnabled, MaxPDOP: v.Policy.Validation.MaxPDOP, MinPlausibleRadiusM: v.Policy.Validation.MinPlausibleRadiusM, MaxPlausibleRadiusM: v.Policy.Validation.MaxPlausibleRadiusM, MaxConvergedResidualRMSM: v.Policy.Validation.MaxConvergedResidualRMSM}
	return out, nil
}

// RINEXSPPOptionsInit returns C's RINEX-SPP defaults.
func RINEXSPPOptionsInit() (RINEXSPPOptions, error) {
	v, e := native.RINEXSPPOptionsInit()
	if e != nil {
		return RINEXSPPOptions{}, publicError(e)
	}
	maxOuter, err := nativeCountToInt(v.Robust.MaxOuter, "RINEX SPP robust max outer")
	if err != nil {
		return RINEXSPPOptions{}, err
	}
	return RINEXSPPOptions{HasIonosphere: true, Ionosphere: v.Ionosphere, HasTroposphere: true, Troposphere: v.Troposphere, InitialGuessEnabled: v.InitialGuessEnabled, InitialGuess: v.InitialGuess, PressureHPA: v.PressureHPA, TemperatureK: v.TemperatureK, RelativeHumidity: v.RelativeHumidity, RobustEnabled: v.RobustEnabled, Robust: SPPRobustConfig{HasHuberK: true, HuberK: v.Robust.HuberK, ScaleFloorM: v.Robust.ScaleFloorM, MaxOuter: maxOuter, OuterToleranceM: v.Robust.OuterToleranceM}}, nil
}

// SPPInputsV2Init returns C's V2 defaults.
func SPPInputsV2Init() (SPPInputsV2, error) {
	v, e := native.SPPInputsV2Init()
	if e != nil {
		return SPPInputsV2{}, publicError(e)
	}
	return publicSppV2(v)
}

// Close releases assembled RINEX SPP inputs and is idempotent.
func (r *RINEXSPPInputs) Close() error {
	if r == nil || r.handle == nil {
		return nil
	}
	return publicError(r.handle.Close())
}

// Count returns the number of assembled RINEX epochs.
func (r *RINEXSPPInputs) Count() (int, error) {
	if r == nil || r.handle == nil {
		return 0, ErrClosed
	}
	v, e := r.handle.Count()
	return v, publicError(e)
}

// Epoch returns detached metadata for one assembled RINEX epoch.
func (r *RINEXSPPInputs) Epoch(i int) (RINEXSPPEpoch, error) {
	if r == nil || r.handle == nil {
		return RINEXSPPEpoch{}, ErrClosed
	}
	v, e := r.handle.Epoch(i)
	return publicRinexEpoch(v), publicError(e)
}

// withoutUnusedData clears the data and the models of a correction that is off.
func withoutUnusedData(v SPPInputsV2) SPPInputsV2 {
	var none SPPInputsV2
	if !v.Base.Ionosphere {
		v.Base.KlobucharAlpha, v.Base.KlobucharBeta = none.Base.KlobucharAlpha, none.Base.KlobucharBeta
		v.BeidouKlobucharEnabled, v.BeidouKlobucharAlpha, v.BeidouKlobucharBeta = false, none.BeidouKlobucharAlpha, none.BeidouKlobucharBeta
	}
	if !v.Base.Troposphere {
		v.Base.PressureHPA, v.Base.TemperatureK, v.Base.RelativeHumidity = 0, 0, 0
		v.Models.TroposphereModel = none.Models.TroposphereModel
	}
	return v
}

// EpochInputs returns detached V2 inputs for one assembled RINEX epoch, with
// the QZSS clock and troposphere model of the assembly options in Models. They
// hold no ionosphere coefficients when the epoch was assembled without the
// ionosphere correction, and no weather or troposphere model when it was
// assembled without the troposphere correction.
// Read retained Galileo NeQuick-G coefficients with GalileoNeQuick and
// apply them with Solve.
func (r *RINEXSPPInputs) EpochInputs(i int) (SPPInputsV2, error) {
	if r == nil || r.handle == nil {
		return SPPInputsV2{}, ErrClosed
	}
	v, e := r.handle.EpochInputs(i)
	if e != nil {
		return SPPInputsV2{}, publicError(e)
	}
	out, e := publicSppV2(v)
	if e != nil {
		return SPPInputsV2{}, e
	}
	complete, e := r.handle.EpochInputsV3(i)
	if e != nil {
		return SPPInputsV2{}, publicError(e)
	}
	models := complete.Base.Models
	out.Models = SPPModelOptions{QZSSClock: QZSSClock(models.QZSSClock), TroposphereModel: TroposphereModel(models.TroposphereModel)}
	return withoutUnusedData(out), nil
}

// EpochInputsV3 returns detached V3 inputs for one assembled RINEX epoch: the
// fields of EpochInputs together with the epoch's Galileo NeQuick-G
// coefficients (GalileoNeQuickEnabled and GalileoNeQuick), and the QZSS clock
// and troposphere model of the assembly options in Base.Models. As in
// EpochInputs, the data and the model of a correction that is off are left out.
// Models and SBASIono are nil. Passing the result to SolveSPPV3 solves the epoch as the
// assembly configured it. An index outside the assembled epochs returns
// StatusInvalidArgument; a closed handle returns ErrClosed.
func (r *RINEXSPPInputs) EpochInputsV3(i int) (SPPInputsV3, error) {
	if r == nil || r.handle == nil {
		return SPPInputsV3{}, ErrClosed
	}
	v, e := r.handle.EpochInputsV3(i)
	if e != nil {
		return SPPInputsV3{}, publicError(e)
	}
	out, e := publicSppV3(v)
	out.Base = withoutUnusedData(out.Base)
	if !out.Base.Base.Ionosphere {
		out.GalileoNeQuickEnabled, out.GalileoNeQuick = false, GalileoNeQuickCoeffs{}
	}
	return out, e
}

// Close releases RINEX SPP solutions and is idempotent.
func (r *RINEXSPPSolutions) Close() error {
	if r == nil || r.handle == nil {
		return nil
	}
	return publicError(r.handle.Close())
}

// Count returns the number of RINEX SPP solution epochs.
func (r *RINEXSPPSolutions) Count() (int, error) {
	if r == nil || r.handle == nil {
		return 0, ErrClosed
	}
	v, e := r.handle.Count()
	return v, publicError(e)
}

// Epoch returns detached metadata for one solution epoch.
func (r *RINEXSPPSolutions) Epoch(i int) (RINEXSPPEpoch, error) {
	if r == nil || r.handle == nil {
		return RINEXSPPEpoch{}, ErrClosed
	}
	v, e := r.handle.Epoch(i)
	return publicRinexEpoch(v), publicError(e)
}

// SolutionOK reports whether one RINEX epoch solved successfully.
func (r *RINEXSPPSolutions) SolutionOK(i int) (bool, error) {
	if r == nil || r.handle == nil {
		return false, ErrClosed
	}
	v, e := r.handle.SolutionOK(i)
	return v, publicError(e)
}

// SolutionError returns native error text for one failed epoch.
func (r *RINEXSPPSolutions) SolutionError(i int) (string, error) {
	if r == nil || r.handle == nil {
		return "", ErrClosed
	}
	v, e := r.handle.SolutionError(i)
	return v, publicError(e)
}

// EngineError returns the structured native error for one failed RINEX epoch.
// It returns nil, nil for a successful epoch and preserves partial capture
// details alongside any diagnostic error.
func (r *RINEXSPPSolutions) EngineError(i int) (*EngineError, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	v, e := r.handle.EngineError(i)
	if e != nil {
		return publicEngineError(v), publicError(e)
	}
	if v == nil {
		return nil, nil
	}
	return publicEngineError(v), nil
}

// Solution returns an owning handle for one successful epoch.
func (r *RINEXSPPSolutions) Solution(i int) (*SPPSolutionHandle, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	v, e := r.handle.Solution(i)
	if e != nil {
		return nil, publicError(e)
	}
	return &SPPSolutionHandle{handle: v}, nil
}

// Close releases batch results and is idempotent.
func (b *SPPBatch) Close() error {
	if b == nil || b.handle == nil {
		return nil
	}
	return publicError(b.handle.Close())
}

// Count returns the number of SPP batch epochs.
func (b *SPPBatch) Count() (int, error) {
	if b == nil || b.handle == nil {
		return 0, ErrClosed
	}
	v, e := b.handle.Count()
	return v, publicError(e)
}

// EpochOK reports whether one batch epoch solved successfully.
func (b *SPPBatch) EpochOK(i int) (bool, error) {
	if b == nil || b.handle == nil {
		return false, ErrClosed
	}
	v, e := b.handle.EpochOK(i)
	return v, publicError(e)
}

// Error returns native error text for one failed batch epoch.
func (b *SPPBatch) Error(i int) (string, error) {
	if b == nil || b.handle == nil {
		return "", ErrClosed
	}
	v, e := b.handle.Error(i)
	return v, publicError(e)
}

// EngineError returns the structured engine error for one failed batch epoch.
// Returns nil, nil if the epoch solved successfully. If secondary diagnostic
// capture or JSON payload decoding encounters an error, a partial EngineError
// record is returned alongside the non-nil error according to the partial-record contract.
func (b *SPPBatch) EngineError(i int) (*EngineError, error) {
	if b == nil || b.handle == nil {
		return nil, ErrClosed
	}
	v, e := b.handle.EngineError(i)
	if e != nil {
		return publicEngineError(v), publicError(e)
	}
	if v == nil {
		return nil, nil
	}
	return publicEngineError(v), nil
}

// Solution returns an owning handle for one successful batch epoch.
func (b *SPPBatch) Solution(i int) (*SPPSolutionHandle, error) {
	if b == nil || b.handle == nil {
		return nil, ErrClosed
	}
	v, e := b.handle.Solution(i)
	if e != nil {
		return nil, publicError(e)
	}
	return &SPPSolutionHandle{handle: v}, nil
}

// Close releases the SPP solution and is idempotent.
func (s *SPPSolutionHandle) Close() error {
	if s == nil || s.handle == nil {
		return nil
	}
	return publicError(s.handle.Close())
}

// Solution returns the detached position/time solution.
func (s *SPPSolutionHandle) Solution() (SPPSolution, error) {
	if s == nil || s.handle == nil {
		return SPPSolution{}, ErrClosed
	}
	v, e := s.handle.Solution()
	return publicSPPSolution(v), publicError(e)
}

// PositionCovarianceECEFM2 returns ECEF position covariance in square metres.
func (s *SPPSolutionHandle) PositionCovarianceECEFM2() ([9]float64, error) {
	if s == nil || s.handle == nil {
		return [9]float64{}, ErrClosed
	}
	v, e := s.handle.CovarianceECEFM2()
	return v, publicError(e)
}

// PositionCovarianceENUM2 returns ENU position covariance in square metres.
func (s *SPPSolutionHandle) PositionCovarianceENUM2() ([9]float64, error) {
	if s == nil || s.handle == nil {
		return [9]float64{}, ErrClosed
	}
	v, e := s.handle.CovarianceENUM2()
	return v, publicError(e)
}

// RejectedSatellites returns every satellite that the solve rejected, with its
// reason as an SPPRejectionReason. RejectedSatellitesV2 has the size of a
// correction beside the reason.
func (s *SPPSolutionHandle) RejectedSatellites() ([]SPPRejectedSatellite, error) {
	values, err := s.RejectedSatellitesV2()
	if err != nil {
		return nil, err
	}
	out := make([]SPPRejectedSatellite, len(values))
	for i, value := range values {
		out[i] = SPPRejectedSatellite{SatelliteID: value.SatelliteID, Reason: uint32(value.Reason)}
	}
	return out, nil
}

// RejectedSatellitesV2 returns rejected rows with optional strict-SSR sizes.
func (s *SPPSolutionHandle) RejectedSatellitesV2() ([]SPPRejectedSatelliteV2, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	values, err := s.handle.RejectedSatellitesV2()
	if err != nil {
		return nil, publicError(err)
	}
	result := sppRejectedSatellitesV2FromNative(values)
	return result, nil
}

func sppRejectedSatellitesV2FromNative(values []native.NativeSPPRejectedSatelliteV2) []SPPRejectedSatelliteV2 {
	result := make([]SPPRejectedSatelliteV2, len(values))
	for index, value := range values {
		result[index] = SPPRejectedSatelliteV2{SatelliteID: value.SatelliteID, Reason: SPPRejectionReason(value.Reason), HasSize: value.HasSize, OrbitM: value.OrbitM, ClockM: value.ClockM}
	}
	return result
}

// ReceiverClockDriftSS returns receiver clock drift in seconds per second.
func (s *SPPSolutionHandle) ReceiverClockDriftSS() (float64, bool, error) {
	if s == nil || s.handle == nil {
		return 0, false, ErrClosed
	}
	v, p, e := s.handle.ReceiverClockDrift()
	return v, p, publicError(e)
}

// SystemClocks returns detached per-constellation receiver clocks in seconds.
func (s *SPPSolutionHandle) SystemClocks() ([]SPPSystemClock, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	v, e := s.handle.SystemClocks()
	if e != nil {
		return nil, publicError(e)
	}
	out := make([]SPPSystemClock, len(v))
	for i, x := range v {
		out[i] = SPPSystemClock{System: GNSSSystem(x.System), ReceiverClockS: x.ReceiverS}
	}
	return out, nil
}

// SystemTDOPs returns detached per-constellation time DOP values.
func (s *SPPSolutionHandle) SystemTDOPs() ([]SPPSystemTDOP, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	v, e := s.handle.SystemTDOPs()
	if e != nil {
		return nil, publicError(e)
	}
	out := make([]SPPSystemTDOP, len(v))
	for i, x := range v {
		out[i] = SPPSystemTDOP{System: GNSSSystem(x.System), TDOP: x.TDOP}
	}
	return out, nil
}

// SolveSPPV2 solves one extended SPP epoch through the native solver.
func SolveSPPV2(sp3 *SP3, input SPPInputsV2) (*SPPSolutionHandle, error) {
	if sp3 == nil || sp3.handle == nil {
		return nil, ErrClosed
	}
	ninput, e := nativeSppV2(input)
	if e != nil {
		return nil, publicError(e)
	}
	v, e := native.SolveSPPV2(sp3.handle, ninput)
	if e != nil {
		return nil, publicError(e)
	}
	return &SPPSolutionHandle{handle: v}, nil
}

// SolveSPPBatchSerial solves SPP epochs serially through the native solver, each
// with its own models.
// policy applies to the epochs that state no limits and no coarse search of
// their own; two different policies for an epoch return StatusInvalidArgument.
func SolveSPPBatchSerial(sp3 *SP3, inputs []SPPInputsV2, withGeodetic bool, policy SPPSolvePolicy) (*SPPBatch, error) {
	return solveSPPBatch(sp3, inputs, withGeodetic, false, policy)
}

func solveSPPBatch(sp3 *SP3, inputs []SPPInputsV2, withGeodetic, parallel bool, policy SPPSolvePolicy) (*SPPBatch, error) {
	if sp3 == nil || sp3.handle == nil {
		return nil, ErrClosed
	}
	values, complete, models := make([]native.SppInputsV2, len(inputs)), make([]native.SppInputsV3, len(inputs)), false
	for i, x := range inputs {
		value, e := nativeSppV2(x)
		if e != nil {
			return nil, publicError(e)
		}
		values[i], complete[i], models = value, nativeSppV3FromV2(value), models || hasModels(value)
	}
	npolicy, e := nativeSolvePolicy(policy)
	if e != nil {
		return nil, publicError(e)
	}
	var v *native.SPPBatch
	switch {
	case models: // only the V3 calls take them
		v, e = native.SolveSPPBatchV3(sp3.handle, complete, withGeodetic, parallel, npolicy, native.NequickGArithmeticExact)
	case parallel:
		v, e = native.SolveSPPBatchParallel(sp3.handle, values, withGeodetic, npolicy)
	default:
		v, e = native.SolveSPPBatchSerial(sp3.handle, values, withGeodetic, npolicy)
	}
	if e != nil {
		return nil, publicError(e)
	}
	return &SPPBatch{handle: v}, nil
}

// SolveSPPBatchV2Serial solves rows serially while preserving all per-row V2 controls.
func SolveSPPBatchV2Serial(sp3 *SP3, inputs []SPPInputsV2) (*SPPBatch, error) {
	if sp3 == nil || sp3.handle == nil {
		return nil, ErrClosed
	}
	values := make([]native.SppInputsV2, len(inputs))
	for i, x := range inputs {
		value, err := nativeSppV2(x)
		if err != nil {
			return nil, publicError(err)
		}
		values[i] = value
	}
	v, err := native.SolveSPPBatchV2Serial(sp3.handle, values)
	if err != nil {
		return nil, publicError(err)
	}
	return &SPPBatch{handle: v}, nil
}

// SolveSPPBatchParallel is SolveSPPBatchSerial solved in parallel.
func SolveSPPBatchParallel(sp3 *SP3, inputs []SPPInputsV2, withGeodetic bool, policy SPPSolvePolicy) (*SPPBatch, error) {
	return solveSPPBatch(sp3, inputs, withGeodetic, true, policy)
}

func hasModels(input native.SppInputsV2) bool {
	return input.Models != (native.NativeSPPModelOptions{})
}

// nativeSppV3FromV2 passes V2 inputs to a call that also takes the models.
func nativeSppV3FromV2(input native.SppInputsV2) native.SppInputsV3 {
	return native.SppInputsV3{Base: input, PseudorangeCode: input.Base.PseudorangeCode}
}

// SolveSPPWithDopplerVelocity solves SPP and Doppler velocity together with
// the native default Earth rotation of the Doppler rows. input.Models, the
// limits of input.Policy and its coarse search apply to the position; a
// position they refuse returns an error and no solution. A policy equal to
// that of SPPInputsV2Init states nothing: the engine's default limits apply.
func SolveSPPWithDopplerVelocity(sp3 *SP3, input SPPInputsV2, rows []SPPDopplerObservation) (SPPDopplerSolution, error) {
	if sp3 == nil || sp3.handle == nil {
		return SPPDopplerSolution{}, ErrClosed
	}
	values := nativeDopplerRows(rows)
	ninput, e := nativeSppV2(input)
	if e != nil {
		return SPPDopplerSolution{}, publicError(e)
	}
	var v native.NativeSppDopplerResult
	if hasModels(ninput) {
		v, e = native.SolveSPPWithDopplerV3(sp3.handle, nativeSppV3FromV2(ninput), values, nil, native.NequickGArithmeticExact)
	} else {
		v, e = native.SolveSPPWithDoppler(sp3.handle, ninput, values)
	}
	if e != nil {
		return SPPDopplerSolution{}, publicError(e)
	}
	return publicSPPDopplerSolution(v), nil
}

// SolveSPPFromRINEXObs assembles and solves native RINEX SPP epochs.
func SolveSPPFromRINEXObs(broadcast *BroadcastEphemeris, obs *RINEXObservation, options *RINEXSPPOptions, withGeodetic bool, policy *SPPSolvePolicy) (*RINEXSPPSolutions, error) {
	return solveSPPFromRINEXObs(broadcast, obs, options, nil, withGeodetic, policy, NequickGArithmeticExact)
}

// SolveSPPFromRINEXObsV2 assembles and solves epochs with the selected Galileo model.
func SolveSPPFromRINEXObsV2(broadcast *BroadcastEphemeris, obs *RINEXObservation, options *RINEXSPPOptionsV2, withGeodetic bool, policy *SPPSolvePolicy) (*RINEXSPPSolutions, error) {
	return SolveSPPFromRINEXObsV2WithNequickGArithmetic(broadcast, obs, options, withGeodetic, policy, NequickGArithmeticExact)
}

// SolveSPPFromRINEXObsV2WithNequickGArithmetic is SolveSPPFromRINEXObsV2 with
// the NeQuick-G arithmetic given by nequickGArithmetic. The choice applies
// where Ionosphere corrects Galileo satellites with
// GalileoNeQuickG or with the coefficients of the navigation product, which the default
// GalileoBroadcast takes. Otherwise NequickGArithmeticFast is refused. An unknown value
// returns StatusInvalidArgument.
func SolveSPPFromRINEXObsV2WithNequickGArithmetic(broadcast *BroadcastEphemeris, obs *RINEXObservation, options *RINEXSPPOptionsV2, withGeodetic bool, policy *SPPSolvePolicy, nequickGArithmetic NequickGArithmetic) (*RINEXSPPSolutions, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	base, model := options.split()
	return solveSPPFromRINEXObs(broadcast, obs, base, model, withGeodetic, policy, nequickGArithmetic)
}

func solveSPPFromRINEXObs(broadcast *BroadcastEphemeris, obs *RINEXObservation, options *RINEXSPPOptions, model *GalileoIonosphereModel, withGeodetic bool, policy *SPPSolvePolicy, nequickGArithmetic NequickGArithmetic) (*RINEXSPPSolutions, error) {
	if broadcast == nil || broadcast.handle == nil || obs == nil || obs.handle == nil {
		return nil, ErrClosed
	}
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	no, err := options.nativeOptions()
	if err != nil {
		return nil, err
	}
	var np *native.NativeSPPSolvePolicy
	if policy != nil {
		v, e := nativeSolvePolicy(*policy)
		if e != nil {
			return nil, publicError(e)
		}
		np = &v
	}
	v, e := solveRINEXSPP(broadcast.handle, obs.handle, no, model, withGeodetic, np, uint32(nequickGArithmetic))
	if e != nil {
		return nil, publicError(e)
	}
	return &RINEXSPPSolutions{handle: v}, nil
}

// SPPInputsFromRINEXObs assembles native SPP inputs from RINEX observations.
func SPPInputsFromRINEXObs(obs *RINEXObservation, broadcast *BroadcastEphemeris, options *RINEXSPPOptions) (*RINEXSPPInputs, error) {
	return sppInputsFromRINEXObs(obs, broadcast, options, nil)
}

// SPPInputsFromRINEXObsV2 assembles epochs with the selected Galileo model.
func SPPInputsFromRINEXObsV2(obs *RINEXObservation, broadcast *BroadcastEphemeris, options *RINEXSPPOptionsV2) (*RINEXSPPInputs, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	base, model := options.split()
	return sppInputsFromRINEXObs(obs, broadcast, base, model)
}

func sppInputsFromRINEXObs(obs *RINEXObservation, broadcast *BroadcastEphemeris, options *RINEXSPPOptions, model *GalileoIonosphereModel) (*RINEXSPPInputs, error) {
	if broadcast == nil || broadcast.handle == nil || obs == nil || obs.handle == nil {
		return nil, ErrClosed
	}
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	no, err := options.nativeOptions()
	if err != nil {
		return nil, err
	}
	v, e := assembleRINEXSPP(obs.handle, broadcast.handle, no, model)
	if e != nil {
		return nil, publicError(e)
	}
	return &RINEXSPPInputs{handle: v}, nil
}

// Policy contains native validation and coarse-search options.
// GLONASSChannels gives the carriers of the GLONASS satellites, also without
// Ionosphere, where they count for the variances.
// InitialGuess is an ECEF/geodetic native initial state in metres as configured.
// PressureHPA, TemperatureK, and RelativeHumidity are atmospheric inputs.
// A Robust that is not zero applies without RobustEnabled.
