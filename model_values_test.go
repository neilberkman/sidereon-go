//go:build cgo && ((darwin && (amd64 || arm64)) || (linux && (amd64 || arm64) && (sidereon_use_system_lib || (sidereon_linux_glibc && !sidereon_linux_musl) || (sidereon_linux_musl && !sidereon_linux_glibc))) || (windows && amd64))

package sidereon

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

// firstAtmosphereCase is the first case of the published test driver of the model.
func firstAtmosphereCase() AtmosphereInput {
	return AtmosphereInput{DayOfYear: 172, Second: 29000, AltitudeKm: 400, LatitudeDeg: 60, LongitudeDeg: -70, HasLST: true, LST: 16, F107: 150, F107A: 150, Ap: 4}
}

func TestAtmosphereComposition(t *testing.T) {
	options := orbitalResult[AtmosphereOptions](t)(DefaultAtmosphereOptions())
	options.Switches[0], options.AnomalousOxygenInTotal = 0, false
	got := orbitalResult[AtmosphereComposition](t)(NRLMSISE00Detailed(firstAtmosphereCase(), &options))
	// Densities per cubic centimetre, to the digits of the table.
	want := AtmosphereComposition{
		Helium: 6.665177e5, Oxygen: 1.138806e8, NitrogenMolecules: 1.998211e7, OxygenMolecules: 4.022764e5, Argon: 3.557465e3, Hydrogen: 3.475312e4,
		Nitrogen: 4.095913e6, AnomalousOxygen: 2.667273e4, MassDensity: 4.074714e-15, ExosphericTemperatureK: 1250.540, TemperatureK: 1241.416,
	}
	values, wanted := reflect.ValueOf(got), reflect.ValueOf(want)
	for i := range values.NumField() {
		if ratio := values.Field(i).Float() / wanted.Field(i).Float(); !(math.Abs(ratio-1) < 1e-6) {
			t.Errorf("%s = %v, want %v", values.Type().Field(i).Name, values.Field(i), wanted.Field(i))
		}
	}
}

func TestDefaultAtmosphereOptionsGiveThePlainDensity(t *testing.T) {
	defaults := orbitalResult[AtmosphereOptions](t)(DefaultAtmosphereOptions())
	input := firstAtmosphereCase()
	for _, history := range []bool{false, true} {
		if history {
			input.HasApArray, input.ApArray = true, [7]float64{100, 100, 100, 100, 100, 100, 100}
		}
		plain := orbitalResult[AtmosphereOutput](t)(NRLMSISE00(input))
		stated := defaults
		if history {
			stated.Switches[9] = -1
		}
		for name, options := range map[string]*AtmosphereOptions{"nil": nil, "stated": &stated} {
			got := orbitalResult[AtmosphereComposition](t)(NRLMSISE00Detailed(input, options))
			if got.MassDensity != plain.DensityKgM3 || got.TemperatureK != plain.TemperatureK {
				t.Errorf("history %t, options %s: %+v, want %+v", history, name, got, plain)
			}
		}
	}
	// The history is not read with this switch at 1 and is missing with it at -1.
	requireStatusCode(t, "unread history", second(NRLMSISE00Detailed(input, &defaults)), StatusInvalidArgument)
	input.HasApArray, input.ApArray = false, [7]float64{}
	for _, row := range []struct {
		index int
		value int32
	}{{9, -1}, {0, 2}, {0, -1}, {1, 3}, {8, -1}, {23, 5}} {
		changed := defaults
		changed.Switches[row.index] = row.value
		requireStatusCode(t, "switch", second(NRLMSISE00Detailed(input, &changed)), StatusInvalidArgument)
	}
	// All switches at zero are stated with the flag and the defaults without it.
	plain := orbitalResult[AtmosphereComposition](t)(NRLMSISE00Detailed(input, nil))
	if got := orbitalResult[AtmosphereComposition](t)(NRLMSISE00Detailed(input, &AtmosphereOptions{})); got != plain {
		t.Errorf("empty options give %+v, want %+v", got, plain)
	}
	if got := orbitalResult[AtmosphereComposition](t)(NRLMSISE00Detailed(input, &AtmosphereOptions{HasSwitches: true})); got == plain {
		t.Error("the switches have no effect")
	}
	input.AltitudeKm = -1
	requireStatusCode(t, "altitude", second(NRLMSISE00Detailed(input, nil)), StatusInvalidArgument)

	if hours := orbitalResult[float64](t)(AtmosphereLocalSolarTime(36000, 30)); hours != 12 {
		t.Errorf("local solar time %v", hours)
	}
	requireStatusCode(t, "local solar time", second(AtmosphereLocalSolarTime(math.NaN(), 0)), StatusInvalidArgument)
}

