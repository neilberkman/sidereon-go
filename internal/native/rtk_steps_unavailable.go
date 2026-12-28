//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func RtkApplyElevationMask([3]float64, [][]RtkArcPositionEntry, float64) ([][]string, []string, error) {
	return nil, nil, unavailable()
}

func RtkBaselineReferenceSatellites([3]float64, []RtkReferenceEpoch, RtkReferenceChoice) ([]RtkArcReferenceEntry, error) {
	return nil, unavailable()
}

func RtkSmoothBaselineCode([]RtkObservationEpoch, int) (RtkPreparedEpochs, error) {
	return RtkPreparedEpochs{}, unavailable()
}

func RtkPrepareCycleSlips([]RtkObservationEpoch, uint32) (RtkPreparedEpochs, error) {
	return RtkPreparedEpochs{}, unavailable()
}

func RtkPrepareDualCycleSlips([]RtkDualObservationEpoch, uint32, CycleSlipOptions) (RtkPreparedDualEpochs, error) {
	return RtkPreparedDualEpochs{}, unavailable()
}

func RtkDoubleDifferences(RtkObservationEpoch, RtkReferenceChoice, []RtkSatelliteElevation) (RtkDoubleDifferenceSet, error) {
	return RtkDoubleDifferenceSet{}, unavailable()
}

type RtkFilter struct{}

func NewRtkFilter([]RtkFilterReference, [3]float64, float64, float64) (*RtkFilter, error) {
	return nil, unavailable()
}

func NewRtkFilterFromState(RtkFilterState) (*RtkFilter, error) {
	return nil, unavailable()
}

func (*RtkFilter) Close() error {
	return nil
}

func (*RtkFilter) State() (RtkFilterState, error) {
	return RtkFilterState{}, unavailable()
}

func RtkFilterUpdateConfigInit() (RtkFilterUpdateConfig, error) {
	return RtkFilterUpdateConfig{}, unavailable()
}

func (*RtkFilter) Update(RtkEpoch, RtkFilterUpdateConfig) (RtkFilterUpdate, error) {
	return RtkFilterUpdate{}, unavailable()
}

func (*RtkFloatSolution) Residuals() ([]RtkResidual, error) {
	return nil, unavailable()
}

func (*RtkFloatSolution) BaselineCovariance() ([]float64, error) {
	return nil, unavailable()
}

func (*RtkFloatSolution) AmbiguityCovariance(bool) ([]float64, error) {
	return nil, unavailable()
}

func (*RtkFixedSolution) FloatSolution() (*RtkFloatSolution, error) {
	return nil, unavailable()
}

func (*RtkFixedSolution) Residuals() ([]RtkResidual, error) {
	return nil, unavailable()
}

func (*RtkFixedSolution) BaselineCovariance() ([]float64, error) {
	return nil, unavailable()
}

func (*RtkFixedSolution) Validation() (RtkResidualValidation, error) {
	return RtkResidualValidation{}, unavailable()
}

func (*RtkFixedSolution) AmbiguitySatellites() ([]RtkAmbiguitySatellite, error) {
	return nil, unavailable()
}
