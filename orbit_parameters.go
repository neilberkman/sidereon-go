package sidereon

import (
	"maps"
	"slices"

	"sidereon.dev/go/v4/internal/native"
)

// Correlation returns the correlation.
func (fit *OrbitParameterFit) Correlation(first string, second string) (OptionalOrbitScalar, error) {
	value, err := native.OrbitParameterFitCorrelation(nativeOrbitParameterFitHandle(fit), first, second)
	return publicOptionalOrbitScalar(value), publicError(err)
}

// Covariance returns the covariance.
func (fit *OrbitParameterFit) Covariance() (OrbitParameterCovariance, error) {
	value, err := native.OrbitParameterFitCovariance(nativeOrbitParameterFitHandle(fit))
	return publicOrbitParameterCovariance(value), publicError(err)
}

// CovarianceMatrix returns the covariance matrix.
func (fit *OrbitParameterFit) CovarianceMatrix(correlation bool) ([]float64, error) {
	value, err := native.OrbitParameterFitCovarianceMatrix(nativeOrbitParameterFitHandle(fit), correlation)
	return value, publicError(err)
}

// Equal compares the underlying values.
func (left *OrbitParameterFit) Equal(right *OrbitParameterFit) (bool, error) {
	value, err := native.OrbitParameterFitEqual(nativeOrbitParameterFitHandle(left), nativeOrbitParameterFitHandle(right))
	return value, publicError(err)
}

// ForceParameter returns the named estimate, or the zero value if the name was
// not fitted. Use Sigma to read its formal standard deviation.
func (fit *OrbitParameterFit) ForceParameter(name string) (EstimatedForceParameter, error) {
	value, err := native.OrbitParameterFitForceParameter(nativeOrbitParameterFitHandle(fit), name)
	return publicEstimatedForceParameter(value), publicError(err)
}

// ParameterName returns the parameter name.
func (fit *OrbitParameterFit) ParameterName(index uint64) (string, error) {
	value, err := native.OrbitParameterFitParameterName(nativeOrbitParameterFitHandle(fit), index)
	return value, publicError(err)
}

// Residuals returns the residuals.
func (fit *OrbitParameterFit) Residuals() ([]OrbitRTNResidual, error) {
	value, err := native.OrbitParameterFitResiduals(nativeOrbitParameterFitHandle(fit))
	return orbitMap(value, func(value native.OrbitRTNResidual) OrbitRTNResidual { return publicOrbitRTNResidual(value) }), publicError(err)
}

// Sigma returns the named parameter's formal standard deviation from the scaled
// covariance. The value is absent for an unknown name or unbounded covariance.
func (fit *OrbitParameterFit) Sigma(name string) (OptionalOrbitScalar, error) {
	value, err := native.OrbitParameterFitSigma(nativeOrbitParameterFitHandle(fit), name)
	return publicOptionalOrbitScalar(value), publicError(err)
}

// Summary returns the summary.
func (fit *OrbitParameterFit) Summary() (OrbitParameterFitSummary, error) {
	value, err := native.ReadOrbitParameterFitSummary(nativeOrbitParameterFitHandle(fit))
	return publicOrbitParameterFitSummary(value), publicError(err)
}

// StateParameterName returns the state parameter name.
func StateParameterName(index uint64) (string, error) {
	value, err := native.StateParameterName(index)
	return value, publicError(err)
}

// StateParameterNameCount returns the state parameter name count.
func StateParameterNameCount() uint64 {
	return native.StateParameterNameCount()
}

// InertialPositionSample is a GCRF position observation at a tagged instant.
type InertialPositionSample struct {
	// Epoch is the observation instant.
	Epoch ClockEpoch
	// PositionGCRFM is the observed position in metres.
	PositionGCRFM [3]float64
}

