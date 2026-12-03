//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
#include <stdlib.h>
*/
import "C"

import (
	"maps"
	"runtime"
	"slices"
	"unsafe"
)

func OrbitParameterFitCorrelation(fit *OrbitParameterFit, first string, second string) (OptionalOrbitScalar, error) {
	firstC := C.CBytes([]byte(first))
	defer C.free(firstC)
	secondC := C.CBytes([]byte(second))
	defer C.free(secondC)
	return withOrbitHandles([]*positioningHandle{fit.orbitHandle()}, func(pointers []unsafe.Pointer) (OptionalOrbitScalar, error) {
		var value C.SidereonOptionalOrbitScalar
		err := callStatus(func() uint32 {
			return uint32(C.sidereon_orbit_parameter_fit_correlation((*C.SidereonOrbitParameterFit)(pointers[0]), C.SidereonOrbitParameterName{data: (*C.uint8_t)(firstC), len: C.size_t(len(first))}, C.SidereonOrbitParameterName{data: (*C.uint8_t)(secondC), len: C.size_t(len(second))}, &value))
		})
		return orbitOptionalOrbitScalarFromC(value), err
	})
}

func OrbitParameterFitCovariance(fit *OrbitParameterFit) (OrbitParameterCovariance, error) {
	return withOrbitHandles([]*positioningHandle{fit.orbitHandle()}, func(pointers []unsafe.Pointer) (OrbitParameterCovariance, error) {
		var value C.SidereonOrbitParameterCovariance
		err := callStatus(func() uint32 {
			return uint32(C.sidereon_orbit_parameter_fit_covariance((*C.SidereonOrbitParameterFit)(pointers[0]), &value))
		})
		return orbitOrbitParameterCovarianceFromC(value), err
	})
}

func OrbitParameterFitCovarianceMatrix(fit *OrbitParameterFit, correlation bool) ([]float64, error) {
	return withOrbitHandles([]*positioningHandle{fit.orbitHandle()}, func(pointers []unsafe.Pointer) ([]float64, error) {
		raw, err := orbitReadRows("orbit parameter fit covariance matrix", func(out *C.double, capacity C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_orbit_parameter_fit_covariance_matrix((*C.SidereonOrbitParameterFit)(pointers[0]), C.bool(correlation), out, capacity, written, required)
		})
		if err != nil {
			return nil, err
		}
		return orbitMap(raw, func(item C.double) float64 { return float64(item) }), nil
	})
}

func OrbitParameterFitEqual(left *OrbitParameterFit, right *OrbitParameterFit) (bool, error) {
	return withOrbitHandles([]*positioningHandle{left.orbitHandle(), right.orbitHandle()}, func(pointers []unsafe.Pointer) (bool, error) {
		var value C.bool
		err := callStatus(func() uint32 {
			return uint32(C.sidereon_orbit_parameter_fit_equal((*C.SidereonOrbitParameterFit)(pointers[0]), (*C.SidereonOrbitParameterFit)(pointers[1]), &value))
		})
		return bool(value), err
	})
}

func OrbitParameterFitForceParameter(fit *OrbitParameterFit, name string) (EstimatedForceParameter, error) {
	nameC := C.CBytes([]byte(name))
	defer C.free(nameC)
	return withOrbitHandles([]*positioningHandle{fit.orbitHandle()}, func(pointers []unsafe.Pointer) (EstimatedForceParameter, error) {
		var value C.SidereonEstimatedForceParameter
		err := callStatus(func() uint32 {
			return uint32(C.sidereon_orbit_parameter_fit_force_parameter((*C.SidereonOrbitParameterFit)(pointers[0]), C.SidereonOrbitParameterName{data: (*C.uint8_t)(nameC), len: C.size_t(len(name))}, &value))
		})
		result := orbitEstimatedForceParameterFromC(value)
		if bool(value.present) {
			result.Name = name
		}
		return result, err
	})
}

func OrbitParameterFitForceParameterAt(fit *OrbitParameterFit, index uint64) (EstimatedForceParameter, error) {
	return withOrbitHandles([]*positioningHandle{fit.orbitHandle()}, func(pointers []unsafe.Pointer) (EstimatedForceParameter, error) {
		var value C.SidereonEstimatedForceParameter
		name, err := orbitText("orbit fit force parameter name", func(out *C.uint8_t, capacity C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_orbit_parameter_fit_force_parameter_at((*C.SidereonOrbitParameterFit)(pointers[0]), C.size_t(index), out, capacity, written, required, &value)
		})
		result := orbitEstimatedForceParameterFromC(value)
		result.Name = name
		return result, err
	})
}

