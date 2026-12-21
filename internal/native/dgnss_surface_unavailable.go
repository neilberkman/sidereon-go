//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type DgnssCodeObservation struct {
	SatelliteID  string
	PseudorangeM float64
}

type DgnssAppliedRow struct {
	SatelliteID  string
	PseudorangeM float64
}

type DgnssCorrections struct{}

type DgnssApplied struct{}

type DgnssSolution struct{}

func DgnssPseudorangeCorrections(*SP3, [3]float64, []DgnssCodeObservation, float64) (*DgnssCorrections, error) {
	return nil, unavailable()
}
func ApplyDgnssCorrections([]DgnssCodeObservation, *DgnssCorrections) (*DgnssApplied, error) {
	return nil, unavailable()
}
func SolveDgnssPosition(*SP3, [3]float64, []DgnssCodeObservation, []DgnssCodeObservation, SPPConfig) (*DgnssSolution, error) {
	return nil, unavailable()
}
func (*DgnssApplied) Close() error {
	return nil
}
func (*DgnssApplied) Corrected(int) (DgnssAppliedRow, error) {
	return DgnssAppliedRow{}, unavailable()
}
func (*DgnssApplied) Counts() (int, int, error) {
	return 0, 0, unavailable()
}
func (*DgnssApplied) Dropped(int) (string, error) {
	return "", unavailable()
}
func (*DgnssCorrections) Close() error {
	return nil
}
func (*DgnssCorrections) Correction(string) (float64, bool, error) {
	return 0, false, unavailable()
}
func (*DgnssCorrections) Count() (int, error) {
	return 0, unavailable()
}
func (*DgnssSolution) Baseline() ([3]float64, float64, error) {
	return [3]float64{}, 0, unavailable()
}
func (*DgnssSolution) Close() error {
	return nil
}
func (*DgnssSolution) DroppedSatellites() ([]string, error) {
	return nil, unavailable()
}
func (*DgnssSolution) Solution() (SPPSolution, error) {
	return SPPSolution{}, unavailable()
}

func SolveDgnssPositionV2(*SP3, [3]float64, []DgnssCodeObservation, []DgnssCodeObservation, SppInputsV2) (*DgnssSolution, error) {
	return nil, unavailable()
}
