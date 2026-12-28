//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"math"
	"reflect"
	"testing"
	"time"
)

var (
	bodyStation = AlmanacStation{LatitudeDeg: 51.5074, LongitudeDeg: -0.1278, AltitudeKm: 0.011}
	bodyEnd     = timeStart.Add(100_000 * time.Second)
	bodyLateEnd = timeLate.Add(100_000 * time.Second)
	kernelTime  = time.Unix(1_701_728_000, 0).UTC()
)

func planetKernel(t *testing.T) *SPK {
	t.Helper()
	return orbitalResource[*SPK](t)(LoadSPK(readBodyFrameKernel(t, "moon_mars_de440s_excerpt.bsp")))
}

// agreesInsideTheTable compares a call that states the use of UT1 with the plain one.
func agreesInsideTheTable[T any](t *testing.T, label string, want T, wantErr error, got T, reason UT1DegradeReason, err error) {
	t.Helper()
	if wantErr != nil || err != nil || reason != UT1NotDegraded || !reflect.DeepEqual(got, want) {
		t.Errorf("%s: %+v, %v, %v, want %+v, %v", label, got, reason, err, want, wantErr)
	}
}

func TestBodiesStateTheUseOfUT1(t *testing.T) {
	want, wantErr := SunAzEl(bodyStation, timeStart)
	got, reason, err := SunAzElWithValidity(bodyStation, timeStart, false)
	agreesInsideTheTable(t, "Sun", want, wantErr, got, reason, err)
	want, wantErr = MoonAzEl(bodyStation, timeStart)
	got, reason, err = MoonAzElWithValidity(bodyStation, timeStart, false)
	agreesInsideTheTable(t, "Moon", want, wantErr, got, reason, err)
	light, wantErr := MoonIlluminationAt(bodyStation, timeStart)
	gotLight, reason, err := MoonIlluminationWithValidity(bodyStation, timeStart, false)
	agreesInsideTheTable(t, "illumination", light, wantErr, gotLight, reason, err)
	seen, wantErr := ObserveBody(bodyStation, timeStart, ObserveSun, nil, 0, nil, nil, nil)
	gotSeen, reason, err := ObserveBodyWithValidity(bodyStation, timeStart, ObserveSun, nil, 0, nil, nil, nil, false)
	agreesInsideTheTable(t, "observation", seen, wantErr, gotSeen, reason, err)

	rises, wantErr := FindMoonElevationCrossings(bodyStation, timeStart, bodyEnd, nil)
	gotRises, reason, err := FindMoonElevationCrossingsWithValidity(bodyStation, timeStart, bodyEnd, nil, false)
	agreesInsideTheTable(t, "moonrise", rises, wantErr, gotRises, reason, err)
	culminations, wantErr := FindMoonTransits(bodyStation, timeStart, bodyEnd, 300, 1)
	gotCulminations, reason, err := FindMoonTransitsWithValidity(bodyStation, timeStart, bodyEnd, 300, 1, false)
	agreesInsideTheTable(t, "Moon transits", culminations, wantErr, gotCulminations, reason, err)
	transits, wantErr := AlmanacMeridianTransits(nil, bodyStation, TransitBodySun, 0, timeStart, bodyEnd, 300, 1)
	gotTransits, reason, err := AlmanacMeridianTransitsWithValidity(nil, bodyStation, TransitBodySun, 0, timeStart, bodyEnd, 300, 1, false)
	agreesInsideTheTable(t, "transits", transits, wantErr, gotTransits, reason, err)
	if len(rises) == 0 || len(culminations) == 0 || len(transits) == 0 {
		t.Errorf("%d, %d and %d events", len(rises), len(culminations), len(transits))
	}

	for name, call := range map[string]func(bool) (int, UT1DegradeReason, error){
		"Sun": func(permissive bool) (int, UT1DegradeReason, error) {
			_, reason, err := SunAzElWithValidity(bodyStation, timeLate, permissive)
			return 1, reason, err
		},
		"Moon": func(permissive bool) (int, UT1DegradeReason, error) {
			_, reason, err := MoonAzElWithValidity(bodyStation, timeLate, permissive)
			return 1, reason, err
		},
		"illumination": func(permissive bool) (int, UT1DegradeReason, error) {
			_, reason, err := MoonIlluminationWithValidity(bodyStation, timeLate, permissive)
			return 1, reason, err
		},
		"observation": func(permissive bool) (int, UT1DegradeReason, error) {
			_, reason, err := ObserveBodyWithValidity(bodyStation, timeLate, ObserveSun, nil, 0, nil, nil, nil, permissive)
			return 1, reason, err
		},
		"sunrise": func(permissive bool) (int, UT1DegradeReason, error) {
			rows, reason, err := FindSunElevationCrossings(bodyStation, timeLate, bodyLateEnd, nil, permissive)
			return len(rows), reason, err
		},
		"moonrise": func(permissive bool) (int, UT1DegradeReason, error) {
			rows, reason, err := FindMoonElevationCrossingsWithValidity(bodyStation, timeLate, bodyLateEnd, nil, permissive)
			return len(rows), reason, err
		},
		"Moon transits": func(permissive bool) (int, UT1DegradeReason, error) {
			rows, reason, err := FindMoonTransitsWithValidity(bodyStation, timeLate, bodyLateEnd, 300, 1, permissive)
			return len(rows), reason, err
		},
		"transits": func(permissive bool) (int, UT1DegradeReason, error) {
			rows, reason, err := AlmanacMeridianTransitsWithValidity(nil, bodyStation, TransitBodySun, 0, timeLate, bodyLateEnd, 300, 1, permissive)
			return len(rows), reason, err
		},
	} {
		ut1Modes(t, name, StatusUT1OutsideCoverage, func(permissive bool) (UT1DegradeReason, error) {
			count, reason, err := call(permissive)
			if (count > 0) != permissive && err == nil {
				t.Errorf("%s: %d results", name, count)
			}
			return reason, err
		})
	}
}

