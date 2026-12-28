//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
#include <stdlib.h>
*/
import "C"

import (
	"unsafe"
)

func doublesFromC(values []C.double) []float64 {
	out := make([]float64, len(values))
	for i, value := range values {
		out[i] = float64(value)
	}
	return out
}

// copyDoubles copies a list of numbers.
func copyDoubles(label string, call func(*C.double, C.size_t, *C.size_t, *C.size_t) C.enum_SidereonStatus) (values []float64, err error) {
	err = withCThreadError(func() error {
		rows, err := copyRowsLocked(label, call)
		values = doublesFromC(rows)
		return err
	})
	if err != nil {
		return nil, err
	}
	return values, nil
}

func fusionNavFromC(v C.SidereonFusionNavState) NativeFusionNavState {
	out := NativeFusionNavState{
		Epoch: float64(v.t_j2000_s), Position: vector3FromC(v.position_ecef_m), Velocity: vector3FromC(v.velocity_ecef_mps),
		AccelBias: vector3FromC(v.accel_bias_mps2), GyroBias: vector3FromC(v.gyro_bias_rps),
		AccelScale: vector3FromC(v.accel_scale_factor), GyroScale: vector3FromC(v.gyro_scale_factor),
	}
	for i, value := range v.attitude_body_to_ecef {
		out.Attitude[i] = float64(value)
	}
	return out
}

// FusionCovarianceIsPSD tells whether a covariance is symmetric and positive semidefinite.
func FusionCovarianceIsPSD(covariance []float64, dimension int) (bool, error) {
	rows, err := checkedNativeSize(dimension)
	if err != nil {
		return false, err
	}
	values := doublesToC(covariance)
	var out C.bool
	err = statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_fusion_covariance_is_psd(firstRow(values), rows, &out)
	})
	return bool(out), err
}

// FusionCovarianceReprojectPSD takes rounding errors out of a covariance.
func FusionCovarianceReprojectPSD(covariance []float64, dimension int) ([]float64, error) {
	rows, err := checkedNativeSize(dimension)
	if err != nil {
		return nil, err
	}
	values := doublesToC(covariance)
	return copyDoubles("covariance", func(out *C.double, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_fusion_covariance_reproject_psd(firstRow(values), rows, out, n, w, r)
	})
}

// FusionSystemMatrix returns the system matrix of the error state.
func FusionSystemMatrix(state NativeFusionNavState, layout uint32, specificForce, angularRate [3]float64, spec NativeFusionIMUSpec, imuToBody *[9]float64) ([]float64, error) {
	nav, force, rate, imu := cFusionNav(state), cFusionArray3(specificForce), cFusionArray3(angularRate), cFusionSpec(spec)
	var rotation [9]C.double
	var first *C.double
	if imuToBody != nil {
		rotation = cFusionArray9(*imuToBody)
		first = &rotation[0]
	}
	return copyDoubles("system matrix", func(out *C.double, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_fusion_error_state_system_matrix(&nav, C.uint32_t(layout), &force[0], &rate[0], &imu, first, out, n, w, r)
	})
}

// FusionTransitionMatrix returns the transition matrix over a step.
func FusionTransitionMatrix(system []float64, dimension int, dt float64) ([]float64, error) {
	values := doublesToC(system)
	return copyDoubles("transition matrix", func(out *C.double, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_fusion_error_state_transition_matrix(firstRow(values), C.size_t(dimension), C.double(dt), out, n, w, r)
	})
}

// FusionProcessNoise returns the covariance that a step adds.
func FusionProcessNoise(spec NativeFusionIMUSpec, layout uint32, dt float64) ([]float64, error) {
	imu := cFusionSpec(spec)
	return copyDoubles("process noise", func(out *C.double, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_fusion_error_state_process_noise(&imu, C.uint32_t(layout), C.double(dt), out, n, w, r)
	})
}

// FusionPredictCovariance returns the covariance after a step.
func FusionPredictCovariance(covariance, transition, noise []float64, dimension int) ([]float64, error) {
	p, f, q := doublesToC(covariance), doublesToC(transition), doublesToC(noise)
	return copyDoubles("predicted covariance", func(out *C.double, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_fusion_error_state_predict_covariance(firstRow(p), firstRow(f), firstRow(q), C.size_t(dimension), out, n, w, r)
	})
}