func OrbitParameterFitParameterName(fit *OrbitParameterFit, index uint64) (string, error) {
	return withOrbitHandles([]*positioningHandle{fit.orbitHandle()}, func(pointers []unsafe.Pointer) (string, error) {
		return orbitText("orbit parameter fit parameter name", func(out *C.uint8_t, capacity C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_orbit_parameter_fit_parameter_name((*C.SidereonOrbitParameterFit)(pointers[0]), C.size_t(index), out, capacity, written, required)
		})
	})
}

func OrbitParameterFitResiduals(fit *OrbitParameterFit) ([]OrbitRTNResidual, error) {
	return withOrbitHandles([]*positioningHandle{fit.orbitHandle()}, func(pointers []unsafe.Pointer) ([]OrbitRTNResidual, error) {
		raw, err := orbitReadRows("orbit parameter fit residuals", func(out *C.SidereonOrbitRtnResidual, capacity C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_orbit_parameter_fit_residuals((*C.SidereonOrbitParameterFit)(pointers[0]), out, capacity, written, required)
		})
		if err != nil {
			return nil, err
		}
		return orbitMap(raw, func(item C.SidereonOrbitRtnResidual) OrbitRTNResidual { return orbitOrbitRTNResidualFromC(item) }), nil
	})
}

func OrbitParameterFitSigma(fit *OrbitParameterFit, name string) (OptionalOrbitScalar, error) {
	nameC := C.CBytes([]byte(name))
	defer C.free(nameC)
	return withOrbitHandles([]*positioningHandle{fit.orbitHandle()}, func(pointers []unsafe.Pointer) (OptionalOrbitScalar, error) {
		var value C.SidereonOptionalOrbitScalar
		err := callStatus(func() uint32 {
			return uint32(C.sidereon_orbit_parameter_fit_sigma((*C.SidereonOrbitParameterFit)(pointers[0]), C.SidereonOrbitParameterName{data: (*C.uint8_t)(nameC), len: C.size_t(len(name))}, &value))
		})
		return orbitOptionalOrbitScalarFromC(value), err
	})
}

func ReadOrbitParameterFitSummary(fit *OrbitParameterFit) (OrbitParameterFitSummary, error) {
	return withOrbitHandles([]*positioningHandle{fit.orbitHandle()}, func(pointers []unsafe.Pointer) (OrbitParameterFitSummary, error) {
		var value C.SidereonOrbitParameterFitSummary
		err := callStatus(func() uint32 {
			return uint32(C.sidereon_orbit_parameter_fit_summary((*C.SidereonOrbitParameterFit)(pointers[0]), &value))
		})
		return orbitOrbitParameterFitSummaryFromC(value), err
	})
}

func StateParameterName(index uint64) (string, error) {
	return orbitText("state parameter name", func(out *C.uint8_t, capacity C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_state_parameter_name(C.size_t(index), out, capacity, written, required)
	})
}

func StateParameterNameCount() uint64 {
	value := C.sidereon_state_parameter_name_count()
	return uint64(value)
}

func OrbitParameterFitOptionsDefault() OrbitParameterFitOptions {
	value := C.sidereon_orbit_parameter_fit_options_v2_default()
	return OrbitParameterFitOptions{
		GravityTideSystem: uint32(value.gravity_tide_system),
		ForceModel:        uint32(value.force_model), ForceComponents: forceModelComponentsFromC(value.force_components),
		IntegratorOptions: orbitIntegratorOptionsV2FromC(value.integrator_options), ObservationSigmaM: float64(value.observation_sigma_m),
		MaxIterations: uint64(value.max_iterations), ConvergenceThreshold: float64(value.convergence_threshold),
		MaxConditionNumber: float64(value.max_condition_number), MinLedgerSamples: uint64(value.min_ledger_samples), Estimator: orbitEstimatorFromC(value.estimator),
	}
}

