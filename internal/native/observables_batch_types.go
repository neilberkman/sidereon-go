package native

const (
	ObservableIonosphereKindNoneValue                     uint32 = 0
	ObservableIonosphereKindBroadcastKlobucharValue       uint32 = 1
	ObservableIonosphereKindBroadcastGalileoNeQuickGValue uint32 = 2
	ObservableIonosphereKindIONEXValue                    uint32 = 3
	ObservableIonosphereKindIONEXWithPolicyValue          uint32 = 4
)

// NativeMediaPredictOptions configures media-corrected batch observable prediction.
type NativeMediaPredictOptions struct {
	Prediction         NativeObservablesOptions
	TroposphereEnabled bool
	Met                Met
	TropoMappingModel  uint32
	TropoVMF1Ah        float64
	TropoVMF1Aw        float64
	IonosphereKind     uint32
	KlobucharAlpha     [4]float64
	KlobucharBeta      [4]float64
	GalileoNeQuickAI0  float64
	GalileoNeQuickAI1  float64
	GalileoNeQuickAI2  float64
	IONEX              *Ionex
	IONEXPolicy        IonexSlantPolicy
}

// NativeAppliedMediaCorrections holds media delays applied to a predicted range.
type NativeAppliedMediaCorrections struct {
	TroposphereM float64
	IonosphereM  float64
	TotalM       float64
}

// NativeMediaPredictedObservables holds a predicted observable together with
// its media-corrected range and delay breakdown.
type NativeMediaPredictedObservables struct {
	Prediction NativePredictedObservables
	RangeM     float64
	Media      NativeAppliedMediaCorrections
}

// NativePredictedObservableRow holds one batch row from a plain observable batch.
type NativePredictedObservableRow struct {
	Observables NativePredictedObservables
	OK          bool
	Error       *NativeObservableRowError
}

// NativeMediaPredictedObservableRow holds one batch row from a media observable batch.
type NativeMediaPredictedObservableRow struct {
	Observables NativeMediaPredictedObservables
	OK          bool
	Error       *NativeObservableRowError
}
