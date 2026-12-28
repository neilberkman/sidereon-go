package sidereon

import "sidereon.dev/go/v4/internal/native"

// PPPRAIMStatus is the outcome of the PPP RAIM global test.
type PPPRAIMStatus uint32

const (
	// PPPRAIMStatusPassed means the test statistic stayed under its threshold.
	PPPRAIMStatusPassed PPPRAIMStatus = PPPRAIMStatus(native.PppRaimStatusPassedValue)
	// PPPRAIMStatusFaultDetected means the test statistic exceeded its threshold.
	PPPRAIMStatusFaultDetected PPPRAIMStatus = PPPRAIMStatus(native.PppRaimStatusFaultDetectedValue)
	// PPPRAIMStatusNotEnoughRedundancy means the residual set had no positive redundancy.
	PPPRAIMStatusNotEnoughRedundancy PPPRAIMStatus = PPPRAIMStatus(native.PppRaimStatusNotEnoughRedundancyValue)
)

// PPPRAIMFDEStatus is the terminal state of PPP fault detection and exclusion.
type PPPRAIMFDEStatus uint32

const (
	// PPPRAIMFDEStatusClean means the first solution passed.
	PPPRAIMFDEStatusClean PPPRAIMFDEStatus = PPPRAIMFDEStatus(native.PppRaimFdeStatusCleanValue)
	// PPPRAIMFDEStatusRestored means an exclusion restored integrity.
	PPPRAIMFDEStatusRestored PPPRAIMFDEStatus = PPPRAIMFDEStatus(native.PppRaimFdeStatusRestoredValue)
	// PPPRAIMFDEStatusCannotExclude means an exclusion would exhaust redundancy.
	PPPRAIMFDEStatusCannotExclude PPPRAIMFDEStatus = PPPRAIMFDEStatus(native.PppRaimFdeStatusCannotExcludeValue)
	// PPPRAIMFDEStatusIntegrityNotRestored means no valid exclusion restored integrity.
	PPPRAIMFDEStatusIntegrityNotRestored PPPRAIMFDEStatus = PPPRAIMFDEStatus(native.PppRaimFdeStatusIntegrityNotRestoredValue)
	// PPPRAIMFDEStatusUntested means the solve had no redundancy to test.
	PPPRAIMFDEStatusUntested PPPRAIMFDEStatus = PPPRAIMFDEStatus(native.PppRaimFdeStatusUntestedValue)
)

// PPPRAIMErrorKind identifies a PPP RAIM refusal.
type PPPRAIMErrorKind uint32

const (
	// PPPRAIMErrorInvalidConfig marks a refused configuration field.
	PPPRAIMErrorInvalidConfig PPPRAIMErrorKind = PPPRAIMErrorKind(native.PppRaimErrorInvalidConfigValue)
	// PPPRAIMErrorInvalidResidual marks a refused residual field.
	PPPRAIMErrorInvalidResidual PPPRAIMErrorKind = PPPRAIMErrorKind(native.PppRaimErrorInvalidResidualValue)
	// PPPRAIMErrorInvalidGeometry marks a refused geometry field.
	PPPRAIMErrorInvalidGeometry PPPRAIMErrorKind = PPPRAIMErrorKind(native.PppRaimErrorInvalidGeometryValue)
	// PPPRAIMErrorDOP marks a dilution-of-precision refusal.
	PPPRAIMErrorDOP PPPRAIMErrorKind = PPPRAIMErrorKind(native.PppRaimErrorDOPValue)
	// PPPRAIMErrorSingularGeometry marks singular geometry.
	PPPRAIMErrorSingularGeometry PPPRAIMErrorKind = PPPRAIMErrorKind(native.PppRaimErrorSingularGeometryValue)
	// PPPRAIMErrorNumericalProtectionLevel marks a protection level that failed numerically.
	PPPRAIMErrorNumericalProtectionLevel PPPRAIMErrorKind = PPPRAIMErrorKind(native.PppRaimErrorNumericalProtectionLevelValue)
	// PPPRAIMErrorUnsupportedNoncentrality marks a noncentrality outside the supported domain.
	PPPRAIMErrorUnsupportedNoncentrality PPPRAIMErrorKind = PPPRAIMErrorKind(native.PppRaimErrorUnsupportedNoncentralityValue)
	// PPPRAIMErrorUnsupportedDOF marks residual degrees of freedom outside the supported domain.
	PPPRAIMErrorUnsupportedDOF PPPRAIMErrorKind = PPPRAIMErrorKind(native.PppRaimErrorUnsupportedDOFValue)
)

