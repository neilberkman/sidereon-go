//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

// EclipseSeasons is unavailable when built without native support.
type EclipseSeasons struct{}

// GNSSTurnSeasons is unavailable when built without native support.
type GNSSTurnSeasons struct{}

// ConstellationSeasons is unavailable when built without native support.
type ConstellationSeasons struct{}

func SeasonOptionsDefault() (SeasonOptions, error) { return SeasonOptions{}, ErrUnavailable }
func EclipseSeasonYawRateBetaLimitRad(float64, float64) (float64, error) {
	return 0, ErrUnavailable
}
func EclipseSeasonGNSSTurnLimits(*GNSSAttitudeLaw) (GNSSTurnLimits, error) {
	return GNSSTurnLimits{}, ErrUnavailable
}
func EclipseSeasonGeometry(AttitudeSample, *SeasonOptions) (SeasonGeometry, error) {
	return SeasonGeometry{}, ErrUnavailable
}
func FindEclipseSeasons(*OrbitAttitudeTrajectory, float64, float64, *SeasonOptions) (*EclipseSeasons, error) {
	return nil, ErrUnavailable
}
func (*EclipseSeasons) Close() error                     { return nil }
func (*EclipseSeasons) Count() (int, error)              { return 0, ErrUnavailable }
func (*EclipseSeasons) Span(int) (SeasonSpan, error)     { return SeasonSpan{}, ErrUnavailable }
func (*EclipseSeasons) Passes(int) ([]ShadowPass, error) { return nil, ErrUnavailable }
func (*EclipseSeasons) LongestPass(int) (ShadowPass, bool, error) {
	return ShadowPass{}, false, ErrUnavailable
}
func FindGNSSTurnSeasons(*GNSSAttitudeLaw, *OrbitAttitudeTrajectory, float64, float64, *SeasonOptions) (*GNSSTurnSeasons, error) {
	return nil, ErrUnavailable
}
func (*GNSSTurnSeasons) Close() error                   { return nil }
func (*GNSSTurnSeasons) Noon() ([]YawTurnSeason, error) { return nil, ErrUnavailable }
func (*GNSSTurnSeasons) Midnight() ([]YawTurnSeason, error) {
	return nil, ErrUnavailable
}
func (*GNSSTurnSeasons) LowBeta() ([]YawTurnSeason, error) {
	return nil, ErrUnavailable
}
func ConstellationSeasonsSerial([]*GNSSAttitudeLaw, []*OrbitAttitudeTrajectory, float64, float64, *SeasonOptions) (*ConstellationSeasons, error) {
	return nil, ErrUnavailable
}
func ConstellationSeasonsParallel([]*GNSSAttitudeLaw, []*OrbitAttitudeTrajectory, float64, float64, *SeasonOptions) (*ConstellationSeasons, error) {
	return nil, ErrUnavailable
}
func (*ConstellationSeasons) Close() error                         { return nil }
func (*ConstellationSeasons) Count() (int, error)                  { return 0, ErrUnavailable }
func (*ConstellationSeasons) ItemStatus(int) (bool, string, error) { return false, "", ErrUnavailable }
func (*ConstellationSeasons) ItemEclipse(int) (*EclipseSeasons, bool, error) {
	return nil, false, ErrUnavailable
}
func (*ConstellationSeasons) ItemTurns(int) (*GNSSTurnSeasons, bool, error) {
	return nil, false, ErrUnavailable
}
