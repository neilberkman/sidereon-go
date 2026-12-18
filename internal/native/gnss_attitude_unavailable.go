//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

func BeiDou2OnToYsBetaRad() float64 { panic(unavailable()) }

func BeiDou2YsToOnBetaRad() float64 { panic(unavailable()) }

func BeiDou3CASTIGSOTurn() CosineTurnParameters { panic(unavailable()) }

func BeiDou3CASTMEOTurn() CosineTurnParameters { panic(unavailable()) }

func BeiDou3SECMBeta0Rad() float64 { panic(unavailable()) }

func BeiDouManufacturerCompare(_ BeiDouManufacturer, _ BeiDouManufacturer) (int32, error) {
	return 0, ErrUnavailable
}

func BeiDouOrbitClassCompare(_ BeiDouOrbitClass, _ BeiDouOrbitClass) (int32, error) {
	return 0, ErrUnavailable
}

func ComputeDYBAxes(_ [3]float64, _ [3]float64) (DYBAxes, error) { return DYBAxes{}, ErrUnavailable }

func GalileoFOCTurn() CosineTurnParameters { panic(unavailable()) }

func GalileoIOVBetaXRad() float64 { panic(unavailable()) }

func GalileoIOVBetaYRad() float64 { panic(unavailable()) }

func GLONASSMDefaultYawRateRadS() float64 { panic(unavailable()) }

func GLONASSMShadowLimitRad() float64 { panic(unavailable()) }

func GNSSAttitudeLawBeiDou3MEOUnknownManufacturer(_ CosineTurnParameters, _ float64) (*GNSSAttitudeLaw, error) {
	return nil, ErrUnavailable
}

func GNSSAttitudeLawBeiDouOrbitNormalSwitch(_ float64, _ float64) (*GNSSAttitudeLaw, error) {
	return nil, ErrUnavailable
}

func GNSSAttitudeLawCosineTurn(_ CosineTurnParameters) (*GNSSAttitudeLaw, error) {
	return nil, ErrUnavailable
}

func GNSSAttitudeLawEqual(_ *GNSSAttitudeLaw, _ *GNSSAttitudeLaw) (bool, error) {
	return false, ErrUnavailable
}

func GNSSAttitudeLawFixedBetaYawSteering(_ float64) (*GNSSAttitudeLaw, error) {
	return nil, ErrUnavailable
}

func GNSSAttitudeLawForBlock(_ GNSSBlock, _ uint8) (*GNSSAttitudeLaw, error) {
	return nil, ErrUnavailable
}

func GNSSAttitudeLawGalileoIOV(_ float64, _ float64) (*GNSSAttitudeLaw, error) {
	return nil, ErrUnavailable
}

func GNSSAttitudeLawGLONASSM(_ float64, _ float64) (*GNSSAttitudeLaw, error) {
	return nil, ErrUnavailable
}

func GNSSAttitudeLawGPSIIA(_ float64, _ float64, _ float64) (*GNSSAttitudeLaw, error) {
	return nil, ErrUnavailable
}

func GNSSAttitudeLawGPSIIF(_ float64, _ float64, _ float64) (*GNSSAttitudeLaw, error) {
	return nil, ErrUnavailable
}

func GNSSAttitudeLawGPSIIR(_ float64) (*GNSSAttitudeLaw, error) { return nil, ErrUnavailable }

func GNSSAttitudeLawOrbitNormal() (*GNSSAttitudeLaw, error) { return nil, ErrUnavailable }

func GNSSBlockBeiDou3MEO(_ *BeiDouManufacturer) (GNSSBlock, error) { return 0, ErrUnavailable }

func GNSSBlockCompare(_ GNSSBlock, _ GNSSBlock) (int32, error) { return 0, ErrUnavailable }

func GNSSBlockFromConstellationBlockType(_ uint32, _ []byte, _ *BeiDouOrbitClass) (GNSSBlock, error) {
	return 0, ErrUnavailable
}

func GNSSBlockFromIGSName(_ []byte) (GNSSBlock, error) { return 0, ErrUnavailable }

func GNSSBlockIGSName(_ GNSSBlock) (string, error) { return "", ErrUnavailable }

