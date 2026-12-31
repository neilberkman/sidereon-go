package sidereon

import (
	"errors"

	"sidereon.dev/go/v4/internal/native"
)

// ARAIMSatelliteModel contains per-satellite ARAIM integrity model parameters.
type ARAIMSatelliteModel struct {
	// SigmaURAM and SigmaUREM are the nominal URA and URE standard deviations in metres.
	SigmaURAM, SigmaUREM float64
	// HasEffectiveIntegrity and HasEffectiveAccuracy indicate whether the corresponding effective bounds are supplied.
	HasEffectiveIntegrity, HasEffectiveAccuracy bool
	// EffectiveIntegrityM and EffectiveAccuracyM are optional effective integrity and accuracy bounds in metres.
	EffectiveIntegrityM, EffectiveAccuracyM float64
	// NominalBiasM is the nominal range bias in metres; SatelliteFaultProbability is the probability of a satellite fault.
	NominalBiasM, SatelliteFaultProbability float64
}

// ARAIMRow contains one ARAIM observation row, including line-of-sight and integrity terms.
type ARAIMRow struct {
	// SatelliteID identifies the satellite represented by this observation row.
	SatelliteID string
	// LineOfSight is the receiver-to-satellite line-of-sight unit vector in ECEF.
	LineOfSight LineOfSight
	// System identifies the GNSS constellation for the observation.
	System uint32
	// ElevationRad is the elevation rad in radians.
	ElevationRad float64
}

// ARAIMGeometry contains the ARAIM geometry and covariance diagnostics.
type ARAIMGeometry struct {
	// Rows contains a detached copy; nil means this field is absent.
	Rows []ARAIMRow
	// Receiver is the receiver record.
	Receiver Geodetic
	// ClockSystems contains a detached copy; nil means this field is absent.
	ClockSystems []uint32
}

// ARAIMConstellationISM contains constellation-specific integrity support data.
type ARAIMConstellationISM struct {
	// System is the GNSS system identifier.
	System uint32
	// ConstellationFaultProbability is the probability of a constellation fault.
	ConstellationFaultProbability float64
	// DefaultSatellite contains the constellation's default satellite integrity parameters.
	DefaultSatellite ARAIMSatelliteModel
}

// ARAIMSatelliteISM contains satellite-specific integrity support data.
type ARAIMSatelliteISM struct {
	// SatelliteID is the GNSS satellite token for this integrity model row.
	SatelliteID string
	// Model is the selected model.
	Model ARAIMSatelliteModel
}

// ARAIMISM contains the complete ARAIM integrity support message.
type ARAIMISM struct {
	// Constellations contains a detached copy; nil means this field is absent.
	Constellations []ARAIMConstellationISM
	// Satellites contains a detached copy; nil means this field is absent.
	Satellites []ARAIMSatelliteISM
}

// ARAIMAllocation contains allocated protection levels and integrity probabilities.
type ARAIMAllocation struct {
	// PHMITotal, PHMIVertical, and PHMIHorizontal are total, vertical, and horizontal
	// HMI probabilities; PFAVertical and PFAHorizontal are false-alarm probabilities;
	// PThresholdUnmonitored and PEMT are the unmonitored and missed-event probabilities.
	PHMITotal, PHMIVertical, PHMIHorizontal, PFAVertical, PFAHorizontal, PThresholdUnmonitored, PEMT float64
	// HasPEMT reports that PEMT is stated, also when it is zero. Otherwise the
	// engine's default applies to a zero PEMT.
	HasPEMT bool
	// MaxFaultOrder is the maximum number of satellite and constellation faults in
	// one mode. Zero keeps only the fault-free mode. ARAIMAlgorithmMAASTAutomatic
	// determines its own maximum.
	MaxFaultOrder int
}

// ARAIMFaultMode records one modeled ARAIM fault mode and its prior.
type ARAIMFaultMode struct {
	// ExcludedCount is the number of satellites excluded by this fault mode.
	ExcludedCount int
	// HasExcludedConstellation reports whether the has excluded constellation field is present.
	HasExcludedConstellation bool
	// ExcludedConstellation identifies the optionally excluded GNSS constellation.
	ExcludedConstellation uint32
	// Prior is the prior probability assigned to this fault mode.
	Prior float64
	// SigmaIntegrityENU, BiasENU, and ThresholdENU are three-component ENU
	// integrity standard-deviation, bias, and threshold vectors in metres.
	SigmaIntegrityENU, BiasENU, ThresholdENU [3]float64
	// Monitorable reports whether the remaining satellites give a position; see
	// FaultModeStatusUnmonitorable.
	Monitorable bool
}

