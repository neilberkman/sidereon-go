//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"math"
	"reflect"
	"testing"
)

func TestGeometryOverAnySource(t *testing.T) {
	sp3, nav, input := sp3Solve(t)
	receiver := ECEF{X: 3582105.291, Y: 532589.7313, Z: 5232754.8054}
	start := input.Base.Base.TRxJ2000S + 3600
	window := orbitalResult[GeometrySeriesWindow](t)(NewGeometrySeriesWindow(start, start+7200, 600))
	if window.MaxSamples == 0 {
		t.Fatal("no largest number of samples")
	}
	gps := GeometrySelection{Systems: []GNSSSystem{GNSSSystemGPS}}
	visible := orbitalResult[[]GeometryVisible](t)(GeometryVisibleSatellites(sp3, receiver, start, 10, gps))
	if len(visible) < 4 {
		t.Fatalf("visible = %v", visible)
	}
	var names []string
	for _, row := range visible {
		names = append(names, row.Satellite)
		if row.ElevationDeg < 10 || row.Satellite[0] != 'G' {
			t.Errorf("row %+v is outside the selection", row)
		}
	}
	if old := orbitalResult[[]GeometryVisible](t)(sp3.GeometryVisible(receiver, start, 10, gps.Systems)); !reflect.DeepEqual(old, visible) {
		t.Errorf("the method gives %v, want %v", old, visible)
	}
	// A function answers for the satellites that are named.
	own := orbitalResult[[]GeometryVisible](t)(GeometryVisibleSatellites(statesOfSP3(sp3), receiver, start, 10, GeometrySelection{Satellites: names}))
	if len(own) != len(visible) {
		t.Fatalf("visible of the function = %v, want %v", own, visible)
	}
	for i := range own {
		if own[i].Satellite != visible[i].Satellite || math.Abs(own[i].ElevationDeg-visible[i].ElevationDeg) > 1e-6 {
			t.Errorf("row %d = %+v, want %+v", i, own[i], visible[i])
		}
	}
	for name, source := range map[string]EphemerisSource{"precise": sp3, "broadcast": nav} {
		series := orbitalResult[[]VisibilitySeriesPoint](t)(GeometryVisibilitySeries(source, receiver, window, 10, gps))
		if len(series) != 13 || series[0].Visible == 0 {
			t.Errorf("%s: series = %v", name, series)
		}
		passes := orbitalResult[[]VisibilityPass](t)(GeometryPasses(source, receiver, window, 10, gps))
		if len(passes) < 4 {
			t.Errorf("%s: passes = %v", name, passes)
		}
		at := orbitalResult[GeometryDOPPoint](t)(GeometryDOPAt(source, receiver, start, &GeometryDOPOptions{ElevationMaskDeg: 10, Selection: gps}))
		if len(at.Satellites) != series[0].Visible || !(at.DOP.GDOP > at.DOP.PDOP) {
			t.Errorf("%s: DOP = %+v", name, at)
		}
		points := orbitalResult[[]GeometryDOPPoint](t)(GeometryDOPSeries(source, receiver, window, &GeometryDOPOptions{ElevationMaskDeg: 10, Selection: gps}))
		// The precise product ends within the window; its times without a DOP have no entry.
		want := map[string]int{"precise": 8, "broadcast": 13}[name]
		if len(points) != want || !reflect.DeepEqual(points[0], at) || points[want-1].StepIndex != want-1 {
			t.Errorf("%s: DOP series has %d points and starts with %+v, want %+v", name, len(points), points[0], at)
		}
	}
	// One receiver clock serves all constellations.
	two := orbitalResult[GeometryDOPPoint](t)(GeometryDOPAt(sp3, receiver, start, &GeometryDOPOptions{Selection: GeometrySelection{Systems: []GNSSSystem{GNSSSystemGPS, GNSSSystemGalileo}}}))
	if len(two.Satellites) < 10 || two.SystemTDOPs != nil {
		t.Errorf("DOP of two constellations = %+v", two)
	}
	both := &GeometryDOPOptions{Satellites: names, Selection: gps}
	_, err := GeometryDOPAt(sp3, receiver, start, both)
	requireStatusCode(t, "stated satellites and a selection", err, StatusInvalidArgument)
	_, err = GeometryVisibleSatellites(sp3, receiver, start, 10, GeometrySelection{Satellites: []string{}})
	requireStatusCode(t, "empty list of satellites", err, StatusInvalidArgument)
	_, err = GeometryDOPAt(sp3, receiver, start, &GeometryDOPOptions{Satellites: names[:3]})
	requireStatusCode(t, "three satellites", err, StatusSolve)
	window.MaxSamples = 12
	_, err = GeometryVisibilitySeries(sp3, receiver, window, 10, gps)
	requireStatusCode(t, "more samples than allowed", err, StatusInvalidArgument)
}

