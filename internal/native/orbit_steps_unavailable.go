//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func PropagationDerivative(*ForceModel, CartesianState, *PropagationContext) (StateDerivative, error) {
	return StateDerivative{}, unavailable()
}

func PropagationUT1Degraded(func() error) (uint32, error) {
	return 0, unavailable()
}

func (*DenseOutput) State(float64) (CartesianState, error) {
	return CartesianState{}, unavailable()
}

func (*DenseOutput) Segments() ([]DenseSegment, error) {
	return nil, unavailable()
}

func ReducedOrbitFitWithValidity([]NativeECEFSample, uint32, uint32, bool) (NativeReducedElements, NativeReducedFitStats, uint32, error) {
	return NativeReducedElements{}, NativeReducedFitStats{}, 0, unavailable()
}

func ReducedOrbitFitSource(ReducedOrbitSource, NativeReducedSourceFitOptions, uint64, bool) (NativeReducedElements, NativeReducedSourceFitStats, uint32, error) {
	return NativeReducedElements{}, NativeReducedSourceFitStats{}, 0, unavailable()
}

func ReducedOrbitPositionWithValidity(NativeReducedElements, NativeCalendarEpoch, uint32, uint32, bool) ([3]float64, uint32, error) {
	return [3]float64{}, 0, unavailable()
}

func ReducedOrbitPositionVelocityWithValidity(NativeReducedElements, NativeCalendarEpoch, uint32, uint32, bool) ([3]float64, [3]float64, uint32, error) {
	return [3]float64{}, [3]float64{}, 0, unavailable()
}

func ReducedOrbitDriftWithValidity(NativeReducedElements, []NativeECEFSample, uint32, float64, bool) (*ReducedDriftReport, uint32, error) {
	return nil, 0, unavailable()
}

func ReducedOrbitDriftSource(NativeReducedElements, uint32, ReducedOrbitSource, NativeReducedSourceDriftOptions, uint64, bool) (*ReducedDriftReport, uint32, error) {
	return nil, 0, unavailable()
}

func ReducedOrbitFitPiecewiseWithValidity([]NativeECEFSample, uint32, uint32, NativeCalendarEpoch, NativeCalendarEpoch, int64, bool) (*ReducedPiecewise, uint32, error) {
	return nil, 0, unavailable()
}

func ReducedOrbitFitPiecewiseSource(ReducedOrbitSource, NativeReducedSourceFitOptions, float64, uint64, bool) (*ReducedPiecewise, NativeReducedPiecewiseSourceStats, uint32, error) {
	return nil, NativeReducedPiecewiseSourceStats{}, 0, unavailable()
}

func (*ReducedPiecewise) PositionWithValidity(NativeCalendarEpoch, uint32, bool) ([3]float64, uint32, error) {
	return [3]float64{}, 0, unavailable()
}

func (*ReducedPiecewise) PositionVelocityWithValidity(NativeCalendarEpoch, uint32, bool) ([3]float64, [3]float64, uint32, error) {
	return [3]float64{}, [3]float64{}, 0, unavailable()
}

func (*ReducedPiecewise) DriftWithValidity([]NativeECEFSample, float64, bool) (*ReducedDriftReport, uint32, error) {
	return nil, 0, unavailable()
}

func (*ReducedPiecewise) DriftSource(ReducedOrbitSource, NativeReducedSourceDriftOptions, uint64, bool) (*ReducedDriftReport, uint32, error) {
	return nil, 0, unavailable()
}

func SampleOrbitSource(ReducedOrbitSource, NativeReducedSampling, uint64, bool) ([]OrbitSourceStep, uint32, error) {
	return nil, 0, unavailable()
}

const (
	OrbitSourceStepPositionValue  uint32 = 0
	OrbitSourceStepNoInstantValue uint32 = 1
	OrbitSourceStepSP3Value       uint32 = 2
	OrbitSourceStepSGP4Value      uint32 = 3
	OrbitSourceStepFrameValue     uint32 = 4
)