// ARAIMSummary contains aggregate ARAIM protection levels and availability.
type ARAIMSummary struct {
	// HPLM and VPLM are horizontal and vertical protection levels in metres, +Inf
	// where no level exists or the allocation of the axis is zero;
	// SigmaAccuracyHorizontalM and SigmaAccuracyVerticalM are accuracy sigmas in
	// metres; EMTM is the effective monitor threshold in metres; PUnmonitored is
	// a probability.
	HPLM, VPLM, SigmaAccuracyHorizontalM, SigmaAccuracyVerticalM, EMTM, PUnmonitored float64
	// Available reports whether protection-level output is available; Availability
	// is the resulting availability probability or fraction.
	Available, Availability bool
	// FaultModeCount is the number of fault modes evaluated for this result.
	FaultModeCount int
}

// ARAIMResult contains the ARAIM solver output and diagnostics.
type ARAIMResult struct {
	_      noCopy
	handle *native.ARAIMResult
}

func nativeARAIMModel(v ARAIMSatelliteModel) native.NativeARAIMSatelliteModel {
	v = stated(v)
	return native.NativeARAIMSatelliteModel{SigmaURA: v.SigmaURAM, SigmaURE: v.SigmaUREM, HasEffectiveInt: v.HasEffectiveIntegrity, EffectiveInt: v.EffectiveIntegrityM, HasEffectiveAcc: v.HasEffectiveAccuracy, EffectiveAcc: v.EffectiveAccuracyM, BNom: v.NominalBiasM, PSat: v.SatelliteFaultProbability}
}
func nativeARAIMGeometry(v ARAIMGeometry) native.NativeARAIMGeometry {
	r := make([]native.NativeARAIMRow, len(v.Rows))
	for i, x := range v.Rows {
		r[i] = native.NativeARAIMRow{SatelliteID: x.SatelliteID, LineOfSight: native.LineOfSight{EX: x.LineOfSight.EX, EY: x.LineOfSight.EY, EZ: x.LineOfSight.EZ}, System: x.System, ElevationRad: x.ElevationRad}
	}
	return native.NativeARAIMGeometry{Rows: r, Receiver: native.Geodetic{LatitudeRad: v.Receiver.LatitudeRad, LongitudeRad: v.Receiver.LongitudeRad, HeightM: v.Receiver.HeightM}, ClockSystems: append([]uint32(nil), v.ClockSystems...)}
}
func nativeARAIMISM(v ARAIMISM) native.NativeARAIMISM {
	c := make([]native.NativeARAIMConstellation, len(v.Constellations))
	for i, x := range v.Constellations {
		c[i] = native.NativeARAIMConstellation{System: x.System, PConst: x.ConstellationFaultProbability, Default: nativeARAIMModel(x.DefaultSatellite)}
	}
	s := make([]native.NativeARAIMSatellite, len(v.Satellites))
	for i, x := range v.Satellites {
		s[i] = native.NativeARAIMSatellite{SatelliteID: x.SatelliteID, Model: nativeARAIMModel(x.Model)}
	}
	return native.NativeARAIMISM{Constellations: c, Satellites: s}
}
func nativeARAIMAllocation(v ARAIMAllocation) native.NativeARAIMAllocation {
	if v.PEMT == 0 && !v.HasPEMT {
		// Without a default the call that takes the allocation reports the error.
		if defaults, err := native.ARAIMAllocationLPV200(); err == nil {
			v.PEMT = defaults.PEMT
		}
	}
	return native.NativeARAIMAllocation{PHMITotal: v.PHMITotal, PHMIVert: v.PHMIVertical, PHMIHor: v.PHMIHorizontal, PFAVert: v.PFAVertical, PFAHor: v.PFAHorizontal, PThresholdUnmonitored: v.PThresholdUnmonitored, PEMT: v.PEMT, MaxFaultOrder: uint64(v.MaxFaultOrder)}
}

// ARAIMAllocationLPV200 returns the LPV-200 ARAIM allocation parameters.
func ARAIMAllocationLPV200() (ARAIMAllocation, error) {
	v, e := native.ARAIMAllocationLPV200()
	if e != nil {
		return ARAIMAllocation{}, publicError(e)
	}
	maxFaultOrder, conversionErr := nativeCountToInt(v.MaxFaultOrder, "ARAIM maximum fault order")
	if conversionErr != nil {
		return ARAIMAllocation{}, conversionErr
	}
	return ARAIMAllocation{PHMITotal: v.PHMITotal, PHMIVertical: v.PHMIVert, PHMIHorizontal: v.PHMIHor, PFAVertical: v.PFAVert, PFAHorizontal: v.PFAHor, PThresholdUnmonitored: v.PThresholdUnmonitored, PEMT: v.PEMT, HasPEMT: true, MaxFaultOrder: maxFaultOrder}, nil
}

