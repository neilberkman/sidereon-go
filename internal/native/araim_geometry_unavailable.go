//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func AraimGeometryFromSppSolution(*SppSolutionHandle, EphemerisSourceRef, float64) (NativeARAIMGeometry, uint32, error) {
	return NativeARAIMGeometry{}, 0, unavailable()
}

func EnumerateAraimFaultModes(NativeARAIMGeometry, NativeARAIMISM, NativeARAIMAllocation) ([]AraimFaultHypothesis, error) {
	return nil, unavailable()
}
