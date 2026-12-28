package sidereon

import "sidereon.dev/go/v4/internal/native"

// ObservableIonosphereKind selects the ionospheric group-delay model applied
// by media-corrected batch observable prediction.
type ObservableIonosphereKind uint32

const (
	// ObservableIonosphereNone disables ionospheric group delay.
	ObservableIonosphereNone ObservableIonosphereKind = ObservableIonosphereKind(native.ObservableIonosphereKindNoneValue)
	// ObservableIonosphereBroadcastKlobuchar selects the broadcast GPS Klobuchar model.
	ObservableIonosphereBroadcastKlobuchar ObservableIonosphereKind = ObservableIonosphereKind(native.ObservableIonosphereKindBroadcastKlobucharValue)
	// ObservableIonosphereBroadcastGalileoNeQuickG selects the broadcast compact Galileo NeQuick-G model.
	ObservableIonosphereBroadcastGalileoNeQuickG ObservableIonosphereKind = ObservableIonosphereKind(native.ObservableIonosphereKindBroadcastGalileoNeQuickGValue)
	// ObservableIonosphereIONEX selects a parsed IONEX grid evaluated under the engine default slant policy.
	ObservableIonosphereIONEX ObservableIonosphereKind = ObservableIonosphereKind(native.ObservableIonosphereKindIONEXValue)
	// ObservableIonosphereIONEXWithPolicy selects a parsed IONEX grid evaluated under IONEXPolicy.
	ObservableIonosphereIONEXWithPolicy ObservableIonosphereKind = ObservableIonosphereKind(native.ObservableIonosphereKindIONEXWithPolicyValue)
)

// MediaPredictOptions configures media-corrected batch observable prediction.
// Initialize with DefaultMediaPredictOptions before overriding fields.
// A value stated for a troposphere or ionosphere model that is not selected is
// refused with StatusInvalidArgument and the name of its field.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type MediaPredictOptions struct {
	// Prediction configures geometric, light-time, Sagnac, and carrier options.
	Prediction ObservablesOptions
	// TroposphereEnabled enables Saastamoinen slant tropospheric delay.
	TroposphereEnabled bool
	// Met supplies surface meteorology when TroposphereEnabled is true.
	Met Met
	// TropoMappingModel selects Niell or VMF1 mapping when TroposphereEnabled is true.
	TropoMappingModel TropoMappingModel
	// TropoVMF1Ah is the site-wise VMF1 hydrostatic a coefficient when TropoMappingModel is TropoMappingModelVMF1.
	TropoVMF1Ah float64
	// TropoVMF1Aw is the site-wise VMF1 wet a coefficient when TropoMappingModel is TropoMappingModelVMF1.
	TropoVMF1Aw float64
	// IonosphereKind selects which ionospheric group-delay model to apply. The
	// zero value, ObservableIonosphereNone, applies IONEX when IONEX is non-nil
	// and nothing otherwise. A value that belongs to another model, or to a
	// troposphere that is off, is refused.
	IonosphereKind ObservableIonosphereKind
	// KlobucharAlpha holds GPS Klobuchar alpha coefficients a0..a3 when IonosphereKind is ObservableIonosphereBroadcastKlobuchar.
	KlobucharAlpha [4]float64
	// KlobucharBeta holds GPS Klobuchar beta coefficients b0..b3 when IonosphereKind is ObservableIonosphereBroadcastKlobuchar.
	KlobucharBeta [4]float64
	// GalileoNeQuickAI0 is the Galileo NeQuick-G ai0 coefficient when IonosphereKind is ObservableIonosphereBroadcastGalileoNeQuickG.
	GalileoNeQuickAI0 float64
	// GalileoNeQuickAI1 is the Galileo NeQuick-G ai1 coefficient when IonosphereKind is ObservableIonosphereBroadcastGalileoNeQuickG.
	GalileoNeQuickAI1 float64
	// GalileoNeQuickAI2 is the Galileo NeQuick-G ai2 coefficient when IonosphereKind is ObservableIonosphereBroadcastGalileoNeQuickG.
	GalileoNeQuickAI2 float64
	// IONEX is the live IONEX grid handle used when IonosphereKind is ObservableIonosphereIONEX or ObservableIonosphereIONEXWithPolicy.
	IONEX *IONEX
	// IONEXPolicy configures IONEX slant evaluation when IonosphereKind is ObservableIonosphereIONEXWithPolicy.
	IONEXPolicy IONEXSlantPolicy
}

// AppliedMediaCorrections holds the tropospheric, ionospheric, and combined
// slant range delays applied to a media-corrected observable prediction.
type AppliedMediaCorrections struct {
	// TroposphereM is the slant tropospheric delay in metres.
	TroposphereM float64
	// IonosphereM is the ionospheric group delay on the requested carrier in metres.
	IonosphereM float64
	// TotalM is the sum of TroposphereM and IonosphereM in metres.
	TotalM float64
}

