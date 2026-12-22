//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

// SBASIonoGrid is unavailable when built without native support.
type SBASIonoGrid struct{}

// RtkWideLaneFixedArcSolution is unavailable when built without native support.
type RtkWideLaneFixedArcSolution struct{}

func EphemerisSourcePositionOptionalClockSelectedAtJ2000S(EphemerisSourceRef, string, float64, float64) (EphemerisPositionOptionalClock, error) {
	return EphemerisPositionOptionalClock{}, ErrUnavailable
}

func (*SP3) PositionOptionalClockSelectedAtJ2000S(string, float64, float64) (EphemerisPositionOptionalClock, error) {
	return EphemerisPositionOptionalClock{}, ErrUnavailable
}

func (*BroadcastEphemeris) PositionOptionalClockSelectedAtJ2000S(string, float64, float64) (EphemerisPositionOptionalClock, error) {
	return EphemerisPositionOptionalClock{}, ErrUnavailable
}

func (*PreciseEphemerisInterpolant) PositionOptionalClockSelectedAtJ2000S(string, float64, float64) (EphemerisPositionOptionalClock, error) {
	return EphemerisPositionOptionalClock{}, ErrUnavailable
}

func (*PreciseInterpolantArtifact) PositionOptionalClockSelectedAtJ2000S(string, float64, float64) (EphemerisPositionOptionalClock, error) {
	return EphemerisPositionOptionalClock{}, ErrUnavailable
}

func (*SBASCorrectionStore) PositionOptionalClockSelectedAtJ2000S(*BroadcastEphemeris, string, uint32, string, float64, float64) (EphemerisPositionOptionalClock, error) {
	return EphemerisPositionOptionalClock{}, ErrUnavailable
}

func (*SSRCorrectionStore) PositionOptionalClockSelectedAtJ2000S(*BroadcastEphemeris, string, float64, float64, float64, uint32, bool, uint16, uint32) (EphemerisPositionOptionalClock, error) {
	return EphemerisPositionOptionalClock{}, ErrUnavailable
}

func NewSBASIonoGrid(uint8, []NativeSBASIGPV2) (*SBASIonoGrid, error) {
	return nil, ErrUnavailable
}

func (*SBASCorrectionStore) IonoGrid(string) (*SBASIonoGrid, bool, error) {
	return nil, false, ErrUnavailable
}

func (*SBASIonoGrid) Close() error { return nil }

func (*SBASIonoGrid) IODI() (uint8, error) { return 0, ErrUnavailable }

func (*SBASIonoGrid) IGPs() ([]NativeSBASIGPV2, error) { return nil, ErrUnavailable }

func (*SBASIonoGrid) SlantDelayM(Geodetic, float64, float64, float64) (float64, bool, error) {
	return 0, false, ErrUnavailable
}

func SPPInputsV3Init() (SppInputsV3, error) { return SppInputsV3{}, ErrUnavailable }

func SolveSPPV3(EphemerisSourceRef, SppInputsV3, uint32) (*SppSolutionHandle, error) {
	return nil, ErrUnavailable
}

func SolveFDESPPV2(*SP3, SppInputsV3, NativeFDEOptions, uint32) (*FDESolution, error) {
	return nil, ErrUnavailable
}

func SolveFDEBroadcastV2(*BroadcastEphemeris, SppInputsV3, NativeFDEOptions, uint32) (*FDESolution, error) {
	return nil, ErrUnavailable
}

func SolveFDEWithSource(EphemerisSourceRef, SppInputsV3, NativeFDEOptions, uint32) (*FDESolution, error) {
	return nil, ErrUnavailable
}

func SolveRobustFDESPPV2(*SP3, SppInputsV3, NativeSPPRobustConfig, NativeFDEOptions, uint32) (*FDESolution, error) {
	return nil, ErrUnavailable
}

func SolveRobustFDEBroadcastV2(*BroadcastEphemeris, SppInputsV3, NativeSPPRobustConfig, NativeFDEOptions, uint32) (*FDESolution, error) {
	return nil, ErrUnavailable
}

func SolveRobustFDEWithSource(EphemerisSourceRef, SppInputsV3, NativeSPPRobustConfig, NativeFDEOptions, uint32) (*FDESolution, error) {
	return nil, ErrUnavailable
}