// FusionJosephUpdate returns the covariance after a correction with a gain.
func FusionJosephUpdate(covariance []float64, dimension int, design []float64, rowCount int, gain, measurement []float64) ([]float64, error) {
	p, h, k, m := doublesToC(covariance), doublesToC(design), doublesToC(gain), doublesToC(measurement)
	return copyDoubles("corrected covariance", func(out *C.double, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_fusion_joseph_covariance_update(firstRow(p), C.size_t(dimension), firstRow(h), C.size_t(rowCount), firstRow(k), firstRow(m), out, n, w, r)
	})
}

// FusionApplyErrorState takes estimated errors out of a state.
func FusionApplyErrorState(state NativeFusionNavState, errorState []float64) (NativeFusionNavState, error) {
	nav, values := cFusionNav(state), doublesToC(errorState)
	var out C.SidereonFusionNavState
	err := statusCall(func() C.enum_SidereonStatus {
		return C.sidereon_fusion_apply_error_state(&nav, firstRow(values), C.size_t(len(values)), &out)
	})
	return fusionNavFromC(out), err
}

// withFusionState runs call with a state of C.
func withFusionState(state FusionFilterState, call func(*C.SidereonInsFilterState) error) error {
	nav, covariance := cFusionNav(state.Nav), doublesToC(state.Covariance)
	return withCThreadError(func() error {
		var handle *C.SidereonInsFilterState
		if err := statusErrorLocked(uint32(C.sidereon_ins_filter_state_new(&nav, C.uint32_t(state.Layout), firstRow(covariance), C.size_t(len(covariance)), &handle))); err != nil {
			return err
		}
		defer C.sidereon_ins_filter_state_free(handle)
		return call(handle)
	})
}

func fusionStateLocked(handle *C.SidereonInsFilterState, layout uint32) (FusionFilterState, error) {
	var nav C.SidereonFusionNavState
	var dimension C.size_t
	if err := statusErrorLocked(uint32(C.sidereon_ins_filter_state_nominal(handle, &nav, &dimension))); err != nil {
		return FusionFilterState{}, err
	}
	covariance, err := copyRowsLocked("state covariance", func(out *C.double, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_ins_filter_state_covariance(handle, out, n, w, r)
	})
	if err != nil {
		return FusionFilterState{}, err
	}
	return FusionFilterState{Nav: fusionNavFromC(nav), Layout: layout, Covariance: doublesFromC(covariance)}, nil
}

// FilterState copies the state and the covariance of the filter. The layout is left to the
// caller, who knows it by the size of the covariance.
func (f *FusionFilter) FilterState() (state FusionFilterState, err error) {
	err = f.handle.read(func(p unsafe.Pointer) error {
		return withCThreadError(func() error {
			var handle *C.SidereonInsFilterState
			if err := statusErrorLocked(uint32(C.sidereon_ins_filter_state_from_filter((*C.SidereonFusionFilter)(p), &handle))); err != nil {
				return err
			}
			defer C.sidereon_ins_filter_state_free(handle)
			state, err = fusionStateLocked(handle, 0)
			return err
		})
	})
	return state, err
}

// NewFusionFilterFromState makes a filter that starts from a state with its covariance.
func NewFusionFilterFromState(state FusionFilterState, config NativeFusionConfig) (*FusionFilter, error) {
	c, err := cFusionConfig(config)
	if err != nil {
		return nil, err
	}
	var out *C.SidereonFusionFilter
	err = withFusionState(state, func(handle *C.SidereonInsFilterState) error {
		return statusErrorLocked(uint32(C.sidereon_fusion_filter_create_with_state(handle, &c, &out)))
	})
	if err != nil {
		return nil, err
	}
	return newFusionFilterHandle(out)
}