func FitInertialOrbitParameters(samples []InertialPositionSample, satellite string, initialState *CartesianState, options OrbitParameterFitOptions, permissive *bool) (*OrbitParameterFit, error) {
	rows := orbitMap(samples, func(sample InertialPositionSample) C.SidereonInertialPositionSample {
		return C.SidereonInertialPositionSample{epoch: clockEpochToC(sample.Epoch), position_gcrf_m: orbitVectorToC(sample.PositionGCRFM).xyz}
	})
	return withOrbitParameterFit(nil, satellite, initialState, options, newOrbitOrbitParameterFit, func(_ []unsafe.Pointer, token *C.char, initial *C.SidereonCartesianState, raw *C.SidereonOrbitParameterFitOptionsV2, out **C.SidereonOrbitParameterFit) C.enum_SidereonStatus {
		if permissive != nil {
			return C.sidereon_fit_inertial_orbit_parameters_with_validity_v2(unsafe.SliceData(rows), C.size_t(len(rows)), token, initial, raw, C.bool(*permissive), out)
		}
		return C.sidereon_fit_inertial_orbit_parameters_v2(unsafe.SliceData(rows), C.size_t(len(rows)), token, initial, raw, out)
	})
}

func FitSP3ECEFOrbitParameters(product *SP3, provider *IERS2010EarthOrientationProvider, satellite string, initialState *CartesianState, options OrbitParameterFitOptions, permissive *bool) (*OrbitParameterFit, error) {
	handles := []*positioningHandle{orbitSP3Handle(product)}
	if provider != nil {
		handles = append(handles, provider.orbitHandle())
	}
	return withOrbitParameterFit(handles, satellite, initialState, options, newOrbitOrbitParameterFit, func(pointers []unsafe.Pointer, token *C.char, initial *C.SidereonCartesianState, raw *C.SidereonOrbitParameterFitOptionsV2, out **C.SidereonOrbitParameterFit) C.enum_SidereonStatus {
		var orientation *C.SidereonIers2010EarthOrientationProvider
		if provider != nil {
			orientation = (*C.SidereonIers2010EarthOrientationProvider)(pointers[1])
		}
		product := (*C.SidereonSp3)(pointers[0])
		if permissive != nil {
			return C.sidereon_fit_sp3_ecef_orbit_parameters_with_validity_v2(product, orientation, token, initial, raw, C.bool(*permissive), out)
		}
		return C.sidereon_fit_sp3_ecef_orbit_parameters_v2(product, orientation, token, initial, raw, out)
	})
}
func FitInertialOrbitParametersWithFormalCovariance(samples []InertialPositionSample, satellite string, initialState *CartesianState, options OrbitParameterFitOptions, permissive *bool) (*FormalOrbitParameterFit, error) {
	rows := orbitMap(samples, func(sample InertialPositionSample) C.SidereonInertialPositionSample {
		return C.SidereonInertialPositionSample{epoch: clockEpochToC(sample.Epoch), position_gcrf_m: orbitVectorToC(sample.PositionGCRFM).xyz}
	})
	return withOrbitParameterFit(nil, satellite, initialState, options, newFormalOrbitParameterFit, func(_ []unsafe.Pointer, token *C.char, initial *C.SidereonCartesianState, raw *C.SidereonOrbitParameterFitOptionsV2, out **C.SidereonFormalOrbitParameterFit) C.enum_SidereonStatus {
		if permissive != nil {
			return C.sidereon_fit_inertial_orbit_parameters_with_formal_covariance_and_validity(unsafe.SliceData(rows), C.size_t(len(rows)), token, initial, raw, C.bool(*permissive), out)
		}
		return C.sidereon_fit_inertial_orbit_parameters_with_formal_covariance(unsafe.SliceData(rows), C.size_t(len(rows)), token, initial, raw, out)
	})
}

