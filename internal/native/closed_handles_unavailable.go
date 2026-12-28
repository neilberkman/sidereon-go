//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func (*TLE) Closed() bool                     { return false }
func (*SP3) Closed() bool                     { return false }
func (*SPK) Closed() bool                     { return false }
func (*Ionex) Closed() bool                   { return false }
func (*GNSSAttitudeLaw) Closed() bool         { return false }
func (*OrbitAttitudeTrajectory) Closed() bool { return false }
func (*Sgp4Satellite) Closed() bool           { return false }
func (*OMM) Closed() bool                     { return false }
func (*SBASIonoGrid) Closed() bool            { return false }
func (*ExactEpoch) Closed() bool              { return false }
func (*SsrPhaseContinuityToken) Closed() bool { return false }
func (*ForceModel) Closed() bool              { return false }