func TestSagnacFollowsItsDefinition(t *testing.T) {
	satellite, receiver := ECEF{X: 15600e3, Y: 7540e3, Z: 20140e3}, ECEF{X: 3582105, Y: 532589, Z: 5232754}
	rate, light, still := 7.2921151467e-5, testLightSpeedMPerS, 0.0
	plain := orbitalResult[float64](t)(SagnacRangeM(satellite, receiver, &still, nil))
	if want := distanceM(vectorOfECEF(satellite), vectorOfECEF(receiver)); math.Abs(plain-want) > 1e-7 {
		t.Errorf("range without rotation = %v, want %v", plain, want)
	}
	usual := orbitalResult[float64](t)(SagnacRangeM(satellite, receiver, nil, nil))
	stated := orbitalResult[float64](t)(SagnacRangeM(satellite, receiver, &rate, &light))
	if want := plain + rate*(satellite.X*receiver.Y-satellite.Y*receiver.X)/light; math.Abs(stated-want) > 1e-7 || math.Abs(usual-stated) > 1e-6 {
		t.Errorf("ranges %v and %v, want %v", usual, stated, want)
	}
	turned := orbitalResult[ECEF](t)(SagnacRotateECEFM(satellite, 0.07, &rate))
	sin, cos := math.Sincos(rate * 0.07)
	want := [3]float64{cos*satellite.X + sin*satellite.Y, cos*satellite.Y - sin*satellite.X, satellite.Z}
	if distanceM(vectorOfECEF(turned), want) > 1e-6 {
		t.Errorf("turned = %v, want %v", turned, want)
	}
}

func TestRangesAndTransmission(t *testing.T) {
	sp3, nav, input := sp3Solve(t)
	receiver, at := ECEF{X: 3582105.291, Y: 532589.7313, Z: 5232754.8054}, input.Base.Base.TRxJ2000S+3600
	visible := orbitalResult[[]GeometryVisible](t)(GeometryVisibleSatellites(sp3, receiver, at, 10, GeometrySelection{Systems: []GNSSSystem{GNSSSystemGPS}}))
	satellite := visible[0]
	request := []PredictRequest{{SatelliteID: satellite.Satellite, ReceiverECEF: receiver, TRxJ2000S: at}}
	plain := orbitalResult[[]RangePrediction](t)(PredictRanges(sp3, request, nil, false))
	old := orbitalResult[[]RangePrediction](t)(sp3.PredictRanges(request, nil))
	if !reflect.DeepEqual(plain, old) {
		t.Errorf("the method gives %+v, want %+v", old, plain)
	}
	media := orbitalResult[MediaPredictOptions](t)(DefaultMediaPredictOptions())
	media.TroposphereEnabled = true
	delayed := orbitalResult[[]MediaRangePrediction](t)(PredictRangesWithMedia(sp3, request, &media, false))[0]
	if delayed.Prediction != plain[0] || delayed.Media.TroposphereM < 2 || delayed.RangeM != delayed.Prediction.GeometricRangeM+delayed.Media.TotalM {
		t.Errorf("range with media = %+v, geometry %+v", delayed, plain[0])
	}
	geodetic := orbitalResult[Geodetic](t)(receiver.ToGeodetic())
	options := orbitalResult[EmissionMediaOptions](t)(NewEmissionMediaOptions())
	options.TroposphereEnabled = true
	direct := orbitalResult[AppliedMediaCorrections](t)(ObservableMediaCorrections(geodetic, satellite.ElevationDeg*math.Pi/180, satellite.AzimuthDeg*math.Pi/180, at, &options))
	if math.Abs(direct.TroposphereM-delayed.Media.TroposphereM) > 1e-3 || direct.IonosphereM != 0 {
		t.Errorf("corrections = %+v, want about %+v", direct, delayed.Media)
	}
	if none := orbitalResult[AppliedMediaCorrections](t)(ObservableMediaCorrections(geodetic, 0.5, 0, at, nil)); none != (AppliedMediaCorrections{}) {
		t.Errorf("corrections without options = %+v", none)
	}
	pseudorange := plain[0].GeometricRangeM - testLightSpeedMPerS*plain[0].SatelliteClockS
	for name, source := range map[string]EphemerisSource{"precise": sp3, "broadcast": nav} {
		state := orbitalResult[PseudorangeTransmit](t)(PseudorangeTransmitState(source, satellite.Satellite, receiver, at, pseudorange, true))
		if math.Abs(state.GeometricRangeM-plain[0].GeometricRangeM) > 20 || math.Abs(state.ElevationDeg-satellite.ElevationDeg) > 0.01 || !state.HasClock || math.Abs(at-state.SignalFlightTimeS-state.TransmitTimeJ2000S) > 1e-6 {
			t.Errorf("%s: transmission = %+v", name, state)
		}
	}
	_, err := PseudorangeTransmitState(sp3, satellite.Satellite, receiver, at, -1, true)
	requireStatusCode(t, "negative pseudorange", err, StatusInvalidArgument)
}

