package sidereon

import "strings"

type orbitalError struct {
	*EngineError
	detail string
}

// Error returns the native failure message.
func (err orbitalError) Error() string {
	if err.detail == "" {
		return err.EngineError.Error()
	}
	return strings.TrimPrefix(err.detail, err.Operation+": ")
}

// EclipseError retains the eclipse error kind and details.
type EclipseError struct{ orbitalError }

// ShadowGradientError retains the shadow gradient error kind and details.
type ShadowGradientError struct{ orbitalError }

// DEError retains the de error kind and details.
type DEError struct{ orbitalError }

// GNSSAttitudeError retains the gnss attitude error kind and details.
type GNSSAttitudeError struct{ orbitalError }

// GNSSBlockError retains the gnss block error kind and details.
type GNSSBlockError struct{ orbitalError }

// AnalyticPropagationError retains the analytic propagation error kind and details.
type AnalyticPropagationError struct{ orbitalError }

// ICGEMError retains the icgem error kind and details.
type ICGEMError struct{ orbitalError }

// OrbitParameterFitError retains the orbit parameter fit error kind and details.
type OrbitParameterFitError struct{ orbitalError }

// OrbitScoreError retains the orbit score error kind and details.
type OrbitScoreError struct{ orbitalError }

// RTKLIBSPPError retains an RTKLIB single-point positioning failure and its details.
type RTKLIBSPPError struct{ orbitalError }

// PPPFilterError reports an invalid or singular PPP measurement update.
type PPPFilterError struct{ orbitalError }

// RelposError identifies a relative positioning configuration or epoch error.
type RelposError struct{ orbitalError }

// TimeCoverageError reports invalid input to a UTC or TAI conversion.
type TimeCoverageError struct{ orbitalError }

// RINEXSPPError describes observation assembly and broadcast correction failures.
type RINEXSPPError struct{ orbitalError }

// Equal compares the RTKLIB SPP failure kinds.
func (err *RTKLIBSPPError) Equal(other *RTKLIBSPPError) bool {
	if err == nil || other == nil {
		return err == other
	}
	if err.EngineError == nil || other.EngineError == nil {
		return err.EngineError == other.EngineError
	}
	return err.Kind == other.Kind
}

func orbitEngineError(engine *EngineError, detail string) error {
	value := orbitalError{EngineError: engine, detail: detail}
	switch engine.Family {
	case EngineErrorFamilyEclipse:
		return &EclipseError{value}
	case EngineErrorFamilyShadowGradient:
		return &ShadowGradientError{value}
	case EngineErrorFamilyDE:
		return &DEError{value}
	case EngineErrorFamilyGNSSAttitude:
		return &GNSSAttitudeError{value}
	case EngineErrorFamilyGNSSBlock:
		return &GNSSBlockError{value}
	case EngineErrorFamilyAnalyticPropagation:
		return &AnalyticPropagationError{value}
	case EngineErrorFamilyICGEM:
		return &ICGEMError{value}
	case EngineErrorFamilyOrbitParameterFit:
		return &OrbitParameterFitError{value}
	case EngineErrorFamilyOrbitScore:
		return &OrbitScoreError{value}
	case EngineErrorFamilyRTKLIBSPP:
		return &RTKLIBSPPError{value}
	case EngineErrorFamilyPPPFilter:
		return &PPPFilterError{value}
	case EngineErrorFamilyRelpos:
		return &RelposError{value}
	case EngineErrorFamilyTimeCoverage:
		return &TimeCoverageError{value}
	case EngineErrorFamilyRinexSpp:
		return &RINEXSPPError{value}
	default:
		return nil
	}
}