func FitSP3ECEFOrbitParametersWithFormalCovariance(product *SP3, provider *IERS2010EarthOrientationProvider, satellite string, initialState *CartesianState, options OrbitParameterFitOptions, permissive *bool) (*FormalOrbitParameterFit, error) {
	handles := []*positioningHandle{orbitSP3Handle(product)}
	if provider != nil {
		handles = append(handles, provider.orbitHandle())
	}
	return withOrbitParameterFit(handles, satellite, initialState, options, newFormalOrbitParameterFit, func(pointers []unsafe.Pointer, token *C.char, initial *C.SidereonCartesianState, raw *C.SidereonOrbitParameterFitOptionsV2, out **C.SidereonFormalOrbitParameterFit) C.enum_SidereonStatus {
		var orientation *C.SidereonIers2010EarthOrientationProvider
		if provider != nil {
			orientation = (*C.SidereonIers2010EarthOrientationProvider)(pointers[1])
		}
		product := (*C.SidereonSp3)(pointers[0])
		if permissive != nil {
			return C.sidereon_fit_sp3_ecef_orbit_parameters_with_formal_covariance_and_validity(product, orientation, token, initial, raw, C.bool(*permissive), out)
		}
		return C.sidereon_fit_sp3_ecef_orbit_parameters_with_formal_covariance(product, orientation, token, initial, raw, out)
	})
}
func withOrbitParameterFit[Raw, Fit any](handles []*positioningHandle, satellite string, initialState *CartesianState, options OrbitParameterFitOptions, adopt func(Raw, error) (*Fit, error), call func([]unsafe.Pointer, *C.char, *C.SidereonCartesianState, *C.SidereonOrbitParameterFitOptionsV2, *Raw) C.enum_SidereonStatus) (*Fit, error) {
	token, err := copyNativeCString(satellite, "satellite")
	if err != nil {
		return nil, err
	}
	defer C.free(token)
	var initial *C.SidereonCartesianState
	if initialState != nil {
		value := cCartesianState(*initialState)
		initial = &value
	}
	firstForce := len(handles)
	for _, force := range options.AdditionalForces {
		handles = append(handles, force.orbitHandle())
	}
	afterForces := len(handles)
	if options.SpaceWeather != nil {
		handles = append(handles, orbitSpaceWeatherTableHandle(options.SpaceWeather))
	}
	return withOrbitContext(handles, options.Context, func(pointers []unsafe.Pointer, context *C.SidereonPropagationContext) (*Fit, error) {
		var pins runtime.Pinner
		defer pins.Unpin()
		raw := orbitParameterFitOptionsToC(options, &pins)
		forces := orbitMap(pointers[firstForce:afterForces], func(pointer unsafe.Pointer) *C.SidereonForceModel {
			return (*C.SidereonForceModel)(pointer)
		})
		raw.additional_forces = pinOrbitSlice(&pins, forces)
		raw.additional_force_count = C.size_t(len(forces))
		if options.SpaceWeather != nil {
			raw.space_weather = (*C.SidereonSpaceWeatherTable)(pointers[afterForces])
		}
		if context != nil {
			pins.Pin(context)
			raw.propagation_context = context
		}
		var value Raw
		err := callStatus(func() uint32 {
			return uint32(call(pointers, (*C.char)(token), initial, &raw, &value))
		})
		return adopt(value, err)
	})
}

func orbitParameterFitOptionsToC(value OrbitParameterFitOptions, pins *runtime.Pinner) C.SidereonOrbitParameterFitOptionsV2 {
	names := make([]C.SidereonOrbitParameterName, len(value.EstimatedParameters))
	for i, name := range value.EstimatedParameters {
		bytes := []byte(name)
		names[i] = C.SidereonOrbitParameterName{
			data: (*C.uint8_t)(unsafe.Pointer(pinOrbitSlice(pins, bytes))), len: C.size_t(len(bytes)),
		}
	}
	raw := C.SidereonOrbitParameterFitOptionsV2{
		gravity_tide_system: C.uint32_t(value.GravityTideSystem),
		force_model:         C.uint32_t(value.ForceModel), force_components: cForceModelComponents(value.ForceComponents),
		estimated_parameters: pinOrbitSlice(pins, names), estimated_parameter_count: C.size_t(len(names)),
		integrator_options: orbitIntegratorOptionsV2ToC(value.IntegratorOptions), observation_sigma_m: C.double(value.ObservationSigmaM),
		max_iterations: C.size_t(value.MaxIterations), convergence_threshold: C.double(value.ConvergenceThreshold),
		max_condition_number: C.double(value.MaxConditionNumber), min_ledger_samples: C.size_t(value.MinLedgerSamples),
		estimator: orbitEstimatorToC(value.Estimator, pins),
	}
	if value.MuKm3S2 != nil {
		raw.mu_km3_s2 = pinOrbitValue(pins, C.double(*value.MuKm3S2))
	}
	if value.Drag != nil {
		raw.drag = pinOrbitValue(pins, cDragParameters(*value.Drag))
	}
	if value.SolarShadow != nil {
		raw.solar_shadow = pinOrbitValue(pins, orbitRadiationShadowOptionsToC(*value.SolarShadow))
	}
	if value.EarthRadiationPressure != nil {
		raw.earth_radiation_pressure = pinOrbitValue(pins, orbitEarthRadiationToC(*value.EarthRadiationPressure))
	}
	return raw
}

func DefaultNormalizedQROptions() NormalizedQROptions {
	return orbitNormalizedQRFromC(C.sidereon_normalized_qr_options_default())
}