func correctionOptionsToC(options FusionCorrectionOptions) (C.SidereonFusionCorrectionOptions, error) {
	var c C.SidereonFusionCorrectionOptions
	if err := statusCall(func() C.enum_SidereonStatus { return C.sidereon_fusion_correction_options_init(&c) }); err != nil {
		return c, err
	}
	if gate := options.Gate; gate != nil {
		rows, err := cSize64(gate.MinRows, "fusion gate minimum rows")
		if err != nil {
			return c, err
		}
		c.has_innovation_gate = true
		c.innovation_gate = C.SidereonFusionInnovationGate{threshold_sigma: C.double(gate.ThresholdSigma), min_rows: rows}
	}
	c.has_joint_innovation_gate_probability = C.bool(options.HasJointProbability)
	c.joint_innovation_gate_probability = C.double(options.JointProbability)
	if ukf := options.UKF; ukf != nil {
		c.ukf_alpha, c.ukf_beta, c.ukf_kappa = C.double(ukf.Alpha), C.double(ukf.Beta), C.double(ukf.Kappa)
	}
	return c, nil
}

// CorrectFusionState corrects a state with a measurement, with sigma points if ukf is set.
func CorrectFusionState(state FusionFilterState, correction FusionCorrection, options FusionCorrectionOptions, ukf bool) (corrected FusionFilterState, report FusionCorrectionReport, err error) {
	tests, err := correctionOptionsToC(options)
	if err != nil {
		return corrected, report, err
	}
	alloc := new(cRtkAlloc)
	defer alloc.close()
	values, err := allocRows[C.SidereonFusionCorrection](alloc, 1, "fusion correction")
	if err != nil {
		return corrected, report, err
	}
	for _, list := range []struct {
		out    **C.double
		values []float64
	}{{&values[0].innovation, correction.Innovation}, {&values[0].design, correction.Design}, {&values[0].measurement_covariance, correction.MeasurementCovariance}} {
		rows, err := allocRows[C.double](alloc, len(list.values), "fusion correction values")
		if err != nil {
			return corrected, report, err
		}
		for i, value := range list.values {
			rows[i] = C.double(value)
		}
		*list.out = firstRow(rows)
	}
	values[0].row_count = C.size_t(len(correction.Innovation))
	err = withFusionState(state, func(handle *C.SidereonInsFilterState) error {
		var out *C.SidereonFusionCorrectionReport
		var status C.enum_SidereonStatus
		if ukf {
			status = C.sidereon_ins_filter_state_ukf_correct(handle, &values[0], &tests, &out)
		} else {
			status = C.sidereon_ins_filter_state_ekf_correct(handle, &values[0], &tests, &out)
		}
		if err := statusErrorLocked(uint32(status)); err != nil {
			return err
		}
		if report, err = takeCorrectionReportLocked(out); err != nil {
			return err
		}
		corrected, err = fusionStateLocked(handle, state.Layout)
		return err
	})
	return corrected, report, err
}

// LastCorrection returns the report of the last update of the filter.
func (f *FusionFilter) LastCorrection() (report FusionCorrectionReport, err error) {
	err = f.handle.read(func(p unsafe.Pointer) error {
		return withCThreadError(func() error {
			var out *C.SidereonFusionCorrectionReport
			if err := statusErrorLocked(uint32(C.sidereon_fusion_filter_last_correction((*C.SidereonFusionFilter)(p), &out))); err != nil {
				return err
			}
			report, err = takeCorrectionReportLocked(out)
			return err
		})
	})
	return report, err
}