func (*SppSolutionHandle) RAIM(float64, uint32, []NativeFDERaimWeight, bool, int64) (NativeRaimResult, error) {
	return NativeRaimResult{}, ErrUnavailable
}

func GeometryQualityThresholdsDefault() GeometryQualityThresholds { panic(ErrUnavailable) }

func ClassifyGeometryQuality(int, int, int32, float64, float64, bool, *GeometryQualityThresholds) (GeometryQuality, error) {
	return GeometryQuality{}, ErrUnavailable
}

func SolvePppAutoInitFloatWithSource(EphemerisSourceRef, PppFloatConfig, PppAutoInitOptions, *uint32) (*PppFloatSolution, error) {
	return nil, ErrUnavailable
}

func SolvePppAutoInitFixedWithSource(EphemerisSourceRef, PppFloatConfig, PppFixedConfig, PppAutoInitOptions, *uint32) (*PppFixedSolution, error) {
	return nil, ErrUnavailable
}

func SPPInputsFromRINEXObsWithSource(*RinexObs, EphemerisSourceRef, *NativeRinexSPPOptions) (*RinexSPPInputs, error) {
	return nil, ErrUnavailable
}

func SolveSPPFromRINEXObsWithSource(EphemerisSourceRef, *RinexObs, *NativeRinexSPPOptions, bool, *NativeSPPSolvePolicy) (*RinexSPPSolutions, error) {
	return nil, ErrUnavailable
}

func SPPInputsFromRINEXObsWithSourceV2(*RinexObs, EphemerisSourceRef, *NativeRinexSPPOptions, *uint32) (*RinexSPPInputs, error) {
	return nil, ErrUnavailable
}

func SolveSPPFromRINEXObsWithSourceV2(EphemerisSourceRef, *RinexObs, *NativeRinexSPPOptions, *uint32, bool, *NativeSPPSolvePolicy, uint32) (*RinexSPPSolutions, error) {
	return nil, ErrUnavailable
}

func RtkWideLaneFixedArcConfigInit() (RtkWideLaneFixedArcConfigInput, error) {
	return RtkWideLaneFixedArcConfigInput{}, ErrUnavailable
}

func SolveWideLaneFixedRtkArc([]RtkDualFrequencyArcEpochInput, RtkWideLaneFixedArcConfigInput) (*RtkWideLaneFixedArcSolution, error) {
	return nil, ErrUnavailable
}

func SolveWideLaneFixedRtkArcV2([]RtkDualFrequencyArcEpochInput, RtkWideLaneFixedArcConfigInput) (*RtkWideLaneFixedArcSolution, error) {
	return nil, ErrUnavailable
}

func (*RtkWideLaneFixedArcSolution) Close() error { return nil }

func (*RtkWideLaneFixedArcSolution) Branch() (uint32, error) { return 0, ErrUnavailable }

func (*RtkWideLaneFixedArcSolution) Metadata() (RtkWideLaneFixedArcMetadata, error) {
	return RtkWideLaneFixedArcMetadata{}, ErrUnavailable
}

func (*RtkWideLaneFixedArcSolution) WideLane() (*RtkWideLaneArcSolution, error) {
	return nil, ErrUnavailable
}

func (*RtkWideLaneFixedArcSolution) IonosphereFree() (*RtkIonosphereFreeArcSolution, error) {
	return nil, ErrUnavailable
}

func (*RtkWideLaneFixedArcSolution) Static() (*RtkStaticArcSolution, bool, error) {
	return nil, false, ErrUnavailable
}

func (*RtkWideLaneFixedArcSolution) Sequential() (*RtkArcSolution, bool, error) {
	return nil, false, ErrUnavailable
}

func (*RtkWideLaneFixedArcSolution) WideLaneCycles() ([]RtkWideLaneCycleInput, error) {
	return nil, ErrUnavailable
}

func (*RtkWideLaneFixedArcSolution) DroppedCycleSlipSats() ([]string, error) {
	return nil, ErrUnavailable
}

func (*RtkWideLaneFixedArcSolution) SplitCycleSlipArcs() ([]RtkArcSplitArc, error) {
	return nil, ErrUnavailable
}