// PPPRAIMFDEErrorKind identifies which stage refused a PPP exclusion solve.
type PPPRAIMFDEErrorKind uint32

const (
	// PPPRAIMFDEErrorSolve marks a refusal of the underlying float solve.
	PPPRAIMFDEErrorSolve PPPRAIMFDEErrorKind = PPPRAIMFDEErrorKind(native.PppRaimFdeErrorSolveValue)
	// PPPRAIMFDEErrorRAIM marks a refusal of the RAIM test.
	PPPRAIMFDEErrorRAIM PPPRAIMFDEErrorKind = PPPRAIMFDEErrorKind(native.PppRaimFdeErrorRaimValue)
)

// PPPRAIMConfig controls the PPP snapshot RAIM test. Start from
// DefaultPPPRAIMConfig and set fields by name.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type PPPRAIMConfig struct {
	_ struct{}

	// FalseAlarmProbability is the false-alarm probability behind the chi-square threshold.
	FalseAlarmProbability float64
	// MissedDetectionProbability is the missed-detection probability used to scale protection levels.
	MissedDetectionProbability float64
	// MeasurementSigmaM is the residual sigma in metres, applied after the row weights.
	MeasurementSigmaM float64
	// HasChiSquareThreshold reports whether ChiSquareThreshold replaces the derived threshold.
	HasChiSquareThreshold bool
	// ChiSquareThreshold is the fixed chi-square threshold.
	ChiSquareThreshold float64
}

// PPPRAIMGeometryRow is one satellite of a snapshot geometry.
type PPPRAIMGeometryRow struct {
	// SatelliteID is the satellite identifier.
	SatelliteID string
	// LineOfSight is the receiver-to-satellite unit vector in ECEF.
	LineOfSight LineOfSight
}

// PPPRAIMProtectionLevels holds horizontal and vertical bounds. Values are
// comparable with Go's == operator.
type PPPRAIMProtectionLevels struct {
	// HPLM is the horizontal protection level in metres.
	HPLM float64
	// VPLM is the vertical protection level in metres.
	VPLM float64
}

// PPPRAIMSatelliteStatistic is one satellite's standardized residuals.
// Values are comparable with Go's == operator.
type PPPRAIMSatelliteStatistic struct {
	// SatelliteID is the satellite identifier.
	SatelliteID string
	// Code is the standardized absolute code residual.
	Code float64
	// Phase is the standardized absolute phase residual.
	Phase float64
	// Statistic is the largest testable component.
	Statistic float64
	// CodeTestable reports whether the code row has redundancy to test.
	CodeTestable bool
	// PhaseTestable reports whether the phase row has redundancy to test.
	PhaseTestable bool
}

// PPPRAIMResultValues is a detached copy of a RAIM global-test result.
type PPPRAIMResultValues struct {
	// Status is the global-test outcome.
	Status PPPRAIMStatus
	// Detected reports whether a fault was detected.
	Detected bool
	// TestStatistic is the sum of squared weighted residuals.
	TestStatistic float64
	// HasThreshold reports whether Threshold is present.
	HasThreshold bool
	// Threshold is the chi-square threshold.
	Threshold float64
	// Redundancy is the residual redundancy; it is not positive when the set cannot be tested.
	Redundancy int
	// SatelliteStatistics lists per-satellite statistics when geometry was supplied.
	SatelliteStatistics []PPPRAIMSatelliteStatistic
	// HasMostLikelyFault reports whether MostLikelyFault is present.
	HasMostLikelyFault bool
	// MostLikelyFault is the satellite with the largest statistic.
	MostLikelyFault string
	// HasHPLM reports whether HPLM is present.
	HasHPLM bool
	// HPLM is the horizontal protection level in metres.
	HPLM float64
	// HasVPLM reports whether VPLM is present.
	HasVPLM bool
	// VPLM is the vertical protection level in metres.
	VPLM float64
}