// takeCorrectionReportLocked copies a report and releases it.
func takeCorrectionReportLocked(handle *C.SidereonFusionCorrectionReport) (FusionCorrectionReport, error) {
	defer C.sidereon_fusion_correction_report_free(handle)
	var v C.SidereonFusionCorrectionInfo
	if err := statusErrorLocked(uint32(C.sidereon_fusion_correction_report_info(handle, &v))); err != nil {
		return FusionCorrectionReport{}, err
	}
	report := FusionCorrectionReport{
		Applied: bool(v.applied), NIS: float64(v.normalized_innovation_squared),
		HasGate: bool(v.has_innovation_gate), GateThresholdSigma: float64(v.gate_threshold_sigma), GateMinRows: uint64(v.gate_min_rows),
		HasMaxInnovation: bool(v.has_max_abs_normalized_innovation), MaxInnovation: float64(v.max_abs_normalized_innovation),
		HasMaxRejectedInnovation: bool(v.has_max_rejected_abs_normalized_innovation), MaxRejectedInnovation: float64(v.max_rejected_abs_normalized_innovation),
		Coasted: bool(v.coasted), HasJointGate: bool(v.has_joint_gate), JointAccepted: bool(v.joint_accepted),
		JointStatistic: float64(v.joint_statistic), JointThreshold: float64(v.joint_threshold), JointProbability: float64(v.joint_probability),
		JointDOF: uint64(v.joint_degrees_of_freedom), UT1Departure: uint32(v.ut1_departure),
	}
	for _, count := range []struct {
		out   *int
		value C.size_t
	}{
		{&report.AcceptedRows, v.accepted_rows}, {&report.RejectedRows, v.rejected_rows}, {&report.StateDimension, v.state_dimension},
		{&report.InnovationDimension, v.innovation_dimension}, {&report.GateInputRows, v.gate_input_rows},
	} {
		value, err := sizeTToInt(count.value, "fusion correction count")
		if err != nil {
			return FusionCorrectionReport{}, err
		}
		*count.out = value
	}
	for part, out := range []*[]float64{&report.InnovationCovariance, &report.KalmanGain, &report.ErrorStates} {
		values, err := copyRowsLocked("fusion correction values", func(rows *C.double, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
			return C.sidereon_fusion_correction_report_values(handle, C.uint32_t(part), rows, n, w, r)
		})
		if err != nil {
			return FusionCorrectionReport{}, err
		}
		*out = doublesFromC(values)
	}
	return report, nil
}

// StateJSON writes the state of the filter as JSON.
func (f *FusionFilter) StateJSON() ([]byte, error) {
	return copySurfaceBytes(f.handle, "fusion state JSON", func(p unsafe.Pointer, out *C.uint8_t, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_fusion_filter_state_json((*C.SidereonFusionFilter)(p), out, n, w, r)
	})
}

// RestoreJSON sets the filter to a state from StateJSON.
func (f *FusionFilter) RestoreJSON(text []byte) error {
	pointer, count := bytePointer(text)
	return fusionCallWrite(f.handle, func(p unsafe.Pointer) C.enum_SidereonStatus {
		return C.sidereon_fusion_filter_restore_state_json((*C.SidereonFusionFilter)(p), pointer, count)
	})
}

// State returns the state of a recorded epoch before or after its update.
func (h *FusionRTSHistory) State(index int, updated bool) (NativeFusionState, error) {
	at, err := checkedNativeSize(index)
	if err != nil {
		return NativeFusionState{}, err
	}
	var out C.SidereonFusionState
	err = fusionCallRead(h.handle, func(p unsafe.Pointer) C.enum_SidereonStatus {
		return C.sidereon_fusion_rts_history_epoch_state((*C.SidereonFusionRtsHistory)(p), at, C.bool(updated), &out)
	})
	return fusionState(out), err
}

// Covariance returns the covariance of a recorded epoch before or after its update.
func (h *FusionRTSHistory) Covariance(index int, updated bool) ([]float64, error) {
	at, err := checkedNativeSize(index)
	if err != nil {
		return nil, err
	}
	return copySurfaceDoubles(h.handle, "fusion history covariance", func(p unsafe.Pointer, out *C.double, n C.size_t, w, r *C.size_t) C.enum_SidereonStatus {
		return C.sidereon_fusion_rts_history_epoch_covariance((*C.SidereonFusionRtsHistory)(p), at, C.bool(updated), out, n, w, r)
	})
}

// State returns the smoothed state of an epoch.
func (h *SmoothedFusionTrajectory) State(index int) (NativeFusionState, error) {
	at, err := checkedNativeSize(index)
	if err != nil {
		return NativeFusionState{}, err
	}
	var out C.SidereonFusionState
	err = fusionCallRead(h.handle, func(p unsafe.Pointer) C.enum_SidereonStatus {
		return C.sidereon_smoothed_fusion_trajectory_epoch_state((*C.SidereonSmoothedFusionTrajectory)(p), at, &out)
	})
	return fusionState(out), err
}