// RunARAIM computes ARAIM protection levels using the default two-pass WG-C
// Reference ADD v3.1 MHSS algorithm up to allocation.MaxFaultOrder.
//
// The input doubles are taken as exact numbers, and every result is the exact
// one rounded once: HPLM and VPLM up, all other numbers to the nearest double.
// Two different numbers of the geometry count as equal by chance once in about
// 2^186. Two jumps of the risk whose separations and biases both differ, or the
// risk and its target, count as equal if they agree to 3000 bits.
//
// If no level exists, for example because the satellites that remain without a
// likely fault mode all lie on one cone, the levels are +Inf and
// ARAIMSummary.Available is false. This is not an error.
//
// Time and memory grow with the number of fault modes: about 1 s and 0.1 GB for
// 150,000; lists of millions take up to 4 kB for each mode. A list that no
// memory can be reserved for returns StatusSolve with EngineErrorFamilyAraim
// (kind "numerical_failure"). A system that promises more memory than it has
// can still end the process. Levels at the jump of a fault mode, mirrored
// satellites and jumps that nearly agree take up to about 50 ms with a few fault
// modes, and line-of-sight components or nominal biases that are not zero but
// below 1e-120 up to 0.5 s.
//
// Input limits:
//   - Effective integrity and accuracy one-sigma range errors must lie in
//     [1e-30, 1e30] m (SigmaURAM <= 1e30 m), with the largest-to-smallest
//     integrity sigma ratio and largest-to-smallest accuracy sigma ratio
//     across the geometry each at most 1e15, nominal biases NominalBiasM in
//     [0, 1e30] m, and fault priors (SatelliteFaultProbability,
//     ConstellationFaultProbability) equal to 0 or in [1e-100, 1). The accuracy
//     sigma of a satellite must not exceed its integrity sigma. Violations
//     return StatusInvalidArgument with EngineErrorFamilyAraim
//     (kind "invalid_ism").
//   - Allocation probabilities (PHMITotal, PHMIVertical, PHMIHorizontal,
//     PFAVertical, PFAHorizontal, PThresholdUnmonitored, PEMT) must be 0 where
//     allowed (disabled axis, zero unmonitored threshold, or zero PFA on an
//     active axis when no fault modes are monitored, or a PEMT stated with
//     HasPEMT; without the flag 0 is the default, 1e-5) or in [1e-100, 1). PHMITotal must be strictly positive, and
//     PHMIVertical and PHMIHorizontal cannot both be zero. Their sum must not
//     exceed PHMITotal, PThresholdUnmonitored must be below PHMITotal, and an
//     axis with a zero PHMI takes a zero PFA. Violations return
//     StatusInvalidArgument with EngineErrorFamilyAraim
//     (kind "invalid_allocation").
func RunARAIM(geometry ARAIMGeometry, ism ARAIMISM, allocation ARAIMAllocation) (*ARAIMResult, error) {
	if allocation.MaxFaultOrder < 0 {
		return nil, errors.New("sidereon: ARAIM max fault order must not be negative")
	}
	if err := checkModes(anyUse, allocation); err != nil {
		return nil, err
	}
	h, e := native.RunARAIM(nativeARAIMGeometry(geometry), nativeARAIMISM(ism), nativeARAIMAllocation(allocation))
	if e != nil {
		return nil, publicError(e)
	}
	return &ARAIMResult{handle: h}, nil
}

// Close releases the native ARAIMResult resource and is safe to call repeatedly.
func (r *ARAIMResult) Close() error {
	if r == nil || r.handle == nil {
		return nil
	}
	return publicError(r.handle.Close())
}

// Summary returns ARAIM protection-level, integrity, and availability diagnostics.
func (r *ARAIMResult) Summary() (ARAIMSummary, error) {
	if r == nil || r.handle == nil {
		return ARAIMSummary{}, ErrClosed
	}
	v, e := r.handle.Summary()
	if e != nil {
		return ARAIMSummary{}, publicError(e)
	}
	faultModeCount, conversionErr := nativeCountToInt(v.FaultModeCount, "ARAIM fault-mode count")
	if conversionErr != nil {
		return ARAIMSummary{}, conversionErr
	}
	return ARAIMSummary{v.HPLM, v.VPLM, v.SigmaAccHM, v.SigmaAccVM, v.EMTM, v.PUnmonitored, v.Available, v.Availability, faultModeCount}, nil
}

// FaultModes returns the configured ARAIM fault-mode records.
func (r *ARAIMResult) FaultModes() ([]ARAIMFaultMode, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	v, e := r.handle.FaultModes()
	if e != nil {
		return nil, publicError(e)
	}
	out := make([]ARAIMFaultMode, len(v))
	for i, x := range v {
		excludedCount, conversionErr := nativeCountToInt(x.ExcludedCount, "ARAIM excluded satellite count")
		if conversionErr != nil {
			return nil, conversionErr
		}
		out[i] = ARAIMFaultMode{excludedCount, x.HasExcludedConstellation, x.ExcludedConstellation, x.Prior, x.SigmaIntENU, x.BiasENU, x.ThresholdENU, x.Monitorable}
	}
	return out, nil
}

// ExcludedSatellites returns the satellite identifiers excluded by the ARAIM run.
func (r *ARAIMResult) ExcludedSatellites(mode int) ([]string, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	v, e := r.handle.Excluded(mode)
	return append([]string(nil), v...), publicError(e)
}

