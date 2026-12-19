//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func FitSP3PreciseOrbitWithValidity(*SP3, string, *OrbitFitOptionsV2, PropagationEnvironment, bool) (*OrbitFitReport, bool, error) {
	return nil, false, ErrUnavailable
}
func FitSP3PreciseOrbitWithInitialState(*SP3, string, CartesianState, *OrbitFitOptionsV2, PropagationEnvironment) (*OrbitFitReport, error) {
	return nil, ErrUnavailable
}
func FitSP3PreciseOrbitWithInitialStateWithValidity(*SP3, string, CartesianState, *OrbitFitOptionsV2, PropagationEnvironment, bool) (*OrbitFitReport, bool, error) {
	return nil, false, ErrUnavailable
}
func FitSP3PreciseOrbits(*SP3, []string, *OrbitFitOptionsV2, PropagationEnvironment) (*OrbitFitReport, error) {
	return nil, ErrUnavailable
}
func FitSP3PreciseOrbitsWithValidity(*SP3, []string, *OrbitFitOptionsV2, PropagationEnvironment, bool) (*OrbitFitReport, bool, error) {
	return nil, false, ErrUnavailable
}
func FitAllSP3PreciseOrbits(*SP3, *OrbitFitOptionsV2, PropagationEnvironment) (*OrbitFitReport, error) {
	return nil, ErrUnavailable
}
func FitAllSP3PreciseOrbitsWithValidity(*SP3, *OrbitFitOptionsV2, PropagationEnvironment, bool) (*OrbitFitReport, bool, error) {
	return nil, false, ErrUnavailable
}
func FitSP3ECEFPreciseOrbitWithValidity(*SP3, string, *IERS2010EarthOrientationProvider, *OrbitFitOptionsV2, PropagationEnvironment, bool) (*OrbitFitReport, bool, error) {
	return nil, false, ErrUnavailable
}
func FitSP3ECEFPreciseOrbitsWithValidity(*SP3, []string, *IERS2010EarthOrientationProvider, *OrbitFitOptionsV2, PropagationEnvironment, bool) (*OrbitFitReport, bool, error) {
	return nil, false, ErrUnavailable
}
func FitAllSP3ECEFPreciseOrbitsWithValidity(*SP3, *IERS2010EarthOrientationProvider, *OrbitFitOptionsV2, PropagationEnvironment, bool) (*OrbitFitReport, bool, error) {
	return nil, false, ErrUnavailable
}
func FitPreciseEphemerisSampleOrbitWithValidity([]PreciseEphemerisSample, string, *OrbitFitOptionsV2, PropagationEnvironment, bool) (*OrbitFitReport, bool, error) {
	return nil, false, ErrUnavailable
}
func FitPreciseEphemerisSampleOrbitWithInitialState([]PreciseEphemerisSample, string, CartesianState, *OrbitFitOptionsV2, PropagationEnvironment) (*OrbitFitReport, error) {
	return nil, ErrUnavailable
}
func FitPreciseEphemerisSampleOrbitWithInitialStateWithValidity([]PreciseEphemerisSample, string, CartesianState, *OrbitFitOptionsV2, PropagationEnvironment, bool) (*OrbitFitReport, bool, error) {
	return nil, false, ErrUnavailable
}
func FitPreciseEphemerisSampleOrbits([]PreciseEphemerisSample, []string, *OrbitFitOptionsV2, PropagationEnvironment) (*OrbitFitReport, error) {
	return nil, ErrUnavailable
}
func FitPreciseEphemerisSampleOrbitsWithValidity([]PreciseEphemerisSample, []string, *OrbitFitOptionsV2, PropagationEnvironment, bool) (*OrbitFitReport, bool, error) {
	return nil, false, ErrUnavailable
}
func FitPreciseEphemerisStateSampleOrbit([]OrientedPreciseEphemerisStateSample, string, *OrbitFitOptionsV2, PropagationEnvironment) (*OrbitFitReport, error) {
	return nil, ErrUnavailable
}
func FitPreciseEphemerisStateSampleOrbitWithValidity([]OrientedPreciseEphemerisStateSample, string, *OrbitFitOptionsV2, PropagationEnvironment, bool) (*OrbitFitReport, bool, error) {
	return nil, false, ErrUnavailable
}
func FitPreciseEphemerisStateSampleOrbits([]OrientedPreciseEphemerisStateSample, []string, *OrbitFitOptionsV2, PropagationEnvironment) (*OrbitFitReport, error) {
	return nil, ErrUnavailable
}
func FitPreciseEphemerisStateSampleOrbitsWithValidity([]OrientedPreciseEphemerisStateSample, []string, *OrbitFitOptionsV2, PropagationEnvironment, bool) (*OrbitFitReport, bool, error) {
	return nil, false, ErrUnavailable
}