// OrbitParameterFitOptions controls estimation of the initial state and force parameters.
// Use Equal to compare values.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type OrbitParameterFitOptions struct {
	// ForceModel selects the built-in forces.
	ForceModel PropagationForceModel
	// ForceComponents configures the built-in forces.
	ForceComponents ForceModelComponents
	// GravityTideSystem selects the Earth gravity tide convention.
	GravityTideSystem GravityTideSystem
	// MuKm3S2 overrides the central gravitational parameter in km³/s² when
	// present. PropagationForceModelEarthPhaseA and
	// PropagationForceModelEarthPhaseB have their own gravitational parameter;
	// a value given here is refused with them. In a
	// PropagationForceModelComposite it applies to two-body and zonal gravity;
	// the other components keep their own values.
	MuKm3S2 *float64
	// Drag configures the atmospheric drag force when present.
	Drag *DragParameters
	// SpaceWeather supplies time-dependent atmospheric model inputs when drag is enabled.
	SpaceWeather *SpaceWeatherTable
	// AdditionalForces adds concrete forces in evaluation order.
	AdditionalForces []Force
	// EstimatedParameters lists the force parameter names in estimation order.
	EstimatedParameters []string
	// IntegratorOptions controls numerical integration. A supplied Method overrides the fallback Integrator.
	IntegratorOptions IntegratorOptions
	// PropagationContext supplies ephemeris and Earth orientation data during integration.
	PropagationContext *PropagationContext
	// ObservationSigmaM is the a priori standard deviation of one position component in metres.
	ObservationSigmaM float64
	// MaxIterations limits the number of Gauss–Newton steps.
	MaxIterations uint64
	// ConvergenceThreshold is the maximum change in normalized driver coordinates for normalized QR, or the step length in formal standard deviations for column-scaled fits.
	ConvergenceThreshold float64
	// MaxConditionNumber limits the scaled normal equation condition number for column-scaled fits.
	MaxConditionNumber float64
	// MinLedgerSamples is the sample threshold for marking a residual ledger entry low-sample.
	MinLedgerSamples uint64
	// Estimator selects the fitting algorithm. The zero value uses default normalized QR.
	Estimator OrbitParameterEstimator
}

// Equal compares fit settings, including ordered parameter names and forces.
// Ephemerides, Earth orientation, space-weather tables and additional forces
// are compared by handle identity.
func (value OrbitParameterFitOptions) Equal(other OrbitParameterFitOptions) bool {
	return value.ForceModel == other.ForceModel &&
		value.ForceComponents.Equal(other.ForceComponents) &&
		value.GravityTideSystem == other.GravityTideSystem &&
		equalPointerValue(value.MuKm3S2, other.MuKm3S2) &&
		equalPointerValue(value.Drag, other.Drag) &&
		nativeSpaceWeatherTableHandle(value.SpaceWeather) == nativeSpaceWeatherTableHandle(other.SpaceWeather) &&
		slices.EqualFunc(value.AdditionalForces, other.AdditionalForces, func(left, right Force) bool {
			return nativeForceHandle(left) == nativeForceHandle(right)
		}) &&
		slices.Equal(value.EstimatedParameters, other.EstimatedParameters) &&
		value.IntegratorOptions.Equal(other.IntegratorOptions) &&
		equalPropagationContext(value.PropagationContext, other.PropagationContext) &&
		value.ObservationSigmaM == other.ObservationSigmaM &&
		value.MaxIterations == other.MaxIterations &&
		value.ConvergenceThreshold == other.ConvergenceThreshold &&
		value.MaxConditionNumber == other.MaxConditionNumber &&
		value.MinLedgerSamples == other.MinLedgerSamples &&
		value.Estimator.equal(other.Estimator)
}

func equalPointerValue[T comparable](value, other *T) bool {
	if value == nil || other == nil {
		return value == other
	}
	return *value == *other
}

func equalPropagationContext(value, other *PropagationContext) bool {
	left, right := PropagationContext{}, PropagationContext{}
	if value != nil {
		left = *value
	}
	if other != nil {
		right = *other
	}
	return nativeDEEphemerisHandle(left.DEEphemeris) == nativeDEEphemerisHandle(right.DEEphemeris) &&
		nativeIERS2010EarthOrientationProviderHandle(left.EarthOrientation) == nativeIERS2010EarthOrientationProviderHandle(right.EarthOrientation)
}