// ReliabilityOptions contains dimensionless false-alarm/missed-detection
// probabilities and the optional noncentrality override.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type ReliabilityOptions struct {
	// Alpha and Beta are the false-alarm and missed-detection probability thresholds.
	Alpha, Beta float64
	// HasLambda0Override reports whether the has lambda0 override field is present.
	HasLambda0Override bool
	// Lambda0Override is the optional noncentrality threshold when HasLambda0Override is true; MinRedundancy is the minimum redundancy required for testing.
	Lambda0Override, MinRedundancy float64
}

// ReliabilityRow contains one reliability-test row and its residual statistics.
type ReliabilityRow struct {
	// SatelliteID is the satellite token for this reliability row.
	SatelliteID string
	// DesignRow contains a detached copy; nil means this field is absent.
	DesignRow []float64
	// SigmaM is the sigma m in metres.
	SigmaM float64
}

// ReliabilityObservation contains one observation reliability and minimum-detectable-bias result.
type ReliabilityObservation struct {
	// SatelliteID is the satellite token for this observation.
	SatelliteID string
	// Redundancy is the redundancy value.
	Redundancy float64
	// HasMDB reports whether the has mdb field is present.
	HasMDB bool
	// MDBM is the mdbm in metres.
	MDBM float64
	// HasExternalENU reports whether the has external enu field is present.
	HasExternalENU bool
	// ExternalENUM is the external enum in metres.
	ExternalENUM [3]float64
	// HasBiasToNoise reports whether the has bias to noise field is present.
	HasBiasToNoise bool
	// BiasToNoise is the dimensionless bias-to-noise ratio when HasBiasToNoise is true.
	BiasToNoise float64
	// Uncheckable reports whether this record is uncheckable.
	Uncheckable bool
}

// ReliabilitySummary contains aggregate reliability counts and test statistics.
type ReliabilitySummary struct {
	// ObservationCount and ParameterCount are the numbers of observations and estimated parameters; DOF is the resulting degrees of freedom.
	ObservationCount, ParameterCount, DOF int
	// SumRedundancy is the total redundancy; Lambda0 is the noncentrality parameter used by the reliability test.
	SumRedundancy, Lambda0 float64
	// HasMaxMDB reports whether the has max mdb field is present.
	HasMaxMDB bool
	// MaxMDBSatelliteID is the satellite token attaining the maximum minimum-detectable bias when HasMaxMDB is true.
	MaxMDBSatelliteID string
	// MaxMDBM is the max mdbm in metres.
	MaxMDBM float64
	// MinRedundancySatelliteID is the satellite token with the minimum redundancy.
	MinRedundancySatelliteID string
	// MinRedundancy is the minimum redundancy.
	MinRedundancy float64
	// UncheckableCount is the number of observations that could not be tested.
	UncheckableCount int
}

// ReliabilityReport contains the complete reliability report and detached observation rows.
type ReliabilityReport struct {
	_      noCopy
	handle *native.ReliabilityReport
}

// DefaultReliabilityOptions returns the default reliability options configuration.
func DefaultReliabilityOptions() (ReliabilityOptions, error) {
	v, e := native.ReliabilityOptionsDefault()
	return ReliabilityOptions{v.Alpha, v.Beta, v.HasLambda0, v.Lambda0, v.MinRedundancy}, publicError(e)
}

// WTestNoncentrality contains the W-test noncentrality parameters.
type WTestNoncentrality struct {
	// Delta0 and Lambda0 are the noncentrality parameters of the W-test.
	Delta0, Lambda0 float64
}

// WTestNoncentralityFor returns the W-test noncentrality parameters.
func WTestNoncentralityFor(alpha, beta float64) (WTestNoncentrality, error) {
	v, e := native.WTestNoncentrality(alpha, beta)
	return WTestNoncentrality{v.Delta0, v.Lambda0}, publicError(e)
}

// ReliabilityFromDesign returns a reliability report from the supplied design. A bias, an
// external effect or a bias-to-noise ratio beyond the range of float64 returns
// StatusInvalidArgument with QualityErrorInvalidReliabilityParameter.
func ReliabilityFromDesign(rows []ReliabilityRow, options ReliabilityOptions) (*ReliabilityReport, error) {
	options = reliabilityOptionsDefaults.complete(options)
	r := make([]native.NativeReliabilityRow, len(rows))
	for i, x := range rows {
		r[i] = native.NativeReliabilityRow{ID: x.SatelliteID, Design: append([]float64(nil), x.DesignRow...), Sigma: x.SigmaM}
	}
	h, e := native.ReliabilityDesign(r, native.NativeReliabilityOptions{Alpha: options.Alpha, Beta: options.Beta, HasLambda0: options.HasLambda0Override, Lambda0: options.Lambda0Override, MinRedundancy: options.MinRedundancy})
	if e != nil {
		return nil, publicError(e)
	}
	return &ReliabilityReport{handle: h}, nil
}

