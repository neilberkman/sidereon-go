//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type SiderealFilterOptions struct {
	SampleIntervalS           float64
	PriorPeriods, MinCoverage int
	TemplateMethod            uint32
	EWMAAlpha                 float64
}

type SiderealPeriodicityStrengthValue struct {
	PeriodS, Strength float64
}

type SiderealFilterOutput struct{}

func SiderealFilterOptionsDefaults() (SiderealFilterOptions, error) {
	return SiderealFilterOptions{}, unavailable()
}
func SiderealFilter([]float64, float64, *SiderealFilterOptions) (*SiderealFilterOutput, error) {
	return nil, unavailable()
}
func SiderealPeriodicityStrength([]float64, []float64) ([]SiderealPeriodicityStrengthValue, error) {
	return nil, unavailable()
}
func SiderealRepeatPeriod(uint32) (float64, error) {
	return 0, unavailable()
}
func (*SiderealFilterOutput) Close() error {
	return nil
}
func (*SiderealFilterOutput) Coverage() ([]int, error) {
	return nil, unavailable()
}
func (*SiderealFilterOutput) Filtered() ([]float64, error) {
	return nil, unavailable()
}
func (*SiderealFilterOutput) Template() ([]float64, error) {
	return nil, unavailable()
}
func (*SiderealFilterOutput) UnderCovered() ([]bool, error) {
	return nil, unavailable()
}
