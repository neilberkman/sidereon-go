//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type NativeReducedElements struct {
	Model                                                                      uint32
	Epoch                                                                      NativeCalendarEpoch
	AM, E, I, RAAN, RAANRate, RAANRateJ2, ArgLat, MeanMotion, H, K, ArgPerigee float64
}

type NativeECEFSample struct {
	Epoch   NativeCalendarEpoch
	X, Y, Z float64
}

type NativeReducedFitStats struct {
	RMS, Max float64
	NSamples uint64
}

type NativeReducedSampling struct {
	T0, T1  NativeCalendarEpoch
	Cadence float64
}

type NativeReducedSourceFitOptions struct {
	Sampling NativeReducedSampling
	Model    uint32
}

type NativeReducedSourceDriftOptions struct {
	Sampling  NativeReducedSampling
	Threshold float64
}

type NativeReducedDriftEntry struct {
	Epoch NativeCalendarEpoch
	Error float64
}

type NativeReducedDriftSummary struct {
	Max, RMS       float64
	HasCrossing    bool
	ThresholdIndex uint64
}

type NativeReducedPiecewiseInfo struct {
	Model, Scale   uint32
	T0, T1         NativeCalendarEpoch
	SegmentSeconds int64
	NSegments      uint64
}

type NativeReducedPiecewiseSegment struct {
	T0, T1   NativeCalendarEpoch
	Elements NativeReducedElements
	Stats    NativeReducedFitStats
}

type NativeReducedSourceFitStats struct {
	Fit       NativeReducedFitStats
	Requested uint64
}

type NativeReducedPiecewiseSourceStats struct {
	Requested, Used uint64
}

type ReducedDriftReport struct{}

type ReducedPiecewise struct{}

type GCRSOffsetSample struct {
	OffsetSeconds float64
	PositionGCRSM [3]float64
}

type ReducedOrbitTrustRegionOptions struct {
	GTol    *float64
	FTol    *float64
	XTol    *float64
	MaxNFEV *uint64
}

func ReducedOrbitFit([]NativeECEFSample, uint32, uint32) (NativeReducedElements, NativeReducedFitStats, error) {
	return NativeReducedElements{}, NativeReducedFitStats{}, unavailable()
}
func ReducedOrbitPosition(NativeReducedElements, NativeCalendarEpoch, uint32, uint32) ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func ReducedOrbitPositionVelocity(NativeReducedElements, NativeCalendarEpoch, uint32, uint32) ([3]float64, [3]float64, error) {
	return [3]float64{}, [3]float64{}, unavailable()
}
func ReducedOrbitDrift(NativeReducedElements, []NativeECEFSample, uint32, float64) (*ReducedDriftReport, error) {
	return nil, unavailable()
}
func ReducedOrbitFitPiecewise([]NativeECEFSample, uint32, uint32, NativeCalendarEpoch, NativeCalendarEpoch, int64) (*ReducedPiecewise, error) {
	return nil, unavailable()
}
func ReducedOrbitFitSP3Source(*SP3, string, NativeReducedSourceFitOptions) (NativeReducedElements, NativeReducedSourceFitStats, error) {
	return NativeReducedElements{}, NativeReducedSourceFitStats{}, unavailable()
}
func ReducedOrbitFitTLESource(*TLE, NativeReducedSourceFitOptions) (NativeReducedElements, NativeReducedSourceFitStats, error) {
	return NativeReducedElements{}, NativeReducedSourceFitStats{}, unavailable()
}
func ReducedOrbitFitPiecewiseSP3Source(*SP3, string, NativeReducedSourceFitOptions, float64) (*ReducedPiecewise, NativeReducedPiecewiseSourceStats, error) {
	return nil, NativeReducedPiecewiseSourceStats{}, unavailable()
}
func ReducedOrbitFitPiecewiseTLESource(*TLE, NativeReducedSourceFitOptions, float64) (*ReducedPiecewise, NativeReducedPiecewiseSourceStats, error) {
	return nil, NativeReducedPiecewiseSourceStats{}, unavailable()
}
func ReducedOrbitDriftSP3Source(NativeReducedElements, *SP3, string, NativeReducedSourceDriftOptions) (*ReducedDriftReport, error) {
	return nil, unavailable()
}
func ReducedOrbitDriftTLESource(NativeReducedElements, *TLE, NativeReducedSourceDriftOptions) (*ReducedDriftReport, error) {
	return nil, unavailable()
}
func FitGCRSTrustRegion([]GCRSOffsetSample, NativeReducedElements, uint32, []float64, *ReducedOrbitTrustRegionOptions) (NativeReducedElements, NativeReducedFitStats, error) {
	return NativeReducedElements{}, NativeReducedFitStats{}, unavailable()
}
func PositionVelocityGCRSAtOffset(NativeReducedElements, float64, uint32) ([3]float64, [3]float64, error) {
	return [3]float64{}, [3]float64{}, unavailable()
}
func (*ReducedDriftReport) Close() error {
	return nil
}
func (*ReducedDriftReport) Output() ([]NativeReducedDriftEntry, NativeReducedDriftSummary, uint64, error) {
	return nil, NativeReducedDriftSummary{}, 0, unavailable()
}
func (*ReducedPiecewise) Close() error {
	return nil
}
func (*ReducedPiecewise) Drift([]NativeECEFSample, float64) (*ReducedDriftReport, error) {
	return nil, unavailable()
}
func (*ReducedPiecewise) DriftSP3Source(*SP3, string, NativeReducedSourceDriftOptions) (*ReducedDriftReport, error) {
	return nil, unavailable()
}
func (*ReducedPiecewise) DriftTLESource(*TLE, NativeReducedSourceDriftOptions) (*ReducedDriftReport, error) {
	return nil, unavailable()
}
func (*ReducedPiecewise) Info() (NativeReducedPiecewiseInfo, error) {
	return NativeReducedPiecewiseInfo{}, unavailable()
}
func (*ReducedPiecewise) Position(NativeCalendarEpoch, uint32) ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func (*ReducedPiecewise) PositionVelocity(NativeCalendarEpoch, uint32) ([3]float64, [3]float64, error) {
	return [3]float64{}, [3]float64{}, unavailable()
}
func (*ReducedPiecewise) Segments() ([]NativeReducedPiecewiseSegment, error) {
	return nil, unavailable()
}
func (*ReducedPiecewise) SelectSegment(NativeCalendarEpoch) (uint64, NativeReducedPiecewiseSegment, error) {
	return 0, NativeReducedPiecewiseSegment{}, unavailable()
}