// PPPRAIMIdentificationValues is a detached copy of per-satellite statistics.
type PPPRAIMIdentificationValues struct {
	// Statistics lists one entry per satellite.
	Statistics []PPPRAIMSatelliteStatistic
	// HasMostLikelyFault reports whether MostLikelyFault is present.
	HasMostLikelyFault bool
	// MostLikelyFault is the satellite with the largest statistic.
	MostLikelyFault string
}

// PPPRAIMResult owns a RAIM global-test result.
type PPPRAIMResult struct {
	_      noCopy
	handle *native.PppRaimResult
}

// PPPRAIMIdentification owns per-satellite RAIM statistics.
type PPPRAIMIdentification struct {
	_      noCopy
	handle *native.PppRaimIdentification
}

// PPPRAIMFDEResult owns the result of a PPP fault detection and exclusion solve.
type PPPRAIMFDEResult struct {
	_      noCopy
	handle *native.PppRaimFdeResult
}

func nativePPPRAIMConfig(value PPPRAIMConfig) native.PppRaimConfig {
	value = pppraimConfigDefaults.complete(value)
	return native.PppRaimConfig{FalseAlarmProbability: value.FalseAlarmProbability, MissedDetectionProbability: value.MissedDetectionProbability, MeasurementSigmaM: value.MeasurementSigmaM, HasChiSquareThreshold: value.HasChiSquareThreshold, ChiSquareThreshold: value.ChiSquareThreshold}
}

func nativePPPRAIMGeometryRow(value PPPRAIMGeometryRow) native.PppRaimGeometryRow {
	return native.PppRaimGeometryRow{SatelliteID: value.SatelliteID, LineOfSight: native.LineOfSight{EX: value.LineOfSight.EX, EY: value.LineOfSight.EY, EZ: value.LineOfSight.EZ}}
}

func nativePPPRAIMGeometry(values []PPPRAIMGeometryRow) []native.PppRaimGeometryRow {
	out := make([]native.PppRaimGeometryRow, len(values))
	for index, value := range values {
		out[index] = nativePPPRAIMGeometryRow(value)
	}
	return out
}

func nativePPPRAIMResiduals(values []PPPFloatResidual) []native.PppFloatResidual {
	out := make([]native.PppFloatResidual, len(values))
	for index, value := range values {
		out[index] = native.PppFloatResidual{EpochIndex: value.EpochIndex, SatelliteID: value.SatelliteID, AmbiguityID: value.AmbiguityID, CodeM: value.CodeM, PhaseM: value.PhaseM, CodeWeight: value.CodeWeight, PhaseWeight: value.PhaseWeight}
	}
	return out
}

func nativeGeodeticValue(value Geodetic) native.Geodetic {
	return native.Geodetic{LatitudeRad: value.LatitudeRad, LongitudeRad: value.LongitudeRad, HeightM: value.HeightM}
}

func publicPPPRAIMStatistics(values []native.PppRaimSatelliteStatistic) []PPPRAIMSatelliteStatistic {
	out := make([]PPPRAIMSatelliteStatistic, len(values))
	for index, value := range values {
		out[index] = PPPRAIMSatelliteStatistic{SatelliteID: value.SatelliteID, Code: value.Code, Phase: value.Phase, Statistic: value.Statistic, CodeTestable: value.CodeTestable, PhaseTestable: value.PhaseTestable}
	}
	return out
}