func GNSSBlockSystem(_ GNSSBlock) (uint32, error) { return 0, ErrUnavailable }

func GPSIIADefaultYawBiasRad() float64 { panic(unavailable()) }

func GPSIIADefaultYawRateRadS(_ uint8) (float64, error) { return 0, ErrUnavailable }

func GPSIIFDefaultYawBiasRad() float64 { panic(unavailable()) }

func GPSIIFDefaultYawRateRadS() float64 { panic(unavailable()) }

func GPSIIIBetaXRad() float64 { panic(unavailable()) }

func GPSIIIBetaYRad() float64 { panic(unavailable()) }

func GPSIIRDefaultYawRateRadS() float64 { panic(unavailable()) }

func GPSShadowLimitRad() float64 { panic(unavailable()) }

func ComputeNominalYaw(_ AttitudeSample) (NominalYaw, error) { return NominalYaw{}, ErrUnavailable }

func GNSSAttitudeLawGalileoIOVYawRate(_ float64) (*GNSSAttitudeLaw, error) {
	return nil, ErrUnavailable
}

func DefaultTurnTiming() uint32 { panic(unavailable()) }

func GNSSAttitudeWithTurnTiming(_ *GNSSAttitudeLaw, _ *OrbitAttitudeTrajectory, _ float64, _ uint32) (GNSSAttitudeEvaluation, error) {
	return GNSSAttitudeEvaluation{}, ErrUnavailable
}

type OrekitGNSSAttitudeProvider struct{}

func NewOrekitGNSSAttitudeProvider(_ *GNSSAttitudeLaw) (*OrekitGNSSAttitudeProvider, error) {
	return nil, ErrUnavailable
}

func (*OrekitGNSSAttitudeProvider) Close() error { return nil }

func (*OrekitGNSSAttitudeProvider) Attitude(_ *OrbitAttitudeTrajectory, _ float64) (GNSSAttitudeEvaluation, error) {
	return GNSSAttitudeEvaluation{}, ErrUnavailable
}

func (*OrekitGNSSAttitudeProvider) AttitudeBatch(_ *OrbitAttitudeTrajectory, _ []float64) ([]GNSSAttitudeEvaluation, error) {
	return nil, ErrUnavailable
}

func GNSSAttitudeBatch(_ *GNSSAttitudeLaw, _ *OrbitAttitudeTrajectory, _ []float64) ([]GNSSAttitude, error) {
	return nil, ErrUnavailable
}

func GNSSAttitudeBatchWithTurnTiming(_ *GNSSAttitudeLaw, _ *OrbitAttitudeTrajectory, _ []float64, _ uint32) ([]GNSSAttitudeEvaluation, error) {
	return nil, ErrUnavailable
}

type GNSSAttitudeProvider struct{}

func NewGNSSAttitudeProvider(_ *GNSSAttitudeLaw) (*GNSSAttitudeProvider, error) {
	return nil, ErrUnavailable
}

func (*GNSSAttitudeProvider) Close() error { return nil }

func (*GNSSAttitudeProvider) Law() (*GNSSAttitudeLaw, error) { return nil, ErrUnavailable }

func (*GNSSAttitudeProvider) ClearCache() error { return ErrUnavailable }

func (*GNSSAttitudeProvider) Attitude(_ *OrbitAttitudeTrajectory, _ float64) (GNSSAttitude, error) {
	return GNSSAttitude{}, ErrUnavailable
}

func (*GNSSAttitudeProvider) AttitudeBatch(_ *OrbitAttitudeTrajectory, _ []float64) ([]GNSSAttitude, error) {
	return nil, ErrUnavailable
}

func (*GNSSAttitudeProvider) Evaluation(_ *OrbitAttitudeTrajectory, _ float64) (GNSSAttitudeEvaluation, error) {
	return GNSSAttitudeEvaluation{}, ErrUnavailable
}

func (*GNSSAttitudeProvider) EvaluationBatch(_ *OrbitAttitudeTrajectory, _ []float64) ([]GNSSAttitudeEvaluation, error) {
	return nil, ErrUnavailable
}
