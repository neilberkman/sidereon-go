//go:build !cgo || !((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package native

type DragParameters struct {
	BCFactorM2PerKg  float64
	Weather          SpaceWeather
	CutoffAltitudeKm float64
}

type DecayConfig struct {
	ForceModel         uint32
	Integrator         uint32
	AbsTol             float64
	RelTol             float64
	InitialStepS       float64
	MinStepS           float64
	MaxStepS           float64
	MaxSteps           uint32
	MuKm3PerS2Enabled  bool
	MuKm3PerS2         float64
	Drag               DragParameters
	ReentryAltitudeKm  float64
	ScanStepS          float64
	CrossingToleranceS float64
	MaxDurationS       float64
	MaxScanSamples     uint32
}

type DecayEstimate struct {
	TimeToDecayS      float64
	ReentryState      CartesianState
	ReentryAltitudeKm float64
}

type SolarRadiationPressure struct {
	CR                float64
	AreaToMassM2PerKg float64
}

type ForceModelComponents struct {
	HasTwoBody                 bool
	TwoBodyMuKm3PerS2Enabled   bool
	TwoBodyMuKm3PerS2          float64
	HasZonal                   bool
	ZonalMaxDegree             uint32
	HasSphericalHarmonic       bool
	SphericalHarmonicMaxDegree uint32
	SphericalHarmonicMaxOrder  uint32
	HasSolidEarthTide          bool
	HasSolidEarthPoleTide      bool
	HasThirdBody               bool
	ThirdBodySun               bool
	ThirdBodyMoon              bool
	HasSolarRadiationPressure  bool
	SolarRadiationPressure     SolarRadiationPressure
	HasRelativity              bool
}

type TerrestrialFrame uint32

type HelmertParameters struct {
	TranslationMm [3]float64
	ScalePPB      float64
	RotationMAS   [3]float64
}

type HelmertRates struct {
	TranslationMmPerYear [3]float64
	ScalePPBPerYear      float64
	RotationMASPerYear   [3]float64
}

type HelmertTransform struct {
	From          TerrestrialFrame
	To            TerrestrialFrame
	ReferenceYear float64
	Parameters    HelmertParameters
	Rates         HelmertRates
	Provenance    string
}

type TerrestrialPosition struct {
	PositionM [3]float64
}

type TerrestrialVelocity struct {
	VelocityMPerYear [3]float64
}

type TerrestrialState struct {
	Position    TerrestrialPosition
	HasVelocity bool
	Velocity    TerrestrialVelocity
}

type GibbsResult struct {
	VelocityKmPerS [3]float64
	Theta12Rad     float64
	Theta23Rad     float64
	CoplanarRad    float64
}

type GaussAnglesResult struct {
	PositionKm     [3]float64
	VelocityKmPerS [3]float64
}

const (
	TerrestrialFrameITRF2020Value TerrestrialFrame = 0
	TerrestrialFrameITRF2014Value TerrestrialFrame = 1
	TerrestrialFrameITRF2008Value TerrestrialFrame = 2
	TerrestrialFrameETRF2020Value TerrestrialFrame = 3
)

func DragParametersFromAreaMass(float64, float64, float64, SpaceWeather, float64) (DragParameters, error) {
	return DragParameters{}, unavailable()
}
func DragParametersFromBCFactor(float64, SpaceWeather, float64) (DragParameters, error) {
	return DragParameters{}, unavailable()
}
func DragParametersFromBallisticCoefficient(float64, SpaceWeather, float64) (DragParameters, error) {
	return DragParameters{}, unavailable()
}
func DragForceAcceleration(DragParameters, CartesianState) ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func ForceTwoBodyAcceleration([3]float64, [3]float64) ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func ForceJ2Acceleration([3]float64, [3]float64) ([3]float64, error) {
	return [3]float64{}, unavailable()
}
func DecayConfigDefaults() (DecayConfig, error) {
	return DecayConfig{}, unavailable()
}
func EstimateDecay(CartesianState, DecayConfig) (DecayEstimate, error) {
	return DecayEstimate{}, unavailable()
}
func EstimateDecayWithSpaceWeatherTable(CartesianState, DecayConfig, *SpaceWeatherTable) (DecayEstimate, error) {
	return DecayEstimate{}, unavailable()
}
func IODGibbs([3]float64, [3]float64, [3]float64) (GibbsResult, error) {
	return GibbsResult{}, unavailable()
}
func IODHGibbs([3]float64, [3]float64, [3]float64, float64, float64, float64) (GibbsResult, error) {
	return GibbsResult{}, unavailable()
}
func IODGaussAngles([3]float64, [3]float64, [3]float64, [3]float64, [3][3]float64) (GaussAnglesResult, error) {
	return GaussAnglesResult{}, unavailable()
}
func FrameCatalogCount() (int, error) {
	return 0, unavailable()
}
func FrameCatalogEntries() ([]HelmertTransform, error) {
	return nil, unavailable()
}
func FrameCatalogEntry(TerrestrialFrame, TerrestrialFrame) (HelmertTransform, error) {
	return HelmertTransform{}, unavailable()
}
func FrameCatalogPropagatePosition(TerrestrialPosition, TerrestrialVelocity, float64, float64) (TerrestrialPosition, error) {
	return TerrestrialPosition{}, unavailable()
}
func FrameCatalogTransform(TerrestrialState, TerrestrialFrame, TerrestrialFrame, float64) (TerrestrialState, error) {
	return TerrestrialState{}, unavailable()
}
func FrameCatalogTransformFromEpoch(TerrestrialPosition, TerrestrialVelocity, float64, TerrestrialFrame, TerrestrialFrame, float64) (TerrestrialState, error) {
	return TerrestrialState{}, unavailable()
}