// DefaultOrbitParameterFitOptions returns normalized QR settings with Dormand–Prince 8(5,3) selected by the estimator.
func DefaultOrbitParameterFitOptions() OrbitParameterFitOptions {
	value := native.OrbitParameterFitOptionsDefault()
	return OrbitParameterFitOptions{
		ForceModel: publicPropagationForceModel(value.ForceModel), ForceComponents: publicForceComponents(value.ForceComponents),
		GravityTideSystem: GravityTideSystem(value.GravityTideSystem),
		IntegratorOptions: publicIntegratorOptions(value.IntegratorOptions), ObservationSigmaM: value.ObservationSigmaM,
		MaxIterations: value.MaxIterations, ConvergenceThreshold: value.ConvergenceThreshold,
		MaxConditionNumber: value.MaxConditionNumber, MinLedgerSamples: value.MinLedgerSamples, Estimator: publicOrbitParameterEstimator(value.Estimator),
	}
}

func nativeOrbitParameterFitOptions(value OrbitParameterFitOptions) native.OrbitParameterFitOptions {
	value = orbitParameterFitOptionsDefaults.complete(value)
	if value.Drag != nil {
		drag := value.Drag.besideTable(value.SpaceWeather)
		value.Drag = &drag
	}
	return native.OrbitParameterFitOptions{
		ForceModel: nativePropagationForceModel(value.ForceModel), ForceComponents: nativeForceComponents(value.ForceComponents),
		GravityTideSystem:      uint32(value.GravityTideSystem),
		SolarShadow:            nativeConfiguredSolarShadow(value.ForceComponents.SolarRadiationPressure),
		EarthRadiationPressure: nativeConfiguredEarthRadiation(value.ForceComponents),
		MuKm3S2:                value.MuKm3S2, Drag: orbitOptional(value.Drag, nativeDragParameters),
		SpaceWeather:        nativeSpaceWeatherTableHandle(value.SpaceWeather),
		AdditionalForces:    orbitMap(value.AdditionalForces, nativeForceHandle),
		EstimatedParameters: value.EstimatedParameters, IntegratorOptions: nativeIntegratorOptions(value.IntegratorOptions),
		Context: nativePropagationContext(value.PropagationContext), ObservationSigmaM: value.ObservationSigmaM,
		MaxIterations: value.MaxIterations, ConvergenceThreshold: value.ConvergenceThreshold,
		MaxConditionNumber: value.MaxConditionNumber, MinLedgerSamples: value.MinLedgerSamples, Estimator: value.Estimator.nativeValue(),
	}
}

func nativeInertialPositionSample(value InertialPositionSample) native.InertialPositionSample {
	return native.InertialPositionSample{Epoch: nativeClockEpoch(value.Epoch), PositionGCRFM: value.PositionGCRFM}
}

// FitInertialOrbitParameters estimates the initial state and selected force parameters from GCRF positions.
func FitInertialOrbitParameters(samples []InertialPositionSample, satellite string, initialState *CartesianState, options OrbitParameterFitOptions) (*OrbitParameterFit, error) {
	return fitInertialOrbitParameters(samples, satellite, initialState, options, nil)
}

// FitInertialOrbitParametersWithValidity estimates from GCRF positions with the specified UT1 coverage behavior.
//
// The UT1 policy of the call also applies to the built-in Earth-orientation
// provider, used by force models that need one when options.PropagationContext
// gives none. A provider given by the caller keeps its own policy; one that
// differs from the call is refused with the error kind
// "ut1_validity_mismatch".
func FitInertialOrbitParametersWithValidity(samples []InertialPositionSample, satellite string, initialState *CartesianState, options OrbitParameterFitOptions, permissive bool) (*OrbitParameterFit, error) {
	return fitInertialOrbitParameters(samples, satellite, initialState, options, &permissive)
}

func fitInertialOrbitParameters(samples []InertialPositionSample, satellite string, initialState *CartesianState, options OrbitParameterFitOptions, permissive *bool) (*OrbitParameterFit, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	if err := refuseClosedForces("options.AdditionalForces", options.AdditionalForces); err != nil {
		return nil, err
	}
	value, err := native.FitInertialOrbitParameters(orbitMap(samples, nativeInertialPositionSample), satellite,
		orbitOptional(initialState, nativeCartesian), nativeOrbitParameterFitOptions(options), permissive)
	if err != nil {
		return nil, publicError(err)
	}
	return publicOrbitParameterFit(value), nil
}

// FitSP3ECEFOrbitParameters estimates the initial state and selected force parameters from SP3 positions.
func FitSP3ECEFOrbitParameters(product *SP3, provider *IERS2010EarthOrientationProvider, satellite string, initialState *CartesianState, options OrbitParameterFitOptions) (*OrbitParameterFit, error) {
	return fitSP3ECEFOrbitParameters(product, provider, satellite, initialState, options, nil)
}