// ReliabilityFromARAIM computes Baarda/Teunissen reliability diagnostics for
// ARAIM geometry and an integrity support message.
//
// Input limits: each geometry row must have finite positive ElevationRad, and
// the resolved effective integrity and accuracy one-sigma range errors
// (overridden via EffectiveIntegrityM and EffectiveAccuracyM, or derived from
// SigmaURAM, SigmaUREM, and elevation) must lie in [1e-30, 1e30] m with
// accuracy sigma at most integrity sigma. Inputs outside these limits return
// StatusInvalidArgument with EngineErrorFamilyAraim (kind "invalid_ism"). A bias, an external
// effect or a bias-to-noise ratio beyond the range of float64 returns the same with the kind
// "invalid_allocation", as invalid options do.
func ReliabilityFromARAIM(geometry ARAIMGeometry, ism ARAIMISM, options ReliabilityOptions) (*ReliabilityReport, error) {
	options = reliabilityOptionsDefaults.complete(options)
	h, e := native.ReliabilityARAIM(nativeARAIMGeometry(geometry), nativeARAIMISM(ism), native.NativeReliabilityOptions{Alpha: options.Alpha, Beta: options.Beta, HasLambda0: options.HasLambda0Override, Lambda0: options.Lambda0Override, MinRedundancy: options.MinRedundancy})
	if e != nil {
		return nil, publicError(e)
	}
	return &ReliabilityReport{handle: h}, nil
}

// Close releases the native ReliabilityReport resource and is safe to call repeatedly.
func (r *ReliabilityReport) Close() error {
	if r == nil || r.handle == nil {
		return nil
	}
	return publicError(r.handle.Close())
}

// Summary returns reliability counts and aggregate test statistics.
func (r *ReliabilityReport) Summary() (ReliabilitySummary, error) {
	if r == nil || r.handle == nil {
		return ReliabilitySummary{}, ErrClosed
	}
	v, e := r.handle.Summary()
	if e != nil {
		return ReliabilitySummary{}, publicError(e)
	}
	nobs, conversionErr := nativeCountToInt(v.NObs, "reliability observation count")
	if conversionErr != nil {
		return ReliabilitySummary{}, conversionErr
	}
	nparams, conversionErr := nativeCountToInt(v.NParams, "reliability parameter count")
	if conversionErr != nil {
		return ReliabilitySummary{}, conversionErr
	}
	dof, conversionErr := nativeCountToInt(v.DOF, "reliability degrees of freedom")
	if conversionErr != nil {
		return ReliabilitySummary{}, conversionErr
	}
	uncheckable, conversionErr := nativeCountToInt(v.NUncheckable, "reliability uncheckable count")
	if conversionErr != nil {
		return ReliabilitySummary{}, conversionErr
	}
	return ReliabilitySummary{nobs, nparams, dof, v.SumRedundancy, v.Lambda0, v.HasMaxMDB, v.MaxMDBID, v.MaxMDB, v.MinRedundancyID, v.MinRedundancy, uncheckable}, nil
}

// Observations returns per-observation reliability diagnostics.
func (r *ReliabilityReport) Observations() ([]ReliabilityObservation, error) {
	if r == nil || r.handle == nil {
		return nil, ErrClosed
	}
	v, e := r.handle.Observations()
	if e != nil {
		return nil, publicError(e)
	}
	out := make([]ReliabilityObservation, len(v))
	for i, x := range v {
		out[i] = ReliabilityObservation{x.ID, x.Redundancy, x.HasMDB, x.MDB, x.HasExternal, x.External, x.HasBiasToNoise, x.BiasToNoise, x.Uncheckable}
	}
	return out, nil
}

// RangeFDEOptions contains dimensionless PFA and integer exclusion/redundancy
// limits for the C range-domain FDE solve.
type RangeFDEOptions struct {
	// PFA is the probability of false alarm. Zero with HasPFA false uses the
	// native default.
	PFA float64
	// HasPFA reports that PFA is stated, also when it is zero; a stated zero is
	// refused as an invalid probability.
	HasPFA bool
	// MaxExclusions is optional; nil uses the core default, and explicit zero disables exclusion.
	MaxExclusions *uint64
	// MinRedundancy is optional; nil uses the core default of one.
	MinRedundancy *uint64
	// MaxExclusionRMSM is optional; nil uses the 100 m core default. Positive infinity disables this cap.
	MaxExclusionRMSM *float64
}

// RangeFDERow contains one range fault-detection and exclusion row.
type RangeFDERow struct {
	// ID identifies the range observation represented by this diagnostic row.
	ID string
	// ResidualM is the residual m in metres.
	ResidualM float64
	// DesignRow contains a detached copy; nil means this field is absent.
	DesignRow []float64
	// Weight is the observation weight.
	Weight float64
}

// RangeFDEGlobalTest contains the global range FDE test statistic and threshold.
type RangeFDEGlobalTest struct {
	// WeightedSumSquares is the weighted residual sum of squares.
	WeightedSumSquares float64
	// DOF is the degrees of freedom.
	DOF int64
	// HasThreshold reports whether the has threshold field is present.
	HasThreshold bool
	// Threshold is the configured threshold.
	Threshold float64
	// Testable reports whether the record can be tested; FaultDetected reports whether a fault was detected.
	Testable, FaultDetected bool
}

