//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func (*SP3) SetExtrapolation(bool) error { return unavailable() }

func (*PreciseEphemerisSamples) SetExtrapolation(bool) error { return unavailable() }

func (*PreciseEphemerisInterpolant) SetExtrapolation(bool) error { return unavailable() }

func (*PreciseInterpolantArtifact) SetExtrapolation(bool) error { return unavailable() }

func EphemerisExtrapolatesAtJ2000S(EphemerisSourceRef, string, float64) (bool, error) {
	return false, unavailable()
}

func (*VelocitySolution) ExtrapolatedSatelliteIDs() ([]string, error) { return nil, unavailable() }