func orbitNormalizedQRFromC(value C.SidereonNormalizedQrOptions) NormalizedQROptions {
	return NormalizedQROptions{
		PositionScaleM:     float64(value.position_scale_m),
		PositionToleranceM: OptionalOrbitScalar{Present: bool(value.has_position_tolerance_m), Value: float64(value.position_tolerance_m)},
		QRThreshold:        float64(value.qr_threshold), CovarianceThreshold: float64(value.covariance_threshold),
		MaxEvaluations: uint64(value.max_evaluations),
	}
}

func orbitNormalizedQRToC(value NormalizedQROptions, pins *runtime.Pinner) C.SidereonNormalizedQrOptions {
	scales := make([]C.SidereonForceParameterScale, 0, len(value.ForceParameterScales))
	for _, name := range slices.Sorted(maps.Keys(value.ForceParameterScales)) {
		bytes := []byte(name)
		scales = append(scales, C.SidereonForceParameterScale{
			name:  C.SidereonOrbitParameterName{data: (*C.uint8_t)(unsafe.Pointer(pinOrbitSlice(pins, bytes))), len: C.size_t(len(bytes))},
			scale: C.double(value.ForceParameterScales[name]),
		})
	}
	return C.SidereonNormalizedQrOptions{
		position_scale_m:         C.double(value.PositionScaleM),
		has_position_tolerance_m: C.bool(value.PositionToleranceM.Present), position_tolerance_m: C.double(value.PositionToleranceM.Value),
		qr_threshold: C.double(value.QRThreshold), covariance_threshold: C.double(value.CovarianceThreshold),
		max_evaluations:        C.size_t(value.MaxEvaluations),
		force_parameter_scales: pinOrbitSlice(pins, scales), force_parameter_scale_count: C.size_t(len(scales)),
	}
}

func NormalizedQROptionsEqual(left, right NormalizedQROptions) (bool, error) {
	var pins runtime.Pinner
	defer pins.Unpin()
	a, b := orbitNormalizedQRToC(left, &pins), orbitNormalizedQRToC(right, &pins)
	var value C.bool
	err := callStatus(func() uint32 { return uint32(C.sidereon_normalized_qr_options_equal(&a, &b, &value)) })
	return bool(value), err
}

func orbitEstimatorFromC(value C.SidereonOrbitParameterEstimator) OrbitParameterEstimator {
	if value.kind == C.SIDEREON_ORBIT_PARAMETER_ESTIMATOR_KIND_COLUMN_SCALED {
		return OrbitParameterEstimator{ColumnScaled: true}
	}
	options := orbitNormalizedQRFromC(value.normalized_qr)
	return OrbitParameterEstimator{NormalizedQR: &options}
}

func DefaultOrbitParameterEstimator() OrbitParameterEstimator {
	return orbitEstimatorFromC(C.sidereon_orbit_parameter_estimator_default())
}

func orbitEstimatorToC(value OrbitParameterEstimator, pins *runtime.Pinner) C.SidereonOrbitParameterEstimator {
	if value.ColumnScaled {
		return C.sidereon_orbit_parameter_estimator_column_scaled()
	}
	if value.NormalizedQR == nil {
		return C.sidereon_orbit_parameter_estimator_default()
	}
	options := orbitNormalizedQRToC(*value.NormalizedQR, pins)
	return C.sidereon_orbit_parameter_estimator_normalized_qr(&options)
}

func OrbitParameterEstimatorEqual(left, right OrbitParameterEstimator) (bool, error) {
	var pins runtime.Pinner
	defer pins.Unpin()
	a, b := orbitEstimatorToC(left, &pins), orbitEstimatorToC(right, &pins)
	var value C.bool
	err := callStatus(func() uint32 { return uint32(C.sidereon_orbit_parameter_estimator_equal(&a, &b, &value)) })
	return bool(value), err
}

type FormalOrbitParameterFit struct {
	handle *positioningHandle
}

func newFormalOrbitParameterFit(value *C.SidereonFormalOrbitParameterFit, err error) (*FormalOrbitParameterFit, error) {
	handle, err := adoptOrbitHandle(unsafe.Pointer(value), err, func(pointer unsafe.Pointer) {
		C.sidereon_formal_orbit_parameter_fit_free((*C.SidereonFormalOrbitParameterFit)(pointer))
	})
	if err != nil {
		return nil, err
	}
	return &FormalOrbitParameterFit{handle: handle}, nil
}

func (fit *FormalOrbitParameterFit) orbitHandle() *positioningHandle {
	if fit == nil {
		return nil
	}
	return fit.handle
}