// RangeFDEDiagnostic contains one range FDE diagnostic and residual.
type RangeFDEDiagnostic struct {
	// ID identifies the range observation represented by this diagnostic row.
	ID string
	// Excluded reports whether this record was excluded.
	Excluded bool
	// PostFitResidualM is the post fit residual m in metres; NormalizedResidual is the dimensionless normalized residual.
	PostFitResidualM, NormalizedResidual float64
}

// RangeFDEOutput contains range FDE corrections and covariance output.
type RangeFDEOutput struct {
	// StateDimension is the state dimension.
	StateDimension int
	// Correction contains a detached copy; nil means this field is absent; Covariance contains a detached copy; nil means this field is absent.
	Correction, Covariance []float64
	// Global reports whether this is a global test.
	Global RangeFDEGlobalTest
	// Iterations is the native solver iteration count.
	Iterations int
	// Excluded reports whether this record was excluded.
	Excluded []string
	// Diagnostics contains a detached copy; nil means this field is absent.
	Diagnostics []RangeFDEDiagnostic
}

// RangeFDEResult contains the complete range FDE result and diagnostics.
type RangeFDEResult struct {
	_      noCopy
	handle *native.RangeFDEResult
}

// DefaultRangeFDEOptions returns the default Range FDE options configuration.
func DefaultRangeFDEOptions() (RangeFDEOptions, error) {
	v, e := native.RangeFDEOptionsDefault()
	if e != nil {
		return RangeFDEOptions{}, publicError(e)
	}
	return RangeFDEOptions{PFA: v.PFA, HasPFA: true, MaxExclusions: v.MaxExclusions, MinRedundancy: v.MinRedundancy, MaxExclusionRMSM: v.MaxExclusionRMSM}, nil
}

// RunRangeFDE returns the range fault-detection and exclusion data.
func RunRangeFDE(rows []RangeFDERow, options RangeFDEOptions) (*RangeFDEResult, error) {
	options = rangeFDEOptionsDefaults.state(options)
	r := make([]native.NativeRangeFDERow, len(rows))
	for i, x := range rows {
		r[i] = native.NativeRangeFDERow{ID: x.ID, Residual: x.ResidualM, Design: append([]float64(nil), x.DesignRow...), Weight: x.Weight}
	}
	h, e := native.RangeFDE(r, native.NativeRangeFDEOptions{PFA: options.PFA, HasPFA: options.HasPFA, MaxExclusions: options.MaxExclusions, MinRedundancy: options.MinRedundancy, MaxExclusionRMSM: options.MaxExclusionRMSM})
	if e != nil {
		return nil, publicError(e)
	}
	return &RangeFDEResult{handle: h}, nil
}

// Close releases the native RangeFDEResult resource and is safe to call repeatedly.
func (r *RangeFDEResult) Close() error {
	if r == nil || r.handle == nil {
		return nil
	}
	return publicError(r.handle.Close())
}

// Output returns the range-FDE corrections and covariance output.
func (r *RangeFDEResult) Output() (RangeFDEOutput, error) {
	if r == nil || r.handle == nil {
		return RangeFDEOutput{}, ErrClosed
	}
	v, e := r.handle.Output()
	if e != nil {
		return RangeFDEOutput{}, publicError(e)
	}
	stateDimension, conversionErr := nativeCountToInt(v.StateDimension, "range FDE state dimension")
	if conversionErr != nil {
		return RangeFDEOutput{}, conversionErr
	}
	iterations, conversionErr := nativeCountToInt(v.Iterations, "range FDE iteration count")
	if conversionErr != nil {
		return RangeFDEOutput{}, conversionErr
	}
	out := RangeFDEOutput{stateDimension, append([]float64(nil), v.Correction...), append([]float64(nil), v.Covariance...), RangeFDEGlobalTest{v.Global.WeightedSumSquares, v.Global.DOF, v.Global.HasThreshold, v.Global.Threshold, v.Global.Testable, v.Global.FaultDetected}, iterations, append([]string(nil), v.Excluded...), make([]RangeFDEDiagnostic, len(v.Diagnostics))}
	for i, x := range v.Diagnostics {
		out.Diagnostics[i] = RangeFDEDiagnostic{x.ID, x.Excluded, x.PostFitResidual, x.NormalizedResidual}
	}
	return out, nil
}

// ARAIMSatelliteModelADDV30 constructs the ADD v3.0 dual-frequency local-error model.
// Appendix A supports GPS and Galileo; other systems return unsupported_constellation.
// Range errors or a bias outside [0, 1e30] m, a satelliteFaultProbability that is neither 0
// nor in [1e-100, 1), and an elevation outside 5 to 90 degrees return StatusInvalidArgument
// with EngineErrorFamilyAraim (kind "invalid_ism").
func ARAIMSatelliteModelADDV30(system uint32, elevationRad, sigmaURAM, sigmaUREM, nominalBiasM, satelliteFaultProbability float64) (ARAIMSatelliteModel, error) {
	v, err := native.ARAIMSatelliteModelADDV30(system, elevationRad, sigmaURAM, sigmaUREM, nominalBiasM, satelliteFaultProbability)
	return ARAIMSatelliteModel{SigmaURAM: v.SigmaURA, SigmaUREM: v.SigmaURE, HasEffectiveIntegrity: v.HasEffectiveInt, EffectiveIntegrityM: v.EffectiveInt, HasEffectiveAccuracy: v.HasEffectiveAcc, EffectiveAccuracyM: v.EffectiveAcc, NominalBiasM: v.BNom, SatelliteFaultProbability: v.PSat}, publicError(err)
}