func TestObservationOfAKernelBody(t *testing.T) {
	kernel := planetKernel(t)
	want, wantErr := ObserveSPKBody(bodyStation, kernelTime, kernel, 301)
	got, reason, err := ObserveSPKBodyWithValidity(bodyStation, kernelTime, kernel, 301, false)
	agreesInsideTheTable(t, "kernel body", want, wantErr, got, reason, err)
	scales := orbitalResult[TimeScales](t)(TimeScalesFromTime(kernelTime))
	seen := orbitalResult[BodyObservation](t)(ObserveBodyAtTimeScales(bodyStation, scales, ObserveSPK, kernel, 301, nil, nil, nil))
	if math.Abs(seen.Horizontal.AzimuthDeg-want.Horizontal.AzimuthDeg) > 1e-9 || math.Abs(seen.Horizontal.ElevationDeg-want.Horizontal.ElevationDeg) > 1e-9 {
		t.Errorf("%+v, want %+v", seen.Horizontal, want.Horizontal)
	}
	scales.UT1Degraded = uint32(UT1DegradedAfterCoverage)
	requireStatusCode(t, "scales without UT1", second(ObserveBodyAtTimeScales(bodyStation, scales, ObserveSPK, kernel, 301, nil, nil, nil)), StatusUT1OutsideCoverage)
}

func TestSunriseFollowsDawnAndSunsetPrecedesDusk(t *testing.T) {
	options := orbitalResult[SunElevationOptions](t)(DefaultSunElevationOptions())
	search := func(options *SunElevationOptions) []SunElevationCrossing {
		t.Helper()
		rows, reason, err := FindSunElevationCrossings(bodyStation, timeStart, bodyEnd, options, false)
		if err != nil || reason != UT1NotDegraded {
			t.Fatalf("%v, %v", reason, err)
		}
		return rows
	}
	first := func(rows []SunElevationCrossing, kind SunRiseSetKind) time.Time {
		t.Helper()
		for _, row := range rows {
			if row.Kind == kind {
				return row.Time
			}
		}
		t.Fatalf("no crossing of kind %v", kind)
		return time.Time{}
	}
	days := search(nil)
	for _, row := range days {
		if math.Abs(row.ElevationDeg-options.ElevationThresholdDeg) > 0.01 {
			t.Errorf("elevation %v", row.ElevationDeg)
		}
	}
	if same := search(&options); !reflect.DeepEqual(same, days) {
		t.Errorf("%+v, want %+v", same, days)
	}
	twilight := search(&SunElevationOptions{ElevationThresholdDeg: -6})
	// The search starts at midnight, so that the first crossing is the dawn.
	times := []time.Time{first(twilight, SunRising), first(days, SunRising), first(days, SunSetting), first(twilight, SunSetting)}
	for i := range times[1:] {
		if !times[i].Before(times[i+1]) {
			t.Errorf("times %v", times)
		}
	}
	_, _, err := FindSunElevationCrossings(bodyStation, timeStart, bodyEnd, &SunElevationOptions{HasStepSeconds: true}, false)
	requireStatusCode(t, "no step", err, StatusInvalidArgument)
	// A horizon at zero degrees is stated with its flag.
	if horizon := search(&SunElevationOptions{HasElevationThresholdDeg: true}); !first(horizon, SunRising).After(times[1]) {
		t.Errorf("rise through the horizon at %v", first(horizon, SunRising))
	}
}

func TestPolarMotionTurnsTheSunAndTheMoon(t *testing.T) {
	scales := orbitalResult[TimeScales](t)(TimeScalesFromTime(timeStart))
	sun, moon, err := SunMoonECEF(timeStart)
	if err != nil {
		t.Fatal(err)
	}
	sameSun, sameMoon, err := SunMoonECEFWithPolarMotion(scales, 0, 0)
	if err != nil || sameSun != sun || sameMoon != moon {
		t.Errorf("%v and %v, %v, want %v and %v", sameSun, sameMoon, err, sun, moon)
	}
	turned, _, err := SunMoonECEFWithPolarMotion(scales, 1e-6, 2e-6)
	if err != nil {
		t.Fatal(err)
	}
	// An angle of at most 2.3e-6 rad at one astronomical unit.
	if distance := norm3([3]float64{turned[0] - sun[0], turned[1] - sun[1], turned[2] - sun[2]}); distance < 1e3 || distance > 3.5e5 {
		t.Errorf("turned by %v m", distance)
	}
	_, _, err = SunMoonECEFWithPolarMotion(scales, math.NaN(), 0)
	requireStatusCode(t, "pole", err, StatusInvalidArgument)
}