func (fit *FormalOrbitParameterFit) Close() error { return fit.orbitHandle().close() }

func (fit *FormalOrbitParameterFit) Fit() (*OrbitParameterFit, error) {
	var value *C.SidereonOrbitParameterFit
	err := fit.orbitHandle().with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_formal_orbit_parameter_fit_fit((*C.SidereonFormalOrbitParameterFit)(pointer), &value))
		})
	})
	return newOrbitOrbitParameterFit(value, err)
}

func (fit *FormalOrbitParameterFit) Evaluations() (uint64, bool, error) {
	var value C.SidereonOptionalOrbitCount
	err := fit.orbitHandle().with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_formal_orbit_parameter_fit_evaluations((*C.SidereonFormalOrbitParameterFit)(pointer), &value))
		})
	})
	return uint64(value.value), bool(value.present), err
}

func (fit *FormalOrbitParameterFit) Equal(other *FormalOrbitParameterFit) (bool, error) {
	var value C.bool
	err := withPositioningPair(fit.orbitHandle(), other.orbitHandle(), func(left, right unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_formal_orbit_parameter_fit_equal((*C.SidereonFormalOrbitParameterFit)(left), (*C.SidereonFormalOrbitParameterFit)(right), &value))
		})
	})
	return bool(value), err
}

func (fit *FormalOrbitParameterFit) Covariance() (summary FormalOrbitParameterCovariance, matrix, correlation []float64, err error) {
	err = fit.orbitHandle().with(func(pointer unsafe.Pointer) error {
		value := (*C.SidereonFormalOrbitParameterFit)(pointer)
		var raw C.SidereonFormalOrbitParameterCovarianceSummary
		if err := callStatus(func() uint32 {
			return uint32(C.sidereon_formal_orbit_parameter_fit_covariance(value, &raw))
		}); err != nil {
			return err
		}
		summary = FormalOrbitParameterCovariance{
			Present: bool(raw.present), Dimension: uint64(raw.dimension),
			VarianceFactor:   OptionalOrbitScalar{Present: bool(raw.has_variance_factor), Value: float64(raw.variance_factor)},
			DegreesOfFreedom: uint64(raw.degrees_of_freedom),
		}
		if !summary.Present {
			return nil
		}
		matrix, err = readFormalCovarianceMatrix(value, false)
		if err != nil {
			return err
		}
		correlation, err = readFormalCovarianceMatrix(value, true)
		return err
	})
	return summary, matrix, correlation, err
}

func readFormalCovarianceMatrix(value *C.SidereonFormalOrbitParameterFit, correlation bool) ([]float64, error) {
	raw, err := orbitReadRows("formal orbit parameter covariance matrix", func(out *C.double, capacity C.size_t, written, required *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_formal_orbit_parameter_fit_covariance_matrix(value, C.bool(correlation), out, capacity, written, required)
	})
	return orbitMap(raw, func(value C.double) float64 { return float64(value) }), err
}

func (fit *FormalOrbitParameterFit) Sigma(name string) (OptionalOrbitScalar, error) {
	token := []byte(name)
	input := C.SidereonOrbitParameterName{data: (*C.uint8_t)(unsafe.Pointer(unsafe.SliceData(token))), len: C.size_t(len(token))}
	var value C.SidereonOptionalOrbitScalar
	err := fit.orbitHandle().with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_formal_orbit_parameter_fit_sigma((*C.SidereonFormalOrbitParameterFit)(pointer), input, &value))
		})
	})
	return orbitOptionalOrbitScalarFromC(value), err
}

func (fit *FormalOrbitParameterFit) Correlation(first, second string) (OptionalOrbitScalar, error) {
	firstBytes, secondBytes := []byte(first), []byte(second)
	a := C.SidereonOrbitParameterName{data: (*C.uint8_t)(unsafe.Pointer(unsafe.SliceData(firstBytes))), len: C.size_t(len(firstBytes))}
	b := C.SidereonOrbitParameterName{data: (*C.uint8_t)(unsafe.Pointer(unsafe.SliceData(secondBytes))), len: C.size_t(len(secondBytes))}
	var value C.SidereonOptionalOrbitScalar
	err := fit.orbitHandle().with(func(pointer unsafe.Pointer) error {
		return callStatus(func() uint32 {
			return uint32(C.sidereon_formal_orbit_parameter_fit_correlation((*C.SidereonFormalOrbitParameterFit)(pointer), a, b, &value))
		})
	})
	return orbitOptionalOrbitScalarFromC(value), err
}