// DefaultPPPRAIMConfig returns the engine's PPP RAIM defaults.
func DefaultPPPRAIMConfig() (PPPRAIMConfig, error) {
	value, err := native.PppRaimConfigDefault()
	return PPPRAIMConfig{FalseAlarmProbability: value.FalseAlarmProbability, MissedDetectionProbability: value.MissedDetectionProbability, MeasurementSigmaM: value.MeasurementSigmaM, HasChiSquareThreshold: value.HasChiSquareThreshold, ChiSquareThreshold: value.ChiSquareThreshold}, publicError(err)
}

// Text returns the engine's representative display text for the RAIM refusal kind.
func (kind PPPRAIMErrorKind) Text() (string, error) {
	text, err := native.PppRaimErrorText(uint32(kind))
	return text, publicError(err)
}

// Text returns the engine's representative display text for the exclusion refusal kind.
func (kind PPPRAIMFDEErrorKind) Text() (string, error) {
	text, err := native.PppRaimFdeErrorText(uint32(kind))
	return text, publicError(err)
}

// Equal compares two geometry rows through the engine.
func (value PPPRAIMGeometryRow) Equal(other PPPRAIMGeometryRow) (bool, error) {
	equal, err := native.PppRaimGeometryRowEqual(nativePPPRAIMGeometryRow(value), nativePPPRAIMGeometryRow(other))
	return equal, publicError(err)
}

// PPPRAIMGlobalTest runs the chi-square global test over float residual rows
// of a solve with stateCount estimated states. Close the returned result
// after use.
func PPPRAIMGlobalTest(residuals []PPPFloatResidual, stateCount int, config PPPRAIMConfig) (*PPPRAIMResult, error) {
	handle, err := native.PppRaimGlobalTest(nativePPPRAIMResiduals(residuals), stateCount, nativePPPRAIMConfig(config))
	if err != nil {
		return nil, publicError(err)
	}
	return &PPPRAIMResult{handle: handle}, nil
}

// PPPRAIMGlobalTestWithGeometry runs the global test with snapshot geometry,
// adding per-satellite statistics and fault identification. Close the
// returned result after use.
func PPPRAIMGlobalTestWithGeometry(residuals []PPPFloatResidual, geometry []PPPRAIMGeometryRow, config PPPRAIMConfig) (*PPPRAIMResult, error) {
	handle, err := native.PppRaimGlobalTestWithGeometry(nativePPPRAIMResiduals(residuals), nativePPPRAIMGeometry(geometry), nativePPPRAIMConfig(config))
	if err != nil {
		return nil, publicError(err)
	}
	return &PPPRAIMResult{handle: handle}, nil
}

// PPPRAIMPerSatelliteStatistics computes standardized residual statistics
// for each satellite. Close the returned identification after use.
func PPPRAIMPerSatelliteStatistics(residuals []PPPFloatResidual, geometry []PPPRAIMGeometryRow, config PPPRAIMConfig) (*PPPRAIMIdentification, error) {
	handle, err := native.PppRaimPerSatelliteStatistics(nativePPPRAIMResiduals(residuals), nativePPPRAIMGeometry(geometry), nativePPPRAIMConfig(config))
	if err != nil {
		return nil, publicError(err)
	}
	return &PPPRAIMIdentification{handle: handle}, nil
}

// ComputePPPRAIMProtectionLevels returns Brown snapshot-RAIM fault
// protection levels. The geometry must have positive residual redundancy.
func ComputePPPRAIMProtectionLevels(geometry []PPPRAIMGeometryRow, receiver Geodetic, config PPPRAIMConfig) (PPPRAIMProtectionLevels, error) {
	value, err := native.PppRaimProtectionLevelsCompute(nativePPPRAIMGeometry(geometry), nativeGeodeticValue(receiver), nativePPPRAIMConfig(config))
	return PPPRAIMProtectionLevels{HPLM: value.HPLM, VPLM: value.VPLM}, publicError(err)
}