func TestApparentPositions(t *testing.T) {
	scales := orbitalResult[TimeScales](t)(TimeScalesFromTime(timeStart))
	ecliptic := func(naif int32) (longitude, latitude float64) {
		t.Helper()
		position := orbitalResult[[3]float64](t)(ApparentGeocentric(nil, naif, scales))
		longitude, latitude, err := AlmanacGeocentricEcliptic(position, scales)
		if err != nil {
			t.Fatal(err)
		}
		return longitude, latitude
	}
	sun, sunLatitude := ecliptic(10)
	moon, moonLatitude := ecliptic(301)
	// Early July: the Sun is 102 degrees from the equinox and on the ecliptic.
	if math.Abs(sun-102) > 0.5 || math.Abs(sunLatitude) > 0.01 || math.Abs(moonLatitude) > 5.4 {
		t.Errorf("Sun %v %v, Moon %v", sun, sunLatitude, moonLatitude)
	}
	phase := orbitalResult[float64](t)(AlmanacMoonPhaseDeg(nil, timeStart))
	if difference := math.Mod(moon-sun+360, 360); math.Abs(phase-difference) > 1e-6 {
		t.Errorf("phase %v, want %v", phase, difference)
	}
	apparent := orbitalResult[TopocentricApparent](t)(ApparentTopocentric(nil, 10, bodyStation, scales))
	look := orbitalResult[BodyAzEl](t)(SunAzEl(bodyStation, timeStart))
	if math.Abs(apparent.AltitudeDeg-look.ElevationDeg) > 0.02 || math.Abs(apparent.DistanceKm/look.RangeKm-1) > 1e-3 {
		t.Errorf("%+v, want %+v", apparent, look)
	}

	kernel := planetKernel(t)
	scales = orbitalResult[TimeScales](t)(TimeScalesFromTime(kernelTime))
	if distance := norm3(orbitalResult[[3]float64](t)(ApparentGeocentric(kernel, 301, scales))); distance < 3.5e8 || distance > 4.1e8 {
		t.Errorf("the Moon at %v m", distance)
	}
	if err := second(ApparentGeocentric(nil, 4, scales)); err == nil {
		t.Error("Mars without a kernel")
	}
	scales.UT1Degraded = uint32(UT1DegradedAfterCoverage)
	requireStatusCode(t, "scales without UT1", second(ApparentTopocentric(kernel, 301, bodyStation, scales)), StatusUT1OutsideCoverage)
}

func TestTrueOfDateAndTEME(t *testing.T) {
	scales := orbitalResult[TimeScales](t)(TimeScalesFromTime(timeStart))
	matrix := orbitalResult[Matrix3](t)(GCRSToTrueOfDateMatrix(scales))
	position, velocity := [3]float64{7000, 1000, 2000}, [3]float64{-1, 7, 0.5}
	turn := func(v [3]float64) (out [3]float64) {
		for i, row := range matrix {
			out[i] = row[0]*v[0] + row[1]*v[1] + row[2]*v[2]
		}
		return out
	}
	ofDate := turn(position)
	// Precession of 18.5 years turns by about 0.26 degrees, 0.24 of them about the pole.
	if angle := math.Atan2(matrix[0][1], matrix[0][0]) * 180 / math.Pi; math.Abs(angle+0.237) > 0.01 {
		t.Errorf("turned by %v degrees", angle)
	}
	for _, skyfield := range []bool{false, true} {
		gotPosition, gotVelocity, err := FrameGCRSToTEME(position, velocity, scales, skyfield)
		if err != nil {
			t.Fatal(err)
		}
		// Both frames have the true pole of date.
		if math.Abs(gotPosition[2]-ofDate[2]) > 1e-3 || math.Abs(norm3(gotPosition)-norm3(position)) > 1e-8 || math.Abs(norm3(gotVelocity)-norm3(velocity)) > 1e-11 {
			t.Errorf("TEME %v, %v, of date %v", gotPosition, gotVelocity, ofDate)
		}
		back := orbitalResult[FrameTEMEToGCRSResult](t)(FrameTEMEToGCRS(gotPosition, gotVelocity, scales, skyfield)).PositionKm
		if distance := norm3([3]float64{back[0] - position[0], back[1] - position[1], back[2] - position[2]}); distance > 1e-8 {
			t.Errorf("back at %v", back)
		}
	}
	requireStatusCode(t, "position", func() error {
		_, _, err := FrameGCRSToTEME([3]float64{math.NaN()}, velocity, scales, false)
		return err
	}(), StatusInvalidArgument)
}
