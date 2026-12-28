//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func (*SP3) Header() (SP3Header, error) {
	return SP3Header{}, unavailable()
}

func (*SP3) Comments() ([]string, error) {
	return nil, unavailable()
}

func (*SP3) SkippedRecords() (int, error) {
	return 0, unavailable()
}

func (*SP3) ClockRecord(string, int) (SP3ClockRecord, error) {
	return SP3ClockRecord{}, unavailable()
}

func (*SP3) ClockRecordsAt(int) ([]SP3ClockRecord, error) {
	return nil, unavailable()
}

func (*SP3) StateSamples() ([]PreciseEphemerisStateSample, error) {
	return nil, unavailable()
}

func (*SP3) PositioningAccuracySamples() ([]PreciseEphemerisAccuracySampleV2, error) {
	return nil, unavailable()
}

func SP3StateToECI(OrientedPreciseEphemerisStateSample) (CartesianState, error) {
	return CartesianState{}, unavailable()
}

func (*Sp3MergeReport) SplicesInfluencingJSON(float64, float64) ([]byte, error) {
	return nil, unavailable()
}

func (*Sp3MergeReport) ViolationsInfluencingJSON(float64, float64) ([]byte, error) {
	return nil, unavailable()
}

func CheckSampleContinuityJSON([]PreciseEphemerisSampleV2, Sp3ContinuityOptions) ([]byte, error) {
	return nil, unavailable()
}

func PreciseEphemerisSamplesFromCubicClockSamples([]PreciseEphemerisSampleV2, []PreciseEphemerisAccuracySampleV2, float64) (*PreciseEphemerisSamples, PreciseSamplesError, error) {
	return nil, PreciseSamplesError{}, unavailable()
}

func ComparePositionSeries(EphemerisSourceRef, string, []ReferenceState) (InterpolationComparison, []InterpolationDivergence, error) {
	return InterpolationComparison{}, nil, unavailable()
}

func SampleEphemeris(EphemerisSourceRef, []string, float64, float64, float64, uint64) ([]NativeEphemerisSampleRow, error) {
	return nil, unavailable()
}

func (*PreciseInterpolantArtifact) ProductEpochs() ([]NativeClockEpoch, error) {
	return nil, unavailable()
}

func (*PreciseInterpolantArtifact) ProductRecords(string) ([]PreciseStoreRecord, error) {
	return nil, unavailable()
}

func (*PreciseInterpolantArtifact) IsMemoryMapped() (bool, error) {
	return false, unavailable()
}