// ComputePPPRAIMProtectionLevelsWithWeights returns Brown snapshot-RAIM
// fault protection levels using one inverse-sigma weight per geometry row.
func ComputePPPRAIMProtectionLevelsWithWeights(geometry []PPPRAIMGeometryRow, weights []float64, receiver Geodetic, config PPPRAIMConfig) (PPPRAIMProtectionLevels, error) {
	value, err := native.PppRaimProtectionLevelsWithWeights(nativePPPRAIMGeometry(geometry), weights, nativeGeodeticValue(receiver), nativePPPRAIMConfig(config))
	return PPPRAIMProtectionLevels{HPLM: value.HPLM, VPLM: value.VPLM}, publicError(err)
}

// PPPRAIMFaultFreeAccuracyBounds returns fault-free horizontal and vertical
// accuracy bounds using one inverse-sigma weight per geometry row.
func PPPRAIMFaultFreeAccuracyBounds(geometry []PPPRAIMGeometryRow, weights []float64, receiver Geodetic, config PPPRAIMConfig) (PPPRAIMProtectionLevels, error) {
	value, err := native.PppRaimFaultFreeAccuracyBounds(nativePPPRAIMGeometry(geometry), weights, nativeGeodeticValue(receiver), nativePPPRAIMConfig(config))
	return PPPRAIMProtectionLevels{HPLM: value.HPLM, VPLM: value.VPLM}, publicError(err)
}

// PPPRAIMFDEFloatEpoch runs one-epoch PPP fault detection and exclusion.
// config must describe exactly one epoch, as for SolvePPPFloatEpoch. Close
// the returned result after use.
func PPPRAIMFDEFloatEpoch(source EphemerisSource, config PPPFloatConfig, raim PPPRAIMConfig) (*PPPRAIMFDEResult, error) {
	src, err := nativeSource(source)
	if err != nil {
		return nil, err
	}
	if err := checkModes(anyUse, config); err != nil {
		return nil, err
	}
	handle, err := native.PppRaimFdeFloatEpoch(src, nativePPPFloatConfig(config), nativePPPRAIMConfig(raim))
	if err != nil {
		return nil, publicError(err)
	}
	return &PPPRAIMFDEResult{handle: handle}, nil
}

// SolvePPPFloatEpochWithRAIM solves one float epoch and applies PPP fault
// detection and exclusion to it. Close the returned result after use.
func SolvePPPFloatEpochWithRAIM(source EphemerisSource, config PPPFloatConfig, raim PPPRAIMConfig) (*PPPRAIMFDEResult, error) {
	src, err := nativeSource(source)
	if err != nil {
		return nil, err
	}
	if err := checkModes(anyUse, config); err != nil {
		return nil, err
	}
	handle, err := native.PppSolveFloatEpochWithRaim(src, nativePPPFloatConfig(config), nativePPPRAIMConfig(raim))
	if err != nil {
		return nil, publicError(err)
	}
	return &PPPRAIMFDEResult{handle: handle}, nil
}

// Close releases the result and is safe to call repeatedly.
func (result *PPPRAIMResult) Close() error {
	if result == nil || result.handle == nil {
		return nil
	}
	return publicError(result.handle.Close())
}

// Equal compares two results by their complete engine values.
func (result *PPPRAIMResult) Equal(other *PPPRAIMResult) (bool, error) {
	if result == nil || result.handle == nil || other == nil || other.handle == nil {
		return false, ErrClosed
	}
	equal, err := result.handle.Equal(other.handle)
	return equal, publicError(err)
}

