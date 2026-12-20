package sidereon

import "sidereon.dev/go/v4/internal/native"

// PlateMotionModel selects a published ITRF tectonic plate motion model.
type PlateMotionModel uint32

const (
	// PlateMotionModelITRF2014PMM selects the Altamimi et al. (2017) ITRF2014 plate motion model.
	PlateMotionModelITRF2014PMM PlateMotionModel = PlateMotionModel(native.PlateMotionModelITRF2014PMMValue)
	// PlateMotionModelITRF2020PMM selects the Altamimi et al. (2023) ITRF2020 plate motion model including origin-rate bias.
	PlateMotionModelITRF2020PMM PlateMotionModel = PlateMotionModel(native.PlateMotionModelITRF2020PMMValue)
	// PlateMotionModelITRF2020PMMRotationOnly selects the ITRF2020 rotation poles without the origin-rate bias.
	PlateMotionModelITRF2020PMMRotationOnly PlateMotionModel = PlateMotionModel(native.PlateMotionModelITRF2020PMMRotationOnlyValue)
)

// PlateRotationPole holds one published tectonic plate Euler pole and model origin-rate bias.
type PlateRotationPole struct {
	// PlateCode is the four-letter ITRF tectonic plate code (for example "NOAM" or "AUST").
	PlateCode string
	// ReferenceFrame is the terrestrial frame in which the plate motion model is defined.
	ReferenceFrame TerrestrialFrame
	// SiteCount is the number of terrestrial sites used to estimate the pole.
	SiteCount uint32
	// OmegaMASPerYear is the Cartesian Euler rotation rate [wx, wy, wz] in milliarcseconds per year.
	OmegaMASPerYear [3]float64
	// OmegaRadPerYear is the Cartesian Euler rotation rate [wx, wy, wz] in radians per year.
	OmegaRadPerYear [3]float64
	// OmegaSigmaMASPerYear is the formal uncertainty [sx, sy, sz] of OmegaMASPerYear in milliarcseconds per year.
	OmegaSigmaMASPerYear [3]float64
	// AngularRateDegPerMyr is the total plate angular rotation speed in degrees per million years.
	AngularRateDegPerMyr float64
	// AngularRateSigmaDegPerMyr is the uncertainty of AngularRateDegPerMyr in degrees per million years.
	AngularRateSigmaDegPerMyr float64
	// ResidualWRMSENMmPerYear holds [east, north] post-fit weighted RMS residuals in millimetres per year.
	ResidualWRMSENMmPerYear [2]float64
	// HasOriginRateBias reports whether the model includes a translation origin-rate bias.
	HasOriginRateBias bool
	// OriginRateBiasMmPerYear holds the [tx, ty, tz] origin-rate bias in millimetres per year when HasOriginRateBias is true.
	OriginRateBiasMmPerYear [3]float64
	// OriginRateBiasSigmaMmPerYear holds the formal uncertainty of OriginRateBiasMmPerYear in millimetres per year.
	OriginRateBiasSigmaMmPerYear [3]float64
}

// PlateMotionPoles returns the published rotation poles for the selected plate motion model.
func PlateMotionPoles(model PlateMotionModel) ([]PlateRotationPole, error) {
	values, err := native.FrameCatalogPlateMotionPoles(uint32(model))
	if err != nil {
		return nil, publicError(err)
	}
	out := make([]PlateRotationPole, len(values))
	for i, v := range values {
		out[i] = PlateRotationPole{
			PlateCode:                    v.PlateCode,
			ReferenceFrame:               TerrestrialFrame(v.ReferenceFrame),
			SiteCount:                    v.SiteCount,
			OmegaMASPerYear:              v.OmegaMASPerYear,
			OmegaRadPerYear:              v.OmegaRadPerYear,
			OmegaSigmaMASPerYear:         v.OmegaSigmaMASPerYear,
			AngularRateDegPerMyr:         v.AngularRateDegPerMyr,
			AngularRateSigmaDegPerMyr:    v.AngularRateSigmaDegPerMyr,
			ResidualWRMSENMmPerYear:      v.ResidualWRMSENMmPerYear,
			HasOriginRateBias:            v.HasOriginRateBias,
			OriginRateBiasMmPerYear:      v.OriginRateBiasMmPerYear,
			OriginRateBiasSigmaMmPerYear: v.OriginRateBiasSigmaMmPerYr,
		}
	}
	return out, nil
}

// PlateVelocity returns the ECEF tectonic plate velocity [vx, vy, vz] in metres per year.
// plate accepts a plate name or four-letter ITRF code.
func PlateVelocity(position TerrestrialPosition, plate string, model PlateMotionModel) (TerrestrialVelocity, error) {
	value, err := native.FrameCatalogPlateVelocity(nativeTerrestrialPosition(position), plate, uint32(model), false)
	return TerrestrialVelocity{VelocityMPerYear: value.VelocityMPerYear}, publicError(err)
}

// PlateVelocityENU returns the local [east, north, up] tectonic plate velocity in metres per year.
// plate accepts a plate name or four-letter ITRF code.
func PlateVelocityENU(position TerrestrialPosition, plate string, model PlateMotionModel) (TerrestrialVelocity, error) {
	value, err := native.FrameCatalogPlateVelocity(nativeTerrestrialPosition(position), plate, uint32(model), true)
	return TerrestrialVelocity{VelocityMPerYear: value.VelocityMPerYear}, publicError(err)
}

// PlateDisplacement computes the ECEF tectonic plate displacement in metres between two decimal years.
func PlateDisplacement(position TerrestrialPosition, plate string, model PlateMotionModel, fromEpochYear, toEpochYear float64) (TerrestrialPosition, error) {
	value, err := native.FrameCatalogPlateDisplacement(nativeTerrestrialPosition(position), plate, uint32(model), fromEpochYear, toEpochYear)
	return publicTerrestrialPosition(value), publicError(err)
}

// PropagatePositionOnPlate propagates an ECEF station position on a tectonic plate between decimal years.
func PropagatePositionOnPlate(position TerrestrialPosition, plate string, model PlateMotionModel, fromEpochYear, toEpochYear float64) (TerrestrialPosition, error) {
	value, err := native.FrameCatalogPropagatePositionOnPlate(nativeTerrestrialPosition(position), plate, uint32(model), fromEpochYear, toEpochYear)
	return publicTerrestrialPosition(value), publicError(err)
}

// TransformTerrestrialBetweenEpochs transforms a terrestrial position between frames and decimal years
// by composing the catalog's 14-parameter Helmert transforms with the selected plate motion model.
func TransformTerrestrialBetweenEpochs(position TerrestrialPosition, from TerrestrialFrame, sourceEpochYear float64, to TerrestrialFrame, targetEpochYear float64, plate string, model PlateMotionModel) (TerrestrialState, error) {
	value, err := native.FrameCatalogTransformBetweenEpochs(nativeTerrestrialPosition(position), native.TerrestrialFrame(from), sourceEpochYear, native.TerrestrialFrame(to), targetEpochYear, plate, uint32(model))
	return publicTerrestrialState(value), publicError(err)
}
