//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func GeometrySeriesWindowInit(float64, float64, uint64) (GeometrySeriesWindow, error) {
	return GeometrySeriesWindow{}, unavailable()
}

func GeometryVisibleSatellites(EphemerisSourceRef, []string, [3]float64, float64, float64, []uint32) ([]NativeGeometryVisible, error) {
	return nil, unavailable()
}

func GeometryVisibilitySeries(EphemerisSourceRef, []string, [3]float64, GeometrySeriesWindow, float64, []uint32) ([]NativeVisibilitySeriesPoint, error) {
	return nil, unavailable()
}

func GeometryPasses(EphemerisSourceRef, []string, [3]float64, GeometrySeriesWindow, float64, []uint32) ([]NativeVisibilityPass, error) {
	return nil, unavailable()
}

func GeometryDopOptionsInit() (GeometryDopOptions, error) {
	return GeometryDopOptions{}, unavailable()
}

func GeometryDopAt(EphemerisSourceRef, [3]float64, float64, GeometryDopOptions) ([]GeometryDopPoint, error) {
	return nil, unavailable()
}

func GeometryDopSeries(EphemerisSourceRef, [3]float64, GeometrySeriesWindow, GeometryDopOptions) ([]GeometryDopPoint, error) {
	return nil, unavailable()
}

func SagnacRange([3]float64, [3]float64, *float64, *float64) (float64, error) {
	return 0, unavailable()
}

func SagnacRotate([3]float64, float64, *float64) ([3]float64, error) {
	return [3]float64{}, unavailable()
}

func SourceObservableStates(EphemerisSourceRef, []string, []float64, bool) ([]NativeObservableStateRow, error) {
	return nil, unavailable()
}

func SourceEmissionMediaBatch(EphemerisSourceRef, []string, []float64, [3]float64, *NativeEmissionMediaOptions) ([]NativeEmissionMediaRow, error) {
	return nil, unavailable()
}

func ObservableMediaCorrections(Geodetic, float64, float64, float64, *NativeEmissionMediaOptions) (NativeAppliedMediaCorrections, error) {
	return NativeAppliedMediaCorrections{}, unavailable()
}

func SourcePredictRanges(EphemerisSourceRef, []NativePredictRequest, *NativeObservablesOptions, bool) ([]NativeRangePrediction, error) {
	return nil, unavailable()
}

func SourcePredictRangesWithMedia(EphemerisSourceRef, []NativePredictRequest, *NativeMediaPredictOptions, bool) ([]MediaRangePrediction, error) {
	return nil, unavailable()
}

func SourcePseudorangeTransmitState(EphemerisSourceRef, string, [3]float64, float64, float64, bool) (PseudorangeTransmitState, error) {
	return PseudorangeTransmitState{}, unavailable()
}

func DopFromDesignRows([]float64, []float64, int, [9]float64) (Dop, error) {
	return Dop{}, unavailable()
}

func DopCofactorFromDesignRows([]float64, []float64, int, [9]float64) (DopDesignCofactor, error) {
	return DopDesignCofactor{}, unavailable()
}

func DopCofactor([]LineOfSight, []float64, Geodetic, uint32) (DopGeometryCofactor, error) {
	return DopGeometryCofactor{}, unavailable()
}

func DopPositionCovariance([]LineOfSight, []float64, Geodetic, float64) ([9]float64, [9]float64, error) {
	return [9]float64{}, [9]float64{}, unavailable()
}

func DopRotation(Geodetic) ([9]float64, error) {
	return [9]float64{}, unavailable()
}

func DopRotateCovariance([9]float64, Geodetic) ([9]float64, error) {
	return [9]float64{}, unavailable()
}

func DopHorizontalErrorEllipse([9]float64, float64) (ErrorEllipse2, error) {
	return ErrorEllipse2{}, unavailable()
}

func DopErrorEllipse([]LineOfSight, []float64, Geodetic, float64, float64) (ErrorEllipse2, error) {
	return ErrorEllipse2{}, unavailable()
}