// Values returns a detached copy of the result.
func (result *PPPRAIMResult) Values() (PPPRAIMResultValues, error) {
	if result == nil || result.handle == nil {
		return PPPRAIMResultValues{}, ErrClosed
	}
	value, err := result.handle.Values()
	if err != nil {
		return PPPRAIMResultValues{}, publicError(err)
	}
	return PPPRAIMResultValues{
		Status: PPPRAIMStatus(value.Status), Detected: value.Detected, TestStatistic: value.TestStatistic,
		HasThreshold: value.HasThreshold, Threshold: value.Threshold, Redundancy: value.Redundancy,
		SatelliteStatistics: publicPPPRAIMStatistics(value.SatelliteStatistics),
		HasMostLikelyFault:  value.HasMostLikelyFault, MostLikelyFault: value.MostLikelyFault,
		HasHPLM: value.HasHPLM, HPLM: value.HPLM, HasVPLM: value.HasVPLM, VPLM: value.VPLM,
	}, nil
}

// Close releases the identification and is safe to call repeatedly.
func (identification *PPPRAIMIdentification) Close() error {
	if identification == nil || identification.handle == nil {
		return nil
	}
	return publicError(identification.handle.Close())
}

// Equal compares two identifications by their complete engine values.
func (identification *PPPRAIMIdentification) Equal(other *PPPRAIMIdentification) (bool, error) {
	if identification == nil || identification.handle == nil || other == nil || other.handle == nil {
		return false, ErrClosed
	}
	equal, err := identification.handle.Equal(other.handle)
	return equal, publicError(err)
}

// Values returns a detached copy of the per-satellite statistics.
func (identification *PPPRAIMIdentification) Values() (PPPRAIMIdentificationValues, error) {
	if identification == nil || identification.handle == nil {
		return PPPRAIMIdentificationValues{}, ErrClosed
	}
	value, err := identification.handle.Values()
	if err != nil {
		return PPPRAIMIdentificationValues{}, publicError(err)
	}
	return PPPRAIMIdentificationValues{Statistics: publicPPPRAIMStatistics(value.Statistics), HasMostLikelyFault: value.HasMostLikelyFault, MostLikelyFault: value.MostLikelyFault}, nil
}

// Close releases the result and is safe to call repeatedly.
func (result *PPPRAIMFDEResult) Close() error {
	if result == nil || result.handle == nil {
		return nil
	}
	return publicError(result.handle.Close())
}

// Equal compares two results by their complete engine values.
func (result *PPPRAIMFDEResult) Equal(other *PPPRAIMFDEResult) (bool, error) {
	if result == nil || result.handle == nil || other == nil || other.handle == nil {
		return false, ErrClosed
	}
	equal, err := result.handle.Equal(other.handle)
	return equal, publicError(err)
}

// Status returns the terminal exclusion status.
func (result *PPPRAIMFDEResult) Status() (PPPRAIMFDEStatus, error) {
	if result == nil || result.handle == nil {
		return 0, ErrClosed
	}
	info, err := result.handle.Info()
	return PPPRAIMFDEStatus(info.Status), publicError(err)
}

// ExcludedSatellites returns the excluded satellite identifiers in exclusion order.
func (result *PPPRAIMFDEResult) ExcludedSatellites() ([]string, error) {
	if result == nil || result.handle == nil {
		return nil, ErrClosed
	}
	info, err := result.handle.Info()
	return info.ExcludedSatellites, publicError(err)
}

// RAIM returns a new handle to the final RAIM result. Close it after use.
func (result *PPPRAIMFDEResult) RAIM() (*PPPRAIMResult, error) {
	if result == nil || result.handle == nil {
		return nil, ErrClosed
	}
	handle, err := result.handle.Raim()
	if err != nil {
		return nil, publicError(err)
	}
	return &PPPRAIMResult{handle: handle}, nil
}

// Solution returns a new handle to the final float solution. Close it after use.
func (result *PPPRAIMFDEResult) Solution() (*PPPFloatSolution, error) {
	if result == nil || result.handle == nil {
		return nil, ErrClosed
	}
	handle, err := result.handle.Solution()
	if err != nil {
		return nil, publicError(err)
	}
	return &PPPFloatSolution{handle: handle}, nil
}
