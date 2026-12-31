//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"testing"
)

func TestDOPBeyondTheRangeIsZero(t *testing.T) {
	low := func(elevation float64) []AzimuthElevationRad {
		return []AzimuthElevationRad{{0, elevation}, {math.Pi / 2, 2 * elevation}, {math.Pi, elevation}, {3 * math.Pi / 2, 2 * elevation}}
	}
	if dop := orbitalResult[DOP](t)(DOPRTKLIB(low(0x1p-1023), 0)); !(dop.GDOP > 8e307) || math.IsInf(dop.GDOP, 1) {
		t.Errorf("DOP within the range = %+v", dop)
	}
	orbitalEqual(t, DOP{})(DOPRTKLIB(low(0x1p-1024), 0))
	_, err := TryDOPRTKLIB(low(0x1p-1024), 0)
	requireModelError(t, err, EngineErrorFamilyDOP, "singular")
}

func TestARAIMSatelliteModelADDV30RefusesValuesOutsideItsLimits(t *testing.T) {
	largest := orbitalResult[ARAIMSatelliteModel](t)(ARAIMSatelliteModelADDV30(uint32(GNSSSystemGPS), math.Pi/2, 1e30, 1e30, 1e30, 0))
	if largest.EffectiveIntegrityM != 1e30 {
		t.Errorf("largest model = %+v", largest)
	}
	for _, c := range []struct{ ura, ure, bias, probability float64 }{
		{1.1e30, 0.5, 0.5, 1e-5},
		{0.75, 1.1e30, 0.5, 1e-5},
		{-1, 0.5, 0.5, 1e-5},
		{0.75, 0.5, 1.1e30, 1e-5},
		{0.75, 0.5, -1, 1e-5},
		{0.75, 0.5, 0.5, 1e-101},
		{0.75, 0.5, 0.5, 1},
		{0.75, 0.5, 0.5, math.NaN()},
	} {
		_, err := ARAIMSatelliteModelADDV30(uint32(GNSSSystemGPS), math.Pi/2, c.ura, c.ure, c.bias, c.probability)
		requireModelError(t, err, EngineErrorFamilyAraim, "invalid_ism")
	}
}

func TestReliabilityBeyondTheRangeIsRefused(t *testing.T) {
	options := orbitalResult[ReliabilityOptions](t)(DefaultReliabilityOptions())
	options.HasLambda0Override, options.Lambda0Override = true, math.MaxFloat64
	report := func(sigmaM float64) (*ReliabilityReport, error) {
		return ReliabilityFromDesign([]ReliabilityRow{
			{SatelliteID: "a", DesignRow: []float64{1}, SigmaM: sigmaM},
			{SatelliteID: "b", DesignRow: []float64{1}, SigmaM: sigmaM},
		}, options)
	}
	orbitalResource[*ReliabilityReport](t)(report(1))
	_, err := report(1e154)
	requireStatusCode(t, "reliability", err, StatusInvalidArgument)
	var quality *QualityError
	if !errors.As(err, &quality) || quality.Kind != QualityErrorInvalidReliabilityParameter {
		t.Errorf("error = %v", err)
	}
}

func TestStationDisplacementBeyondTheRangeIsRefused(t *testing.T) {
	loading := &OceanLoadingBLQ{}
	loading.AmplitudeM[2][0], loading.PhaseDeg[2][0] = 1.79e308, 24
	epoch := StationTideEpoch{Year: 2020, Month: 1, Day: 1, Hour: 12, HasPolarMotion: true, XPArcsec: -1.79e308}
	station := [3]float64{6378137, 1, 1000}
	options := StationTideOptions{HasTerms: true, OceanLoading: loading}
	alone := orbitalResult[StationTideDisplacement](t)(StationTideDisplace(station, epoch, options))
	for _, component := range alone.ECEFM {
		if math.IsInf(component, 0) || math.IsNaN(component) {
			t.Errorf("ocean loading alone = %v", alone.ECEFM)
		}
	}
	options.PoleTide = true
	_, err := StationTideDisplace(station, epoch, options)
	var tide *StationTideError
	if !errors.As(err, &tide) || !tide.HasField || tide.Field != "displacement" {
		t.Errorf("error = %+v, %v", tide, err)
	}
}

func TestSunFixedAxesExistBesideTheRadialDirection(t *testing.T) {
	position := [3]float64{3427801.6978253075, -25034173.14672099, -8183761.383396977}
	sun := [3]float64{20315911228.613575, -148372655178.15408, -48503555467.263214}
	dyb := orbitalResult[DYBAxes](t)(ComputeDYBAxes(position, sun))
	axes := [][3]float64{dyb.D, dyb.Y, dyb.B}
	for i, a := range axes {
		for j, b := range axes {
			want := 0.0
			if i == j {
				want = 1
			}
			requireNear(t, "product of axes", a[0]*b[0]+a[1]*b[1]+a[2]*b[2], want)
		}
	}
	radial := [3]float64{8192 * position[0], 8192 * position[1], 8192 * position[2]}
	if _, err := ComputeDYBAxes(position, radial); err == nil {
		t.Error("a radial Sun has axes")
	}
}
