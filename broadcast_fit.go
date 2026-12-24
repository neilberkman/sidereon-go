package sidereon

import "sidereon.dev/go/v4/internal/native"

const (
	// GPSCNAVARefM is the semi-major axis reference for GPS CNAV Delta_A in
	// meters (IS-GPS-200 Table 30-I).
	GPSCNAVARefM float64 = native.GPSCNAVARefMValue
	// GPSCNAVOmegaDotRefSemicirclesPerS is the rate of right ascension
	// reference for GPS CNAV Delta_Omega_dot in semicircles per second
	// (IS-GPS-200 Table 30-I).
	GPSCNAVOmegaDotRefSemicirclesPerS float64 = native.GPSCNAVOmegaDotRefSemicirclesPerSValue
)

// BroadcastFitMessage selects which GPS navigation message parameter set is
// fitted by FitBroadcastEphemeris.
type BroadcastFitMessage uint32

const (
	// BroadcastFitMessageGPSLNAV selects the GPS legacy navigation message
	// parameter set (IS-GPS-200 Tables 20-I and 20-III).
	BroadcastFitMessageGPSLNAV BroadcastFitMessage = BroadcastFitMessage(native.BroadcastFitMessageGPSLNAVValue)
	// BroadcastFitMessageGPSCNAV selects the GPS civil navigation message
	// parameter set (IS-GPS-200 Tables 30-I and 30-III).
	BroadcastFitMessageGPSCNAV BroadcastFitMessage = BroadcastFitMessage(native.BroadcastFitMessageGPSCNAVValue)
)

// BroadcastFitOptions configures FitBroadcastEphemeris and
// BroadcastRecordFitAccuracy.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type BroadcastFitOptions struct {
	// Message selects the GPS navigation message family to fit.
	Message BroadcastFitMessage
	// FitIntervalS is the length of the fit interval in seconds, centered on toe.
	FitIntervalS float64
	// SampleStepS is the sample spacing across the fit interval in seconds.
	SampleStepS float64
	// FTol is the relative cost-reduction convergence tolerance.
	FTol float64
	// XTol is the relative step-norm convergence tolerance on scaled unknowns.
	XTol float64
	// GTol is the gradient infinity-norm convergence tolerance on scaled unknowns.
	GTol float64
	// MaxNFEV is the maximum number of residual evaluations.
	MaxNFEV int
	// Subproblem selects the step of the trust-region solver.
	Subproblem TrustRegionSubproblem
}

// BroadcastFitAccuracy reports position, orbit URE, clock, and combined URE
// differences between a broadcast record and an ephemeris source over fit samples.
type BroadcastFitAccuracy struct {
	PositionMaxM float64
	PositionRMSM float64
	OrbitUREMaxM float64
	OrbitURERMSM float64
	ClockMaxM    float64
	ClockRMSM    float64
	UREMaxM      float64
	URERMSM      float64
}

// BroadcastFitSolution pairs one broadcast record with its accuracy summary
// against the ephemeris source.
type BroadcastFitSolution struct {
	Record   BroadcastRecord
	Accuracy BroadcastFitAccuracy
}

// BroadcastFit holds the floating-point and transmitted-grid quantized broadcast
// solutions and solver diagnostics returned by FitBroadcastEphemeris.
type BroadcastFit struct {
	FloatSolution BroadcastFitSolution
	Quantized     BroadcastFitSolution
	SampleCount   int
	Status        int32
	NFEV          int
	NJEV          int
	Cost          float64
	Optimality    float64
}

func broadcastFitOptionsFromNative(v native.BroadcastFitOptions) BroadcastFitOptions {
	return BroadcastFitOptions{
		Message:      BroadcastFitMessage(v.Message),
		FitIntervalS: v.FitIntervalS,
		SampleStepS:  v.SampleStepS,
		FTol:         v.FTol,
		XTol:         v.XTol,
		GTol:         v.GTol,
		MaxNFEV:      v.MaxNFEV,
	}
}

func broadcastFitOptionsToNative(v BroadcastFitOptions) native.BroadcastFitOptions {
	v = broadcastFitOptionsDefaults.complete(v)
	return native.BroadcastFitOptions{
		Message:      uint32(v.Message),
		FitIntervalS: v.FitIntervalS,
		SampleStepS:  v.SampleStepS,
		FTol:         v.FTol,
		XTol:         v.XTol,
		GTol:         v.GTol,
		MaxNFEV:      v.MaxNFEV,
		Subproblem:   trustRegionSubproblemNumbers.native(uint32(v.Subproblem)),
	}
}

func broadcastFitAccuracyFromNative(v native.BroadcastFitAccuracy) BroadcastFitAccuracy {
	return BroadcastFitAccuracy{
		PositionMaxM: v.PositionMaxM,
		PositionRMSM: v.PositionRMSM,
		OrbitUREMaxM: v.OrbitUREMaxM,
		OrbitURERMSM: v.OrbitURERMSM,
		ClockMaxM:    v.ClockMaxM,
		ClockRMSM:    v.ClockRMSM,
		UREMaxM:      v.UREMaxM,
		URERMSM:      v.URERMSM,
	}
}

