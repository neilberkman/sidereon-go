//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
#include <stdlib.h>
*/
import "C"

import (
	"errors"
	"runtime"
	"unsafe"
)

type SPPObservation struct {
	SatelliteID  string
	PseudorangeM float64
}

type SPPConfig struct {
	Observations     []SPPObservation
	TRxJ2000S        float64
	TRxSecondOfDayS  float64
	DayOfYear        float64
	InitialGuess     [4]float64
	Ionosphere       bool
	Troposphere      bool
	WithGeodetic     bool
	KlobucharAlpha   [4]float64
	KlobucharBeta    [4]float64
	PressureHPA      float64
	TemperatureK     float64
	RelativeHumidity float64
	Models           NativeSPPModelOptions
	Validation       *NativeSolutionValidationOptions
	// PseudorangeCode is a SidereonPseudorangeCode value; C refuses unknown values.
	PseudorangeCode uint32
}

type NativeSPPModelOptions struct {
	QZSSClock, TroposphereModel uint32
}

type SPPGeometryQuality struct {
	Tier                uint32
	Redundancy          int32
	Rank                int
	ConditionNumber     float64
	GDOP                float64
	RAIMCheckable       bool
	CovarianceValidated bool
}

type SPPMetadata struct {
	Iterations          int
	Converged           bool
	Status              uint32
	IonosphereApplied   bool
	TroposphereApplied  bool
	OuterIterations     int
	HasFinalRobustScale bool
	FinalRobustScaleM   float64
	UsedCount           int
	SystemCount         int
	Redundancy          int64
	RAIMCheckable       bool
	GeometryQuality     SPPGeometryQuality
}

type SPPSolution struct {
	RTKLIBSingleClockDOP     *Dop
	PositionM                [3]float64
	ReceiverClockS           float64
	UsedSatelliteCount       int
	UsedSatelliteIDs         []string
	ExtrapolatedSatelliteIDs []string
	ResidualsM               []float64
	ResidualRMSM             float64
	IonosphereModels         []SystemIonosphere
	PseudorangeVariancesM2   []float64
	Weights                  []float64
	DOP                      *Dop
	Geodetic                 *Geodetic
	Metadata                 SPPMetadata
}

func (s *SP3) Solve(config SPPConfig) (SPPSolution, error) {
	if s == nil || s.handle == nil {
		return SPPSolution{}, ErrClosed
	}
	for _, observation := range config.Observations {
		if err := rejectEmbeddedNUL(observation.SatelliteID, "SPP satellite ID"); err != nil {
			return SPPSolution{}, err
		}
	}
	var result SPPSolution
	var operationErr error
	err := s.handle.with(func(pointer unsafe.Pointer) error {
		withCThread(func() {
			observationCount, err := checkedNativeSize(len(config.Observations))
			if err != nil {
				operationErr = err
				return
			}
			var observationMemory unsafe.Pointer
			if len(config.Observations) != 0 {
				size, err := checkedNativeAllocationSize(
					len(config.Observations), unsafe.Sizeof(C.SidereonObservation{}),
				)
				if err != nil {
					operationErr = err
					return
				}
				observationMemory = C.calloc(1, C.size_t(size))
				if observationMemory == nil {
					operationErr = errors.New("sidereon: unable to allocate native observations")
					return
				}
				defer C.free(observationMemory)
			}
			cObservations := unsafe.Slice((*C.SidereonObservation)(observationMemory), len(config.Observations))
			cIDs := make([]unsafe.Pointer, 0, len(config.Observations))
			defer func() {
				for _, id := range cIDs {
					C.free(id)
				}
			}()
			for i, observation := range config.Observations {
				id := C.CBytes(append([]byte(observation.SatelliteID), 0))
				if id == nil {
					operationErr = errors.New("sidereon: unable to allocate native satellite id")
					return
				}
				cIDs = append(cIDs, id)
				cObservations[i].sat_id = (*C.char)(id)
				cObservations[i].pseudorange_m = C.double(observation.PseudorangeM)
			}

			var inputs C.SidereonSppInputs
			if len(cObservations) != 0 {
				inputs.observations = &cObservations[0]
			}
			inputs.observation_count = observationCount
			inputs.t_rx_j2000_s = C.double(config.TRxJ2000S)
			inputs.t_rx_second_of_day_s = C.double(config.TRxSecondOfDayS)
			inputs.day_of_year = C.double(config.DayOfYear)
			for i := range config.InitialGuess {
				inputs.initial_guess[i] = C.double(config.InitialGuess[i])
			}
			inputs.ionosphere = C.bool(config.Ionosphere)
			inputs.troposphere = C.bool(config.Troposphere)
			for i := range config.KlobucharAlpha {
				inputs.klobuchar_alpha[i] = C.double(config.KlobucharAlpha[i])
				inputs.klobuchar_beta[i] = C.double(config.KlobucharBeta[i])
			}
			inputs.pressure_hpa = C.double(config.PressureHPA)
			inputs.temperature_k = C.double(config.TemperatureK)
			inputs.relative_humidity = C.double(config.RelativeHumidity)
			inputs.with_geodetic = C.bool(config.WithGeodetic)
			inputs.pseudorange_code = C.uint32_t(config.PseudorangeCode)

			var solution *C.SidereonSppSolution
			status := C.sidereon_solve_spp(
				(*C.SidereonSp3)(pointer), &inputs, &solution,
			)
			if status != C.SIDEREON_STATUS_OK {
				operationErr = statusErrorLocked(uint32(status))
				if solution != nil {
					C.sidereon_spp_solution_free(solution)
				}
				return
			}
			if solution == nil {
				operationErr = errors.New("sidereon: native SPP solve returned no solution")
				return
			}
			defer C.sidereon_spp_solution_free(solution)
			result, operationErr = readSPPSolutionLocked(solution)
		})
		return operationErr
	})
	runtime.KeepAlive(s)
	if err != nil {
		return SPPSolution{}, err
	}
	return result, nil
}
