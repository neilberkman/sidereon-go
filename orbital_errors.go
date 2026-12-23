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

// OrbitFitError reports a precise-orbit fitting failure.
type OrbitFitError struct{ orbitalError }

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

// IntegrityError reports invalid input to an integrity or ellipse helper.
type IntegrityError struct{ orbitalError }

// SatMetadataError reports an IGS satellite metadata parse or value failure.
type SatMetadataError struct{ orbitalError }

// BroadcastFitError reports a broadcast ephemeris fitting or accuracy failure.
type BroadcastFitError struct{ orbitalError }

// BroadcastQuantizeError reports a broadcast record quantization failure.
type BroadcastQuantizeError struct{ orbitalError }

// EclipseSeasonError reports an eclipse-season or GNSS yaw-turn season failure.
type EclipseSeasonError struct{ orbitalError }

// PredictionQualityError reports an orbit or clock prediction-quality failure.
type PredictionQualityError struct{ orbitalError }

// HASError reports a Galileo HAS MT1 codec or ingestion failure.
type HASError struct{ orbitalError }

// SatelliteEventError reports a satellite maneuver, clock-jump, or post-event recovery failure.
type SatelliteEventError struct{ orbitalError }

// HorizonMaskError reports a terrain horizon mask computation or query failure.
type HorizonMaskError struct{ orbitalError }

// GeoidLookupError reports a checked geoid lookup, interpolation, or frame-compatibility failure.
type GeoidLookupError struct{ orbitalError }

// GNSSAlmanacError reports a SEM or YUMA GNSS almanac parsing, writing, or evaluation failure.
type GNSSAlmanacError struct{ orbitalError }

// IGSERPError reports an IGS Earth rotation parameter parsing, restoration, or evaluation failure.
type IGSERPError struct{ orbitalError }

// EOPFileError reports an Earth orientation or leap-second file parsing or conversion failure.
type EOPFileError struct{ orbitalError }

// ISO8601Error reports an ISO 8601 or RFC 3339 timestamp parsing or formatting failure.
type ISO8601Error struct{ orbitalError }

// CCSDSTimeError reports a CCSDS 301.0-B-4 CDS or CUC binary time code failure.
type CCSDSTimeError struct{ orbitalError }

// BodyFrameError reports a non-Earth body-fixed frame model, geometry, or frame-mismatch failure.
type BodyFrameError struct{ orbitalError }

// PCKError reports a NAIF binary PCK kernel parsing or evaluation failure.
type PCKError struct{ orbitalError }

// BodyObserveError reports a body-surface target observation failure, including the observer speed limit.
type BodyObserveError struct{ orbitalError }

// RINEXNavError reports a RINEX navigation modern record parsing, writing, or missing group-delay failure.
type RINEXNavError struct{ orbitalError }

// TimeConversionError reports a refused conversion between time representations.
type TimeConversionError struct{ orbitalError }

// ProductRequestError reports a refused address of a product request or of its redirect. No part of the address is in it.
type ProductRequestError struct{ orbitalError }

// CommonIssueError reports a refused common-issue plan or recorded outcome.
type CommonIssueError struct{ orbitalError }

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
	case EngineErrorFamilyOrbitFit:
		return &OrbitFitError{value}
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
	case EngineErrorFamilyIntegrity:
		return &IntegrityError{value}
	case EngineErrorFamilySatMetadata:
		return &SatMetadataError{value}
	case EngineErrorFamilyBroadcastFit:
		return &BroadcastFitError{value}
	case EngineErrorFamilyBroadcastQuantize:
		return &BroadcastQuantizeError{value}
	case EngineErrorFamilyEclipseSeason:
		return &EclipseSeasonError{value}
	case EngineErrorFamilyPredictionQuality:
		return &PredictionQualityError{value}
	case EngineErrorFamilyHAS:
		return &HASError{value}
	case EngineErrorFamilySatelliteEvents:
		return &SatelliteEventError{value}
	case EngineErrorFamilyHorizonMask:
		return &HorizonMaskError{value}
	case EngineErrorFamilyGeoidLookup:
		return &GeoidLookupError{value}
	case EngineErrorFamilyGNSSAlmanac:
		return &GNSSAlmanacError{value}
	case EngineErrorFamilyIGSERP:
		return &IGSERPError{value}
	case EngineErrorFamilyEOPFile:
		return &EOPFileError{value}
	case EngineErrorFamilyISO8601:
		return &ISO8601Error{value}
	case EngineErrorFamilyCCSDSTime:
		return &CCSDSTimeError{value}
	case EngineErrorFamilyBodyFrame:
		return &BodyFrameError{value}
	case EngineErrorFamilyPCK:
		return &PCKError{value}
	case EngineErrorFamilyBodyObserve:
		return &BodyObserveError{value}
	case EngineErrorFamilyRINEXNav:
		return &RINEXNavError{value}
	case EngineErrorFamilyTimeConversion:
		return &TimeConversionError{value}
	case EngineErrorFamilyProductRequest:
		return &ProductRequestError{value}
	case EngineErrorFamilyCommonIssue:
		return &CommonIssueError{value}
	default:
		return nil
	}
}