func TestDOPMatrices(t *testing.T) {
	receiver := orbitalResult[Geodetic](t)(ECEF{X: 3582105.291, Y: 532589.7313, Z: 5232754.8054}.ToGeodetic())
	var los []LineOfSight
	var rows [][]float64
	weights := []float64{1, 0.5, 2, 1, 0.8}
	for _, angle := range [][2]float64{{10, 70}, {80, 20}, {160, 35}, {250, 15}, {320, 50}} {
		line := orbitalResult[LineOfSight](t)(LineOfSightFromAzEl(angle[0], angle[1], receiver))
		los = append(los, line)
		rows = append(rows, []float64{-line.EX, -line.EY, -line.EZ, 1})
	}
	rotation := orbitalResult[[3][3]float64](t)(ECEFToENURotation(receiver))
	want := orbitalResult[DOP](t)(ComputeDOP(los, weights, receiver))
	got := orbitalResult[DOP](t)(DOPFromDesignRows(rows, weights, rotation))
	near := func(name string, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 1e-9*math.Max(1, math.Abs(want)) {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}
	near("GDOP", got.GDOP, want.GDOP)
	near("HDOP", got.HDOP, want.HDOP)
	near("VDOP", got.VDOP, want.VDOP)
	cofactor := orbitalResult[GeometryCofactor](t)(GeometryCofactorOf(los, weights, receiver, GeodeticNormal))
	design := orbitalResult[DesignCofactor](t)(GeometryCofactorFromDesignRows(rows, weights, rotation))
	if len(design.State) != 4 || len(design.State[3]) != 4 {
		t.Fatalf("state = %v", design.State)
	}
	near("TDOP of the cofactor", math.Sqrt(cofactor.State[3][3]), want.TDOP)
	near("TDOP of the design", math.Sqrt(design.State[3][3]), want.TDOP)
	near("VDOP of the cofactor", math.Sqrt(cofactor.PositionENU[2][2]), want.VDOP)
	near("off-diagonal", design.PositionRotated[0][1], cofactor.PositionENU[0][1])
	covariance := orbitalResult[GeometryPositionCovariance](t)(PositionCovarianceFromGeometry(los, weights, receiver, 4))
	near("covariance", covariance.ECEFM2[1][2], 4*cofactor.PositionECEF[1][2])
	turned := orbitalResult[[3][3]float64](t)(RotateCovarianceECEFToENU(covariance.ECEFM2, receiver))
	near("turned covariance", turned[0][0], covariance.ENUM2[0][0])
	ellipse := orbitalResult[ErrorEllipse2](t)(HorizontalErrorEllipse(covariance.ENUM2, 0.95))
	block := orbitalResult[ErrorEllipse2](t)(ErrorEllipse2x2([4]float64{covariance.ENUM2[0][0], covariance.ENUM2[0][1], covariance.ENUM2[1][0], covariance.ENUM2[1][1]}, 0.95))
	if ellipse != block {
		t.Errorf("ellipse = %+v, want %+v", ellipse, block)
	}
	direct := orbitalResult[ErrorEllipse2](t)(ErrorEllipseFromGeometry(los, weights, receiver, 4, 0.95))
	near("semi-major axis", direct.SemiMajor, ellipse.SemiMajor)
	flat := orbitalResult[DesignCofactor](t)(GeometryCofactorFromDesignRows([][]float64{{1, 0, 1}, {-1, 0.5, 1}, {0.5, -1, 1}, {0, 1, 1}}, []float64{1, 1, 1, 1}, [3][3]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}))
	if len(flat.State) != 3 || flat.Position[2] != [3]float64{} {
		t.Errorf("cofactor of two axes = %+v", flat)
	}
	_, err := DOPFromDesignRows([][]float64{{1, 1, 1}, {1, 0, 0, 1}}, []float64{1, 1}, rotation)
	requireStatusCode(t, "rows of different lengths", err, StatusInvalidArgument)
	_, err = GeometryCofactorOf(los, weights[:2], receiver, GeodeticNormal)
	requireStatusCode(t, "too few weights", err, StatusInvalidArgument)
}