// FitSP3ECEFOrbitParametersWithValidity estimates from SP3 positions with the specified UT1 coverage behavior.
//
// The UT1 policy of the call also applies to the built-in Earth-orientation
// provider, used by force models that need one when options.PropagationContext
// gives none. A provider given by the caller keeps its own policy; one that
// differs from the call is refused with the error kind
// "ut1_validity_mismatch".
func FitSP3ECEFOrbitParametersWithValidity(product *SP3, provider *IERS2010EarthOrientationProvider, satellite string, initialState *CartesianState, options OrbitParameterFitOptions, permissive bool) (*OrbitParameterFit, error) {
	return fitSP3ECEFOrbitParameters(product, provider, satellite, initialState, options, &permissive)
}

func fitSP3ECEFOrbitParameters(product *SP3, provider *IERS2010EarthOrientationProvider, satellite string, initialState *CartesianState, options OrbitParameterFitOptions, permissive *bool) (*OrbitParameterFit, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	if err := refuseClosedForces("options.AdditionalForces", options.AdditionalForces); err != nil {
		return nil, err
	}
	value, err := native.FitSP3ECEFOrbitParameters(nativeSP3Handle(product), nativeIERS2010EarthOrientationProviderHandle(provider), satellite,
		orbitOptional(initialState, nativeCartesian), nativeOrbitParameterFitOptions(options), permissive)
	if err != nil {
		return nil, publicError(err)
	}
	return publicOrbitParameterFit(value), nil
}

// StateParameterNames returns the six initial-state parameter names in covariance order.
func StateParameterNames() ([]string, error) {
	if err := backendUnavailable(); err != nil {
		return nil, err
	}
	return orbitParameterNames(StateParameterNameCount(), StateParameterName)
}

// ParameterNames returns the fitted parameter names in covariance order.
func (fit *OrbitParameterFit) ParameterNames() ([]string, error) {
	summary, err := fit.Summary()
	if err != nil {
		return nil, err
	}
	return orbitParameterNames(summary.ParameterCount, fit.ParameterName)
}