func TestShapeOfAnEllipsoid(t *testing.T) {
	near := func(name string, got, want, tolerance float64) {
		t.Helper()
		if !(math.Abs(got-want) <= tolerance) {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}
	wgs84 := orbitalResult[GeodesicEllipsoidProperties](t)(GeodesicEllipsoidPropertiesOf(nil))
	near("equatorial radius", wgs84.EquatorialRadiusM, 6378137, 0)
	near("polar radius", wgs84.PolarRadiusM, 6356752.314245, 1e-6)
	near("inverse flattening", 1/wgs84.Flattening, 298.257223563, 1e-9)
	near("area", wgs84.TotalAreaM2, 510065621724088.44, 1)
	grs80 := orbitalResult[GeodesicEllipsoidProperties](t)(GeodesicEllipsoidPropertiesOf(orbitalResource[*GeodesicEllipsoid](t)(NewGRS80GeodesicEllipsoid())))
	near("inverse flattening of GRS80", 1/grs80.Flattening, 298.257222101, 1e-8)
	sphere := orbitalResource[*GeodesicEllipsoid](t)(NewGeodesicEllipsoid(2, 0))
	shape := orbitalResult[GeodesicEllipsoidProperties](t)(GeodesicEllipsoidPropertiesOf(sphere))
	near("radius of a sphere", shape.PolarRadiusM, 2, 0)
	near("area of a sphere", shape.TotalAreaM2/(16*math.Pi), 1, 1e-15)
	_ = sphere.Close()
	if err := second(GeodesicEllipsoidPropertiesOf(sphere)); !errors.Is(err, ErrClosed) {
		t.Errorf("a closed ellipsoid: %v", err)
	}
}

func atDegrees(latitude, longitude float64) Geodetic {
	return Geodetic{LatitudeRad: latitude * math.Pi / 180, LongitudeRad: longitude * math.Pi / 180}
}

func squareFence(t *testing.T, side float64) (*Geofence, []Geodetic) {
	t.Helper()
	corners := []Geodetic{atDegrees(0, 0), atDegrees(0, side), atDegrees(side, side), atDegrees(side, 0)}
	fence, kind, err := NewGeofence(corners)
	if kind != GeofenceErrorNone {
		t.Fatalf("fence: %d, %v", kind, err)
	}
	return orbitalResource[*Geofence](t)(fence, err), corners
}

func TestCrossingsOfATrack(t *testing.T) {
	fence, corners := squareFence(t, 0.01)
	if count := orbitalResult[int](t)(fence.EdgeCount()); count != 4 {
		t.Errorf("%d edges", count)
	}
	if got := orbitalResult[[]Geodetic](t)(fence.Vertices()); !reflect.DeepEqual(got, corners) {
		t.Errorf("vertices %v, want %v", got, corners)
	}
	var track []Geodetic
	for _, longitude := range []float64{-0.005, 0.002, 0.008, 0.015, 0.004} {
		track = append(track, atDegrees(0.005, longitude))
	}
	events, kind, err := fence.Crossings(track)
	want := []GeofenceCrossingEvent{{1, GeofenceEntered, 1}, {3, GeofenceLeft, 0}, {4, GeofenceEntered, 1}}
	if err != nil || kind != GeofenceErrorNone || !reflect.DeepEqual(events, want) {
		t.Errorf("crossings %+v, %d, %v, want %+v", events, kind, err, want)
	}
	_, kind, err = fence.Crossings([]Geodetic{atDegrees(0, 0), atDegrees(math.NaN(), 0)})
	if err == nil || kind != GeofenceErrorInvalidInput {
		t.Errorf("a position that is no number: %d, %v", kind, err)
	}
	if events, _, err := fence.Crossings(track[:1]); err != nil || len(events) != 0 {
		t.Errorf("one position: %v, %v", events, err)
	}
	_ = fence.Close()
	_, _, crossings := fence.Crossings(track)
	_, _, _, planar := fence.DistancePlanarFast(track[0])
	for name, err := range map[string]error{
		"crossings": crossings, "planar distance": planar, "edges": second(fence.EdgeCount()), "vertices": second(fence.Vertices()),
		"planar path": second(fence.PlanarFastPathApplies(track[0])),
	} {
		if !errors.Is(err, ErrClosed) {
			t.Errorf("%s of a closed fence: %v", name, err)
		}
	}
}

func TestPlanarDistanceIsGivenForSmallFences(t *testing.T) {
	small, _ := squareFence(t, 0.01)
	large, _ := squareFence(t, 40)
	for _, row := range []struct {
		fence    *Geofence
		position Geodetic
		want     bool
	}{{small, atDegrees(0.005, 0.005), true}, {small, atDegrees(0.02, 0.005), true}, {small, atDegrees(50, 0), false}, {large, atDegrees(20, 20), false}} {
		applies := orbitalResult[bool](t)(row.fence.PlanarFastPathApplies(row.position))
		planar, present, kind, err := row.fence.DistancePlanarFast(row.position)
		if err != nil || kind != GeofenceErrorNone || applies != row.want || present != row.want {
			t.Errorf("%v: applies %t, present %t, %d, %v", row.position, applies, present, kind, err)
		}
		if !row.want {
			continue
		}
		geodesic, _, err := row.fence.DistanceToBoundary(row.position)
		if err != nil || !(math.Abs(planar-geodesic) < 1e-3) {
			t.Errorf("%v: %v m in the plane, %v m along the geodesic, %v", row.position, planar, geodesic, err)
		}
	}
}

func TestGeoidGridShowsItsExtentAndSamples(t *testing.T) {
	values := []float64{1, 2, 3, 4, 5, 6}
	grid := orbitalResource[*GeoidGrid](t)(NewGeoidGrid(40, -10, 0.5, 0.25, 2, 3, values))
	want := GeoidGridInfo{NLat: 2, NLon: 3, DLatDeg: 0.5, DLonDeg: 0.25, LatMinDeg: 40, LonMinDeg: -10, NodeLatMinDeg: 40, NodeLonMinDeg: -10, NodeLatMaxDeg: 40.5, NodeLonMaxDeg: -9.5}
	if got := orbitalResult[GeoidGridInfo](t)(grid.Info()); got != want {
		t.Errorf("info %+v, want %+v", got, want)
	}
	for i, want := range values {
		if got, present, err := grid.Sample(i/3, i%3); err != nil || !present || got != want {
			t.Errorf("sample %d: %v, %t, %v", i, got, present, err)
		}
	}
	for _, place := range [][2]int{{2, 0}, {0, 3}, {-1, 0}} {
		if got, present, err := grid.Sample(place[0], place[1]); err == nil || present || got != 0 {
			t.Errorf("sample at %v: %v, %t, %v", place, got, present, err)
		}
	}
	_ = grid.Close()
	if err := second(grid.Info()); !errors.Is(err, ErrClosed) {
		t.Errorf("info of a closed grid: %v", err)
	}

	masked := orbitalResource[*GeoidGrid](t)(GeoidGridFromPROJGTX(readSpaceFixture(t, "geoid/nrcan_ht2_nodata_window.gtx"), GeoidLengthUnitMeters))
	info, missing := orbitalResult[GeoidGridInfo](t)(masked.Info()), 0
	for row := range info.NLat {
		for column := range info.NLon {
			if value, present, err := masked.Sample(row, column); err != nil || (!present && value != 0) {
				t.Fatalf("sample at %d, %d: %v, %v", row, column, value, err)
			} else if !present {
				missing++
			}
		}
	}
	if missing == 0 || missing != info.NoDataCount {
		t.Errorf("%d samples without a value, the grid states %d", missing, info.NoDataCount)
	}

	undulation := orbitalResult[float64](t)(CoarseGeoidUndulation(0.8, 0.2))
	if got := orbitalResult[float64](t)(CoarseOrthometricHeight(100, 0.8, 0.2)); undulation == 0 || got != 100-undulation {
		t.Errorf("height above the sea %v with undulation %v", got, undulation)
	}
	if got := orbitalResult[float64](t)(CoarseEllipsoidalHeight(100, 0.8, 0.2)); got != 100+undulation {
		t.Errorf("height above the ellipsoid %v with undulation %v", got, undulation)
	}
	requireStatusCode(t, "height", second(CoarseOrthometricHeight(math.NaN(), 0.8, 0.2)), StatusInvalidArgument)
	requireStatusCode(t, "latitude", second(CoarseEllipsoidalHeight(100, math.NaN(), 0.2)), StatusInvalidArgument)
}

func TestAlmanacHealthAndReferenceTime(t *testing.T) {
	almanac := orbitalResource[*GNSSAlmanac](t)(ParseGNSSAlmanac(readSpaceFixture(t, "gnss_almanac/navcen_2026_w402.al3"), GNSSAlmanacFormatSEM, 2450, nil))
	record := orbitalResult[[]GNSSAlmanacRecord](t)(almanac.Records())[0]
	health := func(value uint8) AlmanacHealth {
		t.Helper()
		record.Health = value
		return orbitalResult[AlmanacHealth](t)(record.DecodedHealth())
	}
	for value, want := range map[uint8]AlmanacHealth{
		0:          {Status: AlmanacHealthy, AllSignalsHealthy: true, GPS: &GPSAlmanacHealth{}},
		0b10100011: {Status: AlmanacUnhealthy, GPS: &GPSAlmanacHealth{NavData: 5, Signals: 3}},
	} {
		if got := health(value); !reflect.DeepEqual(got, want) {
			t.Errorf("health %d: %+v, want %+v", value, got, want)
		}
	}
	if got := health(0x3F); got.GPS == nil || !got.GPS.SatelliteAbsent {
		t.Errorf("an absent satellite: %+v", got)
	}

	seconds := func() float64 {
		t.Helper()
		toa := orbitalResult[ClockEpoch](t)(record.TOAInstant())
		if toa.Scale != GPST {
			t.Errorf("time of applicability in %d", toa.Scale)
		}
		return orbitalResult[float64](t)(toa.J2000Seconds())
	}
	first := seconds()
	if want := orbitalResult[float64](t)(orbitalResult[ClockEpoch](t)(InstantFromGNSSWeekTow(GNSSWeekTow{System: GPST, Week: record.Week, TOWSeconds: record.TOAS})).J2000Seconds()); first != want {
		t.Errorf("time of applicability %v, want %v", first, want)
	}
	record.Week++
	if step := seconds() - first; step != 604800 {
		t.Errorf("a week later is %v s later", step)
	}

	record.System, record.SatellitePRN, record.FilePRN = GNSSSystemQZSS, 1, 193
	want := AlmanacHealth{Status: AlmanacPartiallyHealthy, QZSS: &QZSSAlmanacHealth{L1CA: true, L2C: true, L5: true, L1C: true}}
	if got := health(1); !reflect.DeepEqual(got, want) {
		t.Errorf("QZSS: %+v %+v, want %+v", got, got.QZSS, want.QZSS)
	}
	record.System = 99
	requireStatusCode(t, "system", second(record.DecodedHealth()), StatusInvalidArgument)
}

func TestBroadcastIonosphereTakesAnInstant(t *testing.T) {
	receiver := atDegrees(55.5, 8.5)
	at := func(scale TimeScale, hour, minute int, sec float64) ClockEpoch {
		t.Helper()
		return orbitalResult[ClockEpoch](t)(InstantFromCalendar(CalendarDateTime{Scale: scale, Year: 2020, Month: 6, Day: 25, Hour: uint8(hour), Minute: uint8(minute), Second: sec}))
	}
	alpha, beta, err := KlobucharGPS20040101()
	if err != nil {
		t.Fatal(err)
	}
	const elevation, azimuth = 35 * math.Pi / 180, 120 * math.Pi / 180
	for name, model := range map[string]BroadcastIonosphereModel{
		"Klobuchar": {Klobuchar: &KlobucharCoeffs{Alpha: alpha, Beta: beta}}, "Galileo": {Galileo: &GalileoNeQuickCoeffs{AI0: 28.25, AI1: 0.0078125, AI2: 0.010071}},
	} {
		delay := func(epoch ClockEpoch) float64 {
			t.Helper()
			return orbitalResult[float64](t)(BroadcastIonosphereDelayM(receiver, elevation, azimuth, epoch, 1575420000, model))
		}
		want := delay(at(GPST, 9, 0, 0))
		if got := delay(at(UTC, 8, 59, 42)); got != want || !(want > 0) {
			t.Errorf("%s: %v m in UTC, %v m in GPST", name, got, want)
		}
		if delay(at(UTC, 9, 0, 0)) == want {
			t.Errorf("%s: another instant has the same delay", name)
		}
	}
	both := BroadcastIonosphereModel{Klobuchar: &KlobucharCoeffs{}, Galileo: &GalileoNeQuickCoeffs{}}
	for name, model := range map[string]BroadcastIonosphereModel{"no model": {}, "two models": both} {
		requireStatusCode(t, name, second(BroadcastIonosphereDelayM(receiver, elevation, azimuth, at(GPST, 9, 0, 0), 1575420000, model)), StatusInvalidArgument)
	}
}

func TestGalileoIonisationLevel(t *testing.T) {
	for _, row := range []struct {
		set        GalileoNeQuickCoeffs
		dip, level float64
	}{{GalileoNeQuickCoeffs{}, 30, 63.7}, {GalileoNeQuickCoeffs{100, 0.5, 0.25}, 2, 102}, {GalileoNeQuickCoeffs{AI0: 900}, 2, 400}, {GalileoNeQuickCoeffs{AI0: -5}, 2, 0}} {
		if got := orbitalResult[float64](t)(GalileoEffectiveIonisationLevel(row.set, row.dip)); got != row.level {
			t.Errorf("%v at %v: %v, want %v", row.set, row.dip, got, row.level)
		}
	}
	requireStatusCode(t, "coefficient", second(GalileoEffectiveIonisationLevel(GalileoNeQuickCoeffs{AI0: math.NaN()}, 2)), StatusInvalidArgument)
	requireStatusCode(t, "dip latitude", second(GalileoEffectiveIonisationLevel(GalileoNeQuickCoeffs{AI0: 1}, math.Inf(1))), StatusInvalidArgument)
}

func TestPeriodIsScoredAtTheIntervalOfTheSamples(t *testing.T) {
	series := make([]float64, 200)
	for i := range series {
		series[i] = []float64{1, 3, -2, 0.5}[i%4] + 1e-3*float64(i%7)
	}
	periods := []float64{120, 90}
	scores := orbitalResult[[]SiderealPeriodicityScore](t)(SiderealPeriodicityStrengthWithSampleInterval(series, periods, 30))
	if len(scores) != 2 || scores[0].PeriodS != 120 || !(scores[0].Strength > 0.9 && scores[1].Strength < 0.5) {
		t.Errorf("scores %+v", scores)
	}
	plain := orbitalResult[[]SiderealPeriodicityScore](t)(SiderealPeriodicityStrength(series, periods))
	if got := orbitalResult[[]SiderealPeriodicityScore](t)(SiderealPeriodicityStrengthWithSampleInterval(series, periods, 1)); !reflect.DeepEqual(got, plain) {
		t.Errorf("an interval of 1 s gives %+v, want %+v", got, plain)
	}
	for _, interval := range []float64{0, -1, math.NaN()} {
		requireStatusCode(t, "interval", second(SiderealPeriodicityStrengthWithSampleInterval(series, periods, interval)), StatusInvalidArgument)
	}
}

func TestSignalOfSeveralParts(t *testing.T) {
	boc := func(m, n float64) SignalModulation { return SignalModulation{Kind: SignalBOCSine, M: m, N: n} }
	parts := []SignalComponent{{10.0 / 11, boc(1, 1)}, {1.0 / 11, boc(6, 1)}}
	for _, offset := range []float64{0, 1e6, -6.1e6} {
		got, want := orbitalResult[float64](t)(WeightedPSDHz(parts, offset)), orbitalResult[float64](t)(AnalysisPSDHz(SignalModulation{Kind: SignalMBOC611Over11}, offset))
		if !(math.Abs(got-want) <= 1e-15*math.Max(math.Abs(want), 1e-9)) {
			t.Errorf("density at %v Hz: %v, want %v", offset, got, want)
		}
	}
	if rate := orbitalResult[float64](t)(WeightedCodeRateHz(parts)); rate != 1.023e6 {
		t.Errorf("code rate %v", rate)
	}
	if peak := orbitalResult[float64](t)(WeightedAutocorrelation(parts, 0, 24e6)); !(math.Abs(peak-1) < 1e-9) {
		t.Errorf("autocorrelation without a delay %v", peak)
	}
	// The first side peak of BOC(1,1) is half a chip away and near -1/2.
	if side := orbitalResult[float64](t)(WeightedAutocorrelation([]SignalComponent{{1, boc(1, 1)}}, 0.5/1.023e6, 24e6)); !(math.Abs(side+0.5) < 0.05) {
		t.Errorf("side peak %v", side)
	}
	if err := second(WeightedCodeRateHz([]SignalComponent{{0.5, boc(1, 1)}, {0.5, boc(10, 5)}})); err == nil {
		t.Error("two code rates are accepted")
	}
	for name, parts := range map[string][]SignalComponent{"no part": nil, "half the power": {{0.5, boc(1, 1)}}, "negative share": {{-1, boc(1, 1)}, {2, boc(1, 1)}}} {
		if err := second(WeightedPSDHz(parts, 0)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestReplicaKeepsToItsLimit(t *testing.T) {
	options := ReplicaOptions{SampleRateHz: 2.046e6, NumSamples: 100}
	plain := orbitalResult[[]int8](t)(SignalReplica(3, options))
	if got := orbitalResult[[]int8](t)(SignalReplicaWithLimit(3, options, 100)); !reflect.DeepEqual(got, plain) {
		t.Error("the limit changes the samples")
	}
	requireStatusCode(t, "limit", second(SignalReplicaWithLimit(3, options, 99)), StatusInvalidArgument)
}
