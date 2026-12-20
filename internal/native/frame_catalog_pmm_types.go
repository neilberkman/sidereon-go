package native

const (
	PlateMotionModelITRF2014PMMValue             uint32 = 0
	PlateMotionModelITRF2020PMMValue             uint32 = 1
	PlateMotionModelITRF2020PMMRotationOnlyValue uint32 = 2
)

type PlateRotationPole struct {
	PlateCode                  string
	ReferenceFrame             TerrestrialFrame
	SiteCount                  uint32
	OmegaMASPerYear            [3]float64
	OmegaRadPerYear            [3]float64
	OmegaSigmaMASPerYear       [3]float64
	AngularRateDegPerMyr       float64
	AngularRateSigmaDegPerMyr  float64
	ResidualWRMSENMmPerYear    [2]float64
	HasOriginRateBias          bool
	OriginRateBiasMmPerYear    [3]float64
	OriginRateBiasSigmaMmPerYr [3]float64
}