// MediaPredictedObservables pairs a geometric observable prediction with its
// media-corrected range and delay breakdown.
type MediaPredictedObservables struct {
	// Prediction holds geometric range, range-rate, Doppler, clock, and sky-position observables.
	Prediction PredictedObservables
	// RangeM is the predicted range after adding Media delays in metres.
	RangeM float64
	// Media holds the tropospheric, ionospheric, and total delays applied to RangeM.
	Media AppliedMediaCorrections
}

// PredictedObservableRow holds one row from a polymorphic batch observable
// prediction. When OK is false, Error retains the per-row engine failure.
type PredictedObservableRow struct {
	// Observables holds the predicted geometric observables when OK is true.
	Observables PredictedObservables
	// OK reports whether prediction succeeded for this request.
	OK bool
	// Error retains the structured per-row failure when OK is false.
	Error *ObservableRowError
}

// MediaPredictedObservableRow holds one row from a media-corrected batch
// observable prediction. When OK is false, Error retains the per-row engine
// failure.
type MediaPredictedObservableRow struct {
	// Observables holds the geometric and media-corrected observables when OK is true.
	Observables MediaPredictedObservables
	// OK reports whether prediction succeeded for this request.
	OK bool
	// Error retains the structured per-row failure when OK is false.
	Error *ObservableRowError
}

// DefaultMediaPredictOptions returns engine defaults for media-corrected batch
// observable prediction (L1 carrier, light-time and Sagnac enabled, media
// corrections disabled).
func DefaultMediaPredictOptions() (MediaPredictOptions, error) {
	v, err := native.MediaPredictOptionsV1Init()
	if err != nil {
		return MediaPredictOptions{}, publicError(err)
	}
	return MediaPredictOptions{
		Prediction: ObservablesOptions{
			CarrierHz:    v.Prediction.CarrierHz,
			HasLightTime: true, LightTime: v.Prediction.LightTime,
			HasSagnac: true, Sagnac: v.Prediction.Sagnac,
		},
		TroposphereEnabled: v.TroposphereEnabled,
		Met: Met{
			PressureHPa:      v.Met.PressureHPa,
			TemperatureK:     v.Met.TemperatureK,
			RelativeHumidity: v.Met.RelativeHumidity,
		},
		TropoMappingModel: TropoMappingModel(v.TropoMappingModel),
		TropoVMF1Ah:       v.TropoVMF1Ah,
		TropoVMF1Aw:       v.TropoVMF1Aw,
		IonosphereKind:    ObservableIonosphereKind(v.IonosphereKind),
		KlobucharAlpha:    v.KlobucharAlpha,
		KlobucharBeta:     v.KlobucharBeta,
		GalileoNeQuickAI0: v.GalileoNeQuickAI0,
		GalileoNeQuickAI1: v.GalileoNeQuickAI1,
		GalileoNeQuickAI2: v.GalileoNeQuickAI2,
		IONEXPolicy: IONEXSlantPolicy{
			Coverage:     IONEXCoveragePolicy(v.IONEXPolicy.Coverage),
			MissingNodes: IONEXMissingNodePolicy(v.IONEXPolicy.MissingNodes),
			Mapping:      publicIONEXMappingPolicy(v.IONEXPolicy.Mapping),
		},
	}, nil
}

func nativePredictRequests(requests []PredictRequest) []native.NativePredictRequest {
	out := make([]native.NativePredictRequest, len(requests))
	for i, request := range requests {
		out[i] = native.NativePredictRequest{
			SatelliteID:  request.SatelliteID,
			ReceiverECEF: [3]float64{request.ReceiverECEF.X, request.ReceiverECEF.Y, request.ReceiverECEF.Z},
			TRxJ2000S:    request.TRxJ2000S,
		}
	}
	return out
}

// statesIONEXPolicy reports a policy other than the engine's default.
func (options MediaPredictOptions) statesIONEXPolicy() bool {
	defaults, ok := mediaPredictOptionsDefaults()
	return ok && nativeIONEXPolicy(options.IONEXPolicy) != nativeIONEXPolicy(defaults.IONEXPolicy)
}

func nativeMediaPredictOptions(options *MediaPredictOptions) (*native.NativeMediaPredictOptions, error) {
	if options == nil {
		return nil, nil
	}
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	options = mediaPredictOptionsDefaults.completePointer(options)
	var ionexHandle *native.Ionex
	if options.IONEX != nil {
		if options.IONEX.handle == nil {
			return nil, ErrClosed
		}
		ionexHandle = options.IONEX.handle
	}
	options.IonosphereKind = ionosphereOf(options.IonosphereKind, options.IONEX, options.statesIONEXPolicy())
	return &native.NativeMediaPredictOptions{
		Prediction: native.NativeObservablesOptions{
			CarrierHz: options.Prediction.CarrierHz,
			LightTime: options.Prediction.LightTime,
			Sagnac:    options.Prediction.Sagnac,
		},
		TroposphereEnabled: options.TroposphereEnabled,
		Met: native.Met{
			PressureHPa:      options.Met.PressureHPa,
			TemperatureK:     options.Met.TemperatureK,
			RelativeHumidity: options.Met.RelativeHumidity,
		},
		TropoMappingModel: uint32(options.TropoMappingModel),
		TropoVMF1Ah:       options.TropoVMF1Ah,
		TropoVMF1Aw:       options.TropoVMF1Aw,
		IonosphereKind:    uint32(options.IonosphereKind),
		KlobucharAlpha:    options.KlobucharAlpha,
		KlobucharBeta:     options.KlobucharBeta,
		GalileoNeQuickAI0: options.GalileoNeQuickAI0,
		GalileoNeQuickAI1: options.GalileoNeQuickAI1,
		GalileoNeQuickAI2: options.GalileoNeQuickAI2,
		IONEX:             ionexHandle,
		IONEXPolicy:       nativeIONEXPolicy(options.IONEXPolicy),
	}, nil
}

