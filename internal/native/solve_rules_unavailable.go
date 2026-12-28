//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func KlobucharGPS20040101() (alpha, beta [4]float64, err error) { return alpha, beta, unavailable() }

func AlmanacSearchDefaultValues() (AlmanacSearchDefaults, error) {
	return AlmanacSearchDefaults{}, unavailable()
}

func AtmosphereReferenceIndices() (f107, f107a, ap float64, err error) { return 0, 0, 0, unavailable() }

func StandardMagnitudeRangeKm() (float64, error) { return 0, unavailable() }

func CCSDSDefaultVersions() (oem, opm, tdm string, err error) { return "", "", "", unavailable() }

func PPPWeightsFromSigmas(float64, float64, bool) (PppMeasurementWeights, error) {
	return PppMeasurementWeights{}, unavailable()
}

func (*SSRCorrectionStore) StalenessS() (float64, error) { return 0, unavailable() }

func (*SSRCorrectionStore) SetStalenessS(float64) error { return unavailable() }

func ValidateSP3MergeOptions(NativeSp3MergeOptions) error { return unavailable() }

func GalileoUsesGPSKlobuchar() (ai0, ai1, ai2 float64, err error) {
	return 0, 0, 0, ErrUnavailable
}