func broadcastFitSolutionFromNative(v native.BroadcastFitSolution) BroadcastFitSolution {
	return BroadcastFitSolution{
		Record:   broadcastRecordFromNative(v.Record),
		Accuracy: broadcastFitAccuracyFromNative(v.Accuracy),
	}
}

func broadcastFitFromNative(v native.BroadcastFit) BroadcastFit {
	return BroadcastFit{
		FloatSolution: broadcastFitSolutionFromNative(v.FloatSolution),
		Quantized:     broadcastFitSolutionFromNative(v.Quantized),
		SampleCount:   v.SampleCount,
		Status:        v.Status,
		NFEV:          v.NFEV,
		NJEV:          v.NJEV,
		Cost:          v.Cost,
		Optimality:    v.Optimality,
	}
}

// NominalFitIntervalS returns the nominal curve-fit interval in seconds for the
// selected GPS navigation message.
func (m BroadcastFitMessage) NominalFitIntervalS() (float64, error) {
	v, err := native.BroadcastFitMessageNominalFitIntervalS(uint32(m))
	return v, publicError(err)
}

// ReferenceTimeStepS returns the reference-time grid step (toe/toc scale factor)
// in seconds for the selected GPS navigation message.
func (m BroadcastFitMessage) ReferenceTimeStepS() (float64, error) {
	v, err := native.BroadcastFitMessageReferenceTimeStepS(uint32(m))
	return v, publicError(err)
}

// NavMessage returns the native navigation-message code matching
// BroadcastRecord.Message for the selected GPS navigation message.
func (m BroadcastFitMessage) NavMessage() (uint32, error) {
	v, err := native.BroadcastFitMessageNavMessage(uint32(m))
	return v, publicError(err)
}

// DefaultBroadcastFitOptions returns the engine default broadcast-fit options
// (GPS LNAV, four-hour fit interval, 300 s sample step).
func DefaultBroadcastFitOptions() (BroadcastFitOptions, error) {
	v, err := native.BroadcastFitOptionsDefault()
	if err != nil {
		return BroadcastFitOptions{}, publicError(err)
	}
	return broadcastFitOptionsFromNative(v), nil
}

// BroadcastFitOptionsForMessage returns the engine default broadcast-fit options
// initialized for the requested GPS navigation message.
func BroadcastFitOptionsForMessage(message BroadcastFitMessage) (BroadcastFitOptions, error) {
	v, err := native.BroadcastFitOptionsForMessage(uint32(message))
	if err != nil {
		return BroadcastFitOptions{}, publicError(err)
	}
	return broadcastFitOptionsFromNative(v), nil
}

// FitBroadcastEphemeris fits a GPS LNAV or CNAV broadcast ephemeris and clock
// parameter set to an ephemeris source around toe. Passing nil for options uses
// DefaultBroadcastFitOptions. When the solver fails with BroadcastFitError kind
// "did_not_converge", the returned BroadcastFit retains the partial fit; when
// it fails with "not_representable", FloatSolution retains the binary64 fit.
func FitBroadcastEphemeris(source EphemerisSourceRef, satelliteID string, toe GNSSWeekTow, options *BroadcastFitOptions) (BroadcastFit, error) {
	nSrc, err := nativeEphemerisSourceRef(source)
	if err != nil {
		return BroadcastFit{}, err
	}
	nToe, err := nativeWeek(toe)
	if err != nil {
		return BroadcastFit{}, err
	}
	var nOpts *native.BroadcastFitOptions
	if options != nil {
		converted := broadcastFitOptionsToNative(*options)
		nOpts = &converted
	}
	fit, err := native.FitBroadcastEphemeris(nSrc, satelliteID, nToe, nOpts)
	return broadcastFitFromNative(fit), publicError(err)
}

// BroadcastRecordFitAccuracy evaluates differences between a GPS LNAV or CNAV
// broadcast record and an ephemeris source over the fit sample grid. Passing
// nil for options uses DefaultBroadcastFitOptions. No fit runs here, so
// Subproblem has no effect.
func BroadcastRecordFitAccuracy(source EphemerisSourceRef, record BroadcastRecord, options *BroadcastFitOptions) (BroadcastFitAccuracy, error) {
	nSrc, err := nativeEphemerisSourceRef(source)
	if err != nil {
		return BroadcastFitAccuracy{}, err
	}
	var nOpts *native.BroadcastFitOptions
	if options != nil {
		converted := broadcastFitOptionsToNative(*options)
		nOpts = &converted
	}
	acc, err := native.BroadcastRecordFitAccuracy(nSrc, broadcastRecordToNative(record), nOpts)
	if err != nil {
		return BroadcastFitAccuracy{}, publicError(err)
	}
	return broadcastFitAccuracyFromNative(acc), nil
}

// QuantizeBroadcastRecord quantizes a GPS LNAV or CNAV broadcast record onto
// transmitted IS-GPS-200 field scale factors.
func QuantizeBroadcastRecord(record BroadcastRecord) (BroadcastRecord, error) {
	q, err := native.QuantizeBroadcastRecord(broadcastRecordToNative(record))
	if err != nil {
		return BroadcastRecord{}, publicError(err)
	}
	return broadcastRecordFromNative(q), nil
}