// ARAIMAlgorithm selects the MHSS subset selection and allocation algorithm.
// Compare values with ==.
type ARAIMAlgorithm uint32

const (
	// ARAIMAlgorithmConservative selects the two-pass WG-C Reference ADD v3.1
	// MHSS algorithm up to the supplied maximum fault order (default). VPLM is
	// the smallest double at which the integrity equation holds, and HPLM the
	// exact root of the sum of squares of both horizontal levels, rounded up.
	ARAIMAlgorithmConservative ARAIMAlgorithm = iota
	// ARAIMAlgorithmAddFirstPass selects the single-pass WG-C Reference ADD
	// v3.1 / v3.0 equations without the second-pass removal. HPLM and VPLM are
	// the exact levels rounded to the nearest double.
	ARAIMAlgorithmAddFirstPass
	// ARAIMAlgorithmMAASTAutomatic selects the two-pass WG-C Reference ADD v3.1
	// MHSS algorithm with automatic maximum fault order derived from event
	// probabilities and the unmonitored-risk threshold (Milestone 3 Report
	// Annex A). Levels are rounded as for ARAIMAlgorithmConservative.
	ARAIMAlgorithmMAASTAutomatic
)

func faultOrderUse(algorithm ARAIMAlgorithm) string {
	if algorithm == ARAIMAlgorithmMAASTAutomatic {
		return automaticFaultOrder
	}
	return anyUse
}

// DefaultARAIMAlgorithm returns the default two-pass WG-C Reference ADD v3.1
// MHSS algorithm (ARAIMAlgorithmConservative).
func DefaultARAIMAlgorithm() ARAIMAlgorithm {
	return ARAIMAlgorithm(native.DefaultARAIMAlgorithm())
}

// FaultModeStatus describes how an ARAIM fault mode participates in protection-level allocation.
// Compare values with ==.
type FaultModeStatus uint32

const (
	// FaultModeStatusMonitored identifies a monitored fault mode.
	FaultModeStatusMonitored FaultModeStatus = iota
	// FaultModeStatusUnmonitorable identifies a mode whose remaining satellites
	// give no position: along some direction, the line-of-sight components of the
	// satellites of each clock deviate from their mean by at most 2^-46 (root sum
	// of squares).
	FaultModeStatusUnmonitorable
	// FaultModeStatusRemovedInAllocation identifies a mode removed during integrity allocation.
	FaultModeStatusRemovedInAllocation
)

// ARAIMDetailedResult owns the ARAIM report and the ordered fault-mode statuses.
// It must not be copied after first use.
type ARAIMDetailedResult struct {
	_      noCopy
	handle *native.ARAIMDetailedResult
}

// ARAIMWithAlgorithm runs MHSS with the selected algorithm. Exactness, time and
// memory are as for RunARAIM, except that ARAIMAlgorithmAddFirstPass rounds the
// levels to the nearest double. Input limits match
// RunARAIM: effective range sigmas in [1e-30, 1e30] m (SigmaURAM <= 1e30 m),
// integrity and accuracy sigma ratios at most 1e15, NominalBiasM in
// [0, 1e30] m, fault priors 0 or in [1e-100, 1) (kind "invalid_ism"), and
// allocation probabilities 0 where allowed (PHMITotal > 0, not both
// PHMIVertical and PHMIHorizontal zero, a PEMT of 0 as for RunARAIM) or in
// [1e-100, 1) (kind "invalid_allocation").
func ARAIMWithAlgorithm(geometry ARAIMGeometry, ism ARAIMISM, allocation ARAIMAllocation, algorithm ARAIMAlgorithm) (*ARAIMResult, error) {
	if allocation.MaxFaultOrder < 0 {
		return nil, errors.New("sidereon: ARAIM max fault order must not be negative")
	}
	if err := checkModes(faultOrderUse(algorithm), allocation); err != nil {
		return nil, err
	}
	value, err := native.ARAIMWithAlgorithm(nativeARAIMGeometry(geometry), nativeARAIMISM(ism), nativeARAIMAllocation(allocation), uint32(algorithm))
	if err != nil {
		return nil, publicError(err)
	}
	return &ARAIMResult{handle: value}, nil
}

