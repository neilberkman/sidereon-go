//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

// SatelliteEventReport is unavailable when built without native support.
type SatelliteEventReport struct{}

// SatelliteTimeline is unavailable when built without native support.
type SatelliteTimeline struct{}

// SatelliteEvent is unavailable when built without native support.
type SatelliteEvent struct{}

func DefaultSatelliteSelection() (SatelliteSelection, error) {
	return SatelliteSelection{}, ErrUnavailable
}

func DefaultGapFitOptions() (GapFitOptions, error) {
	return GapFitOptions{}, ErrUnavailable
}

func DefaultSP3OrbitEventOptions() (SP3OrbitEventOptions, error) {
	return SP3OrbitEventOptions{}, ErrUnavailable
}

func DefaultClockJumpOptions() (ClockJumpOptions, error) {
	return ClockJumpOptions{}, ErrUnavailable
}

func DefaultBroadcastEventOptions() (BroadcastEventOptions, error) {
	return BroadcastEventOptions{}, ErrUnavailable
}

func SP3OrbitEvents([]*SP3, *SP3OrbitEventOptions) (*SatelliteEventReport, error) {
	return nil, ErrUnavailable
}

func SP3ClockEvents([]*SP3, *ClockJumpOptions) (*SatelliteEventReport, error) {
	return nil, ErrUnavailable
}

func ClockSeriesJumps(string, []ClockSample, *ClockJumpOptions) (*SatelliteTimeline, error) {
	return nil, ErrUnavailable
}

func BroadcastEvents(*BroadcastEphemeris, *BroadcastEventOptions) (*SatelliteEventReport, error) {
	return nil, ErrUnavailable
}

func (*SatelliteEventReport) Close() error               { return nil }
func (*SatelliteEventReport) TimeScale() (uint32, error) { return 0, ErrUnavailable }
func (*SatelliteEventReport) SatelliteCount() (int, error) {
	return 0, ErrUnavailable
}
func (*SatelliteEventReport) Satellites() ([]string, error) { return nil, ErrUnavailable }
func (*SatelliteEventReport) TimelineSummary(string) (SatelliteTimelineSummary, bool, error) {
	return SatelliteTimelineSummary{}, false, ErrUnavailable
}
func (*SatelliteEventReport) Timeline(string) (*SatelliteTimeline, bool, error) {
	return nil, false, ErrUnavailable
}
func (*SatelliteEventReport) EventCount() (int, error) { return 0, ErrUnavailable }
func (*SatelliteEventReport) Events() ([]SatelliteEventSummary, error) {
	return nil, ErrUnavailable
}
func (*SatelliteEventReport) Event(int) (*SatelliteEvent, error) { return nil, ErrUnavailable }
func (*SatelliteEventReport) EventEvidence(int) ([]EventEvidence, error) {
	return nil, ErrUnavailable
}
func (*SatelliteEventReport) EventFreeArcs(uint32) ([]EventFreeArc, error) {
	return nil, ErrUnavailable
}
func (*SatelliteEventReport) Combine(*SatelliteEventReport) (*SatelliteEventReport, error) {
	return nil, ErrUnavailable
}

func (*SatelliteTimeline) Close() error { return nil }
func (*SatelliteTimeline) Summary() (SatelliteTimelineSummary, error) {
	return SatelliteTimelineSummary{}, ErrUnavailable
}
func (*SatelliteTimeline) Events() ([]SatelliteEventSummary, error) { return nil, ErrUnavailable }
func (*SatelliteTimeline) EventsOf(uint32) ([]SatelliteEventSummary, error) {
	return nil, ErrUnavailable
}
func (*SatelliteTimeline) Event(int) (*SatelliteEvent, error) { return nil, ErrUnavailable }
func (*SatelliteTimeline) EventEvidence(int) ([]EventEvidence, error) {
	return nil, ErrUnavailable
}
func (*SatelliteTimeline) Untested() ([]UntestedInterval, error) { return nil, ErrUnavailable }
func (*SatelliteTimeline) CleanHistoryAfterS(int) (float64, bool, error) {
	return 0, false, ErrUnavailable
}
func (*SatelliteTimeline) EventFreeArcs(uint32) ([]EventFreeArc, error) {
	return nil, ErrUnavailable
}

func (*SatelliteEvent) Close() error { return nil }
func (*SatelliteEvent) Summary() (SatelliteEventSummary, error) {
	return SatelliteEventSummary{}, ErrUnavailable
}
func (*SatelliteEvent) Size() (EventSize, error)           { return EventSize{}, ErrUnavailable }
func (*SatelliteEvent) Evidence() ([]EventEvidence, error) { return nil, ErrUnavailable }
func (*SatelliteEvent) SetBounds(float64, bool, float64) error {
	return ErrUnavailable
}

func PostEventBroadcastSeed(*BroadcastEphemeris, *SatelliteEvent, *float64, *BroadcastEventOptions) (PostEventSeed, error) {
	return PostEventSeed{}, ErrUnavailable
}

func PostEventSeedHistorySAt(PostEventSeed, float64) (float64, error) {
	return 0, ErrUnavailable
}
