//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type NativePropagationConfig struct {
	Epoch                                         float64
	Position, Velocity                            [3]float64
	ForceModel, Integrator                        uint32
	AbsTol, RelTol, InitialStep, MinStep, MaxStep float64
	MaxSteps                                      uint32
	MuEnabled                                     bool
	Mu                                            float64
	HasDrag                                       bool
	Drag                                          DragParameters
	ForceComponents                               ForceModelComponents
}

type NativeCovarianceNode struct {
	State      NativeCartesianState
	Covariance [6][6]float64
	Frame      uint32
}

type CovarianceEphemeris struct{}

func PropagationConfigDefault() (NativePropagationConfig, error) {
	return NativePropagationConfig{}, unavailable()
}
func PropagateCovariance(NativePropagationConfig, [6][6]float64, []float64, uint32, uint32, NativeProcessNoise) (*CovarianceEphemeris, error) {
	return nil, unavailable()
}
func PropagateCovarianceWithTideSystem(NativePropagationConfig, [6][6]float64, []float64, uint32, uint32, NativeProcessNoise, uint32) (*CovarianceEphemeris, error) {
	return nil, unavailable()
}
func (*CovarianceEphemeris) Close() error {
	return nil
}
func (*CovarianceEphemeris) Count() (int, error) {
	return 0, unavailable()
}
func (*CovarianceEphemeris) CovarianceAt(float64) ([6][6]float64, error) {
	return [6][6]float64{}, unavailable()
}
func (*CovarianceEphemeris) Nodes() ([]NativeCovarianceNode, error) {
	return nil, unavailable()
}