// ARAIMDetailed runs MHSS with the selected algorithm and records the
// disposition of every enumerated fault mode. Results and input limits match
// ARAIMWithAlgorithm.
func ARAIMDetailed(geometry ARAIMGeometry, ism ARAIMISM, allocation ARAIMAllocation, algorithm ARAIMAlgorithm) (*ARAIMDetailedResult, error) {
	if allocation.MaxFaultOrder < 0 {
		return nil, errors.New("sidereon: ARAIM max fault order must not be negative")
	}
	if err := checkModes(faultOrderUse(algorithm), allocation); err != nil {
		return nil, err
	}
	value, err := native.ARAIMDetailed(nativeARAIMGeometry(geometry), nativeARAIMISM(ism), nativeARAIMAllocation(allocation), uint32(algorithm))
	if err != nil {
		return nil, publicError(err)
	}
	return &ARAIMDetailedResult{handle: value}, nil
}

func (result *ARAIMDetailedResult) nativeHandle() *native.ARAIMDetailedResult {
	if result == nil {
		return nil
	}
	return result.handle
}

func (result *ARAIMResult) nativeHandle() *native.ARAIMResult {
	if result == nil {
		return nil
	}
	return result.handle
}

// Close releases the detailed result. It is safe to call more than once.
func (result *ARAIMDetailedResult) Close() error {
	return publicError(result.nativeHandle().Close())
}

// Result returns an independently owned ARAIM report.
func (result *ARAIMDetailedResult) Result() (*ARAIMResult, error) {
	value, err := result.nativeHandle().Result()
	if err != nil {
		return nil, publicError(err)
	}
	return &ARAIMResult{handle: value}, nil
}

// ModeStatuses returns statuses in the order of the report's fault modes.
func (result *ARAIMDetailedResult) ModeStatuses() ([]FaultModeStatus, error) {
	value, err := result.nativeHandle().ModeStatuses()
	return orbitMap(value, func(status uint32) FaultModeStatus { return FaultModeStatus(status) }), publicError(err)
}

// Equal compares the ARAIM report and fault-mode statuses by value.
func (result *ARAIMDetailedResult) Equal(other *ARAIMDetailedResult) (bool, error) {
	equal, err := result.nativeHandle().Equal(other.nativeHandle())
	return equal, publicError(err)
}

// Equal compares ARAIM reports by value.
func (result *ARAIMResult) Equal(other *ARAIMResult) (bool, error) {
	equal, err := result.nativeHandle().Equal(other.nativeHandle())
	return equal, publicError(err)
}

// IntegrityErrorEllipse2x2 computes the confidence ellipse for a symmetric
// row-major 2x2 covariance block at the requested confidence level.
func IntegrityErrorEllipse2x2(covariance [4]float64, confidence float64) (ErrorEllipse2, error) {
	value, err := native.IntegrityErrorEllipse2x2(covariance, confidence)
	return ErrorEllipse2{
		Confidence:     value.Confidence,
		ChiSquareScale: value.ChiSquareScale,
		SemiMajor:      value.SemiMajor,
		SemiMinor:      value.SemiMinor,
		OrientationRad: value.OrientationRad,
	}, publicError(err)
}

// IntegrityErrorEllipse2x2Unit computes the one-sigma (unit chi-square scale)
// ellipse for a symmetric row-major 2x2 covariance block.
func IntegrityErrorEllipse2x2Unit(covariance [4]float64) (ErrorEllipse2, error) {
	value, err := native.IntegrityErrorEllipse2x2Unit(covariance)
	return ErrorEllipse2{
		Confidence:     value.Confidence,
		ChiSquareScale: value.ChiSquareScale,
		SemiMajor:      value.SemiMajor,
		SemiMinor:      value.SemiMinor,
		OrientationRad: value.OrientationRad,
	}, publicError(err)
}

// IntegrityMetricSigma computes the propagated standard deviation for one gain
// row and per-measurement sigmas in meters.
func IntegrityMetricSigma(gainRow, sigmasM []float64) (float64, error) {
	value, err := native.IntegrityMetricSigma(gainRow, sigmasM)
	return value, publicError(err)
}

// IntegrityMetricCross computes the covariance cross term for two gain rows and
// per-measurement sigmas in meters.
func IntegrityMetricCross(gainRowA, gainRowB, sigmasM []float64) (float64, error) {
	value, err := native.IntegrityMetricCross(gainRowA, gainRowB, sigmasM)
	return value, publicError(err)
}

// IntegrityNormalQ returns the upper tail probability of the standard normal
// distribution at x.
func IntegrityNormalQ(x float64) float64 {
	return native.IntegrityNormalQ(x)
}

// IntegrityErfcInv returns the inverse complementary error function for y in
// (0, 2), reporting ok=false when y is outside the domain.
func IntegrityErfcInv(y float64) (float64, bool, error) {
	value, ok, err := native.IntegrityErfcInv(y)
	return value, ok, publicError(err)
}

// IntegrityNormalQInv returns the inverse standard normal upper tail
// probability for p in (0, 1), reporting ok=false when p is outside the domain.
func IntegrityNormalQInv(p float64) (float64, bool, error) {
	value, ok, err := native.IntegrityNormalQInv(p)
	return value, ok, publicError(err)
}