func publicMediaPredictedObservables(value native.NativeMediaPredictedObservables) MediaPredictedObservables {
	return MediaPredictedObservables{
		Prediction: fromNativePredicted(value.Prediction),
		RangeM:     value.RangeM,
		Media: AppliedMediaCorrections{
			TroposphereM: value.Media.TroposphereM,
			IonosphereM:  value.Media.IonosphereM,
			TotalM:       value.Media.TotalM,
		},
	}
}

func publicMediaPredictedObservableRows(rows []native.NativeMediaPredictedObservableRow) []MediaPredictedObservableRow {
	out := make([]MediaPredictedObservableRow, len(rows))
	for i, row := range rows {
		out[i] = MediaPredictedObservableRow{
			Observables: publicMediaPredictedObservables(row.Observables),
			OK:          row.OK,
			Error:       publicObservableRowError(row.Error),
		}
	}
	return out
}

// PredictObservablesBatchWithMedia computes media-corrected observables for
// many requests against this SP3 product. Pass nil options for engine defaults.
func (s *SP3) PredictObservablesBatchWithMedia(requests []PredictRequest, options *MediaPredictOptions) ([]MediaPredictedObservableRow, error) {
	if s == nil || s.handle == nil {
		return nil, ErrClosed
	}
	nativeOptions, err := nativeMediaPredictOptions(options)
	if err != nil {
		return nil, err
	}
	rows, err := s.handle.PredictObservablesBatchWithMedia(nativePredictRequests(requests), nativeOptions)
	if err != nil {
		return nil, publicError(err)
	}
	return publicMediaPredictedObservableRows(rows), nil
}

// PredictObservablesBatchWithMedia computes media-corrected observables for
// many requests against this broadcast ephemeris. Pass nil options for engine
// defaults.
func (b *BroadcastEphemeris) PredictObservablesBatchWithMedia(requests []PredictRequest, options *MediaPredictOptions) ([]MediaPredictedObservableRow, error) {
	if b == nil || b.handle == nil {
		return nil, ErrClosed
	}
	nativeOptions, err := nativeMediaPredictOptions(options)
	if err != nil {
		return nil, err
	}
	rows, err := b.handle.PredictObservablesBatchWithMedia(nativePredictRequests(requests), nativeOptions)
	if err != nil {
		return nil, publicError(err)
	}
	return publicMediaPredictedObservableRows(rows), nil
}

// PredictObservablesBatch computes geometric observables for many requests
// against any ephemeris source described by EphemerisSourceRef. Pass nil
// options for engine defaults.
func (r EphemerisSourceRef) PredictObservablesBatch(requests []PredictRequest, options *ObservablesOptions) ([]PredictedObservableRow, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	options = observablesOptionsDefaults.completePointer(options)
	src, err := nativeEphemerisSourceRef(r)
	if err != nil {
		return nil, err
	}
	var nativeOptions *native.NativeObservablesOptions
	if options != nil {
		nativeOptions = &native.NativeObservablesOptions{
			CarrierHz: options.CarrierHz,
			LightTime: options.LightTime,
			Sagnac:    options.Sagnac,
		}
	}
	rows, err := native.EphemerisSourcePredictObservablesBatch(src, nativePredictRequests(requests), nativeOptions)
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]PredictedObservableRow, len(rows))
	for i, row := range rows {
		out[i] = PredictedObservableRow{
			Observables: fromNativePredicted(row.Observables),
			OK:          row.OK,
			Error:       publicObservableRowError(row.Error),
		}
	}
	return out, nil
}

// PredictObservablesBatchWithMedia computes media-corrected observables for
// many requests against any ephemeris source described by EphemerisSourceRef.
// Pass nil options for engine defaults.
func (r EphemerisSourceRef) PredictObservablesBatchWithMedia(requests []PredictRequest, options *MediaPredictOptions) ([]MediaPredictedObservableRow, error) {
	src, err := nativeEphemerisSourceRef(r)
	if err != nil {
		return nil, err
	}
	nativeOptions, err := nativeMediaPredictOptions(options)
	if err != nil {
		return nil, err
	}
	rows, err := native.EphemerisSourcePredictObservablesBatchWithMedia(src, nativePredictRequests(requests), nativeOptions)
	if err != nil {
		return nil, publicError(err)
	}
	return publicMediaPredictedObservableRows(rows), nil
}
