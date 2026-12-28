//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

/*
#cgo CFLAGS: -I${SRCDIR}/include
#include <sidereon.h>
#include <stdlib.h>
*/
import "C"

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
