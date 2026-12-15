//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type RtkMeasurementModel struct {
	CodeSigmaM, PhaseSigmaM float64
	Sagnac                  bool
	Stochastic              uint32
	ElevationWeighting      bool
}

type RtkResidualValidationOptions struct {
	ThresholdSigmaEnabled bool
	ThresholdSigma        float64
	MaxExclusions         int
}

type RtkFloatOptions struct {
	PositionTolM, AmbiguityTolM float64
	MaxIterations               int
}

type RtkFixedOptions struct {
	PositionTolM, AmbiguityTolM float64
	MaxIterations               int
	RatioThreshold              float64
	PartialAmbiguityResolution  bool
	PartialMinAmbiguities       int
}

type RtkArcUpdateOptions struct {
	HoldSigmaM, PositionTolM, AmbiguityTolM float64
	MaxIterations                           int
	ProcessNoiseBaselineSigmaM              float64
	DynamicsVelocityPropagated              bool
	FloatOnlySystems                        []uint32
	ReportResiduals                         bool
	HasARArmingSigmaM                       bool
	ARArmingSigmaM                          float64
	RatioThreshold                          float64
	ReceiverAntenna                         *RtkReceiverAntennaCorrections
}

type RtkRinexSignalPair struct {
	System                          uint32
	CodeObservable, PhaseObservable string
}

type RtkRinexDualSignalPair struct {
	System                                                               uint32
	Code1Observable, Phase1Observable, Code2Observable, Phase2Observable string
}

type RtkRinexArcOptions struct {
	SignalPairs           []RtkRinexSignalPair
	HasMaxEpochs          bool
	MaxEpochs             int
	MinCommonSatellites   int
	IncludePredictionTime bool
}

type RtkRinexDualArcOptions struct {
	SignalPairs           []RtkRinexDualSignalPair
	HasMaxEpochs          bool
	MaxEpochs             int
	MinCommonSatellites   int
	IncludePredictionTime bool
}

func RtkMeasurementModelInit() (RtkMeasurementModel, error) {
	return RtkMeasurementModel{}, unavailable()
}
func RtkResidualValidationOptionsInit() (RtkResidualValidationOptions, error) {
	return RtkResidualValidationOptions{}, unavailable()
}
func RtkFloatOptionsInit() (RtkFloatOptions, error) {
	return RtkFloatOptions{}, unavailable()
}
func RtkFixedOptionsInit() (RtkFixedOptions, error) {
	return RtkFixedOptions{}, unavailable()
}
func RtkArcUpdateOptionsInit() (RtkArcUpdateOptions, error) {
	return RtkArcUpdateOptions{}, unavailable()
}
func RtkRinexArcOptionsInit() (RtkRinexArcOptions, error) {
	return RtkRinexArcOptions{}, unavailable()
}
func RtkRinexDualArcOptionsInit() (RtkRinexDualArcOptions, error) {
	return RtkRinexDualArcOptions{}, unavailable()
}
