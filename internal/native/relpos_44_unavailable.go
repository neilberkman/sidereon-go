//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type RelposMode uint32

type RelposAmbiguityMode uint32

type RelposGLONASSAmbiguityMode uint32

type RelposStatus uint8

type RelposOptions struct {
	Mode                                                                                          RelposMode
	Dynamics                                                                                      bool
	Frequencies                                                                                   uint64
	Systems                                                                                       uint32
	ElevationMaskRad                                                                              float64
	AmbiguityMode                                                                                 RelposAmbiguityMode
	GLONASSAmbiguityMode                                                                          RelposGLONASSAmbiguityMode
	BeiDouAmbiguities, AmbiguityFilter                                                            bool
	MaxOutage                                                                                     uint32
	MinLock, MinFixSatellites, MinHoldSatellites, MinDropSatellites, MinFix                       int32
	CodePhaseRatio                                                                                [3]float64
	PhaseErrorM, PhaseErrorElevationM, PhaseErrorBaselineM                                        float64
	SatelliteClockStability, InitialBiasStdCycles, BiasProcessNoise                               float64
	RatioThreshold, MaxPositionVarianceM2, MinRatioThreshold, MaxRatioThreshold                   float64
	AmbiguityElevationMaskRad, HoldElevationMaskRad, SlipThresholdM, HoldVarianceCycles2, MaxAgeS float64
	MaxInnovationM                                                                                [2]float64
	Iterations                                                                                    uint64
	BaseECEFM                                                                                     [3]float64
	SolidEarthTide                                                                                bool
	AntennaOffsetENUM                                                                             [2][3][3]float64
	AntennaDeltaENUM                                                                              [2][3]float64
}

type RelposObservation struct {
	System                                                            uint32
	PRN                                                               uint16
	Receiver                                                          uint32
	Time                                                              RTKLIBEpoch
	Codes, LLI                                                        [3]uint8
	FrequencyHz, CarrierPhaseCycles, PseudorangeM, SatellitePositionM [3]float64
	SatelliteClockS, EphemerisVarianceM2                              float64
	SatelliteHealth                                                   int32
}

type RelposRoverFix struct {
	Solved     bool
	Time       RTKLIBEpoch
	ECEFM      [3]float64
	Status     RelposStatus
	Satellites uint8
	Ratio      float32
	Angles     []AzimuthElevationRad
}

type RelposSolution struct {
	Status                               RelposStatus
	Satellites                           uint8
	Ratio                                float32
	FixCount                             int32
	RelativeEpochs                       uint64
	PositionECEFM, BaseECEFM, FixedState [3]float64
	FixedCovariance                      [9]float64
}

type RTKLIBRelpos struct{}

func DefaultRelposOptions() RelposOptions {
	return RelposOptions{}
}
func RTKLIBSatelliteNumber(uint32, uint16) (uint64, error) {
	return 0, unavailable()
}
func RTKLIBSatelliteSystem(uint64) (uint32, uint16, error) {
	return 0, 0, unavailable()
}
func NewRTKLIBRelpos(RelposOptions) (*RTKLIBRelpos, error) {
	return nil, unavailable()
}
func (*RTKLIBRelpos) Close() error {
	return nil
}
func (*RTKLIBRelpos) Solution() (RelposSolution, error) {
	return RelposSolution{}, unavailable()
}
func (*RTKLIBRelpos) Update([]RelposObservation, RelposRoverFix) (bool, error) {
	return false, unavailable()
}
func (*RTKLIBRelpos) ValidSatellite(uint64, uint64) (bool, error) {
	return false, unavailable()
}
func (*RTKLIBRelpos) Values(bool) ([]float64, error) {
	return nil, unavailable()
}
