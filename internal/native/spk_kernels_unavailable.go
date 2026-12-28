//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func (*SPK) FileRecord() (DAFFileRecord, error) {
	return DAFFileRecord{}, unavailable()
}

func (*SPK) Segments() ([]SPKSegment, error) {
	return nil, unavailable()
}

func SPKSegmentState([]byte, uint32, SPKSegment, float64) (SPKState, error) {
	return SPKState{}, unavailable()
}

func SPKInertialFrameName(int32) (string, error) {
	return "", unavailable()
}

func SPKInertialFrameRotation(int32, int32) ([3][3]float64, error) {
	return [3][3]float64{}, unavailable()
}

type SPKKernels struct{}

func NewSPKKernels() (*SPKKernels, error) {
	return nil, unavailable()
}

func (*SPKKernels) Close() error {
	return nil
}

func (*SPKKernels) Push(*SPK) error {
	return unavailable()
}

func (*SPKKernels) PushBytes([]byte) error {
	return unavailable()
}

func (*SPKKernels) Len() (int, error) {
	return 0, unavailable()
}

func (*SPKKernels) State(int32, int32, float64, *int32) (SPKState, error) {
	return SPKState{}, unavailable()
}
