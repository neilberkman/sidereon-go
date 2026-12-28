//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func (*Cdm) SnapshotJSON() ([]byte, error) {
	return nil, unavailable()
}

func CdmFromSnapshotJSON([]byte) (*Cdm, error) {
	return nil, unavailable()
}

func (*OEM) SnapshotJSON() ([]byte, error) {
	return nil, unavailable()
}

func OEMFromSnapshotJSON([]byte) (*OEM, error) {
	return nil, unavailable()
}

func (*OPM) SnapshotJSON() ([]byte, error) {
	return nil, unavailable()
}

func OPMFromSnapshotJSON([]byte) (*OPM, error) {
	return nil, unavailable()
}

func (*Cdm) RelativeState() (CDMRelativeState, error) {
	return CDMRelativeState{}, unavailable()
}

func (*OEM) SegmentStates(int) ([]OrbitMessageState, error) {
	return nil, unavailable()
}

func (*OEM) SegmentCovariances(int) ([][6][6]float64, error) {
	return nil, unavailable()
}

func (*OPM) State() (OrbitMessageState, error) {
	return OrbitMessageState{}, unavailable()
}

func (*OPM) Covariance() ([6][6]float64, bool, error) {
	return [6][6]float64{}, false, unavailable()
}
