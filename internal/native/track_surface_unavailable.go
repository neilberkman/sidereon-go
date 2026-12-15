//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type TrackFilter struct{}

type TrackFilterConfig struct{}

type TrackRTSHistoryBuilder struct{}

type TrackRTSHistory struct{}

type SmoothedTrack struct{}

type NativeTrackState struct {
	Frame                     uint32
	Epoch                     float64
	Dimension, StateDimension uint64
}

type NativeTrackInnovation struct {
	Dimension uint64
	NIS       float64
}

type NativeTrackPrediction struct {
	DTS       float64
	Predicted NativeTrackState
}

type NativeTrackUpdate struct {
	Predicted, Updated NativeTrackState
	Innovation         NativeTrackInnovation
}

type NativeTrackGatedUpdate struct {
	Gate      NISGate
	HasUpdate bool
	Update    NativeTrackUpdate
	State     NativeTrackState
}

type NativeTrackRTSEpoch struct {
	Epoch              float64
	Predicted, Updated NativeTrackState
	HasTransition      bool
}

type NativeSmoothedTrackEpoch struct {
	Epoch   float64
	State   NativeTrackState
	HasGain bool
}

func NewTrackConfigFromPosition(uint32, float64, []float64, []float64, float64, float64) (*TrackFilterConfig, error) {
	return nil, unavailable()
}
func NewTrackConfigFromPositionVelocity(uint32, float64, []float64, []float64, []float64, float64) (*TrackFilterConfig, error) {
	return nil, unavailable()
}
func NewTrackFilter(*TrackFilterConfig) (*TrackFilter, error) {
	return nil, unavailable()
}
func NewTrackFilterFromPosition(uint32, float64, []float64, []float64, float64, float64) (*TrackFilter, error) {
	return nil, unavailable()
}
func NewTrackRTSHistoryBuilder() (*TrackRTSHistoryBuilder, error) {
	return nil, unavailable()
}
func NewTrackRTSHistoryBuilderFromFilter(*TrackFilter) (*TrackRTSHistoryBuilder, error) {
	return nil, unavailable()
}
func SmoothTrackRTS(*TrackRTSHistory) (*SmoothedTrack, error) {
	return nil, unavailable()
}
func TrackInnovation(*TrackFilter, []float64, []float64, bool) ([]float64, []float64, NativeTrackInnovation, error) {
	return nil, nil, NativeTrackInnovation{}, unavailable()
}
func (*SmoothedTrack) Close() error {
	return nil
}
func (*SmoothedTrack) Epoch(int) (NativeSmoothedTrackEpoch, error) {
	return NativeSmoothedTrackEpoch{}, unavailable()
}
func (*SmoothedTrack) EpochCount() (int, error) {
	return 0, unavailable()
}
func (*SmoothedTrack) Values(int, uint32) ([]float64, error) {
	return nil, unavailable()
}
func (*TrackFilter) Close() error {
	return nil
}
func (*TrackFilter) Covariance() ([]float64, error) {
	return nil, unavailable()
}
func (*TrackFilter) Position() ([]float64, error) {
	return nil, unavailable()
}
func (*TrackFilter) Predict(float64) (NativeTrackPrediction, error) {
	return NativeTrackPrediction{}, unavailable()
}
func (*TrackFilter) PredictRecorded(float64, *TrackRTSHistoryBuilder) (NativeTrackPrediction, error) {
	return NativeTrackPrediction{}, unavailable()
}
func (*TrackFilter) RecordPredictionOnly(*TrackRTSHistoryBuilder) error {
	return unavailable()
}
func (*TrackFilter) State() (NativeTrackState, error) {
	return NativeTrackState{}, unavailable()
}
func (*TrackFilter) StateVector() ([]float64, error) {
	return nil, unavailable()
}
func (*TrackFilter) UpdatePosition([]float64, []float64) (NativeTrackUpdate, error) {
	return NativeTrackUpdate{}, unavailable()
}
func (*TrackFilter) UpdatePositionGated([]float64, []float64, float64) (NativeTrackGatedUpdate, error) {
	return NativeTrackGatedUpdate{}, unavailable()
}
func (*TrackFilter) UpdatePositionGatedRecorded([]float64, []float64, float64, *TrackRTSHistoryBuilder) (NativeTrackGatedUpdate, error) {
	return NativeTrackGatedUpdate{}, unavailable()
}
func (*TrackFilter) UpdatePositionRecorded([]float64, []float64, *TrackRTSHistoryBuilder) (NativeTrackUpdate, error) {
	return NativeTrackUpdate{}, unavailable()
}
func (*TrackFilter) UpdateState([]float64, []float64) (NativeTrackUpdate, error) {
	return NativeTrackUpdate{}, unavailable()
}
func (*TrackFilter) Velocity() ([]float64, error) {
	return nil, unavailable()
}
func (*TrackFilterConfig) Close() error {
	return nil
}
func (*TrackFilterConfig) Dimension() (int, error) {
	return 0, unavailable()
}
func (*TrackFilterConfig) Frame() (uint32, error) {
	return 0, unavailable()
}
func (*TrackRTSHistory) Close() error {
	return nil
}
func (*TrackRTSHistory) Epoch(int) (NativeTrackRTSEpoch, error) {
	return NativeTrackRTSEpoch{}, unavailable()
}
func (*TrackRTSHistory) EpochCount() (int, error) {
	return 0, unavailable()
}
func (*TrackRTSHistory) Position(int, bool) ([]float64, error) {
	return nil, unavailable()
}
func (*TrackRTSHistory) Transition(int) ([]float64, error) {
	return nil, unavailable()
}
func (*TrackRTSHistoryBuilder) Close() error {
	return nil
}
func (*TrackRTSHistoryBuilder) Finish() (*TrackRTSHistory, error) {
	return nil, unavailable()
}