func orbitParameterNames(count uint64, nameAt func(uint64) (string, error)) ([]string, error) {
	names := make([]string, 0)
	for i := range count {
		name, err := nameAt(i)
		if err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, nil
}

// ForceParameters returns the fitted force parameters in estimation order.
func (fit *OrbitParameterFit) ForceParameters() ([]EstimatedForceParameter, error) {
	summary, err := fit.Summary()
	if err != nil {
		return nil, err
	}
	parameters := make([]EstimatedForceParameter, 0)
	for index := range summary.ForceParameterCount {
		value, err := native.OrbitParameterFitForceParameterAt(nativeOrbitParameterFitHandle(fit), index)
		if err != nil {
			return nil, publicError(err)
		}
		parameters = append(parameters, publicEstimatedForceParameter(value))
	}
	return parameters, nil
}

// NormalizedQROptions controls driver scaling and factorization for normalized QR.
//
// A zero in a field without a flag counts as not stated: the engine's default
// applies.
type NormalizedQROptions struct {
	// PositionScaleM is the Cartesian position driver scale in metres.
	PositionScaleM float64
	// PositionToleranceM overrides the DP853 position tolerance in metres when present.
	PositionToleranceM OptionalOrbitScalar
	// ForceParameterScales overrides driver scales by force parameter name.
	ForceParameterScales map[string]float64
	// QRThreshold is the absolute QR diagonal threshold for the normalized design.
	QRThreshold float64
	// HasQRThreshold reports that QRThreshold is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero QRThreshold.
	HasQRThreshold bool
	// CovarianceThreshold is the absolute QR diagonal threshold for the formal normal matrix.
	CovarianceThreshold float64
	// HasCovarianceThreshold reports that CovarianceThreshold is stated, also when it is zero.
	// Otherwise the engine's default applies to a zero CovarianceThreshold.
	HasCovarianceThreshold bool
	// MaxEvaluations limits evaluations of measurements and their Jacobian.
	MaxEvaluations uint64
}

// DefaultNormalizedQROptions returns the core's normalized QR controls.
func DefaultNormalizedQROptions() NormalizedQROptions {
	return publicNormalizedQROptions(native.DefaultNormalizedQROptions())
}

func publicNormalizedQROptions(value native.NormalizedQROptions) NormalizedQROptions {
	return NormalizedQROptions{
		PositionScaleM: value.PositionScaleM, PositionToleranceM: OptionalOrbitScalar(value.PositionToleranceM),
		ForceParameterScales: value.ForceParameterScales, HasQRThreshold: true, QRThreshold: value.QRThreshold,
		HasCovarianceThreshold: true, CovarianceThreshold: value.CovarianceThreshold, MaxEvaluations: value.MaxEvaluations,
	}
}

func nativeNormalizedQROptions(value NormalizedQROptions) native.NormalizedQROptions {
	value = normalizedQROptionsDefaults.complete(value)
	return native.NormalizedQROptions{
		PositionScaleM: value.PositionScaleM, PositionToleranceM: nativeOptionalOrbitScalar(value.PositionToleranceM),
		ForceParameterScales: value.ForceParameterScales, QRThreshold: value.QRThreshold,
		CovarianceThreshold: value.CovarianceThreshold, MaxEvaluations: value.MaxEvaluations,
	}
}

// Equal compares normalized QR settings, including the force parameter scale map.
func (options NormalizedQROptions) Equal(other NormalizedQROptions) (bool, error) {
	equal, err := native.NormalizedQROptionsEqual(nativeNormalizedQROptions(options), nativeNormalizedQROptions(other))
	return equal, publicError(err)
}

// OrbitParameterEstimator selects column-scaled least squares or normalized QR.
// The zero value selects normalized QR with its default controls.
type OrbitParameterEstimator struct {
	columnScaled bool
	normalizedQR *NormalizedQROptions
}

// OrbitParameterEstimatorColumnScaled selects column-scaled least squares with line search.
func OrbitParameterEstimatorColumnScaled() OrbitParameterEstimator {
	return OrbitParameterEstimator{columnScaled: true}
}

// OrbitParameterEstimatorNormalizedQR selects Gauss–Newton with normalized drivers and QR factorization.
// Pass nil to use the default controls.
func OrbitParameterEstimatorNormalizedQR(options *NormalizedQROptions) OrbitParameterEstimator {
	if options == nil {
		return DefaultOrbitParameterEstimator()
	}
	value := stated(*options)
	value.ForceParameterScales = maps.Clone(value.ForceParameterScales)
	return OrbitParameterEstimator{normalizedQR: &value}
}

// DefaultOrbitParameterEstimator returns normalized QR with its default controls.
func DefaultOrbitParameterEstimator() OrbitParameterEstimator {
	return publicOrbitParameterEstimator(native.DefaultOrbitParameterEstimator())
}

// Kind returns the estimator name, "column_scaled" or "normalized_qr".
func (estimator OrbitParameterEstimator) Kind() string {
	if estimator.columnScaled {
		return "column_scaled"
	}
	return "normalized_qr"
}

// NormalizedQROptions returns the normalized QR controls and whether normalized QR is selected.
// The returned controls own their scale map.
func (estimator OrbitParameterEstimator) NormalizedQROptions() (NormalizedQROptions, bool) {
	if estimator.columnScaled {
		return NormalizedQROptions{}, false
	}
	if estimator.normalizedQR == nil {
		return DefaultNormalizedQROptions(), true
	}
	value := *estimator.normalizedQR
	value.ForceParameterScales = maps.Clone(value.ForceParameterScales)
	return value, true
}

// Equal compares estimator algorithms and their controls by value.
func (estimator OrbitParameterEstimator) Equal(other OrbitParameterEstimator) (bool, error) {
	equal, err := native.OrbitParameterEstimatorEqual(estimator.nativeValue(), other.nativeValue())
	return equal, publicError(err)
}

func (estimator OrbitParameterEstimator) equal(other OrbitParameterEstimator) bool {
	equal, err := estimator.Equal(other)
	panicIfBackendUnavailable(err)
	return err == nil && equal
}

func (estimator OrbitParameterEstimator) nativeValue() native.OrbitParameterEstimator {
	return native.OrbitParameterEstimator{
		ColumnScaled: estimator.columnScaled, NormalizedQR: orbitOptional(estimator.normalizedQR, nativeNormalizedQROptions),
	}
}

func publicOrbitParameterEstimator(value native.OrbitParameterEstimator) OrbitParameterEstimator {
	return OrbitParameterEstimator{
		columnScaled: value.ColumnScaled, normalizedQR: orbitOptional(value.NormalizedQR, publicNormalizedQROptions),
	}
}

// FormalOrbitParameterCovariance contains detached, unscaled formal covariance and correlations.
type FormalOrbitParameterCovariance struct {
	// Dimension is the number of fit parameters.
	Dimension uint64
	// Matrix is the row-major physical covariance in fit units.
	Matrix []float64
	// Correlation is the row-major correlation matrix.
	Correlation []float64
	// VarianceFactor is the a-posteriori factor when residual degrees of freedom are positive.
	VarianceFactor OptionalOrbitScalar
	// DegreesOfFreedom is the number of residual components minus the number of fit parameters.
	DegreesOfFreedom uint64
}

// Equal compares covariance and correlation entries by value.
func (value FormalOrbitParameterCovariance) Equal(other FormalOrbitParameterCovariance) bool {
	return value.Dimension == other.Dimension &&
		value.DegreesOfFreedom == other.DegreesOfFreedom && value.VarianceFactor.Equal(other.VarianceFactor) &&
		slices.Equal(value.Matrix, other.Matrix) && slices.Equal(value.Correlation, other.Correlation)
}

// OptionalOrbitCount contains an orbit-parameter fit count when available.
type OptionalOrbitCount struct {
	// Present reports whether the count is available.
	Present bool
	// Value is the count, or zero when absent.
	Value uint64
}

// FormalOrbitParameterFit owns the fitted orbit and its unscaled formal covariance.
// It must not be copied after first use.
type FormalOrbitParameterFit struct {
	_      noCopy
	handle *native.FormalOrbitParameterFit
}

func (fit *FormalOrbitParameterFit) nativeHandle() *native.FormalOrbitParameterFit {
	if fit == nil {
		return nil
	}
	return fit.handle
}

// Close releases the formal fit. It is safe to call more than once.
func (fit *FormalOrbitParameterFit) Close() error {
	return publicError(fit.nativeHandle().Close())
}

// Fit returns an independently owned orbit fit with the a-posteriori scaled covariance.
func (fit *FormalOrbitParameterFit) Fit() (*OrbitParameterFit, error) {
	value, err := fit.nativeHandle().Fit()
	if err != nil {
		return nil, publicError(err)
	}
	return publicOrbitParameterFit(value), nil
}

// Evaluations returns the normalized-QR measurement and Jacobian evaluation
// count, including the seed evaluation. Column-scaled fits have no count.
func (fit *FormalOrbitParameterFit) Evaluations() (OptionalOrbitCount, error) {
	count, present, err := fit.nativeHandle().Evaluations()
	return OptionalOrbitCount{Present: present, Value: count}, publicError(err)
}

// FormalCovariance returns the unscaled physical formal covariance, or nil when unavailable.
func (fit *FormalOrbitParameterFit) FormalCovariance() (*FormalOrbitParameterCovariance, error) {
	summary, matrix, correlation, err := fit.nativeHandle().Covariance()
	if err != nil || !summary.Present {
		return nil, publicError(err)
	}
	return &FormalOrbitParameterCovariance{
		Dimension: summary.Dimension, Matrix: matrix, Correlation: correlation,
		VarianceFactor: OptionalOrbitScalar(summary.VarianceFactor), DegreesOfFreedom: summary.DegreesOfFreedom,
	}, nil
}

// Sigma returns a named parameter's formal standard deviation when available.
func (fit *FormalOrbitParameterFit) Sigma(name string) (OptionalOrbitScalar, error) {
	value, err := fit.nativeHandle().Sigma(name)
	return OptionalOrbitScalar(value), publicError(err)
}

// Correlation returns the formal correlation of two named parameters when available.
func (fit *FormalOrbitParameterFit) Correlation(first, second string) (OptionalOrbitScalar, error) {
	value, err := fit.nativeHandle().Correlation(first, second)
	return OptionalOrbitScalar(value), publicError(err)
}

// Equal compares the fitted orbit, formal covariance and optional evaluation count by value.
func (fit *FormalOrbitParameterFit) Equal(other *FormalOrbitParameterFit) (bool, error) {
	value, err := fit.nativeHandle().Equal(other.nativeHandle())
	return value, publicError(err)
}

// FitInertialOrbitParametersWithFormalCovariance fits GCRF positions and reports unscaled formal covariance.
func FitInertialOrbitParametersWithFormalCovariance(samples []InertialPositionSample, satellite string, initialState *CartesianState, options OrbitParameterFitOptions) (*FormalOrbitParameterFit, error) {
	return fitInertialOrbitParametersWithFormalCovariance(samples, satellite, initialState, options, nil)
}

// FitInertialOrbitParametersWithFormalCovarianceAndValidity fits GCRF positions with the specified UT1 coverage behavior.
//
// The UT1 policy of the call also applies to the built-in Earth-orientation
// provider, used by force models that need one when options.PropagationContext
// gives none. A provider given by the caller keeps its own policy; one that
// differs from the call is refused with the error kind
// "ut1_validity_mismatch".
func FitInertialOrbitParametersWithFormalCovarianceAndValidity(samples []InertialPositionSample, satellite string, initialState *CartesianState, options OrbitParameterFitOptions, permissive bool) (*FormalOrbitParameterFit, error) {
	return fitInertialOrbitParametersWithFormalCovariance(samples, satellite, initialState, options, &permissive)
}

func fitInertialOrbitParametersWithFormalCovariance(samples []InertialPositionSample, satellite string, initialState *CartesianState, options OrbitParameterFitOptions, permissive *bool) (*FormalOrbitParameterFit, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	if err := refuseClosedForces("options.AdditionalForces", options.AdditionalForces); err != nil {
		return nil, err
	}
	value, err := native.FitInertialOrbitParametersWithFormalCovariance(orbitMap(samples, nativeInertialPositionSample), satellite,
		orbitOptional(initialState, nativeCartesian), nativeOrbitParameterFitOptions(options), permissive)
	if err != nil {
		return nil, publicError(err)
	}
	return &FormalOrbitParameterFit{handle: value}, nil
}

// FitSP3ECEFOrbitParametersWithFormalCovariance fits terrestrial SP3 positions and reports unscaled formal covariance.
func FitSP3ECEFOrbitParametersWithFormalCovariance(product *SP3, provider *IERS2010EarthOrientationProvider, satellite string, initialState *CartesianState, options OrbitParameterFitOptions) (*FormalOrbitParameterFit, error) {
	return fitSP3ECEFOrbitParametersWithFormalCovariance(product, provider, satellite, initialState, options, nil)
}

// FitSP3ECEFOrbitParametersWithFormalCovarianceAndValidity fits terrestrial SP3 positions with the specified UT1 coverage behavior.
//
// The UT1 policy of the call also applies to the built-in Earth-orientation
// provider, used by force models that need one when options.PropagationContext
// gives none. A provider given by the caller keeps its own policy; one that
// differs from the call is refused with the error kind
// "ut1_validity_mismatch".
func FitSP3ECEFOrbitParametersWithFormalCovarianceAndValidity(product *SP3, provider *IERS2010EarthOrientationProvider, satellite string, initialState *CartesianState, options OrbitParameterFitOptions, permissive bool) (*FormalOrbitParameterFit, error) {
	return fitSP3ECEFOrbitParametersWithFormalCovariance(product, provider, satellite, initialState, options, &permissive)
}

func fitSP3ECEFOrbitParametersWithFormalCovariance(product *SP3, provider *IERS2010EarthOrientationProvider, satellite string, initialState *CartesianState, options OrbitParameterFitOptions, permissive *bool) (*FormalOrbitParameterFit, error) {
	if err := checkModes(anyUse, options); err != nil {
		return nil, err
	}
	if err := refuseClosedForces("options.AdditionalForces", options.AdditionalForces); err != nil {
		return nil, err
	}
	value, err := native.FitSP3ECEFOrbitParametersWithFormalCovariance(nativeSP3Handle(product), nativeIERS2010EarthOrientationProviderHandle(provider), satellite,
		orbitOptional(initialState, nativeCartesian), nativeOrbitParameterFitOptions(options), permissive)
	if err != nil {
		return nil, publicError(err)
	}
	return &FormalOrbitParameterFit{handle: value}, nil
}
